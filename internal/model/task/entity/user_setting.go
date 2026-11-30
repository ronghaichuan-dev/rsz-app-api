// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSetting is the golang structure for table user_setting.
type UserSetting struct {
	Id            uint64      `json:"id"            orm:"id"             description:"设置编号"`                         // 设置编号
	UserId        uint64      `json:"userId"        orm:"user_id"        description:"账号编号"`                         // 账号编号
	Theme         string      `json:"theme"         orm:"theme"          description:"主题：light浅色/dark深色/system跟随系统"` // 主题：light浅色/dark深色/system跟随系统
	Language      string      `json:"language"      orm:"language"       description:"语言标识"`                         // 语言标识
	WeekStart     string      `json:"weekStart"     orm:"week_start"     description:"每周起始日：monday周一/sunday周日"`      // 每周起始日：monday周一/sunday周日
	NotifyEnabled int         `json:"notifyEnabled" orm:"notify_enabled" description:"通知开关：1开启/0关闭"`                 // 通知开关：1开启/0关闭
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`                         // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`                         // 更新时间
}
