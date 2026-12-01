package task

import "testing"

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
