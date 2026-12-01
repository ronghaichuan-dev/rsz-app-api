package task

import (
	"context"
	"strings"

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
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	records, err := utils.TaskDB(ctx).Model(consts.TaskNotificationTable).Ctx(ctx).
		Where("user_id", userId).OrderDesc("id").Limit(limit).All()
	if err != nil {
		return nil, err
	}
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
	return &v1.NotificationListOutput{List: items}, nil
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
			Theme:         consts.TaskThemeLight,
			Language:      "zh-CN",
			WeekStart:     consts.TaskWeekStartMonday,
			NotifyEnabled: true,
		}, nil
	}
	return &v1.UserSettingOutput{
		Theme:         utils.DefaultString(record["theme"].String(), consts.TaskThemeLight),
		Language:      utils.DefaultString(record["language"].String(), "zh-CN"),
		WeekStart:     utils.DefaultString(record["week_start"].String(), consts.TaskWeekStartMonday),
		NotifyEnabled: record["notify_enabled"].Int() == 1,
	}, nil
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
	data := map[string]any{
		"theme":          theme,
		"language":       language,
		"week_start":     weekStart,
		"notify_enabled": utils.BoolToInt(notifyEnabled),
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
