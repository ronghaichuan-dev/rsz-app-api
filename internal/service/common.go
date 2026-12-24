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
	commonupload "rslytics-app-api/internal/common/upload"
)

type (
	ICommon interface {
		// Login 根据登录方式完成通用登录，并把用户、授权身份和 token 持久化到调用方数据库。
		Login(ctx context.Context, cfg commonlogin.Config, in commonlogin.Input, opts ...commonlogin.Option) (*commonlogin.Output, error)
		// LoginGuest 创建或复用同设备游客账号，并允许调用方在同一事务内追加业务处理。
		LoginGuest(ctx context.Context, cfg commonlogin.Config, in commonlogin.Input, opts ...commonlogin.Option) (*commonlogin.Output, error)
		// PutObject 把文件流上传到 OSS，objectKey 由调用方生成（建议以 ObjectPrefix(service) 开头）。
		// 使用长期 AK 在服务端直传，适用于后端代理上传场景。
		PutObject(ctx context.Context, cfg commonoss.Config, objectKey string, reader io.Reader, size int64, contentType string) error
		// DeleteStoredObject 删除 OSS 源文件，以及已启用或暂停版本控制的桶内该键的所有版本。
		DeleteStoredObject(ctx context.Context, cfg commonoss.Config, objectKey string) error
		// StoreFile 按配置的 provider 保存文件，返回可访问的 URL。
		// objectKey 由调用方生成（建议以 commonoss.ObjectPrefix(service) 开头），两种存储方式共用同一键。
		StoreFile(ctx context.Context, cfg commonupload.Config, objectKey string, reader io.Reader, size int64, contentType string) (string, error)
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
