package health

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	var readyErr error
	h := Handler(func(context.Context) error { return readyErr })

	tests := []struct {
		name     string
		path     string
		readyErr error
		status   int
		body     string
	}{
		{"live while not ready", "/livez", errors.New("redis down"), http.StatusOK, "ok"},
		{"ready", "/readyz", nil, http.StatusOK, "ok"},
		{"not ready", "/readyz", errors.New("database: connection refused"), http.StatusServiceUnavailable, "not ready: database: connection refused"},
		{"unknown path", "/healthz", nil, http.StatusNotFound, "404 page not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readyErr = tt.readyErr
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			body, _ := io.ReadAll(rec.Body)
			if rec.Code != tt.status || strings.TrimSpace(string(body)) != tt.body {
				t.Fatalf("GET %s = %d %q, want %d %q", tt.path, rec.Code, body, tt.status, tt.body)
			}
		})
	}
}

func TestReadyzTimesOutSlowCheck(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	h := Handler(func(context.Context) error { <-release; return nil })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "deadline exceeded") {
		t.Fatalf("GET /readyz = %d %q, want 503 with deadline exceeded", rec.Code, rec.Body.String())
	}
}

func TestStartStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	if err := Start(ctx, "127.0.0.1:0", func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	cancel()
}

func TestStartFailsWhenAddrIsTaken(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	addr := strings.TrimPrefix(srv.URL, "http://")
	if err := Start(ctx, addr, func(context.Context) error { return nil }); err == nil {
		t.Fatalf("Start on taken %s succeeded", addr)
	}
}
