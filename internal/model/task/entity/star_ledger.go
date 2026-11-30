// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StarLedger is the golang structure for table star_ledger.
type StarLedger struct {
	Id           uint64      `json:"id"           orm:"id"            description:"流水编号"`                                                        // 流水编号
	MemberId     uint64      `json:"memberId"     orm:"member_id"     description:"成员编号"`                                                        // 成员编号
	ChangeType   string      `json:"changeType"   orm:"change_type"   description:"变动类型：task_completion/task_cancel/reward_exchange/adjustment"` // 变动类型：task_completion/task_cancel/reward_exchange/adjustment
	Amount       int         `json:"amount"       orm:"amount"        description:"变动数量，增加为正减少为负"`                                               // 变动数量，增加为正减少为负
	BalanceAfter int         `json:"balanceAfter" orm:"balance_after" description:"变动后余额"`                                                       // 变动后余额
	Title        string      `json:"title"        orm:"title"         description:"流水标题"`                                                        // 流水标题
	ReferenceId  string      `json:"referenceId"  orm:"reference_id"  description:"关联业务编号"`                                                      // 关联业务编号
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`                                                        // 创建时间
}
