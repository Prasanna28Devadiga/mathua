package linalg

// Wave 24 linear algebra: multilinear and functional structure, iterative
// solvers and numerical stability. Every family returns an integer and
// publishes the parameters it drew, so the test can recompute the answer.

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerWave24(reg *generator.Registry) {
	for id, kind := range map[string]string{
		"linalg.ml.tensor_space":         "tensor",
		"linalg.ml.symmetric_square":     "symsquare",
		"linalg.ml.exterior_square":      "extsquare",
		"linalg.ml.wedge":                "wedge",
		"linalg.ml.alternating":          "alternating",
		"linalg.ml.pfaffian":             "pfaffian",
		"linalg.ml.bilinear_rank":        "bilrank",
		"linalg.ml.quadratic_rank":       "quadrank",
		"linalg.ml.inertia":              "inertia",
		"linalg.ml.polarization":         "polarization",
		"linalg.func.dual":               "dual",
		"linalg.func.annihilator":        "annihilator",
		"linalg.func.quotient":           "quotient",
		"linalg.func.exact":              "exact",
		"linalg.func.adjoint":            "adjoint",
		"linalg.func.riesz":              "riesz",
		"linalg.func.invariant":          "invariant",
		"linalg.func.cyclic":             "cyclic",
		"linalg.func.minimal_polynomial": "minimal",
		"linalg.func.direct_sum":         "directsum",
		"linalg.itr.jacobi":              "jacobi",
		"linalg.itr.gauss_seidel":        "gauss",
		"linalg.itr.sor":                 "sor",
		"linalg.itr.residual":            "residual",
		"linalg.itr.convergence":         "convergence",
		"linalg.itr.krylov":              "krylov",
		"linalg.itr.arnoldi":             "arnoldi",
		"linalg.itr.gmres":               "gmres",
		"linalg.itr.cg":                  "cg",
		"linalg.itr.preconditioner":      "precond",
		"linalg.stab.forward_error":      "forward",
		"linalg.stab.backward_error":     "backward",
		"linalg.stab.machine_epsilon":    "epsilon",
		"linalg.stab.growth":             "growth",
		"linalg.stab.pivoting":           "pivoting",
		"linalg.stab.condition_error":    "conderr",
		"linalg.stab.residual_bound":     "resbound",
		"linalg.stab.componentwise":      "component",
		"linalg.stab.perturbation":       "perturb",
		"linalg.stab.rank_revealing":     "rankreveal",
	} {
		reg.Register(id, &w24Gen{kind: kind})
	}
}

type w24Gen struct{ kind string }

func (g *w24Gen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	switch g.kind {
	case "tensor":
		return w24Tensor(kp)
	case "symsquare":
		return w24SymSquare(kp)
	case "extsquare":
		return w24ExtSquare(kp)
	case "wedge":
		return w24Wedge(kp)
	case "alternating":
		return w24Alternating(kp)
	case "pfaffian":
		return w24Pfaffian(kp)
	case "bilrank":
		return w24BilRank(kp)
	case "quadrank":
		return w24QuadRank(kp)
	case "inertia":
		return w24Inertia(kp)
	case "polarization":
		return w24Polarization(kp)
	case "dual":
		return w24Dual(kp)
	case "annihilator":
		return w24Annihilator(kp)
	case "quotient":
		return w24Quotient(kp)
	case "exact":
		return w24Exact(kp)
	case "adjoint":
		return w24Adjoint(kp)
	case "riesz":
		return w24Riesz(kp)
	case "invariant":
		return w24Invariant(kp)
	case "cyclic":
		return w24Cyclic(kp)
	case "minimal":
		return w24Minimal(kp)
	case "directsum":
		return w24DirectSum(kp)
	case "jacobi":
		return w24Jacobi(kp)
	case "gauss":
		return w24Gauss(kp)
	case "sor":
		return w24SOR(kp)
	case "residual":
		return w24Residual(kp)
	case "convergence":
		return w24Convergence(kp)
	case "krylov":
		return w24Krylov(kp)
	case "arnoldi":
		return w24Arnoldi(kp)
	case "gmres":
		return w24GMRES(kp)
	case "cg":
		return w24CG(kp)
	case "precond":
		return w24Precond(kp)
	case "forward":
		return w24Forward(kp)
	case "backward":
		return w24Backward(kp)
	case "epsilon":
		return w24Epsilon(kp)
	case "growth":
		return w24Growth(kp)
	case "pivoting":
		return w24Pivoting(kp)
	case "conderr":
		return w24CondErr(kp)
	case "resbound":
		return w24ResBound(kp)
	case "component":
		return w24Component(kp)
	case "perturb":
		return w24Perturb(kp)
	case "rankreveal":
		return w24RankReveal(kp)
	}
	return w24P(kp, "What is 2 + 2? (enter a number)", "4", "2 + 2 = 4.", nil)
}

func w24N(lo, hi int) int { return lo + rand.Intn(hi-lo+1) }

func w24P(o int, q, a, ex string, f map[string]string) generator.Problem {
	if f == nil {
		f = map[string]string{}
	}
	f["answer"] = a
	return generator.Problem{Question: q, Answer: a, Explanation: ex, Facts: f, KPOrdinal: o}
}

func w24I(f map[string]string, k string, v int) { f[k] = strconv.Itoa(v) }

func w24Binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

func w24Fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func w24Pow(a, b int) int {
	out := 1
	for i := 0; i < b; i++ {
		out *= a
	}
	return out
}

func w24Tensor(kp int) generator.Problem {
	m, n := w24N(2, 60), w24N(2, 60)
	f := map[string]string{}
	w24I(f, "m", m)
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A space of dimension %d is tensored with a space of dimension %d. What is the dimension of the tensor product?", m, n), strconv.Itoa(m*n), "Tensor dimensions multiply.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("How many basis elements does the tensor product of spaces of dimensions %d and %d have?", m, n), strconv.Itoa(m*n), "Basis pairs give the basis.", f)
	default:
		return w24P(kp,
			fmt.Sprintf(`Let U and V be real vector spaces of dimensions %d and %d. Fix a bilinear map \(B:U\times V\to\mathbb{R}\). How many linear maps \(T:U\otimes V\to\mathbb{R}\) satisfy \(T(u\otimes v)=B(u,v)\) for all \(u\in U\) and \(v\in V\)?`, m, n), "1",
			fmt.Sprintf(`The universal property gives a linear map for this fixed \(B\). Its values on all %d basis tensors are prescribed, so there is exactly one such map.`, m*n), f)
	}
}

func w24SymSquare(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("What is the dimension of the symmetric square of a %d-dimensional space?", n), strconv.Itoa(n*(n+1)/2), "Count unordered pairs including repeats.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("How many basis elements of the symmetric square of a %d-dimensional space come from repeated basis vectors?", n), strconv.Itoa(n), "One repeated pair per basis vector.", f)
	default:
		return w24P(kp, fmt.Sprintf("What is the dimension of the symmetric square of a %d-dimensional space, counted as unordered pairs of basis vectors?", n), strconv.Itoa(n*(n+1)/2), "The formula is n(n+1)/2.", f)
	}
}

func w24ExtSquare(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("What is the dimension of the exterior square of a %d-dimensional space?", n), strconv.Itoa(n*(n-1)/2), "Count unordered pairs of distinct basis vectors.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("How many basis elements does the exterior square of a %d-dimensional space have, one per distinct pair?", n), strconv.Itoa(n*(n-1)/2), "The formula is n(n-1)/2.", f)
	default:
		return w24P(kp, fmt.Sprintf("What is the wedge product of a %d-dimensional vector with itself?", n), "0", "Alternation forces the square to vanish.", f)
	}
}

func w24Wedge(kp int) generator.Problem {
	n := w24N(2, 60)
	if kp == 2 {
		n = w24N(2, 20)
	}
	k := w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("How many basis 2-vectors does the exterior square of a %d-dimensional space have?", n), strconv.Itoa(w24Binom(n, 2)), "Count pairs of distinct indices.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("What is the dimension of the degree-%d exterior power of a %d-dimensional space?", k, n), strconv.Itoa(w24Binom(n, k)), "The dimension is C(n,k).", f)
	default:
		return w24P(kp, fmt.Sprintf("A wedge of %d vectors in a %d-dimensional space is tested for dependence. What value does the wedge take when two arguments coincide?", k, n), "0", "Repeated arguments make an alternating form vanish.", f)
	}
}

func w24FieldOrder() int {
	// All prime powers in the original range, including extension fields.
	orders := [...]int{2, 3, 4, 5, 7, 8, 9, 11, 13, 16, 17, 19, 23, 25, 27, 29, 31, 32, 37}
	return orders[rand.Intn(len(orders))]
}

func w24Alternating(kp int) generator.Problem {
	n := w24N(2, 60)
	if kp == 1 {
		n = w24N(2, 20)
	}
	k := w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("How many independent alternating %d-forms exist on a %d-dimensional space?", k, n), strconv.Itoa(w24Binom(n, k)), "The dimension is C(n,k).", f)
	case 2:
		k = w24N(2, min(n, 12))
		q := w24FieldOrder()
		w24I(f, "k", k)
		w24I(f, "q", q)
		ways := w24Fact(k)
		return w24P(kp, fmt.Sprintf("An alternating %d-form on a %d-dimensional space over a field of %d elements has how many permutations of its argument slots?", k, n, q), strconv.Itoa(ways),
			fmt.Sprintf(`There are %d choices for the first position, one fewer for the next and so on. This gives \(%d! = %d\) permutations, regardless of the field.`, k, k, ways), f)
	default:
		return w24P(kp, fmt.Sprintf("What is the dimension of the space of alternating %d-forms on a %d-dimensional space, when the form has top degree?", n, n), "1", "The top exterior power is one-dimensional.", f)
	}
}

func w24Pfaffian(kp int) generator.Problem {
	m := w24N(1, 12)
	f := map[string]string{}
	w24I(f, "m", m)
	double := 1
	for i := 1; i <= 2*m-1; i += 2 {
		double *= i
	}
	switch kp {
	case 1:
		k := w24N(1, 40)
		w24I(f, "k", k)
		return w24P(kp, fmt.Sprintf("A Pfaffian is defined for an alternating matrix of order 2k with k=%d. What is the order?", k), strconv.Itoa(2*k), "The order is twice k.", f)
	case 2:
		q := w24FieldOrder()
		w24I(f, "q", q)
		return w24P(kp, fmt.Sprintf("How many perfect matchings pair the %d indices of an alternating matrix of order %d over a field of %d elements?", 2*m, 2*m, q), strconv.Itoa(double),
			fmt.Sprintf(`Pair the first index with a partner, then repeat on the rest. The number of choices starts at %d and decreases by two, giving \(%d!! = %d\).`, 2*m-1, 2*m-1, double), f)
	default:
		q := w24FieldOrder()
		w24I(f, "q", q)
		return w24P(kp, fmt.Sprintf(`In the polynomial identity \(\det A=\operatorname{Pf}(A)^e\) for an alternating matrix of order %d over a field of %d elements, what is \(e\)?`, 2*m, q), "2",
			fmt.Sprintf(`Each Pfaffian term pairs the indices and has degree %d. The determinant has degree %d, twice as large. The identity is \(\det A=\operatorname{Pf}(A)^2\).`, m, 2*m), f)
	}
}

func w24BilRank(kp int) generator.Problem {
	n, r := w24N(2, 60), 0
	r = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "r", r)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A bilinear form on a %d-dimensional space has rank %d. What is its rank?", n, r), strconv.Itoa(r), "The rank is given by the representing matrix.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A bilinear form of rank %d acts on a %d-dimensional space. What is its nullity?", r, n), strconv.Itoa(n-r), "Rank plus nullity equals the dimension.", f)
	default:
		return w24P(kp, fmt.Sprintf("A bilinear form on a %d-dimensional space has rank %d. By how much does a change of basis alter the rank?", n, r), "0",
			fmt.Sprintf(`A change of basis replaces \(B\) by \(P^{T}BP\). Both factors multiplying \(B\) are invertible, so the change in rank is \(%d - %d = 0\).`, r, r), f)
	}
}

func w24QuadRank(kp int) generator.Problem {
	n, r := w24N(2, 60), 0
	r = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "r", r)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A quadratic form on a %d-dimensional space has rank %d. What is its rank?", n, r), strconv.Itoa(r), "The rank is the number of nonzero squares.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A quadratic form of rank %d is polarised into a symmetric bilinear form. What factor relates the two ranks?", r), "2", "Polarisation carries a factor of two.", f)
	default:
		return w24P(kp, fmt.Sprintf("A quadratic form of rank %d on a %d-dimensional space has how many zero diagonal directions?", r, n), strconv.Itoa(n-r), "The nullity is the dimension minus the rank.", f)
	}
}

func w24Inertia(kp int) generator.Problem {
	n := w24N(3, 20)
	p := w24N(1, n-1)
	q := w24N(1, n-p)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "p", p)
	w24I(f, "q", q)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A real quadratic form has %d positive and %d negative squares. What is its rank?", p, q), strconv.Itoa(p+q), "The rank is the sum of the nonzero counts.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A real quadratic form has %d positive and %d negative squares. What is its signature?", p, q), strconv.Itoa(p-q), "The signature subtracts the negative count.", f)
	default:
		return w24P(kp, fmt.Sprintf("Sylvester's law fixes %d positive squares for a form of rank %d. How many positive squares does every diagonal form have?", p, p+q), strconv.Itoa(p), "The positive index is invariant.", f)
	}
}

func w24Polarization(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("The polarization identity in dimension %d combines how many squared norms in the complex case?", n), "4", "Four norms with signs.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("The real polarization identity in dimension %d uses how many squared norms?", n), "2", "Two norms suffice over the reals.", f)
	default:
		return w24P(kp, fmt.Sprintf("How many symmetric bilinear forms on a %d-dimensional space correspond to one quadratic form?", n), "1", "Polarisation is a bijection away from characteristic two.", f)
	}
}

func w24Dual(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A vector space has dimension %d. What is the dimension of its dual?", n), strconv.Itoa(n), "The dual has the same finite dimension.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A basis of a %d-dimensional space has how many dual basis functionals?", n), strconv.Itoa(n), "One functional per basis vector.", f)
	default:
		return w24P(kp, fmt.Sprintf("A space of dimension %d is mapped canonically into its double dual. What is the dimension of the image?", n), strconv.Itoa(n), "The canonical map is an isomorphism in finite dimension.", f)
	}
}

func w24Annihilator(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, n-1)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A subspace of dimension %d sits inside a space of dimension %d. What is the dimension of its annihilator?", k, n), strconv.Itoa(n-k), "The annihilator has the codimension.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("The annihilator of the whole %d-dimensional space has what dimension?", n), "0", "Only the zero functional vanishes everywhere.", f)
	default:
		return w24P(kp, fmt.Sprintf("The annihilator of a %d-dimensional subspace of a %d-dimensional space is taken twice. What is the dimension of the double annihilator?", k, n), strconv.Itoa(k), "The double annihilator recovers the subspace.", f)
	}
}

func w24Quotient(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, n-1)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A %d-dimensional space is quotiented by a %d-dimensional subspace. What is the dimension of the quotient?", n, k), strconv.Itoa(n-k), "The quotient dimension is the codimension.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A quotient of a %d-dimensional space has dimension %d. What is the dimension of the subspace quotiented out?", n, k), strconv.Itoa(k), "The codimension is the quotient dimension.", f)
	default:
		return w24P(kp, fmt.Sprintf("A %d-dimensional space is quotiented by a %d-dimensional subspace. How many dimensions does the quotient map forget?", n, k), strconv.Itoa(k), "The kernel has dimension k.", f)
	}
}

func w24Exact(kp int) generator.Problem {
	a, c := w24N(1, 50), w24N(1, 50)
	b := a + c
	f := map[string]string{}
	w24I(f, "a", a)
	w24I(f, "b", b)
	w24I(f, "c", c)
	middle := fmt.Sprintf(`\mathbb{R}^{%d}`, b)
	if kp == 2 {
		middle = "V"
	}
	stem := fmt.Sprintf(`Consider the short exact sequence \(0 \rightarrow \mathbb{R}^{%d} \rightarrow %s \rightarrow \mathbb{R}^{%d} \rightarrow 0\). `, a, middle, c)
	switch kp {
	case 1:
		return w24P(kp, stem+"What is the alternating sum of the three nonzero dimensions?", "0",
			fmt.Sprintf(`Subtract the middle dimension from the sum of the other two: \(%d - %d + %d = 0\).`, a, b, c), f)
	case 2:
		return w24P(kp, stem+`What is \(\dim V\)?`, strconv.Itoa(b),
			fmt.Sprintf(`By exactness, the map out of \(V\) has kernel dimension %d and rank %d. Rank-nullity gives \(\dim V = %d + %d = %d\).`, a, c, a, c, b), f)
	default:
		return w24P(kp, stem+"How many of the displayed maps have nonzero domain and codomain?", "2",
			`The first and last arrows involve the zero space. That leaves \(4 - 2 = 2\) maps: the injection into the middle space and the surjection out of it. A section of the surjection goes in the reverse direction and is not part of the sequence.`, f)
	}
}

func w24Adjoint(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A linear map on a %d-dimensional space has rank %d. What is the rank of its adjoint?", n, n), strconv.Itoa(n), "The adjoint has the same rank.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A map on a %d-dimensional space is represented by a matrix. How many entries does the adjoint matrix have?", n), strconv.Itoa(n*n), "The adjoint is represented by the conjugate transpose.", f)
	default:
		return w24P(kp, fmt.Sprintf("The kernel of the adjoint of a map on a %d-dimensional space is orthogonal to the image. What is the dimension of the kernel when the map is invertible?", n), "0", "An invertible map has full rank and zero kernel.", f)
	}
}

func w24Riesz(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A linear functional on a %d-dimensional inner product space is represented by how many vectors?", n), "1", "Riesz representation gives a unique vector.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("The Riesz map on a %d-dimensional inner product space has what dimension as its domain?", n), strconv.Itoa(n), "The domain is the space itself.", f)
	default:
		scale, first := w24N(2, 9), w24N(1, 20)
		c := scale * first
		w24I(f, "scale", scale)
		w24I(f, "c", c)
		return w24P(kp,
			fmt.Sprintf(`On \(\mathbb{R}^{%d}\) use the inner product \(\langle x,y\rangle=%d x\cdot y\). If \(\langle x,y\rangle=%d x_1\) for all \(x\), what is \(y_1\)?`, n, scale, c), strconv.Itoa(first),
			fmt.Sprintf(`The inner product is fixed, so the representing vector is unique. Set \(x=e_1\) to get \(%d y_1 = %d\). Thus \(y_1 = %d/%d = %d\).`, scale, c, c, scale, first), f)
	}
}

func w24Invariant(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp,
			fmt.Sprintf("A linear map on a space of dimension %d preserves a subspace of dimension %d. When the map is restricted to this subspace, what is the dimension of its domain?", n, k),
			strconv.Itoa(k),
			fmt.Sprintf("The domain of the restriction is the invariant subspace, so its dimension is %d.", k), f)
	case 2:
		return w24P(kp,
			fmt.Sprintf("A linear map on a space of dimension %d has an eigenspace of dimension %d. What is the minimum number of eigenvectors needed to span this eigenspace?", n, k),
			strconv.Itoa(k),
			fmt.Sprintf("Every nonzero vector in the eigenspace is an eigenvector. A basis has %d vector%s, and no smaller set can span the eigenspace.", k, plural(k)), f)
	default:
		return w24P(kp,
			fmt.Sprintf("A semisimple linear map preserves a subspace of dimension %d in a space of dimension %d. What is the dimension of an invariant complement to this subspace?", k, n),
			strconv.Itoa(n-k),
			fmt.Sprintf("Semisimplicity guarantees an invariant complement. Dimensions add in a direct sum, so the complement has dimension %d - %d = %d.", n, k, n-k), f)
	}
}

func w24Cyclic(kp int) generator.Problem {
	n := w24N(2, 60)
	d := w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "d", d)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A cyclic subspace of a %d-dimensional space has dimension %d. What is its dimension?", n, d), strconv.Itoa(d), "The dimension is the degree of the first relation.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A cyclic subspace of dimension %d is represented by a companion block. What is the order of the block?", d), strconv.Itoa(d), "The block has the dimension of the subspace.", f)
	default:
		return w24P(kp, fmt.Sprintf("A cyclic vector in a %d-dimensional space generates a subspace of dimension %d. What is the dimension of the whole space?", n, d), strconv.Itoa(n), "The ambient dimension is n.", f)
	}
}

func w24Minimal(kp int) generator.Problem {
	n := w24N(2, 60)
	k := w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A matrix of order %d has a minimal polynomial. What is the largest possible degree?", n), strconv.Itoa(n), "The degree is at most the order.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("The minimal polynomial of a complex matrix has %d distinct root%s. How many distinct eigenvalues does the matrix have?", k, plural(k)), strconv.Itoa(k),
			fmt.Sprintf("The roots of the minimal polynomial are precisely the eigenvalues. Counting each once gives %d distinct eigenvalue%s.", k, plural(k)), f)
	default:
		return w24P(kp, fmt.Sprintf("A matrix of order %d has minimal polynomial degree %d. What is the degree of the quotient of the characteristic polynomial by the minimal polynomial?", n, k), strconv.Itoa(n-k),
			fmt.Sprintf("The minimal polynomial divides the characteristic polynomial. Their degrees subtract, so the quotient has degree %d - %d = %d.", n, k, n-k), f)
	}
}

func w24DirectSum(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w24N(2, 30)
		m := w24N(2, 30)
		f := map[string]string{}
		w24I(f, "n", n)
		w24I(f, "m", m)
		return w24P(kp, fmt.Sprintf("A vector space V has dimension %d and a vector space W has dimension %d. What is the dimension of V direct sum W?", n, m), strconv.Itoa(n+m), "The direct sum adds the dimensions, so dim(V)+dim(W)=n+m.", f)
	case 2:
		a := w24N(1, 30)
		b := w24N(1, 30)
		f := map[string]string{}
		w24I(f, "a", a)
		w24I(f, "b", b)
		return w24P(kp, fmt.Sprintf("A block diagonal matrix combines an n by n block with trace %d and an m by m block with trace %d. What is the trace of the combined matrix?", a, b), strconv.Itoa(a+b), "The trace of a block diagonal matrix is the sum of the block traces.", f)
	default:
		a := w24N(2, 9)
		b := w24N(2, 9)
		f := map[string]string{}
		w24I(f, "a", a)
		w24I(f, "b", b)
		return w24P(kp, fmt.Sprintf("A block diagonal matrix combines a block of determinant %d with a block of determinant %d. What is the determinant of the combined matrix?", a, b), strconv.Itoa(a*b), "The determinant of a block diagonal matrix is the product of its block determinants.", f)
	}
}

func w24Jacobi(kp int) generator.Problem {
	switch kp {
	case 1:
		n := w24N(2, 40)
		f := map[string]string{}
		w24I(f, "n", n)
		return w24P(kp, fmt.Sprintf("One Jacobi sweep updates a dense %d by %d linear system. How many off-diagonal matrix entries are read in total during that sweep?", n, n), strconv.Itoa(n*(n-1)), "Each of n rows uses n-1 off-diagonal entries, giving n(n-1) reads.", f)
	case 2:
		n := w24N(3, 40)
		f := map[string]string{}
		w24I(f, "n", n)
		return w24P(kp, fmt.Sprintf("A tridiagonal matrix of order %d is split as A=D-L-U for Jacobi iteration. How many nonzero entries are in L+U?", n), strconv.Itoa(2*(n-1)), "A tridiagonal matrix has n-1 subdiagonal and n-1 superdiagonal entries, so L+U has 2(n-1) entries.", f)
	default:
		k := w24N(2, 10)
		d := w24N(1, 12)
		e := d + k
		start := 1 << uint(e)
		f := map[string]string{}
		w24I(f, "k", k)
		w24I(f, "d", d)
		return w24P(kp, fmt.Sprintf("A convergent iteration multiplies the error by 1/2 on every sweep. The initial error is %d and %d sweeps are performed. What is the error after those sweeps?", start, k), strconv.Itoa(1<<uint(d)), "The initial error is 2^(d+k), and k halvings leave 2^d.", f)
	}
}

func w24Gauss(kp int) generator.Problem {
	n := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A Gauss-Seidel sweep on a %d by %d system updates how many coordinates?", n, n), strconv.Itoa(n), "One update per coordinate.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A Gauss-Seidel sweep uses how many triangular solves on a %d by %d system?", n, n), "2", "One forward and one backward substitution are implicit in the sweep.", f)
	default:
		return w24P(kp, fmt.Sprintf("A Gauss-Seidel sweep on a %d by %d system uses how many matrix-vector products?", n, n), "1", "The triangular structure is applied once.", f)
	}
}

func w24SOR(kp int) generator.Problem {
	n := w24N(2, 90)
	k := w24N(1, 90)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("An SOR parameter is written as a fraction with denominator %d. What is the numerator of the optimal value formula for spectral radius zero?", n), "1", "With zero spectral radius the optimal omega is one.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("An SOR iteration performs %d sweeps. How many sweeps is that?", k), strconv.Itoa(k), "One relaxation sweep per step.", f)
	default:
		return w24P(kp, fmt.Sprintf("An SOR sweep on a %d by %d system updates how many coordinates?", n, n), strconv.Itoa(n), "One update per coordinate.", f)
	}
}

func w24Residual(kp int) generator.Problem {
	switch kp {
	case 1:
		x1 := w24N(1, 10)
		x2 := w24N(1, 10)
		r1 := w24N(1, 10)
		r2 := w24N(1, 10)
		b1 := 2*x1 + r1
		b2 := 3*x2 + r2
		f := map[string]string{}
		w24I(f, "b1", b1)
		w24I(f, "b2", b2)
		w24I(f, "x1", x1)
		w24I(f, "x2", x2)
		w24I(f, "r1", r1)
		w24I(f, "r2", r2)
		return w24P(kp, fmt.Sprintf("For \\(A=\\operatorname{diag}(2,3)\\), the system \\(Ax=b\\) has \\(b=(%d,%d)\\) and approximate solution \\(x=(%d,%d)\\). What is the squared Euclidean norm of the residual \\(b-Ax\\)?", b1, b2, x1, x2), strconv.Itoa(r1*r1+r2*r2), "The residual is \\((b_1-2x_1,b_2-3x_2)=(r_1,r_2)\\), so its squared norm is \\(r_1^2+r_2^2\\).", f)
	case 2:
		x1 := w24N(1, 10)
		x2 := w24N(1, 10)
		r1 := w24N(1, 10)
		r2 := w24N(1, 10)
		b1 := 2*x1 + x2 + r1
		b2 := x1 + 2*x2 + r2
		f := map[string]string{}
		w24I(f, "b1", b1)
		w24I(f, "b2", b2)
		w24I(f, "x1", x1)
		w24I(f, "x2", x2)
		w24I(f, "r1", r1)
		w24I(f, "r2", r2)
		return w24P(kp, fmt.Sprintf("For \\(A=\\begin{pmatrix}2&1\\\\1&2\\end{pmatrix}\\), the system \\(Ax=b\\) has \\(b=(%d,%d)\\) and approximate solution \\(x=(%d,%d)\\). What is the squared Euclidean norm of the residual \\(b-Ax\\)?", b1, b2, x1, x2), strconv.Itoa(r1*r1+r2*r2), "Compute \\(b-Ax=(r_1,r_2)\\), whose squared norm is \\(r_1^2+r_2^2\\).", f)
	default:
		n := w24N(2, 25)
		c := w24N(1, 20)
		f := map[string]string{}
		w24I(f, "n", n)
		w24I(f, "c", c)
		return w24P(kp, fmt.Sprintf("An iterative solver has a residual vector with %d components, each equal to %d. What is its squared Euclidean norm?", n, c), strconv.Itoa(n*c*c), "The squared norm is the sum of \\(n\\) copies of \\(c^2\\), giving \\(nc^2\\).", f)
	}
}

func w24Convergence(kp int) generator.Problem {
	switch kp {
	case 1:
		e := w24N(5, 22)
		k := w24N(2, e-1)
		start := 1 << uint(e)
		f := map[string]string{}
		w24I(f, "e", e)
		w24I(f, "k", k)
		return w24P(kp, fmt.Sprintf("A linearly convergent method halves its error on every iteration. The initial error is %d and %d iterations are performed. What is the error after those iterations?", start, k), strconv.Itoa(1<<uint(e-k)), "Halving \\(k\\) times divides an error of \\(2^e\\) by \\(2^k\\), leaving \\(2^{e-k}\\).", f)
	case 2:
		q := w24N(2, 5)
		e := w24N(3, 10)
		k := w24N(1, e-1)
		start := w24Pow(q, e)
		f := map[string]string{}
		w24I(f, "q", q)
		w24I(f, "e", e)
		w24I(f, "k", k)
		return w24P(kp, fmt.Sprintf("An iteration multiplies its error by \\(1/%d\\) on every step. The initial error is %d and \\(%d\\) steps are performed. What is the error after those steps?", q, start, k), strconv.Itoa(w24Pow(q, e-k)), "Each step divides by \\(q\\), so \\(k\\) steps leave \\(q^e/q^k=q^{e-k}\\).", f)
	default:
		d := w24N(2, 15)
		target := 1 << uint(d)
		f := map[string]string{}
		w24I(f, "d", d)
		return w24P(kp, fmt.Sprintf("A method has error \\(2^{-k}\\) after \\(k\\) iterations. What is the smallest number of iterations \\(k\\) needed to make the error at most \\(1/%d\\)?", target), strconv.Itoa(d), "\\(2^{-k} \\le 2^{-d}\\) exactly when \\(k \\ge d\\), so the smallest \\(k\\) is \\(d\\).", f)
	}
}

func w24Krylov(kp int) generator.Problem {
	k := w24N(2, 90)
	f := map[string]string{}
	w24I(f, "k", k)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A Krylov subspace of order %d is spanned by how many vectors before truncation?", k), strconv.Itoa(k), "One vector per power.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("The Krylov subspace of order %d is built from a matrix and a vector. What is the exponent of the last matrix power used?", k), strconv.Itoa(k-1), "The powers run from zero to k-1.", f)
	default:
		return w24P(kp, fmt.Sprintf("A Krylov method of order %d performs how many matrix-vector products to build its basis?", k), strconv.Itoa(k), "One product per basis vector.", f)
	}
}

func w24Arnoldi(kp int) generator.Problem {
	switch kp {
	case 1:
		k := w24N(2, 40)
		f := map[string]string{}
		w24I(f, "k", k)
		ans := k*k - (k-1)*(k-2)/2
		return w24P(kp, fmt.Sprintf("After k=%d Arnoldi steps, the Hessenberg matrix H has size k by k. How many entries can be nonzero in a k by k upper Hessenberg matrix?", k), strconv.Itoa(ans), "Only entries below the first subdiagonal must be zero; subtracting (k-1)(k-2)/2 zero positions from k^2 leaves this count.", f)
	case 2:
		k := w24N(2, 35)
		f := map[string]string{}
		w24I(f, "k", k)
		return w24P(kp, fmt.Sprintf("Arnoldi builds %d orthonormal basis vectors. Modified Gram-Schmidt orthogonalizes each new vector against all previous vectors. How many inner products are computed in total?", k), strconv.Itoa(k*(k-1)/2), "The j-th new vector needs j-1 inner products, so the total is 1+2+...+(k-1)=k(k-1)/2.", f)
	default:
		n := w24N(10, 100)
		k := w24N(2, 20)
		f := map[string]string{}
		w24I(f, "n", n)
		w24I(f, "k", k)
		return w24P(kp, fmt.Sprintf("An Arnoldi factorization for an %d by %d matrix keeps a basis matrix Q with k=%d columns. How many entries are stored in Q?", n, n, k), strconv.Itoa(n*k), "Q has n rows and k columns, so it stores n*k entries.", f)
	}
}

func w24GMRES(kp int) generator.Problem {
	switch kp {
	case 1:
		m := w24N(2, 12)
		T := w24N(5, 80)
		f := map[string]string{}
		w24I(f, "m", m)
		w24I(f, "T", T)
		return w24P(kp, fmt.Sprintf("Restarted GMRES runs with cycle length %d and performs %d iterations in total. How many outer cycles are started, including a final partial cycle if present?", m, T), strconv.Itoa((T+m-1)/m), "Each cycle performs at most m iterations, so the number of cycles is ceil(T/m).", f)
	case 2:
		n := w24N(10, 100)
		k := w24N(2, 25)
		f := map[string]string{}
		w24I(f, "n", n)
		w24I(f, "k", k)
		return w24P(kp, fmt.Sprintf("GMRES stores k=%d Krylov basis vectors of length %d in a matrix Q. How many entries does Q contain?", k, n), strconv.Itoa(n*k), "The basis matrix has n rows and k columns, so n*k entries.", f)
	default:
		k := w24N(2, 40)
		f := map[string]string{}
		w24I(f, "k", k)
		ans := k * (k + 3) / 2
		return w24P(kp, fmt.Sprintf("At GMRES step k=%d, the least-squares matrix H has size (k+1) by k and upper Hessenberg form. How many entries can be nonzero?", k), strconv.Itoa(ans), "Column j has j+1 possible nonzero rows, so the total is sum(j+1)=k(k+3)/2.", f)
	}
}

func w24CG(kp int) generator.Problem {
	switch kp {
	case 1:
		p := w24N(2, 12)
		b := w24N(2, 6)
		for b == p {
			b = w24N(2, 6)
		}
		q := p * b
		f := map[string]string{}
		w24I(f, "p", p)
		w24I(f, "q", q)
		return w24P(kp, fmt.Sprintf("In conjugate gradients the update factor is \\(\\beta=\\frac{r_{\\mathrm{new}}\\cdot r_{\\mathrm{new}}}{r_{\\mathrm{old}}\\cdot r_{\\mathrm{old}}}\\). If the old squared residual norm is %d and the new squared residual norm is %d, what is beta?", p, q), strconv.Itoa(q/p), "Divide the new squared norm by the old squared norm, giving \\(q/p\\).", f)
	case 2:
		n := w24N(2, 40)
		f := map[string]string{}
		w24I(f, "n", n)
		return w24P(kp, fmt.Sprintf("A conjugate-gradient step uses the tridiagonal matrix with 4 on the diagonal and -1 on the two neighbouring diagonals. For a vector of %d ones, what is the quadratic form \\(x^T A x\\)?", n), strconv.Itoa(2*n+2), "The diagonal contributes \\(4n\\) and the two off-diagonals contribute \\(-2(n-1)\\), leaving \\(4n-2n+2=2n+2\\).", f)
	default:
		n := w24N(2, 40)
		f := map[string]string{}
		w24I(f, "n", n)
		return w24P(kp, fmt.Sprintf("A dense conjugate-gradient iteration performs one matrix-vector product on an %d by %d matrix and two dot products of length %d. How many multiplications does one iteration require?", n, n, n), strconv.Itoa(n*n+2*n), "The matrix-vector product uses \\(n^2\\) multiplications and the two dot products use \\(2n\\), totalling \\(n^2+2n\\).", f)
	}
}

func w24Precond(kp int) generator.Problem {
	switch kp {
	case 1:
		b := w24N(2, 20)
		k := w24N(2, 20)
		for k == b {
			k = w24N(2, 20)
		}
		a := b * k
		f := map[string]string{}
		w24I(f, "a", a)
		w24I(f, "b", b)
		return w24P(kp, fmt.Sprintf("A symmetric positive definite matrix has largest eigenvalue %d and smallest eigenvalue %d. What is its spectral condition number?", a, b), strconv.Itoa(k), "The spectral condition number is largest divided by smallest, a/b.", f)
	case 2:
		n := w24N(2, 40)
		f := map[string]string{}
		w24I(f, "n", n)
		return w24P(kp, fmt.Sprintf("A dense lower-triangular preconditioner has size %d by %d. How many entries are stored in the lower triangle, including the diagonal?", n, n), strconv.Itoa(n*(n+1)/2), "Row i stores i entries, so the total is 1+2+...+n=n(n+1)/2.", f)
	default:
		n := w24N(2, 40)
		f := map[string]string{}
		w24I(f, "n", n)
		return w24P(kp, fmt.Sprintf("A symmetric tridiagonal preconditioner has size %d by %d. How many entries are stored when only the diagonal and both neighbouring diagonals are kept?", n, n), strconv.Itoa(3*n-2), "The diagonal has n entries and each off-diagonal has n-1 entries, giving n+2(n-1)=3n-2.", f)
	}
}

func w24Forward(kp int) generator.Problem {
	switch kp {
	case 1:
		d1 := w24N(1, 20)
		d2 := w24N(1, 20)
		f := map[string]string{}
		w24I(f, "d1", d1)
		w24I(f, "d2", d2)
		return w24P(kp, fmt.Sprintf("The exact solution is \\(x=(1,1)\\). A computed solution is \\(\\hat{x}=(%d,%d)\\). What is the squared Euclidean forward error?", 1+d1, 1+d2), strconv.Itoa(d1*d1+d2*d2), "The error vector is \\((d_1,d_2)\\), so its squared norm is \\(d_1^2+d_2^2\\).", f)
	case 2:
		a := w24N(2, 20)
		c := w24N(2, 30)
		p := 100 * a
		q := p + a*c
		f := map[string]string{}
		w24I(f, "p", p)
		w24I(f, "q", q)
		return w24P(kp, fmt.Sprintf("The exact scalar value is %d and the computed value is %d. What is the relative forward error in percent?", p, q), strconv.Itoa(c), "Relative error is \\((q-p)/p\\), so in percent it is \\(100(q-p)/p=c\\).", f)
	default:
		r := w24N(2, 10)
		b := w24N(2, 25)
		for b == r {
			b = w24N(2, 25)
		}
		k := r * b
		f := map[string]string{}
		w24I(f, "k", k)
		w24I(f, "r", r)
		return w24P(kp, fmt.Sprintf("A matrix has condition number %d. A backward error produces relative residual \\(1/%d\\). Using the bound \\(\\text{relative forward error} \\le \\text{condition number} \\cdot \\text{relative residual}\\), what is the bound?", k, r), strconv.Itoa(b), "Multiply the condition number \\(k\\) by the relative residual \\(1/r\\) to get \\(k/r\\).", f)
	}
}

func w24Backward(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A backward error perturbs %d data entries. How many entries are perturbed?", n), strconv.Itoa(n), "Every entry may move.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("For a problem of order %d, first-order backward analysis bounds the error by a constant times machine epsilon. What is the exponent of machine epsilon?", n), "1", "Enter 1 for first order in epsilon.", f)
	default:
		return w24P(kp, fmt.Sprintf("A backward error bound for a %d by %d system measures the perturbation in how many matrix entries?", n, n), strconv.Itoa(n*n), "Every entry can be perturbed.", f)
	}
}

func w24Epsilon(kp int) generator.Problem {
	b := w24N(30, 90)
	f := map[string]string{}
	w24I(f, "b", b)
	digits := int(float64(b) * 0.30103)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A floating-point format has %d significand bits. What is the exponent of two for the gap at one?", b), strconv.Itoa(b-1), "The gap at one is two to the minus (b-1).", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A format has %d significand bits. About how many decimal digits does it carry?", b), strconv.Itoa(digits), "Multiply bits by log base ten of two.", f)
	default:
		return w24P(kp, fmt.Sprintf("A format has %d significand bits. What is the exponent of two for the unit roundoff?", b), strconv.Itoa(b), "Unit roundoff is half the gap, so the exponent rises by one.", f)
	}
}

func w24Growth(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp,
			fmt.Sprintf(`For \(A=\begin{pmatrix}1/%d & 1\\1 & 1\end{pmatrix}\), what is the growth factor of Gaussian elimination without pivoting in exact arithmetic?`, n), strconv.Itoa(n-1),
			fmt.Sprintf(`The initial maximum absolute entry is 1. With multiplier %d the second pivot is \(1 - %d = %d\), so the growth factor is %d. As the first pivot approaches zero in this family, growth is unbounded.`, n, n, 1-n, n-1), f)
	case 2:
		return w24P(kp,
			fmt.Sprintf(`For an order-%d matrix, the classical growth factor bound for Gaussian elimination with partial pivoting is \(2^e\). What is \(e\)?`, n), strconv.Itoa(n-1),
			fmt.Sprintf(`Partial pivoting keeps each multiplier at most one in absolute value. The largest absolute entry can at most double at each step, so the exponent is the number of elimination steps: \(%d - 1 = %d\).`, n, n-1), f)
	default:
		return w24P(kp, fmt.Sprintf("Partial pivoting on an order-%d matrix keeps multipliers bounded by what integer?", n), "1", "Partial pivoting bounds multipliers by one.", f)
	}
}

func w24Pivoting(kp int) generator.Problem {
	n := w24N(2, 60)
	if kp == 3 {
		n = w24N(2, 12)
	}
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("Partial pivoting on an order-%d matrix performs how many row swaps in the worst case?", n), strconv.Itoa(n-1), "One swap per elimination step.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("Complete pivoting on an order-%d matrix keeps the multipliers bounded by what integer?", n), "1", "Complete pivoting also bounds multipliers by one.", f)
	default:
		return w24P(kp, fmt.Sprintf("A permutation of %d rows can be chosen in how many ways?", n), strconv.Itoa(w24Fact(n)), "Count the permutations.", f)
	}
}

func w24CondErr(kp int) generator.Problem {
	k := w24N(2, 60)
	d := w24N(1, 6)
	kappa := w24Pow(10, d)
	f := map[string]string{}
	w24I(f, "k", k)
	w24I(f, "d", d)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A matrix has condition number %d. By what factor can a relative data perturbation be amplified?", k), strconv.Itoa(k), "The condition number is the amplification factor.", f)
	case 2:
		precision := k + d
		return w24P(kp,
			fmt.Sprintf(`A linear system has condition number %d. The relative error in its right-hand side is at most \(10^{-%d}\). Write the resulting relative solution error bound as \(10^{-p}\). What is \(p\)?`, kappa, precision), strconv.Itoa(k),
			fmt.Sprintf(`Multiply the relative error bound by \(\kappa = %d = 10^{%d}\). The bound is \(10^{-p}\) with \(p = %d - %d = %d\).`, kappa, d, precision, d, k), f)
	default:
		largest := k * kappa
		return w24P(kp,
			fmt.Sprintf(`A nonsingular matrix has largest singular value %d and smallest singular value %d. Using \(\log_{10}\kappa_2\), how many decimal digits can be lost in the worst case?`, largest, k), strconv.Itoa(d),
			fmt.Sprintf(`The amplification factor is \(\kappa_2 = %d/%d = %d\). The estimated loss in decimal digits is \(\log_{10}(%d) = %d\).`, largest, k, kappa, kappa, d), f)
	}
}

func w24ResBound(kp int) generator.Problem {
	n := w24N(2, 60)
	m := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "m", m)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A residual bound for a system with %d unknowns bounds how many entries of the error?", n), strconv.Itoa(n), "The bound covers the whole vector.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A backward stable solver controls the residual to first order in epsilon for a system with %d equations. What order is that?", m), "1", "Enter 1 for first order.", f)
	default:
		return w24P(kp, fmt.Sprintf("A residual bound multiplies the inverse norm by the residual for a %d by %d system. How many matrix norms enter?", n, n), "2", "The inverse norm and the residual norm.", f)
	}
}

func w24Component(kp int) generator.Problem {
	switch kp {
	case 1:
		a := w24N(1, 30)
		b := w24N(1, 30)
		f := map[string]string{}
		w24I(f, "a", a)
		w24I(f, "b", b)
		return w24P(kp, fmt.Sprintf("The exact vector is \\(x=(1,1)\\) and a computed vector is \\(\\hat{x}=(%d,%d)\\). What is the sum of the absolute componentwise errors?", 1+a, 1+b), strconv.Itoa(a+b), "The componentwise errors are \\(a\\) and \\(b\\), so their sum is \\(a+b\\).", f)
	case 2:
		k := w24N(2, 8)
		c1 := w24N(1, 25)
		c2 := w24N(1, 25)
		p := 100 * k
		q1 := p + k*c1
		q2 := p + k*c2
		f := map[string]string{}
		w24I(f, "p", p)
		w24I(f, "q1", q1)
		w24I(f, "q2", q2)
		return w24P(kp, fmt.Sprintf("The exact vector is \\(x=(%d,%d)\\) and a computed vector is \\(\\hat{x}=(%d,%d)\\). What is the sum of the two componentwise relative errors, in percent?", p, p, q1, q2), strconv.Itoa(c1+c2), "Each relative error is \\(100(q_i-p)/p\\), and their sum is \\(c_1+c_2\\) percent.", f)
	default:
		p := w24N(100, 200)
		e1 := w24N(1, 30)
		e2 := w24N(1, 30)
		e3 := w24N(1, 30)
		q1, q2, q3 := p+e1, p+e2, p+e3
		f := map[string]string{}
		w24I(f, "p", p)
		w24I(f, "q1", q1)
		w24I(f, "q2", q2)
		w24I(f, "q3", q3)
		mx := e1
		if e2 > mx {
			mx = e2
		}
		if e3 > mx {
			mx = e3
		}
		return w24P(kp, fmt.Sprintf("The exact vector is \\(x=(%d,%d,%d)\\) and a computed vector is \\(\\hat{x}=(%d,%d,%d)\\). What is the largest absolute componentwise error?", p, p, p, q1, q2, q3), strconv.Itoa(mx), "Compute the absolute difference in each component and take the maximum.", f)
	}
}

func w24Perturb(kp int) generator.Problem {
	n := w24N(2, 60)
	f := map[string]string{}
	w24I(f, "n", n)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A normal matrix of order %d is perturbed by a matrix of norm one. By how much can each eigenvalue move at most?", n), "1", "Normal matrices move eigenvalues by at most the perturbation norm.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A matrix of order %d has how many eigenvalues counted with multiplicity?", n), strconv.Itoa(n), "The characteristic polynomial has degree n.", f)
	default:
		return w24P(kp, fmt.Sprintf("An eigenvector bound for a matrix of order %d divides by the spectral gap. How many eigenvalue gaps are considered?", n), strconv.Itoa(n), "One gap per eigenvalue.", f)
	}
}

func w24RankReveal(kp int) generator.Problem {
	n, r := w24N(2, 60), 0
	r = w24N(1, n)
	f := map[string]string{}
	w24I(f, "n", n)
	w24I(f, "r", r)
	switch kp {
	case 1:
		return w24P(kp, fmt.Sprintf("A rank-revealing factorisation of an order-%d matrix keeps %d large singular values. What is the numerical rank?", n, r), strconv.Itoa(r), "The numerical rank counts the large values.", f)
	case 2:
		return w24P(kp, fmt.Sprintf("A singular value of an order-%d matrix is compared with a tolerance. How many thresholds are applied?", n), "1", "One threshold separates rank from nullity.", f)
	default:
		return w24P(kp, fmt.Sprintf("An order-%d matrix of numerical rank %d is truncated. How many small singular values are dropped?", n, r), strconv.Itoa(n-r), "The dropped values are the remainder.", f)
	}
}
