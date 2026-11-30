package health

import (
	"context"

	v1 "rslytics-app-api/internal/api/task/v1"
)

// Controller 是 task 服务健康检查控制器。
type Controller struct{}

// New 创建 task 服务健康检查控制器。
func New() *Controller {
	return &Controller{}
}

// Health 返回 task 服务健康状态。
func (c *Controller) Health(ctx context.Context, req *v1.HealthReq) (res *v1.HealthRes, err error) {
	return &v1.HealthRes{App: "task", Status: "ok"}, nil
}
