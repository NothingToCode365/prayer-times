package main

import (
	"testing"
	"time"
)

func TestFixedSacramentoDefaults(t *testing.T) {
	if defaultSettings.LocationLabel != "Sacramento, CA" {
		t.Fatalf("location %q", defaultSettings.LocationLabel)
	}
	if defaultSettings.TimeZone != "America/Los_Angeles" {
		t.Fatalf("timezone %q", defaultSettings.TimeZone)
	}
	if defaultSettings.Method != "NorthAmerica" {
		t.Fatalf("method %q", defaultSettings.Method)
	}
	if defaultSettings.Asr != "standard" {
		t.Fatalf("asr %q", defaultSettings.Asr)
	}
}

func TestBuildScheduleSacramento(t *testing.T) {
	now := time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC)
	sched := buildSchedule(defaultSettings, now)
	if !sched.OK {
		t.Fatal("expected Sacramento schedule to calculate")
	}
	if len(sched.Slots) != 6 {
		t.Fatalf("got %d slots, want 6", len(sched.Slots))
	}
	if sched.Next.Label == "" {
		t.Fatal("expected a next prayer")
	}
}

func TestNextPrayerSkipsSunrise(t *testing.T) {
	now := time.Date(2026, 12, 19, 14, 30, 0, 0, time.UTC) // 6:30 AM PST
	sched := buildSchedule(defaultSettings, now)
	if !sched.OK {
		t.Fatal("expected schedule")
	}
	if sched.Next.Key == "sunrise" {
		t.Fatal("sunrise should not be the next prayer")
	}
	if sched.Next.Key != "dhuhr" && sched.Next.Key != "fajr" {
		t.Fatalf("next prayer %q", sched.Next.Key)
	}
}

func TestAfterIshaHighlightsTomorrowFajr(t *testing.T) {
	now := time.Date(2026, 12, 20, 7, 30, 0, 0, time.UTC) // 11:30 PM PST
	sched := buildSchedule(defaultSettings, now)
	if !sched.OK {
		t.Fatal("expected schedule")
	}
	if sched.Next.Key != "fajr" {
		t.Fatalf("after Isha next should be Fajr, got %q", sched.Next.Key)
	}
	if !sched.Next.Time.After(now) {
		t.Fatal("tomorrow Fajr should be after now")
	}
}

func TestPrayerTimeFormatHasSpace(t *testing.T) {
	got := formatPrayerTime(defaultSettings, time.Date(2026, 12, 19, 12, 53, 0, 0, time.UTC))
	if got != "4:53 AM" {
		t.Fatalf("got %q, want 4:53 AM", got)
	}
}

func TestHijriUsesLocalCalendarDay(t *testing.T) {
	// 8:26 PM PST on Dec 19 is already Dec 20 in UTC.
	now := time.Date(2026, 12, 20, 4, 26, 0, 0, time.UTC)
	got := formatHijri(defaultSettings, now)
	if got != "10 Rajab 1448 AH" {
		t.Fatalf("got %q, want 10 Rajab 1448 AH", got)
	}
}

func TestTomorrowFajrAcrossDST(t *testing.T) {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 7, 23, 30, 0, 0, loc)
	sched := buildSchedule(defaultSettings, now)
	if !sched.OK {
		t.Fatal("expected schedule")
	}
	if sched.Next.Key != "fajr" {
		t.Fatalf("got next %q", sched.Next.Key)
	}
	nextLocal := sched.Next.Time.In(loc)
	if nextLocal.Year() != 2026 || nextLocal.Month() != 3 || nextLocal.Day() != 8 {
		t.Fatalf("tomorrow Fajr landed on %s", nextLocal)
	}
}

func TestInvalidLocationUnavailable(t *testing.T) {
	s := defaultSettings
	s.Latitude = 999
	if buildSchedule(s, time.Now()).OK {
		t.Fatal("invalid latitude should fail")
	}
}

func TestHijriLabel(t *testing.T) {
	label := formatHijri(defaultSettings, time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC))
	if label == "" {
		t.Fatal("expected hijri label")
	}
}

func TestNextHolidayAfterRajab(t *testing.T) {
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	got := formatNextHoliday(defaultSettings, now)
	if got != "Isra and Mi'raj · Jan 5" {
		t.Fatalf("got %q", got)
	}
}

func TestNextHolidayOnTheDay(t *testing.T) {
	now := time.Date(2027, 1, 5, 20, 0, 0, 0, time.UTC)
	got := formatNextHoliday(defaultSettings, now)
	if got != "Isra and Mi'raj today" {
		t.Fatalf("got %q", got)
	}
}

func TestNextHolidayAfterIsra(t *testing.T) {
	now := time.Date(2027, 1, 6, 20, 0, 0, 0, time.UTC)
	got := formatNextHoliday(defaultSettings, now)
	if got != "Ramadan · Feb 8" {
		t.Fatalf("got %q", got)
	}
}

func TestDisplayTimeAfterIshaUsesTomorrowFajr(t *testing.T) {
	now := time.Date(2026, 12, 20, 7, 30, 0, 0, time.UTC) // 11:30 PM PST
	sched := buildSchedule(defaultSettings, now)
	if !sched.OK {
		t.Fatal("expected schedule")
	}
	var fajr prayerSlot
	for _, slot := range sched.Slots {
		if slot.Key == "fajr" {
			fajr = slot
			break
		}
	}
	shown := displayTime(sched, fajr)
	if !shown.Equal(sched.Next.Time) {
		t.Fatalf("highlighted Fajr time %s != next prayer %s", shown, sched.Next.Time)
	}
	if !shown.After(now) {
		t.Fatalf("highlighted Fajr time %s is in the past", shown)
	}
}

func TestHanafiAsrIsLaterThanStandard(t *testing.T) {
	standard := defaultSettings
	hanafi := defaultSettings
	hanafi.Asr = "hanafi"
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	a, err := calculateTimes(standard, now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := calculateTimes(hanafi, now)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Asr.After(a.Asr) {
		t.Fatalf("hanafi Asr %s should be after standard %s", b.Asr, a.Asr)
	}
}

func TestUmmAlQuraMethodDiffersFromNorthAmerica(t *testing.T) {
	umm := defaultSettings
	umm.Method = "UmmAlQura"
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	a, err := calculateTimes(defaultSettings, now)
	if err != nil {
		t.Fatal(err)
	}
	b, err := calculateTimes(umm, now)
	if err != nil {
		t.Fatal(err)
	}
	if a.Fajr.Equal(b.Fajr) {
		t.Fatal("UmmAlQura and NorthAmerica Fajr should differ")
	}
}

func TestTimeZoneSettingControlsFormatting(t *testing.T) {
	s := defaultSettings
	s.TimeZone = "UTC"
	ts := time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC)
	if got := formatPrayerTime(s, ts); got != "4:00 PM" {
		t.Fatalf("UTC format got %q, want 4:00 PM", got)
	}
	if got := formatPrayerTime(defaultSettings, ts); got != "8:00 AM" {
		t.Fatalf("LA format got %q, want 8:00 AM", got)
	}
}

func TestInvalidTimeZoneFails(t *testing.T) {
	s := defaultSettings
	s.TimeZone = "Not/AZone"
	if buildSchedule(s, time.Now()).OK {
		t.Fatal("invalid timezone should fail")
	}
}

func TestUnavailableMessageUsesLocationLabel(t *testing.T) {
	s := defaultSettings
	s.LocationLabel = "Invalid Location"
	if got := unavailableMessage(s); got != "Cannot calculate prayer times for Invalid Location." {
		t.Fatalf("got %q", got)
	}
}
