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

// CreateCircle 创建圈子并记录当前用户为所有者，不创建所有者成员记录。
func (s *sTask) CreateCircle(ctx context.Context, in v1.CircleCreateReq) (*v1.CircleCreateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "circle name is required")
	}
	var out *v1.CircleCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 锁定账号行，使同一用户的并发创建按顺序检查名称和配额。
		account, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).
			Fields("id").
			Where("id", userId).
			Where("status", consts.TaskAccountStatusActive).
			Where("deleted_at", 0).LockUpdate().One()
		if err != nil {
			return err
		}
		if account.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotAuthorized, "account not found")
		}

		// 同一用户下名称相同的有效圈子不允许重复创建。
		existing, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).
			Fields("id").
			Where("owner_user_id", userId).
			Where("name", name).
			Where("status", 1).
			Where("deleted_at", 0).One()
		if err != nil {
			return err
		}
		if !existing.IsEmpty() {
			return gerror.NewCode(gcode.CodeInvalidParameter, "circle name already exists")
		}

		// 免费版配额校验（配置开关默认关闭）。
		if quota := utils.GetTaskQuotaConfig(ctx); quota.Enabled {
			count, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).
				Where("owner_user_id", userId).Where("status", 1).Where("deleted_at", 0).Count()
			if err != nil {
				return err
			}
			if int(count) >= quota.MaxCircles {
				return gerror.NewCode(gcode.CodeInvalidParameter, "circle quota exceeded")
			}
		}

		circleId, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).Data(map[string]any{
			"owner_user_id": userId,
			"name":          name,
			"status":        1,
		}).InsertAndGetId()
		if err != nil {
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

// ListCircles 查询当前用户拥有或加入的圈子、头像及角色，并按圈子编号分页。
func (s *sTask) ListCircles(ctx context.Context, in v1.CircleListReq) (*v1.CircleListOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	roleFilter := strings.TrimSpace(in.Role)
	switch roleFilter {
	case "", consts.TaskCircleRoleFilterManaged, consts.TaskRoleOwner, consts.TaskRoleAdministrator, consts.TaskRoleMember:
	default:
		roleFilter = ""
	}
	limit, offset := utils.NormalizePage(in.Limit, in.Offset)
	db := utils.TaskDB(ctx)
	var model *gdb.Model
	var ownerModel, joinedModel *gdb.Model
	if roleFilter == "" || roleFilter == consts.TaskRoleOwner || roleFilter == consts.TaskCircleRoleFilterManaged {
		ownerModel = db.Model(consts.TaskCircleTable).Ctx(ctx).
			Fields("id AS circle_id,name,avatar_url,'"+consts.TaskRoleOwner+"' AS role").
			Where("owner_user_id", userId).
			Where("status", 1).
			Where("deleted_at", 0)
	}
	if roleFilter == "" || roleFilter == consts.TaskRoleAdministrator || roleFilter == consts.TaskRoleMember || roleFilter == consts.TaskCircleRoleFilterManaged {
		joinedModel = db.Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
			LeftJoin(consts.TaskCircleTable+" c", "c.id = m.circle_id").
			Fields("c.id AS circle_id,c.name,c.avatar_url,m.role").
			Where("m.user_id", userId).
			Where("m.status", 1).
			Where("m.deleted_at", 0).
			Where("c.status", 1).
			Where("c.deleted_at", 0)
		switch roleFilter {
		case consts.TaskRoleAdministrator, consts.TaskRoleMember:
			joinedModel = joinedModel.Where("m.role", roleFilter)
		case consts.TaskCircleRoleFilterManaged:
			joinedModel = joinedModel.Where("m.role", consts.TaskRoleAdministrator)
		default:
			joinedModel = joinedModel.WhereNot("m.role", consts.TaskRoleOwner)
		}
	}
	switch {
	case ownerModel != nil && joinedModel != nil:
		model = db.Ctx(ctx).UnionAll(ownerModel, joinedModel)
	case ownerModel != nil:
		model = ownerModel
	default:
		model = joinedModel
	}
	records, err := model.OrderAsc("circle_id").Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	records, hasMore, nextOffset := utils.PageSlice(records, limit, offset)
	out := &v1.CircleListOutput{
		List:       make([]v1.CircleListItem, 0, len(records)),
		Managed:    make([]v1.CircleListItem, 0),
		Joined:     make([]v1.CircleListItem, 0),
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}
	for _, record := range records {
		item := v1.CircleListItem{
			CircleId:  record["circle_id"].Uint64(),
			Name:      record["name"].String(),
			AvatarUrl: record["avatar_url"].String(),
			Role:      record["role"].String(),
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

// SelectCircle 选择当前圈子，校验用户是所有者或有效成员。
func (s *sTask) SelectCircle(ctx context.Context, in v1.CircleSelectReq) (*v1.CircleSelectOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	isMember, err := s.isCircleMember(ctx, in.CircleId, userId)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	if err = saveCircleSelection(ctx, utils.TaskDB(ctx), userId, in.CircleId); err != nil {
		return nil, err
	}
	return &v1.CircleSelectOutput{CircleId: in.CircleId}, nil
}

// GetCircleSelection 查询用户当前选中的圈子及其头像。
// 未选择过、所选圈子已解散或用户已不是所有者及有效成员时返回空（circleId=0），由前端回退到圈子列表。
func (s *sTask) GetCircleSelection(ctx context.Context, _ v1.CircleSelectionReq) (*v1.CircleSelectionOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	// 关闭左连接表的自动软删除过滤，避免无成员记录的所有者被 m.deleted_at=0 过滤掉。
	record, err := utils.TaskDB(ctx).Model(consts.TaskCircleSelectionTable+" s").Unscoped().Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = s.circle_id").
		LeftJoin(consts.TaskCircleMemberTable+" m", "m.circle_id = s.circle_id AND m.user_id = s.user_id").
		Fields("s.circle_id,c.name,c.avatar_url,m.role,m.id AS member_id,c.owner_user_id").
		Where("s.user_id", userId).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		Where("(c.owner_user_id = s.user_id OR (m.status = 1 AND m.deleted_at = 0))").One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() || record["circle_id"].Uint64() == 0 {
		return &v1.CircleSelectionOutput{}, nil
	}
	role := record["role"].String()
	memberId := record["member_id"].Uint64()
	if record["owner_user_id"].Uint64() == userId {
		role = consts.TaskRoleOwner
		memberId = 0
	}
	return &v1.CircleSelectionOutput{
		CircleId:  record["circle_id"].Uint64(),
		Name:      record["name"].String(),
		AvatarUrl: record["avatar_url"].String(),
		Role:      role,
		MemberId:  memberId,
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
// 未选择或所选圈子已解散/用户不再有权访问时，自动取用户拥有或加入的有效圈子（取编号最小的）。
func (s *sTask) ensureCurrentCircleTx(ctx context.Context, tx gdb.TX, userId uint64) error {
	// 关闭左连接表的自动软删除过滤，避免无成员记录的所有者被 m.deleted_at=0 过滤掉。
	selected, err := tx.Model(consts.TaskCircleSelectionTable+" s").Unscoped().Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = s.circle_id").
		LeftJoin(consts.TaskCircleMemberTable+" m", "m.circle_id = s.circle_id AND m.user_id = s.user_id").
		Fields("s.circle_id").
		Where("s.user_id", userId).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		Where("(c.owner_user_id = s.user_id OR (m.status = 1 AND m.deleted_at = 0))").One()
	if err != nil {
		return err
	}
	if !selected.IsEmpty() && selected["circle_id"].Uint64() > 0 {
		return nil
	}
	ownerCircle, err := tx.Model(consts.TaskCircleTable).Ctx(ctx).
		Fields("id AS circle_id").
		Where("owner_user_id", userId).
		Where("status", 1).
		Where("deleted_at", 0).
		OrderAsc("id").One()
	if err != nil {
		return err
	}
	memberCircle, err := tx.Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = m.circle_id").
		Fields("m.circle_id").
		Where("m.user_id", userId).
		Where("m.status", 1).
		Where("m.deleted_at", 0).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		OrderAsc("c.id").One()
	if err != nil {
		return err
	}
	if ownerCircle.IsEmpty() && memberCircle.IsEmpty() {
		return nil
	}
	circleId := uint64(0)
	if !ownerCircle.IsEmpty() {
		circleId = ownerCircle["circle_id"].Uint64()
	}
	if !memberCircle.IsEmpty() && (circleId == 0 || memberCircle["circle_id"].Uint64() < circleId) {
		circleId = memberCircle["circle_id"].Uint64()
	}
	return saveCircleSelectionTx(ctx, tx, userId, circleId)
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
	avatarUrl, err := checkImageURL(ctx, tx, avatarUrl)
	if err != nil {
		return 0, err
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
