package task

import (
	"testing"
	"time"
)

// TestResolvePenaltyDeadline 验证不同时区下截止时间点的解析。
func TestResolvePenaltyDeadline(t *testing.T) {
	cases := []struct {
		dueDate  string
		clock    string
		timezone string
		wantUTC  string
	}{
		{"2026-11-30", "12:00", "Asia/Shanghai", "2026-11-30T04:00:00Z"},
		{"2026-11-30", "12:00", "UTC", "2026-11-30T12:00:00Z"},
		{"2026-11-30", "12:00", "America/Los_Angeles", "2026-11-30T20:00:00Z"}, // 冬季 PST UTC-8
	}
	for _, c := range cases {
		got, err := resolvePenaltyDeadline(c.dueDate, c.clock, c.timezone)
		if err != nil {
			t.Fatalf("%s/%s/%s parse failed: %v", c.dueDate, c.clock, c.timezone, err)
		}
		if got.Format(time.RFC3339) != c.wantUTC {
			t.Fatalf("%s/%s/%s got %s, want %s", c.dueDate, c.clock, c.timezone, got.Format(time.RFC3339), c.wantUTC)
		}
	}
}

// TestValidateTaskTimeLimit 验证 custom 模式必传时间点，all_day 模式可为空。
func TestValidateTaskTimeLimit(t *testing.T) {
	if err := validateTaskTimeLimit("custom", "", 0); err == nil {
		t.Fatal("custom mode without deadlineAt should fail")
	}
	if err := validateTaskTimeLimit("custom", "12:00", 1795950300); err != nil {
		t.Fatalf("custom mode with valid deadline should pass: %v", err)
	}
	if err := validateTaskTimeLimit("custom", "25:99", 1795950300); err == nil {
		t.Fatal("invalid clock time should fail")
	}
	if err := validateTaskTimeLimit("all_day", "", 0); err != nil {
		t.Fatalf("all_day mode without deadline should pass: %v", err)
	}
}
