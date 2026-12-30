package probability

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/proof"
)

func TestBayesConjugateCounterexampleIsPerItemProof(t *testing.T) {
	gen := &w6ProbRemainingGen{kind: "conjugate"}
	p := gen.Generate(generator.GeneratorContext{KPOrdinal: 2})
	if p.GradingType != "proof" {
		t.Fatalf("kp2 grading type = %q, want proof", p.GradingType)
	}
	env, err := proof.ParseEnvelope([]byte(p.Answer))
	if err != nil {
		t.Fatal(err)
	}
	if env.Public.Kind != proof.KindCounterexample {
		t.Fatalf("kind = %q, want counterexample", env.Public.Kind)
	}
	if !strings.Contains(p.Question, "sample proportion different from the prior mean") {
		t.Fatalf("claim must state the equal-means exclusion: %q", p.Question)
	}
	public, err := json.Marshal(env.Public)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"hypotheses_hold", "conclusion_holds", `"key"`} {
		if strings.Contains(string(public), forbidden) {
			t.Fatalf("public counterexample payload leaks %s: %s", forbidden, public)
		}
	}
	valid := 0
	for _, v := range env.Key.Verdicts {
		if !v.HypothesesHold || v.ConclusionHolds {
			continue
		}
		valid++
		res := env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindCounterexample, CandidateID: v.ID})
		if !res.Correct || res.Score != 1 || res.Unavailable {
			t.Fatalf("valid candidate %s: %+v", v.ID, res)
		}
	}
	if valid != 3 {
		t.Fatalf("valid counterexamples = %d, want 3", valid)
	}
	if p2 := gen.Generate(generator.GeneratorContext{KPOrdinal: 3}); p2.GradingType == "proof" {
		t.Fatal("kp3 should retain the numeric generator")
	}
}

func TestBayesConjugateMixesNumericAndCounterexampleItems(t *testing.T) {
	g := &w6ProbRemainingGen{kind: "conjugate"}
	proofs, numeric := 0, 0
	for i := 0; i < 200; i++ {
		p := g.Generate(generator.GeneratorContext{Difficulty: 0.5})
		if p.GradingType == "proof" {
			proofs++
		} else {
			numeric++
		}
	}
	if proofs < 50 || numeric < 50 {
		t.Fatalf("distribution collapsed: proof=%d numeric=%d in 200 draws", proofs, numeric)
	}
}

func TestPrintedConjugateCounterexamples(t *testing.T) {
	reg := probRegistry(t)
	for i := 0; i < 1000; i++ {
		p := printedKP(t, reg, "prob.bayes.conjugate", 2, i)
		env, err := proof.ParseEnvelope([]byte(p.Answer))
		if err != nil {
			t.Fatal(err)
		}
		var positions []string
		for j, c := range env.Public.Candidates {
			if !strings.Contains(p.Question, fmt.Sprintf("%d. %s", j+1, c.Statement)) {
				t.Fatalf("missing candidate %d: %s", j+1, p.Question)
			}
			var a, b, successes, n int
			_, size, _ := strings.Cut(c.Statement, "(n = ")
			if _, err := fmt.Sscanf(c.Statement, "Beta(%d,%d), %d", &a, &b, &successes); err != nil {
				t.Fatal(c.Statement)
			}
			if _, err := fmt.Sscanf(size, "%d)", &n); err != nil {
				t.Fatal(c.Statement)
			}
			// A nonempty sample with a distinct mean always pulls the posterior
			// toward that mean. This contradicts the claim exactly when n <= a+b.
			want := n > 0 && successes*(a+b) != a*n && n <= a+b
			res := env.Grade(&proof.Submission{Version: proof.Version, Kind: proof.KindCounterexample, CandidateID: c.ID})
			if res.Unavailable || res.Correct != want {
				t.Fatalf("%s: got %+v, want counterexample=%t", c.Statement, res, want)
			}
			if want {
				positions = append(positions, fmt.Sprint(j+1))
			}
		}
		if !strings.Contains(p.Explanation, "Counterexamples: "+strings.Join(positions, ", ")+".") {
			t.Fatalf("%s: want counterexamples %v, got %s", p.Question, positions, p.Explanation)
		}
	}
}
