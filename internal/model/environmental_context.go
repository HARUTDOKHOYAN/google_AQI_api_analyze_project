package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// EnvironmentalContext is a single environmental-context snapshot stored in
// the environmental_contexts collection. It captures counts of nearby land-use
// features and proximity metrics used to score pollution exposure.
type EnvironmentalContext struct {
	ID                       bson.ObjectID `bson:"_id,omitempty"                  json:"id"`
	UserID                   bson.ObjectID `bson:"user_id"                        json:"user_id"`                    // owning user
	ParksNearby              int           `bson:"parks_nearby"                   json:"parks_nearby"`               // count
	ForestFeatures           int           `bson:"forest_features"                json:"forest_features"`            // count
	WaterBodies              int           `bson:"water_bodies"                   json:"water_bodies"`               // count
	IndustrialSites          int           `bson:"industrial_sites"               json:"industrial_sites"`           // count
	GasStations              int           `bson:"gas_stations"                   json:"gas_stations"`               // count
	ConstructionSites        int           `bson:"construction_sites"             json:"construction_sites"`         // count
	MajorRoadPOIs            int           `bson:"major_road_pois"                json:"major_road_pois"`            // count
	POIDensity               float64       `bson:"poi_density"                    json:"poi_density"`                // count/radius
	CommercialDensity        float64       `bson:"commercial_density"             json:"commercial_density"`         // count/radius
	StreetViewContext        string        `bson:"street_view_context"            json:"street_view_context"`        // visual tags
	GreenZoneProximity       float64       `bson:"green_zone_proximity"           json:"green_zone_proximity"`       // meters
	PollutionSourceProximity float64       `bson:"pollution_source_proximity"     json:"pollution_source_proximity"` // meters
	GreenToGreyRatio         float64       `bson:"green_to_grey_ratio"            json:"green_to_grey_ratio"`        // ratio (0–1)
	Position                 GeoJSONPoint  `bson:"position"                       json:"position"`                   // GeoJSON Point [lon, lat]
	CreatedAt                time.Time     `bson:"created_at"                     json:"created_at"`
}
