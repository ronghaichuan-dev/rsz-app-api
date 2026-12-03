package task

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	commonupload "rslytics-app-api/internal/common/upload"
)

// registerLocalUploadStatic 在 upload.provider=local 时，把本地上传目录挂载为静态路径，
// 使 upload.local.urlPrefix 指向的地址可直接访问图片（本地开发无需 Nginx）。
// 生产环境如需 Nginx 代理静态文件，可不调用本函数，由 Nginx 直接映射目录。
func registerLocalUploadStatic(ctx context.Context, s *ghttp.Server) {
	provider := strings.ToLower(strings.TrimSpace(g.Cfg().MustGet(ctx, "upload.provider", commonupload.ProviderOSS).String()))
	if provider != commonupload.ProviderLocal {
		return
	}
	dir := strings.TrimSpace(g.Cfg().MustGet(ctx, "upload.local.dir", "").String())
	prefix := strings.TrimSpace(g.Cfg().MustGet(ctx, "upload.local.urlPrefix", "").String())
	if dir == "" || prefix == "" {
		return
	}
	// 从 URL 前缀解析出路径部分：https://host/uploads -> /uploads。
	staticPath := prefix
	if parsed, err := url.Parse(prefix); err == nil && parsed.Path != "" {
		staticPath = parsed.Path
	}
	staticPath = "/" + strings.Trim(staticPath, "/")
	if staticPath == "/" {
		return
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return
	}
	if err = os.MkdirAll(absDir, 0755); err != nil {
		return
	}
	s.AddStaticPath(staticPath, absDir)
}
