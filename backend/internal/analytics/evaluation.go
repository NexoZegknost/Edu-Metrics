// Package analytics cài đặt phương pháp đánh giá hằng năm (Mục IV, V của bộ chỉ số).
//
// Mỗi chỉ số, mỗi năm xác định bốn nội dung:
//  1. giá trị năm báo cáo;
//  2. mức hoàn thành chỉ tiêu = thực hiện / chỉ tiêu x 100 (chỉ số nghịch tính ngược lại);
//  3. mức tiến bộ so với năm trước, tính bằng điểm phần trăm;
//  4. khoảng cách G so với bình quân ĐBSCL và cả nước; |G| <= 0,5 điểm % là tương đương.
//
// Kết quả chung = tỷ lệ chỉ số đạt chỉ tiêu năm; không quy đổi thành điểm tổng hợp.
package analytics

import (
	"errors"
	"math"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

// EquivalenceThresholdPP là ngưỡng tương đương của khoảng cách G (điểm %).
const EquivalenceThresholdPP = 0.5

// ErrZeroDenominator được trả về khi mẫu số không dương.
var ErrZeroDenominator = errors.New("mẫu số phải lớn hơn 0")

// GapStatus là kết luận so sánh với bình quân tham chiếu.
type GapStatus string

const (
	Equivalent GapStatus = "tương đương"
	Better     GapStatus = "cao hơn"
	Worse      GapStatus = "thấp hơn"
)

// Rate tính tỷ lệ phần trăm tử số / mẫu số.
func Rate(numerator, denominator float64) (float64, error) {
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

// Achievement tính mức hoàn thành chỉ tiêu (%). Chỉ số nghịch: chỉ tiêu / thực hiện x 100.
func Achievement(actual, target float64, dir domain.Direction) float64 {
	if dir == domain.Inverse {
		if actual == 0 {
			return math.Inf(1)
		}
		return target / actual * 100
	}
	if target == 0 {
		return math.Inf(1)
	}
	return actual / target * 100
}

// ProgressPP tính mức tiến bộ (điểm %); giá trị dương luôn có nghĩa là tiến bộ.
func ProgressPP(current, previous float64, dir domain.Direction) float64 {
	d := current - previous
	if dir == domain.Inverse {
		return -d
	}
	return d
}

// Gap tính chỉ số khoảng cách G = X_tỉnh - X_tham chiếu (điểm %); đổi dấu với chỉ số nghịch.
func Gap(local, reference float64, dir domain.Direction) float64 {
	return ProgressPP(local, reference, dir)
}

// ClassifyGap phân loại G theo ngưỡng tương đương.
func ClassifyGap(g float64) GapStatus {
	switch {
	case math.Abs(g) <= EquivalenceThresholdPP+1e-9:
		return Equivalent
	case g > 0:
		return Better
	default:
		return Worse
	}
}

// Input là dữ liệu đầu vào đánh giá một chỉ số trong năm báo cáo.
type Input struct {
	Code        string
	Value       float64
	Direction   domain.Direction
	Target      *float64
	Previous    *float64
	RegionAvg   *float64
	NationalAvg *float64
}

// Result là kết quả đánh giá theo bốn nội dung.
type Result struct {
	Code          string     `json:"code"`
	Value         float64    `json:"value"`
	Achievement   *float64   `json:"achievement,omitempty"`
	Met           *bool      `json:"met,omitempty"`
	ProgressPP    *float64   `json:"progress_pp,omitempty"`
	GapRegion     *float64   `json:"gap_region,omitempty"`
	GapRegionSt   *GapStatus `json:"gap_region_status,omitempty"`
	GapNational   *float64   `json:"gap_national,omitempty"`
	GapNationalSt *GapStatus `json:"gap_national_status,omitempty"`
}

func ptr[T any](v T) *T { return &v }

// Evaluate đánh giá một chỉ số.
func Evaluate(in Input) Result {
	r := Result{Code: in.Code, Value: in.Value}
	if in.Target != nil {
		a := Achievement(in.Value, *in.Target, in.Direction)
		r.Achievement, r.Met = ptr(a), ptr(a >= 100)
	}
	if in.Previous != nil {
		r.ProgressPP = ptr(ProgressPP(in.Value, *in.Previous, in.Direction))
	}
	if in.RegionAvg != nil {
		g := Gap(in.Value, *in.RegionAvg, in.Direction)
		r.GapRegion, r.GapRegionSt = ptr(g), ptr(ClassifyGap(g))
	}
	if in.NationalAvg != nil {
		g := Gap(in.Value, *in.NationalAvg, in.Direction)
		r.GapNational, r.GapNationalSt = ptr(g), ptr(ClassifyGap(g))
	}
	return r
}

// ShareMet là kết quả chung: tỷ lệ chỉ số đạt chỉ tiêu, chỉ tính chỉ số có chỉ tiêu.
// ok = false khi không có chỉ số nào có chỉ tiêu.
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
