package social

import (
	"net/url"
	"testing"

	"github.com/zetaoss/zengine/goapp/app/config"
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

func TestBuildAuthorizeURLScope(t *testing.T) {
	for provider, want := range map[string]string{"google": "openid", "github": "", "facebook": "public_profile"} {
		p, ok := providers.Get(provider)
		if !ok {
			t.Fatalf("provider %s missing", provider)
		}
		u, err := url.Parse(p.BuildAuthorizeURL("id", "https://example.org/cb", "st", false))
		if err != nil {
			t.Fatal(err)
		}
		if got := u.Query().Get("scope"); got != want {
			t.Errorf("%s: scope = %q, want %q", provider, got, want)
		}
	}
}

func TestPendingKeyMatchesExtension(t *testing.T) {
	if got := pendingKey("facebook", "123"); got != "socialpending:facebook:123" {
		t.Errorf("pendingKey = %q", got)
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

func TestProviderConfigNeedsCredentials(t *testing.T) {
	cfg := &config.Config{}
	cfg.App.AppURL = "https://example.org"
	cfg.OAuth.GoogleClientID = "id"
	cfg.OAuth.GoogleClientSecret = "secret"
	cfg.OAuth.GithubClientID = "id"
	cfg.OAuth.FacebookClientSecret = "secret"
	for provider, want := range map[string]bool{"google": true, "github": false, "facebook": false, "myspace": false} {
		cred, ok := providerConfig(cfg, provider)
		if ok != want {
			t.Errorf("providerConfig(%s) ok = %v, want %v", provider, ok, want)
		}
		if ok && cred.RedirectURL != "https://example.org/auth/callback/"+provider {
			t.Errorf("providerConfig(%s) redirect = %q", provider, cred.RedirectURL)
		}
	}
}
