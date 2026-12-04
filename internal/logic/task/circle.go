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
	// 免费版配额校验（配置开关默认关闭）。
	if quota := utils.GetTaskQuotaConfig(ctx); quota.Enabled {
		count, err := utils.TaskDB(ctx).Model(consts.TaskCircleTable).Ctx(ctx).
			Where("owner_user_id", userId).Where("status", 1).Where("deleted_at", 0).Count()
		if err != nil {
			return nil, err
		}
		if int(count) >= quota.MaxCircles {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "circle quota exceeded")
		}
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
		if _, err = s.createCircleMember(ctx, tx, uint64(circleId), userId, consts.TaskRoleOwner, "", "", "", ""); err != nil {
			return err
		}
		// 创建圈子即设为当前圈子，与邀请码加入行为一致。
		if err = saveCircleSelectionTx(ctx, tx, userId, uint64(circleId)); err != nil {
			return err
		}
		out = &v1.CircleCreateOutput{CircleId: uint64(circleId)}
		return nil
	})
	return out, err
}

// ListCircles 查询当前用户加入的圈子及角色。
func (s *sTask) ListCircles(ctx context.Context, roleFilter string) (*v1.CircleListOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	model := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = m.circle_id").
		Fields("c.id AS circle_id,c.name,m.role").
		Where("m.user_id", userId).
		Where("m.status", 1).
		Where("c.status", 1).
		Where("c.deleted_at", 0)
	switch strings.TrimSpace(roleFilter) {
	case consts.TaskRoleOwner, consts.TaskRoleAdministrator, consts.TaskRoleMember:
		model = model.Where("m.role", roleFilter)
	case "managed":
		model = model.WhereIn("m.role", []string{consts.TaskRoleOwner, consts.TaskRoleAdministrator})
	}
	records, err := model.OrderAsc("c.id").All()
	if err != nil {
		return nil, err
	}
	out := &v1.CircleListOutput{
		List:    make([]v1.CircleListItem, 0, len(records)),
		Managed: make([]v1.CircleListItem, 0),
		Joined:  make([]v1.CircleListItem, 0),
	}
	for _, record := range records {
		item := v1.CircleListItem{
			CircleId: record["circle_id"].Uint64(),
			Name:     record["name"].String(),
			Role:     record["role"].String(),
		}
		out.List = append(out.List, item)
		if item.Role == consts.TaskRoleOwner || item.Role == consts.TaskRoleAdministrator {
			out.Managed = append(out.Managed, item)
		} else if item.Role == consts.TaskRoleMember {
			out.Joined = append(out.Joined, item)
		}
	}
	return out, nil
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

// GetCircleSelection 查询用户当前选中的圈子。
// 未选择过、所选圈子已解散或用户已不是有效成员时返回空（circleId=0），由前端回退到圈子列表。
func (s *sTask) GetCircleSelection(ctx context.Context, _ v1.CircleSelectionReq) (*v1.CircleSelectionOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskCircleSelectionTable+" s").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = s.circle_id").
		LeftJoin(consts.TaskCircleMemberTable+" m", "m.circle_id = s.circle_id AND m.user_id = s.user_id").
		Fields("s.circle_id,c.name,m.role,m.id AS member_id").
		Where("s.user_id", userId).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		Where("m.status", 1).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() || record["circle_id"].Uint64() == 0 {
		return &v1.CircleSelectionOutput{}, nil
	}
	return &v1.CircleSelectionOutput{
		CircleId: record["circle_id"].Uint64(),
		Name:     record["name"].String(),
		Role:     record["role"].String(),
		MemberId: record["member_id"].Uint64(),
	}, nil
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

// ensureCurrentCircleTx 登录时确保当前圈子可用：已选择且仍有效则保持不变，
// 未选择或所选圈子已解散/不再是成员时，自动取用户所在的一个有效圈子（取编号最小的）。
func (s *sTask) ensureCurrentCircleTx(ctx context.Context, tx gdb.TX, userId uint64) error {
	selected, err := tx.Model(consts.TaskCircleSelectionTable+" s").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = s.circle_id").
		LeftJoin(consts.TaskCircleMemberTable+" m", "m.circle_id = s.circle_id AND m.user_id = s.user_id").
		Fields("s.circle_id").
		Where("s.user_id", userId).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		Where("m.status", 1).One()
	if err != nil {
		return err
	}
	if !selected.IsEmpty() && selected["circle_id"].Uint64() > 0 {
		return nil
	}
	member, err := tx.Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = m.circle_id").
		Fields("m.circle_id").
		Where("m.user_id", userId).
		Where("m.status", 1).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		OrderAsc("c.id").One()
	if err != nil {
		return err
	}
	if member.IsEmpty() {
		return nil
	}
	return saveCircleSelectionTx(ctx, tx, userId, member["circle_id"].Uint64())
}

// createCircleMember 在事务内创建圈子成员记录并返回成员编号。
func (s *sTask) createCircleMember(ctx context.Context, tx gdb.TX, circleId, userId uint64, role, displayName, gender, avatarUrl, avatarStyle string) (uint64, error) {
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
	// bind_status 必须按 user_id 决定：1=已绑定账号，2=未绑定（user_id=0 的成员档案）。
	bindStatus := 2
	if userId > 0 {
		bindStatus = 1
	}
	id, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).Data(map[string]any{
		"circle_id":    circleId,
		"user_id":      userId,
		"role":         role,
		"display_name": displayName,
		"gender":       gender,
		"avatar_url":   avatarUrl,
		"avatar_style": avatarStyle,
		"bind_status":  bindStatus,
		"status":       1,
		"created_at":   utils.NowUnix(),
	}).InsertAndGetId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}
