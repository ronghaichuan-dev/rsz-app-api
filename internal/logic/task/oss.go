package task

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "rslytics-app-api/internal/api/task/v1"
	commonoss "rslytics-app-api/internal/common/oss"
	"rslytics-app-api/internal/service"
)

// GetStsToken 获取 OSS 上传临时凭证。
// 签发逻辑在公共业务逻辑层 service.Common().IssueStsToken，上传目录按服务名隔离为 task/。
func (s *sTask) GetStsToken(ctx context.Context, _ v1.StsTokenReq) (*v1.StsTokenOutput, error) {
	cfg := commonoss.Config{
		Region:          g.Cfg().MustGet(ctx, "oss.region", "").String(),
		Bucket:          g.Cfg().MustGet(ctx, "oss.bucket", "").String(),
		Endpoint:        g.Cfg().MustGet(ctx, "oss.endpoint", "").String(),
		StsEndpoint:     g.Cfg().MustGet(ctx, "oss.stsEndpoint", "").String(),
		RoleArn:         g.Cfg().MustGet(ctx, "oss.roleArn", "").String(),
		AccessKeyId:     g.Cfg().MustGet(ctx, "oss.accessKeyId", "").String(),
		AccessKeySecret: g.Cfg().MustGet(ctx, "oss.accessKeySecret", "").String(),
		Service:         "task",
		DurationSeconds: g.Cfg().MustGet(ctx, "oss.tokenDuration", commonoss.DefaultDurationSeconds).Int(),
		MaxObjectSize:   maxUploadFileSize,
	}
	token, err := service.Common().IssueStsToken(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &v1.StsTokenOutput{
		AccessKeyId:     token.AccessKeyId,
		AccessKeySecret: token.AccessKeySecret,
		SecurityToken:   token.SecurityToken,
		Bucket:          token.Bucket,
		Endpoint:        token.Endpoint,
		Region:          token.Region,
		ObjectPrefix:    token.ObjectPrefix,
		Expiration:      token.Expiration,
		DurationSeconds: token.DurationSeconds,
	}, nil
}
