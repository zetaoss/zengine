package login

import (
	"net/http"
	"net/url"

	"github.com/zetaoss/zengine/goapp/server/serverctx"
)

const pageTitle = "특수:로그인"

func URL(q url.Values) string {
	out := "/w/index.php?title=" + url.QueryEscape(pageTitle)
	if len(q) > 0 {
		out += "&" + q.Encode()
	}
	return out
}

func Redirect(c *serverctx.Context) {
	q := url.Values{}
	for _, key := range []string{"returnto", "returntoquery"} {
		if value := c.R.URL.Query().Get(key); value != "" {
			q.Set(key, value)
		}
	}
	c.W.Header().Set("Cache-Control", "private, no-store")
	http.Redirect(c.W, c.R, URL(q), http.StatusFound)
}
