package task

import (
	"context"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
)

// GetEnums 返回 task 服务全部业务枚举取值，供前端联调与文档查阅。
// 枚举值统一引用 consts 包常量，避免与业务校验脱节。
func (s *sTask) GetEnums(ctx context.Context, in v1.EnumsReq) (*v1.EnumsOutput, error) {
	return &v1.EnumsOutput{Groups: []v1.EnumGroup{
		{
			Name:        "loginType",
			Title:       "登录方式",
			Description: "POST /v1/task/users/login 的 loginType 字段",
			Items: []v1.EnumItem{
				{Value: consts.TaskAccountGuest, Meaning: "游客登录", Description: "按 deviceId 创建或复用游客账号"},
				{Value: consts.TaskAccountGoogle, Meaning: "Google 登录", Description: "使用 Google identityToken 授权"},
				{Value: consts.TaskAccountApple, Meaning: "Apple 登录", Description: "使用 Apple identityToken 授权"},
				{Value: consts.TaskAccountInvite, Meaning: "邀请码登录", Description: "使用家庭圈邀请码加入"},
			},
		},
		{
			Name:        "accountType",
			Title:       "账号类型",
			Description: "账号的注册来源，登录成功后账号归属类型",
			Items: []v1.EnumItem{
				{Value: consts.TaskAccountGuest, Meaning: "游客", Description: "未绑定第三方身份"},
				{Value: consts.TaskAccountGoogle, Meaning: "Google", Description: "已绑定 Google 账号"},
				{Value: consts.TaskAccountApple, Meaning: "Apple", Description: "已绑定 Apple 账号"},
				{Value: consts.TaskAccountInvite, Meaning: "邀请码", Description: "通过邀请码加入家庭圈"},
			},
		},
		{
			Name:        "circleListRole",
			Title:       "圈子列表角色筛选",
			Description: "GET /v1/circles 的 role 查询参数；不传返回全部并按 managed/joined 分组",
			Items: []v1.EnumItem{
				{Value: "managed", Meaning: "我管理的", Description: "便捷值，包含 owner 与 administrator"},
				{Value: consts.TaskRoleOwner, Meaning: "所有者", Description: "仅返回我创建的圈子"},
				{Value: consts.TaskRoleAdministrator, Meaning: "管理员", Description: "仅返回我被任命为管理员的圈子"},
				{Value: consts.TaskRoleMember, Meaning: "普通成员", Description: "仅返回我以普通成员身份加入的圈子"},
			},
		},
		{
			Name:        "adjustDirection",
			Title:       "星星调整方向",
			Description: "POST /v1/stars/adjust 的 direction 字段；amount 只传正数，增减由此字段决定",
			Items: []v1.EnumItem{
				{Value: v1.StarAdjustDirectionPlus, Meaning: "增加", Description: "amount 为正数，给成员增加星星"},
				{Value: v1.StarAdjustDirectionMinus, Meaning: "扣减", Description: "amount 为正数，扣减成员星星；余额不足时拒绝"},
			},
		},
		{
			Name:        "role",
			Title:       "圈子成员角色",
			Description: "POST /v1/circles/{circleId}/members 的 role、邀请码的 inviteRole",
			Items: []v1.EnumItem{
				{Value: consts.TaskRoleOwner, Meaning: "所有者", Description: "圈子创建者，拥有全部权限，不可被移除"},
				{Value: consts.TaskRoleAdministrator, Meaning: "管理员", Description: "可管理成员、任务、奖励，由所有者任命"},
				{Value: consts.TaskRoleMember, Meaning: "普通成员", Description: "默认角色，只能执行分配给自己的任务"},
			},
		},
		{
			Name:        "taskStatus",
			Title:       "任务实例状态",
			Description: "GET /v1/tasks 的 status 筛选，以及任务实例 status 字段",
			Items: []v1.EnumItem{
				{Value: consts.TaskOccurrencePending, Meaning: "待完成", Description: "任务已分配，等待完成"},
				{Value: consts.TaskOccurrenceCompleted, Meaning: "已完成", Description: "已提交完成记录并加星"},
				{Value: consts.TaskOccurrenceCancelled, Meaning: "已取消", Description: "完成状态被撤销并回滚星星"},
			},
		},
		{
			Name:        "changeType",
			Title:       "星星流水类型",
			Description: "GET /v1/stars/ledger 的 changeType 筛选，以及流水 change_type 字段",
			Items: []v1.EnumItem{
				{Value: consts.TaskLedgerTaskCompletion, Meaning: "任务完成", Description: "amount 为正，完成-task"},
				{Value: consts.TaskLedgerTaskCancel, Meaning: "任务取消", Description: "amount 为负，回滚已加的星星"},
				{Value: consts.TaskLedgerTaskReset, Meaning: "任务重置", Description: "amount 为负，管理员重置已完成任务时退还星星"},
				{Value: consts.TaskLedgerRewardExchange, Meaning: "奖励兑换", Description: "amount 为负，兑换奖励扣星"},
				{Value: consts.TaskLedgerAdjustment, Meaning: "手工调整", Description: "由家长/管理员手动增减或撤销兑换"},
				{Value: consts.TaskLedgerTaskPenalty, Meaning: "超时惩罚", Description: "amount 为负，限时任务超时未完成时由定时任务扣除"},
			},
		},
		{
			Name:        "exchangeStatus",
			Title:       "兑换状态",
			Description: "GET /v1/rewards/exchanges 的 status 筛选，以及 PUT 兑换状态的 target 值",
			Items: []v1.EnumItem{
				{Value: consts.TaskExchangePending, Meaning: "待兑现", Description: "成员已申请，等待管理员兑现"},
				{Value: consts.TaskExchangeRedeemed, Meaning: "已兑现", Description: "管理员确认发放奖励"},
				{Value: consts.TaskExchangeCancelled, Meaning: "已撤销", Description: "兑换取消并退还星星"},
			},
		},
		{
			Name:        "repeatRule",
			Title:       "重复规则",
			Description: "任务创建与奖励创建接口的 repeatRule 字段",
			Items: []v1.EnumItem{
				{Value: consts.TaskRepeatRuleNone, Meaning: "不重复", Description: "只发生一次"},
				{Value: consts.TaskRepeatRuleDay, Meaning: "每天", Description: "按自然日重复"},
				{Value: consts.TaskRepeatRuleWeek, Meaning: "每周", Description: "按自然周重复"},
				{Value: consts.TaskRepeatRuleMonth, Meaning: "每月", Description: "按自然月重复"},
				{Value: consts.TaskRepeatRuleYear, Meaning: "每年", Description: "按自然年重复；仅任务支持"},
				{Value: consts.TaskRepeatRuleCustom, Meaning: "自定义", Description: "由调用方指定日期；仅任务支持"},
			},
		},
		{
			Name:        "timeLimit",
			Title:       "任务时间限制",
			Description: "任务创建的 timeLimit 字段",
			Items: []v1.EnumItem{
				{Value: consts.TaskTimeLimitAllDayMode, Meaning: "全天", Description: "当天任意时间可完成"},
				{Value: "custom", Meaning: "自定义时段", Description: "需指定开始与结束时间"},
			},
		},
		{
			Name:        "theme",
			Title:       "主题偏好",
			Description: "PUT /v1/settings 的 theme 字段",
			Items: []v1.EnumItem{
				{Value: consts.TaskThemeLight, Meaning: "浅色", Description: "亮色主题"},
				{Value: consts.TaskThemeDark, Meaning: "深色", Description: "暗色主题"},
				{Value: "system", Meaning: "跟随系统", Description: "由客户端按系统设置决定"},
			},
		},
		{
			Name:        "weekStart",
			Title:       "每周起始日",
			Description: "PUT /v1/settings 的 weekStart 字段，影响周统计的日期边界",
			Items: []v1.EnumItem{
				{Value: consts.TaskWeekStartMonday, Meaning: "周一", Description: "以周一为一周开始"},
				{Value: consts.TaskWeekStartSunday, Meaning: "周日", Description: "以周日为一周开始"},
			},
		},
		{
			Name:        "language",
			Title:       "界面语言",
			Description: "PUT /v1/settings 的 language 字段；响应文案语言另由 Language 请求头决定",
			Items: []v1.EnumItem{
				{Value: consts.LanguageChineseSimplified, Meaning: "简体中文", Description: "zh-CN"},
				{Value: consts.LanguageChineseTraditional, Meaning: "繁體中文", Description: "zh-TW"},
				{Value: consts.LanguageEnglish, Meaning: "English", Description: "en"},
				{Value: consts.LanguageJapanese, Meaning: "日本語", Description: "ja"},
				{Value: consts.LanguageKorean, Meaning: "한국어", Description: "ko"},
				{Value: consts.LanguageFrench, Meaning: "Français", Description: "fr"},
				{Value: consts.LanguageGerman, Meaning: "Deutsch", Description: "de"},
				{Value: consts.LanguageSpanish, Meaning: "Español", Description: "es"},
				{Value: consts.LanguagePortuguese, Meaning: "Português", Description: "pt"},
				{Value: consts.LanguageItalian, Meaning: "Italiano", Description: "it"},
				{Value: consts.LanguageSystem, Meaning: "跟随系统", Description: "system，按客户端系统语言决定"},
			},
		},
		{
			Name:        "analyticsMetric",
			Title:       "统计指标",
			Description: "GET /v1/analytics/* 的 metric 字段",
			Items: []v1.EnumItem{
				{Value: v1.AnalyticsMetricTasks, Meaning: "任务完成数", Description: "按完成任务次数统计"},
				{Value: v1.AnalyticsMetricStars, Meaning: "星星数量", Description: "按获得的星星数统计（仅正向流水）"},
			},
		},
		{
			Name:        "analyticsRange",
			Title:       "统计范围",
			Description: "GET /v1/analytics/* 的 range 字段",
			Items: []v1.EnumItem{
				{Value: v1.AnalyticsRangeWeekly, Meaning: "本周", Description: "以 baseDate 所在周为范围，起始日由 weekStart 决定"},
				{Value: v1.AnalyticsRangeMonthly, Meaning: "本月", Description: "以 baseDate 所在自然月为范围"},
				{Value: v1.AnalyticsRangeCustom, Meaning: "自定义", Description: "使用 from/to 指定日期区间，最长 365 天"},
			},
		},
		{
			Name:        "zoneId",
			Title:       "用户时区",
			Description: "GET /v1/analytics/* 的 zoneId 字段，采用 IANA 时区标识，缺省 UTC",
			Items: []v1.EnumItem{
				{Value: "UTC", Meaning: "协调世界时", Description: "缺省值，不传 zoneId 时使用"},
				{Value: "Asia/Shanghai", Meaning: "中国标准时间", Description: "UTC+8，常用示例"},
				{Value: "America/Los_Angeles", Meaning: "美国太平洋时间", Description: "示例值，服务端按 IANA 规则处理夏令时"},
				{Value: "Europe/Paris", Meaning: "欧洲中部时间", Description: "示例值；可传任意合法 IANA 时区标识"},
			},
		},
	}}, nil
}
