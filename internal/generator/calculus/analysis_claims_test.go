package calculus

import (
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func TestRiemannCriteriaHypotheses(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	router := grader.NewRouter()
	defer router.Close()
	var reciprocal, finite bool
	for seed := int64(1); seed <= 1000; seed++ {
		p, err := reg.GenerateContext("calc.integral.riemann_criteria", generator.GeneratorContext{Seed: seed})
		if err != nil {
			t.Fatal(err)
		}
		want, wrong := "yes", "no"
		switch {
		case strings.Contains(p.Question, "1/x"):
			reciprocal = true
			want, wrong = "no", "yes"
			if !strings.Contains(p.Explanation, "diverges") || !strings.Contains(p.Explanation, `\int_t^1 dx/x=-\ln t$`) {
				t.Fatalf("the integral from t to 1 diverges as t decreases to zero: %s", p.Explanation)
			}
		case strings.Contains(p.Question, "finitely many discontinuities"):
			finite = true
			if !strings.Contains(p.Question, "bounded") || !strings.Contains(p.Question, "[a,b]") {
				t.Fatalf("one discontinuity can hide an unbounded pole: %s", p.Question)
			}
		case strings.Contains(p.Question, "irrational"), strings.Contains(p.Question, "1/(x"):
			want, wrong = "no", "yes"
		}
		// The concept's symbolic default still routes yes/no to the choice grader.
		if p.Answer != want || !router.Grade(grader.GradingSymbolic, p.Answer, want).Correct ||
			router.Grade(grader.GradingSymbolic, p.Answer, wrong).Correct {
			t.Fatalf("wrong verdict for %s: got %q, want %q", p.Question, p.Answer, want)
		}
	}
	if !reciprocal || !finite {
		t.Fatal("missing reciprocal or finite-discontinuity case")
	}
}

func TestCauchyCondensationHypotheses(t *testing.T) {
	// Without monotonicity, terms equal to 1/n at powers of two and
	// 1/n² elsewhere give a convergent series but a divergent condensation.
	reg := generator.NewRegistry()
	Register(reg)
	seen := false
	for seed := int64(1); seed <= 1000; seed++ {
		p, err := reg.GenerateContext("calc.series.cauchy_criterion", generator.GeneratorContext{Seed: seed})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(p.Question, "condensation") && !strings.Contains(p.Question, "multiplier") {
			seen = true
			if p.Answer != "yes" || !strings.Contains(p.Question, "positive") || !strings.Contains(p.Question, "nonincreasing") {
				t.Fatalf("wrong condensation claim: %s, answer %q", p.Question, p.Answer)
			}
		}
	}
	if !seen {
		t.Fatal("missing convergence comparison")
	}
}
