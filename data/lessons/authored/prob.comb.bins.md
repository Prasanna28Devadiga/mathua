# Balls into bins

Balls into bins asks how full the fullest bin becomes when balls are thrown independently and uniformly.

This lesson develops Balls into bins in probability theory. It brings together Maximum load, Two choices and Concentration and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Maximum load

Throw \(m\) balls independently and uniformly into \(n\) bins. Write \(X_i\) for the load of bin \(i\) and \(M=\max_i X_i\). When \(m=n\), the typical maximum grows like \(\log n/\log\log n\), even though the average load is one.

For example, with two balls and two bins the second ball matches the first bin with probability \(1/2\). Then \(M=2\) and just one bin is occupied. Otherwise \(M=1\) and both bins are occupied. Thus \(E[M]=3/2\).

## Two choices

For each of \(n\) successive balls, sample two bins independently and uniformly and place the ball in the lighter one, breaking ties at random. To put a ball in a bin with at least \(k\) balls, both sampled bins must already have at least \(k\). This squares the fraction of eligible bins. The maximum load is \(\log\log n/\log 2+O(1)\) with high probability.

## Concentration

In the one-choice model, \(X_i\) is a sum of \(m\) independent indicators, each with success probability \(1/n\). Thus \(\Pr(X_i=0)=(1-1/n)^m\). The loads themselves are dependent when \(n>1\) and \(m>0\): they sum to \(m\). To control the maximum, use a union bound:
\[
\Pr(M\ge k)\le\sum_{i=1}^n\Pr(X_i\ge k)=n\Pr(X_1\ge k).
\]
A bound for one bin must therefore be small enough to survive the factor of \(n\).

## Theorem (Maximum load)

Let \(n\) balls be thrown independently and uniformly into \(n\) bins, and let
\(M\) be the largest load. For all large \(n\),
\[
\Pr\left(M \ge \frac{3\log n}{\log\log n}\right) \le \frac{1}{\sqrt n}.
\]
So the maximum load is \(O(\log n/\log\log n)\) with high probability, while the
average load is exactly 1.

## Proof

For one bin, \(X\) is binomial with parameters \(n\) and \(1/n\). For real \(k\ge1\), Markov's inequality applied to \(k^X\) gives the Chernoff bound
\[
\Pr(X\ge k)\le\frac{E[k^X]}{k^k}=\frac{(1+(k-1)/n)^n}{k^k}
\le\frac{e^{k-1}}{k^k}\le\left(\frac{e}{k}\right)^k.
\]
Put \(k=3\log n/\log\log n\). Then
\[
\log k = \log 3 + \log\log n - \log\log\log n,
\]
so for large \(n\), \(1-\log k \le -\tfrac12\log\log n\). Hence
\[
k\,(1-\log k) \le \frac{3\log n}{\log\log n}\cdot\left(-\tfrac12\log\log n\right)
= -\tfrac32\log n,
\]
and therefore \(\Pr(X\ge k)\le n^{-3/2}\). A union bound over the \(n\) bins gives
\(\Pr(M\ge k)\le n\cdot n^{-3/2}=n^{-1/2}\), which tends to 0.

## Worked example

Take \(n=100\) balls and \(n=100\) bins and estimate the expected number of bins
that carry at least four balls.

For one bin, a Poisson approximation with mean 1 gives
\[
\Pr(X\ge 4) \approx 1 - e^{-1}\left(1 + 1 + \frac{1}{2} + \frac{1}{6}\right)
=1-\frac{8}{3e}\approx 0.01899.
\]

**Answer.** By linearity of expectation this gives about \(100\cdot 0.01899\approx 1.90\) bins. This is a count of heavily loaded bins in expectation, not a prediction of the maximum load.

**Check.** The exact binomial calculation gives
\[
100\left(1-\sum_{j=0}^3\binom{100}{j}(0.01)^j(0.99)^{100-j}\right)\approx1.84.
\]

### Common mistake

The maximum load is not close to the average load. There are \(n\) bins and each
one is a separate candidate for a large deviation, so the largest of \(n\) binomial
loads sits far above the mean. Reading the maximum as "about 1" confuses the
typical bin with the worst bin.

## Definition

Balls into bins asks how full the fullest bin becomes when balls are thrown independently and uniformly.

## Related concepts

This lesson builds on Occupancy problems and applies them to Balls into bins.
