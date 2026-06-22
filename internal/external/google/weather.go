package google

import (
	"context"
	"encoding/json"
)

// FetchWeather returns the current weather conditions at (lat, lon).
//
// Wind speeds are returned in their native unit (km/h); the caller converts to m/s.
// Precipitation signals are passed through raw so the service can derive the
// rain-scrub flag.
func (c *Client) FetchWeather(ctx context.Context, lat, lon float64) (*WeatherResult, error) {
	// Weather currentConditions takes the location as query parameters.
	url := c.keyedURL(weatherBase, "/currentConditions:lookup") +
		"&location.latitude=" + ftoa(lat) +
		"&location.longitude=" + ftoa(lon)

	var raw json.RawMessage
	if err := c.getJSON(ctx, url, &raw); err != nil {
		return nil, err
	}

	var resp weatherResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	return &WeatherResult{
		Humidity:         resp.RelativeHumidity,
		WindSpeedKPH:     resp.Wind.Speed.Value,
		WindDirectionDeg: resp.Wind.Direction.Degrees,
		WindGustKPH:      resp.Wind.Gust.Value,
		WindSpeedUnit:    resp.Wind.Speed.Unit,
		PrecipQPF:        resp.Precipitation.QPF.Quantity,
		PrecipType:       resp.Precipitation.Probability.Type,
		PrecipPercent:    resp.Precipitation.Probability.Percent,
		Raw:              raw,
	}, nil
}
