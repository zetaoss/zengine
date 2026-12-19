package prod

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/zetaoss/zengine/goapp/server/runtime/common"
)

const distDir = "/app/svelte/dist"

func newRootHandler(injector *common.Injector) (http.Handler, error) {
	fs := http.FileServer(http.Dir(distDir))
	indexInjector, err := newIndexInjector(distDir, injector)
	if err != nil {
		return nil, err
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		cleanPath := path.Clean("/" + r.URL.Path)
		if cleanPath == "/version.json" {
			// Every page footer requests it, so let browsers and shared caches absorb the traffic.
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		if cleanPath != "/" && distPathExists(cleanPath) {
			fs.ServeHTTP(w, r)
			return
		}

		status := http.StatusOK
		if !isAppRoute(path.Clean("/" + r.URL.EscapedPath())) {
			status = http.StatusNotFound
		}
		indexInjector.serveInjectedIndex(w, r, status)
	}), nil
}

func distPathExists(cleanPath string) bool {
	localPath := filepath.Join(distDir, filepath.FromSlash(strings.TrimPrefix(cleanPath, "/")))
	_, err := os.Stat(localPath)
	if err == nil {
		return true
	}
	// Let FileServer handle non-not-found errors (e.g. permission issues).
	return !os.IsNotExist(err)
}

type indexInjector struct {
	index []byte
	// pages holds the prerendered HTML of the routes that have one (<route>.html in dist).
	pages    map[string][]byte
	injector *common.Injector
}

func newIndexInjector(dir string, injector *common.Injector) (*indexInjector, error) {
	indexPath := filepath.Join(dir, "index.html")
	index, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, fmt.Errorf("read index at startup: %w", err)
	}
	if len(index) == 0 {
		return nil, errors.New("empty index payload")
	}
	pages := map[string][]byte{}
	for _, route := range appRoutes {
		if route == "/" || strings.Contains(route, "[") {
			continue
		}
		page, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(route)+".html"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read prerendered page at startup: %w", err)
		}
		pages[route] = page
	}
	return &indexInjector{index: index, pages: pages, injector: injector}, nil
}

func (ii *indexInjector) serveInjectedIndex(w http.ResponseWriter, r *http.Request, status int) {
	html, ok := ii.pages[path.Clean("/"+r.URL.Path)]
	if !ok {
		html = ii.index
	}
	injected := ii.injector.InjectScript(html, r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(injected)))
		w.WriteHeader(status)
		return
	}
	w.WriteHeader(status)
	if _, err := w.Write(injected); err != nil {
		slog.Error("index write err", "err", err)
	}
}
