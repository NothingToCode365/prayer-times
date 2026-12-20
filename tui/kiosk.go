package main

import (
	"context"
	"fmt"
	"image"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func runKiosk(panel *panelFB) error {
	panel.unblank()
	fb, err := panel.open()
	if err != nil {
		return err
	}
	defer fb.close()

	fonts, err := loadUIFonts(panel.width, panel.height)
	if err != nil {
		return err
	}
	defer fonts.close()

	rawBg, err := decodeBackground()
	if err != nil {
		fmt.Fprintf(os.Stderr, "background: %v\n", err)
	}
	bg := prepareBackground(panel.width, panel.height, rawBg)

	fmt.Fprintf(os.Stderr, "kiosk on %s (%s): %dx%d %dbpp stride=%d\n",
		panel.device, panel.name, panel.width, panel.height, panel.bpp, panel.stride)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	saved := defaultSettings
	current := screenPrayer
	events := make(chan touchEvent, 4)
	go watchTouch(ctx, touchCal{
		minX: 0, maxX: 4095, minY: 0, maxY: 4095,
		width: panel.width, height: panel.height,
		invertX: true, invertY: true,
	}, events)

	var htop *htopView
	var htopErr error
	defer func() {
		if htop != nil {
			htop.close()
		}
	}()

	frameBuf := make([]byte, panel.stride*panel.height)
	blit := func(img *image.RGBA) error {
		rgbaToRGB565Into(frameBuf, img, panel.stride)
		return fb.blit(frameBuf)
	}
	drawFrame := func() error {
		now := time.Now()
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
			msg := "htop unavailable"
			if htopErr != nil {
				msg = htopErr.Error()
			}
			return blit(renderMessage(panel.width, panel.height, msg, fonts))
		default:
			sched := buildSchedule(saved, now)
			fr := renderHome(panel.width, panel.height, saved, now, sched, bg, fonts)
			return blit(fr.Img)
		}
	}
	if err := drawFrame(); err != nil {
		return err
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	htopTick := time.NewTicker(200 * time.Millisecond)
	defer htopTick.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case ev := <-events:
			if ev.swipe != swipeNone {
				next := current.applySwipe(ev.swipe)
				if next == current {
					continue
				}
				current = next
				if err := drawFrame(); err != nil {
					return err
				}
			}
		case <-ticker.C:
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

func renderMessage(width, height int, msg string, fonts *uiFonts) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fillRect(img, img.Bounds(), colNavy)
	drawTextCenter(img, fonts.body, msg, colWhite, width/2, height/2)
	return img
}
