package tui

import (
	"fmt"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/render"
	"github.com/tolaniverse/wthr/internal/weather"
)

var (
	accent = lipgloss.Color("#F5A623")
	muted  = lipgloss.Color("#7D8FA9")
	line   = lipgloss.Color("#4A5568")
	ink    = lipgloss.Color("#1A1D23")
	alert  = lipgloss.Color("#E0707A")

	brandStyle  = lipgloss.NewStyle().Bold(true).Foreground(ink).Background(accent).Padding(0, 1)
	titleStyle  = lipgloss.NewStyle().Bold(true).Padding(0, 1)
	mutedStyle  = lipgloss.NewStyle().Foreground(muted)
	tabStyle    = lipgloss.NewStyle().Foreground(muted).Padding(0, 1)
	tabOnStyle  = lipgloss.NewStyle().Bold(true).Foreground(ink).Background(accent).Padding(0, 1)
	panelStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(line).Padding(0, 1)
	dialogStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(1, 2)
	toastStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(alert).Padding(0, 1).MaxWidth(60)
)

var searchLayer = bloom.NewID("search")

// str places an already-rendered string; bloom parses it once and reuses it while unchanged.
type str string

func (s str) View() string { return string(s) }

func (m *model) layout() bloom.Child {
	base := bloom.Column(
		m.header(),
		m.tabBar(),
		bloom.Fill(bloom.Box(panelStyle, m.body())),
		bloom.Text(m.help()).Style(mutedStyle).Truncate(),
	)

	search := bloom.Layer(bloom.Box(dialogStyle, bloom.Column(
		bloom.Text("Choose a city").Style(lipgloss.NewStyle().Bold(true)),
		bloom.Text(`"City", "City, Country" or "lat,lon"`).Style(mutedStyle),
		bloom.Fixed(1, nil),
		bloom.View(&m.input),
	))).
		ID(searchLayer).
		Modal().
		On(on.ClickOutside(m.closeSearch)).
		Backdrop(fx.Dim{Amount: 0.6}).
		Presence(m.search, fx.Fade{}, fx.Slide{From: bloom.Top})

	toast := bloom.Layer(bloom.Box(toastStyle, bloom.Text(m.toastText))).
		Anchor(bloom.End, bloom.End).
		Margin(1).
		Presence(m.toast, fx.Slide{From: bloom.Right})

	return bloom.Overlay(base, search, m.detailLayer(), toast)
}

func (m *model) header() bloom.Child {
	place := "no city chosen"
	switch {
	case m.locating:
		place = "finding " + m.query + "…"
	case m.loc != nil:
		place = m.loc.Display()
	}
	status := m.unit.Symbol()
	if !m.updated.IsZero() {
		status += "  ·  updated " + m.updated.Format("15:04")
	}
	return bloom.Row(
		bloom.Text("wthr").Style(brandStyle),
		bloom.Text(place).Style(titleStyle).Truncate(),
		bloom.Space(),
		bloom.Text(status+" ").Style(mutedStyle),
	)
}

func (m *model) tabBar() bloom.Child {
	tabs := make([]bloom.Child, 0, tabCount)
	for t := range m.tabCount() {
		style := tabStyle
		if t == m.tab {
			style = tabOnStyle
		}
		tabs = append(tabs, bloom.Text(fmt.Sprintf("%d %s", t+1, tabNames[t])).Style(style).
			On(on.Click(func() tea.Cmd { m.tab, m.chartHover = t, -1; return nil })))
	}
	return bloom.Row(tabs...).Gap(1)
}

func (m *model) help() string {
	h := " ←/→ tabs · / city · u units · r refresh · q quit"
	switch m.tab {
	case tabMoon:
		h = " [/] day · space animate · 0 today ·" + h
	case tabMap:
		h = " click: pin · v details · o overlay · b borders · +/- zoom · 0 world ·" + h
	}
	return h
}

func (m *model) body() bloom.Child {
	if m.loc == nil && !m.locating {
		return bloom.Centered(bloom.Text("Press / to choose a city.").Style(mutedStyle))
	}
	switch m.tab {
	case tabForecast:
		return m.forecastBody()
	case tabHistory:
		return m.historyBody()
	case tabMoon:
		return m.moonBody()
	case tabMap:
		return m.mapBody()
	}
	return m.nowBody()
}

// pending returns a loading or error placeholder, or nil when r has data.
func pending[T any](m *model, r result[T], skeleton ...int) bloom.Child {
	switch {
	case !r.done:
		return bloom.Skeleton(skeleton...).Shimmer(m.shimmer.Float())
	case r.err != nil:
		return bloom.Text("Couldn't load this: " + r.err.Error()).Style(lipgloss.NewStyle().Foreground(alert))
	}
	return nil
}

func (m *model) nowBody() bloom.Child {
	if p := pending(m, m.report, 30, 0, 24, 20, 0, 44, 44, 26); p != nil {
		return p
	}
	rep := m.report.val
	rep.Location = *m.loc
	children := []bloom.Child{bloom.View(str(render.Current(rep, m.unit)))}
	if m.forecast.done && m.forecast.err == nil && len(m.forecast.val) > 0 {
		next := m.forecast.val[:min(3, len(m.forecast.val))]
		children = append(children, bloom.Fixed(1, nil), bloom.View(str(render.Forecast(*m.loc, next, m.unit))))
	}
	return bloom.Column(children...)
}

func (m *model) forecastBody() bloom.Child {
	if p := pending(m, m.forecast, 40, 0, 60, 60, 60, 60, 60); p != nil {
		return p
	}
	days := m.forecast.val
	plot, detail := m.chartView(days, weekdayLabel, true)
	return bloom.Column(
		bloom.Text(fmt.Sprintf("Next %d days", len(days))).Style(lipgloss.NewStyle().Bold(true)),
		legend(days, m.unit),
		bloom.Fill(plot).Min(8),
		detail,
		bloom.Fixed(1, nil),
		bloom.View(str(render.Forecast(*m.loc, days, m.unit))),
	)
}

func (m *model) historyBody() bloom.Child {
	if p := pending(m, m.history, 40, 0, 60, 60, 60, 60, 60); p != nil {
		return p
	}
	days := m.history.val
	if len(days) == 0 {
		return bloom.Text("No history for this place.").Style(mutedStyle)
	}
	title := fmt.Sprintf("Last %d days · %s to %s", len(days),
		days[0].Date.Format("2 Jan"), days[len(days)-1].Date.Format("2 Jan"))
	plot, detail := m.chartView(days, dayOfMonthLabel, false)
	return bloom.Column(
		bloom.Text(title).Style(lipgloss.NewStyle().Bold(true)),
		legend(days, m.unit),
		bloom.Fill(plot),
		detail,
		bloom.Fixed(1, nil),
		bloom.View(str(render.HistorySummary(days, m.unit))),
	)
}

func (m *model) moonBody() bloom.Child {
	at := m.moonTime()
	p := moon.At(at)
	info := render.MoonInfo{
		At:       at,
		Phase:    p,
		NextNew:  moon.Next(at, 0),
		NextFull: moon.Next(at, 0.5),
		Location: m.loc,
	}
	if m.report.done && m.report.err == nil {
		day := at.Format(time.DateOnly)
		for _, d := range m.report.val.Days {
			if d.Date.Format(time.DateOnly) == day {
				info.Astro = &d.Astro
			}
		}
	}
	southern := m.loc != nil && m.loc.Lat < 0
	return bloom.Row(
		bloom.Fill(bloom.Drawable(moonArt{phase: p, southern: southern})),
		bloom.Centered(bloom.View(str(render.MoonDetails(info)))),
	).Gap(4)
}

// legend explains the chart's colors and its extremes.
func legend(days []weather.Day, u weather.Unit) bloom.Child {
	hi, lo := days[0].Max, days[0].Min
	rain := 0.0
	for _, d := range days {
		if d.Max.In(weather.Celsius) > hi.In(weather.Celsius) {
			hi = d.Max
		}
		if d.Min.In(weather.Celsius) < lo.In(weather.Celsius) {
			lo = d.Min
		}
		rain = max(rain, d.PrecipMM)
	}
	return bloom.Row(
		bloom.Text("━ high "+hi.Format(u)).Style(lipgloss.NewStyle().Foreground(colHigh)),
		bloom.Text("━ low "+lo.Format(u)).Style(lipgloss.NewStyle().Foreground(colLow)),
		bloom.Text(fmt.Sprintf("▮ precip, max %.1f mm", rain)).Style(lipgloss.NewStyle().Foreground(colPrecip)),
	).Gap(3)
}

func weekdayLabel(d weather.Day) string    { return d.Date.Format("Mon")[:2] }
func dayOfMonthLabel(d weather.Day) string { return fmt.Sprintf("%2d", d.Date.Day()) }
