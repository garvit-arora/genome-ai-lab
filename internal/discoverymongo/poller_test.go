package discoverymongo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStableIdentityIsDeterministicAndScoped(t *testing.T) {
	a := stableUUID("tenant-a", "arxiv:2612.02458")
	if len(a) != 36 || a != stableUUID("tenant-a", "arxiv:2612.02458") {
		t.Fatal("unstable publication identity")
	}
	if a == stableUUID("tenant-b", "arxiv:2612.02458") || a == stableUUID("tenant-a", "arxiv:2612.02459") {
		t.Fatal("identity collision across scope")
	}
}

func TestPollerRequiresConfiguredStore(t *testing.T) {
	p := &Poller{TenantID: "tenant", Client: &http.Client{}}
	if _, err := p.RunCycle(context.Background(), 1); err == nil {
		t.Fatal("accepted missing Mongo store")
	}
}

func TestReadHandlerRejectsUnauthenticatedRequestsBeforeDatabase(t *testing.T) {
	h := NewReadHandler(nil, "tenant", "secret")
	for _, path := range []string{"/v1/publications", "/v1/sources", "/v1/discovery/summary"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s returned %d", path, w.Code)
		}
	}
}
