package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type checkerFunc func(context.Context) error

func (f checkerFunc) Ping(ctx context.Context) error { return f(ctx) }

func TestLivenessDoesNotDependOnDatabase(t *testing.T) {
	s := NewServer(nil, "test-version")
	s.now = func() time.Time { return time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC) }
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) || !strings.Contains(rec.Body.String(), `"version":"test-version"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestReadinessFailsClosedWithoutStore(t *testing.T) {
	rec := httptest.NewRecorder()
	NewServer(nil, "test").Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "not configured") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestReadinessDoesNotExposeDependencyError(t *testing.T) {
	checker := checkerFunc(func(context.Context) error { return errors.New("postgres://secret@db/internal") })
	rec := httptest.NewRecorder()
	NewServer(checker, "test").Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "secret") || strings.Contains(rec.Body.String(), "postgres") {
		t.Fatalf("dependency error leaked: %s", rec.Body.String())
	}
}

func TestReadinessSucceedsAfterStorePing(t *testing.T) {
	called := false
	checker := checkerFunc(func(context.Context) error { called = true; return nil })
	rec := httptest.NewRecorder()
	NewServer(checker, "test").Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusOK || !called {
		t.Fatalf("status = %d called = %t body = %s", rec.Code, called, rec.Body.String())
	}
}
