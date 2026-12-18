package catalog

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

var update = flag.Bool("update", false, "ghi lại testdata/summary.golden.json theo danh mục hiện tại")

var catalogPath = filepath.Join("..", "..", "..", "data", "indicators", "catalog.yaml")

func load(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// ---- Bất biến: luôn đúng với mọi danh mục hợp lệ, không cần sửa khi danh mục đổi.

func TestInvariants(t *testing.T) {
	c := load(t)
	if len(c.Indicators) == 0 || len(c.Groups) == 0 {
		t.Fatal("danh mục rỗng")
	}
	for _, ind := range c.Indicators {
		if len(ind.Components) == 0 {
			t.Errorf("%s: phải có ít nhất một thành phần sau khi nạp", ind.Code)
		}
		for _, comp := range ind.Components {
			if comp.Direction == "" || comp.Unit == "" || comp.Supplementary == nil || comp.Breakdown == nil {
				t.Errorf("%s.%s: thành phần chưa được điền đủ giá trị kế thừa: %+v", ind.Code, comp.Key, comp)
			}
		}
		for _, y := range ind.TargetYears() {
			if y < c.Meta.Period.From || y > c.Meta.Period.To {
				t.Errorf("%s: năm chỉ tiêu %d ngoài giai đoạn", ind.Code, y)
			}
		}
	}
	if _, err := json.Marshal(c.Indicators); err != nil {
		t.Fatalf("danh mục phải JSON hóa được: %v", err)
	}
}

func TestLookup(t *testing.T) {
	c := load(t)
	b7, ok := c.Get("B7")
	if !ok || b7.Name != "Tỷ lệ tốt nghiệp THPT" {
		t.Fatalf("unexpected B7: %+v", b7)
	}
	if v, ok := b7.Baseline.Values.Get(domain.MainComponent, domain.TotalKey); !ok || v != 98.84 {
		t.Fatalf("B7 baseline main/TOTAL = %v, %v", v, ok)
	}
	if !b7.HasTarget(2027) || b7.HasTarget(2028) {
		t.Fatal("B7 chỉ có chỉ tiêu lượng hóa năm 2027")
	}
	if _, ok := c.Get("Z9"); ok {
		t.Fatal("Z9 không tồn tại")
	}
	if !c.HasGroup("C") || c.HasGroup("Z") || len(c.ByGroup("C")) == 0 {
		t.Fatal("tra cứu nhóm sai")
	}
}

// Các thành phần nghịch nằm trong chỉ số thuận (H2 của báo cáo đánh giá).
func TestInverseComponentsInsidePositiveIndicators(t *testing.T) {
	c := load(t)
	for code, key := range map[string]string{"B2": "chua_hoan_thanh", "B3": "chua_dat", "B4": "chua_dat", "D3": "khong_ht"} {
		ind, _ := c.Get(code)
		comp, ok := ind.Component(key)
		if !ok || ind.Direction != domain.Positive || comp.Direction != domain.Inverse || !comp.MonitorOnly {
			t.Errorf("%s.%s: want inverse monitor-only component of positive indicator, got %+v", code, key, comp)
		}
	}
	b8, _ := c.Get("B8")
	if comp, _ := b8.Component("diem_tb"); comp.Unit != "index" {
		t.Errorf("B8.diem_tb unit = %q, want index", comp.Unit)
	}
	g3, _ := c.Get("G3")
	if b, _ := g3.Component("b"); b.Comparability != 4 {
		t.Errorf("G3.b comparability = %d, want 4", b.Comparability)
	}
}

// ---- Ảnh chụp có chủ đích: đổi danh mục thì chạy `go test ./internal/catalog -update`
// rồi xem diff của testdata/summary.golden.json trong review.

type summary struct {
	Indicators    int            `json:"indicators"`
	Groups        map[string]int `json:"groups"`
	Comparability map[string]int `json:"comparability"`
	Inverse       []string       `json:"inverse_components"`
	TargetYears   map[string]int `json:"target_years_quantified"`
	Warnings      []string       `json:"warnings"`
}

func summarize(c *Catalog) summary {
	s := summary{Indicators: len(c.Indicators), Groups: map[string]int{}, Comparability: map[string]int{},
		Inverse: []string{}, TargetYears: map[string]int{}, Warnings: c.Warnings}
	if s.Warnings == nil {
		s.Warnings = []string{}
	}
	for _, ind := range c.Indicators {
		s.Groups[ind.Group]++
		s.Comparability[fmt.Sprint(ind.Comparability)]++
		for _, comp := range ind.Components {
			if comp.Direction == domain.Inverse {
				s.Inverse = append(s.Inverse, ind.Code+"."+comp.Key)
			}
		}
		for _, y := range ind.TargetYears() {
			if ind.HasTarget(y) {
				s.TargetYears[fmt.Sprint(y)]++
			}
		}
	}
	sort.Strings(s.Inverse)
	return s
}

func TestSummarySnapshot(t *testing.T) {
	got, err := json.MarshalIndent(summarize(load(t)), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	golden := filepath.Join("testdata", "summary.golden.json")
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != string(got) {
		t.Errorf("tóm tắt danh mục đã đổi; nếu có chủ đích, chạy go test ./internal/catalog -update\n--- got\n%s", got)
	}
}

// ---- Kiểm tra lỗi.

const validHeader = `
meta: { name: x, period: { from: 2026, to: 2030 }, default_unit: percent }
units: { percent: { name: "%", equivalence_threshold: 0.5, min: 0, max: 100 } }
breakdowns: { TOTAL: "Toàn bộ", TH: "Tiểu học" }
comparability_types: { 1: "a", 2: "b" }
lead_unit_codes: { GDPT: "Phòng GDPT" }
groups: [{code: A, name: x}]
`

func parseWith(indicators string) error {
	_, err := Parse([]byte(validHeader + "indicators:\n" + indicators))
	return err
}

func TestValidMinimalCatalog(t *testing.T) {
	err := parseWith(`
  - code: A1
    group: A
    name: x
    formula: x
    direction: inverse
    comparability: 1
    breakdown: [TH]
    lead_units: [GDPT]
    baseline: { text: x, values: { main: { TH: 1.0, TOTAL: 0.9 } } }
    targets: { 2027: { text: x, values: { main: { TH: 0.5 } } }, 2028: { text: y } }
`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRejectsInvalid(t *testing.T) {
	const tpl = "  - {code: A1, group: A, name: x, formula: x, direction: positive, comparability: 1, lead_units: [GDPT]%s}\n"
	ind := func(extra string) string {
		if !strings.Contains(extra, "baseline") {
			extra += ", baseline: {text: x}"
		}
		return fmt.Sprintf(tpl, extra)
	}
	cases := map[string]struct{ yaml, wantErr string }{
		"duplicate code": {ind("") + ind(""), "trùng mã chỉ số"},
		"unknown field":  {ind(", target2027: {text: x}"), "target2027"},
		"unknown group":  {strings.Replace(ind(""), "group: A", "group: Z", 1), "nhóm"},
		"bad comparability": {strings.Replace(ind(""), "comparability: 1", "comparability: 9", 1),
			"loại so sánh 9"},
		"unknown lead unit": {strings.Replace(ind(""), "[GDPT]", "[XYZ]", 1), "đơn vị chủ trì"},
		"no lead unit":      {strings.Replace(ind(""), "[GDPT]", "[]", 1), "thiếu đơn vị chủ trì"},
		"empty formula":     {strings.Replace(ind(""), "formula: x", "formula: ''", 1), "công thức"},
		"breakdown key not declared": {ind(", baseline: {text: x, values: {main: {THCS: 1}}}"),
			"ngoài breakdown"},
		"unknown breakdown code": {ind(", breakdown: [XX]"), "chưa khai báo trong breakdowns"},
		"unknown component":      {ind(", baseline: {text: x, values: {abc: {TOTAL: 1}}}"), "thành phần \"abc\""},
		"percent out of range":   {ind(", baseline: {text: x, values: {main: {TOTAL: 101}}}"), "ngoài miền"},
		"year outside period":    {ind(", targets: {2035: {text: x}}"), "ngoài giai đoạn"},
		"target text missing":    {ind(", targets: {2027: {values: {main: {TOTAL: 1}}}}"), "thiếu mô tả"},
		"unknown unit":           {ind(", unit: points"), "đơn vị tính \"points\""},
		"target on monitor-only": {ind(", components: [{key: k, monitor_only: true}], targets: {2027: {text: x, values: {k: {TOTAL: 1}}}}"),
			"chỉ theo dõi"},
		"duplicate component": {ind(", components: [{key: k}, {key: k}]"), "trùng khóa thành phần"},
		"bad component key":   {ind(", components: [{key: K-1}]"), "khóa thành phần"},
	}
	for name, c := range cases {
		err := parseWith(c.yaml)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: want error containing %q, got %v", name, c.wantErr, err)
		}
	}
}

func TestReportsAllErrorsAtOnce(t *testing.T) {
	err := parseWith(`
  - {code: A1, group: Z, name: x, formula: x, direction: up, comparability: 9, lead_units: [XYZ], baseline: {text: x}}
`)
	if err == nil {
		t.Fatal("want error")
	}
	for _, want := range []string{"nhóm", "chiều", "loại so sánh", "đơn vị chủ trì"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q: %v", want, err)
		}
	}
}

func TestRejectsBadHeader(t *testing.T) {
	_, err := Parse([]byte(`
meta: { name: x, period: { from: 2030, to: 2026 }, default_unit: pct }
breakdowns: { th: "x" }
groups: [{code: A, name: x}, {code: A, name: y}]
`))
	if err == nil {
		t.Fatal("want error")
	}
	for _, want := range []string{"meta.period", "default_unit", "comparability_types", "lead_unit_codes",
		"thiếu mã TOTAL", "chữ in hoa", "trùng mã nhóm"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q: %v", want, err)
		}
	}
}

func TestWarnsWhenBaselineAndTargetShareNoKey(t *testing.T) {
	c, err := Parse([]byte(validHeader + `indicators:
  - code: A1
    group: A
    name: x
    formula: x
    direction: positive
    comparability: 1
    breakdown: [TH]
    lead_units: [GDPT]
    baseline: { text: x, values: { main: { TOTAL: 50 } } }
    targets: { 2027: { text: x, values: { main: { TH: 60 } } } }
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Warnings) != 1 || !strings.Contains(c.Warnings[0], "A1") {
		t.Fatalf("warnings = %v", c.Warnings)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "none.yaml")); err == nil {
		t.Fatal("want error")
	}
}

func FuzzParse(f *testing.F) {
	raw, err := os.ReadFile(catalogPath)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(raw)
	f.Add([]byte(validHeader))
	f.Fuzz(func(t *testing.T, data []byte) {
		c, err := Parse(data)
		if err != nil {
			return
		}
		// Danh mục đã qua kiểm tra phải tra cứu và JSON hóa được.
		for _, ind := range c.Indicators {
			if _, ok := c.Get(ind.Code); !ok {
				t.Fatalf("Get(%s) failed", ind.Code)
			}
		}
		if _, err := json.Marshal(c.Indicators); err != nil {
			t.Fatal(err)
		}
	})
}
