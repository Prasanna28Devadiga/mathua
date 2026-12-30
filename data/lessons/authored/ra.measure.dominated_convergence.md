# The dominated convergence theorem

A pointwise limit can miss area carried by a moving spike. The dominated convergence theorem rules this out when one integrable bound controls every term.

## Limit of integrals

Suppose measurable functions $f_n$ converge almost everywhere to a measurable function $f$ and $|f_n|\le g$ almost everywhere for every $n$, with $g$ integrable. Then $\lim_n\int f_n=\int f$. For example, if the limit is the constant $3$ on $[0,4]$ under these hypotheses, the limiting integral is $3\cdot 4=12$.

## The dominating function

The bound must be independent of $n$. It gives $\left|\int f_n\right|\le\int |f_n|\le\int g$, with equality for $f_n=g$. To find a bound for $f_n(x)=nx/(1+n^2x^2)$ on $[0,1]$, expand $(nx-1)^2\ge0$. This gives $2nx\le 1+n^2x^2$, so the integrable constant $1/2$ works for every $n$.

## Indicator sequence

On $[2,5]$ let $f_n=\mathbf{1}_{[2,5-1/n]}$ for $n\ge1$. Every $x<5$ in the domain eventually belongs to the interval, but $5$ never does. The pointwise limit is the indicator of $[2,5)$. The constant $1$ dominates the sequence and has finite integral on this domain. Thus the integrals tend to $5-2=3$, as the lengths $3-1/n$ confirm.

## Theorem (Dominated convergence theorem)

On a measure space, let $f_n$ and $f$ be real-valued measurable functions with $f_n\to f$ almost everywhere. Suppose $|f_n|\le g$ almost everywhere for each $n$ and $g$ is integrable. Then $|f|\le g$ almost everywhere, so all these functions are integrable and $\int f_n\to\int f$.

## Proof

Apply Fatou's lemma to $g + f_n \ge 0$: $\int g + \int f \le \liminf \int (g + f_n) = \int g + \liminf \int f_n$, so $\int f \le \liminf \int f_n$. Apply the same to $g - f_n \ge 0$: $\int g - \int f \le \int g - \limsup \int f_n$, so $\limsup \int f_n \le \int f$. Hence the limit exists and equals $\int f$.

## Worked example

Compute $\lim_n \int_0^1 \frac{n x}{1 + n^2 x^2}\,dx$.

**Step 1.** Pointwise, for $x > 0$ the integrand tends to 0; at $x = 0$ it is 0.

**Step 2.** A dominating function: $\frac{nx}{1+n^2x^2} \le \frac{1}{2}$ by AM-GM, and $\frac12$ is integrable on $[0,1]$.

**Step 3.** Dominated convergence gives the limit 0.

**Answer.** The limit of the integrals is 0.

**Check.** Directly, $\int_0^1 \frac{nx}{1+n^2x^2}dx = \frac{\ln(1+n^2)}{2n} \to 0$, matching the theorem.

### Counterexample

Pointwise convergence alone does not suffice. On $(0,1)$ let $f_n=n\mathbf{1}_{(0,1/n)}$. Then $f_n\to0$ pointwise but every integral is $1$. Any common bound $g$ must be at least $n$ almost everywhere on $(1/(n+1),1/n)$. Summing over these disjoint intervals gives $\int g\ge\sum_{n\ge1}1/(n+1)=\infty$.

## Definition

An integrable dominating function for $(f_n)$ is a single integrable $g$ with $|f_n|\le g$ almost everywhere for every $n$.

### Common mistake

Bounding the integrals of $|f_n|$ is not the same as bounding the functions by a single integrable $g$. The spikes above have uniformly bounded integrals but no such $g$.

## Related concepts

This lesson builds on The Lebesgue integral and provides the foundation for The Radon-Nikodym theorem.
