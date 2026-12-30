# The Intermediate Value Theorem

**Intermediate value theorem:** a continuous function on a closed bounded interval takes every value between its endpoint values, so if the endpoints straddle a target there is a point where the function equals it.

## The statement

Let $f$ be continuous on $[a,b]$ with $a<b$. Then $f$ takes every value between $f(a)$ and $f(b)$. If the endpoint values have strictly opposite signs, a root lies in $(a,b)$. An endpoint value of zero already gives a root, but does not guarantee an interior one. For example, $x^2-4$ vanishes at $2$ and is positive on $(2,3]$.

## Proof by bisection

Suppose the function is below the target at the left endpoint and above it at the right. If the midpoint already gives the target, stop. Otherwise keep the half whose endpoint values still straddle the target. If this process continues indefinitely, the nested closed intervals have lengths tending to zero. Their endpoints approach a common point. By continuity the value there is both at most and at least the target, so it equals the target.

## Consequences

Every odd-degree real polynomial has a real root, since its values at large negative and positive arguments have opposite signs. A continuous map $f:[a,b]\to[a,b]$ has a fixed point: $f(a)-a\ge0$ and $f(b)-b\le0$. If neither endpoint is fixed, the strict sign test gives an interior zero of $f(x)-x$.

## Theorem (Intermediate value theorem)

Let $f : [a,b] \to \mathbb{R}$ be continuous with $f(a) < \gamma < f(b)$. Then there is $c \in (a,b)$ with $f(c) = \gamma$.

## Proof

Let $S=\{x\in[a,b]: f(x)\le\gamma\}$. Since $a\in S$ and $b$ bounds $S$ above, $c=\sup S$ exists. Take $x_n\in S$ with $x_n\to c$. Continuity gives $f(c)=\lim_n f(x_n)\le\gamma$. Since $f(b)>\gamma$, we have $c<b$. If $f(c)<\gamma$, continuity would put points just to the right of $c$ in $S$, contradicting the upper bound. Thus $f(c)=\gamma$ and $c>a$ because $f(a)<\gamma$.

## Worked example

Show $x^3 + x - 1 = 0$ has a root in $(0,1)$.

**Step 1.** $f(0) = -1 < 0$ and $f(1) = 1 > 0$.

**Step 2.** $f$ is continuous and 0 lies between the endpoint values.

**Step 3.** The theorem gives $c \in (0,1)$ with $f(c) = 0$.

**Answer.** A root exists, numerically $c \approx 0.6823$.

**Check.** $f(0.6823)=-0.000066636233$ and $f(0.6824)=0.000173044224$, so the root lies between them.

### Counterexample

Continuity is essential. On $[0,1]$ let $f = 0$ for $x < 1/2$ and $f = 1$ for $x \ge 1/2$. Then $f(0) = 0 < 1/2 < 1 = f(1)$ but no point has value $1/2$. The supremum argument fails at the last step because $f$ has no continuity at $c$ to force the value.

### Common mistake

Do not conclude that a function with positive values at both endpoints has no zeros. The strict sign test is sufficient, not necessary: $x^2$ is positive at both ends of $[-1,1]$ but vanishes at $0$.

## Related concepts

This lesson builds on Continuity and its algebra and applies them to The intermediate value theorem.
