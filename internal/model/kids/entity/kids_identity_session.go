// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// KidsIdentitySession is the golang structure for table kids_identity_session.
type KidsIdentitySession struct {
	Id                    uint64 `json:"id"                    orm:"id"                       description:"主键"`          // 主键
	SessionId             string `json:"sessionId"             orm:"session_id"               description:"接口会话标识"`      // 接口会话标识
	AccountId             string `json:"accountId"             orm:"account_id"               description:"接口账号标识"`      // 接口账号标识
	PrincipalKind         string `json:"principalKind"         orm:"principal_kind"           description:"主体类型"`        // 主体类型
	Status                string `json:"status"                orm:"status"                   description:"会话状态"`        // 会话状态
	AccessTokenHash       string `json:"accessTokenHash"       orm:"access_token_hash"        description:"访问令牌摘要"`      // 访问令牌摘要
	RefreshTokenHash      string `json:"refreshTokenHash"      orm:"refresh_token_hash"       description:"刷新令牌摘要"`      // 刷新令牌摘要
	GuestUpgradeGrantHash string `json:"guestUpgradeGrantHash" orm:"guest_upgrade_grant_hash" description:"游客升级凭据摘要"`    // 游客升级凭据摘要
	IssuedAtMs            uint64 `json:"issuedAtMs"            orm:"issued_at_ms"             description:"会话签发毫秒时间戳"`   // 会话签发毫秒时间戳
	AccessExpiresAtMs     uint64 `json:"accessExpiresAtMs"     orm:"access_expires_at_ms"     description:"访问令牌到期毫秒时间戳"` // 访问令牌到期毫秒时间戳
	RefreshExpiresAtMs    uint64 `json:"refreshExpiresAtMs"    orm:"refresh_expires_at_ms"    description:"刷新令牌到期毫秒时间戳"` // 刷新令牌到期毫秒时间戳
	RevokedAtMs           uint64 `json:"revokedAtMs"           orm:"revoked_at_ms"            description:"撤销毫秒时间戳"`     // 撤销毫秒时间戳
}
