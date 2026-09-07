package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// Names that are the Pi HDMI/boot console, not the SPI panel.
var notPanel = []string{"simplefb", "vc4"}

type panelFB struct {
	sysfs  string
	device string
	name   string
	width  int
	height int
	bpp    int
	stride int
}

type mappedFB struct {
	file *os.File
	mem  []byte
	p    *panelFB
}

func findPanel() (*panelFB, error) {
	matches, err := filepath.Glob("/sys/class/graphics/fb[0-9]*")
	if err != nil {
		return nil, err
	}

	for _, sysfs := range matches {
		name, err := readSysfs(sysfs, "name")
		if err != nil {
			continue
		}
		if skipPanelName(name) {
			continue
		}

		width, height, bpp, stride, err := fbGeometry(sysfs)
		if err != nil {
			return nil, err
		}
		// Desktop GPUs are 32bpp; the PiScreen tiny-DRM panel is RGB565.
		if bpp != 16 {
			continue
		}

		index := filepath.Base(sysfs)
		return &panelFB{
			sysfs:  sysfs,
			device: "/dev/" + index,
			name:   name,
			width:  width,
			height: height,
			bpp:    bpp,
			stride: stride,
		}, nil
	}
	return nil, nil
}

func skipPanelName(name string) bool {
	for _, prefix := range notPanel {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func readSysfs(sysfs, name string) (string, error) {
	b, err := os.ReadFile(filepath.Join(sysfs, name))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func fbGeometry(sysfs string) (width, height, bpp, stride int, err error) {
	size, err := readSysfs(sysfs, "virtual_size")
	if err != nil {
		return 0, 0, 0, 0, err
	}
	parts := strings.Split(size, ",")
	if len(parts) != 2 {
		return 0, 0, 0, 0, fmt.Errorf("bad virtual_size %q", size)
	}
	width, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, 0, err
	}
	height, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, 0, err
	}
	bpp, err = atoiSysfs(sysfs, "bits_per_pixel")
	if err != nil {
		return 0, 0, 0, 0, err
	}
	stride, err = atoiSysfs(sysfs, "stride")
	if err != nil {
		return 0, 0, 0, 0, err
	}
	return width, height, bpp, stride, nil
}

func atoiSysfs(sysfs, name string) (int, error) {
	s, err := readSysfs(sysfs, name)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(s)
}

func (p *panelFB) unblank() {
	path := filepath.Join(p.sysfs, "blank")
	_ = os.WriteFile(path, []byte("0\n"), 0644)
}

func (p *panelFB) open() (*mappedFB, error) {
	if p.bpp != 16 {
		return nil, fmt.Errorf("%s: expected 16bpp RGB565, got %dbpp", p.device, p.bpp)
	}
	f, err := os.OpenFile(p.device, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	size := p.stride * p.height
	mem, err := unix.Mmap(int(f.Fd()), 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &mappedFB{file: f, mem: mem, p: p}, nil
}

func (m *mappedFB) blit(frame []byte) error {
	if len(frame) != len(m.mem) {
		return fmt.Errorf("frame size %d != mmap %d", len(frame), len(m.mem))
	}
	copy(m.mem, frame)
	return unix.Msync(m.mem, unix.MS_SYNC)
}

func (m *mappedFB) close() {
	if m.mem != nil {
		_ = unix.Munmap(m.mem)
		m.mem = nil
	}
	if m.file != nil {
		_ = m.file.Close()
		m.file = nil
	}
}

func rgbaToRGB565(img *image.RGBA, stride int) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := make([]byte, stride*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := img.PixOffset(b.Min.X+x, b.Min.Y+y)
			r := img.Pix[i]
			g := img.Pix[i+1]
			bl := img.Pix[i+2]
			pix := uint16(r>>3)<<11 | uint16(g>>2)<<5 | uint16(bl>>3)
			off := y*stride + x*2
			out[off] = byte(pix)
			out[off+1] = byte(pix >> 8)
		}
	}
	return out
}
