package tui

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/tolaniverse/wthr/internal/braille"
	"github.com/tolaniverse/wthr/internal/heatmap"
	"github.com/tolaniverse/wthr/internal/weather"
	"github.com/tolaniverse/wthr/internal/worldmap"
)

// layer is what the Map tab shades the map with.
type layer int

const (
	layerTemp layer = iota
	layerClouds
	layerNone
	layerCount
)

var layerNames = [layerCount]string{"Temperature", "Cloud cover", "Outline only"}

// Heat samples: a heatGridX×heatGridY grid over the visible map, fetched in
// one request and interpolated between. 128 points keeps each view well
// inside Open-Meteo's free-tier limits.
const (
	heatGridX = 16
	heatGridY = 8
)

// heatState is the overlay data for one view.
type heatState struct {
	loading bool
	temp    heatmap.Field // °C
	clouds  heatmap.Field // %
	err     error
}

type heatMsg struct {
	key     string
	samples []weather.Sample
	err     error
}

func viewKey(v worldmap.View) string {
	return fmt.Sprintf("%.3f,%.3f,%.3f,%.3f", v.North, v.South, v.West, v.East)
}

// ensureHeat starts fetching overlay data for the visible view if the Map
// tab shows an overlay and the data isn't loaded or loading.
func (m *model) ensureHeat() tea.Cmd {
	if m.tab != tabMap || m.mapLayer == layerNone || m.deps.Gridder == nil {
		return nil
	}
	v := m.mapView()
	key := viewKey(v)
	if _, ok := m.heat[key]; ok {
		return nil
	}
	m.heat[key] = &heatState{loading: true}
	return m.fetchHeat(v)
}

// fetchHeat requests overlay samples on a grid over v.
func (m *model) fetchHeat(v worldmap.View) tea.Cmd {
	key := viewKey(v)
	grid := heatmap.GridPoints(heatGridX, heatGridY)
	pts := make([]weather.Location, len(grid))
	for i, g := range grid {
		p := v.LatLon(g[0], g[1], 1, 1)
		pts[i] = weather.Location{Lat: p.Lat, Lon: p.Lon}
	}
	ctx, gridder := m.ctx, m.deps.Gridder
	return func() tea.Msg {
		samples, err := gridder.Grid(ctx, pts)
		return heatMsg{key: key, samples: samples, err: err}
	}
}

func (m *model) heatLoaded(msg heatMsg) tea.Cmd {
	st, ok := m.heat[msg.key]
	if !ok {
		return nil // cleared by a refresh since
	}
	st.loading, st.err = false, msg.err
	if msg.err != nil {
		return m.notify("map overlay: " + msg.err.Error())
	}
	temp := heatmap.Field{NX: heatGridX, NY: heatGridY, Values: make([]float64, len(msg.samples))}
	clouds := heatmap.Field{NX: heatGridX, NY: heatGridY, Values: make([]float64, len(msg.samples))}
	for i, s := range msg.samples {
		temp.Values[i], clouds.Values[i] = math.NaN(), math.NaN()
		if s.OK {
			temp.Values[i], clouds.Values[i] = s.Temp.In(weather.Celsius), s.CloudPct
		}
	}
	st.temp, st.clouds = temp, clouds
	return nil
}

// overlay returns the field and ramp to shade the current view with, if loaded.
func (m *model) overlay() (*heatmap.Field, heatmap.Ramp) {
	st, ok := m.heat[viewKey(m.mapView())]
	if !ok || st.loading || st.err != nil {
		return nil, nil
	}
	switch m.mapLayer {
	case layerTemp:
		return &st.temp, heatmap.Temperature
	case layerClouds:
		return &st.clouds, heatmap.Clouds
	}
	return nil, nil
}

func (m *model) mapKey(k string) tea.Cmd {
	switch k {
	case "v", "enter":
		return m.openDetail()
	case "+", "=":
		m.zoomMap(1)
	case "-", "_":
		m.zoomMap(-1)
	case "0":
		m.mapZoom = 0
	case "o":
		m.mapLayer = (m.mapLayer + 1) % layerCount
	case "b":
		m.mapBorders = !m.mapBorders
	}
	return nil
}

func (m *model) zoomMap(by int) {
	m.mapZoom = min(max(m.mapZoom+by, 0), worldmap.MaxZoom)
}

// mapView is the part of the world the Map tab shows: zoomed in around the
// chosen city, or the whole world.
func (m *model) mapView() worldmap.View {
	c := worldmap.Point{Lat: 20}
	if m.loc != nil {
		c = worldmap.Point{Lat: m.loc.Lat, Lon: m.loc.Lon}
	}
	return worldmap.Zoom(c, m.mapZoom)
}

// mapFit places a view in a cols×rows cell area, in braille dots (2×4 per
// cell): the map is w×h dots starting at dot (x0, y0), on cell boundaries,
// centred, with square degrees.
func mapFit(cols, rows int, v worldmap.View) (x0, y0, w, h int) {
	w, h = v.Fit(cols*2, rows*4)
	return (cols - (w+1)/2) / 2 * 2, (rows - (h+3)/4) / 2 * 4, w, h
}

// mapPoint converts a cell inside a cols×rows map area to coordinates;
// ok is false outside the drawn map.
func mapPoint(cols, rows, x, y int, v worldmap.View) (worldmap.Point, bool) {
	x0, y0, w, h := mapFit(cols, rows, v)
	px, py := float64(2*x+1-x0), float64(4*y+2-y0) // the cell's centre, in dots
	if px < 0 || px >= float64(w) || py < 0 || py >= float64(h) {
		return worldmap.Point{}, false
	}
	return v.LatLon(px, py, w, h), true
}

// outlineCache keeps the last line drawings; redrawing tens of thousands of
// points on every mouse move would be wasteful. The coastlines and borders
// change with the view and size, the highlight also with the hovered country.
type outlineCache struct {
	key            string
	coast, borders *braille.Canvas
	hlKey          string
	highlight      *braille.Canvas
}

func (c *outlineCache) get(v worldmap.View, cols, rows int) (coast, borders *braille.Canvas) {
	key := fmt.Sprintf("%s/%dx%d", viewKey(v), cols, rows)
	if c.key != key {
		x0, y0, w, h := mapFit(cols, rows, v)
		c.coast, c.borders = braille.New(cols, rows), braille.New(cols, rows)
		worldmap.Outline(c.coast, v, x0, y0, w, h)
		worldmap.DrawLines(c.borders, v, x0, y0, w, h, worldmap.Borders(v))
		c.key = key
	}
	return c.coast, c.borders
}

// countryOutline returns country's outline drawn for the view, or nil.
func (c *outlineCache) countryOutline(country *worldmap.Country, v worldmap.View, cols, rows int) *braille.Canvas {
	if country == nil {
		return nil
	}
	key := fmt.Sprintf("%s/%s/%dx%d", country.Name, viewKey(v), cols, rows)
	if c.hlKey != key {
		x0, y0, w, h := mapFit(cols, rows, v)
		c.highlight = braille.New(cols, rows)
		country.Outline(c.highlight, v, x0, y0, w, h)
		c.hlKey = key
	}
	return c.highlight
}

var (
	colCoast        color.Color = lipgloss.Color("#9CCB8A") // outline with no overlay
	colCoastOnHeat  color.Color = lipgloss.Color("#F2F2F2") // outline over a heatmap
	colMarker       color.Color = lipgloss.Color("#FF4D4D")
	colLabelFg      color.Color = lipgloss.Color("#FFFFFF")
	colLabelBg      color.Color = lipgloss.Color("#B23A48")
	colPin          color.Color = lipgloss.Color("#FFB347")
	colPinLabelFg   color.Color = lipgloss.Color("#1A1D23")
	colBorder       color.Color = lipgloss.Color("#5E7468") // land borders, no overlay
	colBorderOnHeat color.Color = lipgloss.Color("#B4B9BF") // land borders over a heatmap
	colHighlight    color.Color = lipgloss.Color("#F5A623") // the hovered country
)

// Pin ring radius, in braille dots: the resting size and how much it grows
// when expanded.
const (
	pinRingRest   = 1.5
	pinRingExpand = 3.0
)

// mapArt draws coastlines as braille dots over an optional heatmap, which
// colors each cell's background, with a labelled marker.
type mapArt struct {
	view    worldmap.View
	outline *outlineCache
	field   *heatmap.Field
	ramp    heatmap.Ramp
	mark    *worldmap.Point
	label   string

	borders bool              // draw land borders between countries
	country *worldmap.Country // hovered: its outline is highlighted

	pin      *worldmap.Point
	pinLabel string
	pinGrow  float64 // 0 at rest, 1 fully expanded
}

func (a mapArt) Draw(scr uv.Screen, area uv.Rectangle) {
	cols, rows := area.Dx(), area.Dy()
	x0, y0, w, h := mapFit(cols, rows, a.view)
	if w < 8 || h < 8 {
		return
	}
	canvas, borders := a.outline.get(a.view, cols, rows)
	if !a.borders {
		borders = nil
	}
	highlight := a.outline.countryOutline(a.country, a.view, cols, rows)

	coast, border := colCoast, colBorder
	if a.field != nil {
		coast, border = colCoastOnHeat, colBorderOnHeat
	}
	cell := uv.Cell{Width: 1}
	for row := y0 / 4; row < min(rows, (y0+h+3)/4); row++ {
		for col := x0 / 2; col < min(cols, (x0+w+1)/2); col++ {
			cell.Content, cell.Style = " ", uv.Style{}
			// A cell has one color: the highlight wins, then coast, then border.
			c, b, hl := canvas.Bits(col, row), bitsOf(borders, col, row), bitsOf(highlight, col, row)
			if bits := c | b | hl; bits != 0 {
				cell.Content = string(braille.RuneOf(bits))
				switch {
				case hl != 0:
					cell.Style.Fg = colHighlight
				case c != 0:
					cell.Style.Fg = coast
				default:
					cell.Style.Fg = border
				}
			}
			if a.field != nil {
				fx := (float64(2*col+1) - float64(x0)) / float64(w)
				fy := (float64(4*row+2) - float64(y0)) / float64(h)
				if v := a.field.At(fx, fy); !math.IsNaN(v) {
					cell.Style.Bg = a.ramp.At(v)
				}
			}
			if cell.Content == " " && cell.Style.Bg == nil {
				continue // leave the cell as it is
			}
			scr.SetCell(area.Min.X+col, area.Min.Y+row, &cell)
		}
	}

	if a.mark != nil {
		if px, py, ok := a.view.Pixel(*a.mark, w, h); ok {
			drawMarker(scr, area, x0+px, y0+py, "●", colMarker, a.label, colLabelFg, colLabelBg)
		}
	}
	if a.pin != nil {
		if px, py, ok := a.view.Pixel(*a.pin, w, h); ok {
			a.drawRing(scr, area, canvas, x0+px, y0+py)
			drawMarker(scr, area, x0+px, y0+py, "◆", colPin, a.pinLabel, colPinLabelFg, colPin)
		}
	}
}

func bitsOf(c *braille.Canvas, col, row int) uint8 {
	if c == nil {
		return 0
	}
	return c.Bits(col, row)
}

// drawMarker draws glyph at dot (dx, dy) of the area, with a label beside
// it: to the right, or to the left near the right edge.
func drawMarker(scr uv.Screen, area uv.Rectangle, dx, dy int, glyph string, fg color.Color, text string, labelFg, labelBg color.Color) {
	mx, my := area.Min.X+dx/2, area.Min.Y+dy/4
	marker := uv.Cell{Width: 1, Content: glyph, Style: uv.Style{Fg: fg, Bg: beneath(scr, mx, my)}}
	scr.SetCell(mx, my, &marker)
	if text == "" {
		return
	}
	runes := []rune(" " + text + " ")
	x := mx + 2
	if x+len(runes) > area.Max.X {
		x = mx - 1 - len(runes)
	}
	label := uv.Cell{Width: 1, Style: uv.Style{Fg: labelFg, Bg: labelBg}}
	for i, r := range runes {
		label.Content = string(r)
		scr.SetCell(x+i, my, &label)
	}
}

// drawRing draws a braille ring around dot (dx, dy), merged with the
// coastline dots in the same cells, that grows as the pin expands.
func (a mapArt) drawRing(scr uv.Screen, area uv.Rectangle, coast *braille.Canvas, dx, dy int) {
	r := pinRingRest + pinRingExpand*a.pinGrow
	// A small canvas around the pin, aligned to cells, big enough for the ring.
	const pad = 3 // cells each side
	cx, cy := dx/2-pad, dy/4-pad
	ring := braille.New(2*pad+1, 2*pad+1)
	ring.Circle(float64(dx-cx*2)+0.5, float64(dy-cy*4)+0.5, r)

	cell := uv.Cell{Width: 1}
	cols, rows := ring.Size()
	for row := range rows {
		for col := range cols {
			bits := ring.Bits(col, row)
			if bits == 0 {
				continue
			}
			x, y := cx+col, cy+row
			if x < 0 || y < 0 || x >= area.Dx() || y >= area.Dy() {
				continue
			}
			sx, sy := area.Min.X+x, area.Min.Y+y
			cell.Content = string(braille.RuneOf(bits | coast.Bits(x, y)))
			cell.Style = uv.Style{Fg: colPin, Bg: beneath(scr, sx, sy)}
			scr.SetCell(sx, sy, &cell)
		}
	}
}

var mapNode = bloom.NewID("map")

func (m *model) mapBody() bloom.Child {
	v := m.mapView()
	field, ramp := m.overlay()
	art := mapArt{view: v, outline: m.outline, field: field, ramp: ramp, borders: m.mapBorders, country: m.hoverCountry}

	title := "World"
	if m.loc != nil {
		art.mark = &worldmap.Point{Lat: m.loc.Lat, Lon: m.loc.Lon}
		art.label = m.loc.Name
		if m.report.done && m.report.err == nil {
			art.label += " " + m.report.val.Current.Temp.Format(m.unit)
		}
		if m.mapZoom > 0 {
			title = "Around " + m.loc.Display()
		}
	}
	if p := m.pin; p != nil {
		art.pin = &p.at
		art.pinLabel = p.label(m.unit)
		art.pinGrow = max(m.pinPulse.Progress(), m.pinGlow.Progress())
	}
	if m.mapZoom > 0 {
		title += fmt.Sprintf("  ·  zoom ×%d", 1<<m.mapZoom)
	}

	return bloom.Column(
		bloom.Row(
			bloom.Text(title).Style(lipgloss.NewStyle().Bold(true)).Truncate(),
			bloom.Space(),
			bloom.View(str(m.mapLegend(field, ramp))),
		),
		bloom.Fill(m.mapOverlay(bloom.Drawable(art).ID(mapNode).On(
			on.ClickAt(func(e on.Event) tea.Cmd {
				if m.onPin(e.X, e.Y) {
					return m.openDetail() // clicking the pin opens its details
				}
				p, ok := m.mapPointAt(e.X, e.Y)
				if !ok {
					return nil
				}
				return m.dropPin(p)
			}),
			on.Scroll(func(_, dy int) tea.Cmd {
				m.zoomMap(-dy) // wheel up (dy < 0) zooms in
				return nil
			}),
			on.Hover(func(over bool) tea.Cmd {
				if !over {
					m.mapHover, m.pinHover, m.hoverCountry = nil, false, nil
					return m.syncPeek()
				}
				return nil
			}),
			on.Mouse(func(e on.Event) tea.Cmd {
				if p, ok := m.mapPointAt(e.X, e.Y); ok {
					m.mapHover = &p
					m.hoverCountry = worldmap.CountryAt(p)
				} else {
					m.mapHover, m.hoverCountry = nil, nil
				}
				m.pinHover = m.onPin(e.X, e.Y)
				return m.syncPeek()
			}),
		))),
		bloom.Text(m.mapStatus()).Style(mutedStyle).Truncate(),
	)
}

// mapOverlay puts the pin's quick view over the map, when it's shown.
func (m *model) mapOverlay(base bloom.Child) bloom.Child {
	if peek := m.peekLayer(); peek != nil {
		return bloom.Overlay(base, *peek)
	}
	return base
}

// mapLegend shows the overlay's name and a color bar from its lowest to its
// highest value in view, or what's happening if it isn't shown.
func (m *model) mapLegend(field *heatmap.Field, ramp heatmap.Ramp) string {
	name := layerNames[m.mapLayer]
	switch {
	case m.mapLayer == layerNone:
		return mutedStyle.Render(name + "  (o: overlay)")
	case m.deps.Gridder == nil:
		return mutedStyle.Render(name + " unavailable")
	case field == nil:
		if st := m.heat[viewKey(m.mapView())]; st != nil && st.err != nil {
			return lipgloss.NewStyle().Foreground(alert).Render(name + " failed to load (r: retry)")
		}
		return mutedStyle.Render("loading " + strings.ToLower(name) + "…")
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range field.Values {
		if !math.IsNaN(v) {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
	}
	if math.IsInf(lo, 0) {
		return mutedStyle.Render(name + ": no data here")
	}
	format := func(v float64) string { return fmt.Sprintf("%.0f%%", v) }
	if m.mapLayer == layerTemp {
		format = func(v float64) string { return weather.FromCelsius(v).Format(m.unit) }
	}
	const width = 16
	var bar strings.Builder
	for i := range width {
		v := lo + (hi-lo)*float64(i)/float64(width-1)
		bar.WriteString(lipgloss.NewStyle().Background(ramp.At(v)).Render(" "))
	}
	return fmt.Sprintf("%s  %s %s %s ", name, format(lo), bar.String(), format(hi))
}

// mapStatus describes the point under the pointer, or how to use the map.
func (m *model) mapStatus() string {
	p := m.mapHover
	if p == nil {
		if m.pin != nil {
			return "Hover the pin for a quick look · v or click it for details · esc removes it."
		}
		return "Click anywhere to drop a pin."
	}
	s := formatLat(p.Lat) + "  " + formatLon(p.Lon)
	if c := m.hoverCountry; c != nil {
		s = c.Name + "  ·  " + s
	}
	if st := m.heat[viewKey(m.mapView())]; st != nil && !st.loading && st.err == nil {
		fx, fy := m.mapView().Fraction(*p)
		if t := st.temp.At(fx, fy); !math.IsNaN(t) {
			s += "  ·  ≈" + weather.FromCelsius(t).Format(m.unit)
		}
		if c := st.clouds.At(fx, fy); !math.IsNaN(c) {
			s += fmt.Sprintf("  ·  clouds ≈%.0f%%", c)
		}
	}
	return s
}

// mapPointAt converts a cell relative to the map node to coordinates, using
// the map's size in the last frame drawn.
func (m *model) mapPointAt(x, y int) (worldmap.Point, bool) {
	r, ok := m.ui.Frame().Rect(mapNode)
	if !ok {
		return worldmap.Point{}, false
	}
	return mapPoint(r.Dx(), r.Dy(), x, y, m.mapView())
}

func formatLat(lat float64) string {
	if lat < 0 {
		return fmt.Sprintf("%.2f°S", -lat)
	}
	return fmt.Sprintf("%.2f°N", lat)
}

func formatLon(lon float64) string {
	if lon < 0 {
		return fmt.Sprintf("%.2f°W", -lon)
	}
	return fmt.Sprintf("%.2f°E", lon)
}
