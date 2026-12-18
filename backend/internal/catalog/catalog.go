// Package catalog nạp và kiểm tra danh mục chỉ số từ data/indicators/catalog.yaml.
package catalog

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

// Catalog là danh mục chỉ số đã nạp.
type Catalog struct {
	Meta          map[string]any     `yaml:"meta"`
	Comparability map[int]string     `yaml:"comparability_types"`
	LeadUnitCodes map[string]string  `yaml:"lead_unit_codes"`
	Groups        []domain.Group     `yaml:"groups"`
	Indicators    []domain.Indicator `yaml:"indicators"`
	index         map[string]domain.Indicator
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
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("phân tích danh mục: %w", err)
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

func (c *Catalog) validate() error {
	groups := map[string]bool{}
	for _, g := range c.Groups {
		groups[g.Code] = true
	}
	c.index = make(map[string]domain.Indicator, len(c.Indicators))
	for _, ind := range c.Indicators {
		if _, dup := c.index[ind.Code]; dup {
			return fmt.Errorf("trùng mã chỉ số %s", ind.Code)
		}
		if !groups[ind.Group] {
			return fmt.Errorf("%s: nhóm %q không tồn tại", ind.Code, ind.Group)
		}
		if ind.Direction != domain.Positive && ind.Direction != domain.Inverse {
			return fmt.Errorf("%s: chiều chỉ số %q không hợp lệ", ind.Code, ind.Direction)
		}
		if ind.Comparability < domain.Published || ind.Comparability > domain.SelfMeasured {
			return fmt.Errorf("%s: loại so sánh %d không hợp lệ", ind.Code, ind.Comparability)
		}
		for _, u := range ind.LeadUnits {
			if _, ok := c.LeadUnitCodes[u]; len(c.LeadUnitCodes) > 0 && !ok {
				return fmt.Errorf("%s: đơn vị chủ trì %q không xác định", ind.Code, u)
			}
		}
		c.index[ind.Code] = ind
	}
	return nil
}

// Get trả về chỉ số theo mã.
func (c *Catalog) Get(code string) (domain.Indicator, bool) {
	ind, ok := c.index[code]
	return ind, ok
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
