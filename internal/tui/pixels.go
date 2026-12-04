package tui

import (
	"image/color"

	"bloomfx.dev/bloom"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/tolaniverse/wthr/internal/chart"
	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/weather"
)

// Colors are made once so drawing doesn't allocate a color per cell.
var (
	colHigh   color.Color = lipgloss.Color("#F5A623")
	colLow    color.Color = lipgloss.Color("#5B9BD5")
	colBand   color.Color = lipgloss.Color("#4A3B22")
	colPrecip color.Color = lipgloss.Color("#3FA7A0")
	colLabel  color.Color = lipgloss.Color("#7D8FA9")

	chartPalette = map[chart.Pixel]color.Color{
		chart.Band: colBand, chart.High: colHigh, chart.Low: colLow, chart.Precip: colPrecip,
	}
	moonPalette = map[moon.Pixel]color.Color{
		moon.Dark: lipgloss.Color("#262A33"),
		moon.Lit:  lipgloss.Color("#E9E5D8"),
		moon.Mare: lipgloss.Color("#B5B0A1"),
	}
)

// paintHalfBlocks draws grid into area, two pixels per cell, starting at
// (x0, y0). The zero pixel value is transparent.
func paintHalfBlocks[P comparable](scr uv.Screen, area uv.Rectangle, x0, y0 int, grid [][]P, palette map[P]color.Color) {
	var empty P
	cell := uv.Cell{Width: 1}
	for row := 0; row < len(grid); row += 2 {
		y := y0 + row/2
		if y >= area.Max.Y {
			return
		}
		for col, top := range grid[row] {
			x := x0 + col
			if x >= area.Max.X {
				break
			}
			bottom := empty
			if row+1 < len(grid) {
				bottom = grid[row+1][col]
			}
			switch {
			case top == empty && bottom == empty:
				continue // leave the cell as it is
			case top == empty:
				cell.Content, cell.Style = "▄", uv.Style{Fg: palette[bottom], Bg: beneath(scr, x, y)}
			case bottom == empty:
				cell.Content, cell.Style = "▀", uv.Style{Fg: palette[top], Bg: beneath(scr, x, y)}
			default:
				cell.Content, cell.Style = "▀", uv.Style{Fg: palette[top], Bg: palette[bottom]}
			}
			scr.SetCell(x, y, &cell)
		}
	}
}

// beneath returns the background already at (x, y), for an empty half-pixel to show.
func beneath(scr uv.Screen, x, y int) color.Color {
	if c := scr.CellAt(x, y); c != nil {
		return c.Style.Bg
	}
	return nil
}

// tempChart draws a temperature band and precipitation bars, with day labels on its last row.
type tempChart struct {
	days  []weather.Day
	label func(weather.Day) string // two-cell label under each day
}

func (c tempChart) Draw(scr uv.Screen, area uv.Rectangle) {
	n := len(c.days)
	if n == 0 || area.Dy() < 2 {
		return
	}
	lo, hi, pr := make([]float64, n), make([]float64, n), make([]float64, n)
	for i, d := range c.days {
		lo[i], hi[i], pr[i] = d.Min.In(weather.Celsius), d.Max.In(weather.Celsius), d.PrecipMM
	}
	rows := area.Dy() - 1 // last row holds the labels
	grid := chart.Temps(lo, hi, pr, area.Dx(), rows*2)
	paintHalfBlocks(scr, area, area.Min.X, area.Min.Y, grid, chartPalette)

	cell := uv.Cell{Width: 1, Style: uv.Style{Fg: colLabel}}
	y := area.Max.Y - 1
	for i, x := range chart.LabelPositions(n, area.Dx(), 2) {
		if x < 0 {
			continue
		}
		for j, r := range c.label(c.days[i]) {
			cell.Content = string(r)
			scr.SetCell(area.Min.X+x+j, y, &cell)
		}
	}
}

// moonArt draws the moon as large as fits, centred.
type moonArt struct {
	phase    moon.Phase
	southern bool
}

// Measure asks for a 24-pixel moon: 24 columns, 12 rows.
func (m moonArt) Measure(bloom.Size) bloom.Size { return bloom.Size{W: 24, H: 12} }

func (m moonArt) Draw(scr uv.Screen, area uv.Rectangle) {
	size := min(area.Dx(), area.Dy()*2)
	if size < 4 {
		return
	}
	grid := moon.Draw(m.phase, size, m.southern)
	x0 := area.Min.X + (area.Dx()-size)/2
	y0 := area.Min.Y + (area.Dy()-size/2)/2
	paintHalfBlocks(scr, area, x0, y0, grid, moonPalette)
}
