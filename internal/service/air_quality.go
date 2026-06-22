package service

import (
	"context"
	"time"

	"github.com/aircase/api-service/internal/external/google"
	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// airQualitySource is the subset of the Google adapter the service depends on.
type airQualitySource interface {
	FetchAirQuality(ctx context.Context, lat, lon float64) (*google.AirQualityResult, error)
}

// airQualityStore is the subset of the repository the service depends on.
type airQualityStore interface {
	Save(ctx context.Context, a *model.AirQuality) error
}

// AirQualityService fetches air-quality readings and persists them.
type AirQualityService struct {
	src   airQualitySource
	store airQualityStore
}

// NewAirQualityService builds an AirQualityService.
func NewAirQualityService(src airQualitySource, store airQualityStore) *AirQualityService {
	return &AirQualityService{src: src, store: store}
}

// Ingest fetches the current air quality at (lat, lon), maps it to a domain
// document stamped with the owning user and position, and persists it. A
// successful fetch is always written — the call fails if either step fails.
func (s *AirQualityService) Ingest(ctx context.Context, userID bson.ObjectID, lat, lon float64) (*model.AirQuality, error) {
	res, err := s.src.FetchAirQuality(ctx, lat, lon)
	if err != nil {
		return nil, err
	}

	doc := &model.AirQuality{
		UserID:       userID,
		UniversalAQI: res.UniversalAQI,
		LocalAQI:     res.LocalAQI,
		PM25:         res.PM25,
		PM10:         res.PM10,
		NO2:          res.NO2,
		AQCategory:   res.Category,
		Position:     model.NewGeoJSONPoint(lat, lon),
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.store.Save(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}
