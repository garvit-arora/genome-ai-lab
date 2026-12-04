// Command context-compile applies the Scientific Context Compiler to bounded
// candidate metadata from a scientific parser or retrieval service.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	contextcompiler "github.com/ailab/researchos/internal/context"
)

func main() {
	var request struct {
		Items             []contextcompiler.Item `json:"items"`
		TokenBudget       int                    `json:"token_budget"`
		RequiredCitations []string               `json:"required_citations"`
	}
	if err := json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&request); err != nil {
		fail(errors.New("invalid context request"))
	}
	if len(request.Items) == 0 || len(request.Items) > 100 || request.TokenBudget < 1 || request.TokenBudget > 20_000 || len(request.RequiredCitations) > 100 {
		fail(errors.New("context request outside bounds"))
	}
	for _, item := range request.Items {
		if item.Citation == "" || item.SourceHash == "" || item.Tokens < 1 || item.Tokens > 20_000 {
			fail(errors.New("context item lacks provenance or valid token cost"))
		}
	}
	manifest, selected, err := contextcompiler.Compile(request.Items, request.TokenBudget)
	if err != nil {
		fail(err)
	}
	if err := contextcompiler.RequireClosure(selected, request.RequiredCitations); err != nil {
		fail(err)
	}
	selected = contextcompiler.MarkUntrusted(selected)
	if err := json.NewEncoder(os.Stdout).Encode(struct {
		Manifest contextcompiler.Manifest `json:"manifest"`
		Selected []contextcompiler.Item   `json:"selected"`
	}{manifest, selected}); err != nil {
		fail(errors.New("context output failed"))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
