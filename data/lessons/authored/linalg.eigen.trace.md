# The trace as a sum of eigenvalues

This lesson develops The trace as a sum of eigenvalues in linear algebra. It brings together The trace, Why it is the sum and Using it and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## The trace

The trace of a square matrix is the sum of its diagonal entries. For a two-by-two matrix it is the sum of the two numbers on the main diagonal, and it takes one glance to compute.

Despite being so easy to read off, it carries information about the eigenvalues that is not visible on the diagonal.

## Why it is the sum

For an $n\times n$ real or complex matrix $A$, count all its eigenvalues over the complex numbers with algebraic multiplicity. In $\det(tI-A)$ the coefficient of $t^{n-1}$ is $-\mathrm{tr}\,A$. By Vieta's formula it is also $-\sum_i\lambda_i$. Comparing the two gives $\mathrm{tr}\,A=\sum_i\lambda_i$.

For a two-by-two matrix, $\det(tI-A)=t^2-(\mathrm{tr}\,A)t+\det A$. Expanding $(t-\lambda_1)(t-\lambda_2)$ gives $t^2-(\lambda_1+\lambda_2)t+\lambda_1\lambda_2$. Thus the trace gives the sum and the determinant gives the product. Knowing the trace and one eigenvalue determines the other by subtraction.

## Using it

The trace and the determinant together determine the eigenvalues of a two-by-two matrix, since they give their sum and their product. That is often enough to answer a question without computing a characteristic polynomial at all.

For larger matrices the pair is not sufficient in general. For example, the eigenvalues $0,1,3$ and $0,2,2$ both give trace 4 and determinant 0.

## Theorem (trace and determinant as elementary symmetric functions)

For a real or complex square matrix, the trace equals the sum of the complex eigenvalues and the determinant equals their product, counted with algebraic multiplicity.

## Proof

Write the characteristic polynomial as $\det(\lambda I-A)=\lambda^n-c_1\lambda^{n-1}+\cdots+(-1)^nc_n$. Expanding along the diagonal, the coefficient of $\lambda^{n-1}$ is $-\mathrm{tr}\,A$, and the constant term is $\det(-A)=(-1)^n\det A$. On the other hand the same polynomial equals $\prod(\lambda-\lambda_i)$, whose $\lambda^{n-1}$ coefficient is $-\sum\lambda_i$ and whose constant term is $(-1)^n\prod\lambda_i$. Comparing coefficients gives both identities.

A change of basis by an invertible matrix $P$ preserves both quantities because $\det(tI-P^{-1}AP)=\det(P^{-1}(tI-A)P)=\det(tI-A)$.

## Worked example

For $A=\begin{pmatrix}4&1\\2&3\end{pmatrix}$.

**Step 1.** $\mathrm{tr}\,A=7$ and $\det A=12-2=10$.

**Step 2.** The eigenvalues are 5 and 2.

**Step 3.** $5+2=7$ and $5\cdot2=10$.

**Answer.** Trace 7 is the eigenvalue sum; determinant 10 is the product.

**Check.** The characteristic polynomial $\lambda^2-7\lambda+10$ has the stated coefficients.

### Common mistake

Counting a repeated root only once. For $A=\begin{pmatrix}3&1\\0&3\end{pmatrix}$ the characteristic polynomial is $(t-3)^2$, so the trace is $3+3=6$ and the determinant is $3\cdot3=9$.

## Definition

The trace of a square matrix is the sum of its diagonal entries.

## Related concepts

This lesson builds on Compute eigenvalues of a 2x2 matrix and provides the foundation for Trace identities.
