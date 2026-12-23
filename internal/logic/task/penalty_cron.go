package task

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/glog"

	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// dueTaskPenalties 筛选截止时间已到、待完成且尚未执行扣星的实例。
func dueTaskPenalties(occurrences *gdb.Model, now int64) *gdb.Model {
	// 重复实例每晚一天就将截止时间平移 86400 秒，旧任务以成员首个实例的日期为基准。
	firstDate := "(SELECT MIN(first_o.due_date) FROM " + consts.TaskOccurrenceTable + " first_o " +
		"WHERE first_o.task_id = o.task_id AND first_o.member_id = o.member_id)"
	return occurrences.InnerJoin(consts.TaskDefinitionTable+" d", "d.id = o.task_id").
		Where("o.status", consts.TaskOccurrencePending).
		Where("o.penalty_applied", 0).
		Where("d.status", 1).
		Where("d.deleted_at", 0).
		Where("d.time_limit", consts.TaskTimeLimitCustomMode).
		Where("d.penalty_enabled", 1).
		WhereGT("d.penalty_stars", 0).
		WhereGT("d.deadline_at", 0).
		WhereLTE("d.deadline_at", now).
		Where("d.deadline_at + IF(d.repeat_rule = ?, 0, 86400 * GREATEST(DATEDIFF(o.due_date, COALESCE(d.start_date, "+firstDate+")), 0)) <= ?",
			consts.TaskRepeatRuleNone, now)
}

// ApplyTaskPenalties 每分钟分批处理超时未完成的任务实例，重复扫描时每个实例只扣一次。
func (s *sTask) ApplyTaskPenalties(ctx context.Context) error {
	now := utils.NowUnix()
	occurrences := utils.TaskDB(ctx).Model(consts.TaskOccurrenceTable + " o").Ctx(ctx)
	records, err := dueTaskPenalties(occurrences, now).Fields("o.id,o.task_id").Limit(500).All()
	if err != nil {
		return err
	}
	for _, record := range records {
		occurrenceId := record["id"].Uint64()
		if err = applyPenaltyOnce(ctx, occurrenceId, record["task_id"].Uint64(), now); err != nil {
			glog.Warningf(ctx, "apply penalty failed for occurrence %d: %v", occurrenceId, err)
		}
	}
	return nil
}

// applyPenaltyOnce 在事务中重新核对扣星规则，原子标记实例、扣减余额并写流水。
func applyPenaltyOnce(ctx context.Context, occurrenceId, taskId uint64, now int64) error {
	return utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 按编辑任务的顺序先锁任务定义，确保按当前截止时间、开关和星星数扣星。
		definition, err := tx.Model(consts.TaskDefinitionTable).Ctx(ctx).
			Fields("id").Where("id", taskId).LockShared().One()
		if err != nil || definition.IsEmpty() {
			return err
		}
		occurrences := tx.Model(consts.TaskOccurrenceTable + " o").Ctx(ctx)
		occurrence, err := dueTaskPenalties(occurrences, now).
			Fields("o.member_id,o.version,d.penalty_stars").
			Where("o.id", occurrenceId).Where("o.task_id", taskId).One()
		if err != nil || occurrence.IsEmpty() {
			return err
		}
		result, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", occurrenceId).
			Where("status", consts.TaskOccurrencePending).
			Where("version", occurrence["version"].Int()).
			Where("penalty_applied", 0).
			Data(map[string]any{"penalty_applied": 1, "penalty_applied_at": utils.NowUnix()}).Update()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return nil // 实例状态已被其他事务处理，下一轮重新扫描。
		}
		_, err = changeStarBalance(ctx, tx, occurrence["member_id"].Uint64(), -occurrence["penalty_stars"].Int(), consts.TaskLedgerTaskPenalty,
			commoni18n.T(ctx, "task penalty"), utils.Uint64String(occurrenceId))
		return err
	})
}

// NotifyDueSoonTasks 扫描截止时间前 1 小时内仍未完成的任务，通知管理员"任务即将过期"。
// 每个 occurrence 只提醒一次（按 notification 表的 notify_type+reference_id 去重）。
func (s *sTask) NotifyDueSoonTasks(ctx context.Context) error {
	now := utils.NowUnix()
	windowEnd := now + 3600
	records, err := utils.TaskDB(ctx).Model(consts.TaskOccurrenceTable+" o").Ctx(ctx).
		LeftJoin(consts.TaskDefinitionTable+" d", "d.id = o.task_id").
		Fields("o.id AS occurrence_id,d.title,d.circle_id").
		Where("o.status", consts.TaskOccurrencePending).
		Where("d.status", 1).
		Where("d.time_limit", consts.TaskTimeLimitCustomMode).
		WhereGT("d.deadline_at", now).
		WhereLTE("d.deadline_at", windowEnd).
		Limit(500).All()
	if err != nil {
		return err
	}
	for _, record := range records {
		occurrenceId := record["occurrence_id"].Uint64()
		// 去重：同一 occurrence 只提醒一次。
		count, err := utils.TaskDB(ctx).Model(consts.TaskNotificationTable).Ctx(ctx).
			Where("notify_type", consts.TaskNotifyTaskDueSoon).
			Where("reference_id", utils.Uint64String(occurrenceId)).Count()
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			return s.notifyCircleManagers(ctx, tx, record["circle_id"].Uint64(),
				commoni18n.T(ctx, "task due soon notice"),
				commoni18n.Tf(ctx, "task is due soon", record["title"].String()),
				consts.TaskNotifyTaskDueSoon, utils.Uint64String(occurrenceId))
		})
		if err != nil {
			glog.Warningf(ctx, "notify due soon failed for occurrence %d: %v", occurrenceId, err)
		}
	}
	return nil
}
