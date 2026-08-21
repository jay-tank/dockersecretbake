package main

import (
	"testing"
	"time"
)

func TestMinInterval_EveryMinute(t *testing.T) {
	d, err := MinInterval("* * * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != time.Minute {
		t.Errorf("got %s, want 1m", d)
	}
}

func TestMinInterval_StepMinutes(t *testing.T) {
	d, err := MinInterval("*/5 * * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 5*time.Minute {
		t.Errorf("got %s, want 5m", d)
	}
}

func TestMinInterval_CommaList(t *testing.T) {
	// Fires at :00, :10, :20 of every hour — min gap 10m, not the 40m
	// wraparound gap from :20 to the next hour's :00.
	d, err := MinInterval("0,10,20 * * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 10*time.Minute {
		t.Errorf("got %s, want 10m", d)
	}
}

func TestMinInterval_HourlyOnTheHour(t *testing.T) {
	d, err := MinInterval("0 * * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != time.Hour {
		t.Errorf("got %s, want 1h", d)
	}
}

func TestMinInterval_DailyAtMidnight(t *testing.T) {
	d, err := MinInterval("0 0 * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 24*time.Hour {
		t.Errorf("got %s, want 24h", d)
	}
}

func TestMinInterval_HourRangeWraparound(t *testing.T) {
	// Every minute during an overnight window 22:00-02:00 — the minimum
	// gap should still be 1 minute (it's dense within the window); the
	// wraparound itself (22-2 spanning midnight) must not break matching.
	d, err := MinInterval("0 22-2 * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Fires at 22:00,23:00,0:00,1:00,2:00 then a gap until next day's
	// 22:00 — min gap is 1h (consecutive hourly fires), not more.
	if d != time.Hour {
		t.Errorf("got %s, want 1h", d)
	}
}

func TestMinInterval_DayOfWeekWraparound(t *testing.T) {
	// dow range Fri-Mon (5-1): fires daily on Fri,Sat,Sun,Mon then a gap
	// Tue-Thu. Minimum consecutive-day gap is 24h.
	d, err := MinInterval("0 0 * * 5-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 24*time.Hour {
		t.Errorf("got %s, want 24h", d)
	}
}

func TestMinInterval_DomDowOrLogic(t *testing.T) {
	// Standard POSIX cron: when both day-of-month and day-of-week are
	// restricted, a day matches if EITHER matches. "1st of month OR every
	// Monday" fires much more often than "1st of month AND a Monday" would.
	d, err := MinInterval("0 0 1 * 1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Weekly Mondays dominate — min gap is 7 days, except when the 1st
	// falls close to a Monday, which can shrink the min gap to as little
	// as 1 day (e.g. 1st is a Tuesday, previous Monday makes no
	// difference — but a Monday immediately followed by the 1st on
	// Tuesday gives a 1-day gap). Just assert it's well under 7 days,
	// proving OR-logic (not AND, which would give ~28-365 day gaps).
	if d > 7*24*time.Hour {
		t.Errorf("got %s, want <= 7 days (OR semantics)", d)
	}
}

func TestMinInterval_AtMacros(t *testing.T) {
	cases := map[string]time.Duration{
		"@hourly":   time.Hour,
		"@daily":    24 * time.Hour,
		"@midnight": 24 * time.Hour,
		"@weekly":   7 * 24 * time.Hour,
	}
	for expr, want := range cases {
		d, err := MinInterval(expr)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", expr, err)
		}
		if d != want {
			t.Errorf("%s: got %s, want %s", expr, d, want)
		}
	}
}

func TestMinInterval_EveryNotSupported(t *testing.T) {
	if _, err := MinInterval("@every 5m"); err == nil {
		t.Error("expected @every to be rejected as unsupported, got nil error")
	}
}

func TestMinInterval_InvalidSchedule(t *testing.T) {
	cases := []string{
		"",
		"* * *",
		"60 * * * *",
		"* 24 * * *",
		"* * 0 * *",
		"* * * 13 *",
		"* * * * 8",
		"abc * * * *",
	}
	for _, expr := range cases {
		if _, err := MinInterval(expr); err == nil {
			t.Errorf("expected error for schedule %q, got nil", expr)
		}
	}
}

func TestParseField_StepWithOffset(t *testing.T) {
	f, err := parseField("5-30/10", 0, 59)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[int]bool{5: true, 15: true, 25: true}
	if len(f.values) != len(want) {
		t.Fatalf("got %v, want %v", f.values, want)
	}
	for v := range want {
		if !f.has(v) {
			t.Errorf("missing expected value %d", v)
		}
	}
}
