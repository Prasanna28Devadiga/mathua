package prealgebra

import (
	"fmt"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func TestFindRateMatchesPrintedPartAndTotal(t *testing.T) {
	const id = "pct.ops.find_rate"
	reg := prealgRegistry(t)
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 1000 {
		p := prealgSample(t, reg, id, i)
		var part string
		var total int64
		if _, err := fmt.Sscanf(p.Question, "%s is what percent of %d?", &part, &total); err != nil {
			t.Fatalf("parse %q: %v", p.Question, err)
		}
		// Check the exact value a learner sees, including any fractional part.
		shown, ok := new(big.Rat).SetString(part)
		rate, err := strconv.ParseInt(p.Answer, 10, 64)
		if !ok || err != nil || total <= 0 || shown.Cmp(big.NewRat(rate*total, 100)) != 0 {
			t.Fatalf("%s: incorrect rate %q", p.Question, p.Answer)
		}
		fraction := fmt.Sprintf(`\frac{%s}{%d} = \frac{%d}{100}`, part, total, rate)
		answer := fmt.Sprintf("%s is %d%% of %d", part, rate, total)
		got := loader.Assemble(id, p.Facts, "")
		if !strings.Contains(p.Explanation, fraction) || !strings.Contains(got, answer) {
			t.Fatalf("%s: inconsistent solutions: %q and %q", p.Question, p.Explanation, got)
		}
	}
}

func TestNormalizeSciNotationAcceptsUnicodeOperators(t *testing.T) {
	cases := []string{
		"8.97∗10^3",
		"8.97⋅10^3",
		"8.97∙10^3",
		`8.97\ast10^3`,
	}
	for _, in := range cases {
		if got := normalizeSciNotation(in); got != "8.97x10^3" {
			t.Errorf("normalizeSciNotation(%q) = %q, want 8.97x10^3", in, got)
		}
	}
	g := &sciNotationOpsGen{}
	if res := g.Grade("8.97x10^3", "8.97∗10^3"); !res.Correct {
		t.Errorf("Grade rejected Unicode multiplication: %+v", res)
	}
}

// Report 438: a run of signed order-of-operations questions began with 0, as
// in "0 + (-3) x 3", which does not exercise a signed leading term.
func TestNegOrderOpsGenStartsWithNegative(t *testing.T) {
	g := &negOrderOpsGen{}
	for i := 0; i < 500; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: rand.Float64()})
		a, _ := strconv.Atoi(p.Facts["a"])
		if a >= 0 {
			t.Fatalf("leading term %d is not negative in %q", a, p.Question)
		}
	}
}

// Report 439: 2/7 was rejected for 2:7 even though the sibling concept
// generator already accepts a slash as a ratio separator.
func TestRatioSimplifyAcceptsSlash(t *testing.T) {
	g := &ratioSimplifyGen{}
	cases := []struct {
		answer string
		want   bool
	}{
		{"2:7", true},
		{"2/7", true},
		{"2 to 7", true},
		{"7:2", false},
		{"10:35", false},
		{"two sevenths", false},
	}
	for _, c := range cases {
		if got := g.Grade("2:7", c.answer).Correct; got != c.want {
			t.Errorf("Grade(2:7, %q) = %v, want %v", c.answer, got, c.want)
		}
	}
}

// Report 499: the infinite-solutions wording defined only 0 and 1, then asked
// for the code for infinitely many solutions, which is 2. Every ordinal now
// states all three codes.
func TestNoSolutionPromptDefinesEveryCode(t *testing.T) {
	g := &w11bNoSolutionGen{}
	codes := []string{
		"Enter zero when there is no solution",
		"one when there is exactly one solution",
		"two when every number is a solution",
	}
	for _, kp := range []int{1, 2, 3} {
		for i := 0; i < 40; i++ {
			p := g.Generate(generator.GeneratorContext{KPOrdinal: kp})
			for _, want := range codes {
				if !strings.Contains(p.Question, want) {
					t.Fatalf("kp%d question does not state %q: %q", kp, want, p.Question)
				}
			}
			switch p.Answer {
			case "0", "1", "2":
			default:
				t.Fatalf("kp%d answered %q, which is not one of the codes", kp, p.Answer)
			}
		}
	}
}
