package common

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	commonupload "rslytics-app-api/internal/common/upload"
)

// StoreFile 按配置的 provider 保存文件，返回可访问的 URL。
// objectKey 由调用方生成（建议以 commonoss.ObjectPrefix(service) 开头），两种存储方式共用同一键。
func (s *sCommon) StoreFile(ctx context.Context, cfg commonupload.Config, objectKey string, reader io.Reader, size int64, contentType string) (string, error) {
	if cfg.Provider == commonupload.ProviderLocal {
		return s.storeFileLocal(cfg, objectKey, reader)
	}
	// 默认走 OSS，保持历史行为。
	if err := s.PutObject(ctx, cfg.OSS, objectKey, reader, size, contentType); err != nil {
		return "", err
	}
	endpoint := strings.TrimSpace(cfg.OSS.Endpoint)
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.%s.aliyuncs.com", cfg.OSS.Bucket, cfg.OSS.Region)
	}
	return strings.TrimRight(endpoint, "/") + "/" + strings.TrimLeft(objectKey, "/"), nil
}

// storeFileLocal 把文件写到本地目录，返回 Nginx 可访问的 URL。
func (s *sCommon) storeFileLocal(cfg commonupload.Config, objectKey string, reader io.Reader) (string, error) {
	root := strings.TrimSpace(cfg.LocalDir)
	prefix := strings.TrimSpace(cfg.LocalUrlPrefix)
	if root == "" || prefix == "" {
		return "", gerror.NewCode(gcode.CodeInvalidOperation, "local upload is not configured")
	}
	normalized := filepath.ToSlash(objectKey)
	if normalized == "" || strings.HasPrefix(normalized, "/") || strings.Contains(normalized, "..") {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "invalid object key")
	}
	key := strings.TrimLeft(normalized, "/")
	target := filepath.Join(root, filepath.FromSlash(key))
	// 防目录穿越：目标必须仍位于根目录内。
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	if absTarget != absRoot && !strings.HasPrefix(absTarget, absRoot+string(os.PathSeparator)) {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "invalid object key")
	}
	if err = os.MkdirAll(filepath.Dir(absTarget), 0755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(absTarget, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return "", err
	}
	if _, err = io.Copy(f, reader); err != nil {
		f.Close()
		return "", err
	}
	if err = f.Close(); err != nil {
		return "", err
	}
	return strings.TrimRight(prefix, "/") + "/" + key, nil
}
