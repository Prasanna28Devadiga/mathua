# Eigenspaces and Algebraic Multiplicity

An eigenvalue tells us that some nonzero vector is only stretched by a matrix. The set of all such vectors, together with zero, is a subspace. Its size measures how much of the space the eigenvalue actually controls.

## The Eigenspace of an Eigenvalue

For an eigenvalue $\lambda$ of $A$, the eigenspace is

$$E_\lambda = \ker(A - \lambda I).$$

It contains the zero vector and every eigenvector for $\lambda$. Because it is a null space, it is a subspace. Solving $(A - \lambda I)x = 0$ gives a basis, and the number of free variables is its dimension.

## Geometric Multiplicity

The geometric multiplicity of $\lambda$ is $\dim E_\lambda$, equivalently $n - \operatorname{rank}(A - \lambda I)$. It is the number of independent eigenvectors available for that eigenvalue. It is always at least one when $\lambda$ is an eigenvalue.

## Algebraic versus Geometric Multiplicity

The algebraic multiplicity of $\lambda$ is the exponent of $(t-\lambda)$ in the characteristic polynomial. The geometric multiplicity can never exceed it.

An $n\times n$ matrix is diagonalisable over a field exactly when the dimensions of its eigenspaces over that field add up to $n$. Indeed, bases from distinct eigenspaces together form an independent set, so this sum counts the independent eigenvectors available for a basis.

Equivalently, the characteristic polynomial must **split** into linear factors over the field and each eigenvalue must have equal geometric and algebraic multiplicities. When the polynomial splits, the algebraic multiplicities sum to $n$, so any shortfall in a single eigenspace rules out an eigenbasis. A quarter turn in the real plane has characteristic polynomial $t^2+1$. There are no real eigenvalues to check, but there is no real eigenbasis either.

## Theorem (eigenspaces are null spaces)

For an eigenvalue $\lambda$, the set $E_\lambda=\{v:Av=\lambda v\}$ is the null space of $A-\lambda I$, hence a subspace. Its dimension, the geometric multiplicity, is at most the algebraic multiplicity of $\lambda$ in the characteristic polynomial.

## Proof

$E_\lambda=\ker(A-\lambda I)$ is a kernel, so it is closed under addition and scalar multiplication and contains 0. Extend a basis of $E_\lambda$ to a basis of the whole space. If $r=\dim E_\lambda$, the first $r$ columns of $A-\lambda I$ in this basis are zero. The first $r$ columns of $tI-A$ therefore each contain a factor $t-\lambda$, so $(t-\lambda)^r$ divides $\det(tI-A)$.

## Worked example

Find $E_2$ for $A=\begin{pmatrix}4&1\\2&3\end{pmatrix}$.

**Step 1.** $A-2I=\begin{pmatrix}2&1\\2&1\end{pmatrix}$, whose rows are identical so the rank is 1.

**Step 2.** The null space is $\{(x,y):2x+y=0\}=\mathrm{span}\{(1,-2)\}$.

**Step 3.** The nullity is $2-1=1$, matching the algebraic multiplicity of the simple root 2.

**Answer.** $E_2=\mathrm{span}\{(1,-2)\}$, dimension 1.

**Check.** $A(1,-2)=(4-2,\,2-6)=(2,-4)=2(1,-2)$, so the generator is genuinely an eigenvector and the space is closed under scaling.

### Common mistake

Reporting the algebraic multiplicity as the dimension of the eigenspace. For $A=\begin{pmatrix}2&1\\0&2\end{pmatrix}$ the characteristic polynomial is $(t-2)^2$ but $(A-2I)(x,y)=(y,0)$. Thus $E_2=\mathrm{span}\{(1,0)\}$ has dimension 1 and $A$ is not diagonalisable.

## Definition

An eigenvalue tells us that some nonzero vector is only stretched by a matrix.

## Related concepts

This lesson builds on Compute eigenvalues of a 2x2 matrix, The rank-nullity theorem and Kernel and image of a linear map and applies them to Eigenspaces and algebraic multiplicity.
