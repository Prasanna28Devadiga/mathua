package realanalysis

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Parse the served text, after coefficient cleanup. Neither a hidden constant
// nor an indicator at a single fixed index describes the requested limit.
func TestIntegralLimitsFromPrintedData(t *testing.T) {
	t.Setenv("GODEBUG", "randseednop=0")
	reg := raRegistry(t)
	indicator := regexp.MustCompile(`f_n=\\mathbf\{1\}_\{\[(\d+),(\d+)-1/n\]\}`)
	constant := regexp.MustCompile(`constant (\d+) on (?:\$\[0,|a set of measure )(\d+)`)
	bound := regexp.MustCompile(`\\int g=(\d+)`)
	for _, id := range []string{"ra.measure.dominated_convergence", "ra.measure.monotone_convergence"} {
		for kp := 1; kp <= 3; kp++ {
			t.Run(fmt.Sprintf("%s/%d", id, kp), func(t *testing.T) {
				seenOne := false
				for i := 0; i < 1000; i++ {
					p := raSampleKP(t, reg, id, kp, i)
					var want int
					switch {
					case kp == 1 || id == "ra.measure.monotone_convergence" && kp == 3:
						m := constant.FindStringSubmatch(p.Question)
						if m == nil {
							t.Fatalf("missing constant or measure: %s", p.Question)
						}
						c, _ := strconv.Atoi(m[1])
						length, _ := strconv.Atoi(m[2])
						seenOne = seenOne || c == 1
						want = c * length
					case id == "ra.measure.dominated_convergence" && kp == 2:
						m := bound.FindStringSubmatch(p.Question)
						if m == nil || !strings.Contains(p.Explanation, "f_n=g") {
							t.Fatalf("need bound and equality case: %s: %s", p.Question, p.Explanation)
						}
						want, _ = strconv.Atoi(m[1])
					default:
						m := indicator.FindStringSubmatch(p.Question)
						if m == nil {
							t.Fatalf("missing running index: %s", p.Question)
						}
						lo, _ := strconv.Atoi(m[1])
						hi, _ := strconv.Atoi(m[2])
						if hi <= lo || !strings.Contains(p.Explanation, fmt.Sprintf("[%d,%d)", lo, hi)) || !strings.Contains(p.Explanation, "by 1 on") {
							t.Fatalf("check union and domination: %s: %s", p.Question, p.Explanation)
						}
						want = hi - lo
					}
					if p.Answer != strconv.Itoa(want) {
						t.Fatalf("%s: got %s, want %d", p.Question, p.Answer, want)
					}
				}
				if kp == 1 && !seenOne {
					t.Error("did not exercise the unit constant")
				}
			})
		}
	}
}
