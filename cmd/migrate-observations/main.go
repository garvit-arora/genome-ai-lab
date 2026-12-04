// migrate-observations copies legacy discovery metadata into MongoDB.
// It is dry-run by default and never deletes source data.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ailab/researchos/internal/config"
	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/mongostore"
	"github.com/ailab/researchos/internal/store"
	"github.com/jackc/pgx/v5"
)

func main() {
	apply := flag.Bool("apply", false, "write validated observations to MongoDB")
	limit := flag.Int("limit", 5000, "maximum versions to scan (1..5000)")
	flag.Parse()
	if *limit < 1 || *limit > 5000 {
		fmt.Fprintln(os.Stderr, "limit must be between 1 and 5000")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *apply, *limit); err != nil {
		fmt.Fprintln(os.Stderr, "observation migration failed:", err)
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
		return fmt.Errorf("legacy discovery database unavailable")
	}
	defer pool.Close()
	tenantID, err := store.New(pool).LocalTenantID(ctx)
	if err != nil {
		return fmt.Errorf("legacy local tenant unavailable")
	}
	snapshot, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return fmt.Errorf("legacy snapshot unavailable")
	}
	defer snapshot.Rollback(context.Background())
	var total int64
	if err := snapshot.QueryRow(ctx, `select count(*) from publication_version v
        join publication p on p.id=v.publication_id where p.tenant_id=$1`, tenantID).Scan(&total); err != nil {
		return fmt.Errorf("legacy version count unavailable")
	}
	rows, err := snapshot.Query(ctx, `select v.id, p.id, v.title, p.canonical_url,
        s.slug, s.url, v.content_hash, v.retrieved_at
        from publication_version v
        join publication p on p.id=v.publication_id
        join source s on s.id=v.source_id and s.tenant_id=p.tenant_id
        where p.tenant_id=$1 order by v.retrieved_at, v.id limit $2`, tenantID, limit)
	if err != nil {
		return fmt.Errorf("legacy observations unavailable")
	}
	observations := make([]mongostore.Observation, 0, limit)
	for rows.Next() {
		var o mongostore.Observation
		var observed time.Time
		o.TenantID = tenantID
		if err := rows.Scan(&o.VersionID, &o.PublicationID, &o.Title,
			&o.CanonicalURL, &o.SourceSlug, &o.SourceURL, &o.ContentHash, &observed); err != nil {
			rows.Close()
			return fmt.Errorf("legacy observation scan failed")
		}
		o.ObservedAt = observed.UTC().Format(time.RFC3339)
		if err := o.Validate(); err != nil {
			rows.Close()
			return fmt.Errorf("legacy version %s failed validation: %w", o.VersionID, err)
		}
		observations = append(observations, o)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return fmt.Errorf("legacy observation scan failed")
	}
	if err := snapshot.Commit(ctx); err != nil {
		return fmt.Errorf("legacy snapshot commit failed")
	}
	fmt.Printf("legacy_versions=%d validated=%d limit=%d apply=%t\n", total, len(observations), limit, apply)
	if !apply {
		return nil
	}
	mongo, err := mongostore.Open(ctx, os.Getenv("MONGODB_URI"), mongoDatabase())
	if err != nil {
		return err
	}
	defer mongo.Close(context.Background())
	if err := mongo.EnsureObservationIndexes(ctx); err != nil {
		return fmt.Errorf("MongoDB index setup failed")
	}
	inserted := 0
	replayed := 0
	for _, o := range observations {
		created, err := mongo.SaveObservation(ctx, o)
		if err != nil {
			if errors.Is(err, mongostore.ErrVersionConflict) {
				return fmt.Errorf("MongoDB version conflict for legacy version %s", o.VersionID)
			}
			return fmt.Errorf("MongoDB write failed for legacy version %s", o.VersionID)
		}
		if created {
			inserted++
		} else {
			replayed++
		}
	}
	fmt.Printf("mongo_inserted=%d mongo_replayed=%d\n", inserted, replayed)
	return nil
}

func mongoDatabase() string {
	name := os.Getenv("MONGODB_DATABASE")
	if name == "" {
		return "researchos"
	}
	return name
}
