package task

import (
	"context"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	commonoss "rslytics-app-api/internal/common/oss"
	commonupload "rslytics-app-api/internal/common/upload"
	"rslytics-app-api/internal/consts"
)

// 上传预留时间覆盖受限时的文件写入，超时未确认的文件由后台回收。
const uploadStagingSeconds = 5 * 60

// uploadLocation 保存服务端生成或经核验的删除定位。
type uploadLocation struct {
	provider  string
	storage   string
	objectKey string
}

// newUploadLocation 在上传前确定源站位置及公开地址。
func newUploadLocation(cfg commonupload.Config, objectKey string) (uploadLocation, string, error) {
	if cfg.Provider == commonupload.ProviderLocal {
		if cfg.LocalDir == "" || cfg.LocalUrlPrefix == "" {
			return uploadLocation{}, "", gerror.NewCode(gcode.CodeInvalidOperation, "local upload is not configured")
		}
		root, err := filepath.Abs(cfg.LocalDir)
		if err != nil {
			return uploadLocation{}, "", err
		}
		location := uploadLocation{provider: commonupload.ProviderLocal, storage: root, objectKey: objectKey}
		return location, commonupload.FileURL(cfg.LocalUrlPrefix, objectKey), nil
	}
	if cfg.OSS.OriginURL() == "" || cfg.OSS.AccessKeyId == "" || cfg.OSS.AccessKeySecret == "" {
		return uploadLocation{}, "", gerror.NewCode(gcode.CodeInvalidOperation, "OSS is not configured")
	}
	location := uploadLocation{provider: commonupload.ProviderOSS, storage: cfg.OSS.OriginURL(), objectKey: objectKey}
	return location, commonupload.FileURL(cfg.OSS.PublicURL(), objectKey), nil
}

// uploadKeyFromPath 从路径末尾提取本服务生成的图片键，只接受三个已知用途和规范 UUID。
func uploadKeyFromPath(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) < 3 {
		return ""
	}
	last := parts[len(parts)-3:]
	if last[0]+"/" != commonoss.ObjectPrefix("task") {
		return ""
	}
	switch last[1] {
	case consts.TaskUploadUsageAvatar, consts.TaskUploadUsageTaskPhoto, consts.TaskUploadUsageReward:
	default:
		return ""
	}
	name, ext, ok := strings.Cut(last[2], ".")
	if !ok || ext == "" || strings.ContainsAny(ext, ".\\%?#") || len(ext) > 10 {
		return ""
	}
	id, err := uuid.Parse(name)
	if err != nil || id.String() != name {
		return ""
	}
	return strings.Join(last, "/")
}

// uploadCanBeReferenced 判断文件是否可以继续被业务记录引用。
func uploadCanBeReferenced(status int) bool {
	return status == consts.TaskUploadAvailable || status == consts.TaskUploadCleanupPending
}

// uploadURLWithoutParameters 返回用于匹配存储源的规范地址。
func uploadURLWithoutParameters(parsed *url.URL) string {
	return (&url.URL{
		Scheme: strings.ToLower(parsed.Scheme),
		Host:   strings.ToLower(parsed.Host),
		Path:   parsed.Path,
	}).String()
}

// cleanupCDNPrefixes 返回配置的 CDN 访问前缀，供引用识别和清理共用。
func cleanupCDNPrefixes(ctx context.Context) []string {
	return g.Cfg().MustGet(ctx, "upload.cleanup.cdnURLPrefixes").Strings()
}

// uploadReferenceURLs 列出同一个受管对象的可信访问地址。
func uploadReferenceURLs(ctx context.Context, asset gdb.Record) []string {
	var addresses []string
	fileURL, err := url.Parse(asset["file_url"].String())
	if err == nil && fileURL.User == nil && fileURL.Path != "" {
		addresses = append(addresses, uploadURLWithoutParameters(fileURL))
	}
	key := asset["object_key"].String()
	cfg := uploadConfig(ctx)
	prefixes := cleanupCDNPrefixes(ctx)
	switch asset["storage_provider"].String() {
	case commonupload.ProviderOSS:
		prefixes = append(prefixes, asset["storage_location"].String())
		if cfg.OSS.OriginURL() == asset["storage_location"].String() {
			prefixes = append(prefixes, cfg.OSS.PublicURL())
		}
	case commonupload.ProviderLocal:
		root, err := filepath.Abs(cfg.LocalDir)
		if err == nil && root == asset["storage_location"].String() {
			prefixes = append(prefixes, cfg.LocalUrlPrefix)
		}
		// 同时兼容本地静态入口的相对地址。
		if fileURL != nil && fileURL.Path != "" {
			addresses = append(addresses, (&url.URL{Path: fileURL.Path}).String())
		}
	}
	for _, prefix := range prefixes {
		if prefix == "" {
			continue
		}
		address, err := url.Parse(commonupload.FileURL(prefix, key))
		if err == nil && address.User == nil && address.Path != "" {
			addresses = append(addresses, uploadURLWithoutParameters(address))
		}
	}
	slices.Sort(addresses)
	return slices.Compact(addresses)
}

// lockUploadURL 锁定匹配可信存储地址的受管图片，保证新增引用与后台领取互斥。
func lockUploadURL(ctx context.Context, tx gdb.TX, rawURL string) (gdb.Record, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.User != nil {
		return nil, nil
	}
	key := uploadKeyFromPath(parsed.Path)
	if key == "" {
		return nil, nil
	}
	asset, err := tx.Model(consts.TaskUploadFileTable).Ctx(ctx).Where("object_key", key).
		Fields("id,uploader_user_id,member_id,usage_type,file_url,object_key,storage_provider,storage_location,cleanup_status").
		LockUpdate().One()
	if err != nil || asset.IsEmpty() {
		return asset, err
	}
	if !slices.Contains(uploadReferenceURLs(ctx, asset), uploadURLWithoutParameters(parsed)) {
		return nil, nil
	}
	if !uploadCanBeReferenced(asset["cleanup_status"].Int()) {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "photo asset not found")
	}
	return asset, nil
}

// checkImageURL 规范化受管图片引用，保留对显示有意义的参数和片段。
func checkImageURL(ctx context.Context, tx gdb.TX, rawURL string) (string, error) {
	asset, err := lockUploadURL(ctx, tx, rawURL)
	if err != nil || asset.IsEmpty() {
		return rawURL, err
	}
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", err
	}
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.RawPath = ""
	return parsed.String(), nil
}

// schedulePreviousAvatar 把账号自己上传的旧头像加入持久化清理队列。
func schedulePreviousAvatar(ctx context.Context, tx gdb.TX, userId uint64, previous string, now int64) error {
	parsed, err := url.Parse(previous)
	if err != nil || parsed.User != nil {
		return nil
	}
	key := uploadKeyFromPath(parsed.Path)
	if key == "" {
		return nil
	}
	asset, err := tx.Model(consts.TaskUploadFileTable).Ctx(ctx).Where("object_key", key).
		Where("uploader_user_id", userId).Where("usage_type", consts.TaskUploadUsageAvatar).
		Fields("id,file_url,object_key,storage_provider,storage_location").One()
	if err != nil || asset.IsEmpty() || !slices.Contains(uploadReferenceURLs(ctx, asset), uploadURLWithoutParameters(parsed)) {
		return err
	}
	_, err = tx.Model(consts.TaskUploadFileTable).Ctx(ctx).Where("id", asset["id"]).
		WhereIn("cleanup_status", []int{consts.TaskUploadAvailable, consts.TaskUploadCleanupPending}).
		Data(gdb.Map{"cleanup_status": consts.TaskUploadCleanupPending, "cleanup_after": now}).Update()
	return err
}
