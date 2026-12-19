package prod

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zetaoss/zengine/goapp/server/runtime/common"
)

func TestIsAppRoute(t *testing.T) {
	t.Parallel()

	tests := map[string]bool{
		"/":                         true,
		"/forum/12":                 true,
		"/forum/12/edit":            true,
		"/tool/metric/48h":          true,
		"/tool/stat/48h":            true,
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
		w := httptest.NewRecorder()
		ii.serveInjectedIndex(w, httptest.NewRequest(method, "/missing", nil), http.StatusNotFound)
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", method, w.Code)
		}
	}
}

func TestServePrerenderedPage(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for name, body := range map[string]string{
		"index.html": "<title>index</title>",
		"terms.html": "<title>terms</title>",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ii, err := newIndexInjector(dir, &common.Injector{})
	if err != nil {
		t.Fatal(err)
	}
	for target, want := range map[string]string{"/terms": "terms", "/terms/": "terms", "/forum": "index"} {
		w := httptest.NewRecorder()
		ii.serveInjectedIndex(w, httptest.NewRequest(http.MethodGet, target, nil), http.StatusOK)
		body := w.Body.String()
		if !strings.HasPrefix(body, "<title>"+want+"</title>") || !strings.Contains(body, "window.ZCONF=") {
			t.Errorf("GET %s = %q, want the %s page with ZCONF", target, body, want)
		}
	}
}
