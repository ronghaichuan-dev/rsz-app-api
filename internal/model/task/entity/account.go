// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Account is the golang structure for table account.
type Account struct {
	Id          uint64 `json:"id"          orm:"id"           description:"账号编号"`                                    // 账号编号
	AuditId     string `json:"auditId"     orm:"audit_id"     description:"对外展示的账号标识"`                               // 对外展示的账号标识
	AccountType string `json:"accountType" orm:"account_type" description:"账号类型：guest游客/google谷歌/apple苹果/invite邀请码"` // 账号类型：guest游客/google谷歌/apple苹果/invite邀请码
	DisplayName string `json:"displayName" orm:"display_name" description:"展示昵称"`                                    // 展示昵称
	AvatarUrl   string `json:"avatarUrl"   orm:"avatar_url"   description:"头像地址"`                                    // 头像地址
	AvatarStyle string `json:"avatarStyle" orm:"avatar_style" description:"虚拟形象样式"`                                  // 虚拟形象样式
	DeviceId    string `json:"deviceId"    orm:"device_id"    description:"登录设备编号，游客按此复用账号"`                         // 登录设备编号，游客按此复用账号
	Email       string `json:"email"       orm:"email"        description:"授权登录校验后的邮箱"`                              // 授权登录校验后的邮箱
	Status      int    `json:"status"      orm:"status"       description:"状态：1正常/0禁用"`                              // 状态：1正常/0禁用
	CreatedAt   int64  `json:"createdAt"   orm:"created_at"   description:"created_at unix秒(UTC)"`                   // created_at unix秒(UTC)
	UpdatedAt   int64  `json:"updatedAt"   orm:"updated_at"   description:"updated_at unix秒(UTC)"`                   // updated_at unix秒(UTC)
	DeletedAt   int64  `json:"deletedAt"   orm:"deleted_at"   description:"deleted_at unix秒(UTC)，0未删除"`              // deleted_at unix秒(UTC)，0未删除
}
