package google

import (
	"context"
	"encoding/json"
	"strings"
)

// FetchAirQuality returns the current air-quality conditions at (lat, lon).
//
// It requests the extra computations needed for the national index and pollutant
// concentrations; without them Google returns only the universal index summary.
func (c *Client) FetchAirQuality(ctx context.Context, lat, lon float64) (*AirQualityResult, error) {
	reqBody := map[string]any{
		"location": map[string]float64{"latitude": lat, "longitude": lon},
		"extraComputations": []string{
			"LOCAL_AQI",
			"POLLUTANT_CONCENTRATION",
			"DOMINANT_POLLUTANT_CONCENTRATION",
		},
	}

	var raw json.RawMessage
	url := c.keyedURL(airQualityBase, "/currentConditions:lookup")
	if err := c.postJSON(ctx, url, reqBody, nil, &raw); err != nil {
		return nil, err
	}

	var resp aqResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	out := &AirQualityResult{Raw: raw}

	for _, idx := range resp.Indexes {
		switch {
		case strings.EqualFold(idx.Code, "uaqi"):
			out.UniversalAQI = idx.AQI
			out.Category = idx.Category
		default:
			// First non-universal index is the country-specific (local) one.
			if out.LocalAQI == 0 {
				out.LocalAQI = idx.AQI
			}
		}
	}

	for _, p := range resp.Pollutants {
		switch strings.ToLower(p.Code) {
		case "pm25":
			out.PM25 = p.Concentration.Value
		case "pm10":
			out.PM10 = p.Concentration.Value
		case "no2":
			out.NO2 = p.Concentration.Value
		}
	}

	return out, nil
}
