// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Circle is the golang structure of table task_circle for DAO operations like Where/Data.
type Circle struct {
	g.Meta      `orm:"table:task_circle, do:true"`
	Id          any         // 圈子编号
	OwnerUserId any         // 创建者账号编号
	Name        any         // 圈子名称
	AvatarUrl   any         // 圈子头像地址
	Description any         // 圈子描述
	Status      any         // 状态：1正常/0解散
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 删除时间
}
