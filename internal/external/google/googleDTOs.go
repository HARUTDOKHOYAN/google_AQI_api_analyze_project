package google

import "encoding/json"

// This file holds the adapter-local response shapes. Two kinds of types live here:
//
//   - wire structs (lowercase-ish, suffixed *Response) that mirror the raw Google
//     JSON closely enough to decode it; and
//   - *Result structs that expose only the fields the core services consume.
//
// Unit conversions (km/h → m/s) and derived flags are intentionally NOT done here —
// the *Result keeps native units and raw signals so the service layer owns that logic.

// ---------- Air Quality ----------

// AirQualityResult is the cleaned current-conditions reading returned to the service.
// Concentrations are in µg/m³; AQI values are whichever index Google returned.
type AirQualityResult struct {
	UniversalAQI int             // indexes[code=="uaqi"].aqi
	LocalAQI     int             // indexes[<national code>].aqi (requires LOCAL_AQI)
	PM25         float64         // pollutants[code=="pm25"].concentration.value
	PM10         float64         // pollutants[code=="pm10"].concentration.value
	NO2          float64         // pollutants[code=="no2"].concentration.value
	Category     string          // indexes[uaqi].category
	Raw          json.RawMessage // full response, for audit / future re-mapping
}

// aqResponse mirrors the Air Quality currentConditions:lookup response.
type aqResponse struct {
	Indexes []struct {
		Code              string `json:"code"`
		AQI               int    `json:"aqi"`
		AQIDisplay        string `json:"aqiDisplay"`
		Category          string `json:"category"`
		DominantPollutant string `json:"dominantPollutant"`
	} `json:"indexes"`
	Pollutants []struct {
		Code          string `json:"code"`
		Concentration struct {
			Value float64 `json:"value"`
			Units string  `json:"units"`
		} `json:"concentration"`
	} `json:"pollutants"`
}

// ---------- Weather ----------

// WeatherResult is the cleaned current-conditions reading returned to the service.
// Wind speeds are in their NATIVE unit (typically km/h) — the service converts to m/s.
type WeatherResult struct {
	Humidity         float64         // relativeHumidity (%)
	WindSpeedKPH     float64         // wind.speed.value (km/h, per WindSpeedUnit)
	WindDirectionDeg float64         // wind.direction.degrees
	WindGustKPH      float64         // wind.gust.value (km/h)
	WindSpeedUnit    string          // wind.speed.unit (e.g. KILOMETERS_PER_HOUR)
	PrecipQPF        float64         // precipitation.qpf.quantity (rain, liquid-equivalent)
	PrecipType       string          // precipitation.probability.type (RAIN / LIGHT_RAIN / …)
	PrecipPercent    int             // precipitation.probability.percent
	Raw              json.RawMessage // full response, for audit / future re-mapping
}

// weatherResponse mirrors the Weather currentConditions:lookup response.
type weatherResponse struct {
	RelativeHumidity float64 `json:"relativeHumidity"`
	Wind             struct {
		Direction struct {
			Degrees float64 `json:"degrees"`
		} `json:"direction"`
		Speed struct {
			Value float64 `json:"value"`
			Unit  string  `json:"unit"`
		} `json:"speed"`
		Gust struct {
			Value float64 `json:"value"`
			Unit  string  `json:"unit"`
		} `json:"gust"`
	} `json:"wind"`
	Precipitation struct {
		Probability struct {
			Percent int    `json:"percent"`
			Type    string `json:"type"`
		} `json:"probability"`
		QPF struct {
			Quantity float64 `json:"quantity"`
			Unit     string  `json:"unit"`
		} `json:"qpf"`
	} `json:"precipitation"`
}
