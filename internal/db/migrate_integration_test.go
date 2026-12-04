package db_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/ingestion"
	"github.com/ailab/researchos/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestMigrateDisposablePostgres exercises the actual PostgreSQL migration.
// It creates and cleans up only a private schema in the configured test database.
func TestMigrateDisposablePostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; PostgreSQL integration test skipped")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL")
	}
	dbName := strings.ToLower(cfg.ConnConfig.Database)
	if !strings.HasSuffix(dbName, "_test") && dbName != "test" {
		t.Fatal("TEST_DATABASE_URL must name a test database")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping disposable database: %v", err)
	}
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	schema := "migration_test_" + hex.EncodeToString(nonce[:])
	if _, err := pool.Exec(ctx, `create schema `+schema); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		cleanupPool, err := pgxpool.NewWithConfig(cleanupCtx, cfg)
		if err != nil {
			t.Errorf("open cleanup pool: %v", err)
			return
		}
		defer cleanupPool.Close()
		if _, err := cleanupPool.Exec(cleanupCtx, `drop schema `+schema+` cascade`); err != nil {
			t.Errorf("remove test schema: %v", err)
		}
	})
	scoped := cfg.Copy()
	scoped.ConnConfig.RuntimeParams["search_path"] = schema
	scopedPool, err := pgxpool.NewWithConfig(ctx, scoped)
	if err != nil {
		t.Fatal(err)
	}
	defer scopedPool.Close()

	applied, err := db.Migrate(ctx, scopedPool)
	if err != nil {
		t.Fatalf("first migration: %v", err)
	}
	if len(applied) == 0 || applied[0] != "0001_init.sql" {
		t.Fatalf("first migration applied %v", applied)
	}
	applied, err = db.Migrate(ctx, scopedPool)
	if err != nil {
		t.Fatalf("second migration: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("migration is not idempotent; second run applied %v", applied)
	}

	for _, table := range []string{"tenant", "experiment_contract", "task", "run", "evidence", "budget_ledger", "event", "outbox"} {
		var exists bool
		if err := scopedPool.QueryRow(ctx, `select to_regclass($1) is not null`, schema+"."+table).Scan(&exists); err != nil {
			t.Fatalf("inspect table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("required table %s missing", table)
		}
	}

	var tenantID string
	if err := scopedPool.QueryRow(ctx, `insert into tenant(slug,name) values('migration-test','migration test') returning id`).Scan(&tenantID); err != nil {
		t.Fatalf("insert tenant: %v", err)
	}
	var seq int64
	if err := scopedPool.QueryRow(ctx, `insert into event(tenant_id,aggregate_type,aggregate_id,type,payload)
		values($1,'test',gen_random_uuid(),'Created','{}') returning seq`, tenantID).Scan(&seq); err != nil {
		t.Fatalf("insert audit event: %v", err)
	}
	_, err = scopedPool.Exec(ctx, `update event set type='Tampered' where seq=$1`, seq)
	var sqlErr *pgconn.PgError
	if !errors.As(err, &sqlErr) || sqlErr.Code != "P0001" || sqlErr.Message != "table event is append-only" {
		t.Fatalf("expected append-only trigger rejection, got %v", err)
	}

	t.Run("RSSPersistence", func(t *testing.T) {
		st := store.New(scopedPool)
		source, err := st.UpsertSource(ctx, tenantID, ingestion.Sources()[0])
		if err != nil {
			t.Fatal(err)
		}
		// Only the HTTP transport is a fixture. Store writes use PostgreSQL.
		const rss = `<rss><channel><item><title>Integration fixture</title><link>https://arxiv.org/abs/2401.12345v1</link></item></channel></rss>`
		for idx, body := range []string{rss, rss, strings.Replace(rss, "12345v1", "12345v2", 1), ""} {
			client := &http.Client{Transport: fixtureTransport(func(req *http.Request) (*http.Response, error) {
				status := http.StatusOK
				if body == "" {
					if req.Header.Get("If-None-Match") != `"feed"` {
						t.Fatal("stored validator missing")
					}
					status = http.StatusNotModified
				}
				header := make(http.Header)
				header.Set("ETag", `"feed"`)
				return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			if _, err := ingestion.Poll(ctx, st, client, source); err != nil {
				t.Fatalf("poll %d: %v", idx, err)
			}
			source, err = st.GetSource(ctx, tenantID, source.ID)
			if err != nil {
				t.Fatal(err)
			}
		}
		publications, err := st.ListPublications(ctx, tenantID, 50, 0)
		if err != nil || len(publications) != 1 || publications[0].CurrentVersion != 2 {
			t.Fatalf("publications = %+v, err = %v", publications, err)
		}
		if source.ETag != `"feed"` || source.LastSuccessAt == nil || source.ConsecutiveFailure != 0 {
			t.Fatal("successful polling did not update source health")
		}
		throttled := &http.Client{Transport: fixtureTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusTooManyRequests, Body: http.NoBody}, nil
		})}
		if _, err := ingestion.Poll(ctx, st, throttled, source); err == nil {
			t.Fatal("HTTP 429 should fail the poll")
		}
		source, err = st.GetSource(ctx, tenantID, source.ID)
		if err != nil {
			t.Fatal(err)
		}
		if source.ConsecutiveFailure != 1 || source.LastErrorAt == nil || source.ETag != `"feed"` ||
			!source.NextPollAt.After(source.LastErrorAt.Add(time.Duration(source.PollIntervalSecond-1)*time.Second)) {
			t.Fatalf("throttled source health = %+v", source)
		}
		for _, want := range []int64{2, 0} {
			count, err := st.QueueDiscoveryReview(ctx, tenantID)
			if err != nil || count != want {
				t.Fatalf("queued %d, want %d: %v", count, want, err)
			}
		}
		items, err := st.ListDiscoveryReview(ctx, tenantID)
		if err != nil || len(items) != 2 || items[0].VersionID == items[1].VersionID ||
			items[0].Action != "review_paper_methodology" || items[0].Source != source.Name {
			t.Fatalf("review items = %+v, error = %v", items, err)
		}
		other, _, err := st.EnsureTenant(ctx, "other-test-tenant", "Other test tenant", nil)
		if err != nil {
			t.Fatal(err)
		}
		otherItems, err := st.ListDiscoveryReview(ctx, other.ID)
		if err != nil || len(otherItems) != 0 {
			t.Fatalf("tenant isolation failed: %+v, %v", otherItems, err)
		}
	})
}

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
