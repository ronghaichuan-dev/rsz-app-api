package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// SaveDeviceNotification 登记或更新当前账号的设备令牌与推送偏好。
// 首次登记使用数据库默认值，重复登记仅更新请求中提供的设置。
func (s *sTask) SaveDeviceNotification(ctx context.Context, in v1.DeviceNotificationSaveReq) (*v1.DeviceNotificationSaveOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	deviceId := strings.TrimSpace(in.DeviceId)
	if deviceId == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceId is required")
	}
	if !validTaskDevicePlatform(in.Platform) {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "platform must be ios, android or web")
	}
	now := utils.NowUnix()
	data := map[string]any{
		"user_id":    userId,
		"device_id":  deviceId,
		"created_at": now,
		"updated_at": now,
	}
	if platform := strings.ToLower(strings.TrimSpace(in.Platform)); platform != "" {
		data["platform"] = platform
	}
	if token := strings.TrimSpace(in.DeviceToken); token != "" {
		data["device_token"] = token
	}
	if in.Authorized != nil {
		data["authorized"] = utils.BoolToInt(*in.Authorized)
	}
	if in.TaskEnabled != nil {
		data["task_enabled"] = utils.BoolToInt(*in.TaskEnabled)
	}
	if in.RewardEnabled != nil {
		data["reward_enabled"] = utils.BoolToInt(*in.RewardEnabled)
	}
	if in.MemberEnabled != nil {
		data["member_enabled"] = utils.BoolToInt(*in.MemberEnabled)
	}
	_, err = utils.TaskDB(ctx).Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
		Data(data).OnDuplicateEx("user_id,device_id,created_at").Save()
	if err != nil {
		return nil, err
	}
	return &v1.DeviceNotificationSaveOutput{DeviceId: deviceId}, nil
}

// DeleteDeviceNotification 解绑设备令牌：直接删除登记行，后续事件不再入队。
// 重复解绑按成功处理（幂等）。
func (s *sTask) DeleteDeviceNotification(ctx context.Context, in v1.DeviceNotificationDeleteReq) (*v1.DeviceNotificationDeleteOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	deviceId := strings.TrimSpace(in.DeviceId)
	if deviceId == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "deviceId is required")
	}
	if _, err = utils.TaskDB(ctx).Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
		Where("user_id", userId).Where("device_id", deviceId).Delete(); err != nil {
		return nil, err
	}
	return &v1.DeviceNotificationDeleteOutput{DeviceId: deviceId}, nil
}

// validTaskDevicePlatform 校验设备平台，空值允许兼容旧客户端。
func validTaskDevicePlatform(platform string) bool {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "", v1.DevicePlatformIOS, v1.DevicePlatformAndroid, v1.DevicePlatformWeb:
		return true
	default:
		return false
	}
}
