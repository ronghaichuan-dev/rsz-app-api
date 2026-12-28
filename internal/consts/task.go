package consts

const (
	// TaskIdempotencyHeader 是 task 写接口使用的幂等请求头。
	TaskIdempotencyHeader = "Idempotency-Key"
	// TaskMissingIdempotencyKey 是缺少幂等请求头的翻译键。
	TaskMissingIdempotencyKey = "idempotency key is required"
	// TaskInvalidIdempotencyKey 是幂等请求头格式错误的翻译键。
	TaskInvalidIdempotencyKey = "idempotency key must be a single UUID"
	// TaskIdempotencyRewardRedeem 是奖励兑换的幂等操作标识。
	TaskIdempotencyRewardRedeem = "reward_redeem"
	// TaskIdempotencyStarAdjust 是手工调整星星的幂等操作标识。
	TaskIdempotencyStarAdjust = "star_adjust"
)

const (
	// TaskFileUploadRoute 是 task 后端代理上传图片的完整路由。
	TaskFileUploadRoute = "/v1/files/upload"
	// TaskUploadSizeExceeded 是上传大小超出限制的翻译键。
	TaskUploadSizeExceeded = "file size exceeds limit"
)

// task 数据库表名常量。
const (
	// TaskAccountTable 是 task 账号表名。
	TaskAccountTable = "task_account"
	// TaskAccountBindingTable 是 task 授权绑定表名。
	TaskAccountBindingTable = "task_account_binding"
	// TaskIdentitySessionTable 是 task 登录会话表名。
	TaskIdentitySessionTable = "task_identity_session"
	// TaskCircleTable 是 task 圈子表名。
	TaskCircleTable = "task_circle"
	// TaskCircleMemberTable 是 task 圈子成员表名。
	TaskCircleMemberTable = "task_circle_member"
	// TaskCircleSelectionTable 是 task 圈子选择表名。
	TaskCircleSelectionTable = "task_circle_selection"
	// TaskInvitationTable 是 task 邀请码表名。
	TaskInvitationTable = "task_invitation"
	// TaskTagTable 是 task 任务标签表名。
	TaskTagTable = "task_tag"
	// TaskDefinitionTable 是 task 任务定义表名。
	TaskDefinitionTable = "task_definition"
	// TaskAssignmentTable 是 task 任务分配表名。
	TaskAssignmentTable = "task_assignment"
	// TaskOccurrenceTable 是 task 任务实例表名。
	TaskOccurrenceTable = "task_occurrence"
	// TaskCompletionTable 是 task 任务完成表名。
	TaskCompletionTable = "task_completion"
	// TaskCancellationTable 是 task 任务取消表名。
	TaskCancellationTable = "task_cancellation"
	// TaskStarBalanceTable 是 task 星星余额表名。
	TaskStarBalanceTable = "task_star_balance"
	// TaskStarLedgerTable 是 task 星星流水表名。
	TaskStarLedgerTable = "task_star_ledger"
	// TaskRewardDefinitionTable 是 task 奖励定义表名。
	TaskRewardDefinitionTable = "task_reward_definition"
	// TaskRewardAssignmentTable 是 task 奖励分配表名。
	TaskRewardAssignmentTable = "task_reward_assignment"
	// TaskRewardExchangeTable 是 task 奖励兑换表名。
	TaskRewardExchangeTable = "task_reward_exchange"
	// TaskNotificationTable 是 task 通知表名。
	TaskNotificationTable = "task_notification"
	// TaskUserSettingTable 是 task 用户设置表名。
	TaskUserSettingTable = "task_user_setting"
	// TaskRequestDedupTable 是 task 请求去重表名。
	TaskRequestDedupTable = "task_request_deduplication"
	// TaskUploadFileTable 是 task 上传文件登记表名。
	TaskUploadFileTable = "task_upload_file"
	// TaskDeviceNotificationTable 是 task 设备推送令牌与偏好表名。
	TaskDeviceNotificationTable = "task_device_notification"
	// TaskPushDeliveryTable 是 task 推送待发表。
	TaskPushDeliveryTable = "task_push_delivery"
	// TaskDailyReminderDeliveryTable 是每日提醒按用户当地日期的去重表。
	TaskDailyReminderDeliveryTable = "task_daily_reminder_delivery"

	// TaskUploadUsageAvatar 表示头像用途。
	TaskUploadUsageAvatar = "avatar"
	// TaskUploadUsageTaskPhoto 表示任务照片凭证用途。
	TaskUploadUsageTaskPhoto = "task_photo"
	// TaskUploadUsageReward 表示奖励照片用途。
	TaskUploadUsageReward = "reward"
	// TaskUploadAvailable 表示上传已完成，可供业务引用。
	TaskUploadAvailable = 1
	// TaskUploadCleanupPending 表示已安排清理，共用引用移除后才能删除。
	TaskUploadCleanupPending = 2
	// TaskUploadDeleting 表示已停止接受新引用，后台正在删除。
	TaskUploadDeleting = 3
	// TaskUploadDeleted 表示源文件和已配置的缓存均已清理。
	TaskUploadDeleted = 4
	// TaskUploadStaging 表示已预留登记，文件正在写入存储。
	TaskUploadStaging = 5
)

// task 业务枚举常量。
const (
	// TaskAccountStatusActive 表示账号状态正常。
	TaskAccountStatusActive = 1

	// TaskAccountGuest 表示游客账号。
	TaskAccountGuest = "guest"
	// TaskAccountGoogle 表示 Google 授权账号。
	TaskAccountGoogle = "google"
	// TaskAccountApple 表示 Apple 授权账号。
	TaskAccountApple = "apple"
	// TaskAccountInvite 表示邀请码账号。
	TaskAccountInvite = "invite"
	// TaskDetachedDeviceIdPrefix 是迁移设备绑定时用于释放旧设备占用的标识前缀。
	TaskDetachedDeviceIdPrefix = "detached:"

	// TaskRoleOwner 表示圈子所有者。
	TaskRoleOwner = "owner"
	// TaskRoleAdministrator 表示圈子管理员。
	TaskRoleAdministrator = "administrator"
	// TaskRoleMember 表示圈子成员。
	TaskRoleMember = "member"
	// TaskCircleRoleFilterManaged 表示筛选所有者和管理员管理的圈子。
	TaskCircleRoleFilterManaged = "managed"

	// TaskGenderMale 表示男性虚拟形象。
	TaskGenderMale = "male"
	// TaskGenderFemale 表示女性虚拟形象。
	TaskGenderFemale = "female"

	// TaskOccurrencePending 表示任务待完成。
	TaskOccurrencePending = "pending"
	// TaskOccurrenceCompleted 表示任务已完成。
	TaskOccurrenceCompleted = "completed"
	// TaskOccurrenceCancelled 表示任务已取消。
	TaskOccurrenceCancelled = "cancelled"

	// TaskLedgerTaskCompletion 表示任务完成流水。
	TaskLedgerTaskCompletion = "task_completion"
	// TaskLedgerTaskCancel 表示任务取消流水。
	TaskLedgerTaskCancel = "task_cancel"
	// TaskLedgerRewardExchange 表示奖励兑换流水。
	TaskLedgerRewardExchange = "reward_exchange"
	// TaskLedgerAdjustment 表示手工调整流水。
	TaskLedgerAdjustment = "adjustment"
	// TaskLedgerTaskPenalty 表示限时任务超时惩罚流水。
	TaskLedgerTaskPenalty = "task_penalty"
	// TaskLedgerTaskReset 表示管理员重置任务时退还星星的冲正流水。
	TaskLedgerTaskReset = "task_reset"

	// 通知类型：管理员收到。
	// TaskNotifyTaskCompleted 表示成员完成任务通知管理员。
	TaskNotifyTaskCompleted = "task_completed"
	// TaskNotifyTaskDueSoon 表示成员任务即将过期通知管理员。
	TaskNotifyTaskDueSoon = "task_due_soon"
	// TaskNotifyTaskReminder 表示任务到达提醒时间通知被分配成员。
	TaskNotifyTaskReminder = "task_reminder"
	// TaskNotifyRewardExchanged 表示成员兑换奖励通知管理员。
	TaskNotifyRewardExchanged = "reward_exchange"
	// TaskNotifyTaskReset 表示成员重置任务通知管理员。
	TaskNotifyTaskReset = "task_reset"

	// 通知类型：成员收到。
	// TaskNotifyTaskAdded 表示管理员添加任务通知成员。
	TaskNotifyTaskAdded = "task_added"
	// TaskNotifyRewardAdded 表示管理员添加奖励通知成员。
	TaskNotifyRewardAdded = "reward_added"
	// TaskNotifyTaskResetByManager 表示管理员重置任务通知成员。
	TaskNotifyTaskResetByManager = "task_reset_by_manager"
	// TaskNotifyDailyReminder 表示服务端按用户时区发送的每日提醒。
	TaskNotifyDailyReminder = "daily_reminder"

	// TaskPushCodeTaskDueSoon 表示任务即将过期推送的稳定业务码。
	TaskPushCodeTaskDueSoon = "1001"
	// TaskPushCodeTaskAdded 表示新任务通知的稳定业务码。
	TaskPushCodeTaskAdded = "1002"

	// TaskPushStatusPending 表示等待派发或重试。
	TaskPushStatusPending = "pending"
	// TaskPushStatusSent 表示 Firebase 已接受消息。
	TaskPushStatusSent = "sent"
	// TaskPushStatusFailed 表示派发失败且不再重试。
	TaskPushStatusFailed = "failed"
	// TaskPushStatusSkipped 表示设备缺少有效的注册令牌。
	TaskPushStatusSkipped = "skipped"

	// 奖励列表回传给指定成员的兑换状态。
	// TaskRedeemAvailable 表示可以立即兑换。
	TaskRedeemAvailable = "available"
	// TaskRedeemCooldown 表示仍在冷却期。
	TaskRedeemCooldown = "cooldown"
	// TaskRedeemExchangedOut 表示一次性奖励已兑换，不可重复兑换。
	TaskRedeemExchangedOut = "exchanged_out"
	// TaskRedeemNotAssigned 表示奖励未分配给该成员。
	TaskRedeemNotAssigned = "not_assigned"
	// TaskRedeemInsufficientStars 表示星星余额不足。
	TaskRedeemInsufficientStars = "insufficient_stars"

	// TaskExchangePending 表示兑换待兑现。
	TaskExchangePending = "pending"
	// TaskExchangeRedeemed 表示兑换已兑现。
	TaskExchangeRedeemed = "redeemed"
	// TaskExchangeCancelled 表示兑换已撤销。
	TaskExchangeCancelled = "cancelled"

	// TaskRepeatRuleNone 表示不重复。
	TaskRepeatRuleNone = "none"
	// TaskRepeatRuleDay 表示每天重复。
	TaskRepeatRuleDay = "day"
	// TaskRepeatRuleWeek 表示每周重复。
	TaskRepeatRuleWeek = "week"
	// TaskRepeatRuleMonth 表示每月重复。
	TaskRepeatRuleMonth = "month"
	// TaskRepeatRuleYear 表示每年重复。
	TaskRepeatRuleYear = "year"
	// TaskRepeatRuleCustom 表示自定义重复。
	TaskRepeatRuleCustom = "custom"

	// TaskTimeLimitAllDayMode 表示全天可完成。
	TaskTimeLimitAllDayMode = "all_day"
	// TaskTimeLimitCustomMode 表示自定义截止时间点。
	TaskTimeLimitCustomMode = "custom"

	// 任务提醒预设，对应 reminderConfig.preset。
	// TaskReminderSameDay 表示任务当天 09:00 提醒。
	TaskReminderSameDay = "same_day"
	// TaskReminderDaysBeforeStart 表示开始日期前 N 天 09:00 提醒。
	TaskReminderDaysBeforeStart = "days_before_start"
	// TaskReminderOnDeadline 表示截止时间准点提醒。
	TaskReminderOnDeadline = "on_deadline"
	// TaskReminderMinutesBeforeDeadline 表示截止时间前 N 分钟提醒。
	TaskReminderMinutesBeforeDeadline = "minutes_before_deadline"
	// TaskReminderCustom 表示自定义偏移天数 + 时间点提醒。
	TaskReminderCustom = "custom"
	// TaskThemeLight 表示浅色主题。
	TaskThemeLight = "light"
	// TaskThemeDark 表示深色主题。
	TaskThemeDark = "dark"
	// TaskWeekStartMonday 表示周一起始。
	TaskWeekStartMonday = "monday"
	// TaskWeekStartSunday 表示周日起始。
	TaskWeekStartSunday = "sunday"

	// 每日提醒默认值：服务端按该时区在 HH:mm 调度。
	TaskDefaultDailyReminderTime     = "09:00"
	TaskDefaultDailyReminderTimezone = "Asia/Shanghai"
)
