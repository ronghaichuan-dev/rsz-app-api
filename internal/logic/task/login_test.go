package task

import (
	"context"
	"testing"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/consts"
)

// TestLoginRejectsMissingDevice 验证游客登录缺少设备编号时返回参数错误。
func TestLoginRejectsMissingDevice(t *testing.T) {
	s := New()
	ctx := context.Background()
	_, err := s.Login(ctx, v1.UserLoginReq{LoginType: consts.TaskAccountGuest})
	if err == nil {
		t.Fatal("guest login without deviceId should fail")
	}
}

// TestLoginRejectsUnsupportedType 验证不支持的登录方式返回参数错误。
func TestLoginRejectsUnsupportedType(t *testing.T) {
	s := New()
	ctx := context.Background()
	_, err := s.Login(ctx, v1.UserLoginReq{LoginType: "unknown", DeviceId: "device-1"})
	if err == nil {
		t.Fatal("unsupported login type should fail")
	}
}
