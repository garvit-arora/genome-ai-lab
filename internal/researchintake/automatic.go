package researchintake

import (
	"context"
	"crypto/sha256"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// These are literature-review workstreams, not manuscript titles or findings.
var automaticTopics = [...]string{
	"AI inference and computer systems literature",
	"Retrieval and knowledge systems literature",
	"AI agents and evaluation literature",
}

type AutomaticResult struct {
	Created           int
	WaitingForSources int
	UnusedSources     int
}

func automaticID(tenant string, ordinal int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%s:auto-literature-v1:%d", len(tenant), tenant, ordinal)))
	sum[6] = (sum[6] & 0x0f) | 0x40
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

// RunAutomatic starts at most three durable first-use literature cohorts when
// each has 1,000 content-ready article/paper sources. It never calls a model,
// executes source code, or generates a manuscript.
func RunAutomatic(ctx context.Context, db *mongo.Database, tenant string) (AutomaticResult, error) {
	result := AutomaticResult{}
	for ordinal, topic := range automaticTopics {
		projectID := automaticID(tenant, ordinal+1)
		var existing struct {
			Topic string `bson:"topic"`
		}
		err := db.Collection("research_projects").FindOne(ctx, bson.M{"_id": tenant + ":" + projectID, "tenant_id": tenant}).Decode(&existing)
		if err == nil {
			if existing.Topic != topic {
				return result, ErrInvalidProject
			}
			continue
		}
		if err != mongo.ErrNoDocuments {
			return result, err
		}
		audit, err := ReadAudit(ctx, db, tenant)
		if err != nil {
			return result, err
		}
		result.UnusedSources = audit.UnusedIndexedSources
		if audit.StartableProjects == 0 {
			result.WaitingForSources = len(automaticTopics) - ordinal
			return result, nil
		}
		created, err := Start(ctx, db, Request{TenantID: tenant, ProjectID: projectID, Topic: topic})
		if err == ErrInsufficientSources {
			result.WaitingForSources = len(automaticTopics) - ordinal
			return result, nil
		}
		if err != nil {
			return result, err
		}
		if created {
			result.Created++
		}
	}
	return result, nil
}
