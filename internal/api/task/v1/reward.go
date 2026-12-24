package v1

import "github.com/gogf/gf/v2/frame/g"

// RewardCreateReq 是创建奖励请求。
type RewardCreateReq struct {
	g.Meta       `path:"/rewards" method:"post" tags:"任务积分奖励" summary:"创建奖励"`
	CircleId     uint64   `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Name         string   `json:"name" v:"required|length:1,128" dc:"奖励名称"`
	Description  string   `json:"description" v:"length:0,256" dc:"奖励描述"`
	Icon         string   `json:"icon" dc:"奖励图标"`
	PhotoAssetId string   `json:"photoAssetId" dc:"奖励照片资源编号，字符串类型；值可能是纯数字字符串，前端勿转成number"`
	CostStars    int      `json:"costStars" v:"required|min:1" dc:"兑换所需星星数"`
	RepeatRule   string   `json:"repeatRule" v:"in:none,day,week,month" dc:"重复兑换规则：none=不重复、day=每天、week=每周、month=每月"`
	CooldownDays int      `json:"cooldownDays" v:"min:0" dc:"兑换冷却天数"`
	MemberIds    []uint64 `json:"memberIds" dc:"可兑换成员编号列表"`
}

// RewardCreateOutput 是创建奖励业务输出。
type RewardCreateOutput struct {
	RewardId uint64 `json:"rewardId" dc:"奖励编号"`
}

// RewardUpdateReq 是编辑奖励请求。
type RewardUpdateReq struct {
	g.Meta       `path:"/rewards/{rewardId}" method:"put" tags:"任务积分奖励" summary:"编辑奖励"`
	RewardId     uint64   `json:"rewardId" v:"required|min:1" dc:"奖励编号"`
	Name         string   `json:"name" v:"required|length:1,128" dc:"奖励名称"`
	Description  string   `json:"description" v:"length:0,256" dc:"奖励描述"`
	Icon         string   `json:"icon" dc:"奖励图标"`
	PhotoAssetId string   `json:"photoAssetId" dc:"奖励照片资源编号，字符串类型；值可能是纯数字字符串，前端勿转成number"`
	CostStars    int      `json:"costStars" v:"required|min:1" dc:"兑换所需星星数"`
	RepeatRule   string   `json:"repeatRule" v:"in:none,day,week,month" dc:"重复兑换规则：none=不重复、day=每天、week=每周、month=每月"`
	CooldownDays int      `json:"cooldownDays" v:"min:0" dc:"兑换冷却天数"`
	MemberIds    []uint64 `json:"memberIds" dc:"奖励所属圈子内有效的可兑换成员编号列表"`
}

// RewardUpdateOutput 是编辑奖励业务输出。
type RewardUpdateOutput struct {
	RewardId uint64 `json:"rewardId" dc:"奖励编号"`
}

// RewardDeleteReq 是删除奖励请求。
type RewardDeleteReq struct {
	g.Meta   `path:"/rewards/{rewardId}" method:"delete" tags:"任务积分奖励" summary:"删除奖励"`
	RewardId uint64 `json:"rewardId" v:"required|min:1" dc:"奖励编号"`
}

// RewardDeleteOutput 是删除奖励业务输出。
type RewardDeleteOutput struct {
	RewardId uint64 `json:"rewardId" dc:"奖励编号"`
}

// RewardListReq 是奖励列表请求。
type RewardListReq struct {
	g.Meta   `path:"/rewards" method:"get" tags:"任务积分奖励" summary:"查询奖励列表"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId uint64 `json:"memberId" dc:"按圈子内有效成员编号筛选；传入时同时回传该成员的兑换状态和下次可兑换时间"`
	Limit    int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
	Offset   int    `json:"offset" v:"min:0" dc:"分页偏移量，默认0；翻页时传上一页响应的nextOffset"`
}

// RewardListOutput 是奖励列表业务输出。
type RewardListOutput struct {
	List       []RewardListItem `json:"list" dc:"当前页奖励列表"`
	HasMore    bool             `json:"hasMore" dc:"是否还有下一页"`
	NextOffset int              `json:"nextOffset" dc:"下一页偏移量；hasMore=false时为0"`
}

// RewardListItem 是奖励列表项。
//
// 冷却口径：nextAvailableAt 是 UTC Unix 秒（10 位）；0 表示当前无需等待，
// 既可能是没有冷却，也可能是上次冷却已结束。永久不可再兑换（repeatRule=none
// 且已兑现过）时 redeemStatus=exchanged_out、nextAvailableAt=0。
// 未传 memberId 时 redeemStatus 为空串、redeemable=false、nextAvailableAt=0，
// 前端应忽略这三个字段。
type RewardListItem struct {
	RewardId        uint64   `json:"rewardId" dc:"奖励编号"`
	Name            string   `json:"name" dc:"奖励名称"`
	Description     string   `json:"description" dc:"奖励描述"`
	Icon            string   `json:"icon" dc:"奖励图标"`
	PhotoAssetId    string   `json:"photoAssetId" dc:"奖励照片资源编号，字符串类型；值可能是纯数字字符串，前端勿转成number"`
	PhotoUrl        string   `json:"photoUrl" dc:"奖励照片可访问地址"`
	CostStars       int      `json:"costStars" dc:"兑换所需星星数"`
	RepeatRule      string   `json:"repeatRule" dc:"重复兑换规则：none=不重复、day=每天、week=每周、month=每月"`
	CooldownDays    int      `json:"cooldownDays" dc:"兑换冷却天数；0表示使用 repeatRule 默认间隔"`
	MemberIds       []uint64 `json:"memberIds" dc:"奖励所属圈子内有效的可兑换成员编号列表"`
	Redeemable      bool     `json:"redeemable" dc:"传入memberId时：当前成员是否可以立即兑换；未传时为false"`
	RedeemStatus    string   `json:"redeemStatus" dc:"传入memberId时的兑换状态：available可兑换/cooldown冷却中/exchanged_out已兑换且不可重复/not_assigned未分配给该成员/insufficient_stars星星不足；未传时为空串"`
	NextAvailableAt int64    `json:"nextAvailableAt" dc:"传入memberId时：下次可兑换的UTC Unix秒；0表示无需等待或永久不可兑换，需结合redeemStatus判断"`
}

// RewardRedeemReq 是直接兑换奖励请求。
type RewardRedeemReq struct {
	g.Meta         `path:"/rewards/{rewardId}/redeem" method:"post" tags:"任务积分奖励" summary:"直接兑换奖励"`
	RewardId       uint64 `json:"rewardId" v:"required|min:1" dc:"奖励编号"`
	MemberId       uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	IdempotencyKey string `json:"Idempotency-Key,omitempty" p:"Idempotency-Key" in:"header" v:"required#idempotency key is required" dc:"幂等 UUID；相同操作重试时复用，变更参数返回 409"`
}

// RewardRedeemOutput 是兑换奖励业务输出。
type RewardRedeemOutput struct {
	ExchangeId  uint64 `json:"exchangeId" dc:"兑换编号"`
	StarBalance int    `json:"starBalance" dc:"兑换后星星余额"`
}

// ExchangeListReq 是兑换历史请求。
type ExchangeListReq struct {
	g.Meta    `path:"/rewards/exchanges" method:"get" tags:"任务积分奖励" summary:"查询兑换历史"`
	MemberId  uint64 `json:"memberId" dc:"成员编号筛选"`
	CircleId  uint64 `json:"circleId" dc:"圈子编号筛选"`
	Status    string `json:"status" v:"in:,pending,redeemed,cancelled" dc:"状态筛选，不传返回全部：pending=待兑现、redeemed=已兑现、cancelled=已撤销"`
	StartDate string `json:"startDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"起始日期"`
	EndDate   string `json:"endDate" v:"date-ymd#date must be yyyy-MM-dd" dc:"结束日期"`
	Limit     int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
	Offset    int    `json:"offset" v:"min:0" dc:"分页偏移量，默认0；翻页时传上一页响应的nextOffset"`
}

// ExchangeListOutput 是兑换历史业务输出。
type ExchangeListOutput struct {
	List       []ExchangeListItem `json:"list" dc:"当前页兑换历史列表"`
	HasMore    bool               `json:"hasMore" dc:"是否还有下一页"`
	NextOffset int                `json:"nextOffset" dc:"下一页偏移量；hasMore=false时为0"`
}

// ExchangeListItem 是兑换历史项。
type ExchangeListItem struct {
	ExchangeId  uint64 `json:"exchangeId" dc:"兑换编号"`
	RewardId    uint64 `json:"rewardId" dc:"奖励编号"`
	RewardName  string `json:"rewardName" dc:"奖励名称"`
	MemberId    uint64 `json:"memberId" dc:"成员编号"`
	CostStars   int    `json:"costStars" dc:"耗费星星数"`
	Status      string `json:"status" dc:"状态：pending=待兑现、redeemed=已兑现、cancelled=已撤销"`
	ExchangedAt int64  `json:"exchangedAt" dc:"兑换时间Unix秒时间戳"`
}

// ExchangeHandleReq 是处理历史待兑现记录的请求。
type ExchangeHandleReq struct {
	g.Meta     `path:"/rewards/exchanges/{exchangeId}/status" method:"put" tags:"任务积分奖励" summary:"处理历史待兑现记录"`
	ExchangeId uint64 `json:"exchangeId" v:"required|min:1" dc:"兑换编号"`
	Status     string `json:"status" v:"required|in:redeemed,cancelled" dc:"目标状态：redeemed=已兑现、cancelled=已撤销"`
}

// ExchangeHandleOutput 是处理兑换状态业务输出。
type ExchangeHandleOutput struct {
	ExchangeId uint64 `json:"exchangeId" dc:"兑换编号"`
	Status     string `json:"status" dc:"当前状态：pending=待兑现、redeemed=已兑现、cancelled=已撤销"`
}
