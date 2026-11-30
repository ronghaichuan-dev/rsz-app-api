// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CircleMember is the golang structure of table task_circle_member for DAO operations like Where/Data.
type CircleMember struct {
	g.Meta      `orm:"table:task_circle_member, do:true"`
	Id          any         // 成员编号
	CircleId    any         // 圈子编号
	UserId      any         // 账号编号
	Role        any         // 角色：owner所有者/administrator管理员/member成员
	DisplayName any         // 圈内展示名称
	AvatarUrl   any         // 圈内头像地址
	AvatarStyle any         // 虚拟形象样式
	BindStatus  any         // 绑定状态：0未绑定/1已绑定
	Status      any         // 状态：1正常/0移除
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 删除时间
}
