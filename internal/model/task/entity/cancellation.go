// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Cancellation is the golang structure for table cancellation.
type Cancellation struct {
	Id           uint64      `json:"id"           orm:"id"            description:"取消编号"`   // 取消编号
	OccurrenceId uint64      `json:"occurrenceId" orm:"occurrence_id" description:"任务实例编号"` // 任务实例编号
	MemberId     uint64      `json:"memberId"     orm:"member_id"     description:"成员编号"`   // 成员编号
	Reason       string      `json:"reason"       orm:"reason"        description:"取消原因"`   // 取消原因
	CancelledAt  *gtime.Time `json:"cancelledAt"  orm:"cancelled_at"  description:"取消时间"`   // 取消时间
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`   // 创建时间
}
