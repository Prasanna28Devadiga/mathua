package precalculus

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

// Solve the question the registry serves, without reading the hidden operands.
func checkPrintedAnswers(t *testing.T, id string, kp int, solve func(string) int) {
	t.Helper()
	reg := generator.NewRegistry()
	Register(reg)
	for i := range 1000 {
		ctx := generator.GeneratorContext{Seed: int64(i + 1), Difficulty: float64(i%5) / 4, KPOrdinal: kp}
		p, err := reg.GenerateContext(id, ctx)
		if err != nil || p.Explanation == "" {
			t.Fatalf("%s kp%d seed %d: missing problem or explanation: %v", id, kp, ctx.Seed, err)
		}
		if want := solve(p.Question); p.Answer != strconv.Itoa(want) {
			t.Fatalf("%s kp%d seed %d: %q: got %s, want %d", id, kp, ctx.Seed, p.Question, p.Answer, want)
		}
	}
}

func scanQuestion(t *testing.T, question, format string, args ...any) {
	t.Helper()
	if n, err := fmt.Sscanf(question, format, args...); err != nil || n != len(args) {
		t.Fatalf("cannot read the givens in %q: %v", question, err)
	}
}

func TestPrintedRationalRootCandidates(t *testing.T) {
	checkPrintedAnswers(t, "precalc.poly.rational_roots", 0, func(question string) int {
		var lead, constant int
		_, coefficients, ok := strings.Cut(question, "leading coefficient ")
		if !ok {
			t.Fatalf("missing leading coefficient: %s", question)
		}
		scanQuestion(t, coefficients, "%d and constant term %d", &lead, &constant)
		candidates := make(map[string]bool)
		for p := -constant; p <= constant; p++ {
			if p == 0 || constant%p != 0 {
				continue
			}
			for q := 1; q <= lead; q++ {
				if lead%q == 0 {
					candidates[big.NewRat(int64(p), int64(q)).RatString()] = true
				}
			}
		}
		return len(candidates)
	})
}

func TestPrintedVerticalAsymptote(t *testing.T) {
	checkPrintedAnswers(t, "precalc.rational.asymptote", 0, func(question string) int {
		var a, b, d, e int
		fraction := strings.ReplaceAll(question, "x + ", "x")
		scanQuestion(t, fraction, `Where is the vertical asymptote of $f(x) = \frac{%dx%d}{%dx - %d}$?`, &a, &b, &d, &e)
		if d == 0 || e%d != 0 || a*(e/d)+b == 0 {
			t.Fatalf("expected an integer pole, not a hole: %s", question)
		}
		return e / d
	})
}

func TestPrintedPiecewiseOperations(t *testing.T) {
	// The rendered question omits coefficients of 1 and -1.
	explicit := strings.NewReplacer("=-x", "=-1x", "=x", "=1x")
	const branches = `For the piecewise functions $f$ and $g$ defined by $f(x)=%dx%d$ for $x<0$, $f(x)=%dx%d$ for $x\ge0$, $g(x)=%dx%d$ for $x<1$ and $g(x)=%dx%d$ for $x\ge1$, `
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			var atZero, atOne bool
			checkPrintedAnswers(t, "precalc.func.piecewise_operations", kp, func(question string) int {
				var a, b, c, d, e, f, g, h, x, y int
				args := []any{&a, &b, &c, &d, &e, &f, &g, &h, &x}
				if kp == 3 {
					scanQuestion(t, explicit.Replace(question), branches+`which branch pair applies at $x=%d$? Enter 1 for $x<0$, 2 for $0\le x<1$ and 3 for $x\ge1$.`, args...)
				} else {
					op := map[int]string{1: "+", 2: ""}[kp]
					scanQuestion(t, explicit.Replace(question), branches+`what is $f(%d)`+op+`g(%d)$?`, append(args, &y)...)
					if x != y {
						t.Fatalf("different inputs: %s", question)
					}
				}
				atZero = atZero || x == 0
				atOne = atOne || x == 1
				var left, right, pair int
				switch {
				case x < 0:
					left, right, pair = a*x+b, e*x+f, 1
				case x == 0:
					left, right, pair = d, f, 2
				default:
					left, right, pair = c*x+d, g*x+h, 3
				}
				switch kp {
				case 1:
					return left + right
				case 2:
					return left * right
				default:
					return pair
				}
			})
			if !atZero || !atOne {
				t.Fatal("missing an endpoint: want both 0 and 1")
			}
		})
	}
}

func TestPrintedParallelSlopes(t *testing.T) {
	checkPrintedAnswers(t, "precalc.analytic.parallel", 3, func(question string) int {
		var m1, m2 int
		scanQuestion(t, question, "Two parallel lines have slopes %d and %d. What is their slope difference?", &m1, &m2)
		if m1 != m2 {
			t.Fatalf("slopes are not parallel: %s", question)
		}
		return m1 - m2
	})
}

func printedSineDenominator(t *testing.T, question string) int {
	var side, radius int
	scanQuestion(t, question, `A side of length %d is opposite angle A in a triangle with circumradius %d. Write $\sin A = p/q$ in lowest terms with $q>0$. What is $q$?`, &side, &radius)
	if side <= 0 || side > 2*radius {
		t.Fatalf("no such chord: %s", question)
	}
	sine := big.NewRat(int64(side), int64(2*radius))
	return int(sine.Denom().Int64())
}

func TestPrintedLawOfSines(t *testing.T) {
	checkPrintedAnswers(t, "precalc.trig.law_sines", 2, func(question string) int {
		return printedSineDenominator(t, question)
	})
}

func TestPrintedExponentialFitting(t *testing.T) {
	checkPrintedAnswers(t, "precalc.exp.fitting", 1, func(question string) int {
		var factor, steps, base int
		scanQuestion(t, question, "An exponential model multiplies by %d each step. After %d steps the multiplier is %d to what power?", &factor, &steps, &base)
		if factor <= 1 || factor != base {
			t.Fatalf("step factor and base do not agree: %s", question)
		}
		return steps
	})
}

func TestPrintedExponentialCrossings(t *testing.T) {
	checkPrintedAnswers(t, "precalc.exp.inequality", 3, func(question string) int {
		var base, height int
		scanQuestion(t, question, `How many times does the graph of $y=%d^x$ cross the horizontal line $y=%d$?`, &base, &height)
		if base <= 1 || height <= 0 {
			t.Fatalf("expected an increasing exponential and a positive height: %s", question)
		}
		return 1
	})
}

func printedInverseTrig(t *testing.T, question string, kp int) int {
	var n int
	switch kp {
	case 1:
		scanQuestion(t, question, `What is the principal value of $\arcsin(\sin(%d^\circ))$ in degrees?`, &n)
		return int(math.Round(math.Asin(math.Sin(float64(n)*math.Pi/180)) * 180 / math.Pi))
	case 2:
		scanQuestion(t, question, `What is the principal value of $\arccos(\cos(%d^\circ))$ in degrees?`, &n)
		return int(math.Round(math.Acos(math.Cos(float64(n)*math.Pi/180)) * 180 / math.Pi))
	default:
		scanQuestion(t, question, `How many horizontal asymptotes does the graph of $y=\arctan(x-%d)$ have?`, &n)
		// A horizontal translation preserves both limits at infinity.
		return 2
	}
}

func TestPrintedInverseTrig(t *testing.T) {
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			var sawZero bool
			checkPrintedAnswers(t, "precalc.trig.inverse", kp, func(question string) int {
				want := printedInverseTrig(t, question, kp)
				sawZero = sawZero || want == 0
				return want
			})
			if kp == 2 && !sawZero {
				t.Fatal("missing arccos(1) = 0 degrees")
			}
		})
	}
}
