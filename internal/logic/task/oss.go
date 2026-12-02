package task

import (
	"context"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/service"
)

// GetStsToken 获取 OSS 上传临时凭证。
// 签发逻辑在公共业务逻辑层 service.Common().IssueStsToken，上传目录按服务名隔离为 task/。
func (s *sTask) GetStsToken(ctx context.Context, _ v1.StsTokenReq) (*v1.StsTokenOutput, error) {
	token, err := service.Common().IssueStsToken(ctx, ossConfig(ctx))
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
