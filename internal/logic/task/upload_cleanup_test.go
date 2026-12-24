package task

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"

	commonupload "rslytics-app-api/internal/common/upload"
)

// TestDeleteImageSourceLocal 验证删除可重试，且不会沿链接越过上传根目录。
func TestDeleteImageSourceLocal(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	const key = "task/avatar/550e8400-e29b-41d4-a716-446655440000.png"
	name := filepath.Base(key)
	if err := os.MkdirAll(filepath.Join(root, "task"), 0700); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, name)
	if err := os.WriteFile(outsideFile, []byte("用户图片"), 0600); err != nil {
		t.Fatal(err)
	}
	avatarDir := filepath.Join(root, "task", "avatar")
	if err := os.Symlink(outside, avatarDir); err != nil {
		t.Fatal(err)
	}
	asset := gdb.Record{
		"object_key":       gvar.New(key),
		"storage_provider": gvar.New(commonupload.ProviderLocal),
		"storage_location": gvar.New(root),
	}
	cfg := commonupload.Config{LocalDir: root}
	if err := deleteImageSource(t.Context(), cfg, asset); err == nil {
		t.Fatal("应拒绝通过目录链接删除根目录外的图片")
	}
	if _, err := os.Stat(outsideFile); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(avatarDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(avatarDir, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(avatarDir, name)
	if err := os.WriteFile(target, []byte("待清理图片"), 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := deleteImageSource(t.Context(), cfg, asset); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("目标图片应已删除，实际错误：%v", err)
	}
}
