package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Route is a single route record stored in the routes collection.
// RoutePolylines and EcoFriendlyRoute are Google-encoded polyline strings.
// AlternativeRoutes holds the encoded polylines for each alternative path.
// RouteExposureIntegral is the product of air-quality index and travel time
// (AQ × time). RouteCleanScore is a normalised 0–100 cleanliness rating.
type Route struct {
	ID                    bson.ObjectID `bson:"_id,omitempty"           json:"id"`
	UserID                bson.ObjectID `bson:"user_id"                 json:"user_id"`                 // owning user
	RoutePolylines        string        `bson:"route_polylines"         json:"route_polylines"`         // encoded polyline
	Distance              float64       `bson:"distance"                json:"distance"`                // meters
	Duration              float64       `bson:"duration"                json:"duration"`                // seconds
	DurationInTraffic     float64       `bson:"duration_in_traffic"     json:"duration_in_traffic"`     // seconds
	CongestionRatio       float64       `bson:"congestion_ratio"        json:"congestion_ratio"`        // ratio
	AlternativeRoutes     []string      `bson:"alternative_routes"      json:"alternative_routes"`      // encoded polyline list
	EcoFriendlyRoute      string        `bson:"eco_friendly_route"      json:"eco_friendly_route"`      // encoded polyline
	RoadClass             string        `bson:"road_class"              json:"road_class"`              // classification
	PostedSpeedLimit      int           `bson:"posted_speed_limit"      json:"posted_speed_limit"`      // km/h
	RoadProximity         float64       `bson:"road_proximity"          json:"road_proximity"`          // meters
	RouteExposureIntegral float64       `bson:"route_exposure_integral" json:"route_exposure_integral"` // AQ × time
	RouteCleanScore       float64       `bson:"route_clean_score"       json:"route_clean_score"`       // score (0–100)
	Position              GeoJSONPoint  `bson:"position"                json:"position"`                // GeoJSON Point [lon, lat]
	CreatedAt             time.Time     `bson:"created_at"              json:"created_at"`
}
