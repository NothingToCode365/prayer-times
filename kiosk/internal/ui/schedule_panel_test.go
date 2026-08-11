package ui

import (
	"strings"
	"testing"
)

func TestRenderScheduleRows(t *testing.T) {
	entries := []ScheduleEntry{
		{Prayer: "Fajr", Time: "4:53 AM"},
		{Prayer: "Dhuhr", Time: "1:12 PM"},
		{Prayer: "Asr", Time: "4:59 PM", IsNext: true},
		{Prayer: "Maghrib", Time: "8:07 PM"},
		{Prayer: "Isha", Time: "9:28 PM"},
	}
	lines := RenderSchedule("Today's Prayers", entries, 80)
	joined := strings.Join(lines, "\n")

	for _, want := range []string{"Fajr", "Dhuhr", "Asr", "Maghrib", "Isha", "4:53 AM", "9:28 PM"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in:\n%s", want, joined)
		}
	}
	// Next prayer highlighted: accent color code for Asr row + marker.
	if !strings.Contains(joined, "38;5;81") {
		t.Error("expected accent color for next prayer")
	}
	if !strings.Contains(joined, "← next") {
		t.Error("expected 'next' marker")
	}
}

func TestRenderScheduleHighlightsOnlyNext(t *testing.T) {
	entries := []ScheduleEntry{
		{Prayer: "Fajr", Time: "4:53 AM"},
		{Prayer: "Dhuhr", Time: "1:12 PM", IsNext: true},
	}
	lines := RenderSchedule("Today's Prayers", entries, 60)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "38;5;81") {
		t.Error("expected highlight")
	}
	// Exactly one '← next'.
	if c := strings.Count(joined, "← next"); c != 1 {
		t.Errorf("expected exactly 1 next marker, got %d", c)
	}
}

func TestRenderScheduleEmpty(t *testing.T) {
	lines := RenderSchedule("Today's Prayers", nil, 60)
	if len(lines) < 2 {
		t.Errorf("expected header even when empty, got %d lines", len(lines))
	}
}
