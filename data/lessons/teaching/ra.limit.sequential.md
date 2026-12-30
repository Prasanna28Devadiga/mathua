# The Sequential Criterion

**Sequential criterion:** let $a$ be an accumulation point of a real function's domain. Then $\lim_{x\to a}f(x)=L$ exactly when $f(x_n)\to L$ for every sequence of domain points $x_n\to a$ with $x_n\ne a$ for all $n$.

## Reduction to sequences

To test a limit at an accumulation point $a$, take domain points $x_n\ne a$ tending to $a$. To prove the limit, show that every such sequence gives the same output limit. To disprove a particular candidate, a single sequence can suffice.

## Proving a limit fails

The contrapositive is the workhorse for showing a limit does not exist. Exhibit one sequence approaching the point whose outputs do not approach the candidate, or two sequences approaching the point whose output sequences have different limits. For instance, a function that equals minus one on one side of a point and one on the other has sequences approaching from the two sides with different output limits, so the two-sided limit does not exist even though each one-sided limit does.

## Continuity at a point

For continuity at a domain point $a$, test every sequence in the domain converging to $a$, this time allowing terms equal to $a$. The outputs must converge to $f(a)$. At an isolated point every such sequence is eventually constant, so continuity is automatic.

## Theorem (Sequential compactness equals compactness in metric spaces)

A metric space $X$ is compact if and only if every sequence in $X$ has a convergent subsequence.

## Proof

Suppose $X$ is compact and $(x_n)$ has no convergent subsequence. Every $x\in X$ has an open ball containing only finitely many terms: otherwise choose successively later terms within $1/k$ of $x$. These balls cover $X$, but a finite subcover could contain only finitely many terms, a contradiction.

Conversely, suppose every sequence has a convergent subsequence. For each $r>0$, finitely many open balls of radius $r$ cover $X$. Otherwise one could repeatedly choose a point outside all previously chosen balls, producing a sequence whose distinct terms are at least $r$ apart.

If an open cover had no finite subcover, for each $n$ some ball $B(x_n,1/n)$ would lie in no single member of the cover. Otherwise the finite ball cover just proved would give a finite subcover. Take a subsequence $x_{n_k}\to x$ and a member containing $B(x,\varepsilon)$ for some $\varepsilon>0$. For large $k$, $d(x_{n_k},x)+1/n_k<\varepsilon$, placing the entire ball $B(x_{n_k},1/n_k)$ inside that member, a contradiction.

## Worked example

Show $[0,1]$ is sequentially compact directly.

**Step 1.** Let $x_n \in [0,1]$. Bisect the interval and keep a half containing infinitely many terms.

**Step 2.** Iterating gives nested closed intervals with lengths $2^{-k}$ and indices $n_1 < n_2 < \cdots$ with $x_{n_k}$ in the $k$-th interval.

**Step 3.** The nested interval property gives a common point $x$, and $|x_{n_k} - x| \le 2^{-k} \to 0$.

**Answer.** The subsequence converges in $[0,1]$.

**Check.** The construction is the bisection proof of Bolzano–Weierstrass localised to the interval, which is what compactness adds.

### Counterexample

The equivalence can fail outside metric spaces. Index the coordinates of $X=\{0,1\}^{\mathcal{P}(\mathbb{N})}$ by all subsets of the natural numbers. This product of compact discrete spaces is compact by Tychonoff's theorem. Define $x_n\in X$ by $x_n(S)=1$ if $n\in S$ and $0$ otherwise.

Given any subsequence $(x_{n_k})$, choose the coordinate $S=\{n_{2k}:k\ge1\}$. Then $x_{n_k}(S)$ alternates between $0$ and $1$. Convergence in the product would imply convergence in this coordinate, so no subsequence converges.

### Common mistake

For a limit at $a$, do not test the constant sequence $x_n=a$. A function equal to zero off $a$ and one at $a$ has limit zero there, but it is not continuous there. For continuity the value at $a$ does matter.

## Related concepts

This lesson builds on The limit of a function and Convergence of sequences and applies them to The sequential criterion.
