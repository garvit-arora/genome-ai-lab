package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ailab/researchos/internal/api"
	"github.com/ailab/researchos/internal/config"
	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/store"
)

var version = "dev"

func main() {
	migrate := flag.Bool("migrate", true, "apply pending database migrations before serving")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuration rejected", "error", err)
		os.Exit(1)
	}

	root, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := db.Open(root, cfg.DatabaseURL, int32(cfg.MaxConcurrent+2))
	if err != nil {
		logger.Error("authoritative store unavailable")
		os.Exit(1)
	}
	defer pool.Close()

	if *migrate {
		applied, err := db.Migrate(root, pool)
		if err != nil {
			logger.Error("database migration failed", "error", err)
			os.Exit(1)
		}
		logger.Info("database migrations complete", "applied", applied)
	}

	server := api.NewServer(pool, version)
	server.EnableLocalDiscovery(store.New(pool), func(secret string) bool {
		_, allowed := cfg.Authenticate(secret)
		return allowed
	})
	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-root.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("HTTP shutdown failed", "error", err)
		}
	}()

	logger.Info("control plane listening", "address", cfg.Addr, "version", version)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("HTTP server stopped", "error", err)
		os.Exit(1)
	}
}
