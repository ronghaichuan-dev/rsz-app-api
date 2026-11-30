// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CircleSelection is the golang structure for table circle_selection.
type CircleSelection struct {
	Id        uint64      `json:"id"        orm:"id"         description:"选择编号"` // 选择编号
	UserId    uint64      `json:"userId"    orm:"user_id"    description:"账号编号"` // 账号编号
	CircleId  uint64      `json:"circleId"  orm:"circle_id"  description:"圈子编号"` // 圈子编号
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"` // 更新时间
}
