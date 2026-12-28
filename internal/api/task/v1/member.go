package v1

import "github.com/gogf/gf/v2/frame/g"

// MemberDetailReq 是查询成员详情请求。
type MemberDetailReq struct {
	g.Meta   `path:"/circles/{circleId}/members/{memberId}" method:"get" tags:"任务积分成员" summary:"查询成员详情"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
}

// MemberDetailOutput 是成员详情业务输出。
type MemberDetailOutput struct {
	DisplayName string `json:"displayName" dc:"成员名称"`
	AvatarUrl   string `json:"avatarUrl" dc:"头像地址"`
	AvatarStyle string `json:"avatarStyle" dc:"虚拟形象样式"`
	StarBalance int    `json:"starBalance" dc:"星星余额，无余额记录时为0"`
	Gender      string `json:"gender" dc:"性别：male=男、female=女"`
}

// MemberListOutput 是圈子成员列表业务输出。
type MemberListOutput struct {
	Owner      MemberOwnerProfile `json:"owner" dc:"圈子创建者当前资料；创建者没有成员记录时仍会单独返回"`
	List       []MemberListItem   `json:"list" dc:"当前页成员列表（全部，兼容旧前端）"`
	Managed    []MemberListItem   `json:"managed" dc:"当前页管理角色成员（兼容历史所有者成员记录；创建者资料始终见owner）"`
	Members    []MemberListItem   `json:"members" dc:"当前页普通成员"`
	HasMore    bool               `json:"hasMore" dc:"是否还有下一页"`
	NextOffset int                `json:"nextOffset" dc:"下一页偏移量；hasMore=false时为0"`
}

// MemberOwnerProfile 是圈子创建者的当前账号资料，不依赖成员关系记录。
type MemberOwnerProfile struct {
	DisplayName string `json:"displayName" dc:"创建者展示名称"`
	AvatarUrl   string `json:"avatarUrl" dc:"创建者头像地址"`
	AvatarStyle string `json:"avatarStyle" dc:"创建者虚拟形象样式"`
}

// MemberListItem 是成员列表项。
type MemberListItem struct {
	MemberId    uint64 `json:"memberId" dc:"成员编号"`
	DisplayName string `json:"displayName" dc:"展示名称"`
	Gender      string `json:"gender" dc:"性别：male=男、female=女"`
	Role        string `json:"role" dc:"角色：owner=所有者、administrator=管理员、member=普通成员"`
	AvatarUrl   string `json:"avatarUrl" dc:"头像地址"`
	AvatarStyle string `json:"avatarStyle" dc:"虚拟形象样式"`
	BindStatus  int    `json:"bindStatus" dc:"绑定状态：1=已绑定、2=未绑定"`
	StarBalance int    `json:"starBalance" dc:"星星余额，无余额记录时为0"`
}

// MemberCreateReq 是添加成员请求。
type MemberCreateReq struct {
	g.Meta      `path:"/circles/{circleId}/members" method:"post" tags:"任务积分成员" summary:"添加成员"`
	CircleId    uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	DisplayName string `json:"displayName" v:"required|length:1,64" dc:"成员名称"`
	Gender      string `json:"gender" v:"in:,male,female" dc:"性别：male=男、female=女，决定虚拟形象；不传为空"`
	Role        string `json:"role" v:"in:administrator,member" dc:"成员角色：administrator=管理员、member=普通成员；默认member"`
	AvatarUrl   string `json:"avatarUrl" dc:"头像地址"`
	AvatarStyle string `json:"avatarStyle" dc:"虚拟形象样式"`
}

// MemberCreateOutput 是添加成员业务输出。
type MemberCreateOutput struct {
	MemberId uint64 `json:"memberId" dc:"成员编号"`
}

// InvitationCreateReq 是创建邀请码请求。
type InvitationCreateReq struct {
	g.Meta     `path:"/circles/{circleId}/invitations" method:"post" tags:"任务积分成员" summary:"创建邀请码"`
	CircleId   uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	InviteRole string `json:"inviteRole" v:"required|in:administrator,member" dc:"邀请角色：administrator=管理员、member=普通成员"`
	MemberId   uint64 `json:"memberId" dc:"绑定成员编号，0表示不限定"`
}

// InvitationCreateOutput 是创建邀请码业务输出。
type InvitationCreateOutput struct {
	InviteCode string `json:"inviteCode" dc:"邀请码"`
	ExpiresAt  int64  `json:"expiresAt" dc:"过期时间Unix秒时间戳"`
}

// InvitationPreviewOutput 是邀请码预览业务输出。
type InvitationPreviewOutput struct {
	CircleId   uint64 `json:"circleId" dc:"圈子编号"`
	CircleName string `json:"circleName" dc:"圈子名称"`
	InviteRole string `json:"inviteRole" dc:"邀请角色：administrator=管理员、member=普通成员"`
}
