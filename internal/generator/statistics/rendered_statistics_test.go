package statistics

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

// Read the operands the learner sees, independently of the generator's Facts.
func renderedStat(t *testing.T, reg *generator.Registry, id string, kp, seed int) (generator.Problem, []int) {
	t.Helper()
	p, err := reg.GenerateContext(id, generator.GeneratorContext{KPOrdinal: kp, Seed: int64(seed), Difficulty: 0.5})
	if err != nil {
		t.Fatalf("%s kp%d seed %d: %v", id, kp, seed, err)
	}
	var values []int
	for _, token := range statProbeInts.FindAllString(p.Question, -1) {
		v, err := strconv.Atoi(token)
		if err != nil {
			t.Fatalf("%q: %v", p.Question, err)
		}
		values = append(values, v)
	}
	return p, values
}

func TestProbabilityTreeFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	for seed := 1; seed <= 1000; seed++ {
		kp := seed%3 + 1
		p, v := renderedStat(t, reg, "stat.prob.tree", kp, seed)
		if (kp == 2 && len(v) != 4) || (kp != 2 && len(v) != 2) || strings.Count(p.Question, "%") != len(v) {
			t.Fatalf("unexpected path labels: %s", p.Question)
		}
		for _, percent := range v {
			if percent < 0 || percent > 100 {
				t.Fatalf("invalid branch probability: %s", p.Question)
			}
		}
		// Work in hundredths of a percent until the final comparison.
		want := v[0] * v[1]
		switch kp {
		case 2:
			if v[0]+v[2] != 100 {
				t.Fatalf("first branches do not partition the sample space: %s", p.Question)
			}
			want += v[2] * v[3]
			sum := fmt.Sprintf("%d%% + %d%% = %d%%", v[0]*v[1]/100, v[2]*v[3]/100, want/100)
			if !strings.Contains(p.Explanation, sum) {
				t.Fatalf("expected %s in %s", sum, p.Explanation)
			}
		case 3:
			want = 10000 - want
		}
		got, err := strconv.Atoi(p.Answer)
		if err != nil || got < 0 || got > 100 || got*100 != want || p.Facts["answer"] != p.Answer {
			t.Fatalf("%s: got %q, want %d/100 percent", p.Question, p.Answer, want)
		}
	}
}

func TestStemLeafMedianFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	router := grader.NewRouter()
	var odd, tie, whole, half bool
	for seed := 1; seed <= 1000; seed++ {
		p, vals := renderedStat(t, reg, "stat.data.stem_leaf", 3, seed)
		if len(vals) == 0 || !strings.Contains(p.Question, "median") {
			t.Fatalf("missing data or median prompt: %s", p.Question)
		}
		sort.Ints(vals)
		want := fmt.Sprint(recomputeMedianOf(vals))
		if p.Answer != want || p.Facts["median"] != want || p.Facts["answer"] != want {
			t.Fatalf("%s: got %q, want %s (facts: %v)", p.Question, p.Answer, want, p.Facts)
		}
		n := len(vals)
		if n%2 != 0 {
			odd = true
			continue
		}
		a, b := vals[n/2-1], vals[n/2]
		if !strings.Contains(p.Explanation, fmt.Sprintf("(%d + %d)/2 = %s", a, b, want)) {
			t.Fatalf("missing average of both middle values: %s", p.Explanation)
		}
		switch {
		case a == b:
			tie = true
		case (a+b)%2 == 0:
			whole = true
		default:
			half = true
			if !router.Grade(grader.GradingNumeric, p.Answer, fmt.Sprintf("%d/2", a+b)).Correct ||
				router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(b)).Correct {
				t.Fatalf("%s: expected %d/2 to pass and %d to fail", p.Question, a+b, b)
			}
		}
	}
	if !odd || !tie || !whole || !half {
		t.Fatalf("median coverage: odd=%t tie=%t whole=%t half=%t", odd, tie, whole, half)
	}
}

func TestKaplanMeierFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			seen := map[int]bool{}
			for seed := 1; seed <= 1000; seed++ {
				p, v := renderedStat(t, reg, "stat.infer.kaplan_meier", kp, seed)
				if len(v) < 5 || !strings.Contains(p.Question, "censor") {
					t.Fatalf("expected four events and a censoring time: %s", p.Question)
				}
				events, censor := v[:4], v[4]
				if !(events[0] < events[1] && events[1] < censor && censor < events[2] && events[2] < events[3]) {
					t.Fatalf("expected censoring between the second and third events: %s", p.Question)
				}
				seen[events[0]] = true
				want := strconv.Itoa(recomputeKaplanMeier(t, kp, events, censor))
				var prompt, step string
				switch kp {
				case 1:
					prompt = fmt.Sprintf("numerator of S(%d)", events[0])
					if !strings.Contains(p.Question, "denominator 5") {
						t.Fatalf("first survival is %s/5: %s", want, p.Question)
					}
					step = want + "/5"
				case 2:
					prompt = fmt.Sprintf("at risk just before time %d", events[1])
					step = "5 - 1 = " + want
				case 3:
					prompt = "median survival time"
					step = "3/10"
				}
				if !strings.Contains(p.Question, prompt) || p.Answer != want || p.Facts["answer"] != want || !strings.Contains(p.Explanation, step) {
					t.Fatalf("%s: got %s (%s), want %s with step %s", p.Question, p.Answer, p.Explanation, want, step)
				}
			}
			for first := 2; first <= 7; first++ {
				if !seen[first] {
					t.Errorf("missing shift with first event at %d", first)
				}
			}
		})
	}
}

func TestStrictPercentileCountFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	var tie, distinct bool
	for seed := 1; seed <= 300; seed++ {
		p, v := renderedStat(t, reg, "stat.data.percentile", 3, seed)
		if len(v) < 3 || v[0] != len(v)-2 || !strings.Contains(p.Question, "below") {
			t.Fatalf("unexpected percentile question: %s", p.Question)
		}
		xs, percent := v[1:len(v)-1], v[len(v)-1]
		sort.Ints(xs)
		rank := 1
		for 100*rank < len(xs)*percent {
			rank++
		}
		cut := xs[rank-1]
		below := 0
		for _, x := range xs {
			if x < cut {
				below++
			}
		}
		tie = tie || below < rank-1
		distinct = distinct || below == rank-1
		if p.Answer != strconv.Itoa(below) || p.Facts["answer"] != p.Answer || p.Facts["value"] != strconv.Itoa(cut) {
			t.Fatalf("seed %d: %s got %s, want %d below %d", seed, p.Question, p.Answer, below, cut)
		}
	}
	if !tie || !distinct {
		t.Fatalf("rank coverage: earlier tie=%t, no earlier tie=%t", tie, distinct)
	}
}

func TestIntegralRMSFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	var unequal bool
	for seed := 1; seed <= 500; seed++ {
		p, err := reg.GenerateContext("stat.adv.rms", generator.GeneratorContext{Difficulty: 0.9, Seed: int64(seed)})
		if err != nil {
			t.Fatal(err)
		}
		var a, b int
		if n, err := fmt.Sscanf(p.Question, "Find the root mean square (RMS) of %d and %d.", &a, &b); err != nil || n != 2 {
			t.Fatalf("missing RMS inputs: %s", p.Question)
		}
		r, err := strconv.Atoi(p.Answer)
		if err != nil || r < 0 || 2*r*r != a*a+b*b {
			t.Fatalf("seed %d: %s got %s, want twice its square to be %d", seed, p.Question, p.Answer, a*a+b*b)
		}
		if !strings.Contains(p.Explanation, fmt.Sprintf(`\sqrt{%d} = %d`, r*r, r)) {
			t.Fatalf("missing exact mean square: %s", p.Explanation)
		}
		unequal = unequal || a != b
	}
	if !unequal {
		t.Fatal("no unequal RMS inputs")
	}
}

// All four cells of the two-event table must be nonnegative, including
// outcomes in neither event. Work in hundredths throughout.
func checkEventTable(t *testing.T, question string, a, b, both int) {
	t.Helper()
	cells := [4]int{both, a - both, b - both, 100 - a - b + both}
	for _, n := range cells {
		if n < 0 {
			t.Fatalf("impossible event table %v: %s", cells, question)
		}
	}
}

func TestEventIntersectionsFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	for _, id := range []string{"stat.prob.independence", "stat.prob.mutually_exclusive"} {
		t.Run(id, func(t *testing.T) {
			var lower, upper bool
			answers := map[string]bool{}
			for seed := 1; seed <= 1000; seed++ {
				p, v := renderedStat(t, reg, id, 1, seed)
				if len(v) != 6 || v[1] != 10 || v[3] != 10 || (v[5] != 10 && v[5] != 100) || !strings.Contains(p.Question, "{ and }") {
					t.Fatalf("expected three probabilities: %s", p.Question)
				}
				a, b, both := 10*v[0], 10*v[2], 100*v[4]/v[5]
				checkEventTable(t, p.Question, a, b, both)
				lower = lower || (both > 0 && a+b-both == 100)
				upper = upper || both == a || both == b
				want := "Not independent"
				if id == "stat.prob.mutually_exclusive" {
					want = "Not mutually exclusive"
					if both == 0 {
						want = "Mutually exclusive"
					}
				} else if 100*both == a*b {
					want = "Independent"
				}
				if p.Answer != want {
					t.Fatalf("%s got %q, want %q", p.Question, p.Answer, want)
				}
				answers[p.Answer] = true
			}
			if len(answers) != 2 || !lower || !upper {
				t.Fatalf("answers %v, positive lower bound=%t, upper bound=%t", answers, lower, upper)
			}
		})
	}
}

func TestUnionFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	for seed := 1; seed <= 300; seed++ {
		for kp := 1; kp <= 3; kp++ {
			p, v := renderedStat(t, reg, "stat.prob.union", kp, seed)
			if len(v) != 3 || strings.Count(p.Question, "%") != 3 {
				t.Fatalf("expected three percentages: %s", p.Question)
			}
			a, b, both := v[0], v[1], v[2]
			want := a + b - both
			switch kp {
			case 2:
				both = a + b - v[2]
				want = both
			case 3:
				both = v[1]
				b = v[2] - a + both
				want = b
			}
			checkEventTable(t, p.Question, a, b, both)
			if p.Answer != strconv.Itoa(want) {
				t.Fatalf("%s got %s, want %d", p.Question, p.Answer, want)
			}
		}
	}
}

func TestOutlierFencesFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	counts := map[int]bool{}
	var onFence bool
	for seed := 1; seed <= 300; seed++ {
		p, v := renderedStat(t, reg, "stat.spread.outlier", 3, seed)
		// The two supplied quartiles precede the seven observations, then 1.5.
		if len(v) != 11 || !strings.Contains(p.Question, "1.5 IQR") {
			t.Fatalf("unexpected outlier question: %s", p.Question)
		}
		xs := v[2:9]
		sort.Ints(xs)
		q1, q3 := xs[1], xs[5] // Medians of the halves excluding the median.
		if v[0] != q1 || v[1] != q3 {
			t.Fatalf("%s: quartiles of %v are %d and %d", p.Question, xs, q1, q3)
		}
		// Double the observations and fences to keep the comparison exact.
		lo, hi := 5*q1-3*q3, 5*q3-3*q1
		want := 0
		for _, x := range xs {
			onFence = onFence || 2*x == lo || 2*x == hi
			if 2*x < lo || 2*x > hi {
				want++
			}
		}
		counts[want] = true
		if p.Answer != strconv.Itoa(want) || p.Facts["answer"] != p.Answer {
			t.Fatalf("%s got %s, want %d", p.Question, p.Answer, want)
		}
	}
	if !onFence || !counts[0] || !counts[1] || !counts[2] {
		t.Fatalf("outlier coverage: counts=%v on fence=%t", counts, onFence)
	}
}

func TestPollProportionFromQuestion(t *testing.T) {
	reg := testStatRegistry(t)
	for seed := 1; seed <= 300; seed++ {
		for kp := 1; kp <= 3; kp++ {
			p, v := renderedStat(t, reg, "stat.infer.ci_proportion", kp, seed)
			if len(v) < 3 || v[0] < 1 || v[1] <= 0 || v[1] >= v[2] || v[0]*v[1]%v[2] != 0 {
				t.Fatalf("poll must yield a whole number of successes: %s", p.Question)
			}
			n, successes := v[0], v[0]*v[1]/v[2]
			// Express the standard error in terms of respondent counts.
			want := math.Sqrt(float64(successes*(n-successes)) / float64(n*n*n))
			if kp != 1 {
				_, text, ok := strings.Cut(p.Question, "z^* = ")
				var z float64
				if _, err := fmt.Sscanf(text, "%f", &z); !ok || err != nil {
					t.Fatalf("missing critical value: %s", p.Question)
				}
				want *= z
				if kp == 3 {
					want = float64(successes)/float64(n) - want
				}
			}
			got, err := strconv.ParseFloat(p.Answer, 64)
			if err != nil || !(math.Abs(got-want) < 0.00005) {
				t.Fatalf("%s got %s, want %.4f", p.Question, p.Answer, want)
			}
		}
	}
}
