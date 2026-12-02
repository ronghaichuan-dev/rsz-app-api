// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// CircleMember is the golang structure of table task_circle_member for DAO operations like Where/Data.
type CircleMember struct {
	g.Meta      `orm:"table:task_circle_member, do:true"`
	Id          any // 成员编号
	CircleId    any // 圈子编号
	UserId      any // 账号编号
	Role        any // 角色：owner所有者/administrator管理员/member成员
	DisplayName any // 圈内展示名称
	Gender      any // 性别：male男/female女/空未设置
	AvatarUrl   any // 圈内头像地址
	AvatarStyle any // 虚拟形象样式
	BindStatus  any // 绑定状态：1已绑定/2未绑定
	Status      any // 状态：1正常/0移除
	CreatedAt   any // created_at unix秒(UTC)
	UpdatedAt   any // updated_at unix秒(UTC)
	DeletedAt   any // deleted_at unix秒(UTC)，0未删除
}
