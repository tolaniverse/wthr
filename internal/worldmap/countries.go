package worldmap

import (
	_ "embed"
	"math"
	"sync"

	"github.com/tolaniverse/wthr/internal/braille"
)

// Country is a country's shape from Natural Earth's 1:50m admin-0 data.
type Country struct {
	Name string
	ISO  string // ISO 3166-1 alpha-2, empty for a few disputed areas

	// Polygons are the country's separate pieces (mainland, islands); each is
	// an outer ring followed by any holes.
	Polygons [][]Line

	// Bounding box, to skip most countries quickly in CountryAt.
	north, south, west, east float64
}

//go:embed countries_50m.bin
var countries50m []byte

// Countries returns every country, decoded on first use.
var Countries = sync.OnceValue(func() []Country {
	r := newReader(countries50m)
	out := make([]Country, r.uvarint())
	for i := range out {
		c := Country{Name: r.string(), ISO: r.string()}
		c.north, c.south, c.west, c.east = -90, 90, 180, -180
		c.Polygons = make([][]Line, r.uvarint())
		for j := range c.Polygons {
			rings := make([]Line, r.uvarint())
			for k := range rings {
				rings[k] = r.line()
				for _, p := range rings[k] {
					c.north, c.south = math.Max(c.north, p.Lat), math.Min(c.south, p.Lat)
					c.west, c.east = math.Min(c.west, p.Lon), math.Max(c.east, p.Lon)
				}
			}
			c.Polygons[j] = rings
		}
		out[i] = c
	}
	return out
})

// CountryAt returns the country containing p, or nil at sea or in
// Antarctica's unclaimed areas.
func CountryAt(p Point) *Country {
	lon := math.Remainder(p.Lon, 360)
	cs := Countries()
	for i := range cs {
		c := &cs[i]
		if p.Lat > c.north || p.Lat < c.south || lon < c.west || lon > c.east {
			continue
		}
		if c.Contains(Point{Lat: p.Lat, Lon: lon}) {
			return c
		}
	}
	return nil
}

// Contains reports whether p lies inside the country (even-odd rule, so
// holes such as Lesotho inside South Africa are excluded).
func (c *Country) Contains(p Point) bool {
	for _, poly := range c.Polygons {
		in := false
		for _, ring := range poly {
			for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
				a, b := ring[i], ring[j]
				if (a.Lat > p.Lat) != (b.Lat > p.Lat) &&
					p.Lon < (b.Lon-a.Lon)*(p.Lat-a.Lat)/(b.Lat-a.Lat)+a.Lon {
					in = !in
				}
			}
		}
		if in {
			return true
		}
	}
	return false
}

// Outline draws the country's borders and coasts in v onto c, scaled to
// w×h dots starting at dot (x0, y0).
func (c *Country) Outline(canvas *braille.Canvas, v View, x0, y0, w, h int) {
	for _, poly := range c.Polygons {
		DrawLines(canvas, v, x0, y0, w, h, poly)
	}
}
