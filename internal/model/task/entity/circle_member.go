// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CircleMember is the golang structure for table circle_member.
type CircleMember struct {
	Id          uint64      `json:"id"          orm:"id"           description:"成员编号"`                                  // 成员编号
	CircleId    uint64      `json:"circleId"    orm:"circle_id"    description:"圈子编号"`                                  // 圈子编号
	UserId      uint64      `json:"userId"      orm:"user_id"      description:"账号编号"`                                  // 账号编号
	Role        string      `json:"role"        orm:"role"         description:"角色：owner所有者/administrator管理员/member成员"` // 角色：owner所有者/administrator管理员/member成员
	DisplayName string      `json:"displayName" orm:"display_name" description:"圈内展示名称"`                                // 圈内展示名称
	AvatarUrl   string      `json:"avatarUrl"   orm:"avatar_url"   description:"圈内头像地址"`                                // 圈内头像地址
	AvatarStyle string      `json:"avatarStyle" orm:"avatar_style" description:"虚拟形象样式"`                                // 虚拟形象样式
	BindStatus  int         `json:"bindStatus"  orm:"bind_status"  description:"绑定状态：0未绑定/1已绑定"`                        // 绑定状态：0未绑定/1已绑定
	Status      int         `json:"status"      orm:"status"       description:"状态：1正常/0移除"`                            // 状态：1正常/0移除
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                                  // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                                  // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:"删除时间"`                                  // 删除时间
}
