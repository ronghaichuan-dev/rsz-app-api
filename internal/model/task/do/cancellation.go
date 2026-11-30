// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Cancellation is the golang structure of table task_cancellation for DAO operations like Where/Data.
type Cancellation struct {
	g.Meta       `orm:"table:task_cancellation, do:true"`
	Id           any         // 取消编号
	OccurrenceId any         // 任务实例编号
	MemberId     any         // 成员编号
	Reason       any         // 取消原因
	CancelledAt  *gtime.Time // 取消时间
	CreatedAt    *gtime.Time // 创建时间
}
