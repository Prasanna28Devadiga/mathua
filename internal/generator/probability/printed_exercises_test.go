package probability

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

func TestPrintedMartingaleCount(t *testing.T) {
	reg := probRegistry(t)
	const claim = "Every martingale is a submartingale"
	falseClaims := []string{
		"Optional stopping holds for every martingale and every stopping time",
		"A martingale must be a sequence of independent variables",
		"Every martingale converges almost surely",
		"A martingale must have finite state space",
	}
	seen := false
	for i := 0; i < 1000; i++ {
		p := probSample(t, reg, "prob.process.martingale", i)
		want := 8
		for _, statement := range falseClaims {
			if strings.Contains(p.Question, statement) {
				want--
			}
		}
		if p.Answer != strconv.Itoa(want) || p.Facts["count"] != p.Answer {
			t.Fatalf("%s: got %s, want %d true statements", p.Question, p.Answer, want)
		}
		if strings.Contains(p.Question, claim) {
			seen = true
			if !strings.Contains(p.Explanation, claim+": true") {
				t.Fatalf("equality satisfies the submartingale inequality: %s", p.Explanation)
			}
		}
	}
	if !seen {
		t.Fatal("no draw tested whether a martingale is a submartingale")
	}
}

func printedKP(t *testing.T, reg *generator.Registry, id string, kp, i int) generator.Problem {
	t.Helper()
	p, err := reg.GenerateContext(id, generator.GeneratorContext{
		KPOrdinal: kp, Difficulty: float64(i%20) / 19, Seed: int64(i + 1),
	})
	if err != nil {
		t.Fatalf("%s kp%d: %v", id, kp, err)
	}
	return p
}

func TestPrintedRecordPairs(t *testing.T) {
	reg := probRegistry(t)
	seen := make(map[[2]int]bool)
	for i := 0; i < 2048; i++ {
		p := printedKP(t, reg, "prob.comb.records", 3, i)
		_, pair, _ := strings.Cut(p.Question, "For positions ")
		var a, b int
		if _, err := fmt.Sscanf(pair, "%d and %d", &a, &b); err != nil || a < 2 || a > 9 || b < 2 || b > 9 {
			t.Fatalf("invalid pair: %s", p.Question)
		}
		seen[[2]int{a, b}] = true
		want := a * b
		if a == b {
			want = a // P(A intersect A) = P(A).
		}
		if p.Answer != strconv.Itoa(want) {
			t.Fatalf("%s: got %s, want %d", p.Question, p.Answer, want)
		}
		if a == b && !strings.Contains(p.Explanation, "same event") {
			t.Fatalf("repeated position %d: %s", a, p.Explanation)
		}
	}
	if len(seen) != 64 {
		t.Fatalf("saw %d of 64 ordered pairs", len(seen))
	}
}

func TestPrintedBayesRiskChoice(t *testing.T) {
	reg := probRegistry(t)
	var lower, higher, tied bool
	for i := 0; i < 1000; i++ {
		p := printedKP(t, reg, "prob.decision.bayes_risk", 3, i)
		_, risks, _ := strings.Cut(p.Question, "scaled risks ")
		var a, b int
		if _, err := fmt.Sscanf(risks, "%d and %d", &a, &b); err != nil {
			t.Fatalf("missing action risks: %s", p.Question)
		}
		want := "1"
		switch {
		case a < b:
			lower = true
		case a > b:
			higher = true
			want = "2"
		default:
			tied = true
			if !strings.Contains(p.Question, "If the risks tie, choose action 1") || !strings.Contains(p.Explanation, "Both actions minimize") {
				t.Fatalf("tie needs a stated rule and explanation: %s — %s", p.Question, p.Explanation)
			}
		}
		if p.Answer != want {
			t.Fatalf("%s: got %s, want %s", p.Question, p.Answer, want)
		}
	}
	if !lower || !higher || !tied {
		t.Fatal("did not exercise both strict comparisons and a tie")
	}
}

func TestPrintedFGMCopula(t *testing.T) {
	reg := probRegistry(t)
	for _, kp := range []int{2, 3} {
		seen := make(map[float64]bool)
		for i := 0; i < 1000; i++ {
			p := printedKP(t, reg, "prob.mv.copula", kp, i)
			_, param, _ := strings.Cut(p.Question, `\theta=`)
			var theta float64
			if _, err := fmt.Sscanf(param, "%f", &theta); err != nil {
				t.Fatalf("missing parameter: %s", p.Question)
			}
			// The bilinear density attains its minimum at a corner.
			if 1-theta < 0 || 1+theta < 0 {
				t.Fatalf("negative density at a corner: %s", p.Question)
			}
			seen[theta] = true
			c := 0.25 * (1 + theta*0.25)
			if c < 0 || c > 0.5 {
				t.Fatalf("joint probability %g exceeds the marginal bounds: %s", c, p.Question)
			}
			quantity, want := "160C(1/2,1/2)", 160*c
			if kp == 3 {
				quantity, want = "10c(0,0)", 10*(1+theta)
			}
			got, err := strconv.Atoi(p.Answer)
			if !strings.Contains(p.Question, quantity) || err != nil || math.Abs(float64(got)-want) > 1e-12 {
				t.Fatalf("%s: got %s, want %g for %s", p.Question, p.Answer, want, quantity)
			}
		}
		if !seen[-1] || !seen[0] || !seen[1] {
			t.Fatalf("kp%d did not cover both endpoints and independence", kp)
		}
	}
}
