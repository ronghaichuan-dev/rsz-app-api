package task

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// TestValidateTaskCompletionDate 验证只有 UTC 当天的任务可完成，并覆盖跨日边界。
func TestValidateTaskCompletionDate(t *testing.T) {
	midnight := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	localMidnight := midnight.Add(-time.Second).In(time.FixedZone("UTC+8", 8*60*60))
	for _, tc := range []struct {
		name    string
		dueDate string
		now     time.Time
		allowed bool
	}{
		{"当天", "2026-12-24", midnight, true},
		{"当天带时间的数据库日期", "2026-12-24 00:00:00", midnight, true},
		{"过去任务", "2026-12-23", midnight, false},
		{"未来任务", "2026-12-25", midnight, false},
		{"UTC 午夜前仍可完成前一天的任务", "2026-12-23", localMidnight, true},
		{"UTC 午夜前不可完成下一天的任务", "2026-12-24", localMidnight, false},
		{"缺少任务日期", "", midnight, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTaskCompletionDate(tc.dueDate, tc.now)
			if tc.allowed {
				if err != nil {
					t.Fatalf("当天任务校验失败: %v", err)
				}
			} else if gerror.Code(err) != gcode.CodeInvalidParameter {
				t.Fatalf("应拒绝非当天任务，实际错误: %v", err)
			}
		})
	}
}
