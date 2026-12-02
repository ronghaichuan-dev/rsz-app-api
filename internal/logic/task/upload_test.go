package task

import "testing"

// TestUploadQuotaExceeded 验证每日上传次数上限的边界判断。
func TestUploadQuotaExceeded(t *testing.T) {
	cases := []struct {
		name  string
		count int
		max   int
		want  bool
	}{
		{"unlimited", 1000, 0, false},
		{"negative max means unlimited", 1000, -1, false},
		{"below limit", 99, 100, false},
		{"at limit", 100, 100, true},
		{"above limit", 101, 100, true},
		{"custom limit below", 4, 5, false},
		{"custom limit at", 5, 5, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := uploadQuotaExceeded(c.count, c.max); got != c.want {
				t.Fatalf("uploadQuotaExceeded(%d, %d) = %v, want %v", c.count, c.max, got, c.want)
			}
		})
	}
}
