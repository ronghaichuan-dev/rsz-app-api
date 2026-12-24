// Package upload 定义统一上传能力的配置结构，供各微服务和公共逻辑层复用。
package upload

import (
	"strings"

	commonoss "rslytics-app-api/internal/common/oss"
)

const (
	// ProviderOSS 表示使用阿里云 OSS 后端代理上传。
	ProviderOSS = "oss"
	// ProviderLocal 表示把文件保存到服务器本地目录，由 Nginx 提供静态访问。
	ProviderLocal = "local"
	// DefaultMaxObjectSize 是默认单对象大小上限（10MB）。
	DefaultMaxObjectSize = 10 * 1024 * 1024
)

// Config 是统一上传配置，由各服务从自己的配置文件构造。
type Config struct {
	Provider string // oss 或 local，其他值按 oss 处理
	OSS      commonoss.Config

	// LocalDir 是本地存储根目录，文件写入 <LocalDir>/<objectKey>。
	// 例如 /opt/rsz/task/data/uploads。
	LocalDir string
	// LocalUrlPrefix 是本地文件的对外访问地址前缀，例如 https://example.com/uploads 或 /uploads。
	// 需在 Nginx 把该路径映射到 LocalDir。
	LocalUrlPrefix string

	// MaxObjectSize 是单对象大小上限字节数；<=0 用默认值。
	MaxObjectSize int
}

// FileURL 从受信的访问前缀和已验证的对象键生成访问地址。
func FileURL(base, objectKey string) string {
	return strings.TrimRight(strings.TrimSpace(base), "/") + "/" + objectKey
}
