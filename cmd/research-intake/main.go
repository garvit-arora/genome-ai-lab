// research-intake audits the evidence-ready literature pool and optionally
// starts a 1,000-paper first-use cohort. It never calls a model or writes a paper.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ailab/researchos/internal/mongostore"
	"github.com/ailab/researchos/internal/researchintake"
)

func main() {
	start := flag.Bool("start", false, "reserve 1,000 first-use papers if eligible")
	autoCheck := flag.Bool("auto-check", false, "run the backend's automatic 1,000-source trigger once")
	topic := flag.String("topic", "", "bounded research topic (required with -start)")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	name := os.Getenv("MONGODB_DATABASE")
	if name == "" {
		name = "researchos"
	}
	store, err := mongostore.Open(ctx, os.Getenv("MONGODB_URI"), name)
	if err != nil {
		fail("MongoDB unavailable")
	}
	defer store.Close(context.Background())
	tenant := os.Getenv("RESEARCH_TENANT_ID")
	audit, err := researchintake.ReadAudit(ctx, store.Database(), tenant)
	if err != nil {
		fail("research intake audit unavailable")
	}
	fmt.Printf("catalog_sources=%d catalog_papers=%d indexed_sources=%d unused_indexed=%d reserved=%d used=%d required_per_project=%d startable_projects=%d\n",
		audit.CatalogSources, audit.CatalogPapers, audit.IndexedSources, audit.UnusedIndexedSources, audit.ReservedSources,
		audit.UsedSources, audit.SourcesPerManuscript, audit.StartableProjects)
	if *autoCheck {
		if *start {
			fail("choose either -auto-check or -start")
		}
		result, err := researchintake.RunAutomatic(ctx, store.Database(), tenant)
		if err != nil {
			fail("automatic research intake check failed")
		}
		fmt.Printf("automatic_created=%d waiting_for_sources=%d unused_indexed_sources=%d\n", result.Created, result.WaitingForSources, result.UnusedSources)
		return
	}
	if !*start {
		return
	}
	if *topic == "" {
		fail("-topic is required with -start")
	}
	if audit.StartableProjects == 0 {
		fail("research start blocked: fewer than 1,000 unused indexed articles or papers; no sources marked used")
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		fail("project identity unavailable")
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	projectID := fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
	created, err := researchintake.Start(ctx, store.Database(), researchintake.Request{TenantID: tenant, ProjectID: projectID, Topic: *topic})
	if errors.Is(err, researchintake.ErrInsufficientSources) {
		fail("research start blocked by concurrent source use or shortage; no project created")
	}
	if err != nil {
		fail("research start failed; no completion claimed")
	}
	if created {
		fmt.Printf("project_id=%s status=literature_reserved required_sources=%d used_sources=0\n", projectID, researchintake.SourcesPerManuscript)
	}
}

func fail(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }
