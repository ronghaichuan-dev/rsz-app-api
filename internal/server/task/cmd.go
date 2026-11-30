package task

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	commoni18n "rslytics-app-api/internal/common/i18n"
	taskctrl "rslytics-app-api/internal/controller/task"
	"rslytics-app-api/internal/middleware"
	serverconfig "rslytics-app-api/internal/server/config"
)

// swaggerUITemplate 是本地化的 Swagger UI 页面。
// GoFrame 默认模板从 cdn.redoc.ly 加载 Redoc 脚本，国内网络下加载缓慢甚至失败，
// 导致页面空白。这里改用随服务分发的本地脚本，保证文档即时可用。
const swaggerUITemplate = `<!DOCTYPE html>
<html>
	<head>
	<title>API Reference</title>
	<meta charset="utf-8"/>
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<style>body { margin: 0; padding: 0; }</style>
	</head>
	<body>
		<redoc spec-url="{SwaggerUIDocUrl}" show-object-schema-examples="true"></redoc>
		<script type="module" src="/swagger-assets/redoc.standalone.js"></script>
	</body>
</html>
`

// Main 是 task 微服务的 GoFrame 启动命令。
var Main = gcmd.Command{
	Name:  "task",
	Usage: "task [-e dev|test|prod]",
	Brief: "start microservice for task application",
	Arguments: []gcmd.Argument{
		{
			Name:    "env",
			Short:   "e",
			Default: serverconfig.DefaultEnv,
			Brief:   "runtime environment: dev, test, prod",
		},
	},
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		env := serverconfig.ResolveEnv(parser)
		serverconfig.SetFile("task", env)
		commoni18n.Init()

		s := g.Server("task")
		// 本地化 Swagger UI：提供 Redoc 静态脚本并使用自定义模板，避免依赖外部 CDN。
		s.AddStaticPath("/swagger-assets", "manifest/static")
		s.SetSwaggerUITemplate(swaggerUITemplate)
		// TaskResponse 放在 TaskJWT 之前，鉴权失败时仍能由它统一输出错误信封。
		s.Use(middleware.Ctx, middleware.I18n, middleware.TaskResponse, middleware.TaskJWT)
		s.Group("/", func(group *ghttp.RouterGroup) {
			taskctrl.Register(ctx, group)
		})
		s.Run()
		return nil
	},
}
