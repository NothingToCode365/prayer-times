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
	bg, _ := decodeBackground()
	now := time.Now()
	s := defaultSettings

	home := renderHome(1024, 768, s, now, buildSchedule(s, now), bg, fonts)
	if err := writePNG(filepath.Join(dir, "home.png"), home.Img); err != nil {
		return err
	}
	piFonts, err := loadUIFonts(480, 320)
	if err != nil {
		return err
	}
	defer piFonts.close()
	piHome := renderHome(480, 320, s, now, buildSchedule(s, now), bg, piFonts)
	if err := writePNG(filepath.Join(dir, "home-pi.png"), piHome.Img); err != nil {
		return err
	}
	bad := s
	bad.Latitude = 999
	bad.LocationLabel = "Invalid Location"
	errFrame := renderHome(1024, 768, bad, now, buildSchedule(bad, now), bg, fonts)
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
