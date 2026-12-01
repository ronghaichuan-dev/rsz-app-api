// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// StarBalance is the golang structure of table task_star_balance for DAO operations like Where/Data.
type StarBalance struct {
	g.Meta    `orm:"table:task_star_balance, do:true"`
	Id        any // 余额编号
	MemberId  any // 成员编号
	Balance   any // 当前星星余额
	Version   any // 乐观锁版本号
	CreatedAt any // created_at unix秒(UTC)
	UpdatedAt any // updated_at unix秒(UTC)
}
