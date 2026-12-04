// Package chart draws daily weather series as pixel grids. It is pure: callers
// map the pixels to colors and draw them (for example with half-block cells).
package chart

import "math"

// Pixel is one cell of a chart.
type Pixel uint8

const (
	Empty  Pixel = iota
	Band         // between the day's low and high
	High         // the high-temperature line
	Low          // the low-temperature line
	Precip       // a precipitation bar
)

// Grid is indexed [row][col], row 0 at the top.
type Grid [][]Pixel

// precipShare is the fraction of the height given to precipitation bars.
const precipShare = 0.3

// Temps draws a w×h grid: a band between daily lows and highs with a line on
// each edge, interpolated between days, and, if any day has precipitation,
// one bar per day along the bottom. lo, hi and precip must have equal length.
func Temps(lo, hi, precip []float64, w, h int) Grid {
	g := make(Grid, max(h, 0))
	for i := range g {
		g[i] = make([]Pixel, max(w, 0))
	}
	n := len(lo)
	if n == 0 || w < 1 || h < 2 || len(hi) != n || len(precip) != n {
		return g
	}

	maxPrecip := 0.0
	for _, p := range precip {
		maxPrecip = math.Max(maxPrecip, p)
	}
	precipH := 0
	if maxPrecip > 0 && h >= 6 {
		precipH = int(float64(h) * precipShare)
	}
	tempH := h - precipH
	if precipH > 0 {
		tempH-- // one empty row between the two parts
	}

	minT, maxT := math.Inf(1), math.Inf(-1)
	for i := range n {
		minT, maxT = math.Min(minT, lo[i]), math.Max(maxT, hi[i])
	}
	span := maxT - minT
	if span == 0 {
		span = 1
	}
	// row returns the grid row for temperature t within the top tempH rows.
	row := func(t float64) int {
		return int(math.Round((maxT - t) / span * float64(tempH-1)))
	}

	for x := range w {
		// Position of this column's centre in day units, so day i sits at i+0.5.
		pos := (float64(x) + 0.5) / float64(w) * float64(n)
		yHi, yLo := row(interp(hi, pos)), row(interp(lo, pos))
		for y := yHi; y <= yLo; y++ {
			g[y][x] = Band
		}
		g[yLo][x] = Low
		g[yHi][x] = High // wins when the lines meet

		if precipH > 0 {
			day := min(int(pos), n-1)
			// Leave a gap at the left of each day's bar when there's room.
			if w/n >= 3 && x == day*w/n {
				continue
			}
			bar := int(math.Round(precip[day] / maxPrecip * float64(precipH)))
			for y := h - bar; y < h; y++ {
				g[y][x] = Precip
			}
		}
	}
	return g
}

// interp linearly interpolates s at pos, where s[i] sits at i+0.5.
func interp(s []float64, pos float64) float64 {
	p := pos - 0.5
	i := int(math.Floor(p))
	switch {
	case i < 0:
		return s[0]
	case i >= len(s)-1:
		return s[len(s)-1]
	}
	f := p - float64(i)
	return s[i]*(1-f) + s[i+1]*f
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
