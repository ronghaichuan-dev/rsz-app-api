package task

import (
	"context"
	"mime"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	v1 "rslytics-app-api/internal/api/task/v1"
	commonoss "rslytics-app-api/internal/common/oss"
	commonupload "rslytics-app-api/internal/common/upload"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/service"
	"rslytics-app-api/internal/utils"
)

// UploadFile 后端代理上传图片。
// 前端把文件以 multipart/form-data 提交到本接口，后端按 upload.provider 配置转存到 OSS 或本地目录，
// 并登记元数据，返回可用于 photoAssetId 的 fileId 和可访问 URL。
func (s *sTask) UploadFile(ctx context.Context, in v1.FileUploadReq) (*v1.FileUploadOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if in.File == nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "file is required")
	}
	size := in.File.Size
	if size > maxUploadFileSize {
		return nil, gerror.NewCode(gcode.CodeInvalidRequest, consts.TaskUploadSizeExceeded)
	}

	// 校验用途、成员归属和当日上传次数。
	usageType := strings.TrimSpace(in.UsageType)
	switch usageType {
	case consts.TaskUploadUsageAvatar, consts.TaskUploadUsageTaskPhoto, consts.TaskUploadUsageReward:
	default:
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "invalid usage type")
	}
	if err = checkMemberAccess(ctx, userId, in.MemberId); err != nil {
		return nil, err
	}
	if err = checkUploadQuota(ctx, userId); err != nil {
		return nil, err
	}

	// 校验文件类型并拒绝空文件。
	contentType := strings.ToLower(strings.TrimSpace(in.File.Header.Get("Content-Type")))
	if !allowedImageType(contentType) {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "unsupported file type")
	}
	if size <= 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, consts.TaskUploadSizeExceeded)
	}

	// 生成对象键：<service>/<usageType>/<uuid><ext>，按服务和用途分层，全局唯一。
	objectKey := buildUploadObjectKey(usageType, contentType)

	reader, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	cfg := uploadConfig(ctx)
	location, fileUrl, err := newUploadLocation(cfg, objectKey)
	if err != nil {
		return nil, err
	}
	// 先提交上传登记，崩溃或注销导致上传未完成时，后台仍能定位可能已写入的源文件。
	var id uint64
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := lockActiveAccount(ctx, tx, userId); err != nil {
			return err
		}
		id, err = saveUploadRecord(ctx, tx, userId, in.MemberId, usageType, fileUrl, in.File.Filename, contentType, uint64(size), location)
		return err
	})
	if err != nil {
		return nil, err
	}
	writeCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if _, err = service.Common().StoreFile(writeCtx, cfg, objectKey, reader, size, contentType); err != nil {
		return nil, err
	}
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := lockActiveAccount(ctx, tx, userId); err != nil {
			return err
		}
		result, err := tx.Model(consts.TaskUploadFileTable).Ctx(ctx).Where("id", id).
			Where("cleanup_status", consts.TaskUploadStaging).
			WhereGT("cleanup_after", utils.NowUnix()).
			Data(gdb.Map{"cleanup_status": consts.TaskUploadAvailable, "cleanup_after": 0}).Update()
		if err != nil {
			return err
		}
		if rows, err := result.RowsAffected(); err != nil || rows == 0 {
			if err != nil {
				return err
			}
			return gerror.NewCode(gcode.CodeInvalidOperation, "photo asset not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v1.FileUploadOutput{FileId: utils.Uint64String(id), FileUrl: fileUrl}, nil
}

// buildUploadObjectKey 生成对象键：<service>/<usageType>/<uuid><ext>。
// usageType 已经过白名单校验，仅含安全字符，可直接作为目录名。
func buildUploadObjectKey(usageType, contentType string) string {
	ext := imageExtension(contentType)
	return commonoss.ObjectPrefix("task") + usageType + "/" + uuid.NewString() + ext
}

// uploadConfig 从 task 服务配置构造统一上传配置。
func uploadConfig(ctx context.Context) commonupload.Config {
	provider := strings.ToLower(strings.TrimSpace(g.Cfg().MustGet(ctx, "upload.provider", commonupload.ProviderOSS).String()))
	if provider != commonupload.ProviderLocal {
		provider = commonupload.ProviderOSS
	}
	return commonupload.Config{
		Provider: provider,
		OSS: commonoss.Config{
			Region:          g.Cfg().MustGet(ctx, "oss.region", "").String(),
			Bucket:          g.Cfg().MustGet(ctx, "oss.bucket", "").String(),
			Endpoint:        g.Cfg().MustGet(ctx, "oss.endpoint", "").String(),
			AccessKeyId:     g.Cfg().MustGet(ctx, "oss.accessKeyId", "").String(),
			AccessKeySecret: g.Cfg().MustGet(ctx, "oss.accessKeySecret", "").String(),
			Service:         "task",
			MaxObjectSize:   maxUploadFileSize,
		},
		LocalDir:       strings.TrimSpace(g.Cfg().MustGet(ctx, "upload.local.dir", "").String()),
		LocalUrlPrefix: strings.TrimSpace(g.Cfg().MustGet(ctx, "upload.local.urlPrefix", "").String()),
		MaxObjectSize:  maxUploadFileSize,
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

// imageExtension 根据已验证的图片类型生成扩展名，兼容未安装 HEIC/HEIF 类型表的环境。
func imageExtension(contentType string) string {
	if ext, err := mime.ExtensionsByType(contentType); err == nil && len(ext) > 0 {
		return strings.ToLower(ext[0])
	}
	return "." + strings.TrimPrefix(contentType, "image/")
}
