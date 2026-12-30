package realanalysis

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestIVTStrictSignsFromPrintedIntervals(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	reg := raRegistry(t)
	// Evaluate the printed endpoints. A zero there is not a strict sign change.
	functions := map[string]func(float64) float64{
		"x^2 - 4":      func(x float64) float64 { return x*x - 4 },
		"x^3 - 2":      func(x float64) float64 { return x*x*x - 2 },
		"e^x - 2":      func(x float64) float64 { return math.Exp(x) - 2 },
		"x^5 + x - 1":  func(x float64) float64 { return math.Pow(x, 5) + x - 1 },
		"x^3 - 3x + 1": func(x float64) float64 { return x*x*x - 3*x + 1 },
		"x^2 + 1":      func(x float64) float64 { return x*x + 1 },
		"x^2":          func(x float64) float64 { return x * x },
		`\ln x`:        math.Log, `\cos x`: math.Cos, `\sin x`: math.Sin, "e^x": math.Exp, "|x|": math.Abs,
	}
	item := regexp.MustCompile(`\$f\(x\) = ([^$]+)\$ on \$\[([^,]+), (\d+)\]\$`)
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		p := raSample(t, reg, "ra.limit.ivt", i)
		items := item.FindAllStringSubmatch(p.Question, -1)
		if len(items) != 8 || !strings.Contains(p.Question, "strictly opposite") {
			t.Fatalf("need an explicit strict sign test: %s", p.Question)
		}
		want := 0
		for _, m := range items {
			seen[m[0]] = true
			if m[1] == "1/x" || m[1] == `\lfloor x \rfloor` {
				continue // discontinuous on the printed intervals
			}
			f := functions[m[1]]
			a, err := strconv.ParseFloat(m[2], 64)
			if m[2] == "1/2" {
				a, err = 0.5, nil
			}
			b, _ := strconv.ParseFloat(m[3], 64)
			if f == nil || err != nil || a >= b {
				t.Fatalf("unrecognized example: %s", m[0])
			}
			if f(a)*f(b) < 0 {
				want++
			}
			if f(a) == 0 && !strings.Contains(p.Explanation, fmt.Sprintf("%s: no, $f(%g)=0$", m[0], a)) {
				t.Fatalf("missed left endpoint root: %s", p.Explanation)
			}
		}
		if p.Answer != strconv.Itoa(want) {
			t.Fatalf("%s: want %d, got %s", p.Question, want, p.Answer)
		}
	}
	if len(seen) != 16 {
		t.Fatalf("saw %d distinct IVT examples, want 16", len(seen))
	}
}
