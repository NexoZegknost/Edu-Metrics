package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/catalog"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newTestServerWith(t, Options{})
}

func newTestServerWith(t *testing.T, opts Options) *httptest.Server {
	t.Helper()
	c, err := catalog.Load(filepath.Join("..", "..", "..", "data", "indicators", "catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewServer(c, slog.New(slog.NewTextHandler(io.Discard, nil)), opts))
	t.Cleanup(srv.Close)
	return srv
}

func TestEndpoints(t *testing.T) {
	srv := newTestServer(t)
	cases := map[string]int{
		"/health":               200,
		"/api/v1/groups":        200,
		"/api/v1/indicators":    200,
		"/api/v1/indicators/b7": 200,
		"/api/v1/indicators/Z9": 404,
	}
	for path, want := range cases {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("%s: status %d, want %d", path, res.StatusCode, want)
		}
		if res.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: missing security headers", path)
		}
	}
}

func TestIndicatorsByGroup(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Get(srv.URL + "/api/v1/indicators?group=a")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var items []map[string]any
	if err := json.NewDecoder(res.Body).Decode(&items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 8 {
		t.Fatalf("group A: got %d indicators, want 8", len(items))
	}
}
