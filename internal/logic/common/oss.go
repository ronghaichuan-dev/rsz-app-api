package common

import (
	"context"
	"fmt"
	"io"
	"strings"

	alioss "github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	commonoss "rslytics-app-api/internal/common/oss"
)

// PutObject 把文件流上传到 OSS，objectKey 由调用方生成（建议以 ObjectPrefix(service) 开头）。
// 使用长期 AK 在服务端直传，适用于后端代理上传场景。
func (s *sCommon) PutObject(ctx context.Context, cfg commonoss.Config, objectKey string, reader io.Reader, size int64, contentType string) error {
	if cfg.Region == "" || cfg.Bucket == "" || cfg.AccessKeyId == "" || cfg.AccessKeySecret == "" {
		return gerror.NewCode(gcode.CodeInvalidOperation, "OSS is not configured")
	}
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.%s.aliyuncs.com", cfg.Bucket, cfg.Region)
	}
	// 老版 OSS SDK 的 endpoint 接受带协议或不带协议的地址，这里统一去掉协议前缀。
	endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")
	ossClient, err := alioss.New(endpoint, cfg.AccessKeyId, cfg.AccessKeySecret)
	if err != nil {
		return err
	}
	bucket, err := ossClient.Bucket(cfg.Bucket)
	if err != nil {
		return err
	}
	options := []alioss.Option{alioss.ContentType(contentType)}
	if size > 0 {
		options = append(options, alioss.ContentLength(size))
	}
	return bucket.PutObject(objectKey, reader, options...)
}
