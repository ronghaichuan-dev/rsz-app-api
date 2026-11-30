// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// RewardExchange is the golang structure for table reward_exchange.
type RewardExchange struct {
	Id          uint64      `json:"id"          orm:"id"           description:"兑换编号"`                                   // 兑换编号
	RewardId    uint64      `json:"rewardId"    orm:"reward_id"    description:"奖励编号"`                                   // 奖励编号
	MemberId    uint64      `json:"memberId"    orm:"member_id"    description:"成员编号"`                                   // 成员编号
	CostStars   int         `json:"costStars"   orm:"cost_stars"   description:"兑换耗费星星数"`                                // 兑换耗费星星数
	Status      string      `json:"status"      orm:"status"       description:"状态：pending待兑现/redeemed已兑现/cancelled已撤销"` // 状态：pending待兑现/redeemed已兑现/cancelled已撤销
	Note        string      `json:"note"        orm:"note"         description:"兑换备注"`                                   // 兑换备注
	ExchangedAt *gtime.Time `json:"exchangedAt" orm:"exchanged_at" description:"兑换时间"`                                   // 兑换时间
	HandledAt   *gtime.Time `json:"handledAt"   orm:"handled_at"   description:"兑现处理时间"`                                 // 兑现处理时间
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                                   // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                                   // 更新时间
}
