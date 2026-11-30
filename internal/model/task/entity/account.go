// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Account is the golang structure for table account.
type Account struct {
	Id          uint64      `json:"id"          orm:"id"           description:"账号编号"`                                    // 账号编号
	AuditId     string      `json:"auditId"     orm:"audit_id"     description:"对外展示的账号标识"`                               // 对外展示的账号标识
	AccountType string      `json:"accountType" orm:"account_type" description:"账号类型：guest游客/google谷歌/apple苹果/invite邀请码"` // 账号类型：guest游客/google谷歌/apple苹果/invite邀请码
	DisplayName string      `json:"displayName" orm:"display_name" description:"展示昵称"`                                    // 展示昵称
	AvatarUrl   string      `json:"avatarUrl"   orm:"avatar_url"   description:"头像地址"`                                    // 头像地址
	AvatarStyle string      `json:"avatarStyle" orm:"avatar_style" description:"虚拟形象样式"`                                  // 虚拟形象样式
	DeviceId    string      `json:"deviceId"    orm:"device_id"    description:"登录设备编号，游客按此复用账号"`                         // 登录设备编号，游客按此复用账号
	Email       string      `json:"email"       orm:"email"        description:"授权登录校验后的邮箱"`                              // 授权登录校验后的邮箱
	Status      int         `json:"status"      orm:"status"       description:"状态：1正常/0禁用"`                              // 状态：1正常/0禁用
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                                    // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                                    // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:"删除时间"`                                    // 删除时间
}
