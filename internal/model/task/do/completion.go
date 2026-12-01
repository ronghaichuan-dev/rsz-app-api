// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Completion is the golang structure of table task_completion for DAO operations like Where/Data.
type Completion struct {
	g.Meta       `orm:"table:task_completion, do:true"`
	Id           any // 完成编号
	OccurrenceId any // 任务实例编号
	MemberId     any // 成员编号
	PhotoAssetId any // 照片凭证资源编号
	Note         any // 完成说明
	CompletedAt  any // completed_at unix秒(UTC)
	CreatedAt    any // created_at unix秒(UTC)
}
