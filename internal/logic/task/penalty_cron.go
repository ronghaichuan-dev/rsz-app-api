package task

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/glog"

	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// ApplyTaskPenalties 扫描所有超时未完成且未扣惩罚的任务实例，原子扣星并写流水。
// 由 server 层的 cron 每分钟调用；可安全重复执行，每条 occurrence 用 CAS 保证只扣一次。
func (s *sTask) ApplyTaskPenalties(ctx context.Context) error {
	now := utils.NowUnix()
	// 截止时间已存为绝对秒级时间戳，直接用 SQL 比较，不再依赖时区换算。
	records, err := utils.TaskDB(ctx).Model(consts.TaskOccurrenceTable+" o").Ctx(ctx).
		LeftJoin(consts.TaskDefinitionTable+" d", "d.id = o.task_id").
		Fields("o.id AS occurrence_id,o.member_id,d.penalty_stars").
		Where("o.status", consts.TaskOccurrencePending).
		Where("o.penalty_applied", 0).
		Where("d.status", 1).
		Where("d.time_limit", consts.TaskTimeLimitCustomMode).
		Where("d.penalty_enabled", 1).
		WhereGT("d.penalty_stars", 0).
		WhereGT("d.deadline_at", 0).
		WhereLTE("d.deadline_at", now).
		Limit(500).All()
	if err != nil {
		return err
	}
	for _, record := range records {
		if err = applyPenaltyOnce(ctx, record["occurrence_id"].Uint64(), record["member_id"].Uint64(), record["penalty_stars"].Int()); err != nil {
			glog.Warningf(ctx, "apply penalty failed for occurrence %d: %v", record["occurrence_id"].Uint64(), err)
		}
	}
	return nil
}

// resolvePenaltyDeadline 把任务所属日期 + 截止时间点（按圈子时区）转成 UTC 绝对时间。
func resolvePenaltyDeadline(dueDate, clock, timezone string) (time.Time, error) {
	loc, err := time.LoadLocation(strings.TrimSpace(timezone))
	if err != nil {
		return time.Time{}, err
	}
	day, err := time.ParseInLocation(consts.DateLayout, dueDate, loc)
	if err != nil {
		return time.Time{}, err
	}
	parts := strings.Split(strings.TrimSpace(clock), ":")
	hour, minute := 0, 0
	if len(parts) == 2 {
		hour, minute = atoiSafe(parts[0]), atoiSafe(parts[1])
	}
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, loc).UTC(), nil
}

// atoiSafe 简单解析两位数字，失败返回 0（调用前已校验格式）。
func atoiSafe(text string) int {
	value := 0
	for _, r := range strings.TrimSpace(text) {
		if r < '0' || r > '9' {
			return 0
		}
		value = value*10 + int(r-'0')
	}
	return value
}

// applyPenaltyOnce 用 CAS 标记惩罚已扣，并在同一事务里扣星写流水。
func applyPenaltyOnce(ctx context.Context, occurrenceId, memberId uint64, stars int) error {
	if stars <= 0 {
		return nil
	}
	return utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
			Where("id", occurrenceId).
			Where("status", consts.TaskOccurrencePending).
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
			return nil // 已被其他实例扣过，幂等跳过
		}
		_, err = changeStarBalance(ctx, tx, memberId, -stars, consts.TaskLedgerTaskPenalty,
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
				commoni18n.Tf(ctx, "task is due soon: %s", record["title"].String()),
				consts.TaskNotifyTaskDueSoon, utils.Uint64String(occurrenceId))
		})
		if err != nil {
			glog.Warningf(ctx, "notify due soon failed for occurrence %d: %v", occurrenceId, err)
		}
	}
	return nil
}
