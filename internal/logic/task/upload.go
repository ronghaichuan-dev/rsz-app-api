package task

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
	"rslytics-app-api/internal/utils"
)

const maxUploadFileSize = 10 * 1024 * 1024 // 10MB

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
	if in.MemberId > 0 {
		// 关联成员必须属于当前用户已选择的圈子，防止把文件挂到他人成员上。
		count, err := utils.TaskDB(ctx).Model(consts.TaskCircleMemberTable+" m").Ctx(ctx).
			LeftJoin(consts.TaskCircleSelectionTable+" s", "s.circle_id = m.circle_id").
			Where("m.id", in.MemberId).
			Where("m.status", 1).
			Where("s.user_id", userId).Count()
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, gerror.NewCode(gcode.CodeNotAuthorized, "member is not in your current circle")
		}
	}
	id, err := utils.TaskDB(ctx).Model(consts.TaskUploadFileTable).Ctx(ctx).Data(map[string]any{
		"uploader_user_id": userId,
		"member_id":        in.MemberId,
		"usage_type":       strings.TrimSpace(in.UsageType),
		"file_url":         strings.TrimSpace(in.FileUrl),
		"file_name":        strings.TrimSpace(in.FileName),
		"content_type":     strings.TrimSpace(in.ContentType),
		"file_size":        in.FileSize,
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &v1.FileRegisterOutput{FileId: utils.Uint64String(uint64(id))}, nil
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
// 历史数据（非数字 ID）直接放行，保证向后兼容。
func validatePhotoAsset(ctx context.Context, fileId string, userId, memberId uint64, usageTypes ...string) error {
	fileId = strings.TrimSpace(fileId)
	if fileId == "" {
		return nil
	}
	id := uint64(0)
	if _, err := fmt.Sscan(fileId, &id); err != nil || id == 0 {
		return nil // 非数字：历史直接存 URL 的数据，放行
	}
	record, err := utils.TaskDB(ctx).Model(consts.TaskUploadFileTable).Ctx(ctx).
		Where("id", id).One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return gerror.NewCode(gcode.CodeInvalidParameter, "photo asset not found")
	}
	if len(usageTypes) > 0 {
		matched := false
		for _, usage := range usageTypes {
			if record["usage_type"].String() == usage {
				matched = true
				break
			}
		}
		if !matched {
			return gerror.NewCode(gcode.CodeInvalidParameter, "photo asset not found")
		}
	}
	owner := record["uploader_user_id"].Uint64()
	boundMember := record["member_id"].Uint64()
	if owner != userId && (memberId == 0 || boundMember != memberId) {
		return gerror.NewCode(gcode.CodeNotAuthorized, "photo asset does not belong to this member")
	}
	return nil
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
		return gerror.NewCode(gcode.CodeInvalidParameter, "file size exceeds limit")
	}
	return nil
}
