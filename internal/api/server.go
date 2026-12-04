// Package api exposes the authenticated control-plane HTTP surface.
// Health handlers are intentionally small and dependency-injected so process
// liveness remains observable while readiness fails closed on database loss.
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

const ContentTypeJSON = "application/json"

// ReadinessChecker reports whether an authoritative dependency can serve work.
type ReadinessChecker interface {
	Ping(context.Context) error
}

// Server contains immutable process metadata and injected dependencies.
type Server struct {
	checker   ReadinessChecker
	version   string
	now       func() time.Time
	discovery *discoveryAPI
}

// NewServer constructs the HTTP API. A nil checker is allowed for unit tests
// and diagnostics, but readiness then returns unavailable rather than success.
func NewServer(checker ReadinessChecker, version string) *Server {
	if version == "" {
		version = "dev"
	}
	return &Server{checker: checker, version: version, now: time.Now}
}

// Handler returns the complete HTTP routing tree for this milestone.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", s.live)
	mux.HandleFunc("GET /health/ready", s.ready)
	if s.discovery != nil {
		mux.HandleFunc("GET /v1/sources", s.discovery.sources)
		mux.HandleFunc("GET /v1/publications", s.discovery.publications)
		mux.HandleFunc("GET /v1/publications/{id}", s.discovery.publication)
		mux.HandleFunc("GET /v1/discovery/reviews", s.discovery.reviews)
		mux.HandleFunc("GET /v1/discovery/summary", s.discovery.summary)
		mux.HandleFunc("GET /v1/discovery/timeline", s.discovery.timeline)
	}
	return requestMetadata(mux)
}

type healthResponse struct {
	Status    string    `json:"status"`
	Component string    `json:"component"`
	Version   string    `json:"version"`
	Time      time.Time `json:"time"`
	Reason    string    `json:"reason,omitempty"`
}

func (s *Server) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status: "ok", Component: "control-plane", Version: s.version, Time: s.now().UTC(),
	})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	response := healthResponse{
		Status: "ready", Component: "authoritative-store", Version: s.version, Time: s.now().UTC(),
	}
	if s.checker == nil {
		response.Status = "unavailable"
		response.Reason = "authoritative store is not configured"
		writeJSON(w, http.StatusServiceUnavailable, response)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.checker.Ping(ctx); err != nil {
		response.Status = "unavailable"
		response.Reason = "authoritative store check failed"
		writeJSON(w, http.StatusServiceUnavailable, response)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func requestMetadata(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", ContentTypeJSON)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
