// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// IdentitySession is the golang structure of table task_identity_session for DAO operations like Where/Data.
type IdentitySession struct {
	g.Meta    `orm:"table:task_identity_session, do:true"`
	Id        any // 会话编号
	UserId    any // 账号编号
	TokenHash any // 访问令牌哈希
	DeviceId  any // 设备编号
	IssuedAt  any // issued_at unix秒(UTC)
	ExpiresAt any // expires_at unix秒(UTC)
	RevokedAt any // revoked_at unix秒(UTC)
	CreatedAt any // created_at unix秒(UTC)
}
