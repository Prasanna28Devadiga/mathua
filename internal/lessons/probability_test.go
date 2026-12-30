package lessons

import (
	"strings"
	"testing"
)

// Check each formula where a learner sees it. A correct theorem later in the
// reference does not repair an incorrect knowledge-point card.
func TestProbabilitySectionFormulas(t *testing.T) {
	lib, err := Load("../../data/lessons")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, section string
		formulas    []string
	}{
		{"prob.comb.birthday", "Complement", []string{`\frac{n!}{(n-k)!n^k}`, `k>n`}},
		{"prob.comb.birthday", "Threshold", []string{"0.5243", "0.4927"}},
		{"prob.bayes.conjugate", "Posterior mean", []string{`\mathrm{Beta}(3/2,1/2)`, `s+f>0`, `\frac{s+f}{T}\frac{s}{s+f}`}},
		{"prob.bayes.predictive", "Common mistake", []string{`\mathrm{Beta}(1,3)`, `1/4`, `1/10`}},
		{"prob.chf.clt", "Expanding the log transform", []string{`0<\sigma^2<\infty`, `o(u^2)`}},
		{"prob.chf.clt", "Multiplying and taking the limit", []string{`e^{-t^2/2}`, `o(1)`}},
		{"prob.chf.definition", "Reading off familiar laws", []string{`e^{it}`, `e^{-t^2/2}`}},
		{"prob.chf.independence", "Without independence", []string{`\varphi_{X,Y}(t,t)`, `\varphi_{X,Y}(s,t)`}},
		{"prob.comb.bins", "Concentration", []string{`\Pr(M\ge k)`, `n\Pr(X_1\ge k)`}},
		{"prob.comb.coupon", "Theorem (Coupon collector)", []string{`\lceil n\ln n + cn\rceil`}},
		{"prob.comb.coupon", "Tail", []string{`\operatorname{Var}(T)`, `\frac{\pi^2}{6\varepsilon^2H_n^2}`}},
	} {
		body, ok := lib.KPSectionBody(tc.id, tc.section)
		if !ok {
			t.Errorf("%s: missing %s", tc.id, tc.section)
			continue
		}
		for _, formula := range tc.formulas {
			if !strings.Contains(body, formula) {
				t.Errorf("%s/%s: missing %q", tc.id, tc.section, formula)
			}
		}
	}
}
