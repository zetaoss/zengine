// Package health serves the liveness and readiness endpoints of the worker and scheduler, which have no HTTP server of
// their own. /livez answers while the process runs; /readyz runs the given check, so a process whose dependencies are
// broken shows as not ready instead of failing its tasks unnoticed.
package health

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Listen addresses of the health servers. They differ because development runs every process in one container.
const (
	WorkerAddr    = ":8081"
	SchedulerAddr = ":8082"
)

// checkTimeout is a variable so tests can shorten it.
var checkTimeout = 3 * time.Second

// Check reports nil when the process can do its work.
type Check func(ctx context.Context) error

func Handler(ready Check) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := runCheck(r.Context(), ready); err != nil {
			write(w, http.StatusServiceUnavailable, "not ready: "+err.Error())
			return
		}
		write(w, http.StatusOK, "ok")
	})
	return mux
}

// Start listens on addr and serves the health endpoints in the background until ctx is done. It returns the
// address it listens on.
func Start(ctx context.Context, addr string, ready Check) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	srv := &http.Server{Handler: Handler(ready), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("health server stopped", "addr", addr, "err", err)
		}
	}()
	return ln.Addr().String(), nil
}

// runCheck gives up after checkTimeout even when the check ignores ctx (asynq's Ping takes none).
func runCheck(ctx context.Context, check Check) error {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- check(ctx) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func write(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
