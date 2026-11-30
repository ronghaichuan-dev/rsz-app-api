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
		// GetAnalyticsSummary 查询成员任务完成数或星星数量统计汇总。
		GetAnalyticsSummary(ctx context.Context, in v1.AnalyticsSummaryReq) (*v1.AnalyticsSummaryOutput, error)
		// ListCompletedTasks 查询成员已完成任务明细。
		ListCompletedTasks(ctx context.Context, in v1.CompletedTaskListReq) (*v1.CompletedTaskListOutput, error)
		// CompareAnalytics 对比两名成员的任务或星星统计。
		CompareAnalytics(ctx context.Context, in v1.AnalyticsCompareReq) (*v1.AnalyticsCompareOutput, error)
		// CreateCircle 创建圈子并把当前用户设为所有者。
		CreateCircle(ctx context.Context, in v1.CircleCreateReq) (*v1.CircleCreateOutput, error)
		// ListCircles 查询当前用户加入的圈子及角色。
		ListCircles(ctx context.Context) (*v1.CircleListOutput, error)
		// SelectCircle 选择当前圈子，校验用户必须是该圈子成员。
		SelectCircle(ctx context.Context, in v1.CircleSelectReq) (*v1.CircleSelectOutput, error)
		// GetEnums 返回 task 服务全部业务枚举取值，供前端联调与文档查阅。
		// 枚举值统一引用 consts 包常量，避免与业务校验脱节。
		GetEnums(ctx context.Context, in v1.EnumsReq) (*v1.EnumsOutput, error)
		// Login 根据登录方式完成 task 用户登录。
		Login(ctx context.Context, in v1.UserLoginReq) (*v1.LoginOutput, error)
		// ListMembers 查询圈子成员列表。
		ListMembers(ctx context.Context, circleId uint64) (*v1.MemberListOutput, error)
		// CreateMember 添加圈子成员，仅管理员或所有者可操作。
		CreateMember(ctx context.Context, in v1.MemberCreateReq) (*v1.MemberCreateOutput, error)
		// CreateInvitation 创建邀请码，仅管理员或所有者可操作。
		CreateInvitation(ctx context.Context, in v1.InvitationCreateReq) (*v1.InvitationCreateOutput, error)
		// PreviewInvitation 预览邀请码对应的圈子信息。
		PreviewInvitation(ctx context.Context, inviteCode string) (*v1.InvitationPreviewOutput, error)
		// CreateReward 创建奖励并保存可兑换成员分配。
		CreateReward(ctx context.Context, in v1.RewardCreateReq) (*v1.RewardCreateOutput, error)
		// ListRewards 查询圈子奖励列表。
		ListRewards(ctx context.Context, in v1.RewardListReq) (*v1.RewardListOutput, error)
		// RedeemReward 兑换奖励，在事务内校验余额和重复周期并扣减星星。
		RedeemReward(ctx context.Context, in v1.RewardRedeemReq) (*v1.RewardRedeemOutput, error)
		// ListExchanges 查询兑换历史，可按成员、圆圈、状态、日期筛选。
		ListExchanges(ctx context.Context, in v1.ExchangeListReq) (*v1.ExchangeListOutput, error)
		// HandleExchange 处理兑换兑现状态，撤销时回滚星星。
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
		// ListStarLedger 查询成员星星流水，按时间倒序返回。
		ListStarLedger(ctx context.Context, in v1.StarLedgerListReq) (*v1.StarLedgerListOutput, error)
		// AdjustStars 手工调整星星余额，在事务内写流水并更新余额投影。
		AdjustStars(ctx context.Context, in v1.StarAdjustReq) (*v1.StarAdjustOutput, error)
		// GetStarRanking 查询圈子内成员星星排行榜。
		GetStarRanking(ctx context.Context, circleId uint64) (*v1.StarRankingOutput, error)
		// ListTags 查询圈子的标签列表（不含已删除）。
		ListTags(ctx context.Context, in v1.TagListReq) (*v1.TagListOutput, error)
		// CreateTag 在圈子内创建标签。
		CreateTag(ctx context.Context, in v1.TagCreateReq) (*v1.TagCreateOutput, error)
		// UpdateTag 更新圈子内的标签。
		UpdateTag(ctx context.Context, in v1.TagUpdateReq) (*v1.TagUpdateOutput, error)
		// DeleteTag 软删除圈子内的标签；若仍有任务引用则拒绝删除。
		DeleteTag(ctx context.Context, in v1.TagDeleteReq) (*v1.TagDeleteOutput, error)
		// CreateTask 创建任务并按重复规则展开实例。
		CreateTask(ctx context.Context, in v1.TaskCreateReq) (*v1.TaskCreateOutput, error)
		// UpdateTask 更新任务配置并重建成员分配。
		UpdateTask(ctx context.Context, in v1.TaskUpdateReq) (*v1.TaskUpdateOutput, error)
		// ListTasks 查询任务实例列表，可按成员、标签、日期和状态筛选。
		ListTasks(ctx context.Context, in v1.TaskListReq) (*v1.TaskListOutput, error)
		// CompleteTask 完成任务，在事务内写完成记录并增加星星。
		CompleteTask(ctx context.Context, in v1.TaskCompleteReq) (*v1.TaskCompleteOutput, error)
		// CancelTask 取消任务完成，在事务内写取消记录并回滚星星。
		CancelTask(ctx context.Context, in v1.TaskCancelReq) (*v1.TaskCancelOutput, error)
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
