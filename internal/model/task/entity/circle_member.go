// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// CircleMember is the golang structure for table circle_member.
type CircleMember struct {
	Id          uint64 `json:"id"          orm:"id"           description:"成员编号"`                                  // 成员编号
	CircleId    uint64 `json:"circleId"    orm:"circle_id"    description:"圈子编号"`                                  // 圈子编号
	UserId      uint64 `json:"userId"      orm:"user_id"      description:"账号编号"`                                  // 账号编号
	Role        string `json:"role"        orm:"role"         description:"角色：owner所有者/administrator管理员/member成员"` // 角色：owner所有者/administrator管理员/member成员
	DisplayName string `json:"displayName" orm:"display_name" description:"圈内展示名称"`                                // 圈内展示名称
	Gender      string `json:"gender"      orm:"gender"       description:"性别：male男/female女/空未设置"`                 // 性别：male男/female女/空未设置
	AvatarUrl   string `json:"avatarUrl"   orm:"avatar_url"   description:"圈内头像地址"`                                // 圈内头像地址
	AvatarStyle string `json:"avatarStyle" orm:"avatar_style" description:"虚拟形象样式"`                                // 虚拟形象样式
	BindStatus  int    `json:"bindStatus"  orm:"bind_status"  description:"绑定状态：1已绑定/2未绑定"`                        // 绑定状态：1已绑定/2未绑定
	Status      int    `json:"status"      orm:"status"       description:"状态：1正常/0移除"`                            // 状态：1正常/0移除
	CreatedAt   int64  `json:"createdAt"   orm:"created_at"   description:"created_at unix秒(UTC)"`                 // created_at unix秒(UTC)
	UpdatedAt   int64  `json:"updatedAt"   orm:"updated_at"   description:"updated_at unix秒(UTC)"`                 // updated_at unix秒(UTC)
	DeletedAt   int64  `json:"deletedAt"   orm:"deleted_at"   description:"deleted_at unix秒(UTC)，0未删除"`            // deleted_at unix秒(UTC)，0未删除
}
