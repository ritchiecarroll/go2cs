## <a id="some-constant-expressions-with-a-large-number-or-a-long-shift-do-not-build"></a>With go2cs 1.26.12.3 or earlier, some constant expressions with a number like `0xF0000000`, or with a long shift, do not build

**Symptom.** The C# code has a compile error at a constant expression that Go takes. A number from 2147483648 to 4294967295 beside a
`uint64` is the form met first:

```go
const low = 0x0F

var y uint64 = 0xF000000F

fmt.Println(y == 0xF0000000|low) // CS0019: Operator '|' cannot be applied to operands of type 'nint' and 'ulong'
```

These forms do it, as an argument, an assigned value, an operand and an element of a slice:

| Form | Example | Error |
|---|---|---|
| such a number in an unsigned constant, beside a name under <code>&#124;</code>, `&`, `^`, `&^`, or under `/`, `%` | <code>0xF0000000&#124;low</code> as a `uint64` | `CS0019`, `CS0034` |
| such a number in a signed constant of 32 bits or less | `100/0x80000000 + 7` as an `int32` | `CS1503`, `CS0266` |
| a step below zero beside such a number in an unsigned constant | `(5 - 0x80000003) + 0x80000004` | `CS0220` |
| a shift by the width of the type or more, of a bitwise expression, or of any expression in a type of your own | `(4096 &^ 1024) >> 9` as a `uint8` | `CS0315`, `CS0019` |
| a shift by 32 or more beside another step in an unsigned constant | `(31 >> 36) << 5` as a `uint64` | `CS0034`, `CS1503` |
| arithmetic in an 8- or 16-bit type on a shift by the width of the type or more, on a constant of your own type, or on a call | `(int16(7) >> 30) - 3` as an `int16`, `uint8(top) + 1` with `const top level = 5` | `CS0266` |
| a bitwise step on an expression that the type does not hold | `(big - 1) & 7` as a `uint32`, `big` being `1 << 40` | `CS0221` |

**Cause.** Go computes a constant as it is and gives the type to the result alone. The converted code kept the operators, and C# gives each
number and each step a type of its own.

**Fix.** Use a go2cs after 1.26.12.3. It gives the type to the number, `0xF0000000U`, or to the result, or writes the value where C# has no operator form.

**Workaround.** Give the whole constant a name and its type, `const both uint64 = 0xF0000000 | low`: its value is then written.
<!-- 2026-12-28 (P2), found by random constant expressions beside Go after J543. The first form with each operator, and one program for each other
     form, read with the published 1.26.12.2, linux/amd64; the named constant equals go1.26.12 with it for all of them. A comparison with the
     second form builds, an argument does not.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-literal-past-int32, with its guards. -->
