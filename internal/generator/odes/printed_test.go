package odes

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

// Check the question after registry formatting, not the generator's private facts.
func printedODE(t *testing.T, reg *generator.Registry, id string, kp, seed int) generator.Problem {
	t.Helper()
	p, err := reg.GenerateContext(id, generator.GeneratorContext{KPOrdinal: kp, Seed: int64(seed), Difficulty: 0.5})
	if err != nil {
		t.Fatalf("%s kp%d seed %d: %v", id, kp, seed, err)
	}
	return p
}

func TestSeparableScaffoldIntegral(t *testing.T) {
	steps := printedODE(t, testRegistry(t), "ode.first_order.separable", 1, 1).ScaffoldSteps
	if len(steps) != 3 || !strings.Contains(steps[0].Prompt, `\int_0^3 2x`) ||
		!strings.Contains(steps[1].Prompt, `y(0) = 4`) || !strings.Contains(steps[2].Prompt, `[y(3)]^2`) {
		t.Fatalf("unexpected separated IVP: %+v", steps)
	}
	// Integral of y dy = (y(3)^2 - y(0)^2)/2.
	integral, initialSquare := 3*3, 4*4
	router := grader.NewRouter()
	defer router.Close()
	for i, want := range []int{integral, initialSquare, initialSquare + 2*integral} {
		if !router.Grade(grader.GradingNumeric, steps[i].Answer, strconv.Itoa(want)).Correct {
			t.Fatalf("%s: key %s rejects %d", steps[i].Prompt, steps[i].Answer, want)
		}
	}
	if router.Grade(grader.GradingNumeric, steps[2].Answer, "25").Correct ||
		strings.Contains(steps[2].Prompt, "= 9 + 16") || !strings.Contains(steps[2].Explanation, "34") {
		t.Fatalf("incorrect combination: %+v", steps[2])
	}
}

func TestPrintedLogisticGrowth(t *testing.T) {
	const id = "ode.first_order.logistic"
	reg := testRegistry(t)
	typ := grader.GradingType(odeShippedTypes(t)[id])
	router := grader.NewRouter()
	defer router.Close()
	for _, tc := range []struct {
		kp    int
		topic string
		count int
	}{
		{2, "growth rate when", 20 * 9},
		{3, "at what population", 20},
		{3, "maximum growth rate", 20},
	} {
		t.Run(tc.topic, func(t *testing.T) {
			seen := map[[3]int64]bool{}
			for seed := 1; seed <= 4000 && len(seen) < tc.count; seed++ {
				p := printedODE(t, reg, id, tc.kp, seed)
				if !strings.Contains(p.Question, tc.topic) {
					continue
				}
				var r, k, n int64
				if _, err := fmt.Sscanf(p.Question, "For dP/dt = 0.%d P (1 - P/%d)", &r, &k); err != nil {
					t.Fatal(p.Question)
				}
				// r is in hundredths. The vertex is halfway between the two zeros.
				var want *big.Rat
				switch tc.topic {
				case "growth rate when":
					_, s, _ := strings.Cut(p.Question, "when P = ")
					if _, err := fmt.Sscan(s, &n); err != nil {
						t.Fatal(p.Question)
					}
					want = big.NewRat(r*n*(k-n), 100*k)
				case "at what population":
					want = big.NewRat(k, 2)
				case "maximum growth rate":
					want = big.NewRat(r*k, 400)
				}
				seen[[3]int64{r, k, n}] = true
				key, ok := new(big.Rat).SetString(p.Answer)
				if !ok || key.Cmp(want) != 0 || !strings.Contains(p.Explanation, "= "+p.Answer+".") {
					t.Fatalf("%s: key %s, want %s; %s", p.Question, p.Answer, want, p.Explanation)
				}
				if !router.Grade(typ, p.Answer, want.FloatString(4)).Correct ||
					!router.Grade(typ, p.Answer, want.RatString()).Correct ||
					router.Grade(typ, p.Answer, "-1").Correct {
					t.Fatalf("%s: incorrect grading for %s", p.Question, want)
				}
			}
			if len(seen) != tc.count {
				t.Fatalf("checked %d cases, want %d", len(seen), tc.count)
			}
		})
	}
}

func TestPrintedLindstedtCorrection(t *testing.T) {
	reg := testRegistry(t)
	seen := map[[2]int]bool{}
	for seed := 1; seed <= 500 && len(seen) < 15; seed++ {
		p := printedODE(t, reg, "ode.asymptotic.lindstedt", 1, seed)
		var coefficient, d int
		if _, err := fmt.Sscanf(p.Question, "The frequency correction is epsilon times %d. At epsilon equal to 1 over %d,", &coefficient, &d); err != nil {
			t.Fatal(p.Question)
		}
		shift, err := strconv.Atoi(p.Answer)
		if err != nil || d < 2 || d > 4 || shift < 1 || shift > 5 || d*shift != coefficient {
			t.Fatalf("%s: %d/%d is not %s", p.Question, coefficient, d, p.Answer)
		}
		seen[[2]int{coefficient, d}] = true
	}
	if len(seen) != 15 {
		t.Fatalf("checked %d correction pairs, want 15", len(seen))
	}
}

func TestPrintedODENormalizations(t *testing.T) {
	reg := testRegistry(t)
	for _, tc := range []struct {
		id     string
		kp     int
		marker string
		givens *regexp.Regexp
		valid  func(int, int, int) bool
	}{
		{"ode.first_order.linear", 1, "integrating factor", regexp.MustCompile(`\\frac\{(\d+)\}\{x\}y.*I\(1\) = 1.*x = (\d+)`),
			func(a, x, answer int) bool { return float64(answer) == math.Pow(float64(x), float64(a)) }},
		{"ode.second_order.variation_params", 1, "y_p(0)", regexp.MustCompile(`y'' \+ (\d+) y = (\d+).*constant particular solution`),
			func(a, b, answer int) bool { return a > 0 && a*answer == b }},
	} {
		t.Run(tc.id, func(t *testing.T) {
			seen := false
			for seed := 1; seed <= 100; seed++ {
				p := printedODE(t, reg, tc.id, tc.kp, seed)
				if !strings.Contains(p.Question, tc.marker) {
					continue
				}
				seen = true
				m := tc.givens.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("missing normalization: %s", p.Question)
				}
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				answer, err := strconv.Atoi(p.Answer)
				if err != nil || !tc.valid(a, b, answer) {
					t.Fatalf("%s: invalid key %s", p.Question, p.Answer)
				}
			}
			if !seen {
				t.Fatal("no matching question")
			}
		})
	}
}

func TestPrintedForcedOscillator(t *testing.T) {
	reg := testRegistry(t)
	const id = "ode.second_order.forced"
	t.Run("period", func(t *testing.T) {
		for seed := 1; seed <= 50; seed++ {
			p := printedODE(t, reg, id, 2, seed)
			var w int
			_, err := fmt.Sscanf(p.Question, "An oscillator has natural angular frequency %d.", &w)
			if err != nil || w <= 0 || !strings.Contains(p.Question, "two decimal places") ||
				p.Answer != big.NewRat(2, int64(w)).FloatString(2) {
				t.Fatalf("period coefficient: %s -> %s", p.Question, p.Answer)
			}
		}
	})
	t.Run("resonance", func(t *testing.T) {
		for seed := 1; seed <= 50; seed++ {
			p := printedODE(t, reg, id, 3, seed)
			var k, w, b int
			if _, err := fmt.Sscanf(p.Question, `For $y'' + %d y = \cos(%d t)$, a particular solution is $y_p = t\sin(%d t)/D$`, &k, &w, &b); err != nil {
				t.Fatalf("missing normalized forcing: %s", p.Question)
			}
			// (d²/dt² + k) t sin(bt) = 2b cos(bt) at resonance.
			if k != b*b || w != b || p.Answer != strconv.Itoa(2*b) {
				t.Fatalf("%s -> %s", p.Question, p.Answer)
			}
		}
	})
}

func TestPrintedReductionOrder(t *testing.T) {
	reg := testRegistry(t)
	seen := false
	for seed := 1; seed <= 60; seed++ {
		p := printedODE(t, reg, "ode.second_order.reduction", 1, seed)
		if strings.Contains(p.Explanation, `second-order equation in $v$.: false`) {
			t.Fatalf("v'' can occur: %s", p.Explanation)
		}
		if !strings.Contains(p.Question, `contains $w''$`) {
			continue
		}
		seen = true
		// The substitution gives v'' but only w' for w = v'.
		if !strings.Contains(p.Explanation, `contains $w''$.: false`) {
			t.Fatal(p.Explanation)
		}
		count := 0
		for _, truth := range []string{
			"needs one known", `sets $y = y_1 v$`, "first-order equation for", `proportional to $e^{-x}$`,
			"second solution formula", "is nonzero on the interval", "must be nonzero", "applies to linear homogeneous",
		} {
			if strings.Contains(p.Question, truth) {
				count++
			}
		}
		if p.Answer != strconv.Itoa(count) {
			t.Fatalf("%s: key %s, want %d", p.Question, p.Answer, count)
		}
	}
	if !seen {
		t.Fatal("no reduced equation for w = v'")
	}
}

// Check the worked examples themselves: the general theorem later in a lesson
// can be correct even when the example uses the opposite sign.
func TestODEWorkedSigns(t *testing.T) {
	example := func(file, heading string) string {
		t.Helper()
		raw, err := os.ReadFile("../../../data/lessons/" + file)
		if err != nil {
			t.Fatal(err)
		}
		_, after, ok := strings.Cut(string(raw), heading+"\n")
		if !ok {
			t.Fatalf("missing %s in %s", heading, file)
		}
		body, _, _ := strings.Cut(after, "\n##")
		return body
	}
	t.Run("Green", func(t *testing.T) {
		jump := example("teaching/ode.green.md", "## Worked: the jump across the spike")
		if !strings.Contains(jump, `G_{xx} = \delta`) || !strings.Contains(jump, `G_x(\xi^+)-G_x(\xi^-)=+1`) {
			t.Error("G'' = delta requires a positive unit jump")
		}
		body := example("teaching/ode.green.md", "## Worked: piecewise G on the unit interval")
		// Right minus left slope is -xi - (1-xi) = -1. The positive tent
		// therefore inverts -d²/dx², not d²/dx². For f = -1 we need y'' = 1.
		for _, term := range []string{`-y'' = f`, `x(1-\xi)`, `\xi(1-x)`, `f = -1`, `x(x-1)/2`, `-y'' = -1`} {
			if !strings.Contains(body, term) {
				t.Errorf("missing %q in the signed Dirichlet example", term)
			}
		}
	})
	t.Run("Lindstedt", func(t *testing.T) {
		body := example("authored/ode.asymptotic.lindstedt.md", "## Worked example")
		// At amplitude one, (d²/dτ² + 1)x1 must equal -cos(3τ)/4.
		m := regexp.MustCompile(`x_1=(-?)\\tfrac\{a\^3\}\{(\d+)\}\(\\cos3\\tau-\\cos\\tau\)`).FindStringSubmatch(body)
		if m == nil {
			t.Fatal("missing orbit correction")
		}
		denominator, _ := strconv.Atoi(m[1] + m[2])
		if 4*(1-3*3) != -denominator {
			t.Fatalf("incorrect third harmonic: %s", m[0])
		}
		// Independently integrate one quarter of the orbit from conservation of energy.
		const n = 64
		h := math.Pi / (2 * n)
		period := 0.0
		for i := 0; i < n; i++ {
			x := math.Sin((float64(i) + 0.5) * h)
			period += 4 * h / math.Sqrt(1+0.05*(1+x*x))
		}
		if !strings.Contains(body, fmt.Sprintf("%.4f", period)) {
			t.Fatalf("energy period %.4f missing", period)
		}
	})
}
