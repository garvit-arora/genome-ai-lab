// project-graph delivers one fenced Mongo outbox event to the local Relate API.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/graphprojection"
	"github.com/ailab/researchos/internal/mongostore"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func main() {
	max := flag.Int("max", 1, "maximum publication observations to project in this run (1..50)")
	flag.Parse()
	if *max < 1 || *max > 50 {
		fmt.Fprintln(os.Stderr, "graph projection batch limit outside bounds")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := run(ctx, *max); err != nil {
		fmt.Fprintln(os.Stderr, "graph projection failed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, max int) error {
	client, err := graphprojection.NewClient(os.Getenv("GRAPH_URL"), os.Getenv("GRAPH_WRITE_TOKEN"))
	if err != nil {
		return err
	}
	dbName := os.Getenv("MONGODB_DATABASE")
	if dbName == "" {
		dbName = "researchos"
	}
	store, err := mongostore.Open(ctx, os.Getenv("MONGODB_URI"), dbName)
	if err != nil {
		return err
	}
	defer store.Close(context.Background())
	count := 0
	for count < max {
		projected, err := projectOne(ctx, store, client)
		if err != nil {
			return err
		}
		if !projected {
			break
		}
		count++
	}
	fmt.Printf("projected %d publication observations to Relate\n", count)
	return nil
}

func projectOne(ctx context.Context, store *mongostore.Store, client *graphprojection.Client) (bool, error) {
	lease, err := store.LeaseNextObservation(ctx, time.Now().UTC(), 30*time.Second)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, errors.New("outbox lease unavailable")
	}
	observation, err := store.ObservationForLease(ctx, lease)
	if err != nil {
		return false, errors.New("leased observation unavailable")
	}
	if err := client.Project(ctx, observation); err != nil {
		next := time.Now().UTC().Add(graphprojection.RetryDelay(lease.Attempts))
		if retryErr := store.RetryObservation(ctx, lease, next); retryErr != nil {
			return false, errors.New("graph delivery and retry update failed")
		}
		return false, err
	}
	if err := store.CompleteObservation(ctx, lease); err != nil {
		return false, err
	}
	return true, nil
}
