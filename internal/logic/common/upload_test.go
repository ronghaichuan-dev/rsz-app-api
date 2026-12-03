package common

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	commonupload "rslytics-app-api/internal/common/upload"
)

func TestStoreFileLocal(t *testing.T) {
	root := t.TempDir()
	s := NewCommon()
	cfg := commonupload.Config{
		Provider:       commonupload.ProviderLocal,
		LocalDir:       root,
		LocalUrlPrefix: "https://example.com/uploads",
	}
	url, err := s.StoreFile(context.Background(), cfg, "task/abc123.jpg", strings.NewReader("hello"), 5, "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if url != "https://example.com/uploads/task/abc123.jpg" {
		t.Fatalf("unexpected url: %s", url)
	}
	data, err := os.ReadFile(filepath.Join(root, "task", "abc123.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Fatalf("unexpected content: %s", data)
	}
}

func TestStoreFileLocalRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	s := NewCommon()
	cfg := commonupload.Config{
		Provider:       commonupload.ProviderLocal,
		LocalDir:       root,
		LocalUrlPrefix: "https://example.com/uploads",
	}
	for _, key := range []string{"../evil.jpg", "task/../../evil.jpg", "/absolute.jpg"} {
		_, err := s.StoreFile(context.Background(), cfg, key, strings.NewReader("x"), 1, "image/jpeg")
		if err == nil {
			t.Errorf("key %q should be rejected", key)
			continue
		}
		if gerror.Code(err).Code() != gcode.CodeInvalidParameter.Code() {
			t.Errorf("key %q: unexpected code %v", key, gerror.Code(err))
		}
	}
}

func TestStoreFileLocalMissingConfig(t *testing.T) {
	s := NewCommon()
	cfg := commonupload.Config{Provider: commonupload.ProviderLocal, LocalDir: "", LocalUrlPrefix: ""}
	_, err := s.StoreFile(context.Background(), cfg, "task/a.jpg", strings.NewReader("x"), 1, "image/jpeg")
	if err == nil || gerror.Code(err).Code() != gcode.CodeInvalidOperation.Code() {
		t.Fatalf("expected CodeInvalidOperation, got %v", err)
	}
}
