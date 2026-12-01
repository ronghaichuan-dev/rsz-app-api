package v1

import "github.com/gogf/gf/v2/frame/g"

// CircleUpdateReq 是更新圈子资料请求。
type CircleUpdateReq struct {
	g.Meta      `path:"/circles/{circleId}" method:"put" tags:"任务积分圈子" summary:"更新圈子资料"`
	CircleId    uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Name        string `json:"name" v:"required|length:1,64" dc:"圈子名称"`
	AvatarUrl   string `json:"avatarUrl" v:"length:0,512" dc:"圈子头像地址"`
	Description string `json:"description" v:"length:0,256" dc:"圈子描述"`
	Timezone    string `json:"timezone" v:"length:0,64" dc:"圈子时区IANA标识，缺省UTC"`
}

// CircleUpdateOutput 是更新圈子资料业务输出。
type CircleUpdateOutput struct {
	CircleId uint64 `json:"circleId" dc:"圈子编号"`
}

// CircleDeleteReq 是解散圈子请求。
type CircleDeleteReq struct {
	g.Meta   `path:"/circles/{circleId}" method:"delete" tags:"任务积分圈子" summary:"解散圈子"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
}

// CircleDeleteOutput 是解散圈子业务输出。
type CircleDeleteOutput struct {
	CircleId uint64 `json:"circleId" dc:"已解散圈子编号"`
}

// CircleLeaveReq 是退出群组请求。
type CircleLeaveReq struct {
	g.Meta   `path:"/circles/{circleId}/leave" method:"post" tags:"任务积分圈子" summary:"退出群组"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
}

// CircleLeaveOutput 是退出群组业务输出。
type CircleLeaveOutput struct {
	CircleId uint64 `json:"circleId" dc:"已退出圈子编号"`
}

// MemberUpdateReq 是更新成员资料请求。
type MemberUpdateReq struct {
	g.Meta      `path:"/circles/{circleId}/members/{memberId}" method:"put" tags:"任务积分成员" summary:"更新成员资料"`
	CircleId    uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId    uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
	DisplayName string `json:"displayName" v:"required|length:1,64" dc:"圈内展示名称"`
	Gender      string `json:"gender" v:"in:,male,female" dc:"性别，决定虚拟形象"`
	AvatarUrl   string `json:"avatarUrl" v:"length:0,512" dc:"圈内头像地址"`
	AvatarStyle string `json:"avatarStyle" v:"length:0,64" dc:"虚拟形象样式"`
}

// MemberUpdateOutput 是更新成员资料业务输出。
type MemberUpdateOutput struct {
	MemberId uint64 `json:"memberId" dc:"成员编号"`
}

// MemberDeleteReq 是移除成员请求。
type MemberDeleteReq struct {
	g.Meta   `path:"/circles/{circleId}/members/{memberId}" method:"delete" tags:"任务积分成员" summary:"移除成员"`
	CircleId uint64 `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	MemberId uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
}

// MemberDeleteOutput 是移除成员业务输出。
type MemberDeleteOutput struct {
	MemberId uint64 `json:"memberId" dc:"已移除成员编号"`
}
