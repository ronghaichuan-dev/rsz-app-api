package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskCreateReq 是创建任务请求。
type TaskCreateReq struct {
	g.Meta         `path:"/tasks" method:"post" tags:"任务积分任务" summary:"创建任务"`
	CircleId       uint64   `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Title          string   `json:"title" v:"required|length:1,128" dc:"任务名称"`
	Notes          string   `json:"notes" dc:"任务备注"`
	Icon           string   `json:"icon" v:"length:0,128" dc:"任务图标"`
	TagId          uint64   `json:"tagId" dc:"任务标签编号，0表示无标签"`
	RewardStars    int      `json:"rewardStars" v:"min:0" dc:"完成奖励星星数"`
	PenaltyStars   int      `json:"penaltyStars" v:"min:0" dc:"未完成惩罚星星数"`
	PenaltyEnabled bool     `json:"penaltyEnabled" dc:"惩罚开关，false时超时不扣惩罚星"`
	MemberIds      []uint64 `json:"memberIds" dc:"指派成员编号列表"`
	RepeatRule     string   `json:"repeatRule" v:"in:none,day,week,month,year,custom" dc:"重复规则：none=不重复、day=每天、week=每周、month=每月、year=每年、custom=自定义"`
	RepeatConfig   string   `json:"repeatConfig" dc:"重复配置为 JSON 字符串，前端传 JSON.stringify 后的字符串；仅 repeatRule=custom/week 使用。字段：interval_days=custom 规则的间隔天数（大于0时从 startDate 起每隔 N 天生成，省略或不大于0时只生成 startDate）；weekdays=week 规则的星期列表，1=周一、2=周二、3=周三、4=周四、5=周五、6=周六、7=周日（省略或空数组默认每周一）。custom 示例：{\"interval_days\":3}；week 示例：{\"weekdays\":[1,3,5]}。week 规则忽略 interval_days，custom 规则忽略 weekdays。其他 repeatRule 忽略 repeatConfig。"`
	RepeatEndCount int      `json:"repeatEndCount" v:"min:0|max:365" dc:"重复按次数结束，0表示仅按结束日期"`
	TimeLimit      string   `json:"timeLimit" v:"in:all_day,custom" dc:"时间限制：all_day=全天任意时间可完成、custom=自定义截止时间(需传deadlineAt)"`
	TimeLimitTime  string   `json:"timeLimitTime" v:"length:0,5" dc:"截止时间点HH:mm，仅展示用"`
	DeadlineAt     int64    `json:"deadlineAt" v:"between:0,9999999999#deadlineAt must be Unix seconds" dc:"任务截止绝对时间Unix秒，timeLimit=custom时必传"`
	ReminderConfig string   `json:"reminderConfig" dc:"提醒配置，JSON 字符串（对象先 JSON.stringify），无提醒传空串 \"\"。\n\n字段：\n- preset: same_day | days_before_start | on_deadline | minutes_before_deadline | custom\n- amount: days_before_start/custom=提前天数(0/1/3/7)；minutes_before_deadline=提前分钟数(5/15/30/60)；其余预设为 0\n- timeOfDay: \"HH:mm\"，仅 custom 传，用于回显滚轮时间点\n- remindAt: 10 位 Unix 秒绝对提醒时间，前端按手机本地时区计算，必须大于当前时间\n\n场景：\n- 无 Time limit (timeLimit=all_day)：same_day(0)=That day 09:00；days_before_start(1/3/7)=提前 1/3 天、1 周，时间 09:00\n- 有 Time limit (如 timeLimitTime=12:00)：on_deadline=On time(12:00)；minutes_before_deadline(5/15/30/60)=提前 5/15/30 分钟、1 小时\n- custom：滚轮选偏移天数 + timeOfDay，换算得到 remindAt\n\n校验：remindAt <= now 时提示 \"The reminder time has expired.\" 并禁止保存；timeLimit 从 custom 改回 all_day 时须清空提醒或改用 days_before_start；重复任务按每个 occurrence 计算。\n\nJSON 对象示例（前端先 JSON.stringify，再作为 reminderConfig 字符串传入）：\n\n    {\"preset\":\"minutes_before_deadline\",\"amount\":15,\"remindAt\":1767488700}\n    {\"preset\":\"days_before_start\",\"amount\":1,\"remindAt\":1778754000}\n    {\"preset\":\"custom\",\"amount\":2,\"timeOfDay\":\"09:00\",\"remindAt\":1778840400}"`
	StartDate      string   `json:"startDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"开始日期，yyyy-MM-dd"`
	EndDate        string   `json:"endDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期，yyyy-MM-dd，不重复任务使用该日期作为完成日期"`
	RequirePhoto   bool     `json:"requirePhoto" dc:"是否需要照片凭证"`
}

// TaskCreateOutput 是创建任务业务输出。
type TaskCreateOutput struct {
	TaskId uint64 `json:"taskId" dc:"任务编号"`
}

// TaskUpdateReq 是更新任务请求。
type TaskUpdateReq struct {
	g.Meta         `path:"/tasks/{taskId}" method:"put" tags:"任务积分任务" summary:"更新任务"`
	TaskId         uint64   `json:"taskId" v:"required|min:1" dc:"任务编号"`
	Title          string   `json:"title" v:"required|length:1,128" dc:"任务名称"`
	Notes          string   `json:"notes" dc:"任务备注"`
	Icon           string   `json:"icon" v:"length:0,128" dc:"任务图标"`
	TagId          uint64   `json:"tagId" dc:"任务标签编号，0表示无标签"`
	RewardStars    int      `json:"rewardStars" v:"min:0" dc:"完成奖励星星数"`
	PenaltyStars   int      `json:"penaltyStars" v:"min:0" dc:"未完成惩罚星星数"`
	PenaltyEnabled bool     `json:"penaltyEnabled" dc:"惩罚开关，false时超时不扣惩罚星"`
	TimeLimit      string   `json:"timeLimit" v:"in:all_day,custom" dc:"时间限制：all_day=全天任意时间可完成、custom=自定义截止时间(需传deadlineAt)"`
	TimeLimitTime  string   `json:"timeLimitTime" v:"length:0,5" dc:"截止时间点HH:mm，仅展示用"`
	DeadlineAt     int64    `json:"deadlineAt" v:"between:0,9999999999#deadlineAt must be Unix seconds" dc:"任务截止绝对时间Unix秒，timeLimit=custom时必传"`
	ReminderConfig *string  `json:"reminderConfig" dc:"提醒配置，格式同创建接口。不传=保留原提醒；传空串=清除提醒；传 JSON 字符串=更新提醒。\n\n字段：preset=same_day(当天09:00)|days_before_start(开始前N天09:00，N取0-30，快捷项0/1/3/7)|on_deadline(截止准点)|minutes_before_deadline(截止前N分钟，快捷项5/15/30/60)|custom(自定义偏移天数0-30 + timeOfDay的HH:mm)；amount=偏移天数或分钟数；remindAt=10位Unix秒绝对提醒时间(首个实例，重复任务按日历日差平移)。\n\n示例：\n\n    {\"preset\":\"minutes_before_deadline\",\"amount\":15,\"remindAt\":1767488700}\n    {\"preset\":\"custom\",\"amount\":2,\"timeOfDay\":\"09:00\",\"remindAt\":1778840400}"`
	RequirePhoto   bool     `json:"requirePhoto" dc:"是否需要照片凭证"`
	MemberIds      []uint64 `json:"memberIds" dc:"任务所属圈子内有效成员的 memberId 列表，省略保留原分配"`
	RepeatRule     string   `json:"repeatRule" v:"in:none,day,week,month,year,custom" dc:"重复规则：none=不重复、day=每天、week=每周、month=每月、year=每年、custom=自定义"`
	RepeatConfig   string   `json:"repeatConfig" dc:"重复配置，JSON格式"`
	RepeatEndCount int      `json:"repeatEndCount" v:"min:0|max:365" dc:"重复按次数结束，0表示仅按结束日期"`
	StartDate      *string  `json:"startDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"开始日期，省略保留原值，空串清除"`
	EndDate        *string  `json:"endDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期，省略保留原值，空串清除。不重复任务使用该日期作为完成日期"`
}

// TaskUpdateOutput 是更新任务业务输出。
type TaskUpdateOutput struct {
	TaskId uint64 `json:"taskId" dc:"任务编号"`
}

// TaskDeleteReq 是删除任务请求。
type TaskDeleteReq struct {
	g.Meta `path:"/tasks/{taskId}" method:"delete" tags:"任务积分任务" summary:"删除任务"`
	TaskId uint64 `json:"taskId" v:"required|min:1" dc:"任务编号"`
}

// TaskDeleteOutput 是删除任务业务输出。
type TaskDeleteOutput struct {
	TaskId uint64 `json:"taskId" dc:"任务编号"`
}

// TaskListReq 是任务列表请求。
type TaskListReq struct {
	g.Meta    `path:"/tasks" method:"get" tags:"任务积分任务" summary:"查询任务列表"`
	CircleId  uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId  uint64 `json:"memberId" dc:"成员编号筛选"`
	TagId     uint64 `json:"tagId" dc:"标签编号筛选"`
	Date      string `json:"date" v:"date-ymd#date must be yyyy-MM-dd" dc:"日期，yyyy-MM-dd"`
	Status    string `json:"status" v:"in:pending,completed,cancelled" dc:"状态筛选：pending=待完成、completed=已完成、cancelled=已取消"`
	StartDate string `json:"startDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"起始日期"`
	EndDate   string `json:"endDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期"`
	Limit     int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
	Offset    int    `json:"offset" v:"min:0" dc:"分页偏移量，默认0；翻页时传上一页响应的nextOffset"`
}

// TaskListOutput 是任务列表业务输出。
type TaskListOutput struct {
	List       []TaskListItem `json:"list" dc:"当前页任务列表"`
	HasMore    bool           `json:"hasMore" dc:"是否还有下一页"`
	NextOffset int            `json:"nextOffset" dc:"下一页偏移量；hasMore=false时为0"`
}

// TaskListItem 是任务列表项。
type TaskListItem struct {
	TaskId         uint64 `json:"taskId" dc:"任务编号"`
	OccurrenceId   uint64 `json:"occurrenceId" dc:"任务实例编号"`
	MemberId       uint64 `json:"memberId" dc:"成员编号"`
	Title          string `json:"title" dc:"任务名称"`
	Icon           string `json:"icon" dc:"任务图标"`
	TagId          uint64 `json:"tagId" dc:"任务标签编号，0表示无标签"`
	TagName        string `json:"tagName" dc:"标签名称，无标签时为空串"`
	TagColor       string `json:"tagColor" dc:"标签颜色，无标签时为空串"`
	TagIcon        string `json:"tagIcon" dc:"标签图标，无标签时为空串"`
	DueDate        string `json:"dueDate" dc:"任务日期"`
	TimeLimitTime  string `json:"timeLimitTime" dc:"截止时间点HH:mm，仅展示用"`
	DeadlineAt     int64  `json:"deadlineAt" dc:"任务截止绝对时间Unix秒，0表示无截止"`
	PenaltyStars   int    `json:"penaltyStars" dc:"超时惩罚星星数"`
	PenaltyEnabled bool   `json:"penaltyEnabled" dc:"惩罚开关"`
	PenaltyApplied bool   `json:"penaltyApplied" dc:"是否已扣惩罚星"`
	RepeatEndCount int    `json:"repeatEndCount" dc:"重复按次数结束数量，0表示不限制"`
	Status         string `json:"status" dc:"状态：pending=待完成、completed=已完成、cancelled=已取消"`
	RewardStars    int    `json:"rewardStars" dc:"奖励星星数"`
	PhotoUrl       string `json:"photoUrl" dc:"任务完成时上传的图片URL，未完成或取消时为空"`
	RequirePhoto   bool   `json:"requirePhoto" dc:"是否需要照片"`
	HasRepeat      bool   `json:"hasRepeat" dc:"是否有重复规则"`
	HasReminder    bool   `json:"hasReminder" dc:"是否设置了提醒或时间限制"`
	HasNotes       bool   `json:"hasNotes" dc:"是否有备注"`
}

// TaskCompleteReq 是完成任务请求。
type TaskCompleteReq struct {
	g.Meta       `path:"/tasks/{occurrenceId}/complete" method:"post" tags:"任务积分任务" summary:"完成任务"`
	OccurrenceId uint64 `json:"occurrenceId" v:"required|min:1" dc:"任务实例编号"`
	PhotoAssetId string `json:"photoAssetId" dc:"照片凭证资源编号，字符串类型；值可能是纯数字字符串，前端勿转成number"`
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
