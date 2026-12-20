package main

import "testing"

func TestSwipeLeft(t *testing.T) {
	g := newGesture(80)
	g.down(400, 160)
	g.move(200, 158)
	if d := g.up(120, 160); d != swipeLeft {
		t.Fatalf("got %v, want swipeLeft", d)
	}
}

func TestSwipeRight(t *testing.T) {
	g := newGesture(80)
	g.down(80, 160)
	g.move(200, 162)
	if d := g.up(300, 160); d != swipeRight {
		t.Fatalf("got %v, want swipeRight", d)
	}
}

func TestSwipeTooShortIgnored(t *testing.T) {
	g := newGesture(80)
	g.down(200, 160)
	if d := g.up(250, 160); d != swipeNone {
		t.Fatalf("got %v, want swipeNone", d)
	}
}

func TestSwipeVerticalIgnored(t *testing.T) {
	g := newGesture(80)
	g.down(240, 280)
	if d := g.up(250, 40); d != swipeNone {
		t.Fatalf("got %v, want swipeNone", d)
	}
}

func TestSwipeUpWithoutDownIgnored(t *testing.T) {
	g := newGesture(80)
	if d := g.up(10, 10); d != swipeNone {
		t.Fatalf("got %v, want swipeNone", d)
	}
}

func TestScreenSwipePaging(t *testing.T) {
	if screenPrayer.applySwipe(swipeLeft) != screenHtop {
		t.Fatal("left swipe on prayer should open htop")
	}
	if screenPrayer.applySwipe(swipeRight) != screenPrayer {
		t.Fatal("right swipe on prayer should stay")
	}
	if screenHtop.applySwipe(swipeRight) != screenPrayer {
		t.Fatal("right swipe should leave htop")
	}
	if screenHtop.applySwipe(swipeLeft) != screenHtop {
		t.Fatal("left swipe on htop should stay")
	}
	if screenPrayer.applySwipe(swipeNone) != screenPrayer {
		t.Fatal("none should not change screen")
	}
}

func TestMapTouchRotate180(t *testing.T) {
	cal := touchCal{
		minX: 0, maxX: 4095, minY: 0, maxY: 4095,
		width: 480, height: 320,
		invertX: true, invertY: true,
	}
	x, y := cal.screenXY(0, 0)
	if x != 479 || y != 319 {
		t.Fatalf("raw (0,0) with 180° invert: got (%d,%d), want (479,319)", x, y)
	}
	x, y = cal.screenXY(4095, 4095)
	if x != 0 || y != 0 {
		t.Fatalf("raw (4095,4095) with 180° invert: got (%d,%d), want (0,0)", x, y)
	}
}

func TestMappedIncreasingRawXIsSwipeLeftWhenInverted(t *testing.T) {
	cal := touchCal{
		minX: 0, maxX: 4095, minY: 0, maxY: 4095,
		width: 480, height: 320,
		invertX: true, invertY: true,
	}
	g := newGesture(80)
	x0, y0 := cal.screenXY(1000, 2000)
	x1, y1 := cal.screenXY(3000, 2000)
	g.down(x0, y0)
	if d := g.up(x1, y1); d != swipeLeft {
		t.Fatalf("increasing raw X after invert should be swipeLeft, got %v (start=%d,%d end=%d,%d)", d, x0, y0, x1, y1)
	}
}
