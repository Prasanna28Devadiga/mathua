# The coupon collector

Draw independently and uniformly from \(n\ge 1\) coupon types, with replacement. The expected time to complete the set grows like \(n\log n\).

This lesson develops The coupon collector in probability theory. It brings together Expected time, Tail and Variants and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Expected time

Let \(T_k\) count the draws from having \(k-1\) distinct types until the next new type, including the successful draw. The waiting time is geometric with success probability \(p_k=(n-k+1)/n\). Thus \(T=\sum_{k=1}^nT_k\) has mean \(nH_n\), where \(H_n=\sum_{j=1}^n1/j\).

## Tail

Under independent uniform sampling, the waiting times are independent: whatever the previous history, the next wait when \(j\) types are missing is geometric with parameter \(j/n\). Adding the geometric variances gives
\[
\operatorname{Var}(T)=\sum_{j=1}^n\frac{1-j/n}{(j/n)^2}
\le n^2\sum_{j=1}^\infty\frac{1}{j^2}=\frac{\pi^2}{6}n^2.
\]
For any fixed \(\varepsilon>0\), Chebyshev's inequality gives
\[
\Pr(|T-nH_n|\ge\varepsilon nH_n)\le\frac{\pi^2}{6\varepsilon^2H_n^2}\to0.
\]
The fluctuations are small relative to the mean, not necessarily small in absolute terms.

## Variants

With unequal probabilities, the identities of the missing coupons matter. Their probabilities add to the chance of a new type on the next draw. If one type has probability \(1/n^2\), the expected wait for that type alone is \(n^2\). The order \(n\log n\) is no longer guaranteed.

## Theorem (Coupon collector)

Draw coupons independently and uniformly from \(n\) types until all \(n\) have
appeared, and let \(T\) be the number of draws. Then
\[
\mathbb{E}[T] = nH_n,
\qquad
H_n = 1+\frac12+\cdots+\frac1n,
\]
and for every \(c>0\),
\[
\Pr(T > \lceil n\ln n + cn\rceil) \le e^{-c}.
\]

## Proof

Let \(T_k\) be the number of draws needed to pass from \(k-1\) distinct coupons
to \(k\). While \(k-1\) types are held, each draw is new with probability
\((n-k+1)/n\), so \(T_k\) is geometric with mean \(n/(n-k+1)\). The phases are
independent because the draws are independent and uniform. Summing the means,
\[
\mathbb{E}[T] = \sum_{k=1}^{n}\frac{n}{n-k+1} = n\sum_{j=1}^{n}\frac1j = nH_n.
\]
For the tail, after \(m\) draws some coupon is missing with probability at most
\[
n\left(1-\frac1n\right)^m \le n e^{-m/n}
\]
by a union bound and \(1-x\le e^{-x}\). Take the integer \(m=\lceil n\ln n+cn\rceil\). Then \(m/n\ge\ln n+c\), so the bound is at most \(n e^{-\ln n-c}=e^{-c}\).

## Worked example

Take \(n=4\) coupons. Then
\[
\mathbb{E}[T] = 4\left(1+\frac12+\frac13+\frac14\right)
= \frac{25}{3}\approx 8.3333.
\]
The four phase means are \(1\), \(4/3\), \(2\) and \(4\). The corresponding variances are \(0\), \(4/9\), \(2\) and \(12\), giving \(\operatorname{Var}(T)=130/9\).

**Answer.** The expected wait is \(25/3\) draws. For \(c=1\), use \(m=\lceil4\ln4+4\rceil=10\). Then \(\Pr(T>10)\le e^{-1}\approx0.3679\).

**Check.** The direct union bound is even smaller: \(4(3/4)^{10}\approx0.2253\).

### Common mistake

The expected time is not about \(n\) on the grounds that most draws bring a new
coupon. Early phases are short, but the last coupon alone needs \(n\) draws on
average. The last phase has the largest mean, but contributes only \(1/H_n\) of the expected total. The harmonic sum comes from all the phases together.

## Definition

The waiting time for the \(k\)-th new coupon is geometric with success probability \((n-k+1)/n\), so the expectations sum to \(nH_n\).

## Related concepts

This lesson builds on Expectation of a function of a random variable and applies them to The coupon collector.
