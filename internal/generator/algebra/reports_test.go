package algebra

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/solutions"
)

func reportSolutions(t *testing.T) *solutions.Loader {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatal(err)
	}
	return loader
}

func TestExponentialEquationAnswerMatchesRightHandSide(t *testing.T) {
	const id = "alg.eq.exponential"
	reg := batchRegistry(t)
	loader := reportSolutions(t)
	for i := range 1000 {
		p := sample(t, reg, id, i)
		var base, shift, rhs int
		if _, err := fmt.Sscanf(p.Question, "Solve: $%d^{x-%d} = %d$", &base, &shift, &rhs); err != nil {
			t.Fatalf("parse %q: %v", p.Question, err)
		}
		x, err := strconv.Atoi(p.Answer)
		if err != nil || x < shift || intPow(base, x-shift) != rhs {
			t.Fatalf("%s: x = %q does not satisfy the printed equation", p.Question, p.Answer)
		}
		// The right side's exponent is x minus the shift, not x itself.
		e := x - shift
		answer := fmt.Sprintf("x = %d", x)
		if !strings.Contains(p.Explanation, fmt.Sprintf("%d^{%d}", base, e)) ||
			!strings.Contains(p.Explanation, fmt.Sprintf("x-%d = %d", shift, e)) ||
			!strings.Contains(p.Explanation, answer) {
			t.Fatalf("%s: incorrect generator steps: %s", p.Question, p.Explanation)
		}
		got := loader.Assemble(id, p.Facts, "")
		if !strings.Contains(got, fmt.Sprintf("%d^%d", base, e)) ||
			!strings.Contains(got, fmt.Sprintf("x − %d = %d", shift, e)) ||
			!strings.Contains(got, answer) {
			t.Fatalf("%s: incorrect solution steps: %s", p.Question, got)
		}
	}
}

func TestCompoundInequalityUniqueIntegerAndExactBounds(t *testing.T) {
	const id = "alg.ineq.compound"
	reg := batchRegistry(t)
	loader := reportSolutions(t)
	ineq := regexp.MustCompile(`\$(\d+) < (\d+x(?: [+-] \d+)?) < (\d+)\$`)
	for i := range 1000 {
		p := sample(t, reg, id, i)
		if !strings.Contains(p.Question, "integer") {
			t.Fatalf("question does not restrict x to integers: %s", p.Question)
		}
		m := ineq.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("cannot parse inequality: %s", p.Question)
		}
		a, _ := strconv.Atoi(m[1])
		b, c := w3TestLinear(m[2])
		d, _ := strconv.Atoi(m[3])
		x, err := strconv.Atoi(p.Answer)
		satisfies := func(n int) bool { return a < b*n+c && b*n+c < d }
		if err != nil || b <= 0 || !satisfies(x) || satisfies(x-1) || satisfies(x+1) {
			t.Fatalf("%s: %q is not the unique integer solution", p.Question, p.Answer)
		}
		lo := big.NewRat(int64(a-c), int64(b)).RatString()
		hi := big.NewRat(int64(d-c), int64(b)).RatString()
		bounds := lo + " < x < " + hi
		for _, steps := range []string{p.Explanation, loader.Assemble(id, p.Facts, "")} {
			if !strings.Contains(steps, bounds) || !strings.Contains(steps, "integer") || !strings.Contains(steps, "x = "+p.Answer) {
				t.Fatalf("%s: want %s and x = %s in %q", p.Question, bounds, p.Answer, steps)
			}
		}
	}
}
