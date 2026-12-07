package task

import (
	"testing"
)

func TestParseReminderConfig(t *testing.T) {
	cfg, err := parseReminderConfig("")
	if err != nil || cfg != nil {
		t.Fatalf("empty config should mean no reminder: cfg=%v err=%v", cfg, err)
	}
	valid := `{"preset":"minutes_before_deadline","amount":15,"remindAt":1767488700}`
	cfg, err = parseReminderConfig(valid)
	if err != nil {
		t.Fatalf("valid config should pass: %v", err)
	}
	if cfg.Preset != "minutes_before_deadline" || cfg.Amount != 15 || cfg.RemindAt != 1767488700 {
		t.Fatalf("unexpected parsed config: %+v", cfg)
	}
	if _, err = parseReminderConfig(`{"preset":"unknown","remindAt":1767488700}`); err == nil {
		t.Fatal("unknown preset should fail")
	}
	if _, err = parseReminderConfig(`{"preset":"same_day","remindAt":0}`); err == nil {
		t.Fatal("zero remindAt should fail")
	}
	if _, err = parseReminderConfig(`{"preset":"custom","amount":1,"timeOfDay":"25:00","remindAt":1767488700}`); err == nil {
		t.Fatal("invalid timeOfDay should fail")
	}
	if _, err = parseReminderConfig(`{"preset":"days_before_start","amount":31,"remindAt":1767488700}`); err == nil {
		t.Fatal("offset days above 30 should fail")
	}
	if _, err = parseReminderConfig(`{"preset":"custom","amount":30,"timeOfDay":"09:00","remindAt":1767488700}`); err != nil {
		t.Fatalf("offset days 30 should pass: %v", err)
	}
}

func TestEffectiveReminderConfig(t *testing.T) {
	const saved = `{"preset":"same_day","remindAt":1767488700}`
	raw, changed := effectiveReminderConfig(saved, nil)
	if raw != saved || changed {
		t.Fatalf("absent field should keep saved config: raw=%q changed=%v", raw, changed)
	}
	raw, changed = effectiveReminderConfig(saved, ptrString(""))
	if raw != "" || !changed {
		t.Fatalf("empty string should clear reminder: raw=%q changed=%v", raw, changed)
	}
	updated := `{"preset":"custom","amount":2,"timeOfDay":"09:00","remindAt":1778840400}`
	raw, changed = effectiveReminderConfig(saved, ptrString(updated))
	if raw != updated || !changed {
		t.Fatalf("json string should update reminder: raw=%q changed=%v", raw, changed)
	}
}

func ptrString(value string) *string {
	return &value
}

func TestReminderAtForOccurrence(t *testing.T) {
	const base int64 = 1767488700
	tests := []struct {
		name string
		cfg  *reminderConfig
		date string
		want int64
	}{
		{"no reminder", nil, "2026-05-12", 0},
		{"same day first", &reminderConfig{Preset: "same_day", RemindAt: base}, "2026-05-12", base},
		{"days before shift", &reminderConfig{Preset: "days_before_start", Amount: 1, RemindAt: base}, "2026-05-19 00:00:00", base + 7*86400},
		{"custom shift", &reminderConfig{Preset: "custom", Amount: 2, TimeOfDay: "09:00", RemindAt: base}, "2026-05-15", base + 3*86400},
		{"on deadline", &reminderConfig{Preset: "on_deadline", RemindAt: base}, "2026-05-12", base + 900},
		{"minutes before deadline", &reminderConfig{Preset: "minutes_before_deadline", Amount: 15, RemindAt: base}, "2026-05-12", base},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := reminderAtForOccurrence(tt.cfg, tt.date, "2026-05-12", base+900)
			if got != tt.want {
				t.Fatalf("remindAt=%d want %d", got, tt.want)
			}
		})
	}
}

func TestCalendarDayDiff(t *testing.T) {
	if got := calendarDayDiff("2026-05-12", "2026-05-19"); got != 7 {
		t.Fatalf("day diff = %d want 7", got)
	}
	if got := calendarDayDiff("2026-05-12", "2026-06-12"); got != 31 {
		t.Fatalf("month diff = %d want 31", got)
	}
}
