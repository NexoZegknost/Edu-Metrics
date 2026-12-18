package analytics

import (
	"math"
	"testing"

	"github.com/NexoZegknost/Edu-Metrics/backend/internal/domain"
)

const eps = 1e-6

func approx(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-3 {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func f(v float64) *float64 { return &v }

func TestAchievement(t *testing.T) {
	approx(t, Achievement(99.0, 99.2, domain.Positive), 99.798)
	approx(t, Achievement(1.4, 1.4, domain.Inverse), 100)
	if Achievement(1.57, 1.4, domain.Inverse) >= 100 {
		t.Fatal("inverse indicator above target must not be met")
	}
}

func TestProgress(t *testing.T) {
	approx(t, ProgressPP(98.91, 98.84, domain.Positive), 0.07)
	approx(t, ProgressPP(1.40, 1.57, domain.Inverse), 0.17)
}

func TestGapClassification(t *testing.T) {
	cases := []struct {
		local, ref float64
		dir        domain.Direction
		want       GapStatus
	}{
		{98.84, 99.25, domain.Positive, Equivalent},
		{99.0, 98.5, domain.Positive, Equivalent},
		{98.0, 99.25, domain.Positive, Worse},
		{1.0, 2.0, domain.Inverse, Better},
	}
	for _, c := range cases {
		if got := ClassifyGap(Gap(c.local, c.ref, c.dir)); got != c.want {
			t.Errorf("Gap(%v,%v,%s) = %s, want %s", c.local, c.ref, c.dir, got, c.want)
		}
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
	r1 := Evaluate(Input{Code: "B7", Value: 98.95, Direction: domain.Positive,
		Target: f(98.91), Previous: f(98.84), NationalAvg: f(99.0)})
	r2 := Evaluate(Input{Code: "A2", Value: 1.57, Direction: domain.Inverse, Target: f(1.4)})
	r3 := Evaluate(Input{Code: "A5", Value: 80})
	if !*r1.Met || *r2.Met || r3.Met != nil {
		t.Fatalf("unexpected met flags: %v %v %v", r1.Met, r2.Met, r3.Met)
	}
	if *r1.GapNationalSt != Equivalent {
		t.Fatalf("want equivalent, got %s", *r1.GapNationalSt)
	}
	share, ok := ShareMet([]Result{r1, r2, r3})
	if !ok || math.Abs(share-50) > eps {
		t.Fatalf("share = %v (%v)", share, ok)
	}
}
