package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func decodeBackground() (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(mosqueJPEG))
	return img, err
}

func prepareBackground(width, height int, src image.Image) *image.RGBA {
	if src == nil {
		return nil
	}
	sb := src.Bounds()
	scale := math.Max(float64(width)/float64(sb.Dx()), float64(height)/float64(sb.Dy()))
	w := int(float64(sb.Dx()) * scale)
	h := int(float64(sb.Dy()) * scale)
	tmp := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(tmp, tmp.Bounds(), src, sb, draw.Src, nil)
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	x0 := (w - width) / 2
	y0 := (h - height) / 2
	draw.Draw(out, out.Bounds(), tmp, image.Pt(x0, y0), draw.Src)
	return out
}

func overlayColor(dst *image.RGBA, c color.RGBA) {
	b := dst.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			i := dst.PixOffset(x, y)
			a := uint16(c.A)
			ia := 255 - a
			dst.Pix[i] = uint8((uint16(dst.Pix[i])*ia + uint16(c.R)*a) / 255)
			dst.Pix[i+1] = uint8((uint16(dst.Pix[i+1])*ia + uint16(c.G)*a) / 255)
			dst.Pix[i+2] = uint8((uint16(dst.Pix[i+2])*ia + uint16(c.B)*a) / 255)
			dst.Pix[i+3] = 0xff
		}
	}
}

func fillRect(dst *image.RGBA, r image.Rectangle, c color.Color) {
	draw.Draw(dst, r, image.NewUniform(c), image.Point{}, draw.Src)
}

func fillRoundedRect(dst *image.RGBA, r image.Rectangle, radius int, c color.Color) {
	if radius < 1 {
		fillRect(dst, r, c)
		return
	}
	if radius*2 > r.Dx() {
		radius = r.Dx() / 2
	}
	if radius*2 > r.Dy() {
		radius = r.Dy() / 2
	}
	fillRect(dst, image.Rect(r.Min.X+radius, r.Min.Y, r.Max.X-radius, r.Max.Y), c)
	fillRect(dst, image.Rect(r.Min.X, r.Min.Y+radius, r.Max.X, r.Max.Y-radius), c)
	fillCircle(dst, r.Min.X+radius, r.Min.Y+radius, radius, c)
	fillCircle(dst, r.Max.X-radius-1, r.Min.Y+radius, radius, c)
	fillCircle(dst, r.Min.X+radius, r.Max.Y-radius-1, radius, c)
	fillCircle(dst, r.Max.X-radius-1, r.Max.Y-radius-1, radius, c)
}

func strokeRoundedRect(dst *image.RGBA, r image.Rectangle, radius, thickness int, c color.Color) {
	for i := 0; i < thickness; i++ {
		inset := image.Rect(r.Min.X+i, r.Min.Y+i, r.Max.X-i, r.Max.Y-i)
		rad := radius - i
		if rad < 1 {
			rad = 1
		}
		strokeRectRound(dst, inset, rad, c)
	}
}

func strokeRectRound(dst *image.RGBA, r image.Rectangle, radius int, c color.Color) {
	col := color.RGBAModel.Convert(c).(color.RGBA)
	for x := r.Min.X + radius; x < r.Max.X-radius; x++ {
		dst.SetRGBA(x, r.Min.Y, col)
		dst.SetRGBA(x, r.Max.Y-1, col)
	}
	for y := r.Min.Y + radius; y < r.Max.Y-radius; y++ {
		dst.SetRGBA(r.Min.X, y, col)
		dst.SetRGBA(r.Max.X-1, y, col)
	}
	strokeCircle(dst, r.Min.X+radius, r.Min.Y+radius, radius, col, 2, 3)
	strokeCircle(dst, r.Max.X-radius-1, r.Min.Y+radius, radius, col, 3, 0)
	strokeCircle(dst, r.Min.X+radius, r.Max.Y-radius-1, radius, col, 1, 2)
	strokeCircle(dst, r.Max.X-radius-1, r.Max.Y-radius-1, radius, col, 0, 1)
}

func fillCircle(dst *image.RGBA, cx, cy, radius int, c color.Color) {
	col := color.RGBAModel.Convert(c).(color.RGBA)
	r2 := radius * radius
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= r2 {
				dst.SetRGBA(cx+x, cy+y, col)
			}
		}
	}
}

func strokeCircle(dst *image.RGBA, cx, cy, radius int, col color.RGBA, q0, q1 int) {
	for a := 0; a <= 90; a++ {
		rad := float64(a) * math.Pi / 180
		x := int(math.Round(float64(radius) * math.Cos(rad)))
		y := int(math.Round(float64(radius) * math.Sin(rad)))
		switch q0 {
		case 0:
			dst.SetRGBA(cx+x, cy+y, col)
		case 1:
			dst.SetRGBA(cx-x, cy+y, col)
		case 2:
			dst.SetRGBA(cx-x, cy-y, col)
		case 3:
			dst.SetRGBA(cx+x, cy-y, col)
		}
		_ = q1
	}
}

func drawString(dst *image.RGBA, face font.Face, s string, col color.Color, x, baseline int) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, baseline),
	}
	d.DrawString(s)
}

func drawPin(dst *image.RGBA, cx, cy, size int, c color.RGBA) {
	fillCircle(dst, cx, cy-size/3, size/2, c)
	for y := 0; y <= size; y++ {
		w := size/2 - y/2
		if w < 1 {
			w = 1
		}
		fillRect(dst, image.Rect(cx-w, cy-size/3+y, cx+w, cy-size/3+y+1), c)
	}
	fillCircle(dst, cx, cy-size/3, size/5, colNavy)
}

func drawGear(dst *image.RGBA, cx, cy, size int, c color.RGBA) {
	fillCircle(dst, cx, cy, size, c)
	fillCircle(dst, cx, cy, size/2, colNavy)
	for i := 0; i < 6; i++ {
		ang := float64(i) * math.Pi / 3
		x := cx + int(math.Cos(ang)*float64(size))
		y := cy + int(math.Sin(ang)*float64(size))
		fillCircle(dst, x, y, size/3, c)
	}
}

func textWidth(face font.Face, s string) int {
	return font.MeasureString(face, s).Ceil()
}

func drawText(dst *image.RGBA, face font.Face, s string, col color.Color, x, baseline int) {
	drawString(dst, face, s, col, x, baseline)
}

func drawTextCenter(dst *image.RGBA, face font.Face, s string, col color.Color, cx, baseline int) {
	drawString(dst, face, s, col, cx-textWidth(face, s)/2, baseline)
}

func drawTextRight(dst *image.RGBA, face font.Face, s string, col color.Color, right, baseline int) {
	drawString(dst, face, s, col, right-textWidth(face, s), baseline)
}

func baselineFor(face font.Face, top, height int) int {
	m := face.Metrics()
	textH := m.Ascent.Ceil() + m.Descent.Ceil()
	return top + (height-textH)/2 + m.Ascent.Ceil()
}
