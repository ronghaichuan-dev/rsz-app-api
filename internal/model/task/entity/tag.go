// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Tag is the golang structure for table tag.
type Tag struct {
	Id        uint64 `json:"id"        orm:"id"         description:"标签编号"`                       // 标签编号
	CircleId  uint64 `json:"circleId"  orm:"circle_id"  description:"圈子编号"`                       // 圈子编号
	Name      string `json:"name"      orm:"name"       description:"标签名称"`                       // 标签名称
	Icon      string `json:"icon"      orm:"icon"       description:"标签图标"`                       // 标签图标
	Color     string `json:"color"     orm:"color"      description:"标签颜色"`                       // 标签颜色
	Status    int    `json:"status"    orm:"status"     description:"状态：1正常/0删除"`                 // 状态：1正常/0删除
	CreatedAt int64  `json:"createdAt" orm:"created_at" description:"created_at unix秒(UTC)"`      // created_at unix秒(UTC)
	UpdatedAt int64  `json:"updatedAt" orm:"updated_at" description:"updated_at unix秒(UTC)"`      // updated_at unix秒(UTC)
	DeletedAt int64  `json:"deletedAt" orm:"deleted_at" description:"deleted_at unix秒(UTC)，0未删除"` // deleted_at unix秒(UTC)，0未删除
}
