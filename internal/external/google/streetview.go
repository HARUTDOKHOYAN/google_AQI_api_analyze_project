package google

import (
	"context"
	"net/url"
)

// StreetViewMetaResult is the cleaned response of a Street View Static metadata
// lookup, used to confirm a panorama exists before billing for an image.
type StreetViewMetaResult struct {
	Status string // e.g. "OK", "ZERO_RESULTS"
	PanoID string
}

// streetViewMetaResponse mirrors the Street View Static /metadata response.
type streetViewMetaResponse struct {
	Status string `json:"status"`
	PanoID string `json:"pano_id"`
}

// StreetViewMetadata confirms whether a Street View panorama exists at (lat, lon).
// The metadata endpoint is free; the imagery and any visual tagging are out of scope.
func (c *Client) StreetViewMetadata(ctx context.Context, lat, lon float64) (*StreetViewMetaResult, error) {
	reqURL := streetViewBase + "/metadata?location=" +
		ftoa(lat) + "," + ftoa(lon) +
		"&key=" + url.QueryEscape(c.apiKey)

	var resp streetViewMetaResponse
	if err := c.getJSON(ctx, reqURL, &resp); err != nil {
		return nil, err
	}

	return &StreetViewMetaResult{
		Status: resp.Status,
		PanoID: resp.PanoID,
	}, nil
}
