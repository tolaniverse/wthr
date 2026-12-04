// Package provider holds what the weather API clients share.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tolaniverse/wthr/internal/weather"
)

// DefaultTimeout bounds every API call.
const DefaultTimeout = 10 * time.Second

// NewHTTPClient returns an HTTP client with the default timeout.
func NewHTTPClient() *http.Client { return &http.Client{Timeout: DefaultTimeout} }

// GetJSON GETs url and decodes a JSON body into v.
// HTTP 429 becomes weather.ErrRateLimited; other non-2xx codes become errors.
func GetJSON(ctx context.Context, c *http.Client, url, userAgent string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("request %s: %w", req.URL.Host, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return weather.ErrRateLimited
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		// Open-Meteo explains errors as {"error": true, "reason": "..."}.
		var apiErr struct {
			Reason string `json:"reason"`
		}
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Reason != "" {
			body = []byte(apiErr.Reason)
		}
		return fmt.Errorf("%s returned %s: %s", req.URL.Host, resp.Status, bytes.TrimSpace(body))
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("decode response from %s: %w", req.URL.Host, err)
	}
	return nil
}
