package task

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// reminderConfig 是接口 reminderConfig 字符串解析后的结构。
// 时间点由前端按手机本地时区算出绝对秒，服务端只做实例展开与平移，不依赖服务器时区。
type reminderConfig struct {
	Preset    string `json:"preset"`
	Amount    int    `json:"amount"`
	TimeOfDay string `json:"timeOfDay"`
	RemindAt  int64  `json:"remindAt"`
}

// parseReminderConfig 解析提醒配置；空串表示不提醒。
func parseReminderConfig(raw string) (*reminderConfig, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var cfg reminderConfig
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &cfg); err != nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid reminderConfig")
	}
	switch cfg.Preset {
	case consts.TaskReminderSameDay, consts.TaskReminderDaysBeforeStart,
		consts.TaskReminderOnDeadline, consts.TaskReminderMinutesBeforeDeadline,
		consts.TaskReminderCustom:
	default:
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid reminderConfig preset")
	}
	switch cfg.Preset {
	case consts.TaskReminderDaysBeforeStart, consts.TaskReminderCustom:
		// 离线滚轮统一为当天(0)到提前 30 天；快捷项只是 0/1/3/7 的预设。
		if cfg.Amount < 0 || cfg.Amount > 30 {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid reminderConfig amount")
		}
	case consts.TaskReminderMinutesBeforeDeadline:
		if cfg.Amount < 0 || cfg.Amount > 10080 {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid reminderConfig amount")
		}
	}
	if !utils.IsUnixSeconds(cfg.RemindAt) || cfg.RemindAt <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid reminderConfig remindAt")
	}
	if cfg.Preset == consts.TaskReminderCustom {
		if _, err := time.Parse("15:04", strings.TrimSpace(cfg.TimeOfDay)); err != nil {
			return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid reminderConfig timeOfDay")
		}
	}
	return &cfg, nil
}

// effectiveReminderConfig 处理更新任务的三种传参语义：
// 不传（nil）保留原配置；传空串清除；传 JSON 字符串更新。
func effectiveReminderConfig(existing string, incoming *string) (raw string, changed bool) {
	if incoming != nil {
		return *incoming, true
	}
	return existing, false
}

// reminderAtForOccurrence 计算某个任务实例的绝对提醒时间。
// 截止类预设直接用 deadlineAt；其余预设以首个实例的 remindAt 为锚点按日历日差平移。
func reminderAtForOccurrence(cfg *reminderConfig, dueDate, firstDate string, deadlineAt int64) int64 {
	if cfg == nil {
		return 0
	}
	switch cfg.Preset {
	case consts.TaskReminderOnDeadline:
		if deadlineAt > 0 {
			return deadlineAt
		}
		return cfg.RemindAt
	case consts.TaskReminderMinutesBeforeDeadline:
		base := cfg.RemindAt
		if deadlineAt > 0 {
			base = deadlineAt
		}
		return base - int64(cfg.Amount)*60
	default:
		if firstDate == "" {
			firstDate = dueDate
		}
		return cfg.RemindAt + int64(calendarDayDiff(dateOnly(firstDate), dateOnly(dueDate)))*86400
	}
}

// dateOnly 把数据库 DATE/DATETIME 文本统一成 yyyy-MM-dd。
func dateOnly(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 10 {
		return value[:10]
	}
	return value
}

// calendarDayDiff 按 yyyy-MM-dd 计算两个日期相差的自然日，不受服务器时区影响。
func calendarDayDiff(from, to string) int {
	start, err := time.ParseInLocation(consts.DateLayout, from, time.UTC)
	if err != nil {
		return 0
	}
	end, err := time.ParseInLocation(consts.DateLayout, to, time.UTC)
	if err != nil {
		return 0
	}
	return int(end.Sub(start).Hours() / 24)
}
