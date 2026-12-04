// Package memo implements canonical content-addressed cache keys for
// deterministic experiment reuse. Key equality is the only reuse proof;
// cache hits never count as independent scientific replication.
package memo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// SchemaVersion is part of every key; bump it when canonicalisation changes.
const SchemaVersion = "memo-key/v1"

// Inputs are all factors that can change a scientific observation.
type Inputs struct {
	CodeHash          string            `json:"code_hash"`
	DatasetHash       string            `json:"dataset_hash"`
	PreprocessingHash string            `json:"preprocessing_hash"`
	EnvironmentHash   string            `json:"environment_hash"`
	HardwareHash      string            `json:"hardware_hash"`
	Params            map[string]any    `json:"params"`
	Seeds             []int             `json:"seeds"`
	MetricVersion     string            `json:"metric_version"`
	ProtocolVersion   string            `json:"protocol_version"`
	ToolVersions      map[string]string `json:"tool_versions"`
	Determinism       string            `json:"determinism"` // deterministic | stochastic
}

var ErrMissingInput = errors.New("missing required memo input")

// Key returns the canonical SHA-256 key. Required provenance fields must be
// present: an absent code or dataset hash is never treated as equivalent.
func Key(in Inputs) (string, error) {
	if in.CodeHash == "" || in.DatasetHash == "" || in.EnvironmentHash == "" ||
		in.HardwareHash == "" || in.MetricVersion == "" || in.ProtocolVersion == "" {
		return "", fmt.Errorf("%w: code, dataset, environment, hardware, metric and protocol", ErrMissingInput)
	}
	if in.Determinism != "deterministic" && in.Determinism != "stochastic" {
		return "", fmt.Errorf("%w: determinism must be deterministic or stochastic", ErrMissingInput)
	}
	seeds := append([]int(nil), in.Seeds...)
	sort.Ints(seeds)
	in.Seeds = seeds
	if in.Params == nil {
		in.Params = map[string]any{}
	}
	if in.ToolVersions == nil {
		in.ToolVersions = map[string]string{}
	}
	payload := struct {
		Schema string `json:"schema"`
		Inputs
	}{Schema: SchemaVersion, Inputs: in}
	// encoding/json sorts map keys, giving a stable canonical form for our
	// restricted JSON-compatible parameter space.
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// CacheOutcome records how a run may be reused. Independent is always false for
// cache hits; reuse is an efficiency claim, not replication.
type CacheOutcome struct {
	Reused      bool
	Independent bool
	Reason      string
}

// ClassifyReuse is the single place that decides reuse semantics.
func ClassifyReuse(hit bool, determinism string) CacheOutcome {
	if !hit {
		return CacheOutcome{Reused: false, Independent: true, Reason: "fresh execution"}
	}
	return CacheOutcome{
		Reused:      true,
		Independent: false,
		Reason:      "exact cache key match; reuse excludes independent replication (" + determinism + ")",
	}
}
