package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"os/signal"
	"syscall"
	"time"

	calc "github.com/mnadev/adhango/pkg/calc"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var (
	kioskBg       = color.RGBA{R: 0x10, G: 0x10, B: 0x18, A: 0xff}
	kioskFg       = color.RGBA{R: 0xe8, G: 0xe8, B: 0xe8, A: 0xff}
	kioskDate     = color.RGBA{R: 0xaf, G: 0x87, B: 0xd7, A: 0xff}
	kioskSelBg    = color.RGBA{R: 0x5f, G: 0x00, B: 0xff, A: 0xff} // xterm 57
	kioskSelFg    = color.RGBA{R: 0xff, G: 0xff, B: 0xaf, A: 0xff} // xterm 229
	kioskPadX     = 16
	kioskDateArea = 36
)

type kioskFonts struct {
	date  font.Face
	row   font.Face
	close func()
}

func loadKioskFonts() (*kioskFonts, error) {
	dateTTF, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	rowTTF, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	dateFace, err := opentype.NewFace(dateTTF, &opentype.FaceOptions{Size: 18, DPI: 72})
	if err != nil {
		return nil, err
	}
	rowFace, err := opentype.NewFace(rowTTF, &opentype.FaceOptions{Size: 36, DPI: 72})
	if err != nil {
		dateFace.Close()
		return nil, err
	}
	return &kioskFonts{
		date: dateFace,
		row:  rowFace,
		close: func() {
			dateFace.Close()
			rowFace.Close()
		},
	}, nil
}

func runKiosk(panel *panelFB) error {
	panel.unblank()
	fb, err := panel.open()
	if err != nil {
		return err
	}
	defer fb.close()

	fonts, err := loadKioskFonts()
	if err != nil {
		return err
	}
	defer fonts.close()

	fmt.Fprintf(os.Stderr, "kiosk on %s (%s): %dx%d %dbpp stride=%d\n",
		panel.device, panel.name, panel.width, panel.height, panel.bpp, panel.stride)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	times := CalculatePrayerTimes()
	if times == nil {
		return fmt.Errorf("failed to calculate prayer times")
	}
	day := time.Now().YearDay()

	current := screenPrayer
	swipes := make(chan swipeDir, 1)
	// piscreen overlay rotate=180: invert both axes so visual left/right match.
	go watchTouch(ctx, touchCal{
		minX: 0, maxX: 4095, minY: 0, maxY: 4095,
		width: panel.width, height: panel.height,
		invertX: true, invertY: true,
	}, swipes)

	var htop *htopView
	var htopErr error
	defer func() {
		if htop != nil {
			htop.close()
		}
	}()

	blit := func(img *image.RGBA) error {
		return fb.blit(rgbaToRGB565(img, panel.stride))
	}
	drawFrame := func() error {
		switch current {
		case screenHtop:
			if htop == nil && htopErr == nil {
				v, err := startHtop(panel.width, panel.height)
				if err != nil {
					htopErr = err
				} else {
					htop = v
				}
			}
			if htop != nil {
				return blit(htop.render())
			}
			return blit(renderMessage(panel.width, panel.height, htopErr.Error(), fonts))
		default:
			return blit(renderKiosk(panel.width, panel.height, times, fonts))
		}
	}
	if err := drawFrame(); err != nil {
		return err
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	htopTick := time.NewTicker(200 * time.Millisecond)
	defer htopTick.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case d := <-swipes:
			next := current.applySwipe(d)
			if next == current {
				continue
			}
			current = next
			if err := drawFrame(); err != nil {
				return err
			}
		case <-ticker.C:
			now := time.Now()
			if now.YearDay() != day {
				times = CalculatePrayerTimes()
				if times == nil {
					return fmt.Errorf("failed to calculate prayer times")
				}
				day = now.YearDay()
			}
			if current == screenPrayer {
				if err := drawFrame(); err != nil {
					return err
				}
			}
		case <-htopTick.C:
			if current == screenHtop && htop != nil {
				if err := drawFrame(); err != nil {
					return err
				}
			}
		}
	}
}

func renderMessage(width, height int, msg string, fonts *kioskFonts) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(kioskBg), image.Point{}, draw.Src)
	drawCentered(img, fonts.date, msg, kioskFg, height/2)
	return img
}

func prayerRows(times *calc.PrayerTimes) [][2]string {
	return [][2]string{
		{"Fajr", times.Fajr.Format(time.Kitchen)},
		{"Sunrise", times.Sunrise.Format(time.Kitchen)},
		{"Dhuhr", times.Dhuhr.Format(time.Kitchen)},
		{"Asr", times.Asr.Format(time.Kitchen)},
		{"Maghrib", times.Maghrib.Format(time.Kitchen)},
		{"Isha", times.Isha.Format(time.Kitchen)},
	}
}

func renderKiosk(width, height int, times *calc.PrayerTimes, fonts *kioskFonts) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(kioskBg), image.Point{}, draw.Src)

	date := time.Now().Format("Monday 01-02-2006")
	drawCentered(img, fonts.date, date, kioskDate, kioskDateArea/2+fonts.date.Metrics().Ascent.Ceil()/2)

	rows := prayerRows(times)
	rowH := (height - kioskDateArea) / len(rows)
	cur := CurrentPrayerIndex(times)

	for i, row := range rows {
		top := kioskDateArea + i*rowH
		fg := kioskFg
		if i == cur {
			bar := image.Rect(0, top, width, top+rowH)
			draw.Draw(img, bar, image.NewUniform(kioskSelBg), image.Point{}, draw.Src)
			fg = kioskSelFg
		}
		baseline := top + baselineInRow(fonts.row, rowH)
		drawString(img, fonts.row, row[0], fg, kioskPadX, baseline)
		tw := font.MeasureString(fonts.row, row[1]).Ceil()
		drawString(img, fonts.row, row[1], fg, width-kioskPadX-tw, baseline)
	}
	return img
}

func baselineInRow(face font.Face, rowH int) int {
	m := face.Metrics()
	textH := m.Ascent.Ceil() + m.Descent.Ceil()
	return (rowH-textH)/2 + m.Ascent.Ceil()
}

func drawCentered(dst *image.RGBA, face font.Face, s string, col color.Color, baseline int) {
	w := font.MeasureString(face, s).Ceil()
	x := (dst.Bounds().Dx() - w) / 2
	drawString(dst, face, s, col, x, baseline)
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
