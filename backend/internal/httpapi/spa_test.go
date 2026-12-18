package httpapi

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSPAFallbackAndAPI404(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>spa</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("js"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := newTestServerWith(t, Options{WebDir: dir})

	get := func(p string) (*http.Response, string) {
		res, err := http.Get(srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, string(b)
	}

	if res, body := get("/chi-so/B7"); res.StatusCode != 200 || !strings.Contains(body, "spa") {
		t.Fatalf("client route should fall back to index.html, got %d %q", res.StatusCode, body)
	}
	if res, _ := get("/assets/app.js"); !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatal("hashed assets should be cached long-term")
	}
	if res, _ := get("/api/v1/khong-co"); res.StatusCode != 404 {
		t.Fatalf("unknown API path must be 404, got %d", res.StatusCode)
	}
	if res, _ := get("/api/v1/indicators/B7"); res.StatusCode != 200 {
		t.Fatalf("API must still work with SPA enabled, got %d", res.StatusCode)
	}
}
