package researchintake

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestSelectFreshRequiresThousandDistinctUnused(t *testing.T) {
	eligible := make([]string, 0, 1010)
	for i := 0; i < 1000; i++ {
		eligible = append(eligible, fmt.Sprintf("paper-%04d", i))
	}
	eligible = append(eligible, "paper-0001") // duplicate revision cannot increase the count
	if selected, err := SelectFresh(eligible, []string{"paper-0002"}, SourcesPerManuscript); !errors.Is(err, ErrInsufficientSources) || selected != nil {
		t.Fatalf("already used paper fulfilled first-use quota: %v, %v", len(selected), err)
	}
	eligible = append(eligible, "paper-1000")
	selected, err := SelectFresh(eligible, []string{"paper-0002"}, SourcesPerManuscript)
	if err != nil || len(selected) != SourcesPerManuscript {
		t.Fatalf("expected exact fresh cohort: %v, %v", len(selected), err)
	}
	for _, id := range selected {
		if id == "paper-0002" {
			t.Fatal("reused paper in first-use cohort")
		}
	}
	if _, err := SelectFresh(eligible, nil, 999); !errors.Is(err, ErrInvalidProject) {
		t.Fatal("quota bypass accepted")
	}
}

func TestUseRequiresReviewAndExactIdentifiersBeforeDatabaseAccess(t *testing.T) {
	bad := SourceUse{TenantID: "test", ProjectID: "00000000-0000-4000-8000-000000000001",
		PublicationID: "00000000-0000-4000-8000-000000000002", SpanID: "span-1", ReviewerID: "reviewer", ReviewNote: "short"}
	if !errors.Is(ConfirmUse(context.Background(), nil, bad), ErrInvalidUse) {
		t.Fatal("short review was accepted")
	}
	if !errors.Is(LinkReuse(context.Background(), nil, bad), ErrInvalidUse) {
		t.Fatal("reuse without rationale was accepted")
	}
}
