// Command drive-check validates configured OAuth and archive folder read-only.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/storage"
)

func main() {
	d, err := storage.NewDrive(os.Getenv("GOOGLE_DRIVE_CLIENT_ID"), os.Getenv("GOOGLE_DRIVE_CLIENT_SECRET"), os.Getenv("GOOGLE_DRIVE_REFRESH_TOKEN"), os.Getenv("GOOGLE_DRIVE_FOLDER_ID"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	if err := d.CheckFolder(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Drive OAuth refresh and writable folder metadata check passed; no upload was made")
}
