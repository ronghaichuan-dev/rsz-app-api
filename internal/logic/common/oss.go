package common

import (
	"context"
	"errors"
	"io"

	alioss "github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	commonoss "rslytics-app-api/internal/common/oss"
)

// PutObject 把文件流上传到 OSS，objectKey 由调用方生成（建议以 ObjectPrefix(service) 开头）。
// 使用长期 AK 在服务端直传，适用于后端代理上传场景。
func (s *sCommon) PutObject(ctx context.Context, cfg commonoss.Config, objectKey string, reader io.Reader, size int64, contentType string) error {
	ossClient, err := newOSSClient(cfg)
	if err != nil {
		return err
	}
	bucket, err := ossClient.Bucket(cfg.Bucket)
	if err != nil {
		return err
	}
	options := []alioss.Option{alioss.ContentType(contentType), alioss.WithContext(ctx)}
	if size > 0 {
		options = append(options, alioss.ContentLength(size))
	}
	return bucket.PutObject(objectKey, reader, options...)
}

// newOSSClient 使用源站端点连接 OSS，避免上传或删除请求经过 CDN。
func newOSSClient(cfg commonoss.Config) (*alioss.Client, error) {
	if cfg.OriginURL() == "" || cfg.AccessKeyId == "" || cfg.AccessKeySecret == "" {
		return nil, gerror.NewCode(gcode.CodeInvalidOperation, "OSS is not configured")
	}
	return alioss.New("https://"+cfg.RegionEndpoint(), cfg.AccessKeyId, cfg.AccessKeySecret, alioss.Timeout(5, 20))
}

// DeleteStoredObject 删除 OSS 源文件，以及已启用或暂停版本控制的桶内该键的所有版本。
func (s *sCommon) DeleteStoredObject(ctx context.Context, cfg commonoss.Config, objectKey string) error {
	client, err := newOSSClient(cfg)
	if err != nil {
		return err
	}
	bucket, err := client.Bucket(cfg.Bucket)
	if err != nil {
		return err
	}
	option := alioss.WithContext(ctx)
	versioning, err := client.GetBucketVersioning(cfg.Bucket, option)
	if err != nil {
		return err
	}
	if versioning.Status == "" {
		return bucket.DeleteObject(objectKey, option)
	}
	if versioning.Status != "Enabled" && versioning.Status != "Suspended" {
		return errors.New("OSS 版本控制状态无法识别")
	}
	return deleteVersionedOSSObject(ctx, bucket, objectKey)
}

// deleteVersionedOSSObject 先隐藏当前对象，再删除全部内容版本及删除标记。
func deleteVersionedOSSObject(ctx context.Context, bucket *alioss.Bucket, objectKey string) error {
	option := alioss.WithContext(ctx)
	versions, markers, current, err := listExactOSSVersions(ctx, bucket, objectKey)
	if err != nil {
		return err
	}
	// 先隐藏当前版本，以免逐个删除时让旧版本重新出现在公开链接上。
	if current {
		if err = bucket.DeleteObject(objectKey, option); err != nil {
			return err
		}
		versions, markers, _, err = listExactOSSVersions(ctx, bucket, objectKey)
		if err != nil {
			return err
		}
	}
	for _, versionID := range append(versions, markers...) {
		if versionID == "" {
			return errors.New("OSS 未返回对象版本编号")
		}
		err = bucket.DeleteObject(objectKey, option, alioss.VersionId(versionID))
		var serviceErr alioss.ServiceError
		if err != nil && !(errors.As(err, &serviceErr) && serviceErr.Code == "NoSuchVersion") {
			return err
		}
	}
	return nil
}

// listExactOSSVersions 分页读取指定键的版本及删除标记，排除前缀相同的其他对象。
func listExactOSSVersions(ctx context.Context, bucket *alioss.Bucket, key string) (versions, markers []string, current bool, err error) {
	var keyMarker, versionMarker string
	for {
		options := []alioss.Option{alioss.WithContext(ctx), alioss.Prefix(key)}
		if keyMarker != "" {
			options = append(options, alioss.KeyMarker(keyMarker), alioss.VersionIdMarker(versionMarker))
		}
		page, err := bucket.ListObjectVersions(options...)
		if err != nil {
			return nil, nil, false, err
		}
		for _, item := range page.ObjectVersions {
			if item.Key == key {
				versions = append(versions, item.VersionId)
				current = current || item.IsLatest
			}
		}
		for _, item := range page.ObjectDeleteMarkers {
			if item.Key == key {
				markers = append(markers, item.VersionId)
			}
		}
		if !page.IsTruncated || page.NextKeyMarker != key {
			return versions, markers, current, nil
		}
		if page.NextKeyMarker == keyMarker && page.NextVersionIdMarker == versionMarker {
			return nil, nil, false, errors.New("OSS 对象版本分页未前进")
		}
		keyMarker, versionMarker = page.NextKeyMarker, page.NextVersionIdMarker
	}
}
