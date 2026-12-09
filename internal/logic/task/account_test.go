package task

import (
	"testing"

	v1 "rslytics-app-api/internal/api/task/v1"
)

func strPtr(value string) *string {
	return &value
}

func TestBuildAccountUpdateData(t *testing.T) {
	if _, err := buildAccountUpdateData(v1.AccountUpdateReq{}); err == nil {
		t.Fatal("empty request should fail")
	}
	if _, err := buildAccountUpdateData(v1.AccountUpdateReq{DisplayName: strPtr("   ")}); err == nil {
		t.Fatal("blank displayName should fail")
	}
	data, err := buildAccountUpdateData(v1.AccountUpdateReq{DisplayName: strPtr(" 小明 "), AvatarUrl: strPtr(" https://x/a.png ")})
	if err != nil {
		t.Fatalf("partial update should pass: %v", err)
	}
	if len(data) != 2 || data["display_name"] != "小明" || data["avatar_url"] != "https://x/a.png" {
		t.Fatalf("unexpected data: %#v", data)
	}
	if _, ok := data["avatar_style"]; ok {
		t.Fatal("absent field must not be present in update data")
	}
	data, err = buildAccountUpdateData(v1.AccountUpdateReq{AvatarUrl: strPtr(""), AvatarStyle: strPtr("")})
	if err != nil {
		t.Fatalf("empty avatar should be allowed to clear: %v", err)
	}
	if data["avatar_url"] != "" || data["avatar_style"] != "" {
		t.Fatalf("expected cleared values, got %#v", data)
	}
}
