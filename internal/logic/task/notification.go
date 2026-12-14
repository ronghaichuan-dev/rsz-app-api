package task

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"

	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// notifyCircleManagers 给圈子管理员（owner + administrator）写入通知。
func (s *sTask) notifyCircleManagers(ctx context.Context, tx gdb.TX, circleId uint64, title, content, notifyType, referenceId string) error {
	managers, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Fields("user_id").
		Where("circle_id", circleId).
		WhereIn("role", []string{consts.TaskRoleOwner, consts.TaskRoleAdministrator}).
		Where("status", 1).All()
	if err != nil {
		return err
	}
	for _, manager := range managers {
		userId := manager["user_id"].Uint64()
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
	_, err := tx.Model(consts.TaskNotificationTable).Ctx(ctx).Data(map[string]any{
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
	return enqueuePushDeliveries(ctx, tx, userId, circleId, title, content, notifyType, referenceId)
}

// enqueuePushDeliveries 按用户通知总开关和设备分类偏好生成推送待发记录。
// 设备令牌在进入队列时做快照，后续换令牌不影响已入队消息。
func enqueuePushDeliveries(ctx context.Context, tx gdb.TX, userId, circleId uint64, title, content, notifyType, referenceId string) error {
	setting, err := tx.Model(consts.TaskUserSettingTable).Ctx(ctx).
		Fields("notify_enabled").Where("user_id", userId).One()
	if err != nil {
		return err
	}
	if !setting.IsEmpty() && setting["notify_enabled"].Int() == 0 {
		return nil
	}
	devices, err := tx.Model(consts.TaskDeviceNotificationTable).Ctx(ctx).
		Where("user_id", userId).
		Where("authorized", 1).
		Where("device_token", "<>", "").
		All()
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]any{
		"aps": map[string]any{
			"alert": map[string]string{"title": title, "body": content},
			"sound": "default",
			"badge": 1,
		},
		"notifyType":  notifyType,
		"circleId":    circleId,
		"referenceId": referenceId,
	})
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
			"status":       "pending",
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
	case consts.TaskNotifyTaskCompleted, consts.TaskNotifyTaskDueSoon,
		consts.TaskNotifyTaskReminder, consts.TaskNotifyTaskReset,
		consts.TaskNotifyDailyReminder:
		field = "task_enabled"
	case consts.TaskNotifyRewardExchanged, consts.TaskNotifyRewardAdded:
		field = "reward_enabled"
	default:
		field = "member_enabled"
	}
	return device[field].Int() == 1
}
