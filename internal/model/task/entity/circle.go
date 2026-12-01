// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Circle is the golang structure for table circle.
type Circle struct {
	Id          uint64 `json:"id"          orm:"id"            description:"圈子编号"`                       // 圈子编号
	OwnerUserId uint64 `json:"ownerUserId" orm:"owner_user_id" description:"创建者账号编号"`                    // 创建者账号编号
	Name        string `json:"name"        orm:"name"          description:"圈子名称"`                       // 圈子名称
	Timezone    string `json:"timezone"    orm:"timezone"      description:"圈子时区IANA标识，如Asia/Shanghai"`  // 圈子时区IANA标识，如Asia/Shanghai
	AvatarUrl   string `json:"avatarUrl"   orm:"avatar_url"    description:"圈子头像地址"`                     // 圈子头像地址
	Description string `json:"description" orm:"description"   description:"圈子描述"`                       // 圈子描述
	Status      int    `json:"status"      orm:"status"        description:"状态：1正常/0解散"`                 // 状态：1正常/0解散
	CreatedAt   int64  `json:"createdAt"   orm:"created_at"    description:"created_at unix秒(UTC)"`      // created_at unix秒(UTC)
	UpdatedAt   int64  `json:"updatedAt"   orm:"updated_at"    description:"updated_at unix秒(UTC)"`      // updated_at unix秒(UTC)
	DeletedAt   int64  `json:"deletedAt"   orm:"deleted_at"    description:"deleted_at unix秒(UTC)，0未删除"` // deleted_at unix秒(UTC)，0未删除
}
