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
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// GetAnalyticsSummary 查询成员任务完成数或星星数量统计汇总。
func (s *sTask) GetAnalyticsSummary(ctx context.Context, in v1.AnalyticsSummaryReq) (*v1.AnalyticsSummaryOutput, error) {
	if err := s.checkAnalyticsAccess(ctx, in.CircleId, in.MemberId); err != nil {
		return nil, err
	}
	loc, err := resolveAnalyticsZone(in.Timezone)
	if err != nil {
		return nil, err
	}
	from, to, err := resolveAnalyticsRange(in.Range, in.From, in.To, in.BaseDate, loc, ctx)
	if err != nil {
		return nil, err
	}
	total, daily, hourly, err := s.collectAnalytics(ctx, in.CircleId, in.MemberId, in.Metric, from, to, loc)
	if err != nil {
		return nil, err
	}
	return &v1.AnalyticsSummaryOutput{
		MemberId: in.MemberId,
		Metric:   in.Metric,
		Range:    in.Range,
		From:     from.In(loc).Format(consts.DateLayout),
		To:       to.AddDate(0, 0, -1).In(loc).Format(consts.DateLayout),
		Total:    total,
		Daily:    daily,
		Hourly:   hourly,
	}, nil
}

// ListCompletedTasks 查询成员已完成任务明细。
func (s *sTask) ListCompletedTasks(ctx context.Context, in v1.CompletedTaskListReq) (*v1.CompletedTaskListOutput, error) {
	if err := s.checkAnalyticsAccess(ctx, in.CircleId, in.MemberId); err != nil {
		return nil, err
	}
	loc, err := resolveAnalyticsZone(in.Timezone)
	if err != nil {
		return nil, err
	}
	from, to, err := resolveAnalyticsRange(in.Range, in.From, in.To, in.BaseDate, loc, ctx)
	if err != nil {
		return nil, err
	}
	offset, limit := normalizeCompletedTaskPage(in.Offset, in.Limit)
	query := utils.TaskDB(ctx).Model(consts.TaskCompletionTable+" c").Ctx(ctx).
		LeftJoin(consts.TaskOccurrenceTable+" o", "o.id = c.occurrence_id").
		LeftJoin(consts.TaskDefinitionTable+" d", "d.id = o.task_id").
		Where("c.member_id", in.MemberId).
		Where("d.circle_id", in.CircleId).
		WhereGTE("c.completed_at", from.Unix()).
		WhereLT("c.completed_at", to.Unix())
	total, err := query.Count()
	if err != nil {
		return nil, err
	}
	// 同一秒完成多条时，用 occurrence_id 作为稳定第二排序键，避免 offset 翻页重复或漏记录。
	records, err := query.Fields("c.occurrence_id,o.task_id,c.member_id,c.photo_asset_id,c.completed_at,d.title,d.icon,d.reward_stars").
		OrderDesc("c.completed_at").OrderDesc("c.occurrence_id").Limit(offset, limit).All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.CompletedTaskDetail, 0, len(records))
	for _, record := range records {
		items = append(items, v1.CompletedTaskDetail{
			TaskId:       record["task_id"].Uint64(),
			OccurrenceId: record["occurrence_id"].Uint64(),
			MemberId:     record["member_id"].Uint64(),
			Title:        record["title"].String(),
			Icon:         record["icon"].String(),
			Star:         record["reward_stars"].Int(),
			PhotoUrl:     resolveUploadedFileUrl(ctx, record["photo_asset_id"].String()),
			CompletedAt:  utils.ParseDBTimeSec(record["completed_at"]),
		})
	}
	hasMore, nextOffset := completedTaskPageMeta(offset, total, len(items))
	return &v1.CompletedTaskListOutput{
		From:       from.In(loc).Format(consts.DateLayout),
		To:         to.AddDate(0, 0, -1).In(loc).Format(consts.DateLayout),
		Total:      total,
		List:       items,
		HasMore:    hasMore,
		NextOffset: nextOffset,
	}, nil
}

// normalizeCompletedTaskPage 规范分页参数：limit 取 1-200，默认 50；offset 不得为负。
func normalizeCompletedTaskPage(offset, limit int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return offset, limit
}

// completedTaskPageMeta 根据总数和本页条数计算是否还有下一页及下一页偏移量。
func completedTaskPageMeta(offset, total, pageLen int) (hasMore bool, nextOffset int) {
	nextOffset = offset + pageLen
	hasMore = nextOffset < total
	if !hasMore {
		nextOffset = 0
	}
	return
}

// CompareAnalytics 对比两名成员的任务或星星统计。
func (s *sTask) CompareAnalytics(ctx context.Context, in v1.AnalyticsCompareReq) (*v1.AnalyticsCompareOutput, error) {
	if in.MemberId == in.CompareMemberId {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "comparison members must be different")
	}
	if err := s.checkAnalyticsAccess(ctx, in.CircleId, in.MemberId); err != nil {
		return nil, err
	}
	if err := s.checkAnalyticsAccess(ctx, in.CircleId, in.CompareMemberId); err != nil {
		return nil, err
	}
	loc, err := resolveAnalyticsZone(in.Timezone)
	if err != nil {
		return nil, err
	}
	from, to, err := resolveAnalyticsRange(in.Range, in.From, in.To, in.BaseDate, loc, ctx)
	if err != nil {
		return nil, err
	}
	current, err := s.collectCompareSide(ctx, in.CircleId, in.MemberId, in.Metric, from, to, loc)
	if err != nil {
		return nil, err
	}
	compare, err := s.collectCompareSide(ctx, in.CircleId, in.CompareMemberId, in.Metric, from, to, loc)
	if err != nil {
		return nil, err
	}
	return &v1.AnalyticsCompareOutput{
		Metric:  in.Metric,
		Range:   in.Range,
		From:    from.In(loc).Format(consts.DateLayout),
		To:      to.AddDate(0, 0, -1).In(loc).Format(consts.DateLayout),
		Current: *current,
		Compare: *compare,
	}, nil
}

// checkAnalyticsAccess 校验当前用户是否为圈子成员，且目标成员属于该圈子。
func (s *sTask) checkAnalyticsAccess(ctx context.Context, circleId, memberId uint64) error {
	userId, err := currentUserId(ctx)
	if err != nil {
		return err
	}
	if ok, err := s.isCircleMember(ctx, circleId, userId); err != nil || !ok {
		if err != nil {
			return err
		}
		return gerror.NewCode(gcode.CodeNotAuthorized, "not a member of this circle")
	}
	count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("id", memberId).Where("circle_id", circleId).Where("status", 1).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
	}
	return nil
}

// resolveAnalyticsZone 解析客户端传入的时区标识，缺省 UTC。
func resolveAnalyticsZone(timezone string) (*time.Location, error) {
	timezone = strings.TrimSpace(timezone)
	if timezone == "" || strings.EqualFold(timezone, "utc") {
		return time.UTC, nil
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid timezone")
	}
	return loc, nil
}

// resolveAnalyticsRange 按用户时区解析统计时间范围，返回绝对时间点（UTC 区间）。
// from/to 均为用户时区下的日历日零点，to 为开区间（次日零点）。
func resolveAnalyticsRange(rangeType, fromText, toText, baseText string, loc *time.Location, ctx context.Context) (time.Time, time.Time, error) {
	base := utils.NowUTC().In(loc)
	if strings.TrimSpace(baseText) != "" {
		parsed, err := time.ParseInLocation(consts.DateLayout, baseText, loc)
		if err != nil {
			return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "invalid baseDate")
		}
		base = parsed
	}
	day := time.Date(base.Year(), base.Month(), base.Day(), 0, 0, 0, 0, loc)
	switch strings.TrimSpace(rangeType) {
	case v1.AnalyticsRangeWeekly:
		weekStart := sWeekStart(ctx)
		first := time.Monday
		if weekStart == consts.TaskWeekStartSunday {
			first = time.Sunday
		}
		from := day.AddDate(0, 0, -(int(day.Weekday())-int(first)+7)%7)
		return from, from.AddDate(0, 0, 7), nil
	case v1.AnalyticsRangeMonthly:
		from := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, loc)
		return from, from.AddDate(0, 1, 0), nil
	case v1.AnalyticsRangeCustom, "":
		if strings.TrimSpace(fromText) == "" || strings.TrimSpace(toText) == "" {
			return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "from and to are required for custom range")
		}
		from, err := time.ParseInLocation(consts.DateLayout, fromText, loc)
		if err != nil {
			return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "invalid from date")
		}
		to, err := time.ParseInLocation(consts.DateLayout, toText, loc)
		if err != nil {
			return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "invalid to date")
		}
		if to.Before(from) {
			return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "to date must not be before from date")
		}
		if to.Sub(from) > 365*24*time.Hour {
			return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "custom range exceeds 365 days")
		}
		return from, to.AddDate(0, 0, 1), nil
	default:
		return time.Time{}, time.Time{}, gerror.NewCode(gcode.CodeInvalidParameter, "unsupported analytics range")
	}
}

// sWeekStart 从当前用户设置读取每周起始日，未设置时默认周一。
func sWeekStart(ctx context.Context) string {
	userId, ok := ctx.Value(consts.CtxUserIdKey).(uint64)
	if !ok || userId == 0 {
		return consts.TaskWeekStartMonday
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskUserSettingTable).Ctx(ctx).
		Where("user_id", userId).Fields("week_start").One()
	if err != nil || record.IsEmpty() {
		return consts.TaskWeekStartMonday
	}
	value := record["week_start"].String()
	if value == consts.TaskWeekStartSunday {
		return consts.TaskWeekStartSunday
	}
	return consts.TaskWeekStartMonday
}

// collectAnalytics 按用户时区统计总量、按天和按小时分布。
func (s *sTask) collectAnalytics(ctx context.Context, circleId, memberId uint64, metric string, from, to time.Time, loc *time.Location) (int, []v1.AnalyticsPoint, []v1.AnalyticsPoint, error) {
	rows, err := s.analyticsRows(ctx, circleId, memberId, metric, from, to)
	if err != nil {
		return 0, nil, nil, err
	}
	dailyMap := make(map[string]int)
	hourlyMap := make(map[int]int)
	total := 0
	for _, row := range rows {
		localAt := row.TimeAt.In(loc)
		total += row.Amount
		dailyMap[localAt.Format(consts.DateLayout)] += row.Amount
		hourlyMap[localAt.Hour()] += row.Amount
	}
	daily := make([]v1.AnalyticsPoint, 0, len(dailyMap))
	for date, value := range dailyMap {
		dayStart, _ := time.ParseInLocation(consts.DateLayout, date, loc)
		daily = append(daily, v1.AnalyticsPoint{Label: date, Date: date, Value: value, DateAt: dayStart.Unix()})
	}
	sort.Slice(daily, func(i, j int) bool { return daily[i].Date < daily[j].Date })
	hourly := make([]v1.AnalyticsPoint, 0, 24)
	for hour := 0; hour < 24; hour++ {
		hourly = append(hourly, v1.AnalyticsPoint{Label: formatHour(hour), Hour: hour, Value: hourlyMap[hour]})
	}
	return total, daily, hourly, nil
}

// analyticsRow 是一条统计数据行，TimeAt 为绝对时间点（UTC）。
type analyticsRow struct {
	TimeAt time.Time
	Amount int
}

// analyticsRows 从数据库读取统计事实数据。
func (s *sTask) analyticsRows(ctx context.Context, circleId, memberId uint64, metric string, from, to time.Time) ([]analyticsRow, error) {
	var records gdb.Result
	var err error
	if metric == v1.AnalyticsMetricTasks {
		records, err = utils.TaskDB(ctx).Model(consts.TaskCompletionTable+" c").Ctx(ctx).
			LeftJoin(consts.TaskOccurrenceTable+" o", "o.id = c.occurrence_id").
			LeftJoin(consts.TaskDefinitionTable+" d", "d.id = o.task_id").
			Fields("c.completed_at AS event_at").
			Where("c.member_id", memberId).
			Where("d.circle_id", circleId).
			WhereGTE("c.completed_at", from.Unix()).
			WhereLT("c.completed_at", to.Unix()).All()
	} else {
		records, err = utils.TaskDB(ctx).Model(consts.TaskStarLedgerTable).Ctx(ctx).
			Fields("created_at AS event_at,amount").
			Where("member_id", memberId).
			Where("amount > 0").
			WhereGTE("created_at", from.Unix()).
			WhereLT("created_at", to.Unix()).All()
	}
	if err != nil {
		return nil, err
	}
	rows := make([]analyticsRow, 0, len(records))
	for _, record := range records {
		value := 1
		if metric == v1.AnalyticsMetricStars {
			value = record["amount"].Int()
		}
		rows = append(rows, analyticsRow{TimeAt: time.Unix(utils.ParseDBTimeSec(record["event_at"]), 0).UTC(), Amount: value})
	}
	return rows, nil
}

// collectCompareSide 收集单方成员的统计数据与名称。
func (s *sTask) collectCompareSide(ctx context.Context, circleId, memberId uint64, metric string, from, to time.Time, loc *time.Location) (*v1.AnalyticsCompareSide, error) {
	total, daily, _, err := s.collectAnalytics(ctx, circleId, memberId, metric, from, to, loc)
	if err != nil {
		return nil, err
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable).Ctx(ctx).
		Where("id", memberId).Fields("display_name").One()
	if err != nil {
		return nil, err
	}
	return &v1.AnalyticsCompareSide{
		MemberId: memberId,
		Name:     record["display_name"].String(),
		Total:    total,
		Daily:    daily,
	}, nil
}

// formatHour 将小时数格式化为展示标签。
func formatHour(hour int) string {
	if hour < 10 {
		return "0" + utils.Uint64String(uint64(hour)) + ":00"
	}
	return utils.Uint64String(uint64(hour)) + ":00"
}
