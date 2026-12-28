package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/errorutils"
	"firebase.google.com/go/v4/messaging"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"google.golang.org/api/option"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

const (
	pushMaxAttempts   = 5
	pushDispatchLimit = 100
	pushSendTimeout   = 10 * time.Second
)

// DispatchPushDeliveries 批量扫描待发通知并通过 FCM 派发。
// 推送停用或 Firebase 初始化失败时保留待发记录，发送失败按错误类型处理。
func (s *sTask) DispatchPushDeliveries(ctx context.Context) error {
	if !taskFirebasePushEnabled(ctx) {
		return nil
	}
	db := utils.TaskDB(ctx)
	records, err := db.Model(consts.TaskPushDeliveryTable).Ctx(ctx).
		Fields("id,user_id,device_id,platform,device_token,notify_type,circle_id,reference_id,title,content,payload,attempts").
		Where("status", consts.TaskPushStatusPending).
		WhereLT("attempts", pushMaxAttempts).
		Order("created_at ASC,id ASC").Limit(pushDispatchLimit).All()
	if err != nil || len(records) == 0 {
		return err
	}
	client, err := newTaskFirebaseClient(ctx, g.Cfg())
	if err != nil {
		return err
	}
	for _, record := range records {
		if err := ctx.Err(); err != nil {
			return err
		}
		message := newTaskPushMessage(record)
		status, lastError := consts.TaskPushStatusSkipped, "设备令牌为空"
		if message.Token != "" {
			sendCtx, cancel := context.WithTimeout(ctx, pushSendTimeout)
			_, sendErr := client.Send(sendCtx, message)
			cancel()
			status, lastError = taskPushOutcome(sendErr, record["attempts"].Int()+1)
			if status == "" {
				return errors.New(lastError)
			}
			if messaging.IsUnregistered(sendErr) {
				if err = removeUnregisteredPushToken(ctx, db, record, lastError); err != nil {
					return err
				}
				continue
			}
		}
		if err = updatePushDelivery(db.Model(consts.TaskPushDeliveryTable).Ctx(ctx), record, status, lastError); err != nil {
			return err
		}
	}
	return nil
}

// newTaskFirebaseClient 使用当前环境的项目 ID 和服务账号初始化 FCM 客户端。
func newTaskFirebaseClient(ctx context.Context, cfg *gcfg.Config) (*messaging.Client, error) {
	file, err := taskFirebaseCredentialsFile(ctx, cfg)
	if err != nil {
		return nil, err
	}
	var options []option.ClientOption
	if file != "" {
		options = append(options, option.WithServiceAccountFile(file))
	}
	app, err := firebase.NewApp(ctx, &firebase.Config{
		ProjectID: strings.TrimSpace(cfg.MustGet(ctx, "push.firebase.projectId", "").String()),
	}, options...)
	if err != nil {
		return nil, fmt.Errorf("初始化 Firebase 应用失败: %w", err)
	}
	client, err := app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("初始化 Firebase 推送客户端失败: %w", err)
	}
	return client, nil
}

// taskFirebaseCredentialsFile 将相对路径定位到当前配置文件目录，部署环境指定凭据时交给 SDK 读取。
func taskFirebaseCredentialsFile(ctx context.Context, cfg *gcfg.Config) (string, error) {
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") != "" {
		return "", nil
	}
	value, err := cfg.Get(ctx, "push.firebase.credentialsFile", "")
	if err != nil {
		return "", fmt.Errorf("读取 Firebase 凭据路径配置失败: %w", err)
	}
	file := strings.TrimSpace(value.String())
	if file == "" || filepath.IsAbs(file) {
		return file, nil
	}
	adapter, ok := cfg.GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		return "", errors.New("Firebase 凭据使用相对路径时需要文件配置，请设置绝对路径")
	}
	configFile, err := adapter.GetFilePath()
	if err != nil {
		return "", fmt.Errorf("定位 Firebase 凭据所在配置目录失败: %w", err)
	}
	return filepath.Join(filepath.Dir(configFile), file), nil
}

// taskFirebasePushEnabled 读取 task 服务的 Firebase 推送开关。
func taskFirebasePushEnabled(ctx context.Context) bool {
	return g.Cfg().MustGet(ctx, "push.firebase.enabled", false).Bool()
}

// taskPushData 生成 FCM 自定义数据，圈子编号使用十进制字符串表示。
func taskPushData(notifyType string, circleId uint64, referenceId string) map[string]string {
	data := map[string]string{
		"notifyType":  notifyType,
		"circleId":    strconv.FormatUint(circleId, 10),
		"referenceId": referenceId,
	}
	if code := taskPushBusinessCode(notifyType); code != "" {
		data["code"] = code
	}
	return data
}

// taskPushDataFromRecord 优先读取入队时保存的数据负载，并兼容升级前的待发记录。
func taskPushDataFromRecord(record gdb.Record) map[string]string {
	data := make(map[string]string)
	if err := json.Unmarshal([]byte(record["payload"].String()), &data); err == nil && len(data) > 0 {
		if data["code"] == "" {
			if code := taskPushBusinessCode(data["notifyType"]); code != "" {
				data["code"] = code
			}
		}
		return data
	}
	return taskPushData(record["notify_type"].String(), record["circle_id"].Uint64(), record["reference_id"].String())
}

// taskPushBusinessCode 返回通知类型对应的稳定业务码，供移动端处理推送事件。
func taskPushBusinessCode(notifyType string) string {
	switch notifyType {
	case consts.TaskNotifyTaskDueSoon:
		return consts.TaskPushCodeTaskDueSoon
	case consts.TaskNotifyTaskAdded:
		return consts.TaskPushCodeTaskAdded
	default:
		return ""
	}
}

// newTaskPushMessage 按设备平台构造推送；Android 只接收 data，其他平台保留通知展示。
func newTaskPushMessage(record gdb.Record) *messaging.Message {
	message := &messaging.Message{
		Token: strings.TrimSpace(record["device_token"].String()),
		Data:  taskPushDataFromRecord(record),
	}
	if strings.EqualFold(strings.TrimSpace(record["platform"].String()), v1.DevicePlatformAndroid) {
		return message
	}

	badge := 1
	message.Notification = &messaging.Notification{
		Title: record["title"].String(),
		Body:  record["content"].String(),
	}
	message.APNS = &messaging.APNSConfig{
		Payload: &messaging.APNSPayload{
			Aps: &messaging.Aps{Sound: "default", Badge: &badge},
		},
	}
	return message
}

// taskPushOutcome 将 SDK 错误映射为队列状态，空状态表示共享凭据错误，应暂停本批派发。
func taskPushOutcome(err error, attempts int) (status, lastError string) {
	switch {
	case err == nil:
		return consts.TaskPushStatusSent, ""
	case messaging.IsUnregistered(err):
		return consts.TaskPushStatusSkipped, "FCM 注册令牌已失效"
	case messaging.IsSenderIDMismatch(err):
		return consts.TaskPushStatusFailed, "FCM 注册令牌与项目不匹配"
	case messaging.IsInvalidArgument(err) || errorutils.IsInvalidArgument(err):
		return consts.TaskPushStatusFailed, "FCM 消息参数无效"
	case messaging.IsThirdPartyAuthError(err):
		lastError = "FCM 平台推送凭据无效"
	case errorutils.IsUnauthenticated(err) || errorutils.IsPermissionDenied(err) || errorutils.IsNotFound(err):
		return "", "FCM 项目或服务端凭据配置错误"
	case messaging.IsQuotaExceeded(err) || errorutils.IsResourceExhausted(err):
		lastError = "FCM 推送配额已达上限"
	case errors.Is(err, context.DeadlineExceeded):
		lastError = "FCM 发送超时"
	default:
		lastError = "FCM 发送失败"
	}
	if attempts >= pushMaxAttempts {
		return consts.TaskPushStatusFailed, lastError
	}
	return consts.TaskPushStatusPending, lastError
}

// removeUnregisteredPushToken 原子跳过失效投递并清理原令牌，避免清掉客户端已刷新登记的令牌。
func removeUnregisteredPushToken(ctx context.Context, db gdb.DB, record gdb.Record, lastError string) error {
	return db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
			Where("user_id", record["user_id"].Uint64()).Where("device_id", record["device_id"].String()).
			Where("CAST(device_token AS BINARY) = ?", record["device_token"].String()).
			Data(gdb.Map{"device_token": "", "updated_at": utils.NowUnix()}).Update(); err != nil {
			return err
		}
		return updatePushDelivery(tx.Model(consts.TaskPushDeliveryTable).Ctx(ctx), record, consts.TaskPushStatusSkipped, lastError)
	})
}

// updatePushDelivery 记录发送结果，防止并发调度覆盖已经更新的投递状态。
func updatePushDelivery(model *gdb.Model, record gdb.Record, status, lastError string) error {
	attempts := record["attempts"].Int()
	data := gdb.Map{"status": status, "attempts": attempts + 1, "last_error": lastError}
	if status == consts.TaskPushStatusSent {
		data["sent_at"] = utils.NowUnix()
	}
	_, err := model.Where("id", record["id"].Uint64()).
		Where("status", consts.TaskPushStatusPending).Where("attempts", attempts).Data(data).Update()
	return err
}
