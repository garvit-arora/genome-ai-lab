// Package researchintake gates research projects on distinct, evidence-ready sources.
package researchintake

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const SourcesPerManuscript = 1000

var (
	ErrInsufficientSources = errors.New("fewer than 1000 unused indexed articles or papers")
	ErrInvalidProject      = errors.New("invalid research project request")
	ErrInvalidUse          = errors.New("source use requires a reserved paper and exact observed span")
	uuidPattern            = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

type Audit struct {
	CatalogSources       int `json:"catalog_sources"`
	CatalogPapers        int `json:"catalog_papers"`
	IndexedSources       int `json:"indexed_sources"`
	UnusedIndexedSources int `json:"unused_indexed_sources"`
	ReservedSources      int `json:"reserved_sources"`
	UsedSources          int `json:"used_sources"`
	SourcesPerManuscript int `json:"sources_per_manuscript"`
	StartableProjects    int `json:"startable_projects"`
}

type Request struct {
	TenantID  string
	ProjectID string
	Topic     string
}

// SelectFresh is deterministic and reserves no paper when the cohort is short.
// The caller must commit the selected IDs with a uniqueness constraint in Mongo.
func SelectFresh(eligible, claimed []string, count int) ([]string, error) {
	if count != SourcesPerManuscript {
		return nil, ErrInvalidProject
	}
	seen := make(map[string]bool, len(claimed))
	for _, id := range claimed {
		seen[id] = true
	}
	available := make([]string, 0, len(eligible))
	for _, id := range eligible {
		if id != "" && !seen[id] {
			seen[id] = true
			available = append(available, id)
		}
	}
	sort.Strings(available)
	if len(available) < count {
		return nil, ErrInsufficientSources
	}
	return available[:count], nil
}

func eligibleIDs(ctx context.Context, db *mongo.Database, tenant string) ([]string, error) {
	// A research_document is created only after the original PDF's Drive hash
	// was verified and its exact catalog observation link was committed.
	cur, err := db.Collection("research_documents").Find(ctx,
		bson.M{"tenant_id": tenant, "status": "source_text_observed", "span_count": bson.M{"$gt": 0}},
		options.Find().SetProjection(bson.M{"_id": 0, "publication_id": 1}).SetLimit(20000))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	ids := []string{}
	for cur.Next(ctx) {
		var row struct {
			PublicationID string `bson:"publication_id"`
		}
		if err := cur.Decode(&row); err != nil {
			return nil, err
		}
		ids = append(ids, row.PublicationID)
	}
	return ids, cur.Err()
}

func claimedIDs(ctx context.Context, db *mongo.Database, tenant string) ([]string, int, int, error) {
	cur, err := db.Collection("research_source_claims").Find(ctx, bson.M{"tenant_id": tenant},
		options.Find().SetProjection(bson.M{"_id": 0, "publication_id": 1, "state": 1}).SetLimit(20000))
	if err != nil {
		return nil, 0, 0, err
	}
	defer cur.Close(ctx)
	ids := []string{}
	reserved, used := 0, 0
	for cur.Next(ctx) {
		var row struct {
			PublicationID string `bson:"publication_id"`
			State         string `bson:"state"`
		}
		if err := cur.Decode(&row); err != nil {
			return nil, 0, 0, err
		}
		ids = append(ids, row.PublicationID)
		switch row.State {
		case "reserved":
			reserved++
		case "used":
			used++
		}
	}
	return ids, reserved, used, cur.Err()
}

func ReadAudit(ctx context.Context, db *mongo.Database, tenant string) (Audit, error) {
	if tenant == "" {
		return Audit{}, ErrInvalidProject
	}
	eligible, err := eligibleIDs(ctx, db, tenant)
	if err != nil {
		return Audit{}, err
	}
	claimed, reserved, used, err := claimedIDs(ctx, db, tenant)
	if err != nil {
		return Audit{}, err
	}
	unique := map[string]bool{}
	for _, id := range eligible {
		if id != "" {
			unique[id] = true
		}
	}
	claimedSet := map[string]bool{}
	for _, id := range claimed {
		claimedSet[id] = true
	}
	unused := 0
	for id := range unique {
		if !claimedSet[id] {
			unused++
		}
	}
	var catalog []string
	if err := db.Collection("publication_observations").Distinct(ctx, "publication_id", bson.M{"tenant_id": tenant}).Decode(&catalog); err != nil {
		return Audit{}, err
	}
	var papers []string
	err = db.Collection("publication_observations").Distinct(ctx, "publication_id", bson.M{
		"tenant_id": tenant, "canonical_url": bson.M{"$regex": `^https://arxiv\.org/abs/`},
	}).Decode(&papers)
	if err != nil {
		return Audit{}, err
	}
	return Audit{CatalogSources: len(catalog), CatalogPapers: len(papers), IndexedSources: len(unique), UnusedIndexedSources: unused,
		ReservedSources: reserved, UsedSources: used, SourcesPerManuscript: SourcesPerManuscript,
		StartableProjects: unused / SourcesPerManuscript}, nil
}

// Start reserves 1,000 distinct never-used papers, or writes nothing.
// A reservation only starts literature intake; it is not a completed manuscript.
func Start(ctx context.Context, db *mongo.Database, request Request) (bool, error) {
	if request.TenantID == "" || !uuidPattern.MatchString(request.ProjectID) ||
		strings.TrimSpace(request.Topic) == "" || len(request.Topic) > 200 {
		return false, ErrInvalidProject
	}
	claims := db.Collection("research_source_claims")
	projects := db.Collection("research_projects")
	if _, err := claims.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "publication_id", Value: 1}}, Options: options.Index().SetUnique(true)}); err != nil {
		return false, fmt.Errorf("source claim index unavailable: %w", err)
	}
	client := db.Client()
	session, err := client.StartSession()
	if err != nil {
		return false, err
	}
	defer session.EndSession(ctx)
	result, err := session.WithTransaction(ctx, func(tx context.Context) (any, error) {
		projectKey := request.TenantID + ":" + request.ProjectID
		var existing struct {
			Topic string `bson:"topic"`
		}
		prior := projects.FindOne(tx, bson.M{"_id": projectKey, "tenant_id": request.TenantID})
		if prior.Err() == nil {
			if err := prior.Decode(&existing); err != nil {
				return nil, err
			}
			if existing.Topic != strings.TrimSpace(request.Topic) {
				return nil, ErrInvalidProject
			}
			return false, nil // idempotent request ID
		}
		if prior.Err() != mongo.ErrNoDocuments {
			return nil, prior.Err()
		}
		eligible, err := eligibleIDs(tx, db, request.TenantID)
		if err != nil {
			return nil, err
		}
		claimed, _, _, err := claimedIDs(tx, db, request.TenantID)
		if err != nil {
			return nil, err
		}
		selected, err := SelectFresh(eligible, claimed, SourcesPerManuscript)
		if err != nil {
			return nil, err
		}
		now := time.Now().UTC()
		if _, err := projects.InsertOne(tx, bson.M{"_id": projectKey, "tenant_id": request.TenantID,
			"project_id": request.ProjectID, "topic": strings.TrimSpace(request.Topic), "status": "literature_reserved",
			"required_sources": SourcesPerManuscript, "used_sources": 0, "created_at": now}); err != nil {
			return nil, err
		}
		rows := make([]any, 0, len(selected))
		for _, id := range selected {
			rows = append(rows, bson.M{"_id": request.TenantID + ":" + id,
				"tenant_id": request.TenantID, "publication_id": id, "project_id": request.ProjectID,
				"state": "reserved", "reserved_at": now})
		}
		_, err = claims.InsertMany(tx, rows)
		if err != nil {
			return nil, err
		}
		_, err = db.Collection("research_events").InsertOne(tx, bson.M{
			"_id": projectKey + ":reserved", "tenant_id": request.TenantID,
			"project_id": request.ProjectID, "kind": "literature_reserved",
			"source_count": SourcesPerManuscript, "occurred_at": now,
		})
		return true, err
	})
	if err != nil {
		return false, err
	}
	created, ok := result.(bool)
	if !ok {
		return false, errors.New("unexpected research intake transaction result")
	}
	return created, nil
}

type SourceUse struct {
	TenantID, ProjectID, PublicationID string
	SpanID, ReviewerID, ReviewNote     string
}

// ConfirmUse marks one reserved source as actually used in literature review.
// It does not claim the source is correct or support a manuscript finding.
func ConfirmUse(ctx context.Context, db *mongo.Database, use SourceUse) error {
	if use.TenantID == "" || !uuidPattern.MatchString(use.ProjectID) ||
		!uuidPattern.MatchString(use.PublicationID) || use.SpanID == "" ||
		strings.TrimSpace(use.ReviewerID) == "" || len(use.ReviewerID) > 128 ||
		len(strings.TrimSpace(use.ReviewNote)) < 30 || len(use.ReviewNote) > 2000 {
		return ErrInvalidUse
	}
	session, err := db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)
	_, err = session.WithTransaction(ctx, func(tx context.Context) (any, error) {
		key := use.TenantID + ":" + use.PublicationID
		var claim struct {
			ProjectID string `bson:"project_id"`
			State     string `bson:"state"`
			SpanID    string `bson:"span_id"`
		}
		if err := db.Collection("research_source_claims").FindOne(tx, bson.M{"_id": key, "tenant_id": use.TenantID}).Decode(&claim); err != nil {
			return nil, ErrInvalidUse
		}
		if claim.ProjectID != use.ProjectID {
			return nil, ErrInvalidUse
		}
		if claim.State == "used" {
			if claim.SpanID == use.SpanID {
				return nil, nil
			}
			return nil, ErrInvalidUse
		}
		if claim.State != "reserved" {
			return nil, ErrInvalidUse
		}
		if err := db.Collection("document_spans").FindOne(tx, bson.M{
			"_id": use.SpanID, "tenant_id": use.TenantID, "publication_id": use.PublicationID,
			"status": "source_text_observed",
		}).Err(); err != nil {
			return nil, ErrInvalidUse
		}
		result, err := db.Collection("research_source_claims").UpdateOne(tx,
			bson.M{"_id": key, "state": "reserved", "project_id": use.ProjectID},
			bson.M{"$set": bson.M{"state": "used", "span_id": use.SpanID,
				"reviewer_id": use.ReviewerID, "review_note": strings.TrimSpace(use.ReviewNote), "used_at": time.Now().UTC()}})
		if err != nil {
			return nil, err
		}
		if result.MatchedCount != 1 {
			return nil, ErrInvalidUse
		}
		project, err := db.Collection("research_projects").UpdateOne(tx,
			bson.M{"_id": use.TenantID + ":" + use.ProjectID, "tenant_id": use.TenantID, "status": "literature_reserved"},
			bson.M{"$inc": bson.M{"used_sources": 1}})
		if err != nil {
			return nil, err
		}
		if project.MatchedCount != 1 {
			return nil, ErrInvalidUse
		}
		_, err = db.Collection("research_events").InsertOne(tx, bson.M{
			"_id":       use.TenantID + ":" + use.ProjectID + ":used:" + use.PublicationID,
			"tenant_id": use.TenantID, "project_id": use.ProjectID,
			"publication_id": use.PublicationID, "kind": "source_used",
			"span_id": use.SpanID, "reviewer_id": use.ReviewerID,
			"occurred_at": time.Now().UTC(),
		})
		return nil, err
	})
	return err
}

// LinkReuse lets an already reviewed paper inform a later project for a
// documented need. It never contributes to that project's first-use quota.
func LinkReuse(ctx context.Context, db *mongo.Database, use SourceUse) error {
	if use.TenantID == "" || !uuidPattern.MatchString(use.ProjectID) ||
		!uuidPattern.MatchString(use.PublicationID) || use.SpanID == "" ||
		strings.TrimSpace(use.ReviewerID) == "" || len(use.ReviewerID) > 128 ||
		len(strings.TrimSpace(use.ReviewNote)) < 30 || len(use.ReviewNote) > 2000 {
		return ErrInvalidUse
	}
	session, err := db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)
	_, err = session.WithTransaction(ctx, func(tx context.Context) (any, error) {
		var firstUse struct {
			State     string `bson:"state"`
			ProjectID string `bson:"project_id"`
		}
		if err := db.Collection("research_source_claims").FindOne(tx, bson.M{
			"_id":       use.TenantID + ":" + use.PublicationID,
			"tenant_id": use.TenantID,
		}).Decode(&firstUse); err != nil || firstUse.State != "used" || firstUse.ProjectID == use.ProjectID {
			return nil, ErrInvalidUse
		}
		if err := db.Collection("research_projects").FindOne(tx, bson.M{
			"_id": use.TenantID + ":" + use.ProjectID, "tenant_id": use.TenantID,
		}).Err(); err != nil {
			return nil, ErrInvalidUse
		}
		if err := db.Collection("document_spans").FindOne(tx, bson.M{
			"_id": use.SpanID, "tenant_id": use.TenantID, "publication_id": use.PublicationID,
			"status": "source_text_observed",
		}).Err(); err != nil {
			return nil, ErrInvalidUse
		}
		key := use.TenantID + ":" + use.ProjectID + ":" + use.PublicationID
		var previous struct {
			SpanID string `bson:"span_id"`
			Reason string `bson:"reason"`
		}
		err := db.Collection("research_source_reuses").FindOne(tx, bson.M{"_id": key}).Decode(&previous)
		if err == nil {
			if previous.SpanID != use.SpanID || previous.Reason != strings.TrimSpace(use.ReviewNote) {
				return nil, ErrInvalidUse
			}
			return nil, nil
		}
		if err != mongo.ErrNoDocuments {
			return nil, err
		}
		_, err = db.Collection("research_source_reuses").UpdateOne(tx, bson.M{"_id": key},
			bson.M{"$setOnInsert": bson.M{"_id": key, "tenant_id": use.TenantID,
				"project_id": use.ProjectID, "publication_id": use.PublicationID,
				"span_id": use.SpanID, "reviewer_id": use.ReviewerID,
				"reason": strings.TrimSpace(use.ReviewNote), "linked_at": time.Now().UTC()}},
			options.UpdateOne().SetUpsert(true))
		if err != nil {
			return nil, err
		}
		_, err = db.Collection("research_events").InsertOne(tx, bson.M{
			"_id": key + ":reused", "tenant_id": use.TenantID,
			"project_id": use.ProjectID, "publication_id": use.PublicationID,
			"kind": "source_reused", "span_id": use.SpanID,
			"reviewer_id": use.ReviewerID, "occurred_at": time.Now().UTC(),
		})
		return nil, err
	})
	return err
}
