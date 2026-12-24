package task

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// UpdateCircle 更新圈子资料，仅所有者可操作。
func (s *sTask) UpdateCircle(ctx context.Context, in v1.CircleUpdateReq) (*v1.CircleUpdateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	role, err := s.circleMemberRole(ctx, in.CircleId, userId)
	if err != nil {
		return nil, err
	}
	if role != consts.TaskRoleOwner {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle owner role required")
	}
	circle, err := utils.TaskDB(ctx).Model(consts.TaskCircleTable).Ctx(ctx).
		Where("id", in.CircleId).Where("status", 1).Where("deleted_at", 0).One()
	if err != nil {
		return nil, err
	}
	if circle.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "circle not found")
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		avatar, err := checkImageURL(ctx, tx, in.AvatarUrl)
		if err != nil {
			return err
		}
		_, err = tx.Model(consts.TaskCircleTable).Ctx(ctx).Where("id", in.CircleId).
			Data(map[string]any{"name": in.Name, "avatar_url": avatar, "description": in.Description}).Update()
		return err
	})
	if err != nil {
		return nil, err
	}
	return &v1.CircleUpdateOutput{CircleId: in.CircleId}, nil
}

// DeleteCircle 解散圈子，仅所有者可操作。
// 软删圈子 + 成员全部失效 + 清除所有成员的当前圈子选择；任务/星星/流水历史保留。
func (s *sTask) DeleteCircle(ctx context.Context, in v1.CircleDeleteReq) (*v1.CircleDeleteOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	role, err := s.circleMemberRole(ctx, in.CircleId, userId)
	if err != nil {
		return nil, err
	}
	if role != consts.TaskRoleOwner {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle owner role required")
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).
			Where("id", in.CircleId).Where("status", 1).Where("deleted_at", 0).
			Data(map[string]any{"status": 0, "deleted_at": utils.NowUnix()}).Update()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return gerror.NewCode(gcode.CodeNotFound, "circle not found")
		}
		// 成员全部失效（软删），但保留任务/星星/流水历史供审计。
		if _, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("circle_id", in.CircleId).Where("status", 1).
			Data(map[string]any{"status": 0, "deleted_at": utils.NowUnix()}).Update(); err != nil {
			return err
		}
		// 清除所有成员指向该圈子的当前选择（指向已解散圈子会导致前端异常）。
		if _, err = tx.Model(consts.TaskCircleSelectionTable).Ctx(ctx).
			Where("circle_id", in.CircleId).Delete(); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.CircleDeleteOutput{CircleId: in.CircleId}, nil
}

// LeaveCircle 退出群组，所有者不可直接退出（须先解散）。
func (s *sTask) LeaveCircle(ctx context.Context, in v1.CircleLeaveReq) (*v1.CircleLeaveOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	role, err := s.circleMemberRole(ctx, in.CircleId, userId)
	if err != nil {
		return nil, err
	}
	if role == consts.TaskRoleOwner {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "circle owner cannot leave, dissolve the circle instead")
	}
	result, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("circle_id", in.CircleId).Where("user_id", userId).Where("status", 1).
		Data(map[string]any{"status": 0, "deleted_at": utils.NowUnix()}).Update()
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	// 若当前选中的是退出的圈子，清空选择。
	if _, err = utils.TaskDB(ctx).Model(consts.TaskCircleSelectionTable).Ctx(ctx).
		Where("user_id", userId).Where("circle_id", in.CircleId).Delete(); err != nil {
		return nil, err
	}
	return &v1.CircleLeaveOutput{CircleId: in.CircleId}, nil
}

// circleMemberRole 返回当前用户在圈子中的有效角色，所有者身份从圈子记录读取。
func (s *sTask) circleMemberRole(ctx context.Context, circleId, userId uint64) (string, error) {
	// 关闭左连接表的自动软删除过滤，避免无成员记录的所有者被 m.deleted_at=0 过滤掉。
	record, err := utils.TaskDB(ctx).Model(consts.TaskCircleTable+" c").Unscoped().Ctx(ctx).
		LeftJoin(consts.TaskCircleMemberTable+" m", "m.circle_id = c.id").
		Fields("c.owner_user_id,m.role").
		Where("c.id", circleId).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		Where("(c.owner_user_id = ? OR (m.user_id = ? AND m.status = 1 AND m.deleted_at = 0))", userId, userId).One()
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", nil
	}
	if record["owner_user_id"].Uint64() == userId {
		return consts.TaskRoleOwner, nil
	}
	return record["role"].String(), nil
}
