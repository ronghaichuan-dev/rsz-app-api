package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// invitationJoinResult 是邀请码加入成功后的结果。
type invitationJoinResult struct {
	CircleId uint64
	MemberId uint64
	Role     string
}

// resolveInvitationJoin 是邀请码加入的统一实现，两条路径（未登录 invite 登录、已登录 join）
// 共用同一套最严校验：
//  1. 邀请码非空、status=1、未过期；
//  2. 关联圈子存在且 status=1；
//  3. 已是该圈子成员则幂等返回，不重复建成员、不覆盖邀请码首次使用记录；
//  4. 绑定指定成员时，成员必须属于该圈子、status=1，且未被其他账号绑定；
//  5. CAS 标记邀请码已用，防止并发重复使用；
//  6. 设为当前圈子。
func (s *sTask) resolveInvitationJoin(ctx context.Context, tx gdb.TX, inviteCode string, userId uint64, displayName string) (*invitationJoinResult, error) {
	code := strings.TrimSpace(inviteCode)
	if code == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "inviteCode is required")
	}
	invite, err := tx.Model(consts.TaskInvitationTable+" i").Ctx(ctx).
		LeftJoin(consts.TaskCircleTable+" c", "c.id = i.circle_id").
		Fields("i.*,c.status AS circle_status,c.owner_user_id").
		Where("i.invite_code", code).
		Where("i.status", 1).
		WhereGT("i.expires_at", utils.NowUnix()).One()
	if err != nil {
		return nil, err
	}
	if invite.IsEmpty() || invite["circle_status"].Int() != 1 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invite code is invalid or expired")
	}
	circleId := invite["circle_id"].Uint64()
	role := invite["invite_role"].String()
	if invite["owner_user_id"].Uint64() == userId {
		if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
			return nil, err
		}
		return &invitationJoinResult{CircleId: circleId, Role: consts.TaskRoleOwner}, nil
	}

	// 已是该圈子成员：幂等返回。
	existing, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("circle_id", circleId).Where("user_id", userId).Where("status", 1).One()
	if err != nil {
		return nil, err
	}
	if !existing.IsEmpty() {
		if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
			return nil, err
		}
		return &invitationJoinResult{
			CircleId: circleId,
			MemberId: existing["id"].Uint64(),
			Role:     existing["role"].String(),
		}, nil
	}

	memberId := uint64(0)
	if bindMemberId := invite["bind_member_id"].Uint64(); bindMemberId > 0 {
		// 绑定指定成员：必须属于该圈子、未删除，且未被其他账号绑定。
		bindRecord, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", bindMemberId).Where("circle_id", circleId).Where("status", 1).One()
		if err != nil {
			return nil, err
		}
		if bindRecord.IsEmpty() {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
		}
		if boundUserId := bindRecord["user_id"].Uint64(); boundUserId != 0 && boundUserId != userId {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "member is already bound")
		}
		if _, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).Where("id", bindMemberId).
			Data(map[string]any{"user_id": userId, "bind_status": 1}).Update(); err != nil {
			return nil, err
		}
		memberId = bindMemberId
		role = bindRecord["role"].String()
	} else {
		if strings.TrimSpace(displayName) == "" {
			displayName = "Member"
		}
		memberId, err = s.createCircleMember(ctx, tx, circleId, userId, role, displayName, "", "", "")
		if err != nil {
			return nil, err
		}
	}

	// CAS 标记邀请码已用：只有第一个使用者成功，防止并发重复使用。
	result, err := tx.Model(consts.TaskInvitationTable).Ctx(ctx).
		Where("id", invite["id"]).Where("status", 1).
		Data(map[string]any{"status": 0, "used_by": userId, "used_at": utils.NowUnix()}).Update()
	if err != nil {
		return nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invite code is invalid or expired")
	}
	if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
		return nil, err
	}
	return &invitationJoinResult{CircleId: circleId, MemberId: memberId, Role: role}, nil
}
