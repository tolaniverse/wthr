package moon

import "github.com/tolaniverse/wthr/internal/braille"

// Art is the moon as braille line art, in layers of the same size so each
// can get its own color: the limb (the disc's edge) split into its lit and
// dark halves, the terminator (where day meets night on the moon), and
// dotted textures for the lit highlands, the maria and the night side.
type Art struct {
	LimbLit, LimbDark *braille.Canvas
	Terminator        *braille.Canvas
	Lit, Mare, Dark   *braille.Canvas
}

// Layers returns the layers from the most to the least prominent, the order
// to pick a cell's color in when layers share it.
func (a Art) Layers() []*braille.Canvas {
	return []*braille.Canvas{a.Terminator, a.LimbLit, a.LimbDark, a.Lit, a.Mare, a.Dark}
}

// DrawBraille draws the moon for p as large as fits a cols×rows cell area,
// centred. Braille dots are square, so the disc is round.
func DrawBraille(p Phase, cols, rows int, southern bool) Art {
	a := Art{}
	for _, c := range []**braille.Canvas{&a.LimbLit, &a.LimbDark, &a.Terminator, &a.Lit, &a.Mare, &a.Dark} {
		*c = braille.New(cols, rows)
	}
	d := min(cols*2, rows*4) // diameter in dots
	if d < 8 {
		return a
	}
	g := Draw(p, d, southern)
	x0, y0 := (cols*2-d)/2, (rows*4-d)/2

	inside := func(x, y int) bool { return y >= 0 && y < d && x >= 0 && x < d && g[y][x] != Empty }
	lit := func(x, y int) bool { return g[y][x] == Lit || g[y][x] == Mare }

	for y := range d {
		for x := range d {
			if !inside(x, y) {
				continue
			}
			dx, dy := x0+x, y0+y
			edge := !inside(x-1, y) || !inside(x+1, y) || !inside(x, y-1) || !inside(x, y+1)
			// The terminator is where a row changes from lit to dark.
			term := (inside(x-1, y) && lit(x-1, y) != lit(x, y)) || (inside(x+1, y) && lit(x+1, y) != lit(x, y))
			switch {
			case edge && lit(x, y):
				a.LimbLit.Set(dx, dy)
			case edge:
				a.LimbDark.Set(dx, dy)
			case term && lit(x, y):
				a.Terminator.Set(dx, dy)
			case g[y][x] == Lit && (x+y)%2 == 0: // half the dots: the bright highlands
				a.Lit.Set(dx, dy)
			case g[y][x] == Mare && x%2 == 0 && y%2 == 0: // a quarter: the darker seas
				a.Mare.Set(dx, dy)
			case g[y][x] == Dark && x%4 == 0 && y%4 == 0: // a faint earthshine
				a.Dark.Set(dx, dy)
			}
		}
	}
	return a
}
