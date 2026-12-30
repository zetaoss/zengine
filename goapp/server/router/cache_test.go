package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zetaoss/zengine/goapp/server/serverctx"
)

func TestAPICachePolicy(t *testing.T) {
	mux := http.NewServeMux()
	r := New(mux, &serverctx.Context{})
	ok := func(c *serverctx.Context) { c.JSON("ok") }
	r.GET("/api/runbox/{hash}", ok)
	r.GET("/api/stat/hourly", ok)
	r.GET("/api/stat/missing", func(c *serverctx.Context) { c.NotFound() })
	for path, want := range map[string]string{"/api/runbox/example": "private, no-store", "/api/stat/hourly": "", "/api/stat/missing": "no-store"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if got := w.Header().Get("Cache-Control"); got != want {
			t.Errorf("%s: Cache-Control = %q, want %q", path, got, want)
		}
	}
}
