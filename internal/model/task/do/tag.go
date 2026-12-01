// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Tag is the golang structure of table task_tag for DAO operations like Where/Data.
type Tag struct {
	g.Meta    `orm:"table:task_tag, do:true"`
	Id        any // 标签编号
	CircleId  any // 圈子编号
	Name      any // 标签名称
	Icon      any // 标签图标
	Color     any // 标签颜色
	Status    any // 状态：1正常/0删除
	CreatedAt any // created_at unix秒(UTC)
	UpdatedAt any // updated_at unix秒(UTC)
	DeletedAt any // deleted_at unix秒(UTC)，0未删除
}
