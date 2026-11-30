// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// IdentitySession is the golang structure of table task_identity_session for DAO operations like Where/Data.
type IdentitySession struct {
	g.Meta    `orm:"table:task_identity_session, do:true"`
	Id        any         // 会话编号
	UserId    any         // 账号编号
	TokenHash any         // 访问令牌哈希
	DeviceId  any         // 设备编号
	IssuedAt  *gtime.Time // 签发时间
	ExpiresAt *gtime.Time // 过期时间
	RevokedAt *gtime.Time // 撤销时间
	CreatedAt *gtime.Time // 创建时间
}
