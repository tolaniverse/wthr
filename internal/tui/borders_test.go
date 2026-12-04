package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/tolaniverse/wthr/internal/worldmap"
)

// drawMap renders a mapArt into a buffer and counts cells drawn in fg.
func drawMap(art mapArt, cols, rows int) (buf uv.ScreenBuffer, withFg func(c any) int) {
	buf = uv.NewScreenBuffer(cols, rows)
	art.Draw(buf, uv.Rect(0, 0, cols, rows))
	return buf, func(fg any) int {
		n := 0
		for y := range rows {
			for x := range cols {
				if c := buf.CellAt(x, y); c != nil && c.Style.Fg == fg {
					n++
				}
			}
		}
		return n
	}
}

func TestBordersAreDrawnAndToggle(t *testing.T) {
	v := worldmap.Zoom(worldmap.Point{Lat: 5, Lon: 15}, 2) // Africa: many land borders
	_, without := drawMap(mapArt{view: v, outline: &outlineCache{}}, 100, 30)
	_, with := drawMap(mapArt{view: v, outline: &outlineCache{}, borders: true}, 100, 30)
	if without(colBorder) != 0 {
		t.Error("borders drawn while turned off")
	}
	if n := with(colBorder); n < 50 {
		t.Errorf("only %d border cells over Africa", n)
	}
	if with(colCoast) == 0 {
		t.Error("coastlines should still be drawn with borders on")
	}

	m := newMapModel(t, &gridFake{})
	if !m.mapBorders {
		t.Fatal("borders should be on by default")
	}
	m.tab = tabMap
	m.Update(key('b', "b"))
	if m.mapBorders {
		t.Error("b should turn borders off")
	}
	m.Update(key('b', "b"))
	if !m.mapBorders || !strings.Contains(screen(m), "b borders") {
		t.Error("b should turn borders back on, and the help should mention it")
	}
}

func TestHoverHighlightsCountry(t *testing.T) {
	m := newMapModel(t, &gridFake{})
	openMap(m)
	m.View()

	r, ok := m.ui.Frame().Rect(mapNode)
	if !ok {
		t.Fatal("map not on screen")
	}
	// Move the pointer over Kenya through bloom, as a terminal would.
	moveTo := func(p worldmap.Point) {
		x0, y0, w, h := mapFit(r.Dx(), r.Dy(), m.mapView())
		px, py, _ := m.mapView().Pixel(p, w, h)
		m.Update(tea.MouseMotionMsg{X: r.Min.X + (x0+px)/2, Y: r.Min.Y + (y0+py)/4})
	}
	moveTo(worldmap.Point{Lat: 0.5, Lon: 37.9}) // central Kenya
	if m.hoverCountry == nil || m.hoverCountry.Name != "Kenya" {
		t.Fatalf("hovered country = %+v, want Kenya", m.hoverCountry)
	}
	if out := screen(m); !strings.Contains(out, "Kenya  ·  ") {
		t.Errorf("status should name the country:\n%s", out)
	}

	art := mapArt{view: m.mapView(), outline: m.outline, borders: true, country: m.hoverCountry}
	_, count := drawMap(art, r.Dx(), r.Dy())
	if n := count(colHighlight); n < 5 {
		t.Errorf("Kenya's outline should be highlighted, got %d cells", n)
	}

	moveTo(worldmap.Point{Lat: 0, Lon: -140}) // the Pacific
	if m.hoverCountry != nil {
		t.Errorf("at sea there is no country, got %s", m.hoverCountry.Name)
	}
}

func TestHighlightWinsOverlappingCells(t *testing.T) {
	v := worldmap.Zoom(worldmap.Point{Lat: 9, Lon: 8}, 3)
	ng := worldmap.CountryAt(worldmap.Point{Lat: 9.06, Lon: 7.49})
	_, plain := drawMap(mapArt{view: v, outline: &outlineCache{}, borders: true}, 80, 30)
	_, lit := drawMap(mapArt{view: v, outline: &outlineCache{}, borders: true, country: ng}, 80, 30)
	if lit(colHighlight) == 0 {
		t.Fatal("no highlighted cells")
	}
	// Nigeria's border cells turn from border/coast colors to the highlight.
	if lit(colBorder) >= plain(colBorder) {
		t.Errorf("highlighting should take over border cells: %d before, %d after", plain(colBorder), lit(colBorder))
	}
}
