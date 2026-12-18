// Package domain định nghĩa mô hình miền của bộ chỉ số chất lượng giáo dục.
package domain

// Direction là chiều của chỉ số.
type Direction string

const (
	// Positive: càng cao càng tốt.
	Positive Direction = "positive"
	// Inverse: chỉ số nghịch, càng thấp càng tốt (bỏ học, kỷ luật).
	Inverse Direction = "inverse"
)

// Comparability là loại chỉ số theo khả năng so sánh với ĐBSCL và cả nước (1..4).
type Comparability int

const (
	Published          Comparability = 1 // Bộ GDĐT đã công bố theo tỉnh
	SectorStats        Comparability = 2 // có trong thống kê ngành
	NeedsHarmonization Comparability = 3 // cần thống nhất cách tính với các tỉnh vùng
	SelfMeasured       Comparability = 4 // tỉnh tự đo, theo dõi nội tỉnh
)

// MonitoringLevel là cấp độ theo dõi.
type MonitoringLevel string

const (
	LevelProvince MonitoringLevel = "province" // toàn tỉnh
	LevelCommune  MonitoringLevel = "commune"  // xã, phường, đặc khu
	LevelSchool   MonitoringLevel = "school"   // cơ sở giáo dục
)

// Measure là giá trị ghi nguyên văn từ văn bản, kèm giá trị số nếu đã lượng hóa.
type Measure struct {
	Text   string             `yaml:"text" json:"text"`
	Values map[string]float64 `yaml:"values" json:"values,omitempty"`
}

// Quantified cho biết giá trị đã được lượng hóa thành số hay chưa.
func (m Measure) Quantified() bool { return len(m.Values) > 0 }

// Group là nhóm chỉ số (A..G).
type Group struct {
	Code string `yaml:"code" json:"code"`
	Name string `yaml:"name" json:"name"`
	Note string `yaml:"note" json:"note,omitempty"`
}

// Indicator là một chỉ số trong bộ chỉ số.
type Indicator struct {
	Code             string        `yaml:"code" json:"code"`
	Group            string        `yaml:"group" json:"group"`
	Name             string        `yaml:"name" json:"name"`
	Formula          string        `yaml:"formula" json:"formula"`
	Direction        Direction     `yaml:"direction" json:"direction"`
	Comparability    Comparability `yaml:"comparability" json:"comparability"`
	Baseline         Measure       `yaml:"baseline" json:"baseline"`
	Target2027       Measure       `yaml:"target_2027" json:"target_2027"`
	LeadUnits        []string      `yaml:"lead_units" json:"lead_units"`
	Supplementary    bool          `yaml:"supplementary" json:"supplementary"`
	Breakdown        []string      `yaml:"breakdown" json:"breakdown,omitempty"`
	ComparisonSource string        `yaml:"comparison_source" json:"comparison_source,omitempty"`
	Basis            string        `yaml:"basis" json:"basis,omitempty"`
	Notes            []string      `yaml:"notes" json:"notes,omitempty"`
}

// HasTarget: chỉ chỉ số đã có chỉ tiêu lượng hóa mới tính đạt / chưa đạt.
func (i Indicator) HasTarget() bool { return i.Target2027.Quantified() }
