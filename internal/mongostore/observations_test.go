package mongostore

import (
	"errors"
	"testing"
)

func TestObservationValidation(t *testing.T) {
	base := Observation{
		TenantID: "tenant", VersionID: "version", PublicationID: "publication",
		Title: "A real title", CanonicalURL: "https://example.org/paper",
		SourceSlug: "source", SourceURL: "https://example.org/feed",
		ContentHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		ObservedAt:  "2026-12-03T00:00:00Z",
	}
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
	cases := []Observation{}
	missingTenant := base
	missingTenant.TenantID = ""
	cases = append(cases, missingTenant)
	badHash := base
	badHash.ContentHash = "bad"
	cases = append(cases, badHash)
	badURL := base
	badURL.SourceURL = "http://example.org"
	cases = append(cases, badURL)
	badTime := base
	badTime.ObservedAt = "yesterday"
	cases = append(cases, badTime)
	badPublished := base
	badPublished.PublishedAt = "yesterday"
	cases = append(cases, badPublished)
	for _, item := range cases {
		if !errors.Is(item.Validate(), ErrInvalidObservation) {
			t.Fatalf("accepted invalid observation: %+v", item)
		}
	}
}

func TestObservationKeyUnambiguous(t *testing.T) {
	a := observationKey(Observation{TenantID: "a:b", VersionID: "c"})
	b := observationKey(Observation{TenantID: "a", VersionID: "b:c"})
	if a == b {
		t.Fatal("tenant/version key collision")
	}
}
