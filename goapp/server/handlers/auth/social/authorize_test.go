package social

import (
	"net/url"
	"testing"

	"github.com/zetaoss/zengine/goapp/server/handlers/auth/social/providers"
)

func TestBuildAuthorizeURLSelectAccount(t *testing.T) {
	for _, tc := range []struct {
		provider string
		prompt   string
	}{
		{"google", "select_account"},
		{"github", "select_account"},
		{"facebook", ""},
	} {
		p, ok := providers.Get(tc.provider)
		if !ok {
			t.Fatalf("provider %s missing", tc.provider)
		}
		for _, sel := range []bool{false, true} {
			u, err := url.Parse(p.BuildAuthorizeURL("id", "https://example.org/cb", "st", sel))
			if err != nil {
				t.Fatal(err)
			}
			want := ""
			if sel {
				want = tc.prompt
			}
			if got := u.Query().Get("prompt"); got != want {
				t.Errorf("%s selectAccount=%v: prompt = %q, want %q", tc.provider, sel, got, want)
			}
		}
	}
}

func TestReauthLevels(t *testing.T) {
	for _, ok := range []string{"ZetaLoginMethods", "ChangeCredentials", "RemoveCredentials"} {
		if !reauthLevels[ok] {
			t.Errorf("%s should be allowed", ok)
		}
	}
	for _, bad := range []string{"", "default", "zetaloginmethods", "Userlogin"} {
		if reauthLevels[bad] {
			t.Errorf("%q should not be allowed", bad)
		}
	}
}
