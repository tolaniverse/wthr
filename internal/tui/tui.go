// Package tui is the interactive `wthr view` app, built with Bubble Tea and bloom.
package tui

import (
	"context"
	"fmt"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/tolaniverse/wthr/internal/weather"
	"github.com/tolaniverse/wthr/internal/worldmap"
)

// Deps are the data sources and clock the app uses.
type Deps struct {
	Geo        Geocoder
	Reporter   Reporter
	Forecaster Forecaster
	Historian  Historian
	Gridder    Gridder // optional: map overlays
	Now        func() time.Time
}

// Options are the starting preferences.
type Options struct {
	City         string // empty opens the city search
	Unit         weather.Unit
	Experimental bool // adds the Map tab
}

// Run starts the app and blocks until the user quits or ctx is cancelled.
func Run(ctx context.Context, deps Deps, opts Options) error {
	_, err := tea.NewProgram(newModel(ctx, deps, opts), tea.WithContext(ctx)).Run()
	if err != nil {
		return fmt.Errorf("run view: %w", err)
	}
	return nil
}

type tab int

const (
	tabNow tab = iota
	tabForecast
	tabHistory
	tabMoon
	tabMap // experimental
	tabCount
)

var tabNames = [tabCount]string{"Now", "Forecast", "History", "Moon", "Map"}

// moonCycleRate is how many days the moon advances per second while cycling.
const moonCycleRate = 3.0

type model struct {
	ctx  context.Context
	deps Deps
	ui   *bloom.Root

	width, height int

	tab          tab
	unit         weather.Unit
	experimental bool

	// Location. seq increases on every new query so late replies can be dropped.
	query    string
	loc      *weather.Location
	seq      int
	locating bool

	report   result[weather.Report]
	forecast result[[]weather.Day]
	history  result[[]weather.Day]
	updated  time.Time

	// Moon tab: offset from now in days, plus a running cycle animation.
	moonDays float64
	cycle    anim.Ticker

	// Map tab: zoom level, the coordinates under the pointer, the overlay
	// shown, overlay data per view, and the last coastline drawing.
	mapZoom      int
	mapHover     *worldmap.Point
	mapLayer     layer
	chartHover   int               // the day under the pointer on the Forecast or History chart, or -1
	mapBorders   bool              // land borders between countries
	hoverCountry *worldmap.Country // under the pointer
	heat         map[string]*heatState
	outline      *outlineCache

	// A pin dropped on the map, the pointer over it or its quick view, and
	// the animations for the quick view, the pin's expand, and the detail modal.
	pin       *pin
	pinSeq    int
	pinHover  bool
	peekHover bool
	peek      anim.Presence
	pinPulse  anim.Presence // the expand when a pin is dropped
	pinGlow   anim.Presence // the expand while hovered
	detail    anim.Presence
	focus     bloom.Focus

	search    anim.Presence
	input     textinput.Model
	toast     anim.Presence
	toastText string
	shimmer   anim.Sequence
}

func newModel(ctx context.Context, deps Deps, opts Options) *model {
	in := textinput.New()
	in.Placeholder = `Lagos, Nigeria   or   6.45,3.39`
	in.Prompt = "› "
	in.SetWidth(36)

	return &model{
		ctx:          ctx,
		deps:         deps,
		ui:           bloom.New(),
		unit:         opts.Unit,
		experimental: opts.Experimental,
		query:        opts.City,
		input:        in,
		search:       anim.NewPresence(anim.Duration(160 * time.Millisecond)),
		toast:        anim.NewPresence(),
		shimmer:      anim.NewLoop(1400 * time.Millisecond),
		cycle:        anim.NewTicker(),
		heat:         map[string]*heatState{},
		mapBorders:   true,
		chartHover:   -1,
		peek:         anim.NewPresence(anim.Duration(140 * time.Millisecond)),
		pinPulse:     anim.NewPresence(anim.Duration(220 * time.Millisecond)),
		pinGlow:      anim.NewPresence(anim.Duration(180 * time.Millisecond)),
		detail:       anim.NewPresence(anim.Duration(180 * time.Millisecond)),
		outline:      &outlineCache{},
	}
}

func (m *model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.ui.Init(), m.shimmer.Loop()}
	if m.query != "" {
		cmds = append(cmds, m.setQuery(m.query))
	} else {
		cmds = append(cmds, m.openSearch())
	}
	return tea.Batch(cmds...)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		cmd = m.key(msg)
	case locatedMsg:
		cmd = m.located(msg)
	case reportMsg:
		if msg.seq == m.seq {
			m.report = result[weather.Report]{val: msg.rep, err: msg.err, done: true}
			if m.loc != nil && m.loc.Name == "" && msg.err == nil {
				named := *m.loc // chosen by coordinates: take the report's place name
				named.Name, named.Region, named.Country = msg.rep.Location.Name, msg.rep.Location.Region, msg.rep.Location.Country
				m.loc = &named
			}
			cmd = m.loaded(msg.err)
		}
	case forecastMsg:
		if msg.seq == m.seq {
			m.forecast = result[[]weather.Day]{val: msg.days, err: msg.err, done: true}
			cmd = m.loaded(msg.err)
		}
	case historyMsg:
		if msg.seq == m.seq {
			m.history = result[[]weather.Day]{val: msg.days, err: msg.err, done: true}
			cmd = m.loaded(msg.err)
		}
	case heatMsg:
		cmd = m.heatLoaded(msg)
	case pinReportMsg, pinForecastMsg:
		m.pinLoaded(msg)
	default:
		if m.search.Shown() { // let the text input see cursor blinks
			m.input, cmd = m.input.Update(msg)
		}
	}
	return m, tea.Batch(cmd, m.ensureHeat(), m.ui.Update(msg), anim.Update(msg, &m.search, &m.toast, &m.shimmer, &m.cycle, &m.peek, &m.pinPulse, &m.pinGlow, &m.detail))
}

func (m *model) key(msg tea.KeyPressMsg) tea.Cmd {
	k := msg.String()
	if k == "ctrl+c" {
		return tea.Quit
	}
	if m.detail.Shown() {
		// The modal owns the keyboard: tab moves between its buttons, enter
		// presses one, esc closes it.
		if cmd, ok := m.focus.Update(msg, m.ui.Frame()); ok {
			return cmd
		}
		if k == "esc" || k == "q" {
			return m.closeDetail()
		}
		return nil
	}
	if m.tab == tabMap && m.pin != nil && k == "esc" {
		return m.clearPin()
	}
	if m.search.Shown() {
		switch k {
		case "esc":
			return m.closeSearch()
		case "enter":
			q := m.input.Value()
			if q == "" {
				return nil
			}
			return tea.Batch(m.closeSearch(), m.setQuery(q))
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return cmd
	}

	n := m.tabCount()
	switch k {
	case "q", "esc":
		return tea.Quit
	case "right", "l", "tab":
		m.tab, m.chartHover = (m.tab+1)%n, -1
	case "left", "h", "shift+tab":
		m.tab, m.chartHover = (m.tab+n-1)%n, -1
	case "1", "2", "3", "4", "5":
		if t := tab(k[0] - '1'); t < n {
			m.tab, m.chartHover = t, -1
		}
	case "u":
		m.unit = (m.unit + 1) % 3
	case "/", "c":
		return m.openSearch()
	case "r":
		return m.refresh()
	}
	switch m.tab {
	case tabMoon:
		return m.moonKey(k)
	case tabMap:
		return m.mapKey(k)
	}
	return nil
}

// tabCount is how many tabs are shown: the Map tab is experimental.
func (m *model) tabCount() tab {
	if m.experimental {
		return tabCount
	}
	return tabMap
}

func (m *model) moonKey(k string) tea.Cmd {
	switch k {
	case "]":
		m.moonDays++
	case "[":
		m.moonDays--
	case "0":
		m.stopCycle()
		m.moonDays = 0
	case "space":
		if m.cycle.Animating() {
			m.stopCycle()
			return nil
		}
		m.cycle = anim.NewTicker()
		return m.cycle.Start()
	}
	return nil
}

// stopCycle folds the running animation into the fixed offset.
func (m *model) stopCycle() {
	m.moonDays += m.cycle.Seconds() * moonCycleRate
	m.cycle.Stop()
	m.cycle = anim.NewTicker()
}

// moonTime is the instant the moon tab shows.
func (m *model) moonTime() time.Time {
	days := m.moonDays + m.cycle.Seconds()*moonCycleRate
	return m.deps.Now().Add(time.Duration(days * 24 * float64(time.Hour)))
}

// setQuery starts resolving a new location and forgets the old data.
func (m *model) setQuery(q string) tea.Cmd {
	m.seq++
	m.query, m.locating = q, true
	m.report, m.forecast, m.history = result[weather.Report]{}, result[[]weather.Day]{}, result[[]weather.Day]{}
	return m.locateCmd(m.seq, q)
}

func (m *model) located(msg locatedMsg) tea.Cmd {
	if msg.seq != m.seq {
		return nil
	}
	m.locating = false
	if msg.err != nil {
		cmd := m.notify(msg.err.Error())
		if m.loc == nil { // nothing to show yet: ask again
			return tea.Batch(cmd, m.openSearch())
		}
		// Keep showing the previous city; its data was cleared, so fetch it again.
		m.query = m.loc.Display()
		return tea.Batch(cmd, m.fetchAll(m.seq, *m.loc))
	}
	m.loc = &msg.loc
	return m.fetchAll(m.seq, msg.loc)
}

func (m *model) refresh() tea.Cmd {
	if m.loc == nil || m.locating {
		return nil
	}
	m.seq++
	m.report, m.forecast, m.history = result[weather.Report]{}, result[[]weather.Day]{}, result[[]weather.Day]{}
	clear(m.heat)
	return tea.Batch(m.fetchAll(m.seq, *m.loc), m.fetchPin())
}

func (m *model) loaded(err error) tea.Cmd {
	m.updated = m.deps.Now()
	if err != nil {
		return m.notify(err.Error())
	}
	return nil
}

func (m *model) notify(text string) tea.Cmd {
	m.toastText = text
	return m.toast.ShowFor(5 * time.Second)
}

func (m *model) openSearch() tea.Cmd {
	m.input.Reset()
	return tea.Batch(m.input.Focus(), m.search.Show())
}

func (m *model) closeSearch() tea.Cmd {
	m.input.Blur()
	return m.search.Hide()
}

func (m *model) View() tea.View {
	v := m.ui.View(m.width, m.height, m.layout())
	v.AltScreen = true
	v.WindowTitle = "wthr"
	return v
}
