// Package oss 定义 OSS 代理上传的通用数据结构与工具，供各微服务和公共逻辑层复用。
// 长期 AK 只保存在服务端，上传目录按服务名隔离。
package oss

import (
	"fmt"
	"strings"
)

const (
	// DefaultMaxObjectSize 是默认允许的单个对象大小上限（10MB）。
	DefaultMaxObjectSize = 10 * 1024 * 1024
)

// Config 是 OSS 代理上传所需的配置，由各微服务从自己的配置文件构造。
type Config struct {
	Region          string // OSS 区域，如 ap-southeast-1
	Bucket          string // 存储桶名称
	Endpoint        string // OSS 访问域名；留空时按 region/bucket 自动拼接
	AccessKeyId     string // 具备上传权限的 RAM 用户 AK
	AccessKeySecret string // 对应 SK，仅后端持有
	Service         string // 服务名，用于隔离上传目录，如 task、kids
	MaxObjectSize   int    // 单对象大小上限字节数；<=0 用默认值
}

// OriginURL 返回不经过自定义域名或 CDN 的 OSS 访问地址。
func (cfg Config) OriginURL() string {
	if cfg.Bucket == "" || cfg.Region == "" {
		return ""
	}
	return fmt.Sprintf("https://%s.%s", cfg.Bucket, cfg.RegionEndpoint())
}

// RegionEndpoint 返回可向 OSS SDK 传入的区域端点。
func (cfg Config) RegionEndpoint() string {
	return "oss-" + strings.TrimPrefix(cfg.Region, "oss-") + ".aliyuncs.com"
}

// PublicURL 返回供客户端读取的 OSS 访问前缀。
func (cfg Config) PublicURL() string {
	if endpoint := strings.TrimSpace(cfg.Endpoint); endpoint != "" {
		return endpoint
	}
	return cfg.OriginURL()
}

// ObjectPrefix 按服务名生成上传目录前缀，格式 "<service>/"，如 "task/"。
// 不同服务使用不同目录，避免互相覆盖。
func ObjectPrefix(service string) string {
	name := strings.ToLower(strings.TrimSpace(service))
	if name == "" {
		name = "common"
	}
	// 只保留字母数字和连字符，避免注入非法对象键。
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	name = b.String()
	if name == "" {
		name = "common"
	}
	return name + "/"
}
