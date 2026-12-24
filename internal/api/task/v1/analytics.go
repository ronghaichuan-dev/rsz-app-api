package v1

import "github.com/gogf/gf/v2/frame/g"

// 统计模块稳定枚举常量。
const (
	// AnalyticsMetricTasks 表示按任务完成数统计。
	AnalyticsMetricTasks = "tasks"
	// AnalyticsMetricStars 表示按区间内星星流水的净变动统计。
	AnalyticsMetricStars = "stars"
	// AnalyticsRangeWeekly 表示按周统计。
	AnalyticsRangeWeekly = "weekly"
	// AnalyticsRangeMonthly 表示按月统计。
	AnalyticsRangeMonthly = "monthly"
	// AnalyticsRangeCustom 表示自定义时间范围统计。
	AnalyticsRangeCustom = "custom"
)

// AnalyticsPoint 是统计图表的一个数据点。
type AnalyticsPoint struct {
	Label  string `json:"label" dc:"展示标签"`
	Date   string `json:"date" dc:"日期，格式yyyy-MM-dd"`
	Hour   int    `json:"hour" dc:"小时，0-23"`
	Value  int    `json:"value" dc:"统计值"`
	DateAt int64  `json:"dateAt" dc:"该时间点Unix秒时间戳"`
}

// AnalyticsSummaryReq 是任务或星星统计汇总请求。
type AnalyticsSummaryReq struct {
	g.Meta   `path:"/analytics/summary" method:"get" tags:"任务积分数据" summary:"查询任务或星星统计汇总"`
	MemberId uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Metric   string `json:"metric" v:"required|in:tasks,stars" dc:"指标：tasks=任务完成数、stars=星星净变动（正负流水合计）"`
	Range    string `json:"range" v:"in:weekly,monthly,custom" dc:"范围：weekly=本周(起始日由weekStart决定)、monthly=本月、custom=自定义(from/to，最长365天)"`
	From     string `json:"from" v:"date-ymd#date must be yyyy-MM-dd" dc:"开始日期，格式yyyy-MM-dd"`
	To       string `json:"to" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期，格式yyyy-MM-dd"`
	BaseDate string `json:"baseDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"周/月基准日期，格式yyyy-MM-dd"`
	Timezone string `json:"timezone" dc:"用户时区IANA标识，如Asia/Shanghai；不传默认UTC。示例：UTC=协调世界时、Asia/Shanghai=中国标准时间、America/Los_Angeles=美国太平洋时间、Europe/Paris=欧洲中部时间；可传任意合法IANA标识"`
}

// AnalyticsSummaryOutput 是统计汇总业务输出。
type AnalyticsSummaryOutput struct {
	MemberId uint64           `json:"memberId" dc:"成员编号"`
	Metric   string           `json:"metric" dc:"指标：tasks=任务完成数、stars=星星净变动（正负流水合计）"`
	Range    string           `json:"range" dc:"范围：weekly=本周(起始日由weekStart决定)、monthly=本月、custom=自定义(from/to，最长365天)"`
	From     string           `json:"from" dc:"开始日期"`
	To       string           `json:"to" dc:"结束日期"`
	Total    int              `json:"total" dc:"总数"`
	Daily    []AnalyticsPoint `json:"daily" dc:"按天统计"`
	Hourly   []AnalyticsPoint `json:"hourly" dc:"按小时统计"`
}

// CompletedTaskDetail 是已完成任务明细项。
type CompletedTaskDetail struct {
	TaskId       uint64 `json:"taskId" dc:"任务定义编号"`
	OccurrenceId uint64 `json:"occurrenceId" dc:"任务实例编号，撤销完成/管理员重置时传此ID给 /v1/tasks/{occurrenceId}/cancel 或 /reset"`
	MemberId     uint64 `json:"memberId" dc:"成员编号"`
	Title        string `json:"title" dc:"任务名称"`
	Icon         string `json:"icon" dc:"任务图标"`
	Star         int    `json:"star" dc:"获得星星数"`
	PhotoUrl     string `json:"photoUrl" dc:"照片凭证地址"`
	CompletedAt  int64  `json:"completedAt" dc:"完成时间Unix秒时间戳"`
}

// CompletedTaskListReq 是已完成任务明细请求。
type CompletedTaskListReq struct {
	g.Meta   `path:"/analytics/tasks/completed" method:"get" tags:"任务积分数据" summary:"查询已完成任务明细"`
	MemberId uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	From     string `json:"from" v:"date-ymd#date must be yyyy-MM-dd" dc:"开始日期"`
	To       string `json:"to" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期"`
	Range    string `json:"range" v:"in:weekly,monthly,custom" dc:"范围：weekly=本周(起始日由weekStart决定)、monthly=本月、custom=自定义(from/to，最长365天)"`
	BaseDate string `json:"baseDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"周/月基准日期"`
	Timezone string `json:"timezone" dc:"用户时区IANA标识，如Asia/Shanghai；不传默认UTC。示例：UTC=协调世界时、Asia/Shanghai=中国标准时间、America/Los_Angeles=美国太平洋时间、Europe/Paris=欧洲中部时间；可传任意合法IANA标识"`
	Limit    int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
	Offset   int    `json:"offset" v:"min:0" dc:"分页偏移量，默认0；与limit配合翻页，翻页时传上一次响应的nextOffset"`
}

// CompletedTaskListOutput 是已完成任务明细业务输出。
type CompletedTaskListOutput struct {
	From       string                `json:"from" dc:"开始日期"`
	To         string                `json:"to" dc:"结束日期"`
	Total      int                   `json:"total" dc:"符合筛选条件的总条数（不是本页条数）"`
	List       []CompletedTaskDetail `json:"list" dc:"任务明细列表"`
	HasMore    bool                  `json:"hasMore" dc:"是否还有下一页"`
	NextOffset int                   `json:"nextOffset" dc:"下一页偏移量；hasMore=false时为0"`
}

// AnalyticsCompareReq 是成员数据对比请求。
type AnalyticsCompareReq struct {
	g.Meta          `path:"/analytics/compare" method:"get" tags:"任务积分数据" summary:"成员数据对比"`
	CircleId        uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId        uint64 `json:"memberId" v:"required|min:1" dc:"当前成员编号"`
	CompareMemberId uint64 `json:"compareMemberId" v:"required|min:1" dc:"对比成员编号"`
	Metric          string `json:"metric" v:"required|in:tasks,stars" dc:"指标：tasks=任务完成数、stars=星星净变动（正负流水合计）"`
	Range           string `json:"range" v:"in:weekly,monthly,custom" dc:"范围：weekly=本周(起始日由weekStart决定)、monthly=本月、custom=自定义(from/to，最长365天)"`
	From            string `json:"from" v:"date-ymd#date must be yyyy-MM-dd" dc:"开始日期"`
	To              string `json:"to" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期"`
	BaseDate        string `json:"baseDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"周/月基准日期"`
	Timezone        string `json:"timezone" dc:"用户时区IANA标识，如Asia/Shanghai；不传默认UTC。示例：UTC=协调世界时、Asia/Shanghai=中国标准时间、America/Los_Angeles=美国太平洋时间、Europe/Paris=欧洲中部时间；可传任意合法IANA标识"`
}

// AnalyticsCompareSide 是对比一方的统计数据。
type AnalyticsCompareSide struct {
	MemberId uint64           `json:"memberId" dc:"成员编号"`
	Name     string           `json:"name" dc:"成员名称"`
	Total    int              `json:"total" dc:"总数"`
	Daily    []AnalyticsPoint `json:"daily" dc:"按天统计"`
}

// AnalyticsCompareOutput 是数据对比业务输出。
type AnalyticsCompareOutput struct {
	Metric  string               `json:"metric" dc:"指标：tasks=任务完成数、stars=星星净变动（正负流水合计）"`
	Range   string               `json:"range" dc:"范围：weekly=本周(起始日由weekStart决定)、monthly=本月、custom=自定义(from/to，最长365天)"`
	From    string               `json:"from" dc:"开始日期"`
	To      string               `json:"to" dc:"结束日期"`
	Current AnalyticsCompareSide `json:"current" dc:"当前成员统计"`
	Compare AnalyticsCompareSide `json:"compare" dc:"对比成员统计"`
}
