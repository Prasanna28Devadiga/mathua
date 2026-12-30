package probability

import (
	"strconv"
	"strings"
	"testing"
)

// Judge the printed statements, not the stored count. Check the qualifications
// in the answers too: a correct total can mask an invalid reason for a verdict.
func TestPrintedCharacteristicClaims(t *testing.T) {
	reg := probRegistry(t)
	for _, tc := range []struct {
		id                    string
		falseClaims, required []string
	}{
		{"prob.chf.definition", []string{
			"The characteristic function requires a density",
			"A characteristic function can exceed 1 in modulus",
			"The characteristic function is always differentiable",
			"The characteristic function is always real-valued",
		}, []string{"requires a density: false, a point mass"}},
		{"prob.chf.independence", []string{
			"The characteristic function of a sum is always the product",
			"The product of two characteristic functions need not be a characteristic function",
			"The characteristic function of a sum is the sum",
			"Independence is irrelevant for characteristic functions of sums",
		}, []string{
			"of independent Cauchy variables: true",
			"average of $n$ iid variables",
			"sum of independent normals has a normal distribution: true",
			"false, take $Y=-X$",
		}},
		{"prob.chf.clt", []string{
			"The CLT requires the variables to be normal",
			"The CLT gives almost-sure convergence",
			"The CLT needs finite fourth moments",
			"converges pointwise to 1",
		}, []string{
			"classical iid CLT assumes finite positive variance: true",
			"row-wise independent",
		}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			seen := make(map[string]bool)
			for i := 0; i < 1000; i++ {
				p := probSample(t, reg, tc.id, i)
				want := 8
				for _, claim := range tc.falseClaims {
					if strings.Contains(p.Question, claim) {
						want--
						seen[claim] = true
					}
				}
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s: got %s, want %d", p.Question, p.Answer, want)
				}
				for _, phrase := range tc.required {
					if strings.Contains(p.Explanation, phrase) {
						seen[phrase] = true
					}
				}
			}
			for _, phrase := range append(tc.falseClaims, tc.required...) {
				if !seen[phrase] {
					t.Errorf("missing claim or qualification: %q", phrase)
				}
			}
		})
	}
}
