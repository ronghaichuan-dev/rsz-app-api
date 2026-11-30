// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AccountBinding is the golang structure of table task_account_binding for DAO operations like Where/Data.
type AccountBinding struct {
	g.Meta      `orm:"table:task_account_binding, do:true"`
	Id          any         // 绑定编号
	UserId      any         // 账号编号
	Provider    any         // 授权提供方：google/apple
	ProviderSub any         // 授权方唯一用户标识
	DeviceId    any         // 绑定设备编号
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
}
