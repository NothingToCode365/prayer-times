package main

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
)

func termGeometry(face font.Face, width, height int) (cols, rows, cellW, cellH int) {
	cellW = font.MeasureString(face, "M").Ceil()
	m := face.Metrics()
	cellH = m.Height.Ceil()
	if cellH <= 0 {
		cellH = m.Ascent.Ceil() + m.Descent.Ceil()
	}
	if cellW < 1 {
		cellW = 1
	}
	if cellH < 1 {
		cellH = 1
	}
	return width / cellW, height / cellH, cellW, cellH
}

func renderCells(width, height, cellW, cellH int, face font.Face, cell func(x, y int) (rune, color.Color, color.Color)) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	renderCellsInto(img, cellW, cellH, face, cell)
	return img
}

func renderCellsInto(img *image.RGBA, cellW, cellH int, face font.Face, cell func(x, y int) (rune, color.Color, color.Color)) {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	draw.Draw(img, img.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	if cellW < 1 || cellH < 1 {
		return
	}
	cols := width / cellW
	rows := height / cellH
	ascent := face.Metrics().Ascent.Ceil()
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			ch, fg, bg := cell(x, y)
			rect := image.Rect(x*cellW, y*cellH, (x+1)*cellW, (y+1)*cellH)
			draw.Draw(img, rect, image.NewUniform(bg), image.Point{}, draw.Src)
			if ch == 0 || ch == ' ' {
				continue
			}
			drawString(img, face, string(ch), fg, x*cellW, y*cellH+ascent)
		}
	}
}
