package reasoning

import (
	"strings"
	"testing"
)

func TestCLTProofExponentiatesLogLimit(t *testing.T) {
	e, ok := Lookup("reason.proof.clt_characteristic")
	if !ok || e.ConceptID != "prob.limit.clt" {
		t.Fatal("missing CLT proof")
	}
	steps := topologicalOrder(t, e)
	order := publicOrder(t, e, steps)
	var conclusion string
	for _, s := range e.Steps {
		if s.ID == steps[len(steps)-1] {
			conclusion = s.Text
		}
	}
	// The log limit is zero at t=0. The characteristic function must be one.
	for _, text := range []string{conclusion, e.Explanation} {
		if !strings.Contains(text, "exp(-t²/2)") || !strings.Contains(text, "continuity theorem") {
			t.Errorf("missing normal transform or inference to convergence in law: %q", text)
		}
	}
	if r := Grade(e, Submission{Kind: KindProofOrder, Order: order}); !r.Correct || r.Score != 100 {
		t.Fatalf("correct proof rejected: %+v", r)
	}
	i := len(order) - 1
	order[i-1], order[i] = order[i], order[i-1]
	if r := Grade(e, Submission{Kind: KindProofOrder, Order: order}); r.Correct || r.Score == 100 {
		t.Fatal("identifying the limit before taking the logarithm received full credit")
	}
}
