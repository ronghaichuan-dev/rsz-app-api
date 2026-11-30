// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// IdentitySession is the golang structure for table identity_session.
type IdentitySession struct {
	Id        uint64      `json:"id"        orm:"id"         description:"会话编号"`   // 会话编号
	UserId    uint64      `json:"userId"    orm:"user_id"    description:"账号编号"`   // 账号编号
	TokenHash string      `json:"tokenHash" orm:"token_hash" description:"访问令牌哈希"` // 访问令牌哈希
	DeviceId  string      `json:"deviceId"  orm:"device_id"  description:"设备编号"`   // 设备编号
	IssuedAt  *gtime.Time `json:"issuedAt"  orm:"issued_at"  description:"签发时间"`   // 签发时间
	ExpiresAt *gtime.Time `json:"expiresAt" orm:"expires_at" description:"过期时间"`   // 过期时间
	RevokedAt *gtime.Time `json:"revokedAt" orm:"revoked_at" description:"撤销时间"`   // 撤销时间
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`   // 创建时间
}
