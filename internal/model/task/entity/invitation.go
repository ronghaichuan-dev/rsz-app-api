// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Invitation is the golang structure for table invitation.
type Invitation struct {
	Id            uint64      `json:"id"            orm:"id"              description:"邀请编号"`                           // 邀请编号
	CircleId      uint64      `json:"circleId"      orm:"circle_id"       description:"圈子编号"`                           // 圈子编号
	InviterUserId uint64      `json:"inviterUserId" orm:"inviter_user_id" description:"邀请人账号编号"`                        // 邀请人账号编号
	InviteCode    string      `json:"inviteCode"    orm:"invite_code"     description:"邀请码"`                            // 邀请码
	InviteRole    string      `json:"inviteRole"    orm:"invite_role"     description:"邀请角色：administrator管理员/member成员"` // 邀请角色：administrator管理员/member成员
	BindMemberId  uint64      `json:"bindMemberId"  orm:"bind_member_id"  description:"绑定的成员编号，0表示不限定"`                 // 绑定的成员编号，0表示不限定
	ExpiresAt     *gtime.Time `json:"expiresAt"     orm:"expires_at"      description:"过期时间"`                           // 过期时间
	UsedBy        uint64      `json:"usedBy"        orm:"used_by"         description:"使用人账号编号"`                        // 使用人账号编号
	UsedAt        *gtime.Time `json:"usedAt"        orm:"used_at"         description:"使用时间"`                           // 使用时间
	Status        int         `json:"status"        orm:"status"          description:"状态：1有效/0已使用或失效"`                 // 状态：1有效/0已使用或失效
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      description:"创建时间"`                           // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      description:"更新时间"`                           // 更新时间
}
