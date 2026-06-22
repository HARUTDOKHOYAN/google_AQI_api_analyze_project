// Package model holds the persisted domain documents.
package model

// GeoJSONPoint is a GeoJSON Point embedded in every collection that carries a
// geographic position. MongoDB's 2dsphere index requires this shape.
//
// Coordinates are stored as [longitude, latitude] — GeoJSON order (RFC 7946).
// The Type field must always be "Point" and is set by NewGeoJSONPoint.
type GeoJSONPoint struct {
	Type        string     `bson:"type"        json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"` // [lon, lat]
}

// NewGeoJSONPoint constructs a GeoJSONPoint from a (lat, lon) pair.
// The coordinates are stored in GeoJSON order: [lon, lat].
func NewGeoJSONPoint(lat, lon float64) GeoJSONPoint {
	return GeoJSONPoint{
		Type:        "Point",
		Coordinates: [2]float64{lon, lat},
	}
}

// Lat returns the latitude component of the point.
func (p GeoJSONPoint) Lat() float64 { return p.Coordinates[1] }

// Lon returns the longitude component of the point.
func (p GeoJSONPoint) Lon() float64 { return p.Coordinates[0] }
