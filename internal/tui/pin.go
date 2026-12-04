package tui

import (
	"fmt"
	"image"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/render"
	"github.com/tolaniverse/wthr/internal/weather"
	"github.com/tolaniverse/wthr/internal/worldmap"
)

// A pin is a place dropped on the map with a click. Its name and weather are
// fetched at once; hovering it shows a quick view, and v (or its View
// button) opens a modal with everything.
type pin struct {
	at       worldmap.Point
	seq      int
	report   result[weather.Report] // wttr.in: current weather, nearest place, sun and moon
	forecast result[[]weather.Day]  // Open-Meteo
}

const (
	pinForecastDays = 7
	// nearbyKm is how far the nearest named place may be before the pin is
	// called "Near <place>" with the distance.
	nearbyKm = 25
)

// Replies carry the pin's sequence number, so a reply for a pin that has
// since moved is dropped.
type (
	pinReportMsg struct {
		seq int
		rep weather.Report
		err error
	}
	pinForecastMsg struct {
		seq  int
		days []weather.Day
		err  error
	}
)

var (
	detailDialog = bloom.NewID("pin-detail")
	btnStyle     = lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("#E6E6E6")).Background(lipgloss.Color("#3A4250"))
	btnOnStyle   = btnStyle.Foreground(ink).Background(accent).Bold(true)
	peekStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).
			Background(lipgloss.Color("#1E222A")).Padding(0, 1)
)

// dropPin puts the pin at p, with a short expand, and starts loading it.
func (m *model) dropPin(p worldmap.Point) tea.Cmd {
	m.pinSeq++
	m.pin = &pin{at: p, seq: m.pinSeq}
	m.pinHover, m.peekHover = false, false
	return tea.Batch(m.pinPulse.ShowFor(450*time.Millisecond), m.syncPeek(), m.fetchPin())
}

// clearPin removes the pin and anything showing it.
func (m *model) clearPin() tea.Cmd {
	m.pin, m.pinHover, m.peekHover = nil, false, false
	return tea.Batch(m.syncPeek(), m.closeDetail())
}

// fetchPin (re)loads the pin's weather and forecast.
func (m *model) fetchPin() tea.Cmd {
	p := m.pin
	if p == nil {
		return nil
	}
	p.report, p.forecast = result[weather.Report]{}, result[[]weather.Day]{}
	loc := weather.Location{Lat: p.at.Lat, Lon: p.at.Lon}
	ctx, d, seq := m.ctx, m.deps, p.seq
	return tea.Batch(
		func() tea.Msg {
			rep, err := d.Reporter.Report(ctx, loc)
			return pinReportMsg{seq: seq, rep: rep, err: err}
		},
		func() tea.Msg {
			days, err := d.Forecaster.Forecast(ctx, loc, pinForecastDays)
			return pinForecastMsg{seq: seq, days: days, err: err}
		},
	)
}

func (m *model) pinLoaded(msg tea.Msg) {
	switch msg := msg.(type) {
	case pinReportMsg:
		if m.pin != nil && msg.seq == m.pin.seq {
			m.pin.report = result[weather.Report]{val: msg.rep, err: msg.err, done: true}
		}
	case pinForecastMsg:
		if m.pin != nil && msg.seq == m.pin.seq {
			m.pin.forecast = result[[]weather.Day]{val: msg.days, err: msg.err, done: true}
		}
	}
}

// place names the pin: the nearest named place, "Near <place>" with the
// distance when that's more than nearbyKm away, or "Open water".
func (p *pin) place() (title, detail string) {
	coords := weather.FormatCoords(p.at.Lat, p.at.Lon)
	switch {
	case !p.report.done:
		return "Looking up…", coords
	case p.report.err != nil:
		return "Unknown place", coords
	}
	near := p.report.val.Nearest
	if near.Name == "" {
		return "Open water", coords
	}
	region := near.Region
	if region == near.Name {
		region = "" // "Lagos, Lagos" says nothing new
	}
	region = joinNonEmpty(", ", region, near.Country)
	km := weather.DistanceKm(weather.Location{Lat: p.at.Lat, Lon: p.at.Lon}, near)
	if km >= nearbyKm {
		return "Near " + near.Name, joinNonEmpty(" · ", region, fmt.Sprintf("%.0f km away", km))
	}
	return near.Name, joinNonEmpty(" · ", region, coords)
}

// label is the short text drawn beside the pin on the map.
func (p *pin) label(u weather.Unit) string {
	title, _ := p.place()
	if p.report.done && p.report.err == nil {
		return title + " " + p.report.val.Current.Temp.Format(u)
	}
	return title
}

func joinNonEmpty(sep string, parts ...string) string {
	out := parts[:0:0]
	for _, s := range parts {
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, sep)
}

// syncPeek shows the quick view, and expands the pin, while the pointer is
// over the pin or the quick view, and hides them otherwise.
func (m *model) syncPeek() tea.Cmd {
	want := m.pin != nil && (m.pinHover || m.peekHover)
	switch {
	case want && !m.peek.Shown():
		return tea.Batch(m.peek.Show(), m.pinGlow.Show())
	case !want && m.peek.Shown():
		return tea.Batch(m.peek.Hide(), m.pinGlow.Hide())
	}
	return nil
}

// pinCell is where the pin is drawn in a cols×rows map area, in cells.
func (m *model) pinCell(cols, rows int) (x, y int, ok bool) {
	if m.pin == nil {
		return 0, 0, false
	}
	v := m.mapView()
	x0, y0, w, h := mapFit(cols, rows, v)
	px, py, ok := v.Pixel(m.pin.at, w, h)
	if !ok {
		return 0, 0, false
	}
	return (x0 + px) / 2, (y0 + py) / 4, true
}

// onPin reports whether a cell of the map node is on the pin: its own cell
// or the one either side, so it's easy to hit.
func (m *model) onPin(x, y int) bool {
	r, ok := m.ui.Frame().Rect(mapNode)
	if !ok {
		return false
	}
	px, py, ok := m.pinCell(r.Dx(), r.Dy())
	return ok && y == py && x >= px-1 && x <= px+1
}

// peekLayer is the quick view beside the pin, or nil when it isn't shown.
func (m *model) peekLayer() *bloom.LayerNode {
	if m.pin == nil || !m.peek.Visible() {
		return nil
	}
	r, ok := m.ui.Frame().Rect(mapNode)
	if !ok {
		return nil
	}
	px, py, ok := m.pinCell(r.Dx(), r.Dy())
	if !ok {
		return nil
	}
	content := m.peekContent()
	size := bloom.Measure(r.Dx(), r.Dy(), content)
	// Right of the pin, or left of it when it doesn't fit; nudged to stay inside.
	x := px + 2
	if x+size.W > r.Dx() {
		x = max(px-1-size.W, 0)
	}
	y := min(max(py-1, 0), max(r.Dy()-size.H, 0))

	layer := bloom.Layer(content).
		Place(image.Rect(x, y, x, y)).
		On(on.Hover(func(over bool) tea.Cmd {
			m.peekHover = over
			return m.syncPeek()
		})).
		Presence(m.peek, fx.Fade{})
	return &layer
}

func (m *model) peekContent() bloom.Child {
	p := m.pin
	title, detail := p.place()
	rows := []bloom.Child{
		bloom.Text(title).Style(lipgloss.NewStyle().Bold(true).Foreground(accent)).NoWrap(),
		bloom.Text(detail).Style(mutedStyle).NoWrap(),
	}
	switch rep := p.report; {
	case !rep.done:
		rows = append(rows, bloom.Skeleton(22, 30).Shimmer(m.shimmer.Float()))
	case rep.err != nil:
		rows = append(rows, bloom.Text("Couldn't load: "+rep.err.Error()).Style(lipgloss.NewStyle().Foreground(alert)))
	default:
		c := rep.val.Current
		rows = append(rows,
			bloom.Text(fmt.Sprintf("%s  %s  %s", render.Icon(c.Condition.Kind), c.Temp.Format(m.unit), c.Condition.Description)).NoWrap(),
			bloom.Text(fmt.Sprintf("feels %s · wind %d km/h %s · humidity %d%%",
				c.FeelsLike.Format(m.unit), c.WindKmph, c.WindDir, c.HumidityPct)).Style(mutedStyle).NoWrap(),
		)
	}
	rows = append(rows, bloom.Fixed(1, nil), bloom.Row(
		m.button("peek-view", "View  v", m.openDetail),
		m.button("peek-city", "Set as city", m.pinAsCity),
	).Gap(1))
	return bloom.Box(peekStyle, bloom.Column(rows...))
}

// button is a clickable, focusable button; it's highlighted while focused.
func (m *model) button(id bloom.ID, label string, press func() tea.Cmd) bloom.Child {
	style := btnStyle
	if m.focus.Is(id) {
		style = btnOnStyle
	}
	return bloom.Text(label).Style(style).NoWrap().ID(id).Focusable().On(on.Press(press))
}

// pinAsCity makes the pin the city every tab shows.
func (m *model) pinAsCity() tea.Cmd {
	if m.pin == nil {
		return nil
	}
	q := fmt.Sprintf("%.4f,%.4f", m.pin.at.Lat, m.pin.at.Lon)
	return tea.Batch(m.clearPin(), m.setQuery(q))
}

func (m *model) openDetail() tea.Cmd {
	if m.pin == nil || m.detail.Shown() {
		return nil
	}
	m.focus.Push(detailDialog)
	m.focus.Set("detail-close")
	return m.detail.Show()
}

func (m *model) closeDetail() tea.Cmd {
	if !m.detail.Shown() {
		return nil
	}
	m.focus.Pop()
	return m.detail.Hide()
}

// detailLayer is the modal with everything about the pin.
func (m *model) detailLayer() bloom.LayerNode {
	var content bloom.Child = bloom.Text("")
	if p := m.pin; p != nil {
		title, detail := p.place()
		// The buttons sit on the top row so a short terminal, which cuts the
		// bottom of the modal off, can't hide them.
		rows := []bloom.Child{
			bloom.Row(
				bloom.Text(title).Style(lipgloss.NewStyle().Bold(true).Foreground(accent)).NoWrap(),
				bloom.Text("  "+detail).Style(mutedStyle).Truncate(),
				bloom.Space(),
				m.button("detail-city", "Set as city", m.pinAsCity),
				bloom.Fixed(2, nil),
				m.button("detail-close", "Close  esc", m.closeDetail),
			),
			bloom.Fixed(1, nil),
		}
		rep := p.report
		if pl := pending(m, rep, 40, 0, 30, 30, 30); pl != nil {
			rows = append(rows, pl)
		} else {
			rows = append(rows, bloom.View(str(render.Current(rep.val, m.unit))), bloom.Text(m.skyLine(rep.val)).Style(mutedStyle))
		}
		rows = append(rows, bloom.Fixed(1, nil))
		if pl := pending(m, p.forecast, 50, 0, 70, 70, 70); pl != nil {
			rows = append(rows, pl)
		} else {
			loc := weather.Location{Lat: p.at.Lat, Lon: p.at.Lon}
			if rep.done && rep.err == nil {
				loc = rep.val.Location
			}
			rows = append(rows, bloom.View(str(render.Forecast(loc, p.forecast.val, m.unit))))
		}
		content = bloom.Column(rows...)
	}
	return bloom.Layer(bloom.Box(dialogStyle, content)).
		ID(detailDialog).
		Modal().
		On(on.ClickOutside(m.closeDetail)).
		Backdrop(fx.Dim{Amount: 0.6}).
		Presence(m.detail, fx.Fade{}, fx.Slide{From: bloom.Bottom})
}

// skyLine sums up the moon for the pin's day (the sun is in the box above).
func (m *model) skyLine(rep weather.Report) string {
	p := moon.At(m.deps.Now())
	sky := fmt.Sprintf("Moon %s %s, %.0f%% lit", p.Emoji(), p.Name(), p.Illumination*100)
	if len(rep.Days) > 0 {
		a := rep.Days[0].Astro
		sky += fmt.Sprintf(" · rises %s · sets %s", a.Moonrise, a.Moonset)
	}
	return sky
}
