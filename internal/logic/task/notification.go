package task

import (
	"context"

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

// insertNotification 写入一条通知。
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
	return err
}
