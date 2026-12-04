package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tolaniverse/wthr/internal/weather"
)

var now = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

type fake struct {
	lookups []string
	geoErr  error
}

func (f *fake) Lookup(_ context.Context, q string) (weather.Location, error) {
	f.lookups = append(f.lookups, q)
	if f.geoErr != nil {
		return weather.Location{}, f.geoErr
	}
	return weather.Location{Name: q, Country: "Testland", Lat: 6.45, Lon: 3.39}, nil
}

func (f *fake) Report(_ context.Context, loc weather.Location) (weather.Report, error) {
	return weather.Report{
		Location: loc,
		Current: weather.Current{
			Temp: weather.FromCelsius(30), FeelsLike: weather.FromCelsius(34),
			Condition: weather.Condition{Kind: weather.Rain, Description: "Patchy rain"},
		},
		Days: []weather.Day{{Date: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
			Astro: weather.Astronomy{Moonrise: "02:52 AM", Moonset: "03:03 PM"}}},
	}, nil
}

func days(start time.Time, n int) []weather.Day {
	out := make([]weather.Day, n)
	for i := range out {
		out[i] = weather.Day{
			Date:      start.AddDate(0, 0, i),
			Condition: weather.Condition{Kind: weather.Clear, Description: "Clear sky"},
			Min:       weather.FromCelsius(24 + float64(i%3)),
			Max:       weather.FromCelsius(30 + float64(i%4)),
			PrecipMM:  float64(i % 5),
		}
	}
	return out
}

func (f *fake) Forecast(_ context.Context, _ weather.Location, n int) ([]weather.Day, error) {
	return days(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), n), nil
}

func (f *fake) History(_ context.Context, _ weather.Location, from, to time.Time) ([]weather.Day, error) {
	return days(from, int(to.Sub(from).Hours()/24)+1), nil
}

func newTestModel(f *fake, city string) *model {
	m := newModel(context.Background(), Deps{Geo: f, Reporter: f, Forecaster: f, Historian: f, Now: func() time.Time { return now }},
		Options{City: city, Unit: weather.Celsius})
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 45})
	return m
}

// run executes cmd and feeds every message it produces back into m,
// expanding batches. Only use it with data commands: animation commands wait on timers.
func run(m *model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			run(m, c)
		}
	case nil:
	default:
		m.Update(msg)
	}
}

// load resolves q and fetches everything, as Init would. The commands Update
// returns are dropped (they include toast and animation timers); only the
// data fetch is run.
func load(m *model, q string) {
	m.Update(m.setQuery(q)())
	if m.loc != nil && !m.report.done {
		run(m, m.fetchAll(m.seq, *m.loc))
	}
}

func screen(m *model) string {
	return ansi.Strip(bloom.Render(m.width, m.height, m.layout()))
}

func key(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Text: text}
}

func TestTabsShowLoadedData(t *testing.T) {
	f := &fake{}
	m := newTestModel(f, "Lagos")
	load(m, "Lagos")

	if !m.report.done || !m.forecast.done || !m.history.done {
		t.Fatalf("not everything loaded: report %v forecast %v history %v", m.report.done, m.forecast.done, m.history.done)
	}
	if got := len(m.history.val); got != historyDays {
		t.Errorf("history has %d days, want %d", got, historyDays)
	}

	tests := []struct {
		tab  tab
		want []string
	}{
		{tabNow, []string{"Lagos, Testland", "30°C", "Patchy rain", "3-day forecast"}},
		{tabForecast, []string{"Next 16 days", "━ high 33°C", "━ low 24°C", "Fr", "16-day forecast"}},
		{tabHistory, []string{"Last 30 days", "4 Nov to 3 Dec", "Avg high", "Total precip"}},
		{tabMoon, []string{"Waning Crescent", "Illumination", "Moonrise 02:52 AM"}},
	}
	for _, tt := range tests {
		m.tab = tt.tab
		out := screen(m)
		for _, w := range tt.want {
			if !strings.Contains(out, w) {
				t.Errorf("tab %s: missing %q\n%s", tabNames[tt.tab], w, out)
			}
		}
	}
}

func TestStaleRepliesAreDropped(t *testing.T) {
	m := newTestModel(&fake{}, "Lagos")
	m.setQuery("Lagos")
	old := m.seq
	m.setQuery("Accra")

	m.Update(reportMsg{seq: old, rep: weather.Report{Current: weather.Current{Temp: weather.FromCelsius(99)}}})
	if m.report.done {
		t.Error("a reply for the previous city should be ignored")
	}
	m.Update(locatedMsg{seq: old, loc: weather.Location{Name: "Lagos"}})
	if m.loc != nil || !m.locating {
		t.Error("a stale location should be ignored")
	}
}

func TestKeys(t *testing.T) {
	m := newTestModel(&fake{}, "Lagos")
	load(m, "Lagos")

	m.Update(key(tea.KeyRight, ""))
	if m.tab != tabForecast {
		t.Errorf("right: tab = %d", m.tab)
	}
	m.Update(key(tea.KeyLeft, ""))
	m.Update(key(tea.KeyLeft, ""))
	if m.tab != tabMoon {
		t.Errorf("left should wrap around to Moon, got %d", m.tab)
	}
	m.Update(key('3', "3"))
	if m.tab != tabHistory {
		t.Errorf("3: tab = %d", m.tab)
	}

	m.Update(key('u', "u"))
	if m.unit != weather.Fahrenheit {
		t.Errorf("u: unit = %v", m.unit)
	}
	m.tab = tabNow
	if !strings.Contains(screen(m), "86°F") {
		t.Error("the unit change should re-render temperatures")
	}
	m.Update(key('u', "u"))
	m.Update(key('u', "u"))
	if m.unit != weather.Celsius {
		t.Errorf("u should cycle back to Celsius, got %v", m.unit)
	}
}

func TestMoonKeys(t *testing.T) {
	m := newTestModel(&fake{}, "Lagos")
	m.tab = tabMoon
	m.Update(key(']', "]"))
	m.Update(key(']', "]"))
	if got := m.moonTime(); !got.Equal(now.AddDate(0, 0, 2)) {
		t.Errorf("] twice: moon time = %v", got)
	}
	m.Update(key('0', "0"))
	if !m.moonTime().Equal(now) {
		t.Error("0 should return to today")
	}
}

func TestSearch(t *testing.T) {
	f := &fake{}
	m := newTestModel(f, "Lagos")
	load(m, "Lagos")

	m.Update(key('/', "/"))
	if !m.search.Shown() {
		t.Fatal("/ should open the search")
	}
	m.Update(key('q', "q")) // typed into the box, not quit
	if m.input.Value() != "q" {
		t.Errorf("input = %q, want the typed q", m.input.Value())
	}
	m.input.SetValue("Accra")
	m.Update(key(tea.KeyEnter, ""))
	if m.search.Shown() || m.query != "Accra" || !m.locating {
		t.Errorf("enter should close the search and look up Accra (shown %v, query %q)", m.search.Shown(), m.query)
	}
	run(m, m.locateCmd(m.seq, "Accra"))
	if m.loc == nil || m.loc.Name != "Accra" {
		t.Errorf("location = %+v, want Accra", m.loc)
	}
}

func TestFailedLookup(t *testing.T) {
	f := &fake{geoErr: weather.ErrUnknownLocation}
	m := newTestModel(f, "")
	load(m, "Nowhere")
	if m.loc != nil || !m.search.Shown() {
		t.Error("with no city yet, a failed lookup should reopen the search")
	}
	if !strings.Contains(m.toastText, "location not found") {
		t.Errorf("toast = %q", m.toastText)
	}

	// With a city already shown, a failed lookup keeps it.
	f.geoErr = nil
	m = newTestModel(f, "Lagos")
	load(m, "Lagos")
	f.geoErr = errors.New("boom")
	load(m, "Atlantis")
	if m.loc == nil || m.loc.Name != "Lagos" || !m.report.done {
		t.Errorf("previous city should stay and reload: loc %+v, report done %v", m.loc, m.report.done)
	}
}

func TestNarrowAndLoadingScreensRender(t *testing.T) {
	m := newTestModel(&fake{}, "Lagos")
	m.setQuery("Lagos")
	for tb := range tabCount {
		m.tab = tb
		if out := screen(m); !strings.Contains(out, "finding Lagos") {
			t.Errorf("tab %s while loading:\n%s", tabNames[tb], out)
		}
	}
	load(m, "Lagos")
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	for tb := range tabCount {
		m.tab = tb
		_ = screen(m) // must not panic at small sizes
	}
}
