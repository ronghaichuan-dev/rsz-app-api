package v1

import "github.com/gogf/gf/v2/frame/g"

// AccountUpdateReq 是更新当前登录用户信息的请求。
// 字段均为可选：不传保留原值，传值更新；传空串可清空头像/虚拟形象。
type AccountUpdateReq struct {
	g.Meta      `path:"/account" method:"put" tags:"任务积分账号" summary:"更新当前登录用户信息"`
	DisplayName *string `json:"displayName" v:"length:1,64" dc:"展示昵称，1-64字符；不传保留原值，传空串非法"`
	AvatarUrl   *string `json:"avatarUrl" v:"length:0,512" dc:"头像地址；不传保留原值，传空串清空"`
	AvatarStyle *string `json:"avatarStyle" v:"length:0,64" dc:"虚拟形象样式；不传保留原值，传空串清空"`
}

// AccountUpdateOutput 是更新当前登录用户信息的业务输出。
type AccountUpdateOutput struct {
	UserId      uint64 `json:"userId" dc:"账号编号"`
	DisplayName string `json:"displayName" dc:"更新后的展示昵称"`
	AvatarUrl   string `json:"avatarUrl" dc:"更新后的头像地址"`
	AvatarStyle string `json:"avatarStyle" dc:"更新后的虚拟形象样式"`
	AccountType string `json:"accountType" dc:"账号类型：guest游客/google谷歌/apple苹果/invite邀请码"`
	UpdatedAt   int64  `json:"updatedAt" dc:"更新时间Unix秒"`
}

// AccountDeleteReq 是注销当前账号的请求。
type AccountDeleteReq struct {
	g.Meta `path:"/account" method:"delete" tags:"任务积分账号" summary:"注销账号并清空全部资料"`
}

// AccountDeleteOutput 是注销账号的业务输出。
type AccountDeleteOutput struct {
	UserId uint64 `json:"userId" dc:"已注销账号编号"`
}
