// Package discoverymongo performs bounded, lease-fenced RSS discovery in MongoDB.
// Feed metadata is untrusted observation data, not a scientific finding.
package discoverymongo

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ailab/researchos/internal/ingestion"
	"github.com/ailab/researchos/internal/mongostore"
	"github.com/ailab/researchos/internal/store"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const maxItemsPerFeed = 2000
const leaseTTL = 20 * time.Minute

type Poller struct {
	Store    *mongostore.Store
	TenantID string
	Client   *http.Client
	Now      func() time.Time
}

type CycleResult struct {
	Sources   int `json:"sources_attempted"`
	Processed int `json:"items_processed"`
	Inserted  int `json:"observations_inserted"`
	Failures  int `json:"source_failures"`
}

type sourceRecord struct {
	ID                  string `bson:"_id"`
	Slug                string `bson:"slug"`
	URL                 string `bson:"url"`
	Kind                string `bson:"kind"`
	ETag                string `bson:"etag"`
	LastModified        string `bson:"last_modified"`
	PollIntervalSecond  int    `bson:"poll_interval_seconds"`
	ConsecutiveFailures int    `bson:"consecutive_failures"`
	Fence               int64  `bson:"fence"`
}

func stableUUID(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

func (p *Poller) now() time.Time {
	if p.Now != nil {
		return p.Now().UTC()
	}
	return time.Now().UTC()
}

func (p *Poller) validate() error {
	if p.Store == nil || p.Client == nil || p.TenantID == "" || strings.ContainsAny(p.TenantID, " \t\r\n") {
		return errors.New("discovery poller not configured")
	}
	return nil
}

// Register inserts approved source definitions without overwriting operator health
// or enablement. Unsupported HTML sources stay disabled.
func (p *Poller) Register(ctx context.Context) error {
	if err := p.validate(); err != nil {
		return err
	}
	if err := p.Store.EnsureObservationIndexes(ctx); err != nil {
		return errors.New("observation indexes unavailable")
	}
	collection := p.Store.Database().Collection("discovery_sources")
	_, err := collection.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "enabled", Value: 1}, {Key: "next_poll_at", Value: 1}}})
	if err != nil {
		return errors.New("source index unavailable")
	}
	for _, src := range ingestion.Sources() {
		// Migrate the one pinned feed URL that now redirects. Preserve its
		// health history, but clear validators from the obsolete endpoint.
		if src.Slug == "pytorch-blog" {
			_, err := collection.UpdateOne(ctx, bson.M{
				"_id": p.TenantID + ":pytorch-blog", "tenant_id": p.TenantID,
				"url": "https://pytorch.org/blog/feed.xml",
			}, bson.M{"$set": bson.M{"url": src.URL, "next_poll_at": p.now(), "etag": "", "last_modified": ""}})
			if err != nil {
				return errors.New("source URL migration unavailable")
			}
		}
		_, err := collection.UpdateOne(ctx, bson.M{"_id": p.TenantID + ":" + src.Slug}, bson.M{"$setOnInsert": bson.M{
			"tenant_id": p.TenantID, "slug": src.Slug, "name": src.Name, "organization": src.Organization,
			"kind": src.Kind, "url": src.URL, "enabled": src.Enabled, "parser_version": src.ParserVersion,
			"poll_interval_seconds": src.PollIntervalSecond, "next_poll_at": p.now(), "consecutive_failures": 0, "fence": int64(0),
		}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return errors.New("source registration unavailable")
		}
	}
	return nil
}

func (p *Poller) claim(ctx context.Context) (sourceRecord, error) {
	now := p.now()
	filter := bson.M{"tenant_id": p.TenantID, "enabled": true, "kind": "rss", "next_poll_at": bson.M{"$lte": now}, "$or": bson.A{
		bson.M{"lease_until": bson.M{"$exists": false}}, bson.M{"lease_until": bson.M{"$lte": now}},
	}}
	update := bson.M{"$set": bson.M{"lease_until": now.Add(leaseTTL), "lease_started_at": now}, "$inc": bson.M{"fence": int64(1)}}
	var source sourceRecord
	err := p.Store.Database().Collection("discovery_sources").FindOneAndUpdate(ctx, filter, update,
		options.FindOneAndUpdate().SetSort(bson.D{{Key: "next_poll_at", Value: 1}, {Key: "_id", Value: 1}}).SetReturnDocument(options.After)).Decode(&source)
	return source, err
}

func (p *Poller) saveItem(ctx context.Context, source sourceRecord, item store.PublicationInput) (bool, error) {
	identity := item.CanonicalURL
	if item.ArxivID != "" {
		identity = "arxiv:" + item.ArxivID
	}
	versions := p.Store.Database().Collection("publication_observations")
	var existing mongostore.Observation
	err := versions.FindOne(ctx, bson.M{"tenant_id": p.TenantID, "canonical_url": item.CanonicalURL},
		options.FindOne().SetSort(bson.D{{Key: "observed_at", Value: -1}})).Decode(&existing)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return false, errors.New("existing observation lookup failed")
	}
	publicationID := stableUUID(p.TenantID, identity)
	if err == nil {
		publicationID = existing.PublicationID
	}
	// Identical content already observed from this source is a no-op.
	err = versions.FindOne(ctx, bson.M{"tenant_id": p.TenantID, "publication_id": publicationID, "source_slug": source.Slug, "content_hash": item.ContentHash},
		options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return false, errors.New("revision lookup failed")
	}
	versionID := stableUUID(p.TenantID, publicationID, source.Slug, item.ContentHash)
	key := p.TenantID + ":" + versionID
	keys := p.Store.Database().Collection("discovery_observation_keys")
	now := p.now()
	var first struct {
		ObservedAt time.Time `bson:"observed_at"`
	}
	err = keys.FindOneAndUpdate(ctx, bson.M{"_id": key}, bson.M{"$setOnInsert": bson.M{"observed_at": now}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&first)
	if err != nil {
		return false, errors.New("observation identity unavailable")
	}
	observed := first.ObservedAt.UTC().Format(time.RFC3339)
	published := ""
	if item.PublishedAt != nil {
		published = item.PublishedAt.UTC().Format(time.RFC3339)
	}
	return p.Store.SaveObservation(ctx, mongostore.Observation{
		TenantID: p.TenantID, VersionID: versionID, PublicationID: publicationID, Title: item.Title,
		CanonicalURL: item.CanonicalURL, SourceSlug: source.Slug, SourceURL: source.URL,
		ContentHash: item.ContentHash, ObservedAt: observed, PublishedAt: published,
	})
}

// sourceFailureCode deliberately stores a bounded category, never a raw URL,
// response body, credential-bearing transport error, or untrusted feed text.
func sourceFailureCode(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return "timeout"
	}
	message := err.Error()
	switch {
	case strings.HasPrefix(message, "feed returned HTTP "):
		var status int
		if _, scanErr := fmt.Sscanf(message, "feed returned HTTP %d", &status); scanErr == nil && status >= 100 && status <= 599 {
			return fmt.Sprintf("http_%d", status)
		}
		return "http_error"
	case strings.Contains(message, "feed request failed"):
		return "transport_error"
	case strings.Contains(message, "feed DNS"):
		return "dns_error"
	case strings.Contains(message, "invalid RSS") || strings.Contains(message, "invalid data after RSS"):
		return "invalid_feed"
	case strings.Contains(message, "size limit") || strings.Contains(message, "item limit"):
		return "feed_limit"
	case strings.Contains(message, "approved registry") || strings.Contains(message, "outside approved"):
		return "source_policy"
	case strings.Contains(message, "observation") || strings.Contains(message, "revision"):
		return "import_error"
	default:
		return "feed_error"
	}
}

func (p *Poller) finish(ctx context.Context, source sourceRecord, pollErr error, snapshot ingestion.Snapshot) error {
	now := p.now()
	collection := p.Store.Database().Collection("discovery_sources")
	filter := bson.M{"_id": source.ID, "tenant_id": p.TenantID, "fence": source.Fence, "lease_until": bson.M{"$gt": now}}
	fields := bson.M{"next_poll_at": now.Add(time.Duration(source.PollIntervalSecond) * time.Second)}
	update := bson.M{"$set": fields, "$unset": bson.M{"lease_until": "", "lease_started_at": ""}}
	if pollErr == nil {
		fields["last_success_at"] = now
		fields["last_error"] = ""
		fields["etag"] = snapshot.ETag
		fields["last_modified"] = snapshot.LastModified
		fields["consecutive_failures"] = 0
	} else {
		backoff := time.Hour * time.Duration(1<<min(source.ConsecutiveFailures, 4))
		fields["next_poll_at"] = now.Add(backoff)
		fields["last_error_at"] = now
		fields["last_error"] = sourceFailureCode(pollErr)
		update["$inc"] = bson.M{"consecutive_failures": 1}
	}
	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return errors.New("source completion unavailable")
	}
	if result.MatchedCount != 1 {
		return errors.New("source lease lost")
	}
	return nil
}

// RunCycle polls at most maxSources due feeds. A failure in one feed does not
// prevent other due feeds, but the returned error makes the cycle observable.
func (p *Poller) RunCycle(ctx context.Context, maxSources int) (CycleResult, error) {
	var result CycleResult
	if err := p.validate(); err != nil {
		return result, err
	}
	if maxSources < 1 || maxSources > len(ingestion.Sources()) {
		return result, errors.New("source batch outside bounds")
	}
	var failures []error
	for result.Sources < maxSources {
		source, err := p.claim(ctx)
		if errors.Is(err, mongo.ErrNoDocuments) {
			break
		}
		if err != nil {
			return result, errors.New("source lease unavailable")
		}
		result.Sources++
		// A stored source must still match the approved registry exactly.
		approved := false
		for _, item := range ingestion.Sources() {
			if item.Slug == source.Slug && item.URL == source.URL && item.Kind == source.Kind {
				approved = true
				break
			}
		}
		var snapshot ingestion.Snapshot
		if source.PollIntervalSecond < 3600 || source.PollIntervalSecond > 86400 {
			approved = false
		}
		if !approved {
			err = errors.New("source is outside approved registry")
		} else {
			pollCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
			snapshot, err = ingestion.Fetch(pollCtx, p.Client, store.Source{ID: source.ID, TenantID: p.TenantID, Slug: source.Slug, Kind: source.Kind, URL: source.URL, ETag: source.ETag, LastModified: source.LastModified})
			if err == nil && len(snapshot.Items) > maxItemsPerFeed {
				err = errors.New("feed exceeds item limit")
			}
			if err == nil {
				for _, publication := range snapshot.Items {
					var inserted bool
					inserted, err = p.saveItem(pollCtx, source, publication)
					if err != nil {
						break
					}
					result.Processed++
					if inserted {
						result.Inserted++
					}
				}
			}
			cancel()
		}
		finishCtx, finishCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		if finishErr := p.finish(finishCtx, source, err, snapshot); finishErr != nil {
			failures = append(failures, finishErr)
		}
		finishCancel()
		if err != nil {
			result.Failures++
			failures = append(failures, errors.New(source.Slug+": feed cycle failed"))
		}
	}
	return result, errors.Join(failures...)
}
