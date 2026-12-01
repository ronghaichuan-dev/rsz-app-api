// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// RewardExchange is the golang structure of table task_reward_exchange for DAO operations like Where/Data.
type RewardExchange struct {
	g.Meta      `orm:"table:task_reward_exchange, do:true"`
	Id          any // 兑换编号
	RewardId    any // 奖励编号
	MemberId    any // 成员编号
	CostStars   any // 兑换耗费星星数
	Status      any // 状态：pending待兑现/redeemed已兑现/cancelled已撤销
	Note        any // 兑换备注
	ExchangedAt any // exchanged_at unix秒(UTC)
	HandledAt   any // handled_at unix秒(UTC)
	CreatedAt   any // created_at unix秒(UTC)
	UpdatedAt   any // updated_at unix秒(UTC)
}
