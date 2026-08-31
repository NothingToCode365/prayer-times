package prayer

import (
	"testing"
	"time"
)

func TestHijriDateKnownValue(t *testing.T) {
	// Matches the JS web app's verified Intl output: 2026-08-09 → Safar 26, 1448 AH
	h, err := GetHijriDate(time.Date(2026, 8, 9, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("hijri: %v", err)
	}
	if h.Day != 26 {
		t.Errorf("day: got %d, want 26", h.Day)
	}
	if h.Month != "Safar" {
		t.Errorf("month: got %q, want Safar", h.Month)
	}
	if h.Year != 1448 {
		t.Errorf("year: got %d, want 1448", h.Year)
	}
	if h.Label != "Safar 26, 1448 AH" {
		t.Errorf("label: got %q", h.Label)
	}
}

func TestHijriDateShape(t *testing.T) {
	h, err := GetHijriDate(time.Now())
	if err != nil {
		t.Fatalf("hijri: %v", err)
	}
	if h.Day < 1 || h.Day > 30 {
		t.Errorf("day out of range: %d", h.Day)
	}
	if h.Year < 1400 {
		t.Errorf("year implausible: %d", h.Year)
	}
	if len(h.Label) == 0 {
		t.Error("empty label")
	}
}

func TestHijriMonthBoundary(t *testing.T) {
	// 1 Ramadan 1447 (approximately) should map to Ramadan.
	// 2026-03-11 is ~1 Ramadan 1447 per Umm al-Qura.
	h, err := GetHijriDate(time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("hijri: %v", err)
	}
	if h.Month != "Ramadan" {
		t.Errorf("expected Ramadan, got %q (day %d)", h.Month, h.Day)
	}
}
