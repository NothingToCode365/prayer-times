package main

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
	"os/exec"

	"github.com/creack/pty"
	"github.com/hinshun/vt10x"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
)

type htopView struct {
	cmd          *exec.Cmd
	ptmx         *os.File
	vt           vt10x.Terminal
	face         font.Face
	img          *image.RGBA
	width        int
	height       int
	cols, rows   int
	cellW, cellH int
}

func startHtop(width, height int) (*htopView, error) {
	if _, err := exec.LookPath("htop"); err != nil {
		return nil, fmt.Errorf("htop not found")
	}
	ttf, err := opentype.Parse(gomono.TTF)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(ttf, &opentype.FaceOptions{Size: 10, DPI: 72})
	if err != nil {
		return nil, err
	}
	cols, rows, cellW, cellH := termGeometry(face, width, height)
	if cols < 40 || rows < 12 {
		face.Close()
		return nil, fmt.Errorf("panel too small for htop (%dx%d cells)", cols, rows)
	}

	cmd := exec.Command("htop")
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	if err != nil {
		face.Close()
		return nil, err
	}
	vt := vt10x.New(vt10x.WithSize(cols, rows), vt10x.WithWriter(ptmx))
	go func() { _, _ = io.Copy(vt, ptmx) }()
	return &htopView{
		cmd:    cmd,
		ptmx:   ptmx,
		vt:     vt,
		face:   face,
		img:    image.NewRGBA(image.Rect(0, 0, width, height)),
		width:  width,
		height: height,
		cols:   cols,
		rows:   rows,
		cellW:  cellW,
		cellH:  cellH,
	}, nil
}

func (v *htopView) render() *image.RGBA {
	v.vt.Lock()
	defer v.vt.Unlock()
	renderCellsInto(v.img, v.cellW, v.cellH, v.face, func(x, y int) (rune, color.Color, color.Color) {
		if x >= v.cols || y >= v.rows {
			return ' ', color.White, color.Black
		}
		g := v.vt.Cell(x, y)
		return g.Char, vtColor(g.FG), vtColor(g.BG)
	})
	return v.img
}

func (v *htopView) close() {
	if v.cmd != nil && v.cmd.Process != nil {
		_ = v.cmd.Process.Kill()
		_, _ = v.cmd.Process.Wait()
	}
	if v.ptmx != nil {
		_ = v.ptmx.Close()
	}
	if v.face != nil {
		v.face.Close()
	}
}

func vtColor(c vt10x.Color) color.RGBA {
	switch c {
	case vt10x.DefaultFG:
		return color.RGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff}
	case vt10x.DefaultBG, vt10x.DefaultCursor:
		return color.RGBA{A: 0xff}
	}
	if c < 16 {
		return ansi16[c]
	}
	if c < 256 {
		return xterm256(uint8(c))
	}
	v := uint32(c)
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

var ansi16 = [16]color.RGBA{
	{A: 0xff},
	{R: 0xcd, A: 0xff},
	{G: 0xcd, A: 0xff},
	{R: 0xcd, G: 0xcd, A: 0xff},
	{B: 0xee, A: 0xff},
	{R: 0xcd, B: 0xcd, A: 0xff},
	{G: 0xcd, B: 0xcd, A: 0xff},
	{R: 0xe5, G: 0xe5, B: 0xe5, A: 0xff},
	{R: 0x7f, G: 0x7f, B: 0x7f, A: 0xff},
	{R: 0xff, A: 0xff},
	{G: 0xff, A: 0xff},
	{R: 0xff, G: 0xff, A: 0xff},
	{R: 0x5c, G: 0x5c, B: 0xff, A: 0xff},
	{R: 0xff, B: 0xff, A: 0xff},
	{G: 0xff, B: 0xff, A: 0xff},
	{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
}

func xterm256(c uint8) color.RGBA {
	if c < 16 {
		return ansi16[c]
	}
	if c >= 232 {
		g := 8 + (c-232)*10
		return color.RGBA{R: g, G: g, B: g, A: 0xff}
	}
	c -= 16
	levels := [6]uint8{0, 95, 135, 175, 215, 255}
	return color.RGBA{
		R: levels[c/36],
		G: levels[(c%36)/6],
		B: levels[c%6],
		A: 0xff,
	}
}
