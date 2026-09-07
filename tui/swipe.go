package main

type swipeDir int

const (
	swipeNone swipeDir = iota
	swipeLeft
	swipeRight
)

func (d swipeDir) String() string {
	switch d {
	case swipeLeft:
		return "left"
	case swipeRight:
		return "right"
	default:
		return "none"
	}
}

type screen int

const (
	screenPrayer screen = iota
	screenHtop
)

func (s screen) applySwipe(d swipeDir) screen {
	switch d {
	case swipeLeft:
		if s == screenPrayer {
			return screenHtop
		}
	case swipeRight:
		if s == screenHtop {
			return screenPrayer
		}
	}
	return s
}

type gesture struct {
	minDist int
	active  bool
	x0, y0  int
	x, y    int
}

func newGesture(minDist int) *gesture {
	return &gesture{minDist: minDist}
}

func (g *gesture) down(x, y int) {
	g.active = true
	g.x0, g.y0 = x, y
	g.x, g.y = x, y
}

func (g *gesture) move(x, y int) {
	if !g.active {
		return
	}
	g.x, g.y = x, y
}

func (g *gesture) up(x, y int) swipeDir {
	if !g.active {
		return swipeNone
	}
	g.move(x, y)
	g.active = false
	dx := g.x - g.x0
	dy := g.y - g.y0
	if abs(dx) < g.minDist || abs(dx) < abs(dy)*2 {
		return swipeNone
	}
	if dx < 0 {
		return swipeLeft
	}
	return swipeRight
}

type touchCal struct {
	minX, maxX int32
	minY, maxY int32
	width      int
	height     int
	invertX    bool
	invertY    bool
}

func (c touchCal) screenXY(rawX, rawY int32) (int, int) {
	x := scaleAxis(rawX, c.minX, c.maxX, c.width)
	y := scaleAxis(rawY, c.minY, c.maxY, c.height)
	if c.invertX {
		x = c.width - 1 - x
	}
	if c.invertY {
		y = c.height - 1 - y
	}
	return x, y
}

func scaleAxis(v, min, max int32, span int) int {
	if max <= min || span <= 1 {
		return 0
	}
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return int((int64(v-min) * int64(span-1)) / int64(max-min))
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
