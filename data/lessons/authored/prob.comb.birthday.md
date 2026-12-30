# The birthday problem

The birthday problem asks how many people are needed before two share a birthday is more likely than not.

This lesson develops The birthday problem in probability theory. It brings together Complement, Threshold and Pairs and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Complement

Suppose \(k\ge 0\) people have independent birthdays, each uniform on \(n\ge 1\) days. All \(n^k\) ordered assignments are equally likely. For \(k\le n\), the first person has \(n\) choices, the next has \(n-1\) unused days and so on. Thus
\[
\Pr(\text{all distinct})=\frac{n!}{(n-k)!n^k}.
\]
This is 1 for zero or one person and 0 for \(k>n\), when a match is certain. For two people and four days, 12 of 16 assignments are distinct. The chance of a match is \(1-12/16=1/4\).

## Threshold

The threshold is the first \(k\) for which the probability of no match falls below \(1/2\). With 365 days the product below gives about 0.5243 for 22 people and 0.4927 for 23. The threshold is therefore 23. For large \(n\) it grows like \(\sqrt{2n\ln 2}\).

## Pairs

Among \(k\) people each of the \(\binom{k}{2}\) pairs matches with probability \(1/n\). By linearity the expected number of matching pairs is \(\binom{k}{2}/n\). This counts every match, not just the first. With 23 people and 365 days the expectation is \(253/365\), not the probability of at least one match.

## Theorem (Birthday threshold)

Let \(0\le k\le n\) people have independent uniform birthdays on \(n\ge 1\) days. Then
\[
\Pr(\text{all distinct}) = \prod_{i=0}^{k-1}\left(1-\frac{i}{n}\right)
\le \exp\left(-\frac{k(k-1)}{2n}\right).
\]
As \(n\) grows, the smallest \(k\) for which a shared birthday is more likely than not is asymptotic to \(\sqrt{2n\ln 2}\).

## Proof

Condition on the first \(i\) birthdays being distinct. The next person avoids all
of them with probability \(1-i/n\), so multiplying gives the product. Use
\(1-x\le e^{-x}\) term by term:
\[
\prod_{i=0}^{k-1}\left(1-\frac{i}{n}\right)
\le \prod_{i=0}^{k-1} e^{-i/n}
= \exp\left(-\frac{1}{n}\sum_{i=0}^{k-1} i\right)
= \exp\left(-\frac{k(k-1)}{2n}\right).
\]
The bound alone gives only one side of the threshold. For fixed \(c>0\) take \(k=\lfloor c\sqrt n\rfloor\). All \(i/n\) in the product tend uniformly to zero. Summing \(\log(1-x)=-x+O(x^2)\) gives
\[
\log\Pr(\text{all distinct})=-\frac{k(k-1)}{2n}+O(k^3/n^2)\to -c^2/2.
\]
The limiting probability \(e^{-c^2/2}\) lies above half for \(c<\sqrt{2\ln 2}\) and below half for \(c>\sqrt{2\ln 2}\). Since the probability decreases with \(k\), these comparisons pin down the threshold.

## Worked example

For \(n=365\) and \(k=23\), the exponent in the bound is \(-253/365\). Since \(253/365\approx 0.693151>\ln 2\approx 0.693147\), the bound already gives a no-match probability below half.

**Answer.** The product gives
\[
\Pr(\text{shared})=1-\frac{365\cdot364\cdots343}{365^{23}}\approx 0.5073.
\]

**Check.** The no-match probabilities for 22 and 23 people differ by a factor of \(343/365\), the chance that the last birthday avoids the first 22 distinct days.

### Common mistake

The birthday problem does not say that 23 people give even odds that someone
shares *your* birthday. That is a different event: with one fixed day the chance is
\(1-(364/365)^{22}\approx 0.0586\). It takes 253 *other* people to pass half. The birthday
problem counts every pair, and 23 people contain \(\binom{23}{2}=253\) pairs.

## Definition

The birthday problem asks how many people are needed before two share a birthday is more likely than not.

## Related concepts

This lesson builds on Conditional probability of an event and applies them to The birthday problem.
