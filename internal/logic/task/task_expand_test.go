package task

import (
	"slices"
	"testing"
)

// TestExpandTaskDatesEndDate 验证单次任务按结束日期安排，重复任务仅生成结束日期以内的实例。
func TestExpandTaskDatesEndDate(t *testing.T) {
	for _, tc := range []struct {
		name, rule, start, end string
		want                   []string
	}{
		{"单次任务结束日期提前", "none", "2026-12-27", "2026-12-25", []string{"2026-12-25"}},
		{"单次任务只指定结束日期", "none", "", "2026-12-25", []string{"2026-12-25"}},
		{"单次任务省略结束日期", "none", "2026-12-27", "", []string{"2026-12-27"}},
		{"重复任务缩短排期", "day", "2026-12-24", "2026-12-25", []string{"2026-12-24", "2026-12-25"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := expandTaskDates(tc.rule, "", tc.start, tc.end, 0)
			if err != nil || !slices.Equal(got, tc.want) {
				t.Fatalf("dates = %v, error = %v, want %v", got, err, tc.want)
			}
		})
	}
}

// TestExpandTaskDatesRepeatEndCount 验证按次数结束会截断生成的实例数。
func TestExpandTaskDatesRepeatEndCount(t *testing.T) {
	cases := []struct {
		name    string
		rule    string
		count   int
		wantLen int
	}{
		{"daily 3 times", "day", 3, 3},
		{"weekly 2 times", "week", 2, 2},
		{"none ignores count", "none", 5, 1},
		{"zero means default", "day", 0, 90},
	}
	for _, c := range cases {
		dates, err := expandTaskDates(c.rule, "", "2026-01-01", "", c.count)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(dates) != c.wantLen {
			t.Fatalf("%s: got %d dates, want %d", c.name, len(dates), c.wantLen)
		}
	}
}
