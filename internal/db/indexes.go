package db

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// collectionIndex pairs a collection name with an index model to create.
type collectionIndex struct {
	collection string
	name       string
	index      mongo.IndexModel
}

// geo2dsphere returns an IndexModel that creates a 2dsphere index on the
// given field. 2dsphere indexes support GeoJSON Point queries and are
// idempotent — safe to call on every startup.
func geo2dsphere(field string) mongo.IndexModel {
	return mongo.IndexModel{
		Keys:    bson.D{{Key: field, Value: "2dsphere"}},
		Options: options.Index().SetName("geo_" + field),
	}
}

// userRecent returns an IndexModel for "a user's most recent records",
// keyed by user_id then created_at descending.
func userRecent() mongo.IndexModel {
	return mongo.IndexModel{
		Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}},
		Options: options.Index().SetName("user_recent"),
	}
}

// userGeo returns a compound index for "a user's records near a point",
// keyed by user_id then a 2dsphere on position.
func userGeo() mongo.IndexModel {
	return mongo.IndexModel{
		Keys:    bson.D{{Key: "user_id", Value: 1}, {Key: "position", Value: "2dsphere"}},
		Options: options.Index().SetName("user_geo_position"),
	}
}

// domainCollections lists the six collections that carry a position and an
// owning user_id.
var domainCollections = []string{
	"air_quality",
	"weather",
	"locations",
	"environmental_contexts",
	"routes",
	"forecasts",
}

// EnsureIndexes creates all collection-level indexes for the six domain
// collections. Each collection gets:
//   - a 2dsphere index on position (geospatial queries),
//   - a {user_id, created_at} index ("my most recent readings"), and
//   - a {user_id, position 2dsphere} index ("my readings near a point").
//
// The function is idempotent: calling it on every startup is safe because
// MongoDB silently skips creation when an equivalent index already exists.
// Any error from a single index creation aborts the whole call and is
// returned wrapped with context.
func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	var entries []collectionIndex
	for _, coll := range domainCollections {
		entries = append(entries,
			collectionIndex{collection: coll, name: "geo_position", index: geo2dsphere("position")},
			collectionIndex{collection: coll, name: "user_recent", index: userRecent()},
			collectionIndex{collection: coll, name: "user_geo_position", index: userGeo()},
		)
	}

	for _, e := range entries {
		if _, err := db.Collection(e.collection).Indexes().CreateOne(ctx, e.index); err != nil {
			return fmt.Errorf("db: ensure index %q on %s: %w", e.name, e.collection, err)
		}
	}

	return nil
}
