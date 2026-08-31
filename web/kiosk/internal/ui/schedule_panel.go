package ui

import (
	"strings"
)

// ScheduleEntry is one prayer row.
type ScheduleEntry struct {
	Prayer string // "Fajr"
	Time   string // formatted in config tz, e.g. "4:53 AM"
	IsNext bool
}

// RenderSchedule returns the schedule screen as styled ANSI lines.
// next is the name of the prayer to highlight; it's bolded + accent-colored.
func RenderSchedule(title string, entries []ScheduleEntry, width int) []string {
	var lines []string
	lines = append(lines, Center(StyleText(strings.ToUpper(title), colText, true), width))
	lines = append(lines, "")

	for _, e := range entries {
		name := e.Prayer
		timeStr := e.Time
		var line string
		if e.IsNext {
			line = StyleText(name, colAccent, true) + "  " + StyleText(timeStr, colAccent, true) + "  ← next"
		} else {
			line = StyleText(name, colText, false) + "  " + StyleText(timeStr, colMuted, false)
		}
		// Center the composed row.
		lines = append(lines, Center(line, width))
	}

	return lines
}
