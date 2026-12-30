package linalg

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

// Solve the question after registry formatting, without access to the key or facts.
func checkWave24Printed(t *testing.T, id string, kp int, solve func(string) (int, string)) {
	t.Helper()
	reg := wave24Registry(t)
	typ := grader.GradingType(linalgShippedTypes(t)[id])
	if typ != grader.GradingNumeric {
		t.Fatalf("%s: want numeric grading, got %q", id, typ)
	}
	router := grader.NewRouter()
	defer router.Close()
	for seed := int64(1); seed <= 1000; seed++ {
		ctx := generator.GeneratorContext{KPOrdinal: kp, Seed: seed, Difficulty: float64((seed-1)%5) / 4}
		p, err := reg.GenerateContext(id, ctx)
		if err != nil {
			t.Fatalf("%s %+v: %v", id, ctx, err)
		}
		want, step := solve(p.Question)
		key := strconv.Itoa(want)
		if p.Answer != key || p.Facts["answer"] != key || !strings.Contains(p.Explanation, step) {
			t.Fatalf("%s %+v: %s: want %s and step %q, got %q, facts %v and %q", id, ctx, p.Question, key, step, p.Answer, p.Facts, p.Explanation)
		}
		if !router.Grade(typ, p.Answer, key).Correct || !router.Grade(typ, p.Answer, key+".0").Correct || router.Grade(typ, p.Answer, strconv.Itoa(want+1)).Correct {
			t.Fatalf("%s: grader must accept %d and reject %d", p.Question, want, want+1)
		}
	}
}

func TestWave24PrintedMinimalPolynomial(t *testing.T) {
	const id = "linalg.func.minimal_polynomial"
	t.Run("roots", func(t *testing.T) {
		checkWave24Printed(t, id, 2, func(q string) (int, string) {
			var roots int
			if _, err := fmt.Sscanf(q, "The minimal polynomial of a complex matrix has %d distinct root", &roots); err != nil || roots < 1 || !strings.Contains(q, "How many distinct eigenvalues") {
				t.Fatalf("expected a distinct-root count: %s", q)
			}
			return roots, fmt.Sprintf("%d distinct eigenvalue", roots)
		})
	})
	var scalar, cyclic, intermediate bool
	checkWave24Printed(t, id, 3, func(q string) (int, string) {
		var n, k int
		if _, err := fmt.Sscanf(q, "A matrix of order %d has minimal polynomial degree %d.", &n, &k); err != nil || k < 1 || k > n || !strings.Contains(q, "degree of the quotient of the characteristic polynomial by the minimal polynomial") {
			t.Fatalf("expected a well-defined polynomial quotient: %s", q)
		}
		scalar = scalar || k == 1
		cyclic = cyclic || k == n
		intermediate = intermediate || (1 < k && k < n)
		return n - k, fmt.Sprintf("%d - %d = %d", n, k, n-k)
	})
	if !scalar || !cyclic || !intermediate {
		t.Fatal("missing scalar, cyclic or intermediate case")
	}
}

func TestWave24PrintedTensorMap(t *testing.T) {
	checkWave24Printed(t, "linalg.ml.tensor_space", 3, func(q string) (int, string) {
		var m, n int
		if _, err := fmt.Sscanf(q, "Let U and V be real vector spaces of dimensions %d and %d.", &m, &n); err != nil || m < 1 || n < 1 ||
			!strings.Contains(q, `Fix a bilinear map $B:U\times V\to\mathbb{R}$`) ||
			!strings.Contains(q, `How many linear maps $T:U\otimes V\to\mathbb{R}$`) ||
			!strings.Contains(q, `T(u\otimes v)=B(u,v)$ for all`) {
			t.Fatalf("expected a linear extension of a fixed bilinear map: %s", q)
		}
		// Values on a basis determine one linear map.
		return 1, fmt.Sprintf("%d basis tensors", m*n)
	})
}

func TestWave24PrintedRieszVector(t *testing.T) {
	checkWave24Printed(t, "linalg.func.riesz", 3, func(q string) (int, string) {
		var n, scale, c int
		if _, err := fmt.Sscanf(q, `On $\mathbb{R}^{%d}$ use the inner product $\langle x,y\rangle=%d x\cdot y$. If $\langle x,y\rangle=%d x_1$ for all $x$, what is $y_1$?`, &n, &scale, &c); err != nil || n < 1 || scale < 1 || c%scale != 0 {
			t.Fatalf("expected a fixed inner product and functional: %s", q)
		}
		// Evaluate the functional on the first unit vector.
		return c / scale, fmt.Sprintf("%d/%d = %d", c, scale, c/scale)
	})
}

// A finite field has exactly one distinct prime divisor of its order.
func checkWave24Field(t *testing.T, q string) {
	t.Helper()
	_, part, found := strings.Cut(q, "over a field of ")
	var size int
	if _, err := fmt.Sscanf(part, "%d elements", &size); !found || err != nil || size < 2 {
		t.Fatalf("missing field size: %s", q)
	}
	p := 2
	for size%p != 0 {
		p++
	}
	for size%p == 0 {
		size /= p
	}
	if size != 1 {
		t.Fatalf("field order is not a prime power: %s", q)
	}
}

func TestWave24PrintedAlternating(t *testing.T) {
	checkWave24Printed(t, "linalg.ml.alternating", 2, func(q string) (int, string) {
		checkWave24Field(t, q)
		var k, n, order int
		if _, err := fmt.Sscanf(q, "An alternating %d-form on a %d-dimensional space over a field of %d elements has how many permutations of its argument slots?", &k, &n, &order); err != nil || k < 1 || n < k {
			t.Fatalf("inconsistent argument count: %s", q)
		}
		ways := 1
		for i := k; i > 1; i-- {
			ways *= i
		}
		return ways, fmt.Sprintf("%d! = %d", k, ways)
	})
}

func TestWave24PrintedPfaffian(t *testing.T) {
	for _, kp := range []int{2, 3} {
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			checkWave24Printed(t, "linalg.ml.pfaffian", kp, func(q string) (int, string) {
				checkWave24Field(t, q)
				_, part, _ := strings.Cut(q, "alternating matrix of order ")
				var n int
				if _, err := fmt.Sscanf(part, "%d over", &n); err != nil || n < 2 || n%2 != 0 {
					t.Fatalf("expected positive even order: %s", q)
				}
				if kp == 3 {
					if !strings.Contains(q, "polynomial identity") || !strings.Contains(q, `\det A`) || !strings.Contains(q, `\operatorname{Pf}(A)^e`) {
						t.Fatalf("expected the Pfaffian exponent: %s", q)
					}
					// The determinant has degree n and each Pfaffian term has n/2 entries.
					return n / (n / 2), `\det A=\operatorname{Pf}(A)^2`
				}
				if !strings.Contains(q, fmt.Sprintf("perfect matchings pair the %d indices", n)) {
					t.Fatalf("mismatched index set: %s", q)
				}
				// Choose any pair, then remove the overcount from designating that pair first.
				ways := 1
				for j := 2; j <= n; j += 2 {
					ways = ways * (j * (j - 1) / 2) / (j / 2)
				}
				return ways, fmt.Sprintf("%d!! = %d", n-1, ways)
			})
		})
	}
}

func TestWave24PrintedBilinearRank(t *testing.T) {
	var deficient, full bool
	checkWave24Printed(t, "linalg.ml.bilinear_rank", 3, func(q string) (int, string) {
		var n, r int
		if _, err := fmt.Sscanf(q, "A bilinear form on a %d-dimensional space has rank %d. By how much does a change of basis alter the rank?", &n, &r); err != nil || r < 0 || r > n {
			t.Fatalf("expected a possible form and a question about rank change: %s", q)
		}
		deficient = deficient || r < n
		full = full || r == n
		// Invertible factors do not change the dimension of the image.
		return 0, fmt.Sprintf("%d - %d = 0", r, r)
	})
	if !deficient || !full {
		t.Fatal("expected both singular and nonsingular forms")
	}
}

func TestWave24PrintedGrowth(t *testing.T) {
	const id = "linalg.stab.growth"
	t.Run("unpivoted", func(t *testing.T) {
		checkWave24Printed(t, id, 1, func(q string) (int, string) {
			var d int
			if _, err := fmt.Sscanf(q, `For $A=\begin{pmatrix}1/%d & 1\\1 & 1\end{pmatrix}$, what is the growth factor of Gaussian elimination without pivoting in exact arithmetic?`, &d); err != nil || d <= 1 {
				t.Fatalf("unpivoted growth needs a concrete matrix: %s", q)
			}
			// The initial maximum is 1. The new lower-right entry is 1 - 1/(1/d).
			pivot := 1 - d
			return max(1, -pivot), fmt.Sprintf("1 - %d = %d", d, pivot)
		})
	})
	t.Run("partial", func(t *testing.T) {
		checkWave24Printed(t, id, 2, func(q string) (int, string) {
			var n int
			if _, err := fmt.Sscanf(q, `For an order-%d matrix, the classical growth factor bound for Gaussian elimination with partial pivoting is $2^e$. What is $e$?`, &n); err != nil || n < 2 {
				t.Fatalf("missing partial pivoting assumption: %s", q)
			}
			return n - 1, fmt.Sprintf("%d - 1 = %d", n, n-1)
		})
	})
}

func TestWave24PrintedConditionError(t *testing.T) {
	const id = "linalg.stab.condition_error"
	// Count decades independently of the generator's exponent.
	loss := func(t *testing.T, k int) int {
		t.Helper()
		d := 0
		for k > 1 && k%10 == 0 {
			k /= 10
			d++
		}
		if k != 1 {
			t.Fatal("non-integral decimal digit loss")
		}
		return d
	}
	t.Run("bound", func(t *testing.T) {
		checkWave24Printed(t, id, 2, func(q string) (int, string) {
			var k, precision int
			if _, err := fmt.Sscanf(q, `A linear system has condition number %d. The relative error in its right-hand side is at most $10^{-%d}$. Write the resulting relative solution error bound as $10^{-p}$. What is $p$?`, &k, &precision); err != nil {
				t.Fatalf("missing amplification or precision: %s", q)
			}
			d := loss(t, k)
			if precision <= d {
				t.Fatalf("no digits left: %s", q)
			}
			return precision - d, fmt.Sprintf("%d - %d = %d", precision, d, precision-d)
		})
	})
	t.Run("digits", func(t *testing.T) {
		var sawTen bool
		checkWave24Printed(t, id, 3, func(q string) (int, string) {
			var largest, smallest int
			if _, err := fmt.Sscanf(q, `A nonsingular matrix has largest singular value %d and smallest singular value %d. Using $\log_{10}\kappa_2$, how many decimal digits can be lost in the worst case?`, &largest, &smallest); err != nil || smallest < 1 || largest < smallest || largest%smallest != 0 {
				t.Fatalf("invalid conditioning problem: %s", q)
			}
			k := largest / smallest
			sawTen = sawTen || k == 10
			d := loss(t, k)
			return d, fmt.Sprintf(`\log_{10}(%d) = %d`, k, d)
		})
		if !sawTen {
			t.Fatal("missing condition number ten")
		}
	})
}
