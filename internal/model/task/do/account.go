// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Account is the golang structure of table task_account for DAO operations like Where/Data.
type Account struct {
	g.Meta      `orm:"table:task_account, do:true"`
	Id          any         // 账号编号
	AuditId     any         // 对外展示的账号标识
	AccountType any         // 账号类型：guest游客/google谷歌/apple苹果/invite邀请码
	DisplayName any         // 展示昵称
	AvatarUrl   any         // 头像地址
	AvatarStyle any         // 虚拟形象样式
	DeviceId    any         // 登录设备编号，游客按此复用账号
	Email       any         // 授权登录校验后的邮箱
	Status      any         // 状态：1正常/0禁用
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 删除时间
}
