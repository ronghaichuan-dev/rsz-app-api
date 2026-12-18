package v1

import "github.com/gogf/gf/v2/frame/g"

// CircleListReq 是圈子列表请求。
type CircleListReq struct {
	g.Meta `path:"/circles" method:"get" tags:"任务积分圈子" summary:"查询圈子列表"`
	Role   string `json:"role" v:"in:,owner,administrator,member,managed" dc:"角色筛选：owner=所有者、administrator=管理员、member=普通成员、managed=我管理的(owner+administrator)；不传返回全部"`
	Limit  int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
	Offset int    `json:"offset" v:"min:0" dc:"分页偏移量，默认0；翻页时传上一页响应的nextOffset"`
}

// MemberListReq 是成员列表请求。
type MemberListReq struct {
	g.Meta   `path:"/circles/{circleId}/members" method:"get" tags:"任务积分成员" summary:"查询成员列表"`
	CircleId uint64   `json:"circleId" v:"required|min:1" dc:"圈子编号"`
	Role     []string `json:"role"  dc:"角色筛选：administrator=管理员、member=普通成员；不传返回全部"`
	Limit    int      `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
	Offset   int      `json:"offset" v:"min:0" dc:"分页偏移量，默认0；翻页时传上一页响应的nextOffset"`
}

// InvitationPreviewReq 是邀请码预览请求。
type InvitationPreviewReq struct {
	g.Meta     `path:"/invitations/{inviteCode}/preview" method:"get" tags:"任务积分成员" summary:"预览邀请码"`
	InviteCode string `json:"inviteCode" v:"required|length:6,16" dc:"邀请码"`
}

// InvitationJoinReq 是使用邀请码加入请求。
type InvitationJoinReq struct {
	g.Meta     `path:"/invitations/{inviteCode}/join" method:"post" tags:"任务积分成员" summary:"使用邀请码加入"`
	InviteCode string `json:"inviteCode" v:"required|length:6,16" dc:"邀请码"`
}

// InvitationJoinOutput 是使用邀请码加入的业务输出。
type InvitationJoinOutput struct {
	CircleId uint64 `json:"circleId" dc:"加入的圈子编号"`
	MemberId uint64 `json:"memberId" dc:"当前用户在该圈子的成员编号"`
	Role     string `json:"role" dc:"加入后的角色：administrator=管理员、member=普通成员"`
}

// StarBalanceReq 是星星余额请求。
type StarBalanceReq struct {
	g.Meta   `path:"/stars/balance" method:"get" tags:"任务积分星星" summary:"查询星星余额"`
	MemberId uint64 `json:"memberId" v:"required|min:1" dc:"成员编号"`
}

// StarRankingReq 是星星排行榜请求。
type StarRankingReq struct {
	g.Meta   `path:"/stars/ranking" method:"get" tags:"任务积分星星" summary:"查询星星排行榜"`
	CircleId uint64 `json:"circleId" v:"min:0" dc:"圈子编号；不传或0表示查询所有圈子成员的总排行榜"`
	Offset   int    `json:"offset" v:"min:0" dc:"偏移量，默认0"`
	Limit    int    `json:"limit" v:"min:0|max:200" dc:"每页条数，默认50，最大200"`
}

// UserSettingReq 是用户设置查询请求。
type UserSettingReq struct {
	g.Meta `path:"/settings" method:"get" tags:"任务积分设置" summary:"查询用户设置"`
}
