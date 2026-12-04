package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/store"
)

type DiscoveryStore interface {
	LocalTenantID(context.Context) (string, error)
	ListSources(context.Context, string) ([]store.Source, error)
	ListPublications(context.Context, string, int, int) ([]store.Publication, error)
	ListPublicationsKind(context.Context, string, string, int, int) ([]store.Publication, error)
	ListPublicationsSorted(context.Context, string, string, string, int, int) ([]store.Publication, error)
	SearchPublications(context.Context, string, string, string, int, int) ([]store.Publication, error)
	GetPublication(context.Context, string, string) (store.Publication, error)
	ListDiscoveryReview(context.Context, string) ([]store.DiscoveryReview, error)
	DiscoverySummary(context.Context, string) (store.DiscoverySummary, error)
	DiscoveryTimeline(context.Context, string) ([]store.DiscoveryDay, error)
}

type discoveryAPI struct {
	store     DiscoveryStore
	authorize func(string) bool
}

// EnableLocalDiscovery enables read-only access to the local tenant before
// Handler is constructed. The caller must bind the server to loopback.
func (s *Server) EnableLocalDiscovery(st DiscoveryStore, authorize func(string) bool) {
	s.discovery = &discoveryAPI{store: st, authorize: authorize}
}

func (d *discoveryAPI) tenant(w http.ResponseWriter, r *http.Request) (string, bool) {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || !d.authorize(token) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		discoveryError(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	id, err := d.store.LocalTenantID(r.Context())
	if err != nil {
		discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
		return "", false
	}
	return id, true
}

func (d *discoveryAPI) sources(w http.ResponseWriter, r *http.Request) {
	id, ok := d.tenant(w, r)
	if !ok {
		return
	}
	items, err := d.store.ListSources(r.Context(), id)
	if err != nil {
		discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (d *discoveryAPI) publications(w http.ResponseWriter, r *http.Request) {
	id, ok := d.tenant(w, r)
	if !ok {
		return
	}
	params := r.URL.Query()
	kind := params.Get("kind")
	if kind != "" && kind != "paper" && kind != "article" {
		discoveryError(w, http.StatusBadRequest, "invalid_kind")
		return
	}
	limit, offset := 50, 0
	if params.Has("limit") {
		value, err := strconv.Atoi(params.Get("limit"))
		if err != nil || value < 1 || value > 200 {
			discoveryError(w, http.StatusBadRequest, "invalid_limit")
			return
		}
		limit = value
	}
	if params.Has("offset") {
		value, err := strconv.Atoi(params.Get("offset"))
		if err != nil || value < 0 || value > 10000 {
			discoveryError(w, http.StatusBadRequest, "invalid_offset")
			return
		}
		offset = value
	}
	sortBy := params.Get("sort")
	if sortBy != "" && sortBy != "observed" && sortBy != "published" {
		discoveryError(w, http.StatusBadRequest, "invalid_sort")
		return
	}
	if params.Has("q") {
		query := strings.TrimSpace(params.Get("q"))
		if len(query) < 2 || len(query) > 100 || limit > 50 {
			discoveryError(w, http.StatusBadRequest, "invalid_query")
			return
		}
		items, err := d.store.SearchPublications(r.Context(), id, kind, query, limit, offset)
		if err != nil {
			discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
			return
		}
		writeJSON(w, http.StatusOK, items)
		return
	}
	items, err := d.store.ListPublicationsSorted(r.Context(), id, kind, sortBy, limit, offset)
	if err != nil {
		discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

var publicationID = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)

func (d *discoveryAPI) publication(w http.ResponseWriter, r *http.Request) {
	id, ok := d.tenant(w, r)
	if !ok {
		return
	}
	publication := r.PathValue("id")
	if !publicationID.MatchString(publication) {
		discoveryError(w, http.StatusBadRequest, "invalid_publication_id")
		return
	}
	item, err := d.store.GetPublication(r.Context(), id, publication)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			discoveryError(w, http.StatusNotFound, "publication_not_found")
		} else {
			discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
		}
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func discoveryError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func (d *discoveryAPI) reviews(w http.ResponseWriter, r *http.Request) {
	id, ok := d.tenant(w, r)
	if !ok {
		return
	}
	items, err := d.store.ListDiscoveryReview(r.Context(), id)
	if err != nil {
		discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (d *discoveryAPI) summary(w http.ResponseWriter, r *http.Request) {
	id, ok := d.tenant(w, r)
	if !ok {
		return
	}
	item, err := d.store.DiscoverySummary(r.Context(), id)
	if err != nil {
		discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (d *discoveryAPI) timeline(w http.ResponseWriter, r *http.Request) {
	id, ok := d.tenant(w, r)
	if !ok {
		return
	}
	items, err := d.store.DiscoveryTimeline(r.Context(), id)
	if err != nil {
		discoveryError(w, http.StatusServiceUnavailable, "discovery_unavailable")
		return
	}
	writeJSON(w, http.StatusOK, items)
}
