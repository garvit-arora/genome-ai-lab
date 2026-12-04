package graphprojection

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ailab/researchos/internal/mongostore"
)

func fixture() mongostore.Observation {
	return mongostore.Observation{
		TenantID: "test-tenant", VersionID: "test-version",
		PublicationID: "test-publication", Title: "TEST FIXTURE",
		CanonicalURL: "https://example.org/paper", SourceSlug: "test-source",
		SourceURL:   "https://example.org/feed",
		ContentHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		ObservedAt:  "2026-12-03T00:00:00Z",
	}
}

func TestProjectionClientAuthAndResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing projection authentication")
		}
		if r.Method != http.MethodPost || r.URL.Path != "/v1/projections/publications" {
			t.Error("unexpected graph request")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"projected","version_id":"test-version"}`)
	}))
	defer server.Close()
	client, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Project(context.Background(), fixture()); err != nil {
		t.Fatal(err)
	}
	if _, err := NewClient("http://example.org:8090", "test-token"); err == nil {
		t.Fatal("accepted non-loopback graph URL")
	}
	if _, err := NewClient(server.URL, ""); err == nil {
		t.Fatal("accepted absent token")
	}
}

func TestProjectionClientRejectsFailedDelivery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client, err := NewClient(server.URL, "test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Project(context.Background(), fixture()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("failed graph delivery: %v", err)
	}
	if RetryDelay(8) != 128*time.Minute || RetryDelay(1) != time.Minute {
		t.Fatal("incorrect bounded retry delay")
	}
}
