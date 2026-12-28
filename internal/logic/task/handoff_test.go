package task

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"google.golang.org/api/option"

	"rslytics-app-api/internal/consts"
)

func rewardRecord(rule string, cooldownDays, costStars int) gdb.Record {
	return gdb.Record{
		"repeat_rule":   gvar.New(rule),
		"cooldown_days": gvar.New(cooldownDays),
		"cost_stars":    gvar.New(costStars),
	}
}

func TestRewardCooldownSeconds(t *testing.T) {
	cases := []struct {
		rule     string
		days     int
		wantSec  int
		wantOnce bool
	}{
		{consts.TaskRepeatRuleNone, 0, 0, true},
		{consts.TaskRepeatRuleDay, 0, 86400, false},
		{consts.TaskRepeatRuleWeek, 0, 7 * 86400, false},
		{consts.TaskRepeatRuleMonth, 0, 30 * 86400, false},
		{consts.TaskRepeatRuleDay, 3, 3 * 86400, false},
		{consts.TaskRepeatRuleCustom, 0, 0, false},
	}
	for _, tc := range cases {
		seconds, onceOnly := rewardCooldownSeconds(rewardRecord(tc.rule, tc.days, 1))
		if seconds != tc.wantSec || onceOnly != tc.wantOnce {
			t.Errorf("rule=%s days=%d: got (%d,%v), want (%d,%v)",
				tc.rule, tc.days, seconds, onceOnly, tc.wantSec, tc.wantOnce)
		}
	}
}

func TestRewardRedeemState(t *testing.T) {
	now := int64(1_800_000_000)
	assigned := map[uint64]bool{7: true}
	tests := []struct {
		name       string
		reward     gdb.Record
		memberId   uint64
		assigned   map[uint64]bool
		last       int64
		balance    int
		wantStatus string
		wantCan    bool
		wantNext   int64
	}{
		{
			name: "no member filter", reward: rewardRecord("day", 0, 1),
			wantStatus: "", wantCan: false, wantNext: 0,
		},
		{
			name: "not assigned", reward: rewardRecord("day", 0, 1), memberId: 8,
			assigned: assigned, balance: 10,
			wantStatus: consts.TaskRedeemNotAssigned, wantCan: false, wantNext: 0,
		},
		{
			name: "one time already redeemed", reward: rewardRecord("none", 0, 1), memberId: 7,
			assigned: assigned, last: now - 100, balance: 10,
			wantStatus: consts.TaskRedeemExchangedOut, wantCan: false, wantNext: 0,
		},
		{
			name: "in cooldown", reward: rewardRecord("week", 0, 1), memberId: 7,
			assigned: assigned, last: now - 100, balance: 10,
			wantStatus: consts.TaskRedeemCooldown, wantCan: false, wantNext: now - 100 + 7*86400,
		},
		{
			name: "cooldown elapsed", reward: rewardRecord("week", 0, 1), memberId: 7,
			assigned: assigned, last: now - 8*86400, balance: 10,
			wantStatus: consts.TaskRedeemAvailable, wantCan: true, wantNext: 0,
		},
		{
			name: "insufficient stars", reward: rewardRecord("day", 0, 5), memberId: 7,
			assigned: assigned, balance: 4,
			wantStatus: consts.TaskRedeemInsufficientStars, wantCan: false, wantNext: 0,
		},
	}
	for _, tc := range tests {
		status, can, next := rewardRedeemState(tc.reward, tc.memberId, tc.assigned, tc.last, tc.balance, now)
		if status != tc.wantStatus || can != tc.wantCan || next != tc.wantNext {
			t.Errorf("%s: got (%s,%v,%d), want (%s,%v,%d)",
				tc.name, status, can, next, tc.wantStatus, tc.wantCan, tc.wantNext)
		}
	}
}

func TestLedgerCursorRoundTrip(t *testing.T) {
	cursor := encodeLedgerCursor(1_800_000_000, 42)
	createdAt, id, err := decodeLedgerCursor(cursor)
	if err != nil {
		t.Fatalf("decode cursor failed: %v", err)
	}
	if createdAt != 1_800_000_000 || id != 42 {
		t.Fatalf("got (%d,%d), want (1800000000,42)", createdAt, id)
	}
	if _, _, err = decodeLedgerCursor("not-a-cursor"); err == nil {
		t.Fatal("invalid cursor should fail")
	}
}

func TestLedgerDateRangeTimezone(t *testing.T) {
	utc := time.UTC
	start, end, err := ledgerDateRange("2026-12-14", "2026-12-14", utc)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 12, 14, 0, 0, 0, 0, utc).Unix(); start != want {
		t.Fatalf("start=%d want=%d", start, want)
	}
	if want := time.Date(2026, 12, 15, 0, 0, 0, 0, utc).Unix() - 1; end != want {
		t.Fatalf("end=%d want=%d", end, want)
	}
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	shanghaiStart, _, err := ledgerDateRange("2026-12-14", "", shanghai)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 12, 14, 0, 0, 0, 0, shanghai).Unix(); shanghaiStart != want {
		t.Fatalf("shanghai start=%d want=%d", shanghaiStart, want)
	}
	if _, _, err = ledgerDateRange("2026-12-15", "2026-12-14", utc); err == nil {
		t.Fatal("reversed range should fail")
	}
}

// TestTaskPushCategory 验证任务发布和重置只使用任务通知开关。
func TestTaskPushCategory(t *testing.T) {
	for _, notifyType := range []string{consts.TaskNotifyTaskAdded, consts.TaskNotifyTaskResetByManager} {
		t.Run(notifyType, func(t *testing.T) {
			device := gdb.Record{"task_enabled": gvar.New(1), "member_enabled": gvar.New(0)}
			if !deviceCategoryEnabled(device, notifyType) {
				t.Fatal("任务通知已开启，应当推送")
			}
			device["task_enabled"] = gvar.New(0)
			device["member_enabled"] = gvar.New(1)
			if deviceCategoryEnabled(device, notifyType) {
				t.Fatal("任务通知已关闭，不应推送")
			}
		})
	}
}

// TestFirebasePushDelivery 验证通过 Admin SDK 发送的消息和 FCM 结果对应的队列状态。
func TestFirebasePushDelivery(t *testing.T) {
	tests := []struct {
		name       string
		httpStatus int
		response   string
		wantStatus string
	}{
		{"发送成功", http.StatusOK, `{"name":"projects/test-project/messages/1"}`, consts.TaskPushStatusSent},
		{"令牌失效", http.StatusNotFound, `{"error":{"status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`, consts.TaskPushStatusSkipped},
		{"消息无效", http.StatusBadRequest, `{"error":{"status":"INVALID_ARGUMENT"}}`, consts.TaskPushStatusFailed},
		{"项目权限错误", http.StatusForbidden, `{"error":{"status":"PERMISSION_DENIED"}}`, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v1/projects/test-project/messages:send" {
					t.Errorf("FCM 请求地址错误：%s %s", r.Method, r.URL.Path)
				}
				var body struct {
					Message messaging.Message `json:"message"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("解析 FCM 请求失败：%v", err)
				}
				m := body.Message
				if m.Token != "device-token" || m.Notification == nil || m.Notification.Title != "任务提醒" || m.Notification.Body != "快到期了" {
					t.Errorf("FCM 消息内容错误：%+v", m)
				}
				if m.Data["notificationId"] != "393" || m.Data["notifyType"] != "task_due_soon" ||
					m.Data["circleId"] != "9007199254740993" || m.Data["referenceId"] != "task-42" {
					t.Errorf("FCM 自定义数据错误：%v", m.Data)
				}
				if m.APNS == nil || m.APNS.Payload == nil || m.APNS.Payload.Aps == nil ||
					m.APNS.Payload.Aps.Sound != "default" || m.APNS.Payload.Aps.Badge == nil || *m.APNS.Payload.Aps.Badge != 1 {
					t.Errorf("iOS 提示音或角标错误：%+v", m.APNS)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.httpStatus)
				_, _ = io.WriteString(w, tc.response)
			}))
			defer server.Close()
			app, err := firebase.NewApp(t.Context(), &firebase.Config{ProjectID: "test-project"},
				option.WithEndpoint(server.URL+"/v1"), option.WithoutAuthentication())
			if err != nil {
				t.Fatal(err)
			}
			client, err := app.Messaging(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			message := newTaskPushMessage(gdb.Record{
				"device_token": gvar.New("device-token"),
				"platform":     gvar.New("ios"),
				"title":        gvar.New("任务提醒"),
				"content":      gvar.New("快到期了"),
				"notify_type":  gvar.New("task_due_soon"),
				"circle_id":    gvar.New(uint64(9007199254740993)),
				"reference_id": gvar.New("task-42"),
				"payload":      gvar.New(`{"notificationId":"393","notifyType":"task_due_soon","circleId":"9007199254740993","referenceId":"task-42"}`),
			})
			_, err = client.Send(t.Context(), message)
			if status, _ := taskPushOutcome(err, 1); status != tc.wantStatus {
				t.Errorf("派发状态为 %q，预期 %q，FCM 错误：%v", status, tc.wantStatus, err)
			}
		})
	}
}

// TestAndroidPushMessageIsDataOnly 验证 Android 推送不携带通知展示字段。
func TestAndroidPushMessageIsDataOnly(t *testing.T) {
	message := newTaskPushMessage(gdb.Record{
		"device_token": gvar.New("android-device-token"),
		"platform":     gvar.New("android"),
		"title":        gvar.New("任务提醒"),
		"content":      gvar.New("快到期了"),
		"notify_type":  gvar.New("task_due_soon"),
		"circle_id":    gvar.New(uint64(42)),
		"reference_id": gvar.New("task-42"),
		"payload":      gvar.New(`{"notificationId":"393","notifyType":"task_due_soon","circleId":"42","referenceId":"task-42"}`),
	})
	if message.Notification != nil || message.APNS != nil {
		t.Fatalf("Android data-only 消息包含平台通知字段：%+v", message)
	}
	if message.Token != "android-device-token" || message.Data["notificationId"] != "393" || message.Data["notifyType"] != "task_due_soon" ||
		message.Data["circleId"] != "42" || message.Data["referenceId"] != "task-42" {
		t.Fatalf("Android data-only 消息内容错误：%+v", message)
	}
}

func TestDailyReminderValidation(t *testing.T) {
	if err := validateDailyReminderTime("09:00"); err != nil {
		t.Fatalf("valid time rejected: %v", err)
	}
	for _, value := range []string{"", "9:00", "25:00", "09:60"} {
		if err := validateDailyReminderTime(value); err == nil {
			t.Errorf("invalid time %q accepted", value)
		}
	}
	if err := validateDailyReminderTimezone("Asia/Shanghai"); err != nil {
		t.Fatalf("valid timezone rejected: %v", err)
	}
	if err := validateDailyReminderTimezone("Not/AZone"); err == nil {
		t.Fatal("invalid timezone accepted")
	}
}
