package analytics

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

var (
	pos = Rule{Direction: domain.Positive, EquivalenceThreshold: 0.5}
	inv = Rule{Direction: domain.Inverse, EquivalenceThreshold: 0.5}
)

func approx(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-3 {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func f(v float64) *float64 { return &v }

func mustEval(t *testing.T, r Rule, in Input) Result {
	t.Helper()
	res, err := Evaluate(r, in)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestAchievement(t *testing.T) {
	a, ok := Achievement(99.0, 99.2, domain.Positive)
	if !ok {
		t.Fatal("want defined")
	}
	approx(t, a, 99.798)
	a, _ = Achievement(1.4, 1.4, domain.Inverse)
	approx(t, a, 100)
	if a, _ := Achievement(1.57, 1.4, domain.Inverse); a >= 100 {
		t.Fatal("inverse indicator above target must not be met")
	}
}

func TestAchievementUndefinedNeverInf(t *testing.T) {
	cases := []struct {
		actual, target float64
		dir            domain.Direction
	}{
		{0, 0.04, domain.Inverse}, // bỏ học 0%: kết quả tốt nhất
		{0, 0, domain.Inverse},
		{5, 0, domain.Positive},
		{0, 0, domain.Positive},
	}
	for _, c := range cases {
		if v, ok := Achievement(c.actual, c.target, c.dir); ok || v != 0 {
			t.Errorf("Achievement(%v,%v,%s) = %v,%v; want undefined", c.actual, c.target, c.dir, v, ok)
		}
	}
	if v, ok := Achievement(0.5, 0, domain.Inverse); !ok || v != 0 {
		t.Errorf("inverse target 0, actual 0.5: got %v,%v want 0,true", v, ok)
	}
}

// Lỗi H1 của báo cáo đánh giá: kết quả phải luôn JSON hóa được.
func TestEvaluateEdgeCasesAreJSONSafe(t *testing.T) {
	cases := []struct {
		name    string
		rule    Rule
		in      Input
		wantMet bool
	}{
		{"inverse zero actual", inv, Input{Code: "A2", Value: 0, Target: f(0.04)}, true},
		{"inverse zero both", inv, Input{Code: "A2", Value: 0, Target: f(0)}, true},
		{"inverse zero target", inv, Input{Code: "A2", Value: 0.3, Target: f(0)}, false},
		{"positive zero target", pos, Input{Code: "B1", Value: 3, Target: f(0)}, true},
	}
	for _, c := range cases {
		r := mustEval(t, c.rule, c.in)
		if r.Met == nil || *r.Met != c.wantMet {
			t.Errorf("%s: met = %v, want %v", c.name, r.Met, c.wantMet)
		}
		if _, err := json.Marshal(r); err != nil {
			t.Errorf("%s: json: %v", c.name, err)
		}
	}
}

func TestEvaluateRejectsNonFinite(t *testing.T) {
	for _, in := range []Input{
		{Value: math.NaN()},
		{Value: 1, Target: f(math.Inf(1))},
		{Value: 1, Previous: f(math.NaN())},
		{Value: 1, NationalAvg: f(math.Inf(-1))},
	} {
		if _, err := Evaluate(pos, in); !errors.Is(err, ErrNotFinite) {
			t.Errorf("%+v: want ErrNotFinite, got %v", in, err)
		}
	}
	if _, err := Evaluate(Rule{Direction: "up"}, Input{}); err == nil {
		t.Error("want error for invalid direction")
	}
}

func TestMetBoundary(t *testing.T) {
	if !Met(98.91, 98.91, domain.Positive) || !Met(1.4, 1.4, domain.Inverse) {
		t.Fatal("equal to target must be met")
	}
	if !Met(0.1+0.2, 0.3, domain.Positive) {
		t.Fatal("float rounding must not flip result")
	}
}

func TestProgress(t *testing.T) {
	approx(t, Progress(98.91, 98.84, domain.Positive), 0.07)
	approx(t, Progress(1.40, 1.57, domain.Inverse), 0.17)
}

func TestGapClassification(t *testing.T) {
	cases := []struct {
		local, ref, threshold float64
		dir                   domain.Direction
		want                  GapStatus
	}{
		{98.84, 99.25, 0.5, domain.Positive, Equivalent},
		{99.0, 98.5, 0.5, domain.Positive, Equivalent},
		{98.0, 99.25, 0.5, domain.Positive, Worse},
		{1.0, 2.0, 0.5, domain.Inverse, Better},
		{100.2, 100.0, 0, domain.Positive, Better}, // đơn vị chưa có ngưỡng
		{100.0, 100.0, 0, domain.Positive, Equivalent},
	}
	for _, c := range cases {
		if got := ClassifyGap(Gap(c.local, c.ref, c.dir), c.threshold); got != c.want {
			t.Errorf("Gap(%v,%v,%s,%v) = %s, want %s", c.local, c.ref, c.dir, c.threshold, got, c.want)
		}
	}
}

func TestRate(t *testing.T) {
	if _, err := Rate(1, 0); !errors.Is(err, ErrZeroDenominator) {
		t.Fatal("want ErrZeroDenominator")
	}
	if _, err := Rate(math.NaN(), 1); !errors.Is(err, ErrNotFinite) {
		t.Fatal("want ErrNotFinite")
	}
}

func TestWeightedAverage(t *testing.T) {
	v, err := WeightedAverage([]Pair{{90, 100}, {10, 100}})
	if err != nil {
		t.Fatal(err)
	}
	approx(t, v, 50)
	v, _ = WeightedAverage([]Pair{{9, 10}, {10, 100}})
	approx(t, v, 19.0/110*100)
	if _, err := WeightedAverage(nil); err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestEvaluateAndShareMet(t *testing.T) {
	r1 := mustEval(t, pos, Input{Code: "B7", Component: "main", Breakdown: "TOTAL", Value: 98.95,
		Target: f(98.91), Previous: f(98.84), NationalAvg: f(99.0)})
	r2 := mustEval(t, inv, Input{Code: "A2", Value: 1.57, Target: f(1.4)})
	r3 := mustEval(t, pos, Input{Code: "A5", Value: 80})
	if !*r1.Met || *r2.Met || r3.Met != nil {
		t.Fatalf("unexpected met flags: %v %v %v", r1.Met, r2.Met, r3.Met)
	}
	if *r1.GapNationalSt != Equivalent {
		t.Fatalf("want equivalent, got %s", *r1.GapNationalSt)
	}
	share, ok := ShareMet([]Result{r1, r2, r3})
	if !ok || math.Abs(share-50) > 1e-9 {
		t.Fatalf("share = %v (%v)", share, ok)
	}
	if _, ok := ShareMet([]Result{r3}); ok {
		t.Fatal("no judged results must report ok=false")
	}
}

func FuzzEvaluateJSONSafe(f *testing.F) {
	f.Add(0.0, 0.04, 0.5, 1.0, true)
	f.Add(99.0, 0.0, 98.0, 100.0, false)
	f.Fuzz(func(t *testing.T, value, target, prev, ref float64, inverse bool) {
		rule := pos
		if inverse {
			rule = inv
		}
		r, err := Evaluate(rule, Input{Code: "X1", Value: value, Target: &target, Previous: &prev, NationalAvg: &ref})
		if err != nil {
			if !errors.Is(err, ErrNotFinite) {
				t.Fatalf("unexpected error %v", err)
			}
			return
		}
		if _, err := json.Marshal(r); err != nil {
			t.Fatalf("json: %v (%+v)", err, r)
		}
	})
}
