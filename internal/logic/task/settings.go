package task

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

// ListNotifications 查询当前用户的通知列表。
func (s *sTask) ListNotifications(ctx context.Context, in v1.NotificationListReq) (*v1.NotificationListOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	limit, offset := utils.NormalizePage(in.Limit, in.Offset)
	records, err := utils.TaskDB(ctx).Model(consts.TaskNotificationTable).Ctx(ctx).
		Fields("id,title,content,notify_type,circle_id,reference_id,read_status,created_at").
		Where("user_id", userId).OrderDesc("id").Limit(offset, limit+1).All()
	if err != nil {
		return nil, err
	}
	records, hasMore, nextOffset := utils.PageSlice(records, limit, offset)
	items := make([]v1.NotificationItem, 0, len(records))
	for _, record := range records {
		items = append(items, v1.NotificationItem{
			Id:          record["id"].Uint64(),
			Title:       record["title"].String(),
			Content:     record["content"].String(),
			NotifyType:  record["notify_type"].String(),
			CircleId:    record["circle_id"].Uint64(),
			ReferenceId: record["reference_id"].String(),
			ReadStatus:  record["read_status"].Int(),
			CreatedAt:   utils.ParseDBTimeSec(record["created_at"]),
		})
	}
	return &v1.NotificationListOutput{List: items, HasMore: hasMore, NextOffset: nextOffset}, nil
}

// ReadNotification 标记通知已读，仅允许通知接收人操作。
func (s *sTask) ReadNotification(ctx context.Context, in v1.NotificationReadReq) (*v1.NotificationReadOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	count, err := utils.TaskDB(ctx).Model(consts.TaskNotificationTable).Ctx(ctx).
		Where("id", in.Id).Where("user_id", userId).Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, gerror.NewCode(gcode.CodeNotFound, "notification not found")
	}
	if _, err = utils.TaskDB(ctx).Model(consts.TaskNotificationTable).Ctx(ctx).
		Where("id", in.Id).Data(map[string]any{"read_status": 1}).Update(); err != nil {
		return nil, err
	}
	return &v1.NotificationReadOutput{Id: in.Id}, nil
}

// GetUserSetting 查询用户设置，未设置时返回默认值。
func (s *sTask) GetUserSetting(ctx context.Context) (*v1.UserSettingOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskUserSettingTable).Ctx(ctx).
		Where("user_id", userId).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return &v1.UserSettingOutput{
			Theme:                 consts.TaskThemeLight,
			Language:              "zh-CN",
			WeekStart:             consts.TaskWeekStartMonday,
			NotifyEnabled:         true,
			DailyReminderEnabled:  false,
			DailyReminderTime:     consts.TaskDefaultDailyReminderTime,
			DailyReminderTimezone: consts.TaskDefaultDailyReminderTimezone,
		}, nil
	}
	return &v1.UserSettingOutput{
		Theme:                 utils.DefaultString(record["theme"].String(), consts.TaskThemeLight),
		Language:              utils.DefaultString(record["language"].String(), "zh-CN"),
		WeekStart:             utils.DefaultString(record["week_start"].String(), consts.TaskWeekStartMonday),
		NotifyEnabled:         record["notify_enabled"].Int() == 1,
		DailyReminderEnabled:  record["daily_reminder_enabled"].Int() == 1,
		DailyReminderTime:     utils.DefaultString(record["daily_reminder_time"].String(), consts.TaskDefaultDailyReminderTime),
		DailyReminderTimezone: utils.DefaultString(record["daily_reminder_timezone"].String(), consts.TaskDefaultDailyReminderTimezone),
	}, nil
}

// validateDailyReminderTime 要求 HH:mm，空值不合法。
func validateDailyReminderTime(value string) error {
	value = strings.TrimSpace(value)
	// time.Parse("15:04", "9:00") 会放行，这里显式要求两位小时+两位分钟。
	if len(value) != len("00:00") {
		return gerror.NewCode(gcode.CodeInvalidParameter, "invalid dailyReminderTime")
	}
	if _, err := time.Parse("15:04", value); err != nil {
		return gerror.NewCode(gcode.CodeInvalidParameter, "invalid dailyReminderTime")
	}
	return nil
}

// validateDailyReminderTimezone 校验 IANA 时区，避免服务端调度用到无效时区。
func validateDailyReminderTimezone(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter, "invalid timezone")
	}
	if _, err := time.LoadLocation(value); err != nil {
		return gerror.NewCode(gcode.CodeInvalidParameter, "invalid timezone")
	}
	return nil
}

// UpdateUserSetting 更新用户设置，首次更新时创建记录。
func (s *sTask) UpdateUserSetting(ctx context.Context, in v1.UserSettingUpdateReq) (*v1.UserSettingUpdateOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	current, err := s.GetUserSetting(ctx)
	if err != nil {
		return nil, err
	}
	theme := current.Theme
	if strings.TrimSpace(in.Theme) != "" {
		theme = in.Theme
	}
	language := current.Language
	if strings.TrimSpace(in.Language) != "" {
		language = in.Language
	}
	weekStart := current.WeekStart
	if strings.TrimSpace(in.WeekStart) != "" {
		weekStart = in.WeekStart
	}
	notifyEnabled := current.NotifyEnabled
	if in.NotifyEnabled != nil {
		notifyEnabled = *in.NotifyEnabled
	}
	dailyReminderEnabled := current.DailyReminderEnabled
	if in.DailyReminderEnabled != nil {
		dailyReminderEnabled = *in.DailyReminderEnabled
	}
	dailyReminderTime := current.DailyReminderTime
	if in.DailyReminderTime != nil {
		dailyReminderTime = strings.TrimSpace(*in.DailyReminderTime)
		if err = validateDailyReminderTime(dailyReminderTime); err != nil {
			return nil, err
		}
	}
	dailyReminderTimezone := current.DailyReminderTimezone
	if in.DailyReminderTimezone != nil {
		dailyReminderTimezone = strings.TrimSpace(*in.DailyReminderTimezone)
		if err = validateDailyReminderTimezone(dailyReminderTimezone); err != nil {
			return nil, err
		}
	}
	data := map[string]any{
		"theme":                   theme,
		"language":                language,
		"week_start":              weekStart,
		"notify_enabled":          utils.BoolToInt(notifyEnabled),
		"daily_reminder_enabled":  utils.BoolToInt(dailyReminderEnabled),
		"daily_reminder_time":     dailyReminderTime,
		"daily_reminder_timezone": dailyReminderTimezone,
	}
	count, err := utils.TaskDB(ctx).Model(consts.TaskUserSettingTable).Ctx(ctx).
		Where("user_id", userId).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		_, err = utils.TaskDB(ctx).Model(consts.TaskUserSettingTable).Ctx(ctx).
			Where("user_id", userId).Data(data).Update()
	} else {
		data["user_id"] = userId
		data["created_at"] = utils.NowUnix()
		_, err = utils.TaskDB(ctx).Model(consts.TaskUserSettingTable).Ctx(ctx).Data(data).Insert()
	}
	if err != nil {
		return nil, err
	}
	return &v1.UserSettingUpdateOutput{Theme: theme}, nil
}
