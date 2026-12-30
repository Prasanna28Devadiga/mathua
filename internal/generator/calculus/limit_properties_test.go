package calculus

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/grader"
)

func TestLimitLawsFromPrintedOperands(t *testing.T) {
	reg := calcBatchRegistry(t)
	router := grader.NewRouter()
	defer router.Close()
	var proper, improper, whole bool
	for i := 0; i < 1000; i++ {
		// Leave the KP ordinal unset: ordinals 1 through 3 never draw a quotient.
		p := calcBatchSample(t, reg, "calc.limit.properties", i)
		var f, g int
		if _, err := fmt.Sscanf(p.Question, `If $\lim f(x)=%d$ and $\lim g(x)=%d$`, &f, &g); err != nil {
			t.Fatalf("cannot read limits: %s: %v", p.Question, err)
		}
		_, expr, _ := strings.Cut(p.Question, `\lim (`)
		var want string
		switch op := strings.TrimSuffix(expr, `)$?`); op {
		case "f(x)+g(x)":
			want = strconv.Itoa(f + g)
		case "f(x)-g(x)":
			want = strconv.Itoa(f - g)
		case "f(x)·g(x)":
			want = strconv.Itoa(f * g)
		case "f(x)/g(x)":
			if g == 0 {
				t.Fatalf("quotient with zero denominator: %s", p.Question)
			}
			want = big.NewRat(int64(f), int64(g)).RatString()
			if f%g == 0 {
				whole = true
			} else {
				proper = proper || f < g
				improper = improper || f > g
				if router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(f/g)).Correct {
					t.Fatalf("%s: accepted truncated quotient %d instead of %s", p.Question, f/g, want)
				}
			}
			equivalent := fmt.Sprintf("%d/%d", 2*f, 2*g)
			if !router.Grade(grader.GradingNumeric, p.Answer, equivalent).Correct {
				t.Fatalf("%s: rejected equivalent quotient %s", p.Question, equivalent)
			}
		default:
			var c int
			if _, err := fmt.Sscanf(op, "%d·f(x)", &c); err != nil {
				t.Fatalf("unknown operation: %s", p.Question)
			}
			want = strconv.Itoa(c * f)
		}
		if p.Answer != want || !strings.HasSuffix(p.Explanation, "="+want+".") {
			t.Fatalf("%s: want %s, got %q with explanation %q", p.Question, want, p.Answer, p.Explanation)
		}
	}
	if !proper || !improper || !whole {
		t.Fatal("expected proper, improper and whole-number quotients")
	}
}
