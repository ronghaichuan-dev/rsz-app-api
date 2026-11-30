// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StarLedger is the golang structure of table task_star_ledger for DAO operations like Where/Data.
type StarLedger struct {
	g.Meta       `orm:"table:task_star_ledger, do:true"`
	Id           any         // 流水编号
	MemberId     any         // 成员编号
	ChangeType   any         // 变动类型：task_completion/task_cancel/reward_exchange/adjustment
	Amount       any         // 变动数量，增加为正减少为负
	BalanceAfter any         // 变动后余额
	Title        any         // 流水标题
	ReferenceId  any         // 关联业务编号
	CreatedAt    *gtime.Time // 创建时间
}
