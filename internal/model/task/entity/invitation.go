// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Invitation is the golang structure for table invitation.
type Invitation struct {
	Id            uint64 `json:"id"            orm:"id"              description:"邀请编号"`                           // 邀请编号
	CircleId      uint64 `json:"circleId"      orm:"circle_id"       description:"圈子编号"`                           // 圈子编号
	InviterUserId uint64 `json:"inviterUserId" orm:"inviter_user_id" description:"邀请人账号编号"`                        // 邀请人账号编号
	InviteCode    string `json:"inviteCode"    orm:"invite_code"     description:"邀请码"`                            // 邀请码
	InviteRole    string `json:"inviteRole"    orm:"invite_role"     description:"邀请角色：administrator管理员/member成员"` // 邀请角色：administrator管理员/member成员
	BindMemberId  uint64 `json:"bindMemberId"  orm:"bind_member_id"  description:"绑定的成员编号，0表示不限定"`                 // 绑定的成员编号，0表示不限定
	ExpiresAt     int64  `json:"expiresAt"     orm:"expires_at"      description:"expires_at unix秒(UTC)"`          // expires_at unix秒(UTC)
	UsedBy        uint64 `json:"usedBy"        orm:"used_by"         description:"使用人账号编号"`                        // 使用人账号编号
	UsedAt        int64  `json:"usedAt"        orm:"used_at"         description:"used_at unix秒(UTC)"`             // used_at unix秒(UTC)
	Status        int    `json:"status"        orm:"status"          description:"状态：1有效/0已使用或失效"`                 // 状态：1有效/0已使用或失效
	CreatedAt     int64  `json:"createdAt"     orm:"created_at"      description:"created_at unix秒(UTC)"`          // created_at unix秒(UTC)
	UpdatedAt     int64  `json:"updatedAt"     orm:"updated_at"      description:"updated_at unix秒(UTC)"`          // updated_at unix秒(UTC)
}
