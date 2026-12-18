package catalog

import (
	"path/filepath"
	"testing"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

func load(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load(filepath.Join("..", "..", "..", "data", "indicators", "catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCatalogStructure(t *testing.T) {
	c := load(t)
	if len(c.Groups) != 7 || len(c.Indicators) != 41 {
		t.Fatalf("want 7 groups / 41 indicators, got %d / %d", len(c.Groups), len(c.Indicators))
	}
	sizes := map[string]int{}
	comp := map[domain.Comparability]int{}
	inverse := []string{}
	for _, i := range c.Indicators {
		sizes[i.Group]++
		comp[i.Comparability]++
		if i.Direction == domain.Inverse {
			inverse = append(inverse, i.Code)
		}
	}
	wantSizes := map[string]int{"A": 8, "B": 8, "C": 4, "D": 6, "E": 5, "F": 5, "G": 5}
	for g, n := range wantSizes {
		if sizes[g] != n {
			t.Errorf("group %s: want %d, got %d", g, n, sizes[g])
		}
	}
	wantComp := map[domain.Comparability]int{1: 4, 2: 20, 3: 11, 4: 6}
	for k, n := range wantComp {
		if comp[k] != n {
			t.Errorf("comparability %d: want %d, got %d", k, n, comp[k])
		}
	}
	if len(inverse) != 2 || inverse[0] != "A2" || inverse[1] != "G1" {
		t.Errorf("inverse indicators: got %v", inverse)
	}
}

func TestLookup(t *testing.T) {
	c := load(t)
	b7, ok := c.Get("B7")
	if !ok || b7.Name != "Tỷ lệ tốt nghiệp THPT" || b7.Baseline.Values["total"] != 98.84 {
		t.Fatalf("unexpected B7: %+v", b7)
	}
	if len(c.ByGroup("C")) != 4 {
		t.Error("group C should have 4 indicators")
	}
}

func TestRejectsDuplicateCodes(t *testing.T) {
	raw := []byte(`
groups: [{code: A, name: x}]
indicators:
  - {code: A1, group: A, name: x, formula: x, direction: positive, comparability: 1}
  - {code: A1, group: A, name: y, formula: y, direction: positive, comparability: 1}
`)
	if _, err := Parse(raw); err == nil {
		t.Fatal("expected duplicate code error")
	}
}
