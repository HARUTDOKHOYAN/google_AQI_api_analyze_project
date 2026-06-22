package google

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
)

// computeRoutesURL is the Routes API endpoint. Unlike the other Google APIs it
// lives outside the /v1 base and authenticates via the X-Goog-Api-Key header
// rather than a ?key= query parameter.
const computeRoutesURL = "https://routes.googleapis.com/directions/v2:computeRoutes"

// RoutesResult is the cleaned computeRoutes reading returned to the service.
// Durations are in seconds; distance in meters. Polylines are Google-encoded.
type RoutesResult struct {
	Routes []RouteCandidate // every returned route candidate, in response order
	Raw    json.RawMessage  // full response, for audit / future re-mapping
}

// RouteCandidate is a single candidate route from computeRoutes.
type RouteCandidate struct {
	EncodedPolyline string   // polyline.encodedPolyline
	DistanceMeters  float64  // distanceMeters
	DurationSecs    float64  // parsed duration (traffic-aware)
	StaticSecs      float64  // parsed staticDuration (free-flow)
	Labels          []string // routeLabels (e.g. DEFAULT_ROUTE, FUEL_EFFICIENT)
}

// routesResponse mirrors the computeRoutes response (selected by FieldMask).
type routesResponse struct {
	Routes []struct {
		RouteLabels    []string `json:"routeLabels"`
		DistanceMeters int      `json:"distanceMeters"`
		Duration       string   `json:"duration"`
		StaticDuration string   `json:"staticDuration"`
		Polyline       struct {
			EncodedPolyline string `json:"encodedPolyline"`
		} `json:"polyline"`
	} `json:"routes"`
}

// ComputeRoutes returns candidate routes from origin to destination.
//
// The request is traffic-aware and asks for alternatives plus the fuel-efficient
// reference route. Auth and field selection are done via headers, not the key
// query parameter.
func (c *Client) ComputeRoutes(ctx context.Context, originLat, originLon, destLat, destLon float64) (*RoutesResult, error) {
	reqBody := map[string]any{
		"origin": map[string]any{
			"location": map[string]any{
				"latLng": map[string]float64{"latitude": originLat, "longitude": originLon},
			},
		},
		"destination": map[string]any{
			"location": map[string]any{
				"latLng": map[string]float64{"latitude": destLat, "longitude": destLon},
			},
		},
		"travelMode":               "DRIVE",
		"routingPreference":        "TRAFFIC_AWARE",
		"computeAlternativeRoutes": true,
		// NOTE: FUEL_EFFICIENT reference routes are region-limited and make the
		// entire request fail where unsupported, so they are not requested here.
		// EcoFriendlyRoute is still populated if a route is labelled FUEL_EFFICIENT.
	}

	headers := map[string]string{
		"X-Goog-Api-Key":   c.apiKey,
		"X-Goog-FieldMask": "routes.distanceMeters,routes.duration,routes.staticDuration,routes.polyline.encodedPolyline,routes.routeLabels,routes.travelAdvisory.speedReadingIntervals",
	}

	var raw json.RawMessage
	if err := c.postJSON(ctx, computeRoutesURL, reqBody, headers, &raw); err != nil {
		return nil, err
	}

	var resp routesResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	out := &RoutesResult{Raw: raw}
	for _, r := range resp.Routes {
		out.Routes = append(out.Routes, RouteCandidate{
			EncodedPolyline: r.Polyline.EncodedPolyline,
			DistanceMeters:  float64(r.DistanceMeters),
			DurationSecs:    routeParseDuration(r.Duration),
			StaticSecs:      routeParseDuration(r.StaticDuration),
			Labels:          r.RouteLabels,
		})
	}

	return out, nil
}

// routeParseDuration parses a Google duration string such as "165s" into seconds.
// Unparseable or empty values yield 0.
func routeParseDuration(s string) float64 {
	s = strings.TrimSuffix(strings.TrimSpace(s), "s")
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
