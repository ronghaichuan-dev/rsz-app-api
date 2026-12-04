package task

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// CreateReward 创建奖励并保存可兑换成员分配。
func (s *sTask) CreateReward(ctx context.Context, in v1.RewardCreateReq) (*v1.RewardCreateOutput, error) {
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
	if err = validatePhotoAsset(ctx, in.PhotoAssetId, userId, 0, consts.TaskUploadUsageReward); err != nil {
		return nil, err
	}
	var out *v1.RewardCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		rewardId, err := tx.Model(consts.TaskRewardDefinitionTable).Ctx(ctx).Data(map[string]any{
			"circle_id":       in.CircleId,
			"creator_user_id": userId,
			"name":            in.Name,
			"description":     in.Description,
			"icon":            in.Icon,
			"photo_asset_id":  in.PhotoAssetId,
			"cost_stars":      in.CostStars,
			"repeat_rule":     utils.DefaultString(in.RepeatRule, consts.TaskRepeatRuleNone),
			"cooldown_days":   in.CooldownDays,
			"status":          1,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		for _, memberId := range in.MemberIds {
			count, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", memberId).Where("circle_id", in.CircleId).Where("status", 1).Count()
			if err != nil {
				return err
			}
			if count == 0 {
				return gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
			}
			if _, err = tx.Model(consts.TaskRewardAssignmentTable).Ctx(ctx).Data(map[string]any{
				"reward_id": rewardId,
				"member_id": memberId,
			}).Insert(); err != nil {
				return err
			}
		}
		// 通知被分配奖励的成员（排除创建者本人）。
		creatorId, err := currentUserId(ctx)
		if err != nil {
			return err
		}
		for _, assignedMemberId := range in.MemberIds {
			assigned, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", assignedMemberId).Fields("user_id").One()
			if err != nil {
				return err
			}
			assignedUserId := assigned["user_id"].Uint64()
			if assignedUserId == 0 || assignedUserId == creatorId {
				continue
			}
			if err = insertNotification(ctx, tx, assignedUserId, in.CircleId,
				commoni18n.T(ctx, "new reward notice"),
				commoni18n.Tf(ctx, "a new reward was added", in.Name),
				consts.TaskNotifyRewardAdded, utils.Uint64String(uint64(rewardId))); err != nil {
				return err
			}
		}
		out = &v1.RewardCreateOutput{RewardId: uint64(rewardId)}
		return nil
	})
	return out, err
}

// UpdateReward 管理员编辑奖励：更新奖励定义并按入参重建可兑换成员分配。
// 已发生的兑换记录与星星流水不随编辑变更，保持历史账目不变。
func (s *sTask) UpdateReward(ctx context.Context, in v1.RewardUpdateReq) (*v1.RewardUpdateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	reward, err := utils.TaskDB(ctx).Model(consts.TaskRewardDefinitionTable).Ctx(ctx).
		Where("id", in.RewardId).Where("status", 1).Where("deleted_at", 0).One()
	if err != nil {
		return nil, err
	}
	if reward.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "reward not found")
	}
	circleId := reward["circle_id"].Uint64()
	if ok, err := s.isCircleManager(ctx, circleId, userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
	}
	if err = validatePhotoAsset(ctx, in.PhotoAssetId, userId, 0, consts.TaskUploadUsageReward); err != nil {
		return nil, err
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(consts.TaskRewardDefinitionTable).Ctx(ctx).
			Where("id", in.RewardId).Where("status", 1).Where("deleted_at", 0).
			Data(map[string]any{
				"name":           in.Name,
				"description":    in.Description,
				"icon":           in.Icon,
				"photo_asset_id": in.PhotoAssetId,
				"cost_stars":     in.CostStars,
				"repeat_rule":    utils.DefaultString(in.RepeatRule, consts.TaskRepeatRuleNone),
				"cooldown_days":  in.CooldownDays,
			}).Update(); err != nil {
			return err
		}
		// 重建分配关系：编辑时以入参成员列表为准。
		if _, err := tx.Model(consts.TaskRewardAssignmentTable).Ctx(ctx).
			Where("reward_id", in.RewardId).Delete(); err != nil {
			return err
		}
		for _, memberId := range in.MemberIds {
			count, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
				Where("id", memberId).Where("circle_id", circleId).Where("status", 1).Count()
			if err != nil {
				return err
			}
			if count == 0 {
				return gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
			}
			if _, err = tx.Model(consts.TaskRewardAssignmentTable).Ctx(ctx).Data(map[string]any{
				"reward_id": in.RewardId,
				"member_id": memberId,
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.RewardUpdateOutput{RewardId: in.RewardId}, nil
}

// parseDateStartSec 把 yyyy-MM-dd 解析为当天 00:00:00 UTC 的秒级时间戳。
func parseDateStartSec(date string) int64 {
	t, err := time.ParseInLocation(consts.DateLayout, date, time.UTC)
	if err != nil {
		return 0
	}
	return t.Unix()
}

// parseDateEndSec 把 yyyy-MM-dd 解析为当天 23:59:59 UTC 的秒级时间戳。
func parseDateEndSec(date string) int64 {
	t, err := time.ParseInLocation(consts.DateLayout, date, time.UTC)
	if err != nil {
		return 0
	}
	return t.Add(24*time.Hour - time.Second).Unix()
}

// ListRewards 查询圈子奖励列表。
func (s *sTask) ListRewards(ctx context.Context, in v1.RewardListReq) (*v1.RewardListOutput, error) {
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
	model := utils.TaskDB(ctx).Model(consts.TaskRewardDefinitionTable+" r").Ctx(ctx).
		Fields("r.*").
		Where("r.circle_id", in.CircleId).Where("r.status", 1).Where("r.deleted_at", 0)
	if in.MemberId > 0 {
		model = model.LeftJoin(consts.TaskRewardAssignmentTable+" ra", "ra.reward_id = r.id").
			Where("ra.member_id", in.MemberId)
	}
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	records, err := model.OrderDesc("id").Limit(limit).All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.RewardListItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.RewardListItem{
			RewardId:     record["id"].Uint64(),
			Name:         record["name"].String(),
			Description:  record["description"].String(),
			Icon:         record["icon"].String(),
			PhotoAssetId: record["photo_asset_id"].String(),
			PhotoUrl:     resolveUploadedFileUrl(ctx, record["photo_asset_id"].String()),
			CostStars:    record["cost_stars"].Int(),
			RepeatRule:   record["repeat_rule"].String(),
		})
	}
	return &v1.RewardListOutput{List: items}, nil
}

// RedeemReward 兑换奖励，在事务内校验余额和重复周期并扣减星星。
func (s *sTask) RedeemReward(ctx context.Context, in v1.RewardRedeemReq) (*v1.RewardRedeemOutput, error) {
	var out *v1.RewardRedeemOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		reward, err := tx.Model(consts.TaskRewardDefinitionTable).Ctx(ctx).
			Where("id", in.RewardId).Where("status", 1).Where("deleted_at", 0).One()
		if err != nil {
			return err
		}
		if reward.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "reward not found")
		}
		if !s.memberCanRedeemInTx(ctx, tx, in.RewardId, in.MemberId) {
			return gerror.NewCode(gcode.CodeNotAuthorized, "member is not assigned to this reward")
		}
		cost := reward["cost_stars"].Int()
		if err = s.checkRewardCooldownInTx(ctx, tx, reward, in.MemberId); err != nil {
			return err
		}
		// 余额校验交给 changeStarBalanceWithFloor 的原子条件更新，
		// 避免"先读后扣"在并发下超扣。minBalance=0 保证不会扣成负数。
		exchangeId, err := tx.Model(consts.TaskRewardExchangeTable).Ctx(ctx).Data(map[string]any{
			"reward_id":    in.RewardId,
			"member_id":    in.MemberId,
			"cost_stars":   cost,
			"status":       consts.TaskExchangePending,
			"exchanged_at": utils.NowUnix(),
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		balance, err := changeStarBalanceWithFloor(ctx, tx, in.MemberId, -cost, consts.TaskLedgerRewardExchange,
			commoni18n.Tf(ctx, "redeem reward", reward["name"].String()), utils.Uint64String(uint64(exchangeId)), 0)
		if err != nil {
			return err
		}
		if err = s.notifyCircleManagers(ctx, tx, reward["circle_id"].Uint64(),
			commoni18n.T(ctx, "reward redemption notice"),
			commoni18n.Tf(ctx, "member requested redemption", reward["name"].String()),
			consts.TaskNotifyRewardExchanged, utils.Uint64String(uint64(exchangeId))); err != nil {
			return err
		}
		out = &v1.RewardRedeemOutput{ExchangeId: uint64(exchangeId), StarBalance: balance}
		return nil
	})
	return out, err
}

// ListExchanges 查询兑换历史，可按成员、圆圈、状态、日期筛选。
func (s *sTask) ListExchanges(ctx context.Context, in v1.ExchangeListReq) (*v1.ExchangeListOutput, error) {
	model := utils.TaskDB(ctx).Model(consts.TaskRewardExchangeTable+" e").Ctx(ctx).
		LeftJoin(consts.TaskRewardDefinitionTable+" r", "r.id = e.reward_id").
		Fields("e.id AS exchange_id,e.reward_id,r.name AS reward_name,e.member_id,e.cost_stars,e.status,e.exchanged_at")
	if in.MemberId > 0 {
		model = model.Where("e.member_id", in.MemberId)
	}
	if in.CircleId > 0 {
		model = model.Where("r.circle_id", in.CircleId)
	}
	if in.Status != "" {
		model = model.Where("e.status", in.Status)
	}
	if in.StartDate != "" {
		model = model.WhereGTE("e.exchanged_at", parseDateStartSec(in.StartDate))
	}
	if in.EndDate != "" {
		model = model.WhereLTE("e.exchanged_at", parseDateEndSec(in.EndDate))
	}
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	records, err := model.OrderDesc("e.id").Limit(limit).All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.ExchangeListItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.ExchangeListItem{
			ExchangeId:  record["exchange_id"].Uint64(),
			RewardId:    record["reward_id"].Uint64(),
			RewardName:  record["reward_name"].String(),
			MemberId:    record["member_id"].Uint64(),
			CostStars:   record["cost_stars"].Int(),
			Status:      record["status"].String(),
			ExchangedAt: utils.ParseDBTimeSec(record["exchanged_at"]),
		})
	}
	return &v1.ExchangeListOutput{List: items}, nil
}

// HandleExchange 处理兑换兑现状态，撤销时回滚星星。
func (s *sTask) HandleExchange(ctx context.Context, in v1.ExchangeHandleReq) (*v1.ExchangeHandleOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	var out *v1.ExchangeHandleOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		exchange, err := tx.Model(consts.TaskRewardExchangeTable).Ctx(ctx).Where("id", in.ExchangeId).One()
		if err != nil {
			return err
		}
		if exchange.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "exchange not found")
		}
		if exchange["status"].String() != consts.TaskExchangePending {
			return gerror.NewCode(gcode.CodeInvalidParameter, "exchange is already handled")
		}
		reward, err := tx.Model(consts.TaskRewardDefinitionTable).Ctx(ctx).Where("id", exchange["reward_id"]).One()
		if err != nil {
			return err
		}
		if reward.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "reward not found")
		}
		if ok, err := s.isCircleManager(ctx, reward["circle_id"].Uint64(), userId); err != nil || !ok {
			if err != nil {
				return err
			}
			return gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
		}
		if _, err = tx.Model(consts.TaskRewardExchangeTable).Ctx(ctx).Where("id", in.ExchangeId).
			Data(map[string]any{"status": in.Status, "handled_at": utils.NowUnix()}).Update(); err != nil {
			return err
		}
		if in.Status == consts.TaskExchangeCancelled {
			if _, err = changeStarBalance(ctx, tx, exchange["member_id"].Uint64(),
				exchange["cost_stars"].Int(), consts.TaskLedgerAdjustment,
				commoni18n.Tf(ctx, "revert redemption", reward["name"].String()), utils.Uint64String(in.ExchangeId)); err != nil {
				return err
			}
		}
		out = &v1.ExchangeHandleOutput{ExchangeId: in.ExchangeId, Status: in.Status}
		return nil
	})
	return out, err
}

// memberCanRedeemInTx 判断成员是否在奖励的可兑换名单中。
func (s *sTask) memberCanRedeemInTx(ctx context.Context, tx gdb.TX, rewardId, memberId uint64) bool {
	count, err := tx.Model(consts.TaskRewardAssignmentTable).Ctx(ctx).
		Where("reward_id", rewardId).Where("member_id", memberId).Count()
	return err == nil && count > 0
}

// checkRewardCooldownInTx 按重复规则校验成员是否处于兑换冷却期。
func (s *sTask) checkRewardCooldownInTx(ctx context.Context, tx gdb.TX, reward gdb.Record, memberId uint64) error {
	rule := strings.TrimSpace(reward["repeat_rule"].String())
	last, err := tx.Model(consts.TaskRewardExchangeTable).Ctx(ctx).
		Where("reward_id", reward["id"]).Where("member_id", memberId).
		Where("status", consts.TaskExchangeRedeemed).
		OrderDesc("exchanged_at").One()
	if err != nil {
		return err
	}
	if last.IsEmpty() {
		return nil
	}
	cooldown := reward["cooldown_days"].Int()
	if cooldown <= 0 {
		switch rule {
		case consts.TaskRepeatRuleNone:
			return gerror.NewCode(gcode.CodeInvalidParameter, "reward can only be redeemed once")
		case consts.TaskRepeatRuleDay:
			cooldown = 1
		case consts.TaskRepeatRuleWeek:
			cooldown = 7
		case consts.TaskRepeatRuleMonth:
			cooldown = 30
		}
	}
	if cooldown <= 0 {
		return nil
	}
	if time.Since(time.Unix(utils.ParseDBTimeSec(last["exchanged_at"]), 0)) < time.Duration(cooldown)*24*time.Hour {
		return gerror.NewCode(gcode.CodeInvalidParameter, "reward is in cooldown period")
	}
	return nil
}
