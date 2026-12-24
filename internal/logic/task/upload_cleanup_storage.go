package task

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	cdn "github.com/alibabacloud-go/cdn-20180510/v10/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/models"
	"github.com/gogf/gf/v2/database/gdb"

	commonupload "rslytics-app-api/internal/common/upload"
	"rslytics-app-api/internal/service"
)

// deleteImageSource 仅删除数据库已确认且与当前服务配置匹配的存储位置。
func deleteImageSource(ctx context.Context, cfg commonupload.Config, asset gdb.Record) error {
	key := asset["object_key"].String()
	if key == "" || uploadKeyFromPath(key) != key {
		return errors.New("图片对象键未核验")
	}
	location := asset["storage_location"].String()
	switch asset["storage_provider"].String() {
	case commonupload.ProviderLocal:
		rootPath, err := filepath.Abs(cfg.LocalDir)
		if err != nil || cfg.LocalDir == "" || rootPath != location {
			return errors.New("图片本地存储目录与配置不匹配")
		}
		root, err := os.OpenRoot(rootPath)
		if err != nil {
			return err
		}
		defer root.Close()
		err = root.Remove(filepath.FromSlash(key))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	case commonupload.ProviderOSS:
		if location == "" || location != cfg.OSS.OriginURL() {
			return errors.New("图片 OSS 桶或区域与配置不匹配")
		}
		return service.Common().DeleteStoredObject(ctx, cfg.OSS, key)
	default:
		return errors.New("图片存储方式未核验")
	}
}

// purgeImageCDN 按已配置的阿里云 CDN 前缀提交刷新，并在下一轮确认各地址的刷新结果。
func purgeImageCDN(ctx context.Context, key, refreshID string) (string, bool, error) {
	prefixes := cleanupCDNPrefixes(ctx)
	if len(prefixes) == 0 {
		if refreshID != "" {
			return refreshID, false, errors.New("图片缓存清理任务缺少 CDN 配置")
		}
		return "", true, nil
	}
	if err := ctx.Err(); err != nil {
		return refreshID, false, err
	}
	addresses := make([]string, 0, len(prefixes))
	for _, prefix := range prefixes {
		address, err := url.Parse(commonupload.FileURL(prefix, key))
		if err != nil || (address.Scheme != "https" && address.Scheme != "http") ||
			address.Hostname() == "" || address.User != nil || address.RawQuery != "" || address.Fragment != "" {
			return refreshID, false, errors.New("图片 CDN 地址前缀无效")
		}
		addresses = append(addresses, uploadURLWithoutParameters(address))
	}
	slices.Sort(addresses)
	addresses = slices.Compact(addresses)
	if len(addresses) > 10 {
		return refreshID, false, errors.New("图片 CDN 地址前缀超过十个")
	}
	credentials := uploadConfig(ctx).OSS
	if credentials.AccessKeyId == "" || credentials.AccessKeySecret == "" {
		return refreshID, false, errors.New("图片 CDN 清理缺少阿里云访问凭据")
	}
	client, err := cdn.NewClient((&openapi.Config{}).
		SetAccessKeyId(credentials.AccessKeyId).SetAccessKeySecret(credentials.AccessKeySecret).
		SetEndpoint("cdn.aliyuncs.com").SetProtocol("HTTPS").SetConnectTimeout(5000).SetReadTimeout(10000))
	if err != nil {
		return refreshID, false, err
	}

	if refreshID == "" {
		response, err := client.RefreshObjectCaches((&cdn.RefreshObjectCachesRequest{}).
			SetObjectPath(strings.Join(addresses, "\n")).SetObjectType("ExQuery").SetForce(true))
		if err != nil {
			return "", false, err
		}
		if response == nil || response.Body == nil || response.Body.RefreshTaskId == nil || *response.Body.RefreshTaskId == "" {
			return "", false, errors.New("CDN 未返回缓存刷新编号")
		}
		return *response.Body.RefreshTaskId, false, nil
	}

	response, err := client.DescribeRefreshTasks((&cdn.DescribeRefreshTasksRequest{}).SetTaskId(refreshID).SetPageSize(100))
	if err != nil {
		return refreshID, false, err
	}
	if response == nil || response.Body == nil || response.Body.Tasks == nil {
		return refreshID, false, nil
	}
	observed := make(map[string]bool, len(addresses))
	for _, task := range response.Body.Tasks.CDNTask {
		if task == nil || task.Status == nil || task.ObjectPath == nil {
			continue
		}
		if *task.Status == "Failed" {
			return "", false, errors.New("CDN 缓存刷新失败")
		}
		observed[*task.ObjectPath] = *task.Status == "Complete"
	}
	for _, address := range addresses {
		if !observed[address] {
			return refreshID, false, nil
		}
	}
	return "", true, nil
}
