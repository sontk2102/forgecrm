package httpserver

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// StaticHandler serves the built frontend from one directory so a single
// web service can host the SPA and the API on one origin. Real asset files
// are served as-is; unknown non-API routes fall back to index.html for
// client-side routing. Directory listings are never exposed.
type StaticHandler struct {
	root  string // absolute, symlink-resolved
	index string
}

func NewStaticHandler(dir string) (*StaticHandler, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("static dir %q: %w", dir, err)
	}
	root, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("static dir %q: %w", dir, err)
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("static dir %q is not a directory", dir)
	}
	index := filepath.Join(root, "index.html")
	if info, err := os.Stat(index); err != nil || info.IsDir() {
		return nil, fmt.Errorf("static dir %q has no index.html", dir)
	}
	return &StaticHandler{root: root, index: index}, nil
}

func (h *StaticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	urlPath := r.URL.Path
	if urlPath == "/healthz" || urlPath == "/readyz" ||
		urlPath == "/api" || strings.HasPrefix(urlPath, "/api/") {
		http.NotFound(w, r)
		return
	}

	clean := path.Clean("/" + urlPath)
	if clean != "/" {
		if file, ok := h.resolve(clean); ok {
			h.serveFile(w, r, file)
			return
		}
		// A missing path that looks like an asset (has an extension) is a
		// real 404; extensionless paths are SPA routes.
		if path.Ext(clean) != "" {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, h.index)
}

// resolve maps a cleaned URL path to a regular file inside root, rejecting
// traversal and symlink escapes.
func (h *StaticHandler) resolve(urlPath string) (string, bool) {
	candidate := filepath.Join(h.root, filepath.FromSlash(strings.TrimPrefix(urlPath, "/")))
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(h.root, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	return resolved, true
}

func (h *StaticHandler) serveFile(w http.ResponseWriter, r *http.Request, file string) {
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		// Vite fingerprints asset filenames, so they can be cached forever.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	http.ServeFile(w, r, file)
}
