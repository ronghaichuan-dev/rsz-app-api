// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Invitation is the golang structure of table task_invitation for DAO operations like Where/Data.
type Invitation struct {
	g.Meta        `orm:"table:task_invitation, do:true"`
	Id            any // 邀请编号
	CircleId      any // 圈子编号
	InviterUserId any // 邀请人账号编号
	InviteCode    any // 邀请码
	InviteRole    any // 邀请角色：administrator管理员/member成员
	BindMemberId  any // 绑定的成员编号，0表示不限定
	ExpiresAt     any // expires_at unix秒(UTC)
	UsedBy        any // 使用人账号编号
	UsedAt        any // used_at unix秒(UTC)
	Status        any // 状态：1有效/0已使用或失效
	CreatedAt     any // created_at unix秒(UTC)
	UpdatedAt     any // updated_at unix秒(UTC)
}
