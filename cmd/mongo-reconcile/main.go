// mongo-reconcile compares legacy version counts with target MongoDB observations.
// It only reads data and never prints connection strings.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/config"
	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/mongostore"
	"github.com/ailab/researchos/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "catalog reconciliation failed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	legacy, err := db.Open(ctx, cfg.DatabaseURL, 2)
	if err != nil {
		return fmt.Errorf("legacy catalog unavailable")
	}
	defer legacy.Close()
	tenant, err := store.New(legacy).LocalTenantID(ctx)
	if err != nil {
		return fmt.Errorf("legacy tenant unavailable")
	}
	var versions int64
	if err := legacy.QueryRow(ctx, `select count(*) from publication_version v join publication p on p.id=v.publication_id where p.tenant_id=$1`, tenant).Scan(&versions); err != nil {
		return fmt.Errorf("legacy count unavailable")
	}
	name := os.Getenv("MONGODB_DATABASE")
	if name == "" {
		name = "researchos"
	}
	target, err := mongostore.Open(ctx, os.Getenv("MONGODB_URI"), name)
	if err != nil {
		return err
	}
	defer target.Close(context.Background())
	filter := bson.M{"tenant_id": tenant}
	observations, err := target.Database().Collection("publication_observations").CountDocuments(ctx, filter)
	if err != nil {
		return fmt.Errorf("Mongo observation count unavailable")
	}
	outbox, err := target.Database().Collection("graph_outbox").CountDocuments(ctx, filter)
	if err != nil {
		return fmt.Errorf("Mongo outbox count unavailable")
	}
	pending, err := target.Database().Collection("graph_outbox").CountDocuments(ctx, bson.M{"tenant_id": tenant, "status": "pending"})
	if err != nil {
		return fmt.Errorf("Mongo pending count unavailable")
	}
	fmt.Printf("legacy_versions=%d mongo_observations=%d graph_outbox=%d pending_projection=%d\n", versions, observations, outbox, pending)
	if observations != versions || outbox != versions {
		return fmt.Errorf("catalog counts do not match")
	}
	return nil
}
