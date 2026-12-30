package precalculus

import (
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func TestRegisterCoversAllConcepts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, e := range all {
		p := e.gen.Generate(generator.GeneratorContext{Difficulty: 0.5})
		if p.Question == "" || p.Answer == "" || p.Explanation == "" {
			t.Errorf("%s produced empty field: q=%q a=%q", e.id, p.Question, p.Answer)
		}
	}
}

func TestFuzz(t *testing.T) {
	router := grader.NewRouter()
	for _, e := range all {
		gen := e.gen
		t.Run(e.id, func(t *testing.T) {
			for i := 0; i < 100; i++ {
				d := rand.Float64()
				p := gen.Generate(generator.GeneratorContext{Difficulty: d})
				if p.Question == "" || p.Answer == "" || p.Explanation == "" {
					t.Fatalf("empty field at difficulty=%.2f: q=%q a=%q e=%q", d, p.Question, p.Answer, p.Explanation)
				}
				correct := false
				for _, gt := range []grader.GradingType{
					grader.GradingNumeric,
					grader.GradingExpression,
					grader.GradingMultipleChoice,
					grader.GradingTuple,
					grader.GradingPolynomial,
				} {
					if res := router.Grade(gt, p.Answer, p.Answer); res.Correct {
						correct = true
						break
					}
				}
				if !correct {
					t.Fatalf("self-grade failed at difficulty=%.2f for question %q (answer=%q)", d, p.Question, p.Answer)
				}
				if gg, ok := gen.(interface {
					Grade(expected, userAnswer string) grader.Result
				}); ok {
					if res := gg.Grade(p.Answer, p.Answer); !res.Correct {
						t.Fatalf("custom Grade rejects own answer %q at difficulty=%.2f: %s", p.Answer, d, res.Feedback)
					}
				}
			}
		})
	}
}

func TestGradeRejectsWrongAnswers(t *testing.T) {
	cases := []struct {
		id       string
		expected string
		wrong    string
	}{
		{"precalc.vector.ops", "(3, -2)", "(3, 2)"},
		{"precalc.systems.nonlinear", "(1, 4)", "(2, 3)"},
		{"precalc.vector.basics", "5", "4"},
		{"precalc.func.piecewise", "7", "8"},
	}
	for _, c := range cases {
		for _, e := range all {
			if e.id != c.id {
				continue
			}
			gg, ok := e.gen.(interface {
				Grade(expected, userAnswer string) grader.Result
			})
			if !ok {
				continue
			}
			if res := gg.Grade(c.expected, c.expected); !res.Correct {
				t.Errorf("%s: expected answer should self-pass", c.id)
			}
			if res := gg.Grade(c.expected, c.wrong); res.Correct {
				t.Errorf("%s: wrong answer (%q) graded correct", c.id, c.wrong)
			}
		}
	}
}

func TestCanonPoly(t *testing.T) {
	cases := []struct {
		in   map[int]int
		want string
	}{
		{map[int]int{2: 1}, "x^2"},
		{map[int]int{1: -1}, "-x"},
		{map[int]int{0: 3}, "3"},
		{map[int]int{2: 2, 0: -3, 1: 1}, "2x^2 + x - 3"},
		{map[int]int{}, "0"},
	}
	for _, c := range cases {
		if got := canonPoly(c.in); got != c.want {
			t.Errorf("canonPoly(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func fuzzGen(t *testing.T, gen generator.Generator) {
	t.Helper()
	gr := grader.NewRouter()
	for i := 0; i < 100; i++ {
		d := rand.Float64()
		p := gen.Generate(generator.GeneratorContext{Difficulty: d})
		if p.Question == "" || p.Answer == "" || p.Explanation == "" {
			t.Errorf("empty field at difficulty=%.2f: q=%q a=%q e=%q", d, p.Question, p.Answer, p.Explanation)
		}
		res := gr.Grade(grader.GradingNumeric, p.Answer, p.Answer)
		if !res.Correct {
			res2 := gr.Grade(grader.GradingMultipleChoice, p.Answer, p.Answer)
			if !res2.Correct {
				t.Errorf("self-grade failed for %q (answer=%q)", p.Question, p.Answer)
			}
		}
	}
}

func TestFloorCeilingGen(t *testing.T) { fuzzGen(t, &floorCeilingGen{}) }
func TestHeavisideGen(t *testing.T)    { fuzzGen(t, &heavisideGen{}) }

func TestConicParabolaDoesNotEndWithAnEmptyExponent(t *testing.T) {
	g := &conicParabolaGen{}
	for i := 0; i < 100; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		if strings.Contains(p.Question, `x^\)`) {
			t.Fatalf("parabola printed an empty exponent: %q", p.Question)
		}
	}
}

func TestConicEllipseFocalDistance(t *testing.T) {
	axes := regexp.MustCompile(`a=(\d+).*b=(\d+)`)
	denoms := regexp.MustCompile(`x\^2\}\{(\d+)\}.*y\^2\}\{(\d+)\}`)
	g := &conicEllipseGen{}
	var named, horizontal, vertical bool
	for i := 0; i < 1000; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: []float64{0.4, 0.9}[i%2]})
		var majorSq, minorSq int
		if m := axes.FindStringSubmatch(p.Question); m != nil {
			named = true
			a, errA := strconv.Atoi(m[1])
			b, errB := strconv.Atoi(m[2])
			if errA != nil || errB != nil || a <= b || b <= 0 {
				t.Fatalf("expected a > b > 0 in %q", p.Question)
			}
			majorSq, minorSq = a*a, b*b
		} else if m := denoms.FindStringSubmatch(p.Question); m != nil {
			x, errX := strconv.Atoi(m[1])
			y, errY := strconv.Atoi(m[2])
			if errX != nil || errY != nil || x <= 0 || y <= 0 || x == y {
				t.Fatalf("invalid ellipse denominators in %q", p.Question)
			}
			horizontal = horizontal || x > y
			vertical = vertical || y > x
			majorSq, minorSq = max(x, y), min(x, y)
		} else {
			t.Fatalf("unrecognized ellipse question: %q", p.Question)
		}
		c, err := strconv.Atoi(p.Answer)
		if err != nil || c <= 0 || c*c+minorSq != majorSq {
			t.Fatalf("expected c² + b² = a², got c=%q for %q", p.Answer, p.Question)
		}
	}
	if !named || !horizontal || !vertical {
		t.Fatal("expected named axes and both orientations of the ellipse equation")
	}
}
