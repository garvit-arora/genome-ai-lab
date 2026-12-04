package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ailab/researchos/internal/store"
)

type discoveryFixture struct {
	tenantLookups int
	pages         int
	reviews       int
	searchLimit   int
	searchOffset  int
}

func (f *discoveryFixture) LocalTenantID(context.Context) (string, error) {
	f.tenantLookups++
	return "local-tenant", nil
}

func (*discoveryFixture) ListSources(context.Context, string) ([]store.Source, error) {
	return []store.Source{}, nil
}

func (f *discoveryFixture) ListPublications(_ context.Context, tenant string, limit, offset int) ([]store.Publication, error) {
	if tenant == "local-tenant" && limit == 2 && offset == 3 {
		f.pages++
	}
	return []store.Publication{}, nil
}

func (f *discoveryFixture) ListPublicationsKind(ctx context.Context, tenant, _ string, limit, offset int) ([]store.Publication, error) {
	return f.ListPublications(ctx, tenant, limit, offset)
}

func (f *discoveryFixture) ListPublicationsSorted(ctx context.Context, tenant, _, _ string, limit, offset int) ([]store.Publication, error) {
	return f.ListPublications(ctx, tenant, limit, offset)
}

func (f *discoveryFixture) SearchPublications(_ context.Context, _, _, _ string, limit, offset int) ([]store.Publication, error) {
	f.searchLimit, f.searchOffset = limit, offset
	return []store.Publication{}, nil
}

func (*discoveryFixture) GetPublication(context.Context, string, string) (store.Publication, error) {
	return store.Publication{}, nil
}

func TestDiscoveryAuthorizationAndPagination(t *testing.T) {
	st := &discoveryFixture{}
	server := NewServer(nil, "test")
	server.EnableLocalDiscovery(st, func(token string) bool { return token == "test-token" })
	handler := server.Handler()
	for _, tc := range []struct {
		path, auth string
		status     int
	}{
		{"/v1/sources", "", http.StatusUnauthorized},
		{"/v1/publications", "Bearer wrong", http.StatusUnauthorized},
		{"/v1/publications?limit=201", "Bearer test-token", http.StatusBadRequest},
		{"/v1/publications?q=a", "Bearer test-token", http.StatusBadRequest},
		{"/v1/publications?q=quantization", "Bearer test-token", http.StatusOK},
		{"/v1/publications?kind=paper&q=graph&limit=25&offset=24", "Bearer test-token", http.StatusOK},
		{"/v1/publications/bad-id", "Bearer test-token", http.StatusBadRequest},
		{"/v1/publications/00000000-0000-0000-0000-000000000001", "Bearer wrong", http.StatusUnauthorized},
		{"/v1/publications/00000000-0000-0000-0000-000000000001", "Bearer test-token", http.StatusOK},
		{"/v1/publications?limit=2&offset=3&tenant=other", "Bearer test-token", http.StatusOK},
		{"/v1/discovery/reviews", "", http.StatusUnauthorized},
		{"/v1/discovery/reviews?tenant=other", "Bearer test-token", http.StatusOK},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Header.Set("Authorization", tc.auth)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%s got %d, want %d", tc.path, rec.Code, tc.status)
		}
	}
	if st.tenantLookups != 8 || st.pages != 1 || st.reviews != 1 || st.searchLimit != 25 || st.searchOffset != 24 {
		t.Fatalf("tenant lookups=%d, matching pages=%d, matching review reads=%d", st.tenantLookups, st.pages, st.reviews)
	}
}

func (f *discoveryFixture) ListDiscoveryReview(_ context.Context, tenant string) ([]store.DiscoveryReview, error) {
	if tenant == "local-tenant" {
		f.reviews++
	}
	return []store.DiscoveryReview{}, nil
}

func (*discoveryFixture) DiscoverySummary(context.Context, string) (store.DiscoverySummary, error) {
	return store.DiscoverySummary{Publications: 2}, nil
}

func (*discoveryFixture) DiscoveryTimeline(context.Context, string) ([]store.DiscoveryDay, error) {
	return []store.DiscoveryDay{}, nil
}
