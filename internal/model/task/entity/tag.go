// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Tag is the golang structure for table tag.
type Tag struct {
	Id        uint64      `json:"id"        orm:"id"         description:"标签编号"`       // 标签编号
	CircleId  uint64      `json:"circleId"  orm:"circle_id"  description:"圈子编号"`       // 圈子编号
	Name      string      `json:"name"      orm:"name"       description:"标签名称"`       // 标签名称
	Icon      string      `json:"icon"      orm:"icon"       description:"标签图标"`       // 标签图标
	Color     string      `json:"color"     orm:"color"      description:"标签颜色"`       // 标签颜色
	Status    int         `json:"status"    orm:"status"     description:"状态：1正常/0删除"` // 状态：1正常/0删除
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`       // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`       // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`       // 删除时间
}
