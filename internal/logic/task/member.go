package task

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// ListMembers 查询圈子成员列表，历史所有者成员记录的展示资料实时读取账号表。
func (s *sTask) ListMembers(ctx context.Context, req *v1.MemberListReq) (*v1.MemberListOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if ok, err := s.isCircleMember(ctx, req.CircleId, userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	owner, err := memberListOwnerProfile(ctx, req.CircleId)
	if err != nil {
		return nil, err
	}
	// 一次 JOIN 取出余额，避免按成员逐个查询（member_id 在余额表上有唯一索引，不会产生重复行）。
	model := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Unscoped().Ctx(ctx).
		LeftJoin(consts.TaskAccountTable+" a", "a.id = m.user_id AND a.deleted_at = 0").
		LeftJoin(consts.TaskStarBalanceTable+" b", "b.member_id = m.id").
		Fields("m.id AS member_id,"+memberCurrentProfileFields()+",m.gender,m.role,m.bind_status,COALESCE(b.balance,0) AS star_balance").
		Where("m.circle_id", req.CircleId).
		Where("m.status", 1).
		Where("m.deleted_at", 0)
	if len(req.Role) > 0 {
		model = model.WhereIn("m.role", req.Role)
	}
	limit, offset := utils.NormalizePage(req.Limit, req.Offset)
	records, err := model.OrderAsc("m.id").Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	records, hasMore, nextOffset := utils.PageSlice(records, limit, offset)
	out := &v1.MemberListOutput{
		Owner:      owner,
		List:       make([]v1.MemberListItem, 0, len(records)),
		Managed:    make([]v1.MemberListItem, 0),
		Members:    make([]v1.MemberListItem, 0),
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}
	for _, record := range records {
		item := v1.MemberListItem{
			MemberId:    record["member_id"].Uint64(),
			DisplayName: record["display_name"].String(),
			Gender:      record["gender"].String(),
			Role:        record["role"].String(),
			AvatarUrl:   record["avatar_url"].String(),
			AvatarStyle: record["avatar_style"].String(),
			BindStatus:  record["bind_status"].Int(),
			StarBalance: record["star_balance"].Int(),
		}
		out.List = append(out.List, item)
		if item.Role == consts.TaskRoleOwner || item.Role == consts.TaskRoleAdministrator {
			out.Managed = append(out.Managed, item)
		} else if item.Role == consts.TaskRoleMember {
			out.Members = append(out.Members, item)
		}
	}
	return out, nil
}

// memberListOwnerProfile 读取圈子创建者账号当前资料，并兼容历史 owner 成员档案。
func memberListOwnerProfile(ctx context.Context, circleId uint64) (v1.MemberOwnerProfile, error) {
	ownerRole := "'" + consts.TaskRoleOwner + "'"
	record, err := utils.TaskDB(ctx).Model(consts.TaskCircleTable+" c").Unscoped().Ctx(ctx).
		LeftJoin(consts.TaskAccountTable+" a", "a.id = c.owner_user_id AND a.deleted_at = 0").
		LeftJoin(consts.TaskCircleMemberTable+" m", "m.circle_id = c.id AND m.user_id = c.owner_user_id AND m.role = "+ownerRole+" AND m.status = 1 AND m.deleted_at = 0").
		Fields("CASE WHEN a.id IS NOT NULL THEN a.display_name ELSE COALESCE(m.display_name,'') END AS display_name,"+
			"CASE WHEN a.id IS NOT NULL THEN a.avatar_url ELSE COALESCE(m.avatar_url,'') END AS avatar_url,"+
			"CASE WHEN a.id IS NOT NULL THEN a.avatar_style ELSE COALESCE(m.avatar_style,'') END AS avatar_style").
		Where("c.id", circleId).
		Where("c.status", 1).
		Where("c.deleted_at", 0).
		One()
	if err != nil {
		return v1.MemberOwnerProfile{}, err
	}
	if record.IsEmpty() {
		return v1.MemberOwnerProfile{}, gerror.NewCode(gcode.CodeNotFound, "circle not found")
	}
	return v1.MemberOwnerProfile{
		DisplayName: record["display_name"].String(),
		AvatarUrl:   record["avatar_url"].String(),
		AvatarStyle: record["avatar_style"].String(),
	}, nil
}

// GetMemberDetail 查询圈子内成员详情，仅圈子有效成员可查看，历史所有者资料实时读取账号表。
// 目标成员必须属于该圈子且仍有效，否则返回 404。
func (s *sTask) GetMemberDetail(ctx context.Context, in v1.MemberDetailReq) (*v1.MemberDetailOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if ok, err := s.isCircleMember(ctx, in.CircleId, userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Unscoped().Ctx(ctx).
		LeftJoin(consts.TaskAccountTable+" a", "a.id = m.user_id AND a.deleted_at = 0").
		LeftJoin(consts.TaskStarBalanceTable+" b", "b.member_id = m.id").
		Fields(memberCurrentProfileFields()+",m.gender,COALESCE(b.balance,0) AS star_balance").
		Where("m.id", in.MemberId).
		Where("m.circle_id", in.CircleId).
		Where("m.status", 1).
		Where("m.deleted_at", 0).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "member not found in circle")
	}
	return &v1.MemberDetailOutput{
		DisplayName: record["display_name"].String(),
		AvatarUrl:   record["avatar_url"].String(),
		AvatarStyle: record["avatar_style"].String(),
		StarBalance: record["star_balance"].Int(),
		Gender:      record["gender"].String(),
	}, nil
}

// memberCurrentProfileFields 为所有者返回账号当前资料，其他角色继续返回圈内资料。
func memberCurrentProfileFields() string {
	ownerRole := "'" + consts.TaskRoleOwner + "'"
	return "CASE WHEN m.role = " + ownerRole + " AND a.id IS NOT NULL THEN a.display_name ELSE m.display_name END AS display_name," +
		"CASE WHEN m.role = " + ownerRole + " AND a.id IS NOT NULL THEN a.avatar_url ELSE m.avatar_url END AS avatar_url," +
		"CASE WHEN m.role = " + ownerRole + " AND a.id IS NOT NULL THEN a.avatar_style ELSE m.avatar_style END AS avatar_style"
}

// CreateMember 添加圈子成员，仅管理员或所有者可操作。
func (s *sTask) CreateMember(ctx context.Context, in v1.MemberCreateReq) (*v1.MemberCreateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if ok, err := s.isCircleManager(ctx, in.CircleId, userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
	}
	// 免费版配额校验（配置开关默认关闭）。
	if quota := utils.GetTaskQuotaConfig(ctx); quota.Enabled {
		count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("circle_id", in.CircleId).Where("status", 1).Count()
		if err != nil {
			return nil, err
		}
		if int(count) >= quota.MaxMembers {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "member quota exceeded")
		}
	}
	var out *v1.MemberCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		memberId, err := s.createCircleMember(ctx, tx, in.CircleId, 0, in.Role, in.DisplayName, in.Gender, in.AvatarUrl, in.AvatarStyle)
		if err != nil {
			return err
		}
		out = &v1.MemberCreateOutput{MemberId: memberId}
		return nil
	})
	return out, err
}

// CreateInvitation 创建邀请码，仅管理员或所有者可操作。
func (s *sTask) CreateInvitation(ctx context.Context, in v1.InvitationCreateReq) (*v1.InvitationCreateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if ok, err := s.isCircleManager(ctx, in.CircleId, userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
	}
	if in.MemberId > 0 {
		count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", in.MemberId).Where("circle_id", in.CircleId).Where("status", 1).Count()
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
		}
	}
	code, err := utils.GenerateTaskInviteCode()
	if err != nil {
		return nil, err
	}
	expiresAt := utils.NowUTC().Add(72 * time.Hour)
	_, err = utils.TaskDB(ctx).Model(consts.TaskInvitationTable).Ctx(ctx).Data(map[string]any{
		"circle_id":       in.CircleId,
		"inviter_user_id": userId,
		"invite_code":     code,
		"invite_role":     in.InviteRole,
		"bind_member_id":  in.MemberId,
		"expires_at":      expiresAt.Unix(),
		"status":          1,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &v1.InvitationCreateOutput{InviteCode: code, ExpiresAt: expiresAt.Unix()}, nil
}

// PreviewInvitation 预览邀请码对应的圈子信息。
func (s *sTask) PreviewInvitation(ctx context.Context, inviteCode string) (*v1.InvitationPreviewOutput, error) {
	code := strings.TrimSpace(inviteCode)
	record, err := utils.TaskDB(ctx).Model(consts.TaskInvitationTable+" i").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = i.circle_id").
		Fields("c.id AS circle_id,c.name AS circle_name,c.status AS circle_status,i.invite_role").
		Where("i.invite_code", code).
		Where("i.status", 1).
		WhereGT("i.expires_at", utils.NowUnix()).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() || record["circle_status"].Int() != 1 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invite code is invalid or expired")
	}
	return &v1.InvitationPreviewOutput{
		CircleId:   record["circle_id"].Uint64(),
		CircleName: record["circle_name"].String(),
		InviteRole: record["invite_role"].String(),
	}, nil
}

// JoinInvitation 使用邀请码加入圈子（已登录用户），成员重新绑定时同步当前会话对应的账号设备。
// 与未登录 invite 登录路径共用 resolveInvitationJoin，保持同一套最严校验。
func (s *sTask) JoinInvitation(ctx context.Context, in v1.InvitationJoinReq) (*v1.InvitationJoinOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	var out *v1.InvitationJoinOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		account, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).Where("id", userId).One()
		if err != nil {
			return err
		}
		displayName := ""
		if !account.IsEmpty() {
			displayName = account["display_name"].String()
		}
		joined, err := s.resolveInvitationJoin(ctx, tx, in.InviteCode, userId, displayName)
		if err != nil {
			return err
		}
		if joined.MemberRebound {
			deviceId, tokenHash, err := currentSessionDeviceId(ctx, tx, userId)
			if err != nil {
				return err
			}
			account, err := tx.Model(consts.TaskAccountTable).Ctx(ctx).
				Where("id", userId).
				Where("status", consts.TaskAccountStatusActive).
				Where("deleted_at", 0).LockUpdate().One()
			if err != nil {
				return err
			}
			if account.IsEmpty() {
				return gerror.NewCode(gcode.CodeNotAuthorized, "account is not active")
			}
			if account["device_id"].String() != deviceId {
				if err = transferAccountDeviceTx(ctx, tx, account, deviceId, tokenHash); err != nil {
					return err
				}
			}
		}
		out = &v1.InvitationJoinOutput{CircleId: joined.CircleId, MemberId: joined.MemberId, Role: joined.Role}
		return nil
	})
	return out, err
}

// UpdateMember 更新成员在圈子内的展示资料（名称/头像/虚拟形象）。
// 成员本人可改自己；owner/管理员可改管辖范围内的成员。
func (s *sTask) UpdateMember(ctx context.Context, in v1.MemberUpdateReq) (*v1.MemberUpdateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	target, err := s.activeCircleMember(ctx, in.CircleId, in.MemberId)
	if err != nil {
		return nil, err
	}
	if target["user_id"].Uint64() != userId {
		actorRole, err := s.circleMemberRole(ctx, in.CircleId, userId)
		if err != nil {
			return nil, err
		}
		if actorRole != consts.TaskRoleOwner && actorRole != consts.TaskRoleAdministrator {
			return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
		}
		if target["role"].String() == consts.TaskRoleOwner {
			return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle owner profile cannot be edited by others")
		}
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		avatar, err := checkImageURL(ctx, tx, in.AvatarUrl)
		if err != nil {
			return err
		}
		_, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", in.MemberId).Where("circle_id", in.CircleId).Where("status", 1).
			Data(map[string]any{
				"display_name": in.DisplayName,
				"gender":       in.Gender,
				"avatar_url":   avatar,
				"avatar_style": in.AvatarStyle,
			}).Update()
		return err
	})
	if err != nil {
		return nil, err
	}
	return &v1.MemberUpdateOutput{MemberId: in.MemberId}, nil
}

// DeleteMember 移除成员。
// owner 可移除管理员和普通成员（不可移除自己）；管理员仅可移除普通成员；不可移除 owner。
func (s *sTask) DeleteMember(ctx context.Context, in v1.MemberDeleteReq) (*v1.MemberDeleteOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	actorRole, err := s.circleMemberRole(ctx, in.CircleId, userId)
	if err != nil {
		return nil, err
	}
	if actorRole != consts.TaskRoleOwner && actorRole != consts.TaskRoleAdministrator {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
	}
	target, err := s.activeCircleMember(ctx, in.CircleId, in.MemberId)
	if err != nil {
		return nil, err
	}
	targetRole := target["role"].String()
	if targetRole == consts.TaskRoleOwner {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle owner cannot be removed")
	}
	// 先判角色权限，再判是否本人，保证越权尝试返回准确的权限错误。
	if actorRole == consts.TaskRoleAdministrator && targetRole != consts.TaskRoleMember {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "administrator can only remove members")
	}
	if target["user_id"].Uint64() == userId {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "use leave to exit the circle")
	}
	result, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("id", in.MemberId).Where("circle_id", in.CircleId).Where("status", 1).
		Data(map[string]any{"status": 0, "deleted_at": utils.NowUnix()}).Update()
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, gerror.NewCode(gcode.CodeNotFound, "member not found in circle")
	}
	// 若被移除成员当前选中的是该圈子，清空其选择。
	if targetUserId := target["user_id"].Uint64(); targetUserId > 0 {
		if _, err = utils.TaskDB(ctx).Model(consts.TaskCircleSelectionTable).Ctx(ctx).
			Where("user_id", targetUserId).Where("circle_id", in.CircleId).Delete(); err != nil {
			return nil, err
		}
	}
	return &v1.MemberDeleteOutput{MemberId: in.MemberId}, nil
}

// activeCircleMember 查询圈子内有效成员。
func (s *sTask) activeCircleMember(ctx context.Context, circleId, memberId uint64) (gdb.Record, error) {
	record, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("id", memberId).Where("circle_id", circleId).Where("status", 1).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "member not found in circle")
	}
	return record, nil
}

// isCircleMember 判断用户是否为圈子所有者或有效成员。
func (s *sTask) isCircleMember(ctx context.Context, circleId, userId uint64) (bool, error) {
	role, err := s.circleMemberRole(ctx, circleId, userId)
	return role != "", err
}

// isCircleManager 判断用户是否为圈子所有者或管理员。
func (s *sTask) isCircleManager(ctx context.Context, circleId, userId uint64) (bool, error) {
	role, err := s.circleMemberRole(ctx, circleId, userId)
	return role == consts.TaskRoleOwner || role == consts.TaskRoleAdministrator, err
}
