package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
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

func get(t *testing.T, url string, hdr ...string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, b
}

func TestEndpoints(t *testing.T) {
	srv := newTestServer(t)
	cases := map[string]int{
		"/health":                     200,
		"/api/v1/openapi.yaml":        200,
		"/api/v1/catalog/meta":        200,
		"/api/v1/groups":              200,
		"/api/v1/indicators":          200,
		"/api/v1/indicators?group=b":  200,
		"/api/v1/indicators?group=zz": 400,
		"/api/v1/indicators/b7":       200,
		"/api/v1/indicators/Z9":       404,
		"/api/v1/khong-co":            404,
	}
	for path, want := range cases {
		res, body := get(t, srv.URL+path)
		if res.StatusCode != want {
			t.Errorf("%s: status %d, want %d", path, res.StatusCode, want)
		}
		if res.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: missing security headers", path)
		}
		if res.Header.Get(RequestIDHeader) == "" {
			t.Errorf("%s: missing request id", path)
		}
		if want >= 400 {
			if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
				t.Errorf("%s: content-type %q, want problem+json", path, ct)
			}
			var p Problem
			if err := json.Unmarshal(body, &p); err != nil || p.Status != want || p.Title == "" || p.RequestID == "" {
				t.Errorf("%s: bad problem body %s (%v)", path, body, err)
			}
		}
	}
}

func TestIndicatorsByGroup(t *testing.T) {
	srv := newTestServer(t)
	_, body := get(t, srv.URL+"/api/v1/indicators?group=a")
	var items []map[string]any
	if err := json.Unmarshal(body, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 8 {
		t.Fatalf("group A: got %d indicators, want 8", len(items))
	}
}

func TestIndicatorShape(t *testing.T) {
	srv := newTestServer(t)
	_, body := get(t, srv.URL+"/api/v1/indicators/A2")
	var ind struct {
		Targets    map[string]struct{ Values map[string]map[string]float64 } `json:"targets"`
		Components []struct{ Key, Direction, Unit string }                   `json:"components"`
	}
	if err := json.Unmarshal(body, &ind); err != nil {
		t.Fatal(err)
	}
	if ind.Targets["2027"].Values["main"]["TH"] != 0.04 {
		t.Fatalf("A2 targets.2027.main.TH: %s", body)
	}
	if len(ind.Components) != 1 || ind.Components[0].Key != "main" || ind.Components[0].Direction != "inverse" ||
		ind.Components[0].Unit != "percent" {
		t.Fatalf("A2 components: %+v", ind.Components)
	}
}

func TestCatalogETag(t *testing.T) {
	srv := newTestServer(t)
	res, _ := get(t, srv.URL+"/api/v1/indicators")
	etag := res.Header.Get("ETag")
	if etag == "" || res.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("want ETag + no-cache, got %q %q", etag, res.Header.Get("Cache-Control"))
	}
	res, body := get(t, srv.URL+"/api/v1/indicators", "If-None-Match", etag)
	if res.StatusCode != http.StatusNotModified || len(body) != 0 {
		t.Fatalf("want 304 without body, got %d (%d bytes)", res.StatusCode, len(body))
	}
	if res, _ := get(t, srv.URL+"/api/v1/indicators", "If-None-Match", `"khac"`); res.StatusCode != 200 {
		t.Fatalf("stale etag must give 200, got %d", res.StatusCode)
	}
	if res, _ := get(t, srv.URL+"/health"); res.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("non-catalog endpoints keep no-store")
	}
}

func TestRequestIDPropagation(t *testing.T) {
	srv := newTestServer(t)
	res, _ := get(t, srv.URL+"/health", RequestIDHeader, "proxy-abc-12345")
	if got := res.Header.Get(RequestIDHeader); got != "proxy-abc-12345" {
		t.Fatalf("valid incoming id must be kept, got %q", got)
	}
	res, _ = get(t, srv.URL+"/health", RequestIDHeader, "bad id; <script>")
	if got := res.Header.Get(RequestIDHeader); got == "" || strings.Contains(got, " ") {
		t.Fatalf("unsafe incoming id must be replaced, got %q", got)
	}
}

func TestPanicReturnsProblem(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	h := chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("bí mật nội bộ") }),
		requestID, accessLog(log), recoverer(log))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != 500 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if strings.Contains(rec.Body.String(), "bí mật") {
		t.Fatal("panic detail leaked to client")
	}
	if !strings.Contains(logs.String(), "status=500") {
		t.Fatalf("access log missing: %s", logs.String())
	}
}

func TestWriteJSONEncodeErrorIs500(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	rec := httptest.NewRecorder()
	writeJSON(rec, httptest.NewRequest(http.MethodGet, "/x", nil), log, 200, map[string]float64{"x": math.Inf(1)})
	if rec.Code != 500 {
		t.Fatalf("unencodable body must give 500, got %d: %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	writeCacheableJSON(rec, httptest.NewRequest(http.MethodGet, "/x", nil), log, math.NaN())
	if rec.Code != 500 {
		t.Fatalf("unencodable cacheable body must give 500, got %d", rec.Code)
	}
}
