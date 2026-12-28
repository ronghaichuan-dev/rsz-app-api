package task

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/glog"

	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// notifyCircleManagers 给圈子所有者和管理员写入通知。
func (s *sTask) notifyCircleManagers(ctx context.Context, tx gdb.TX, circleId uint64, title, content, notifyType, referenceId string) error {
	circle, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).
		Fields("owner_user_id").
		Where("id", circleId).
		Where("status", 1).
		Where("deleted_at", 0).One()
	if err != nil {
		return err
	}
	managers, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Fields("user_id").
		Where("circle_id", circleId).
		Where("role", consts.TaskRoleAdministrator).
		Where("status", 1).All()
	if err != nil {
		return err
	}
	managerUserIds := make(map[uint64]struct{}, len(managers)+1)
	if ownerUserId := circle["owner_user_id"].Uint64(); ownerUserId > 0 {
		managerUserIds[ownerUserId] = struct{}{}
	}
	for _, manager := range managers {
		managerUserIds[manager["user_id"].Uint64()] = struct{}{}
	}
	for userId := range managerUserIds {
		if userId == 0 {
			continue
		}
		if err = insertNotification(ctx, tx, userId, circleId, title, content, notifyType, referenceId); err != nil {
			return err
		}
	}
	return nil
}

// notifyCircleMembers 给圈子普通成员写入通知，可排除指定账号（如操作者本人）。
func (s *sTask) notifyCircleMembers(ctx context.Context, tx gdb.TX, circleId uint64, excludeUserId uint64, title, content, notifyType, referenceId string) error {
	members, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Fields("user_id").
		Where("circle_id", circleId).
		Where("role", consts.TaskRoleMember).
		Where("status", 1).All()
	if err != nil {
		return err
	}
	for _, member := range members {
		userId := member["user_id"].Uint64()
		if userId == 0 || userId == excludeUserId {
			continue
		}
		if err = insertNotification(ctx, tx, userId, circleId, title, content, notifyType, referenceId); err != nil {
			return err
		}
	}
	return nil
}

// insertNotification 写入一条通知，并在同一事务内为已授权设备生成推送待发记录。
func insertNotification(ctx context.Context, tx gdb.TX, userId, circleId uint64, title, content, notifyType, referenceId string) error {
	result, err := tx.Model(consts.TaskNotificationTable).Ctx(ctx).Data(map[string]any{
		"user_id":      userId,
		"circle_id":    circleId,
		"title":        title,
		"content":      content,
		"notify_type":  notifyType,
		"reference_id": referenceId,
		"created_at":   utils.NowUnix(),
	}).Insert()
	if err != nil {
		return err
	}
	notificationId, err := result.LastInsertId()
	if err != nil {
		glog.Warningf(ctx, "read notification id for push failed for user %d notifyType %s: %v", userId, notifyType, err)
		return nil
	}
	// 推送入队是通知写入后的附加动作，任何失败都不得 rollback 主业务事务。
	// 只记录告警日志，通知本身与调用方业务（如创建任务）照常提交。
	if pushErr := enqueuePushDeliveries(ctx, tx, userId, circleId, title, content, notifyType, referenceId, uint64(notificationId)); pushErr != nil {
		glog.Warningf(ctx, "enqueue push deliveries failed for user %d notifyType %s: %v", userId, notifyType, pushErr)
	}
	return nil
}

// enqueuePushDeliveries 按用户通知总开关和设备分类偏好生成推送待发记录。
// 设备令牌在进入队列时做快照，后续换令牌不影响已入队消息。
func enqueuePushDeliveries(ctx context.Context, tx gdb.TX, userId, circleId uint64, title, content, notifyType, referenceId string, notificationId uint64) error {
	// 推送未启用时直接跳过，避免主业务写入时产生无谓的设备表查询。
	if !taskFirebasePushEnabled(ctx) {
		return nil
	}
	setting, err := tx.Model(consts.TaskUserSettingTable).Ctx(ctx).
		Fields("notify_enabled").Where("user_id", userId).One()
	if err != nil {
		return err
	}
	if !setting.IsEmpty() && setting["notify_enabled"].Int() == 0 {
		return nil
	}
	// GoFrame 的 Where 不支持 Where(column, operator, value) 三参数形式：
	// Where("device_token", "<>", "") 会被拼成 `device_token` = '<>' 且参数个数不匹配，
	// 触发数据库操作错误。这里用 WhereNot 生成标准的 column != ?。
	devices, err := tx.Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
		Fields("device_id,platform,device_token,task_enabled,reward_enabled,member_enabled").
		Where("user_id", userId).
		Where("authorized", 1).
		WhereNot("device_token", "").
		All()
	if err != nil || len(devices) == 0 {
		return err
	}
	data := taskPushData(notifyType, circleId, referenceId)
	data["notificationId"] = strconv.FormatUint(notificationId, 10)
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	now := utils.NowUnix()
	for _, device := range devices {
		if !deviceCategoryEnabled(device, notifyType) {
			continue
		}
		if _, err = tx.Model(consts.TaskPushDeliveryTable).Ctx(ctx).Data(map[string]any{
			"user_id":      userId,
			"device_id":    device["device_id"].String(),
			"platform":     device["platform"].String(),
			"device_token": device["device_token"].String(),
			"notify_type":  notifyType,
			"circle_id":    circleId,
			"reference_id": referenceId,
			"title":        title,
			"content":      content,
			"payload":      string(payload),
			"status":       consts.TaskPushStatusPending,
			"created_at":   now,
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

// deviceCategoryEnabled 把通知类型映射到设备偏好开关。
// task_* 与每日提醒走任务开关，reward_* 走奖励开关，其余走成员开关。
func deviceCategoryEnabled(device gdb.Record, notifyType string) bool {
	var field string
	switch notifyType {
	case consts.TaskNotifyTaskAdded, consts.TaskNotifyTaskCompleted, consts.TaskNotifyTaskDueSoon,
		consts.TaskNotifyTaskReminder, consts.TaskNotifyTaskReset,
		consts.TaskNotifyTaskResetByManager, consts.TaskNotifyDailyReminder:
		field = "task_enabled"
	case consts.TaskNotifyRewardExchanged, consts.TaskNotifyRewardAdded:
		field = "reward_enabled"
	default:
		field = "member_enabled"
	}
	return device[field].Int() == 1
}
