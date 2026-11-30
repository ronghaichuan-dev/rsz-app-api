package task

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"

	"rslytics-app-api/internal/controller/task/health"
)

// Register 注册 task 微服务路由。
func Register(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/v1", func(group *ghttp.RouterGroup) {
		group.Bind(
			health.New(),
			New(),
		)
	})
}
