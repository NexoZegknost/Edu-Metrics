package stats

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

// Giá trị tham chiếu lấy từ SciPy 1.18 (scipy.stats) để đối chiếu.

func near(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Errorf("%s = %.10g, want %.10g (±%g)", name, got, want, tol)
	}
}

func TestDistributions(t *testing.T) {
	near(t, "z 0.975", NormalQuantile(0.975), 1.959963984540054, 1e-12)
	near(t, "Phi(1.96)", NormalCDF(1.959963984540054), 0.975, 1e-12)
	near(t, "t 0.975 df10", StudentTQuantile(0.975, 10), 2.2281388519862744, 1e-8)
	near(t, "t 0.975 df1", StudentTQuantile(0.975, 1), 12.706204736174694, 1e-7)
	near(t, "T cdf 2.5 df7", StudentTCDF(2.5, 7), 0.9795038907071235, 1e-10)
	near(t, "T cdf -2.5 df7", StudentTCDF(-2.5, 7), 1-0.9795038907071235, 1e-10)
	near(t, "chi2 cdf 7.5 df3", ChiSquareCDF(7.5, 3), 0.9424415480273636, 1e-10)
	near(t, "chi2 cdf 3.84 df1", ChiSquareCDF(3.841458820694124, 1), 0.95, 1e-10)
}

func TestDescribe(t *testing.T) {
	s, err := Describe([]float64{2, 8, 0, 4, 1, 9, 9, 0})
	if err != nil {
		t.Fatal(err)
	}
	near(t, "mean", s.Mean, 4.125, 1e-12)
	near(t, "median", s.Median, 3, 1e-12)
	near(t, "skewness", *s.Skewness, 0.3305821804079746, 1e-10)
	near(t, "kurtosis", *s.Kurtosis, -2.098602258096087, 1e-10)
	near(t, "variance", *s.Variance, 110.875/7, 1e-10)
	if s.Min != 0 || s.Max != 9 || s.N != 8 {
		t.Errorf("min/max/n sai: %+v", s)
	}
	if _, err := Describe(nil); !errors.Is(err, ErrEmpty) {
		t.Errorf("want ErrEmpty, got %v", err)
	}
	if _, err := Describe([]float64{1, math.NaN()}); !errors.Is(err, ErrNotFinite) {
		t.Errorf("want ErrNotFinite, got %v", err)
	}
	one, _ := Describe([]float64{5})
	if one.StdDev != nil || one.CV != nil {
		t.Error("n = 1 không được có độ lệch chuẩn")
	}
	zero, _ := Describe([]float64{-1, 1})
	if zero.CV != nil {
		t.Error("trung bình 0 không được có CV")
	}
	if _, err := json.Marshal(zero); err != nil {
		t.Errorf("Summary phải mã hóa JSON được: %v", err)
	}
}

func TestQuantiles(t *testing.T) {
	xs := []float64{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	q, _ := Quantile(xs, 0.25)
	near(t, "Q1 (type 7)", q, 3.25, 1e-12)
	q, _ = Quantile(xs, 1)
	near(t, "Q(1)", q, 10, 0)
	if _, err := Quantile(xs, 1.5); err == nil {
		t.Error("phải lỗi khi p > 1")
	}
	wm, _ := WeightedMean([]float64{90, 60}, []float64{300, 100})
	near(t, "weighted mean", wm, 82.5, 1e-12)
	wq, _ := WeightedQuantile([]float64{90, 60, 70}, []float64{100, 300, 100}, 0.5)
	near(t, "weighted median", wq, 60, 0)
	if _, err := WeightedMean([]float64{1}, []float64{-1}); !errors.Is(err, ErrWeight) {
		t.Error("trọng số âm phải lỗi")
	}
}

func TestHistogramOutliersRanks(t *testing.T) {
	xs := []float64{70, 72, 74, 75, 76, 77, 78, 80, 82, 30, 99.5}
	bins, err := Histogram(xs, 0)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, b := range bins {
		total += b.Count
	}
	if total != len(xs) {
		t.Errorf("tổng tần số %d, want %d", total, len(xs))
	}
	out, f, _ := Outliers(xs, 1.5)
	if len(out) != 2 || out[0].Value != 30 || out[0].Kind != OutlierLow || out[1].Kind != OutlierHigh {
		t.Errorf("ngoại lai sai: %+v (rào %+v)", out, f)
	}
	if !out[0].Extreme {
		t.Error("30 phải là ngoại lai cực trị")
	}
	r := Ranks([]float64{10, 20, 20, 30}, true)
	for i, w := range []float64{4, 2.5, 2.5, 1} {
		near(t, "rank", r[i], w, 0)
	}
	if _, err := ZScores([]float64{3, 3}); !errors.Is(err, ErrConstantSeries) {
		t.Error("dãy hằng phải lỗi")
	}
}

func TestWilson(t *testing.T) {
	w, _ := WilsonInterval(0, 10, 0.95)
	near(t, "lower", w.Lower, 0, 0)
	near(t, "upper 0/10", w.Upper, 3.841458820694124/(10+3.841458820694124), 1e-12)
	w2, _ := WilsonInterval(10, 10, 0.95)
	near(t, "đối xứng", w2.Lower, 1-w.Upper, 1e-12)
	if _, err := WilsonInterval(11, 10, 0.95); !errors.Is(err, ErrCount) {
		t.Error("x > n phải lỗi")
	}
	if _, err := WilsonInterval(1, 10, 1); !errors.Is(err, ErrConfidence) {
		t.Error("mức tin cậy 1 phải lỗi")
	}
	mi, _ := MeanInterval([]float64{1, 2, 3, 4, 5}, 0.95)
	near(t, "mean CI lower", mi.Lower, 3-2.7764451051977987*math.Sqrt(2.5/5), 1e-8)
}

func TestCompareProportions(t *testing.T) {
	c, err := CompareProportions(50, 100, 30, 100, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "z", c.Test.Statistic, 2.886751345948129, 1e-10)
	near(t, "p", c.Test.PValue, 0.0038924171227786, 1e-10)
	near(t, "diff", c.Difference, 20, 1e-10)
	if !c.Test.Significant || c.DiffCI.Lower <= 0 || c.DiffCI.Upper <= c.Difference {
		t.Errorf("khoảng Newcombe sai: %+v", c.DiffCI)
	}
}

func TestChiSquareHomogeneity(t *testing.T) {
	h, err := ChiSquareHomogeneity([]Count{{"A", 50, 100}, {"B", 30, 100}, {"C", 45, 100}}, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "chi2", h.Statistic, 8.914285714285716, 1e-10)
	near(t, "p", h.PValue, 0.011595445849444688, 1e-10)
	near(t, "df", *h.DF, 2, 0)
}

func TestWelchAndCorrelation(t *testing.T) {
	w, err := WelchTTest([]float64{85, 90, 78, 92, 88, 76}, []float64{70, 75, 80, 72, 68}, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "welch t", w.Test.Statistic, 3.490302799152651, 1e-9)
	near(t, "welch df", *w.Test.DF, 8.863560223603605, 1e-9)
	near(t, "welch p", w.Test.PValue, 0.006988865362785919, 1e-9)

	p, err := Pearson([]float64{1, 2, 3, 4, 5}, []float64{2, 4, 5, 4, 5}, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "pearson r", p.R, 0.7745966692414834, 1e-12)
	near(t, "pearson p", p.Test.PValue, 0.12402706265755474, 1e-10)
	if p.CI == nil || p.CI.Lower > p.R || p.CI.Upper < p.R {
		t.Errorf("CI Fisher sai: %+v", p.CI)
	}
	s, _ := Spearman([]float64{1, 2, 3, 4, 5, 6}, []float64{2, 1, 4, 3, 6, 5}, 0.95)
	near(t, "spearman rho", s.R, 0.8285714285714287, 1e-12)
	near(t, "spearman p", s.Test.PValue, 0.04156268221574335, 1e-10)
	if _, err := Pearson([]float64{1, 1, 1}, []float64{1, 2, 3}, 0.95); !errors.Is(err, ErrConstantSeries) {
		t.Error("x hằng phải lỗi")
	}
}

func TestBenjaminiHochberg(t *testing.T) {
	q := BenjaminiHochberg([]float64{0.01, 0.04, 0.03, 0.005})
	for i, w := range []float64{0.02, 0.04, 0.04, 0.02} {
		near(t, "q", q[i], w, 1e-12)
	}
}

func TestFunnel(t *testing.T) {
	units := []Count{
		{"Lớn, bình thường", 900, 1000},
		{"Nhỏ, thấp nhưng do ngẫu nhiên", 16, 20},
		{"Lớn, thấp thật", 700, 1000},
		{"Vừa, cao", 198, 200},
	}
	target := 90.0
	f, err := FunnelPlot(units, &target, false)
	if err != nil {
		t.Fatal(err)
	}
	want := []FunnelStatus{FunnelWithin, FunnelWithin, FunnelBelow998, FunnelAbove998}
	for i, w := range want {
		if f.Units[i].Status != w {
			t.Errorf("%s: %s, want %s (z=%.2f)", f.Units[i].Label, f.Units[i].Status, w, f.Units[i].Z)
		}
	}
	if len(f.Curve) != 61 || f.Curve[0].Lower95 > f.Curve[60].Lower95 {
		t.Error("đường phễu phải hẹp dần khi cỡ mẫu tăng")
	}
	if !f.Overdispersed {
		t.Error("dữ liệu này phải phân tán quá mức")
	}
	adj, _ := FunnelPlot(units, &target, true)
	if !adj.Adjusted || adj.Curve[0].Upper95-adj.Curve[0].Lower95 <= f.Curve[0].Upper95-f.Curve[0].Lower95 {
		t.Error("hiệu chỉnh φ phải nới rộng giới hạn")
	}
}

func TestLinearFitAndPrediction(t *testing.T) {
	x, y := []float64{1, 2, 3, 4, 5}, []float64{2, 4, 5, 4, 5}
	f, err := FitLinear(x, y, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "slope", f.Slope, 0.6, 1e-12)
	near(t, "intercept", f.Intercept, 2.2, 1e-12)
	near(t, "r2", f.RSquared, 0.6, 1e-12)
	near(t, "se slope", f.SESlope, 0.28284271247461906, 1e-12)
	near(t, "p slope", f.SlopeTest.PValue, 0.12402706265755467, 1e-10)
	p := f.Predict(7)
	near(t, "pred", p.Value, 6.4, 1e-12)
	near(t, "PI lower", p.Pred.Lower, 1.6369505095295116, 1e-7)
	near(t, "PI upper", p.Pred.Upper, 11.163049490470492, 1e-7)
	if p.Conf.Lower < p.Pred.Lower || p.Conf.Upper > p.Pred.Upper {
		t.Error("khoảng tin cậy phải nằm trong khoảng dự báo")
	}
	near(t, "P(Y>=6)", f.ProbAtLeast(7, 6), 0.596705988410902, 1e-8)
}

func TestMannKendall(t *testing.T) {
	mk, err := MannKendallTest([]float64{1, 2, 3, 4, 5}, []float64{1, 2, 3, 4, 5}, 0.95)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "S", mk.S, 10, 0)
	near(t, "Z", mk.Test.Statistic, 9/math.Sqrt(50.0/3), 1e-12)
	near(t, "p", mk.Test.PValue, 0.027486, 1e-5)
	near(t, "Sen", mk.SenSlope, 1, 0)
	if mk.Trend != "tăng" || mk.Tau != 1 {
		t.Errorf("xu hướng sai: %+v", mk)
	}
}

func TestForecastTrend(t *testing.T) {
	years := []float64{2021, 2022, 2023, 2024, 2025}
	rates := []float64{88.0, 89.5, 90.2, 91.6, 92.4}
	target := 95.0
	f, err := ForecastTrend(years, rates, []float64{2026, 2027, 2030}, ForecastOptions{Scale: ScaleLogit, Target: &target})
	if err != nil {
		t.Fatal(err)
	}
	prev := -1.0
	for _, p := range f.Points {
		if p.Prediction.Upper > 100 || p.Prediction.Lower < 0 {
			t.Errorf("thang logit phải giữ trong (0,100): %+v", p)
		}
		if !(p.Prediction.Lower <= p.Value && p.Value <= p.Prediction.Upper) {
			t.Errorf("giá trị dự báo phải nằm trong khoảng: %+v", p)
		}
		if p.ProbMeet == nil || *p.ProbMeet < prev {
			t.Errorf("xác suất đạt chỉ tiêu phải tăng theo thời gian khi xu hướng tăng: %+v", p)
		}
		prev = *p.ProbMeet
	}
	if f.ReachX == nil || *f.ReachX < 2026 || *f.ReachX > 2030 {
		t.Errorf("năm đạt chỉ tiêu bất hợp lý: %v", f.ReachX)
	}
	if _, err := json.Marshal(f); err != nil {
		t.Errorf("Forecast phải mã hóa JSON được: %v", err)
	}

	// Chỉ số nghịch (tỷ lệ bỏ học giảm dần): xác suất đạt = P(Y <= chỉ tiêu).
	drop := []float64{1.2, 1.0, 0.9, 0.7, 0.6}
	tg := 0.5
	inv, err := ForecastTrend(years, drop, []float64{2027}, ForecastOptions{Target: &tg, Inverse: true})
	if err != nil {
		t.Fatal(err)
	}
	if *inv.Points[0].ProbMeet < 0.5 || inv.ReachX == nil {
		t.Errorf("chỉ số nghịch đang giảm phải có khả năng đạt: %+v", inv.Points[0])
	}
	if _, err := ForecastTrend(years, rates, nil, ForecastOptions{Scale: ScaleLogit, Target: ptr(100.0)}); !errors.Is(err, ErrTarget) {
		t.Error("chỉ tiêu 100% trên thang logit phải lỗi")
	}
	if _, err := ForecastTrend(years[:2], rates[:2], nil, ForecastOptions{}); !errors.Is(err, ErrTooFew) {
		t.Error("2 điểm phải lỗi")
	}
}

func TestCorrMatrix(t *testing.T) {
	m, err := CorrMatrix([]string{"a", "b", "c"}, [][]float64{{1, 2, 3, 4, 5}, {2, 4, 5, 4, 5}, {5, 4, 3, 2, 1}}, false)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "r ab", m.R[0][1], 0.7745966692414834, 1e-12)
	near(t, "r ac", m.R[0][2], -1, 1e-12)
	near(t, "đối xứng", m.R[1][0], m.R[0][1], 0)
	if m.Q[0][1] < m.P[0][1] {
		t.Error("q phải >= p")
	}
}

func TestContributions(t *testing.T) {
	before := []Count{{"A", 80, 100}, {"B", 300, 400}}
	after := []Count{{"A", 95, 100}, {"B", 330, 400}, {"C", 10, 20}}
	r, err := Contributions(before, after)
	if err != nil {
		t.Fatal(err)
	}
	var sum float64
	for _, u := range r.Units {
		sum += u.Contribution
	}
	near(t, "tổng đóng góp = thay đổi", sum, r.Change, 1e-9)
	near(t, "before", r.Before, 76, 1e-9)
	near(t, "after", r.After, 435.0/520*100, 1e-9)
	if _, err := Contributions([]Count{{"A", 1, 2}, {"A", 1, 2}}, after); err == nil {
		t.Error("trùng nhãn phải lỗi")
	}
}
