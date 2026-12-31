package prod

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zetaoss/zengine/goapp/server/runtime/common"
)

func TestIsAppRoute(t *testing.T) {
	t.Parallel()

	tests := map[string]bool{
		"/":                         true,
		"/forum/12":                 true,
		"/forum/12/edit":            true,
		"/tool/metric/hourly":       true,
		"/tool/stat/48h":            false,
		"/user/alice.smith":         true,
		"/user/홍길동":                 true,
		"/user/Alice%2FBob":         true,
		"/%74ool":                   true,
		"/user/Alice%2FBob/unknown": false,
		"/tool%2Fstat":              false,
		"/sitemap.xml":              false,
		"/missing/path":             false,
		"/user":                     false,
		"/forum/12/edit/more":       false,
		"/tool/unknown":             false,
		"/social-join":              false,
		"/wp-login.php":             false,
		"/_app/immutable/gone.js":   false,
		"/user/alice.smith/unknown": false,
	}
	for escapedPath, want := range tests {
		t.Run(escapedPath, func(t *testing.T) {
			t.Parallel()
			if got := isAppRoute(escapedPath); got != want {
				t.Fatalf("isAppRoute(%q) = %v, want %v", escapedPath, got, want)
			}
		})
	}
}

func TestAppRoutesMatchSvelte(t *testing.T) {
	t.Parallel()

	root := "../../../../svelte/src/routes"
	if _, err := os.Stat(root); os.IsNotExist(err) {
		t.Skip("svelte sources not available")
	}
	var want []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == "+page.svelte" || d.Name() == "+page.ts" {
			rel, err := filepath.Rel(root, filepath.Dir(p))
			if err != nil {
				return err
			}
			want = append(want, path.Clean("/"+filepath.ToSlash(rel)))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(want)
	want = slices.Compact(want)
	got := slices.Sorted(slices.Values(appRoutes))
	if !slices.Equal(got, want) {
		t.Fatalf("appRoutes = %v, svelte routes = %v", got, want)
	}
}

func TestServeInjectedIndexStatus(t *testing.T) {
	t.Parallel()

	ii := &indexInjector{index: []byte("<html><head></head></html>"), injector: &common.Injector{}}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		page := httptest.NewRecorder()
		ii.serveInjectedIndex(page, httptest.NewRequest(method, "/forum", nil), http.StatusOK)
		if page.Header().Get("Cache-Control") != "private, no-cache" {
			t.Fatal("policy-specific HTML must be private and revalidated")
		}
		w := httptest.NewRecorder()
		ii.serveInjectedIndex(w, httptest.NewRequest(method, "/missing", nil), http.StatusNotFound)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("missing route must not be cached")
		}
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", method, w.Code)
		}
	}
}

func TestRootHandlerCacheControl(t *testing.T) {
	t.Parallel()

	const (
		immutable = "public, max-age=31536000, immutable"
		chunk     = "/_app/immutable/chunks/BYUKpcdh.js"
	)
	dir := t.TempDir()
	for name, body := range map[string]string{
		"index.html":        "<html><head><title>t</title></head></html>",
		"version.json":      "{}",
		"track.js":          "track",
		"_app/version.json": "{}",
		chunk:               "chunk",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	handler, err := newRootHandler(&common.Injector{}, dir)
	if err != nil {
		t.Fatal(err)
	}
	lastModified := func(name string) string {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return info.ModTime().UTC().Format(http.TimeFormat)
	}
	longAgo := "Mon, 01 Jan 2001 00:00:00 GMT"

	tests := []struct {
		name         string
		path         string
		header       string
		value        string
		status       int
		cacheControl string
	}{
		{"hashed file", chunk, "", "", http.StatusOK, immutable},
		{"hashed file with a query", chunk + "?v=1", "", "", http.StatusOK, immutable},
		{"changed since", chunk, "If-Modified-Since", longAgo, http.StatusOK, immutable},
		{"revalidation", chunk, "If-Modified-Since", lastModified(chunk), http.StatusNotModified, immutable},
		{"failed precondition", chunk, "If-Unmodified-Since", longAgo, http.StatusPreconditionFailed, ""},
		{"trailing slash redirect", chunk + "/", "", "", http.StatusMovedPermanently, ""},
		{"directory redirect", "/_app/immutable/chunks", "", "", http.StatusMovedPermanently, ""},
		{"directory listing", "/_app/immutable/chunks/", "", "", http.StatusOK, ""},
		{"directory revalidation", "/_app/immutable/chunks/", "If-Modified-Since", lastModified("/_app/immutable/chunks"), http.StatusNotModified, ""},
		{"prefix directory", "/_app/immutable/", "", "", http.StatusOK, ""},
		{"missing hashed file", "/_app/immutable/chunks/AAAAAAAA.js", "", "", http.StatusNotFound, "no-store"},
		{"path leaving the directory", "/_app/immutable/../version.json", "", "", http.StatusOK, ""},
		{"app version file", "/_app/version.json", "", "", http.StatusOK, ""},
		{"file without a hash", "/track.js", "", "", http.StatusOK, ""},
		{"version", "/version.json", "", "", http.StatusOK, "public, max-age=300"},
		{"page", "/forum", "", "", http.StatusOK, "private, no-cache"},
	}
	for _, tt := range tests {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			t.Run(method+" "+tt.name, func(t *testing.T) {
				t.Parallel()
				r := httptest.NewRequest(method, tt.path, nil)
				if tt.header != "" {
					r.Header.Set(tt.header, tt.value)
				}
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				if w.Code != tt.status {
					t.Errorf("status = %d, want %d", w.Code, tt.status)
				}
				if got := w.Header().Get("Cache-Control"); got != tt.cacheControl {
					t.Errorf("Cache-Control = %q, want %q", got, tt.cacheControl)
				}
			})
		}
	}
}
