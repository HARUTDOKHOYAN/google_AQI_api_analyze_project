package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Weather is a single weather observation stored in the weather collection.
// RainScrubFlag indicates whether precipitation is actively scrubbing
// particulates from the atmosphere.
type Weather struct {
	ID            bson.ObjectID `bson:"_id,omitempty"    json:"id"`
	UserID        bson.ObjectID `bson:"user_id"          json:"user_id"`         // owning user
	Humidity      float64       `bson:"humidity"         json:"humidity"`        // %
	WindSpeed     float64       `bson:"wind_speed"       json:"wind_speed"`      // m/s
	WindDirection float64       `bson:"wind_direction"   json:"wind_direction"`  // degrees
	WindGust      float64       `bson:"wind_gust"        json:"wind_gust"`       // m/s
	RainScrubFlag bool          `bson:"rain_scrub_flag"  json:"rain_scrub_flag"` // true = rain scrubbing active
	Position      GeoJSONPoint  `bson:"position"         json:"position"`        // GeoJSON Point [lon, lat]
	CreatedAt     time.Time     `bson:"created_at"       json:"created_at"`
}
