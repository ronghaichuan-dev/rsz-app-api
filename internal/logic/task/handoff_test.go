package task

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"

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

func TestAPNsProviderTokenSignature(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	privateKey := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	token, err := apnsProviderToken(apnsConfig{
		Topic:      "com.example.kidtask",
		KeyID:      "KEY123",
		TeamID:     "TEAM123",
		PrivateKey: privateKey,
	})
	if err != nil {
		t.Fatalf("generate token failed: %v", err)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt parts=%d, want 3", len(parts))
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(signature) != 64 {
		t.Fatalf("invalid signature: %v len=%d", err, len(signature))
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(&key.PublicKey, digest[:],
		new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		t.Fatal("ES256 signature verification failed")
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
