// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Cancellation is the golang structure for table cancellation.
type Cancellation struct {
	Id           uint64 `json:"id"           orm:"id"            description:"取消编号"`                    // 取消编号
	OccurrenceId uint64 `json:"occurrenceId" orm:"occurrence_id" description:"任务实例编号"`                  // 任务实例编号
	MemberId     uint64 `json:"memberId"     orm:"member_id"     description:"成员编号"`                    // 成员编号
	Reason       string `json:"reason"       orm:"reason"        description:"取消原因"`                    // 取消原因
	CancelledAt  int64  `json:"cancelledAt"  orm:"cancelled_at"  description:"cancelled_at unix秒(UTC)"` // cancelled_at unix秒(UTC)
	CreatedAt    int64  `json:"createdAt"    orm:"created_at"    description:"created_at unix秒(UTC)"`   // created_at unix秒(UTC)
}
