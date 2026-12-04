// Package heatmap turns weather sampled on a coarse grid into a smooth field
// and colors it. It is pure: fetching the samples is the caller's job.
package heatmap

import (
	"image/color"
	"math"
)

// Field holds nx×ny samples spread evenly over a rectangle, row 0 at the top.
// Missing samples are NaN.
type Field struct {
	NX, NY int
	Values []float64
}

// GridPoints returns the centres of an nx×ny grid over the unit square, row
// by row from the top-left, as fractions (fx, fy) of the width and height.
// Callers map them to coordinates and fetch a sample for each.
func GridPoints(nx, ny int) [][2]float64 {
	pts := make([][2]float64, 0, nx*ny)
	for j := range ny {
		for i := range nx {
			pts = append(pts, [2]float64{(float64(i) + 0.5) / float64(nx), (float64(j) + 0.5) / float64(ny)})
		}
	}
	return pts
}

// At returns the field at (fx, fy), fractions of the width and height, by
// bilinear interpolation between the surrounding samples. Missing samples
// are skipped; with none around, the result is NaN.
func (f Field) At(fx, fy float64) float64 {
	if f.NX == 0 || f.NY == 0 || len(f.Values) != f.NX*f.NY {
		return math.NaN()
	}
	// Sample i sits at (i+0.5)/n; clamp so edges extend the outermost samples.
	gx := math.Min(math.Max(fx*float64(f.NX)-0.5, 0), float64(f.NX-1))
	gy := math.Min(math.Max(fy*float64(f.NY)-0.5, 0), float64(f.NY-1))
	x0, y0 := int(gx), int(gy)
	x1, y1 := min(x0+1, f.NX-1), min(y0+1, f.NY-1)
	tx, ty := gx-float64(x0), gy-float64(y0)

	var sum, weight float64
	for _, c := range [4]struct {
		x, y int
		w    float64
	}{
		{x0, y0, (1 - tx) * (1 - ty)},
		{x1, y0, tx * (1 - ty)},
		{x0, y1, (1 - tx) * ty},
		{x1, y1, tx * ty},
	} {
		v := f.Values[c.y*f.NX+c.x]
		if math.IsNaN(v) || c.w == 0 {
			continue
		}
		sum += v * c.w
		weight += c.w
	}
	if weight == 0 {
		return math.NaN()
	}
	return sum / weight
}

// Stop is one color on a ramp.
type Stop struct {
	Value   float64
	R, G, B uint8
}

// Ramp maps values to colors by interpolating between stops in ascending order.
type Ramp []Stop

// At returns the color for v, clamped to the ends of the ramp.
func (r Ramp) At(v float64) color.RGBA {
	switch {
	case len(r) == 0:
		return color.RGBA{A: 0xff}
	case v <= r[0].Value:
		return r[0].rgba()
	case v >= r[len(r)-1].Value:
		return r[len(r)-1].rgba()
	}
	for i := 1; i < len(r); i++ {
		if v <= r[i].Value {
			a, b := r[i-1], r[i]
			t := (v - a.Value) / (b.Value - a.Value)
			mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + t*(float64(y)-float64(x)))) }
			return color.RGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 0xff}
		}
	}
	return r[len(r)-1].rgba()
}

func (s Stop) rgba() color.RGBA { return color.RGBA{R: s.R, G: s.G, B: s.B, A: 0xff} }

// Temperature colors °C from deep blue (−30) through green (15) to dark red (40).
// Colors are muted so coastlines drawn over them stay readable.
var Temperature = Ramp{
	{-30, 0x2B, 0x1B, 0x5E},
	{-15, 0x1F, 0x3F, 0x8A},
	{0, 0x2C, 0x6E, 0x9E},
	{10, 0x2F, 0x86, 0x6E},
	{18, 0x7A, 0x95, 0x3A},
	{25, 0xB0, 0x86, 0x2A},
	{32, 0xB0, 0x4A, 0x26},
	{40, 0x7A, 0x1E, 0x22},
}

// Clouds colors cloud cover in % from clear night blue to overcast grey.
var Clouds = Ramp{
	{0, 0x10, 0x22, 0x3A},
	{50, 0x45, 0x55, 0x66},
	{100, 0x9A, 0x9E, 0xA4},
}
