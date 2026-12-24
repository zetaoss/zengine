package social

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetBindCookie(t *testing.T) {
	w := httptest.NewRecorder()
	bind, err := setBindCookie(w, bindCookie)
	if err != nil {
		t.Fatal(err)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != "social_bind" || c.Path != "/" || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie = %+v", c)
	}
	if len(c.Value) != 64 {
		t.Fatalf("nonce length = %d, want 64", len(c.Value))
	}
	sum := sha256.Sum256([]byte(c.Value))
	if bind != hex.EncodeToString(sum[:]) {
		t.Fatalf("bind = %q, want SHA-256 of the cookie value", bind)
	}
	if bind == c.Value {
		t.Fatal("payload must not hold the nonce itself")
	}
}

func TestLinkBindCookieIsSeparate(t *testing.T) {
	w := httptest.NewRecorder()
	if _, err := setBindCookie(w, linkBindCookie); err != nil {
		t.Fatal(err)
	}
	cs := w.Result().Cookies()
	if len(cs) != 1 || cs[0].Name != "social_link_bind" || cs[0].Name == bindCookie {
		t.Fatalf("cookies = %v", cs)
	}
}
