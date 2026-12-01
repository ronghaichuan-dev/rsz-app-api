// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Circle is the golang structure of table task_circle for DAO operations like Where/Data.
type Circle struct {
	g.Meta      `orm:"table:task_circle, do:true"`
	Id          any // 圈子编号
	OwnerUserId any // 创建者账号编号
	Name        any // 圈子名称
	Timezone    any // 圈子时区IANA标识，如Asia/Shanghai
	AvatarUrl   any // 圈子头像地址
	Description any // 圈子描述
	Status      any // 状态：1正常/0解散
	CreatedAt   any // created_at unix秒(UTC)
	UpdatedAt   any // updated_at unix秒(UTC)
	DeletedAt   any // deleted_at unix秒(UTC)，0未删除
}
