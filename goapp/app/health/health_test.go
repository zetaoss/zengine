package health

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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
	defer func(d time.Duration) { checkTimeout = d }(checkTimeout)
	checkTimeout = 50 * time.Millisecond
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
	addr, err := Start(ctx, "127.0.0.1:0", func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get("http://" + addr + "/livez")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	cancel()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			_ = ln.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s is still taken after cancel: %v", addr, err)
		}
	}
}

func TestStartFailsWhenAddrIsTaken(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	addr := strings.TrimPrefix(srv.URL, "http://")
	if _, err := Start(ctx, addr, func(context.Context) error { return nil }); err == nil {
		t.Fatalf("Start on taken %s succeeded", addr)
	}
}
