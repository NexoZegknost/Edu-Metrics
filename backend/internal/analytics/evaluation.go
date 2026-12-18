// Package analytics cài đặt phương pháp đánh giá hằng năm (Mục IV, V của bộ chỉ số).
//
// Đơn vị đánh giá là một thành phần của chỉ số tại một phân tổ (vd A2/main/TH).
// Mỗi năm xác định bốn nội dung:
//  1. giá trị năm báo cáo;
//  2. mức hoàn thành chỉ tiêu = thực hiện / chỉ tiêu x 100 (chiều nghịch tính ngược lại);
//  3. mức tiến bộ so với năm trước, theo đơn vị của thành phần (điểm % với tỷ lệ);
//  4. khoảng cách G so với bình quân ĐBSCL và cả nước; |G| <= ngưỡng của đơn vị là tương đương.
//
// Kết quả chung = tỷ lệ đánh giá đạt chỉ tiêu năm; không quy đổi thành điểm tổng hợp.
//
// Mọi số trả ra đều hữu hạn: không bao giờ có Inf/NaN trong Result.
package analytics

import (
	"errors"
	"fmt"
	"math"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

// ErrZeroDenominator được trả về khi mẫu số không dương.
var ErrZeroDenominator = errors.New("mẫu số phải lớn hơn 0")

// ErrNotFinite được trả về khi dữ liệu đầu vào là NaN hoặc vô cực.
var ErrNotFinite = errors.New("giá trị phải là số hữu hạn")

// GapStatus là kết luận so sánh với bình quân tham chiếu.
type GapStatus string

const (
	Equivalent GapStatus = "tương đương"
	Better     GapStatus = "cao hơn"
	Worse      GapStatus = "thấp hơn"
)

// Rule là quy tắc đánh giá của một thành phần: chiều và ngưỡng tương đương
// (lấy từ đơn vị tính trong danh mục).
type Rule struct {
	Direction            domain.Direction
	EquivalenceThreshold float64
}

// RuleFor lập quy tắc đánh giá từ thành phần và đơn vị tính của nó trong danh mục.
func RuleFor(c domain.Component, u domain.Unit) Rule {
	return Rule{Direction: c.Direction, EquivalenceThreshold: u.EquivalenceThreshold}
}

// eps bù sai số dấu phẩy động khi so sánh với ngưỡng và chỉ tiêu.
const eps = 1e-9

// Rate tính tỷ lệ phần trăm tử số / mẫu số.
func Rate(numerator, denominator float64) (float64, error) {
	if !finite(numerator) || !finite(denominator) {
		return 0, ErrNotFinite
	}
	if denominator <= 0 {
		return 0, ErrZeroDenominator
	}
	return numerator / denominator * 100, nil
}

// Pair là cặp tử số, mẫu số của một đơn vị.
type Pair struct{ Numerator, Denominator float64 }

// WeightedAverage tính bình quân gia quyền: tổng tử số / tổng mẫu số x 100.
func WeightedAverage(pairs []Pair) (float64, error) {
	var num, den float64
	for _, p := range pairs {
		num += p.Numerator
		den += p.Denominator
	}
	return Rate(num, den)
}

// Achievement tính mức hoàn thành chỉ tiêu (%). Chiều nghịch: chỉ tiêu / thực hiện x 100.
// ok = false khi tỷ số không xác định (mẫu bằng 0), vd tỷ lệ bỏ học thực hiện 0%:
// khi đó dùng Met để kết luận đạt / chưa đạt.
func Achievement(actual, target float64, dir domain.Direction) (value float64, ok bool) {
	num, den := actual, target
	if dir == domain.Inverse {
		num, den = target, actual
	}
	if den == 0 {
		return 0, false
	}
	v := num / den * 100
	return v, finite(v)
}

// Met cho biết thực hiện có đạt chỉ tiêu không, so trực tiếp theo chiều.
func Met(actual, target float64, dir domain.Direction) bool {
	if dir == domain.Inverse {
		return actual <= target+eps
	}
	return actual >= target-eps
}

// Progress tính mức tiến bộ; giá trị dương luôn có nghĩa là tiến bộ.
func Progress(current, previous float64, dir domain.Direction) float64 {
	d := current - previous
	if dir == domain.Inverse {
		return -d
	}
	return d
}

// Gap tính chỉ số khoảng cách G = X_tỉnh - X_tham chiếu; đổi dấu với chiều nghịch.
func Gap(local, reference float64, dir domain.Direction) float64 {
	return Progress(local, reference, dir)
}

// ClassifyGap phân loại G theo ngưỡng tương đương.
func ClassifyGap(g, threshold float64) GapStatus {
	switch {
	case math.Abs(g) <= threshold+eps:
		return Equivalent
	case g > 0:
		return Better
	default:
		return Worse
	}
}

// Input là dữ liệu đánh giá một thành phần, tại một phân tổ, trong năm báo cáo.
type Input struct {
	Code        string
	Component   string
	Breakdown   string
	Value       float64
	Target      *float64
	Previous    *float64
	RegionAvg   *float64
	NationalAvg *float64
}

// Result là kết quả đánh giá theo bốn nội dung.
//
// Achievement vắng mặt nhưng Met có mặt nghĩa là tỷ số hoàn thành không xác định
// (vd chiều nghịch, thực hiện bằng 0) và kết luận dựa trên so sánh trực tiếp.
type Result struct {
	Code          string     `json:"code"`
	Component     string     `json:"component,omitempty"`
	Breakdown     string     `json:"breakdown,omitempty"`
	Value         float64    `json:"value"`
	Achievement   *float64   `json:"achievement,omitempty"`
	Met           *bool      `json:"met,omitempty"`
	Progress      *float64   `json:"progress,omitempty"`
	GapRegion     *float64   `json:"gap_region,omitempty"`
	GapRegionSt   *GapStatus `json:"gap_region_status,omitempty"`
	GapNational   *float64   `json:"gap_national,omitempty"`
	GapNationalSt *GapStatus `json:"gap_national_status,omitempty"`
}

func ptr[T any](v T) *T { return &v }

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func checkFinite(in Input) error {
	vals := map[string]*float64{
		"value": &in.Value, "target": in.Target, "previous": in.Previous,
		"region_avg": in.RegionAvg, "national_avg": in.NationalAvg,
	}
	for name, v := range vals {
		if v != nil && !finite(*v) {
			return fmt.Errorf("%s %s: %w", in.Code, name, ErrNotFinite)
		}
	}
	return nil
}

// Evaluate đánh giá một thành phần theo quy tắc rule.
func Evaluate(rule Rule, in Input) (Result, error) {
	if !rule.Direction.Valid() {
		return Result{}, fmt.Errorf("%s: chiều %q không hợp lệ", in.Code, rule.Direction)
	}
	if err := checkFinite(in); err != nil {
		return Result{}, err
	}
	r := Result{Code: in.Code, Component: in.Component, Breakdown: in.Breakdown, Value: in.Value}
	if in.Target != nil {
		if a, ok := Achievement(in.Value, *in.Target, rule.Direction); ok {
			r.Achievement = ptr(a)
		}
		r.Met = ptr(Met(in.Value, *in.Target, rule.Direction))
	}
	if in.Previous != nil {
		r.Progress = ptr(Progress(in.Value, *in.Previous, rule.Direction))
	}
	if in.RegionAvg != nil {
		g := Gap(in.Value, *in.RegionAvg, rule.Direction)
		r.GapRegion, r.GapRegionSt = ptr(g), ptr(ClassifyGap(g, rule.EquivalenceThreshold))
	}
	if in.NationalAvg != nil {
		g := Gap(in.Value, *in.NationalAvg, rule.Direction)
		r.GapNational, r.GapNationalSt = ptr(g), ptr(ClassifyGap(g, rule.EquivalenceThreshold))
	}
	// Hiệu của hai số hữu hạn rất lớn vẫn có thể tràn thành vô cực.
	for _, v := range []*float64{r.Progress, r.GapRegion, r.GapNational} {
		if v != nil && !finite(*v) {
			return Result{}, fmt.Errorf("%s: kết quả tràn số: %w", in.Code, ErrNotFinite)
		}
	}
	return r, nil
}

// ShareMet là kết quả chung: tỷ lệ đánh giá đạt chỉ tiêu, chỉ tính kết quả có chỉ tiêu.
// ok = false khi không có kết quả nào có chỉ tiêu.
func ShareMet(results []Result) (share float64, ok bool) {
	var judged, met int
	for _, r := range results {
		if r.Met == nil {
			continue
		}
		judged++
		if *r.Met {
			met++
		}
	}
	if judged == 0 {
		return 0, false
	}
	return float64(met) / float64(judged) * 100, true
}
