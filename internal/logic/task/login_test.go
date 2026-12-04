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

// TestLoginAcceptsAllSupportedTypes 验证四种登录方式均通过入口校验，
// 设备优先复用不会把合法登录方式误判为不支持。
func TestLoginAcceptsAllSupportedTypes(t *testing.T) {
	s := New()
	ctx := context.Background()
	for _, loginType := range []string{
		consts.TaskAccountGuest,
		consts.TaskAccountGoogle,
		consts.TaskAccountApple,
		consts.TaskAccountInvite,
	} {
		_, err := s.Login(ctx, v1.UserLoginReq{LoginType: loginType, DeviceId: ""})
		if err == nil || err.Error() != "deviceId is required" {
			// 不依赖数据库：缺少 deviceId 时应先报参数错误，而不是 unsupported login type。
			t.Errorf("loginType=%s: expected deviceId validation, got %v", loginType, err)
		}
	}
}
