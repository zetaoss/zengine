package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zetaoss/zengine/goapp/app/appctx"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
)

func TestAPICachePolicy(t *testing.T) {
	mux := http.NewServeMux()
	r := New(mux, &serverctx.Context{})
	ok := func(c *serverctx.Context) { c.JSON("ok") }
	r.GET("/api/runbox/{hash}", ok)
	r.GET("/auth/redirect/{provider}", ok)
	r.GET("/api/stat/hourly", ok)
	r.GET("/api/stat/missing", func(c *serverctx.Context) { c.NotFound() })
	for path, want := range map[string]string{
		"/api/runbox/example":    "private, no-store",
		"/auth/redirect/example": "private, no-store",
		"/api/stat/hourly":       "",
		"/api/stat/missing":      "no-store",
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if got := w.Header().Get("Cache-Control"); got != want {
			t.Errorf("%s: Cache-Control = %q, want %q", path, got, want)
		}
	}
}

func TestCachePolicyBeforeAuthentication(t *testing.T) {
	mux := http.NewServeMux()
	r := New(mux, &serverctx.Context{AppContext: &appctx.AppContext{}})
	check := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if got := w.Header().Get("Cache-Control"); got != "private, no-store" {
				t.Errorf("Cache-Control before authentication = %q", got)
			}
			next.ServeHTTP(w, req)
		})
	}
	r.GET("/api/protected", func(*serverctx.Context) { t.Fatal("unauthenticated request reached handler") }, check, r.User())
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/protected", nil))
	if w.Code != http.StatusUnauthorized || w.Result().Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status = %d, headers = %v", w.Code, w.Header())
	}
}
