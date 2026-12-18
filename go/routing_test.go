package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestValidateRouteSpecsRejectsBadTables(t *testing.T) {
	if err := validateRouteSpecs([]routeSpec{{pattern: "", handler: http.NotFoundHandler()}}); err == nil {
		t.Fatal("expected empty pattern error")
	}
	if err := validateRouteSpecs([]routeSpec{
		{pattern: "GET /api/healthz", handler: http.NotFoundHandler()},
		{pattern: "GET /api/healthz", handler: http.NotFoundHandler()},
	}); err == nil {
		t.Fatal("expected duplicate pattern error")
	}
	if err := validateRouteSpecs([]routeSpec{{pattern: "GET /api/healthz"}}); err == nil {
		t.Fatal("expected nil handler error")
	}
}

func TestProtectedRoutesRequireAuth(t *testing.T) {
	ac := apiConf{
		logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		rateLimiter: newTokenBucketRateLimiter(100, time.Minute),
	}
	mux, err := ac.configureRoutes()
	if err != nil {
		t.Fatalf("configureRoutes: %v", err)
	}
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPut, "/api/users"},
		{http.MethodPost, "/api/chirps"},
		{http.MethodDelete, "/api/chirps/00000000-0000-0000-0000-000000000000"},
		{http.MethodPost, "/api/refresh"},
		{http.MethodPost, "/api/revoke"},
		{http.MethodPost, "/api/polka/webhooks"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: got %d, want 401", tc.method, tc.path, rec.Code)
		}
	}
}

func TestRateLimiterEvictsIdleEntriesAndCapsSize(t *testing.T) {
	now := time.Unix(0, 0)
	clock := func() time.Time { return now }
	limiter := newTokenBucketRateLimiterWithOptions(10, time.Minute, 3, 2*time.Minute, time.Minute, clock)

	for _, key := range []string{"a", "b", "c", "d"} {
		limiter.allow(key)
	}
	if len(limiter.clients) > 3 {
		t.Fatalf("client map grew to %d entries, want <= 3", len(limiter.clients))
	}

	now = now.Add(3 * time.Minute)
	limiter.allow("e")
	if len(limiter.clients) != 1 {
		t.Fatalf("expected idle entries to be pruned, got %d entries", len(limiter.clients))
	}
}
