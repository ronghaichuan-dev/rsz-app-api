package task

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/glog"

	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// SendDailyReminders 按用户设置的本地时区发送每日提醒。
// 由 server 层 cron 每分钟调用；每个用户每个当地日期只发送一次，
// 通过 task_daily_reminder_delivery 的唯一索引保证多副本部署下幂等。
func (s *sTask) SendDailyReminders(ctx context.Context) error {
	settings, err := utils.TaskDB(ctx).Model(consts.TaskUserSettingTable+" s").Ctx(ctx).
		Fields("s.user_id,s.daily_reminder_time,s.daily_reminder_timezone").
		Where("s.daily_reminder_enabled", 1).
		Where("s.notify_enabled", 1).
		All()
	if err != nil {
		return err
	}
	for _, setting := range settings {
		userId := setting["user_id"].Uint64()
		timezone := utils.DefaultString(setting["daily_reminder_timezone"].String(), consts.TaskDefaultDailyReminderTimezone)
		reminderTime := utils.DefaultString(setting["daily_reminder_time"].String(), consts.TaskDefaultDailyReminderTime)
		location, err := time.LoadLocation(timezone)
		if err != nil {
			glog.Warningf(ctx, "send daily reminder failed for user %d: invalid timezone %s", userId, timezone)
			continue
		}
		localNow := time.Now().In(location)
		// 只在该当地日期的提醒时刻之后发送，避免提前推送。
		if localNow.Format("15:04") < reminderTime {
			continue
		}
		localDate := localNow.Format(consts.DateLayout)
		if err = sendDailyReminderForDate(ctx, userId, localDate); err != nil {
			glog.Warningf(ctx, "send daily reminder failed for user %d on %s: %v", userId, localDate, err)
		}
	}
	return nil
}

// sendDailyReminderForDate 用唯一索引抢占当日发送权，并在同一事务内写通知。
func sendDailyReminderForDate(ctx context.Context, userId uint64, localDate string) error {
	now := utils.NowUnix()
	return utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Exec(
			"INSERT IGNORE INTO "+consts.TaskDailyReminderDeliveryTable+" (user_id,local_date,created_at) VALUES(?,?,?)",
			userId, localDate, now)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if rows == 0 {
			return nil // 当天已发送
		}
		count, err := tx.Model(consts.TaskOccurrenceTable+" o").Ctx(ctx).
			LeftJoin(consts.TaskAssignmentTable+" a", "a.task_id = o.task_id").
			LeftJoin(consts.TaskCircleMemberTable+" m", "m.id = a.member_id").
			LeftJoin(consts.TaskDefinitionTable+" d", "d.id = o.task_id").
			Where("m.user_id", userId).
			Where("m.status", 1).
			Where("d.status", 1).
			Where("o.status", consts.TaskOccurrencePending).
			Where("o.due_date", localDate).
			Count()
		if err != nil {
			return err
		}
		content := commoni18n.Tf(ctx, "You have %d tasks due today", count)
		return insertNotification(ctx, tx, userId, 0,
			commoni18n.T(ctx, "Daily reminder"), content,
			consts.TaskNotifyDailyReminder, "")
	})
}
