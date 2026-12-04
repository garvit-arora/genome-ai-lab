package mongostore

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	ErrInvalidObservation = errors.New("invalid publication observation")
	ErrVersionConflict    = errors.New("publication version identity conflicts with stored content")
	ErrStaleLease         = errors.New("outbox lease is stale")
)

var contentHashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Observation is metadata from a source, never a verified scientific claim.
type Observation struct {
	TenantID      string `bson:"tenant_id" json:"tenant_id"`
	VersionID     string `bson:"version_id" json:"version_id"`
	PublicationID string `bson:"publication_id" json:"publication_id"`
	Title         string `bson:"title" json:"title"`
	CanonicalURL  string `bson:"canonical_url" json:"canonical_url"`
	SourceSlug    string `bson:"source_slug" json:"source_slug"`
	SourceURL     string `bson:"source_url" json:"source_url"`
	ContentHash   string `bson:"content_hash" json:"content_hash"`
	ObservedAt    string `bson:"observed_at" json:"observed_at"`
	PublishedAt   string `bson:"published_at,omitempty" json:"published_at,omitempty"`
	Status        string `bson:"status" json:"status"`
}

func (o Observation) Validate() error {
	if o.TenantID == "" || o.VersionID == "" || o.PublicationID == "" ||
		o.Title == "" || o.SourceSlug == "" || !contentHashPattern.MatchString(o.ContentHash) {
		return ErrInvalidObservation
	}
	for _, raw := range []string{o.CanonicalURL, o.SourceURL} {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
			return ErrInvalidObservation
		}
	}
	if _, err := time.Parse(time.RFC3339, o.ObservedAt); err != nil {
		return ErrInvalidObservation
	}
	if o.PublishedAt != "" {
		_, err := time.Parse(time.RFC3339, o.PublishedAt)
		if err != nil {
			return ErrInvalidObservation
		}
	}
	return nil
}

func observationKey(o Observation) string {
	return strconv.Itoa(len(o.TenantID)) + ":" + o.TenantID + o.VersionID
}

// EnsureObservationIndexes is a separate, explicit migration step. The unique
// _id index is created by MongoDB; these indexes support tenant reads and
// pending outbox scans.
func (s *Store) EnsureObservationIndexes(ctx context.Context) error {
	_, err := s.database.Collection("publication_observations").Indexes().CreateOne(ctx,
		mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "observed_at", Value: -1}}})
	if err != nil {
		return err
	}
	_, err = s.database.Collection("graph_outbox").Indexes().CreateOne(ctx,
		mongo.IndexModel{Keys: bson.D{{Key: "status", Value: 1}, {Key: "next_attempt_at", Value: 1}}})
	if err != nil {
		return err
	}
	_, err = s.database.Collection("discovery_review_queue").Indexes().CreateOne(ctx,
		mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "queued_at", Value: -1}, {Key: "_id", Value: -1}}})
	return err
}

func reviewAction(url string) string {
	if strings.HasPrefix(url, "https://arxiv.org/abs/") {
		return "review_paper_methodology"
	}
	return "triage_article"
}

// reviewRecord is an operational task derived from a real observed version.
// Its exact version ID is the idempotency key; it is not a scientific finding.
func reviewRecord(key string, o Observation, queuedAt time.Time) bson.M {
	return bson.M{
		"_id": key, "tenant_id": o.TenantID, "publication_id": o.PublicationID,
		"version_id": o.VersionID, "title": o.Title, "url": o.CanonicalURL,
		"source": o.SourceSlug, "action": reviewAction(o.CanonicalURL),
		"queued_at": queuedAt,
	}
}

// SaveObservation atomically inserts one immutable version and one pending
// graph event. A replay with identical content is a no-op. External graph
// delivery is intentionally at least once and outside this transaction.
func (s *Store) SaveObservation(ctx context.Context, observation Observation) (bool, error) {
	if err := observation.Validate(); err != nil {
		return false, err
	}
	observation.Status = "metadata_only"
	key := observationKey(observation)
	versions := s.database.Collection("publication_observations")
	outbox := s.database.Collection("graph_outbox")
	reviews := s.database.Collection("discovery_review_queue")
	session, err := s.client.StartSession()
	if err != nil {
		return false, err
	}
	defer session.EndSession(ctx)
	result, err := session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
		res, err := versions.UpdateOne(txCtx, bson.M{"_id": key},
			bson.M{"$setOnInsert": bson.M{
				"_id": key, "tenant_id": observation.TenantID,
				"version_id": observation.VersionID, "publication_id": observation.PublicationID,
				"title": observation.Title, "canonical_url": observation.CanonicalURL,
				"source_slug": observation.SourceSlug, "source_url": observation.SourceURL,
				"content_hash": observation.ContentHash, "observed_at": observation.ObservedAt,
				"published_at": observation.PublishedAt,
				"status":       observation.Status,
			}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return false, err
		}
		if res.UpsertedCount == 0 {
			var existing Observation
			if err := versions.FindOne(txCtx, bson.M{"_id": key}).Decode(&existing); err != nil {
				return false, err
			}
			if existing.ContentHash != observation.ContentHash ||
				existing.PublicationID != observation.PublicationID ||
				existing.SourceSlug != observation.SourceSlug ||
				existing.SourceURL != observation.SourceURL ||
				existing.CanonicalURL != observation.CanonicalURL ||
				existing.Title != observation.Title || existing.PublishedAt != observation.PublishedAt ||
				existing.ObservedAt != observation.ObservedAt {
				return false, ErrVersionConflict
			}
			return false, nil
		}
		_, err = outbox.InsertOne(txCtx, bson.M{
			"_id": key, "tenant_id": observation.TenantID, "version_id": observation.VersionID,
			"status": "pending", "attempts": 0, "fence": int64(0),
			"next_attempt_at": time.Now().UTC(), "created_at": time.Now().UTC(),
		})
		if err != nil {
			return false, err
		}
		if _, err := reviews.InsertOne(txCtx, reviewRecord(key, observation, time.Now().UTC())); err != nil {
			return false, err
		}
		return true, nil
	})
	if err != nil {
		return false, err
	}
	inserted, ok := result.(bool)
	if !ok {
		return false, fmt.Errorf("unexpected transaction result")
	}
	return inserted, nil
}

// OutboxLease is a fenced claim on one projection event.
type OutboxLease struct {
	Key       string `bson:"_id"`
	TenantID  string `bson:"tenant_id"`
	VersionID string `bson:"version_id"`
	Fence     int64  `bson:"fence"`
	Attempts  int    `bson:"attempts"`
}

func (s *Store) LeaseNextObservation(ctx context.Context, now time.Time, ttl time.Duration) (OutboxLease, error) {
	if ttl <= 0 {
		return OutboxLease{}, errors.New("lease duration must be positive")
	}
	outbox := s.database.Collection("graph_outbox")
	if _, err := outbox.UpdateMany(ctx,
		bson.M{"status": "leased", "lease_until": bson.M{"$lte": now}, "attempts": bson.M{"$gte": 8}},
		bson.M{"$set": bson.M{"status": "dead", "dead_at": now}}); err != nil {
		return OutboxLease{}, err
	}
	filter := bson.M{"attempts": bson.M{"$lt": 8}, "$or": bson.A{
		bson.M{"status": "pending", "next_attempt_at": bson.M{"$lte": now}},
		bson.M{"status": "leased", "lease_until": bson.M{"$lte": now}},
	}}
	update := bson.M{"$set": bson.M{"status": "leased", "lease_until": now.Add(ttl)},
		"$inc": bson.M{"fence": int64(1), "attempts": 1}}
	var lease OutboxLease
	err := outbox.FindOneAndUpdate(ctx, filter, update,
		options.FindOneAndUpdate().SetSort(bson.D{{Key: "next_attempt_at", Value: 1}}).
			SetReturnDocument(options.After)).Decode(&lease)
	return lease, err
}

func (s *Store) ObservationForLease(ctx context.Context, lease OutboxLease) (Observation, error) {
	var observation Observation
	err := s.database.Collection("publication_observations").FindOne(ctx,
		bson.M{"_id": lease.Key, "tenant_id": lease.TenantID}).Decode(&observation)
	return observation, err
}

func (s *Store) CompleteObservation(ctx context.Context, lease OutboxLease) error {
	res, err := s.database.Collection("graph_outbox").UpdateOne(ctx,
		bson.M{"_id": lease.Key, "status": "leased", "fence": lease.Fence},
		bson.M{"$set": bson.M{"status": "delivered", "delivered_at": time.Now().UTC()},
			"$unset": bson.M{"lease_until": ""}})
	if err != nil {
		return err
	}
	if res.MatchedCount != 1 {
		return ErrStaleLease
	}
	return nil
}

func (s *Store) RetryObservation(ctx context.Context, lease OutboxLease, next time.Time) error {
	update := bson.M{"status": "pending", "next_attempt_at": next}
	if lease.Attempts >= 8 {
		update = bson.M{"status": "dead", "dead_at": time.Now().UTC()}
	}
	res, err := s.database.Collection("graph_outbox").UpdateOne(ctx,
		bson.M{"_id": lease.Key, "status": "leased", "fence": lease.Fence},
		bson.M{"$set": update,
			"$unset": bson.M{"lease_until": ""}})
	if err != nil {
		return err
	}
	if res.MatchedCount != 1 {
		return ErrStaleLease
	}
	return nil
}
