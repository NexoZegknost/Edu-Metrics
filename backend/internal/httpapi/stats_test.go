package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func postJSON(t *testing.T, url, body string) (*http.Response, map[string]any) {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return res, out
}

func TestStatsEndpoints(t *testing.T) {
	srv := newTestServer(t)
	cases := []struct {
		path, body string
		keys       []string
	}{
		{"/api/v1/stats/describe",
			`{"values":[70,72,74,75,76,77,78,80,82,30],"weights":[30,40,35,50,45,40,38,42,36,20],"labels":["a","b","c","d","e","f","g","h","i","j"]}`,
			[]string{"summary", "mean_ci", "weighted_mean", "histogram", "outliers", "ranking"}},
		{"/api/v1/stats/proportions",
			`{"units":[{"label":"X1","numerator":900,"denominator":1000},{"label":"X2","numerator":16,"denominator":20},{"label":"X3","numerator":700,"denominator":1000}],"target":90}`,
			[]string{"funnel", "homogeneity", "q_values"}},
		{"/api/v1/stats/compare-proportions",
			`{"a":{"label":"2024","numerator":50,"denominator":100},"b":{"label":"2023","numerator":30,"denominator":100}}`,
			[]string{"difference_pp", "difference_ci", "test"}},
		{"/api/v1/stats/compare-means", `{"a":[85,90,78,92,88,76],"b":[70,75,80,72,68]}`,
			[]string{"difference", "cohen_d", "test"}},
		{"/api/v1/stats/correlation", `{"x":[1,2,3,4,5],"y":[2,4,5,4,5]}`,
			[]string{"pearson", "spearman", "fit"}},
		{"/api/v1/stats/forecast",
			`{"points":[{"x":2021,"y":88},{"x":2022,"y":89.5},{"x":2023,"y":90.2},{"x":2024,"y":91.6},{"x":2025,"y":92.4}],"horizon":[2026,2027],"scale":"logit","target":95}`,
			[]string{"fit", "trend", "points", "fitted"}},
		{"/api/v1/stats/correlation-matrix",
			`{"variables":[{"name":"a","values":[1,2,3,4]},{"name":"b","values":[2,1,4,3]},{"name":"c","values":[4,3,2,1]}],"method":"spearman"}`,
			[]string{"r", "p", "q", "names"}},
		{"/api/v1/stats/contributions",
			`{"before":[{"label":"A","numerator":80,"denominator":100}],"after":[{"label":"A","numerator":90,"denominator":100}]}`,
			[]string{"before", "after", "change", "units"}},
	}
	for _, c := range cases {
		res, out := postJSON(t, srv.URL+c.path, c.body)
		if res.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d, body %v", c.path, res.StatusCode, out)
			continue
		}
		for _, k := range c.keys {
			if _, ok := out[k]; !ok {
				t.Errorf("%s: thiếu trường %q", c.path, k)
			}
		}
	}
}

func TestStatsErrorsAreProblemJSON(t *testing.T) {
	srv := newTestServer(t)
	cases := map[string]struct {
		body   string
		status int
	}{
		"/api/v1/stats/describe":            {`{"values":[]}`, 422},
		"/api/v1/stats/correlation":         {`{"x":[1,2],"y":[1]}`, 422},
		"/api/v1/stats/compare-proportions": {`{"a":{"numerator":5,"denominator":2},"b":{"numerator":1,"denominator":2}}`, 422},
		"/api/v1/stats/forecast":            {`{"points":[],"unknown":1}`, 400},
		"/api/v1/stats/proportions":         {`{"units":[{"numerator":1,"denominator":2}],"confidence":1.5}`, 422},
	}
	for path, c := range cases {
		res, out := postJSON(t, srv.URL+path, c.body)
		if res.StatusCode != c.status {
			t.Errorf("%s: status %d, want %d", path, res.StatusCode, c.status)
		}
		if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
			t.Errorf("%s: content-type %q", path, ct)
		}
		if out["detail"] == nil || out["title"] == nil {
			t.Errorf("%s: thiếu title/detail: %v", path, out)
		}
	}
}

func TestStatsGetIsNotServed(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Get(srv.URL + "/api/v1/stats/describe")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	// Bắt lỗi GET nhầm: route GET /api/ chung trả 404 dạng problem+json.
	if res.StatusCode == http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/problem+json") {
		t.Errorf("GET status %d, content-type %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
}
