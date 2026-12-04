package memo

import (
	"errors"
	"testing"
)

func base() Inputs {
	return Inputs{
		CodeHash: "code1", DatasetHash: "data1", PreprocessingHash: "prep1",
		EnvironmentHash: "env1", HardwareHash: "hw1",
		Params: map[string]any{"seq": 512, "bits": 8}, Seeds: []int{3, 1, 2},
		MetricVersion: "1", ProtocolVersion: "1", ToolVersions: map[string]string{"python": "3.14.8"},
		Determinism: "deterministic",
	}
}

func TestKeyStableAndOrderIndependent(t *testing.T) {
	a, err := Key(base())
	if err != nil {
		t.Fatal(err)
	}
	in := base()
	in.Seeds = []int{1, 2, 3}
	b, err := Key(in)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("seed order changed canonical key")
	}
}

func TestKeyInvalidatedByProvenance(t *testing.T) {
	a, _ := Key(base())
	for name, mutate := range map[string]func(*Inputs){
		"code":     func(i *Inputs) { i.CodeHash = "code2" },
		"dataset":  func(i *Inputs) { i.DatasetHash = "data2" },
		"env":      func(i *Inputs) { i.EnvironmentHash = "env2" },
		"hardware": func(i *Inputs) { i.HardwareHash = "hw2" },
		"params":   func(i *Inputs) { i.Params["seq"] = 1024 },
		"protocol": func(i *Inputs) { i.ProtocolVersion = "2" },
	} {
		in := base()
		mutate(&in)
		b, err := Key(in)
		if err != nil {
			t.Fatal(err)
		}
		if a == b {
			t.Fatalf("%s change did not invalidate key", name)
		}
	}
}

func TestKeyRejectsMissingProvenance(t *testing.T) {
	in := base()
	in.EnvironmentHash = ""
	if _, err := Key(in); !errors.Is(err, ErrMissingInput) {
		t.Fatalf("want ErrMissingInput, got %v", err)
	}
}

func TestReuseIsNeverIndependent(t *testing.T) {
	if got := ClassifyReuse(true, "deterministic"); got.Independent || !got.Reused {
		t.Fatalf("unexpected: %+v", got)
	}
	if got := ClassifyReuse(false, "stochastic"); !got.Independent || got.Reused {
		t.Fatalf("unexpected: %+v", got)
	}
}
