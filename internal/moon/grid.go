package moon

import "math"

// Pixel is one cell of a moon drawing.
type Pixel uint8

const (
	Empty Pixel = iota // outside the disc
	Dark               // unlit surface
	Lit                // lit highland
	Mare               // lit "sea" (darker basalt plains)
)

// Grid is a square drawing, indexed [row][col], row 0 at the top.
type Grid [][]Pixel

// mare is a rough circle in disc coordinates (x right, y up, radius 1).
type mare struct{ x, y, r float64 }

// The major near-side maria, as seen from the northern hemisphere.
var maria = []mare{
	{-0.30, 0.45, 0.22},  // Imbrium
	{0.18, 0.38, 0.15},   // Serenitatis
	{0.32, 0.10, 0.18},   // Tranquillitatis
	{0.66, 0.30, 0.10},   // Crisium
	{-0.55, 0.05, 0.28},  // Oceanus Procellarum
	{-0.15, -0.35, 0.15}, // Nubium
	{0.52, -0.15, 0.12},  // Fecunditatis
}

// Draw renders the moon for p as a size×size grid (size is clamped to at least 4).
// When southern is true the image is mirrored, as seen from the southern hemisphere.
func Draw(p Phase, size int, southern bool) Grid {
	size = max(size, 4)
	g := make(Grid, size)
	r := float64(size) / 2

	// Terminator: on each row the lit side starts at x = edge·cos(2π·fraction).
	c := math.Cos(2 * math.Pi * p.Fraction)

	for row := range size {
		g[row] = make([]Pixel, size)
		y := (r - (float64(row) + 0.5)) / r // +1 top, -1 bottom (pixel centres)
		for col := range size {
			x := ((float64(col) + 0.5) - r) / r
			if x*x+y*y > 1 {
				continue // Empty
			}
			edge := math.Sqrt(1 - y*y)
			var lit bool
			if p.Waxing() {
				lit = x > edge*c // right side grows
			} else {
				lit = x < -edge*c // left side remains
			}

			px := Dark
			if lit {
				px = Lit
				if onMare(x, y) {
					px = Mare
				}
			}
			if southern {
				g[row][size-1-col] = px
			} else {
				g[row][col] = px
			}
		}
	}
	return g
}

func onMare(x, y float64) bool {
	for _, m := range maria {
		if dx, dy := x-m.x, y-m.y; dx*dx+dy*dy <= m.r*m.r {
			return true
		}
	}
	return false
}
