// Command drive-put archives one local PDF after local and remote hash checks.
// It is an operator command; it does not create folders or edit .env.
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
	path := flag.String("pdf", "", "path to a prepared PDF")
	flag.Parse()
	if *path == "" {
		fail(errors.New("-pdf is required"))
	}
	f, err := os.Open(*path)
	if err != nil {
		fail(errors.New("PDF unavailable"))
	}
	defer f.Close()
	var header [5]byte
	if _, err := f.Read(header[:]); err != nil || string(header[:]) != "%PDF-" {
		fail(errors.New("input is not a PDF"))
	}
	if _, err := f.Seek(0, 0); err != nil {
		fail(err)
	}
	local, err := storage.New(".local/document-artifacts", 64<<20)
	if err != nil {
		fail(err)
	}
	artifact, err := local.Put(f)
	if err != nil {
		fail(err)
	}
	d, err := storage.NewDrive(os.Getenv("GOOGLE_DRIVE_CLIENT_ID"), os.Getenv("GOOGLE_DRIVE_CLIENT_SECRET"), os.Getenv("GOOGLE_DRIVE_REFRESH_TOKEN"), os.Getenv("GOOGLE_DRIVE_FOLDER_ID"))
	if err != nil {
		fail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	remote, err := d.PutVerified(ctx, local, artifact, "application/pdf")
	if err != nil {
		fail(err)
	}
	_ = json.NewEncoder(os.Stdout).Encode(remote)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
