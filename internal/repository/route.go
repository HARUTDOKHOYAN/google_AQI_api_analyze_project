package repository

import (
	"context"
	"fmt"

	"github.com/aircase/api-service/internal/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// RouteRepository persists route records.
type RouteRepository struct {
	coll *mongo.Collection
}

// NewRouteRepository builds a repository over the routes collection.
// The 2dsphere index on position is ensured at startup by db.EnsureIndexes.
func NewRouteRepository(db *mongo.Database) *RouteRepository {
	return &RouteRepository{coll: db.Collection("routes")}
}

// Save inserts a route record, assigning the generated ID back onto it.
func (r *RouteRepository) Save(ctx context.Context, rt *model.Route) error {
	res, err := r.coll.InsertOne(ctx, rt)
	if err != nil {
		return fmt.Errorf("repository: save route: %w", err)
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		rt.ID = id
	}
	return nil
}
