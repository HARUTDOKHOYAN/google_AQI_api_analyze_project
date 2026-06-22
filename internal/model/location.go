package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Location is a single location-and-terrain record stored in the locations
// collection. GeolocationFallback holds a "lat,lng" string derived from WiFi
// or cell-tower lookup when GPS is unavailable. GPSLAT/GPSLng are the
// device-reported GPS coordinates. ValidatedAddress is the resolved
// human-readable address.
type Location struct {
	ID                  bson.ObjectID `bson:"_id,omitempty"          json:"id"`
	UserID              bson.ObjectID `bson:"user_id"                json:"user_id"`              // owning user
	GeolocationFallback string        `bson:"geolocation_fallback"   json:"geolocation_fallback"` // lat,lng (WiFi/cell)
	GPSLat              float64       `bson:"gps_lat"                json:"gps_lat"`              // degrees
	GPSLng              float64       `bson:"gps_lng"                json:"gps_lng"`              // degrees
	ValidatedAddress    string        `bson:"validated_address"      json:"validated_address"`    // text address
	Position            GeoJSONPoint  `bson:"position"               json:"position"`             // GeoJSON Point [lon, lat]
	CreatedAt           time.Time     `bson:"created_at"             json:"created_at"`
}
