// Package context implements the Scientific Context Compiler: mandatory
// dependency closure plus budgeted optional context selection. Unknown or
// incomplete mandatory context blocks the task rather than silently dropping it.
package context

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/ailab/researchos/internal/optimizer"
)

const PolicyVersion = "ctx-compiler/v1"

// Item is one unit of context with a stable citation and token estimate.
type Item struct {
	ID         string  `json:"id"`
	Kind       string  `json:"kind"` // contract|span|equation|assumption|dependency|contradiction|failure|artifact|summary
	Citation   string  `json:"citation"`
	Tokens     int     `json:"tokens"`
	Relevance  float64 `json:"relevance"` // 0..1, model-free heuristic
	Mandatory  bool    `json:"mandatory"`
	SourceHash string  `json:"source_hash"`
	Trusted    bool    `json:"trusted"`
}

// Manifest is the exact compiled context, persisted before a model/tool call.
type Manifest struct {
	PolicyVersion   string   `json:"policy_version"`
	Budget          int      `json:"budget"`
	TokensUsed      int      `json:"tokens_used"`
	MandatoryTokens int      `json:"mandatory_tokens"`
	ItemIDs         []string `json:"item_ids"`
	DroppedIDs      []string `json:"dropped_ids"`
	Method          string   `json:"method"`
	Notes           []string `json:"notes"`
}

var ErrMandatoryOverBudget = errors.New("mandatory context exceeds token budget")
var ErrMissingClosure = errors.New("required dependency closure missing")
var ErrDuplicateItem = errors.New("duplicate context item")

// Compile selects mandatory items unconditionally and optional items with exact
// 0/1 knapsack on token weight (relevance as integer value). Mandatory items
// are sorted for determinism; optional ties break by ID.
func Compile(items []Item, tokenBudget int) (Manifest, []Item, error) {
	if tokenBudget < 0 {
		return Manifest{}, nil, fmt.Errorf("token budget must be non-negative")
	}
	seen := map[string]bool{}
	byHash := map[string]int{}
	unique := make([]Item, 0, len(items))
	for _, it := range items {
		if it.ID == "" {
			return Manifest{}, nil, fmt.Errorf("context item without ID")
		}
		if seen[it.ID] {
			return Manifest{}, nil, fmt.Errorf("%w: %s", ErrDuplicateItem, it.ID)
		}
		seen[it.ID] = true
		if it.Tokens < 0 {
			return Manifest{}, nil, fmt.Errorf("negative tokens for %s", it.ID)
		}
		if !it.Mandatory && it.SourceHash != "" {
			// Exact duplicate source content is admitted once, keeping the
			// highest relevance copy.
			if idx, ok := byHash[it.SourceHash]; ok {
				if it.Relevance > unique[idx].Relevance {
					unique[idx] = it
					seen[it.ID] = false
				}
				continue
			}
			byHash[it.SourceHash] = len(unique)
		}
		unique = append(unique, it)
	}

	sort.SliceStable(unique, func(i, j int) bool {
		if unique[i].Mandatory != unique[j].Mandatory {
			return unique[i].Mandatory
		}
		return unique[i].ID < unique[j].ID
	})

	var mandatoryTokens int
	selected := []string{}
	notes := []string{}
	optional := []optimizer.Item{}
	for _, it := range unique {
		if it.Mandatory {
			mandatoryTokens += it.Tokens
			selected = append(selected, it.ID)
			continue
		}
		optional = append(optional, optimizer.Item{
			ID:    it.ID,
			Cost:  int64(it.Tokens),
			Value: it.Relevance,
		})
	}
	if mandatoryTokens > tokenBudget {
		return Manifest{}, nil, fmt.Errorf("%w: %d mandatory > %d budget", ErrMandatoryOverBudget, mandatoryTokens, tokenBudget)
	}
	remaining := int64(tokenBudget - mandatoryTokens)
	sel, err := optimizer.Knapsack(optional, remaining)
	if err != nil {
		return Manifest{}, nil, err
	}
	chosen := map[string]bool{}
	for _, id := range sel.ItemIDs {
		chosen[id] = true
	}
	dropped := []string{}
	for _, it := range unique {
		if it.Mandatory {
			continue
		}
		if chosen[it.ID] {
			selected = append(selected, it.ID)
		} else {
			dropped = append(dropped, it.ID)
		}
	}
	selectedSet := map[string]bool{}
	for _, id := range selected {
		selectedSet[id] = true
	}
	out := make([]Item, 0, len(selected))
	tokens := 0
	for _, it := range unique {
		if selectedSet[it.ID] {
			out = append(out, it)
			tokens += it.Tokens
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	notes = append(notes, fmt.Sprintf("mandatory=%d optional_selected=%d dropped=%d", len(selected)-len(sel.ItemIDs), len(sel.ItemIDs), len(dropped)))
	return Manifest{
		PolicyVersion:   PolicyVersion,
		Budget:          tokenBudget,
		TokensUsed:      tokens,
		MandatoryTokens: mandatoryTokens,
		ItemIDs:         selected,
		DroppedIDs:      dropped,
		Method:          "mandatory-closure+exact-knapsack",
		Notes:           notes,
	}, out, nil
}

// RequireClosure verifies that every required citation is present in the
// compiled manifest. Callers derive requirements from the locked contract
// (assumptions, equations, units, baseline outputs).
func RequireClosure(selected []Item, requiredCitations []string) error {
	present := map[string]bool{}
	for _, it := range selected {
		present[it.Citation] = true
	}
	missing := []string{}
	for _, c := range requiredCitations {
		if c == "" {
			continue
		}
		if !present[c] {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("%w: %s", ErrMissingClosure, strings.Join(missing, ", "))
	}
	return nil
}

// MarkUntrusted labels every non-trusted item so consumers can isolate
// instructions in fetched content. This is a defence-in-depth convention, not a
// guarantee; validation of tool requests remains mandatory.
func MarkUntrusted(items []Item) []Item {
	out := make([]Item, len(items))
	copy(out, items)
	for i := range out {
		if !out[i].Trusted {
			out[i].Kind = "untrusted:" + out[i].Kind
		}
	}
	return out
}
