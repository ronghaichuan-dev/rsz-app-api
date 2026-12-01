package task

import "testing"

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
