// Package chart plots daily weather as braille line art: high and low
// temperature lines with a dotted range band between them, gridlines at
// round values, and precipitation bars. It is pure: it returns one braille
// canvas per layer, and the caller colors and draws them.
package chart

import (
	"math"

	"github.com/tolaniverse/wthr/internal/braille"
)

// Plot is a chart drawn into a cols×rows cell area, one canvas per layer so
// each can get its own color.
type Plot struct {
	High, Low *braille.Canvas // the lines, with a ring at each day
	Band      *braille.Canvas // sparse dots between low and high
	Precip    *braille.Canvas // a bar per day along the bottom
	Grid      *braille.Canvas // dotted lines at the ticks

	Ticks []Tick // gridline values, top to bottom
	DayX  []int  // the dot column of each day
	// MaxPrecip is the precipitation of the tallest bar, 0 when there are no bars.
	MaxPrecip float64
}

// Tick is a gridline: its value and the cell row it's drawn on.
type Tick struct {
	Value float64
	Row   int
}

// precipShare is the share of the height given to precipitation bars.
const precipShare = 0.25

// Draw plots lo, hi (in any one unit) and precipitation per day into a
// cols×rows cell area. Series of different lengths, or areas too small to
// read, give empty canvases.
func Draw(lo, hi, precip []float64, cols, rows int) Plot {
	p := Plot{
		High: braille.New(cols, rows), Low: braille.New(cols, rows), Band: braille.New(cols, rows),
		Precip: braille.New(cols, rows), Grid: braille.New(cols, rows),
	}
	n := len(lo)
	if n == 0 || len(hi) != n || len(precip) != n || cols < 4 || rows < 3 {
		return p
	}
	w, h := cols*2, rows*4

	for _, v := range precip {
		p.MaxPrecip = math.Max(p.MaxPrecip, v)
	}
	precipH := 0
	if p.MaxPrecip > 0 && rows >= 6 {
		precipH = int(float64(h) * precipShare)
	}
	// Temperatures fill the rest, less a dot of padding top and bottom and
	// a gap above the bars, so markers aren't clipped.
	top, bottom := 2.0, float64(h-precipH-3)
	if precipH > 0 {
		bottom -= 2
	}

	minT, maxT := math.Inf(1), math.Inf(-1)
	for i := range n {
		minT, maxT = math.Min(minT, math.Min(lo[i], hi[i])), math.Max(maxT, math.Max(lo[i], hi[i]))
	}
	step := niceStep(maxT-minT, max(2, int((bottom-top)/10))) // a gridline every ~10 dots at most
	minT, maxT = math.Floor(minT/step)*step, math.Ceil(maxT/step)*step
	if maxT == minT {
		minT, maxT = minT-step, maxT+step
	}
	y := func(t float64) float64 { return top + (maxT-t)/(maxT-minT)*(bottom-top) }

	p.DayX = make([]int, n)
	x := func(i int) float64 { return (float64(i) + 0.5) * float64(w) / float64(n) }
	for i := range n {
		p.DayX[i] = int(x(i))
	}

	// Gridlines: a dot every fourth column.
	for t := maxT; t >= minT-step/2; t -= step {
		yy := int(math.Round(y(t)))
		for xx := 0; xx < w; xx += 4 {
			p.Grid.Set(xx, yy)
		}
		p.Ticks = append(p.Ticks, Tick{Value: t, Row: yy / 4})
	}

	// Band: sparse dots between the lines, interpolated between days.
	for xx := int(x(0)); xx <= int(x(n-1)); xx++ {
		pos := (float64(xx)+0.5)/float64(w)*float64(n) - 0.5
		yHi, yLo := y(interp(hi, pos)), y(interp(lo, pos))
		for yy := int(math.Ceil(yHi)) + 1; yy < int(yLo); yy++ {
			if xx%2 == 0 && yy%4 == 1 { // one dot per cell: a faint texture
				p.Band.Set(xx, yy)
			}
		}
	}

	// Lines, then a small ring on each day.
	for i := 1; i < n; i++ {
		p.High.Line(x(i-1), y(hi[i-1]), x(i), y(hi[i]))
		p.Low.Line(x(i-1), y(lo[i-1]), x(i), y(lo[i]))
	}
	for i := range n {
		p.High.Circle(x(i), y(hi[i]), 1.2)
		p.Low.Circle(x(i), y(lo[i]), 1.2)
	}

	// Precipitation bars, centred under each day.
	if precipH > 0 {
		bw := min(6, max(2, w/n/2))
		for i, v := range precip {
			bar := int(math.Round(v / p.MaxPrecip * float64(precipH)))
			for xx := int(x(i)) - bw/2; xx < int(x(i))-bw/2+bw; xx++ {
				for yy := h - bar; yy < h; yy++ {
					p.Precip.Set(xx, yy)
				}
			}
		}
	}
	return p
}

// niceStep picks a round gridline spacing (1, 2, 2.5 or 5 times a power of
// ten) giving at most maxTicks intervals over span.
func niceStep(span float64, maxTicks int) float64 {
	if span <= 0 {
		return 1
	}
	raw := span / float64(maxTicks)
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*mag >= raw {
			return m * mag
		}
	}
	return 10 * mag
}

// interp linearly interpolates s at pos, where s[i] sits at pos i.
func interp(s []float64, pos float64) float64 {
	i := int(math.Floor(pos))
	switch {
	case i < 0:
		return s[0]
	case i >= len(s)-1:
		return s[len(s)-1]
	}
	f := pos - float64(i)
	return s[i]*(1-f) + s[i+1]*f
}

// DayAt returns the day nearest dot column x, for hovering.
func (p Plot) DayAt(x int) int {
	best, bestD := -1, math.MaxInt
	for i, dx := range p.DayX {
		if d := abs(dx - x); d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// LabelPositions returns the column at which each of n labels of the given
// width should start, centred under its day, or -1 where it would collide
// with the previous label or not fit.
func LabelPositions(n, w, labelWidth int) []int {
	pos := make([]int, n)
	next := 0 // first free column
	for i := range n {
		centre := (2*i + 1) * w / (2 * n)
		x := centre - labelWidth/2
		if x < next || x+labelWidth > w || x < 0 {
			pos[i] = -1
			continue
		}
		pos[i] = x
		next = x + labelWidth + 1
	}
	return pos
}
