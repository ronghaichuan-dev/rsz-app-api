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

// ListMembers 查询圈子成员列表。
func (s *sTask) ListMembers(ctx context.Context, circleId uint64) (*v1.MemberListOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if ok, err := s.isCircleMember(ctx, circleId, userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	records, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("circle_id", circleId).
		Where("status", 1).
		WhereNull("deleted_at").
		OrderAsc("id").All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.MemberListItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.MemberListItem{
			MemberId:    record["id"].Uint64(),
			DisplayName: record["display_name"].String(),
			Role:        record["role"].String(),
			AvatarUrl:   record["avatar_url"].String(),
			AvatarStyle: record["avatar_style"].String(),
			BindStatus:  record["bind_status"].Int(),
		})
	}
	return &v1.MemberListOutput{List: items}, nil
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
	var out *v1.MemberCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		memberId, err := s.createCircleMember(ctx, tx, in.CircleId, 0, in.Role, in.DisplayName, in.AvatarUrl, in.AvatarStyle)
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
		"expires_at":      expiresAt,
		"status":          1,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &v1.InvitationCreateOutput{InviteCode: code, ExpiresAtMs: expiresAt.UnixMilli()}, nil
}

// PreviewInvitation 预览邀请码对应的圈子信息。
func (s *sTask) PreviewInvitation(ctx context.Context, inviteCode string) (*v1.InvitationPreviewOutput, error) {
	code := strings.TrimSpace(inviteCode)
	record, err := utils.TaskDB(ctx).Model(consts.TaskInvitationTable+" i").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = i.circle_id").
		Fields("c.id AS circle_id,c.name AS circle_name,i.invite_role").
		Where("i.invite_code", code).
		Where("i.status", 1).
		WhereGT("i.expires_at", utils.NowUTC()).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invite code is invalid or expired")
	}
	return &v1.InvitationPreviewOutput{
		CircleId:   record["circle_id"].Uint64(),
		CircleName: record["circle_name"].String(),
		InviteRole: record["invite_role"].String(),
	}, nil
}

// isCircleMember 判断用户是否为圈子有效成员。
func (s *sTask) isCircleMember(ctx context.Context, circleId, userId uint64) (bool, error) {
	count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("circle_id", circleId).
		Where("user_id", userId).
		Where("status", 1).Count()
	return err == nil && count > 0, err
}

// isCircleManager 判断用户是否为圈子所有者或管理员。
func (s *sTask) isCircleManager(ctx context.Context, circleId, userId uint64) (bool, error) {
	count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("circle_id", circleId).
		Where("user_id", userId).
		WhereIn("role", []string{consts.TaskRoleOwner, consts.TaskRoleAdministrator}).
		Where("status", 1).Count()
	return err == nil && count > 0, err
}
