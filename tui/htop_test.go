package main

import (
	"image/color"
	"testing"

	"github.com/hinshun/vt10x"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
)

func TestVTColorDefaults(t *testing.T) {
	fg := vtColor(vt10x.DefaultFG)
	if fg.R == 0 && fg.G == 0 && fg.B == 0 {
		t.Fatal("default FG should not be black")
	}
	bg := vtColor(vt10x.DefaultBG)
	if bg.R != 0 || bg.G != 0 || bg.B != 0 {
		t.Fatalf("default BG should be black, got %v", bg)
	}
}

func TestVTColorANSI(t *testing.T) {
	red := vtColor(vt10x.Red)
	if red.R == 0 || red.G != 0 || red.B != 0 {
		t.Fatalf("ANSI red: %v", red)
	}
}

func TestGomonoFitsPanel(t *testing.T) {
	ttf, err := opentype.Parse(gomono.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(ttf, &opentype.FaceOptions{Size: 10, DPI: 72})
	if err != nil {
		t.Fatal(err)
	}
	defer face.Close()
	cols, rows, _, _ := termGeometry(face, 480, 320)
	if cols < 40 || rows < 12 {
		t.Fatalf("gomono 10pt on 480x320 is %dx%d, want at least 40x12", cols, rows)
	}
}

func TestXterm256Gray(t *testing.T) {
	c := xterm256(232)
	if c.R != 8 || c.G != 8 || c.B != 8 {
		t.Fatalf("gray 232: %v", c)
	}
	cube := xterm256(16) // 0,0,0 in the 6^3 cube
	if cube != (color.RGBA{A: 0xff}) {
		t.Fatalf("cube 16 should be black, got %v", cube)
	}
}
