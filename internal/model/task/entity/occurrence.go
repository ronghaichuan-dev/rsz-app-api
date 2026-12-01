// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Occurrence is the golang structure for table occurrence.
type Occurrence struct {
	Id               uint64      `json:"id"               orm:"id"                 description:"任务实例编号"`                                  // 任务实例编号
	TaskId           uint64      `json:"taskId"           orm:"task_id"            description:"任务编号"`                                    // 任务编号
	MemberId         uint64      `json:"memberId"         orm:"member_id"          description:"成员编号"`                                    // 成员编号
	DueDate          *gtime.Time `json:"dueDate"          orm:"due_date"           description:"任务所属日期"`                                  // 任务所属日期
	Status           string      `json:"status"           orm:"status"             description:"状态：pending待完成/completed已完成/cancelled已取消"` // 状态：pending待完成/completed已完成/cancelled已取消
	PenaltyApplied   int         `json:"penaltyApplied"   orm:"penalty_applied"    description:"惩罚是否已扣：0未扣/1已扣"`                          // 惩罚是否已扣：0未扣/1已扣
	PenaltyAppliedAt int64       `json:"penaltyAppliedAt" orm:"penalty_applied_at" description:"penalty_applied_at unix秒(UTC)"`           // penalty_applied_at unix秒(UTC)
	Version          int         `json:"version"          orm:"version"            description:"乐观锁版本号"`                                  // 乐观锁版本号
	CreatedAt        int64       `json:"createdAt"        orm:"created_at"         description:"created_at unix秒(UTC)"`                   // created_at unix秒(UTC)
	UpdatedAt        int64       `json:"updatedAt"        orm:"updated_at"         description:"updated_at unix秒(UTC)"`                   // updated_at unix秒(UTC)
}
