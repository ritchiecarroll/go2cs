## <a id="a-typed-float-constant-that-is-zero-can-be-minus-zero"></a>With go2cs 1.26.12.3 or earlier, a typed float constant that is zero in Go can be minus zero

**Symptom.** Go's constants have no negative zero. A constant that is zero has a minus sign in C# in two cases, and nothing reports it: a
typed constant is multiplied or divided and one of the two operands is negative, or a negative constant is so small that its type rounds it
to zero:

```go
const tiny = -1e-60
fmt.Println(float32(0)*-1.5, float32(tiny)) // Go prints 0 0; the converted program printed -0 -0
```

`float64(0) / -2` and `var f float32 = tiny` are the same. The sign shows where the number is printed, in `math.Signbit`, and in a division
by it: `1/f` is `-Inf` in place of `+Inf`.

**Cause.** The C# calculates such a constant when the program runs, and a calculation at run time keeps the sign of a zero.

**Fix.** Convert again with a go2cs after 1.26.12.3.

**Workaround.** Write `0` for the constant, or name it with its type: `const g float32 = tiny`.
<!-- 2026-12-29 (P2, claude/p2-constant-zero-sign), found by comparing random generated constant expressions with go1.26.12. The example,
     1/f and the workaround were run with the published 1.26.12.2.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-constant-zero-sign, with its guards; J583. -->
