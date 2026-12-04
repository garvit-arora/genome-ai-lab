// Package claims implements a deterministic, testable claim compiler. It
// extracts numeric/comparative statements with exact source spans and classifies
// what is missing before an experiment contract can be approved. Model-backed
// extraction can be added behind this interface, but model output is untrusted
// input and must pass the same validation.
package claims

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const ExtractorVersion = "deterministic-numeric/v1"

// Span is an exact, hashable region of a publication version.
type Span struct {
	ID      string
	Locator string
	Text    string
}

// Quantity is a parsed numeric quantity with its original surface form.
type Quantity struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
	Raw   string  `json:"raw"`
}

// ExtractedClaim is a candidate assertion grounded in one span.
type ExtractedClaim struct {
	Statement      string            `json:"statement"`
	Kind           string            `json:"kind"` // numeric | comparative | qualitative
	MetricHint     string            `json:"metric_hint"`
	Quantity       *Quantity         `json:"quantity,omitempty"`
	Conditions     map[string]string `json:"conditions,omitempty"`
	Classification string            `json:"classification"`
	Missing        []string          `json:"missing"`
	SpanIndex      int               `json:"span_index"`
	SpanID         string            `json:"span_id"`
	SpanLocator    string            `json:"span_locator"`
	Confidence     float64           `json:"confidence"`
	Extractor      string            `json:"extractor"`
}

var numberRe = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(%|percent|mb|gb|kb|tb|ms|µs|us|s|sec|seconds|x|×|tokens?/s|tok/s|gb/s|tflops|flops|billion|million|b)\b`)
var contextRe = regexp.MustCompile(`(?i)(context(?:\s+length)?\s*(?:of|=|:)?\s*(\d[\d,]*))`)
var comparisonRe = regexp.MustCompile(`(?i)\b(compared (?:to|with)|versus|vs\.?|than|relative to|over|baseline|reduc\w*|improv\w*|outperform\w*)\b`)

var metricHints = []struct {
	key   string
	words []string
}{
	{"peak_memory", []string{"memory", "kv cache", "vram", "ram", "footprint", "gb", "mb"}},
	{"latency", []string{"latency", "time", "ms", "seconds", "faster", "speed"}},
	{"throughput", []string{"throughput", "tok/s", "tokens/s", "qps", "requests"}},
	{"accuracy", []string{"accuracy", "error", "perplexity", "f1", "auc", "recall", "precision", "quality"}},
	{"cost", []string{"cost", "cheaper", "price", "dollars", "usd"}},
	{"recall", []string{"recall@", "retrieval"}},
}

// Extract scans spans and returns deduplicated claim candidates in span order.
// It is intention-free: statements are evidence candidates, not verified facts.
func Extract(spans []Span) []ExtractedClaim {
	out := []ExtractedClaim{}
	seen := map[string]bool{}
	for idx, span := range spans {
		for _, sent := range sentences(span.Text) {
			s := strings.TrimSpace(sent)
			if len(s) < 24 || len(s) > 1200 {
				continue
			}
			key := strings.ToLower(s)
			if seen[key] {
				continue
			}
			seen[key] = true
			q := parseQuantity(s)
			kind := "qualitative"
			if q != nil {
				kind = "numeric"
				if comparisonRe.MatchString(s) {
					kind = "comparative"
				}
			}
			classification, missing := classify(s, q, kind)
			if classification == "qualitative" && kind == "qualitative" {
				// Keep only methodologically meaningful qualitative claims to
				// avoid flooding the graph with every sentence.
				if !mentionsResearchSignal(s) {
					continue
				}
			}
			out = append(out, ExtractedClaim{
				Statement:      s,
				Kind:           kind,
				MetricHint:     metricHint(s),
				Quantity:       q,
				Conditions:     conditions(s),
				Classification: classification,
				Missing:        missing,
				SpanIndex:      idx,
				SpanID:         span.ID,
				SpanLocator:    span.Locator,
				Confidence:     confidence(q, kind),
				Extractor:      ExtractorVersion,
			})
		}
	}
	return out
}

func sentences(text string) []string {
	var out []string
	start := 0
	rs := []rune(text)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c != '.' && c != '!' && c != '?' && c != '\n' {
			continue
		}
		if c == '.' && i > 0 && i+1 < len(rs) && unicode.IsDigit(rs[i-1]) && unicode.IsDigit(rs[i+1]) {
			continue // decimal point
		}
		next := i + 1
		for next < len(rs) && (rs[next] == ' ' || rs[next] == '\t' || rs[next] == '\r') {
			next++
		}
		if c == '.' && next < len(rs) && unicode.IsLower(rs[next]) {
			continue // abbreviation / mid-sentence
		}
		if s := strings.TrimSpace(string(rs[start : i+1])); s != "" {
			out = append(out, s)
		}
		start = next
		i = next - 1
	}
	if start < len(rs) {
		if s := strings.TrimSpace(string(rs[start:])); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func parseQuantity(s string) *Quantity {
	m := numberRe.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return nil
	}
	unit := strings.ToLower(m[2])
	switch unit {
	case "percent":
		unit = "%"
	case "×":
		unit = "x"
	case "sec", "seconds":
		unit = "s"
	case "tok/s", "tokens/s":
		unit = "tokens/s"
	case "billion":
		v *= 1e9
		unit = "count"
	case "million":
		v *= 1e6
		unit = "count"
	}
	return &Quantity{Value: v, Unit: unit, Raw: m[0]}
}

func metricHint(s string) string {
	low := strings.ToLower(s)
	for _, h := range metricHints {
		for _, w := range h.words {
			if strings.Contains(low, w) {
				return h.key
			}
		}
	}
	return ""
}

func conditions(s string) map[string]string {
	out := map[string]string{}
	if m := contextRe.FindStringSubmatch(s); len(m) > 2 {
		out["context_length"] = strings.ReplaceAll(m[2], ",", "")
	}
	if strings.Contains(strings.ToLower(s), "fp16") || strings.Contains(strings.ToLower(s), "float16") {
		out["precision"] = "fp16"
	}
	if strings.Contains(strings.ToLower(s), "int8") {
		out["precision"] = "int8"
	}
	return out
}

func mentionsResearchSignal(s string) bool {
	low := strings.ToLower(s)
	for _, w := range []string{"we propose", "we show", "we find", "our method", "our approach", "results show", "demonstrate", "experiment", "benchmark", "hypothesis"} {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

func classify(s string, q *Quantity, kind string) (string, []string) {
	low := strings.ToLower(s)
	if strings.Contains(low, "proprietary") || strings.Contains(low, "not released") ||
		strings.Contains(low, "internal dataset") || strings.Contains(low, "closed-source") {
		return "inaccessible", []string{"artifact_access"}
	}
	if strings.Contains(low, "wet lab") || strings.Contains(low, "clinical trial") || strings.Contains(low, "human subject") {
		return "out_of_scope", []string{"safety_domain"}
	}
	if kind == "qualitative" {
		return "qualitative", nil
	}
	missing := []string{"objective", "baseline", "metric_definition", "acceptance_rule", "protocol"}
	if len(conditions(s)) == 0 {
		missing = append(missing, "conditions")
	}
	if q == nil {
		return "underspecified", missing
	}
	if kind == "comparative" && metricHint(s) != "" {
		// Still missing an executable protocol and threshold provenance:
		// extraction never auto-approves.
		return "underspecified", missing
	}
	return "underspecified", missing
}

func confidence(q *Quantity, kind string) float64 {
	c := 0.4
	if q != nil {
		c += 0.2
	}
	if kind == "comparative" {
		c += 0.1
	}
	if c > 0.8 {
		c = 0.8
	}
	return c
}

// Metric is one locked metric definition reference.
type Metric struct {
	ID        string `json:"id"`
	Unit      string `json:"unit"`
	Direction string `json:"direction"` // lower | higher
}

// AcceptanceSpec is the frozen decision rule.
type AcceptanceSpec struct {
	Kind            string  `json:"kind"`
	Threshold       float64 `json:"threshold"`
	Alpha           float64 `json:"alpha"`
	MinTrials       int     `json:"min_trials"`
	ThresholdSource string  `json:"threshold_source"` // citation or approved:<id>
}

// ProtocolSpec pre-registers execution and analysis rules.
type ProtocolSpec struct {
	Seeds        []int  `json:"seeds"`
	StoppingRule string `json:"stopping_rule"`
	Warmup       string `json:"warmup"`
	Analysis     string `json:"analysis"`
	Evaluator    string `json:"evaluator"`
	Determinism  string `json:"determinism"`
}

// Limits are hard resource bounds enforced outside the worker.
type Limits struct {
	MaxSeconds    int   `json:"max_seconds"`
	MaxCPU        int   `json:"max_cpu_cores"`
	MaxMemoryMB   int   `json:"max_memory_mb"`
	MaxCostMicros int64 `json:"max_cost_micros"`
}

// ContractSpec is the typed experiment IR. Every executable field is explicit;
// unknown thresholds are rejected rather than invented.
type ContractSpec struct {
	SchemaVersion      string            `json:"schema_version"`
	ClaimID            string            `json:"claim_id"`
	Kind               string            `json:"kind"` // exact | independent | scaled | comparative | extension | boundary_discovery
	Objective          string            `json:"objective"`
	Baseline           string            `json:"baseline"`
	Conditions         map[string]string `json:"conditions"`
	Metrics            []Metric          `json:"metrics"`
	Acceptance         AcceptanceSpec    `json:"acceptance"`
	Protocol           ProtocolSpec      `json:"protocol"`
	Limits             Limits            `json:"limits"`
	PermittedChanges   []string          `json:"permitted_changes"`
	DatasetSplitHashes map[string]string `json:"dataset_split_hashes"`
	Environment        string            `json:"environment"`
	Evaluator          string            `json:"evaluator"`
	SafetyPolicy       string            `json:"safety_policy"`
}

var ErrInvalidContract = errors.New("invalid experiment contract")

// ValidateContract enforces the minimum executable IR. It deliberately does not
// decide whether the science is correct; that requires human approval.
func ValidateContract(c ContractSpec) error {
	var problems []string
	req := func(cond bool, msg string) {
		if !cond {
			problems = append(problems, msg)
		}
	}
	req(c.SchemaVersion != "", "schema_version")
	req(c.ClaimID != "", "claim_id")
	switch c.Kind {
	case "exact", "independent", "scaled", "comparative", "extension", "boundary_discovery":
	default:
		problems = append(problems, "kind must be one of exact|independent|scaled|comparative|extension|boundary_discovery")
	}
	req(c.Objective != "", "objective")
	req(c.Baseline != "", "baseline")
	req(len(c.Conditions) > 0, "conditions")
	req(len(c.Metrics) > 0, "metrics")
	for i, m := range c.Metrics {
		req(m.ID != "" && m.Unit != "" && (m.Direction == "lower" || m.Direction == "higher"),
			fmt.Sprintf("metrics[%d] requires id, unit and direction", i))
	}
	switch c.Acceptance.Kind {
	case "relative_reduction_min", "absolute_max", "relative_increase_max", "nonzero_effect":
	default:
		problems = append(problems, "acceptance.kind unsupported")
	}
	req(c.Acceptance.Alpha > 0 && c.Acceptance.Alpha < 1, "acceptance.alpha in (0,1)")
	req(c.Acceptance.MinTrials >= 2, "acceptance.min_trials >= 2")
	req(c.Acceptance.ThresholdSource != "", "acceptance.threshold_source (no invented thresholds)")
	req(len(c.Protocol.Seeds) > 0, "protocol.seeds")
	req(c.Protocol.StoppingRule != "", "protocol.stopping_rule")
	req(c.Protocol.Analysis != "", "protocol.analysis")
	req(c.Protocol.Determinism == "deterministic" || c.Protocol.Determinism == "stochastic", "protocol.determinism")
	req(c.Evaluator != "", "evaluator")
	req(c.Limits.MaxSeconds > 0 && c.Limits.MaxSeconds <= 86400, "limits.max_seconds in (0,86400]")
	req(c.Limits.MaxCostMicros >= 0, "limits.max_cost_micros >= 0")
	req(c.SafetyPolicy != "", "safety_policy")
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("%w: missing/invalid %s", ErrInvalidContract, strings.Join(problems, ", "))
	}
	return nil
}

// CanonicalJSON is used for spec hashing and lineage.
func CanonicalJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic)
}
