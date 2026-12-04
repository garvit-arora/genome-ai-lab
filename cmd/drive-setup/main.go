// Command drive-setup creates or finds the app-owned archive folder and can
// verify one explicitly selected PDF upload. It does not edit .env.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/storage"
)

func main() {
	pdfPath := flag.String("smoke-pdf", "", "path to a labeled, valid PDF for a single archive smoke test")
	flag.Parse()
	d, err := storage.NewDrive(os.Getenv("GOOGLE_DRIVE_CLIENT_ID"), os.Getenv("GOOGLE_DRIVE_CLIENT_SECRET"), os.Getenv("GOOGLE_DRIVE_REFRESH_TOKEN"), os.Getenv("GOOGLE_DRIVE_FOLDER_ID"))
	if err != nil {
		fail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	folderID, err := d.EnsureArchiveFolder(ctx)
	if err != nil {
		fail(err)
	}
	fmt.Println("Archive folder verified: https://drive.google.com/drive/folders/" + folderID)
	if *pdfPath == "" {
		return
	}
	d.FolderID = folderID
	f, err := os.Open(*pdfPath)
	if err != nil {
		fail(fmt.Errorf("smoke PDF unavailable: %w", err))
	}
	defer f.Close()
	var header [5]byte
	if _, err := f.Read(header[:]); err != nil || string(header[:]) != "%PDF-" {
		fail(fmt.Errorf("smoke input is not a PDF"))
	}
	if _, err := f.Seek(0, 0); err != nil {
		fail(err)
	}
	local, err := storage.New(".local/drive-smoke-artifacts", 2<<20)
	if err != nil {
		fail(err)
	}
	artifact, err := local.Put(f)
	if err != nil {
		fail(err)
	}
	remote, err := d.PutVerified(ctx, local, artifact, "application/pdf")
	if err != nil {
		fail(err)
	}
	fmt.Printf("Smoke PDF uploaded and downloaded for SHA-256 verification: https://drive.google.com/file/d/%s/view; sha256=%s; bytes=%d\n", remote.ID, remote.SHA256, remote.Size)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
