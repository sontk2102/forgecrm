package httpserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestStatic(t *testing.T) http.Handler {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"index.html":       "<html>forgecrm-spa</html>",
		"assets/app-1.js":  "console.log(1)",
		"assets/style.css": "body{}",
		"favicon.ico":      "icon",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Secret outside the static root for traversal checks.
	if err := os.WriteFile(filepath.Join(filepath.Dir(root), "secret.txt"), []byte("topsecret"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler, err := NewStaticHandler(root)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestStaticServesIndexAndAssets(t *testing.T) {
	h := newTestStatic(t)
	if rec := get(t, h, "/"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "forgecrm-spa") {
		t.Fatalf("root: %d %s", rec.Code, rec.Body.String())
	}
	rec := get(t, h, "/assets/app-1.js")
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("asset: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset cache header missing: %s", rec.Header().Get("Cache-Control"))
	}
}

func TestStaticSPAFallback(t *testing.T) {
	h := newTestStatic(t)
	for _, route := range []string{"/contacts", "/deals/abc-123", "/settings/team"} {
		if rec := get(t, h, route); rec.Code != 200 ||
			!strings.Contains(rec.Body.String(), "forgecrm-spa") {
			t.Fatalf("spa route %s: %d", route, rec.Code)
		}
	}
}

func TestStaticRejectsAPIHealthAndMissingAssets(t *testing.T) {
	h := newTestStatic(t)
	for _, route := range []string{"/api/v1/contacts", "/healthz", "/readyz", "/assets/missing.js"} {
		if rec := get(t, h, route); rec.Code != http.StatusNotFound {
			t.Fatalf("%s should 404, got %d", route, rec.Code)
		}
	}
}

func TestStaticBlocksTraversal(t *testing.T) {
	h := newTestStatic(t)
	for _, route := range []string{"/../secret.txt", "/assets/../../secret.txt", "/%2e%2e/secret.txt"} {
		rec := get(t, h, route)
		if strings.Contains(rec.Body.String(), "topsecret") {
			t.Fatalf("traversal %s leaked secret", route)
		}
	}
}

func TestNewStaticHandlerRequiresIndex(t *testing.T) {
	if _, err := NewStaticHandler(t.TempDir()); err == nil {
		t.Fatal("expected error without index.html")
	}
}
