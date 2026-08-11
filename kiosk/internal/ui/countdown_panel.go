package ui

import (
	"fmt"
	"strings"
	"time"
)

// CountdownData is everything the countdown panel needs to render.
type CountdownData struct {
	PrayerName  string
	PrayerTime  string // formatted in config tz, e.g. "4:54 AM"
	Remaining   time.Duration
	Gregorian   string // e.g. "Sunday, August 9, 2026"
	Clock       string // e.g. "11:53 PM"
	Hijri       string // e.g. "Safar 26, 1448 AH"
}

// formatCountdown renders a duration as HH:MM:SS (clamped at 0).
func formatCountdown(d time.Duration) string {
	total := int64(d.Seconds())
	if total < 0 {
		total = 0
	}
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// RenderCountdown returns the full countdown screen as styled ANSI lines,
// ready for RenderFrame. width = terminal columns.
func RenderCountdown(d CountdownData, width int) []string {
	var lines []string

	// Header: Gregorian + clock, Hijri below (accent green).
	lines = append(lines,
		Center(StyleText(d.Gregorian, colMuted, false), width),
		Center(StyleText(d.Hijri, colAccentAlt, false), width),
		"",
	)

	// Prayer name (uppercase, accent).
	lines = append(lines, Center(StyleText(strings.ToUpper(d.PrayerName), colAccent, true), width))
	lines = append(lines, "")

	// Big block-digit countdown — the hero element.
	digits := RenderDigits(formatCountdown(d.Remaining))
	for _, row := range digits {
		lines = append(lines, Center(StyleText(row, colText, true), width))
	}
	lines = append(lines, "")

	// Next prayer time.
	lines = append(lines, Center(StyleText(d.PrayerTime, colMuted, false), width))

	return lines
}
