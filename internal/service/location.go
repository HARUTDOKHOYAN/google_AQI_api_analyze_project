package service

import (
	"context"
	"strconv"
	"time"

	"github.com/aircase/api-service/internal/external/google"
	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// locationSource is the subset of the Google adapter the service depends on.
type locationSource interface {
	ValidateAddress(ctx context.Context, addressLines []string) (*google.AddressValidationResult, error)
	Geolocate(ctx context.Context) (*google.GeolocationResult, error)
}

// locationStore is the subset of the repository the service depends on.
type locationStore interface {
	Save(ctx context.Context, l *model.Location) error
}

// LocationService validates addresses, resolves a position, and persists the record.
type LocationService struct {
	src   locationSource
	store locationStore
}

// NewLocationService builds a LocationService.
func NewLocationService(src locationSource, store locationStore) *LocationService {
	return &LocationService{src: src, store: store}
}

// Ingest validates the given address, resolves its position, maps the result to a
// domain document stamped with the creation time, and persists it.
//
// Position is resolved in priority order: the address geocode when present; else
// the device-provided GPS coordinates (gpsLat, gpsLon) when non-zero; else an
// IP-based Geolocation fallback (which also fills GeolocationFallback). The
// device coordinates are passed through to GPSLat/GPSLng unchanged. A successful
// validation is always written — the call fails if either step fails.
func (s *LocationService) Ingest(ctx context.Context, userID bson.ObjectID, addressLines []string, gpsLat, gpsLon float64) (*model.Location, error) {
	res, err := s.src.ValidateAddress(ctx, addressLines)
	if err != nil {
		return nil, err
	}

	doc := &model.Location{
		UserID:           userID,
		ValidatedAddress: res.FormattedAddress,
		GPSLat:           gpsLat,
		GPSLng:           gpsLon,
		CreatedAt:        time.Now().UTC(),
	}

	switch {
	case res.HasGeocode:
		doc.Position = model.NewGeoJSONPoint(res.Lat, res.Lng)
	case gpsLat != 0 || gpsLon != 0:
		doc.Position = model.NewGeoJSONPoint(gpsLat, gpsLon)
	default:
		geo, err := s.src.Geolocate(ctx)
		if err != nil {
			return nil, err
		}
		doc.Position = model.NewGeoJSONPoint(geo.Lat, geo.Lng)
		doc.GeolocationFallback = locFmtLatLng(geo.Lat, geo.Lng)
	}

	if err := s.store.Save(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// locFmtLatLng renders an estimated position as the "lat,lng" string stored in
// the geolocation_fallback field, matching the plain-decimal format used by the
// google adapter's ftoa helper.
func locFmtLatLng(lat, lng float64) string {
	return strconv.FormatFloat(lat, 'f', -1, 64) + "," + strconv.FormatFloat(lng, 'f', -1, 64)
}
