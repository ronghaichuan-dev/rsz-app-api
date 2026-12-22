package v1

import "github.com/gogf/gf/v2/frame/g"

// StarBalanceOutput 是星星余额业务输出。
type StarBalanceOutput struct {
	MemberId uint64 `json:"memberId" dc:"成员编号"`
	Balance  int    `json:"balance" dc:"星星余额"`
}

// StarLedgerListReq 是星星流水列表请求。
// 日期按 timezone 对应的当地日历日解释（默认 UTC），区间两端均包含。
// cursor 优先于 offset；首次请求不传 cursor，后续传上一页的 nextCursor。
type StarLedgerListReq struct {
	g.Meta     `path:"/stars/ledger" method:"get" tags:"任务积分星星" summary:"查询星星流水"`
	MemberId   uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	ChangeType string `json:"changeType" v:"in:,task_completion,task_cancel,reward_exchange,adjustment,task_penalty,task_reset" dc:"流水类型筛选，不传返回全部：task_completion=任务完成、task_cancel=任务取消、task_reset=任务重置、reward_exchange=奖励兑换、adjustment=手工调整、task_penalty=超时惩罚"`
	StartDate  string `json:"startDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"起始日期yyyy-MM-dd，按timezone解释为当地00:00:00"`
	EndDate    string `json:"endDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期yyyy-MM-dd，按timezone解释为当地23:59:59"`
	Timezone   string `json:"timezone" dc:"日期口径IANA时区，如Asia/Shanghai；默认UTC"`
	Offset     int    `json:"offset" v:"min:0" dc:"偏移量，默认0；传cursor时忽略"`
	Cursor     string `json:"cursor" dc:"上一页返回的nextCursor，稳定游标分页；优先于offset"`
	Limit      int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50"`
}

// StarLedgerListOutput 是星星流水列表业务输出。
type StarLedgerListOutput struct {
	List       []StarLedgerItem `json:"list" dc:"流水列表"`
	HasMore    bool             `json:"hasMore" dc:"是否还有下一页"`
	NextCursor string           `json:"nextCursor" dc:"下一页游标；hasMore=false时为空串"`
	NextOffset int              `json:"nextOffset" dc:"下一页偏移量；使用cursor分页时为0"`
	Timezone   string           `json:"timezone" dc:"本次日期过滤采用的时区"`
}

// StarLedgerItem 是星星流水项。
type StarLedgerItem struct {
	Id           uint64 `json:"id" dc:"流水编号"`
	ChangeType   string `json:"changeType" dc:"变动类型：task_completion=任务完成、task_cancel=任务取消、task_reset=任务重置、reward_exchange=奖励兑换、adjustment=手工调整、task_penalty=超时惩罚"`
	Amount       int    `json:"amount" dc:"变动数量"`
	BalanceAfter int    `json:"balanceAfter" dc:"变动后余额"`
	Title        string `json:"title" dc:"流水标题"`
	CreatedAt    int64  `json:"createdAt" dc:"创建时间Unix秒时间戳"`
}

// StarAdjustDirectionPlus 表示增加星星。
const StarAdjustDirectionPlus = "plus"

// StarAdjustDirectionMinus 表示扣减星星。
const StarAdjustDirectionMinus = "minus"

// StarAdjustReq 是手工调整星星请求。
type StarAdjustReq struct {
	g.Meta         `path:"/stars/adjust" method:"post" tags:"任务积分星星" summary:"手工调整星星"`
	MemberId       uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	Direction      string `json:"direction" v:"required|in:plus,minus" dc:"调整方向：plus=增加、minus=扣减；amount只传正数"`
	Amount         int    `json:"amount" v:"required|min:1|max:10000" dc:"调整数量，只传正数，增减由direction决定"`
	Reason         string `json:"reason" v:"required|length:1,128" dc:"调整原因"`
	IdempotencyKey string `json:"Idempotency-Key,omitempty" p:"Idempotency-Key" in:"header" v:"required#idempotency key is required" dc:"幂等 UUID；相同操作重试时复用，变更参数返回 409"`
}

// StarAdjustOutput 是手工调整星星业务输出。
type StarAdjustOutput struct {
	MemberId uint64 `json:"memberId" dc:"成员编号"`
	Balance  int    `json:"balance" dc:"调整后余额"`
}

// StarRankingOutput 是星星排行榜业务输出。
type StarRankingOutput struct {
	Total int               `json:"total" dc:"符合筛选条件的成员总数"`
	List  []StarRankingItem `json:"list" dc:"当前页排行榜列表"`
}

// StarRankingItem 是排行榜项。
type StarRankingItem struct {
	Rank      int    `json:"rank" dc:"排名"`
	MemberId  uint64 `json:"memberId" dc:"成员编号"`
	Name      string `json:"name" dc:"成员名称"`
	AvatarUrl string `json:"avatarUrl" dc:"头像地址"`
	Balance   int    `json:"balance" dc:"星星余额"`
}
