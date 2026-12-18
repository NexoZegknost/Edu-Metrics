package stats

import (
	"errors"
	"math"
	"sort"
)

// ErrTarget được trả về khi chỉ tiêu nằm ngoài miền của thang đo.
var ErrTarget = errors.New("chỉ tiêu phải nằm trong (0, 100) khi dùng thang logit")

// LinearFit là kết quả hồi quy tuyến tính đơn y = a + b·x bằng bình phương nhỏ nhất.
type LinearFit struct {
	N           int        `json:"n"`
	Intercept   float64    `json:"intercept"`
	Slope       float64    `json:"slope"` // mức thay đổi mỗi đơn vị x (mỗi năm học)
	SESlope     float64    `json:"se_slope"`
	SlopeCI     Interval   `json:"slope_ci"`
	RSquared    float64    `json:"r_squared"`
	AdjRSquared float64    `json:"adj_r_squared"`
	ResidualSE  float64    `json:"residual_se"`
	DF          int        `json:"df"`
	SlopeTest   TestResult `json:"slope_test"` // H0: độ dốc = 0 (không có xu hướng)

	xbar, sxx, conf float64
}

// FitLinear ước lượng đường xu hướng; cần ít nhất 3 điểm để có suy diễn (df = n - 2).
func FitLinear(x, y []float64, conf float64) (LinearFit, error) {
	if err := checkConf(conf); err != nil {
		return LinearFit{}, err
	}
	if len(x) != len(y) {
		return LinearFit{}, ErrLength
	}
	if err := checkFinite(x, y); err != nil {
		return LinearFit{}, err
	}
	n := len(x)
	if n < 3 {
		return LinearFit{}, ErrTooFew
	}
	mx, my := Mean(x), Mean(y)
	var sxx, sxy, syy float64
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		sxx += dx * dx
		sxy += dx * dy
		syy += dy * dy
	}
	if sxx == 0 {
		return LinearFit{}, ErrConstantSeries
	}
	b := sxy / sxx
	a := my - b*mx
	var sse float64
	for i := range x {
		sse += sq(y[i] - (a + b*x[i]))
	}
	df := n - 2
	s := math.Sqrt(sse / float64(df))
	seB := s / math.Sqrt(sxx)
	r2 := 1.0
	if syy > 0 {
		r2 = math.Max(0, 1-sse/syy)
	}
	f := LinearFit{
		N: n, Intercept: a, Slope: b, SESlope: seB, RSquared: r2,
		AdjRSquared: 1 - (1-r2)*float64(n-1)/float64(df),
		ResidualSE:  s, DF: df,
		xbar: mx, sxx: sxx, conf: conf,
	}
	h := tCrit(conf, float64(df)) * seB
	f.SlopeCI = Interval{Lower: b - h, Upper: b + h}
	t, pv := 0.0, 1.0
	switch {
	case seB > 0:
		t = b / seB
		pv = twoSidedTP(t, float64(df))
	case b != 0:
		t, pv = math.Copysign(math.MaxFloat64, b), 0
	}
	f.SlopeTest = TestResult{
		Method: "Kiểm định t cho độ dốc", Statistic: t, DF: ptr(float64(df)),
		PValue: pv, Significant: pv < 1-conf,
	}
	return f, nil
}

// Prediction là giá trị dự báo tại x0 kèm khoảng tin cậy của đường xu hướng
// (trung bình) và khoảng dự báo (cho một quan sát mới, rộng hơn).
type Prediction struct {
	X      float64  `json:"x"`
	Value  float64  `json:"value"`
	Conf   Interval `json:"confidence"`
	Pred   Interval `json:"prediction"`
	sePred float64
}

// Predict dự báo tại x0.
func (f LinearFit) Predict(x0 float64) Prediction {
	yhat := f.Intercept + f.Slope*x0
	lev := 1/float64(f.N) + sq(x0-f.xbar)/f.sxx
	seMean := f.ResidualSE * math.Sqrt(lev)
	sePred := f.ResidualSE * math.Sqrt(1+lev)
	t := tCrit(f.conf, float64(f.DF))
	return Prediction{
		X: x0, Value: yhat,
		Conf:   Interval{Lower: yhat - t*seMean, Upper: yhat + t*seMean},
		Pred:   Interval{Lower: yhat - t*sePred, Upper: yhat + t*sePred},
		sePred: sePred,
	}
}

// ProbAtLeast là xác suất (0..1) để giá trị quan sát mới tại x0 không nhỏ hơn ngưỡng,
// dựa trên phân phối dự báo Student t với df = n - 2.
func (f LinearFit) ProbAtLeast(x0, threshold float64) float64 {
	p := f.Predict(x0)
	if p.sePred == 0 {
		if p.Value >= threshold {
			return 1
		}
		return 0
	}
	return 1 - StudentTCDF((threshold-p.Value)/p.sePred, float64(f.DF))
}

// MannKendall là kiểm định xu hướng phi tham số Mann–Kendall kèm độ dốc Sen.
// Phù hợp với chuỗi ngắn (5–10 năm học), không cần giả định phân phối chuẩn và vững với ngoại lai.
type MannKendall struct {
	S        float64    `json:"s"`
	Tau      float64    `json:"tau"`       // Kendall tau-a
	SenSlope float64    `json:"sen_slope"` // trung vị các độ dốc từng cặp
	Trend    string     `json:"trend"`     // "tăng", "giảm", "không rõ"
	Test     TestResult `json:"test"`
}

// MannKendallTest kiểm định H0: không có xu hướng đơn điệu (hiệu chỉnh cho giá trị bằng nhau
// và hiệu chỉnh liên tục).
func MannKendallTest(x, y []float64, conf float64) (MannKendall, error) {
	if err := checkConf(conf); err != nil {
		return MannKendall{}, err
	}
	if len(x) != len(y) {
		return MannKendall{}, ErrLength
	}
	if err := checkFinite(x, y); err != nil {
		return MannKendall{}, err
	}
	n := len(y)
	if n < 3 {
		return MannKendall{}, ErrTooFew
	}
	// Sắp theo x để thứ tự thời gian đúng.
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return x[idx[a]] < x[idx[b]] })
	var s float64
	var slopes []float64
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			xi, xj, yi, yj := x[idx[i]], x[idx[j]], y[idx[i]], y[idx[j]]
			switch {
			case yj > yi:
				s++
			case yj < yi:
				s--
			}
			if xj != xi {
				slopes = append(slopes, (yj-yi)/(xj-xi))
			}
		}
	}
	// Phương sai có hiệu chỉnh nhóm giá trị bằng nhau.
	counts := map[float64]int{}
	for _, v := range y {
		counts[v]++
	}
	fn := float64(n)
	v := fn * (fn - 1) * (2*fn + 5)
	for _, t := range counts {
		if t > 1 {
			ft := float64(t)
			v -= ft * (ft - 1) * (2*ft + 5)
		}
	}
	v /= 18
	var z float64
	switch {
	case v <= 0:
		z = 0
	case s > 0:
		z = (s - 1) / math.Sqrt(v)
	case s < 0:
		z = (s + 1) / math.Sqrt(v)
	}
	pv := twoSidedNormalP(z)
	mk := MannKendall{
		S:   s,
		Tau: s / (fn * (fn - 1) / 2),
		Test: TestResult{
			Method: "Kiểm định Mann–Kendall", Statistic: z, PValue: pv, Significant: pv < 1-conf,
		},
		Trend: "không rõ",
	}
	if len(slopes) > 0 {
		sort.Float64s(slopes)
		mk.SenSlope = QuantileSorted(slopes, 0.5)
	}
	if mk.Test.Significant {
		if s > 0 {
			mk.Trend = "tăng"
		} else {
			mk.Trend = "giảm"
		}
	}
	return mk, nil
}

// Scale là thang biến đổi khi dự báo.
type Scale string

const (
	// ScaleLinear: dự báo trực tiếp trên giá trị.
	ScaleLinear Scale = "linear"
	// ScaleLogit: dự báo trên logit của tỷ lệ % rồi đổi ngược; khoảng dự báo luôn nằm trong (0, 100)
	// và xu hướng tự chậm lại khi gần 0% hay 100% (hợp với tỷ lệ phổ cập, tỷ lệ đạt chuẩn).
	ScaleLogit Scale = "logit"
)

// logitEps giới hạn tỷ lệ trong [0,1%; 99,9%] trước khi lấy logit.
const logitEps = 0.001

func toLogit(pct float64) float64 {
	p := math.Max(logitEps, math.Min(1-logitEps, pct/100))
	return math.Log(p / (1 - p))
}

func fromLogit(v float64) float64 { return 100 / (1 + math.Exp(-v)) }

// ForecastOptions là tùy chọn dự báo.
type ForecastOptions struct {
	Scale      Scale
	Confidence float64
	Target     *float64 // chỉ tiêu cần đạt (cùng đơn vị với y)
	Inverse    bool     // chỉ số nghịch: đạt khi giá trị <= chỉ tiêu
}

// ForecastPoint là một điểm dự báo trên thang gốc.
type ForecastPoint struct {
	X          float64  `json:"x"`
	Value      float64  `json:"value"`
	Confidence Interval `json:"confidence"`
	Prediction Interval `json:"prediction"`
	ProbMeet   *float64 `json:"prob_meet_target,omitempty"` // xác suất đạt chỉ tiêu (0..1)
}

// Forecast là kết quả dự báo xu hướng.
type Forecast struct {
	Scale  Scale           `json:"scale"`
	Fit    LinearFit       `json:"fit"`
	Trend  MannKendall     `json:"trend"`
	Fitted []ForecastPoint `json:"fitted"` // giá trị ước lượng tại các năm đã có
	Points []ForecastPoint `json:"points"` // các năm cần dự báo
	// ReachX là năm (x) đầu tiên mà đường xu hướng chạm chỉ tiêu, nếu đang tiến về phía chỉ tiêu.
	ReachX *float64 `json:"reach_x,omitempty"`
}

// ForecastTrend ước lượng xu hướng từ chuỗi (x, y) và dự báo tại các điểm horizon,
// kèm khoảng dự báo và xác suất đạt chỉ tiêu. Với chuỗi ngắn, khoảng dự báo rộng là
// đúng bản chất: không nên đọc giá trị dự báo như một con số chắc chắn.
func ForecastTrend(x, y, horizon []float64, o ForecastOptions) (Forecast, error) {
	if o.Scale == "" {
		o.Scale = ScaleLinear
	}
	if o.Confidence == 0 {
		o.Confidence = 0.95
	}
	if err := checkFinite(horizon); err != nil {
		return Forecast{}, err
	}
	tf, inv := func(v float64) float64 { return v }, func(v float64) float64 { return v }
	if o.Scale == ScaleLogit {
		for _, v := range y {
			if v < 0 || v > 100 {
				return Forecast{}, ErrCount
			}
		}
		if o.Target != nil && (*o.Target <= 0 || *o.Target >= 100) {
			return Forecast{}, ErrTarget
		}
		tf, inv = toLogit, fromLogit
	} else if o.Scale != ScaleLinear {
		return Forecast{}, errors.New("thang dự báo phải là linear hoặc logit")
	}
	ty := make([]float64, len(y))
	for i, v := range y {
		ty[i] = tf(v)
	}
	fit, err := FitLinear(x, ty, o.Confidence)
	if err != nil {
		return Forecast{}, err
	}
	mk, err := MannKendallTest(x, y, o.Confidence)
	if err != nil {
		return Forecast{}, err
	}
	out := Forecast{Scale: o.Scale, Fit: fit, Trend: mk}
	point := func(x0 float64, withProb bool) ForecastPoint {
		p := fit.Predict(x0)
		fp := ForecastPoint{
			X: x0, Value: inv(p.Value),
			Confidence: Interval{Lower: inv(p.Conf.Lower), Upper: inv(p.Conf.Upper)},
			Prediction: Interval{Lower: inv(p.Pred.Lower), Upper: inv(p.Pred.Upper)},
		}
		if withProb && o.Target != nil {
			pa := fit.ProbAtLeast(x0, tf(*o.Target))
			if o.Inverse {
				pa = 1 - pa
			}
			fp.ProbMeet = ptr(pa)
		}
		return fp
	}
	for _, x0 := range x {
		out.Fitted = append(out.Fitted, point(x0, false))
	}
	for _, x0 := range horizon {
		out.Points = append(out.Points, point(x0, true))
	}
	if o.Target != nil && fit.Slope != 0 {
		xr := (tf(*o.Target) - fit.Intercept) / fit.Slope
		maxX := x[0]
		for _, v := range x {
			maxX = math.Max(maxX, v)
		}
		movingToward := (fit.Slope > 0) != o.Inverse
		if movingToward && !math.IsInf(xr, 0) && !math.IsNaN(xr) {
			out.ReachX = ptr(math.Max(xr, maxX))
		}
	}
	return out, nil
}
