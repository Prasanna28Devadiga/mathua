package linalg

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

func TestRankNullityKnowledgePoints(t *testing.T) {
	reg := testFoundationsRegistry(t)
	for _, tc := range []struct {
		kp             int
		difficulty     float64
		prompt, reason string
	}{
		{1, 0.34, "dimension of its null space", "dimension of the null space"},
		{2, 0.35, "non-pivot columns", "pivot columns"},
		{3, 0.70, "a consistent linear system", "particular solution"},
	} {
		// The lesson selects a knowledge point. Unguided practice progresses by difficulty.
		for _, ctx := range []generator.GeneratorContext{
			{Seed: 5, KPOrdinal: tc.kp, Difficulty: 0},
			{Seed: 5, Difficulty: tc.difficulty},
		} {
			p, err := reg.GenerateContext("linalg.rank.nullity", ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(p.Question, tc.prompt) || !strings.Contains(p.Explanation, tc.reason) {
				t.Fatalf("%+v: want KP%d prompt and reasoning, got %q: %s", ctx, tc.kp, p.Question, p.Explanation)
			}
		}
	}
}

func TestRankNullityFromPrintedMatrix(t *testing.T) {
	const id = "linalg.rank.nullity"
	reg := testFoundationsRegistry(t)
	typ := grader.GradingType(linalgShippedTypes(t)[id])
	if typ != grader.GradingNumeric {
		t.Fatalf("%s grading type = %q, want numeric", id, typ)
	}
	router := grader.NewRouter()
	defer router.Close()

	var rankOne, fullRow, fullColumn, square bool
	// Start with the 3 by 6 matrix that used to claim rank 5.
	seed := int64(5)
	for _, d := range []float64{0.30, 0, 0.34, 0.35, 0.69, 0.70, 1} {
		for i := 0; i < 200; i++ {
			ctx := generator.GeneratorContext{Difficulty: d, Seed: seed, KPOrdinal: i % 4}
			seed++
			p, err := reg.GenerateContext(id, ctx)
			if err != nil {
				t.Fatalf("%+v: %v", ctx, err)
			}
			// Read what the learner sees, not the generator's facts or key.
			var rows, cols, rank int
			if _, err := fmt.Sscanf(p.Question, "A matrix has %d rows and %d columns with rank %d.", &rows, &cols, &rank); err != nil {
				t.Fatalf("cannot read dimensions and rank: %q", p.Question)
			}
			if rows < 1 || cols < 1 || rank < 0 || rank > rows || rank > cols {
				t.Fatalf("%+v: impossible matrix: %s", ctx, p.Question)
			}
			rankOne = rankOne || rank == 1
			fullRow = fullRow || (rows < cols && rank == rows)
			fullColumn = fullColumn || (rows > cols && rank == cols)
			square = square || rows == cols

			// Each pivot accounts for one column. The rest are free.
			free := cols - rank
			if free == rows || free == cols || free == rank {
				t.Fatalf("answer %d can be read off the question: %s", free, p.Question)
			}
			want := strconv.Itoa(free)
			if p.Answer != want || p.Facts["answer"] != want || p.Facts["rows"] != strconv.Itoa(rows) ||
				p.Facts["cols"] != strconv.Itoa(cols) || p.Facts["rank"] != strconv.Itoa(rank) {
				t.Fatalf("%s: want %s, got %q with facts %v", p.Question, want, p.Answer, p.Facts)
			}
			if !strings.Contains(p.Explanation, fmt.Sprintf("%d rows and %d columns", rows, cols)) ||
				!strings.Contains(p.Explanation, fmt.Sprintf("rank is at most %d.", min(rows, cols))) ||
				!strings.Contains(p.Explanation, fmt.Sprintf(" %d + nullity(A) = %d.", rank, cols)) ||
				!strings.Contains(p.Explanation, fmt.Sprintf("nullity(A) = %d - %d = %d.", cols, rank, free)) {
				t.Fatalf("explanation does not solve %q: %s", p.Question, p.Explanation)
			}
			if !router.Grade(typ, p.Answer, want+".0").Correct || router.Grade(typ, p.Answer, strconv.Itoa(rank)).Correct {
				t.Fatalf("numeric grader must accept nullity %d and reject rank %d: %s", free, rank, p.Question)
			}
		}
	}
	if !rankOne || !fullRow || !fullColumn || !square {
		t.Fatalf("missing boundary cases: rank one=%t, full row=%t, full column=%t, square=%t", rankOne, fullRow, fullColumn, square)
	}
}
