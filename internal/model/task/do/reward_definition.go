// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// RewardDefinition is the golang structure of table task_reward_definition for DAO operations like Where/Data.
type RewardDefinition struct {
	g.Meta        `orm:"table:task_reward_definition, do:true"`
	Id            any // 奖励编号
	CircleId      any // 圈子编号
	CreatorUserId any // 创建人账号编号
	Name          any // 奖励名称
	Description   any // 奖励描述
	Icon          any // 奖励图标
	PhotoAssetId  any // 奖励照片资源编号
	CostStars     any // 兑换所需星星数
	RepeatRule    any // 重复兑换规则：none/day/week/month
	CooldownDays  any // 兑换冷却天数
	Status        any // 状态：1正常/0删除
	CreatedAt     any // created_at unix秒(UTC)
	UpdatedAt     any // updated_at unix秒(UTC)
	DeletedAt     any // deleted_at unix秒(UTC)，0未删除
}
