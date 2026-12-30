# The Cantor function

The Cantor function is a continuous nondecreasing map of \([0,1]\) onto itself that is constant on each interval removed from the Cantor set. It is the standard example of a continuous function that is not absolutely continuous.

## The staircase construction

At the first stage remove the middle third and set the function to \(1/2\) there. At the next stage set it to \(1/4\) and \(3/4\) on the two new middle thirds. This gives \(C(1/3) = C(2/3) = 1/2\), and \(C(1/9) = 1/4\). Continuing on the remaining intervals defines \(C\) everywhere as a limit.

## Flat intervals

The function is constant on every removed interval. Those intervals have total length 1, so the derivative is zero on a set of full measure. On the Cantor set, which has measure zero, the function still climbs from 0 to 1.

## A singular function

Here we use **singular function** for a continuous nondecreasing function with derivative zero almost everywhere. The Cantor function satisfies \(C(1)-C(0)=1\) while \(\int_0^1 C'(t)\,dt=0\). It cannot be absolutely continuous: the fundamental theorem for absolutely continuous functions would make these quantities equal.

The function is not injective, even on the Cantor set: the distinct endpoints of the first gap satisfy \(C(1/3)=C(2/3)=1/2\). It maps the Cantor set onto \([0,1]\) because continuity gives the full range and every gap value also occurs at a retained endpoint.

The Cantor function separates continuity from absolute continuity, and its flat steps show that a derivative can vanish almost everywhere while the function still climbs.

## Theorem (The Cantor–Lebesgue function)

There is a continuous nondecreasing $F : [0,1] \to [0,1]$ with $F(0) = 0$, $F(1) = 1$, constant on each interval removed in the Cantor construction, and differentiable with $F' = 0$ almost everywhere.

## Proof

Start with \(F_0(x)=x\). At each stage keep the old flat pieces. On each remaining interval, keep the endpoint values, set the middle third equal to their average and interpolate linearly on the two outer thirds. This gives a continuous nondecreasing function \(F_n\) after \(n\) stages.

Each split halves the rise. After stage \(n\) each of the \(2^n\) remaining intervals has rise \(2^{-n}\). The next gaps, numbered \(k=0,\ldots,2^n-1\) from left to right, therefore have values \((2k+1)/2^{n+1}\): the midpoints of the corresponding ranges.

For \(m>n\), the functions \(F_m\) and \(F_n\) agree on old gaps and at all stage-\(n\) endpoints. Between the endpoints of each remaining interval both stay in the same range of width \(2^{-n}\). Thus \(\lVert F_m-F_n\rVert_\infty\le 2^{-n}\), so the sequence converges uniformly to a continuous nondecreasing function \(F\) with the same endpoint values. On every open gap it is constant, hence has derivative zero. These gaps have full measure since the total remaining length \((2/3)^n\) tends to zero.

## Worked example

Evaluate the Cantor function at $1/4$ and $1/3$.

**Step 1.** $1/4 = 0.020202\ldots_3$ lies in the Cantor set, and the ternary digits 0,2 encode the binary digits of $F$: $0.010101\ldots_2 = 1/3$.

**Step 2.** $1/3 = 0.0222\ldots_3$ gives $0.0111\ldots_2 = 1/2$.

**Step 3.** The value \(1/2\) is the height of the first plateau. In contrast, \(1/3\) is not a plateau height: every gap value has a power of two as its reduced denominator.

**Answer.** $F(1/4) = 1/3$ and $F(1/3) = 1/2$.

**Check.** The function is nondecreasing, and $1/4 < 1/3$ with $1/3 < 1/2$, consistent with the ordering.

### Counterexample

The Cantor function refutes the naive form of the fundamental theorem of calculus. It is continuous and differentiable almost everywhere with $F' = 0$ there, so $\int_0^1 F' = 0$, yet $F(1) - F(0) = 1$. The function is not absolutely continuous, and its growth is concentrated on a set of measure zero.

## Definition

The Cantor function is a continuous nondecreasing map of \([0,1]\) onto itself that is constant on each interval removed from the Cantor set.

### Common mistake

A common mistake when working with The Cantor function is to skip the step "Define the function on the middle thirds" and treat the result as automatic. Work that step explicitly and check each condition before simplifying or evaluating the answer.

## Related concepts

This lesson builds on The Cantor set and applies them to The Cantor function.
