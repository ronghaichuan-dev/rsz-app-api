// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// RewardExchange is the golang structure of table task_reward_exchange for DAO operations like Where/Data.
type RewardExchange struct {
	g.Meta      `orm:"table:task_reward_exchange, do:true"`
	Id          any         // 兑换编号
	RewardId    any         // 奖励编号
	MemberId    any         // 成员编号
	CostStars   any         // 兑换耗费星星数
	Status      any         // 状态：pending待兑现/redeemed已兑现/cancelled已撤销
	Note        any         // 兑换备注
	ExchangedAt *gtime.Time // 兑换时间
	HandledAt   *gtime.Time // 兑现处理时间
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
}
