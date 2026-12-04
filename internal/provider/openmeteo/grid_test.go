package openmeteo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tolaniverse/wthr/internal/weather"
)

func TestGrid(t *testing.T) {
	var got string
	c := newTestClient(t, "testdata/grid_3.json", &got)
	pts := []weather.Location{{Lat: 6.4541, Lon: 3.3947}, {Lat: 51.5, Lon: -0.13}, {Lat: -33.9, Lon: 151.2}}

	samples, err := c.Grid(context.Background(), pts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"latitude=6.45%2C51.50%2C-33.90", "longitude=3.39%2C-0.13%2C151.20", "current=temperature_2m%2Ccloud_cover"} {
		if !strings.Contains(got, want) {
			t.Errorf("request %q missing %q", got, want)
		}
	}
	if len(samples) != 3 {
		t.Fatalf("got %d samples", len(samples))
	}
	for i, s := range samples {
		if !s.OK || s.Lat != pts[i].Lat || s.CloudPct < 0 || s.CloudPct > 100 {
			t.Errorf("sample %d = %+v", i, s)
		}
	}
	// Lagos in December is warmer than London.
	if samples[0].Temp.In(weather.Celsius) <= samples[1].Temp.In(weather.Celsius) {
		t.Errorf("Lagos %v should be warmer than London %v", samples[0].Temp, samples[1].Temp)
	}
}

func TestGridShapes(t *testing.T) {
	serve := func(body string) *Client {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))
		t.Cleanup(srv.Close)
		return &Client{ForecastURL: srv.URL, HTTP: srv.Client(), UserAgent: "wthr-test"}
	}
	one := []weather.Location{{Lat: 1, Lon: 2}}

	// A single point comes back as an object, not an array.
	s, err := serve(`{"current":{"temperature_2m":12.5,"cloud_cover":40}}`).Grid(context.Background(), one)
	if err != nil || len(s) != 1 || !s[0].OK || s[0].CloudPct != 40 {
		t.Errorf("single point: %+v, %v", s, err)
	}
	// Nulls mean no data for that point.
	s, err = serve(`{"current":{"temperature_2m":null,"cloud_cover":40}}`).Grid(context.Background(), one)
	if err != nil || s[0].OK {
		t.Errorf("null temperature should be marked missing: %+v, %v", s, err)
	}
	// A count mismatch is an error, not misplaced colors.
	if _, err := serve(`[]`).Grid(context.Background(), one); err == nil {
		t.Error("wrong number of entries should fail")
	}
	if _, err := New("x").Grid(context.Background(), make([]weather.Location, MaxGridPoints+1)); err == nil {
		t.Error("too many points should fail before any request")
	}
	if s, err := New("x").Grid(context.Background(), nil); s != nil || err != nil {
		t.Error("no points should be a no-op")
	}
}
