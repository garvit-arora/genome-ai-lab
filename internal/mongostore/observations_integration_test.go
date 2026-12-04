package mongostore

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// This test writes only when a separate TEST_MONGODB_URI is explicitly set.
// The generated database name is unique to the run and is dropped afterward.
func TestObservationTransactionAndFencingMongo(t *testing.T) {
	uri := os.Getenv("TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("TEST_MONGODB_URI unset; live MongoDB integration skipped")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	name := fmt.Sprintf("researchos_%d_test", time.Now().UnixNano())
	store, err := Open(ctx, uri, name)
	if err != nil {
		t.Fatal("test MongoDB unavailable")
	}
	defer store.Close(context.Background())
	defer func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if err := store.database.Drop(cleanupCtx); err != nil {
			t.Errorf("test database cleanup failed")
		}
	}()
	if err := store.EnsureObservationIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	observation := Observation{
		TenantID: "test-tenant", VersionID: "test-version", PublicationID: "test-publication",
		Title: "TEST FIXTURE — no scientific claim", CanonicalURL: "https://example.org/paper",
		SourceSlug: "test-source", SourceURL: "https://example.org/feed",
		ContentHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		ObservedAt:  "2026-12-03T00:00:00Z",
	}
	created, err := store.SaveObservation(ctx, observation)
	if err != nil || !created {
		t.Fatalf("first save: created=%t err=%v", created, err)
	}
	created, err = store.SaveObservation(ctx, observation)
	if err != nil || created {
		t.Fatalf("replay: created=%t err=%v", created, err)
	}
	observation.ContentHash = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if _, err := store.SaveObservation(ctx, observation); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("changed immutable version: %v", err)
	}
	count, err := store.database.Collection("graph_outbox").CountDocuments(ctx, bson.M{})
	if err != nil || count != 1 {
		t.Fatalf("outbox count=%d err=%v", count, err)
	}
	lease, err := store.LeaseNextObservation(ctx, time.Now().UTC(), time.Minute)
	if err != nil || lease.Fence != 1 {
		t.Fatalf("first lease=%+v err=%v", lease, err)
	}
	stale := lease
	stale.Fence = 0
	if err := store.CompleteObservation(ctx, stale); !errors.Is(err, ErrStaleLease) {
		t.Fatalf("stale lease completion: %v", err)
	}
	if err := store.CompleteObservation(ctx, lease); err != nil {
		t.Fatal(err)
	}
}
