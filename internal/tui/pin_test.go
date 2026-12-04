package tui

import (
	"context"
	"errors"
	"math"
	"math/bits"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom/anim"
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/tolaniverse/wthr/internal/weather"
	"github.com/tolaniverse/wthr/internal/worldmap"
)

var nairobi = worldmap.Point{Lat: -1.29, Lon: 36.82}

// pinFake names every point after a nearest place, set per test.
type pinFake struct {
	gridFake
	nearest weather.Location
	repErr  error
}

func (f *pinFake) Report(ctx context.Context, loc weather.Location) (weather.Report, error) {
	if f.repErr != nil {
		return weather.Report{}, f.repErr
	}
	rep, _ := f.gridFake.Report(ctx, loc)
	rep.Nearest = f.nearest
	if loc.Name == "" {
		rep.Location.Name, rep.Location.Region, rep.Location.Country = f.nearest.Name, f.nearest.Region, f.nearest.Country
	}
	return rep, nil
}

func newPinModel(t *testing.T, f *pinFake) *model {
	t.Helper()
	m := newModel(context.Background(), Deps{Geo: f, Reporter: f, Forecaster: f, Historian: f, Gridder: f, Now: func() time.Time { return now }},
		Options{City: "Lagos", Unit: weather.Celsius, Experimental: true})
	m.Update(tea.WindowSizeMsg{Width: 130, Height: 50})
	load(m, "Lagos")
	openMap(m)
	m.View() // a frame, so bloom knows where the map is
	return m
}

// settle finishes a presence's animation at once, as if time had passed.
func settle(p *anim.Presence, shown bool) {
	t0 := time.Now()
	if shown {
		p.ShowAt(t0)
	} else {
		p.HideAt(t0)
	}
	p.Advance(t0.Add(time.Second))
}

// clickMap clicks the cell where p is drawn, through bloom's hit testing.
func clickMap(t *testing.T, m *model, p worldmap.Point) {
	t.Helper()
	r, ok := m.ui.Frame().Rect(mapNode)
	if !ok {
		t.Fatal("map not on screen")
	}
	x0, y0, w, h := mapFit(r.Dx(), r.Dy(), m.mapView())
	px, py, ok := m.mapView().Pixel(p, w, h)
	if !ok {
		t.Fatalf("%v is not in view", p)
	}
	// The command holds animation timers and the fetch; tests run the fetch
	// by hand with fetchPin.
	m.ui.ClickAt(r.Min.X+(x0+px)/2, r.Min.Y+(y0+py)/4)
}

func TestClickDropsANamedPin(t *testing.T) {
	f := &pinFake{nearest: weather.Location{Name: "Nairobi Hill", Region: "Nairobi Area", Country: "Kenya", Lat: -1.3, Lon: 36.817}}
	m := newPinModel(t, f)
	clickMap(t, m, nairobi)

	if m.pin == nil {
		t.Fatal("a click should drop a pin")
	}
	if math.Abs(m.pin.at.Lat-nairobi.Lat) > 4 || math.Abs(m.pin.at.Lon-nairobi.Lon) > 3 {
		t.Errorf("pin at %+v, want near Nairobi", m.pin.at)
	}
	if m.query != "Lagos" || m.locating {
		t.Error("dropping a pin should not change the city")
	}
	if !strings.Contains(screen(m), " Looking up… ") {
		t.Errorf("the pin should say it's looking up its name:\n%s", screen(m))
	}

	run(m, m.fetchPin())
	m.mapHover = nil // the test click also moved the pointer there
	out := screen(m)
	if !m.pin.report.done || !m.pin.forecast.done || len(m.pin.forecast.val) != pinForecastDays {
		t.Fatalf("pin data not loaded: %+v", m.pin)
	}
	for _, want := range []string{"◆", " Nairobi Hill 30°C ", "Hover the pin"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if braillePixels(out) < 300 {
		t.Error("coastlines should still be drawn")
	}
}

func TestPinPlaceNames(t *testing.T) {
	at := worldmap.Point{Lat: -1.29, Lon: 36.82}
	loaded := func(near weather.Location) *pin {
		return &pin{at: at, report: result[weather.Report]{done: true, val: weather.Report{Nearest: near}}}
	}
	tests := []struct {
		name          string
		p             *pin
		title, detail string
	}{
		{"loading", &pin{at: at}, "Looking up…", "1.29°S 36.82°E"},
		{"failed", &pin{at: at, report: result[weather.Report]{done: true, err: errors.New("x")}}, "Unknown place", "1.29°S 36.82°E"},
		{"at sea", loaded(weather.Location{}), "Open water", "1.29°S 36.82°E"},
		{"close by", loaded(weather.Location{Name: "Nairobi Hill", Region: "Nairobi Area", Country: "Kenya", Lat: -1.3, Lon: 36.817}),
			"Nairobi Hill", "Nairobi Area, Kenya · 1.29°S 36.82°E"},
		{"region repeats name", loaded(weather.Location{Name: "Lagos", Region: "Lagos", Country: "Nigeria", Lat: -1.3, Lon: 36.8}),
			"Lagos", "Nigeria · 1.29°S 36.82°E"},
		{"far away", loaded(weather.Location{Name: "Nakuru", Country: "Kenya", Lat: -0.28, Lon: 36.07}),
			"Near Nakuru", "Kenya · 140 km away"},
	}
	for _, tt := range tests {
		title, detail := tt.p.place()
		if title != tt.title || detail != tt.detail {
			t.Errorf("%s: place() = %q, %q; want %q, %q", tt.name, title, detail, tt.title, tt.detail)
		}
	}
}

func TestHoverShowsQuickViewAndExpands(t *testing.T) {
	f := &pinFake{nearest: weather.Location{Name: "Nairobi Hill", Country: "Kenya", Lat: -1.3, Lon: 36.817}}
	m := newPinModel(t, f)
	clickMap(t, m, nairobi)
	run(m, m.fetchPin())

	// Hovering the pin shows the quick view and expands the pin's ring.
	m.pinHover = true
	m.syncPeek()
	if !m.peek.Shown() || !m.pinGlow.Shown() {
		t.Fatal("hovering the pin should show the quick view and expand the pin")
	}
	settle(&m.peek, true)
	settle(&m.pinGlow, true)
	m.View()
	out := screen(m)
	for _, want := range []string{"Nairobi Hill", "Kenya · ", "30°C  Patchy rain", "feels 34°C · wind", "View  v", "Set as city"} {
		if !strings.Contains(out, want) {
			t.Errorf("quick view missing %q:\n%s", want, out)
		}
	}

	// Moving onto the quick view keeps it open; leaving both hides it.
	m.pinHover, m.peekHover = false, true
	if m.syncPeek(); !m.peek.Shown() {
		t.Error("the quick view should stay open while the pointer is over it")
	}
	m.peekHover = false
	if m.syncPeek(); m.peek.Shown() || m.pinGlow.Shown() {
		t.Error("leaving the pin and the quick view should hide it and shrink the pin")
	}
}

func TestOnPinHitTest(t *testing.T) {
	m := newPinModel(t, &pinFake{})
	if m.onPin(10, 10) {
		t.Error("no pin, nothing to hit")
	}
	clickMap(t, m, nairobi)
	r, _ := m.ui.Frame().Rect(mapNode)
	px, py, ok := m.pinCell(r.Dx(), r.Dy())
	if !ok {
		t.Fatal("pin not in view")
	}
	for _, d := range []int{-1, 0, 1} {
		if !m.onPin(px+d, py) {
			t.Errorf("cell %+d from the pin should hit it", d)
		}
	}
	if m.onPin(px+2, py) || m.onPin(px, py+1) {
		t.Error("cells further away should miss")
	}
}

func TestDetailModal(t *testing.T) {
	f := &pinFake{nearest: weather.Location{Name: "Nairobi Hill", Country: "Kenya", Lat: -1.3, Lon: 36.817}}
	m := newPinModel(t, f)
	m.Update(key('v', "v"))
	if m.detail.Shown() {
		t.Fatal("v without a pin should do nothing")
	}
	clickMap(t, m, nairobi)
	run(m, m.fetchPin())

	m.Update(key('v', "v"))
	if !m.detail.Shown() {
		t.Fatal("v should open the details")
	}
	settle(&m.detail, true)
	m.View()
	out := screen(m)
	for _, want := range []string{"Nairobi Hill", "Feels like", "7-day forecast", "Moon ", "rises", "Set as city", "Close  esc"} {
		if !strings.Contains(strings.ToLower(out), strings.ToLower(want)) {
			t.Errorf("details missing %q:\n%s", want, out)
		}
	}

	// Keys go to the modal: q and esc close it rather than quit, and keep the pin.
	for _, k := range []tea.KeyPressMsg{key('q', "q"), key(tea.KeyEscape, "")} {
		settle(&m.detail, false)
		m.Update(key('v', "v"))
		settle(&m.detail, true)
		if _, cmd := m.Update(k); cmd != nil && isQuit(cmd) {
			t.Errorf("%s in the modal should not quit", k)
		}
		if m.detail.Shown() || m.pin == nil {
			t.Errorf("%s should close the details and keep the pin", k)
		}
	}

	// Set as city, pressed with the keyboard: tab to it, then enter.
	settle(&m.detail, false)
	m.Update(key('v', "v"))
	settle(&m.detail, true)
	m.View()
	m.Update(key(tea.KeyTab, ""))
	if !m.focus.Is("detail-city") {
		t.Fatalf("tab should move focus to Set as city")
	}
	m.Update(key(tea.KeyEnter, ""))
	loc, ok := weather.ParseCoords(m.query)
	if !ok || m.pin != nil || m.detail.Shown() {
		t.Fatalf("Set as city should close the details, drop the pin and look up its coordinates (query %q)", m.query)
	}
	if math.Abs(loc.Lat-nairobi.Lat) > 4 {
		t.Errorf("new city at %+v", loc)
	}

	// The city, chosen by coordinates, takes the nearest place's name.
	run(m, m.locateCmd(m.seq, m.query))
	if m.loc == nil || m.loc.Name != "" {
		t.Fatalf("before its weather arrives the city is unnamed: %+v", m.loc)
	}
	run(m, m.fetchAll(m.seq, *m.loc))
	if m.loc.Name != "Nairobi Hill" || !strings.Contains(screen(m), "Nairobi Hill, Kenya") {
		t.Errorf("city should be named after the nearest place: %+v", m.loc)
	}
}

func isQuit(cmd tea.Cmd) bool {
	switch msg := cmd().(type) {
	case tea.QuitMsg:
		return true
	case tea.BatchMsg:
		for _, c := range msg {
			if c != nil {
				if _, ok := c().(tea.QuitMsg); ok {
					return true
				}
			}
		}
	}
	return false
}

func TestEscRemovesPinAndStaleRepliesAreDropped(t *testing.T) {
	m := newPinModel(t, &pinFake{nearest: weather.Location{Name: "A"}})
	clickMap(t, m, nairobi)
	first := m.pin.seq
	clickMap(t, m, worldmap.Point{Lat: 40, Lon: -100})
	m.Update(pinReportMsg{seq: first, rep: weather.Report{Nearest: weather.Location{Name: "Stale"}}})
	if m.pin.report.done {
		t.Error("a reply for the previous pin should be ignored")
	}

	if _, cmd := m.Update(key(tea.KeyEscape, "")); cmd != nil && isQuit(cmd) {
		t.Error("esc with a pin should remove the pin, not quit")
	}
	if m.pin != nil {
		t.Error("esc should remove the pin")
	}
}

func TestPinReportError(t *testing.T) {
	m := newPinModel(t, &pinFake{repErr: errors.New("boom")})
	clickMap(t, m, nairobi)
	run(m, m.fetchPin())
	m.pinHover = true
	m.syncPeek()
	settle(&m.peek, true)
	m.View()
	out := screen(m)
	if !strings.Contains(out, "Unknown place") || !strings.Contains(out, "Couldn't load: boom") {
		t.Errorf("error not shown:\n%s", out)
	}
}

// TestPinExpands draws the map with the pin at rest and fully expanded: the
// ring around it grows.
func TestPinExpands(t *testing.T) {
	ringCells := func(grow float64) int {
		v := worldmap.DefaultView
		art := mapArt{view: v, outline: &outlineCache{}, pin: &worldmap.Point{Lat: 0, Lon: -140}, pinGrow: grow}
		buf := uv.NewScreenBuffer(90, 30)
		art.Draw(buf, uv.Rect(0, 0, 90, 30))
		n := 0
		for y := range 30 {
			for x := range 90 {
				if c := buf.CellAt(x, y); c != nil && c.Style.Fg == colPin && c.Content != "◆" {
					n += bits.OnesCount8(uint8([]rune(c.Content)[0] - 0x2800))
				}
			}
		}
		return n
	}
	rest, grown := ringCells(0), ringCells(1)
	if rest == 0 || grown <= rest {
		t.Errorf("ring dots: %d at rest, %d expanded; want it to grow", rest, grown)
	}
}

// On a short terminal the modal is cut off at the bottom; its buttons must
// stay on screen.
func TestDetailButtonsVisibleOnSmallTerminal(t *testing.T) {
	m := newPinModel(t, &pinFake{nearest: weather.Location{Name: "Nairobi Hill", Country: "Kenya", Lat: -1.3, Lon: 36.817}})
	clickMap(t, m, nairobi)
	run(m, m.fetchPin())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(key('v', "v"))
	settle(&m.detail, true)
	m.View()
	out := screen(m)
	for _, want := range []string{"Set as city", "Close  esc"} {
		if !strings.Contains(out, want) {
			t.Errorf("80x24: %q not visible:\n%s", want, out)
		}
	}
	if _, ok := m.ui.Click("detail-close"); !ok {
		t.Fatal("Close should be clickable")
	}
	if m.detail.Shown() {
		t.Error("clicking Close should close the modal")
	}
}
