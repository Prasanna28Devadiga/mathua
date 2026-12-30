# Complex Eigenvalues

This lesson develops Complex eigenvalues in linear algebra. It brings together A quarter turn has no real eigenvector, Complex conjugate pairs and Trace and determinant and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## A quarter turn has no real eigenvector

A quarter turn sends each nonzero vector in the plane to a perpendicular vector, so no real eigenvector exists. The matrix $\begin{pmatrix}0&-1\\1&0\end{pmatrix}$ has characteristic equation $\lambda^2+1=0$ and eigenvalues $\pm i$. A half turn is different: it sends every vector to its negative.

This section develops the idea and connects it to the surrounding linear algebra.

- Write the matrix of a quarter turn
- Solve the characteristic equation
- Interpret the missing real solution

## Complex conjugate pairs

For a real matrix the nonreal eigenvalues occur in conjugate pairs. If $p+qi$ has eigenvector $v$, then $p-qi$ has eigenvector $\bar v$. For example, $\begin{pmatrix}1&-2\\2&1\end{pmatrix}$ sends $(1,-i)$ to $(1+2i,2-i)=(1+2i)(1,-i)$. Its other eigenvalue is $1-2i$.

This section develops the idea and connects it to the surrounding linear algebra.

- Recognise conjugate eigenvalues of a real matrix
- Add and multiply a conjugate pair
- Read the trace and determinant of a two-by-two matrix from the pair

## Trace and determinant

For a real $2\times 2$ matrix $A$ with eigenvalues $p\pm qi$, the characteristic polynomial is

$$\det(tI-A)=t^2-(\mathrm{tr}\,A)t+\det A=(t-p-qi)(t-p+qi)=t^2-2pt+p^2+q^2.$$

Comparing coefficients gives $\mathrm{tr}\,A=2p$ and $\det A=p^2+q^2$. In higher dimensions, sum or multiply **all** eigenvalues with algebraic multiplicity. For example, the eigenvalues $1+2i$, $1-2i$ and $3$ give trace $2+3=5$ and determinant $5\cdot3=15$.

This section develops the idea and connects it to the surrounding linear algebra.

- Use trace as the sum of eigenvalues
- Use determinant as the product of eigenvalues
- Recover a complex pair from the trace and determinant of a two-by-two matrix

## Theorem (complex eigenvalues come in conjugate pairs for real matrices)

If $A$ is real and $Av=\lambda v$ with $v\ne0$ and $\lambda\notin\mathbb R$, then $A\bar v=\bar\lambda\bar v$. The real and imaginary parts of $v$ span a real invariant plane. In a suitable basis of this plane, the matrix of the restriction is a rotation times a scaling.

## Proof

Conjugating $Av=\lambda v$ and using that $A$ is real gives $A\bar v=\bar\lambda\bar v$. Write $\lambda=a+bi$ and $v=u-iw$ with $u,w$ real. They are independent: otherwise $v$ would be a complex multiple of a real eigenvector for a nonreal eigenvalue. Comparing real and imaginary parts gives $Au=au+bw$ and $Aw=-bu+aw$. In the basis $(u,w)$ the restriction is $\begin{pmatrix}a&-b\\b&a\end{pmatrix}$.

## Worked example

$A=\begin{pmatrix}0&-1\\1&0\end{pmatrix}$.

**Step 1.** Characteristic polynomial $\lambda^2+1=0$, eigenvalues $\pm i$.

**Step 2.** For $\lambda=i$: $A-iI=\begin{pmatrix}-i&-1\\1&-i\end{pmatrix}$ kills $(1,-i)$.

**Step 3.** The matrix rotates the plane by $90^\circ$, consistent with eigenvalues on the unit circle and trace 0, determinant 1.

**Answer.** Eigenvalues $\pm i$ with eigenvectors $(1,\mp i)$.

**Check.** $\mathrm{tr}\,A=0= i+(-i)$ and $\det A=1=i\cdot(-i)$.

### Common mistake

Expecting a real eigenvector for a quarter turn, or forgetting that a real matrix cannot have a single non-real eigenvalue without its conjugate.

## Definition

A nonreal eigenvalue has the form $p+qi$ with $p,q$ real and $q\ne0$. For a real matrix its conjugate $p-qi$ is also an eigenvalue.

## Related concepts

This lesson builds on Compute eigenvalues of a 2x2 matrix and Quadratic equations with complex solutions and applies them to Complex eigenvalues.
