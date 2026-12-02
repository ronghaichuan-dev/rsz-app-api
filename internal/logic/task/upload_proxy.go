package task

import (
	"context"
	"fmt"
	"mime"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	v1 "rslytics-app-api/internal/api/task/v1"
	commonoss "rslytics-app-api/internal/common/oss"
	"rslytics-app-api/internal/service"
	"rslytics-app-api/internal/utils"
)

// UploadFile 后端代理上传图片到 OSS。
// 前端把文件以 multipart/form-data 提交到本接口，后端转存 OSS 并登记元数据，返回可用于 photoAssetId 的 fileId。
func (s *sTask) UploadFile(ctx context.Context, in v1.FileUploadReq) (*v1.FileUploadOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if in.File == nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "file is required")
	}

	// 校验用途、成员归属和当日上传次数。
	usageType := strings.TrimSpace(in.UsageType)
	switch usageType {
	case "avatar", "task_photo", "reward":
	default:
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid usage type")
	}
	if err = checkMemberAccess(ctx, userId, in.MemberId); err != nil {
		return nil, err
	}
	if err = checkUploadQuota(ctx, userId); err != nil {
		return nil, err
	}

	// 校验文件类型与大小。
	contentType := strings.ToLower(strings.TrimSpace(in.File.Header.Get("Content-Type")))
	if !allowedImageType(contentType) {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "unsupported file type")
	}
	size := in.File.Size
	if size <= 0 || size > maxUploadFileSize {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "file size exceeds limit")
	}

	// 生成对象键：<service>/<uuid><ext>，按服务隔离且全局唯一。
	ext := imageExtension(contentType, in.File.Filename)
	objectKey := commonoss.ObjectPrefix("task") + uuid.NewString() + ext

	reader, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	cfg := ossConfig(ctx)
	if err = service.Common().PutObject(ctx, cfg, objectKey, reader, size, contentType); err != nil {
		return nil, err
	}

	// 拼接可访问 URL 并登记元数据。
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.%s.aliyuncs.com", cfg.Bucket, cfg.Region)
	}
	fileUrl := strings.TrimRight(endpoint, "/") + "/" + objectKey

	id, err := saveUploadRecord(ctx, userId, in.MemberId, usageType, fileUrl, in.File.Filename, contentType, uint64(size))
	if err != nil {
		return nil, err
	}
	return &v1.FileUploadOutput{FileId: utils.Uint64String(id), FileUrl: fileUrl}, nil
}

// ossConfig 从 task 服务配置构造 OSS 配置。
func ossConfig(ctx context.Context) commonoss.Config {
	return commonoss.Config{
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
}

// allowedImageType 判断是否允许的图片类型。
func allowedImageType(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/webp", "image/heic", "image/heif":
		return true
	default:
		return false
	}
}

// imageExtension 根据 Content-Type 返回带点的扩展名，无法推断时沿用原文件名扩展名。
func imageExtension(contentType, filename string) string {
	if ext, err := mime.ExtensionsByType(contentType); err == nil && len(ext) > 0 {
		return strings.ToLower(ext[0])
	}
	return strings.ToLower(filepath.Ext(filename))
}
