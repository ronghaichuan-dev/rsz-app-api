// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"io"
	commonlogin "rslytics-app-api/internal/common/login"
	commonoss "rslytics-app-api/internal/common/oss"
)

type (
	ICommon interface {
		// Login 根据登录方式完成通用登录，并把用户、授权身份和 token 持久化到调用方数据库。
		Login(ctx context.Context, cfg commonlogin.Config, in commonlogin.Input, opts ...commonlogin.Option) (*commonlogin.Output, error)
		// LoginGuest 创建或复用同设备游客账号，并允许调用方在同一事务内追加业务处理。
		LoginGuest(ctx context.Context, cfg commonlogin.Config, in commonlogin.Input, opts ...commonlogin.Option) (*commonlogin.Output, error)
		// IssueStsToken 签发 OSS 上传临时凭证，上传目录按 Config.Service 隔离。
		IssueStsToken(ctx context.Context, cfg commonoss.Config) (*commonoss.Token, error)
		// PutObject 后端代理上传文件流到 OSS，objectKey 由调用方生成。
		PutObject(ctx context.Context, cfg commonoss.Config, objectKey string, reader io.Reader, size int64, contentType string) error
	}
)

var (
	localCommon ICommon
)

func Common() ICommon {
	if localCommon == nil {
		panic("implement not found for interface ICommon, forgot register?")
	}
	return localCommon
}

func RegisterCommon(i ICommon) {
	localCommon = i
}
