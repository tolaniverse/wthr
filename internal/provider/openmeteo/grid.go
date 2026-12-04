package openmeteo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/tolaniverse/wthr/internal/provider"
	"github.com/tolaniverse/wthr/internal/weather"
)

// MaxGridPoints bounds one Grid request. Open-Meteo counts every point toward
// its free-tier limits (10,000 a day), so callers should sample coarsely.
const MaxGridPoints = 300

type gridEntry struct {
	Current struct {
		Temperature *float64 `json:"temperature_2m"`
		CloudCover  *float64 `json:"cloud_cover"`
	} `json:"current"`
}

// Grid returns current temperature and cloud cover at each point, in order,
// with one request.
func (c *Client) Grid(ctx context.Context, pts []weather.Location) ([]weather.Sample, error) {
	if len(pts) == 0 {
		return nil, nil
	}
	if len(pts) > MaxGridPoints {
		return nil, fmt.Errorf("grid of %d points is over the limit of %d", len(pts), MaxGridPoints)
	}
	lats, lons := make([]string, len(pts)), make([]string, len(pts))
	for i, p := range pts {
		lats[i] = strconv.FormatFloat(p.Lat, 'f', 2, 64)
		lons[i] = strconv.FormatFloat(p.Lon, 'f', 2, 64)
	}
	q := url.Values{
		"latitude":  {strings.Join(lats, ",")},
		"longitude": {strings.Join(lons, ",")},
		"current":   {"temperature_2m,cloud_cover"},
	}

	var raw json.RawMessage
	if err := provider.GetJSON(ctx, c.HTTP, c.ForecastURL+"/v1/forecast?"+q.Encode(), c.UserAgent, &raw); err != nil {
		return nil, fmt.Errorf("open-meteo: %w", err)
	}
	// One point comes back as an object, several as an array.
	var entries []gridEntry
	if t := bytes.TrimSpace(raw); len(t) > 0 && t[0] == '{' {
		var e gridEntry
		if err := json.Unmarshal(t, &e); err != nil {
			return nil, fmt.Errorf("open-meteo: decode grid: %w", err)
		}
		entries = []gridEntry{e}
	} else if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("open-meteo: decode grid: %w", err)
	}
	if len(entries) != len(pts) {
		return nil, fmt.Errorf("open-meteo: asked for %d points, got %d", len(pts), len(entries))
	}

	out := make([]weather.Sample, len(pts))
	for i, e := range entries {
		out[i] = weather.Sample{Lat: pts[i].Lat, Lon: pts[i].Lon}
		if t, cc := e.Current.Temperature, e.Current.CloudCover; t != nil && cc != nil {
			out[i].Temp, out[i].CloudPct, out[i].OK = weather.FromCelsius(*t), *cc, true
		}
	}
	return out, nil
}
