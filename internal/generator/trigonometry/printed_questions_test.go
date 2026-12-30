package trigonometry

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/solutions"
)

// Reconstruct the answer from the served question, not the generator's facts.
// Exercise each knowledge point with the same solution schemas as the app.
func TestTrigFromQuestions(t *testing.T) {
	schemas, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(schemas)
	for _, tc := range []struct {
		id    string
		solve func(*testing.T, generator.Problem) string
	}{
		{"trig.eq.multiple_angle", solveMultipleAngle},
		{"trig.basics.right_triangle", solveRightTriangle},
		{"trig.graph.phase_shift", solvePhaseShift},
		{"trig.hyperbolic.addition", solveHyperbolic},
		{"trig.eq.factoring", solveFactoring},
		{"trig.graph.damping", solveDamping},
		{"trig.spherical.polar", solvePolar},
		{"trig.basics.signed", solveSigned},
		{"trig.adv.gudermannian", solveGudermannian},
		{"trig.spherical.law_cosines", solveSphericalCosines},
		{"trig.func.taylor", solveTaylor},
	} {
		for kp := 1; kp <= 3; kp++ {
			t.Run(fmt.Sprintf("%s/kp%d", tc.id, kp), func(t *testing.T) {
				// Split at least 1,000 draws per concept evenly across its three KPs.
				for i := 1; i <= 334; i++ {
					p, err := reg.GenerateContext(tc.id, generator.GeneratorContext{Seed: int64(i), KPOrdinal: kp, Difficulty: float64(i%11) / 10})
					if err != nil {
						t.Fatal(err)
					}
					if p.Explanation == "" || strings.Contains(p.Explanation, "[[") {
						t.Fatalf("%s: invalid explanation %q", p.Question, p.Explanation)
					}
					if want := tc.solve(t, p); p.Answer != want {
						t.Fatalf("%s: got %s, want %s", p.Question, p.Answer, want)
					}
				}
			})
		}
	}
}

func scanTrig(t *testing.T, question, format string, values ...any) {
	t.Helper()
	if _, err := fmt.Sscanf(question, format, values...); err != nil {
		t.Fatalf("unexpected question %q: %v", question, err)
	}
}

func solveMultipleAngle(t *testing.T, p generator.Problem) string {
	if p.KPOrdinal == 1 {
		var a, b, c, d int
		scanTrig(t, p.Question, "An angle x in the first quadrant has sin x = %d/%d and cos x = %d/%d", &a, &b, &c, &d)
		if a <= 0 || c <= 0 || b <= 0 || d <= 0 || a*a*d*d+c*c*b*b != b*b*d*d {
			t.Fatalf("inconsistent sine and cosine: %s", p.Question)
		}
		x := math.Asin(float64(a) / float64(b))
		return fmt.Sprintf("%.2f", math.Sin(2*x))
	}
	var b, target int
	fn := "sin"
	if strings.Contains(p.Question, "cos(") {
		fn = "cos"
	}
	scanTrig(t, p.Question, "How many solutions does "+fn+"(%dx) = %d have in the interval [0, 360) degrees?", &b, &target)
	// Integer targets can occur only on the quarter turns of the argument.
	count := 0
	for u := 0; u < 360*b; u += 90 {
		angle := float64(u) * math.Pi / 180
		value := math.Sin(angle)
		if fn == "cos" {
			value = math.Cos(angle)
		}
		if math.Abs(value-float64(target)) < 1e-10 {
			count++
		}
	}
	if !strings.HasSuffix(p.Explanation, fmt.Sprintf(" %d solutions.", count)) {
		t.Fatalf("%s: want %d solutions, got %s", p.Question, count, p.Explanation)
	}
	return strconv.Itoa(count)
}

func solveRightTriangle(t *testing.T, p generator.Problem) string {
	var a, b, h, opp int
	var fn string
	scanTrig(t, p.Question, "In a right triangle with sides %d, %d, %d, what is %s of the angle opposite the side of length %d?", &a, &b, &h, &fn, &opp)
	if a*a+b*b != h*h || (opp != a && opp != b) {
		t.Fatalf("invalid triangle: %s", p.Question)
	}
	adj := a + b - opp
	fn = strings.Trim(fn, `$\`)
	var ratio, want string
	switch fn {
	case "sin":
		ratio, want = "opposite over hypotenuse", fmt.Sprintf("%d/%d", opp, h)
	case "cos":
		ratio, want = "adjacent over hypotenuse", fmt.Sprintf("%d/%d", adj, h)
	case "tan":
		ratio, want = "opposite over adjacent", fmt.Sprintf("%d/%d", opp, adj)
	default:
		t.Fatal(p.Question)
	}
	if !strings.Contains(p.Explanation, ratio) || !strings.Contains(p.Explanation, fn+" = "+want) {
		t.Fatalf("%s: want %s, got %s", p.Question, ratio, p.Explanation)
	}
	return want
}

func solvePhaseShift(t *testing.T, p generator.Problem) string {
	var a, b, c int
	var sign string
	scanTrig(t, p.Question, `What is the phase shift of $y = %d\sin(%dx %s %d`, &a, &b, &sign, &c)
	if sign == "-" {
		c = -c
	}
	constant := fmt.Sprintf(`constant inside is $%d^{\circ}$`, c)
	rhs := fmt.Sprintf(`$%dx = %d^{\circ}$`, b, -c)
	if b <= 0 || c%b != 0 || !strings.Contains(p.Explanation, constant) || !strings.Contains(p.Explanation, rhs) {
		t.Fatalf("%s: incorrect phase calculation: %s", p.Question, p.Explanation)
	}
	return strconv.Itoa(-c / b)
}

// Recover exp(x) = cosh x + sinh x from each valid pair. Use exponentials
// rather than the generator's addition formulas to check the exact result.
func solveHyperbolic(t *testing.T, p generator.Problem) string {
	exp := func(s, c *big.Rat) *big.Rat {
		sum := new(big.Rat).Add(c, s)
		diff := new(big.Rat).Sub(c, s)
		if c.Sign() <= 0 || new(big.Rat).Mul(sum, diff).Cmp(big.NewRat(1, 1)) != 0 {
			t.Fatalf("cosh² - sinh² must equal 1: %s", p.Question)
		}
		return sum
	}
	var sx, cx, sy, cy big.Rat
	var value *big.Rat
	if p.KPOrdinal == 3 {
		scanTrig(t, p.Question, "If sinh x = %v, cosh x = %v, sinh y = %v and cosh y = %v, give sinh(x+y).", &sx, &cx, &sy, &cy)
		value = new(big.Rat).Mul(exp(&sx, &cx), exp(&sy, &cy))
	} else {
		scanTrig(t, p.Question, "If sinh x = %v and cosh x = %v, give", &sx, &cx)
		value = exp(&sx, &cx)
		value.Mul(value, value)
	}
	reciprocal := new(big.Rat).Inv(value)
	switch {
	case strings.Contains(p.Question, "give cosh(2x)"):
		value.Add(value, reciprocal)
	case strings.Contains(p.Question, "give sinh(2x)"), strings.Contains(p.Question, "give sinh(x+y)"):
		value.Sub(value, reciprocal)
	default:
		t.Fatal(p.Question)
	}
	return value.Quo(value, big.NewRat(2, 1)).RatString()
}

func solveFactoring(t *testing.T, p generator.Problem) string {
	eq, interval, ok := strings.Cut(p.Question, " is solved on ")
	if !ok {
		t.Fatal(p.Question)
	}
	var end int
	scanTrig(t, interval, "[0, %d degrees)", &end)
	// Enumerate distinct roots, including the left endpoint but not the right.
	count := 0
	for x := 0; x < end; x += 90 {
		r := x % 360
		switch eq {
		case "The equation (sin x)(cos x) = 0":
			count++
		case "The equation (tan x)(sin x) = 0":
			if r == 0 || r == 180 {
				count++
			}
		case "The equation (sin x - 1)(cos x - 1) = 0":
			if r == 90 || r == 0 {
				count++
			}
		default:
			t.Fatal(p.Question)
		}
	}
	return strconv.Itoa(count)
}

func solveDamping(t *testing.T, p generator.Problem) string {
	var h, elapsed, k, m int
	switch p.KPOrdinal {
	case 1:
		scanTrig(t, p.Question, "A damped wave loses half its amplitude every %d seconds. How many half-lives pass in %d seconds?", &h, &elapsed)
		return strconv.Itoa(elapsed / h)
	case 2:
		scanTrig(t, p.Question, "After $m$ half-lives the amplitude is $A/2^m$. Give the denominator when $m = %d", &m)
		return strconv.Itoa(1 << m)
	default:
		scanTrig(t, p.Question, "A damped envelope is $e^{-kt}$. Give the exponent at $t = %d$ when $k = %d", &elapsed, &k)
		return strconv.Itoa(-k * elapsed)
	}
}

func solvePolar(t *testing.T, p generator.Problem) string {
	var a, b, c int
	if p.KPOrdinal != 3 {
		_, part, _ := strings.Cut(p.Question, " = ")
		scanTrig(t, part, "%d degrees", &a)
		return strconv.Itoa(180 - a)
	}
	scanTrig(t, p.Question, "A spherical triangle has angles %d, %d and %d degrees", &a, &b, &c)
	x, y, z := 180-a, 180-b, 180-c
	if a+b+c <= 180 || min(a, b, c) <= 0 || min(x, y, z) <= 0 || x+y <= z || y+z <= x || z+x <= y {
		t.Fatalf("impossible polar triangle: %s", p.Question)
	}
	return strconv.Itoa(x + y + z)
}

func solveSigned(t *testing.T, p generator.Problem) string {
	var deg int
	if p.KPOrdinal == 2 {
		scanTrig(t, p.Question, "A clockwise rotation of %d degrees", &deg)
		return strconv.Itoa(deg)
	}
	scanTrig(t, p.Question, "An angle measures %d degrees", &deg)
	original := deg
	turns := 0
	for deg < 0 {
		deg += 360
		turns++
	}
	if deg == 0 && !strings.Contains(p.Question, "nonnegative") {
		t.Fatalf("zero is not positive: %s", p.Question)
	}
	if !strings.Contains(p.Explanation, fmt.Sprintf(`%d + %d \times 360 = %d`, original, turns, deg)) {
		t.Fatalf("incorrect reduction: %s", p.Explanation)
	}
	return strconv.Itoa(deg)
}

func solveGudermannian(t *testing.T, p generator.Problem) string {
	if !strings.Contains(p.Question, `\tan(\operatorname{gd} x)`) {
		t.Fatalf("missing Gudermannian tangent: %s", p.Question)
	}
	_, arg, _ := strings.Cut(p.Question, `x=\ln `)
	var k int64
	scanTrig(t, arg, "%d", &k)
	// sinh(log k) = (k - 1/k) / 2.
	r := new(big.Rat).Sub(big.NewRat(k, 1), big.NewRat(1, k))
	r.Quo(r, big.NewRat(2, 1))
	if !strings.Contains(p.Explanation, r.RatString()) {
		t.Fatalf("missing reduced value %s: %s", r, p.Explanation)
	}
	switch {
	case strings.Contains(p.Question, "numerator"):
		return r.Num().String()
	case strings.Contains(p.Question, "denominator"):
		if !strings.Contains(p.Question, "lowest terms") {
			t.Fatalf("ambiguous denominator: %s", p.Question)
		}
		return r.Denom().String()
	case strings.Contains(p.Question, ">1"):
		if r.Cmp(big.NewRat(1, 1)) > 0 {
			return "1"
		}
		return "0"
	default:
		t.Fatal(p.Question)
		return ""
	}
}

func solveSphericalCosines(t *testing.T, p generator.Problem) string {
	var ca, sa, cb, sb, cosC big.Rat
	stem, _, _ := strings.Cut(p.Question, ".")
	scanTrig(t, stem, "In a spherical triangle, cos a=%v, sin a=%v, cos b=%v, sin b=%v and cos C=%v", &ca, &sa, &cb, &sb, &cosC)
	square := func(x *big.Rat) *big.Rat { return new(big.Rat).Mul(x, x) }
	one := big.NewRat(1, 1)
	validSide := func(c, s *big.Rat) bool {
		return s.Sign() > 0 && new(big.Rat).Add(square(c), square(s)).Cmp(one) == 0
	}
	if !validSide(&ca, &sa) || !validSide(&cb, &sb) || square(&cosC).Cmp(one) >= 0 {
		t.Fatalf("degenerate or inconsistent triangle: %s", p.Question)
	}
	r := new(big.Rat).Mul(&sa, &sb)
	r.Mul(r, &cosC).Add(r, new(big.Rat).Mul(&ca, &cb))
	if square(r).Cmp(one) >= 0 {
		t.Fatal(p.Question)
	}
	if !strings.Contains(p.Explanation, r.String()) {
		t.Fatalf("missing reduced cosine %s: %s", r, p.Explanation)
	}
	switch {
	case strings.Contains(p.Question, "numerator"):
		return r.Num().String()
	case strings.Contains(p.Question, "denominator"):
		return r.Denom().String()
	case strings.Contains(p.Question, "negative"):
		if r.Sign() < 0 {
			return "1"
		}
		return "0"
	default:
		t.Fatal(p.Question)
		return ""
	}
}

func solveTaylor(t *testing.T, p generator.Problem) string {
	if p.KPOrdinal == 3 {
		var a int
		scanTrig(t, p.Question, `The coefficient of $x^3$ in $\sin(%dx)$`, &a)
		if !strings.Contains(p.Question, "before simplifying") {
			t.Fatalf("which numerator? %s", p.Question)
		}
		return strconv.Itoa(a * a * a)
	}
	var n int
	_, index, _ := strings.Cut(p.Question, "for $n = ")
	scanTrig(t, index, "%d", &n)
	power := 2 * n
	term := `$(-1)^n x^{2n}/(2n)!$`
	if strings.Contains(p.Question, `$\sin x$`) {
		power++
		term = `$(-1)^n x^{2n+1}/(2n+1)!$`
	}
	if !strings.Contains(p.Question, term) {
		t.Fatalf("incorrect signed term: %s", p.Question)
	}
	if strings.Contains(p.Question, "denominator") {
		return new(big.Int).MulRange(1, int64(power)).String()
	}
	if !strings.Contains(p.Question, "exponent") {
		t.Fatal(p.Question)
	}
	return strconv.Itoa(power)
}
