# Leontief Input-Output Models

An economy can be divided into sectors that consume one another's output. A Leontief model records those internal demands and asks how much each sector must produce to meet a final demand.

## Consumption and Technology Matrices

Let \(A\) be a nonnegative technology matrix. Its entry \(a_{ij}\) is the amount of sector \(i\)'s output needed to produce one unit of sector \(j\)'s output. Each column therefore describes the inputs consumed by one sector.

For a two-sector economy the matrix has four entries: \(a_{11}\), \(a_{12}\), \(a_{21}\) and \(a_{22}\). The first column lists what sector 1 consumes, and the second column lists what sector 2 consumes.

If each sector produces one unit, the sum of row \(i\) is the amount of sector \(i\)'s unit used internally. For production levels \(x_j\), the amount used is \(\sum_j a_{ij}x_j\), not generally the row sum. For example, a first row of \((0.2,0.3)\) uses \(0.5\) units when both sectors produce one unit but \(0.8\) units when the second produces two.

## Solving (I - A)x = d

Let \(x\) be total production and \(d\) the final demand. Internal consumption is \(Ax\), so the balance equation is

\(x = Ax + d\).

Rearranging gives

\((I-A)x = d\).

When \(I-A\) is invertible, the production plan is

\(x = (I-A)^{-1}d\).

For a one-sector economy with technology coefficient \(a\ne1\), this reduces to \(x=d/(1-a)\). A sector that consumes half of its own output must produce twice the final demand.

## Productive Economies and the Inverse

The matrix \(I-A\) is invertible when its determinant is nonzero. For a two-sector model,

\(\det(I-A)=(1-a_{11})(1-a_{22})-a_{12}a_{21}\).

An economy is **productive** if every nonnegative final demand can be met with nonnegative production. A positive determinant alone is not enough. In two sectors, \(A=2I\) gives \(\det(I-A)=1\) but \((I-A)^{-1}=-I\), so \(x=-d\).

For \(A\ge0\) the test is \(\rho(A)<1\), where the spectral radius \(\rho(A)\) is the largest absolute value of an eigenvalue. One sufficient condition is that every row sum is below 1, since the largest row sum bounds \(\rho(A)\) from above. The same bound holds for column sums by applying it to the transpose.

The inverse \((I-A)^{-1}\) is the total requirements matrix. Its entries show how much extra output each sector must generate, directly and indirectly, for one additional unit of final demand. Leontief models therefore turn a system of balance equations into a practical planning tool.

## Theorem (a productive input-output economy has a unique solution)

For a nonnegative input matrix $A$ with spectral radius $\rho(A)<1$, the system $x=Ax+d$ has the unique solution $x=(I-A)^{-1}d=\sum_{k\ge0}A^kd$ for every demand $d\ge0$, and $(I-A)^{-1}\ge0$.

## Proof

If $\rho(A)<1$, then $A^k$ tends to zero and the Neumann series converges since $\|A^k\|^{1/k}\to\rho(A)<1$. The identity $(I-A)(I+A+\cdots+A^m)=I-A^{m+1}$ gives $(I-A)^{-1}=\sum_{k\ge0}A^k$ in the limit. Each term is nonnegative, so the unique solution $x=d+Ad+A^2d+\cdots$ is nonnegative.

Conversely, suppose the economy is productive. Set each final demand to 1. The resulting production satisfies $x_i=(Ax)_i+1>0$. For an eigenvector $v$ with eigenvalue $\lambda$, choose $i$ maximising $|v_i|/x_i$. Then $|\lambda||v_i|\le\sum_j a_{ij}|v_j|\le (Ax)_i|v_i|/x_i<|v_i|$, so $|\lambda|<1$.

## Worked example

Take $A=\begin{pmatrix}0.2&0.3\\0.1&0.2\end{pmatrix}$ and $d=(10,5)$.

**Step 1.** $I-A=\begin{pmatrix}0.8&-0.3\\-0.1&0.8\end{pmatrix}$ with determinant $0.64-0.03=0.61$.

**Step 2.** $(I-A)^{-1}=\frac1{0.61}\begin{pmatrix}0.8&0.3\\0.1&0.8\end{pmatrix}$.

**Step 3.** $x=\frac1{0.61}(8+1.5,\ 1+4)=\frac1{0.61}(9.5,5)=\frac1{61}(950,500)$.

**Answer.** $x\approx(15.574,8.197)$.

**Check.** Using the exact production levels gives $Ax=\frac1{61}(340,195)$, so $x-Ax=\frac1{61}(610,305)=(10,5)=d$.

### Common mistake

Using $x=d+Ad$ and stopping there, which counts only the first round of indirect demand; the geometric series is the whole answer.

## Definition

Its entry \(a_{ij}\) is the amount of sector \(i\)'s output needed to produce one unit of sector \(j\)'s output.

## Related concepts

This lesson builds on Homogeneous linear systems and The inverse of a two-by-two matrix and applies them to Leontief input-output models.
