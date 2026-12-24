package task

import (
	"context"
	"sort"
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
	var out *v1.RewardCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		photoAssetId, err := validatePhotoAsset(ctx, tx, in.PhotoAssetId, userId, 0, consts.TaskUploadUsageReward)
		if err != nil {
			return err
		}
		rewardId, err := tx.Model(consts.TaskRewardDefinitionTable).Ctx(ctx).Data(map[string]any{
			"circle_id":       in.CircleId,
			"creator_user_id": userId,
			"name":            in.Name,
			"description":     in.Description,
			"icon":            in.Icon,
			"photo_asset_id":  photoAssetId,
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
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		photoAssetId, err := validatePhotoAsset(ctx, tx, in.PhotoAssetId, userId, 0, consts.TaskUploadUsageReward)
		if err != nil {
			return err
		}
		if _, err := tx.Model(consts.TaskRewardDefinitionTable).Ctx(ctx).
			Where("id", in.RewardId).Where("status", 1).Where("deleted_at", 0).
			Data(map[string]any{
				"name":           in.Name,
				"description":    in.Description,
				"icon":           in.Icon,
				"photo_asset_id": photoAssetId,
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

// ListRewards 查询圈子奖励列表，分配名单只包含圈内有效成员。
// 传入 memberId 时，只返回分配给该有效成员的奖励，并回传兑换状态与下次可兑换时间。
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
		Fields("r.id,r.name,r.description,r.icon,r.photo_asset_id,r.cost_stars,r.repeat_rule,r.cooldown_days").
		Where("r.circle_id", in.CircleId).Where("r.status", 1).Where("r.deleted_at", 0)
	if in.MemberId > 0 {
		model = model.InnerJoin(consts.TaskRewardAssignmentTable+" ra", "ra.reward_id = r.id").
			InnerJoin(consts.TaskCircleMemberTable+" m", "m.id = ra.member_id AND m.circle_id = r.circle_id").
			Where("ra.member_id", in.MemberId).Where("m.status", 1).Where("m.deleted_at", 0)
	}
	limit, offset := utils.NormalizePage(in.Limit, in.Offset)
	records, err := model.OrderDesc("r.id").Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	records, hasMore, nextOffset := utils.PageSlice(records, limit, offset)
	rewardIds := make([]uint64, 0, len(records))
	for _, record := range records {
		rewardIds = append(rewardIds, record["id"].Uint64())
	}

	// 批量读取分配名单，仅保留同一圈子内正常且未删除的成员。
	assignedMembers := make(map[uint64]map[uint64]bool, len(rewardIds))
	if len(rewardIds) > 0 {
		rows, err := utils.TaskDB(ctx).Model(consts.TaskRewardAssignmentTable+" ra").Ctx(ctx).
			InnerJoin(consts.TaskCircleMemberTable+" m", "m.id = ra.member_id").
			Fields("ra.reward_id,ra.member_id").WhereIn("ra.reward_id", rewardIds).
			Where("m.circle_id", in.CircleId).Where("m.status", 1).Where("m.deleted_at", 0).All()
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			rewardId := row["reward_id"].Uint64()
			if assignedMembers[rewardId] == nil {
				assignedMembers[rewardId] = make(map[uint64]bool)
			}
			assignedMembers[rewardId][row["member_id"].Uint64()] = true
		}
	}

	// 批量读取该成员每个奖励最近一次有效兑换时间。
	lastRedeemed := make(map[uint64]int64, len(rewardIds))
	balance := 0
	if in.MemberId > 0 && len(rewardIds) > 0 {
		rows, err := utils.TaskDB(ctx).Model(consts.TaskRewardExchangeTable).Ctx(ctx).
			Fields("reward_id,MAX(exchanged_at) AS last_exchanged_at").
			WhereIn("reward_id", rewardIds).
			Where("member_id", in.MemberId).
			Where("status", consts.TaskExchangeRedeemed).
			Group("reward_id").All()
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			lastRedeemed[row["reward_id"].Uint64()] = utils.ParseDBTimeSec(row["last_exchanged_at"])
		}
		balanceRecord, err := utils.TaskDB(ctx).Model(consts.TaskStarBalanceTable).Ctx(ctx).
			Fields("balance").Where("member_id", in.MemberId).One()
		if err != nil {
			return nil, err
		}
		if !balanceRecord.IsEmpty() {
			balance = balanceRecord["balance"].Int()
		}
	}

	now := utils.NowUnix()
	items := make([]v1.RewardListItem, 0, len(records))
	for _, record := range records {
		rewardId := record["id"].Uint64()
		memberIds := make([]uint64, 0, len(assignedMembers[rewardId]))
		for memberId := range assignedMembers[rewardId] {
			memberIds = append(memberIds, memberId)
		}
		sort.Slice(memberIds, func(i, j int) bool { return memberIds[i] < memberIds[j] })
		redeemStatus, redeemable, nextAvailableAt := rewardRedeemState(
			record, in.MemberId, assignedMembers[rewardId], lastRedeemed[rewardId], balance, now)
		items = append(items, v1.RewardListItem{
			RewardId:        rewardId,
			Name:            record["name"].String(),
			Description:     record["description"].String(),
			Icon:            record["icon"].String(),
			PhotoAssetId:    record["photo_asset_id"].String(),
			PhotoUrl:        resolveUploadedFileUrl(ctx, record["photo_asset_id"].String()),
			CostStars:       record["cost_stars"].Int(),
			RepeatRule:      record["repeat_rule"].String(),
			CooldownDays:    record["cooldown_days"].Int(),
			MemberIds:       memberIds,
			Redeemable:      redeemable,
			RedeemStatus:    redeemStatus,
			NextAvailableAt: nextAvailableAt,
		})
	}
	return &v1.RewardListOutput{List: items, HasMore: hasMore, NextOffset: nextOffset}, nil
}

// rewardRedeemState 按与兑换接口完全相同的冷却规则计算列表回显状态。
// nextAvailableAt 为 UTC Unix 秒；0 表示无需等待（需结合 redeemStatus 判断）。
func rewardRedeemState(reward gdb.Record, memberId uint64, assigned map[uint64]bool,
	lastRedeemed int64, balance int, now int64) (status string, redeemable bool, nextAvailableAt int64) {
	if memberId == 0 {
		return "", false, 0
	}
	if !assigned[memberId] {
		return consts.TaskRedeemNotAssigned, false, 0
	}
	cooldownSeconds, onceOnly := rewardCooldownSeconds(reward)
	if onceOnly && lastRedeemed > 0 {
		return consts.TaskRedeemExchangedOut, false, 0
	}
	if cooldownSeconds > 0 && lastRedeemed > 0 {
		if next := lastRedeemed + int64(cooldownSeconds); next > now {
			return consts.TaskRedeemCooldown, false, next
		}
	}
	if balance < reward["cost_stars"].Int() {
		return consts.TaskRedeemInsufficientStars, false, 0
	}
	return consts.TaskRedeemAvailable, true, 0
}

// rewardCooldownSeconds 返回冷却秒数；onceOnly=true 表示该规则下最多兑换一次。
// cooldownDays>0 时优先使用自定义天数，否则 day/week/month 分别按 1/7/30 天。
func rewardCooldownSeconds(reward gdb.Record) (seconds int, onceOnly bool) {
	if days := reward["cooldown_days"].Int(); days > 0 {
		return days * 86400, false
	}
	switch strings.TrimSpace(reward["repeat_rule"].String()) {
	case consts.TaskRepeatRuleNone:
		return 0, true
	case consts.TaskRepeatRuleDay:
		return 86400, false
	case consts.TaskRepeatRuleWeek:
		return 7 * 86400, false
	case consts.TaskRepeatRuleMonth:
		return 30 * 86400, false
	default:
		return 0, false
	}
}

// DeleteReward 管理员删除奖励：CAS 软删定义，保留兑换记录与星星流水。
// 待兑现记录仍可通过兑换状态接口处理；重复删除返回 404。
func (s *sTask) DeleteReward(ctx context.Context, in v1.RewardDeleteReq) (*v1.RewardDeleteOutput, error) {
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
	if ok, err := s.isCircleManager(ctx, reward["circle_id"].Uint64(), userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
	}
	result, err := utils.TaskDB(ctx).Model(consts.TaskRewardDefinitionTable).Ctx(ctx).
		Where("id", in.RewardId).Where("status", 1).Where("deleted_at", 0).
		Data(map[string]any{"status": 0, "deleted_at": utils.NowUnix()}).Update()
	if err != nil {
		return nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, gerror.NewCode(gcode.CodeNotFound, "reward not found")
	}
	return &v1.RewardDeleteOutput{RewardId: in.RewardId}, nil
}

// RedeemReward 扣减星星并在同一事务内直接兑现奖励，使用幂等键重放首次成功结果。
func (s *sTask) RedeemReward(ctx context.Context, in v1.RewardRedeemReq) (*v1.RewardRedeemOutput, error) {
	key := in.IdempotencyKey
	in.IdempotencyKey = ""
	return runTaskWrite(ctx, consts.TaskIdempotencyRewardRedeem, key, in, func(ctx context.Context, tx gdb.TX) (*v1.RewardRedeemOutput, error) {
		// 先锁定奖励，再读取兑换历史，防止不同幂等键并发绕过一次性或冷却限制。
		reward, err := tx.Model(consts.TaskRewardDefinitionTable).Ctx(ctx).
			Fields("id,circle_id,name,cost_stars,repeat_rule,cooldown_days").
			Where("id", in.RewardId).Where("status", 1).Where("deleted_at", 0).LockUpdate().One()
		if err != nil {
			return nil, err
		}
		if reward.IsEmpty() {
			return nil, gerror.NewCode(gcode.CodeNotFound, "reward not found")
		}
		if !s.memberCanRedeemInTx(ctx, tx, in.RewardId, in.MemberId) {
			return nil, gerror.NewCode(gcode.CodeNotAuthorized, "member is not assigned to this reward")
		}
		cost := reward["cost_stars"].Int()
		if err = s.checkRewardCooldownInTx(ctx, tx, reward, in.MemberId); err != nil {
			return nil, err
		}
		// changeStarBalance 在扣减时原子检查兑换余额下限，防止并发兑换透支。
		exchangedAt := utils.NowUnix()
		exchangeId, err := tx.Model(consts.TaskRewardExchangeTable).Ctx(ctx).Data(map[string]any{
			"reward_id":    in.RewardId,
			"member_id":    in.MemberId,
			"cost_stars":   cost,
			"status":       consts.TaskExchangeRedeemed,
			"exchanged_at": exchangedAt,
			"handled_at":   exchangedAt,
		}).InsertAndGetId()
		if err != nil {
			return nil, err
		}
		redeemTitle := commoni18n.Tf(ctx, "redeem reward", reward["name"].String())
		exchangeRef := utils.Uint64String(uint64(exchangeId))
		balance, err := changeStarBalance(ctx, tx, in.MemberId, -cost, consts.TaskLedgerRewardExchange, redeemTitle, exchangeRef)
		if err != nil {
			return nil, err
		}
		if err = s.notifyCircleManagers(ctx, tx, reward["circle_id"].Uint64(),
			commoni18n.T(ctx, "reward redemption notice"), redeemTitle, consts.TaskNotifyRewardExchanged, exchangeRef); err != nil {
			return nil, err
		}
		return &v1.RewardRedeemOutput{ExchangeId: uint64(exchangeId), StarBalance: balance}, nil
	})
}

// ListExchanges 查询兑换历史，可按成员、圆圈、状态、日期筛选。
func (s *sTask) ListExchanges(ctx context.Context, in v1.ExchangeListReq) (*v1.ExchangeListOutput, error) {
	model := utils.TaskDB(ctx).Model(consts.TaskRewardExchangeTable+" e").Unscoped().Ctx(ctx).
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
	limit, offset := utils.NormalizePage(in.Limit, in.Offset)
	records, err := model.OrderDesc("e.id").Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	records, hasMore, nextOffset := utils.PageSlice(records, limit, offset)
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
	return &v1.ExchangeListOutput{List: items, HasMore: hasMore, NextOffset: nextOffset}, nil
}

// HandleExchange 兼容处理历史待兑现记录，撤销时退回星星。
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
		result, err := tx.Model(consts.TaskRewardExchangeTable).Ctx(ctx).
			Where("id", in.ExchangeId).Where("status", consts.TaskExchangePending).
			Data(map[string]any{"status": in.Status, "handled_at": utils.NowUnix()}).Update()
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "exchange is already handled")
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
// 冷却计算复用 rewardCooldownSeconds，与列表回显的 nextAvailableAt 保持同一口径。
func (s *sTask) checkRewardCooldownInTx(ctx context.Context, tx gdb.TX, reward gdb.Record, memberId uint64) error {
	last, err := tx.Model(consts.TaskRewardExchangeTable).Ctx(ctx).
		Where("reward_id", reward["id"]).Where("member_id", memberId).
		WhereIn("status", []string{consts.TaskExchangeRedeemed, consts.TaskExchangePending}).
		Value("MAX(exchanged_at)")
	if err != nil {
		return err
	}
	if last.IsNil() {
		return nil
	}
	cooldownSeconds, onceOnly := rewardCooldownSeconds(reward)
	if onceOnly {
		return gerror.NewCode(gcode.CodeInvalidParameter, "reward can only be redeemed once")
	}
	if cooldownSeconds <= 0 {
		return nil
	}
	if utils.NowUnix() < utils.ParseDBTimeSec(last)+int64(cooldownSeconds) {
		return gerror.NewCode(gcode.CodeInvalidParameter, "reward is in cooldown period")
	}
	return nil
}
