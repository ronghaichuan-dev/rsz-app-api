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
	CircleId      uint64
	MemberId      uint64
	Role          string
	MemberRebound bool
}

// resolveInvitationJoin 是邀请码加入的统一实现，两条路径（未登录 invite 登录、已登录 join）
// 共用同一套最严校验：
//  1. 邀请码非空、status=1、未过期；
//  2. 关联圈子存在且 status=1；
//  3. 已是该圈子成员时默认幂等返回；邀请码明确绑定到另一成员档案时切换绑定；
//  4. 绑定指定成员时，成员必须属于该圈子、status=1，且未被其他账号绑定；
//  5. CAS 标记邀请码已用，防止并发重复使用；
//  6. 设为当前圈子，并返回是否发生成员重新绑定供调用方同步账号设备。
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
		if invite["bind_member_id"].Uint64() > 0 {
			target, queryErr := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", invite["bind_member_id"]).
				Where("circle_id", circleId).
				Where("user_id", userId).
				Where("status", 1).One()
			if queryErr != nil {
				return nil, queryErr
			}
			if !target.IsEmpty() {
				if err = consumeInvitationTx(ctx, tx, invite, userId); err != nil {
					return nil, err
				}
			}
		}
		if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
			return nil, err
		}
		return &invitationJoinResult{CircleId: circleId, Role: consts.TaskRoleOwner}, nil
	}

	// 已是该圈子成员时，只有明确指向另一成员档案的邀请码才切换绑定。
	existing, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("circle_id", circleId).Where("user_id", userId).Where("status", 1).LockUpdate().One()
	if err != nil {
		return nil, err
	}
	if !existing.IsEmpty() {
		bindMemberId := invite["bind_member_id"].Uint64()
		if bindMemberId > 0 && bindMemberId != existing["id"].Uint64() && existing["role"].String() != consts.TaskRoleOwner {
			bindRecord, queryErr := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", bindMemberId).Where("circle_id", circleId).Where("status", 1).LockUpdate().One()
			if queryErr != nil {
				return nil, queryErr
			}
			if bindRecord.IsEmpty() {
				return nil, gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
			}
			if boundUserId := bindRecord["user_id"].Uint64(); boundUserId != 0 && boundUserId != userId {
				return nil, gerror.NewCode(gcode.CodeInvalidParameter, "member is already bound")
			}
			if _, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", existing["id"]).Where("user_id", userId).
				Data(map[string]any{"user_id": 0, "bind_status": 2}).Update(); err != nil {
				return nil, err
			}
			if _, err = tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", bindMemberId).
				Data(map[string]any{"user_id": userId, "bind_status": 1}).Update(); err != nil {
				return nil, err
			}
			if err = consumeInvitationTx(ctx, tx, invite, userId); err != nil {
				return nil, err
			}
			if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
				return nil, err
			}
			return &invitationJoinResult{CircleId: circleId, MemberId: bindMemberId, Role: bindRecord["role"].String(), MemberRebound: true}, nil
		}
		if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
			return nil, err
		}
		if bindMemberId == existing["id"].Uint64() {
			if err = consumeInvitationTx(ctx, tx, invite, userId); err != nil {
				return nil, err
			}
		}
		return &invitationJoinResult{
			CircleId: circleId,
			MemberId: existing["id"].Uint64(),
			Role:     existing["role"].String(),
		}, nil
	}

	memberId := uint64(0)
	memberRebound := false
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
		memberRebound = true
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

	if err = consumeInvitationTx(ctx, tx, invite, userId); err != nil {
		return nil, err
	}
	if err = saveCircleSelectionTx(ctx, tx, userId, circleId); err != nil {
		return nil, err
	}
	return &invitationJoinResult{CircleId: circleId, MemberId: memberId, Role: role, MemberRebound: memberRebound}, nil
}

// consumeInvitationTx 以状态条件原子消费邀请码，防止并发重复绑定。
func consumeInvitationTx(ctx context.Context, tx gdb.TX, invite gdb.Record, userId uint64) error {
	result, err := tx.Model(consts.TaskInvitationTable).Ctx(ctx).
		Where("id", invite["id"]).Where("status", 1).
		Data(map[string]any{"status": 0, "used_by": userId, "used_at": utils.NowUnix()}).Update()
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return gerror.NewCode(gcode.CodeInvalidParameter, "invite code is invalid or expired")
	}
	return nil
}
