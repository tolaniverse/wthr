// Package worldmap projects the world onto a flat (equirectangular) map and
// draws its coastlines and country borders as braille line art, and finds
// the country at a point. The data is embedded, so nothing needs a network.
package worldmap

// See gen/main.go for where the data comes from.
//go:generate go run gen/main.go ne_110m_coastline.geojson coast_110m.bin
//go:generate go run gen/main.go ne_50m_coastline.geojson coast_50m.bin
//go:generate go run gen/main.go ne_110m_admin_0_boundary_lines_land.geojson borders_110m.bin
//go:generate go run gen/main.go ne_50m_admin_0_boundary_lines_land.geojson borders_50m.bin
//go:generate go run gen/main.go -countries ne_50m_admin_0_countries.geojson countries_50m.bin

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"io"
	"math"
	"sync"

	"github.com/tolaniverse/wthr/internal/braille"
)

// Point is a location.
type Point struct{ Lat, Lon float64 }

// Line is a coastline: points joined in order.
type Line []Point

var (
	//go:embed coast_110m.bin
	coast110m []byte
	//go:embed coast_50m.bin
	coast50m []byte

	//go:embed borders_110m.bin
	borders110m []byte
	//go:embed borders_50m.bin
	borders50m []byte

	coarse        = sync.OnceValue(func() []Line { return decodeLines(coast110m) })
	fine          = sync.OnceValue(func() []Line { return decodeLines(coast50m) })
	coarseBorders = sync.OnceValue(func() []Line { return decodeLines(borders110m) })
	fineBorders   = sync.OnceValue(func() []Line { return decodeLines(borders50m) })
)

// reader decodes the formats written by gen/main.go. The data is embedded
// and checked by tests, so a decoding error is a build mistake: it panics.
type reader struct{ r *bytes.Reader }

func newReader(gz []byte) reader {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		panic("worldmap: corrupt data: " + err.Error())
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		panic("worldmap: corrupt data: " + err.Error())
	}
	return reader{bytes.NewReader(raw)}
}

func (r reader) uvarint() int {
	v, err := binary.ReadUvarint(r.r)
	if err != nil {
		panic("worldmap: corrupt data")
	}
	return int(v)
}

func (r reader) string() string {
	b := make([]byte, r.uvarint())
	if _, err := io.ReadFull(r.r, b); err != nil {
		panic("worldmap: corrupt data")
	}
	return string(b)
}

func (r reader) line() Line {
	l := make(Line, r.uvarint())
	var lon, lat int64
	for j := range l {
		dlon, err1 := binary.ReadVarint(r.r)
		dlat, err2 := binary.ReadVarint(r.r)
		if err1 != nil || err2 != nil {
			panic("worldmap: corrupt data")
		}
		lon, lat = lon+dlon, lat+dlat
		l[j] = Point{Lat: float64(lat) / 100, Lon: float64(lon) / 100}
	}
	return l
}

func decodeLines(gz []byte) []Line {
	r := newReader(gz)
	lines := make([]Line, r.uvarint())
	for i := range lines {
		lines[i] = r.line()
	}
	return lines
}

// detailed reports whether v is zoomed in enough for 1:50m data.
func detailed(v View) bool { return v.East-v.West <= 90 }

// Coastlines returns the coastlines detailed enough for v: 1:110m for wide
// views, 1:50m once zoomed in.
func Coastlines(v View) []Line {
	if detailed(v) {
		return fine()
	}
	return coarse()
}

// Borders returns the land borders between countries, detailed enough for v.
func Borders(v View) []Line {
	if detailed(v) {
		return fineBorders()
	}
	return coarseBorders()
}

// View is the part of the world drawn. East may exceed 180 to cross the antimeridian.
type View struct {
	North, South float64 // latitudes, North > South
	West, East   float64 // longitudes, East > West
}

// DefaultView shows the whole world from 84°N to 58°S: every inhabited place,
// without Antarctica, which the projection stretches across the bottom.
var DefaultView = View{North: 84, South: -58, West: -180, East: 180}

// MaxZoom is the deepest zoom level; each level halves the view's span.
const MaxZoom = 5

// Zoom returns the view at level (0 = DefaultView) centred on c as far as
// the default view's latitude bounds allow.
func Zoom(c Point, level int) View {
	level = min(max(level, 0), MaxZoom)
	if level == 0 {
		return DefaultView
	}
	f := math.Pow(2, float64(level))
	latSpan := (DefaultView.North - DefaultView.South) / f
	lonSpan := 360 / f
	north := min(c.Lat+latSpan/2, DefaultView.North)
	south := north - latSpan
	if south < DefaultView.South {
		south = DefaultView.South
		north = south + latSpan
	}
	west := c.Lon - lonSpan/2
	return View{North: north, South: south, West: west, East: west + lonSpan}
}

// Fit returns the largest w×h within maxW×maxH whose units cover equal spans
// of latitude and longitude, so the map isn't squashed. Use it with square
// units, such as braille dots.
func (v View) Fit(maxW, maxH int) (w, h int) {
	ratio := (v.North - v.South) / (v.East - v.West) // h per w
	w, h = maxW, int(math.Round(float64(maxW)*ratio))
	if h > maxH {
		h = maxH
		w = int(math.Round(float64(maxH) / ratio))
	}
	return max(w, 0), max(h, 0)
}

// project returns the position of p in a w×h drawing of v, as fractional
// units from the top-left. x is measured from the view's centre, so it is
// continuous across the antimeridian and points behind the view fall
// far outside [0, w).
func (v View) project(p Point, w, h int) (x, y float64) {
	span := v.East - v.West
	d := math.Remainder(p.Lon-(v.West+span/2), 360) // −180…180 from the centre
	return (d + span/2) / span * float64(w), (v.North - p.Lat) / (v.North - v.South) * float64(h)
}

// Fraction returns where p falls in v, as fractions of its width and height
// (0–1 inside the view).
func (v View) Fraction(p Point) (fx, fy float64) { return v.project(p, 1, 1) }

// LatLon converts a position in a w×h drawing of v to coordinates.
// x and y may be fractional; unit centres are at +0.5.
func (v View) LatLon(x, y float64, w, h int) Point {
	lon := v.West + x/float64(w)*(v.East-v.West)
	return Point{
		Lat: v.North - y/float64(h)*(v.North-v.South),
		Lon: math.Remainder(lon, 360),
	}
}

// Pixel converts coordinates to a unit in a w×h drawing of v; ok is false
// when p lies outside the view.
func (v View) Pixel(p Point, w, h int) (x, y int, ok bool) {
	fx, fy := v.project(p, w, h)
	if fx < 0 || fy < 0 || fx >= float64(w) || fy >= float64(h) {
		return 0, 0, false
	}
	return int(fx), int(fy), true
}

// Outline draws the coastlines of v onto c, scaled to w×h dots starting at
// dot (x0, y0).
func Outline(c *braille.Canvas, v View, x0, y0, w, h int) {
	DrawLines(c, v, x0, y0, w, h, Coastlines(v))
}

// DrawLines draws lines in v onto c, scaled to w×h dots starting at dot (x0, y0).
func DrawLines(c *braille.Canvas, v View, x0, y0, w, h int, lines []Line) {
	span := v.East - v.West
	for _, l := range lines {
		for i := 1; i < len(l); i++ {
			a, b := l[i-1], l[i]
			// A segment whose ends sit on opposite edges of the view wraps
			// around the back of the world; don't draw it across the map.
			ax, ay := v.project(a, w, h)
			bx, by := v.project(b, w, h)
			if math.Abs(ax-bx) > float64(w)*180/span {
				continue
			}
			c.Line(float64(x0)+ax, float64(y0)+ay, float64(x0)+bx, float64(y0)+by)
		}
	}
}
