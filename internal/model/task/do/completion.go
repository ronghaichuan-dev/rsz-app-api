// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Completion is the golang structure of table task_completion for DAO operations like Where/Data.
type Completion struct {
	g.Meta       `orm:"table:task_completion, do:true"`
	Id           any         // 完成编号
	OccurrenceId any         // 任务实例编号
	MemberId     any         // 成员编号
	PhotoAssetId any         // 照片凭证资源编号
	Note         any         // 完成说明
	CompletedAt  *gtime.Time // 完成时间
	CreatedAt    *gtime.Time // 创建时间
}
