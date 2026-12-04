package worldmap

import (
	"math"
	"strings"
	"testing"

	"github.com/tolaniverse/wthr/internal/braille"
)

func TestCoastlinesDecode(t *testing.T) {
	for name, lines := range map[string][]Line{"110m": coarse(), "50m": fine()} {
		points := 0
		for _, l := range lines {
			points += len(l)
			for _, p := range l {
				if p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
					t.Fatalf("%s: point out of range: %+v", name, p)
				}
			}
		}
		if len(lines) < 100 || points < 5000 {
			t.Errorf("%s: %d lines, %d points: data looks truncated", name, len(lines), points)
		}
	}
	if len(fine()) <= len(coarse()) {
		t.Error("50m data should be more detailed than 110m")
	}
}

func TestCoastlineDetailFollowsZoom(t *testing.T) {
	if len(Coastlines(DefaultView)) != len(coarse()) {
		t.Error("the world view should use 110m coastlines")
	}
	if len(Coastlines(Zoom(Point{}, 2))) != len(fine()) {
		t.Error("zoomed views should use 50m coastlines")
	}
}

func TestPixelLatLonRoundTrip(t *testing.T) {
	views := []View{DefaultView, Zoom(Point{Lat: 6.45, Lon: 3.39}, 3), Zoom(Point{Lat: -35, Lon: 175}, 2)} // the last crosses 180°
	for _, v := range views {
		for _, p := range []Point{{6.45, 3.39}, {51.5, -0.13}, {-36.8, 174.7}, {-33.9, 151.2}, {-17.7, -178}} {
			x, y, ok := v.Pixel(p, 200, 100)
			if !ok {
				continue
			}
			back := v.LatLon(float64(x)+0.5, float64(y)+0.5, 200, 100)
			cellLat := (v.North - v.South) / 100
			cellLon := (v.East - v.West) / 200
			if math.Abs(back.Lat-p.Lat) > cellLat || math.Abs(math.Remainder(back.Lon-p.Lon, 360)) > cellLon {
				t.Errorf("view %+v: %v → (%d,%d) → %v", v, p, x, y, back)
			}
		}
	}
	// Fiji (−178°) is just east of 180°, inside a view centred on 175°E.
	if _, _, ok := Zoom(Point{Lat: -20, Lon: 175}, 2).Pixel(Point{Lat: -17.7, Lon: -178}, 200, 100); !ok {
		t.Error("a view crossing the antimeridian should contain points on both sides")
	}
}

func TestZoom(t *testing.T) {
	if Zoom(Point{}, 0) != DefaultView {
		t.Error("level 0 should be the default view")
	}
	v := Zoom(Point{Lat: 6.45, Lon: 3.39}, 2)
	if got := v.East - v.West; got != 90 {
		t.Errorf("level 2 spans %v° of longitude, want 90", got)
	}
	polar := Zoom(Point{Lat: 89}, 3)
	if polar.North > DefaultView.North || polar.North-polar.South != (DefaultView.North-DefaultView.South)/8 {
		t.Errorf("polar zoom = %+v", polar)
	}
	if Zoom(Point{}, 99) != Zoom(Point{}, MaxZoom) {
		t.Error("zoom should clamp to MaxZoom")
	}
}

func TestFitKeepsDegreesSquare(t *testing.T) {
	if w, h := DefaultView.Fit(360, 1000); w != 360 || h != 142 {
		t.Errorf("wide fit = %dx%d, want 360x142", w, h)
	}
	if w, h := DefaultView.Fit(1000, 71); w != 180 || h != 71 {
		t.Errorf("tall fit = %dx%d, want 180x71", w, h)
	}
}

func TestOutline(t *testing.T) {
	c := braille.New(90, 18) // 180×72 dots
	w, h := DefaultView.Fit(180, 72)
	Outline(c, DefaultView, 0, 0, w, h)
	drawn := 0
	for row := range 18 {
		for col := range 90 {
			if c.Rune(col, row) != 0 {
				drawn++
			}
		}
	}
	if drawn < 300 || drawn > 1200 {
		t.Errorf("%d cells have coastline: expected outlines, not empty or filled", drawn)
	}
	// The middle of the Pacific has no coast.
	x, y, _ := DefaultView.Pixel(Point{Lat: 0, Lon: -140}, w, h)
	if c.Rune(x/2, y/4) != 0 {
		t.Error("mid-Pacific should be empty")
	}
	// No line should run across the whole map (wrapping segments are skipped).
	for _, line := range strings.Split(c.String(), "\n") {
		if strings.Count(line, "⠉")+strings.Count(line, "⣀")+strings.Count(line, "⠒")+strings.Count(line, "⠤") > 60 {
			t.Errorf("suspicious horizontal streak: %q", line)
		}
	}
}
