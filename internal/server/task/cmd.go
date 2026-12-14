package task

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/glog"

	commoni18n "rslytics-app-api/internal/common/i18n"
	taskctrl "rslytics-app-api/internal/controller/task"
	"rslytics-app-api/internal/middleware"
	serverconfig "rslytics-app-api/internal/server/config"
	"rslytics-app-api/internal/service"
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
		<div style="background:#e8f4fd;border-bottom:1px solid #b6d8f2;padding:12px 24px;font-family:sans-serif;font-size:14px;color:#1a4d80">
			<strong>联调提示：</strong>各请求字段的合法取值已在下方参数表中以 enum 标注，每个取值的具体含义见对应字段说明。
		</div>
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
		// 本地上传模式下挂载图片静态目录，使 urlPrefix 指向的地址可直接访问。
		registerLocalUploadStatic(ctx, s)
		// 限时任务惩罚定时任务：每分钟扫描超时未完成的任务并扣惩罚星。惩罚逻辑取消
		// AddSingleton 保证单进程只有一个实例；多实例部署由数据库 CAS 保证幂等。
		//if _, err := gcron.AddSingleton(ctx, "0 * * * * *", func(cronCtx context.Context) {
		//	if err := service.Task().ApplyTaskPenalties(cronCtx); err != nil {
		//		glog.Warningf(cronCtx, "task penalty cron failed: %v", err)
		//	}
		//}, "task-penalty"); err != nil {
		//	return err
		//}
		// 任务即将过期提醒：每分钟扫描截止前 1 小时内的待完成任务并通知管理员。
		if _, err := gcron.AddSingleton(ctx, "0 * * * * *", func(cronCtx context.Context) {
			if err := service.Task().NotifyDueSoonTasks(cronCtx); err != nil {
				glog.Warningf(cronCtx, "task due-soon cron failed: %v", err)
			}
		}, "task-due-soon"); err != nil {
			return err
		}
		// 任务自定义提醒：每分钟扫描到达提醒时间的待完成任务实例，通知被分配成员。
		if _, err := gcron.AddSingleton(ctx, "0 * * * * *", func(cronCtx context.Context) {
			if err := service.Task().SendTaskReminders(cronCtx); err != nil {
				glog.Warningf(cronCtx, "task reminder cron failed: %v", err)
			}
		}, "task-reminder"); err != nil {
			return err
		}
		// 每日提醒：按用户设置的时区和时刻写入站内通知，每个当地日期只发一次。
		if _, err := gcron.AddSingleton(ctx, "0 * * * * *", func(cronCtx context.Context) {
			if err := service.Task().SendDailyReminders(cronCtx); err != nil {
				glog.Warningf(cronCtx, "daily reminder cron failed: %v", err)
			}
		}, "task-daily-reminder"); err != nil {
			return err
		}
		// 推送派发：把站内通知对应的 APNs 负载按设备令牌发出。
		if _, err := gcron.AddSingleton(ctx, "0 * * * * *", func(cronCtx context.Context) {
			if err := service.Task().DispatchPushDeliveries(cronCtx); err != nil {
				glog.Warningf(cronCtx, "push dispatch cron failed: %v", err)
			}
		}, "task-push-dispatch"); err != nil {
			return err
		}
		// TaskResponse 放在 TaskJWT 之前，鉴权失败时仍能由它统一输出错误信封。
		s.Use(middleware.Ctx, middleware.I18n, middleware.TaskResponse, middleware.TaskJWT)
		s.Group("/", func(group *ghttp.RouterGroup) {
			taskctrl.Register(ctx, group)
		})
		s.Run()
		return nil
	},
}
