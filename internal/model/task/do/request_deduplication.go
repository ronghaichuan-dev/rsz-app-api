// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// RequestDeduplication is the golang structure of table task_request_deduplication for DAO operations like Where/Data.
type RequestDeduplication struct {
	g.Meta           `orm:"table:task_request_deduplication, do:true"`
	Id               any         // 去重编号
	IdempotencyKey   any         // 幂等键
	UserId           any         // 账号编号
	Operation        any         // 操作标识
	ResponseSnapshot any         // 响应快照，JSON格式
	CreatedAt        *gtime.Time // 创建时间
}
