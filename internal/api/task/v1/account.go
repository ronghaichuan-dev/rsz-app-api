package v1

import "github.com/gogf/gf/v2/frame/g"

// AccountGetReq 是获取当前登录账号资料的请求。
type AccountGetReq struct {
	g.Meta `path:"/account" method:"get" tags:"任务积分账号" summary:"获取当前登录账号资料"`
}

// AccountGetRes 是当前登录账号的资料。
type AccountGetRes struct {
	UserId      uint64 `json:"userId" dc:"账号编号"`
	DisplayName string `json:"displayName" dc:"展示昵称"`
	AvatarUrl   string `json:"avatarUrl" dc:"头像地址"`
	AvatarStyle string `json:"avatarStyle" dc:"虚拟形象样式"`
}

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

// AccountOAuthCallbackReq 是 Google OAuth 授权码回调请求（公开接口，浏览器重定向）。
// Google 在用户授权后把 code 与 state 回传到 redirect_uri，state 透传自前端的 actionType。
type AccountOAuthCallbackReq struct {
	g.Meta `path:"/account/oauth2callback" method:"get" tags:"任务积分账号" summary:"Google 授权码回调，验证身份后注销账号"`
	Code   string `json:"code" v:"required" dc:"Google 授权码"`
	State  string `json:"state" v:"in:,deleteAccount,deleteData" dc:"透传的操作类型：deleteAccount=删除账户、deleteData=删除所有数据"`
	Error  string `json:"error" dc:"用户取消授权时 Google 返回的错误码"`
}

// AccountOAuthCallbackOutput 是 OAuth 回调的业务输出。
type AccountOAuthCallbackOutput struct {
	UserId      uint64 `json:"userId" dc:"已注销账号编号；未找到绑定账号时为0"`
	ActionType  string `json:"actionType" dc:"透传的操作类型"`
	Cancelled   bool   `json:"cancelled" dc:"用户是否取消授权"`
	RedirectUrl string `json:"redirectUrl" dc:"完成后前端结果页地址"`
}
