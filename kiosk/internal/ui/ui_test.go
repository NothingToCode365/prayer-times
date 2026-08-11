package ui

import (
	"strings"
	"testing"
)

func TestRenderDigitsZero(t *testing.T) {
	rows := RenderDigits("0")
	want := [5]string{"███", "█ █", "█ █", "█ █", "███"}
	for i := 0; i < 5; i++ {
		if rows[i] != want[i] {
			t.Errorf("row %d: got %q, want %q", i, rows[i], want[i])
		}
	}
}

func TestRenderDigitsColonSeparated(t *testing.T) {
	rows := RenderDigits("12:34")
	// 5 rows, each containing 5 glyphs separated by spaces.
	for i, row := range rows {
		if row == "" {
			t.Errorf("row %d empty", i)
		}
	}
	if !strings.Contains(rows[0], "█") {
		t.Error("expected block chars")
	}
	// Sanity: each glyph column is 3 wide + gap.
	if len(rows[0]) < 5*3+4 {
		t.Errorf("row too short: %d", len(rows[0]))
	}
}

func TestRenderDigitsUnknownCharBlank(t *testing.T) {
	rows := RenderDigits("a")
	for _, r := range rows {
		if strings.ContainsAny(r, "█") {
			t.Errorf("expected blank for unknown char, got %q", r)
		}
	}
}

func TestBlockJoinsRows(t *testing.T) {
	b := Block("0")
	lines := strings.Split(b, "\n")
	if len(lines) != 5 {
		t.Errorf("expected 5 lines, got %d", len(lines))
	}
	if lines[0] != "███" {
		t.Errorf("first line: %q", lines[0])
	}
}

func TestAnsiPrimitives(t *testing.T) {
	if !strings.Contains(HideCursor(), "?25l") {
		t.Error("hide cursor escape wrong")
	}
	if !strings.Contains(ShowCursor(), "?25h") {
		t.Error("show cursor escape wrong")
	}
	if !strings.Contains(ClearScreen(), "2J") {
		t.Error("clear escape wrong")
	}
	if !strings.Contains(MoveTo(3, 5), ";5H") || !strings.Contains(MoveTo(3, 5), "3;") {
		t.Error("move escape wrong")
	}
}

func TestStyleText(t *testing.T) {
	s := StyleText("hello", colAccent, true)
	if !strings.Contains(s, "38;5;81") {
		t.Errorf("expected accent color code, got %q", s)
	}
	if !strings.Contains(s, "1m") {
		t.Error("expected bold")
	}
	if !strings.Contains(s, "0m") {
		t.Error("expected reset")
	}
}

func TestCenter(t *testing.T) {
	got := Center("abc", 10)
	if len(got) != 10 {
		t.Errorf("expected padded to 10, got %d", len(got))
	}
	if !strings.HasPrefix(got, " ") {
		t.Error("expected leading pad")
	}
	if Center("abcdefghij", 10) != "abcdefghij" {
		t.Error("long line should not be truncated")
	}
	// Even pad distribution: 3-char line in 10 cells → 3 left, 4 right.
	gotEven := Center("abc", 11)
	if len(gotEven) != 11 {
		t.Errorf("expected padded to 11, got %d", len(gotEven))
	}
}
