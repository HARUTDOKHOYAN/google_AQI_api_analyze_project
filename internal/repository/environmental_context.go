package repository

import (
	"context"
	"fmt"

	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// EnvironmentalContextRepository persists environmental-context snapshots.
type EnvironmentalContextRepository struct {
	coll *mongo.Collection
}

// NewEnvironmentalContextRepository builds a repository over the
// environmental_contexts collection. The 2dsphere index on position is ensured
// at startup by db.EnsureIndexes.
func NewEnvironmentalContextRepository(db *mongo.Database) *EnvironmentalContextRepository {
	return &EnvironmentalContextRepository{coll: db.Collection("environmental_contexts")}
}

// Save inserts an environmental-context snapshot, assigning the generated ID
// back onto it.
func (r *EnvironmentalContextRepository) Save(ctx context.Context, e *model.EnvironmentalContext) error {
	res, err := r.coll.InsertOne(ctx, e)
	if err != nil {
		return fmt.Errorf("repository: save environmental context: %w", err)
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		e.ID = id
	}
	return nil
}
