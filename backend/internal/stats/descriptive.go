package stats

import (
	"errors"
	"math"
	"sort"
)

// Các lỗi đầu vào của thống kê mô tả.
var (
	ErrEmpty          = errors.New("cần ít nhất một giá trị")
	ErrLength         = errors.New("các dãy phải có cùng độ dài")
	ErrNotFinite      = errors.New("giá trị phải là số hữu hạn")
	ErrWeight         = errors.New("trọng số phải không âm và có tổng dương")
	ErrTooFew         = errors.New("không đủ quan sát cho phép tính này")
	ErrQuantileProb   = errors.New("xác suất phân vị phải nằm trong [0, 1]")
	ErrConstantSeries = errors.New("dãy không đổi, không tính được")
)

func checkFinite(xs ...[]float64) error {
	for _, s := range xs {
		for _, v := range s {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return ErrNotFinite
			}
		}
	}
	return nil
}

func sortedCopy(xs []float64) []float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	return s
}

// Mean là trung bình cộng.
func Mean(xs []float64) float64 {
	var s float64
	for _, v := range xs {
		s += v
	}
	return s / float64(len(xs))
}

// WeightedMean là trung bình có trọng số Σw·x / Σw (ví dụ trọng số là sĩ số).
func WeightedMean(xs, ws []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	if len(xs) != len(ws) {
		return 0, ErrLength
	}
	if err := checkFinite(xs, ws); err != nil {
		return 0, err
	}
	var sw, sx float64
	for i, w := range ws {
		if w < 0 {
			return 0, ErrWeight
		}
		sw += w
		sx += w * xs[i]
	}
	if sw <= 0 {
		return 0, ErrWeight
	}
	return sx / sw, nil
}

// QuantileSorted là phân vị mẫu kiểu 7 của Hyndman–Fan (mặc định của R, Excel PERCENTILE.INC)
// trên dãy đã sắp xếp tăng dần.
func QuantileSorted(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 1 {
		return sorted[0]
	}
	h := (float64(n) - 1) * p
	lo := int(math.Floor(h))
	if lo >= n-1 {
		return sorted[n-1]
	}
	return sorted[lo] + (h-float64(lo))*(sorted[lo+1]-sorted[lo])
}

// Quantile tính phân vị p (0..1) của dãy chưa sắp xếp.
func Quantile(xs []float64, p float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	if p < 0 || p > 1 {
		return 0, ErrQuantileProb
	}
	if err := checkFinite(xs); err != nil {
		return 0, err
	}
	return QuantileSorted(sortedCopy(xs), p), nil
}

// WeightedQuantile là phân vị có trọng số: giá trị nhỏ nhất mà tổng trọng số tích lũy
// đạt p·Σw (ví dụ trung vị theo học sinh khi mỗi trường có sĩ số khác nhau).
func WeightedQuantile(xs, ws []float64, p float64) (float64, error) {
	if _, err := WeightedMean(xs, ws); err != nil {
		return 0, err
	}
	if p < 0 || p > 1 {
		return 0, ErrQuantileProb
	}
	idx := make([]int, len(xs))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return xs[idx[a]] < xs[idx[b]] })
	var total float64
	for _, w := range ws {
		total += w
	}
	target, cum := p*total, 0.0
	for _, i := range idx {
		cum += ws[i]
		if cum >= target-1e-12 && ws[i] > 0 {
			return xs[i], nil
		}
	}
	return xs[idx[len(idx)-1]], nil
}

// Summary là các đại lượng thống kê mô tả của một dãy số.
type Summary struct {
	N        int      `json:"n"`
	Sum      float64  `json:"sum"`
	Mean     float64  `json:"mean"`
	Min      float64  `json:"min"`
	Q1       float64  `json:"q1"`
	Median   float64  `json:"median"`
	Q3       float64  `json:"q3"`
	Max      float64  `json:"max"`
	Range    float64  `json:"range"`
	IQR      float64  `json:"iqr"`
	Variance *float64 `json:"variance,omitempty"`  // phương sai mẫu (chia n-1)
	StdDev   *float64 `json:"std_dev,omitempty"`   // độ lệch chuẩn mẫu
	SE       *float64 `json:"std_error,omitempty"` // sai số chuẩn của trung bình
	CV       *float64 `json:"cv,omitempty"`        // hệ số biến thiên (%), chỉ khi trung bình khác 0
	MAD      float64  `json:"mad"`                 // độ lệch tuyệt đối trung vị
	Skewness *float64 `json:"skewness,omitempty"`  // độ lệch mẫu hiệu chỉnh (G1), cần n >= 3
	Kurtosis *float64 `json:"kurtosis,omitempty"`  // độ nhọn vượt mẫu hiệu chỉnh (G2), cần n >= 4
}

// Describe tính các đại lượng thống kê mô tả.
func Describe(xs []float64) (Summary, error) {
	n := len(xs)
	if n == 0 {
		return Summary{}, ErrEmpty
	}
	if err := checkFinite(xs); err != nil {
		return Summary{}, err
	}
	s := sortedCopy(xs)
	sum := 0.0
	for _, v := range s {
		sum += v
	}
	mean := sum / float64(n)
	r := Summary{
		N: n, Sum: sum, Mean: mean,
		Min: s[0], Max: s[n-1], Range: s[n-1] - s[0],
		Q1: QuantileSorted(s, 0.25), Median: QuantileSorted(s, 0.5), Q3: QuantileSorted(s, 0.75),
	}
	r.IQR = r.Q3 - r.Q1
	dev := make([]float64, n)
	for i, v := range s {
		dev[i] = math.Abs(v - r.Median)
	}
	sort.Float64s(dev)
	r.MAD = QuantileSorted(dev, 0.5)

	if n >= 2 {
		var m2, m3, m4 float64
		for _, v := range s {
			d := v - mean
			d2 := d * d
			m2 += d2
			m3 += d2 * d
			m4 += d2 * d2
		}
		fn := float64(n)
		variance := m2 / (fn - 1)
		sd := math.Sqrt(variance)
		r.Variance, r.StdDev, r.SE = ptr(variance), ptr(sd), ptr(sd/math.Sqrt(fn))
		if mean != 0 {
			r.CV = ptr(sd / math.Abs(mean) * 100)
		}
		if m2 > 0 {
			m2n, m3n, m4n := m2/fn, m3/fn, m4/fn
			if n >= 3 {
				g1 := m3n / math.Pow(m2n, 1.5)
				r.Skewness = ptr(g1 * math.Sqrt(fn*(fn-1)) / (fn - 2))
			}
			if n >= 4 {
				g2 := m4n/(m2n*m2n) - 3
				r.Kurtosis = ptr((fn - 1) / ((fn - 2) * (fn - 3)) * ((fn+1)*g2 + 6))
			}
		}
	}
	return r, nil
}

// Bin là một khoảng của biểu đồ tần suất [Lower, Upper); khoảng cuối đóng hai đầu.
type Bin struct {
	Lower float64 `json:"lower"`
	Upper float64 `json:"upper"`
	Count int     `json:"count"`
}

// Histogram chia dãy thành các khoảng đều nhau. bins <= 0 thì chọn số khoảng theo
// quy tắc Freedman–Diaconis (dự phòng Sturges khi IQR = 0), giới hạn trong [1, 50].
func Histogram(xs []float64, bins int) ([]Bin, error) {
	if len(xs) == 0 {
		return nil, ErrEmpty
	}
	if err := checkFinite(xs); err != nil {
		return nil, err
	}
	s := sortedCopy(xs)
	lo, hi := s[0], s[len(s)-1]
	if bins <= 0 {
		bins = autoBins(s)
	}
	if hi == lo {
		return []Bin{{Lower: lo, Upper: hi, Count: len(s)}}, nil
	}
	width := (hi - lo) / float64(bins)
	out := make([]Bin, bins)
	for i := range out {
		out[i].Lower = lo + float64(i)*width
		out[i].Upper = lo + float64(i+1)*width
	}
	out[bins-1].Upper = hi
	for _, v := range s {
		i := int((v - lo) / width)
		if i >= bins {
			i = bins - 1
		}
		out[i].Count++
	}
	return out, nil
}

func autoBins(sorted []float64) int {
	n := float64(len(sorted))
	sturges := int(math.Ceil(math.Log2(n))) + 1
	iqr := QuantileSorted(sorted, 0.75) - QuantileSorted(sorted, 0.25)
	k := sturges
	if iqr > 0 {
		h := 2 * iqr / math.Cbrt(n)
		k = int(math.Ceil((sorted[len(sorted)-1] - sorted[0]) / h))
	}
	return max(1, min(k, 50))
}

// OutlierKind là loại ngoại lai.
type OutlierKind string

const (
	OutlierLow  OutlierKind = "low"
	OutlierHigh OutlierKind = "high"
)

// Outlier là một quan sát ngoại lai: vị trí trong dãy gốc, giá trị và điểm z vững.
type Outlier struct {
	Index   int         `json:"index"`
	Value   float64     `json:"value"`
	Kind    OutlierKind `json:"kind"`
	RobustZ *float64    `json:"robust_z,omitempty"`
	Extreme bool        `json:"extreme"` // ngoài hàng rào 3·IQR
}

// Fences là hàng rào Tukey.
type Fences struct {
	Lower float64 `json:"lower"`
	Upper float64 `json:"upper"`
}

// Outliers phát hiện ngoại lai theo hàng rào Tukey Q1 - k·IQR, Q3 + k·IQR (k thường là 1,5).
// Mỗi ngoại lai kèm điểm z vững 0,6745·(x - trung vị)/MAD (Iglewicz–Hoaglin; |z| > 3,5 là ngoại lai mạnh).
func Outliers(xs []float64, k float64) ([]Outlier, Fences, error) {
	sum, err := Describe(xs)
	if err != nil {
		return nil, Fences{}, err
	}
	if k <= 0 {
		k = 1.5
	}
	f := Fences{Lower: sum.Q1 - k*sum.IQR, Upper: sum.Q3 + k*sum.IQR}
	ext := Fences{Lower: sum.Q1 - 3*sum.IQR, Upper: sum.Q3 + 3*sum.IQR}
	var out []Outlier
	for i, v := range xs {
		var kind OutlierKind
		switch {
		case v < f.Lower:
			kind = OutlierLow
		case v > f.Upper:
			kind = OutlierHigh
		default:
			continue
		}
		o := Outlier{Index: i, Value: v, Kind: kind, Extreme: v < ext.Lower || v > ext.Upper}
		if sum.MAD > 0 {
			o.RobustZ = ptr(0.6745 * (v - sum.Median) / sum.MAD)
		}
		out = append(out, o)
	}
	return out, f, nil
}

// Ranks trả về hạng trung bình (1 là cao nhất khi desc = true), xử lý giá trị bằng nhau
// bằng hạng trung bình như hàm RANK.AVG.
func Ranks(xs []float64, desc bool) []float64 {
	n := len(xs)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		if desc {
			return xs[idx[a]] > xs[idx[b]]
		}
		return xs[idx[a]] < xs[idx[b]]
	})
	r := make([]float64, n)
	for i := 0; i < n; {
		j := i
		for j+1 < n && xs[idx[j+1]] == xs[idx[i]] {
			j++
		}
		avg := float64(i+j)/2 + 1
		for k := i; k <= j; k++ {
			r[idx[k]] = avg
		}
		i = j + 1
	}
	return r
}

// PercentileRanks là thứ hạng phần trăm (0..100): tỷ lệ quan sát nhỏ hơn, cộng nửa số bằng.
func PercentileRanks(xs []float64) []float64 {
	n := float64(len(xs))
	r := Ranks(xs, false)
	out := make([]float64, len(xs))
	for i := range r {
		out[i] = (r[i] - 0.5) / n * 100
	}
	return out
}

// ZScores trả về điểm chuẩn (x - trung bình)/độ lệch chuẩn mẫu.
func ZScores(xs []float64) ([]float64, error) {
	s, err := Describe(xs)
	if err != nil {
		return nil, err
	}
	if s.StdDev == nil || *s.StdDev == 0 {
		return nil, ErrConstantSeries
	}
	out := make([]float64, len(xs))
	for i, v := range xs {
		out[i] = (v - s.Mean) / *s.StdDev
	}
	return out, nil
}

func ptr[T any](v T) *T { return &v }
