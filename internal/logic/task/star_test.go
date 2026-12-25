package task

import (
	"testing"

	"rslytics-app-api/internal/consts"
)

// TestStarBalanceFloor 验证手工扣星、任务冲正和超时惩罚可以产生负余额，
// 后续加星可以逐步补齐，仅奖励兑换禁止扣成负数。
func TestStarBalanceFloor(t *testing.T) {
	tests := []struct {
		name       string
		changeType string
		balance    int
		amount     int
		allowed    bool
	}{
		{"兑换后撤销任务", consts.TaskLedgerTaskCancel, 0, -5, true},
		{"余额不足时重置任务", consts.TaskLedgerTaskReset, 2, -5, true},
		{"完成任务补回部分余额", consts.TaskLedgerTaskCompletion, -5, 2, true},
		{"手工加星补回部分余额", consts.TaskLedgerAdjustment, -5, 2, true},
		{"兑换金额等于余额", consts.TaskLedgerRewardExchange, 5, -5, true},
		{"兑换金额超过余额", consts.TaskLedgerRewardExchange, 2, -5, false},
		{"负余额时兑换", consts.TaskLedgerRewardExchange, -5, -1, false},
		{"手工扣星超过余额", consts.TaskLedgerAdjustment, 2, -5, true},
		{"负余额时继续手工扣星", consts.TaskLedgerAdjustment, -3, -5, true},
		{"超时扣星超过余额", consts.TaskLedgerTaskPenalty, 2, -5, true},
		{"零余额时扣超时惩罚", consts.TaskLedgerTaskPenalty, 0, -5, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			allowed := tc.balance+tc.amount >= starBalanceFloor(tc.changeType)
			if allowed != tc.allowed {
				t.Errorf("余额 %d，变动 %d，允许变动 = %t，期望 %t", tc.balance, tc.amount, allowed, tc.allowed)
			}
		})
	}
}
