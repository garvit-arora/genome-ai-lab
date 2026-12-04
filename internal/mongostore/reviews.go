package mongostore

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// ReviewBackfill identifies observations without a matching review task and,
// only when apply is true, inserts idempotent tasks. It never changes observed
// source data or claims that a scientific review has occurred.
func (s *Store) ReviewBackfill(ctx context.Context, tenant string, limit int, apply bool) (int, int, error) {
	if tenant == "" || limit < 1 || limit > 10000 {
		return 0, 0, errors.New("invalid review backfill bounds")
	}
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "tenant_id", Value: tenant}}}},
		{{Key: "$lookup", Value: bson.D{{Key: "from", Value: "discovery_review_queue"}, {Key: "localField", Value: "_id"}, {Key: "foreignField", Value: "_id"}, {Key: "as", Value: "existing"}}}},
		{{Key: "$match", Value: bson.D{{Key: "existing", Value: bson.D{{Key: "$size", Value: 0}}}}}},
		{{Key: "$limit", Value: limit}},
		{{Key: "$project", Value: bson.D{{Key: "existing", Value: 0}}}},
	}
	cursor, err := s.database.Collection("publication_observations").Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, errors.New("review backfill read unavailable")
	}
	defer cursor.Close(ctx)
	missing, inserted := 0, 0
	models := make([]mongo.WriteModel, 0, 200)
	flush := func() error {
		if len(models) == 0 {
			return nil
		}
		result, err := s.database.Collection("discovery_review_queue").BulkWrite(ctx, models)
		if err != nil {
			return errors.New("review backfill write unavailable")
		}
		inserted += int(result.UpsertedCount)
		models = models[:0]
		return nil
	}
	for cursor.Next(ctx) {
		var record struct {
			ID          string `bson:"_id"`
			Observation `bson:",inline"`
		}
		if err := cursor.Decode(&record); err != nil {
			return missing, inserted, errors.New("review backfill decode unavailable")
		}
		missing++
		if !apply {
			continue
		}
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": record.ID}).
			SetUpdate(bson.M{"$setOnInsert": reviewRecord(record.ID, record.Observation, time.Now().UTC())}).
			SetUpsert(true))
		if len(models) == cap(models) {
			if err := flush(); err != nil {
				return missing, inserted, err
			}
		}
	}
	if cursor.Err() != nil {
		return missing, inserted, errors.New("review backfill cursor unavailable")
	}
	if err := flush(); err != nil {
		return missing, inserted, err
	}
	return missing, inserted, nil
}
