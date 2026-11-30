package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskCreateReq 是创建任务请求。
type TaskCreateReq struct {
	g.Meta         `path:"/tasks" method:"post" tags:"任务积分任务" summary:"创建任务"`
	CircleId       uint64   `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Title          string   `json:"title" v:"required|length:1,128" dc:"任务名称"`
	Notes          string   `json:"notes" dc:"任务备注"`
	Icon           string   `json:"icon" dc:"任务图标"`
	TagId          uint64   `json:"tagId" dc:"任务标签编号"`
	RewardStars    int      `json:"rewardStars" v:"min:0" dc:"完成奖励星星数"`
	PenaltyStars   int      `json:"penaltyStars" v:"min:0" dc:"未完成惩罚星星数"`
	MemberIds      []uint64 `json:"memberIds" dc:"指派成员编号列表"`
	RepeatRule     string   `json:"repeatRule" v:"in:none,day,week,month,year,custom" dc:"重复规则"`
	RepeatConfig   string   `json:"repeatConfig" dc:"重复配置，JSON格式"`
	TimeLimit      string   `json:"timeLimit" v:"in:all_day,custom" dc:"时间限制"`
	ReminderConfig string   `json:"reminderConfig" dc:"提醒配置，JSON格式"`
	StartDate      string   `json:"startDate" dc:"开始日期，yyyy-MM-dd"`
	EndDate        string   `json:"endDate" dc:"结束日期，yyyy-MM-dd"`
	RequirePhoto   bool     `json:"requirePhoto" dc:"是否需要照片凭证"`
}

// TaskCreateOutput 是创建任务业务输出。
type TaskCreateOutput struct {
	TaskId uint64 `json:"taskId" dc:"任务编号"`
}

// TaskUpdateReq 是更新任务请求。
type TaskUpdateReq struct {
	g.Meta       `path:"/tasks/{taskId}" method:"put" tags:"任务积分任务" summary:"更新任务"`
	TaskId       uint64   `json:"taskId" v:"required|min:1" dc:"任务编号"`
	Title        string   `json:"title" v:"required|length:1,128" dc:"任务名称"`
	Notes        string   `json:"notes" dc:"任务备注"`
	RewardStars  int      `json:"rewardStars" v:"min:0" dc:"完成奖励星星数"`
	MemberIds    []uint64 `json:"memberIds" dc:"指派成员编号列表"`
	RepeatRule   string   `json:"repeatRule" v:"in:none,day,week,month,year,custom" dc:"重复规则"`
	RepeatConfig string   `json:"repeatConfig" dc:"重复配置，JSON格式"`
	StartDate    string   `json:"startDate" dc:"开始日期"`
	EndDate      string   `json:"endDate" dc:"结束日期"`
}

// TaskUpdateOutput 是更新任务业务输出。
type TaskUpdateOutput struct {
	TaskId uint64 `json:"taskId" dc:"任务编号"`
}

// TaskListReq 是任务列表请求。
type TaskListReq struct {
	g.Meta    `path:"/tasks" method:"get" tags:"任务积分任务" summary:"查询任务列表"`
	CircleId  uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId  uint64 `json:"memberId" dc:"成员编号筛选"`
	TagId     uint64 `json:"tagId" dc:"标签编号筛选"`
	Date      string `json:"date" dc:"日期，yyyy-MM-dd"`
	Status    string `json:"status" v:"in:pending,completed,cancelled" dc:"状态筛选"`
	StartDate string `json:"startDate" dc:"起始日期"`
	EndDate   string `json:"endDate" dc:"结束日期"`
	Limit     int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50"`
}

// TaskListOutput 是任务列表业务输出。
type TaskListOutput struct {
	List []TaskListItem `json:"list" dc:"任务列表"`
}

// TaskListItem 是任务列表项。
type TaskListItem struct {
	TaskId       uint64 `json:"taskId" dc:"任务编号"`
	OccurrenceId uint64 `json:"occurrenceId" dc:"任务实例编号"`
	MemberId     uint64 `json:"memberId" dc:"成员编号"`
	Title        string `json:"title" dc:"任务名称"`
	Icon         string `json:"icon" dc:"任务图标"`
	TagId        uint64 `json:"tagId" dc:"任务标签编号，0表示无标签"`
	TagName      string `json:"tagName" dc:"标签名称，无标签时为空串"`
	TagColor     string `json:"tagColor" dc:"标签颜色，无标签时为空串"`
	TagIcon      string `json:"tagIcon" dc:"标签图标，无标签时为空串"`
	DueDate      string `json:"dueDate" dc:"任务日期"`
	Status       string `json:"status" dc:"状态"`
	RewardStars  int    `json:"rewardStars" dc:"奖励星星数"`
	RequirePhoto bool   `json:"requirePhoto" dc:"是否需要照片"`
}

// TaskCompleteReq 是完成任务请求。
type TaskCompleteReq struct {
	g.Meta       `path:"/tasks/{occurrenceId}/complete" method:"post" tags:"任务积分任务" summary:"完成任务"`
	OccurrenceId uint64 `json:"occurrenceId" v:"required|min:1" dc:"任务实例编号"`
	PhotoAssetId string `json:"photoAssetId" dc:"照片凭证资源编号"`
	Note         string `json:"note" dc:"完成说明"`
}

// TaskCompleteOutput 是完成任务业务输出。
type TaskCompleteOutput struct {
	OccurrenceId uint64 `json:"occurrenceId" dc:"任务实例编号"`
	StarBalance  int    `json:"starBalance" dc:"完成后星星余额"`
}

// TaskCancelReq 是取消任务完成请求。
type TaskCancelReq struct {
	g.Meta       `path:"/tasks/{occurrenceId}/cancel" method:"post" tags:"任务积分任务" summary:"取消任务完成"`
	OccurrenceId uint64 `json:"occurrenceId" v:"required|min:1" dc:"任务实例编号"`
	Reason       string `json:"reason" dc:"取消原因"`
}

// TaskCancelOutput 是取消任务业务输出。
type TaskCancelOutput struct {
	OccurrenceId uint64 `json:"occurrenceId" dc:"任务实例编号"`
	StarBalance  int    `json:"starBalance" dc:"取消后星星余额"`
}
