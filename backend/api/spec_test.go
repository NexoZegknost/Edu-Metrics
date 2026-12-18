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
	for _, p := range []string{"/health", "/api/v1/catalog/meta", "/api/v1/groups", "/api/v1/indicators", "/api/v1/indicators/{code}"} {
		if _, ok := doc.Paths[p]; !ok {
			t.Errorf("spec missing path %s", p)
		}
	}
}
