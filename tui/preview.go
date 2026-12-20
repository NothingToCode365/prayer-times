package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

func writePreview(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	fonts, err := loadUIFonts(1024, 768)
	if err != nil {
		return err
	}
	defer fonts.close()
	rawBg, _ := decodeBackground()
	now := time.Now()
	s := defaultSettings

	bg1024 := prepareBackground(1024, 768, rawBg)
	home := renderHome(1024, 768, s, now, buildSchedule(s, now), bg1024, fonts)
	if err := writePNG(filepath.Join(dir, "home.png"), home.Img); err != nil {
		return err
	}
	piFonts, err := loadUIFonts(480, 320)
	if err != nil {
		return err
	}
	defer piFonts.close()
	bgPi := prepareBackground(480, 320, rawBg)
	piHome := renderHome(480, 320, s, now, buildSchedule(s, now), bgPi, piFonts)
	if err := writePNG(filepath.Join(dir, "home-pi.png"), piHome.Img); err != nil {
		return err
	}
	bad := s
	bad.Latitude = 999
	bad.LocationLabel = "Invalid Location"
	errFrame := renderHome(1024, 768, bad, now, buildSchedule(bad, now), bg1024, fonts)
	return writePNG(filepath.Join(dir, "unavailable.png"), errFrame.Img)
}

func writePNG(path string, img *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
