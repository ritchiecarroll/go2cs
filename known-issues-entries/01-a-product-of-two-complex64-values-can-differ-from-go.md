## <a id="a-product-of-two-complex64-values-can-differ-from-go"></a>With go2cs 1.26.12.3 or earlier, a product of two `complex64` values can differ from Go

**Symptom.** `a * b` and `a *= b` of two `complex64` values can give another result than in Go, and nothing reports it. Usually it is the last
digits of a part. Where the two products inside a part nearly cancel, that part can be wrong altogether, and where they pass the largest
`float32` it can be `NaN`:

```go
c, d := complex64(complex(1e30, 1e30)), complex64(complex(1e10, 1e10))
fmt.Println(c * d) // Go prints (0+Infi); the converted program printed (NaN+Infi)
```

A sum, a difference and a quotient are right, and so is every operation on `complex128`.

**Cause.** Go computes the product in `float64` and rounds each part once. Converted code computed it in `float32`.

**Fix.** Use the go.* packages after 1.26.12.3.

**Workaround.** `complex64(complex128(a) * complex128(b))` gives Go's result on every release.
<!-- 2026-12-29 (P2, claude/p2-complex64-product), found by running the operators of every float and complex type on random values beside
     go1.26.12: of 40,000 products of each kind only those of complex64 differed. Both the example and the workaround were run with the
     published 1.26.12.2.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-complex64-product, with its guards; J582. -->
