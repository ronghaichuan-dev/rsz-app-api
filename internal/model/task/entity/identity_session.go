// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// IdentitySession is the golang structure for table identity_session.
type IdentitySession struct {
	Id        uint64 `json:"id"        orm:"id"         description:"会话编号"`                  // 会话编号
	UserId    uint64 `json:"userId"    orm:"user_id"    description:"账号编号"`                  // 账号编号
	TokenHash string `json:"tokenHash" orm:"token_hash" description:"访问令牌哈希"`                // 访问令牌哈希
	DeviceId  string `json:"deviceId"  orm:"device_id"  description:"设备编号"`                  // 设备编号
	IssuedAt  int64  `json:"issuedAt"  orm:"issued_at"  description:"issued_at unix秒(UTC)"`  // issued_at unix秒(UTC)
	ExpiresAt int64  `json:"expiresAt" orm:"expires_at" description:"expires_at unix秒(UTC)"` // expires_at unix秒(UTC)
	RevokedAt int64  `json:"revokedAt" orm:"revoked_at" description:"revoked_at unix秒(UTC)"` // revoked_at unix秒(UTC)
	CreatedAt int64  `json:"createdAt" orm:"created_at" description:"created_at unix秒(UTC)"` // created_at unix秒(UTC)
}
