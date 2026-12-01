// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Cancellation is the golang structure of table task_cancellation for DAO operations like Where/Data.
type Cancellation struct {
	g.Meta       `orm:"table:task_cancellation, do:true"`
	Id           any // 取消编号
	OccurrenceId any // 任务实例编号
	MemberId     any // 成员编号
	Reason       any // 取消原因
	CancelledAt  any // cancelled_at unix秒(UTC)
	CreatedAt    any // created_at unix秒(UTC)
}
