// Package oss 定义 OSS 上传临时凭证的通用数据结构与工具，供各微服务和公共逻辑层复用。
// 长期 AK 只保存在服务端，前端拿到的是受限的 STS 临时凭证，按服务名隔离上传目录。
package oss

import "strings"

const (
	// DefaultDurationSeconds 是默认凭证有效期（15 分钟）。
	DefaultDurationSeconds = 900
	// MaxDurationSeconds 是凭证有效期上限（1 小时）。
	MaxDurationSeconds = 3600
	// DefaultMaxObjectSize 是默认允许的单个对象大小上限（10MB）。
	DefaultMaxObjectSize = 10 * 1024 * 1024
)

// Config 是签发 STS 凭证所需的配置，由各微服务从自己的配置文件构造。
type Config struct {
	Region          string // OSS 区域，如 ap-southeast-1
	Bucket          string // 存储桶名称
	Endpoint        string // OSS 访问域名；留空时按 region/bucket 自动拼接
	StsEndpoint     string // STS 服务域名；留空时按 region 自动拼接
	RoleArn         string // 用于 AssumeRole 的 RAM 角色 ARN
	AccessKeyId     string // 具备 AssumeRole 权限的 RAM 用户 AK
	AccessKeySecret string // 对应 SK，仅后端持有
	Service         string // 服务名，用于隔离上传目录，如 task、kids
	DurationSeconds int    // 凭证有效期秒数；<=0 用默认值，超过上限则截断为上限
	MaxObjectSize   int    // 单对象大小上限字节数；<=0 用默认值
}

// Token 是签发出的临时凭证及上传所需信息，供前端直传 OSS。
type Token struct {
	AccessKeyId     string
	AccessKeySecret string
	SecurityToken   string
	Bucket          string
	Endpoint        string
	Region          string
	ObjectPrefix    string
	Expiration      string
	DurationSeconds int
}

// ObjectPrefix 按服务名生成上传目录前缀，格式 "<service>/"，如 "task/"。
// 不同服务的临时凭证只能写自己的目录，避免互相覆盖。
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
