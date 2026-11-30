// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// RewardAssignment is the golang structure for table reward_assignment.
type RewardAssignment struct {
	Id        uint64      `json:"id"        orm:"id"         description:"分配编号"` // 分配编号
	RewardId  uint64      `json:"rewardId"  orm:"reward_id"  description:"奖励编号"` // 奖励编号
	MemberId  uint64      `json:"memberId"  orm:"member_id"  description:"成员编号"` // 成员编号
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"` // 创建时间
}
