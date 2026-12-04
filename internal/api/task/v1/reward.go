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
	MemberIds    []uint64 `json:"memberIds" dc:"可兑换成员编号列表"`
}

// RewardUpdateOutput 是编辑奖励业务输出。
type RewardUpdateOutput struct {
	RewardId uint64 `json:"rewardId" dc:"奖励编号"`
}

// RewardListReq 是奖励列表请求。
type RewardListReq struct {
	g.Meta   `path:"/rewards" method:"get" tags:"任务积分奖励" summary:"查询奖励列表"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId uint64 `json:"memberId" dc:"成员编号筛选"`
	Limit    int    `json:"limit" v:"min:0|max:200" dc:"每页条数"`
}

// RewardListOutput 是奖励列表业务输出。
type RewardListOutput struct {
	List []RewardListItem `json:"list" dc:"奖励列表"`
}

// RewardListItem 是奖励列表项。
type RewardListItem struct {
	RewardId     uint64 `json:"rewardId" dc:"奖励编号"`
	Name         string `json:"name" dc:"奖励名称"`
	Description  string `json:"description" dc:"奖励描述"`
	Icon         string `json:"icon" dc:"奖励图标"`
	PhotoAssetId string `json:"photoAssetId" dc:"奖励照片资源编号，字符串类型；值可能是纯数字字符串，前端勿转成number"`
	PhotoUrl     string `json:"photoUrl" dc:"奖励照片可访问地址"`
	CostStars    int    `json:"costStars" dc:"兑换所需星星数"`
	RepeatRule   string `json:"repeatRule" dc:"重复兑换规则：none=不重复、day=每天、week=每周、month=每月"`
}

// RewardRedeemReq 是兑换奖励请求。
type RewardRedeemReq struct {
	g.Meta   `path:"/rewards/{rewardId}/redeem" method:"post" tags:"任务积分奖励" summary:"兑换奖励"`
	RewardId uint64 `json:"rewardId" v:"required|min:1" dc:"奖励编号"`
	MemberId uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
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
	Limit     int    `json:"limit" v:"min:0|max:200" dc:"每页条数"`
}

// ExchangeListOutput 是兑换历史业务输出。
type ExchangeListOutput struct {
	List []ExchangeListItem `json:"list" dc:"兑换历史列表"`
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

// ExchangeHandleReq 是处理兑换状态请求。
type ExchangeHandleReq struct {
	g.Meta     `path:"/rewards/exchanges/{exchangeId}/status" method:"put" tags:"任务积分奖励" summary:"处理兑换状态"`
	ExchangeId uint64 `json:"exchangeId" v:"required|min:1" dc:"兑换编号"`
	Status     string `json:"status" v:"required|in:redeemed,cancelled" dc:"目标状态：redeemed=已兑现、cancelled=已撤销"`
}

// ExchangeHandleOutput 是处理兑换状态业务输出。
type ExchangeHandleOutput struct {
	ExchangeId uint64 `json:"exchangeId" dc:"兑换编号"`
	Status     string `json:"status" dc:"当前状态：pending=待兑现、redeemed=已兑现、cancelled=已撤销"`
}
