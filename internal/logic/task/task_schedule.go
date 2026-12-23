package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
)

// newTaskOccurrence 构造新生成的待完成实例。
func newTaskOccurrence(taskId, memberId uint64, dueDate string, remindAt int64) map[string]any {
	return map[string]any{
		"task_id":     taskId,
		"member_id":   memberId,
		"due_date":    dueDate,
		"status":      consts.TaskOccurrencePending,
		"version":     1,
		"remind_at":   remindAt,
		"remind_sent": 0,
	}
}

// syncTaskSchedule 按新排期同步待完成实例，保留已处理实例和星星流水引用。
func syncTaskSchedule(ctx context.Context, tx gdb.TX, in v1.TaskUpdateReq, task gdb.Record, repeatRule string) error {
	assignments, err := tx.Model(consts.TaskAssignmentTable+" a").Ctx(ctx).
		InnerJoin(consts.TaskCircleMemberTable+" m", "m.id = a.member_id").
		Fields("a.member_id").Where("a.task_id", in.TaskId).
		Where("m.circle_id", task["circle_id"].Uint64()).Where("m.status", 1).All()
	if err != nil {
		return err
	}
	// 先锁实例，防止重排时并发完成或撤销，产生失去实例引用的历史记录。
	occurrences, err := tx.Model(consts.TaskOccurrenceTable+" o").Ctx(ctx).
		LeftJoin(consts.TaskCancellationTable+" c", "c.occurrence_id = o.id").
		Fields("o.id,o.member_id,o.due_date,o.status,o.penalty_applied,c.id AS cancellation_id").
		Where("o.task_id", in.TaskId).LockUpdate().All()
	if err != nil {
		return err
	}
	startDate, endDate := dateOnly(task["start_date"].String()), dateOnly(task["end_date"].String())
	if in.StartDate != nil {
		startDate = strings.TrimSpace(*in.StartDate)
	} else if startDate == "" {
		// 旧版本可能只存了实例日期，沿用最早实例日期作为重排起点。
		for _, occurrence := range occurrences {
			date := dateOnly(occurrence["due_date"].String())
			if startDate == "" || date < startDate {
				startDate = date
			}
		}
	}
	if in.EndDate != nil {
		endDate = strings.TrimSpace(*in.EndDate)
	}
	dates, err := expandTaskDates(repeatRule, in.RepeatConfig, startDate, endDate, in.RepeatEndCount)
	if err != nil {
		return err
	}
	return reconcileTaskOccurrences(ctx, tx, in.TaskId, assignments, occurrences, dates,
		repeatRule == consts.TaskRepeatRuleNone && task["repeat_rule"].String() == consts.TaskRepeatRuleNone)
}

// reconcileTaskOccurrences 原位改期单次任务，按成员和日期增删重复任务的待办实例。
func reconcileTaskOccurrences(ctx context.Context, tx gdb.TX, taskId uint64, assignments, occurrences gdb.Result, dates []string, singleTask bool) error {
	desired := make(map[uint64]map[string]struct{}, len(assignments))
	for _, assignment := range assignments {
		memberId := assignment["member_id"].Uint64()
		desired[memberId] = make(map[string]struct{}, len(dates))
		for _, date := range dates {
			desired[memberId][date] = struct{}{}
		}
	}
	stale := make(gdb.Result, 0)
	for _, occurrence := range occurrences {
		memberId := occurrence["member_id"].Uint64()
		date := dateOnly(occurrence["due_date"].String())
		if occurrence["status"].String() != consts.TaskOccurrencePending || occurrence["penalty_applied"].Int() != 0 {
			if singleTask {
				delete(desired, memberId) // 单次任务已经处理，保留原日期和结果。
			} else {
				delete(desired[memberId], date)
			}
			continue
		}
		if _, keep := desired[memberId][date]; keep {
			delete(desired[memberId], date)
			continue
		}
		stale = append(stale, occurrence)
	}
	var moveIds, deleteIds []uint64
	for _, occurrence := range stale {
		id := occurrence["id"].Uint64()
		memberId := occurrence["member_id"].Uint64()
		if singleTask && len(dates) == 1 {
			if _, move := desired[memberId][dates[0]]; move {
				moveIds = append(moveIds, id)
				delete(desired[memberId], dates[0])
				continue
			}
		}
		if occurrence["cancellation_id"].Uint64() == 0 {
			deleteIds = append(deleteIds, id)
		}
	}
	model := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).Safe()
	if len(moveIds) > 0 {
		if _, err := model.WhereIn("id", moveIds).
			Data(map[string]any{"due_date": dates[0], "version": gdb.Raw("version + 1")}).Update(); err != nil {
			return err
		}
	}
	if len(deleteIds) > 0 {
		if _, err := model.WhereIn("id", deleteIds).Delete(); err != nil {
			return err
		}
	}
	var inserts []map[string]any
	for memberId, remainingDates := range desired {
		for date := range remainingDates {
			// 新实例的提醒时间由更新流程统一计算。
			inserts = append(inserts, newTaskOccurrence(taskId, memberId, date, 0))
		}
	}
	if len(inserts) > 0 {
		_, err := model.Data(inserts).Insert()
		return err
	}
	return nil
}
