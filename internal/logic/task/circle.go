package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// CreateCircle 创建圈子并把当前用户设为所有者。
func (s *sTask) CreateCircle(ctx context.Context, in v1.CircleCreateReq) (*v1.CircleCreateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	var out *v1.CircleCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		circleId, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).Data(map[string]any{
			"owner_user_id": userId,
			"name":          in.Name,
			"status":        1,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		if _, err = s.createCircleMember(ctx, tx, uint64(circleId), userId, consts.TaskRoleOwner, "", "", ""); err != nil {
			return err
		}
		out = &v1.CircleCreateOutput{CircleId: uint64(circleId)}
		return nil
	})
	return out, err
}

// ListCircles 查询当前用户加入的圈子及角色。
func (s *sTask) ListCircles(ctx context.Context) (*v1.CircleListOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	records, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = m.circle_id").
		Fields("c.id AS circle_id,c.name, m.role").
		Where("m.user_id", userId).
		Where("m.status", 1).
		Where("c.status", 1).
		WhereNull("c.deleted_at").
		OrderAsc("c.id").All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.CircleListItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.CircleListItem{
			CircleId: record["circle_id"].Uint64(),
			Name:     record["name"].String(),
			Role:     record["role"].String(),
		})
	}
	return &v1.CircleListOutput{List: items}, nil
}

// SelectCircle 选择当前圈子，校验用户必须是该圈子成员。
func (s *sTask) SelectCircle(ctx context.Context, in v1.CircleSelectReq) (*v1.CircleSelectOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("circle_id", in.CircleId).
		Where("user_id", userId).
		Where("status", 1).Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	if err = saveCircleSelection(ctx, utils.TaskDB(ctx), userId, in.CircleId); err != nil {
		return nil, err
	}
	return &v1.CircleSelectOutput{CircleId: in.CircleId}, nil
}

// saveCircleSelection 保存用户当前选中的圈子，已存在则更新。
func saveCircleSelection(ctx context.Context, db gdb.DB, userId, circleId uint64) error {
	count, err := db.Model(consts.TaskCircleSelectionTable).Ctx(ctx).
		Where("user_id", userId).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		_, err = db.Model(consts.TaskCircleSelectionTable).Ctx(ctx).
			Where("user_id", userId).
			Data(map[string]any{"circle_id": circleId}).Update()
		return err
	}
	_, err = db.Model(consts.TaskCircleSelectionTable).Ctx(ctx).Data(map[string]any{
		"user_id":   userId,
		"circle_id": circleId,
	}).Insert()
	return err
}

// saveCircleSelectionTx 在事务内保存用户当前选中的圈子。
func saveCircleSelectionTx(ctx context.Context, tx gdb.TX, userId, circleId uint64) error {
	count, err := tx.Model(consts.TaskCircleSelectionTable).Ctx(ctx).
		Where("user_id", userId).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		_, err = tx.Model(consts.TaskCircleSelectionTable).Ctx(ctx).
			Where("user_id", userId).
			Data(map[string]any{"circle_id": circleId}).Update()
		return err
	}
	_, err = tx.Model(consts.TaskCircleSelectionTable).Ctx(ctx).Data(map[string]any{
		"user_id":   userId,
		"circle_id": circleId,
	}).Insert()
	return err
}

// createCircleMember 在事务内创建圈子成员记录并返回成员编号。
func (s *sTask) createCircleMember(ctx context.Context, tx gdb.TX, circleId, userId uint64, role, displayName, avatarUrl, avatarStyle string) (uint64, error) {
	role = strings.TrimSpace(role)
	if role == "" {
		role = consts.TaskRoleMember
	}
	// user_id 为 0 表示尚未绑定的成员档案，允许重复创建，不做查重。
	if userId > 0 {
		count, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("circle_id", circleId).Where("user_id", userId).Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			record, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("circle_id", circleId).Where("user_id", userId).One()
			if err != nil {
				return 0, err
			}
			return record["id"].Uint64(), nil
		}
	}
	id, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).Data(map[string]any{
		"circle_id":    circleId,
		"user_id":      userId,
		"role":         role,
		"display_name": displayName,
		"avatar_url":   avatarUrl,
		"avatar_style": avatarStyle,
		"bind_status":  1,
		"status":       1,
		"created_at":   utils.NowUTC(),
	}).InsertAndGetId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}
