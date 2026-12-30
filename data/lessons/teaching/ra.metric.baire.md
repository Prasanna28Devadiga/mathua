# Baire's Category Theorem

**Baire category theorem:** no nonempty open subset of a complete metric space can be covered by countably many nowhere dense sets. For example, deleting the rationals from an open interval still leaves a point in every smaller open interval.

## Nowhere dense and meagre

A set $E$ in a metric space $X$ is **nowhere dense** if the interior of its closure is empty: $\operatorname{int}_X(\overline E)=\varnothing$. Equivalently, every nonempty open set contains a nonempty open set disjoint from $\overline E$.

A **meagre** set is a countable union of nowhere dense sets. In $\mathbb{R}$ each singleton is closed with empty interior, so $\mathbb{Q}$ is meagre. But $\mathbb{Q}$ is not nowhere dense: $\overline{\mathbb{Q}}=\mathbb{R}$.

## The nested-ball proof

Suppose we have a list of nowhere dense sets in a complete metric space. Start in a nonempty open set. Choose a closed ball there that misses the closure of the first set. At each subsequent step $n$, choose a closed ball inside the previous ball's interior that misses the closure of the $n$-th set. We can always choose the radius positive and less than $1/n$ because the available region is open and nonempty. The centers form a Cauchy sequence. Completeness gives a limit in every ball, hence a point of the original open set missed by the whole list.

## Consequences

Enumerate the rationals as $q_1,q_2,\ldots$. Each $\mathbb{R}\setminus\{q_n\}$ is open and dense. Their intersection, the set of irrationals, is dense by Baire: every nonempty open interval contains a point outside all the singletons. The irrationals are also **comeagre**, meaning their complement is meagre.

## Theorem (Baire category theorem)

A **Baire space** is one in which every countable intersection of dense open sets is dense. Every complete metric space is a Baire space. In particular, a nonempty complete metric space is not meagre in itself.

## Proof

Let $U$ be nonempty and open and let $G_1,G_2,\ldots$ be dense open sets. The nonempty open set $U\cap G_1$ contains a closed ball $C_1$ of positive radius less than $1$. Inductively, $\operatorname{int}(C_{n-1})\cap G_n$ is nonempty and open, so it contains a closed ball $C_n$ with center $x_n$ and radius $0<r_n<1/n$.

For $m\ge n$ both centers lie in $C_n$, so $d(x_m,x_n)\le 2r_n$. Completeness gives a limit $x$. Each $C_n$ is closed and contains the tail, so $x\in U\cap\bigcap_n G_n$. Taking $G_n=X\setminus\overline{E_n}$ for nowhere dense $E_n$ produces a point outside their union.

## Worked example

Use Baire to show $\mathbb{R}$ is uncountable.

**Step 1.** If $\mathbb{R} = \{x_1, x_2, \ldots\}$, each singleton $\{x_n\}$ is closed with empty interior.

**Step 2.** That would express $\mathbb{R}$ as a countable union of nowhere dense sets.

**Step 3.** Baire's theorem forbids this, so no such enumeration exists.

**Answer.** $\mathbb{R}$ is uncountable, with a proof independent of the diagonal argument.

**Check.** Singletons have empty interior in $\mathbb{R}$ because every open interval contains more than one point. A singleton in a discrete space is open, so the same argument would fail there.

### Counterexample

The conclusion can fail without completeness. In $\mathbb{Q}$ with the usual metric, each singleton is closed with empty interior. Their countable union is the entire space, so $\mathbb{Q}$ is meagre in itself. In contrast, the open interval $(0,1)$ with its usual metric is incomplete but is a Baire space: the nested-ball construction can start with a closed interval contained in $(0,1)$ and use completeness of $\mathbb{R}$.

### Common mistake

An empty interior alone does not make a set nowhere dense. Take the closure first: even a set with no interval in it, such as $\mathbb{Q}$, can be dense.

## Related concepts

The proof uses completeness to turn a sequence of shrinking balls into a point that avoids the proposed cover.
