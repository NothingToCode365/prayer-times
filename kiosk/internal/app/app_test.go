package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nothingasis/prayer-times/kiosk/internal/config"
)

func laTime(y int, mo time.Month, d, h, mi int) time.Time {
	loc, _ := time.LoadLocation("America/Los_Angeles")
	return time.Date(y, mo, d, h, mi, 0, 0, loc)
}

func TestTickCountdownData(t *testing.T) {
	a := New(config.Default())
	now := laTime(2026, 8, 9, 14, 0) // 2 PM — next is Asr
	st, err := a.Tick(now)
	if err != nil {
		t.Fatal(err)
	}
	if st.Panel != PanelCountdown {
		t.Errorf("expected countdown panel, got %v", st.Panel)
	}
	if st.Next != "asr" {
		t.Errorf("expected asr, got %s", st.Next)
	}
	if st.Countdown <= 0 {
		t.Errorf("countdown should be positive, got %v", st.Countdown)
	}
	if !strings.Contains(st.Gregorian, "2026") {
		t.Errorf("gregorian: %q", st.Gregorian)
	}
	if !strings.Contains(st.Hijri, "AH") {
		t.Errorf("hijri: %q", st.Hijri)
	}
}

func TestPanelRotation(t *testing.T) {
	a := New(config.Default())
	now := laTime(2026, 8, 9, 14, 0)
	// First tick establishes the switch time (countdown_seconds = 30).
	if _, err := a.Tick(now); err != nil {
		t.Fatal(err)
	}
	// 31s later → schedule panel.
	st, err := a.Tick(now.Add(31 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if st.Panel != PanelSchedule {
		t.Errorf("expected schedule after 31s, got %v", st.Panel)
	}
	if len(st.Schedule) != 5 {
		t.Errorf("expected 5 schedule rows, got %d", len(st.Schedule))
	}
	// Another schedule_seconds (15) + 1 → back to countdown.
	st, err = a.Tick(now.Add(31*time.Second + 16*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if st.Panel != PanelCountdown {
		t.Errorf("expected countdown after schedule window, got %v", st.Panel)
	}
}

func TestRenderCountdownUsesBlockDigits(t *testing.T) {
	a := New(config.Default())
	now := laTime(2026, 8, 9, 14, 0)
	st, err := a.Tick(now)
	if err != nil {
		t.Fatal(err)
	}
	lines := a.Render(st, TermSize{Width: 80, Height: 24})
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "█") {
		t.Error("countdown should use block digits")
	}
	if !strings.Contains(joined, "ASR") {
		t.Errorf("expected prayer name ASR, got:\n%s", joined)
	}
}

func TestRenderSchedulePanel(t *testing.T) {
	a := New(config.Default())
	now := laTime(2026, 8, 9, 14, 0)
	// Force schedule panel by fast-forwarding.
	if _, err := a.Tick(now); err != nil {
		t.Fatal(err)
	}
	st, err := a.Tick(now.Add(31 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	lines := a.Render(st, TermSize{Width: 80, Height: 24})
	joined := strings.Join(lines, "\n")
	// ANSI codes split visible text; strip them for assertions.
	plain := stripANSI(joined)
	if !strings.Contains(plain, "TODAY'S PRAYERS") {
		t.Errorf("expected title, got:\n%s", plain)
	}
	if !strings.Contains(plain, "Isha") {
		t.Errorf("expected all prayers, got:\n%s", plain)
	}
}

// stripANSI removes escape sequences so text assertions work on styled output.
func stripANSI(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		if r == '\x1b' {
			in = true
			continue
		}
		if in {
			if r == 'm' {
				in = false
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
