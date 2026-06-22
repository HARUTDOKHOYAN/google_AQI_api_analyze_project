package repository

import (
	"context"
	"fmt"

	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// LocationRepository persists location-and-terrain records.
type LocationRepository struct {
	coll *mongo.Collection
}

// NewLocationRepository builds a repository over the locations collection.
// The 2dsphere index on position is ensured at startup by db.EnsureIndexes.
func NewLocationRepository(db *mongo.Database) *LocationRepository {
	return &LocationRepository{coll: db.Collection("locations")}
}

// Save inserts a location record, assigning the generated ID back onto it.
func (r *LocationRepository) Save(ctx context.Context, l *model.Location) error {
	res, err := r.coll.InsertOne(ctx, l)
	if err != nil {
		return fmt.Errorf("repository: save location: %w", err)
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		l.ID = id
	}
	return nil
}
