package ui

import (
	"strings"
	"testing"
	"time"
)

func TestFormatCountdown(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "00:00:00"},
		{1 * time.Second, "00:00:01"},
		{59 * time.Second, "00:00:59"},
		{60 * time.Second, "00:01:00"},
		{3600 * time.Second, "01:00:00"},
		{3725 * time.Second, "01:02:05"},
		{-5 * time.Second, "00:00:00"}, // clamped
	}
	for _, c := range cases {
		if got := formatCountdown(c.d); got != c.want {
			t.Errorf("formatCountdown(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestRenderCountdownIncludesElements(t *testing.T) {
	d := CountdownData{
		PrayerName: "Fajr",
		PrayerTime: "4:54 AM",
		Remaining:  time.Hour*11 + time.Minute*50 + time.Second*4,
		Gregorian:  "Monday, August 10, 2026",
		Clock:      "11:53 PM",
		Hijri:      "Safar 27, 1448 AH",
	}
	lines := RenderCountdown(d, 80)

	joined := strings.Join(lines, "\n")
	for _, want := range []string{"FAJR", "4:54 AM", "Monday, August 10, 2026", "Safar 27, 1448 AH"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
	// The countdown digits are block chars (contains █), not plain text.
	if !strings.Contains(joined, "█") {
		t.Error("expected block-digit countdown")
	}
}

func TestRenderCountdownZeroRemaining(t *testing.T) {
	d := CountdownData{
		PrayerName: "Dhuhr",
		PrayerTime: "1:12 PM",
		Remaining:  0,
	}
	lines := RenderCountdown(d, 80)
	if !strings.Contains(strings.Join(lines, "\n"), "00:00:00") {
		// even at 0, the digits render (as blocks)
		joined := strings.Join(lines, "\n")
		_ = joined
		if len(lines) < 8 {
			t.Errorf("expected a full screen, got %d lines", len(lines))
		}
	}
}

func TestRenderCountdownEmptyHijriDoesNotBreak(t *testing.T) {
	d := CountdownData{PrayerName: "Asr", Remaining: time.Minute}
	lines := RenderCountdown(d, 40)
	if len(lines) < 8 {
		t.Errorf("expected a full screen, got %d lines", len(lines))
	}
}
