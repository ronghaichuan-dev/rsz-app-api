// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Circle is the golang structure for table circle.
type Circle struct {
	Id          uint64      `json:"id"          orm:"id"            description:"圈子编号"`       // 圈子编号
	OwnerUserId uint64      `json:"ownerUserId" orm:"owner_user_id" description:"创建者账号编号"`    // 创建者账号编号
	Name        string      `json:"name"        orm:"name"          description:"圈子名称"`       // 圈子名称
	AvatarUrl   string      `json:"avatarUrl"   orm:"avatar_url"    description:"圈子头像地址"`     // 圈子头像地址
	Description string      `json:"description" orm:"description"   description:"圈子描述"`       // 圈子描述
	Status      int         `json:"status"      orm:"status"        description:"状态：1正常/0解散"` // 状态：1正常/0解散
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"    description:"创建时间"`       // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"    description:"更新时间"`       // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"    description:"删除时间"`       // 删除时间
}
