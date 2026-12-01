package v1

import "github.com/gogf/gf/v2/frame/g"

// AccountDeleteReq 是注销当前账号的请求。
type AccountDeleteReq struct {
	g.Meta `path:"/account" method:"delete" tags:"任务积分账号" summary:"注销账号并清空全部资料"`
}

// AccountDeleteOutput 是注销账号的业务输出。
type AccountDeleteOutput struct {
	UserId uint64 `json:"userId" dc:"已注销账号编号"`
}
