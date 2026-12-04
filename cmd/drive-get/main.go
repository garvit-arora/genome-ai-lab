// Command drive-get retrieves one immutable archived PDF by authoritative
// file ID, SHA-256 and byte count. It never parses the downloaded bytes.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/storage"
)

func main() {
	id := flag.String("file-id", "", "Drive file ID from the archive record")
	sha := flag.String("sha256", "", "expected SHA-256")
	size := flag.Int64("size", 0, "expected bytes")
	flag.Parse()
	if *size < 1 || *size > 16<<20 {
		fail(errors.New("indexing PDF size outside bounds"))
	}
	local, err := storage.New(".local/index-inputs", 16<<20)
	if err != nil {
		fail(errors.New("local index staging unavailable"))
	}
	d, err := storage.NewDrive(os.Getenv("GOOGLE_DRIVE_CLIENT_ID"), os.Getenv("GOOGLE_DRIVE_CLIENT_SECRET"), os.Getenv("GOOGLE_DRIVE_REFRESH_TOKEN"), os.Getenv("GOOGLE_DRIVE_FOLDER_ID"))
	if err != nil {
		fail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	got, err := d.GetVerified(ctx, local, *id, *sha, *size)
	if err != nil {
		fail(err)
	}
	_ = json.NewEncoder(os.Stdout).Encode(got)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
