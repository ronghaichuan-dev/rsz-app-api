package task

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/guid"

	v1 "rslytics-app-api/internal/api/task/v1"
	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/middleware"
)

// TestTaskRoutesRegistered 验证任务、奖励、账号和设备的关键接口均已注册。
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
		"GET /v1/account",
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

// TestTaskUpdateDateBinding 验证更新任务时省略日期、提交日期和显式清除日期的参数绑定。
func TestTaskUpdateDateBinding(t *testing.T) {
	s := g.Server(guid.S())
	s.SetPort(0)
	s.SetDumpRouterMap(false)
	s.Use(middleware.TaskResponse)
	s.Group("/v1").Bind(func(_ context.Context, req *v1.TaskUpdateReq) (*v1.TaskUpdateReq, error) {
		return req, nil
	})
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Shutdown()

	for _, tc := range []struct {
		body string
		want string
	}{
		{`{"title":"测试"}`, `"endDate":null`},
		{`{"title":"测试","endDate":"2026-12-27"}`, `"endDate":"2026-12-27"`},
		{`{"title":"测试","endDate":""}`, `"endDate":""`},
	} {
		req := httptest.NewRequest(http.MethodPut, "/v1/tasks/83", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		s.ServeHTTP(recorder, req)
		body := recorder.Body.String()
		if recorder.Code != http.StatusOK || !strings.Contains(body, `"code":0`) ||
			!strings.Contains(body, `"startDate":null`) || !strings.Contains(body, tc.want) {
			t.Errorf("请求 %s，期望绑定 %s，实际响应 %s", tc.body, tc.want, body)
		}
	}
}

// TestTaskWritesRequireIdempotencyHeader 验证两个写接口都要求客户端提供单个幂等请求头。
func TestTaskWritesRequireIdempotencyHeader(t *testing.T) {
	commoni18n.Init()
	s := g.Server(guid.S())
	s.SetPort(0)
	s.SetDumpRouterMap(false)
	s.Use(middleware.I18n, middleware.TaskResponse)
	Register(context.Background(), s.Group(""))
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Shutdown()

	tests := []struct {
		path string
		body string
	}{
		{"/v1/rewards/1/redeem", `{"memberId":1}`},
		{"/v1/stars/adjust", `{"memberId":1,"direction":"plus","amount":1,"reason":"测试"}`},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			key := "550e8400-e29b-41d4-a716-446655440000"
			bodyWithKey := strings.TrimSuffix(tc.body, "}") + `,"Idempotency-Key":"` + key + `"}`
			badRequests := []struct {
				body    string
				headers []string
				want    string
			}{
				{tc.body, nil, "The Idempotency-Key header is required"},
				{bodyWithKey, nil, "The Idempotency-Key header is required"},
				{tc.body, []string{key, key}, "The Idempotency-Key header must contain a single UUID"},
			}
			for _, test := range badRequests {
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(test.body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Language", "en")
				for _, value := range test.headers {
					req.Header.Add("Idempotency-Key", value)
				}
				recorder := httptest.NewRecorder()
				s.ServeHTTP(recorder, req)
				var result struct {
					Code    int    `json:"code"`
					Message string `json:"message"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if result.Code == 0 || result.Message != test.want {
					t.Fatalf("期望错误提示 %q，实际响应 %s", test.want, recorder.Body.String())
				}
			}
		})
	}
}
