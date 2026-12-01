// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// RewardAssignment is the golang structure for table reward_assignment.
type RewardAssignment struct {
	Id        uint64 `json:"id"        orm:"id"         description:"分配编号"`                  // 分配编号
	RewardId  uint64 `json:"rewardId"  orm:"reward_id"  description:"奖励编号"`                  // 奖励编号
	MemberId  uint64 `json:"memberId"  orm:"member_id"  description:"成员编号"`                  // 成员编号
	CreatedAt int64  `json:"createdAt" orm:"created_at" description:"created_at unix秒(UTC)"` // created_at unix秒(UTC)
}
