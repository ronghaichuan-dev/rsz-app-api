// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserSetting is the golang structure of table task_user_setting for DAO operations like Where/Data.
type UserSetting struct {
	g.Meta        `orm:"table:task_user_setting, do:true"`
	Id            any         // 设置编号
	UserId        any         // 账号编号
	Theme         any         // 主题：light浅色/dark深色/system跟随系统
	Language      any         // 语言标识
	WeekStart     any         // 每周起始日：monday周一/sunday周日
	NotifyEnabled any         // 通知开关：1开启/0关闭
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
}
