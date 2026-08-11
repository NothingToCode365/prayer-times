package ui

import "strings"

// Block-digit rendering: each digit is a 3×5 grid of characters, using the
// full-width block char '█' for filled cells and spaces for empty ones.
// Font-size independent — renders huge on any terminal, regardless of font.

// digitGrids holds the 3×5 pattern for each digit 0-9 (5 rows, each 3 chars).
var digitGrids = [10][5]string{}

func init() {
	// 0
	digitGrids[0] = [5]string{"███", "█ █", "█ █", "█ █", "███"}
	// 1
	digitGrids[1] = [5]string{" █ ", "██ ", " █ ", " █ ", "███"}
	// 2
	digitGrids[2] = [5]string{"███", "  █", "███", "█  ", "███"}
	// 3
	digitGrids[3] = [5]string{"███", "  █", "███", "  █", "███"}
	// 4
	digitGrids[4] = [5]string{"█ █", "█ █", "███", "  █", "  █"}
	// 5
	digitGrids[5] = [5]string{"███", "█  ", "███", "  █", "███"}
	// 6
	digitGrids[6] = [5]string{"███", "█  ", "███", "█ █", "███"}
	// 7
	digitGrids[7] = [5]string{"███", "  █", "  █", "  █", "  █"}
	// 8
	digitGrids[8] = [5]string{"███", "█ █", "███", "█ █", "███"}
	// 9
	digitGrids[9] = [5]string{"███", "█ █", "███", "  █", "███"}
}

// RenderDigits renders a string of digits (and ':') as block characters.
// Each output row is one string; a 1-char gap separates digit columns.
// Returns 5 rows.
func RenderDigits(s string) []string {
	rows := make([]string, 5)
	for _, r := range s {
		var grid [5]string
		if r == ':' {
			grid = [5]string{"   ", " █ ", "   ", " █ ", "   "}
		} else if r >= '0' && r <= '9' {
			grid = digitGrids[r-'0']
		} else {
			grid = [5]string{"   ", "   ", "   ", "   ", "   "}
		}
		for i := 0; i < 5; i++ {
			if rows[i] != "" {
				rows[i] += " "
			}
			rows[i] += grid[i]
		}
	}
	return rows
}

// Block returns the combined block string (newline-joined).
func Block(s string) string {
	return strings.Join(RenderDigits(s), "\n")
}
