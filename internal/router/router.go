// Package router implements capability eligibility and bounded Thompson
// sampling for model selection. Deterministic tools are always preferred by
// the calling policy; this package only ranks eligible probabilistic models.
package router

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

// Model describes a configured provider/model with an explicit pricing
// snapshot. Prices are micro-USD per million tokens; PriceKnown=false makes the
// model ineligible for paid work.
type Model struct {
	Provider            string   `json:"provider"`
	ModelID             string   `json:"model_id"`
	Capabilities        []string `json:"capabilities"`
	ContextWindow       int      `json:"context_window"`
	Privacy             string   `json:"privacy"` // public | restricted
	InputMicrosPerMTok  int64    `json:"input_micros_per_mtok"`
	OutputMicrosPerMTok int64    `json:"output_micros_per_mtok"`
	PriceKnown          bool     `json:"price_known"`
	Available           bool     `json:"available"`
}

// Task describes routing requirements and budget value.
type Task struct {
	Bucket        string   `json:"bucket"`
	Requires      []string `json:"requires"`
	ContextTokens int      `json:"context_tokens"`
	Privacy       string   `json:"privacy"`
	InputTokens   int      `json:"input_tokens"`
	OutputTokens  int      `json:"output_tokens"`
	Critical      bool     `json:"critical"`
}

// Profile is the empirical Beta-Bernoulli posterior for a model/bucket.
type Profile struct {
	Alpha       int   `json:"alpha"`
	Beta        int   `json:"beta"`
	Invocations int   `json:"invocations"`
	CostMicros  int64 `json:"cost_micros"`
	LatencyMS   int64 `json:"latency_ms"`
	Version     int   `json:"version"`
}

// Policy controls utility scoring. ValueMicros is the pre-registered value of
// one independently verified success; it is an explicit business proxy, never a
// truth claim.
type Policy struct {
	ValueMicros int64   `json:"value_micros"`
	CostWeight  float64 `json:"cost_weight"`
	MinTrials   int     `json:"min_trials"`
	Method      string  `json:"method"`
}

// Candidate is one explained routing option.
type Candidate struct {
	Model          Model   `json:"model"`
	Eligible       bool    `json:"eligible"`
	Reason         string  `json:"reason"`
	PosteriorMean  float64 `json:"posterior_mean"`
	SampledUtility float64 `json:"sampled_utility"`
	ExpectedCost   int64   `json:"expected_cost_micros"`
	Score          float64 `json:"score"`
	ObservedTrials int     `json:"observed_trials"`
	ProfileVersion int     `json:"profile_version"`
}

// Decision is the auditable routing result.
type Decision struct {
	Selected    string      `json:"selected"`
	Candidates  []Candidate `json:"candidates"`
	Method      string      `json:"method"`
	Explanation []string    `json:"explanation"`
}

var ErrNoEligibleModel = errors.New("no eligible model for task")

func estimateCost(m Model, inTokens, outTokens int) int64 {
	return (int64(inTokens)*m.InputMicrosPerMTok + int64(outTokens)*m.OutputMicrosPerMTok) / 1_000_000
}

func suffix(need []string, have []string) bool {
	set := make(map[string]bool, len(have))
	for _, h := range have {
		set[h] = true
	}
	for _, n := range need {
		if !set[n] {
			return false
		}
	}
	return true
}

func eligible(m Model, t Task) (bool, string) {
	if !m.Available {
		return false, "unavailable"
	}
	if m.ContextWindow > 0 && t.ContextTokens > m.ContextWindow {
		return false, "context window exceeded"
	}
	if t.Privacy == "restricted" && m.Privacy != "restricted" {
		return false, "privacy constraint"
	}
	if !suffix(t.Requires, m.Capabilities) {
		return false, "missing required capability"
	}
	if !m.PriceKnown {
		return false, "pricing unknown (fail closed for paid routing)"
	}
	return true, "eligible"
}

// Decide ranks models by sampled utility minus weighted cost. It uses the
// provided RNG so tests are reproducible. A critical task with no model that
// has at least MinTrials observations is still routed, but the explanation
// records the cold-start risk.
func Decide(models []Model, profiles map[string]Profile, t Task, p Policy, rng *rand.Rand) (Decision, error) {
	if p.ValueMicros <= 0 {
		p.ValueMicros = 1
	}
	if p.CostWeight <= 0 {
		p.CostWeight = 1
	}
	if p.Method == "" {
		p.Method = "thompson-beta-bernoulli/v1"
	}
	decision := Decision{Method: p.Method}
	best := -1e308
	eligibleCount := 0
	hasEmpirical := false
	for _, m := range models {
		ok, reason := eligible(m, t)
		c := Candidate{Model: m, Eligible: ok, Reason: reason}
		key := m.Provider + "/" + m.ModelID + "|" + t.Bucket
		prof, exists := profiles[key]
		if !exists {
			prof = Profile{Alpha: 1, Beta: 1}
		}
		if prof.Alpha < 1 {
			prof.Alpha = 1
		}
		if prof.Beta < 1 {
			prof.Beta = 1
		}
		c.PosteriorMean = float64(prof.Alpha) / float64(prof.Alpha+prof.Beta)
		sample := betaSample(rng, float64(prof.Alpha), float64(prof.Beta))
		c.ExpectedCost = estimateCost(m, t.InputTokens, t.OutputTokens)
		c.Score = sample*float64(p.ValueMicros) - p.CostWeight*float64(c.ExpectedCost)
		c.SampledUtility = sample
		c.ObservedTrials = prof.Invocations
		c.ProfileVersion = prof.Version
		decision.Candidates = append(decision.Candidates, c)
		if !ok {
			continue
		}
		eligibleCount++
		if c.ObservedTrials >= p.MinTrials {
			hasEmpirical = true
		}
		if c.Score > best {
			best = c.Score
			decision.Selected = m.Provider + "/" + m.ModelID
		}
	}
	if eligibleCount == 0 {
		return decision, ErrNoEligibleModel
	}
	// Deterministic, conservative tie-break: cheapest then lowest id.
	sort.SliceStable(decision.Candidates, func(i, j int) bool {
		if decision.Candidates[i].Score != decision.Candidates[j].Score {
			return decision.Candidates[i].Score > decision.Candidates[j].Score
		}
		if decision.Candidates[i].ExpectedCost != decision.Candidates[j].ExpectedCost {
			return decision.Candidates[i].ExpectedCost < decision.Candidates[j].ExpectedCost
		}
		return decision.Candidates[i].Model.ModelID < decision.Candidates[j].Model.ModelID
	})
	decision.Explanation = append(decision.Explanation,
		fmt.Sprintf("bucket=%s requires=%v context=%d", t.Bucket, t.Requires, t.ContextTokens))
	for _, c := range decision.Candidates {
		decision.Explanation = append(decision.Explanation, fmt.Sprintf(
			"%s/%s eligible=%t score=%.6f mean=%.3f cost_micros=%d trials=%d (%s)",
			c.Model.Provider, c.Model.ModelID, c.Eligible, c.Score, c.PosteriorMean, c.ExpectedCost, c.ObservedTrials, c.Reason))
	}
	if t.Critical && !hasEmpirical {
		decision.Explanation = append(decision.Explanation, "cold start: no model has minimum empirical trials; selection is exploratory")
	}
	return decision, nil
}

// Observe updates the Beta-Bernoulli posterior. A missing/delayed label must
// not be reported as success; callers pass success only after independent
// verification.
func Observe(p Profile, success bool, costMicros, latencyMS int64) Profile {
	if p.Alpha < 1 {
		p.Alpha = 1
	}
	if p.Beta < 1 {
		p.Beta = 1
	}
	if success {
		p.Alpha++
	} else {
		p.Beta++
	}
	p.Invocations++
	// Alpha is the sufficient statistic for verified success; the store keeps
	// exposure counts and costs alongside it.
	p.CostMicros += costMicros
	p.LatencyMS += latencyMS
	return p
}

// betaSample draws from Beta(a,b) via two gamma variates. Marsaglia-Tsang
// method; deterministic for a given RNG state.
func betaSample(rng *rand.Rand, a, b float64) float64 {
	x := gammaSample(rng, a)
	y := gammaSample(rng, b)
	if x+y == 0 {
		return 0.5
	}
	return x / (x + y)
}

func gammaSample(rng *rand.Rand, shape float64) float64 {
	if shape < 1 {
		// Boost: Gamma(a) = Gamma(a+1) * U^(1/a)
		u := rng.Float64()
		if u == 0 {
			u = 1e-12
		}
		return gammaSample(rng, shape+1) * math.Pow(u, 1/shape)
	}
	d := shape - 1.0/3.0
	c := 1.0 / math.Sqrt(9*d)
	for {
		x := rng.NormFloat64()
		v := 1 + c*x
		if v <= 0 {
			continue
		}
		v = v * v * v
		u := rng.Float64()
		if u == 0 {
			u = 1e-12
		}
		if u < 1-0.0331*x*x*x*x {
			return d * v
		}
		if math.Log(u) < 0.5*x*x+d*(1-v+math.Log(v)) {
			return d * v
		}
	}
}
