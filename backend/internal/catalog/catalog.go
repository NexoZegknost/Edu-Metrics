// Package catalog nạp và kiểm tra danh mục chỉ số từ data/indicators/catalog.yaml.
//
// Quy trình nạp: giải mã YAML nghiêm ngặt (tên trường sai là lỗi) → điền giá trị
// kế thừa cho thành phần → kiểm tra toàn bộ và gom mọi lỗi để người sửa danh mục
// thấy hết trong một lần chạy. Các điểm đáng ngờ nhưng không sai (vd năm gốc và chỉ
// tiêu không có phân tổ chung) được ghi vào Warnings.
package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

// CodeName là cặp mã, tên dùng trong phần meta.
type CodeName struct {
	Code string `yaml:"code" json:"code"`
	Name string `yaml:"name" json:"name"`
}

// Period là giai đoạn của bộ chỉ số; năm chỉ tiêu phải nằm trong giai đoạn.
type Period struct {
	From int `yaml:"from" json:"from"`
	To   int `yaml:"to" json:"to"`
}

// Benchmark mô tả bình quân tham chiếu (vd ĐBSCL).
type Benchmark struct {
	Name    string   `yaml:"name" json:"name"`
	Members []string `yaml:"members" json:"members"`
	Method  string   `yaml:"method" json:"method"`
}

// Meta là thông tin chung của danh mục.
type Meta struct {
	Name              string     `yaml:"name" json:"name"`
	Scope             string     `yaml:"scope" json:"scope"`
	SourceDocument    string     `yaml:"source_document" json:"source_document"`
	CatalogVersion    string     `yaml:"catalog_version" json:"catalog_version"`
	BaselineYear      string     `yaml:"baseline_year" json:"baseline_year"`
	Period            Period     `yaml:"period" json:"period"`
	DefaultUnit       string     `yaml:"default_unit" json:"default_unit"`
	AggregateScore    bool       `yaml:"aggregate_score" json:"aggregate_score"`
	MonitoringLevels  []CodeName `yaml:"monitoring_levels" json:"monitoring_levels"`
	RegionalBenchmark Benchmark  `yaml:"regional_benchmark" json:"regional_benchmark"`
}

// Catalog là danh mục chỉ số đã nạp.
type Catalog struct {
	Meta          Meta                            `yaml:"meta" json:"meta"`
	Units         map[string]domain.Unit          `yaml:"units" json:"units"`
	Breakdowns    map[string]string               `yaml:"breakdowns" json:"breakdowns"`
	Comparability map[domain.Comparability]string `yaml:"comparability_types" json:"comparability_types"`
	LeadUnitCodes map[string]string               `yaml:"lead_unit_codes" json:"lead_unit_codes"`
	Groups        []domain.Group                  `yaml:"groups" json:"groups"`
	Indicators    []domain.Indicator              `yaml:"indicators" json:"indicators"`

	// Warnings là các điểm đáng ngờ nhưng không chặn việc nạp danh mục.
	Warnings []string `yaml:"-" json:"-"`

	index map[string]int
}

// Load đọc tệp YAML tại path và kiểm tra tính nhất quán.
func Load(path string) (*Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("đọc danh mục: %w", err)
	}
	return Parse(raw)
}

// Parse phân tích nội dung YAML của danh mục.
func Parse(raw []byte) (*Catalog, error) {
	var c Catalog
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("phân tích danh mục: %w", err)
	}
	c.normalize()
	if err := c.validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// normalize điền giá trị kế thừa: chỉ số → thành phần.
func (c *Catalog) normalize() {
	for i := range c.Indicators {
		ind := &c.Indicators[i]
		if ind.Unit == "" {
			ind.Unit = c.Meta.DefaultUnit
		}
		if len(ind.Components) == 0 {
			ind.Components = []domain.Component{{Key: domain.MainComponent}}
		}
		for j := range ind.Components {
			comp := &ind.Components[j]
			if comp.Name == "" {
				comp.Name = ind.Name
			}
			if comp.Direction == "" {
				comp.Direction = ind.Direction
			}
			if comp.Unit == "" {
				comp.Unit = ind.Unit
			}
			if comp.Breakdown == nil {
				comp.Breakdown = ind.Breakdown
			}
			if comp.Breakdown == nil {
				comp.Breakdown = []string{}
			}
			if comp.Comparability == 0 {
				comp.Comparability = ind.Comparability
			}
			if comp.Supplementary == nil {
				s := ind.Supplementary
				comp.Supplementary = &s
			}
		}
		if ind.Targets == nil {
			ind.Targets = map[int]domain.Measure{}
		}
	}
}

var (
	codeRe = regexp.MustCompile(`^[A-Z][0-9]+$`)
	keyRe  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	bdRe   = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
)

type problems struct{ errs []error }

func (p *problems) add(format string, args ...any) {
	p.errs = append(p.errs, fmt.Errorf(format, args...))
}

func (c *Catalog) validate() error {
	var p problems
	c.validateLookups(&p)

	groups := map[string]bool{}
	for _, g := range c.Groups {
		if g.Code == "" || g.Name == "" {
			p.add("nhóm %q: thiếu mã hoặc tên", g.Code)
		}
		if groups[g.Code] {
			p.add("trùng mã nhóm %s", g.Code)
		}
		groups[g.Code] = true
	}

	c.index = make(map[string]int, len(c.Indicators))
	for i, ind := range c.Indicators {
		if _, dup := c.index[ind.Code]; dup {
			p.add("trùng mã chỉ số %s", ind.Code)
		}
		c.index[ind.Code] = i
		c.validateIndicator(&p, ind, groups)
	}
	return errors.Join(p.errs...)
}

func (c *Catalog) validateLookups(p *problems) {
	if c.Meta.Period.From == 0 || c.Meta.Period.To < c.Meta.Period.From {
		p.add("meta.period: giai đoạn %d-%d không hợp lệ", c.Meta.Period.From, c.Meta.Period.To)
	}
	if _, ok := c.Units[c.Meta.DefaultUnit]; !ok {
		p.add("meta.default_unit: đơn vị %q chưa khai báo trong units", c.Meta.DefaultUnit)
	}
	if len(c.Comparability) == 0 {
		p.add("comparability_types: chưa khai báo loại so sánh")
	}
	if len(c.LeadUnitCodes) == 0 {
		p.add("lead_unit_codes: chưa khai báo đơn vị chủ trì")
	}
	if _, ok := c.Breakdowns[domain.TotalKey]; !ok {
		p.add("breakdowns: thiếu mã %s", domain.TotalKey)
	}
	for code := range c.Breakdowns {
		if !bdRe.MatchString(code) {
			p.add("breakdowns: mã %q phải là chữ in hoa ASCII, số, gạch dưới", code)
		}
	}
	for code, u := range c.Units {
		if u.Name == "" {
			p.add("units.%s: thiếu tên", code)
		}
		if u.EquivalenceThreshold < 0 {
			p.add("units.%s: ngưỡng tương đương âm", code)
		}
	}
}

func (c *Catalog) validateIndicator(p *problems, ind domain.Indicator, groups map[string]bool) {
	code := ind.Code
	if !codeRe.MatchString(code) {
		p.add("%s: mã chỉ số phải dạng chữ in hoa + số (vd A1)", code)
	}
	if ind.Name == "" || ind.Formula == "" {
		p.add("%s: thiếu tên hoặc công thức", code)
	}
	if !groups[ind.Group] {
		p.add("%s: nhóm %q không tồn tại", code, ind.Group)
	}
	if !ind.Direction.Valid() {
		p.add("%s: chiều chỉ số %q không hợp lệ", code, ind.Direction)
	}
	if _, ok := c.Comparability[ind.Comparability]; !ok {
		p.add("%s: loại so sánh %d không có trong comparability_types", code, ind.Comparability)
	}
	if len(ind.LeadUnits) == 0 {
		p.add("%s: thiếu đơn vị chủ trì", code)
	}
	for _, u := range ind.LeadUnits {
		if _, ok := c.LeadUnitCodes[u]; !ok {
			p.add("%s: đơn vị chủ trì %q không xác định", code, u)
		}
	}
	if ind.Baseline.Text == "" {
		p.add("%s: thiếu mô tả năm gốc", code)
	}

	keys := map[string]bool{}
	for _, comp := range ind.Components {
		where := code + "." + comp.Key
		if !keyRe.MatchString(comp.Key) {
			p.add("%s: khóa thành phần phải là chữ thường ASCII, số, gạch dưới", where)
		}
		if keys[comp.Key] {
			p.add("%s: trùng khóa thành phần", where)
		}
		keys[comp.Key] = true
		if !comp.Direction.Valid() {
			p.add("%s: chiều %q không hợp lệ", where, comp.Direction)
		}
		if _, ok := c.Units[comp.Unit]; !ok {
			p.add("%s: đơn vị tính %q chưa khai báo trong units", where, comp.Unit)
		}
		if _, ok := c.Comparability[comp.Comparability]; !ok {
			p.add("%s: loại so sánh %d không có trong comparability_types", where, comp.Comparability)
		}
		for _, b := range comp.Breakdown {
			if _, ok := c.Breakdowns[b]; !ok {
				p.add("%s: mã phân tổ %q chưa khai báo trong breakdowns", where, b)
			}
		}
	}

	c.validateMeasure(p, ind, "baseline", ind.Baseline, false)
	for _, y := range ind.TargetYears() {
		label := fmt.Sprintf("targets.%d", y)
		if y < c.Meta.Period.From || y > c.Meta.Period.To {
			p.add("%s: %s nằm ngoài giai đoạn %d-%d", code, label, c.Meta.Period.From, c.Meta.Period.To)
		}
		m := ind.Targets[y]
		if m.Text == "" {
			p.add("%s: %s thiếu mô tả nguyên văn", code, label)
		}
		c.validateMeasure(p, ind, label, m, true)
		c.warnNoCommonKeys(ind, label, m)
	}
}

func (c *Catalog) validateMeasure(p *problems, ind domain.Indicator, label string, m domain.Measure, isTarget bool) {
	for compKey, byBreakdown := range m.Values {
		comp, ok := ind.Component(compKey)
		if !ok {
			p.add("%s: %s có thành phần %q chưa khai báo", ind.Code, label, compKey)
			continue
		}
		if isTarget && comp.MonitorOnly {
			p.add("%s: %s đặt chỉ tiêu cho thành phần chỉ theo dõi %q", ind.Code, label, compKey)
		}
		unit := c.Units[comp.Unit]
		for b, v := range byBreakdown {
			if !comp.AllowsBreakdown(b) {
				p.add("%s: %s.%s có phân tổ %q ngoài breakdown %v", ind.Code, label, compKey, b, comp.Breakdown)
			}
			if !unit.InRange(v) {
				p.add("%s: %s.%s.%s = %v ngoài miền giá trị của đơn vị %s", ind.Code, label, compKey, b, v, comp.Unit)
			}
		}
	}
}

// warnNoCommonKeys cảnh báo khi chỉ tiêu và năm gốc đều có số nhưng không có
// (thành phần, phân tổ) chung, nên không tính được tiến bộ so với năm gốc.
func (c *Catalog) warnNoCommonKeys(ind domain.Indicator, label string, target domain.Measure) {
	if !ind.Baseline.Quantified() || !target.Quantified() {
		return
	}
	for comp, bs := range target.Values {
		for b := range bs {
			if _, ok := ind.Baseline.Values.Get(comp, b); ok {
				return
			}
		}
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: năm gốc và %s không có phân tổ chung, chưa so được với nhau", ind.Code, label))
	sort.Strings(c.Warnings)
}

// Get trả về chỉ số theo mã.
func (c *Catalog) Get(code string) (domain.Indicator, bool) {
	i, ok := c.index[code]
	if !ok {
		return domain.Indicator{}, false
	}
	return c.Indicators[i], true
}

// HasGroup cho biết mã nhóm có tồn tại không.
func (c *Catalog) HasGroup(code string) bool {
	for _, g := range c.Groups {
		if g.Code == code {
			return true
		}
	}
	return false
}

// ByGroup trả về các chỉ số thuộc nhóm.
func (c *Catalog) ByGroup(group string) []domain.Indicator {
	out := []domain.Indicator{}
	for _, ind := range c.Indicators {
		if ind.Group == group {
			out = append(out, ind)
		}
	}
	return out
}
