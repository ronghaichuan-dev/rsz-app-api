// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// RewardAssignment is the golang structure of table task_reward_assignment for DAO operations like Where/Data.
type RewardAssignment struct {
	g.Meta    `orm:"table:task_reward_assignment, do:true"`
	Id        any         // 分配编号
	RewardId  any         // 奖励编号
	MemberId  any         // 成员编号
	CreatedAt *gtime.Time // 创建时间
}
