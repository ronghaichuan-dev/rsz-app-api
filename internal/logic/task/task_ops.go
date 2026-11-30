package task

import (
	"context"
	"encoding/json"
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

// maxTaskOccurrenceDays 是一次任务最多展开的天数，防止重复规则生成过多实例。
const maxTaskOccurrenceDays = 90

// CreateTask 创建任务并按重复规则展开实例。
func (s *sTask) CreateTask(ctx context.Context, in v1.TaskCreateReq) (*v1.TaskCreateOutput, error) {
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
	dates, err := expandTaskDates(in.RepeatRule, in.RepeatConfig, in.StartDate, in.EndDate)
	if err != nil {
		return nil, err
	}
	var out *v1.TaskCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		requirePhoto := 0
		if in.RequirePhoto {
			requirePhoto = 1
		}
		taskId, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).Data(map[string]any{
			"circle_id":       in.CircleId,
			"creator_user_id": userId,
			"title":           in.Title,
			"notes":           in.Notes,
			"icon":            in.Icon,
			"tag_id":          in.TagId,
			"reward_stars":    in.RewardStars,
			"penalty_stars":   in.PenaltyStars,
			"repeat_rule":     utils.DefaultString(in.RepeatRule, consts.TaskRepeatRuleNone),
			"repeat_config":   in.RepeatConfig,
			"time_limit":      utils.DefaultString(in.TimeLimit, consts.TaskTimeLimitAllDayMode),
			"reminder_config": in.ReminderConfig,
			"require_photo":   requirePhoto,
			"status":          1,
		}).InsertAndGetId()
		if err != nil {
			return err
		}
		if len(in.MemberIds) == 0 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "at least one member is required")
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
			if _, err = tx.Model(consts.TaskAssignmentTable).Ctx(ctx).Data(map[string]any{
				"task_id":   taskId,
				"member_id": memberId,
			}).Insert(); err != nil {
				return err
			}
		}
		for _, date := range dates {
			for _, memberId := range in.MemberIds {
				if _, err = tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).Data(map[string]any{
					"task_id":   taskId,
					"member_id": memberId,
					"due_date":  date,
					"status":    consts.TaskOccurrencePending,
					"version":   1,
				}).Insert(); err != nil {
					return err
				}
			}
		}
		out = &v1.TaskCreateOutput{TaskId: uint64(taskId)}
		return nil
	})
	return out, err
}

// UpdateTask 更新任务配置并重建成员分配。
func (s *sTask) UpdateTask(ctx context.Context, in v1.TaskUpdateReq) (*v1.TaskUpdateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	task, err := utils.TaskDB(ctx).Model(consts.TaskDefinitionTable).Ctx(ctx).
		Where("id", in.TaskId).Where("status", 1).WhereNull("deleted_at").One()
	if err != nil {
		return nil, err
	}
	if task.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotFound, "task not found")
	}
	if ok, err := s.isCircleManager(ctx, task["circle_id"].Uint64(), userId); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "circle manager role required")
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).Where("id", in.TaskId).Data(map[string]any{
			"title":         in.Title,
			"notes":         in.Notes,
			"reward_stars":  in.RewardStars,
			"repeat_rule":   utils.DefaultString(in.RepeatRule, consts.TaskRepeatRuleNone),
			"repeat_config": in.RepeatConfig,
		}).Update(); err != nil {
			return err
		}
		if _, err := tx.Model(consts.TaskAssignmentTable).Ctx(ctx).Where("task_id", in.TaskId).Delete(); err != nil {
			return err
		}
		for _, memberId := range in.MemberIds {
			if _, err := tx.Model(consts.TaskAssignmentTable).Ctx(ctx).Data(map[string]any{
				"task_id":   in.TaskId,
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
	return &v1.TaskUpdateOutput{TaskId: in.TaskId}, nil
}

// ListTasks 查询任务实例列表，可按成员、标签、日期和状态筛选。
func (s *sTask) ListTasks(ctx context.Context, in v1.TaskListReq) (*v1.TaskListOutput, error) {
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
	model := utils.TaskDB(ctx).Model(consts.TaskOccurrenceTable+" o").Ctx(ctx).
		LeftJoin(consts.TaskDefinitionTable+" t", "t.id = o.task_id").
		LeftJoin(consts.TaskTagTable+" g", "g.id = t.tag_id AND g.deleted_at IS NULL").
		Fields("t.id AS task_id,o.id AS occurrence_id,o.member_id,t.title,t.icon,t.tag_id,g.name AS tag_name,g.color AS tag_color,g.icon AS tag_icon,o.due_date,o.status,t.reward_stars,t.require_photo").
		Where("t.circle_id", in.CircleId).
		Where("t.status", 1)
	if in.MemberId > 0 {
		model = model.Where("o.member_id", in.MemberId)
	}
	if in.TagId > 0 {
		model = model.Where("t.tag_id", in.TagId)
	}
	if in.Status != "" {
		model = model.Where("o.status", in.Status)
	}
	if in.Date != "" {
		model = model.Where("o.due_date", in.Date)
	}
	if in.StartDate != "" {
		model = model.WhereGTE("o.due_date", in.StartDate)
	}
	if in.EndDate != "" {
		model = model.WhereLTE("o.due_date", in.EndDate)
	}
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	records, err := model.OrderAsc("o.due_date").OrderAsc("o.id").Limit(limit).All()
	if err != nil {
		return nil, err
	}
	items := make([]v1.TaskListItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.TaskListItem{
			TaskId:       record["task_id"].Uint64(),
			OccurrenceId: record["occurrence_id"].Uint64(),
			MemberId:     record["member_id"].Uint64(),
			Title:        record["title"].String(),
			Icon:         record["icon"].String(),
			TagId:        record["tag_id"].Uint64(),
			TagName:      record["tag_name"].String(),
			TagColor:     record["tag_color"].String(),
			TagIcon:      record["tag_icon"].String(),
			DueDate:      record["due_date"].String(),
			Status:       record["status"].String(),
			RewardStars:  record["reward_stars"].Int(),
			RequirePhoto: record["require_photo"].Int() == 1,
		})
	}
	return &v1.TaskListOutput{List: items}, nil
}

// CompleteTask 完成任务，在事务内写完成记录并增加星星。
func (s *sTask) CompleteTask(ctx context.Context, in v1.TaskCompleteReq) (*v1.TaskCompleteOutput, error) {
	var out *v1.TaskCompleteOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		occurrence, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", in.OccurrenceId).One()
		if err != nil {
			return err
		}
		if occurrence.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task occurrence not found")
		}
		if occurrence["status"].String() != consts.TaskOccurrencePending {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence is not pending")
		}
		definition, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).
			Where("id", occurrence["task_id"]).One()
		if err != nil {
			return err
		}
		if definition.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task definition not found")
		}
		if definition["require_photo"].Int() == 1 && strings.TrimSpace(in.PhotoAssetId) == "" {
			return gerror.NewCode(gcode.CodeInvalidParameter, "photo proof is required")
		}
		result, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", in.OccurrenceId).Where("status", consts.TaskOccurrencePending).
			Data(map[string]any{"status": consts.TaskOccurrenceCompleted}).Update()
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence already handled")
		}
		memberId := occurrence["member_id"].Uint64()
		if _, err = tx.Model(consts.TaskCompletionTable).Ctx(ctx).Data(map[string]any{
			"occurrence_id":  in.OccurrenceId,
			"member_id":      memberId,
			"photo_asset_id": in.PhotoAssetId,
			"note":           in.Note,
			"completed_at":   utils.NowUTC(),
		}).Insert(); err != nil {
			return err
		}
		reward := definition["reward_stars"].Int()
		balance := 0
		if reward > 0 {
			balance, err = changeStarBalance(ctx, tx, memberId, reward, consts.TaskLedgerTaskCompletion,
				commoni18n.Tf(ctx, "complete task: %s", definition["title"].String()), utils.Uint64String(in.OccurrenceId))
			if err != nil {
				return err
			}
		}
		out = &v1.TaskCompleteOutput{OccurrenceId: in.OccurrenceId, StarBalance: balance}
		return nil
	})
	return out, err
}

// CancelTask 取消任务完成，在事务内写取消记录并回滚星星。
func (s *sTask) CancelTask(ctx context.Context, in v1.TaskCancelReq) (*v1.TaskCancelOutput, error) {
	var out *v1.TaskCancelOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		occurrence, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", in.OccurrenceId).One()
		if err != nil {
			return err
		}
		if occurrence.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task occurrence not found")
		}
		if occurrence["status"].String() != consts.TaskOccurrenceCompleted {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence is not completed")
		}
		definition, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).
			Where("id", occurrence["task_id"]).One()
		if err != nil {
			return err
		}
		if definition.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task definition not found")
		}
		// CAS 更新：仅当状态仍为 completed 时才取消，防止并发重复取消导致重复扣星。
		cancelResult, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", in.OccurrenceId).Where("status", consts.TaskOccurrenceCompleted).
			Data(map[string]any{"status": consts.TaskOccurrenceCancelled}).Update()
		if err != nil {
			return err
		}
		cancelRows, err := cancelResult.RowsAffected()
		if err != nil {
			return err
		}
		if cancelRows == 0 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence already handled")
		}
		memberId := occurrence["member_id"].Uint64()
		if _, err = tx.Model(consts.TaskCancellationTable).Ctx(ctx).Data(map[string]any{
			"occurrence_id": in.OccurrenceId,
			"member_id":     memberId,
			"reason":        in.Reason,
			"cancelled_at":  utils.NowUTC(),
		}).Insert(); err != nil {
			return err
		}
		reward := definition["reward_stars"].Int()
		balance := 0
		if reward > 0 {
			balance, err = changeStarBalance(ctx, tx, memberId, -reward, consts.TaskLedgerTaskCancel,
				commoni18n.Tf(ctx, "cancel task: %s", definition["title"].String()), utils.Uint64String(in.OccurrenceId))
			if err != nil {
				return err
			}
		}
		out = &v1.TaskCancelOutput{OccurrenceId: in.OccurrenceId, StarBalance: balance}
		return nil
	})
	return out, err
}

// expandTaskDates 按重复规则展开任务日期列表。
func expandTaskDates(repeatRule, repeatConfig, startDate, endDate string) ([]string, error) {
	start := utils.NowUTC().Truncate(24 * time.Hour)
	if strings.TrimSpace(startDate) != "" {
		parsed, err := time.ParseInLocation(consts.DateLayout, strings.TrimSpace(startDate), time.Local)
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid startDate")
		}
		start = parsed
	}
	limitDate := start.AddDate(0, 0, maxTaskOccurrenceDays-1)
	if strings.TrimSpace(endDate) != "" {
		parsed, err := time.ParseInLocation(consts.DateLayout, strings.TrimSpace(endDate), time.Local)
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid endDate")
		}
		if parsed.Before(limitDate) {
			limitDate = parsed
		}
	}
	rule := utils.DefaultString(repeatRule, consts.TaskRepeatRuleNone)
	interval := 0
	weekdays := map[int]bool{}
	if rule == consts.TaskRepeatRuleCustom || rule == consts.TaskRepeatRuleWeek {
		var cfg struct {
			IntervalDays int   `json:"interval_days"`
			Weekdays     []int `json:"weekdays"`
		}
		if strings.TrimSpace(repeatConfig) != "" {
			if err := json.Unmarshal([]byte(repeatConfig), &cfg); err != nil {
				return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid repeatConfig")
			}
		}
		interval = cfg.IntervalDays
		for _, day := range cfg.Weekdays {
			weekdays[day] = true
		}
	}
	dates := make([]string, 0)
	for day := start; !day.After(limitDate); day = day.AddDate(0, 0, 1) {
		include := false
		switch rule {
		case consts.TaskRepeatRuleNone:
			include = day.Equal(start)
		case consts.TaskRepeatRuleDay:
			include = true
		case consts.TaskRepeatRuleWeek:
			weekday := int(day.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			if len(weekdays) == 0 {
				include = weekday == 1
			} else {
				include = weekdays[weekday]
			}
		case consts.TaskRepeatRuleMonth:
			include = day.Day() == start.Day()
		case consts.TaskRepeatRuleYear:
			include = day.Month() == start.Month() && day.Day() == start.Day()
		case consts.TaskRepeatRuleCustom:
			if interval <= 0 {
				include = day.Equal(start)
			} else {
				include = int(day.Sub(start).Hours()/24)%interval == 0
			}
		default:
			include = day.Equal(start)
		}
		if include {
			dates = append(dates, day.Format(consts.DateLayout))
		}
		if len(dates) >= maxTaskOccurrenceDays {
			break
		}
	}
	return dates, nil
}
