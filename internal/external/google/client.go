// Package google is the driven (outbound) adapter for Google Maps Platform APIs.
//
// It owns the HTTP transport, per-API base URLs, and API-key injection. Each API
// lives in its own file (airquality.go, weather.go, …) and returns adapter-local
// DTOs defined in googleDTOs.go. Mapping a DTO into a domain model and persisting
// it is the job of the core services in internal/service — this package never
// imports internal/model or the Mongo driver.
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ftoa formats a float as a plain decimal string for use in query parameters.
func ftoa(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// Per-API base URLs.
const (
	airQualityBase   = "https://airquality.googleapis.com/v1"
	weatherBase      = "https://weather.googleapis.com/v1"
	routesBase       = "https://routes.googleapis.com/v1"
	roadsBase        = "https://roads.googleapis.com/v1"
	geolocationBase  = "https://www.googleapis.com/geolocation/v1"
	addrValBase      = "https://addressvalidation.googleapis.com/v1"
	placesBase       = "https://places.googleapis.com/v1"
	areaInsightsBase = "https://areainsights.googleapis.com/v1"
	streetViewBase   = "https://maps.googleapis.com/maps/api/streetview"
)

// Client talks to the Google Maps Platform APIs. Construct it with NewClient and
// share one instance across services — the underlying *http.Client is safe for
// concurrent use.
type Client struct {
	apiKey string
	http   *http.Client
}

// NewClient builds a Client with the given API key and a sane request timeout.
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		http:   &http.Client{Timeout: 15 * time.Second},
	}
}

// keyedURL appends ?key=<apiKey> to base+path. Used by the APIs that authenticate
// via a query parameter (Air Quality, Weather, Geolocation, Address Validation).
func (c *Client) keyedURL(base, path string) string {
	return fmt.Sprintf("%s%s?key=%s", base, path, url.QueryEscape(c.apiKey))
}

// postJSON marshals body, POSTs it as application/json to the given URL, and
// decodes a 2xx JSON response into out. Header-based APIs (Routes, Places) pass
// extra headers such as X-Goog-Api-Key / X-Goog-FieldMask via headers.
func (c *Client) postJSON(ctx context.Context, url string, body any, headers map[string]string, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("google: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("google: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return c.do(req, out)
}

// getJSON issues a GET to url (already fully built, including the key) and decodes
// a 2xx JSON response into out.
func (c *Client) getJSON(ctx context.Context, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("google: build request: %w", err)
	}
	return c.do(req, out)
}

// do executes the request, enforces a 2xx status, and decodes the body into out.
func (c *Client) do(req *http.Request, out any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("google: request %s: %w", req.URL.Host, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("google: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("google: %s returned %d: %s", req.URL.Host, resp.StatusCode, string(raw))
	}

	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("google: decode response: %w", err)
		}
	}
	return nil
}
