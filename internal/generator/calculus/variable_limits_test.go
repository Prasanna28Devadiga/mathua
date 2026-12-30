package calculus

import (
	"fmt"
	"strings"
	"testing"
)

func TestVariableLimitsFromPrintedIntegral(t *testing.T) {
	reg := calcBatchRegistry(t)
	var upper, lower bool
	for i := 0; i < 1000; i++ {
		p := calcBatchSample(t, reg, "calc.integral.variable_limits", i)
		_, integral, _ := strings.Cut(p.Question, `\int_`)
		var a, q, n int
		sign := 1
		if _, err := fmt.Sscanf(integral, `{%d}^{x^{%d}} t^{%d}`, &a, &q, &n); err == nil {
			upper = true
		} else if _, err := fmt.Sscanf(integral, `{x^{%d}}^{%d} t^{%d}`, &q, &a, &n); err == nil {
			lower = true
			sign = -1
		} else {
			t.Fatalf("cannot read integral: %s", p.Question)
		}

		// Evaluate t^(n+1)/(n+1) at both bounds, then differentiate the nonconstant term.
		degree := q * (n + 1)
		coeff := sign * degree / (n + 1)
		want := fmt.Sprintf("%dx^%d", coeff, degree-1)
		if p.Answer != want {
			t.Fatalf("%s: got %q, want %q", p.Question, p.Answer, want)
		}
		factor := fmt.Sprintf(`(x^{%d})^{%d}`, q, n)
		if sign < 0 {
			factor = "-" + factor
		}
		result := fmt.Sprintf(`= %dx^{%d}`, coeff, degree-1)
		if !strings.Contains(p.Explanation, factor) || !strings.Contains(p.Explanation, result) {
			t.Fatalf("%s: expected %s and %s in %q", p.Question, factor, result, p.Explanation)
		}
	}
	if !upper || !lower {
		t.Fatal("expected both upper and lower variable limits")
	}
}
