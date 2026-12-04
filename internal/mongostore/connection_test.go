package mongostore

import (
	"context"
	"errors"
	"testing"
)

func TestRejectMissingAndPlaceholderURI(t *testing.T) {
	if _, err := Open(context.Background(), "", "researchos"); !errors.Is(err, ErrUnconfigured) {
		t.Fatalf("missing URI: %v", err)
	}
	if _, err := Open(context.Background(), "mongodb://user:<db_password>@example.invalid/", "researchos"); !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("placeholder URI: %v", err)
	}
	if _, err := Open(context.Background(), "https://example.invalid", "researchos"); err == nil {
		t.Fatal("accepted a non-MongoDB URI")
	}
}
