package linalg

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func checkBridgeDraws(t *testing.T, id string, kp int, check func(generator.Problem)) {
	t.Helper()
	reg := generator.NewRegistry()
	Register(reg)
	for i := 1; i <= 1000; i++ {
		p, err := reg.GenerateContext(id, generator.GeneratorContext{KPOrdinal: kp, Seed: int64(i), Difficulty: float64(i%11) / 10})
		if err != nil {
			t.Fatalf("%s KP %d, seed %d: %v", id, kp, i, err)
		}
		check(p)
	}
}

func TestLeontiefRowShare(t *testing.T) {
	checkBridgeDraws(t, "linalg.apps.leontief", 1, func(p generator.Problem) {
		var a, b int
		_, err := fmt.Sscanf(p.Question, "A two-sector technology matrix has first row [%d%%, %d%%].", &a, &b)
		if err != nil || !strings.Contains(p.Question, "each sector produces one unit") || p.Answer != strconv.Itoa(a+b) {
			t.Fatalf("the row sum needs a unit output from each sector: %s -> %s", p.Question, p.Answer)
		}
	})
}

func TestLeontiefOutputPrecision(t *testing.T) {
	router := grader.NewRouter()
	defer router.Close()
	checkBridgeDraws(t, "linalg.apps.leontief", 2, func(p generator.Problem) {
		var a, d int
		_, err := fmt.Sscanf(p.Question, "A one-sector economy consumes %d%% of its own output and must meet final demand %d.", &a, &d)
		if err != nil || a >= 100 {
			t.Fatalf("invalid demand problem: %s", p.Question)
		}
		exact := fmt.Sprintf("%d/%d", 100*d, 100-a)
		if !router.Grade(grader.GradingNumeric, p.Answer, exact).Correct {
			t.Fatalf("%s: expected %s, got %s", p.Question, exact, p.Answer)
		}
		if (100*d)%(100-a) != 0 && (!strings.Contains(p.Question, "nearest hundredth") || !strings.Contains(p.Explanation, "nearest hundredth")) {
			t.Fatalf("unmarked rounding: %s / %s", p.Question, p.Explanation)
		}
	})
}

func TestLeontiefDeterminantPrecision(t *testing.T) {
	router := grader.NewRouter()
	defer router.Close()
	checkBridgeDraws(t, "linalg.apps.leontief", 3, func(p generator.Problem) {
		var a, b, c, d int
		_, err := fmt.Sscanf(p.Question, "A two-sector technology matrix is A = [[%d%%, %d%%], [%d%%, %d%%]].", &a, &b, &c, &d)
		if err != nil {
			t.Fatal(p.Question)
		}
		// det(I-A) = 1 - tr(A) + det(A). One last-place unit is 1/10000 even if the last digit is zero.
		n := 10000 - 100*(a+d) + a*d - b*c
		exact := fmt.Sprintf("%d/10000", n)
		adjacent := fmt.Sprintf("%d/10000", n+1)
		if !router.Grade(grader.GradingNumeric, p.Answer, exact).Correct || router.Grade(grader.GradingNumeric, p.Answer, adjacent).Correct {
			t.Fatalf("%s: key %s must accept %s but not %s", p.Question, p.Answer, exact, adjacent)
		}
	})
}

func TestComplexEigenScaledQuarterTurn(t *testing.T) {
	checkBridgeDraws(t, "linalg.eigen.complex", 1, func(p generator.Problem) {
		_, matrix, ok := strings.Cut(p.Question, `\begin{pmatrix}`)
		var b, c, constant int
		_, err := fmt.Sscanf(matrix, ` 0 & %d \\ %d & 0 \end{pmatrix}$ has characteristic polynomial $\lambda^2 + %d`, &b, &c, &constant)
		if !ok || err != nil || b != -c || constant != -b*c || p.Answer != strconv.Itoa(-4*constant) {
			t.Fatalf("invalid quarter-turn problem: %s -> %s", p.Question, p.Answer)
		}
		if -b*c != 1 && strings.Contains(p.Question, "rotation matrix") && !strings.Contains(p.Question, "scaled") {
			t.Fatalf("a rotation must have determinant one: %s", p.Question)
		}
	})
}

func TestEigenspaceCharacteristicDegree(t *testing.T) {
	checkBridgeDraws(t, "linalg.eigen.eigenspace", 3, func(p generator.Problem) {
		var m, n, a, r, b, s, lambda int
		_, err := fmt.Sscanf(p.Question, `A %d by %d matrix has characteristic polynomial $(t - %d)^{%d} (t - %d)^{%d}$. What is the algebraic multiplicity of eigenvalue %d?`, &m, &n, &a, &r, &b, &s, &lambda)
		want := map[int]int{a: r, b: s}[lambda]
		if err != nil || m != n || r+s != n || a == b || r < 1 || s < 1 || want == 0 || p.Answer != strconv.Itoa(want) {
			t.Fatalf("inconsistent size or multiplicity: %s -> %s", p.Question, p.Answer)
		}
	})
}
