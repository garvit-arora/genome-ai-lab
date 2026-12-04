// backfill-release-dates copies known publisher dates from the legacy catalog
// into a separate immutable Mongo provenance collection. It never rewrites an
// existing publication observation and is dry-run by default.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/config"
	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/mongostore"
	"github.com/ailab/researchos/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	apply := flag.Bool("apply", false, "write dated publication records")
	limit := flag.Int("limit", 5000, "maximum records (1..5000)")
	flag.Parse()
	if *limit < 1 || *limit > 5000 {
		fmt.Fprintln(os.Stderr, "limit outside bounds")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := run(ctx, *apply, *limit); err != nil {
		fmt.Fprintln(os.Stderr, "release date backfill failed")
		os.Exit(1)
	}
}

func run(ctx context.Context, apply bool, limit int) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	tenant, err := store.New(pool).LocalTenantID(ctx)
	if err != nil {
		return err
	}
	rows, err := pool.Query(ctx, `select id, published_at from publication where tenant_id=$1 and kind='paper' and published_at is not null order by id limit $2`, tenant, limit)
	if err != nil {
		return err
	}
	type dated struct {
		ID        string
		Published time.Time
	}
	items := make([]dated, 0, limit)
	for rows.Next() {
		var item dated
		if err := rows.Scan(&item.ID, &item.Published); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if !apply {
		fmt.Printf("dated_legacy_papers=%d apply=false\n", len(items))
		return nil
	}
	name := os.Getenv("MONGODB_DATABASE")
	if name == "" {
		name = "researchos"
	}
	mongoStore, err := mongostore.Open(ctx, os.Getenv("MONGODB_URI"), name)
	if err != nil {
		return err
	}
	defer mongoStore.Close(context.Background())
	collection := mongoStore.Database().Collection("publication_release_dates")
	inserted, replayed := 0, 0
	for _, item := range items {
		key := tenant + ":" + item.ID
		published := item.Published.UTC().Format(time.RFC3339)
		filter := bson.M{"_id": key}
		res, err := collection.UpdateOne(ctx, filter, bson.M{"$setOnInsert": bson.M{
			"_id": key, "tenant_id": tenant, "publication_id": item.ID,
			"published_at": published, "provenance": "legacy_postgresql_publication",
		}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return err
		}
		if res.UpsertedCount == 1 {
			inserted++
			continue
		}
		var existing struct {
			PublishedAt string `bson:"published_at"`
		}
		if err := collection.FindOne(ctx, filter).Decode(&existing); err != nil || existing.PublishedAt != published {
			return fmt.Errorf("release date identity conflict")
		}
		replayed++
	}
	fmt.Printf("dated_legacy_papers=%d inserted=%d replayed=%d\n", len(items), inserted, replayed)
	return nil
}
