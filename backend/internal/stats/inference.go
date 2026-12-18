package stats

import (
	"errors"
	"math"
	"sort"
)

// ErrCount được trả về khi số đếm không hợp lệ (0 <= x <= n, n > 0).
var ErrCount = errors.New("số đếm không hợp lệ: cần 0 <= tử số <= mẫu số và mẫu số > 0")

// Interval là một khoảng ước lượng.
type Interval struct {
	Lower float64 `json:"lower"`
	Upper float64 `json:"upper"`
}

func checkCount(x, n float64) error {
	if math.IsNaN(x) || math.IsNaN(n) || n <= 0 || x < 0 || x > n || math.IsInf(n, 0) {
		return ErrCount
	}
	return nil
}

// WilsonInterval là khoảng tin cậy điểm số Wilson cho tỷ lệ x/n (thang 0..1).
// Khác khoảng Wald p ± z·√(p(1-p)/n), khoảng Wilson luôn nằm trong [0, 1] và vẫn đúng
// khi tỷ lệ gần 0 hoặc 100% hay mẫu nhỏ: phù hợp với tỷ lệ bỏ học, tỷ lệ trường đạt chuẩn ở xã nhỏ.
func WilsonInterval(x, n, conf float64) (Interval, error) {
	if err := checkCount(x, n); err != nil {
		return Interval{}, err
	}
	if err := checkConf(conf); err != nil {
		return Interval{}, err
	}
	z := zCrit(conf)
	p, z2 := x/n, z*z
	den := 1 + z2/n
	center := (p + z2/(2*n)) / den
	half := z / den * math.Sqrt(p*(1-p)/n+z2/(4*n*n))
	return Interval{Lower: math.Max(0, center-half), Upper: math.Min(1, center+half)}, nil
}

// MeanInterval là khoảng tin cậy t cho trung bình.
func MeanInterval(xs []float64, conf float64) (Interval, error) {
	if err := checkConf(conf); err != nil {
		return Interval{}, err
	}
	s, err := Describe(xs)
	if err != nil {
		return Interval{}, err
	}
	if s.N < 2 {
		return Interval{}, ErrTooFew
	}
	h := tCrit(conf, float64(s.N-1)) * *s.SE
	return Interval{Lower: s.Mean - h, Upper: s.Mean + h}, nil
}

// TestResult là kết quả chung của một kiểm định giả thuyết.
type TestResult struct {
	Method      string   `json:"method"`
	Statistic   float64  `json:"statistic"`
	DF          *float64 `json:"df,omitempty"`
	PValue      float64  `json:"p_value"`
	Significant bool     `json:"significant"` // p < 1 - mức tin cậy
}

// ProportionComparison so sánh hai tỷ lệ (ví dụ hai xã, hoặc cùng đơn vị ở hai năm học).
// Mọi tỷ lệ tính theo phần trăm.
type ProportionComparison struct {
	Rate1      float64    `json:"rate1"`
	Rate2      float64    `json:"rate2"`
	CI1        Interval   `json:"ci1"`
	CI2        Interval   `json:"ci2"`
	Difference float64    `json:"difference_pp"` // điểm phần trăm, rate1 - rate2
	DiffCI     Interval   `json:"difference_ci"` // khoảng Newcombe (phương pháp 10)
	CohenH     float64    `json:"cohen_h"`       // cỡ hiệu ứng: 0,2 nhỏ, 0,5 vừa, 0,8 lớn
	Test       TestResult `json:"test"`
}

// CompareProportions kiểm định z hai phía H0: p1 = p2 (ước lượng gộp), kèm khoảng tin cậy
// Newcombe cho hiệu số và cỡ hiệu ứng Cohen's h.
func CompareProportions(x1, n1, x2, n2, conf float64) (ProportionComparison, error) {
	w1, err := WilsonInterval(x1, n1, conf)
	if err != nil {
		return ProportionComparison{}, err
	}
	w2, err := WilsonInterval(x2, n2, conf)
	if err != nil {
		return ProportionComparison{}, err
	}
	p1, p2 := x1/n1, x2/n2
	pool := (x1 + x2) / (n1 + n2)
	se := math.Sqrt(pool * (1 - pool) * (1/n1 + 1/n2))
	z, pv := 0.0, 1.0
	if se > 0 {
		z = (p1 - p2) / se
		pv = twoSidedNormalP(z)
	}
	d := p1 - p2
	lo := d - math.Sqrt(sq(p1-w1.Lower)+sq(w2.Upper-p2))
	hi := d + math.Sqrt(sq(w1.Upper-p1)+sq(p2-w2.Lower))
	return ProportionComparison{
		Rate1: p1 * 100, Rate2: p2 * 100,
		CI1:        pct(w1),
		CI2:        pct(w2),
		Difference: d * 100,
		DiffCI:     Interval{Lower: lo * 100, Upper: hi * 100},
		CohenH:     2*math.Asin(math.Sqrt(p1)) - 2*math.Asin(math.Sqrt(p2)),
		Test: TestResult{
			Method: "Kiểm định z hai tỷ lệ", Statistic: z, PValue: pv, Significant: pv < 1-conf,
		},
	}, nil
}

// Count là số đếm của một đơn vị (trường, xã, năm học...).
type Count struct {
	Label       string  `json:"label"`
	Numerator   float64 `json:"numerator"`
	Denominator float64 `json:"denominator"`
}

// Homogeneity là kết quả kiểm định khi bình phương đồng nhất tỷ lệ giữa k đơn vị.
type Homogeneity struct {
	TestResult
	CramersV      float64 `json:"cramers_v"`
	PooledRate    float64 `json:"pooled_rate"`
	SmallExpected int     `json:"small_expected_cells"` // số ô có tần số kỳ vọng < 5 (kết quả kém tin cậy nếu > 0)
}

// ChiSquareHomogeneity kiểm định H0: mọi đơn vị có cùng tỷ lệ (bảng k×2).
func ChiSquareHomogeneity(units []Count, conf float64) (Homogeneity, error) {
	if err := checkConf(conf); err != nil {
		return Homogeneity{}, err
	}
	if len(units) < 2 {
		return Homogeneity{}, ErrTooFew
	}
	var sx, sn float64
	for _, u := range units {
		if err := checkCount(u.Numerator, u.Denominator); err != nil {
			return Homogeneity{}, err
		}
		sx += u.Numerator
		sn += u.Denominator
	}
	pool := sx / sn
	var chi2 float64
	small := 0
	for _, u := range units {
		for _, c := range [][2]float64{{u.Numerator, u.Denominator * pool}, {u.Denominator - u.Numerator, u.Denominator * (1 - pool)}} {
			if c[1] < 5 {
				small++
			}
			if c[1] > 0 {
				chi2 += sq(c[0]-c[1]) / c[1]
			}
		}
	}
	df := float64(len(units) - 1)
	pv := 1 - ChiSquareCDF(chi2, df)
	return Homogeneity{
		TestResult: TestResult{
			Method: "Kiểm định khi bình phương đồng nhất", Statistic: chi2, DF: ptr(df),
			PValue: pv, Significant: pv < 1-conf,
		},
		CramersV:      math.Sqrt(chi2 / sn),
		PooledRate:    pool * 100,
		SmallExpected: small,
	}, nil
}

// MeanComparison là kết quả kiểm định t Welch so sánh hai trung bình.
type MeanComparison struct {
	Mean1      float64    `json:"mean1"`
	Mean2      float64    `json:"mean2"`
	Difference float64    `json:"difference"`
	DiffCI     Interval   `json:"difference_ci"`
	CohenD     float64    `json:"cohen_d"`
	Test       TestResult `json:"test"`
}

// WelchTTest so sánh trung bình hai nhóm không giả định phương sai bằng nhau
// (ví dụ điểm thi trung bình các trường thành thị và nông thôn).
func WelchTTest(a, b []float64, conf float64) (MeanComparison, error) {
	if err := checkConf(conf); err != nil {
		return MeanComparison{}, err
	}
	sa, err := Describe(a)
	if err != nil {
		return MeanComparison{}, err
	}
	sb, err := Describe(b)
	if err != nil {
		return MeanComparison{}, err
	}
	if sa.N < 2 || sb.N < 2 {
		return MeanComparison{}, ErrTooFew
	}
	va, vb := *sa.Variance/float64(sa.N), *sb.Variance/float64(sb.N)
	se := math.Sqrt(va + vb)
	if se == 0 {
		return MeanComparison{}, ErrConstantSeries
	}
	df := sq(va+vb) / (va*va/float64(sa.N-1) + vb*vb/float64(sb.N-1))
	d := sa.Mean - sb.Mean
	t := d / se
	pv := twoSidedTP(t, df)
	h := tCrit(conf, df) * se
	pooled := math.Sqrt((float64(sa.N-1)**sa.Variance + float64(sb.N-1)**sb.Variance) / float64(sa.N+sb.N-2))
	cd := 0.0
	if pooled > 0 {
		cd = d / pooled
	}
	return MeanComparison{
		Mean1: sa.Mean, Mean2: sb.Mean, Difference: d,
		DiffCI: Interval{Lower: d - h, Upper: d + h},
		CohenD: cd,
		Test: TestResult{
			Method: "Kiểm định t Welch", Statistic: t, DF: ptr(df), PValue: pv, Significant: pv < 1-conf,
		},
	}, nil
}

// Correlation là kết quả tương quan giữa hai chỉ số.
type Correlation struct {
	Method   string     `json:"method"`
	N        int        `json:"n"`
	R        float64    `json:"r"`
	RSquared float64    `json:"r_squared"`
	CI       *Interval  `json:"ci,omitempty"` // khoảng Fisher z, cần n > 3
	Test     TestResult `json:"test"`
	Strength string     `json:"strength"` // diễn giải theo |r|
}

// Pearson tính hệ số tương quan tuyến tính Pearson, kiểm định H0: ρ = 0 bằng thống kê t
// và khoảng tin cậy qua biến đổi Fisher z.
func Pearson(x, y []float64, conf float64) (Correlation, error) {
	return correlate(x, y, conf, "Pearson")
}

// Spearman tính hệ số tương quan hạng Spearman (vững với ngoại lai, quan hệ đơn điệu).
func Spearman(x, y []float64, conf float64) (Correlation, error) {
	if len(x) != len(y) {
		return Correlation{}, ErrLength
	}
	if err := checkFinite(x, y); err != nil {
		return Correlation{}, err
	}
	return correlate(Ranks(x, false), Ranks(y, false), conf, "Spearman")
}

func correlate(x, y []float64, conf float64, method string) (Correlation, error) {
	if err := checkConf(conf); err != nil {
		return Correlation{}, err
	}
	if len(x) != len(y) {
		return Correlation{}, ErrLength
	}
	if err := checkFinite(x, y); err != nil {
		return Correlation{}, err
	}
	n := len(x)
	if n < 3 {
		return Correlation{}, ErrTooFew
	}
	mx, my := Mean(x), Mean(y)
	var sxy, sxx, syy float64
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return Correlation{}, ErrConstantSeries
	}
	r := math.Max(-1, math.Min(1, sxy/math.Sqrt(sxx*syy)))
	df := float64(n - 2)
	var t, pv float64
	if math.Abs(r) >= 1 {
		t, pv = math.Copysign(math.MaxFloat64, r), 0
	} else {
		t = r * math.Sqrt(df/(1-r*r))
		pv = twoSidedTP(t, df)
	}
	c := Correlation{
		Method: method, N: n, R: r, RSquared: r * r,
		Test: TestResult{
			Method: "Kiểm định t cho hệ số tương quan", Statistic: clampFinite(t), DF: ptr(df),
			PValue: pv, Significant: pv < 1-conf,
		},
		Strength: strength(r),
	}
	if n > 3 && math.Abs(r) < 1 {
		z, se := math.Atanh(r), 1/math.Sqrt(float64(n-3))
		h := zCrit(conf) * se
		c.CI = &Interval{Lower: math.Tanh(z - h), Upper: math.Tanh(z + h)}
	}
	return c, nil
}

func strength(r float64) string {
	a := math.Abs(r)
	dir := "thuận"
	if r < 0 {
		dir = "nghịch"
	}
	switch {
	case a < 0.1:
		return "không đáng kể"
	case a < 0.3:
		return "yếu, " + dir
	case a < 0.5:
		return "vừa, " + dir
	case a < 0.7:
		return "khá mạnh, " + dir
	default:
		return "mạnh, " + dir
	}
}

// BenjaminiHochberg hiệu chỉnh giá trị p khi so sánh nhiều đơn vị cùng lúc, kiểm soát
// tỷ lệ phát hiện sai (FDR). Trả về giá trị q theo đúng thứ tự đầu vào.
func BenjaminiHochberg(pvals []float64) []float64 {
	m := len(pvals)
	idx := make([]int, m)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return pvals[idx[a]] < pvals[idx[b]] })
	q := make([]float64, m)
	prev := 1.0
	for k := m - 1; k >= 0; k-- {
		i := idx[k]
		v := math.Min(prev, pvals[i]*float64(m)/float64(k+1))
		q[i] = math.Min(1, v)
		prev = v
	}
	return q
}

// FunnelStatus là vị trí của đơn vị trên biểu đồ phễu.
type FunnelStatus string

const (
	FunnelWithin   FunnelStatus = "within"    // trong giới hạn 95%
	FunnelAbove95  FunnelStatus = "above_95"  // cao hơn giới hạn 95% (cảnh báo)
	FunnelAbove998 FunnelStatus = "above_998" // cao hơn giới hạn 99,8% (khác biệt rõ)
	FunnelBelow95  FunnelStatus = "below_95"  // thấp hơn giới hạn 95%
	FunnelBelow998 FunnelStatus = "below_998" // thấp hơn giới hạn 99,8%
)

// FunnelUnit là một đơn vị trên biểu đồ phễu (tỷ lệ theo %).
type FunnelUnit struct {
	Label       string       `json:"label"`
	Numerator   float64      `json:"numerator"`
	Denominator float64      `json:"denominator"`
	Rate        float64      `json:"rate"`
	CI          Interval     `json:"ci"` // khoảng Wilson 95%
	Z           float64      `json:"z"`
	Status      FunnelStatus `json:"status"`
	Rank        float64      `json:"rank"` // 1 là tỷ lệ cao nhất
}

// FunnelPoint là một điểm của đường giới hạn phễu tại cỡ mẫu N.
type FunnelPoint struct {
	N        float64 `json:"n"`
	Lower95  float64 `json:"lower95"`
	Upper95  float64 `json:"upper95"`
	Lower998 float64 `json:"lower998"`
	Upper998 float64 `json:"upper998"`
}

// Funnel là kết quả biểu đồ phễu.
type Funnel struct {
	Target        float64       `json:"target"`        // tỷ lệ tham chiếu (%), mặc định tỷ lệ gộp
	Dispersion    float64       `json:"dispersion"`    // φ = Σz²/k; > 1 là phân tán quá mức
	Overdispersed bool          `json:"overdispersed"` // φ vượt 1 + 2√(2/k)
	Adjusted      bool          `json:"adjusted"`      // giới hạn đã nhân √φ
	Units         []FunnelUnit  `json:"units"`
	Curve         []FunnelPoint `json:"curve"`
}

const (
	z95  = 1.959963984540054
	z998 = 3.090232306167813
)

// FunnelPlot so sánh tỷ lệ của nhiều đơn vị có quy mô khác nhau với tỷ lệ tham chiếu
// (Spiegelhalter 2005). Đơn vị nhỏ có dao động ngẫu nhiên lớn hơn, nên dùng giới hạn
// phụ thuộc cỡ mẫu thay vì xếp hạng thô. target = nil thì lấy tỷ lệ gộp.
// adjust = true thì nới giới hạn theo hệ số phân tán φ khi có phân tán quá mức.
func FunnelPlot(units []Count, target *float64, adjust bool) (Funnel, error) {
	if len(units) == 0 {
		return Funnel{}, ErrEmpty
	}
	var sx, sn, minN, maxN float64
	minN = math.Inf(1)
	for _, u := range units {
		if err := checkCount(u.Numerator, u.Denominator); err != nil {
			return Funnel{}, err
		}
		sx += u.Numerator
		sn += u.Denominator
		minN = math.Min(minN, u.Denominator)
		maxN = math.Max(maxN, u.Denominator)
	}
	p0 := sx / sn
	if target != nil {
		if *target < 0 || *target > 100 {
			return Funnel{}, ErrCount
		}
		p0 = *target / 100
	}
	k := float64(len(units))
	out := Funnel{Target: p0 * 100, Units: make([]FunnelUnit, len(units))}
	rates := make([]float64, len(units))
	var sumZ2 float64
	for i, u := range units {
		p := u.Numerator / u.Denominator
		rates[i] = p
		se := math.Sqrt(p0 * (1 - p0) / u.Denominator)
		z := 0.0
		if se > 0 {
			z = (p - p0) / se
		}
		sumZ2 += z * z
		w, _ := WilsonInterval(u.Numerator, u.Denominator, 0.95)
		out.Units[i] = FunnelUnit{
			Label: u.Label, Numerator: u.Numerator, Denominator: u.Denominator,
			Rate: p * 100, CI: pct(w), Z: z,
		}
	}
	out.Dispersion = sumZ2 / k
	out.Overdispersed = k >= 2 && out.Dispersion > 1+2*math.Sqrt(2/k)
	scale := 1.0
	if adjust && out.Overdispersed {
		scale = math.Sqrt(out.Dispersion)
		out.Adjusted = true
	}
	ranks := Ranks(rates, true)
	for i := range out.Units {
		z := out.Units[i].Z / scale
		out.Units[i].Rank = ranks[i]
		switch {
		case z > z998:
			out.Units[i].Status = FunnelAbove998
		case z > z95:
			out.Units[i].Status = FunnelAbove95
		case z < -z998:
			out.Units[i].Status = FunnelBelow998
		case z < -z95:
			out.Units[i].Status = FunnelBelow95
		default:
			out.Units[i].Status = FunnelWithin
		}
	}
	// Đường giới hạn: 60 điểm cách đều theo thang log từ cỡ mẫu nhỏ nhất đến lớn nhất.
	lo, hi := math.Max(1, minN*0.8), maxN*1.1
	const steps = 60
	for s := 0; s <= steps; s++ {
		n := lo * math.Pow(hi/lo, float64(s)/steps)
		se := scale * math.Sqrt(p0*(1-p0)/n)
		out.Curve = append(out.Curve, FunnelPoint{
			N:        n,
			Lower95:  clamp01(p0-z95*se) * 100,
			Upper95:  clamp01(p0+z95*se) * 100,
			Lower998: clamp01(p0-z998*se) * 100,
			Upper998: clamp01(p0+z998*se) * 100,
		})
	}
	return out, nil
}

func sq(x float64) float64      { return x * x }
func clamp01(x float64) float64 { return math.Max(0, math.Min(1, x)) }
func pct(i Interval) Interval   { return Interval{Lower: i.Lower * 100, Upper: i.Upper * 100} }
func clampFinite(x float64) float64 {
	if math.IsInf(x, 1) {
		return math.MaxFloat64
	}
	if math.IsInf(x, -1) {
		return -math.MaxFloat64
	}
	return x
}

// CorrelationMatrix là ma trận tương quan giữa nhiều chỉ số (đối xứng, đường chéo bằng 1).
type CorrelationMatrix struct {
	Method string      `json:"method"`
	Names  []string    `json:"names"`
	R      [][]float64 `json:"r"`
	P      [][]float64 `json:"p"` // giá trị p hai phía, đường chéo bằng 0
	Q      [][]float64 `json:"q"` // giá trị p hiệu chỉnh Benjamini–Hochberg trên các cặp
	N      int         `json:"n"`
}

// CorrMatrix tính ma trận tương quan Pearson (spearman = false) hoặc Spearman cho các biến
// cùng độ dài (mỗi biến là một chỉ số, mỗi phần tử là một xã hoặc trường).
func CorrMatrix(names []string, vars [][]float64, spearman bool) (CorrelationMatrix, error) {
	k := len(vars)
	if k < 2 || len(names) != k {
		return CorrelationMatrix{}, ErrTooFew
	}
	m := CorrelationMatrix{Method: "Pearson", Names: names, N: len(vars[0])}
	if spearman {
		m.Method = "Spearman"
	}
	m.R, m.P, m.Q = square(k), square(k), square(k)
	var pairs [][2]int
	var pv []float64
	for i := 0; i < k; i++ {
		m.R[i][i] = 1
		for j := i + 1; j < k; j++ {
			var c Correlation
			var err error
			if spearman {
				c, err = Spearman(vars[i], vars[j], 0.95)
			} else {
				c, err = Pearson(vars[i], vars[j], 0.95)
			}
			if err != nil {
				return CorrelationMatrix{}, err
			}
			m.R[i][j], m.R[j][i] = c.R, c.R
			m.P[i][j], m.P[j][i] = c.Test.PValue, c.Test.PValue
			pairs = append(pairs, [2]int{i, j})
			pv = append(pv, c.Test.PValue)
		}
	}
	for idx, q := range BenjaminiHochberg(pv) {
		i, j := pairs[idx][0], pairs[idx][1]
		m.Q[i][j], m.Q[j][i] = q, q
	}
	return m, nil
}

func square(k int) [][]float64 {
	out := make([][]float64, k)
	for i := range out {
		out[i] = make([]float64, k)
	}
	return out
}

// Contribution là phần đóng góp của một đơn vị vào thay đổi tỷ lệ chung (điểm %).
type Contribution struct {
	Label        string  `json:"label"`
	Before       float64 `json:"before"`       // tỷ lệ của đơn vị kỳ trước (%)
	After        float64 `json:"after"`        // tỷ lệ của đơn vị kỳ sau (%)
	Contribution float64 `json:"contribution"` // điểm %, tổng các đóng góp = thay đổi tỷ lệ chung
}

// ContributionResult là phân rã thay đổi tỷ lệ chung theo đơn vị (biểu đồ thác nước).
type ContributionResult struct {
	Before float64        `json:"before"` // tỷ lệ chung kỳ trước (%)
	After  float64        `json:"after"`  // tỷ lệ chung kỳ sau (%)
	Change float64        `json:"change"` // điểm %
	Units  []Contribution `json:"units"`  // sắp theo đóng góp giảm dần
}

// Contributions phân rã thay đổi của tỷ lệ gộp P = Σx/Σn giữa hai kỳ thành đóng góp từng đơn vị:
// c_i = x_i(sau)/N(sau) - x_i(trước)/N(trước); Σc_i đúng bằng P(sau) - P(trước), kể cả khi quy mô
// từng đơn vị thay đổi. Đơn vị chỉ có ở một kỳ được tính với số đếm 0 ở kỳ còn lại.
func Contributions(before, after []Count) (ContributionResult, error) {
	if len(before) == 0 || len(after) == 0 {
		return ContributionResult{}, ErrEmpty
	}
	type pair struct{ b, a *Count }
	order := []string{}
	m := map[string]*pair{}
	add := func(list []Count, isAfter bool) error {
		for i := range list {
			u := &list[i]
			if err := checkCount(u.Numerator, u.Denominator); err != nil {
				return err
			}
			p, ok := m[u.Label]
			if !ok {
				p = &pair{}
				m[u.Label] = p
				order = append(order, u.Label)
			}
			if isAfter {
				if p.a != nil {
					return errors.New("trùng nhãn đơn vị: " + u.Label)
				}
				p.a = u
			} else {
				if p.b != nil {
					return errors.New("trùng nhãn đơn vị: " + u.Label)
				}
				p.b = u
			}
		}
		return nil
	}
	if err := add(before, false); err != nil {
		return ContributionResult{}, err
	}
	if err := add(after, true); err != nil {
		return ContributionResult{}, err
	}
	var xb, nb, xa, na float64
	for _, u := range before {
		xb += u.Numerator
		nb += u.Denominator
	}
	for _, u := range after {
		xa += u.Numerator
		na += u.Denominator
	}
	res := ContributionResult{Before: xb / nb * 100, After: xa / na * 100}
	res.Change = res.After - res.Before
	for _, l := range order {
		p := m[l]
		c := Contribution{Label: l}
		var cb, ca float64
		if p.b != nil {
			c.Before = p.b.Numerator / p.b.Denominator * 100
			cb = p.b.Numerator / nb
		}
		if p.a != nil {
			c.After = p.a.Numerator / p.a.Denominator * 100
			ca = p.a.Numerator / na
		}
		c.Contribution = (ca - cb) * 100
		res.Units = append(res.Units, c)
	}
	sort.SliceStable(res.Units, func(i, j int) bool { return res.Units[i].Contribution > res.Units[j].Contribution })
	return res, nil
}
