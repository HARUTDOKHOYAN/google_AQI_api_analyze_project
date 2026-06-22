package service

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/aircase/api-service/internal/external/google"
	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// routeSource is the subset of the Google adapter the service depends on.
type routeSource interface {
	ComputeRoutes(ctx context.Context, originLat, originLon, destLat, destLon float64) (*google.RoutesResult, error)
	SpeedLimits(ctx context.Context, lat, lon float64) (*google.SpeedLimitsResult, error)
	SnapToRoads(ctx context.Context, lat, lon float64) (*google.SnapToRoadsResult, error)
}

// routeStore is the subset of the repository the service depends on.
type routeStore interface {
	Save(ctx context.Context, rt *model.Route) error
}

// RouteService fetches route data and persists it.
type RouteService struct {
	src   routeSource
	store routeStore
}

// NewRouteService builds a RouteService.
func NewRouteService(src routeSource, store routeStore) *RouteService {
	return &RouteService{src: src, store: store}
}

// Ingest computes routes from origin to destination, enriches them with Roads
// API speed-limit and proximity data, derives congestion and proximity metrics,
// stamps the origin position, persists the document, and returns it. The origin
// point is the primary route position. A failed Save fails the call.
func (s *RouteService) Ingest(ctx context.Context, userID bson.ObjectID, originLat, originLon, destLat, destLon float64) (*model.Route, error) {
	res, err := s.src.ComputeRoutes(ctx, originLat, originLon, destLat, destLon)
	if err != nil {
		return nil, err
	}

	doc := &model.Route{
		UserID:    userID,
		Position:  model.NewGeoJSONPoint(originLat, originLon),
		CreatedAt: time.Now().UTC(),
	}

	// Primary route is the first candidate; derive its metrics.
	if len(res.Routes) > 0 {
		primary := res.Routes[0]
		doc.RoutePolylines = primary.EncodedPolyline
		doc.Distance = primary.DistanceMeters
		doc.Duration = primary.DurationSecs
		// duration IS traffic-aware (routingPreference=TRAFFIC_AWARE).
		doc.DurationInTraffic = primary.DurationSecs
		doc.CongestionRatio = routeCongestionRatio(primary.DurationSecs, primary.StaticSecs)
	}

	// Alternatives: every route NOT labelled DEFAULT_ROUTE.
	// Eco route: the route labelled FUEL_EFFICIENT.
	for _, r := range res.Routes {
		if !routeHasLabel(r.Labels, "DEFAULT_ROUTE") {
			doc.AlternativeRoutes = append(doc.AlternativeRoutes, r.EncodedPolyline)
		}
		if routeHasLabel(r.Labels, "FUEL_EFFICIENT") {
			doc.EcoFriendlyRoute = r.EncodedPolyline
		}
	}

	// Roads API: posted speed limit at the origin.
	if speed, err := s.src.SpeedLimits(ctx, originLat, originLon); err == nil {
		doc.PostedSpeedLimit = int(speed.SpeedLimit)
	}

	// Roads API: road proximity = distance between origin and its snapped point.
	if snap, err := s.src.SnapToRoads(ctx, originLat, originLon); err == nil && snap.HasSnap {
		doc.RoadProximity = routeHaversineMeters(originLat, originLon, snap.SnappedLat, snap.SnappedLon)
	}

	// RoadClass left "" — TODO: derive via snapToRoads placeId → Places Details.
	// RouteExposureIntegral, RouteCleanScore left 0 — TODO: derived from Air Quality API.

	if err := s.store.Save(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// routeCongestionRatio returns duration ÷ staticDuration, guarding divide-by-zero.
func routeCongestionRatio(duration, static float64) float64 {
	if static <= 0 {
		return 0
	}
	return duration / static
}

// routeHasLabel reports whether labels contains target (case-insensitive).
func routeHasLabel(labels []string, target string) bool {
	for _, l := range labels {
		if strings.EqualFold(l, target) {
			return true
		}
	}
	return false
}

// routeHaversineMeters returns the great-circle distance in metres between two
// (lat, lon) points, used to derive road_proximity from the snapped coordinate.
func routeHaversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusM = 6371000.0
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	cc := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusM * cc
}
