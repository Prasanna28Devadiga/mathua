package statistics

import (
	"fmt"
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
