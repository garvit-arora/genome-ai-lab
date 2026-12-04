package router

import (
	"errors"
	"math/rand/v2"
	"testing"
)

func models() []Model {
	return []Model{
		{Provider: "local", ModelID: "small", Capabilities: []string{"text", "json"}, ContextWindow: 32000, Privacy: "restricted", PriceKnown: true, Available: true,
			InputMicrosPerMTok: 150_000, OutputMicrosPerMTok: 600_000},
		{Provider: "cloud", ModelID: "frontier", Capabilities: []string{"text", "json", "vision"}, ContextWindow: 200000, Privacy: "public", PriceKnown: true, Available: true,
			InputMicrosPerMTok: 3_000_000, OutputMicrosPerMTok: 15_000_000},
		{Provider: "cloud", ModelID: "unpriced", Capabilities: []string{"text"}, ContextWindow: 100000, Privacy: "public", PriceKnown: false, Available: true},
		{Provider: "local", ModelID: "offline", Capabilities: []string{"text"}, ContextWindow: 8000, Privacy: "restricted", PriceKnown: true, Available: false},
	}
}

func TestEligibilityFailClosed(t *testing.T) {
	task := Task{Bucket: "extract", Requires: []string{"json"}, ContextTokens: 30000, Privacy: "restricted", InputTokens: 1000, OutputTokens: 500}
	d, err := Decide(models(), map[string]Profile{}, task, Policy{ValueMicros: 1_000_000}, rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatal(err)
	}
	eligible := map[string]bool{}
	for _, c := range d.Candidates {
		eligible[c.Model.ModelID] = c.Eligible
	}
	if eligible["frontier"] {
		t.Fatal("privacy leak: public model eligible for restricted task")
	}
	if eligible["unpriced"] {
		t.Fatal("unknown pricing must fail closed")
	}
	if eligible["offline"] {
		t.Fatal("unavailable model must be ineligible")
	}
	if !eligible["small"] {
		t.Fatal("local model should be eligible")
	}
	if d.Selected != "local/small" {
		t.Fatalf("selected = %s", d.Selected)
	}
}

func TestNoEligibleModel(t *testing.T) {
	_, err := Decide(models(), nil, Task{Bucket: "video", Requires: []string{"video"}, Privacy: "restricted"}, Policy{}, rand.New(rand.NewPCG(1, 2)))
	if !errors.Is(err, ErrNoEligibleModel) {
		t.Fatalf("want ErrNoEligibleModel, got %v", err)
	}
}

func TestBanditConvergesOnMeasuredSuccess(t *testing.T) {
	ms := []Model{
		{Provider: "p", ModelID: "reliable", Capabilities: []string{"text"}, ContextWindow: 10000, Privacy: "public", PriceKnown: true, Available: true, InputMicrosPerMTok: 100, OutputMicrosPerMTok: 100},
		{Provider: "p", ModelID: "flaky", Capabilities: []string{"text"}, ContextWindow: 10000, Privacy: "public", PriceKnown: true, Available: true, InputMicrosPerMTok: 100, OutputMicrosPerMTok: 100},
	}
	profiles := map[string]Profile{}
	for i := 0; i < 40; i++ {
		profiles["p/reliable|t"] = Observe(profiles["p/reliable|t"], true, 0, 0)
		profiles["p/flaky|t"] = Observe(profiles["p/flaky|t"], false, 0, 0)
	}
	selected := 0
	for seed := uint64(0); seed < 100; seed++ {
		d, err := Decide(ms, profiles, Task{Bucket: "t", Requires: []string{"text"}, Privacy: "public"}, Policy{ValueMicros: 1_000}, rand.New(rand.NewPCG(seed, 9)))
		if err != nil {
			t.Fatal(err)
		}
		if d.Selected == "p/reliable" {
			selected++
		}
	}
	if selected < 90 {
		t.Fatalf("bandit did not converge: %d/100", selected)
	}
}

func TestDecideDeterministicForSeed(t *testing.T) {
	task := Task{Bucket: "t", Requires: []string{"text"}, Privacy: "public", InputTokens: 1000, OutputTokens: 100}
	a, _ := Decide(models(), nil, task, Policy{ValueMicros: 1_000_000}, rand.New(rand.NewPCG(7, 7)))
	b, _ := Decide(models(), nil, task, Policy{ValueMicros: 1_000_000}, rand.New(rand.NewPCG(7, 7)))
	if a.Selected != b.Selected {
		t.Fatalf("nondeterministic selection: %s vs %s", a.Selected, b.Selected)
	}
	if len(a.Explanation) == 0 {
		t.Fatal("routing decision must be explainable")
	}
}
