// mongo-check verifies the target operational database without printing secrets.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/mongostore"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	name := os.Getenv("MONGODB_DATABASE")
	if name == "" {
		name = "researchos"
	}
	store, err := mongostore.Open(ctx, os.Getenv("MONGODB_URI"), name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "MongoDB readiness failed:", err)
		os.Exit(1)
	}
	defer store.Close(context.Background())
	fmt.Println("MongoDB primary reachable; operational migration has not been run")
}
