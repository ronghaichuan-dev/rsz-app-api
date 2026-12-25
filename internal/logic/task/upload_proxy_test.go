package task

import (
	"context"
	"mime"
	"mime/multipart"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
)

// TestUploadFileSizeLimit 验证图片尺寸超过上限时返回统一业务错误，无需查询上传配额。
func TestUploadFileSizeLimit(t *testing.T) {
	ctx := context.WithValue(context.Background(), consts.CtxUserIdKey, uint64(1))
	input := v1.FileUploadReq{
		UsageType: consts.TaskUploadUsageAvatar,
		File: &ghttp.UploadFile{FileHeader: &multipart.FileHeader{
			Header: map[string][]string{"Content-Type": {"image/jpeg"}},
			Size:   maxUploadFileSize + 1,
		}},
	}
	output, err := (&sTask{}).UploadFile(ctx, input)
	if output != nil || gerror.Code(err) != gcode.CodeInvalidRequest || err.Error() != consts.TaskUploadSizeExceeded {
		t.Fatalf("图片超限响应不符合预期，结果 %v，错误 %v", output, err)
	}
}

// TestBuildUploadObjectKey 验证图片对象键与清理规则使用相同的命名约定。
func TestBuildUploadObjectKey(t *testing.T) {
	cases := []struct {
		usageType   string
		contentType string
	}{
		{"avatar", "image/jpeg"},
		{"task_photo", "image/png"},
		{"reward", "image/webp"},
	}
	for _, c := range cases {
		key := buildUploadObjectKey(c.usageType, c.contentType)
		if uploadKeyFromPath(key) != key {
			t.Fatalf("清理 worker 无法识别上传对象键 %q", key)
		}
		wantPrefix := "task/" + c.usageType + "/"
		if !strings.HasPrefix(key, wantPrefix) {
			t.Fatalf("key %q should start with %q", key, wantPrefix)
		}
		rest := strings.TrimPrefix(key, wantPrefix)
		parts := strings.SplitN(rest, ".", 2)
		if len(parts) != 2 || len(parts[0]) != 36 {
			t.Fatalf("key %q should be task/<usageType>/<uuid><ext>", key)
		}
		// 扩展名必须属于该 Content-Type 的合法集合。
		exts, _ := mime.ExtensionsByType(c.contentType)
		valid := false
		for _, e := range exts {
			if "."+parts[1] == e {
				valid = true
				break
			}
		}
		if !valid {
			t.Fatalf("extension %q not valid for %s (key %q)", parts[1], c.contentType, key)
		}
	}
}

// TestBuildUploadObjectKeyDirectoryDepth 验证用途目录和服务前缀。
func TestBuildUploadObjectKeyDirectoryDepth(t *testing.T) {
	key := buildUploadObjectKey("reward", "image/png")
	dir := filepath.Dir(key)
	if filepath.ToSlash(dir) != "task/reward" {
		t.Fatalf("directory should be task/reward, got %q", dir)
	}
}
