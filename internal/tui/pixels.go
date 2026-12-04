package tui

import (
	"image/color"

	"bloomfx.dev/bloom"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/tolaniverse/wthr/internal/braille"
	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/render"
)

// Colors shared by the charts and their legends, made once so drawing
// doesn't allocate a color per cell.
var (
	colHigh   color.Color = lipgloss.Color("#F5A623")
	colLow    color.Color = lipgloss.Color("#5B9BD5")
	colPrecip color.Color = lipgloss.Color("#3FA7A0")
)

// beneath returns the background already at (x, y), for an empty half-pixel to show.
func beneath(scr uv.Screen, x, y int) color.Color {
	if c := scr.CellAt(x, y); c != nil {
		return c.Style.Bg
	}
	return nil
}

// moonArt draws the moon as braille line art, as large as fits, centred.
type moonArt struct {
	phase    moon.Phase
	southern bool
}

// Measure asks for a 24×12 cell moon.
func (m moonArt) Measure(bloom.Size) bloom.Size { return bloom.Size{W: 24, H: 12} }

func (m moonArt) Draw(scr uv.Screen, area uv.Rectangle) {
	art := moon.DrawBraille(m.phase, area.Dx(), area.Dy(), m.southern)
	layers := art.Layers()
	cell := uv.Cell{Width: 1}
	for row := range area.Dy() {
		for col := range area.Dx() {
			var bits uint8
			var fg color.Color
			for i, l := range layers {
				if b := l.Bits(col, row); b != 0 {
					bits |= b
					if fg == nil {
						fg = render.MoonPalette[i]
					}
				}
			}
			if bits == 0 {
				continue
			}
			cell.Content, cell.Style = string(braille.RuneOf(bits)), uv.Style{Fg: fg}
			scr.SetCell(area.Min.X+col, area.Min.Y+row, &cell)
		}
	}
}
