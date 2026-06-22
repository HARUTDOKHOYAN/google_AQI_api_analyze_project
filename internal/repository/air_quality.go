package repository

import (
	"context"
	"fmt"

	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// AirQualityRepository persists air-quality observations.
type AirQualityRepository struct {
	coll *mongo.Collection
}

// NewAirQualityRepository builds a repository over the air_quality collection.
// The 2dsphere index on position is ensured at startup by db.EnsureIndexes.
func NewAirQualityRepository(db *mongo.Database) *AirQualityRepository {
	return &AirQualityRepository{coll: db.Collection("air_quality")}
}

// Save inserts an air-quality observation, assigning the generated ID back onto it.
func (r *AirQualityRepository) Save(ctx context.Context, a *model.AirQuality) error {
	res, err := r.coll.InsertOne(ctx, a)
	if err != nil {
		return fmt.Errorf("repository: save air quality: %w", err)
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		a.ID = id
	}
	return nil
}
