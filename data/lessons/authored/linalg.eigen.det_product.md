# The determinant as a product of eigenvalues

This lesson develops The determinant as a product of eigenvalues in linear algebra. It brings together The determinant, Why it is the product and Both invariants together and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## The determinant

For a real $n\times n$ matrix $A$, the determinant measures the scale factor for signed $n$-dimensional volume (signed area when $n=2$).

An eigenvalue $\lambda$ satisfies $Av=\lambda v$ for a nonzero vector $v$, called an eigenvector. The determinant is the product of the eigenvalues over the complex numbers, each counted with its algebraic multiplicity. The determinant and trace are two examples of quantities unchanged by a change of basis, not the only ones.

## Why it is the product

Use the degree-$n$ characteristic polynomial $p(t)=\det(tI-A)$. Factoring over the complex numbers gives $p(t)=\prod_{i=1}^n(t-\lambda_i)$. Its constant term is both $\det(-A)=(-1)^n\det A$ and $(-1)^n\prod_i\lambda_i$. The signs cancel. With the other convention, $\det(A-tI)=(-1)^np(t)$, the constant term is $\det A$ directly.

For a triangular matrix the entries on the diagonal are the eigenvalues, so the product is immediate: the determinant is the product of the diagonal entries.

## Both invariants together

For a two-by-two matrix, the eigenvalues are the two complex roots of $t^2-(\mathrm{tr}\,A)t+\det A$, counted with multiplicity. For example, $A=\begin{pmatrix}2&1\\0&3\end{pmatrix}$ has trace 5 and determinant 6, so the polynomial is $t^2-5t+6=(t-2)(t-3)$. A quarter turn has trace 0 and determinant 1, giving roots $\pm i$ rather than real eigenvalues.

Given one eigenvalue, subtract it from the trace to find the other. If the known eigenvalue $\lambda_1$ is nonzero, you can also divide: $\lambda_2=\det A/\lambda_1$. If $\lambda_1=0$, the determinant is zero whatever the other eigenvalue is.

A determinant of zero says one eigenvalue is zero, which means the matrix collapses a direction, which is the same fact as it having no inverse.

## Theorem (determinant as the product of eigenvalues)

For an $n\times n$ real or complex matrix $A$, let $\lambda_1,\ldots,\lambda_n$ be its complex eigenvalues counted with algebraic multiplicity. Then $\det A=\prod_i\lambda_i$ and $\det(A^k)=\prod_i\lambda_i^k$ for every positive integer $k$. In particular a matrix is singular exactly when 0 is an eigenvalue.

## Proof

The constant term of $\det(\lambda I-A)$ is $\det(-A)=(-1)^n\det A$ and also $(-1)^n\prod\lambda_i$. Dividing by $(-1)^n$ gives the product formula. Multiplicativity of the determinant gives $\det(A^k)=(\det A)^k=\prod_i\lambda_i^k$.

## Worked example

For the upper triangular matrix $A=\begin{pmatrix}1&2&3\\0&2&4\\0&0&3\end{pmatrix}$.

**Step 1.** A triangular matrix has its eigenvalues on the diagonal: 1,2,3.

**Step 2.** $\det A=1\cdot2\cdot3=6$ by the same triangularity.

**Step 3.** $\det(A^2)=6^2=36$ and the eigenvalues of $A^2$ are 1,4,9, whose product is 36.

**Answer.** $\det A=6=\prod\lambda_i$.

**Check.** Cofactor expansion along row 1 confirms $1(6)-2(0)+3(0)=6$.

### Common mistake

Multiplying only the distinct eigenvalues, or expecting the determinant of a sum to be the sum of determinants.

## Definition

For a real square matrix, the determinant is the factor by which it scales signed volume in its dimension. In two dimensions this is signed area.

## Related concepts

This lesson builds on Compute eigenvalues of a 2x2 matrix and Determinant of a 2x2 matrix and applies them to The determinant as a product of eigenvalues.
