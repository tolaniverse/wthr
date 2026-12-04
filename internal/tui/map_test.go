package tui

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tolaniverse/wthr/internal/weather"
	"github.com/tolaniverse/wthr/internal/worldmap"
)

// gridFake serves map samples: 30°C at the equator falling to 0°C at ±60°,
// and cloud cover rising from 0% at 180°W to 100% at 180°E. The legend shows
// the range of the samples, taken at grid-cell centres: −8…28°C and 3…97%.
type gridFake struct {
	fake
	calls  int
	points int
	err    error
}

func (g *gridFake) Grid(_ context.Context, pts []weather.Location) ([]weather.Sample, error) {
	g.calls++
	g.points = len(pts)
	if g.err != nil {
		return nil, g.err
	}
	out := make([]weather.Sample, len(pts))
	for i, p := range pts {
		out[i] = weather.Sample{
			Lat: p.Lat, Lon: p.Lon, OK: true,
			Temp:     weather.FromCelsius(30 - math.Abs(p.Lat)/2),
			CloudPct: (p.Lon + 180) / 360 * 100,
		}
	}
	return out, nil
}

func newMapModel(t *testing.T, g *gridFake) *model {
	t.Helper()
	m := newModel(context.Background(), Deps{Geo: g, Reporter: g, Forecaster: g, Historian: g, Gridder: g, Now: func() time.Time { return now }},
		Options{City: "Lagos", Unit: weather.Celsius, Experimental: true})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 45})
	load(m, "Lagos")
	return m
}

// openMap switches to the Map tab and runs the overlay fetch it starts.
func openMap(m *model) {
	m.tab = tabMap
	run(m, m.ensureHeat())
}

func braillePixels(s string) int {
	n := 0
	for _, r := range s {
		if r > 0x2800 && r <= 0x28FF {
			n++
		}
	}
	return n
}

func TestMapTabIsExperimental(t *testing.T) {
	m := newTestModel(&fake{}, "Lagos") // experimental off
	m.Update(key('5', "5"))
	if m.tab == tabMap || strings.Contains(screen(m), "5 Map") {
		t.Error("the Map tab should be hidden without experimental features")
	}

	m = newMapModel(t, &gridFake{})
	if !strings.Contains(screen(m), "5 Map") {
		t.Error("the Map tab should be listed with experimental features on")
	}
	m.Update(key('5', "5"))
	if m.tab != tabMap {
		t.Fatalf("5: tab = %d", m.tab)
	}
	m.Update(key(tea.KeyRight, ""))
	if m.tab != tabNow {
		t.Error("right from Map should wrap to Now")
	}
}

func TestMapDrawsOutlinesAndOverlay(t *testing.T) {
	g := &gridFake{}
	m := newMapModel(t, g)
	m.tab = tabMap
	if !strings.Contains(screen(m), "loading temperature…") {
		t.Errorf("before data arrives the legend should say it's loading:\n%s", screen(m))
	}
	openMap(m)
	if g.calls != 1 || g.points != heatGridX*heatGridY {
		t.Errorf("overlay fetch: %d calls for %d points, want 1 call for %d", g.calls, g.points, heatGridX*heatGridY)
	}

	out := screen(m)
	for _, want := range []string{"World", " Lagos 30°C ", "●", "Temperature  -8°C", "28°C", "o overlay"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if n := braillePixels(out); n < 300 {
		t.Errorf("only %d braille cells: expected coastline outlines\n%s", n, out)
	}

	// Pressing o cycles through the overlays.
	m.Update(key('o', "o"))
	if out := screen(m); !strings.Contains(out, "Cloud cover  3%") || !strings.Contains(out, "97%") {
		t.Errorf("clouds legend missing:\n%s", out)
	}
	m.Update(key('o', "o"))
	if !strings.Contains(screen(m), "Outline only") {
		t.Error("third press should show outlines only")
	}
	m.Update(key('o', "o"))
	if m.mapLayer != layerTemp {
		t.Error("o should cycle back to temperature")
	}
	if g.calls != 1 {
		t.Errorf("switching overlays refetched: %d calls", g.calls)
	}
}

func TestMapOverlayFetchesPerView(t *testing.T) {
	g := &gridFake{}
	m := newMapModel(t, g)
	openMap(m)
	if cmd := m.ensureHeat(); cmd != nil {
		t.Error("a loaded view should not be fetched again")
	}
	// Update starts the fetch for a new view; the test runs it by hand
	// because the command Update returns also holds animation timers.
	m.Update(key('+', "+"))
	if st := m.heat[viewKey(m.mapView())]; st == nil || !st.loading {
		t.Fatal("zooming should start loading the new view")
	}
	if m.ensureHeat() != nil {
		t.Error("a view that is loading should not be fetched twice")
	}
	run(m, m.fetchHeat(m.mapView()))
	if g.calls != 2 || m.heat[viewKey(m.mapView())].loading {
		t.Errorf("zoomed view should be loaded; calls = %d", g.calls)
	}
	m.Update(key('0', "0"))
	if st := m.heat[viewKey(m.mapView())]; st.loading || g.calls != 2 {
		t.Error("returning to the world view should reuse its data")
	}

	m.tab = tabNow
	m.mapLayer = layerNone
	m.mapZoom = 3
	if m.ensureHeat() != nil {
		t.Error("nothing should be fetched off the Map tab or with no overlay")
	}

	// r refreshes everything, overlays included.
	m.mapZoom = 0
	m.tab, m.mapLayer = tabMap, layerTemp
	m.Update(key('r', "r"))
	if len(m.heat) != 1 || !m.heat[viewKey(m.mapView())].loading {
		t.Error("refresh should drop cached overlays and start loading the current one")
	}
}

func TestMapOverlayError(t *testing.T) {
	g := &gridFake{err: errors.New("boom")}
	m := newMapModel(t, g)
	openMap(m)
	if out := screen(m); !strings.Contains(out, "Temperature failed to load") {
		t.Errorf("error legend missing:\n%s", out)
	}
	if !strings.Contains(m.toastText, "map overlay: boom") {
		t.Errorf("toast = %q", m.toastText)
	}
	if braillePixels(screen(m)) < 300 {
		t.Error("outlines should still draw without overlay data")
	}
}

func TestMapHoverShowsValues(t *testing.T) {
	m := newMapModel(t, &gridFake{})
	openMap(m)
	m.mapHover = &worldmap.Point{Lat: 0, Lon: 0}
	out := screen(m)
	// No sample sits on the equator: it is blended from rows at 4.1°N (28°C)
	// and 13.6°S (23.2°C), giving ≈27°C. Cloud cover at 0° longitude is 50%.
	if !strings.Contains(out, "0.00°N  0.00°E  ·  ≈27°C  ·  clouds ≈50%") {
		t.Errorf("hover status missing:\n%s", out)
	}
}

func TestMapZoomKeys(t *testing.T) {
	m := newMapModel(t, &gridFake{})
	m.tab = tabMap
	for range 10 {
		m.Update(key('+', "+"))
	}
	if m.mapZoom != worldmap.MaxZoom {
		t.Errorf("zoom = %d, want clamped to %d", m.mapZoom, worldmap.MaxZoom)
	}
	if _, _, ok := m.mapView().Pixel(worldmap.Point{Lat: m.loc.Lat, Lon: m.loc.Lon}, 100, 50); !ok {
		t.Error("the zoomed view should contain the city")
	}
	if !strings.Contains(screen(m), "Around Lagos, Testland  ·  zoom ×32") {
		t.Errorf("zoomed title missing:\n%s", screen(m))
	}
	m.Update(key('-', "-"))
	if m.mapZoom != worldmap.MaxZoom-1 {
		t.Errorf("- : zoom = %d", m.mapZoom)
	}
	m.Update(key('0', "0"))
	if m.mapZoom != 0 {
		t.Error("0 should reset the zoom")
	}
}

func TestMapClickLoadsThatPlace(t *testing.T) {
	m := newMapModel(t, &gridFake{})
	openMap(m)
	m.View() // draw a frame so bloom knows where the map is

	r, ok := m.ui.Frame().Rect(mapNode)
	if !ok {
		t.Fatal("map not on screen")
	}
	// Click the cell where Nairobi is drawn.
	nairobi := worldmap.Point{Lat: -1.29, Lon: 36.82}
	x0, y0, w, h := mapFit(r.Dx(), r.Dy(), m.mapView())
	px, py, _ := m.mapView().Pixel(nairobi, w, h)
	m.ui.ClickAt(r.Min.X+(x0+px)/2, r.Min.Y+(y0+py)/4)

	loc, ok := weather.ParseCoords(m.query)
	if !ok || !m.locating {
		t.Fatalf("click should look up coordinates, query = %q", m.query)
	}
	// A cell is 2×4 dots of ~1.5° each at this size.
	if math.Abs(loc.Lat-nairobi.Lat) > 4 || math.Abs(loc.Lon-nairobi.Lon) > 3 {
		t.Errorf("clicked %v, got %.2f,%.2f", nairobi, loc.Lat, loc.Lon)
	}

	// A click below the drawn map does nothing.
	before := m.query
	m.ui.ClickAt(r.Min.X+r.Dx()/2, r.Max.Y-1)
	if (y0+h+3)/4 < r.Dy() && m.query != before {
		t.Error("a click outside the map should be ignored")
	}
}

func TestMapPoint(t *testing.T) {
	v := worldmap.DefaultView
	// 72×15 cells = 144×60 dots; the map fits 144×57 dots at 2.5° each.
	p, ok := mapPoint(72, 15, 36, 7, v)
	if !ok || math.Abs(p.Lon-2.5) > 0.01 || math.Abs(p.Lat-(84-30.0/57*142)) > 0.01 {
		t.Errorf("centre = %+v, %v", p, ok)
	}
	if _, ok := mapPoint(72, 15, 36, 14, v); ok {
		t.Error("the last row is below the map's 57 dots")
	}
}
