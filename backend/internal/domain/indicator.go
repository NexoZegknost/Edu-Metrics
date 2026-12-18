// Package domain định nghĩa mô hình miền của bộ chỉ số chất lượng giáo dục.
//
// Mô hình gồm bốn tầng (ADR 0004):
//
//	Chỉ số (Indicator)
//	  └─ Thành phần (Component): chiều, đơn vị tính, phân tổ, có/không có chỉ tiêu
//	       └─ Phân tổ (breakdown): mã chuẩn dùng chung (TOTAL, TH, THCS, THPT, L1, TOAN...)
//	Giá trị (Measure): năm gốc và chỉ tiêu theo từng năm, đánh địa chỉ bằng (thành phần, phân tổ)
package domain

import "sort"

// Direction là chiều của chỉ số hoặc thành phần.
type Direction string

const (
	// Positive: càng cao càng tốt.
	Positive Direction = "positive"
	// Inverse: chỉ số nghịch, càng thấp càng tốt (bỏ học, kỷ luật, tỷ lệ chưa đạt).
	Inverse Direction = "inverse"
)

// Valid cho biết chiều có hợp lệ không.
func (d Direction) Valid() bool { return d == Positive || d == Inverse }

// Comparability là loại chỉ số theo khả năng so sánh với ĐBSCL và cả nước.
// Tập giá trị hợp lệ do danh mục khai báo (comparability_types), không cứng trong mã.
type Comparability int

// MonitoringLevel là cấp độ theo dõi.
type MonitoringLevel string

const (
	LevelProvince MonitoringLevel = "province" // toàn tỉnh
	LevelCommune  MonitoringLevel = "commune"  // xã, phường, đặc khu
	LevelSchool   MonitoringLevel = "school"   // cơ sở giáo dục
)

// TotalKey là mã phân tổ "toàn bộ"; luôn hợp lệ với mọi thành phần.
const TotalKey = "TOTAL"

// MainComponent là khóa thành phần mặc định của chỉ số chỉ có một thành phần.
const MainComponent = "main"

// Values là giá trị số theo thành phần rồi theo phân tổ: values[thành_phần][phân_tổ].
type Values map[string]map[string]float64

// Get trả về giá trị tại (thành phần, phân tổ).
func (v Values) Get(component, breakdown string) (float64, bool) {
	x, ok := v[component][breakdown]
	return x, ok
}

// Measure là giá trị ghi nguyên văn từ văn bản, kèm giá trị số nếu đã lượng hóa.
type Measure struct {
	Text   string `yaml:"text" json:"text"`
	Values Values `yaml:"values" json:"values,omitempty"`
}

// Quantified cho biết giá trị đã được lượng hóa thành số hay chưa.
func (m Measure) Quantified() bool {
	for _, b := range m.Values {
		if len(b) > 0 {
			return true
		}
	}
	return false
}

// Group là nhóm chỉ số (A..G).
type Group struct {
	Code string `yaml:"code" json:"code"`
	Name string `yaml:"name" json:"name"`
	Note string `yaml:"note" json:"note,omitempty"`
}

// Unit là đơn vị tính của thành phần, khai báo trong danh mục (units).
type Unit struct {
	Name   string `yaml:"name" json:"name"`
	Symbol string `yaml:"symbol" json:"symbol,omitempty"`
	// EquivalenceThreshold: |G| <= ngưỡng thì coi là tương đương. Không khai báo = 0.
	EquivalenceThreshold float64 `yaml:"equivalence_threshold" json:"equivalence_threshold"`
	// Min, Max: miền giá trị hợp lệ (vd 0..100 với tỷ lệ %); nil = không giới hạn.
	Min *float64 `yaml:"min" json:"min,omitempty"`
	Max *float64 `yaml:"max" json:"max,omitempty"`
}

// InRange kiểm tra v có nằm trong miền giá trị của đơn vị.
func (u Unit) InRange(v float64) bool {
	return (u.Min == nil || v >= *u.Min) && (u.Max == nil || v <= *u.Max)
}

// Component là một thành phần đo được của chỉ số. Trường để trống được kế thừa
// từ chỉ số khi nạp danh mục, nên sau khi nạp mọi trường đều đã có giá trị.
type Component struct {
	Key           string        `yaml:"key" json:"key"`
	Name          string        `yaml:"name" json:"name"`
	Direction     Direction     `yaml:"direction" json:"direction"`
	Unit          string        `yaml:"unit" json:"unit"`
	Breakdown     []string      `yaml:"breakdown" json:"breakdown"`
	Comparability Comparability `yaml:"comparability" json:"comparability"`
	Supplementary *bool         `yaml:"supplementary" json:"supplementary"`
	// MonitorOnly: thành phần chỉ theo dõi, không đặt chỉ tiêu (vd "kèm tỷ lệ chưa đạt").
	MonitorOnly bool `yaml:"monitor_only" json:"monitor_only"`
}

// AllowsBreakdown cho biết mã phân tổ có thuộc thành phần không (TOTAL luôn hợp lệ).
func (c Component) AllowsBreakdown(key string) bool {
	if key == TotalKey {
		return true
	}
	for _, b := range c.Breakdown {
		if b == key {
			return true
		}
	}
	return false
}

// Indicator là một chỉ số trong bộ chỉ số.
//
// Direction, Unit, Breakdown, Comparability, Supplementary ở cấp chỉ số là giá trị
// mặc định cho các thành phần. Chỉ số không khai báo components có đúng một thành
// phần "main" kế thừa toàn bộ các giá trị này.
type Indicator struct {
	Code             string          `yaml:"code" json:"code"`
	Group            string          `yaml:"group" json:"group"`
	Name             string          `yaml:"name" json:"name"`
	Formula          string          `yaml:"formula" json:"formula"`
	Direction        Direction       `yaml:"direction" json:"direction"`
	Unit             string          `yaml:"unit" json:"unit"`
	Comparability    Comparability   `yaml:"comparability" json:"comparability"`
	Supplementary    bool            `yaml:"supplementary" json:"supplementary"`
	Breakdown        []string        `yaml:"breakdown" json:"breakdown,omitempty"`
	Components       []Component     `yaml:"components" json:"components"`
	Baseline         Measure         `yaml:"baseline" json:"baseline"`
	Targets          map[int]Measure `yaml:"targets" json:"targets"`
	LeadUnits        []string        `yaml:"lead_units" json:"lead_units"`
	ComparisonSource string          `yaml:"comparison_source" json:"comparison_source,omitempty"`
	Basis            string          `yaml:"basis" json:"basis,omitempty"`
	Notes            []string        `yaml:"notes" json:"notes,omitempty"`
}

// Component trả về thành phần theo khóa.
func (i Indicator) Component(key string) (Component, bool) {
	for _, c := range i.Components {
		if c.Key == key {
			return c, true
		}
	}
	return Component{}, false
}

// Target trả về chỉ tiêu của năm.
func (i Indicator) Target(year int) (Measure, bool) {
	m, ok := i.Targets[year]
	return m, ok
}

// TargetYears trả về các năm có chỉ tiêu, tăng dần.
func (i Indicator) TargetYears() []int {
	years := make([]int, 0, len(i.Targets))
	for y := range i.Targets {
		years = append(years, y)
	}
	sort.Ints(years)
	return years
}

// HasTarget cho biết chỉ số có chỉ tiêu lượng hóa trong năm hay không;
// chỉ những chỉ số này mới tính đạt / chưa đạt của năm đó.
func (i Indicator) HasTarget(year int) bool {
	m, ok := i.Targets[year]
	return ok && m.Quantified()
}
