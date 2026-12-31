# Percentiles

Under the nearest-rank rule, the kth percentile is the smallest observed value with at least k percent of the data at or below it. For example, at least 90 percent of the scores are at or below the 90th percentile.

## The nearest-rank rule

One common definition takes the nearest rank. For \(n\) ordered values, compute \(k n / 100\), round up to a whole number and take the value at that position. With 40 ordered values the 25th percentile sits at \(0.25 \times 40 = 10\). With 37 values the 90th percentile sits at \(0.9 \times 37 = 33.3\), which rounds up to 34.

## Reading a percentile

The rank is a position in the sorted list. The percentile is the score at that position. In a group of 250 candidates the 80th percentile is the score at position \(0.8 \times 250 = 200\).

## Counting below

Count only scores strictly smaller than the percentile. If a score first occurs at position 200, there are 199 lower scores. If the same score fills positions 195 through 200, only 194 scores are lower. Tied scores count towards the number at or below the percentile, not the number below it.

A percentile is therefore a statement about rank in a particular sample; it should be quoted with the sample size that gave it meaning.

## Worked example

Ten ordered scores are
\[
12,\ 15,\ 18,\ 20,\ 22,\ 25,\ 28,\ 30,\ 35,\ 40.
\]
Find the 25th and 90th percentiles by the nearest-rank rule and check how many scores fall below each.

1. For the 25th percentile, \(0.25\times10=2.5\), which rounds up to 3, so the percentile is the third value, 18.
2. For the 90th percentile, \(0.9\times10=9\), so it is the ninth value, 35.
3. Two of the ten scores lie below 18, which is 20 percent rather than exactly 25 percent; with so few values the percentile can only land on an observed score.
4. Eight of the ten scores lie below 35. Including 35 itself gives nine scores at or below it, or 90 percent.

## Derivation

The nearest-rank rule converts a proportion into a position. For \(n\) ordered values and a percentage \(k\), the target position is \(kn/100\); rounding up gives the smallest position whose value has at least \(k\) percent of the data at or below it. Formally, if \(F\) is the empirical distribution function, the percentile is
\[
\inf\{x: F(x)\ge k/100\},
\]
which is the generalised inverse of \(F\). For a continuous distribution with strictly increasing \(F\) the same definition becomes \(F^{-1}(k/100)\), and the count below the percentile is exactly \(k\) percent in the limit. In a finite sample the count can differ from \(k\) percent by up to one observation, and ties can push it further, which is why a percentile should be quoted with its sample size and its rule.

### Common mistake

A percentile is not a percentage of correct answers. If 62 marks is the 80th percentile, at least 80 percent of the group scored 62 or less. This does not say how many scored strictly less than 62 or how many marks were available.

## Definition

For the nearest-rank method, the kth percentile is the observation at rank \(\lceil kn/100\rceil\) in the sorted sample.

## Related concepts

This lesson builds on Quartiles and applies them to Percentiles.
