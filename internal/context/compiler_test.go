package context

import (
	"errors"
	"testing"
)

func items() []Item {
	return []Item{
		{ID: "contract", Kind: "contract", Citation: "contract:v3", Tokens: 100, Relevance: 1, Mandatory: true, Trusted: true},
		{ID: "span-1", Kind: "span", Citation: "arxiv:2401.00001#S1", Tokens: 400, Relevance: 0.9, SourceHash: "h1"},
		{ID: "span-2", Kind: "span", Citation: "arxiv:2401.00001#S2", Tokens: 300, Relevance: 0.4, SourceHash: "h2"},
		{ID: "failure-1", Kind: "failure", Citation: "failure:abc", Tokens: 200, Relevance: 0.8, SourceHash: "h3"},
		{ID: "dup-h1", Kind: "span", Citation: "mirror#S1", Tokens: 400, Relevance: 0.5, SourceHash: "h1"},
	}
}

func TestCompileKeepsMandatoryAndBudget(t *testing.T) {
	m, sel, err := Compile(items(), 700)
	if err != nil {
		t.Fatal(err)
	}
	if m.TokensUsed > 700 || m.MandatoryTokens != 100 {
		t.Fatalf("manifest = %+v", m)
	}
	has := map[string]bool{}
	for _, it := range sel {
		has[it.ID] = true
	}
	if !has["contract"] || !has["span-1"] || !has["failure-1"] {
		t.Fatalf("selection did not maximise value: %+v", m)
	}
	if has["dup-h1"] {
		t.Fatal("duplicate source content admitted")
	}
	if err := RequireClosure(sel, []string{"contract:v3", "arxiv:2401.00001#S1"}); err != nil {
		t.Fatal(err)
	}
}

func TestCompileMandatoryOverBudgetBlocks(t *testing.T) {
	_, _, err := Compile(items(), 50)
	if !errors.Is(err, ErrMandatoryOverBudget) {
		t.Fatalf("want mandatory block, got %v", err)
	}
}

func TestRequireClosureFails(t *testing.T) {
	_, sel, _ := Compile(items(), 2000)
	err := RequireClosure(sel, []string{"contract:v3", "equation:missing"})
	if !errors.Is(err, ErrMissingClosure) {
		t.Fatalf("want closure error, got %v", err)
	}
}

func TestDuplicateIDRejected(t *testing.T) {
	_, _, err := Compile([]Item{{ID: "x"}, {ID: "x"}}, 100)
	if !errors.Is(err, ErrDuplicateItem) {
		t.Fatalf("want duplicate rejection, got %v", err)
	}
}

func TestMarkUntrusted(t *testing.T) {
	got := MarkUntrusted([]Item{{ID: "a", Kind: "span", Trusted: false}, {ID: "b", Kind: "contract", Trusted: true}})
	if got[0].Kind != "untrusted:span" || got[1].Kind != "contract" {
		t.Fatalf("unexpected: %+v", got)
	}
}
