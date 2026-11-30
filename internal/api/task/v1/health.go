package v1

import "github.com/gogf/gf/v2/frame/g"

// HealthReq 是 task 服务健康检查请求。
type HealthReq struct {
	g.Meta `path:"/health" method:"get" tags:"任务积分" summary:"task 服务健康检查"`
}

// HealthRes 是 task 服务健康检查响应。
type HealthRes struct {
	App    string `json:"app" dc:"应用名称"`
	Status string `json:"status" dc:"服务状态"`
}
