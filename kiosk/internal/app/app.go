// Package app wires config, prayer computation, and the UI renderers into a
// ticker-driven kiosk loop. The loop logic is pure (no terminal I/O) so it's
// fully unit-testable; cmd/prayer-times does the actual terminal writes.
package app

import (
	"time"

	"github.com/nothingasis/prayer-times/kiosk/internal/config"
	"github.com/nothingasis/prayer-times/kiosk/internal/prayer"
	"github.com/nothingasis/prayer-times/kiosk/internal/ui"
)

// Panel identifies the currently displayed screen.
type Panel int

const (
	PanelCountdown Panel = iota
	PanelSchedule
)

// State is the full kiosk state at a tick.
type State struct {
	Panel      Panel
	Now        time.Time
	Next       prayer.Prayer
	NextTime   time.Time
	Countdown  time.Duration
	Schedule   []ui.ScheduleEntry
	Gregorian  string
	Clock      string
	Hijri      string
}

// TermSize is the terminal dimensions (columns, rows) for rendering.
type TermSize struct {
	Width, Height int
}

// App holds config + loop timing. Safe to construct once.
type App struct {
	cfg config.Config
	// switchAt is the wall-clock time the panel should switch.
	switchAt time.Time
	panel    Panel
}

// New creates an App with the given config, starting on the countdown panel.
func New(cfg config.Config) *App {
	return &App{cfg: cfg, panel: PanelCountdown}
}

// panelSeconds returns how long the current panel should stay up.
func (a *App) panelSeconds() int {
	if a.panel == PanelSchedule {
		return a.cfg.ScheduleSeconds
	}
	return a.cfg.CountdownSeconds
}

// Tick advances the clock by one second (or any interval) and returns the
// state to render. Pure — no terminal I/O.
func (a *App) Tick(now time.Time) (State, error) {
	// Advance panel rotation.
	if a.switchAt.IsZero() {
		a.switchAt = now.Add(time.Duration(a.panelSeconds()) * time.Second)
	}
	if !now.Before(a.switchAt) {
		if a.panel == PanelCountdown {
			a.panel = PanelSchedule
		} else {
			a.panel = PanelCountdown
		}
		a.switchAt = now.Add(time.Duration(a.panelSeconds()) * time.Second)
	}

	times, err := prayer.GetTimes(a.cfg, now)
	if err != nil {
		return State{}, err
	}
	nextTime, next, err := prayer.NextPrayerTime(a.cfg, times, now)
	if err != nil {
		return State{}, err
	}

	hijri, err := prayer.GetHijriDate(now)
	if err != nil {
		return State{}, err
	}

	st := State{
		Panel:     a.panel,
		Now:       now,
		Next:      next,
		NextTime:  nextTime,
		Countdown: nextTime.Sub(now),
		Gregorian: now.Format("Monday, January 2, 2006"),
		Clock:     now.Format("3:04 PM"),
		Hijri:     hijri.Label,
	}

	// Build schedule rows.
	sched, err := prayer.Schedule(a.cfg, now)
	if err != nil {
		return State{}, err
	}
	for _, e := range sched {
		st.Schedule = append(st.Schedule, ui.ScheduleEntry{
			Prayer: prayer.Labels[e.Prayer],
			Time:   prayer.FormatTime(e.Time, a.cfg.Timezone),
			IsNext: e.Prayer == next,
		})
	}

	return st, nil
}

// Render produces the styled ANSI lines for the current state.
func (a *App) Render(st State, size TermSize) []string {
	switch st.Panel {
	case PanelSchedule:
		return ui.RenderSchedule("Today's Prayers", st.Schedule, size.Width)
	default:
		return ui.RenderCountdown(ui.CountdownData{
			PrayerName: prayer.Labels[st.Next],
			PrayerTime: prayer.FormatTime(st.NextTime, a.cfg.Timezone),
			Remaining:  st.Countdown,
			Gregorian:  st.Gregorian,
			Clock:      st.Clock,
			Hijri:      st.Hijri,
		}, size.Width)
	}
}
