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

// GetStarBalance 查询成员星星余额，余额不存在时按 0 返回。
func (s *sTask) GetStarBalance(ctx context.Context, memberId uint64) (*v1.StarBalanceOutput, error) {
	record, err := utils.TaskDB(ctx).Model(consts.TaskStarBalanceTable).Ctx(ctx).
		Where("member_id", memberId).One()
	if err != nil {
		return nil, err
	}
	balance := 0
	if !record.IsEmpty() {
		balance = record["balance"].Int()
	}
	return &v1.StarBalanceOutput{MemberId: memberId, Balance: balance}, nil
}

// ListStarLedger 查询成员星星流水，按时间倒序返回。
func (s *sTask) ListStarLedger(ctx context.Context, in v1.StarLedgerListReq) (*v1.StarLedgerListOutput, error) {
	model := utils.TaskDB(ctx).Model(consts.TaskStarLedgerTable).Ctx(ctx).
		Where("member_id", in.MemberId)
	if changeType := strings.TrimSpace(in.ChangeType); changeType != "" {
		model = model.Where("change_type", changeType)
	}
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	records, err := model.OrderDesc("id").Limit(limit).All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.StarLedgerItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.StarLedgerItem{
			Id:           record["id"].Uint64(),
			ChangeType:   record["change_type"].String(),
			Amount:       record["amount"].Int(),
			BalanceAfter: record["balance_after"].Int(),
			Title:        record["title"].String(),
			CreatedAtMs:  utils.ParseDBTimeMs(record["created_at"]),
		})
	}
	return &v1.StarLedgerListOutput{List: items}, nil
}

// AdjustStars 手工调整星星余额，在事务内写流水并更新余额投影。
func (s *sTask) AdjustStars(ctx context.Context, in v1.StarAdjustReq) (*v1.StarAdjustOutput, error) {
	var out *v1.StarAdjustOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		balance, err := changeStarBalance(ctx, tx, in.MemberId, in.Amount, consts.TaskLedgerAdjustment, in.Reason, "")
		if err != nil {
			return err
		}
		out = &v1.StarAdjustOutput{MemberId: in.MemberId, Balance: balance}
		return nil
	})
	return out, err
}

// GetStarRanking 查询圈子内成员星星排行榜。
func (s *sTask) GetStarRanking(ctx context.Context, circleId uint64) (*v1.StarRankingOutput, error) {
	records, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
		LeftJoin(consts.TaskStarBalanceTable+" b", "b.member_id = m.id").
		Fields("m.id AS member_id,m.display_name,m.avatar_url,COALESCE(b.balance,0) AS balance").
		Where("m.circle_id", circleId).
		Where("m.status", 1).
		WhereNull("m.deleted_at").All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.StarRankingItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.StarRankingItem{
			MemberId:  record["member_id"].Uint64(),
			Name:      record["display_name"].String(),
			AvatarUrl: record["avatar_url"].String(),
			Balance:   record["balance"].Int(),
		})
	}
	// 按余额降序，余额相同按成员编号升序，保证排名稳定。
	for i := range items {
		for j := i + 1; j < len(items); j++ {
			if items[j].Balance > items[i].Balance || (items[j].Balance == items[i].Balance && items[j].MemberId < items[i].MemberId) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	for i := range items {
		items[i].Rank = i + 1
	}
	return &v1.StarRankingOutput{List: items}, nil
}

// changeStarBalance 在事务内写入星星流水并更新余额投影，返回变动后余额。
func changeStarBalance(ctx context.Context, tx gdb.TX, memberId uint64, amount int, changeType, title, referenceId string) (int, error) {
	if memberId == 0 {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "memberId is required")
	}
	record, err := tx.Model(consts.TaskStarBalanceTable).Ctx(ctx).Where("member_id", memberId).One()
	if err != nil {
		return 0, err
	}
	balance := amount
	if !record.IsEmpty() {
		balance = record["balance"].Int() + amount
		if _, err = tx.Model(consts.TaskStarBalanceTable).Ctx(ctx).
			Where("id", record["id"]).
			Data(map[string]any{"balance": balance}).Update(); err != nil {
			return 0, err
		}
	} else {
		if _, err = tx.Model(consts.TaskStarBalanceTable).Ctx(ctx).Data(map[string]any{
			"member_id": memberId,
			"balance":   balance,
			"version":   1,
		}).Insert(); err != nil {
			return 0, err
		}
	}
	if _, err = tx.Model(consts.TaskStarLedgerTable).Ctx(ctx).Data(map[string]any{
		"member_id":     memberId,
		"change_type":   changeType,
		"amount":        amount,
		"balance_after": balance,
		"title":         title,
		"reference_id":  referenceId,
		"created_at":    utils.NowUTC(),
	}).Insert(); err != nil {
		return 0, err
	}
	return balance, nil
}
