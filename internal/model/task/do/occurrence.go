// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Occurrence is the golang structure of table task_occurrence for DAO operations like Where/Data.
type Occurrence struct {
	g.Meta           `orm:"table:task_occurrence, do:true"`
	Id               any         // 任务实例编号
	TaskId           any         // 任务编号
	MemberId         any         // 成员编号
	DueDate          *gtime.Time // 任务所属日期
	Status           any         // 状态：pending待完成/completed已完成/cancelled已取消
	PenaltyApplied   any         // 惩罚是否已扣：0未扣/1已扣
	PenaltyAppliedAt any         // penalty_applied_at unix秒(UTC)
	Version          any         // 乐观锁版本号
	CreatedAt        any         // created_at unix秒(UTC)
	UpdatedAt        any         // updated_at unix秒(UTC)
}
