# Cholesky decomposition

The Cholesky decomposition of a real symmetric positive-definite matrix $A$ is $A=LL^{\mathsf T}$. The factor $L$ is lower triangular with positive diagonal. Think of each entry of $A$ as the dot product of two rows of $L$. That is why the second factor is the transpose of $L$, not $L$ itself. In general $L^2\ne A$.

## The Cholesky factor

For a real symmetric positive-definite $2\times 2$ matrix, the Cholesky factor is $L=\begin{pmatrix}p&0\\q&r\end{pmatrix}$ with positive diagonal entries $p$ and $r$. Multiplying gives $A=LL^{\mathsf T}=\begin{pmatrix}p^2&pq\\pq&q^2+r^2\end{pmatrix}$.

## Reading the factor

The diagonal entries of L are positive. The first diagonal entry is the square root of the (1,1) entry of A. The lower entry is the (2,1) entry divided by the first diagonal entry.

## Determinant

The determinant of A is the square of the determinant of L. For the 2x2 factor this is p squared times r squared. The determinant is positive because A is positive definite.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (Cholesky exists exactly for positive definite matrices)

A real symmetric $A$ is positive definite if and only if it factors uniquely as $A=LL^{\mathsf T}$ with $L$ lower triangular and positive diagonal.

## Proof

If $A=LL^{\mathsf T}$ with $L$ invertible then $x^{\mathsf T}Ax=\|L^{\mathsf T}x\|^2>0$ for $x\neq0$, so $A$ is positive definite. Conversely, for positive definite $A$ the leading principal minors are positive (they are determinants of positive definite blocks), so pivoting is unnecessary and Gaussian elimination gives $A=LDL^{\mathsf T}$ with positive $D$; setting $\tilde L=L\sqrt D$ produces $A=\tilde L\tilde L^{\mathsf T}$. Uniqueness follows by matching entries from the top-left corner down, since each diagonal entry is forced to be the positive square root.

## Worked example

Factor $A=\begin{pmatrix}4&2\\2&5\end{pmatrix}$.

**Step 1.** $l_{11}=\sqrt4=2$.

**Step 2.** $l_{21}=a_{21}/l_{11}=2/2=1$.

**Step 3.** $l_{22}=\sqrt{a_{22}-l_{21}^2}=\sqrt{5-1}=2$.

**Answer.** $L=\begin{pmatrix}2&0\\1&2\end{pmatrix}$.

**Check.** $LL^{\mathsf T}=\begin{pmatrix}4&2\\2&1+4\end{pmatrix}=\begin{pmatrix}4&2\\2&5\end{pmatrix}$ and $\det A=4\cdot5-2^2=16=(2\cdot2)^2$.

### Common mistake

Taking a negative square root, so $L$ has a negative diagonal. The convention is positive diagonal, which is what makes the factorisation unique. For $A=\begin{pmatrix}1&0\\0&-1\end{pmatrix}$ the problem is different: $r^2=-1$ has no real solution. This matrix is symmetric but not positive definite.

## Definition

The Cholesky factor of a real symmetric positive-definite matrix $A$ is the unique lower triangular matrix $L$ with positive diagonal such that $A=LL^{\mathsf T}$.

## Related concepts

This lesson builds on Quadratic forms and definiteness and applies them to Cholesky decomposition.
