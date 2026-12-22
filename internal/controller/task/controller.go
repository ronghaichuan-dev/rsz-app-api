package task

import (
	"context"
	"strconv"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/service"
)

// Controller 是 task 微服务 HTTP 控制器。
type Controller struct{}

// New 创建 task 微服务控制器。
func New() *Controller {
	return &Controller{}
}

// Login 处理 task 用户登录请求。
func (c *Controller) Login(ctx context.Context, req *v1.UserLoginReq) (*v1.LoginOutput, error) {
	return service.Task().Login(ctx, *req)
}

// CreateCircle 处理创建圈子请求。
func (c *Controller) CreateCircle(ctx context.Context, req *v1.CircleCreateReq) (*v1.CircleCreateOutput, error) {
	return service.Task().CreateCircle(ctx, *req)
}

// ListCircles 处理圈子列表请求。
func (c *Controller) ListCircles(ctx context.Context, req *v1.CircleListReq) (*v1.CircleListOutput, error) {
	return service.Task().ListCircles(ctx, *req)
}

// GetCircleSelection 处理查询当前选中圈子请求。
func (c *Controller) GetCircleSelection(ctx context.Context, req *v1.CircleSelectionReq) (*v1.CircleSelectionOutput, error) {
	return service.Task().GetCircleSelection(ctx, *req)
}

// SelectCircle 处理选择圈子请求。
func (c *Controller) SelectCircle(ctx context.Context, req *v1.CircleSelectReq) (*v1.CircleSelectOutput, error) {
	return service.Task().SelectCircle(ctx, *req)
}

// ListMembers 处理成员列表请求。
func (c *Controller) ListMembers(ctx context.Context, req *v1.MemberListReq) (*v1.MemberListOutput, error) {
	return service.Task().ListMembers(ctx, req)
}

// CreateMember 处理添加成员请求。
func (c *Controller) CreateMember(ctx context.Context, req *v1.MemberCreateReq) (*v1.MemberCreateOutput, error) {
	return service.Task().CreateMember(ctx, *req)
}

// CreateInvitation 处理创建邀请码请求。
func (c *Controller) CreateInvitation(ctx context.Context, req *v1.InvitationCreateReq) (*v1.InvitationCreateOutput, error) {
	return service.Task().CreateInvitation(ctx, *req)
}

// PreviewInvitation 处理邀请码预览请求。
func (c *Controller) PreviewInvitation(ctx context.Context, req *v1.InvitationPreviewReq) (*v1.InvitationPreviewOutput, error) {
	return service.Task().PreviewInvitation(ctx, req.InviteCode)
}

// JoinInvitation 处理使用邀请码加入圈子请求。
func (c *Controller) JoinInvitation(ctx context.Context, req *v1.InvitationJoinReq) (*v1.InvitationJoinOutput, error) {
	return service.Task().JoinInvitation(ctx, *req)
}

// CreateTask 处理创建任务请求。
func (c *Controller) CreateTask(ctx context.Context, req *v1.TaskCreateReq) (*v1.TaskCreateOutput, error) {
	return service.Task().CreateTask(ctx, *req)
}

// UpdateTask 处理更新任务请求。
func (c *Controller) UpdateTask(ctx context.Context, req *v1.TaskUpdateReq) (*v1.TaskUpdateOutput, error) {
	return service.Task().UpdateTask(ctx, *req)
}

// DeleteTask 处理删除任务请求。
func (c *Controller) DeleteTask(ctx context.Context, req *v1.TaskDeleteReq) (*v1.TaskDeleteOutput, error) {
	return service.Task().DeleteTask(ctx, *req)
}

// ListTasks 处理任务列表请求。
func (c *Controller) ListTasks(ctx context.Context, req *v1.TaskListReq) (*v1.TaskListOutput, error) {
	return service.Task().ListTasks(ctx, *req)
}

// CompleteTask 处理完成任务请求。
func (c *Controller) CompleteTask(ctx context.Context, req *v1.TaskCompleteReq) (*v1.TaskCompleteOutput, error) {
	return service.Task().CompleteTask(ctx, *req)
}

// CancelTask 处理取消任务完成请求。
func (c *Controller) CancelTask(ctx context.Context, req *v1.TaskCancelReq) (*v1.TaskCancelOutput, error) {
	return service.Task().CancelTask(ctx, *req)
}

// GetStarBalance 处理星星余额请求。
func (c *Controller) GetStarBalance(ctx context.Context, req *v1.StarBalanceReq) (*v1.StarBalanceOutput, error) {
	return service.Task().GetStarBalance(ctx, req.MemberId)
}

// ListStarLedger 处理星星流水请求。
func (c *Controller) ListStarLedger(ctx context.Context, req *v1.StarLedgerListReq) (*v1.StarLedgerListOutput, error) {
	return service.Task().ListStarLedger(ctx, *req)
}

// AdjustStars 处理手工调整星星请求。
func (c *Controller) AdjustStars(ctx context.Context, req *v1.StarAdjustReq) (*v1.StarAdjustOutput, error) {
	key, err := requestIdempotencyKey(g.RequestFromCtx(ctx))
	if err != nil {
		return nil, err
	}
	req.IdempotencyKey = key
	return service.Task().AdjustStars(ctx, *req)
}

// GetStarRanking 处理星星排行榜请求。
func (c *Controller) GetStarRanking(ctx context.Context, req *v1.StarRankingReq) (*v1.StarRankingOutput, error) {
	return service.Task().GetStarRanking(ctx, *req)
}

// CreateReward 处理创建奖励请求。
func (c *Controller) CreateReward(ctx context.Context, req *v1.RewardCreateReq) (*v1.RewardCreateOutput, error) {
	return service.Task().CreateReward(ctx, *req)
}

// UpdateReward 处理编辑奖励请求。
func (c *Controller) UpdateReward(ctx context.Context, req *v1.RewardUpdateReq) (*v1.RewardUpdateOutput, error) {
	return service.Task().UpdateReward(ctx, *req)
}

// DeleteReward 处理删除奖励请求。
func (c *Controller) DeleteReward(ctx context.Context, req *v1.RewardDeleteReq) (*v1.RewardDeleteOutput, error) {
	return service.Task().DeleteReward(ctx, *req)
}

// ListRewards 处理奖励列表请求。
func (c *Controller) ListRewards(ctx context.Context, req *v1.RewardListReq) (*v1.RewardListOutput, error) {
	return service.Task().ListRewards(ctx, *req)
}

// RedeemReward 处理兑换奖励请求。
func (c *Controller) RedeemReward(ctx context.Context, req *v1.RewardRedeemReq) (*v1.RewardRedeemOutput, error) {
	request := g.RequestFromCtx(ctx)
	key, err := requestIdempotencyKey(request)
	if err != nil {
		return nil, err
	}
	req.IdempotencyKey = key
	// 奖励编号以路由参数为准，确保不同奖励的请求可以识别为幂等冲突。
	rewardID, err := strconv.ParseUint(request.GetRouter("rewardId").String(), 10, 64)
	if err != nil || rewardID == 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid reward id")
	}
	req.RewardId = rewardID
	return service.Task().RedeemReward(ctx, *req)
}

// requestIdempotencyKey 仅接受请求头中的单个幂等键。
func requestIdempotencyKey(request *ghttp.Request) (string, error) {
	if request == nil {
		return "", gerror.NewCode(gcode.CodeMissingParameter, consts.TaskMissingIdempotencyKey)
	}
	values := request.Header.Values(consts.TaskIdempotencyHeader)
	switch len(values) {
	case 0:
		return "", gerror.NewCode(gcode.CodeMissingParameter, consts.TaskMissingIdempotencyKey)
	case 1:
		return values[0], nil
	default:
		return "", gerror.NewCode(gcode.CodeInvalidParameter, consts.TaskInvalidIdempotencyKey)
	}
}

// ListExchanges 处理兑换历史请求。
func (c *Controller) ListExchanges(ctx context.Context, req *v1.ExchangeListReq) (*v1.ExchangeListOutput, error) {
	return service.Task().ListExchanges(ctx, *req)
}

// HandleExchange 处理兑换状态请求。
func (c *Controller) HandleExchange(ctx context.Context, req *v1.ExchangeHandleReq) (*v1.ExchangeHandleOutput, error) {
	return service.Task().HandleExchange(ctx, *req)
}

// SaveDeviceNotification 处理设备令牌登记或更新请求。
func (c *Controller) SaveDeviceNotification(ctx context.Context, req *v1.DeviceNotificationSaveReq) (*v1.DeviceNotificationSaveOutput, error) {
	return service.Task().SaveDeviceNotification(ctx, *req)
}

// DeleteDeviceNotification 处理设备令牌解绑请求。
func (c *Controller) DeleteDeviceNotification(ctx context.Context, req *v1.DeviceNotificationDeleteReq) (*v1.DeviceNotificationDeleteOutput, error) {
	return service.Task().DeleteDeviceNotification(ctx, *req)
}

// ListNotifications 处理通知列表请求。
func (c *Controller) ListNotifications(ctx context.Context, req *v1.NotificationListReq) (*v1.NotificationListOutput, error) {
	return service.Task().ListNotifications(ctx, *req)
}

// ReadNotification 处理通知已读请求。
func (c *Controller) ReadNotification(ctx context.Context, req *v1.NotificationReadReq) (*v1.NotificationReadOutput, error) {
	return service.Task().ReadNotification(ctx, *req)
}

// GetUserSetting 处理用户设置查询请求。
func (c *Controller) GetUserSetting(ctx context.Context, req *v1.UserSettingReq) (*v1.UserSettingOutput, error) {
	return service.Task().GetUserSetting(ctx)
}

// UpdateUserSetting 处理用户设置更新请求。
func (c *Controller) UpdateUserSetting(ctx context.Context, req *v1.UserSettingUpdateReq) (*v1.UserSettingUpdateOutput, error) {
	return service.Task().UpdateUserSetting(ctx, *req)
}

// GetAnalyticsSummary 处理任务或星星统计汇总请求。
func (c *Controller) GetAnalyticsSummary(ctx context.Context, req *v1.AnalyticsSummaryReq) (*v1.AnalyticsSummaryOutput, error) {
	return service.Task().GetAnalyticsSummary(ctx, *req)
}

// ListCompletedTasks 处理已完成任务明细请求。
func (c *Controller) ListCompletedTasks(ctx context.Context, req *v1.CompletedTaskListReq) (*v1.CompletedTaskListOutput, error) {
	return service.Task().ListCompletedTasks(ctx, *req)
}

// CompareAnalytics 处理成员数据对比请求。
func (c *Controller) CompareAnalytics(ctx context.Context, req *v1.AnalyticsCompareReq) (*v1.AnalyticsCompareOutput, error) {
	return service.Task().CompareAnalytics(ctx, *req)
}

// GetTaskDetail 处理查询任务详情请求。
func (c *Controller) GetTaskDetail(ctx context.Context, req *v1.TaskDetailReq) (*v1.TaskDetailOutput, error) {
	return service.Task().GetTaskDetail(ctx, *req)
}

// ResetTask 处理管理员重置任务请求。
func (c *Controller) ResetTask(ctx context.Context, req *v1.TaskResetReq) (*v1.TaskResetOutput, error) {
	return service.Task().ResetTask(ctx, *req)
}

// GetAccount 处理获取当前登录账号资料的请求。
func (c *Controller) GetAccount(ctx context.Context, _ *v1.AccountGetReq) (*v1.AccountGetRes, error) {
	return service.Task().GetAccount(ctx)
}

// UpdateAccount 处理更新当前登录用户信息请求。
func (c *Controller) UpdateAccount(ctx context.Context, req *v1.AccountUpdateReq) (*v1.AccountUpdateOutput, error) {
	return service.Task().UpdateAccount(ctx, *req)
}

// DeleteAccount 处理账号注销请求。
func (c *Controller) DeleteAccount(ctx context.Context, req *v1.AccountDeleteReq) (*v1.AccountDeleteOutput, error) {
	return service.Task().DeleteAccount(ctx, *req)
}

// AccountOAuthCallback 处理 Google 授权码回调请求。
func (c *Controller) AccountOAuthCallback(ctx context.Context, req *v1.AccountOAuthCallbackReq) (*v1.AccountOAuthCallbackOutput, error) {
	return service.Task().AccountOAuthCallback(ctx, *req)
}

// UploadFile 处理后端代理上传图片请求。
func (c *Controller) UploadFile(ctx context.Context, req *v1.FileUploadReq) (*v1.FileUploadOutput, error) {
	return service.Task().UploadFile(ctx, *req)
}

// RegisterFile 处理上传文件登记请求。
func (c *Controller) RegisterFile(ctx context.Context, req *v1.FileRegisterReq) (*v1.FileRegisterOutput, error) {
	return service.Task().RegisterFile(ctx, *req)
}

// UpdateCircle 处理更新圈子资料请求。
func (c *Controller) UpdateCircle(ctx context.Context, req *v1.CircleUpdateReq) (*v1.CircleUpdateOutput, error) {
	return service.Task().UpdateCircle(ctx, *req)
}

// DeleteCircle 处理解散圈子请求。
func (c *Controller) DeleteCircle(ctx context.Context, req *v1.CircleDeleteReq) (*v1.CircleDeleteOutput, error) {
	return service.Task().DeleteCircle(ctx, *req)
}

// LeaveCircle 处理退出群组请求。
func (c *Controller) LeaveCircle(ctx context.Context, req *v1.CircleLeaveReq) (*v1.CircleLeaveOutput, error) {
	return service.Task().LeaveCircle(ctx, *req)
}

// GetMemberDetail 处理查询成员详情请求。
func (c *Controller) GetMemberDetail(ctx context.Context, req *v1.MemberDetailReq) (*v1.MemberDetailOutput, error) {
	return service.Task().GetMemberDetail(ctx, *req)
}

// UpdateMember 处理更新成员资料请求。
func (c *Controller) UpdateMember(ctx context.Context, req *v1.MemberUpdateReq) (*v1.MemberUpdateOutput, error) {
	return service.Task().UpdateMember(ctx, *req)
}

// DeleteMember 处理移除成员请求。
func (c *Controller) DeleteMember(ctx context.Context, req *v1.MemberDeleteReq) (*v1.MemberDeleteOutput, error) {
	return service.Task().DeleteMember(ctx, *req)
}

// ListTags 处理查询圈子标签列表请求。
func (c *Controller) ListTags(ctx context.Context, req *v1.TagListReq) (*v1.TagListOutput, error) {
	return service.Task().ListTags(ctx, *req)
}

// CreateTag 处理创建圈子标签请求。
func (c *Controller) CreateTag(ctx context.Context, req *v1.TagCreateReq) (*v1.TagCreateOutput, error) {
	return service.Task().CreateTag(ctx, *req)
}

// UpdateTag 处理更新圈子标签请求。
func (c *Controller) UpdateTag(ctx context.Context, req *v1.TagUpdateReq) (*v1.TagUpdateOutput, error) {
	return service.Task().UpdateTag(ctx, *req)
}

// DeleteTag 处理删除圈子标签请求。
func (c *Controller) DeleteTag(ctx context.Context, req *v1.TagDeleteReq) (*v1.TagDeleteOutput, error) {
	return service.Task().DeleteTag(ctx, *req)
}
