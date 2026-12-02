package common

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/sts-20150401/v2/client"
	"github.com/alibabacloud-go/tea/dara"
	alioss "github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	commonoss "rslytics-app-api/internal/common/oss"
)

// stsPolicy 是下发的内联权限策略，限制只能向指定前缀上传且不超过大小上限。
type stsPolicy struct {
	Version   string               `json:"Version"`
	Statement []stsPolicyStatement `json:"Statement"`
}

type stsPolicyStatement struct {
	Effect    string             `json:"Effect"`
	Action    []string           `json:"Action"`
	Resource  []string           `json:"Resource"`
	Condition stsPolicyCondition `json:"Condition"`
}

type stsPolicyCondition struct {
	NumericLessEqual map[string]any `json:"NumericLessEqual,omitempty"`
}

// IssueStsToken 签发 OSS 上传临时凭证。
// 各微服务从自己的配置构造 Config 并传入 Service 名，上传目录按服务名隔离。
func (s *sCommon) IssueStsToken(ctx context.Context, cfg commonoss.Config) (*commonoss.Token, error) {
	if cfg.Region == "" || cfg.Bucket == "" || cfg.RoleArn == "" || cfg.AccessKeyId == "" || cfg.AccessKeySecret == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidOperation, "OSS is not configured")
	}

	prefix := commonoss.ObjectPrefix(cfg.Service)
	duration := cfg.DurationSeconds
	if duration <= 0 {
		duration = commonoss.DefaultDurationSeconds
	}
	if duration > commonoss.MaxDurationSeconds {
		duration = commonoss.MaxDurationSeconds
	}
	maxSize := cfg.MaxObjectSize
	if maxSize <= 0 {
		maxSize = commonoss.DefaultMaxObjectSize
	}

	// 权限限定到 <bucket>/<service>/*，防止临时凭证写到其他服务或路径。
	policy := stsPolicy{
		Version: "1",
		Statement: []stsPolicyStatement{{
			Effect:   "Allow",
			Action:   []string{"oss:PutObject"},
			Resource: []string{fmt.Sprintf("acs:oss:::%s/%s*", cfg.Bucket, prefix)},
			Condition: stsPolicyCondition{
				NumericLessEqual: map[string]any{"oss:ContentLength": maxSize},
			},
		}},
	}
	policyJson, err := json.Marshal(policy)
	if err != nil {
		return nil, err
	}
	policyText := string(policyJson)

	stsEndpoint := strings.TrimSpace(cfg.StsEndpoint)
	if stsEndpoint == "" {
		stsEndpoint = fmt.Sprintf("sts.%s.aliyuncs.com", cfg.Region)
	}
	openCfg := &openapiutil.Config{
		AccessKeyId:     &cfg.AccessKeyId,
		AccessKeySecret: &cfg.AccessKeySecret,
		RegionId:        &cfg.Region,
		Endpoint:        &stsEndpoint,
	}
	stsClient, err := client.NewClient(openCfg)
	if err != nil {
		return nil, err
	}
	sessionName := fmt.Sprintf("%s-upload-%d", cfg.Service, time.Now().Unix())
	req := &client.AssumeRoleRequest{
		RoleArn:         &cfg.RoleArn,
		RoleSessionName: &sessionName,
		Policy:          &policyText,
		DurationSeconds: int64Ptr(int64(duration)),
	}
	resp, err := stsClient.AssumeRoleWithOptions(req, &dara.RuntimeOptions{})
	if err != nil {
		return nil, err
	}
	creds := resp.Body.Credentials
	if creds == nil || creds.AccessKeyId == nil || creds.AccessKeySecret == nil || creds.SecurityToken == nil {
		return nil, gerror.NewCode(gcode.CodeInternalError, "STS returned empty credentials")
	}

	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.%s.aliyuncs.com", cfg.Bucket, cfg.Region)
	}
	return &commonoss.Token{
		AccessKeyId:     *creds.AccessKeyId,
		AccessKeySecret: *creds.AccessKeySecret,
		SecurityToken:   *creds.SecurityToken,
		Bucket:          cfg.Bucket,
		Endpoint:        endpoint,
		Region:          cfg.Region,
		ObjectPrefix:    prefix,
		Expiration:      strValue(creds.Expiration),
		DurationSeconds: duration,
	}, nil
}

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

// strValue 安全取字符串指针值。
func strValue(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func int64Ptr(v int64) *int64 { return &v }
