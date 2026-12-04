package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/mongostore"
)

func main() {
	apply := flag.Bool("apply", false, "insert missing review tasks")
	limit := flag.Int("limit", 10000, "maximum missing observations per pass")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	uri, tenant := os.Getenv("MONGODB_URI"), os.Getenv("RESEARCH_TENANT_ID")
	if uri == "" || tenant == "" {
		fmt.Fprintln(os.Stderr, "Mongo review backfill configuration incomplete")
		os.Exit(2)
	}
	database := os.Getenv("MONGODB_DATABASE")
	if database == "" {
		database = "researchos"
	}
	store, err := mongostore.Open(ctx, uri, database)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Mongo unavailable")
		os.Exit(1)
	}
	defer store.Close(context.Background())
	missing, inserted, err := store.ReviewBackfill(ctx, tenant, *limit, *apply)
	if err != nil {
		fmt.Fprintln(os.Stderr, "review backfill unavailable")
		os.Exit(1)
	}
	fmt.Printf("missing_in_batch=%d inserted=%d apply=%t\n", missing, inserted, *apply)
}
