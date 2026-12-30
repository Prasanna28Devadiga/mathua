package realanalysis

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Independently classify the displayed claims, not the generator's pool flags.
// Check each explanation too: two mistaken verdicts can cancel in a tally.
func TestInterchangePrintedVerdicts(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	reg := raRegistry(t)
	truth := map[string]bool{
		`uniform convergence of integrable functions on $[a,b]$ permits passing the limit through the integral`:                                                  true,
		`for differentiable functions on $[a,b]$, convergence at one point and uniform convergence of derivatives suffice to differentiate the limit on $(a,b)$`: true,
		`continuity on a neighborhood of the origin ensures both iterated limits there agree`:                                                                    true,
		`a uniformly convergent series of continuous functions has a continuous sum`:                                                                             true,
		`$\sum_{n=1}^\infty x^n/n$ can be differentiated term by term on $(0,1)$`:                                                                                true,
		`on a compact rectangle a continuous partial derivative in the parameter permits differentiation under the integral of a continuous function`:            true,
		`almost everywhere convergence with one integrable majorant of the absolute values permits passing the limit through the integral`:                       true,
		`for nonnegative functions increasing pointwise, the integral of the limit equals the limit of the integrals`:                                            true,
		`pointwise convergence alone justifies swapping a limit and an integral`:                                                                                 false,
		`uniform convergence of derivatives alone forces the functions to converge`:                                                                              false,
		`the order of two limits can always be swapped`:                                                                                                          false,
		`uniform convergence of integrable functions on $[0,\infty)$ always gives convergence of their integrals`:                                                false,
		`every uniform limit of differentiable functions is differentiable`:                                                                                      false,
		`termwise differentiation requires uniform convergence of the derivative series on the entire interval`:                                                  false,
		`an integrable bound on the parameter derivative alone guarantees the original integral is finite`:                                                       false,
		`every pointwise convergent series of continuous functions has a continuous sum`:                                                                         false,
	}
	separator := regexp.MustCompile(` \([a-h]\) `)
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		p := raSample(t, reg, "ra.deriv.interchange", i)
		claims := separator.Split(strings.TrimSuffix(p.Question, " (enter a number)"), -1)[1:]
		if len(claims) != 8 {
			t.Fatalf("cannot identify all eight claims: %s", p.Question)
		}
		want := 0
		for _, claim := range claims {
			correct, ok := truth[claim]
			if !ok {
				t.Fatalf("unreviewed claim: %q", claim)
			}
			seen[claim] = true
			verdict := "no"
			if correct {
				want++
				verdict = "yes"
			}
			if !strings.Contains(p.Explanation, claim+": "+verdict+",") {
				t.Fatalf("wrong verdict for %q: %s", claim, p.Explanation)
			}
		}
		if p.Answer != strconv.Itoa(want) {
			t.Fatalf("%s: got %s, want %d", p.Question, p.Answer, want)
		}
	}
	if len(seen) != len(truth) {
		t.Fatalf("saw %d of %d claims", len(seen), len(truth))
	}
}

// These distinctions are easy to lose even if the final count is unchanged.
func TestAnalysisFeedbackFromPrintedClaims(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	reg := raRegistry(t)
	for _, tc := range []struct {
		id     string
		checks map[string]string
	}{
		{"ra.metric.baire", map[string]string{
			"Q is meager in R":        "yes, Q is a countable union of singleton sets",
			"Q is nowhere dense in R": "no, its closure is R",
			"a countable union of nowhere dense sets always has empty interior":                            "no, in Q",
			"a nonempty complete metric space is not a countable union of closed sets with empty interior": "yes,",
		}},
		{"ra.limit.monotone_fn", map[string]string{
			"every strictly increasing function has the intermediate value property":            "no, $x+",
			"every monotone function has an inverse on its image":                               "no, a constant function",
			"a strictly increasing function with the intermediate value property is continuous": "yes,",
		}},
		{"ra.deriv.uniform_conv", map[string]string{
			"uniform convergence preserves differentiability":                   `no, $\sqrt{x^2+1/n}$`,
			"termwise differentiation is valid under uniform convergence alone": `no, partial sums $\sin(nx)/n$`,
		}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			seen := map[string]bool{}
			for i := 0; i < 1000; i++ {
				p := raSample(t, reg, tc.id, i)
				for claim, verdict := range tc.checks {
					if strings.Contains(p.Question, claim) {
						seen[claim] = true
						if !strings.Contains(p.Explanation, claim+": "+verdict) {
							t.Fatalf("expected %q for %q: %s", verdict, claim, p.Explanation)
						}
					}
				}
			}
			for claim := range tc.checks {
				if !seen[claim] {
					t.Errorf("missing claim: %s", claim)
				}
			}
		})
	}
}
