package v1

import "github.com/gogf/gf/v2/frame/g"

// UserLoginReq 是 task 服务登录请求。
type UserLoginReq struct {
	g.Meta        `path:"/task/users/login" method:"post" tags:"任务积分登录" summary:"游客、Google、Apple 或邀请码登录" description:"邀请码指定成员已绑定账号时复用原账号并迁移设备绑定；成员未绑定时使用当前设备账号或创建邀请码账号。"`
	LoginType     string `json:"loginType" v:"required|in:guest,google,apple,invite" dc:"登录方式：guest=游客、google=Google、apple=Apple、invite=邀请码"`
	DeviceId      string `json:"deviceId"  dc:"设备编号必填"`
	IdentityToken string `json:"identityToken" dc:"授权身份令牌，Google 和 Apple 登录必填"`
	InviteCode    string `json:"inviteCode" dc:"邀请码，邀请码登录必填"`
}

// LoginOutput 是登录业务输出。
type LoginOutput struct {
	UserId      uint64 `json:"userId" dc:"账号编号"`
	AccessToken string `json:"accessToken" dc:"访问令牌"`
	ExpiresIn   int64  `json:"expiresIn" dc:"有效期秒数"`
	DisplayName string `json:"displayName" dc:"展示昵称"`
	AvatarUrl   string `json:"avatarUrl" dc:"用户头像地址；首次登录无头像时为空串"`
}
