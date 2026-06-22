package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AirQuality is a single air-quality observation stored in the air_quality
// collection. UniversalAQI is the normalised 0–100 index; LocalAQI is the
// country-specific national index value.
type AirQuality struct {
	ID           bson.ObjectID `bson:"_id,omitempty"    json:"id"`
	UserID       bson.ObjectID `bson:"user_id"          json:"user_id"`      // owning user
	UniversalAQI int           `bson:"universal_aqi"   json:"universal_aqi"` // 0–100 index
	LocalAQI     int           `bson:"local_aqi"        json:"local_aqi"`    // national index value
	PM25         float64       `bson:"pm2_5"            json:"pm2_5"`        // µg/m³
	PM10         float64       `bson:"pm10"             json:"pm10"`         // µg/m³
	NO2          float64       `bson:"no2"              json:"no2"`          // ppb / µg/m³
	AQCategory   string        `bson:"aq_category"      json:"aq_category"`  // category / color code
	Position     GeoJSONPoint  `bson:"position"         json:"position"`     // GeoJSON Point [lon, lat]
	CreatedAt    time.Time     `bson:"created_at"       json:"created_at"`
}
