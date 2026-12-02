package v1

import "github.com/gogf/gf/v2/frame/g"

// StarBalanceOutput 是星星余额业务输出。
type StarBalanceOutput struct {
	MemberId uint64 `json:"memberId" dc:"成员编号"`
	Balance  int    `json:"balance" dc:"星星余额"`
}

// StarLedgerListReq 是星星流水列表请求。
type StarLedgerListReq struct {
	g.Meta     `path:"/stars/ledger" method:"get" tags:"任务积分星星" summary:"查询星星流水"`
	MemberId   uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	ChangeType string `json:"changeType" v:"in:,task_completion,task_cancel,reward_exchange,adjustment,task_penalty,task_reset" dc:"流水类型筛选，不传返回全部：task_completion=任务完成、task_cancel=任务取消、task_reset=任务重置、reward_exchange=奖励兑换、adjustment=手工调整、task_penalty=超时惩罚"`
	Limit      int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50"`
}

// StarLedgerListOutput 是星星流水列表业务输出。
type StarLedgerListOutput struct {
	List []StarLedgerItem `json:"list" dc:"流水列表"`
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
	g.Meta    `path:"/stars/adjust" method:"post" tags:"任务积分星星" summary:"手工调整星星"`
	MemberId  uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	Direction string `json:"direction" v:"required|in:plus,minus" dc:"调整方向：plus=增加、minus=扣减；amount只传正数"`
	Amount    int    `json:"amount" v:"required|min:1|max:10000" dc:"调整数量，只传正数，增减由direction决定"`
	Reason    string `json:"reason" v:"required|length:1,128" dc:"调整原因"`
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
