package login

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/zetaoss/zengine/goapp/server/serverctx"
)

func TestRedirect(t *testing.T) {
	for _, in := range []url.Values{
		{},
		{"returnto": {"대문"}, "returntoquery": {"action=history&limit=5"}},
		{"returnto": {":/forum?page=2&q=A&B"}},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/login?"+in.Encode()+"&error=x&title=Other", nil)
		Redirect(&serverctx.Context{W: w, R: r})
		if w.Code != http.StatusFound || w.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("status = %d, headers = %v", w.Code, w.Header())
		}
		u, err := url.Parse(w.Header().Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		in.Set("title", "특수:로그인")
		if u.Host != "" || u.Path != "/w/index.php" || u.Query().Encode() != in.Encode() {
			t.Errorf("Location = %s, want query %s", u, in.Encode())
		}
	}
}
