package discoverymongo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/ailab/researchos/internal/mongostore"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// This optional test uses a real Mongo replica set for a strictly read-only
// route check. It must not run against a synthetic fixture and report that as
// a live catalog result.
func TestTimelineLiveReadOnly(t *testing.T) {
	uri, tenant := os.Getenv("TEST_MONGODB_URI"), os.Getenv("TEST_TENANT_ID")
	if uri == "" {
		t.Skip("set TEST_MONGODB_URI for the read-only live timeline check")
	}
	database := os.Getenv("TEST_MONGODB_DATABASE")
	if database == "" {
		database = "researchos"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	store, err := mongostore.Open(ctx, uri, database)
	if err != nil {
		t.Fatal("Mongo unavailable")
	}
	defer store.Close(context.Background())
	if tenant == "" {
		var observed struct {
			TenantID string `bson:"tenant_id"`
		}
		err := store.Database().Collection("publication_observations").FindOne(ctx, bson.M{}, options.FindOne().SetProjection(bson.M{"tenant_id": 1})).Decode(&observed)
		if err == mongo.ErrNoDocuments {
			t.Skip("no real observations to check")
		}
		if err != nil || observed.TenantID == "" {
			t.Fatal("could not select a tenant for read-only check")
		}
		tenant = observed.TenantID
	}
	handler := NewReadHandler(store.Database(), tenant, "test-read-token")
	summaryRequest := httptest.NewRequest(http.MethodGet, "/v1/discovery/summary", nil)
	summaryRequest.Header.Set("Authorization", "Bearer test-read-token")
	summaryResponse := httptest.NewRecorder()
	summaryStarted := time.Now()
	handler.ServeHTTP(summaryResponse, summaryRequest)
	if summaryResponse.Code != http.StatusOK {
		t.Fatalf("summary status = %d", summaryResponse.Code)
	}
	var summary struct {
		Publications int `json:"publications"`
		Versions     int `json:"versions"`
	}
	if err := json.Unmarshal(summaryResponse.Body.Bytes(), &summary); err != nil || summary.Publications < 1 || summary.Versions < summary.Publications {
		t.Fatal("invalid live summary")
	}
	t.Logf("read-only summary publications=%d versions=%d duration=%s", summary.Publications, summary.Versions, time.Since(summaryStarted).Round(time.Millisecond))
	request := httptest.NewRequest(http.MethodGet, "/v1/discovery/timeline", nil)
	request.Header.Set("Authorization", "Bearer test-read-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("timeline status = %d", response.Code)
	}
	var days []discoveryDay
	if err := json.Unmarshal(response.Body.Bytes(), &days); err != nil {
		t.Fatal("invalid timeline JSON")
	}
	if len(days) != 14 {
		t.Fatalf("timeline days = %d, want 14", len(days))
	}
	for i, day := range days {
		if day.Day == "" || day.Papers < 0 || day.Articles < 0 {
			t.Fatalf("invalid day at position %d", i)
		}
		if i > 0 && day.Day <= days[i-1].Day {
			t.Fatalf("timeline is not strictly ascending at position %d", i)
		}
	}
	reviewsRequest := httptest.NewRequest(http.MethodGet, "/v1/discovery/reviews", nil)
	reviewsRequest.Header.Set("Authorization", "Bearer test-read-token")
	reviewsResponse := httptest.NewRecorder()
	handler.ServeHTTP(reviewsResponse, reviewsRequest)
	if reviewsResponse.Code != http.StatusOK {
		t.Fatalf("reviews status = %d", reviewsResponse.Code)
	}
	var reviews []struct {
		VersionID string `json:"publication_version_id"`
		Action    string `json:"action"`
	}
	if err := json.Unmarshal(reviewsResponse.Body.Bytes(), &reviews); err != nil {
		t.Fatal("invalid reviews JSON")
	}
	if len(reviews) > 50 {
		t.Fatalf("reviews count = %d, exceeds 50", len(reviews))
	}
	t.Logf("read-only timeline days=%d recent_reviews=%d", len(days), len(reviews))
	for _, review := range reviews {
		if review.VersionID == "" || (review.Action != "review_paper_methodology" && review.Action != "triage_article") {
			t.Fatal("invalid review record")
		}
	}
}
