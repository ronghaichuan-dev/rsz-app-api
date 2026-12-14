package task

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/guid"
)

// TestTaskRoutesRegistered 验证任务和奖励的全部路由均已注册，
// 包括管理员删除任务与编辑奖励。
func TestTaskRoutesRegistered(t *testing.T) {
	s := g.Server(guid.S())
	s.SetPort(0)
	s.SetDumpRouterMap(false)
	Register(context.Background(), s.Group(""))
	s.Start()
	defer s.Shutdown()

	registered := map[string]bool{}
	for _, route := range s.GetRoutes() {
		registered[strings.ToUpper(route.Method)+" "+route.Route] = true
	}
	want := []string{
		"POST /v1/tasks",
		"GET /v1/tasks/{taskId}",
		"PUT /v1/tasks/{taskId}",
		"DELETE /v1/tasks/{taskId}",
		"POST /v1/rewards",
		"GET /v1/rewards",
		"PUT /v1/rewards/{rewardId}",
		"DELETE /v1/rewards/{rewardId}",
		"POST /v1/rewards/{rewardId}/redeem",
		"PUT /v1/devices/notification",
		"DELETE /v1/devices/notification/{deviceId}",
	}
	for _, route := range want {
		if !registered[route] {
			t.Errorf("路由未注册: %s", route)
		}
	}
}
