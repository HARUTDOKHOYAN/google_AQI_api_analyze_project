package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Forecast is a single forecast record stored in the forecasts collection.
//
// HourlyAQIForecast holds up to 96 hourly AQI index values (a 4-day horizon).
// Each element corresponds to one forecast hour in ascending time order.
//
// WeatherForecast, WindFieldForecast, PollutionMovementForecast, and
// ExposureForecast are scalar summary values for the forecast window; if
// per-hour granularity is needed in the future these can be promoted to slices
// without a breaking change.
//
// CleanWindowForecast is a human-readable time-window string indicating the
// next period of low pollution (e.g. "14:00–18:00").
//
// WildfireSmokeProxy is a PM2.5 trend indicator derived from fire/smoke models.
type Forecast struct {
	ID                        bson.ObjectID `bson:"_id,omitempty"                    json:"id"`
	UserID                    bson.ObjectID `bson:"user_id"                          json:"user_id"`                     // owning user
	HourlyAQIForecast         []int         `bson:"hourly_aqi_forecast"              json:"hourly_aqi_forecast"`         // 96-hour AQI index series
	WeatherForecast           float64       `bson:"weather_forecast"                 json:"weather_forecast"`            // mixed units
	WindFieldForecast         float64       `bson:"wind_field_forecast"              json:"wind_field_forecast"`         // m/s + degrees
	PollutionMovementForecast float64       `bson:"pollution_movement_forecast"      json:"pollution_movement_forecast"` // concentration
	ExposureForecast          float64       `bson:"exposure_forecast"                json:"exposure_forecast"`           // AQ × time
	CleanWindowForecast       string        `bson:"clean_window_forecast"            json:"clean_window_forecast"`       // time window string
	WildfireSmokeProxy        float64       `bson:"wildfire_smoke_proxy"             json:"wildfire_smoke_proxy"`        // PM2.5 trend
	Position                  GeoJSONPoint  `bson:"position"                         json:"position"`                    // GeoJSON Point [lon, lat]
	CreatedAt                 time.Time     `bson:"created_at"                       json:"created_at"`
}
