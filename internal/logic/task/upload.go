package task

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

const maxUploadFileSize = 10 * 1024 * 1024 // 10MB

// checkMemberAccess 校验关联成员必须属于当前用户已选择的圈子。
func checkMemberAccess(ctx context.Context, userId, memberId uint64) error {
	if memberId == 0 {
		return nil
	}
	count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
		LeftJoin(consts.TaskCircleSelectionTable+" s", "s.circle_id = m.circle_id").
		Where("m.id", memberId).
		Where("m.status", 1).
		Where("s.user_id", userId).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return gerror.NewCode(gcode.CodeNotAuthorized, "member is not in your current circle")
	}
	return nil
}

// checkUploadQuota 校验用户当日上传次数是否超限（按 UTC 自然日统计已登记文件数）。
func checkUploadQuota(ctx context.Context, userId uint64) error {
	quota := utils.GetUploadQuotaConfig(ctx)
	if !quota.Enabled || quota.Max <= 0 {
		return nil
	}
	now := utils.NowUTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()
	dayEnd := dayStart + 24*60*60
	count, err := utils.TaskDB(ctx).Model(consts.TaskUploadFileTable).Ctx(ctx).
		Where("uploader_user_id", userId).
		WhereGTE("created_at", dayStart).
		WhereLT("created_at", dayEnd).Count()
	if err != nil {
		return err
	}
	if uploadQuotaExceeded(int(count), quota.Max) {
		return gerror.NewCode(gcode.CodeInvalidParameter, "daily upload limit exceeded")
	}
	return nil
}

// saveUploadRecord 登记上传文件元数据，返回文件编号。
func saveUploadRecord(ctx context.Context, tx gdb.TX, userId, memberId uint64, usageType, fileUrl, fileName, contentType string, fileSize uint64, location uploadLocation) (uint64, error) {
	data := gdb.Map{
		"uploader_user_id": userId,
		"member_id":        memberId,
		"usage_type":       usageType,
		"file_url":         fileUrl,
		"file_name":        fileName,
		"content_type":     contentType,
		"file_size":        fileSize,
	}
	if location.objectKey != "" {
		data["storage_provider"] = location.provider
		data["storage_location"] = location.storage
		data["object_key"] = location.objectKey
		data["cleanup_status"] = consts.TaskUploadStaging
		data["cleanup_after"] = utils.NowUnix() + uploadStagingSeconds
	}
	id, err := tx.Model(consts.TaskUploadFileTable).Ctx(ctx).Data(data).InsertAndGetId()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}

// RegisterFile 登记客户端已直传到对象存储的文件元数据。
// 后端只存元数据，不承载文件二进制流量；归属上传者本人，可选关联其所在圈子的成员。
func (s *sTask) RegisterFile(ctx context.Context, in v1.FileRegisterReq) (*v1.FileRegisterOutput, error) {
	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, err
	}
	if err = validateUploadFile(in); err != nil {
		return nil, err
	}
	if err = checkMemberAccess(ctx, userId, in.MemberId); err != nil {
		return nil, err
	}
	if err = checkUploadQuota(ctx, userId); err != nil {
		return nil, err
	}
	var out *v1.FileRegisterOutput
	err = utils.TaskDB(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := lockActiveAccount(ctx, tx, userId); err != nil {
			return err
		}
		fileURL := strings.TrimSpace(in.FileUrl)
		usage := strings.TrimSpace(in.UsageType)
		asset, err := lockUploadURL(ctx, tx, fileURL)
		if err != nil {
			return err
		}
		if !asset.IsEmpty() {
			if asset["uploader_user_id"].Uint64() != userId || asset["usage_type"].String() != usage || asset["member_id"].Uint64() != in.MemberId {
				return gerror.NewCode(gcode.CodeNotAuthorized, "photo asset does not belong to this member")
			}
			out = &v1.FileRegisterOutput{FileId: asset["id"].String()}
			return nil
		}
		id, err := saveUploadRecord(ctx, tx, userId, in.MemberId, usage, fileURL,
			strings.TrimSpace(in.FileName), strings.TrimSpace(in.ContentType), in.FileSize, uploadLocation{})
		if err == nil {
			out = &v1.FileRegisterOutput{FileId: utils.Uint64String(id)}
		}
		return err
	})
	return out, err
}

// uploadQuotaExceeded 判断当日上传数是否已达上限；max<=0 表示不限制。
func uploadQuotaExceeded(count, max int) bool {
	if max <= 0 {
		return false
	}
	return count >= max
}

// resolveUploadedFileUrl 把文件编号解析为真实 URL；编号不存在时返回原值，
// 兼容历史数据中直接保存 URL 的记录。
func resolveUploadedFileUrl(ctx context.Context, fileId string) string {
	fileId = strings.TrimSpace(fileId)
	if fileId == "" {
		return ""
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskUploadFileTable).Ctx(ctx).
		Where("id", fileId).Fields("file_url").One()
	if err != nil || record.IsEmpty() {
		return fileId // 历史数据：直接存的是 URL
	}
	return record["file_url"].String()
}

// validatePhotoAsset 校验照片凭证文件存在、用途正确且归属当前用户或其关联成员。
// 补充持锁校验历史 URL，防止事务提交时正在删除同一张图片。
func validatePhotoAsset(ctx context.Context, tx gdb.TX, fileId string, userId, memberId uint64, usageType string) (string, error) {
	fileId = strings.TrimSpace(fileId)
	if fileId == "" {
		return "", nil
	}
	id, parseErr := strconv.ParseUint(fileId, 10, 64)
	if parseErr != nil || id == 0 {
		return checkImageURL(ctx, tx, fileId)
	}
	record, err := tx.Model(consts.TaskUploadFileTable).Ctx(ctx).
		Where("id", id).Fields("uploader_user_id,member_id,usage_type,cleanup_status,object_key,file_url").LockUpdate().One()
	if err != nil {
		return "", err
	}
	if record.IsEmpty() || !uploadCanBeReferenced(record["cleanup_status"].Int()) || record["usage_type"].String() != usageType {
		return "", gerror.NewCode(gcode.CodeInvalidParameter, "photo asset not found")
	}
	owner := record["uploader_user_id"].Uint64()
	boundMember := record["member_id"].Uint64()
	if owner != userId && (memberId == 0 || boundMember != memberId) {
		return "", gerror.NewCode(gcode.CodeNotAuthorized, "photo asset does not belong to this member")
	}
	if record["object_key"].String() == "" {
		_, err = lockUploadURL(ctx, tx, record["file_url"].String())
		if err != nil {
			return "", err
		}
	}
	return strconv.FormatUint(id, 10), nil
}

// validateUploadFile 做基础校验：URL 合法、图片类型白名单、大小上限。
func validateUploadFile(in v1.FileRegisterReq) error {
	fileUrl := strings.TrimSpace(in.FileUrl)
	parsed, err := url.Parse(fileUrl)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return gerror.NewCode(gcode.CodeInvalidParameter, "invalid file url")
	}
	contentType := strings.ToLower(strings.TrimSpace(in.ContentType))
	switch contentType {
	case "image/jpeg", "image/png", "image/webp", "image/heic", "image/heif":
	default:
		return gerror.NewCode(gcode.CodeInvalidParameter, "unsupported file type")
	}
	if in.FileSize == 0 || in.FileSize > maxUploadFileSize {
		return gerror.NewCode(gcode.CodeInvalidParameter, consts.TaskUploadSizeExceeded)
	}
	return nil
}
