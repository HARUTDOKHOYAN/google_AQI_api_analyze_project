package google

import (
	"context"
	"encoding/json"
)

// GeolocationResult is the cleaned geolocate response returned to the service.
// It estimates a device's position from WiFi / cell towers / request IP when
// satellite GPS is unavailable. A very large Accuracy indicates IP-based fallback.
type GeolocationResult struct {
	Lat      float64         // location.lat
	Lng      float64         // location.lng
	Accuracy float64         // accuracy (radius in meters)
	Raw      json.RawMessage // full response, for audit / future re-mapping
}

// geoLocateResponse mirrors the Geolocation geolocate response.
type geoLocateResponse struct {
	Location struct {
		Lat float64 `json:"lat"`
		Lng float64 `json:"lng"`
	} `json:"location"`
	Accuracy float64 `json:"accuracy"`
}

// Geolocate estimates the current device location using the request IP. It is the
// optional fallback used when neither a device GPS fix nor an address geocode is
// available.
func (c *Client) Geolocate(ctx context.Context) (*GeolocationResult, error) {
	reqBody := map[string]any{"considerIp": true}

	var raw json.RawMessage
	url := c.keyedURL(geolocationBase, "/geolocate")
	if err := c.postJSON(ctx, url, reqBody, nil, &raw); err != nil {
		return nil, err
	}

	var resp geoLocateResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	return &GeolocationResult{
		Lat:      resp.Location.Lat,
		Lng:      resp.Location.Lng,
		Accuracy: resp.Accuracy,
		Raw:      raw,
	}, nil
}
