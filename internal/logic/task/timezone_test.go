package task

import (
	"context"
	"testing"
	"time"

	v1 "rslytics-app-api/internal/api/task/v1"
	"rslytics-app-api/internal/utils"
)

// TestResolveAnalyticsZone 验证时区解析与缺省值。
func TestResolveAnalyticsZone(t *testing.T) {
	cases := []struct {
		timezone string
		want     string
	}{
		{"", "UTC"},
		{"UTC", "UTC"},
		{"Asia/Shanghai", "Asia/Shanghai"},
		{"America/Los_Angeles", "America/Los_Angeles"},
	}
	for _, c := range cases {
		loc, err := resolveAnalyticsZone(c.timezone)
		if err != nil {
			t.Fatalf("zone %q should be valid: %v", c.timezone, err)
		}
		if loc.String() != c.want {
			t.Fatalf("zone %q got %q, want %q", c.timezone, loc.String(), c.want)
		}
	}
	if _, err := resolveAnalyticsZone("Invalid/Zone"); err == nil {
		t.Fatal("invalid timezone should fail")
	}
}

// TestResolveAnalyticsRangeRespectsZone 验证同一日历日在不同时区对应不同绝对时间区间。
func TestResolveAnalyticsRangeRespectsZone(t *testing.T) {
	ctx := context.Background()
	shanghai, _ := resolveAnalyticsZone("Asia/Shanghai")
	losAngeles, _ := resolveAnalyticsZone("America/Los_Angeles")

	fromSH, toSH, err := resolveAnalyticsRange(v1.AnalyticsRangeCustom, "2026-11-30", "2026-11-30", "", shanghai, ctx)
	if err != nil {
		t.Fatalf("shanghai range failed: %v", err)
	}
	fromLA, toLA, err := resolveAnalyticsRange(v1.AnalyticsRangeCustom, "2026-11-30", "2026-11-30", "", losAngeles, ctx)
	if err != nil {
		t.Fatalf("los angeles range failed: %v", err)
	}

	// 上海 11-30 00:00 = UTC 11-29 16:00；洛杉矶 11-30 00:00 = UTC 11-30 08:00。
	if !fromSH.UTC().Equal(time.Date(2026, 11, 29, 16, 0, 0, 0, time.UTC)) {
		t.Fatalf("shanghai from should be 2026-11-29T16:00Z, got %s", fromSH.UTC().Format(time.RFC3339))
	}
	if !fromLA.UTC().Equal(time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("los angeles from should be 2026-11-30T08:00Z, got %s", fromLA.UTC().Format(time.RFC3339))
	}
	// 两个时区的区间相差 16 小时，证明范围按用户时区切分。
	if fromLA.Sub(fromSH) != 16*time.Hour {
		t.Fatalf("expected 16h offset between zones, got %v", fromLA.Sub(fromSH))
	}
	// to 均为次日零点开区间，跨 24 小时。
	if toSH.Sub(fromSH) != 24*time.Hour || toLA.Sub(fromLA) != 24*time.Hour {
		t.Fatal("custom single-day range should span exactly 24 hours")
	}
}

// TestParseDBTimeSec 验证数据库秒级时间戳解析。
func TestParseDBTimeSec(t *testing.T) {
	utcTime := time.Date(2026, 11, 30, 3, 49, 26, 0, time.UTC)
	if got := utils.ParseDBTimeSec(utcTime); got != utcTime.Unix() {
		t.Fatalf("time.Time sec got %d, want %d", got, utcTime.Unix())
	}
	// DB 已存秒级整数。
	if got := utils.ParseDBTimeSec(utcTime.Unix()); got != utcTime.Unix() {
		t.Fatalf("int64 sec got %d, want %d", got, utcTime.Unix())
	}
	// 历史 DATETIME 字符串按 UTC 解析。
	if got := utils.ParseDBTimeSec("2026-11-30 03:49:26"); got != utcTime.Unix() {
		t.Fatalf("string sec got %d, want %d", got, utcTime.Unix())
	}
	if utils.ParseDBTimeSec(nil) != 0 {
		t.Fatal("nil should parse to 0")
	}
	// ParseDBTimeMs 基于秒级放大，毫秒位为 0。
	if got := utils.ParseDBTimeMs(utcTime.Unix()); got != utcTime.Unix()*1000 {
		t.Fatalf("ms got %d, want %d", got, utcTime.Unix()*1000)
	}
}

// TestFormatHour 验证小时标签格式。
func TestFormatHour(t *testing.T) {
	if got := formatHour(9); got != "09:00" {
		t.Fatalf("formatHour(9) got %q", got)
	}
	if got := formatHour(11); got != "11:00" {
		t.Fatalf("formatHour(11) got %q", got)
	}
}

// TestIsUnixSeconds 验证秒级时间戳校验边界。
func TestIsUnixSeconds(t *testing.T) {
	cases := []struct {
		value int64
		want  bool
	}{
		{0, true},              // 0 表示未设置
		{1796104856, true},     // 10 位秒级
		{1000000000, true},     // 2001-09-09
		{9999999999, true},     // 上限
		{1796104856000, false}, // 13 位毫秒
		{-1, false},            // 负数
		{10000000000, false},   // 超出上限
	}
	for _, c := range cases {
		if got := utils.IsUnixSeconds(c.value); got != c.want {
			t.Fatalf("IsUnixSeconds(%d) got %v, want %v", c.value, got, c.want)
		}
	}
}
