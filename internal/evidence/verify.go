// Package evidence implements the independent statistical and protocol checks
// used by the Scientific Verification Runtime. Verdicts are always conditional:
// "supported under tested conditions" is not universal truth.
package evidence

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

const EvaluatorVersion = "svr/v1"

// Acceptance is a pre-registered decision rule, frozen in the contract.
type Acceptance struct {
	Kind      string  `json:"kind"` // relative_reduction_min | absolute_max | relative_increase_max | nonzero_effect
	Threshold float64 `json:"threshold"`
	Alpha     float64 `json:"alpha"`
	MinTrials int     `json:"min_trials"`
}

// Trial is one paired baseline/candidate observation from an identical seed and
// protocol.
type Trial struct {
	Seed      int     `json:"seed"`
	Baseline  float64 `json:"baseline"`
	Candidate float64 `json:"candidate"`
}

// Verdict is the immutable evaluation result.
type Verdict struct {
	Outcome   string     `json:"outcome"`
	Effect    float64    `json:"effect"`
	CI        [2]float64 `json:"ci"`
	Method    string     `json:"method"`
	Checks    []Check    `json:"checks"`
	Notes     []string   `json:"notes"`
	Evaluator string     `json:"evaluator"`
}

// Check records an individual protocol or statistical check.
type Check struct {
	Name   string `json:"name"`
	Status string `json:"status"` // passed | failed | warning
	Detail string `json:"detail"`
}

// Evaluate performs protocol validation first; invalid protocols never produce
// a scientific verdict. Missing seeds are a protocol violation, not a small
// sample.
func Evaluate(acc Acceptance, trials []Trial, requiredSeeds []int) Verdict {
	v := Verdict{Evaluator: EvaluatorVersion, Method: "paired-bootstrap/v1", Checks: []Check{}}
	fail := func(name, detail string) Verdict {
		v.Checks = append(v.Checks, Check{Name: name, Status: "failed", Detail: detail})
		v.Outcome = "invalid_protocol"
		v.Notes = append(v.Notes, "verdict withheld: protocol validation failed")
		return v
	}
	if acc.Alpha <= 0 || acc.Alpha >= 1 {
		return fail("acceptance.alpha", "alpha must be in (0,1)")
	}
	if acc.Kind != "relative_reduction_min" && acc.Kind != "absolute_max" &&
		acc.Kind != "relative_increase_max" && acc.Kind != "nonzero_effect" {
		return fail("acceptance.kind", "unknown acceptance kind "+acc.Kind)
	}
	if acc.MinTrials < 1 {
		return fail("acceptance.min_trials", "min_trials must be >= 1")
	}
	seen := map[int]bool{}
	for _, t := range trials {
		if seen[t.Seed] {
			return fail("protocol.seeds", fmt.Sprintf("duplicate seed %d", t.Seed))
		}
		seen[t.Seed] = true
		if math.IsNaN(t.Baseline) || math.IsNaN(t.Candidate) || math.IsInf(t.Baseline, 0) || math.IsInf(t.Candidate, 0) {
			return fail("protocol.finite", fmt.Sprintf("non-finite observation for seed %d", t.Seed))
		}
		if acc.Kind == "relative_reduction_min" && t.Baseline <= 0 {
			return fail("protocol.baseline", fmt.Sprintf("non-positive baseline for seed %d", t.Seed))
		}
	}
	if len(trials) < acc.MinTrials {
		return fail("protocol.min_trials", fmt.Sprintf("%d trials < required %d", len(trials), acc.MinTrials))
	}
	for _, s := range requiredSeeds {
		if !seen[s] {
			return fail("protocol.required_seeds", fmt.Sprintf("required seed %d missing", s))
		}
	}
	v.Checks = append(v.Checks, Check{Name: "protocol", Status: "passed", Detail: fmt.Sprintf("%d paired trials, seeds=%v", len(trials), sortedSeeds(seen))})

	effects := make([]float64, len(trials))
	for i, t := range trials {
		switch acc.Kind {
		case "relative_reduction_min":
			effects[i] = 1 - t.Candidate/t.Baseline
		case "relative_increase_max":
			effects[i] = t.Candidate/t.Baseline - 1
		case "absolute_max":
			effects[i] = t.Candidate
		case "nonzero_effect":
			effects[i] = t.Candidate - t.Baseline
		}
	}
	v.Effect = Mean(effects)
	lo, hi := bootstrapMeanCI(effects, 10000, acc.Alpha, 0xC0FFEE)
	v.CI = [2]float64{lo, hi}
	v.Checks = append(v.Checks, Check{Name: "effect_ci", Status: "passed", Detail: fmt.Sprintf("mean=%.6g CI[%.6g,%.6g] alpha=%.3f", v.Effect, lo, hi, acc.Alpha)})

	switch acc.Kind {
	case "relative_reduction_min", "relative_increase_max", "absolute_max":
		if acc.Kind == "absolute_max" {
			if hi <= acc.Threshold {
				v.Outcome = "supported"
			} else if lo > acc.Threshold {
				v.Outcome = "contradicted"
			} else {
				v.Outcome = "inconclusive"
			}
		} else {
			if lo > acc.Threshold {
				v.Outcome = "supported"
			} else if hi < acc.Threshold {
				v.Outcome = "contradicted"
			} else {
				v.Outcome = "inconclusive"
			}
		}
	case "nonzero_effect":
		if lo > 0 || hi < 0 {
			v.Outcome = "supported"
		} else {
			v.Outcome = "inconclusive"
		}
	}
	v.Notes = append(v.Notes, fmt.Sprintf("condition-scoped verdict for threshold %.6g (%s)", acc.Threshold, acc.Kind))
	return v
}

// Mean returns the arithmetic mean.
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	var s float64
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

// StdDev returns the sample standard deviation.
func StdDev(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	m := Mean(xs)
	var s float64
	for _, x := range xs {
		s += (x - m) * (x - m)
	}
	return math.Sqrt(s / float64(len(xs)-1))
}

// Quantile returns the linearly interpolated quantile q in [0,1].
func Quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	if q <= 0 {
		return Min(xs)
	}
	if q >= 1 {
		return Max(xs)
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	pos := q * float64(len(s)-1)
	lower := int(math.Floor(pos))
	upper := int(math.Ceil(pos))
	if lower == upper {
		return s[lower]
	}
	frac := pos - float64(lower)
	return s[lower]*(1-frac) + s[upper]*frac
}

func Min(xs []float64) float64 {
	m := math.Inf(1)
	for _, x := range xs {
		m = math.Min(m, x)
	}
	return m
}

func Max(xs []float64) float64 {
	m := math.Inf(-1)
	for _, x := range xs {
		m = math.Max(m, x)
	}
	return m
}

func bootstrapMeanCI(xs []float64, resamples int, alpha float64, seed uint64) (float64, float64) {
	if len(xs) == 0 {
		return math.NaN(), math.NaN()
	}
	rng := rand.New(rand.NewPCG(seed, 0x5EED))
	means := make([]float64, resamples)
	for r := 0; r < resamples; r++ {
		var sum float64
		for i := 0; i < len(xs); i++ {
			sum += xs[rng.IntN(len(xs))]
		}
		means[r] = sum / float64(len(xs))
	}
	return Quantile(means, alpha/2), Quantile(means, 1-alpha/2)
}

// Holm applies Holm-Bonferroni adjustment and returns adjusted p-values in the
// original order. Used for sweep/multiple-metric controls.
func Holm(ps []float64) []float64 {
	n := len(ps)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(i, j int) bool { return ps[idx[i]] < ps[idx[j]] })
	adj := make([]float64, n)
	running := 0.0
	for rank, i := range idx {
		val := ps[i] * float64(n-rank)
		if val > 1 {
			val = 1
		}
		if val < running {
			val = running
		}
		running = val
		adj[i] = val
	}
	return adj
}

func sortedSeeds(seen map[int]bool) []int {
	out := make([]int, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Ints(out)
	return out
}
