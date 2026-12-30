# Interchange of Limits

**Interchange of limits:** when can we integrate or differentiate a limit by first applying the operation to each function? The answer depends on the operation and on the domain.

## Which interchanges need care

Consider $f_n(x)=\sin(nx)/n$. Since $|f_n(x)|\le 1/n$, the functions converge uniformly to zero. Yet $f_n'(0)=1$ for every $n$, while the derivative of the limit is zero. Uniform convergence of the functions can justify integration on a bounded interval without justifying differentiation.

## Interchanging the integral

If integrable functions $f_n$ converge uniformly to $f$ on $[a,b]$, then $f$ is integrable and $|\int_a^b f_n-\int_a^b f|\le (b-a)\sup_{[a,b]}|f_n-f|\to0$. Finite length matters for this estimate. On $[0,\infty)$ the functions $e^{-x/n}/n$ tend uniformly to zero but each has integral $1$.

## Differentiating a series

Suppose $S_n$ are differentiable on $[a,b]$, converge at one point $x_0$ and have derivatives converging uniformly to $g$ on $[a,b]$. Then $S_n$ converge uniformly to a function $S$ with $S'=g$ on $(a,b)$. To differentiate a series, apply this test to its partial sums. Without convergence at $x_0$, the constants $S_n(x)=n$ would pass the derivative test but have no finite limit.

The mean value theorem bounds $|S_n(x)-S_m(x)|$ by $|S_n(x_0)-S_m(x_0)|+(b-a)\sup|S_n'-S_m'|$. Both terms tend to zero, giving uniform convergence. At an interior point $x$, apply the same theorem to $S_n-S_m$ between $x$ and $x+h$. Letting $m\to\infty$ shows the difference quotients of $S_n$ and $S$ differ by at most $\sup|S_n'-g|$. Write $D_h S(x)=[S(x+h)-S(x)]/h$. Thus

$$|D_h S(x)-g(x)|\le 2\sup|S_n'-g|+|D_h S_n(x)-S_n'(x)|.$$

Choose $n$ large to make the first term small, then choose $h$ small for that fixed $n$. This proves $S'(x)=g(x)$.

This is a sufficient test, not a requirement of uniform convergence on the entire domain. On $(0,1)$ the series $\sum_{n=1}^\infty x^n/n$ can be differentiated on every compact subinterval. There the derivative series $\sum_{n=1}^\infty x^{n-1}$ converges uniformly by geometric comparison. It is not uniformly convergent on $(0,1)$ because the supremum of each term is $1$.

## Theorem (Differentiation under the integral sign)

Let $I$ be an interval and let $f(x,t)$ and $\partial_x f(x,t)$ be continuous on $[a,b]\times I$. Assume $f(x_0,\cdot)$ is integrable for some $x_0\in[a,b]$ and $|\partial_x f(x,t)|\le g(t)$ for one integrable $g$ on $I$. Then $F(x)=\int_I f(x,t)\,dt$ is finite on $[a,b]$ and for $a<x<b$,

$$F'(x)=\int_I \partial_x f(x,t)\,dt.$$

## Proof

The mean value theorem gives $|f(x,t)|\le |f(x_0,t)|+(b-a)g(t)$, so $F$ exists. This step matters: $f(x,t)=1$ on $I=[0,\infty)$ has zero derivative but infinite integral.

For $h\ne0$ small enough, the difference quotient of $F$ is the integral of $[f(x+h,t)-f(x,t)]/h$. The mean value theorem bounds this integrand in absolute value by $g(t)$. It tends pointwise to $\partial_x f(x,t)$, so dominated convergence permits taking the limit inside the integral.

## Worked example

Compute $F(x) = \int_0^{\infty} e^{-xt}\,dt$ for $x > 0$ and differentiate.

**Step 1.** The integral is $1/x$, so $F'(x) = -1/x^2$.

**Step 2.** Fix $x>0$ and choose $0<\delta<x$. In a neighborhood of $x$ with parameter $s\ge\delta$, the absolute derivative $te^{-st}$ is bounded by the integrable function $te^{-\delta t}$.

**Step 3.** Substitution $u=xt$ and integration by parts give $\int_0^\infty (-t)e^{-xt}\,dt=-x^{-2}\int_0^\infty ue^{-u}\,du=-1/x^2$.

**Answer.** $F'(x) = -1/x^2$, as the theorem predicts.

**Check.** Differentiating $1/x$ gives $-1/x^2$, and the integral of $te^{-xt}$ is $1/x^2$ by the gamma integral at $n = 1$ after substitution $u = xt$.

### Counterexample

On $[-1,1]\times[0,\infty)$ let $f(x,t)=x^3 e^{-x^2t}$. For $x\ne0$ its integral in $t$ is $x^3/x^2=x$. At $x=0$ the integral is zero. Thus $F(x)=x$ and $F'(0)=1$, but $\partial_x f(0,t)=0$ for every $t$.

There is no common integrable bound near zero. In $\partial_x f=(3x^2-2x^4t)e^{-x^2t}$ set $x=1/\sqrt t$ for large $t$. The derivative is $1/(et)$, whose integral on any infinite tail diverges.

### Common mistake

Check signs before concluding that an interchange failed. For $x\ne0$, $\partial_x[x/(x^2+t^2)]=-\partial_t[t/(x^2+t^2)]$. Integrating from $t=0$ to $1$ gives $-1/(1+x^2)$, exactly the derivative of $\arctan(1/x)$. The original integrand is undefined at $(0,0)$.

## Related concepts

This lesson builds on Uniform convergence and applies them to Interchange of limits.
