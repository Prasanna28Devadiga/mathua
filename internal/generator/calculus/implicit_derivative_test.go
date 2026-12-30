package calculus

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
)

func TestImplicitDerivativeFromPrintedCircle(t *testing.T) {
	reg := calcBatchRegistry(t)
	for i := 0; i < 1000; i++ {
		p := calcBatchSample(t, reg, "calc.deriv.implicit", i)
		var x, y, radiusSquared int64
		_, err := fmt.Sscanf(p.Question, `Find $dy/dx$ at $(%d,%d)$ for $x^{2}+y^{2}=%d$.`, &x, &y, &radiusSquared)
		if err != nil {
			t.Fatalf("cannot read circle: %s: %v", p.Question, err)
		}
		if x*x+y*y != radiusSquared || y == 0 {
			t.Fatalf("expected a point on the circle with a finite slope: %s", p.Question)
		}
		// The tangent is perpendicular to the radius: x + y*slope = 0.
		want := big.NewRat(-x, y).RatString()
		if p.Answer != want {
			t.Fatalf("%s: got %q, want %q", p.Question, p.Answer, want)
		}
		point := fmt.Sprintf("(%d,%d)", x, y)
		if !strings.Contains(p.Explanation, point) || !strings.HasSuffix(p.Explanation, "="+want+".") {
			t.Fatalf("%s: expected slope %s at %s in %q", p.Question, want, point, p.Explanation)
		}
	}
}
