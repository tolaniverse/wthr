// Package openmeteo is a client for the Open-Meteo APIs (https://open-meteo.com).
package openmeteo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/tolaniverse/wthr/internal/provider"
	"github.com/tolaniverse/wthr/internal/weather"
)

// DefaultGeocodingURL is the Open-Meteo geocoding endpoint.
const DefaultGeocodingURL = "https://geocoding-api.open-meteo.com"

// Geocoder turns place names into coordinates.
type Geocoder struct {
	BaseURL   string
	HTTP      *http.Client
	UserAgent string
}

// NewGeocoder returns a Geocoder for the public Open-Meteo API.
func NewGeocoder(userAgent string) *Geocoder {
	return &Geocoder{BaseURL: DefaultGeocodingURL, HTTP: provider.NewHTTPClient(), UserAgent: userAgent}
}

type geoResponse struct {
	Results []struct {
		Name        string  `json:"name"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Country     string  `json:"country"`
		CountryCode string  `json:"country_code"`
		Admin1      string  `json:"admin1"`
	} `json:"results"`
}

// Lookup resolves "City" or "City, Region/Country". With a qualifier after
// the comma, the first result whose country, country code or region matches wins.
func (g *Geocoder) Lookup(ctx context.Context, query string) (weather.Location, error) {
	name, qualifier, _ := strings.Cut(query, ",")
	name, qualifier = strings.TrimSpace(name), strings.TrimSpace(qualifier)
	if name == "" {
		return weather.Location{}, fmt.Errorf("%w: empty location", weather.ErrUnknownLocation)
	}

	count := "1"
	if qualifier != "" {
		count = "10"
	}
	q := url.Values{"name": {name}, "count": {count}, "language": {"en"}, "format": {"json"}}

	var resp geoResponse
	if err := provider.GetJSON(ctx, g.HTTP, g.BaseURL+"/v1/search?"+q.Encode(), g.UserAgent, &resp); err != nil {
		return weather.Location{}, fmt.Errorf("geocode %q: %w", query, err)
	}

	for _, r := range resp.Results {
		if qualifier == "" ||
			strings.EqualFold(r.Country, qualifier) ||
			strings.EqualFold(r.CountryCode, qualifier) ||
			strings.EqualFold(r.Admin1, qualifier) {
			return weather.Location{
				Name: r.Name, Region: r.Admin1, Country: r.Country,
				Lat: r.Latitude, Lon: r.Longitude,
			}, nil
		}
	}
	return weather.Location{}, fmt.Errorf("%w: %q", weather.ErrUnknownLocation, query)
}
