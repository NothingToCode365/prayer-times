package main

import (
	"image"
	"image/color"
	"testing"

	"golang.org/x/image/font/basicfont"
)

func TestTermGeometryBasicFont(t *testing.T) {
	cols, rows, cw, ch := termGeometry(basicfont.Face7x13, 480, 320)
	if cw != 7 || ch != 13 {
		t.Fatalf("cell %dx%d, want 7x13", cw, ch)
	}
	if cols != 68 || rows != 24 {
		t.Fatalf("grid %dx%d, want 68x24", cols, rows)
	}
}

func TestRenderCellsDrawsGlyph(t *testing.T) {
	face := basicfont.Face7x13
	img := renderCells(14, 13, 7, 13, face, func(x, y int) (rune, color.Color, color.Color) {
		if x == 0 && y == 0 {
			return 'X', color.White, color.Black
		}
		return ' ', color.White, color.Black
	})
	if !hasNonBlack(img) {
		t.Fatal("expected drawn pixels for 'X'")
	}
}

func hasNonBlack(img *image.RGBA) bool {
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 || img.Pix[i+1] != 0 || img.Pix[i+2] != 0 {
			return true
		}
	}
	return false
}
