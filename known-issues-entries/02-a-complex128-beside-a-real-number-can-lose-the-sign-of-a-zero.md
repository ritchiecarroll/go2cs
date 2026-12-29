## <a id="a-complex128-beside-a-real-number-can-lose-the-sign-of-a-zero"></a>With go2cs 1.26.12.3 or earlier, `complex128` arithmetic with a real number can give a zero of the other sign

**Symptom.** Where a `complex128` value is multiplied by a number that is written there without an imaginary part, is added to one, or is
subtracted from one, a zero in the result can have the other sign than in Go. Beside an infinity, a part that is `NaN` in Go can be a number.
Nothing reports it:

```go
z := complex(2.5, 0)
fmt.Println(z * -3, 3 - z) // Go prints (-7.5+0i) (0.5+0i); the converted program printed (-7.5-0i) (0.5-0i)
```

Every other digit is the same. A difference with the number on the right, a quotient, a named constant, `complex64` and a defined complex type
are right.

**Cause.** The number was written as a `double`, and .NET's operators over a complex value and a `double` leave out the number's imaginary
part, which is zero. In Go that zero takes part.

**Fix.** Convert again with a go2cs after 1.26.12.3.

**Workaround.** Write the number's type: `z * complex128(-3)`, `complex128(3) - z`. A named constant does it too.
<!-- 2026-12-29 (P2, claude/p2-complex128-real-constant), found by comparing random generated functions with go1.26.12. The example and
     both workarounds were run with the published 1.26.12.2.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-complex128-real-constant, with its guards; J582. -->
