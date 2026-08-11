// Package ui renders the kiosk screens using raw ANSI escape codes.
// No TUI framework: a wall display needs hide-cursor, clear, color, and
// positioning — that's it. Dark high-contrast theme, night-friendly.
package ui

import (
	"fmt"
	"strings"
)

// ANSI escape sequences.
const (
	esc       = "\x1b["
	reset     = esc + "0m"
	hideCur   = esc + "?25l"
	showCur   = esc + "?25h"
	clearScr  = esc + "2J"
	home      = esc + "H"
	boldOn    = esc + "1m"
)

// 256-color helpers (foreground fg, background bg).
func fg(c int) string  { return fmt.Sprintf("%s38;5;%dm", esc, c) }
func bg(c int) string  { return fmt.Sprintf("%s48;5;%dm", esc, c) }

// Dark theme palette (256-color indices — close to our web tokens).
const (
	colBG        = 0   // near-black
	colSurface   = 235 // slightly lighter
	colText      = 255 // near-white
	colMuted     = 245 // gray
	colAccent    = 81  // light blue (countdown, next highlight)
	colAccentAlt = 114 // green (hijri/date)
	colBorder    = 240 // hairlines
)

// HideCursor, ShowCursor, ClearScreen.
func HideCursor() string { return hideCur }
func ShowCursor() string { return showCur }
func ClearScreen() string { return clearScr + home }

// MoveTo positions the cursor (1-based row, col).
func MoveTo(row, col int) string { return fmt.Sprintf("%s%d;%dH", esc, row, col) }

// Paint applies a style to text. Empty style → plain.
func Paint(text, style string) string {
	if style == "" {
		return text
	}
	return style + text + reset
}

// StyleText wraps text with a 256-color fg + optional bold.
func StyleText(text string, color int, bold bool) string {
	s := fg(color)
	if bold {
		s += boldOn
	}
	return Paint(text, s)
}

// StyleBg wraps text with a background color.
func StyleBg(text string, color int) string {
	return Paint(text, bg(color))
}

// RenderFrame renders a full screen into a byte slice: clear, position,
// content lines (already styled), no cursor.
func RenderFrame(lines []string, width, height int) string {
	var b strings.Builder
	b.WriteString(ClearScreen())
	b.WriteString(hideCur)
	// Center horizontally: pad lines to width, then position.
	for i, line := range lines {
		if i >= height {
			break
		}
		b.WriteString(MoveTo(i+1, 1))
		b.WriteString(line)
	}
	return b.String()
}

// Center pads a line so it's horizontally centered in `width` cells.
func Center(line string, width int) string {
	if len(line) >= width {
		return line
	}
	pad := width - len(line)
	left := pad / 2
	right := pad - left
	return strings.Repeat(" ", left) + line + strings.Repeat(" ", right)
}
