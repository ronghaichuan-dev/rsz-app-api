package task

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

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

// ListStarLedger 查询成员星星流水：按 created_at+id 稳定倒序，
// 支持按指定时区的日期范围过滤，并提供 offset 与 keyset 两种分页方式。
func (s *sTask) ListStarLedger(ctx context.Context, in v1.StarLedgerListReq) (*v1.StarLedgerListOutput, error) {
	timezone := strings.TrimSpace(in.Timezone)
	if timezone == "" {
		timezone = "UTC"
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid timezone")
	}
	model := utils.TaskDB(ctx).Model(consts.TaskStarLedgerTable).Ctx(ctx).
		Where("member_id", in.MemberId)
	if changeType := strings.TrimSpace(in.ChangeType); changeType != "" {
		model = model.Where("change_type", changeType)
	}
	if start, end, err := ledgerDateRange(in.StartDate, in.EndDate, location); err != nil {
		return nil, err
	} else {
		if start > 0 {
			model = model.WhereGTE("created_at", start)
		}
		if end > 0 {
			model = model.WhereLTE("created_at", end)
		}
	}
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := in.Offset
	if offset < 0 {
		offset = 0
	}
	if cursor := strings.TrimSpace(in.Cursor); cursor != "" {
		createdAt, lastId, err := decodeLedgerCursor(cursor)
		if err != nil {
			return nil, err
		}
		model = model.Where("(created_at < ? OR (created_at = ? AND id < ?))", createdAt, createdAt, lastId)
		offset = 0
	}
	records, err := model.Clone().
		Order("created_at DESC,id DESC").
		Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	hasMore := len(records) > limit
	if hasMore {
		records = records[:limit]
	}
	items := make([]v1.StarLedgerItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.StarLedgerItem{
			Id:           record["id"].Uint64(),
			ChangeType:   record["change_type"].String(),
			Amount:       record["amount"].Int(),
			BalanceAfter: record["balance_after"].Int(),
			Title:        record["title"].String(),
			CreatedAt:    utils.ParseDBTimeSec(record["created_at"]),
		})
	}
	out := &v1.StarLedgerListOutput{
		List:     items,
		HasMore:  hasMore,
		Timezone: timezone,
	}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		out.NextCursor = encodeLedgerCursor(last.CreatedAt, last.Id)
	}
	if in.Cursor == "" {
		out.NextOffset = offset + len(items)
	}
	return out, nil
}

// ledgerDateRange 把 yyyy-MM-dd 日期按指定时区换算为包含两端的 Unix 秒区间。
func ledgerDateRange(startDate, endDate string, location *time.Location) (start, end int64, err error) {
	if strings.TrimSpace(startDate) == "" && strings.TrimSpace(endDate) == "" {
		return 0, 0, nil
	}
	if strings.TrimSpace(startDate) != "" {
		parsed, parseErr := time.ParseInLocation(consts.DateLayout, strings.TrimSpace(startDate), location)
		if parseErr != nil {
			return 0, 0, gerror.NewCode(gcode.CodeInvalidParameter, "invalid startDate")
		}
		start = parsed.Unix()
	}
	if strings.TrimSpace(endDate) != "" {
		parsed, parseErr := time.ParseInLocation(consts.DateLayout, strings.TrimSpace(endDate), location)
		if parseErr != nil {
			return 0, 0, gerror.NewCode(gcode.CodeInvalidParameter, "invalid endDate")
		}
		// 用当地次日零点减一秒，避免 DST 变化时 24h 加法跨错日期。
		end = time.Date(parsed.Year(), parsed.Month(), parsed.Day()+1, 0, 0, 0, 0, location).Unix() - 1
	}
	if start > 0 && end > 0 && start > end {
		return 0, 0, gerror.NewCode(gcode.CodeInvalidParameter, "endDate must not be before startDate")
	}
	return start, end, nil
}

// encodeLedgerCursor 把 (createdAt,id) 编码为不透明游标。
func encodeLedgerCursor(createdAt int64, id uint64) string {
	raw := fmt.Sprintf("%d:%d", createdAt, id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeLedgerCursor 解析游标，格式错误时返回参数错误。
func decodeLedgerCursor(cursor string) (int64, uint64, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, 0, gerror.NewCode(gcode.CodeInvalidParameter, "invalid cursor")
	}
	parts := strings.Split(string(raw), ":")
	if len(parts) != 2 {
		return 0, 0, gerror.NewCode(gcode.CodeInvalidParameter, "invalid cursor")
	}
	createdAt, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || createdAt < 0 {
		return 0, 0, gerror.NewCode(gcode.CodeInvalidParameter, "invalid cursor")
	}
	id, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil || id == 0 {
		return 0, 0, gerror.NewCode(gcode.CodeInvalidParameter, "invalid cursor")
	}
	return createdAt, id, nil
}

// AdjustStars 手工调整星星余额，在事务内写流水并更新余额投影。
func (s *sTask) AdjustStars(ctx context.Context, in v1.StarAdjustReq) (*v1.StarAdjustOutput, error) {
	// direction 决定增减，amount 始终为正数。minus 时取负值并禁止扣成负数。
	amount := in.Amount
	if in.Direction == v1.StarAdjustDirectionMinus {
		amount = -amount
	}
	var out *v1.StarAdjustOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		balance, err := changeStarBalanceWithFloor(ctx, tx, in.MemberId, amount, consts.TaskLedgerAdjustment, in.Reason, "", 0)
		if err != nil {
			return err
		}
		out = &v1.StarAdjustOutput{MemberId: in.MemberId, Balance: balance}
		return nil
	})
	return out, err
}

// GetStarRanking 查询星星排行榜。circleId 为 0 时不限制圈子，返回所有有效成员的总榜。
// 排序下推到数据库，按余额降序、余额相同按成员编号升序，保证分页间名次稳定。
func (s *sTask) GetStarRanking(ctx context.Context, in v1.StarRankingReq) (*v1.StarRankingOutput, error) {
	model := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
		LeftJoin(consts.TaskStarBalanceTable+" b", "b.member_id = m.id").
		Where("m.status", 1).
		Where("m.deleted_at", 0)
	if in.CircleId > 0 {
		model = model.Where("m.circle_id", in.CircleId)
	}
	total, err := model.Count()
	if err != nil {
		return nil, err
	}
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := in.Offset
	if offset < 0 {
		offset = 0
	}
	records, err := model.Clone().
		Fields("m.id AS member_id,m.display_name,m.avatar_url,COALESCE(b.balance,0) AS balance").
		Order("balance DESC,member_id ASC").
		Limit(offset, limit).All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.StarRankingItem, 0, len(records))
	for i, record := range records {
		items = append(items, v1.StarRankingItem{
			Rank:      offset + i + 1,
			MemberId:  record["member_id"].Uint64(),
			Name:      record["display_name"].String(),
			AvatarUrl: record["avatar_url"].String(),
			Balance:   record["balance"].Int(),
		})
	}
	return &v1.StarRankingOutput{Total: int(total), List: items}, nil
}

// changeStarBalance 在事务内原子更新星星余额并写入流水，返回变动后余额。
// 使用数据库行锁保证并发安全，避免 read-modify-write 导致的丢失更新。
func changeStarBalance(ctx context.Context, tx gdb.TX, memberId uint64, amount int, changeType, title, referenceId string) (int, error) {
	return changeStarBalanceWithFloor(ctx, tx, memberId, amount, changeType, title, referenceId, 0)
}

// changeStarBalanceWithFloor 原子增减余额，minBalance 为允许的最低余额（用于兑换防超扣）。
// 若扣减后余额低于 minBalance，返回 CodeInvalidParameter 且不产生任何变更。
func changeStarBalanceWithFloor(ctx context.Context, tx gdb.TX, memberId uint64, amount int, changeType, title, referenceId string, minBalance int) (int, error) {
	if memberId == 0 {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "memberId is required")
	}

	// 1. 原子确保余额记录存在。uk_member_id 唯一索引保证并发下只有一条记录。
	if _, err := tx.Exec(
		fmt.Sprintf("INSERT INTO %s (member_id,balance,version) VALUES(?,?,1) ON DUPLICATE KEY UPDATE member_id=member_id", consts.TaskStarBalanceTable),
		memberId, 0,
	); err != nil {
		return 0, err
	}

	// 2. 原子增减并带余额下限条件。 UPDATE ... WHERE balance+? >= minBalance 保证不超扣。
	updateSQL := fmt.Sprintf("UPDATE %s SET balance=balance+?, version=version+1 WHERE member_id=? AND balance+?>=?", consts.TaskStarBalanceTable)
	result, err := tx.Exec(updateSQL, amount, memberId, amount, minBalance)
	if err != nil {
		return 0, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected == 0 {
		return 0, gerror.NewCode(gcode.CodeInvalidParameter, "insufficient star balance")
	}

	// 3. 读回变动后的余额（同一事务内，行锁已持有）。
	record, err := tx.Model(consts.TaskStarBalanceTable).Ctx(ctx).
		Where("member_id", memberId).Fields("balance").One()
	if err != nil {
		return 0, err
	}
	balance := record["balance"].Int()

	// 4. 写入流水，balance_after 为原子更新后的真实余额。
	if _, err = tx.Model(consts.TaskStarLedgerTable).Ctx(ctx).Data(map[string]any{
		"member_id":     memberId,
		"change_type":   changeType,
		"amount":        amount,
		"balance_after": balance,
		"title":         title,
		"reference_id":  referenceId,
		"created_at":    utils.NowUnix(),
	}).Insert(); err != nil {
		return 0, err
	}
	return balance, nil
}
