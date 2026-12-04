// Command ingest imports due RSS feeds for the local development tenant.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ailab/researchos/internal/config"
	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/ingestion"
	"github.com/ailab/researchos/internal/store"
)

func main() {
	list := flag.Bool("list", false, "read persisted sources and the 50 most recently observed publications")
	daily := flag.Bool("daily", false, "migrate, poll due sources, and queue review work")
	review := flag.Bool("review", false, "read the 50 most recently queued publication versions")
	register := flag.Bool("register", false, "register approved sources without fetching them")
	loop := flag.Bool("loop", false, "run a discovery/review cycle every five minutes while this process is alive")
	flag.Parse()
	if (*list && (*daily || *review || *loop || *register)) || (*daily && (*review || *loop || *register)) || (*review && (*loop || *register)) || (*loop && *register) {
		fmt.Fprintln(os.Stderr, "-daily, -loop, -list, -review, and -register are mutually exclusive")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *loop {
		for {
			if err := run(ctx, false, true, false, false); err != nil && ctx.Err() == nil {
				fmt.Fprintln(os.Stderr, "discovery cycle failed:", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Minute):
			}
		}
	}
	if err := run(ctx, *list, *daily, *review, *register); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, list, daily, review, register bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL, 4)
	if err != nil {
		return fmt.Errorf("authoritative store unavailable")
	}
	defer pool.Close()
	st := store.New(pool)
	encoder := json.NewEncoder(os.Stdout)
	if daily || register {
		if _, err := db.Migrate(ctx, pool); err != nil {
			return fmt.Errorf("prepare daily discovery schema: %w", err)
		}
	}
	if list || review {
		tenantID, err := st.LocalTenantID(ctx)
		if err != nil {
			return fmt.Errorf("local discovery tenant unavailable")
		}
		if review {
			items, err := st.ListDiscoveryReview(ctx, tenantID)
			if err != nil {
				return err
			}
			return encoder.Encode(items)
		}
		sources, err := st.ListSources(ctx, tenantID)
		if err != nil {
			return err
		}
		publications, err := st.ListPublications(ctx, tenantID, 50, 0)
		if err != nil {
			return err
		}
		return encoder.Encode(map[string]any{"sources": sources, "publications": publications})
	}

	// A process-wide database transaction holds the poll lock while ordinary
	// store operations commit through separate connections. Crash releases it.
	guard, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer guard.Rollback(context.WithoutCancel(ctx))
	var locked bool
	if err := guard.QueryRow(ctx, `select pg_try_advisory_xact_lock(724002)`).Scan(&locked); err != nil {
		return err
	}
	if !locked {
		return fmt.Errorf("local discovery poll already running")
	}
	tenant, _, err := st.EnsureTenant(ctx, "local", "Local Research Lab", nil)
	if err != nil {
		return err
	}
	for _, src := range ingestion.Sources() {
		if _, err := pool.Exec(ctx, `insert into source(tenant_id,slug,name,organization,kind,url,enabled,parser_version,poll_interval_seconds)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9) on conflict (tenant_id,slug) do nothing`,
			tenant.ID, src.Slug, src.Name, src.Organization, src.Kind, src.URL, src.Enabled, src.ParserVersion, src.PollIntervalSecond); err != nil {
			return err
		}
	}
	if register {
		return encoder.Encode(map[string]any{"registered_sources": len(ingestion.Sources()), "fetched": false})
	}
	sources, err := st.DueSources(ctx, tenant.ID, 50)
	if err != nil {
		return err
	}
	client := ingestion.NewClient()
	defer client.CloseIdleConnections()
	var failures []error
	for _, src := range sources {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		pollCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		count, err := ingestion.Poll(pollCtx, st, client, src)
		cancel()
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", src.Slug, err))
		}
		if err := encoder.Encode(map[string]any{"source": src.Slug, "processed_items": count, "failed": err != nil}); err != nil {
			return err
		}
	}
	if daily {
		count, err := st.QueueDiscoveryReview(ctx, tenant.ID)
		if err != nil {
			failures = append(failures, fmt.Errorf("queue discovery reviews: %w", err))
		} else if err := encoder.Encode(map[string]int64{"reviews_queued": count}); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
