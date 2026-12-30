# The Central Limit Theorem by Characteristic Functions

**Central limit theorem by characteristic functions:** the transform of a standardised sum converges to the exponential of minus half the square, the transform of the standard normal.

## Expanding the log transform

Let $X_1,X_2,\ldots$ be independent and identically distributed with mean $\mu$ and variance $0<\sigma^2<\infty$. Write $Y_j=(X_j-\mu)/\sigma$, so $E[Y_j]=0$ and $E[Y_j^2]=1$. Their common characteristic function is $\varphi(u)=E[e^{iuY_1}]$ for real $u$. The first two moments give
$$\log\varphi(u)=-u^2/2+o(u^2)$$
near zero, using the branch of the logarithm near 1 with $\log 1=0$.

## Multiplying and taking the limit

For the standardised sum $Z_n=(Y_1+\cdots+Y_n)/\sqrt n$, independence lets us multiply the characteristic functions. Since the laws are identical, all factors are the same. For each fixed $t$ and large $n$,
$$\varphi_{Z_n}(t)=\varphi(t/\sqrt n)^n=\exp\big(n\log\varphi(t/\sqrt n)\big).$$
The exponent is $-t^2/2+o(1)$, so the transform tends to $e^{-t^2/2}$.

## Identifying the limit law

The limit transform is continuous at zero and is recognised as that of the standard normal. The continuity theorem then converts this pointwise convergence of transforms into weak convergence of the standardised sums. The whole proof is an analytic computation followed by a single probabilistic theorem.

## Theorem (the central limit theorem)

Let $X_1,X_2,\dots$ be independent and identically distributed with mean $\mu$ and finite variance $\sigma^2>0$, and let $S_n=X_1+\cdots+X_n$. Then
$$\frac{S_n-n\mu}{\sigma\sqrt n}\Longrightarrow N(0,1),$$
that is, the standardised sums converge in distribution to the standard normal.

## Proof

The derivatives of $e^{iuY_1}$ in $u$ are bounded in modulus by $|Y_1|$ and $Y_1^2$ for the first and second derivatives respectively. Both bounds are integrable. Differentiating under the expectation by dominated convergence gives continuous derivatives with $\varphi'(0)=iE[Y_1]=0$ and $\varphi''(0)=-E[Y_1^2]=-1$. Taylor expansion gives $\varphi(u)=1-u^2/2+o(u^2)$. Since $\varphi(0)=1$, we can use $\log(1+z)=z+O(|z|^2)$ near $z=0$ to write
$$\log\varphi(u)=-u^2/2+u^2r(u),\qquad r(0)=0,\quad r(u)\to0.$$
For any fixed $A>0$ and all sufficiently large $n$ the accumulated remainder satisfies
$$\sup_{|t|\le A}|t^2r(t/\sqrt n)|\le A^2\sup_{|u|\le A/\sqrt n}|r(u)|\to0.$$
Thus $n\log\varphi(t/\sqrt n)\to-t^2/2$ uniformly on each bounded interval. Exponentiating gives the pointwise convergence of the transforms to $e^{-t^2/2}$ needed for the continuity theorem.

## Worked example

Let $S_{100}$ count heads in 100 independent fair coin tosses. For a head indicator $X$, the standardised variable $Y=2X-1$ takes values $-1$ and $1$ with equal probability. Hence $\varphi(u)=(e^{-iu}+e^{iu})/2=\cos u$ and $\cos(t/\sqrt n)^n\to e^{-t^2/2}$ by the expansion above.

Estimate $P(S_{100}\le45)$ by the normal approximation.

**Step 1.** $\mu=0.5$, $\sigma^2=0.25$, so $E[S_{100}]=50$ and $\operatorname{sd}(S_{100})=\sqrt{25}=5$.

**Step 2.** Apply the continuity correction: $P(S_{100}\le45)\approx P(Z\le(45.5-50)/5)=P(Z\le-0.9)$.

**Step 3.** $\Phi(-0.9)=0.1841$.

**Answer.** $P(S_{100}\le45)\approx0.1841$.

**Check.** The exact binomial probability is 0.1841 to four places, so the approximation is accurate at $n=100$; without the correction the estimate would be $\Phi(-1)=0.1587$, which is further from the truth.

### Common mistake

applying the theorem to variables with infinite variance or to a fixed small $n$ without checking the skew. The conclusion needs $\sigma^2<\infty$, and at small $n$ a skewed summand, such as a Bernoulli with $p=0.05$, needs a much larger sample before the normal shape appears.

## Related concepts

This lesson builds on The continuity theorem and The central limit theorem and provides the foundation for Concentration inequalities.
