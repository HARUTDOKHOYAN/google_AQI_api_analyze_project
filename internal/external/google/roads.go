package google

import (
	"context"
	"encoding/json"
)

// SpeedLimitsResult is the cleaned speedLimits reading returned to the service.
type SpeedLimitsResult struct {
	SpeedLimit float64         // speedLimits[0].speedLimit
	Units      string          // speedLimits[0].units (KPH / MPH)
	Raw        json.RawMessage // full response, for audit / future re-mapping
}

// speedLimitsResponse mirrors the Roads speedLimits response.
type speedLimitsResponse struct {
	SpeedLimits []struct {
		PlaceID    string  `json:"placeId"`
		SpeedLimit float64 `json:"speedLimit"`
		Units      string  `json:"units"`
	} `json:"speedLimits"`
}

// SpeedLimits returns the posted speed limit at (lat, lon) via the Roads API.
// The point is passed as a single-entry path; auth is the ?key= query parameter.
func (c *Client) SpeedLimits(ctx context.Context, lat, lon float64) (*SpeedLimitsResult, error) {
	url := c.keyedURL(roadsBase, "/speedLimits") + "&path=" + ftoa(lat) + "," + ftoa(lon)

	var raw json.RawMessage
	if err := c.getJSON(ctx, url, &raw); err != nil {
		return nil, err
	}

	var resp speedLimitsResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	out := &SpeedLimitsResult{Raw: raw}
	if len(resp.SpeedLimits) > 0 {
		out.SpeedLimit = resp.SpeedLimits[0].SpeedLimit
		out.Units = resp.SpeedLimits[0].Units
	}
	return out, nil
}

// SnapToRoadsResult is the cleaned snapToRoads reading returned to the service.
type SnapToRoadsResult struct {
	HasSnap    bool            // whether at least one snapped point was returned
	SnappedLat float64         // snappedPoints[0].location.latitude
	SnappedLon float64         // snappedPoints[0].location.longitude
	Raw        json.RawMessage // full response, for audit / future re-mapping
}

// snapToRoadsResponse mirrors the Roads snapToRoads response.
type snapToRoadsResponse struct {
	SnappedPoints []struct {
		Location struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"location"`
		OriginalIndex int    `json:"originalIndex"`
		PlaceID       string `json:"placeId"`
	} `json:"snappedPoints"`
}

// SnapToRoads snaps (lat, lon) to the nearest road via the Roads API. The
// service derives road_proximity from the distance between input and snap.
func (c *Client) SnapToRoads(ctx context.Context, lat, lon float64) (*SnapToRoadsResult, error) {
	url := c.keyedURL(roadsBase, "/snapToRoads") + "&path=" + ftoa(lat) + "," + ftoa(lon)

	var raw json.RawMessage
	if err := c.getJSON(ctx, url, &raw); err != nil {
		return nil, err
	}

	var resp snapToRoadsResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	out := &SnapToRoadsResult{Raw: raw}
	if len(resp.SnappedPoints) > 0 {
		out.HasSnap = true
		out.SnappedLat = resp.SnappedPoints[0].Location.Latitude
		out.SnappedLon = resp.SnappedPoints[0].Location.Longitude
	}
	return out, nil
}
