// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StarBalance is the golang structure of table task_star_balance for DAO operations like Where/Data.
type StarBalance struct {
	g.Meta    `orm:"table:task_star_balance, do:true"`
	Id        any         // 余额编号
	MemberId  any         // 成员编号
	Balance   any         // 当前星星余额
	Version   any         // 乐观锁版本号
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
