package google

import (
	"context"
	"strconv"
)

// InsightCountResult is the cleaned response of a Places Aggregate INSIGHT_COUNT
// query. The wire response returns count as a string; it is parsed to an int here.
type InsightCountResult struct {
	Count int
}

// insightCountResponse mirrors the computeInsights INSIGHT_COUNT response.
// count is returned as a STRING by the API.
type insightCountResponse struct {
	Count string `json:"count"`
}

// ComputeInsightCount returns the number of places of the given includedTypes
// inside a circle of radiusMeters around (lat, lon), via the Places Aggregate
// computeInsights endpoint (INSIGHT_COUNT).
func (c *Client) ComputeInsightCount(ctx context.Context, lat, lon, radiusMeters float64, includedTypes []string) (int, error) {
	reqBody := map[string]any{
		"insights": []string{"INSIGHT_COUNT"},
		"filter": map[string]any{
			"locationFilter": map[string]any{
				"circle": map[string]any{
					// Places Aggregate uses "latLng" here (not "center").
					"latLng": map[string]float64{"latitude": lat, "longitude": lon},
					"radius": radiusMeters,
				},
			},
			"typeFilter": map[string]any{
				"includedTypes": includedTypes,
			},
		},
	}

	var resp insightCountResponse
	url := c.keyedURL(areaInsightsBase, ":computeInsights")
	if err := c.postJSON(ctx, url, reqBody, nil, &resp); err != nil {
		return 0, err
	}

	return envParseCount(resp.Count), nil
}

// envParseCount parses the string count returned by computeInsights into an int.
// An empty or malformed value yields 0.
func envParseCount(s string) int {
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
