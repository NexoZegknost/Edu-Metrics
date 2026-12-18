package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/stats"
)

// maxStatsItems giới hạn số phần tử mỗi dãy đầu vào của API thống kê
// (đủ cho mọi trường học của một tỉnh, chặn yêu cầu quá nặng).
const maxStatsItems = 20000

// registerStats đăng ký các route phân tích thống kê. Các route nhận dữ liệu trong thân
// request (không phụ thuộc kho dữ liệu), nên dùng được cho cả dữ liệu đã lưu lẫn dữ liệu nhập tạm.
func (s *server) registerStats(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/stats/describe", statsHandler(s.log, describeHandler))
	mux.HandleFunc("POST /api/v1/stats/proportions", statsHandler(s.log, proportionsHandler))
	mux.HandleFunc("POST /api/v1/stats/compare-proportions", statsHandler(s.log, compareProportionsHandler))
	mux.HandleFunc("POST /api/v1/stats/compare-means", statsHandler(s.log, compareMeansHandler))
	mux.HandleFunc("POST /api/v1/stats/correlation", statsHandler(s.log, correlationHandler))
	mux.HandleFunc("POST /api/v1/stats/forecast", statsHandler(s.log, forecastHandler))
	mux.HandleFunc("POST /api/v1/stats/correlation-matrix", statsHandler(s.log, correlationMatrixHandler))
	mux.HandleFunc("POST /api/v1/stats/contributions", statsHandler(s.log, contributionsHandler))
}

// badInput là lỗi do dữ liệu người dùng gửi lên (HTTP 422).
type badInput struct{ msg string }

func (e badInput) Error() string { return e.msg }

func invalid(format string, a ...any) error { return badInput{fmt.Sprintf(format, a...)} }

// statsHandler giải mã JSON vào T, gọi hàm xử lý và trả kết quả; lỗi trả về dạng
// application/problem+json (RFC 9457).
func statsHandler[T any](log *slog.Logger, fn func(T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in T
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				writeProblem(w, r, http.StatusRequestEntityTooLarge, "thân yêu cầu vượt 1 MiB")
				return
			}
			writeProblem(w, r, http.StatusBadRequest, "JSON không hợp lệ: "+err.Error())
			return
		}
		out, err := fn(in)
		if err != nil {
			writeProblem(w, r, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeJSON(w, r, log, http.StatusOK, out)
	}
}

func confidence(c *float64) (float64, error) {
	if c == nil {
		return 0.95, nil
	}
	if !(*c >= 0.5 && *c < 1) {
		return 0, invalid("confidence phải nằm trong [0,5; 1)")
	}
	return *c, nil
}

func checkSize(name string, n int) error {
	if n > maxStatsItems {
		return invalid("%s có quá %d phần tử", name, maxStatsItems)
	}
	return nil
}

// ---- Thống kê mô tả ----

type describeRequest struct {
	Values     []float64 `json:"values"`
	Weights    []float64 `json:"weights,omitempty"`
	Labels     []string  `json:"labels,omitempty"`
	Bins       int       `json:"bins,omitempty"`
	Confidence *float64  `json:"confidence,omitempty"`
	Descending *bool     `json:"descending,omitempty"` // xếp hạng giảm dần (mặc định true)
}

type rankedItem struct {
	Index      int      `json:"index"`
	Label      string   `json:"label,omitempty"`
	Value      float64  `json:"value"`
	Rank       float64  `json:"rank"`
	Percentile float64  `json:"percentile"`
	Z          *float64 `json:"z,omitempty"`
}

type describeResponse struct {
	Summary        stats.Summary   `json:"summary"`
	MeanCI         *stats.Interval `json:"mean_ci,omitempty"`
	WeightedMean   *float64        `json:"weighted_mean,omitempty"`
	WeightedMedian *float64        `json:"weighted_median,omitempty"`
	Histogram      []stats.Bin     `json:"histogram"`
	Fences         stats.Fences    `json:"fences"`
	Outliers       []stats.Outlier `json:"outliers"`
	Ranking        []rankedItem    `json:"ranking"`
}

func describeHandler(in describeRequest) (any, error) {
	conf, err := confidence(in.Confidence)
	if err != nil {
		return nil, err
	}
	if err := checkSize("values", len(in.Values)); err != nil {
		return nil, err
	}
	if in.Labels != nil && len(in.Labels) != len(in.Values) {
		return nil, invalid("labels phải cùng độ dài với values")
	}
	if in.Bins < 0 || in.Bins > 100 {
		return nil, invalid("bins phải trong [0, 100]")
	}
	sum, err := stats.Describe(in.Values)
	if err != nil {
		return nil, err
	}
	out := describeResponse{Summary: sum, Outliers: []stats.Outlier{}}
	if sum.N >= 2 {
		ci, err := stats.MeanInterval(in.Values, conf)
		if err == nil {
			out.MeanCI = &ci
		}
	}
	if in.Weights != nil {
		wm, err := stats.WeightedMean(in.Values, in.Weights)
		if err != nil {
			return nil, err
		}
		wq, _ := stats.WeightedQuantile(in.Values, in.Weights, 0.5)
		out.WeightedMean, out.WeightedMedian = &wm, &wq
	}
	if out.Histogram, err = stats.Histogram(in.Values, in.Bins); err != nil {
		return nil, err
	}
	o, f, _ := stats.Outliers(in.Values, 1.5)
	if o != nil {
		out.Outliers = o
	}
	out.Fences = f
	desc := in.Descending == nil || *in.Descending
	ranks := stats.Ranks(in.Values, desc)
	pr := stats.PercentileRanks(in.Values)
	z, zerr := stats.ZScores(in.Values)
	out.Ranking = make([]rankedItem, len(in.Values))
	for i, v := range in.Values {
		it := rankedItem{Index: i, Value: v, Rank: ranks[i], Percentile: pr[i]}
		if in.Labels != nil {
			it.Label = in.Labels[i]
		}
		if zerr == nil {
			it.Z = &z[i]
		}
		out.Ranking[i] = it
	}
	return out, nil
}

// ---- Tỷ lệ nhiều đơn vị: biểu đồ phễu, khi bình phương ----

type proportionsRequest struct {
	Units      []stats.Count `json:"units"`
	Target     *float64      `json:"target,omitempty"`
	Confidence *float64      `json:"confidence,omitempty"`
	Adjust     bool          `json:"adjust_overdispersion,omitempty"`
}

type proportionsResponse struct {
	Funnel      stats.Funnel       `json:"funnel"`
	Homogeneity *stats.Homogeneity `json:"homogeneity,omitempty"`
	// QValues là giá trị p (so với tỷ lệ tham chiếu) đã hiệu chỉnh Benjamini–Hochberg, theo thứ tự units.
	QValues []float64 `json:"q_values"`
}

func proportionsHandler(in proportionsRequest) (any, error) {
	conf, err := confidence(in.Confidence)
	if err != nil {
		return nil, err
	}
	if err := checkSize("units", len(in.Units)); err != nil {
		return nil, err
	}
	f, err := stats.FunnelPlot(in.Units, in.Target, in.Adjust)
	if err != nil {
		return nil, err
	}
	out := proportionsResponse{Funnel: f}
	if len(in.Units) >= 2 {
		h, err := stats.ChiSquareHomogeneity(in.Units, conf)
		if err != nil {
			return nil, err
		}
		out.Homogeneity = &h
	}
	p := make([]float64, len(f.Units))
	for i, u := range f.Units {
		p[i] = 2 * (1 - stats.NormalCDF(abs(u.Z)))
	}
	out.QValues = stats.BenjaminiHochberg(p)
	return out, nil
}

// ---- So sánh hai tỷ lệ / hai trung bình ----

type compareProportionsRequest struct {
	A          stats.Count `json:"a"`
	B          stats.Count `json:"b"`
	Confidence *float64    `json:"confidence,omitempty"`
}

func compareProportionsHandler(in compareProportionsRequest) (any, error) {
	conf, err := confidence(in.Confidence)
	if err != nil {
		return nil, err
	}
	return stats.CompareProportions(in.A.Numerator, in.A.Denominator, in.B.Numerator, in.B.Denominator, conf)
}

type compareMeansRequest struct {
	A          []float64 `json:"a"`
	B          []float64 `json:"b"`
	Confidence *float64  `json:"confidence,omitempty"`
}

func compareMeansHandler(in compareMeansRequest) (any, error) {
	conf, err := confidence(in.Confidence)
	if err != nil {
		return nil, err
	}
	if err := checkSize("a", len(in.A)); err != nil {
		return nil, err
	}
	if err := checkSize("b", len(in.B)); err != nil {
		return nil, err
	}
	return stats.WelchTTest(in.A, in.B, conf)
}

// ---- Tương quan giữa hai chỉ số ----

type correlationRequest struct {
	X          []float64 `json:"x"`
	Y          []float64 `json:"y"`
	Confidence *float64  `json:"confidence,omitempty"`
}

type correlationResponse struct {
	Pearson  stats.Correlation `json:"pearson"`
	Spearman stats.Correlation `json:"spearman"`
	Fit      stats.LinearFit   `json:"fit"`
}

func correlationHandler(in correlationRequest) (any, error) {
	conf, err := confidence(in.Confidence)
	if err != nil {
		return nil, err
	}
	if err := checkSize("x", len(in.X)); err != nil {
		return nil, err
	}
	p, err := stats.Pearson(in.X, in.Y, conf)
	if err != nil {
		return nil, err
	}
	s, err := stats.Spearman(in.X, in.Y, conf)
	if err != nil {
		return nil, err
	}
	f, err := stats.FitLinear(in.X, in.Y, conf)
	if err != nil {
		return nil, err
	}
	return correlationResponse{Pearson: p, Spearman: s, Fit: f}, nil
}

// ---- Dự báo xu hướng ----

type forecastRequest struct {
	Points []struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	} `json:"points"`
	Horizon    []float64 `json:"horizon"`
	Scale      string    `json:"scale,omitempty"`
	Target     *float64  `json:"target,omitempty"`
	Direction  string    `json:"direction,omitempty"` // positive | inverse
	Confidence *float64  `json:"confidence,omitempty"`
}

func forecastHandler(in forecastRequest) (any, error) {
	conf, err := confidence(in.Confidence)
	if err != nil {
		return nil, err
	}
	if err := checkSize("points", len(in.Points)); err != nil {
		return nil, err
	}
	if len(in.Horizon) > 50 {
		return nil, invalid("horizon tối đa 50 điểm")
	}
	if in.Direction != "" && in.Direction != "positive" && in.Direction != "inverse" {
		return nil, invalid("direction phải là positive hoặc inverse")
	}
	x := make([]float64, len(in.Points))
	y := make([]float64, len(in.Points))
	for i, p := range in.Points {
		x[i], y[i] = p.X, p.Y
	}
	return stats.ForecastTrend(x, y, in.Horizon, stats.ForecastOptions{
		Scale: stats.Scale(in.Scale), Confidence: conf, Target: in.Target,
		Inverse: in.Direction == "inverse",
	})
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// ---- Ma trận tương quan nhiều chỉ số ----

type correlationMatrixRequest struct {
	Variables []struct {
		Name   string    `json:"name"`
		Values []float64 `json:"values"`
	} `json:"variables"`
	Method string `json:"method,omitempty"` // pearson | spearman
}

func correlationMatrixHandler(in correlationMatrixRequest) (any, error) {
	if len(in.Variables) > 60 {
		return nil, invalid("tối đa 60 biến")
	}
	if in.Method != "" && in.Method != "pearson" && in.Method != "spearman" {
		return nil, invalid("method phải là pearson hoặc spearman")
	}
	names := make([]string, len(in.Variables))
	vars := make([][]float64, len(in.Variables))
	for i, v := range in.Variables {
		if err := checkSize(v.Name, len(v.Values)); err != nil {
			return nil, err
		}
		names[i], vars[i] = v.Name, v.Values
	}
	return stats.CorrMatrix(names, vars, in.Method == "spearman")
}

// ---- Đóng góp từng đơn vị vào thay đổi tỷ lệ chung ----

type contributionsRequest struct {
	Before []stats.Count `json:"before"`
	After  []stats.Count `json:"after"`
}

func contributionsHandler(in contributionsRequest) (any, error) {
	if err := checkSize("before", len(in.Before)); err != nil {
		return nil, err
	}
	if err := checkSize("after", len(in.After)); err != nil {
		return nil, err
	}
	return stats.Contributions(in.Before, in.After)
}
