package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zetaoss/zengine/goapp/app/config"
)

func TestFetchUserFreshChecksMediaWikiEveryTime(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Cookie") != "session=test" {
			t.Error("session cookie was not forwarded")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"query":{"userinfo":{"id":42,"name":"Test"}}}`))
	}))
	defer server.Close()
	cfg := &config.Config{}
	cfg.App.APIServer = server.URL
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", "session=test")
	for range 2 {
		user, ok := FetchUserFresh(req, cfg)
		if !ok || user.ID != 42 {
			t.Fatalf("fresh lookup: user=%v ok=%v", user, ok)
		}
	}
	if calls != 2 {
		t.Fatalf("MediaWiki called %d times; expected 2", calls)
	}
}
