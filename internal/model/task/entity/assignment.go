// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Assignment is the golang structure for table assignment.
type Assignment struct {
	Id        uint64      `json:"id"        orm:"id"         description:"分配编号"` // 分配编号
	TaskId    uint64      `json:"taskId"    orm:"task_id"    description:"任务编号"` // 任务编号
	MemberId  uint64      `json:"memberId"  orm:"member_id"  description:"成员编号"` // 成员编号
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"` // 创建时间
}
