# Characteristic Functions of Sums

**Sums:** the characteristic function of a sum of independent variables is the product of their characteristic functions, so convolution of distributions becomes multiplication of transforms.

## The product rule

For independent variables the expectation of the exponential of the sum factors into the product of the two expectations, because the exponential of a sum is the product of the exponentials and independence factors expectations. The transform of the sum is therefore the product of the two transforms. This is the single most useful property of the transform.

## Convolution becomes multiplication

The distribution of a sum of independent variables is the convolution of their distributions. Under the transform the convolution becomes an ordinary product, so hard convolution integrals are replaced by algebra. This is why the transform is the standard tool for sums, and why it is a Fourier transform in disguise.

## Without independence

The joint characteristic function is $\varphi_{X,Y}(s,t)=E[e^{i(sX+tY)}]$. The sum always has transform $\varphi_{X+Y}(t)=\varphi_{X,Y}(t,t)$. A mismatch with $\varphi_X(t)\varphi_Y(t)$ proves dependence, but agreement on this diagonal alone does not prove independence. Independence is equivalent to factorisation for **all** pairs $(s,t)$.

For example, start with independent uniform variables on $\{0,1,2\}$, so each ordered pair has mass $1/9$. Raise the mass of $(0,1)$, $(1,2)$ and $(2,0)$ to $2/9$ and lower the reversed pairs to zero. Each row and column still sums to $1/3$. Reversing a pair preserves its sum, so the sum distribution is unchanged. Yet $P(X=0,Y=1)=2/9\ne1/9$.

## Theorem (the product rule for sums)

If $X$ and $Y$ are independent, then $\varphi_{X+Y}(t)=\varphi_X(t)\varphi_Y(t)$ for every $t$. The full independence criterion is $\varphi_{X,Y}(s,t)=\varphi_X(s)\varphi_Y(t)$ for all real $s,t$.

## Proof

Independence makes $e^{itX}$ and $e^{itY}$ independent, so
$$\varphi_{X+Y}(t)=E[e^{itX}e^{itY}]=E[e^{itX}]E[e^{itY}]=\varphi_X(t)\varphi_Y(t).$$
The same argument with $e^{isX}$ and $e^{itY}$ proves full factorisation. Conversely, if the joint transform factorises for all $s,t$, it equals the transform of the product of the marginal laws. Uniqueness of characteristic functions gives equality of the two joint laws, which is independence.

## Worked example

Let $X$ and $Y$ be independent Bernoulli variables with $P(1)=1/2$. Find the law of $X+Y$ from transforms.

**Step 1.** Each transform is $\varphi(t)=\tfrac12(1+e^{it})$.

**Step 2.** The sum has $\varphi_{X+Y}(t)=\tfrac14(1+2e^{it}+e^{2it})$.

**Step 3.** The coefficients are the masses: $P(0)=\tfrac14$, $P(1)=\tfrac12$, $P(2)=\tfrac14$.

**Answer.** $X+Y$ takes the values 0, 1 and 2 with probabilities $\tfrac14,\tfrac12,\tfrac14$.

**Check.** The three coefficients sum to one, and the middle coefficient is doubled because the sum equals one in two ways, which is the convolution seen in the transform.

### Common mistake

assuming the product rule for dependent variables. If $X$ and $Y$ are equal and Bernoulli with $P(1)=1/2$, the sum takes only the values 0 and 2, and its transform is $\tfrac12(1+e^{2it})$, not $\tfrac14(1+e^{it})^2$.

## Related concepts

This lesson builds on Characteristic functions and applies them to Characteristic functions of sums.
