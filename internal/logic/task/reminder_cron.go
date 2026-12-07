package task

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/glog"

	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// SendTaskReminders 扫描到达提醒时间的待完成任务实例，给被分配成员写一条通知。
// 由 server 层 cron 每分钟调用；remind_sent 用 CAS 保证多副本下只发送一次。
func (s *sTask) SendTaskReminders(ctx context.Context) error {
	now := utils.NowUnix()
	records, err := utils.TaskDB(ctx).Model(consts.TaskOccurrenceTable+" o").Ctx(ctx).
		LeftJoin(consts.TaskDefinitionTable+" d", "d.id = o.task_id").
		LeftJoin(consts.TaskCircleMemberTable+" m", "m.id = o.member_id").
		Fields("o.id AS occurrence_id,d.circle_id,d.title,m.user_id AS user_id").
		Where("o.status", consts.TaskOccurrencePending).
		Where("d.status", 1).
		Where("o.remind_sent", 0).
		WhereGT("o.remind_at", 0).
		WhereLTE("o.remind_at", now).
		WhereGTE("o.remind_at", now-3600).
		Limit(500).All()
	if err != nil {
		return err
	}
	for _, record := range records {
		occurrenceId := record["occurrence_id"].Uint64()
		if err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			result, err := tx.Model(consts.TaskOccurrenceTable).Ctx(ctx).
				Where("id", occurrenceId).
				Where("remind_sent", 0).
				Data(map[string]any{"remind_sent": 1}).Update()
			if err != nil {
				return err
			}
			rows, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if rows == 0 {
				return nil // 已被其他实例发送
			}
			userId := record["user_id"].Uint64()
			if userId == 0 {
				return nil // 成员已移除，标记已处理但不写通知
			}
			return insertNotification(ctx, tx, userId, record["circle_id"].Uint64(),
				commoni18n.T(ctx, "Task reminder"),
				commoni18n.Tf(ctx, "Time to do task: %s", record["title"].String()),
				consts.TaskNotifyTaskReminder, utils.Uint64String(occurrenceId))
		}); err != nil {
			glog.Warningf(ctx, "send task reminder failed for occurrence %d: %v", occurrenceId, err)
		}
	}
	return nil
}
