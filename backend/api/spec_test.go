package api

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestSpecIsValidYAMLWithPaths(t *testing.T) {
	var doc struct {
		OpenAPI string         `yaml:"openapi"`
		Paths   map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(OpenAPI, &doc); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/health", "/api/v1/catalog/meta", "/api/v1/groups", "/api/v1/indicators", "/api/v1/indicators/{code}", "/api/v1/stats/describe", "/api/v1/stats/proportions", "/api/v1/stats/compare-proportions", "/api/v1/stats/compare-means", "/api/v1/stats/correlation", "/api/v1/stats/forecast", "/api/v1/stats/correlation-matrix", "/api/v1/stats/contributions"} {
		if _, ok := doc.Paths[p]; !ok {
			t.Errorf("spec missing path %s", p)
		}
	}
}
