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
	g.Meta    `orm:"table:task_occurrence, do:true"`
	Id        any         // 任务实例编号
	TaskId    any         // 任务编号
	MemberId  any         // 成员编号
	DueDate   *gtime.Time // 任务所属日期
	Status    any         // 状态：pending待完成/completed已完成/cancelled已取消
	Version   any         // 乐观锁版本号
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
