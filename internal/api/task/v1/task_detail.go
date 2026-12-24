package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskDetailReq 是查询任务详情请求。
type TaskDetailReq struct {
	g.Meta `path:"/tasks/{taskId}" method:"get" tags:"任务积分任务" summary:"查询任务详情"`
	TaskId uint64 `json:"taskId" v:"required|min:1" dc:"任务编号"`
}

// TaskDetailOutput 是任务详情业务输出（任务定义的完整配置）。
type TaskDetailOutput struct {
	TaskId         uint64   `json:"taskId" dc:"任务编号"`
	CircleId       uint64   `json:"circleId" dc:"圈子编号"`
	Title          string   `json:"title" dc:"任务名称"`
	Notes          string   `json:"notes" dc:"任务备注"`
	Icon           string   `json:"icon" dc:"任务图标"`
	TagId          uint64   `json:"tagId" dc:"标签编号，0表示无标签"`
	RewardStars    int      `json:"rewardStars" dc:"完成奖励星星数"`
	PenaltyStars   int      `json:"penaltyStars" dc:"惩罚星星数"`
	PenaltyEnabled bool     `json:"penaltyEnabled" dc:"惩罚开关"`
	RepeatRule     string   `json:"repeatRule" dc:"重复规则：none=不重复、day=每天、week=每周、month=每月、year=每年、custom=自定义"`
	RepeatConfig   string   `json:"repeatConfig" dc:"重复配置JSON"`
	RepeatEndCount int      `json:"repeatEndCount" dc:"重复按次数结束数量"`
	TimeLimit      string   `json:"timeLimit" dc:"时间限制类型：all_day=全天任意时间可完成、custom=自定义截止时间"`
	TimeLimitTime  string   `json:"timeLimitTime" dc:"截止时间点HH:mm，仅展示用"`
	DeadlineAt     int64    `json:"deadlineAt" dc:"任务截止绝对时间Unix秒"`
	ReminderConfig string   `json:"reminderConfig" dc:"提醒配置 JSON 字符串（结构同创建任务）。\n\n对象示例：\n\n    {\"preset\":\"minutes_before_deadline\",\"amount\":15,\"remindAt\":1767488700}\n\n字段：preset=same_day|days_before_start|on_deadline|minutes_before_deadline|custom；amount=提前天数/分钟数；timeOfDay=仅 custom 的 HH:mm；remindAt=10 位 Unix 秒绝对提醒时间"`
	StartDate      string   `json:"startDate" dc:"开始日期"`
	EndDate        string   `json:"endDate" dc:"结束日期，空表示不限"`
	RequirePhoto   bool     `json:"requirePhoto" dc:"是否需要照片凭证"`
	MemberIds      []uint64 `json:"memberIds" dc:"仍在任务所属圈子内的分配成员编号列表"`
}
