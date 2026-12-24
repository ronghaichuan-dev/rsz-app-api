package task

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"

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
	if err = validateTaskTagForCircle(ctx, in.CircleId, in.TagId); err != nil {
		return nil, err
	}
	if err = validateTaskTimeLimit(in.TimeLimit, in.TimeLimitTime, in.DeadlineAt); err != nil {
		return nil, err
	}
	dates, err := expandTaskDates(in.RepeatRule, in.RepeatConfig, in.StartDate, in.EndDate, in.RepeatEndCount)
	if err != nil {
		return nil, err
	}
	// 提醒配置异常时不阻断任务创建，仅跳过提醒，兼容尚未按新格式传参的旧客户端。
	reminder, err := parseReminderConfig(in.ReminderConfig)
	if err != nil {
		glog.Warningf(ctx, "ignore invalid reminderConfig on task create: %v", err)
		reminder = nil
	}
	firstDate := ""
	if len(dates) > 0 {
		firstDate = dates[0]
	}
	var out *v1.TaskCreateOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		requirePhoto := 0
		if in.RequirePhoto {
			requirePhoto = 1
		}
		taskId, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).Data(map[string]any{
			"circle_id":        in.CircleId,
			"creator_user_id":  userId,
			"title":            in.Title,
			"notes":            in.Notes,
			"icon":             in.Icon,
			"tag_id":           in.TagId,
			"reward_stars":     in.RewardStars,
			"penalty_stars":    in.PenaltyStars,
			"penalty_enabled":  penaltyEnabledInt(in.PenaltyEnabled),
			"repeat_rule":      utils.DefaultString(in.RepeatRule, consts.TaskRepeatRuleNone),
			"repeat_config":    in.RepeatConfig,
			"repeat_end_count": in.RepeatEndCount,
			"start_date":       taskDefinitionDate(in.StartDate),
			"end_date":         taskDefinitionDate(in.EndDate),
			"time_limit":       utils.DefaultString(in.TimeLimit, consts.TaskTimeLimitAllDayMode),
			"time_limit_time":  strings.TrimSpace(in.TimeLimitTime),
			"deadline_at":      in.DeadlineAt,
			"reminder_config":  in.ReminderConfig,
			"require_photo":    requirePhoto,
			"status":           1,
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
			remindAt := reminderAtForOccurrence(reminder, date, firstDate, in.DeadlineAt)
			for _, memberId := range in.MemberIds {
				data := newTaskOccurrence(uint64(taskId), memberId, date, remindAt)
				if _, err = tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).Data(data).Insert(); err != nil {
					return err
				}
			}
		}
		// 通知被分配的新任务成员（排除创建者本人）。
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
				commoni18n.T(ctx, "new task notice"),
				commoni18n.Tf(ctx, "a new task was added", in.Title),
				consts.TaskNotifyTaskAdded, utils.Uint64String(uint64(taskId))); err != nil {
				return err
			}
		}
		out = &v1.TaskCreateOutput{TaskId: uint64(taskId)}
		return nil
	})
	return out, err
}

// taskDefinitionDate 将任务定义中未设置的日期保存为数据库 NULL。
func taskDefinitionDate(value string) any {
	date := strings.TrimSpace(value)
	if date == "" {
		return nil
	}
	return date
}

// penaltyEnabledInt 把惩罚开关转换为数据库的 0/1。
func penaltyEnabledInt(enabled bool) int {
	if enabled {
		return 1
	}
	return 0
}

// validateTaskTimeLimit 校验时间限制配置：custom 模式必须提供合法的 HH:mm 截止时间点。
func validateTaskTimeLimit(timeLimit, timeLimitTime string, deadlineAt int64) error {
	// deadlineAt 必须是秒级时间戳（0 表示未设置）；毫秒等非法值直接拒绝。
	if !utils.IsUnixSeconds(deadlineAt) {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deadlineAt must be Unix seconds")
	}
	if strings.TrimSpace(timeLimit) == consts.TaskTimeLimitCustomMode && deadlineAt <= 0 {
		return gerror.NewCode(gcode.CodeInvalidParameter, "deadlineAt is required for custom time limit")
	}
	return utils.ValidateClockTime(timeLimitTime)
}

// requirePhotoInt 把布尔值转换为数据库的 0/1。
func requirePhotoInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// UpdateTask 在同一事务中更新任务配置、成员分配和待完成实例。
func (s *sTask) UpdateTask(ctx context.Context, in v1.TaskUpdateReq) (*v1.TaskUpdateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	task, err := utils.TaskDB(ctx).Model(consts.TaskDefinitionTable).Ctx(ctx).
		Where("id", in.TaskId).Where("status", 1).Where("deleted_at", 0).Fields("circle_id").One()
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
	if err = validateTaskTagForCircle(ctx, task["circle_id"].Uint64(), in.TagId); err != nil {
		return nil, err
	}
	if err = validateTaskTimeLimit(in.TimeLimit, in.TimeLimitTime, in.DeadlineAt); err != nil {
		return nil, err
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 在同一把任务定义锁下读取旧配置并重排实例，串行处理同一任务的编辑。
		task, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).
			Where("id", in.TaskId).Where("status", 1).Where("deleted_at", 0).
			Fields("circle_id,start_date,end_date,repeat_rule,repeat_config,repeat_end_count,reminder_config").LockUpdate().One()
		if err != nil {
			return err
		}
		if task.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task not found")
		}
		reminderRaw, reminderChanged := effectiveReminderConfig(task["reminder_config"].String(), in.ReminderConfig)
		reminder, reminderErr := parseReminderConfig(reminderRaw)
		if reminderErr != nil {
			glog.Warningf(ctx, "ignore invalid reminderConfig on task update: %v", reminderErr)
			reminder = nil
		}
		if in.RepeatRule == "" {
			in.RepeatRule = task["repeat_rule"].String()
			if in.RepeatConfig == "" && in.RepeatEndCount == 0 {
				in.RepeatConfig = task["repeat_config"].String()
				in.RepeatEndCount = task["repeat_end_count"].Int()
			}
		}
		repeatRule := utils.DefaultString(in.RepeatRule, consts.TaskRepeatRuleNone)
		definitionData := map[string]any{
			"title":            in.Title,
			"notes":            in.Notes,
			"icon":             in.Icon,
			"tag_id":           in.TagId,
			"reward_stars":     in.RewardStars,
			"repeat_rule":      repeatRule,
			"repeat_config":    in.RepeatConfig,
			"repeat_end_count": in.RepeatEndCount,
			"penalty_stars":    in.PenaltyStars,
			"penalty_enabled":  penaltyEnabledInt(in.PenaltyEnabled),
			"time_limit":       utils.DefaultString(in.TimeLimit, consts.TaskTimeLimitAllDayMode),
			"time_limit_time":  strings.TrimSpace(in.TimeLimitTime),
			"deadline_at":      in.DeadlineAt,
			"require_photo":    requirePhotoInt(in.RequirePhoto),
		}
		if in.StartDate != nil {
			definitionData["start_date"] = taskDefinitionDate(*in.StartDate)
		}
		if in.EndDate != nil {
			definitionData["end_date"] = taskDefinitionDate(*in.EndDate)
		}
		if reminderChanged {
			definitionData["reminder_config"] = reminderRaw
		}
		if _, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).Where("id", in.TaskId).Data(definitionData).Update(); err != nil {
			return err
		}
		if in.MemberIds != nil {
			if len(in.MemberIds) > 0 {
				count, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
					WhereIn("id", in.MemberIds).Where("circle_id", task["circle_id"].Uint64()).Where("status", 1).Count()
				if err != nil {
					return err
				}
				if count != len(in.MemberIds) {
					return gerror.NewCode(gcode.CodeInvalidParameter, "member not found in circle")
				}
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
		}
		if in.StartDate != nil || in.EndDate != nil || repeatRule != task["repeat_rule"].String() ||
			in.RepeatConfig != task["repeat_config"].String() || in.RepeatEndCount != task["repeat_end_count"].Int() {
			if err := syncTaskSchedule(ctx, tx, in, task, repeatRule); err != nil {
				return err
			}
		}
		// 提醒配置或截止时间变更后，重算未完成任务实例的提醒时间。
		// 原配置存在且无法解析时跳过重算，避免把历史提醒误清除。
		if reminderChanged || reminderErr == nil {
			pending, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
				Fields("id,due_date,remind_sent").
				Where("task_id", in.TaskId).
				Where("status", consts.TaskOccurrencePending).All()
			if err != nil {
				return err
			}
			firstDate := ""
			if len(pending) > 0 && reminder != nil && reminder.Preset != consts.TaskReminderOnDeadline && reminder.Preset != consts.TaskReminderMinutesBeforeDeadline {
				// 日历提醒以首个实际实例为基准，每周任务的首个执行日可能晚于配置的开始日。
				first, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
					Where("task_id", in.TaskId).Fields("MIN(due_date) AS first_date").One()
				if err != nil {
					return err
				}
				firstDate = first["first_date"].String()
			}
			now := utils.NowUnix()
			for _, occurrence := range pending {
				remindAt := reminderAtForOccurrence(reminder, occurrence["due_date"].String(), firstDate, in.DeadlineAt)
				remindSent := occurrence["remind_sent"].Int()
				if remindAt > 0 && remindAt > now {
					remindSent = 0 // 新的未来提醒需要重新发送
				}
				if _, err = tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
					Where("id", occurrence["id"].Uint64()).
					Data(map[string]any{"remind_at": remindAt, "remind_sent": remindSent}).Update(); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.TaskUpdateOutput{TaskId: in.TaskId}, nil
}

// DeleteTask 管理员删除任务：软删任务定义，实例与星星流水保留作为历史账目。
// 列表、详情、完成/取消/重置、惩罚与到期提醒均按 status=1 过滤，删除后不再可操作。
func (s *sTask) DeleteTask(ctx context.Context, in v1.TaskDeleteReq) (*v1.TaskDeleteOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	task, err := utils.TaskDB(ctx).Model(consts.TaskDefinitionTable).Ctx(ctx).
		Where("id", in.TaskId).Where("status", 1).Where("deleted_at", 0).One()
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
	// CAS 软删：仅当状态仍为正常时生效，防止并发重复删除。
	result, err := utils.TaskDB(ctx).Model(consts.TaskDefinitionTable).Ctx(ctx).
		Where("id", in.TaskId).Where("status", 1).Where("deleted_at", 0).
		Data(map[string]any{"status": 0, "deleted_at": utils.NowUnix()}).Update()
	if err != nil {
		return nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, gerror.NewCode(gcode.CodeNotFound, "task not found")
	}
	return &v1.TaskDeleteOutput{TaskId: in.TaskId}, nil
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
	// 成员筛选必须属于本圈子，防止跨圈子误查。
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
	model := utils.TaskDB(ctx).Model(consts.TaskOccurrenceTable+" o").Ctx(ctx).
		LeftJoin(consts.TaskDefinitionTable+" t", "t.id = o.task_id").
		LeftJoin(consts.TaskCompletionTable+" c", "c.occurrence_id = o.id").
		Fields("t.id AS task_id,o.id AS occurrence_id,o.member_id,t.title,t.icon,t.tag_id,o.due_date,t.time_limit_time,t.deadline_at,t.penalty_stars,t.penalty_enabled,t.repeat_end_count,o.penalty_applied,o.status,t.reward_stars,t.require_photo,t.repeat_rule,t.reminder_config,t.time_limit,t.notes,c.photo_asset_id").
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
	limit, offset := utils.NormalizePage(in.Limit, in.Offset)
	records, err := model.OrderAsc("o.due_date").OrderAsc("o.id").Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	records, hasMore, nextOffset := utils.PageSlice(records, limit, offset)
	// 批量补齐标签展示信息，避免 LEFT JOIN tag 在无标签任务上被 ORM 过滤。
	tagIds := make([]uint64, 0)
	for _, record := range records {
		if id := record["tag_id"].Uint64(); id > 0 {
			tagIds = append(tagIds, id)
		}
	}
	tagInfo := map[uint64]gdb.Record{}
	if len(tagIds) > 0 {
		tagRows, err := utils.TaskDB(ctx).Model(consts.TaskTagTable).Ctx(ctx).
			WhereIn("id", tagIds).Where("deleted_at", 0).Fields("id,name,color,icon").All()
		if err != nil {
			return nil, err
		}
		for _, row := range tagRows {
			tagInfo[row["id"].Uint64()] = row
		}
	}
	// 批量解析完成图片的 URL：纯数字编号走 upload_file 表，历史数据中直接存 URL 的原样返回。
	photoInfo := map[string]string{}
	photoIds := make([]string, 0)
	for _, record := range records {
		// 只有已完成的任务展示完成照片；已取消的任务保留 completion 仅作审计，不对外展示。
		if record["status"].String() != consts.TaskOccurrenceCompleted {
			continue
		}
		photoId := strings.TrimSpace(record["photo_asset_id"].String())
		if photoId == "" {
			continue
		}
		if _, err := strconv.ParseUint(photoId, 10, 64); err == nil {
			photoIds = append(photoIds, photoId)
		} else {
			photoInfo[photoId] = photoId // 历史数据：字段本身就是 URL
		}
	}
	if len(photoIds) > 0 {
		fileRows, err := utils.TaskDB(ctx).Model(consts.TaskUploadFileTable).Ctx(ctx).
			WhereIn("id", photoIds).Fields("id,file_url").All()
		if err != nil {
			return nil, err
		}
		for _, row := range fileRows {
			photoInfo[row["id"].String()] = row["file_url"].String()
		}
	}
	items := make([]v1.TaskListItem, 0, len(records))
	for _, record := range records {
		tagId := record["tag_id"].Uint64()
		tagName, tagColor, tagIcon := "", "", ""
		if tag := tagInfo[tagId]; tag != nil {
			tagName = tag["name"].String()
			tagColor = tag["color"].String()
			tagIcon = tag["icon"].String()
		}
		photoUrl := ""
		if record["status"].String() == consts.TaskOccurrenceCompleted {
			photoUrl = photoInfo[strings.TrimSpace(record["photo_asset_id"].String())]
		}
		items = append(items, v1.TaskListItem{
			TaskId:         record["task_id"].Uint64(),
			OccurrenceId:   record["occurrence_id"].Uint64(),
			MemberId:       record["member_id"].Uint64(),
			Title:          record["title"].String(),
			Icon:           record["icon"].String(),
			TagId:          record["tag_id"].Uint64(),
			TagName:        tagName,
			TagColor:       tagColor,
			TagIcon:        tagIcon,
			DueDate:        record["due_date"].String(),
			TimeLimitTime:  record["time_limit_time"].String(),
			DeadlineAt:     record["deadline_at"].Int64(),
			PenaltyStars:   record["penalty_stars"].Int(),
			PenaltyEnabled: record["penalty_enabled"].Int() == 1,
			PenaltyApplied: record["penalty_applied"].Int() == 1,
			RepeatEndCount: record["repeat_end_count"].Int(),
			Status:         record["status"].String(),
			RewardStars:    record["reward_stars"].Int(),
			PhotoUrl:       photoUrl,
			RequirePhoto:   record["require_photo"].Int() == 1,
			HasRepeat:      strings.TrimSpace(record["repeat_rule"].String()) != consts.TaskRepeatRuleNone,
			HasReminder:    strings.TrimSpace(record["reminder_config"].String()) != "" || record["time_limit"].String() == consts.TaskTimeLimitCustomMode,
			HasNotes:       strings.TrimSpace(record["notes"].String()) != "",
		})
	}
	return &v1.TaskListOutput{List: items, HasMore: hasMore, NextOffset: nextOffset}, nil
}

// CompleteTask 仅允许完成 UTC 当天的任务，在事务内写完成记录并增加星星。
func (s *sTask) CompleteTask(ctx context.Context, in v1.TaskCompleteReq) (*v1.TaskCompleteOutput, error) {
	var out *v1.TaskCompleteOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		occurrence, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Fields("status,version,task_id,member_id,due_date,penalty_applied").
			Where("id", in.OccurrenceId).One()
		if err != nil {
			return err
		}
		if occurrence.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task occurrence not found")
		}
		status := occurrence["status"].String()
		if status != consts.TaskOccurrencePending && status != consts.TaskOccurrenceCancelled {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence is not pending")
		}
		now := utils.NowUTC()
		if err := validateTaskCompletionDate(occurrence["due_date"].String(), now); err != nil {
			return err
		}
		// 限时任务超时后已扣惩罚，按产品规则不可补做。
		if occurrence["penalty_applied"].Int() == 1 {
			return gerror.NewCode(gcode.CodeInvalidParameter, "overdue task cannot be completed")
		}
		definition, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).
			Where("id", occurrence["task_id"]).Where("status", 1).Where("deleted_at", 0).One()
		if err != nil {
			return err
		}
		if definition.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task definition not found")
		}
		if definition["require_photo"].Int() == 1 && strings.TrimSpace(in.PhotoAssetId) == "" {
			return gerror.NewCode(gcode.CodeInvalidParameter, "photo proof is required")
		}
		// 校验照片凭证归属，防止引用其他成员的文件。
		completeUserId, err := currentUserId(ctx)
		if err != nil {
			return err
		}
		photoAssetId, err := validatePhotoAsset(ctx, tx, in.PhotoAssetId, completeUserId, occurrence["member_id"].Uint64(), consts.TaskUploadUsageTaskPhoto)
		if err != nil {
			return err
		}
		version := occurrence["version"].Int()
		result, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", in.OccurrenceId).Where("status", status).Where("version", version).Where("penalty_applied", 0).
			Data(map[string]any{"status": consts.TaskOccurrenceCompleted, "version": version + 1}).Update()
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
		// 旧版撤销会保留原完成记录，首次重新完成时清除旧记录以释放唯一键。
		if status == consts.TaskOccurrenceCancelled {
			if _, err = tx.Model(consts.TaskCompletionTable).Ctx(ctx).Where("occurrence_id", in.OccurrenceId).Delete(); err != nil {
				return err
			}
		}
		memberId := occurrence["member_id"].Uint64()
		if _, err = tx.Model(consts.TaskCompletionTable).Ctx(ctx).Data(map[string]any{
			"occurrence_id":  in.OccurrenceId,
			"member_id":      memberId,
			"photo_asset_id": photoAssetId,
			"note":           in.Note,
			"completed_at":   now.Unix(),
		}).Insert(); err != nil {
			return err
		}
		reward := definition["reward_stars"].Int()
		balance := 0
		if reward > 0 {
			balance, err = changeStarBalance(ctx, tx, memberId, reward, consts.TaskLedgerTaskCompletion,
				commoni18n.Tf(ctx, "complete task", definition["title"].String()), utils.Uint64String(in.OccurrenceId))
			if err != nil {
				return err
			}
		}
		// 通知管理员：成员完成任务。
		memberRecord, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", memberId).Fields("display_name").One()
		if err != nil {
			return err
		}
		actorName := memberRecord["display_name"].String()
		if actorName == "" {
			actorName = "Member"
		}
		if err = s.notifyCircleManagers(ctx, tx, definition["circle_id"].Uint64(),
			commoni18n.Tf(ctx, "task completed notice", actorName),
			commoni18n.Tf(ctx, "member completed task", actorName, definition["title"].String()),
			consts.TaskNotifyTaskCompleted, utils.Uint64String(in.OccurrenceId)); err != nil {
			return err
		}
		out = &v1.TaskCompleteOutput{OccurrenceId: in.OccurrenceId, StarBalance: balance}
		return nil
	})
	return out, err
}

// validateTaskCompletionDate 校验任务实例的日期是否与当前 UTC 日历日期一致。
func validateTaskCompletionDate(dueDate string, now time.Time) error {
	if dateOnly(dueDate) != now.UTC().Format(consts.DateLayout) {
		return gerror.NewCode(gcode.CodeInvalidParameter, "only today's tasks can be completed")
	}
	return nil
}

// CancelTask 撤销任务完成，在同一事务内恢复待完成、记录撤销并冲正星星。
func (s *sTask) CancelTask(ctx context.Context, in v1.TaskCancelReq) (*v1.TaskCancelOutput, error) {
	var out *v1.TaskCancelOutput
	err := utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		occurrence, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Fields("status,version,task_id,member_id").
			Where("id", in.OccurrenceId).One()
		if err != nil {
			return err
		}
		if occurrence.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task occurrence not found")
		}
		// 校验当前登录用户是 occurrence 的所属成员本人，防止跨成员取消并冒扣他人星星。
		// 管理员代为重置请走 ResetTask，CancelTask 仅允许成员本人撤销自己的完成。
		cancelUserId, err := currentUserId(ctx)
		if err != nil {
			return err
		}
		assignee, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", occurrence["member_id"].Uint64()).Fields("user_id").One()
		if err != nil {
			return err
		}
		if assignee.IsEmpty() || assignee["user_id"].Uint64() != cancelUserId {
			return gerror.NewCode(gcode.CodeNotAuthorized, "not the assigned member")
		}
		if occurrence["status"].String() != consts.TaskOccurrenceCompleted {
			return gerror.NewCode(gcode.CodeInvalidParameter, "task occurrence is not completed")
		}
		definition, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).
			Where("id", occurrence["task_id"]).Where("status", 1).Where("deleted_at", 0).One()
		if err != nil {
			return err
		}
		if definition.IsEmpty() {
			return gerror.NewCode(gcode.CodeNotFound, "task definition not found")
		}
		// 校验状态和版本，避免并发撤销误扣后一次完成的星星。
		version := occurrence["version"].Int()
		cancelResult, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", in.OccurrenceId).Where("status", consts.TaskOccurrenceCompleted).Where("version", version).
			Data(map[string]any{"status": consts.TaskOccurrencePending, "version": version + 1}).Update()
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
		if _, err = tx.Model(consts.TaskCompletionTable).Ctx(ctx).Where("occurrence_id", in.OccurrenceId).Delete(); err != nil {
			return err
		}
		memberId := occurrence["member_id"].Uint64()
		// 取消表按实例保存最近一次撤销，历次星星冲正保留在流水中。
		if _, err = tx.Model(consts.TaskCancellationTable).Ctx(ctx).Data(map[string]any{
			"occurrence_id": in.OccurrenceId,
			"member_id":     memberId,
			"reason":        in.Reason,
			"cancelled_at":  utils.NowUnix(),
		}).OnConflict("occurrence_id").OnDuplicate("member_id", "reason", "cancelled_at").Save(); err != nil {
			return err
		}
		reward := definition["reward_stars"].Int()
		balance := 0
		if reward > 0 {
			balance, err = changeStarBalance(ctx, tx, memberId, -reward, consts.TaskLedgerTaskCancel,
				commoni18n.Tf(ctx, "cancel task", definition["title"].String()), utils.Uint64String(in.OccurrenceId))
			if err != nil {
				return err
			}
		}
		// 通知管理员：成员撤销/重置了任务完成状态。
		cancelMember, err := tx.Model(consts.TaskCircleMemberTable).Ctx(ctx).
			Where("id", memberId).Fields("display_name").One()
		if err != nil {
			return err
		}
		cancelActorName := cancelMember["display_name"].String()
		if cancelActorName == "" {
			cancelActorName = "Member"
		}
		if err = s.notifyCircleManagers(ctx, tx, definition["circle_id"].Uint64(),
			commoni18n.Tf(ctx, "task reset notice content", cancelActorName),
			commoni18n.Tf(ctx, "member reset task", cancelActorName, definition["title"].String()),
			consts.TaskNotifyTaskReset, utils.Uint64String(in.OccurrenceId)); err != nil {
			return err
		}
		out = &v1.TaskCancelOutput{OccurrenceId: in.OccurrenceId, StarBalance: balance}
		return nil
	})
	return out, err
}

// expandTaskDates 按重复规则展开任务日期列表。
func expandTaskDates(repeatRule, repeatConfig, startDate, endDate string, repeatEndCount int) ([]string, error) {
	start := utils.NowUTC().Truncate(24 * time.Hour)
	if strings.TrimSpace(startDate) != "" {
		parsed, err := time.Parse(consts.DateLayout, strings.TrimSpace(startDate))
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid startDate")
		}
		start = parsed
	}
	rule := utils.DefaultString(repeatRule, consts.TaskRepeatRuleNone)
	limitDate := start.AddDate(0, 0, maxTaskOccurrenceDays-1)
	if strings.TrimSpace(endDate) != "" {
		parsed, err := time.Parse(consts.DateLayout, strings.TrimSpace(endDate))
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid endDate")
		}
		if rule == consts.TaskRepeatRuleNone {
			return []string{parsed.Format(consts.DateLayout)}, nil
		}
		if parsed.Before(limitDate) {
			limitDate = parsed
		}
	}
	if rule == consts.TaskRepeatRuleNone {
		return []string{start.Format(consts.DateLayout)}, nil
	}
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
		if len(dates) >= maxTaskOccurrenceDays || (repeatEndCount > 0 && len(dates) >= repeatEndCount) {
			break
		}
	}
	return dates, nil
}
