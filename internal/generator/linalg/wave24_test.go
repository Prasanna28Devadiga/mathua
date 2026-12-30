package linalg

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func wave24IDs() []string {
	return []string{
		"linalg.ml.tensor_space", "linalg.ml.symmetric_square",
		"linalg.ml.exterior_square", "linalg.ml.wedge",
		"linalg.ml.alternating", "linalg.ml.pfaffian",
		"linalg.ml.bilinear_rank", "linalg.ml.quadratic_rank",
		"linalg.ml.inertia", "linalg.ml.polarization",
		"linalg.func.dual", "linalg.func.annihilator",
		"linalg.func.quotient", "linalg.func.exact",
		"linalg.func.adjoint", "linalg.func.riesz",
		"linalg.func.invariant", "linalg.func.cyclic",
		"linalg.func.minimal_polynomial", "linalg.func.direct_sum",
		"linalg.itr.jacobi", "linalg.itr.gauss_seidel", "linalg.itr.sor",
		"linalg.itr.residual", "linalg.itr.convergence",
		"linalg.itr.krylov", "linalg.itr.arnoldi", "linalg.itr.gmres",
		"linalg.itr.cg", "linalg.itr.preconditioner",
		"linalg.stab.forward_error", "linalg.stab.backward_error",
		"linalg.stab.machine_epsilon", "linalg.stab.growth",
		"linalg.stab.pivoting", "linalg.stab.condition_error",
		"linalg.stab.residual_bound", "linalg.stab.componentwise",
		"linalg.stab.perturbation", "linalg.stab.rank_revealing",
	}
}

func wave24Registry(t *testing.T) *generator.Registry {
	t.Helper()
	reg := generator.NewRegistry()
	Register(reg)
	return reg
}

func wave24Fact(t *testing.T, p generator.Problem, key string) int {
	t.Helper()
	v, err := strconv.Atoi(p.Facts[key])
	if err != nil {
		t.Fatalf("%s: fact %q = %q is not an integer\nfacts: %v", p.Question, key, p.Facts[key], p.Facts)
	}
	return v
}

func TestWave24AnswersAreIntegers(t *testing.T) {
	reg := wave24Registry(t)
	for _, id := range wave24IDs() {
		gen, err := reg.Get(id)
		if err != nil {
			t.Fatalf("registry: %v", err)
		}
		for kp := 1; kp <= 3; kp++ {
			for i := 0; i < 8; i++ {
				p := gen.Generate(generator.GeneratorContext{KPOrdinal: kp})
				if _, err := strconv.Atoi(p.Answer); err != nil {
					t.Fatalf("%s kp%d: answer %q is not an integer", id, kp, p.Answer)
				}
				if p.Facts["answer"] != p.Answer {
					t.Fatalf("%s kp%d: facts answer %q does not match %q", id, kp, p.Facts["answer"], p.Answer)
				}
				if p.Explanation == "" {
					t.Fatalf("%s kp%d: empty explanation", id, kp)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s kp%d: ordinal %d", id, kp, p.KPOrdinal)
				}
			}
		}
	}
}

func TestWave24QuestionVariety(t *testing.T) {
	reg := wave24Registry(t)
	for _, id := range wave24IDs() {
		gen, err := reg.Get(id)
		if err != nil {
			t.Fatalf("registry: %v", err)
		}
		for kp := 1; kp <= 3; kp++ {
			seen := map[string]bool{}
			for i := 0; i < 12; i++ {
				seen[gen.Generate(generator.GeneratorContext{KPOrdinal: kp}).Question] = true
			}
			if len(seen) < 5 {
				t.Fatalf("%s kp%d: only %d distinct questions in 12 draws", id, kp, len(seen))
			}
		}
	}
}

// The facts can be correct even when the question swaps the two dimensions.
func TestWave24InvariantRenderedDimensions(t *testing.T) {
	reg := wave24Registry(t)
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			var line, proper, whole bool
			for seed := int64(1); seed <= 1000; seed++ {
				p, err := reg.GenerateContext("linalg.func.invariant", generator.GeneratorContext{KPOrdinal: kp, Seed: seed})
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				var n, k int
				var step string
				switch kp {
				case 1:
					_, err = fmt.Sscanf(p.Question, "A linear map on a space of dimension %d preserves a subspace of dimension %d.", &n, &k)
					step = fmt.Sprintf("dimension is %d.", k)
				case 2:
					_, err = fmt.Sscanf(p.Question, "A linear map on a space of dimension %d has an eigenspace of dimension %d.", &n, &k)
					if !strings.Contains(p.Question, "minimum number of eigenvectors") {
						t.Fatalf("seed %d: missing minimum in %q", seed, p.Question)
					}
					step = fmt.Sprintf("basis has %d vector", k)
				case 3:
					_, err = fmt.Sscanf(p.Question, "A semisimple linear map preserves a subspace of dimension %d in a space of dimension %d.", &k, &n)
					step = fmt.Sprintf("%d - %d = %d.", n, k, n-k)
				}
				if err != nil {
					t.Fatalf("seed %d: cannot parse %q: %v", seed, p.Question, err)
				}
				if k < 1 || k > n || n != wave24Fact(t, p, "n") || k != wave24Fact(t, p, "k") {
					t.Fatalf("seed %d: invalid dimensions in %q, facts: %v", seed, p.Question, p.Facts)
				}
				want := k
				if kp == 3 {
					want = n - k
				}
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("seed %d: %q: answer %q, want %d", seed, p.Question, p.Answer, want)
				}
				if !strings.Contains(p.Explanation, step) {
					t.Fatalf("seed %d: explanation %q is missing %q", seed, p.Explanation, step)
				}
				line = line || k == 1
				proper = proper || (1 < k && k < n)
				whole = whole || k == n
			}
			if !line || !proper || !whole {
				t.Fatalf("missing coverage: k=1: %v, 1<k<n: %v, k=n: %v", line, proper, whole)
			}
		})
	}
}

func TestExactSequenceFromPrintedDiagram(t *testing.T) {
	const id = "linalg.func.exact"
	reg := wave24Registry(t)
	typ := grader.GradingType(linalgShippedTypes(t)[id])
	if typ != grader.GradingNumeric {
		t.Fatalf("%s grading type = %q, want numeric", id, typ)
	}
	router := grader.NewRouter()
	defer router.Close()
	for kp := 1; kp <= 3; kp++ {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for seed := int64(1); seed <= 1000; seed++ {
				ctx := generator.GeneratorContext{KPOrdinal: kp, Seed: seed, Difficulty: float64((seed-1)%5) / 4}
				p, err := reg.GenerateContext(id, ctx)
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				var a, b, c int
				if kp == 2 {
					_, err = fmt.Sscanf(p.Question, `Consider the short exact sequence $0 \rightarrow \mathbb{R}^{%d} \rightarrow V \rightarrow \mathbb{R}^{%d} \rightarrow 0$.`, &a, &c)
					b = a + c
				} else {
					_, err = fmt.Sscanf(p.Question, `Consider the short exact sequence $0 \rightarrow \mathbb{R}^{%d} \rightarrow \mathbb{R}^{%d} \rightarrow \mathbb{R}^{%d} \rightarrow 0$.`, &a, &b, &c)
				}
				if err != nil || a < 1 || c < 1 || a-b+c != 0 {
					t.Fatalf("seed %d: invalid short exact sequence: %s", seed, p.Question)
				}
				if a != wave24Fact(t, p, "a") || b != wave24Fact(t, p, "b") || c != wave24Fact(t, p, "c") {
					t.Fatalf("%s disagrees with facts %v", p.Question, p.Facts)
				}
				var want int
				var ask, step string
				switch kp {
				case 1:
					want = a - b + c
					ask, step = "alternating sum", fmt.Sprintf("%d - %d + %d = 0", a, b, c)
				case 2:
					want = a + c
					ask, step = `\dim V`, fmt.Sprintf("%d + %d = %d", a, c, want)
				case 3:
					// Discard the first and last arrows, not the injection or surjection.
					want = strings.Count(p.Question, `\rightarrow`) - 2
					ask, step = "nonzero domain and codomain", "4 - 2 = 2"
				}
				if !strings.Contains(p.Question, ask) || !strings.Contains(p.Explanation, step) {
					t.Fatalf("seed %d: mismatched question and explanation: %s %s", seed, p.Question, p.Explanation)
				}
				key := strconv.Itoa(want)
				if p.Answer != key || p.Facts["answer"] != key {
					t.Fatalf("seed %d: %s: want %s, got %q with facts %v", seed, p.Question, key, p.Answer, p.Facts)
				}
				if !router.Grade(typ, p.Answer, key+".0").Correct || router.Grade(typ, p.Answer, strconv.Itoa(want+1)).Correct {
					t.Fatalf("%s: grader must accept %d and reject %d", p.Question, want, want+1)
				}
			}
		})
	}
}

type wave24Case struct {
	id   string
	want func(t *testing.T, p generator.Problem, kp int) int
}

func TestWave24AnswersRecompute(t *testing.T) {
	reg := wave24Registry(t)
	cases := []wave24Case{
		{"linalg.ml.tensor_space", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 3 {
				return 1
			}
			return wave24Fact(t, p, "m") * wave24Fact(t, p, "n")
		}},
		{"linalg.ml.symmetric_square", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 2 {
				return n
			}
			return n * (n + 1) / 2
		}},
		{"linalg.ml.exterior_square", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 3 {
				return 0
			}
			return n * (n - 1) / 2
		}},
		{"linalg.ml.wedge", func(t *testing.T, p generator.Problem, kp int) int {
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			if kp == 1 {
				return w24Binom(n, 2)
			}
			if kp == 2 {
				return w24Binom(n, k)
			}
			return 0
		}},
		{"linalg.ml.alternating", func(t *testing.T, p generator.Problem, kp int) int {
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			if kp == 1 {
				return w24Binom(n, k)
			}
			if kp == 2 {
				return w24Fact(k)
			}
			return 1
		}},
		{"linalg.ml.pfaffian", func(t *testing.T, p generator.Problem, kp int) int {
			m := wave24Fact(t, p, "m")
			if kp == 1 {
				return 2 * wave24Fact(t, p, "k")
			}
			if kp == 2 {
				out := 1
				for i := 1; i <= 2*m-1; i += 2 {
					out *= i
				}
				return out
			}
			return 2
		}},
		{"linalg.ml.bilinear_rank", func(t *testing.T, p generator.Problem, kp int) int {
			n, r := wave24Fact(t, p, "n"), wave24Fact(t, p, "r")
			if kp == 2 {
				return n - r
			}
			if kp == 3 {
				return 0
			}
			return r
		}},
		{"linalg.ml.quadratic_rank", func(t *testing.T, p generator.Problem, kp int) int {
			n, r := wave24Fact(t, p, "n"), wave24Fact(t, p, "r")
			if kp == 2 {
				return 2
			}
			if kp == 3 {
				return n - r
			}
			return r
		}},
		{"linalg.ml.inertia", func(t *testing.T, p generator.Problem, kp int) int {
			pv, q := wave24Fact(t, p, "p"), wave24Fact(t, p, "q")
			if kp == 1 {
				return pv + q
			}
			if kp == 2 {
				return pv - q
			}
			return pv
		}},
		{"linalg.ml.polarization", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return 4
			}
			if kp == 2 {
				return 2
			}
			return 1
		}},
		{"linalg.func.dual", func(t *testing.T, p generator.Problem, kp int) int {
			return wave24Fact(t, p, "n")
		}},
		{"linalg.func.annihilator", func(t *testing.T, p generator.Problem, kp int) int {
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			if kp == 2 {
				return 0
			}
			if kp == 3 {
				return k
			}
			return n - k
		}},
		{"linalg.func.quotient", func(t *testing.T, p generator.Problem, kp int) int {
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			if kp == 1 {
				return n - k
			}
			return k
		}},
		{"linalg.func.exact", func(t *testing.T, p generator.Problem, kp int) int {
			a, c := wave24Fact(t, p, "a"), wave24Fact(t, p, "c")
			if b := wave24Fact(t, p, "b"); b != a+c {
				t.Fatalf("%s: middle dimension %d, want %d", p.Question, b, a+c)
			}
			if kp == 1 {
				return 0
			}
			if kp == 2 {
				return a + c
			}
			return 2
		}},
		{"linalg.func.adjoint", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 2 {
				return n * n
			}
			if kp == 3 {
				return 0
			}
			return n
		}},
		{"linalg.func.riesz", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 2 {
				return wave24Fact(t, p, "n")
			}
			if kp == 3 {
				return wave24Fact(t, p, "c") / wave24Fact(t, p, "scale")
			}
			return 1
		}},
		{"linalg.func.invariant", func(t *testing.T, p generator.Problem, kp int) int {
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			if kp == 3 {
				return n - k
			}
			return k
		}},
		{"linalg.func.cyclic", func(t *testing.T, p generator.Problem, kp int) int {
			d, n := wave24Fact(t, p, "d"), wave24Fact(t, p, "n")
			if kp == 3 {
				return n
			}
			return d
		}},
		{"linalg.func.minimal_polynomial", func(t *testing.T, p generator.Problem, kp int) int {
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			if kp == 1 {
				return n
			}
			if kp == 2 {
				return k
			}
			return n - k
		}},
		{"linalg.func.direct_sum", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				return wave24Fact(t, p, "n") + wave24Fact(t, p, "m")
			}
			a, b := wave24Fact(t, p, "a"), wave24Fact(t, p, "b")
			if kp == 2 {
				return a + b
			}
			return a * b
		}},
		{"linalg.itr.jacobi", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				n := wave24Fact(t, p, "n")
				return n * (n - 1)
			}
			if kp == 2 {
				n := wave24Fact(t, p, "n")
				return 2 * (n - 1)
			}
			return 1 << uint(wave24Fact(t, p, "d"))
		}},
		{"linalg.itr.gauss_seidel", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 1 {
				return n
			}
			if kp == 2 {
				return 2
			}
			return 1
		}},
		{"linalg.itr.sor", func(t *testing.T, p generator.Problem, kp int) int {
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			if kp == 1 {
				return 1
			}
			if kp == 2 {
				return k
			}
			return n
		}},
		{"linalg.itr.residual", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 3 {
				n, c := wave24Fact(t, p, "n"), wave24Fact(t, p, "c")
				return n * c * c
			}
			r1, r2 := wave24Fact(t, p, "r1"), wave24Fact(t, p, "r2")
			return r1*r1 + r2*r2
		}},
		{"linalg.itr.convergence", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				e, k := wave24Fact(t, p, "e"), wave24Fact(t, p, "k")
				return 1 << uint(e-k)
			}
			if kp == 2 {
				q, e, k := wave24Fact(t, p, "q"), wave24Fact(t, p, "e"), wave24Fact(t, p, "k")
				return w24Pow(q, e-k)
			}
			return wave24Fact(t, p, "d")
		}},
		{"linalg.itr.krylov", func(t *testing.T, p generator.Problem, kp int) int {
			k := wave24Fact(t, p, "k")
			if kp == 2 {
				return k - 1
			}
			return k
		}},
		{"linalg.itr.arnoldi", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				k := wave24Fact(t, p, "k")
				return k*k - (k-1)*(k-2)/2
			}
			if kp == 2 {
				k := wave24Fact(t, p, "k")
				return k * (k - 1) / 2
			}
			n, k := wave24Fact(t, p, "n"), wave24Fact(t, p, "k")
			return n * k
		}},
		{"linalg.itr.gmres", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				m, total := wave24Fact(t, p, "m"), wave24Fact(t, p, "T")
				return (total + m - 1) / m
			}
			if kp == 2 {
				return wave24Fact(t, p, "n") * wave24Fact(t, p, "k")
			}
			k := wave24Fact(t, p, "k")
			return k * (k + 3) / 2
		}},
		{"linalg.itr.cg", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				pv, q := wave24Fact(t, p, "p"), wave24Fact(t, p, "q")
				return q / pv
			}
			n := wave24Fact(t, p, "n")
			if kp == 2 {
				return 2*n + 2
			}
			return n*n + 2*n
		}},
		{"linalg.itr.preconditioner", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				a, b := wave24Fact(t, p, "a"), wave24Fact(t, p, "b")
				return a / b
			}
			n := wave24Fact(t, p, "n")
			if kp == 2 {
				return n * (n + 1) / 2
			}
			return 3*n - 2
		}},
		{"linalg.stab.forward_error", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				d1, d2 := wave24Fact(t, p, "d1"), wave24Fact(t, p, "d2")
				return d1*d1 + d2*d2
			}
			if kp == 2 {
				pv, q := wave24Fact(t, p, "p"), wave24Fact(t, p, "q")
				return 100 * (q - pv) / pv
			}
			k, r := wave24Fact(t, p, "k"), wave24Fact(t, p, "r")
			return k / r
		}},
		{"linalg.stab.backward_error", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 1 {
				return n
			}
			if kp == 2 {
				return 1
			}
			return n * n
		}},
		{"linalg.stab.machine_epsilon", func(t *testing.T, p generator.Problem, kp int) int {
			b := wave24Fact(t, p, "b")
			if kp == 1 {
				return b - 1
			}
			if kp == 2 {
				return int(float64(b) * 0.30103)
			}
			return b
		}},
		{"linalg.stab.growth", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 3 {
				return 1
			}
			return n - 1
		}},
		{"linalg.stab.pivoting", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 1 {
				return n - 1
			}
			if kp == 2 {
				return 1
			}
			return w24Fact(n)
		}},
		{"linalg.stab.condition_error", func(t *testing.T, p generator.Problem, kp int) int {
			k, d := wave24Fact(t, p, "k"), wave24Fact(t, p, "d")
			if kp != 3 {
				return k
			}
			return d
		}},
		{"linalg.stab.residual_bound", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 1 {
				return n
			}
			if kp == 2 {
				return 1
			}
			return 2
		}},
		{"linalg.stab.componentwise", func(t *testing.T, p generator.Problem, kp int) int {
			if kp == 1 {
				a, b := wave24Fact(t, p, "a"), wave24Fact(t, p, "b")
				return a + b
			}
			pv := wave24Fact(t, p, "p")
			q1, q2 := wave24Fact(t, p, "q1"), wave24Fact(t, p, "q2")
			if kp == 2 {
				return 100 * ((q1 - pv) + (q2 - pv)) / pv
			}
			q3 := wave24Fact(t, p, "q3")
			d1, d2, d3 := q1-pv, q2-pv, q3-pv
			if d2 > d1 {
				d1 = d2
			}
			if d3 > d1 {
				d1 = d3
			}
			return d1
		}},
		{"linalg.stab.perturbation", func(t *testing.T, p generator.Problem, kp int) int {
			n := wave24Fact(t, p, "n")
			if kp == 1 {
				return 1
			}
			return n
		}},
		{"linalg.stab.rank_revealing", func(t *testing.T, p generator.Problem, kp int) int {
			n, r := wave24Fact(t, p, "n"), wave24Fact(t, p, "r")
			if kp == 1 {
				return r
			}
			if kp == 2 {
				return 1
			}
			return n - r
		}},
	}

	if len(cases) != len(wave24IDs()) {
		t.Fatalf("case table has %d entries, want %d", len(cases), len(wave24IDs()))
	}
	for _, tc := range cases {
		gen, err := reg.Get(tc.id)
		if err != nil {
			t.Fatalf("%s: %v", tc.id, err)
		}
		for kp := 1; kp <= 3; kp++ {
			for i := 0; i < 6; i++ {
				p := gen.Generate(generator.GeneratorContext{KPOrdinal: kp})
				want := tc.want(t, p, kp)
				got, err := strconv.Atoi(p.Answer)
				if err != nil {
					t.Fatalf("%s kp%d: answer %q", tc.id, kp, p.Answer)
				}
				if got != want {
					t.Fatalf("%s kp%d: answer %d, want %d\nquestion: %s\nfacts: %v", tc.id, kp, got, want, p.Question, p.Facts)
				}
			}
		}
	}
}
