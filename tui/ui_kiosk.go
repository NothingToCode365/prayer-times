package main

import (
	"image"
	"image/color"
	"image/draw"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

var (
	colWhite   = color.RGBA{R: 0xf7, G: 0xf4, B: 0xec, A: 0xff}
	colMuted   = color.RGBA{R: 0xc9, G: 0xd3, B: 0xe0, A: 0xff}
	colGold    = color.RGBA{R: 0xf0, G: 0xc1, B: 0x4d, A: 0xff}
	colNavy    = color.RGBA{R: 0x0b, G: 0x1a, B: 0x2e, A: 0xff}
	colRow     = color.RGBA{R: 0x10, G: 0x20, B: 0x38, A: 0xe6}
	colDanger  = color.RGBA{R: 0xe2, G: 0x3b, B: 0x3b, A: 0xff}
	colOverlay = color.RGBA{R: 0x08, G: 0x10, B: 0x1e, A: 0x55}
	colErrorBg = color.RGBA{R: 0x0a, G: 0x12, B: 0x20, A: 0xe0}
)

type uiFonts struct {
	clock font.Face
	title font.Face
	body  font.Face
	small font.Face
	row   font.Face
	close func()
}

func compactUI(width, height int) bool {
	return width < 800 || height < 500
}

func loadUIFonts(width, height int) (*uiFonts, error) {
	regular, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	scale := layoutScale(width, height)
	clockSize, titleSize, bodySize, smallSize, rowSize := 52*scale, 36*scale, 18*scale, 14*scale, 20*scale
	if compactUI(width, height) {
		clockSize, titleSize, bodySize, smallSize, rowSize = 34, 22, 16, 13, 20
	}
	face := func(ttf *opentype.Font, size float64) (font.Face, error) {
		if size < 12 {
			size = 12
		}
		return opentype.NewFace(ttf, &opentype.FaceOptions{Size: size, DPI: 72})
	}
	clock, err := face(bold, clockSize)
	if err != nil {
		return nil, err
	}
	title, err := face(bold, titleSize)
	if err != nil {
		return nil, err
	}
	body, err := face(regular, bodySize)
	if err != nil {
		return nil, err
	}
	small, err := face(regular, smallSize)
	if err != nil {
		return nil, err
	}
	row, err := face(bold, rowSize)
	if err != nil {
		return nil, err
	}
	return &uiFonts{
		clock: clock,
		title: title,
		body:  body,
		small: small,
		row:   row,
		close: func() {
			clock.Close()
			title.Close()
			body.Close()
			small.Close()
			row.Close()
		},
	}, nil
}

type frame struct {
	Img *image.RGBA
}

func layoutScale(width, height int) float64 {
	sx := float64(width) / 1024
	sy := float64(height) / 768
	if sx < sy {
		return sx
	}
	return sy
}

func unavailableMessage(s Settings) string {
	return "Cannot calculate prayer times for " + s.LocationLabel + "."
}

func renderHome(width, height int, s Settings, now time.Time, sched schedule, bg *image.RGBA, fonts *uiFonts) frame {
	if compactUI(width, height) {
		return renderHomeCompact(width, height, s, now, sched, bg, fonts)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	if bg != nil {
		draw.Draw(img, img.Bounds(), bg, image.Point{}, draw.Src)
	} else {
		fillRect(img, img.Bounds(), colNavy)
	}
	overlayColor(img, colOverlay)

	scale := layoutScale(width, height)
	pad := int(18 * scale)

	drawPin(img, pad+int(6*scale), int(28*scale), int(8*scale), colWhite)
	drawText(img, fonts.body, s.LocationLabel, colWhite, pad+int(18*scale), int(36*scale))
	drawTextCenter(img, fonts.clock, formatClock(s, now), colWhite, width/2, int(52*scale))
	dateLine := formatGregorian(s, now) + "  •  " + formatHijri(s, now)
	drawTextCenter(img, fonts.small, dateLine, colMuted, width/2, int(78*scale))
	if holiday := formatNextHoliday(s, now); holiday != "" {
		drawTextRight(img, fonts.small, holiday, colGold, width-pad, int(36*scale))
	}

	if !sched.OK {
		card := image.Rect(width/2-int(260*scale), height/2-int(110*scale), width/2+int(260*scale), height/2+int(120*scale))
		fillRoundedRect(img, card, int(22*scale), colErrorBg)
		strokeRoundedRect(img, card, int(22*scale), 3, colDanger)
		drawText(img, fonts.title, "Prayer Times Unavailable", colWhite, card.Min.X+int(28*scale), card.Min.Y+int(52*scale))
		drawText(img, fonts.small, unavailableMessage(s), colMuted, card.Min.X+int(28*scale), card.Min.Y+int(96*scale))
		return frame{Img: img}
	}

	top := int(100 * scale)
	bottom := height - pad
	rowH := (bottom - top - int(10*scale)*5) / 6
	if rowH < 28 {
		rowH = 28
	}
	for i, slot := range sched.Slots {
		y := top + i*(rowH+int(8*scale))
		r := image.Rect(pad, y, width-pad, y+rowH)
		fg := colWhite
		bgc := colRow
		if slot.Key == sched.Next.Key {
			bgc = colGold
			fg = colNavy
		}
		fillRoundedRect(img, r, int(12*scale), bgc)
		drawText(img, fonts.row, slot.Label, fg, r.Min.X+int(16*scale), baselineFor(fonts.row, r.Min.Y, r.Dy()))
		drawTextRight(img, fonts.row, formatPrayerTime(s, displayTime(sched, slot)), fg, r.Max.X-int(16*scale), baselineFor(fonts.row, r.Min.Y, r.Dy()))
	}
	return frame{Img: img}
}

func renderHomeCompact(width, height int, s Settings, now time.Time, sched schedule, bg *image.RGBA, fonts *uiFonts) frame {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	if bg != nil {
		draw.Draw(img, img.Bounds(), bg, image.Point{}, draw.Src)
	} else {
		fillRect(img, img.Bounds(), colNavy)
	}
	overlayColor(img, colOverlay)

	pad := 8

	drawPin(img, pad+6, 14, 7, colWhite)
	drawText(img, fonts.body, s.LocationLabel, colWhite, pad+16, 20)
	drawTextCenter(img, fonts.clock, formatClock(s, now), colWhite, width/2, 50)
	drawTextCenter(img, fonts.small, formatGregorian(s, now)+"  •  "+formatHijri(s, now), colMuted, width/2, 68)
	if holiday := formatNextHoliday(s, now); holiday != "" {
		drawTextRight(img, fonts.small, holiday, colGold, width-pad, 20)
	}

	if !sched.OK {
		card := image.Rect(16, 84, width-16, height-16)
		fillRoundedRect(img, card, 14, colErrorBg)
		strokeRoundedRect(img, card, 14, 2, colDanger)
		drawText(img, fonts.title, "Prayer Times Unavailable", colWhite, card.Min.X+16, card.Min.Y+36)
		drawText(img, fonts.small, unavailableMessage(s), colMuted, card.Min.X+16, card.Min.Y+68)
		return frame{Img: img}
	}

	top := 78
	bottom := height - pad
	gap := 4
	rowH := (bottom - top - gap*5) / 6
	for i, slot := range sched.Slots {
		y := top + i*(rowH+gap)
		r := image.Rect(pad, y, width-pad, y+rowH)
		fg := colWhite
		bgc := colRow
		if slot.Key == sched.Next.Key {
			bgc = colGold
			fg = colNavy
		}
		fillRoundedRect(img, r, 8, bgc)
		drawText(img, fonts.row, slot.Label, fg, r.Min.X+12, baselineFor(fonts.row, r.Min.Y, r.Dy()))
		drawTextRight(img, fonts.row, formatPrayerTime(s, displayTime(sched, slot)), fg, r.Max.X-12, baselineFor(fonts.row, r.Min.Y, r.Dy()))
	}
	return frame{Img: img}
}
