package task

import (
	"mime"
	"path/filepath"
	"strings"
	"testing"
)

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
