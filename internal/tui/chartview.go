package tui

import (
	"fmt"
	"image/color"
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/tolaniverse/wthr/internal/braille"
	"github.com/tolaniverse/wthr/internal/chart"
	"github.com/tolaniverse/wthr/internal/render"
	"github.com/tolaniverse/wthr/internal/weather"
)

var (
	colBand     color.Color = lipgloss.Color("#7A6234") // dots between low and high
	colGrid     color.Color = lipgloss.Color("#3A4250")
	colGuide    color.Color = lipgloss.Color("#C8CCD4") // the hovered day
	colLabel    color.Color = lipgloss.Color("#7D8FA9")
	colLabelHot color.Color = lipgloss.Color("#FFFFFF")
)

// chartGutter is the width of the scale on the left, enough for "-10°".
const chartGutter = 5

var chartNode = bloom.NewID("chart")

// tempChart draws daily temperatures as braille line art, in the map's style:
// a scale on the left, the plot, and day labels on the last row.
type tempChart struct {
	days  []weather.Day
	unit  weather.Unit
	label func(weather.Day) string // two cells under each day
	hover int                      // the day under the pointer, or -1
}

// plot lays the days out in a cols×rows area, in the display unit.
func (c tempChart) plot(cols, rows int) chart.Plot {
	n := len(c.days)
	lo, hi, pr := make([]float64, n), make([]float64, n), make([]float64, n)
	for i, d := range c.days {
		lo[i], hi[i], pr[i] = d.Min.In(c.unit), d.Max.In(c.unit), d.PrecipMM
	}
	return chart.Draw(lo, hi, pr, cols-chartGutter, rows-1)
}

// dayAt returns the day under cell x of a cols×rows chart, or -1.
func (c tempChart) dayAt(cols, rows, x int) int {
	if x < chartGutter || len(c.days) == 0 {
		return -1
	}
	return c.plot(cols, rows).DayAt((x-chartGutter)*2 + 1)
}

func (c tempChart) Draw(scr uv.Screen, area uv.Rectangle) {
	cols, rows := area.Dx(), area.Dy()
	if len(c.days) == 0 || cols <= chartGutter+4 || rows < 4 {
		return
	}
	p := c.plot(cols, rows)
	plotCols, plotRows := p.High.Size()

	// A dotted vertical guide through the hovered day.
	var guide *braille.Canvas
	if c.hover >= 0 && c.hover < len(p.DayX) {
		guide = braille.New(plotCols, plotRows)
		for y := 0; y < plotRows*4; y += 2 {
			guide.Set(p.DayX[c.hover], y)
		}
	}

	cell := uv.Cell{Width: 1}
	put := func(x, y int, s string, fg color.Color) {
		cell.Content, cell.Style = s, uv.Style{Fg: fg}
		scr.SetCell(area.Min.X+x, area.Min.Y+y, &cell)
	}

	// Scale: right-aligned labels on the gridlines.
	for _, t := range p.Ticks {
		label := []rune(strconv.FormatFloat(t.Value, 'f', -1, 64) + tickSuffix(c.unit))
		for i, r := range label {
			if x := chartGutter - 1 - len(label) + i; x >= 0 {
				put(x, t.Row, string(r), colLabel)
			}
		}
	}

	// Plot: one color per cell; lines win over the guide, bars, band and grid.
	layers := []struct {
		c  *braille.Canvas
		fg color.Color
	}{{p.High, colHigh}, {p.Low, colLow}, {guide, colGuide}, {p.Precip, colPrecip}, {p.Band, colBand}, {p.Grid, colGrid}}
	for row := range plotRows {
		for col := range plotCols {
			var bits uint8
			var fg color.Color
			for _, l := range layers {
				if b := bitsOf(l.c, col, row); b != 0 {
					bits |= b
					if fg == nil {
						fg = l.fg
					}
				}
			}
			if bits != 0 {
				put(chartGutter+col, row, string(braille.RuneOf(bits)), fg)
			}
		}
	}

	// Day labels under the plot; the hovered one stands out.
	for i, x := range chart.LabelPositions(len(c.days), plotCols, 2) {
		fg := colLabel
		if i == c.hover {
			fg = colLabelHot
		}
		if x < 0 && i != c.hover {
			continue
		}
		if x < 0 { // the hovered day always gets its label, even if crowded out
			x = min(max(p.DayX[i]/2-1, 0), plotCols-2)
		}
		for j, r := range c.label(c.days[i]) {
			put(chartGutter+x+j, rows-1, string(r), fg)
		}
	}
}

// tickSuffix keeps scale labels short: "25°" for °C and °F, "298" for kelvin.
func tickSuffix(u weather.Unit) string {
	if u == weather.Kelvin {
		return ""
	}
	return "°"
}

// chartView is the chart node with hover handling, and the line describing
// the hovered day. withChance adds the chance of rain, which only forecasts have.
func (m *model) chartView(days []weather.Day, label func(weather.Day) string, withChance bool) (bloom.Child, bloom.Child) {
	c := tempChart{days: days, unit: m.unit, label: label, hover: m.chartHover}
	if m.chartHover >= len(days) {
		c.hover = -1
	}
	hoverAt := func(e on.Event) tea.Cmd {
		r, ok := m.ui.Frame().Rect(chartNode)
		if !ok {
			return nil
		}
		m.chartHover = c.dayAt(r.Dx(), r.Dy(), e.X)
		return nil
	}
	node := bloom.Drawable(c).ID(chartNode).On(
		on.Hover(func(over bool) tea.Cmd {
			if !over {
				m.chartHover = -1
			}
			return nil
		}),
		on.Mouse(hoverAt),
		on.ClickAt(hoverAt), // a click selects a day too, for terminals without hover
	)

	detail := "Hover the chart for a day's details."
	if i := c.hover; i >= 0 {
		d := days[i]
		detail = fmt.Sprintf("%s  %s %s  ·  %s – %s  ·  precip %.1f mm",
			d.Date.Format("Mon 2 Jan"), render.Icon(d.Condition.Kind), d.Condition.Description,
			d.Min.Format(m.unit), d.Max.Format(m.unit), d.PrecipMM)
		if withChance {
			detail += fmt.Sprintf(" (%d%%)", d.PrecipChancePct)
		}
		detail += fmt.Sprintf("  ·  wind %.0f km/h", d.WindMaxKmph)
	}
	style := mutedStyle
	if c.hover >= 0 {
		style = lipgloss.NewStyle()
	}
	return node, bloom.Text(detail).Style(style).Truncate()
}
