package repository

import (
	"context"
	"fmt"

	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// WeatherRepository persists weather observations.
type WeatherRepository struct {
	coll *mongo.Collection
}

// NewWeatherRepository builds a repository over the weather collection.
// The 2dsphere index on position is ensured at startup by db.EnsureIndexes.
func NewWeatherRepository(db *mongo.Database) *WeatherRepository {
	return &WeatherRepository{coll: db.Collection("weather")}
}

// Save inserts a weather observation, assigning the generated ID back onto it.
func (r *WeatherRepository) Save(ctx context.Context, w *model.Weather) error {
	res, err := r.coll.InsertOne(ctx, w)
	if err != nil {
		return fmt.Errorf("repository: save weather: %w", err)
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		w.ID = id
	}
	return nil
}
