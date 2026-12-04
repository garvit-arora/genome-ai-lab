// Command backend serves a Mongo-backed health and discovery API while an
// hourly, lease-fenced feed scheduler runs in the same process. It does not
// execute downloaded papers or generated research code.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/ailab/researchos/internal/discoverymongo"
	"github.com/ailab/researchos/internal/graphprojection"
	"github.com/ailab/researchos/internal/ingestion"
	"github.com/ailab/researchos/internal/mongostore"
	"github.com/ailab/researchos/internal/researchintake"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func main() {
	once := flag.Bool("once", false, "run one bounded discovery cycle and exit")
	maxSources := flag.Int("max-sources", len(ingestion.Sources()), "maximum due sources per cycle")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	root, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	tenant := os.Getenv("RESEARCH_TENANT_ID")
	if tenant == "" || os.Getenv("MONGODB_URI") == "" || os.Getenv("BACKEND_READ_TOKEN") == "" {
		logger.Error("backend configuration incomplete")
		os.Exit(1)
	}
	if *maxSources < 1 || *maxSources > len(ingestion.Sources()) {
		logger.Error("source batch outside bounds")
		os.Exit(2)
	}
	dbName := os.Getenv("MONGODB_DATABASE")
	if dbName == "" {
		dbName = "researchos"
	}
	store, err := mongostore.Open(root, os.Getenv("MONGODB_URI"), dbName)
	if err != nil {
		logger.Error("MongoDB unavailable")
		os.Exit(1)
	}
	defer store.Close(context.Background())
	client := ingestion.NewClient()
	defer client.CloseIdleConnections()
	poller := &discoverymongo.Poller{Store: store, TenantID: tenant, Client: client}
	if err := poller.Register(root); err != nil {
		logger.Error("discovery source registration failed")
		os.Exit(1)
	}
	var graph *graphprojection.Client
	if os.Getenv("GRAPH_URL") != "" || os.Getenv("GRAPH_WRITE_TOKEN") != "" {
		graph, err = graphprojection.NewClient(os.Getenv("GRAPH_URL"), os.Getenv("GRAPH_WRITE_TOKEN"))
		if err != nil {
			logger.Error("graph configuration invalid")
			os.Exit(1)
		}
	}
	archiveEnabled := os.Getenv("ARCHIVE_ENABLED") == "true"
	indexEnabled := os.Getenv("INDEX_ENABLED") == "true"
	archivePython := os.Getenv("ARCHIVE_PYTHON")
	if archivePython == "" {
		archivePython = "python"
	}
	if archiveEnabled {
		if os.Getenv("GOOGLE_DRIVE_CLIENT_ID") == "" || os.Getenv("GOOGLE_DRIVE_CLIENT_SECRET") == "" || os.Getenv("GOOGLE_DRIVE_REFRESH_TOKEN") == "" || os.Getenv("GOOGLE_DRIVE_FOLDER_ID") == "" || os.Getenv("RESEARCHOS_DRIVE_PUT") == "" {
			logger.Error("archive configuration incomplete")
			os.Exit(1)
		}
		if _, err := exec.LookPath(archivePython); err != nil {
			logger.Error("archive Python runtime unavailable")
			os.Exit(1)
		}
	}
	if indexEnabled {
		if os.Getenv("WORKER_ISOLATION") != "hardware" {
			logger.Error("PDF indexing requires hardware VM isolation")
			os.Exit(1)
		}
		checkCtx, checkCancel := context.WithTimeout(root, 30*time.Second)
		check := exec.CommandContext(checkCtx, archivePython, "-m", "scientific.document_ingest.index_scheduler", "--check")
		checkErr := check.Run()
		checkCancel()
		if checkErr != nil {
			logger.Error("PDF VM indexer configuration unavailable")
			os.Exit(1)
		}
	}
	runIntake := func() {
		if os.Getenv("RESEARCH_AUTO_INTAKE_ENABLED") == "false" {
			return
		}
		intakeCtx, intakeCancel := context.WithTimeout(root, 30*time.Second)
		defer intakeCancel()
		intake, intakeErr := researchintake.RunAutomatic(intakeCtx, store.Database(), tenant)
		if intakeErr != nil {
			logger.Error("research intake cycle failed", "error_class", "intake_unavailable")
		} else {
			logger.Info("research intake cycle", "created", intake.Created, "waiting_for_sources", intake.WaitingForSources, "unused_indexed_sources", intake.UnusedSources, "required_per_project", researchintake.SourcesPerManuscript)
		}
	}
	runCycle := func() error {
		ctx, cancel := context.WithTimeout(root, 45*time.Minute)
		defer cancel()
		result, err := poller.RunCycle(ctx, *maxSources)
		logger.Info("discovery cycle", "sources", result.Sources, "processed", result.Processed, "inserted", result.Inserted, "failures", result.Failures)
		if err != nil {
			logger.Error("discovery cycle incomplete")
		}
		if graph != nil {
			graphCtx, graphCancel := context.WithTimeout(root, 3*time.Minute)
			projected, graphErr := graphprojection.ProjectBatch(graphCtx, store, graph, 50)
			graphCancel()
			logger.Info("graph projection cycle", "projected", projected, "failed", graphErr != nil)
			if graphErr != nil {
				logger.Error("graph projection cycle incomplete")
			}
		}
		if archiveEnabled {
			archiveCtx, archiveCancel := context.WithTimeout(root, 12*time.Minute)
			output, archiveErr := exec.CommandContext(archiveCtx, archivePython, "-m", "scientific.document_ingest.archive_scheduler", "--limit", "2").Output()
			archiveCancel()
			if archiveErr != nil {
				logger.Error("PDF archive cycle incomplete", "error_class", "subprocess_failure")
			} else {
				var result struct {
					Archived int  `json:"archived"`
					Failed   int  `json:"failed"`
					Blocked  bool `json:"blocked_by_budget"`
				}
				if json.Unmarshal(output, &result) != nil {
					logger.Error("PDF archive result invalid")
				} else {
					logger.Info("PDF archive cycle", "archived", result.Archived, "failed", result.Failed, "blocked_by_budget", result.Blocked)
				}
			}
		}
		if indexEnabled {
			indexCtx, indexCancel := context.WithTimeout(root, 6*time.Minute)
			output, indexErr := exec.CommandContext(indexCtx, archivePython, "-m", "scientific.document_ingest.index_scheduler", "--limit", "1").Output()
			indexCancel()
			if indexErr != nil {
				logger.Error("PDF indexing cycle incomplete", "error_class", "subprocess_failure")
			} else {
				var indexed struct {
					Indexed int `json:"indexed"`
					Failed  int `json:"failed"`
				}
				if json.Unmarshal(output, &indexed) != nil {
					logger.Error("PDF indexing result invalid")
				} else {
					logger.Info("PDF indexing cycle", "indexed", indexed.Indexed, "failed", indexed.Failed)
				}
			}
			if graph != nil {
				projectionCtx, projectionCancel := context.WithTimeout(root, 2*time.Minute)
				projectionErr := exec.CommandContext(projectionCtx, archivePython, "-m", "scientific.document_ingest.project_spans").Run()
				projectionCancel()
				if projectionErr != nil {
					logger.Error("indexed span projection incomplete", "error_class", "subprocess_failure")
				}
			}
		}
		return err
	}
	if *once {
		runIntake()
		if err := runCycle(); err != nil {
			os.Exit(1)
		}
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"live"}`))
	})
	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := store.Database().Client().Ping(ctx, readpref.Primary()); err != nil {
			http.Error(w, `{"status":"unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	mux.Handle("/v1/", discoverymongo.NewReadHandler(store.Database(), tenant, os.Getenv("BACKEND_READ_TOKEN")))
	port := os.Getenv("PORT")
	address := os.Getenv("BACKEND_ADDR")
	if address == "" {
		if port != "" {
			if _, err := strconv.Atoi(port); err != nil {
				logger.Error("invalid PORT")
				os.Exit(1)
			}
			address = ":" + port
		} else {
			address = "127.0.0.1:18084"
		}
	}
	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-root.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()
	go func() {
		runIntake()
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-root.Done():
				return
			case <-ticker.C:
				runIntake()
			}
		}
	}()
	go func() {
		if err := runCycle(); err != nil && root.Err() == nil {
			logger.Warn("initial discovery cycle failed")
		}
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-root.Done():
				return
			case <-ticker.C:
				if err := runCycle(); err != nil && root.Err() == nil {
					logger.Warn("hourly discovery cycle failed")
				}
			}
		}
	}()
	logger.Info("Mongo backend listening", "address", address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("backend stopped")
		os.Exit(1)
	}
}
