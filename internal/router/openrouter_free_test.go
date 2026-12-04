package router

import (
	"errors"
	"strings"
	"testing"
)

func TestFreeRoleCandidates(t *testing.T) {
	for _, role := range []FreeRole{ResearchRole, CodeRole, EmbedRole, RerankRole, DecisionRole} {
		candidate, err := FreeCandidateFor(role, "")
		if err != nil || !strings.HasSuffix(candidate.ModelID, ":free") {
			t.Fatalf("free candidate %s: %+v, %v", role, candidate, err)
		}
		if _, err := FreeCandidateFor(role, candidate.ModelID); err != nil {
			t.Fatal(err)
		}
	}
	research, _ := FreeCandidateFor(ResearchRole, "")
	decision, _ := FreeCandidateFor(DecisionRole, "")
	if research.Endpoint == decision.Endpoint {
		t.Fatal("decision model cannot use chat endpoint")
	}
	if _, err := FreeCandidateFor(ResearchRole, "nvidia/nemotron-3.5-super-vl"); !errors.Is(err, ErrFreeModelNotAllowed) {
		t.Fatal("paid variant must be rejected")
	}
	if _, err := FreeCandidateFor(ResearchRole, "openrouter/free"); !errors.Is(err, ErrFreeModelNotAllowed) {
		t.Fatal("uncontrolled free router must be rejected")
	}
}
