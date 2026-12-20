package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	absX        = 0x00
	absY        = 0x01
	absPressure = 0x18
	btnTouch    = 0x14a
	evSyn       = 0x00
	evKey       = 0x01
	evAbs       = 0x03
)

type inputEvent struct {
	Sec   int64
	Usec  int64
	Type  uint16
	Code  uint16
	Value int32
}

type inputAbsInfo struct {
	Value      int32
	Minimum    int32
	Maximum    int32
	Fuzz       int32
	Flat       int32
	Resolution int32
}

func findTouch() (string, error) {
	matches, err := filepath.Glob("/sys/class/input/event*/device/name")
	if err != nil {
		return "", err
	}
	for _, namePath := range matches {
		b, err := os.ReadFile(namePath)
		if err != nil {
			continue
		}
		if !strings.Contains(strings.ToLower(string(b)), "touchscreen") {
			continue
		}
		event := filepath.Base(filepath.Dir(filepath.Dir(namePath)))
		return "/dev/input/" + event, nil
	}
	return "", fmt.Errorf("no touchscreen found")
}

type touchEvent struct {
	tap   bool
	x, y  int
	swipe swipeDir
}

func watchTouch(ctx context.Context, cal touchCal, out chan<- touchEvent) {
	path, err := findTouch()
	if err != nil {
		fmt.Fprintf(os.Stderr, "touch: %v\n", err)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "touch: open %s: %v\n", path, err)
		return
	}
	var once sync.Once
	closeFile := func() { once.Do(func() { _ = f.Close() }) }
	defer closeFile()
	go func() {
		<-ctx.Done()
		closeFile()
	}()

	fd := int(f.Fd())
	if info, err := ioctlAbs(fd, absX); err == nil && info.Maximum > info.Minimum {
		cal.minX, cal.maxX = info.Minimum, info.Maximum
	}
	if info, err := ioctlAbs(fd, absY); err == nil && info.Maximum > info.Minimum {
		cal.minY, cal.maxY = info.Minimum, info.Maximum
	}

	fmt.Fprintf(os.Stderr, "touch on %s absX=[%d,%d] absY=[%d,%d]\n",
		path, cal.minX, cal.maxX, cal.minY, cal.maxY)

	g := newGesture(cal.width / 6)
	var rawX, rawY int32
	contact, started := false, false

	for {
		var ev inputEvent
		if err := binary.Read(f, binary.LittleEndian, &ev); err != nil {
			return
		}
		switch ev.Type {
		case evAbs:
			switch ev.Code {
			case absX:
				rawX = ev.Value
			case absY:
				rawY = ev.Value
			case absPressure:
				if ev.Value > 0 {
					contact = true
				} else {
					contact = false
				}
			}
		case evKey:
			if ev.Code == btnTouch {
				contact = ev.Value != 0
			}
		case evSyn:
			x, y := cal.screenXY(rawX, rawY)
			if contact {
				if !started {
					g.down(x, y)
					started = true
				} else {
					g.move(x, y)
				}
				continue
			}
			if !started {
				continue
			}
			started = false
			ev := touchEvent{x: x, y: y, swipe: g.up(x, y)}
			if ev.swipe == swipeNone {
				ev.tap = true
			}
			select {
			case out <- ev:
			case <-ctx.Done():
				return
			}
		}
	}
}

func ioctlAbs(fd int, axis uint) (inputAbsInfo, error) {
	var info inputAbsInfo
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(eviocgabs(axis)), uintptr(unsafe.Pointer(&info)))
	if errno != 0 {
		return info, errno
	}
	return info, nil
}

func eviocgabs(axis uint) uint {
	const size = 24
	return 2<<30 | size<<16 | 'E'<<8 | (0x40 + axis)
}
