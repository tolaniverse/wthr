package openmeteo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/tolaniverse/wthr/internal/weather"
)

func newTestGeocoder(t *testing.T, h http.HandlerFunc) *Geocoder {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &Geocoder{BaseURL: srv.URL, HTTP: srv.Client(), UserAgent: "wthr-test"}
}

func TestLookup(t *testing.T) {
	fixture, err := os.ReadFile("testdata/geocode_lagos.json")
	if err != nil {
		t.Fatal(err)
	}
	g := newTestGeocoder(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("name"); !strings.EqualFold(got, "Lagos") {
			t.Errorf("name param = %q, want Lagos", got)
		}
		_, _ = w.Write(fixture)
	})

	for _, q := range []string{"Lagos", "Lagos, Nigeria", "lagos, ng"} {
		loc, err := g.Lookup(context.Background(), q)
		if err != nil {
			t.Fatalf("Lookup(%q): %v", q, err)
		}
		if loc.Country != "Nigeria" || loc.Lat < 6 || loc.Lat > 7 {
			t.Errorf("Lookup(%q) = %+v", q, loc)
		}
	}

	if _, err := g.Lookup(context.Background(), "Lagos, Portugal"); !errors.Is(err, weather.ErrUnknownLocation) {
		t.Errorf("non-matching qualifier: err = %v, want ErrUnknownLocation", err)
	}
}

func TestLookupErrors(t *testing.T) {
	empty := newTestGeocoder(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"generationtime_ms":0.05}`))
	})
	if _, err := empty.Lookup(context.Background(), "Xqzzv"); !errors.Is(err, weather.ErrUnknownLocation) {
		t.Errorf("no results: err = %v, want ErrUnknownLocation", err)
	}

	limited := newTestGeocoder(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	if _, err := limited.Lookup(context.Background(), "Lagos"); !errors.Is(err, weather.ErrRateLimited) {
		t.Errorf("429: err = %v, want ErrRateLimited", err)
	}
}
