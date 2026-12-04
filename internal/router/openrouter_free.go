package router

import (
	"errors"
	"strings"
)

// FreeRole names a task-specific OpenRouter endpoint. These are configuration
// candidates, not empirical model rankings or permission to spend.
type FreeRole string

const (
	ResearchRole FreeRole = "research"
	CodeRole     FreeRole = "code"
	EmbedRole    FreeRole = "embed"
	RerankRole   FreeRole = "rerank"
	DecisionRole FreeRole = "decision"
)

type FreeCandidate struct {
	ModelID  string
	Endpoint string
}

var freeCandidates = map[FreeRole]FreeCandidate{
	ResearchRole: {ModelID: "nvidia/nemotron-3.5-super-vl:free", Endpoint: "/api/v1/chat/completions"},
	CodeRole:     {ModelID: "particle-ai/particle-1:free", Endpoint: "/api/v1/chat/completions"},
	EmbedRole:    {ModelID: "nvidia/nemotron-3.5-embed-8b:free", Endpoint: "/api/v1/embeddings"},
	RerankRole:   {ModelID: "nvidia/nemotron-3.5-rerank-8b:free", Endpoint: "/api/v1/rerank"},
	DecisionRole: {ModelID: "perplexity/pplx-decider-v1.3:free", Endpoint: "/api/alpha/decisions"},
}

var ErrFreeModelNotAllowed = errors.New("model is not in the configured free-role allowlist")

// FreeCandidateFor returns the explicitly approved model/endpoint pairing.
// Callers must separately check live availability and zero current price
// before dispatch; a :free suffix alone is not a pricing guarantee.
func FreeCandidateFor(role FreeRole, override string) (FreeCandidate, error) {
	candidate, ok := freeCandidates[role]
	if !ok {
		return FreeCandidate{}, ErrFreeModelNotAllowed
	}
	if override == "" {
		return candidate, nil
	}
	if !strings.HasSuffix(override, ":free") || override != candidate.ModelID {
		return FreeCandidate{}, ErrFreeModelNotAllowed
	}
	return candidate, nil
}
