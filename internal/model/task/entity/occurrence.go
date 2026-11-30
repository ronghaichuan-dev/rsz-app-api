// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Occurrence is the golang structure for table occurrence.
type Occurrence struct {
	Id        uint64      `json:"id"        orm:"id"         description:"任务实例编号"`                                  // 任务实例编号
	TaskId    uint64      `json:"taskId"    orm:"task_id"    description:"任务编号"`                                    // 任务编号
	MemberId  uint64      `json:"memberId"  orm:"member_id"  description:"成员编号"`                                    // 成员编号
	DueDate   *gtime.Time `json:"dueDate"   orm:"due_date"   description:"任务所属日期"`                                  // 任务所属日期
	Status    string      `json:"status"    orm:"status"     description:"状态：pending待完成/completed已完成/cancelled已取消"` // 状态：pending待完成/completed已完成/cancelled已取消
	Version   int         `json:"version"   orm:"version"    description:"乐观锁版本号"`                                  // 乐观锁版本号
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                    // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                    // 更新时间
}
