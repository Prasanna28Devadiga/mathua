# Predictive distributions

A predictive distribution answers a question about data not yet seen, after some data have been seen. It is a distribution over an observable outcome, not over the parameter. This distinction carries the whole content of the idea: the parameter has a posterior, and the next observation has a predictive law obtained by averaging the sampling model over that posterior.

## Definition and Assumptions

Let \(y\) be the next observation, \(\theta\) the parameter and \(D\) the data already observed. The posterior predictive density or mass is

\[
p(y \mid D) = \int p(y \mid \theta)\, p(\theta \mid D)\, d\theta .
\]

The sampling model \(p(y \mid \theta)\) describes the next observation at a given parameter value. The posterior \(p(\theta \mid D)\) supplies the weights for averaging those predictions.

**Assumptions.** This formula uses conditional independence: \(p(y\mid\theta,D)=p(y\mid\theta)\). Otherwise use \(p(y\mid\theta,D)\) inside the integral. Exchangeability is not required. The calculation gives a prediction under the model, which can be unreliable if the model is misspecified.

**Parameter uncertainty and observation uncertainty.** Uncertainty about \(\theta\) can affect a prediction. Even if \(\theta\) were known, the observation could still be random. Under the conditional independence assumption and with finite second moments, the law of total variance gives

\[
\operatorname{Var}(y \mid D) = \mathbb{E}\big[\operatorname{Var}(y \mid \theta) \,\big|\, D\big] + \operatorname{Var}\big(\mathbb{E}[y \mid \theta] \,\big|\, D\big).
\]

The first term is average observation noise. The second measures variation in the conditional mean across parameter values. Omitting either term understates the variance whenever that term is positive.

## The Beta-Bernoulli model

Take a Bernoulli sampling model \(p(y \mid \theta) = \theta^{y}(1-\theta)^{1-y}\) with a \(\mathrm{Beta}(a,b)\) prior. After \(s\) successes and \(f\) failures the posterior is \(\mathrm{Beta}(a+s,\, b+f)\), because the Beta is conjugate to the Bernoulli likelihood.

The predictive probability of success is

\[
p(y=1 \mid D) = \int_0^1 \theta \cdot \frac{\theta^{a+s-1}(1-\theta)^{b+f-1}}{B(a+s,b+f)}\, d\theta
= \frac{a+s}{a+b+s+f},
\]

using \(\int_0^1 \theta^{a+s}(1-\theta)^{b+f-1} d\theta = B(a+s+1,\, b+f)\) and \(B(\alpha+1,\beta) = \frac{\alpha}{\alpha+\beta} B(\alpha,\beta)\). The formula is the posterior mean of \(\theta\), which happens because \(P(y=1\mid\theta)=\theta\). It is not a general identity.

**Example.** With \(\mathrm{Beta}(2,3)\) and data \(s=4\), \(f=1\), the posterior is \(\mathrm{Beta}(6,4)\). The predictive probability of success is \(6/10 = 0.6\). The predictive probability of two successes in the next two trials is

\[
\mathbb{E}[\theta^2 \mid D] = \frac{6 \cdot 7}{10 \cdot 11} = \frac{42}{110} \approx 0.3818,
\]

which is not \(0.6^2 = 0.36\). Squaring the predictive probability of one success would treat the two trials as independent with \(\theta\) fixed at its posterior mean, and that discards parameter uncertainty.

## Interpretation

The predictive mean is \(\mathbb{E}[y \mid D]\), and for a Bernoulli outcome it equals the predictive success probability. A predictive probability is therefore a derived quantity, not a coordinate part of the distribution. Saying a predictive distribution "has three parts, the distribution, the mean and a probability" mistakes one object and two summaries of it for three objects.

The predictive differs from the posterior in what it describes. The posterior describes \(\theta\), an unobservable quantity, and its spread is parameter uncertainty. The predictive describes \(y\), an observable, and its spread includes observation noise. A narrow posterior with a noisy sampling model still yields a wide predictive.

Check that predicted outcomes belong to the observable's support and that their probabilities sum to one in a discrete model. A mean need not itself be a possible outcome: a Bernoulli variable can have mean 0.6. Even if the posterior concentrates at a fixed success probability strictly between zero and one, the next Bernoulli outcome remains random.

## Theorem (The posterior predictive distribution)

Suppose the new observation \(X_{n+1}\) is independent of the data \(x\) given \(\theta\), with conditional density or mass \(f(\cdot\mid\theta)\). Given the posterior density \(\pi(\theta\mid x)\), its predictive density or mass is
\[
p(x_{n+1}\mid x)=\int f(x_{n+1}\mid\theta)\,\pi(\theta\mid x)\,d\theta .
\]
For the Beta\((a,b)\) prior with \(s\) successes and \(f\) failures in \(n\) Bernoulli trials, this is the beta-binomial law, and in particular
\[
P(X_{n+1}=1\mid x)=\frac{a+s}{a+b+n}.
\]

## Proof

The predictive density is the conditional density of \(X_{n+1}\) given \(x\) after integrating out the parameter, which is the law of total probability for densities:
\[
p(x_{n+1}\mid x)=\int f(x_{n+1}\mid\theta)\pi(\theta\mid x)\,d\theta .
\]
For the beta posterior, the one-step probability is
\[
\int_0^1\theta\,\frac{\theta^{a+s-1}(1-\theta)^{b+f-1}}{B(a+s,b+f)}\,d\theta
=\frac{B(a+s+1,b+f)}{B(a+s,b+f)} .
\]
Using \(B(u+1,v)=B(u,v)\,u/(u+v)\) gives the ratio \((a+s)/(a+s+b+f)=(a+s)/(a+b+n)\).

### Common mistake

Substituting the posterior mean for \(\theta\) works for a single Bernoulli success because its conditional probability is exactly \(\theta\). It need not work for a nonlinear function. For example, a \(\mathrm{Beta}(1,1)\) prior and two failures give a \(\mathrm{Beta}(1,3)\) posterior. Both the posterior mean and the next success probability are \(1/4\). For two future successes, averaging \(\theta^2\) gives \(1\cdot2/(4\cdot5)=1/10\), not \((1/4)^2=1/16\).

## Related concepts

This lesson builds on Conjugate priors and applies them to Posterior predictive distributions.
