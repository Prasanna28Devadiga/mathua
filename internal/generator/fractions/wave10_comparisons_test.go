package fractions

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/mathutil"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func w10Sample(t *testing.T, reg *generator.Registry, id string, kp, seed int) generator.Problem {
	t.Helper()
	p, err := reg.GenerateContext(id, generator.GeneratorContext{
		KPOrdinal: kp, Seed: int64(seed), Difficulty: float64(seed%21) / 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Put all three distances over 2*den. A tie has no unique answer code.
func w10NearestByDistance(num, den int) int {
	d0 := 2 * num
	dHalf := mathutil.Abs(2*num - den)
	d1 := 2 * mathutil.Abs(num-den)
	switch {
	case d0 < dHalf && d0 < d1:
		return 0
	case dHalf < d0 && dHalf < d1:
		return 1
	case d1 < d0 && d1 < dHalf:
		return 2
	default:
		return -1
	}
}

// The app loads solution schemas that replace the generator's explanation.
// The worked benchmark or gap must still reach the learner.
func TestWave10ComparisonSolutions(t *testing.T) {
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	for id, kp := range map[string]int{
		"frac.div.estimate_quotient":  3,
		"frac.sub.estimate_diff":      1,
		"frac.equiv.benchmark_choice": 2,
		"frac.mixed.compare_whole":    3,
		"frac.mixed.word_compare":     3,
	} {
		p := w10Sample(t, reg, id, kp, 1)
		shown := loader.Assemble(id, p.Facts, "")
		if !strings.Contains(shown, p.Explanation) {
			t.Errorf("%s: solution for %q omits %q", id, p.Question, p.Explanation)
		}
	}
}

func TestWave10WholePartComparison(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for seed := 1; seed <= 1000; seed++ {
		p := w10Sample(t, reg, "frac.mixed.compare_whole", 1, seed)
		var w1, w2 int
		var x, y big.Rat
		if _, err := fmt.Sscanf(p.Question, "Compare %d %v and %d %v by whole part first. Which whole part is larger?", &w1, &x, &w2, &y); err != nil {
			t.Fatalf("unexpected question: %q", p.Question)
		}
		if w1 == w2 {
			t.Fatalf("%q has no larger whole part", p.Question)
		}
		want := "1"
		if w2 > w1 {
			want = "2"
		}
		if p.Answer != want {
			t.Fatalf("%q answered %s, want %s", p.Question, p.Answer, want)
		}
	}
}

func TestWave10MixedDistance(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, tc := range []struct{ id, format string }{
		{"frac.mixed.compare_whole", "How many whole units separate %d %v and %d %v?"},
		{"frac.mixed.word_compare", "Two hikers walk %d %v km and %d %v km. How many whole kilometres separate"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			for seed := 1; seed <= 1000; seed++ {
				p := w10Sample(t, reg, tc.id, 3, seed)
				var w1, w2 int64
				var x, y big.Rat
				if _, err := fmt.Sscanf(p.Question, tc.format, &w1, &x, &w2, &y); err != nil {
					t.Fatalf("unexpected question: %q", p.Question)
				}
				x.Add(&x, big.NewRat(w1, 1))
				y.Add(&y, big.NewRat(w2, 1))
				gap := new(big.Rat).Sub(&x, &y)
				gap.Abs(gap)
				want := new(big.Int).Quo(gap.Num(), gap.Denom()).String()
				if p.Answer != want {
					t.Fatalf("%q answered %s, want %s for a gap of %s", p.Question, p.Answer, want, gap)
				}
				var shown big.Rat
				if _, err := fmt.Sscanf(p.Explanation, "The gap is %v", &shown); err != nil || shown.Cmp(gap) != 0 {
					t.Fatalf("%q should explain a gap of %s: %s", p.Question, gap, p.Explanation)
				}
			}
		})
	}
}

func TestWave10NearestBenchmark(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, tc := range []struct {
		id string
		kp int
	}{
		{"frac.div.estimate_quotient", 3},
		{"frac.sub.estimate_diff", 1},
		{"frac.equiv.benchmark_choice", 2},
	} {
		t.Run(tc.id, func(t *testing.T) {
			for seed := 1; seed <= 1000; seed++ {
				p := w10Sample(t, reg, tc.id, tc.kp, seed)
				var a, b, c, d, num, den int
				var err error
				switch tc.id {
				case "frac.div.estimate_quotient":
					_, err = fmt.Sscanf(p.Question, "Is the quotient %d/%d divided by %d/%d closest to 0, 1/2 or 1?", &a, &b, &c, &d)
					num, den = a*d, b*c
				case "frac.sub.estimate_diff":
					_, err = fmt.Sscanf(p.Question, "Is the difference %d/%d - %d/%d closest to 0, 1/2 or 1?", &a, &b, &c, &d)
					num, den = a*d-c*b, b*d
				case "frac.equiv.benchmark_choice":
					_, err = fmt.Sscanf(p.Question, "Which benchmark is %d/%d closest to?", &num, &den)
				}
				if err != nil || den <= 0 || num < 0 {
					t.Fatalf("unexpected benchmark question: %q", p.Question)
				}
				want := w10NearestByDistance(num, den)
				if want < 0 {
					t.Fatalf("%q has two nearest benchmarks", p.Question)
				}
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%q answered %s, want %d", p.Question, p.Answer, want)
				}
				if tc.id == "frac.equiv.benchmark_choice" {
					_, half, ok := strings.Cut(p.Explanation, "to 1/2 is ")
					var n, d int
					if _, err := fmt.Sscanf(half, "%d/%d", &n, &d); !ok || err != nil || d <= 0 || 2*den*n != d*mathutil.Abs(2*num-den) {
						t.Fatalf("wrong distance to one half for %q: %s", p.Question, p.Explanation)
					}
				}
			}
		})
	}
}
