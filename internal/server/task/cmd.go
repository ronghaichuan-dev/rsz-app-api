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

// defaultRequestBodyLimit 为 10 MiB 图片及 multipart 表单字段预留空间。
const defaultRequestBodyLimit = 12 * 1024 * 1024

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
			<strong>统一响应：</strong>接口响应使用 <code>{"code":数值,"message":"说明","data":数据}</code> 格式；错误文案会根据请求头 <code>Language</code> 翻译。
			<table style="border-collapse:collapse;margin-top:10px;width:100%;max-width:1100px;background:#fff;color:#24445f">
				<thead><tr><th style="border:1px solid #c7dceb;padding:6px;text-align:left">code</th><th style="border:1px solid #c7dceb;padding:6px;text-align:left">含义</th><th style="border:1px solid #c7dceb;padding:6px;text-align:left">常见情形</th></tr></thead>
				<tbody>
					<tr><td style="border:1px solid #c7dceb;padding:6px">0</td><td style="border:1px solid #c7dceb;padding:6px">成功</td><td style="border:1px solid #c7dceb;padding:6px">请求已成功处理</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">50</td><td style="border:1px solid #c7dceb;padding:6px">服务内部错误</td><td style="border:1px solid #c7dceb;padding:6px">未显式设置错误码的异常兜底</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">51</td><td style="border:1px solid #c7dceb;padding:6px">参数校验失败</td><td style="border:1px solid #c7dceb;padding:6px">必填、枚举、长度、范围或日期格式不符合接口约束</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">52</td><td style="border:1px solid #c7dceb;padding:6px">数据库操作失败</td><td style="border:1px solid #c7dceb;padding:6px">数据库读写或事务操作失败</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">53</td><td style="border:1px solid #c7dceb;padding:6px">参数无效或业务规则不满足</td><td style="border:1px solid #c7dceb;padding:6px">邀请码无效、配额已满、余额不足、任务状态不允许当前操作等</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">61</td><td style="border:1px solid #c7dceb;padding:6px">未授权或无操作权限</td><td style="border:1px solid #c7dceb;padding:6px">令牌缺失、无效或过期；不是圈子成员或角色权限不足</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">64</td><td style="border:1px solid #c7dceb;padding:6px">未知错误</td><td style="border:1px solid #c7dceb;padding:6px">未识别的 HTTP 错误状态兜底</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">65</td><td style="border:1px solid #c7dceb;padding:6px">资源不存在</td><td style="border:1px solid #c7dceb;padding:6px">任务、成员、奖励、圈子等资源未找到</td></tr>
					<tr><td style="border:1px solid #c7dceb;padding:6px">66</td><td style="border:1px solid #c7dceb;padding:6px">无效请求</td><td style="border:1px solid #c7dceb;padding:6px">图片上传时，单张图片超过 10 MiB 或整个 multipart 请求体超过服务端上限（默认 12 MiB），均返回 HTTP 200，提示「文件大小超出限制」</td></tr>
				</tbody>
			</table>
			<div style="margin-top:8px">各请求字段的合法取值见下方参数表；错误响应的 <code>data</code> 通常为 <code>null</code>。</div>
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
		if g.Cfg().MustGet(ctx, "server.clientMaxBodySize") == nil &&
			g.Cfg().MustGet(ctx, "server.task.clientMaxBodySize") == nil {
			s.SetClientMaxBodySize(defaultRequestBodyLimit)
		}
		// 本地化 Swagger UI：提供 Redoc 静态脚本并使用自定义模板，避免依赖外部 CDN。
		s.AddStaticPath("/swagger-assets", "manifest/static")
		s.SetSwaggerUITemplate(swaggerUITemplate)
		// 本地上传模式下挂载图片静态目录，使 urlPrefix 指向的地址可直接访问。
		registerLocalUploadStatic(ctx, s)
		// 限时任务惩罚定时任务：每分钟扫描超时未完成的任务并扣惩罚星。
		// AddSingleton 保证单进程只有一个实例；多实例部署由数据库 CAS 保证幂等。
		if _, err := gcron.AddSingleton(ctx, "0 * * * * *", func(cronCtx context.Context) {
			if err := service.Task().ApplyTaskPenalties(cronCtx); err != nil {
				glog.Warningf(cronCtx, "task penalty cron failed: %v", err)
			}
		}, "task-penalty"); err != nil {
			return err
		}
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
		// 推送派发：通过 Firebase Cloud Messaging 将站内通知发送到登记的设备。
		if _, err := gcron.AddSingleton(ctx, "0 * * * * *", func(cronCtx context.Context) {
			if err := service.Task().DispatchPushDeliveries(cronCtx); err != nil {
				glog.Warningf(cronCtx, "push dispatch cron failed: %v", err)
			}
		}, "task-push-dispatch"); err != nil {
			return err
		}
		// 图片清理任务在各实例间通过数据库领取，避免重复删除和刷新。
		if _, err := gcron.AddSingleton(ctx, "*/15 * * * * *", func(cronCtx context.Context) {
			if err := service.Task().ProcessImageCleanup(cronCtx); err != nil {
				glog.Warningf(cronCtx, "图片清理调度失败：%v", err)
			}
		}, "task-image-cleanup"); err != nil {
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
