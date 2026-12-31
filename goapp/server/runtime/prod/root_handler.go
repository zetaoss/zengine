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

const (
	distDir         = "/app/svelte/dist"
	immutablePrefix = "/_app/immutable/"
)

func newRootHandler(injector *common.Injector, distDir string) (http.Handler, error) {
	fs := http.FileServer(http.Dir(distDir))
	indexInjector, err := newIndexInjector(injector, distDir)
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
		if cleanPath != "/" {
			info, exists := statDistPath(distDir, cleanPath)
			if exists {
				if strings.HasPrefix(cleanPath, immutablePrefix) && info != nil && info.Mode().IsRegular() {
					w = &immutableWriter{ResponseWriter: w}
				}
				fs.ServeHTTP(w, r)
				return
			}
		}

		status := http.StatusOK
		if !isAppRoute(path.Clean("/" + r.URL.EscapedPath())) {
			status = http.StatusNotFound
		}
		indexInjector.serveInjectedIndex(w, r, status)
	}), nil
}

type immutableWriter struct {
	http.ResponseWriter
}

func (w *immutableWriter) WriteHeader(status int) {
	if status == http.StatusOK || status == http.StatusNotModified {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *immutableWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func statDistPath(distDir, cleanPath string) (os.FileInfo, bool) {
	localPath := filepath.Join(distDir, filepath.FromSlash(strings.TrimPrefix(cleanPath, "/")))
	info, err := os.Stat(localPath)
	if err == nil {
		return info, true
	}
	// Let FileServer handle non-not-found errors (e.g. permission issues).
	return nil, !os.IsNotExist(err)
}

type indexInjector struct {
	index    []byte
	injector *common.Injector
}

func newIndexInjector(injector *common.Injector, distDir string) (*indexInjector, error) {
	indexPath := filepath.Join(distDir, "index.html")
	index, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, fmt.Errorf("read index at startup: %w", err)
	}
	if len(index) == 0 {
		return nil, errors.New("empty index payload")
	}
	return &indexInjector{index: index, injector: injector}, nil
}

func (ii *indexInjector) serveInjectedIndex(w http.ResponseWriter, r *http.Request, status int) {
	if status == http.StatusOK {
		w.Header().Set("Cache-Control", "private, no-cache")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	injected := ii.injector.InjectScript(ii.index, r)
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
