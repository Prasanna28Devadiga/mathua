# Monotone Functions

**Monotone function:** a nondecreasing or nonincreasing function on an interval. A monotone function can skip values by jumping, but each jump uses a separate interval of values. This limits how many jumps are possible.

## One-sided limits exist

A real-valued monotone function on an interval has finite one-sided limits at every interior point. For a nondecreasing function, $f(x^-)=\sup_{t<x}f(t)$ and $f(x^+)=\inf_{t>x}f(t)$. These are finite since the two sets are nonempty and $f(x^-)\le f(x)\le f(x^+)$. A discontinuity at $x$ therefore requires a jump between the two limits.

## Countably many jumps

The open intervals between the two limits at different jumps are disjoint. Choosing a rational in each gives at most countably many jumps. They can still be dense: enumerate the rationals as $q_n$ without repetitions, starting at $n=1$. The function $f(x)=\sum_{q_n\le x}2^{-n}$ is nondecreasing and jumps by at least $2^{-n}$ at each $q_n$.

## Integrability and the left limit

A real-valued monotone function on $[a,b]$ is bounded by its endpoint values. Its at most countably many discontinuities form a null set, so it is Riemann integrable. For a nondecreasing function the supremum of the values to the left of $x>a$ gives the left limit, not necessarily $f(x)$.

For instance, $f=\mathbf{1}_{[1/2,1]}$ on $[0,1]$ has left limit $0$ at $1/2$ but value $1$. Its image is $\{0,1\}$, not an interval. The function $x+f(x)$ is strictly increasing but still skips every value in $(1/2,3/2)$.

## Theorem (Monotone functions have countably many discontinuities)

A monotone function $f : \mathbb{R} \to \mathbb{R}$ has at most countably many points of discontinuity, and every discontinuity is a jump.

## Proof

Replacing $f$ by $-f$ if necessary, assume $f$ is nondecreasing. At each $x$ the one-sided limits $f(x^-) = \sup_{t < x} f(t)$ and $f(x^+) = \inf_{t > x} f(t)$ exist, and $f$ is continuous at $x$ exactly when $f(x^-) = f(x) = f(x^+)$. Assign to each discontinuity $x$ a rational $q(x)$ with $f(x^-) < q(x) < f(x^+)$. Distinct discontinuities receive distinct rationals, because for $x < y$ we have $f(x^+) \le f(y^-)$, so the intervals $(f(x^-), f(x^+))$ are disjoint. An injection into $\mathbb{Q}$ makes the set countable.

## Worked example

Count the discontinuities of the floor function on $[0,5]$.

**Step 1.** $\lfloor x \rfloor$ is nondecreasing.

**Step 2.** At each integer $n \in \{1,2,3,4\}$ the left limit is $n-1$ and the right limit is $n$.

**Step 3.** Between integers the function is constant. At the endpoints use only points of $[0,5]$. The right limit at $0$ is $0$, so the function is continuous at $0$. At $5$ the left limit is $4$ but the value is $5$.

**Answer.** The discontinuity set is $\{1,2,3,4,5\}$. There are four interior jumps and one endpoint discontinuity, five in all.

**Check.** The rationals $n - 1/2$ separate the intervals $(n-1, n)$, confirming the injection used in the proof.

### Counterexample

Without monotonicity the count can be uncountable. The indicator of the rationals is discontinuous at every point of $\mathbb{R}$, so the discontinuity set has cardinality continuum. Monotonicity is what forces the jumps to be ordered and therefore separable by rationals.

### Common mistake

Do not infer the intermediate value property from monotonicity. A jump can leave a gap in the image even when the function is strictly increasing. Continuity rules out such gaps.

## Related concepts

This lesson builds on Monotone convergence and applies them to Monotone functions.
