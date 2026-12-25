package task

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"

	v1 "rslytics-app-api/internal/api/task/v1"
	commoni18n "rslytics-app-api/internal/common/i18n"
	"rslytics-app-api/internal/middleware"
)

// TestTaskUploadRequestBodyLimit 验证上传请求体超限时返回本地化的上传错误，其他路由仍返回 413。
func TestTaskUploadRequestBodyLimit(t *testing.T) {
	commoni18n.Init()
	s := g.Server(guid.S())
	s.SetPort(0)
	s.SetDumpRouterMap(false)
	s.SetClientMaxBodySize(1024)
	s.Use(middleware.I18n, middleware.TaskResponse)
	group := s.Group("/v1")
	group.Bind(func(_ context.Context, req *v1.FileUploadReq) (int64, error) {
		return req.File.Size, nil
	})
	group.POST("/other", func(r *ghttp.Request) {
		_, err := io.Copy(io.Discard, r.Body)
		r.SetError(err)
	})
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Shutdown()

	for _, tc := range []struct {
		name          string
		path          string
		language      string
		fileSize      int
		unknownLength bool
		status        int
		code          int
		message       string
		data          string
	}{
		{"正常上传", "/v1/files/upload", "en", 128, false, http.StatusOK, gcode.CodeOK.Code(), "OK", "128"},
		{"中文超限", "/v1/files/upload", "zh-CN", 1024, false, http.StatusOK, gcode.CodeInvalidRequest.Code(), "文件大小超出限制", "null"},
		{"英文超限且无长度", "/v1/files/upload", "en", 1024, true, http.StatusOK, gcode.CodeInvalidRequest.Code(), "File size exceeds limit", "null"},
		{"其他路由超限", "/v1/other", "zh-CN", 1024, false, http.StatusRequestEntityTooLarge, gcode.CodeInvalidRequest.Code(), "请求体大小超出限制", "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			if err := form.WriteField("usageType", "avatar"); err != nil {
				t.Fatal(err)
			}
			file, err := form.CreateFormFile("file", "photo.jpg")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := file.Write(make([]byte, tc.fileSize)); err != nil {
				t.Fatal(err)
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest(http.MethodPost, tc.path, &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			req.Header.Set("Language", tc.language)
			if tc.unknownLength {
				req.ContentLength = -1
			}
			recorder := httptest.NewRecorder()
			s.ServeHTTP(recorder, req)
			var result struct {
				Code    int             `json:"code"`
				Message string          `json:"message"`
				Data    json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
				t.Fatalf("响应不是统一 JSON 格式，状态码 %d，响应 %q：%v", recorder.Code, recorder.Body.String(), err)
			}
			if recorder.Code != tc.status || result.Code != tc.code || result.Message != tc.message || string(result.Data) != tc.data {
				t.Fatalf("响应不符合预期，状态码 %d，响应 %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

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
