package odes

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/latex"
)

func TestPrintedMultistepZeroStability(t *testing.T) {
	const id = "ode.numerical.multistep"
	reg := testRegistry(t)
	typ := grader.GradingType(odeShippedTypes(t)[id])
	router := grader.NewRouter()
	defer router.Close()
	seen := map[[2]int]bool{}
	for seed := 1; seed <= 1000; seed++ {
		p := printedODE(t, reg, id, 3, seed)
		_, roots, _ := strings.Cut(p.Question, "first characteristic polynomial has roots ")
		var a, b int
		if _, err := fmt.Sscanf(roots, `$%d$ and $%d$, counted with multiplicity.`, &a, &b); err != nil ||
			!strings.Contains(p.Question, "two-step") || !strings.Contains(p.Question, "zero-stability") {
			t.Fatalf("seed %d: need both roots with multiplicity: %s", seed, p.Question)
		}
		seen[[2]int{a, b}] = true
		// The two modes are a^n and b^n. A repeated unit root also gives n*a^n.
		want := 1
		if a*a > 1 || b*b > 1 || (a == b && a*a == 1) {
			want = 0
		}
		if p.Answer != strconv.Itoa(want) || !router.Grade(typ, p.Answer, strconv.Itoa(want)+".0").Correct ||
			router.Grade(typ, p.Answer, strconv.Itoa(1-want)).Correct {
			t.Fatalf("%s: key %s, want %d", p.Question, p.Answer, want)
		}
	}
	for _, pair := range [][2]int{{1, -1}, {1, 0}, {1, 1}, {1, 2}} {
		if !seen[pair] {
			t.Errorf("no question with roots %v", pair)
		}
	}
}

func TestAB2StabilityLessons(t *testing.T) {
	lesson := func(t *testing.T, id string) string {
		t.Helper()
		body, err := os.ReadFile("../../../data/lessons/authored/" + id + ".md")
		if err != nil {
			t.Fatal(err)
		}
		return latex.Canonicalize(string(body), latex.Authored)
	}
	// Extrapolate the two slopes linearly and integrate over one step.
	// The two basis histories give the columns of the step matrix.
	check := func(t *testing.T, z, linear, constant float64) {
		t.Helper()
		step := func(now, prev float64) float64 { return now + z*(now+(now-prev)/2) }
		trace, det := step(1, 0), -step(0, 1)
		if linear != -trace || constant != det || math.Abs(det) <= 1 {
			t.Fatalf("z=%g: got coefficients (%g, %g), want (-trace, det)=(%g, %g) with |det| > 1", z, linear, constant, -trace, det)
		}
	}
	t.Run("multistep", func(t *testing.T) {
		_, poly, _ := strings.Cut(lesson(t, "ode.numerical.multistep"), `\xi^2-`)
		var a, b, c float64
		if _, err := fmt.Sscanf(poly, `(1+%fz/%f)\xi+z/%f=0`, &a, &b, &c); err != nil {
			t.Fatal("missing AB2 characteristic equation on the test problem")
		}
		// The former scalar test gives 1/8 here, but the roots have product 7/4.
		const z = 7.0 / 2
		check(t, z, -(1 + a*z/b), z/c)
	})
	t.Run("stiff mode", func(t *testing.T) {
		_, example, _ := strings.Cut(lesson(t, "ode.stiff.a_stability"), "## Worked example")
		var rate, h, linear, constant float64
		if _, err := fmt.Sscanf(strings.TrimSpace(example), `Compare on $y'=%fy$, $h=%f$`, &rate, &h); err != nil {
			t.Fatal("missing test equation and step size")
		}
		_, poly, _ := strings.Cut(example, `\xi^2`)
		if _, err := fmt.Sscanf(poly, `%f\xi%f=0`, &linear, &constant); err != nil {
			t.Fatal("missing AB2 quadratic in the stiff comparison")
		}
		check(t, h*rate, linear, constant)
	})
}
