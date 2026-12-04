// Package braille draws dots and lines on a grid of braille characters:
// each terminal cell holds 2×4 dots, for line art four times sharper than
// half blocks.
package braille

import "math"

// Canvas is cols×rows cells, or (2·cols)×(4·rows) dots.
type Canvas struct {
	cols, rows int
	cells      []uint8 // one dot bitmask per cell
}

// New returns an empty canvas of cols×rows cells.
func New(cols, rows int) *Canvas {
	cols, rows = max(cols, 0), max(rows, 0)
	return &Canvas{cols: cols, rows: rows, cells: make([]uint8, cols*rows)}
}

// Size returns the canvas size in cells.
func (c *Canvas) Size() (cols, rows int) { return c.cols, c.rows }

// Dots returns the canvas size in dots.
func (c *Canvas) Dots() (w, h int) { return c.cols * 2, c.rows * 4 }

// dotBit is the bit for the dot at column x (0–1), row y (0–3) of a cell,
// following the Unicode braille pattern numbering.
var dotBit = [4][2]uint8{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

// Set turns on the dot at (x, y). Dots outside the canvas are ignored.
func (c *Canvas) Set(x, y int) {
	if x < 0 || y < 0 || x >= c.cols*2 || y >= c.rows*4 {
		return
	}
	c.cells[(y/4)*c.cols+x/2] |= dotBit[y%4][x%2]
}

// Line draws a line between two dot positions, which may be fractional or
// outside the canvas; only the part inside is drawn.
func (c *Canvas) Line(x0, y0, x1, y1 float64) {
	var ok bool
	if x0, y0, x1, y1, ok = clip(x0, y0, x1, y1, float64(c.cols*2), float64(c.rows*4)); !ok {
		return
	}
	steps := int(math.Ceil(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))))
	if steps == 0 {
		c.Set(int(math.Floor(x0)), int(math.Floor(y0)))
		return
	}
	dx, dy := (x1-x0)/float64(steps), (y1-y0)/float64(steps)
	for i := 0; i <= steps; i++ {
		c.Set(int(math.Floor(x0+dx*float64(i))), int(math.Floor(y0+dy*float64(i))))
	}
}

// Circle draws a circle of radius r dots around (cx, cy).
func (c *Canvas) Circle(cx, cy, r float64) {
	if r <= 0 {
		c.Set(int(math.Floor(cx)), int(math.Floor(cy)))
		return
	}
	steps := max(8, int(math.Ceil(2*math.Pi*r*2))) // ~2 samples per dot of circumference
	for i := range steps {
		a := 2 * math.Pi * float64(i) / float64(steps)
		c.Set(int(math.Floor(cx+r*math.Cos(a))), int(math.Floor(cy+r*math.Sin(a))))
	}
}

// Bits returns a cell's dot bitmask, 0 when empty or outside the canvas.
func (c *Canvas) Bits(col, row int) uint8 {
	if col < 0 || row < 0 || col >= c.cols || row >= c.rows {
		return 0
	}
	return c.cells[row*c.cols+col]
}

// RuneOf returns the braille character for a dot bitmask.
func RuneOf(bits uint8) rune { return 0x2800 + rune(bits) }

// clip cuts a segment to the box [0, w)×[0, h) (Liang–Barsky), so long lines
// that are mostly off the canvas cost only their visible part.
func clip(x0, y0, x1, y1, w, h float64) (cx0, cy0, cx1, cy1 float64, ok bool) {
	const eps = 1e-9
	dx, dy := x1-x0, y1-y0
	t0, t1 := 0.0, 1.0
	for _, e := range [4][2]float64{
		{-dx, x0},          // left:   x >= 0
		{dx, w - eps - x0}, // right:  x < w
		{-dy, y0},          // top:    y >= 0
		{dy, h - eps - y0}, // bottom: y < h
	} {
		p, q := e[0], e[1]
		if p == 0 {
			if q < 0 {
				return 0, 0, 0, 0, false // parallel and outside
			}
			continue
		}
		r := q / p
		if p < 0 {
			t0 = math.Max(t0, r)
		} else {
			t1 = math.Min(t1, r)
		}
		if t0 > t1 {
			return 0, 0, 0, 0, false
		}
	}
	return x0 + t0*dx, y0 + t0*dy, x0 + t1*dx, y0 + t1*dy, true
}

// Rune returns the braille character for a cell, or 0 if it has no dots.
func (c *Canvas) Rune(col, row int) rune {
	if col < 0 || row < 0 || col >= c.cols || row >= c.rows {
		return 0
	}
	if b := c.cells[row*c.cols+col]; b != 0 {
		return 0x2800 + rune(b)
	}
	return 0
}

// String renders the canvas as lines of braille, blank cells as spaces.
func (c *Canvas) String() string {
	out := make([]rune, 0, (c.cols+1)*c.rows)
	for row := range c.rows {
		for col := range c.cols {
			r := c.Rune(col, row)
			if r == 0 {
				r = ' '
			}
			out = append(out, r)
		}
		if row < c.rows-1 {
			out = append(out, '\n')
		}
	}
	return string(out)
}
