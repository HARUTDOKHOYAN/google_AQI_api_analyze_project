package service

import (
	"context"
	"strings"
	"time"

	"github.com/aircase/api-service/internal/external/google"
	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// weatherSource is the subset of the Google adapter the service depends on.
type weatherSource interface {
	FetchWeather(ctx context.Context, lat, lon float64) (*google.WeatherResult, error)
}

// weatherStore is the subset of the repository the service depends on.
type weatherStore interface {
	Save(ctx context.Context, w *model.Weather) error
}

// WeatherService fetches weather readings and persists them.
type WeatherService struct {
	src   weatherSource
	store weatherStore
}

// NewWeatherService builds a WeatherService.
func NewWeatherService(src weatherSource, store weatherStore) *WeatherService {
	return &WeatherService{src: src, store: store}
}

// Ingest fetches the current weather at (lat, lon), converts units, derives the
// rain-scrub flag, persists the document stamped with the owning user, and
// returns it.
func (s *WeatherService) Ingest(ctx context.Context, userID bson.ObjectID, lat, lon float64) (*model.Weather, error) {
	res, err := s.src.FetchWeather(ctx, lat, lon)
	if err != nil {
		return nil, err
	}

	doc := &model.Weather{
		UserID:        userID,
		Humidity:      res.Humidity,
		WindSpeed:     kphToMS(res.WindSpeedKPH),
		WindDirection: res.WindDirectionDeg,
		WindGust:      kphToMS(res.WindGustKPH),
		RainScrubFlag: isRainScrubbing(res),
		Position:      model.NewGeoJSONPoint(lat, lon),
		CreatedAt:     time.Now().UTC(),
	}

	if err := s.store.Save(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// kphToMS converts kilometres per hour to metres per second.
func kphToMS(kph float64) float64 { return kph / 3.6 }

// isRainScrubbing reports whether measurable rain (not snow) is occurring or
// expected, signalling that precipitation is scavenging airborne particulates.
func isRainScrubbing(r *google.WeatherResult) bool {
	if r.PrecipQPF <= 0 {
		return false
	}
	return strings.Contains(strings.ToUpper(r.PrecipType), "RAIN")
}
