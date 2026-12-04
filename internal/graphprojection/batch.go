package graphprojection

import (
	"context"
	"errors"
	"time"

	"github.com/ailab/researchos/internal/mongostore"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// ProjectBatch drains a bounded portion of the durable Mongo outbox. Each
// event is fenced, so another backend process may safely run this concurrently.
func ProjectBatch(ctx context.Context, store *mongostore.Store, client *Client, max int) (int, error) {
	if max < 1 || max > 50 {
		return 0, errors.New("graph projection batch outside bounds")
	}
	count := 0
	for count < max {
		lease, err := store.LeaseNextObservation(ctx, time.Now().UTC(), 30*time.Second)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return count, nil
		}
		if err != nil {
			return count, errors.New("outbox lease unavailable")
		}
		observation, err := store.ObservationForLease(ctx, lease)
		if err != nil {
			return count, errors.New("leased observation unavailable")
		}
		if err := client.Project(ctx, observation); err != nil {
			next := time.Now().UTC().Add(RetryDelay(lease.Attempts))
			if retryErr := store.RetryObservation(ctx, lease, next); retryErr != nil {
				return count, errors.New("graph delivery and retry update failed")
			}
			return count, err
		}
		if err := store.CompleteObservation(ctx, lease); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
