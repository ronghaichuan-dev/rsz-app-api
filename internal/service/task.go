// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	v1 "rslytics-app-api/internal/api/task/v1"
)

type (
	ITask interface {
		// GetAccount 按登录账号编号查询账号资料。
		GetAccount(ctx context.Context) (*v1.AccountGetRes, error)
		// UpdateAccount 更新当前登录用户的昵称、头像和虚拟形象。
		// 只更新显式传入的字段，不传的字段保留原值；传空串可清空头像或虚拟形象。
		UpdateAccount(ctx context.Context, in v1.AccountUpdateReq) (*v1.AccountUpdateOutput, error)
		// DeleteAccount 注销当前账号并清空全部资料。
		// 事务内完成：解散本人 owner 的圈子 -> 移除所有圈子成员关系 -> 撤销会话
		// -> 清理授权绑定 -> 软删账号 -> 清当前圈子选择。业务历史保留供审计。
		DeleteAccount(ctx context.Context, in v1.AccountDeleteReq) (*v1.AccountDeleteOutput, error)
		// AccountOAuthCallback 处理 Google 授权码回调。
		// 流程：code 换 Google 身份 -> 按 provider_sub 找绑定账号 -> 复用注销事务 -> 返回前端结果页地址。
		// 该接口无需登录态，身份完全由 Google 授权码保证。
		AccountOAuthCallback(ctx context.Context, in v1.AccountOAuthCallbackReq) (*v1.AccountOAuthCallbackOutput, error)
		// GetAnalyticsSummary 查询成员任务完成数或星星数量统计汇总。
		GetAnalyticsSummary(ctx context.Context, in v1.AnalyticsSummaryReq) (*v1.AnalyticsSummaryOutput, error)
		// ListCompletedTasks 查询成员已完成任务明细。
		ListCompletedTasks(ctx context.Context, in v1.CompletedTaskListReq) (*v1.CompletedTaskListOutput, error)
		// CompareAnalytics 对比两名成员的任务或星星统计。
		CompareAnalytics(ctx context.Context, in v1.AnalyticsCompareReq) (*v1.AnalyticsCompareOutput, error)
		// CreateCircle 创建圈子并记录当前用户为所有者，不创建所有者成员记录。
		CreateCircle(ctx context.Context, in v1.CircleCreateReq) (*v1.CircleCreateOutput, error)
		// ListCircles 查询当前用户拥有或加入的圈子、头像及角色，并按圈子编号分页。
		ListCircles(ctx context.Context, in v1.CircleListReq) (*v1.CircleListOutput, error)
		// SelectCircle 选择当前圈子，校验用户是所有者或有效成员。
		SelectCircle(ctx context.Context, in v1.CircleSelectReq) (*v1.CircleSelectOutput, error)
		// GetCircleSelection 查询用户当前选中的圈子及其头像。
		// 未选择过、所选圈子已解散或用户已不是所有者及有效成员时返回空（circleId=0），由前端回退到圈子列表。
		GetCircleSelection(ctx context.Context, _ v1.CircleSelectionReq) (*v1.CircleSelectionOutput, error)
		// UpdateCircle 更新圈子资料，仅所有者可操作。
		UpdateCircle(ctx context.Context, in v1.CircleUpdateReq) (*v1.CircleUpdateOutput, error)
		// DeleteCircle 解散圈子，仅所有者可操作。
		// 软删圈子 + 成员全部失效 + 清除所有成员的当前圈子选择；任务/星星/流水历史保留。
		DeleteCircle(ctx context.Context, in v1.CircleDeleteReq) (*v1.CircleDeleteOutput, error)
		// LeaveCircle 退出群组，所有者不可直接退出（须先解散）。
		LeaveCircle(ctx context.Context, in v1.CircleLeaveReq) (*v1.CircleLeaveOutput, error)
		// SendDailyReminders 按用户设置的本地时区发送每日提醒。
		// 由 server 层 cron 每分钟调用；每个用户每个当地日期只发送一次，
		// 通过 task_daily_reminder_delivery 的唯一索引保证多副本部署下幂等。
		SendDailyReminders(ctx context.Context) error
		// SaveDeviceNotification 登记或更新当前账号的设备令牌与推送偏好。
		// 同一 user_id + device_id 重复提交按更新处理；字段按全量覆盖语义生效。
		SaveDeviceNotification(ctx context.Context, in v1.DeviceNotificationSaveReq) (*v1.DeviceNotificationSaveOutput, error)
		// DeleteDeviceNotification 解绑设备令牌：直接删除登记行，后续事件不再入队。
		// 重复解绑按成功处理（幂等）。
		DeleteDeviceNotification(ctx context.Context, in v1.DeviceNotificationDeleteReq) (*v1.DeviceNotificationDeleteOutput, error)
		// Login 根据登录方式完成 task 用户登录。
		Login(ctx context.Context, in v1.UserLoginReq) (*v1.LoginOutput, error)
		// ListMembers 查询圈子成员列表，历史所有者成员记录的展示资料实时读取账号表。
		ListMembers(ctx context.Context, req *v1.MemberListReq) (*v1.MemberListOutput, error)
		// GetMemberDetail 查询圈子内成员详情，仅圈子有效成员可查看，历史所有者资料实时读取账号表。
		// 目标成员必须属于该圈子且仍有效，否则返回 404。
		GetMemberDetail(ctx context.Context, in v1.MemberDetailReq) (*v1.MemberDetailOutput, error)
		// CreateMember 添加圈子成员，仅管理员或所有者可操作。
		CreateMember(ctx context.Context, in v1.MemberCreateReq) (*v1.MemberCreateOutput, error)
		// CreateInvitation 创建邀请码，仅管理员或所有者可操作。
		CreateInvitation(ctx context.Context, in v1.InvitationCreateReq) (*v1.InvitationCreateOutput, error)
		// PreviewInvitation 预览邀请码对应的圈子信息。
		PreviewInvitation(ctx context.Context, inviteCode string) (*v1.InvitationPreviewOutput, error)
		// JoinInvitation 使用邀请码加入圈子（已登录用户）。
		// 与未登录 invite 登录路径共用 resolveInvitationJoin，保持同一套最严校验。
		JoinInvitation(ctx context.Context, in v1.InvitationJoinReq) (*v1.InvitationJoinOutput, error)
		// UpdateMember 更新成员在圈子内的展示资料（名称/头像/虚拟形象）。
		// 成员本人可改自己；owner/管理员可改管辖范围内的成员。
		UpdateMember(ctx context.Context, in v1.MemberUpdateReq) (*v1.MemberUpdateOutput, error)
		// DeleteMember 移除成员。
		// owner 可移除管理员和普通成员（不可移除自己）；管理员仅可移除普通成员；不可移除 owner。
		DeleteMember(ctx context.Context, in v1.MemberDeleteReq) (*v1.MemberDeleteOutput, error)
		// ApplyTaskPenalties 扫描所有超时未完成且未扣惩罚的任务实例，原子扣星并写流水。
		// 由 server 层的 cron 每分钟调用；可安全重复执行，每条 occurrence 用 CAS 保证只扣一次。
		ApplyTaskPenalties(ctx context.Context) error
		// NotifyDueSoonTasks 扫描截止时间前 1 小时内仍未完成的任务，通知管理员"任务即将过期"。
		// 每个 occurrence 只提醒一次（按 notification 表的 notify_type+reference_id 去重）。
		NotifyDueSoonTasks(ctx context.Context) error
		// DispatchPushDeliveries 扫描待发推送并派发。
		// 未配置 APNs、非 iOS 平台或空令牌直接标记跳过，避免无限重试；
		// 网络/服务端错误保留 pending 并按 attempts 限制重试次数。
		DispatchPushDeliveries(ctx context.Context) error
		// SendTaskReminders 扫描到达提醒时间的待完成任务实例，给被分配成员写一条通知。
		// 由 server 层 cron 每分钟调用；remind_sent 用 CAS 保证多副本下只发送一次。
		SendTaskReminders(ctx context.Context) error
		// CreateReward 创建奖励并保存可兑换成员分配。
		CreateReward(ctx context.Context, in v1.RewardCreateReq) (*v1.RewardCreateOutput, error)
		// UpdateReward 管理员编辑奖励：更新奖励定义并按入参重建可兑换成员分配。
		// 已发生的兑换记录与星星流水不随编辑变更，保持历史账目不变。
		UpdateReward(ctx context.Context, in v1.RewardUpdateReq) (*v1.RewardUpdateOutput, error)
		// ListRewards 查询圈子奖励列表。
		// 传入 memberId 时，额外回传该成员的兑换状态与下次可兑换时间；
		// 未传 memberId 时仍返回每个奖励的 cooldownDays 和 memberIds。
		ListRewards(ctx context.Context, in v1.RewardListReq) (*v1.RewardListOutput, error)
		// DeleteReward 管理员删除奖励：CAS 软删定义，保留兑换记录与星星流水。
		// 待兑现记录仍可通过兑换状态接口处理；重复删除返回 404。
		DeleteReward(ctx context.Context, in v1.RewardDeleteReq) (*v1.RewardDeleteOutput, error)
		// RedeemReward 扣减星星并在同一事务内直接兑现奖励，使用幂等键重放首次成功结果。
		RedeemReward(ctx context.Context, in v1.RewardRedeemReq) (*v1.RewardRedeemOutput, error)
		// ListExchanges 查询兑换历史，可按成员、圆圈、状态、日期筛选。
		ListExchanges(ctx context.Context, in v1.ExchangeListReq) (*v1.ExchangeListOutput, error)
		// HandleExchange 兼容处理历史待兑现记录，撤销时退回星星。
		HandleExchange(ctx context.Context, in v1.ExchangeHandleReq) (*v1.ExchangeHandleOutput, error)
		// ListNotifications 查询当前用户的通知列表。
		ListNotifications(ctx context.Context, in v1.NotificationListReq) (*v1.NotificationListOutput, error)
		// ReadNotification 标记通知已读，仅允许通知接收人操作。
		ReadNotification(ctx context.Context, in v1.NotificationReadReq) (*v1.NotificationReadOutput, error)
		// GetUserSetting 查询用户设置，未设置时返回默认值。
		GetUserSetting(ctx context.Context) (*v1.UserSettingOutput, error)
		// UpdateUserSetting 更新用户设置，首次更新时创建记录。
		UpdateUserSetting(ctx context.Context, in v1.UserSettingUpdateReq) (*v1.UserSettingUpdateOutput, error)
		// GetStarBalance 查询成员星星余额，余额不存在时按 0 返回。
		GetStarBalance(ctx context.Context, memberId uint64) (*v1.StarBalanceOutput, error)
		// ListStarLedger 查询成员星星流水：按 created_at+id 稳定倒序，
		// 支持按指定时区的日期范围过滤，并提供 offset 与 keyset 两种分页方式。
		ListStarLedger(ctx context.Context, in v1.StarLedgerListReq) (*v1.StarLedgerListOutput, error)
		// AdjustStars 手工调整星星余额并写流水，使用幂等键重放首次成功结果。
		AdjustStars(ctx context.Context, in v1.StarAdjustReq) (*v1.StarAdjustOutput, error)
		// GetStarRanking 查询星星排行榜。circleId 为 0 时不限制圈子，返回所有有效成员的总榜。
		// 排序下推到数据库，按余额降序、余额相同按成员编号升序，保证分页间名次稳定。
		GetStarRanking(ctx context.Context, in v1.StarRankingReq) (*v1.StarRankingOutput, error)
		// ListTags 查询圈子的标签列表（不含已删除）。
		ListTags(ctx context.Context, in v1.TagListReq) (*v1.TagListOutput, error)
		// CreateTag 在圈子内创建标签。
		CreateTag(ctx context.Context, in v1.TagCreateReq) (*v1.TagCreateOutput, error)
		// UpdateTag 更新圈子内的标签。
		UpdateTag(ctx context.Context, in v1.TagUpdateReq) (*v1.TagUpdateOutput, error)
		// DeleteTag 软删除圈子内的标签；若仍有任务引用则拒绝删除。
		DeleteTag(ctx context.Context, in v1.TagDeleteReq) (*v1.TagDeleteOutput, error)
		// GetTaskDetail 查询任务定义详情，包括完整配置和分配成员列表。
		GetTaskDetail(ctx context.Context, in v1.TaskDetailReq) (*v1.TaskDetailOutput, error)
		// CreateTask 创建任务并按重复规则展开实例。
		CreateTask(ctx context.Context, in v1.TaskCreateReq) (*v1.TaskCreateOutput, error)
		// UpdateTask 在同一事务中更新任务配置、成员分配和待完成实例。
		UpdateTask(ctx context.Context, in v1.TaskUpdateReq) (*v1.TaskUpdateOutput, error)
		// DeleteTask 管理员删除任务：软删任务定义，实例与星星流水保留作为历史账目。
		// 列表、详情、完成/取消/重置、惩罚与到期提醒均按 status=1 过滤，删除后不再可操作。
		DeleteTask(ctx context.Context, in v1.TaskDeleteReq) (*v1.TaskDeleteOutput, error)
		// ListTasks 查询任务实例列表，可按成员、标签、日期和状态筛选。
		ListTasks(ctx context.Context, in v1.TaskListReq) (*v1.TaskListOutput, error)
		// CompleteTask 完成任务，在事务内写完成记录并增加星星。
		CompleteTask(ctx context.Context, in v1.TaskCompleteReq) (*v1.TaskCompleteOutput, error)
		// CancelTask 撤销任务完成，在同一事务内恢复待完成、记录撤销并冲正星星。
		CancelTask(ctx context.Context, in v1.TaskCancelReq) (*v1.TaskCancelOutput, error)
		// ResetTask 管理员重置任务：把已完成/已取消的 occurrence 恢复为 pending，
		// 退还当初发放的完成奖励星星，清理完成/取消审计记录，并通知被分配成员。
		// 仅 owner/administrator 可操作；成员本人撤销完成请走 CancelTask。
		ResetTask(ctx context.Context, in v1.TaskResetReq) (*v1.TaskResetOutput, error)
		// RegisterFile 登记客户端已直传到对象存储的文件元数据。
		// 后端只存元数据，不承载文件二进制流量；归属上传者本人，可选关联其所在圈子的成员。
		RegisterFile(ctx context.Context, in v1.FileRegisterReq) (*v1.FileRegisterOutput, error)
		// ProcessImageCleanup 在多个实例间领取到期的图片清理任务，并在数据库事务外操作存储。
		ProcessImageCleanup(ctx context.Context) error
		// UploadFile 后端代理上传图片。
		// 前端把文件以 multipart/form-data 提交到本接口，后端按 upload.provider 配置转存到 OSS 或本地目录，
		// 并登记元数据，返回可用于 photoAssetId 的 fileId 和可访问 URL。
		UploadFile(ctx context.Context, in v1.FileUploadReq) (*v1.FileUploadOutput, error)
	}
)

var (
	localTask ITask
)

func Task() ITask {
	if localTask == nil {
		panic("implement not found for interface ITask, forgot register?")
	}
	return localTask
}

func RegisterTask(i ITask) {
	localTask = i
}
