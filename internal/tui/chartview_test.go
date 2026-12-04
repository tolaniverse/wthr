package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/tolaniverse/wthr/internal/weather"
)

func TestForecastChartIsBraille(t *testing.T) {
	m := newTestModel(&fake{}, "Lagos")
	load(m, "Lagos")
	m.tab = tabForecast
	out := screen(m)
	if n := braillePixels(out); n < 100 {
		t.Errorf("forecast chart should be braille line art, got %d braille cells:\n%s", n, out)
	}
	for _, want := range []string{"Next 16 days", "Hover the chart", "°", "Fr", "16-day forecast"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	m.tab = tabHistory
	if n := braillePixels(screen(m)); n < 100 {
		t.Errorf("history chart should be braille too, got %d cells", n)
	}
}

func TestChartLayersAndScale(t *testing.T) {
	days := days(now, 7)
	c := tempChart{days: days, unit: weather.Celsius, label: weekdayLabel, hover: 2}
	buf := uv.NewScreenBuffer(60, 16)
	c.Draw(buf, uv.Rect(0, 0, 60, 16))

	colors := map[any]int{}
	var scale strings.Builder
	for y := range 16 {
		for x := range 60 {
			cell := buf.CellAt(x, y)
			if cell == nil || cell.Content == "" || cell.Content == " " {
				continue
			}
			colors[cell.Style.Fg]++
			if x < chartGutter {
				scale.WriteString(cell.Content)
			}
		}
		scale.WriteByte('\n')
	}
	for name, fg := range map[string]any{"high": colHigh, "low": colLow, "guide": colGuide, "precip": colPrecip, "band": colBand, "grid": colGrid, "hovered label": colLabelHot} {
		if colors[fg] == 0 {
			t.Errorf("no %s cells drawn", name)
		}
	}
	// days() spans 24…26°C lows and 30…33°C highs: the scale covers it in round steps.
	if s := scale.String(); !strings.Contains(s, "°") || !strings.Contains(s, "35°") || !strings.Contains(s, "20°") {
		t.Errorf("scale labels:\n%s", s)
	}

	c.unit = weather.Kelvin
	buf = uv.NewScreenBuffer(60, 16)
	c.Draw(buf, uv.Rect(0, 0, 60, 16))
	if cell := buf.CellAt(chartGutter-2, 0); cell == nil || cell.Content == "°" {
		t.Error("kelvin labels should have no degree sign")
	}
}

func TestChartHover(t *testing.T) {
	m := newTestModel(&fake{}, "Lagos")
	load(m, "Lagos")
	m.tab = tabForecast
	m.View()
	r, ok := m.ui.Frame().Rect(chartNode)
	if !ok {
		t.Fatal("chart not on screen")
	}
	// Point at the fourth day's column, through bloom.
	c := tempChart{days: m.forecast.val, unit: m.unit}
	p := c.plot(r.Dx(), r.Dy())
	m.Update(tea.MouseMotionMsg{X: r.Min.X + chartGutter + p.DayX[3]/2, Y: r.Min.Y + r.Dy()/2})
	if m.chartHover != 3 {
		t.Fatalf("hovered day = %d, want 3", m.chartHover)
	}
	d := m.forecast.val[3]
	want := d.Date.Format("Mon 2 Jan") + "  ☀️ Clear sky  ·  " + d.Min.Format(m.unit) + " – " + d.Max.Format(m.unit)
	if out := screen(m); !strings.Contains(out, want) || !strings.Contains(out, "precip 3.0 mm (0%)  ·  wind 0 km/h") {
		t.Errorf("detail line missing %q:\n%s", want, out)
	}

	// Pointing at the scale, or switching tabs, clears it.
	m.Update(tea.MouseMotionMsg{X: r.Min.X + 1, Y: r.Min.Y + 1})
	if m.chartHover != -1 {
		t.Errorf("over the scale: hovered day = %d", m.chartHover)
	}
	m.chartHover = 3
	m.Update(key(tea.KeyRight, ""))
	if m.chartHover != -1 {
		t.Error("switching tabs should clear the hovered day")
	}
}
