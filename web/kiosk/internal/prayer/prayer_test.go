package prayer

import (
	"testing"
	"time"

	"github.com/nothingasis/prayer-times/kiosk/internal/config"
)

func elkGrove() config.Config {
	return config.Default()
}

func formatLA(t time.Time) string { return FormatTime(t, "America/Los_Angeles") }

// laTime builds a wall-clock time in America/Los_Angeles regardless of the
// host's time.Local (which may be UTC, as on this dev box).
func laTime(y int, mo time.Month, d, h, mi int) time.Time {
	loc, _ := time.LoadLocation("America/Los_Angeles")
	return time.Date(y, mo, d, h, mi, 0, 0, loc)
}

func TestElkGroveScheduleMatchesJS(t *testing.T) {
	cfg := elkGrove()
	now := time.Date(2026, 8, 9, 12, 0, 0, 0, time.Local)
	sched, err := Schedule(cfg, now)
	if err != nil {
		t.Fatalf("schedule: %v", err)
	}
	want := map[string]string{
		"fajr":    "4:53 AM",
		"dhuhr":   "1:12 PM",
		"asr":     "4:59 PM",
		"maghrib": "8:07 PM",
		"isha":    "9:28 PM",
	}
	if len(sched) != 5 {
		t.Fatalf("expected 5 prayers, got %d", len(sched))
	}
	for _, e := range sched {
		if got := formatLA(e.Time); got != want[string(e.Prayer)] {
			t.Errorf("%s: got %s, want %s", e.Prayer, got, want[string(e.Prayer)])
		}
	}
}

func TestNextPrayerMidday(t *testing.T) {
	// 2:00 PM PDT Aug 9 → next is Asr at 4:59 PM
	cfg := elkGrove()
	now := laTime(2026, 8, 9, 14, 0)
	times, err := GetTimes(cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	next := NextPrayer(times, now)
	if next != Asr {
		t.Errorf("expected asr, got %s", next)
	}
}

func TestPostIshaRolloverToTomorrowFajr(t *testing.T) {
	// 11:00 PM PDT Aug 9 → next is tomorrow's Fajr (~4:54 AM Aug 10)
	cfg := elkGrove()
	now := laTime(2026, 8, 9, 23, 0)
	times, err := GetTimes(cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	nextTime, next, err := NextPrayerTime(cfg, times, now)
	if err != nil {
		t.Fatal(err)
	}
	if next != Fajr {
		t.Errorf("expected fajr, got %s", next)
	}
	if formatLA(nextTime) != "4:54 AM" {
		t.Errorf("expected tomorrow 4:54 AM, got %s", formatLA(nextTime))
	}
	if nextTime.Day() != 10 {
		t.Errorf("expected Aug 10, got day %d", nextTime.Day())
	}
}

func TestDSTSpringForward(t *testing.T) {
	// Mar 8 2026: PST → PDT, Fajr jumps ~1h (5:16 → 6:15 AM)
	cfg := elkGrove()
	before, _ := GetTimes(cfg, laTime(2026, 3, 7, 12, 0))
	after, _ := GetTimes(cfg, laTime(2026, 3, 8, 12, 0))
	if formatLA(before.Fajr) != "5:16 AM" {
		t.Errorf("before DST fajr: got %s", formatLA(before.Fajr))
	}
	if formatLA(after.Fajr) != "6:15 AM" {
		t.Errorf("after DST fajr: got %s", formatLA(after.Fajr))
	}
}

func TestDSTFallBack(t *testing.T) {
	// Nov 1 2026: PDT → PST, Fajr drops ~1h (6:17 → 5:18 AM)
	cfg := elkGrove()
	before, _ := GetTimes(cfg, laTime(2026, 10, 31, 12, 0))
	after, _ := GetTimes(cfg, laTime(2026, 11, 1, 12, 0))
	if formatLA(before.Fajr) != "6:17 AM" {
		t.Errorf("before DST fajr: got %s", formatLA(before.Fajr))
	}
	if formatLA(after.Fajr) != "5:18 AM" {
		t.Errorf("after DST fajr: got %s", formatLA(after.Fajr))
	}
}

func TestUmmAlQuraFajrEarlierThanISNA(t *testing.T) {
	// Umm al-Qura fajr angle 18.5° → sun further below horizon → EARLIER Fajr
	isna := elkGrove()
	umm := isna
	umm.Method = config.MethodUmmAlQura

	isnaTimes, _ := GetTimes(isna, time.Date(2026, 8, 9, 12, 0, 0, 0, time.Local))
	ummTimes, _ := GetTimes(umm, time.Date(2026, 8, 9, 12, 0, 0, 0, time.Local))

	if !ummTimes.Fajr.Before(isnaTimes.Fajr) {
		t.Errorf("expected Umm al-Qura Fajr earlier: ISNA=%s Umm=%s",
			formatLA(isnaTimes.Fajr), formatLA(ummTimes.Fajr))
	}
}

func TestFormatTimeUsesConfigTimezone(t *testing.T) {
	// Absolute instant formatted in LA vs Dubai must differ.
	instant := time.Date(2026, 8, 9, 20, 30, 0, 0, time.UTC)
	if got := FormatTime(instant, "America/Los_Angeles"); got != "1:30 PM" {
		t.Errorf("LA: got %s", got)
	}
	if got := FormatTime(instant, "Asia/Dubai"); got != "12:30 AM" {
		t.Errorf("Dubai: got %s", got)
	}
}
