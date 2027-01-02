# Constant Values

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#constant-values)
Go constants hold arbitrary-precision literals with expression support, and assignment of a constant to a variable happens at compile time. The converter preserves the constant value (and, in a comment, the original expression). A *typed* Go constant is emitted with its concrete C# type, e.g.:

<!-- illustration: not converter output -->
```csharp
public const nint MaxRetries = 3;
```

An *untyped* Go constant is emitted using a golib "untyped" wrapper type — `UntypedInt`, `UntypedFloat`, or `UntypedComplex` — so it can hold a value that does not fit a single primitive and can implicitly adapt to whatever numeric type its use site requires (mirroring how an untyped Go constant takes its type from context). A converted struct is not a legal C# constant type, so the declaration is a get-only **property** rather than a field (see the next subsection for why):

<!-- illustration: adapted, owed a real excerpt -->
```csharp
internal static UntypedInt win => 100;
public static UntypedInt N => /* 11 + 1 */ 12;
```

## A constant C# cannot declare `const` is a get-only PROPERTY, not a `static readonly` field

A Go constant has **no initialization**: it is a compile-time value usable from anywhere in the
package regardless of declaration order. Whenever C# *can* say `const` (a primitive-typed const) that
property is preserved for free. It cannot for the wrapper types above, nor for a named type, a
`uintptr`, or a complex — and a `static readonly` **field** reintroduces exactly the initialization
Go does not have. C# runs static field initializers in class-**textual** order (across a partial
class, in `<Compile>`-item order), so a package-level variable declared *ahead* of the constant read
it as the type's DEFAULT — silently, with no diagnostic:

```go
var fixedHuffmanDecoder huffmanDecoder    // compress/flate/inflate.go — declared FIRST
...
const huffmanNumChunks = 1 << huffmanChunkBits   // …the const it transitively needs comes LATER
type huffmanDecoder struct { chunks [huffmanNumChunks]uint32 }
```

As a field, `huffmanNumChunks` was still `0` when that variable's `new huffmanDecoder()` ran its
`chunks = new(huffmanNumChunks)` field initializer, so the decode table was allocated at length **0**
where Go says 512: `init` filled nothing (its `for off < len(h.chunks)` loop never ran) and every
later `chunks[i]` read panicked with `index out of range [281] with length 0`. The same trap zeroed
`maxNumLit` for `fixedLiteralEncoding`'s initializer *across files*, emptying the fixed Huffman code
table. Both are silent-correctness defects that compiled clean, and both took down every dependent
package (`compress/gzip`, `compress/zlib`).

A get-only property carries no initialization at all, so declaration order cannot be observed and the
JIT folds the literal at each use — Go's semantics exactly:

<!-- illustration: not converter output -->
```csharp
internal static UntypedInt huffmanNumChunks => /* 1 << huffmanChunkBits */ 512;
public static ΔKind Uintptr => 12;                        // named-type const
public static uintptr MaxUintptr => /* ^uintptr(0) */ unchecked((uintptr)18446744073709551615);
```

**RESIDUE — the two ALLOCATING const forms stay `static readonly` fields**: `@string` (whose `u8`
literal the string-literal arc deliberately hoists to a single allocation) and `GoBigConst` (a
`BigInteger.Parse`). A property would rebuild their value on every read. Neither can serve as an
array length, so neither reproduces the failure class above — but a package-level variable
initializer that reads one *before* its declaration point still would, so the residue is handed to
the [initialization-order pass](variable-initialization-order.md#a-constant-emitted-as-an-initialized-field-is-an-initialization-dependency-too),
which draws a relocation edge for exactly these two forms and nothing else.

The two rules divide the problem cleanly and neither is redundant: the property form takes every
numeric, named-numeric, `uintptr`, complex and untyped constant *out* of the ordering problem, and
the relocation edge orders the string/`GoBigConst` residue that has to stay in it. Guarded together
by the `PackageVarInitOrder` behavioral test (cross-file constants consumed by earlier-declared
vars — directly, through a struct's fixed-array field initializer, and through a constant-folded
initializer over a named-string const).

**Wrapper conversions are VALUE conversions in every direction.** `UntypedInt` stores its payload as
`int64` bits (so a `ulong`-range literal like `9223372036854775808` round-trips through the same 8 bytes),
and its float/complex operators originally *bit-reinterpreted* that payload — `var fl float64 = m` (m an
untyped `3`) produced `1.5e-323`, the denormal double whose bit pattern is 3, instead of `3`. The
float32/float64/complex64/complex128 operators now convert by **value**, like every integer-direction
operator always did. Because the payload can be unsigned-flavored (a beyond-int64 `ulong` literal such as
`1 << 63` uses the `uint64` constructor — bits identical to a signed `-9223372036854775808`), the wrapper
carries a payload-kind discriminator so a float conversion keeps the uint64 magnitude and `ToString()`
prints it unsigned. (Guarded by the `UntypedIntFloatContexts` behavioral test — one local const used in
both int and float contexts, the `1<<63` unsigned payload, complex contexts via `real`/`imag`, and a
negative payload, values verified vs Go.)

**COMPARISON is a value comparison too, across payload kinds.** The `(payload, unsigned-flavour)` pair
denotes a mathematical integer, and `<`/`<=`/`>`/`>=`/equality must order over that VALUE — but they
compared the raw `int64` bits, so a `uint64` at or above 2^63 (which reads as a NEGATIVE `int64`)
answered `u < someSmallConst` **TRUE**. That is a silent wrong answer for the whole
`if fastSmalls && i < nSmalls` idiom the standard library uses: `strconv.FormatUint(9223372036854775808, 10)`
took the small-integer fast path, `small()` truncated the negative index, and the result was `"0"`
(`TestUitoa`); the varlen sibling threw on the truncated slice bound (`TestFormatUintVarlen`). The
operators now route through one `Compare` helper: same flavour compares at that flavour, and mixed
flavours put a NEGATIVE signed payload below every unsigned payload (otherwise both are non-negative
and the unsigned reading of each is exact). Only a payload at or above 2^63 changes answer — every
signed-only or in-`int64`-range comparison is bit-for-bit what it was. (Guarded by the
`BigUntypedConstComparison` behavioral test's wrapper arm — `0`/`999`/`1000`/`1001`/`1<<62`/`1<<63`/
`1<<64-1` against a wrapper const across all six relations, the signed counter-cases, and the inlined
`FormatUint` fast-path predicate, output-compared vs Go; the test FAILS `[Output]` without the fix.)

**ARITHMETIC is over the value too.** Every `UntypedInt` operator (`+`, `-`, unary `+` and `-`, `*`, `/`, `%`, `<<`,
`>>`, `&`, `|`, `^` and the complement `~`) computes the mathematical integer the pair denotes, the bitwise ones on its
two's complement, and stores the result signed where it fits `int64` and unsigned where it fits only `uint64`. With no
bitwise operator of its own, C# bound `(UntypedInt)(m | 1)` to the `int` operator through the implicit 32-bit
conversion, so `m|1 > half` read false and `x + (m&^0xff)>>56` added 0 where Go adds 198. Computing on the signed payload instead gave a silent wrong answer wherever the
converter leaves such an expression to run, which is a type-parameter operand whose value fits `int32` and a
constant comparison: with `const m = 0xc6a4a7935bd1e995`, `x * (m >> 62)` multiplied by -1 where Go multiplies by
3, `m % 1000` read -123 where Go reads 493, `m-1 > 0` was false, and a sum, product or left shift past `MaxInt64`
wrapped negative. A result that fits neither 64-bit range keeps its low 64 bits. (Guarded by the
`UntypedIntUnsignedArithmetic` behavioral test, output-compared vs Go, and `UntypedIntUnsignedArithmeticTests` in
GolibTests, one case per operator with signed controls.)

**A constant with a bit operation in it takes the type beside it.** go/types gives `-(3 &^ 1)` in `-(3 &^ 1) + n` the type of `n`
and leaves the `3 &^ 1` inside it untyped, so that is an `UntypedInt`, and so was the whole sum: `%T`, a type switch, an interface
and a generic function saw golib's type. Such an operand is cast as one with a named constant is, `(int64)(-((UntypedInt)(3 &
~1))) + n` (`holdsUntypedBitOperation`, convBinaryExpr.go). A constant alone that is a rune, `-(3 | 1) + 'c'`, still has
the wrapper's type in a `:=`. (Guarded by `UntypedIntUnsignedArithmetic`, `bitconstants.go`, and
`TestAConstantWithABitOperationTakesTheTypeBesideIt`.)

<!-- 2026-12-01, i9 (claude/i9-untypedint-unsigned; P3's FOUND 20261201T1802Z, COORD 180254Z). With master's
     UntypedInt.cs the behavioral row differs from Go on four of five lines (-1 -123 0; -2 -122.5 1; false false false;
     false false false true) and the GolibTests class fails 6 of 7 (the signed control passes).
     The bitwise half (P3's F1, COORD 20261201T221739Z): without &, |, ^ and ~ the row's last line reads
     `false false false 477 0` where Go reads `true true true 493 198`, and the unsigned bitwise test fails. -->


**The wrapper carries 64-bit shift operators so a still-wrapped untyped shift keeps Go's width.** `UntypedInt` defines `<<` and `>>` (an `int` count) returning `UntypedInt`, shifting the constant's value (see the arithmetic paragraph above). Without them, a wrapper-typed constant shift bound through the implicit `UntypedInt → int` conversion — a 32-bit `int` shift, which both masks the count to its low 5 bits and truncates the payload to 32 bits — where Go evaluates the constant exactly. `math.Frexp`'s `x |= uint64((-1 + bias) << shift)` is one: `bias` (1023) and `shift` (`64 - 11 - 1`, 52) are both package-level untyped constants, so the whole shift is a constant expression, which the converter emits as written. With a 32-bit shift it computed `1022 << (52 & 31)` = `1022 << 20` instead of `1022 << 52`, scrambling the exponent field of the assembled `float64`; through the wrapper's operator it is Go's value:
<!-- source: src/core/math/frexp.cs:41 -->
```csharp
    x |= (uint64)(((-1 + bias) << (int)(shift)));
```
<!-- 2026-12-02, i9 (COORD 20261202T024924Z): this narrative called `shift` "a runtime int"; it is math's constant
     src/core/math/bits.cs:13 `internal static UntypedInt shift => /* 64 - 11 - 1 */ 52;`, which is why the
     variable-count rule below does not reach it. -->

**A compound constant shifted by a non-constant count is cast to the type of its context and shifted through the guard.** Go shifts such an operand at the type its context gives the shift (`int` unless the context says otherwise) and wraps there, and the wrapper cannot see that type: its exact shift answers `(bias+1)<<s < 0` false where Go answers true when the result reaches bit 63, and an interface box held the wrapper rather than an `int`. So the operand is cast to the shift's type, as a bare constant operand always was, and takes the width guard a typed operand takes (a count of 64 or more is 0):
<!-- source: src/tests/Behavioral/UntypedIntWideShift/main.cs.target:14 -->
```csharp
    fmt.Println((uint64)(((uint64)(bias - 1)).Lsh((int64)(s[0]))));
```
The wrapper's own `<<` and `>>` are left to constant expressions the converter emits as written (`half<<1 > half`), where the exact value is Go's. A bare-identifier operand (`bias << n`) is cast to the shift's type at the use site, as before. The same cast covers a computed operand of literals alone, which C# would otherwise compute as a 32-bit `int` and shift with its count masked to 5 bits (`(4 - 1) << s` is `((nint)(4 - 1)).Lsh((int64)(s))`), and an operand Go binds as tightly as the shift is parenthesized first (`(nint)(2 * bias)`). A conversion of a named constant (`uint64(bias) << wide`) renders as a typed cast and takes the count guard like any typed operand, `((uint64)bias).Lsh((int64)(wide))`. A named result type (`var c U32 = (bias + 1) << s`) is not this rule's: it shifts through the named type's own route. (Guarded by the `UntypedIntWideShift` behavioral test — package-level `UntypedInt` consts `bias`/`bits`, the compound `bias - 1` left-shifted and `bits - 1` right-shifted by runtime counts 52/40/33 (all > 31, so a 32-bit narrowing would mask them), values verified vs Go — and by `UntypedIntUnsignedArithmetic`'s shift lines: the same shift against an `int64` and a `uint64`, as a bare `int`, by a count of 64, and boxed in an interface; `2 * bias` with no parentheses of its own; literals alone, unbounded and bounded; and a conversion by a count past the width.)
<!-- 2026-12-01, i9 (claude/i9-untypedint-unsigned, P3's SHOULD-FIX 1 on 8b69edf9a8, option (a)). With the converter
     before this change UntypedIntUnsignedArithmetic's shift lines read `false true true {0 false} {2147483648 false}`
     and `false` where Go reads `true false true 0 2147483648` and `true`: the exact wrapper shift, and Println of the
     wrapper struct. untypedConstCompoundShiftOperand (convBinaryExpr.go) admits the shift to the retype and the guard. -->


**Float constant values are emitted exactly.** The emitted value of a float-kind constant declaration is never `go/constant`'s `Value.String()` — that is a *shortened* human-readable form (~6 significant digits), and using it silently truncated the **compiled** value while the exact literal survived only in the `/* … */` comment (math `cbrt`'s `C = /* 5.42857142857142815906e-01 */ 0.542857`). The emission prefers the Go **source literal verbatim** when it is also valid C# syntax — decimal floats including exponents and `_` digit separators overlap C# exactly, and a unary-minus form (`-7.05306122448979611050e-01`) carries its sign — which also elides the now-redundant original-expression comment (the emitted value *is* the original). When no single valid literal exists — a folded constant expression (`19.0 / 35.0`), or a Go-only literal form (hex float `0x1p-2`, trailing-dot `5.`) — the value emits as the **shortest round-trip** form (`strconv.FormatFloat 'g'/-1`) of the constant converted at the declaration's width (bitSize 32 for a `float32`-typed const, so the `f`-suffixed single parses with the same one rounding Go applies; 64 otherwise):

```go
const (
    C              = 5.42857142857142815906e-01 // 19/35 = 0x3FE15F15F15F15F1
    D              = -7.05306122448979611050e-01
    folded         = 19.0 / 35.0
)
```
<!-- illustration: not converter output -->
```csharp
internal static UntypedFloat C => 5.42857142857142815906e-01;
internal static UntypedFloat D => -7.05306122448979611050e-01;
internal static UntypedFloat folded => /* 19.0 / 35.0 */ 0.5428571428571428;
```

A value past `float64` has no declaration in the C# ([below](#a-constant-past-float64-is-a-comment)). (Guarded by the `UntypedConstDefine` behavioral test — package-level and function-local high-precision consts printed and compared against Go, which fails with the truncated `0.542857` emission; `SortArrayType` additionally locks the verbatim forms `1.0f`/`3.14e100`.)

**A FUNCTION-BODY float const referencing a named untyped-float const folds the same way.**<!-- 2026-07-18 --> The exact-emission above is a *declaration* rule; the identical double-rounding hazard exists for a compile-time float constant computed in a FUNCTION body that references a named untyped-float const (`math.Pi`, `math.Ln10` — each emitted as a golib `UntypedFloat` wrapper already rounded to float64). Left as runtime C# arithmetic, `float64(100000 * Pi)` becomes `(float64)(100000D * Pi)` and rounds a SECOND time — 314159.2653589793, a ULP below Go's single arbitrary-precision fold 314159.26535897935 (`math`'s `TestLargeCos` was fed a −1-ULP argument; the trig algorithm itself is bit-exact), and `1 / Ln10` in `Log(x) * (1/Ln10)` the same. `foldedNamedFloatConstLiteral` emits the Go-folded value as a `/* <expr> */ <literal>` at the RESOLVED float width, at two sites: a `float64(…)`/`float32(…)` type CONVERSION (`convCallExpr`, restricted to a *basic* float target so a named float type keeps its generated wrapper path) and a computed-const OPERAND being cast to a concrete float in a binary expression (`convBinaryExprCore`, reusing the sibling's resolved type). The width is honored exactly — a float32 target rounds the exact constant STRAIGHT to float32 (`exactFloatText`'s `constant.Float32Val`), never through a float64 intermediate, which would double-round *differently* than Go's single round-to-float32. Gated to a COMPUTED float const that references a named untyped const: a bare named-const reference already renders as a single-rounded wrapper, and a pure-literal float const (`1.5 * 2.0`, no named ref) is the next rule's case. `math`'s `TestLargeCos/Sin/Tan/Sincos` and `TestLog10` depend on it, through folding sites across the sin/tan/atan/erf/jN/lgamma/pow families; the emission is a no-op on the behavioral corpus (nothing there exercises the pattern). (Guarded by the `NamedConstFloatFold` behavioral test — a `float64(100000*myPi)` conversion, its float32 counterpart, and a `1/myLn10` typed-float64 operand, output-compared vs Go.)

**A literal-only float const folds only where C#'s steps would land off Go's value.**<!-- 2026-10-04 --> A float constant built only from literals (`1 - .999`, `0.1 + 0.2`) keeps its operator form (`1D - .999D`), which C# evaluates one operation at a time, rounding after each. That agrees with Go's exact-then-rounded value for most expressions (`1.5 * 2.0`), but not when a decimal with no exact binary form makes a step round differently: `1 - .999` is 0.001 in Go and 0.0010000000000000009 in C#, which is what `internal/trace/traceviewer`'s quantile list `[]float64{0, 1 - .999, 1 - .99, 1 - .95}` computed. `foldedInexactLiteralFloatConst` (`literalFloatConstFold.go`) works out the value the emitted operator form produces (a literal parsed to the nearest double, or float for a float32 target; a pair of integer operands kept as C# integer arithmetic, so `7/2 + .5` is 3.5 as in Go; each float operation rounded) and folds the expression to Go's value, in the same `/* <expr> */ <literal>` form as the named-constant fold, only when the two differ. Go's integer operators inside such an expression (`0.1 * (1 << 3) * 0.3`) take part: a shift or a remainder is exact in C# too, and an expression with a bit operation always folds. The decision is made once, for the outermost literal expression, so `(1 - .999) * 1000` folds whole to `/* (1 - .999) * 1000 */ 1D`; an expression whose steps already give Go's value keeps its operator form and so do all the literal operations inside it. A whole number takes part where the target is a float32, which holds no odd number past 2^24: `16777217 - 7` is 16777210 in Go, and `16777217F - 7F` would be 16777209. A part of `complex(re, im)` folds by the same rule at the width of the part (`foldedComplexArgument`, `complexParts.go`), and there a named constant may take part too; an integer part that float32 does not hold is cast to `float64`, or C# would take the `complex64` form. (Guarded by `literalFloatConstFold_test.go`, with `1.5 * 2.0`, `7/2 + .5` and float32 `0.1 + 0.2`, `1.5 * (1 << 3)` and `1.0 / (1 << 24)` as the controls that must not fold, and by the `LiteralFloatConstFold` and `ComplexConstantParts` behavioral tests, output-compared vs Go.)

**A float constant has no negative zero.** Go evaluates constants exactly, so `-0.0` is the constant 0 and `x := -0.0` gives `1/x` as +Inf. C# negates the literal at run width and keeps the sign. A unary minus whose float constant value is zero renders its operand without the minus, a literal-only expression folds when its stepped value differs from Go's by BIT PATTERN (`-0.0 * 1` steps to -0, equal to 0 as a float), and a constant declaration's source literal is kept only when it denotes the same bits (`const negz = -0.0` emits `0`):

<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.go:66 -->
```go
x := -0.0
```
<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.cs.target:61 -->
```csharp
var x = /* -0.0 */ 0.0D;
```

Arithmetic on typed constants follows the same rule: `float32(0) * -1.5` is 0 in Go, and the C# product would be -0. `foldedSignedZeroConst` (`literalFloatConstFold.go`) writes the zero where a product or a quotient has one negative operand, and where a type rounds a negative constant to zero, whether the constant is converted (`float32(tiny)`) or named in a slot of that type (`var f float32 = tiny`), with `const tiny = -1e-60`. The same operations on variables keep the sign, as in Go.

<!-- source: src/tests/Behavioral/LiteralFloatConstFold/LiteralFloatConstFold.go:53 -->
```go
product, quotient := float32(0)*-1.5, float64(0)/-2
```
<!-- source: src/tests/Behavioral/LiteralFloatConstFold/LiteralFloatConstFold.cs.target:46 -->
```csharp
var (product, quotient) = (/* float32(0) * -1.5 */ 0F, /* float64(0) / -2 */ 0D);
```

(Guarded by the `LiteralFloatConstFold` behavioral test and `TestTypedFloatConstThatIsZeroHasNoMinusSign`.)

**A comparison of float constants folds to its Go value where C# would compare differently.** Go compares constants exactly: `0.1+0.2 == 0.3` is true and `4.9e-324 == 5e-324` is false. The emitted operands would compare at their C# values: a literal-only operand at its stepped value (`0.1D + 0.2D` is 0.30000000000000004) and two literals that round to one double as equal. `foldedFloatConstComparison` (`literalFloatConstFold.go`) works out what the emitted operands compare to (a literal-only operand's stepped value, a constant reference or conversion at its single rounding, and float64 arithmetic over untyped float constants stepped the way `UntypedFloat` computes it) and folds to `/* <expr> */ true` or `false` only when that differs from Go; a comparison C# already answers as Go does keeps its operator form (`float32(0.1) == float32(0.1)`), as does `third+third+third == 1` with `third = 1.0 / 3`; an operand naming an untyped integer constant is not modelled (`UntypedInt` arithmetic is integer) and folds. A comparison with a complex constant folds unless the emitted operands are known to compare as Go does: two named untyped complex constants, or a typed constant beside a name or a literal. A call of `complex` always folds, `/* typed == complex(0, tenth*3) */ true`, because C# computes its arguments in double (row `ComplexConstCompare`). String comparisons are not folded here.

<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.go:73 -->
```go
fmt.Println(0.1+0.2 == 0.3, 4.9e-324 == 5e-324, 0.3 != 0.1+0.2, 1e-320 < 1e-320+1e-330)
```
<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.cs.target:68 -->
```csharp
fmt.Println(/* 0.1+0.2 == 0.3 */ true, /* 4.9e-324 == 5e-324 */ false, /* 0.3 != 0.1+0.2 */ false, /* 1e-320 < 1e-320+1e-330 */ true);
```

(Both guarded by the `ConstantFidelity` behavioral test, with a run-time `math.Copysign(0, -1)`, a nonzero negative literal and the float32 comparison as the controls that must not change, output-compared vs Go.)
<!-- 2026-11-30 (i9, S6 of the pre-freeze hunt, COORD 20261130T221656Z, claude/i9-constant-fidelity). P6's G3
     (20261130T221555Z) is the same class: `min(0.0, -0.0)`, `var y float64 = -0.0`, `const c = -0.0`, all in the row.
     Census before the change, five targets: no negated zero constant and no float constant comparison in std
     production code; one comparison in the behavioral tree (DefinedComplexConst, which C# already answers as Go). -->


**Function-local untyped constants TIGHTEN to their single concrete use type.** A per-function analysis pass (`performUntypedConstAnalysis`) resolves every use of each function-local untyped numeric constant through go/types: when ALL uses record the SAME concrete basic type — and none participates in constant folding — the declaration emits at that type (with C#'s `const` keyword where legal: the primitive aliases; native-int/`uintptr` values fall to the existing `static readonly`/`unchecked` demotions), and every cast the wrapper made necessary (the bitwise/arith operand casts, the `append`/deferred-call element casts, the 32-bit-and-wider shift retype) is skipped as redundant. One cast is **kept because it is value-changing, not wrapper-driven**: a tightened const of a *sub-int32* type (`int8`/`int16`/`uint8`/`uint16`) as the LEFT operand of a non-constant shift keeps its width cast — C# promotes a narrow shifted operand to `int`, so the shift is golib's guarded `Lsh` on the cast receiver, `((byte)cb).Lsh(k)`, whose `byte` overload wraps at the declared width (`const cb = 200; b + cb<<k` → Go wraps `200<<1` to 144, byte width, result 145; a promoted C# shift computes 400 → 401).<!-- src/tests/Behavioral/UntypedConstDefine/main.cs.target:68 (`fmt.Println((byte)(b + ((byte)cb).Lsh(sh1)));`). Before the GoShift guard the retype was (byte)(cb << (int)(k)). --> The emitted code otherwise reads like the Go source — math `cbrt`:

```go
const (
    C = 5.42857142857142815906e-01 // 19/35 = 0x3FE15F15F15F15F1
    G = 3.57142857142857150787e-01 // 5/14  = 0x3FD6DB6DB6DB6DB7
)
s := C + r*t
t *= G + F/(s+E+D/s)
```
<!-- source: src/core/math/cbrt.cs:37, 41, 66-67 -->
```csharp
const float64 C = 5.42857142857142815906e-01;               // 19/35     = 0x3FE15F15F15F15F1
…
const float64 G = 3.57142857142857150787e-01;               // 5/14      = 0x3FD6DB6DB6DB6DB7
…
var s = C + r * t;
t *= G + F / (s + E + D / s);
```

The guards are deliberately conservative — any doubt keeps today's `Untyped*` wrapper form:

- **Function-local only** (package-level constants keep the wrapper: they are visible across functions whose contexts may differ, including from other files of the package).
- **Untyped integer/rune/float/COMPLEX**, excluding an integer past 64 bits (`GoBigConst`, a BigInteger) and a constant past `float64`. (Untyped complex was excluded while `complex128` had no non-`const` emission; a representable complex package-level const now emits a get-only property like `uintptr`, and the wrapper it replaces is actively *wrong* for it — see *A complex constant emits a complex VALUE* below. A complex use type tightens only an untyped-COMPLEX const: the converter never *widens* an untyped integer const to `complex128` because one use happens to be complex-typed.)
- **Every use must record a concrete numeric basic type** in go/types' `Info.Types`, and all uses must agree on ONE basic kind. go/types records the implicit-conversion target for an untyped operand (`float64` for `C + x` with `x float64`), so a use that stays untyped (another constant's initializer), resolves to a NAMED type or type parameter, or records a non-numeric type (`string(c)`) disqualifies — as do mixed concrete types (`float64` and `float32` uses of one constant).
- **No use may participate in constant folding**: an ancestor expression carrying a folded constant value (`uint64(B1) << 32` — cbrt's B1/B2 stay `UntypedInt`) disqualifies. Go folds untyped constant expressions at arbitrary precision; re-expressing an operand at a concrete C# type could change the folded result (or re-fold it in C#'s checked int32 arithmetic).
- The exact value is re-checked representable in the resolved type (belt-and-braces — go/types already validated each use's conversion).

A tightened constant composes with the exact-float emission above (the cbrt literals round-trip to their documented bit patterns, e.g. `C` ↔ `0x3FE15F15F15F15F1`), with the `iota` initializer (a position-0 `= iota` tightened to nint emits golib's constant bare — see the bare-iota rule below; any other tightened type keeps the folded value with the `/* iota */` comment), and with a float-KIND value under an INTEGER tightened type — `const infinity = 1e6` (go/printer; `1e6` lexes as a float literal) used only in int contexts emits the integer form `const nint infinity = 1000000;`, since a C# `1e6` double literal has no implicit conversion to nint and the tightening pass guaranteed integral representability. (Guarded by the `UntypedConstDefine` behavioral test's `tightenGuards` — single-type/append/defer/shift-operand uses tighten, mixed-type/const-feeding/folding uses keep the wrapper, and the narrow byte/int16/uint16 shifted consts keep the width retype (145, not 401), all output-compared vs Go — and by `BitwiseUntypedConst`, whose local `signBit = 1 << 63` now emits `const uint64` with the `(uint64)` operand casts dropped; `ConstShadowsParam` locks the shadow-rename interplay, its folded `int64(ns)` uses staying untightened.)

## A constant past `float64` is a comment

Go computes with constants larger than any `float64`, and only the value that is stored has to fit its type. No C# type holds such a
constant, and the program can use it only as an operand of a constant expression. So go2cs leaves a comment in its place, and writes
each expression that uses it as its value, a comparison and an argument of `complex` included:

```go
const (
	n     = 1e1300
	d     = 1e1299
	big   = 1e400
	third = big / 3
)

x := n / d
fmt.Println(third > big)
```
<!-- illustration: adapted from src/tests/Behavioral/ConstantsPastFloat64/main.cs.target -->
```csharp
// const n = 1e1300; past float64: an expression that uses it is written as its value
// const d = 1e1299; past float64: an expression that uses it is written as its value
// const big = 1e400; past float64: an expression that uses it is written as its value
// const third = big / 3; past float64: an expression that uses it is written as its value

float64 x = /* n / d */ 10D;
fmt.Println(/* third > big */ false);
```

A use that stayed a name would not compile, so a missing case cannot give a wrong value. (Guarded by the `ConstantsPastFloat64`
behavioral test.)

## A complex constant emits a complex VALUE, rendered from its two exact halves

A COMPLEX-kind constant is emitted as a real complex value built from its real and imaginary parts, each rendered by the same exact-float machinery a float const uses (`exactFloatText`) and recombined in the postfix `.i()` form `convBasicLit` already emits for written imaginary literals. Because `complex128` is `System.Numerics.Complex` and `complex64` is a golib struct — and C# forbids `const` of a library struct (CS0283) — the package-level declaration is a get-only property, the same form `uintptr` takes:

```go
const (
    cRational   = 5.5 + 1.5i
    cNegImag    = 2.25 - 0.75i
    cPureImag   = 3i
    cWideEnough = 1.5e308 + 1.0e307i
    cFolded     = (1 + 2i) * (3 + 4i)
)
const c64 complex64 = 1.5 + 2.5i
```
<!-- source: src/tests/Behavioral/ComplexConstContext/main.cs:9-15 -->
```csharp
internal static UntypedComplex cRational => /* 5.5 + 1.5i */ 5.5D + 1.5D.i();
internal static UntypedComplex cNegImag => /* 2.25 - 0.75i */ 2.25D + -0.75D.i();
internal static UntypedComplex cPureImag => /* 3i */ 3D.i();
internal static UntypedComplex cWideEnough => /* 1.5e308 + 1.0e307i */ 1.5e+308D + 1e+307D.i();
internal static UntypedComplex cFolded => /* (1 + 2i) * (3 + 4i) */ -5D + 10D.i();

internal static complex64 c64 => /* 1.5 + 2.5i */ 1.5F + 2.5F.i();
```

The receiver's `F`/`D` suffix selects the golib `i()` overload (`i(this float)` → `complex64`, `i(this double)` → `complex128`) exactly as a written literal's does, and each half's implicit float→complex conversion closes the `+`. A ZERO real part renders as the bare imaginary literal (`3D.i()` — the Go source form of `3i`), and with a NEGATIVE imaginary part as the parenthesized receiver, `(-3.5D).i()`: the bare `-3.5D.i()` binds as −(3.5·i), whose real part is a negative zero, and Go's constant `-3.5i` prints `(0-3.5i)`. Beside a nonzero real part a NEGATIVE imaginary part composes as written, because member invocation binds tighter than unary minus, so `2.25D + -0.75D.i()` is 2.25 + −(0.75·i), and the negative zero it adds to 2.25 vanishes. For the same reason a unary minus over a complex constant with a zero part (`-3.5i`, `-(1 + 0i)`) renders from its exact halves rather than negating at run time (`/* -3.5i */ (-3.5D).i()`, `/* -(1 + 0i) */ -1D + 0D.i()`); one over an integer in a complex context (`var c C128 = -1`) negates a real 1, which carries no signed zero, and keeps its form.
<!-- 2026-11-30 (i9, pre-freeze hunt S6, claude/i9-constant-fidelity): found while reading this section, whose earlier text
     said Go prints `(-0-3.5i)` for `-3.5i`; go1.26.11 prints `(0-3.5i)`, and the converted program printed `(-0-3.5i)`.
     Guarded by the ConstantFidelity behavioral test (negImag, `-(1 + 0i)`, a complex64 local, and the C128 control). -->

**Why the halves are tested individually.** Representability was previously decided by handing `go/constant`'s `Value.ExactString()` to `strconv.ParseComplex`. That text is the parenthesized RATIONAL form — `5.5+1.5i` is `(11/2 + 3/2i)` — which is neither C# syntax nor a form `ParseComplex` accepts (its grammar is Go *literal* syntax: no parentheses, no spaces around the sign, no `p/q`). The test could therefore never succeed: **every** complex constant, however ordinary, was classified as beyond-`complex128` and emitted through the `GoBigConst` arm — whose `BigInteger.Parse` cannot represent a complex at all. `strconv`'s `atoc_test.go` (`const want = 1.5e308 + 1.0e307i`, a value that fits `complex128` with room to spare) failed to compile on `c != want` (CS0019, `Complex` vs `GoBigConst`). Each half is now rendered and range-tested on its own at the declaration's element width; only a genuinely unrepresentable value keeps the `GoBigConst` arm, and that emission now **warns**, because it is knowingly lossy.

A FUNCTION-LOCAL untyped complex const additionally tightens to its single concrete use type (the tightening pass above), which the wrapper form cannot substitute for: `UntypedComplex` converts implicitly to *and* from `complex128`, so comparing a wrapper-typed const against a `complex128` is AMBIGUOUS (CS0034) — `atoc_test`'s `TestParseComplexIncorrectBitSize` is exactly that shape, and it emits `complex128 want = …`. (Guarded by the `ComplexConstContext` behavioral test — rational halves, a negative imaginary part, a pure imaginary, the beyond-1e308-real strconv shape, a folded complex expression, a `complex64`-typed const, and a function-local const, all output-compared vs Go.)

**A const initialized by exactly the builtin `iota` emits golib's constant bare when it can express the value.** golib's builtin declares `public const nint iota = 0` (`golib/builtin.cs`), so the initializer emits as bare `iota` — instead of the folded comment form `/* iota */ 0` — only when BOTH halves of that declaration match: the folded group-position value is `0` (position 0 of the Go const group) AND the emitted C# type accepts golib's `nint` constant, i.e. the emitted type *is* `nint` (an explicit Go `int` type, or a function-local untyped const tightened to it) or the `UntypedInt` wrapper (implicit from nint). Everything else keeps the folded form: a LATER group position folds to a value golib's constant cannot express (`x = iota` at position 1 emits `/* iota */ 1` — on the `UntypedInt` path a bare `iota` there would even compile, silently at the WRONG value), and any other emitted type — named wrappers (`ΔKind Invalid => /* iota */ 0`), other widths (`int64`) — keeps `/* iota */ N` rather than casting golib's nint. (No current emission path casts an in-range position-0 const, so no `(T)iota` form exists; should one ever require a cast anyway, the cast would wrap `iota` rather than the folded value.) The identifier must resolve to the *universe* `iota` — a user-shadowed `iota` keeps the folded value. From compress/flate's `huffmanBlock` states:

```go
const (
    stateInit = iota // Zero value must be stateInit
    stateDict
)
```
<!-- source: src/core/compress/flate/inflate.cs:494-495 -->
```csharp
const nint stateInit = iota; // Zero value must be stateInit
const nint stateDict = 1;
```

(Guarded by the `IotaEnum` behavioral test — position-0 bare iota at explicit `int` and via local tightening, the `int64` mismatch both explicit and tightened, and later positions on both the nint and `UntypedInt` paths; the untyped later-position `rawOne = iota` case also locks the value fix — the prior emission referenced golib's `iota` (0) for a position-1 constant (1) — and the named-wrapper enum stays folded; all output-compared vs Go.)

A Go untyped *float* constant defaults to `float64`, so its C# literal carries the double suffix `D` — not `F` — regardless of whether the value happens to fit in `float32`. (Emitting `F` whenever the value fit would make `z := 1.0` a `float`, breaking later `float64` arithmetic with CS0266.) A literal in an explicit `float32` context keeps `F`:

```go
z := 1.0           // untyped float -> float64
var f float32 = 2.5 // float32 context
```
<!-- source: src/tests/Behavioral/UntypedFloatDefault/main.cs.target:8, 16 -->
```csharp
var z = 1.0D;
…
float32 f = 2.5F;
```

The `F`-vs-`D` decision needs one more step **inside a constant expression**: go/types resolves the contextual type on the *outermost* constant expression only (its `updateExprType` deliberately never descends into constant operands — they never materialize at runtime in Go), so the inner literals of `var b float32 = -3.5`, of `complex(2.5, -3.5)` in a `complex64` context, or of `-(1.5 + 2.0)` stay recorded `untyped float` and would fall back to the `D` default — emitting `-3.5D` where C# needs `-3.5F` (no implicit double→float32/complex64 conversion: CS0266/CS0019). Since the emitted C# preserves the operand structure, the converter re-propagates the resolved type down the constant shapes go/types dropped it from — parens, unary `+`/`-`, arithmetic binary operands, and the `complex`/`real`/`imag`/`min`/`max` builtin arguments, each mapping the context appropriately (a `complex64` result makes `complex(…)`'s arguments `float32`; a `float32` result makes `real(…)`'s argument `complex64`) — via `markUntypedConstContexts` (`untypedConstOperations.go`), which the literal emitter consults when the literal's own recorded type is untyped:

```go
var c64 complex64 = complex(2.5, -3.5)
var c64b complex64 = 2.5 - 3.5i
var a, b float32 = 2.5, -3.5
```
<!-- source: src/tests/Behavioral/UntypedConstFloatContext/UntypedConstFloatContext.cs:12-14 -->
```csharp
complex64 c64 = complex(2.5F, -3.5F);
complex64 c64b = 2.5F + -3.5F.i();
float32 a = 2.5F, b = -3.5F;
```

An **imaginary literal** is emitted in POSTFIX form — Go `3.5i` becomes `3.5D.i()`, the closest C# rendering of the Go literal — via golib extension methods on the suffixed real literal. The receiver suffix drives the overload choice: `…F.i()` (`i(this float)`) returns a `complex64` and `…D.i()` (`i(this double)`) a `complex128`, so the suffix follows the literal's resolved complex type per the same propagated context — replacing the earlier fits-in-float32 heuristic, which routed `0.1i` in a `complex128` context through `complex64` and silently lost precision (`(double)(0.1f) != 0.1`). The postfix form exists because a bare `i(…)` call is poisoned by Go's single most common identifier: a local or parameter named `i` in scope binds the bare call instead of the using-static golib helper (encoding/gob `encComplex`'s `i *encInstr` parameter, `c != 0+0i` → CS0149; C# block-scope rules make even a later-declared local poison an earlier bare call, CS0135/CS0844). Member access cannot bind a local, needs zero scope analysis, and — since the F/D suffix is emitted unconditionally — the receiver always lexes as a real literal (`0D.i()`, `.25D.i()`, `1e2D.i()` all parse; a suffixless `3.i()` would not). Member invocation also binds tighter than unary minus, so `-3.5D.i()` is `-(3.5i)`; for a constant that negation would sign the zero real part, so a negated imaginary constant renders `(-3.5D).i()` instead (see *A complex constant emits a complex VALUE* above). The prior solution was the class-qualified `builtin.i(3.5D)` — equally shadow-immune, replaced for readability; the static call form remains valid on the `this`-modified overloads. (Guarded by the `UntypedConstFloatContext` behavioral test — the shapes above plus nested parens, quotient operands, `min`/`max`, `real`/`imag` round-trips, and a named-`float32` context, values verified vs Go — by `ComplexImaginaryShadow` — the gob-shaped shadowing parameter — and by `ComplexFormat` — complex printing round-trips.)

**A golib companion to the above: `UntypedFloat`'s conversions to a complex type are EXPLICIT, not implicit.** An untyped float constant emits as a golib `UntypedFloat` (see the untyped-wrapper section), and multiplying it into complex arithmetic — Go's `1i * math.Pi`, which the imaginary rule renders `1D.i() * math.Pi` (`Complex * UntypedFloat`) — bound **ambiguously** while `UntypedFloat` converted *implicitly* to both `float64` and `complex128`: the complex operand could bind as `Complex * double` (untyped → double) OR as `UntypedFloat * UntypedFloat` (the complex → `UntypedFloat` implicit conversion), and C# prefers neither (CS0034). The fix keeps `UntypedFloat`'s float↔complex relationship explicit in **both** directions (`UntypedFloat.cs`), so such arithmetic resolves cleanly to `Complex * double` — mathematically identical, since the untyped operand is a real value. This is compile-time only (an untyped float already converts implicitly to its natural `float64`; the widening to complex is the rarer direction, where the converter emits an explicit cast). Adding `Complex`-typed operators to `UntypedFloat` instead was rejected — it *reintroduces* ambiguity (`UntypedFloat / int` then matches both `UntypedFloat op UntypedFloat` and `Complex op UntypedFloat` via `int`'s dual conversions). This unblocked `math/cmplx`'s example build. (Guarded by the same `UntypedConstFloatContext` test's `1i * gPi` / `gPi * 2i` / `1i + gPi` lines — a package-level untyped const, so the operand emits as `UntypedFloat`; the pre-fix golib fails these at compile with CS0034.)

**An untyped INT literal resolved to a floating type takes the same F/D suffix.**<!-- 2026-07-18 --> The propagation above marks the *integer* argument `0` of `complex(0, gHalfPi)` with the `complex128` element context (`float64`), but `convBasicLit`'s int-literal arm formerly ignored that mark and emitted a bare `0` (a C# `int`). golib's `complex` builtin has both a `complex(float32, float32) → complex64` and a `complex(float64, float64) → complex128` overload, and C# rates the `int → float` argument conversion *better* than `int → double` — so `complex(0, gHalfPi)` (where `gHalfPi` is a package-level untyped float, implicitly convertible to either width) bound the **complex64** overload and recomputed `gHalfPi` at float32: `math/cmplx`'s `Atanh` of an infinite input returned `float32(π/2)` = 1.5707963705062866 where Go's `complex(0, math.Pi/2)` is float64 π/2 = 1.5707963267948966. The int-literal arm now renders a context-resolved literal at its float type (`complex(0D, gHalfPi)` → the `float64` overload), exactly as the float and imaginary arms above already do; an int has no fractional part, so its exact digits plus the `F`/`D` suffix suffice. A `complex64` context is unaffected — the float32 overload is the intended one there. The *directly*-typed float case (a `[]float64{74, …}` element) is the companion rule immediately below. One operand kind is deliberately **excluded**: an integer-kind operand of a `/` is left unmarked, because Go integer-divides untyped-int operands even in a float context (`7 / 2` is `3`, then `3.0` — not `3.5`), so pushing a float type onto it would silently switch C# to float division. A float-kind operand of the same `/` (`math.Pi / 2`, already a float division) keeps the context and its `D` suffix; the exclusion is per-operand (`isIntegerKindConstExpr` in the QUO arm of `propagateUntypedConstContext`), matching the exact-rational reasoning that already bars an *integer* context from crossing `/`. This cleared `math/cmplx`'s `TestAtanh`. (Guarded by the `ComplexConstContext` behavioral test — `complex(0, gHalfPi)`'s imaginary part as float64 π/2, plus `7 / 2 == 3` and `complex(7/2, 0)`'s integer-quotient real part, vs Go.)

**The mirror case: an IMAGINARY literal resolved to a REAL float type emits its real part, NOT `.i()`.**<!-- 2026-07-24 --> Go permits an untyped complex constant whose imaginary part is ZERO (`0i`, value 0) to convert to a `float` parameter: `complex(math.NaN(), 0i)` — internal/fmtsort's `sort_test.go` `complex128`-key map — where `complex()`'s second parameter is `float64`. go/types records the literal's type as that `float64` (the converted type), and its REAL part (0) is what must be emitted. `convBasicLit`'s `token.IMAG` arm formerly emitted `.i()` unconditionally, producing `0D.i()` — a `System.Numerics.Complex` where the golib `complex(double, double)` overload wants a `double`, so C# reported CS1503 on BOTH arguments (`double`→`float` on arg 1, `Complex`→`float` on arg 2, as it fell back to the `complex(float, float)` candidate). The arm now checks the RESOLVED type: when it is a float (`types.IsFloat`), the real part is rendered as a plain `D`/`F`-suffixed literal (`0D`) exactly as the float and int arms do; only a complex resolved type takes the `.i()` form. Only `0i` can reach this arm — a nonzero imaginary constant is not representable as a real float, so go/types never records one with a float type — but the emission is driven off the resolved type, not that fact. This was the sole compile blocker for internal/fmtsort. (Guarded by the `ComplexConstContext` behavioral test's `complex(_, 0i)` real-context line, values vs Go.)<!-- The earlier text also named "resolveBuildTags/convBasicLit converter unit coverage"; src/go2cs/resolveBuildTags_test.go has no imaginary-literal case at 3e3f18925a. -->

**A sign, a rune expression and a constant past 64 bits.** golib's `UntypedFloat` and `UntypedComplex` have a unary plus of their own; without one, `+half` bound an integer's and read 0. A variable declared from a rune constant expression has type `rune`: `next := first + 1`, for `const first = 'a'`, is `rune next = first + 1;`, where `var` took golib's wrapper type. A constant past 64 bits keeps its cast, `(float64)huge`, where .NET's conversion of a BigInteger gives Go's value. .NET drops the bits past a double's 53 and Go rounds to the nearest, so where they differ the value goes in as a literal, and a negated reference always does: `/* -huge */ -1.1805916207174113e+21D`. The program is `SignedBigConstants`.

**A constant whose kind is not its slot's kind.** A complex constant with no imaginary part in a real slot is written as its real value, with the Go text beside it where it names a constant: `var n int = 1i * 1i` is `nint n = -1;` and `var r level = plain`, for `const plain = 3 + 0i`, is `level r = /* plain */ 3;`. A named float constant in a `complex64` or `complex128` slot takes the cast its explicit conversion needs, `complex128 c = (complex128)frac;`. It goes in as a literal where the double in its `UntypedFloat` is not Go's value: a `complex64` part that would round twice, and the negation of zero, which is zero in a Go constant. A constant with `max` or `min` in it goes in as its value, and takes a cast where it is complex wherever it stands: `complex(max(scale, 1), 0)` is `(complex64)1.5F`, for it can stand in an `any`. See `constSlotKindText` in `constSlotKind.go`, and the program `ComplexSlotConstants`.

**A negated complex constant is one operand.**<!-- 2026-12-29 --> `-half`, for `const half complex128 = 0.5`, is written as its two parts, so that the zero has no minus sign: `/* -half */ (-0.5D + 0D.i())`. The parentheses belong to it: without them `-half * z` multiplied the second part alone. A constant of a defined type takes the cast to that type in their place, `(C)(-0.5D + 0D.i())`. (Guarded by `ComplexConstOperand`, `negated`, and by `TestNegatedComplexConstantIsOneOperand`.)

**Constants of two kinds in one expression.** Four shapes whose operands C# holds in types that no operator takes together:

- An integer constant past 64 bits is a `BigInteger`. A smaller one beside it converts to that by value, so
  `huge + minus` keeps its names.
- In an `int` or `int64` slot, a mask past int64 is folded: `int64(small & 0xffffffffffffffff)` is
  `(int64)(/* small & 0xffffffffffffffff */ 255L)`.
- The count of a shift is an integer whatever kind its constant has: `x << (1 + 0i)` is `x << (int)(1)`.
- A complex value converted to a type parameter goes through golib: `T(complex(d, 0))` is
  `builtin.ConvertToType<T>((complex128)complex(d, 0D))`.

A function that declares its own constant named `iota` gets the value of the predeclared one written out,
`const nint a = /* iota */ 0;`, since a C# local is in scope in its whole block. (Guarded by `ConstantOperandKinds`.)

**A DIRECTLY float-typed int literal takes the suffix too — and an overflowing one MUST.**<!-- 2026-07-20 --> The rule above keys off the *propagated* context (`untypedConstContexts`), which the propagation walk records only for the constant shapes it descends — parens, unary sign, arithmetic/shift operands, and the `complex`/`min`/`max`/`real`/`imag` builtin arguments. A great many int literals reach a float type by a route the walk never touches: go/types types them **directly** as a non-untyped float — a `float64`/`float32` **composite-literal element**, a typed **const**, a **function argument**, a **return** value, or an **assignment** RHS. For those, `info.Types[lit].Type` is already `float64`/`float32` (not `untyped int`), so no context mark exists and the int-literal arm formerly fell through to the ordinary integer emitter — a **bare** C# integer literal. For a small value that merely bound an int-typed overload where a float one was meant (the same latent hazard as the propagated case); for a **large** value it was a hard compile error. strconv's `ftoa_test.go` puts `123456789123456789123456789` in a `float float64` struct field; the bare 27-digit literal overflows **every** C# integral type — `error CS1021` "Integral constant is too large" — which stopped the whole `strconv` test conversion from compiling. `intLiteralFloatKind` (`convBasicLit.go`) now consults **both** routes: the literal's *directly-resolved* non-untyped float/complex type first (a named type over `float64` resolves through `Underlying` to its `float64` kind, matching the FLOAT arm), then the propagated context. Either way the int-literal arm emits the same `F`/`D`-suffixed literal. The Go **source digits are preserved verbatim** whenever they also form a valid C# real literal (the visually-similar goal) — `123456789123456789123456789D` is a valid C# `double` literal that rounds to the *same* float64 the bare form overflowed on, so the emitted digits still read like the source. A radix-prefixed or legacy-leading-zero form cannot survive a pasted suffix (`0x10D` is the C# *hex integer* 269), so those re-render as the folded constant's exact **decimal** digits — the reuse of `isValidCSharpRealLiteral` (which already rejects those forms for the FLOAT arm) gates the choice. This also makes the previously-inconsistent element pair consistent: `[]float64{74, -784}` now emits `74D, -784D` (the negated sibling already rendered `-784D` via the propagated route). Value-identical throughout; every changed behavioral line is an integer-form literal in a float/complex slot gaining a `D`/`F`. (Guarded by the `IntFormFloatConst` behavioral test — an overflowing `123456789123456789123456789` and a small `33909` in a `float64` field/var/return, a `float32` field, and a decimal-form control that stays byte-identical, output-compared vs `go run`; unfixed, the overflowing literal fails to compile with CS1021.)

**Go-only float literal forms re-render as decimal.** The suffix decisions above choose *what type* a literal is; independently, its *text* must be a form C# can parse. Both literal arms emit the Go **source text verbatim** whenever C# shares the form — the same visually-similar goal that keeps `0x4000` from flattening to `16384`, so `1.5e-3` stays `1.5e-3D` — but two Go float forms have no C# spelling and must re-render as the shortest round-trip decimal (`strconv.FormatFloat 'g'/-1`) of the go/types-folded constant:

| Go | Was emitted | Now |
|---|---|---|
| `0x1p-2` | `0x1p-2D` — CS1002, C# has no hex-float syntax | `0.25D` |
| `2.` / `1.e2` | `2.D` / `1.e2D` — C# requires digits after the point | `2D` / `100D` |
| `0x10i` | `builtin.i(0x10D)` — **silently 269** | `16D.i()` |

The imaginary row is the dangerous one: `0x10D` is a *valid* C# hex integer literal, so the pasted-on suffix changed the value with no diagnostic rather than failing to compile. An imaginary literal's mantissa is matched against `constant.Imag` of its folded (complex) value, never the whole constant.

The re-render rounds the **exact** constant straight to the literal's resolved width (`constant.Float32Val` for a `float32`/`complex64` context), never float64-then-narrow: `var j float32 = 0x1.0000010000000000001p0` is 1 + 2⁻²⁴ + a residue, so double rounding lands exactly halfway and ties-to-even *down* to `1`, while Go's single rounding sees the residue and rounds up to `1.0000001`. These forms are absent from the non-test stdlib corpus but routine in Go's own `_test.go` files (the math tests) and in user code. The shared predicate (`isValidCSharpRealLiteral`) is the same one the constant-declaration path above uses; it also rejects the Go-only *integer*-mantissa radix forms an imaginary literal can carry — octal `0o123i`, binary `0b101i`, and legacy leading-zero `0123i`/`0_123i` (octal-flavored source C# would re-read as decimal) — which re-render as their exact decimal value (`83D.i()`, `5D.i()`, `123D.i()`; guarded by the exotic-mantissa cases in `ComplexFormat`). (Guarded by the `GoOnlyFloatLiteralForms` behavioral test — hex floats, trailing-dot and `1.e2` forms in `float64`/`float32` contexts, hex-float/hex-integer/trailing-dot imaginary literals in `complex128`/`complex64` contexts, the double-rounding case above, and decimal controls proving verbatim round-trip; values verified vs Go.) A float literal in a complex slot (`var c complex128 = 0x1p-2`) is written as its real part, `0.25D` (`HexFloatComplex`).

A native-sized integer constant (`nint`/`nuint`, and golib's `uintptr` struct) whose value does not fit a C# constant of that type — e.g. `const MaxUintptr = ^uintptr(0)` (= `0xFFFFFFFFFFFFFFFF`), a `ulong` literal that needs a *non-constant* `nuint` conversion — cannot be a C# `const` (CS0133/CS0266). It is emitted as a get-only property with an `unchecked` cast instead (small native-int consts like `const nint iota = 0` stay `const`):

<!-- source: src/core/internal/runtime/math/math.cs:14 -->
```csharp
public static uintptr MaxUintptr => /* ^uintptr(0) */ unchecked((uintptr)18446744073709551615);
```

The same `unchecked` cast is emitted for a **named** constant declared over a *wide unsigned* underlying whose folded value overflows int32 — `const unknownClass = ^Class(0)` (x/text/unicode/bidi, `type Class uint`) and `const _m = ^Word(0)` (go/constant via math/big, `type Word uintptr`) both fold to the all-ones literal `18446744073709551615` (a C# `ulong`), which has no implicit conversion to the generated wrapper struct (CS0266). The native-int-const detection fires for a `uintptr`, `uint` or `uint64` underlying, so the const emits `unchecked((Class)18446744073709551615)`.<!-- src/core/vendor/golang.org/x/text/unicode/bidi/trieval.cs:37 (`internal static Class unknownClass => /* ^Class(0) */ unchecked((Class)18446744073709551615);`); src/core/go/constant/value.cs:804 (`internal static big.Word _m => /* ^big.Word(0) */ unchecked((big.Word)18446744073709551615);`). --> A **small** named const stays uncast (`const c = Class(5)` → `Class(5)`, an ordinary in-range constant conversion) — the cast is added only when the value is out of int32 range, so no other named-const emission churns. (Guarded by the `NamedNumericConstCast` behavioral test — a beyond-int32 `^Named(0)` over `uint` and over `uint64` plus a small in-range control, values verified vs Go; shared root, cleared go/constant and bidi one error each.)

**`uintptr` is a DISTINCT golib struct** (`golib/uintptr.cs`), not an alias of `System.UIntPtr`: Go's `uint` and `uintptr` are distinct types (both may appear in one type switch; `%T` reports them differently; conversion between them is explicit), and the historical alias erased that identity — type switches collided (CS8120), `%T` lied, and overloads could not distinguish them. The struct holds a single public mutable `nuint Value` field (PascalCase — it is public so `Interlocked`/`Volatile` seams can target the inner storage; the intrinsics cannot take a ref to a user struct) and carries the full operator surface so `uintptr`-typed expressions KEEP the type. The conversion matrix is empirically tuned to C#'s user-defined-conversion candidate rules (encompassing counts only STANDARD conversions, so nothing ever chains two user-defined operators; a PARTIAL outbound operator set is unstable — undeclared targets see multiple viable std-hop candidates, CS0457): implicit both ways with `nuint` plus implicit from smaller unsigned/`char`/`UntypedInt`; explicit inbound from signed types and `uint64`; the FULL exact outbound matrix (all integer widths + `float32`/`float64` + unsafe `void*`). Knock-ons handled with it: `const uintptr` is illegal C# (user struct) so every package-level uintptr const emits a get-only property; a uintptr-typed switch tag/label can never be a constant/relational pattern (CS9135) so those switches use the if-else `==` form; wrappers over uintptr (`/*num:uintptr*/`) gain generated `nuint`/`UntypedInt` bridges; generic-math-constrained golib helpers (`unsafe.Add/Slice/String`) gain non-generic `uintptr` overloads; and the manual managed-referent types declare direct `uintptr` bridges (token out, panic-on-nonzero in).

**Numeric literal formatting is preserved** wherever Go and C# syntax overlap: hex (`0x4000`), binary (`0b1011`), and decimal literals — including `_` digit separators — emit with their original source text (`0x4000` never flattens to `16384`), keeping bit masks and addresses recognizable; required `U`/`UL`/`L` suffixes and casts compose with the preserved text (`0xFFFFFFFFU`). Go-only forms re-render as decimal: `0o…` octal has no C# syntax, and a legacy leading-zero octal (`0755`) would silently re-bind as decimal 755 in C#.

**A beyond-MaxInt64 integer literal in a `uint64` context emits a plain `UL` literal.** The emitter classifies an INT literal by parsed range, and a value above int64 (representable only unsigned — the `-Inf` bit pattern `0xFFF0000000000000`, `^uint64(0)`) previously *always* emitted `(nuint)0x…UL`. That prefix is the bridge needed when the literal's resolved type is Go `uint`/`uintptr` (C# `nuint` — a bare `ulong` literal has no implicit conversion to it, CS0266, while the non-constant unchecked `(nuint)` conversion compiles), but in a `uint64` context it is spurious: semantically wrong for a 64-bit target type and value-truncating on a 32-bit platform — `math.Float64frombits(0xFFF0000000000000)` emitted `Δmath.Float64frombits((nuint)0xFFF0000000000000UL)` while the int64-range `0x7FF0000000000000` emitted clean (the signed branch already consulted the resolved type). The emitter now checks the literal's resolved *underlying* type: `uint64` — including a named type over `uint64`, whose generated wrapper converts implicitly from `ulong` — takes the plain `0xFFF0000000000000UL`; native-width unsigned targets keep the `(nuint)` cast. The standard library's constant tables carry the plain form, such as `crypto/internal/fips140/sha512`'s `_K`.<!-- src/core/crypto/internal/fips140/sha512/sha512block.cs:15 (`0x428a2f98d728ae22UL,`). The earlier text named crypto/sha512's K, crypto/des masks and nistec field elements as cleaned "on the next regen". --> (Guarded by the `MathFloatBits` behavioral test — ±Inf bit patterns as `uint64` arguments plus var-decl, comparison-operand, and binary-mask contexts, values verified vs Go; the `BitwiseUntypedConst`/`NamedIntSignednessConv`/`ShiftPrecedenceUnsigned` goldens re-baselined to the cast-free form, and `LargeUintptrConst` pins the native-width path unchanged.)

**A constant expression whose SUBexpression overflows the target type narrows once at the whole expression.** Go evaluates constant arithmetic in **arbitrary precision** and requires only the FINAL value to be representable in the target type — a subexpression is free to overflow it, so `[]int32{1<<31 - 1}` is legal Go even though the inner shift is 2147483648. C# has no such rule: it would compute the operators in `int` and overflow at compile time (CS0220), which is why an out-of-int32-range constant subexpression FOLDS to a C# `long` literal (`2147483648L`) in the first place. That fold widens the WHOLE element rendering to `long`, and `long` converts implicitly to none of the narrower integer targets — so the emission must narrow back exactly once:

| Go | Was emitted | Now |
|---|---|---|
| `[]int32{1<<31 - 2}` | `2147483648L - 2` — CS0266 | `(int32)(2147483648L - 2)` |
| `[]uint32{1<<32 - 1}` | `4294967296L - 1` — CS0266 | `unchecked((uint32)(4294967295UL))` |
| `[]uintptr{1<<40 + 1}` | `1099511627776L + 1` — CS0266 | `(uintptr)(1099511627776L + 1)` |
| `bits & (1<<52 - 1)` (uint64) | `bits & (4503599627370496L - 1)` — CS0019 | `bits & ((uint64)(4503599627370496L - 1))` |

A NEGATIVE constant operand cast to a native width is parenthesized on either side of the operator: C# reads `(nint)-2 | i` as a subtraction (CS0075).

<!-- source: src/tests/Behavioral/NegativeConstOperand/main.cs.target:26 -->
```csharp
    nint x = (nint)(-2) | i;
```

Guarded by: `NegativeConstOperand` (output compared with Go).

The narrowing applies to every integer target EXCEPT `int64`, whose C# `long` already *is* the widened width, and it fires at the emission itself — in the parenthesized `(type)(…)` form `wholeExprIsCastOfType` recognizes — so it reaches composite elements, arguments, and comparison operands, not only the assignment position the sibling `nativeIntConstCastType` covers (which keeps handling the out-of-int32-range values folded whole; the cast strings match, so neither re-wraps the other). Two scope restrictions carry over from that sibling: at least one OPERAND must itself fold to a `long` literal — a bare `1 << 40` (both operands small) emits as a 32-bit `1 << 40` whose count C# MASKS to 8, and casting *that* would convert a loud error into a silently wrong value — and the whole value must be int64-exact, so a `uintptr` past int64 range keeps its visible error rather than being masked. Requiring a folded operand also guarantees the *non*-folded operands compute exactly, since a shift is only left unfolded when its value fits int32, which bounds its count below 32. A subexpression that stays inside int32 therefore keeps its readable operator form (`1<<20 + 1` → `(1 << 20) + 1`), and a whole value already past int32 still folds outright (`1<<63 - 1` → `9223372036854775807L`).

Corpus effect: this repaired latent `ulong`-versus-`long` mismatches across crypto/aes, crypto/cipher, database/sql/driver, math/big, net/http, runtime, strconv, sync, and vendored chacha20poly1305, and made math/rand's `Int31n` compute in `uint32` exactly as Go does (it previously computed the same value in `long`). The `1<<31 - 1` / `1<<63 - 1` idiom is pervasive in Go's own `_test.go` files, where the shape is a hard compile blocker. (Guarded by the `ConstSubexprOverflow` behavioral test — int32/int16/uint32/uint64/uintptr/int elements, the int64 no-cast case, in-range controls, and assignment/explicit-conversion/argument positions, values verified vs Go.)

**The narrowing root can be a UNARY node, and the widening fold can be arbitrarily deep.**<!-- 2026-07-25 --> Two shapes escaped the rule above because it only ever looked at a `*ast.BinaryExpr` and only at that node's two *direct* operands.

1. **A negated widened constant roots at a unary node.** go/types types only the ROOT of a constant operator expression and leaves its operands untyped (`updateExprType` stops descending once the node it is retyping is itself constant), so `[]int32{-(1<<31 - 1)}` records `untyped int` on the inner `1<<31 - 1` and `int32` only on the negation. There is no typed *binary* anywhere in the tree to hang the cast on, so nothing narrowed and the element emitted a bare `-(2147483648L - 1)`. strconv's `atoi_test` parseInt32 table — `{"-2147483647", -(1<<31 - 1), nil}` against an `int32` struct field — is exactly this (CS1503). `widenedConstExprCastType` now accepts a unary root too and `convUnaryExpr` applies the cast at its own emission, mirroring `convBinaryExpr`: `(int32)(-(2147483648L - 1))`. `^` takes the same treatment (`(int32)(~(2147483648L - 1))`) and an `int` target narrows to `nint`; the non-constant unary operators (`&x`, `<-ch`, `!b`) are excluded by the existing constant-value and integer-kind guards.
2. **The fold need not be a DIRECT operand.** The operator form is emitted over the operand *renderings*, so a subtree that does not fold itself still renders `long` when one of *its* operands does: in `[]int32{(1<<31 - 1) - 1}` the root's operands are `(1<<31 - 1)` (value in range, unfolded) and `1`, and only the grandchild shift folds — likewise `[]int32{1<<40>>20 - 1}`. `operandRendersWidenedFold` now descends the whole constant subtree instead of testing one level. Descent cannot over-report: because go/types leaves the operands of a constant operator expression untyped, no interior node ever carries a narrowing cast of its own, so exactly one cast is emitted at the root — the guard test pins `(int32)((2147483648L - 1) - 1)`, not a doubled form.

The unary root is also taught to the explicit-conversion path (`int32(-(1<<31 - 1))`), which returns the operand's own cast rather than doubling it — the same `wholeExprIsCastOfType` check that path already applied to a binary operand. (Guarded by the `ConstSubexprOverflow` extension — negated/`^`/deep-fold elements for `int32`, `int`, and an in-range `int16` control, plus a typed assignment, an explicit conversion, a struct-field table entry and two call arguments, values vs Go; counter-proven against the pre-fix converter, whose emission fails to compile with ten CS0266/CS1503 on exactly those positions.)

**A subexpression past INT64 under a NATIVE-WIDTH unsigned target folds with its own `(nuint)` cast.**<!-- 2026-07-20 --> The narrowing above needs the whole value to be int64-exact, and the *fold* that produces its widened operand originally ran only under a plain `uint64` target — a native-width target (`uint`/`uintptr`, and any named type over them) was left with its visible error, since `nuint` has no implicit conversion from `ulong` and the fold could not name the target. Go's arbitrary-precision rule makes this shape ordinary in numeric code: math/big's `nat{0, 0, 1 + 1<<(_W-1), _M ^ (1 << (_W - 1))}` (`int_test.go`'s `TestQuoStepD6`, where `Word` is a named type over `uintptr` and `_W` is 64) has an inner `1 << 63` of 9223372036854775808 — past int64 entirely, so no signed `long` fold can carry it — while each element's own value is representable in `Word`. Left alone, C# computed the element in int32: `1 + (1 << (int)(63))` against a `Word` element (CS0029), and `(nuint)_M ^ (1 << (int)(63))` mixing `nuint` with `int` (CS0019).

The fold now covers `uint64` **and** both native-width spellings — Go `uint` renders as `nuint`, Go `uintptr` as golib's distinct `uintptr` struct — and carries the narrowing itself for the native-width pair, in the same parenthesized form `wholeExprIsCastOfType` recognizes as the `(nint)(…)` arm on the signed side:

| Go | Was emitted | Now |
|---|---|---|
| `[]Word{1 + 1<<63}` (`Word uintptr`) | `1 + (1 << (int)(63))` — CS0029 | `unchecked((nuint)(9223372036854775809UL))` |
| `[]uintptr{_M ^ (1 << 63)}` | `(uintptr)_M ^ ((1 << (int)(63)))` — CS0019 | `unchecked((nuint)(9223372036854775807UL))` |
| `[]uint{1 + 1<<63}` | `1 + (1 << (int)(63))` — CS0029 | `unchecked((nuint)(9223372036854775809UL))` |
| `[]uint64{1 + 1<<63}` | `9223372036854775809UL` | *unchanged* |

The cast is spelled `nuint` for both native-width targets rather than naming the target: it is the primitive C# native unsigned type, and it converts implicitly to golib's `uintptr` struct and to a generated wrapper over `uintptr` alike — so one spelling covers `uint`, `uintptr`, and named types over either, with no target-name synthesis. The `uint64` emission is untouched (it already had an implicit conversion from `ulong`). The `unchecked(…)` wrapper makes the constant narrowing legal without a warning; `wholeExprIsCastOfType` peels it, so enclosing paths still recognize the cast (see [Native and Narrow Integer Types](native-and-narrow-integers.md)). (Guarded by the same `ConstSubexprOverflow` behavioral test, extended with a named-`uintptr` `Word` type plus plain `uintptr`/`uint`/`uint64` elements of the beyond-int64 shape, values verified vs Go.)

**A shift, quotient or remainder of a step past int32 folds under every unsigned target.**<!-- 2026-12-28 --> A sum or a product that leaves `int` is an error in C#, but a shift drops the high bits with no message: `x == 4096*15<<16` compared a `uint32` with a negative `int`, and was false for the value that Go finds equal. An expression of integer literals alone with such a step now folds to its value, `x == unchecked((uint32)(4026531840UL))`. A literal shifted by itself keeps its operators, since it carries the type (`(uint32)3 << 30`), an expression whose steps all fit in `int` keeps them (`1024 * 3 << 4`), and so does a step beside a `long` (`(4294967296L) - 2`). A right shift of such an expression by 32 or more folds too: C# takes the count modulo 32, so `65536<<7>>38` was 131072 where Go has 0. (Guarded by the same `ConstSubexprOverflow` behavioral test, `shiftedSteps`, and by `TestShiftOfAStepPastInt32Folds`.)

**A shift of a literal by a constant count that has a type.**<!-- 2026-12-29 --> The converter writes such a shift as it stands, `1 << (int)(bits)`, and C# computes it in 32 bits. A constant that is a float or a complex number, or holds an integer past `int`, therefore folds to its value whatever the count is: `var f float64 = 1 << bits` with `const bits uint = 40` was 256. Where the count is no constant to C#, because it has a type of the program's own or is a `uintptr`, the shift is an `int` that is computed when the program runs. In a constant of an unsigned type of 32 or 64 bits the literal then takes that type, `(uint32)(3 + ((uint32)1 << (int)(top)))`, and in one of 8 or 16 bits the whole constant takes the cast, `(uint16)((2 * 3 << (int)(top)) + 1)`. A constant without a sign whose steps go below zero, `1 - 1<<top + 40`, folds, since the type would wrap. (Guarded by `ConstSubexprOverflow`, `countsWithAType`, and by `TestShiftByACountWithATypeKeepsGosValue`.)

**A literal past int32 takes the unsigned type of the constant it is part of.**<!-- 2026-12-28 --> go/types gives a type to the whole constant and leaves its operands untyped, so the converter carries the type down to them: through `+`, `-`, `*`, and through `|`, `&`, `^`, `&^`, `%`, `/` of integers and the left side of a shift. `y == 0xF0000000|low` against a `uint64` becomes `y == (uint64)(0xF0000000U | (uint64)low)`. Alone, the literal is an `nint`, which C# neither combines nor compares with a `ulong` (CS0019, CS0034). A shift left past uint32 does not carry the type, since `0x80000000U << 4` loses the high bits in C#'s `uint`: that step is written as its value. A quotient of untyped floats does not either, for its value need not be whole. (Guarded by `ConstSubexprOverflow`, `literalsPastInt32`, and by `TestLiteralPastInt32TakesTheConstantsType`.)

**A widened constant beside a value of a type defined over `uintptr` names that type.**<!-- 2027-01-02 --> Constant arithmetic that C# computes as a `long` takes the cast of its type, `p - ((uintptr)(4294967296L - 1))` for `p - (1<<32 - 1)`. golib's `uintptr` is a struct with operators of its own, so beside a value of `type UP uintptr` that cast leaves C# two operators to choose from (CS9342). The converter writes `x - ((UP)((uintptr)(4294967296L - 1)))`. The inner cast stays, since `UP` has no conversion from a `long`. Where no operator stands beside the constant, `var v UP = 1<<32 - 1`, the one cast to `uintptr` is enough. A constant that says its defined type itself, `U32(1) + (1<<31 - 1)`, takes the cast to that type whatever is under it: `:=` and an `any` have no other source for the type. (Guarded by `DefinedUintptrConstOperand` and by `TestWidenedConstBesideADefinedUintptrNamesTheType`.)

**A constant whose operators C# refuses folds to its value.**<!-- 2026-12-28 --> C# gives each literal and each step a type, and some constants that Go computes have no operator form there: a literal past int32 in an `int32` (`100/0x80000000 + 7`, CS0266), a step below zero beside one in an unsigned type (`(5 - 0x80000003) + 0x80000004`, CS0220), a shift by the width of the type or more of a bitwise expression or in a defined type (`(4096 &^ 1024) >> 9` in a `uint8`, CS0315), a shift by 32 or more beside another step in an unsigned type (`(31 >> 36) << 5`, CS0034), and a bitwise step on an expression that the type does not hold (`(far-1) & 7` with `const far = 1<<40 + 4`, CS0221). Each is written as its value in its type, `(int32)(7L)`, `(uint8)(6UL)`. An expression that C# takes keeps its operators, `1024 >> 3 | 1` and `(uint32)far & 7`. Arithmetic in an 8- or 16-bit type on what is no constant to C#, a shift by the type's width or more, a value of a type of the program's own, or a call such as `min`, keeps them too and takes the cast to the type, `(int16)((((int16)7).Rsh((uint64)30)) - (int16)3)`, because the C# result is an `int`. (Guarded by `ConstSubexprOverflow`, `constSteps` and `narrowSteps`, and by `TestConstantOperatorsThatCSharpRefusesFold`.)

See [Named Numeric Types and Constant Contexts](named-numeric-types.md#named-numeric-types-and-constant-contexts) for how these interact with native-int and named numeric types. See also [example](https://github.com/ritchiecarroll/go2cs/tree/master/src/archived/Examples/Manual%20Tour%20of%20Go%20Conversions/basics/numeric-constants).

## `string()` of an untyped constant reference hops through the default type
`string(utf8.RuneError)` renders the argument as its cross-package Untyped* wrapper property, from which `@string` has no conversion (CS0030).<!-- src/core/unicode/utf8/utf8.cs:17 (`public static UntypedInt RuneError =>`) --> The conversion hops through the constant's DEFAULT Go type first -- exactly Go's conversion semantics; a plain literal is already a C# constant and keeps its direct form:
<!-- source: src/tests/Behavioral/CrossPkgUser/main.cs:214 -->
```csharp
fmt.Println("a" + ((@string)(rune)CrossPkgLib.Sep) + "b");
```
Guarded by `CrossPkgUser` (`string(CrossPkgLib.Sep)`).

## A `:=` from a named untyped constant materializes the default type
`codepoint := unicode.ReplacementChar` must not declare with `var`: the constant renders as its
Untyped* wrapper property (`UntypedInt`/`UntypedFloat`/`UntypedComplex`), so `var` binds the
LOCAL to the wrapper type instead of Go's inferred default type, and a later Go conversion like
`string(codepoint)` fails (CS0030 — no `UntypedInt`→`@string` form; go/types conversions.go). The
declaration materializes the Go-inferred default type instead — exactly Go's `:=` typing:
<!-- illustration: adapted, owed a real excerpt -->
```csharp
rune codepoint = replacementChar;    // NOT `var codepoint = …` (binds UntypedInt)
float64 factor = scale;
```
The gate is an Ident/Selector RHS resolving to a `*types.Const` of untyped NUMERIC kind (int is already
routed to the explicit `nint` form, and string consts to the explicit string path), or a float or complex
constant EXPRESSION that names one: `tau := 2 * math.Pi` declares `float64 tau`, because `UntypedFloat`'s
operators return the wrapper, which would otherwise box as the wrapper at `fmt.Println(tau)` and has no `++`.
Literals and literal-only expressions render as plain C# literals and keep `var`. Applies in both the
single-declaration and the mixed-statement paths, and in a `for` or `if` init clause. (Guarded by the
`UntypedConstDefine` behavioral test — untyped rune and float package constants `:=`-bound then
converted/multiplied, output-compared vs Go — and by `ConstantFidelity`'s declaration rows: `%T`,
`i.(float64)` and `++` on `tau := 2 * math.Pi`, a `for` and an `if` init, and `c := cplx * 2`.)

## A rune literal is a bare C# char where its slot takes one
Go's `'x'` is an untyped rune constant that takes its type from where it is used. C#'s `'x'` is a
`char`, which C# converts implicitly to `int`, `nint`, `long`, `ulong`, `uint`, `ushort`, `float` and
`double`, but not to `byte`, `sbyte` or `short`. So the literal is written three ways, decided from
the type Go's type checker records for the literal and for its slot:

- **A bare `'x'`** where the slot fixes a type C# reaches from `char`: a comparison or arithmetic
  against a non-constant operand of a basic type, and a typed slot (assignment, typed `var`,
  `return` from a declared function, composite-literal element, value or array index key, channel send, case label, argument
  of a non-generic function) whose type is `rune`, `int`, `int64`, `uint`, `uint32`, `uint64`,
  `uint16`, `float32` or `float64`. The operand of a conversion to one of those basic types is bare
  too, so `uint16('c')` reads `(uint16)'c'`.
- **One cast spelled as the target**, `(byte)'x'`, `(int8)'x'` or `(int16)'x'`, in the same typed
  slots of `byte`, `int8` or `int16`, in `append`'s byte elements, and as the operand of `byte('a')`.
  A case comparison of a switch without a tag (or with the tag `true`) takes this form too, against a
  `byte`, `int8` or `int16` operand: C# writes the case as a pattern, `c is (byte)'_'`, and a pattern's
  constant must convert to the operand's type.
- **`(rune)'x'`** everywhere else, where C# would infer, box or overload on a `char`: a `:=` or `var`
  without a type, an `any` or other interface slot, a variadic argument, a builtin such as `max`, a
  generic call, a named type such as `type letter rune`, `uintptr`, an index expression, and
  constant-only expressions. A rune beyond the BMP is no C# `char` and keeps its code point
  ([Astral rune literals](struct-types.md#astral-rune-literals)).
- **A `return` inside a func literal casts to the result type**: `(rune)'a'` for a `rune` result,
  `(uint16)'u'` for a `uint16` one. The literal is a C# lambda, which infers its return type from its
  body when nothing else fixes it, so `var shrink = (rune r) => 'a';` would return a `char`.

Bare, in `rune` slots:

<!-- source: src/tests/Behavioral/RuneLiteralContexts/main.go:62-71 -->
```go
	fmt.Println(takesRune('y'), retRune())
	if r == 'a' && r < 'z' {
		fmt.Println("rune compare")
	}
	switch r {
	case 'a', 'b':
		fmt.Println("rune case")
	}
	digit := byte('7')
	fmt.Println(digit-'0', int(digit-'0'))
```
<!-- source: src/tests/Behavioral/RuneLiteralContexts/main.cs.target:56-67 -->
```csharp
    fmt.Println(takesRune('y'), retRune());
    if (r == 'a' && r < 'z') {
        fmt.Println("rune compare");
    }
    switch (r) {
    case 'a' or 'b': {
        fmt.Println("rune case");
        break;
    }}

    var digit = (byte)'7';
    fmt.Println((byte)(digit - '0'), (nint)((byte)(digit - '0')));
```

Cast to the target, in `byte`, `int8` and `int16` slots:

<!-- source: src/tests/Behavioral/RuneLiteralContexts/main.go:40-51 -->
```go
	var b byte = 'q'
	switch b {
	case 'p', 'q':
		fmt.Println("byte case")
	}
	fmt.Println(isByte('x'), retByte())
	bs := []byte{'h', 'i'}
	bs[0] = 'H'
	bs = append(bs, '!')
	fmt.Println(string(bs))
	var i8 int8 = 'A'
	var i16 int16 = 'B'
```
<!-- source: src/tests/Behavioral/RuneLiteralContexts/main.cs.target:35-48 -->
```csharp
    byte b = (byte)'q';
    switch (b) {
    case (byte)'p' or (byte)'q': {
        fmt.Println("byte case");
        break;
    }}

    fmt.Println(isByte((byte)'x'), retByte());
    var bs = slice<byte>([(byte)'h', (byte)'i']);
    bs[0] = (byte)'H';
    bs = append(bs, (byte)'!');
    fmt.Println((@string)bs);
    int8 i8 = (int8)'A';
    int16 i16 = (int16)'B';
```

Kept, where C# would box or infer a `char`:

<!-- source: src/tests/Behavioral/RuneLiteralContexts/main.go:23-29 -->
```go
	fmt.Println('a')
	fmt.Printf("%T %v\n", 'a', 'a')
	var anyv any = 'w'
	fmt.Printf("%T %v\n", anyv, anyv)

	// Inferred locals stay int32.
	r := 'a'
```
<!-- source: src/tests/Behavioral/RuneLiteralContexts/main.cs.target:21-26 -->
```csharp
    fmt.Println((rune)'a');
    fmt.Printf("%T %v\n"u8, (rune)'a', (rune)'a');
    any anyv = (rune)'w';
    fmt.Printf("%T %v\n"u8, anyv, anyv);

    var r = (rune)'a';
```

**Why.** A bare `char` reads as the Go source does, and in each bare slot C# converts it to exactly
the value Go's constant has there. In a byte-sized slot the `char` does not convert, so the literal
names the slot's type rather than `rune`, which would need a second conversion. Where C# would keep
the `char` as its own type (`var`, a boxing, a generic or builtin call that infers from its
arguments), `fmt` would print a character instead of a number, so the cast stays.

**Limits.** A `const` declaration is unchanged: `const constLit = 'a'` emits
`/* 'a' */ 97`, and an expression of constants only (`'a' - 'A'`) folds to its value. An index
expression (`keys['a']`) keeps `(rune)'a'`.

Guarded by: the `RuneLiteralContexts` behavioral test (every slot above, output compared with Go)
and `TestRuneLiteralForms` in `src/go2cs` (each form and each keep arm by function).
<!-- seat #23 (C1) of the visual-parity train, COORD ruling 2026-10-28: the rule as written in the
     design note, with byte/int8/int16 slots respelled as the target (Q1). Census of std at 1.26.10
     (linux, go/packages, production files): 5,728 literals bare, 265 respelled, 1,690 kept. A net10
     probe confirmed char converts implicitly to nint/long/ulong/uint/ushort/float/double and not to
     byte/sbyte/short, and that `case 'A' or 'B'` compiles on int, nint, uint and ulong.
     2026-10-28: batch 80's go2cs.slnx build read CS1503 on FuncLitUntypedConstReturn's
     `var shrink = (rune r) => 'a';` (a Func<rune, char>). A func literal's return now spells its result
     type; the RuneLiteralContexts natural-type arms read a stack overflow under the bare form and match
     Go under the fix. Source census at 1.26.10: no production func literal in std returns a rune
     literal (four test files and one cmd file do). The same day the three-target build of the -stdlib
     emission read CS0266 on `case s[i] == '_':` in internal/strconv and `case b >= '0' && …` in
     internal/cpu (darwin): a tagless switch's case is a C# pattern. With the case rule all three targets
     build with 0 errors. -->

## A computed untyped float constant materializes at its destination's float width
A named untyped constant can still need its `Untyped*` wrapper because another use demands a different
type. When that name participates in a computed float constant, C# must not evaluate the expression
through the wrapper's arithmetic operators:
```go
const repetitions = 100000
var loopBound int = repetitions
mean := .5 * repetitions
var quarterMean float64 = .25 * repetitions
```
The wrapper form makes C# overload resolution prefer `UntypedInt.operator*`, converting `.5` or `.25`
to an integer and truncating it to zero before the result reaches the float local. The converter instead
folds the exact Go constant expression once at the destination's resolved `float32` or `float64` width.
An explicitly typed destination is visible on the expression itself; for a new `:=` local, go/types keeps
the RHS untyped and records the default type on the declared identifier, so the declaration edge supplies
that width. A float expression naming only untyped FLOAT constants folds in every position (a `var`, an
assignment, an argument, a `return`, a composite literal's element, an interface slot and a `:=`), but only where
the emitted arithmetic would land on a different double than Go's constant, the rule the literal-only fold has:
`UntypedFloat` holds each constant's double and its operators round each step, so `a1 + b2` with `a1 = 0.1`,
`b2 = 0.2` steps to `0.30000000000000004` and folds to `0.3`, and `math.Ln2 / math.Ln10` folds to Go's
`0.3010299956639812`, while `math.Pi / 2` and `2 * math.Pi` step to Go's double and keep the form Go wrote. Both
paths reuse the same named-constant fold and leave bare references, non-float constants, and expressions without
a wrapper-emitted named constant unchanged. A folded constant of a NAMED float type keeps the type with a cast
(`((Radians)(/* … */ …D))`), so in an `any` slot its `String` method still runs and `%T` names it. A sign over a
computed constant folds whole by the same rule (`-(a1 + b2)` is `-0.3`); a sign over a bare reference
(`-math.MaxFloat64`) is exact already and keeps its form. Guarded by `UntypedConstDefine` and `ConstantFidelity`
(`g == 0.3`, one row per position, the named and signed rows, and near misses that keep their form);
`hash/maphash`'s 100,000-sample SMHasher avalanche bounds are the corpus witness.

## A named untyped float constant in a float32 slot is Go's float32, rounded once
A named untyped float constant renders as an `UntypedFloat` holding its double, so a float32 slot (`float32(c)`,
`var f float32 = c`, a float32 argument or field) rounds it twice: exact to double, then double to float32. Go
rounds the exact constant to float32 once, and the two differ where the double lands on a float32 tie the exact
value does not sit on. `tie` below is `1 + 2^-24 + 2^-60`, whose double is the float32 tie `1 + 2^-24`; that rounds
to even, 1, where Go's single rounding gives `1 + 2^-23`, printed `1.0000001`:
<!-- source: src/tests/Behavioral/Float32AndWideConstants/main.go:7-55 -->
```go
const tie = 1 + 1.0/(1<<24) + 1.0/(1<<60)
…
	var f float32 = tie
```
<!-- source: src/tests/Behavioral/Float32AndWideConstants/main.cs.target:79 -->
```csharp
    float32 f = /* tie */ 1.0000001F;
```
Only there does the reference fold to Go's float32 literal, with its name in a comment; every other reference keeps
its form (`float32 e = easy;`), and a type defined over float32 keeps its type with a cast. The same holds for any
constant expression over a named untyped constant in a float32 slot, not only a bare reference: a conversion
(`float32 g = /* float32(tie) */ 1.0000001F;`), a sign (`float32 e2 = /* -tie */ -1.0000001F;`), and a named
constant past 64 bits, which has no double to round twice and goes in as Go's float32
(`float32 i2 = /* wide */ 1.1805918e+21F;` for `wide = 1<<70 + 1<<46 + 1`). Where the emitted expression already
gives Go's value it keeps its form, and so does a bare untyped integer reference within 64 bits, which converts
from its long once, as Go does. A constant typed as a type parameter holding a float32 kind is the generic case
([generic-constraints.md](generic-constraints.md), the two-value `ConvertToType`). Guarded by
`Float32AndWideConstants` (a `var`, a conversion, a defined type, an argument, a sign and a constant past 64 bits,
with a near miss whose double rounds to the same float32), values vs Go.

## An untyped constant beside a complex value is cast to that value's type

golib's `UntypedComplex`, which holds a named complex constant, converts both to and from `complex128`, and so does the
struct of a defined complex type. An operator between two such operands is ambiguous in C# (CS9342). Go gives the
constant the other operand's type, and the converter writes that type as a cast, in an operator, a compound assignment
and a `case` label:

```go
const magic = 1 + 2i
type C complex128

ok := x == magic   // x is a complex128
c = c * 2i         // c is a C
```
<!-- illustration: two lines in the form the row ComplexConstOperand emits -->
```csharp
var ok = x == (complex128)magic;
c = c * (C)2D.i();
```

A real literal beside a plain `complex128` takes the cast too in a sum, in a product and on the left of a difference:
`x * 2` is `x * (complex128)2D`. .NET's operators over a `Complex` and a `double` leave out the constant's imaginary
part, and that zero decides the sign of a zero and gives `NaN` beside an infinity. `x - 2D`, `x == 2D`, an imaginary
literal and a real literal beside `complex64` or a defined type (`c * 2D`) need no cast. (Row `ComplexConstOperand`.)

## `complex()` over a NAMED untyped constant pins the element width
golib's `complex` builtin is overloaded on element width — `complex(float32, float32) => complex64`,
`complex(float64, float64) => complex128` — and `UntypedFloat` converts implicitly to **both**. C#
then applies its better-conversion-target rule, which prefers the **narrower** target (`float32`
converts to `float64`, not the reverse), so a `complex128` the Go checker typed as such was silently
constructed at float32 width:

```go
const maxFloat32 = 3.40282346638528859811704183484516925440e+38
over := complex(maxFloat32*2, maxFloat32*2)     // complex128, 6.805646932770577e+38
```
<!-- source: src/tests/Behavioral/ComplexConstContext/main.cs:52 -->
```csharp
complex128 over = complex((float64)(maxFloat32 * 2D), (float64)(maxFloat32 * 2D));
```

Without the casts `over` is `(+Inf+Infi)` — and `encoding/gob`'s `TestOverflow` then found nothing
out of complex64's range to reject, because `float32FromBits` accepts +Inf at either width. A
LITERAL argument never had the problem: the untyped-const analysis records the call's element type
as the argument's context and `convBasicLit` renders the `F`/`D` suffix from it (`complex(1.5D,
2.5D)`). A **named** untyped const (`Δmath.MaxFloat32`), or a constant expression over one, renders
as the `UntypedFloat` symbol and cannot carry a width — so exactly those calls pin their untyped
arguments explicitly, at the element width Go's own typing gives the call
(`complexCallElementType`, resolving an untyped-complex-constant call through its recorded context
and Go's `complex128` default). A MIXED call needs nothing and gets nothing: `complex(g, half)` with
`g` a `float64` was always unambiguous, since `float64` has no implicit conversion to `float32`.

**The rule cannot be expressed from golib's side, and the attempt is instructive.** Naming the
untyped pair explicitly (`complex(UntypedFloat, UntypedFloat) => complex128`) makes every MIXED call
ambiguous — `complex(0D, gHalfPi)` has the float64 overload better on the first operand and the
untyped one better on the second, so neither wins (CS0121). Completing all four width pairings does
not rescue it either: `UntypedFloat` converts implicitly in **both directions** with `float32` and
`float64`, so for an operand that is neither — `complex(7/2, 0D)`, an `int` — no candidate is
strictly better and the ambiguity simply moves. Overload resolution has no way to say "prefer the
width the *call* was typed at"; only the emitter knows that.

Corpus footprint: **zero**. The trigger is a named-untyped-const operand, and no `complex()` call in
the standard library (math/cmplx included) has one — every corpus site is either width-pinned
literals or has a typed operand. Guarded by the extended `ComplexConstContext` (the overflow pair,
its float32-range question, a named-untyped-const pair in both a complex128 and an explicit
complex64 context, and the mixed call that must stay unchanged; neuter-proven — with the arm removed
the guard's `over` prints `(+Inf+Infi)` and `over-fits-float32 true` where Go says `false`).

`real` and `imag` of an untyped constant have the same two overloads, so the operand is cast to the complex type of the
call's own float type (`constantComplexPart`). Without the cast `fmt.Println(real(third))` printed a `float32`:

<!-- source: src/tests/Behavioral/ComplexConstantParts/main.cs.target:18 -->
```csharp
    show(real((complex128)third));
```

Guarded by: `ComplexConstantParts` (output compared with Go).

## A named untyped integer constant beside a FLOAT operand compares and computes as a float
Go converts an untyped constant to the other operand's type, so `f >= math.MaxUint64` compares two
`float64`s and `f * c` multiplies two. The converter emits both as written —
`f >= Δmath.MaxUint64` — against the constant's `UntypedInt` wrapper, and golib makes C# pick the
built-in float operator:

- **The C# rule.** A user-defined operator is chosen whenever an implicit conversion reaches its operand
  type; only when none applies does C# consider the built-in operators. `UntypedInt` once converted
  implicitly **from** `float32`/`float64`/`complex64`/`complex128`, so `f >= c` ran
  `UntypedInt.operator>=` on `(int64)f` — saturated at 2^63, a fraction truncated. go-humanize's
  `ParseBytes` overflow guard (`if f >= math.MaxUint64`) never fired, and `0.5 * c` read `0`.
- **The rule now.** Those four conversions are `explicit`. No `UntypedInt` operator applies to a float
  operand, so C# uses the float operator through the implicit `UntypedInt` → float conversion, which
  rounds the constant to the float the way Go converts it. Nothing in the converted standard library
  relied on the implicit form (it builds on windows, linux and darwin unchanged), and no emission moves.
- **Not affected in practice:** math's `x >= reduceThreshold` (Sin, Cos, Sincos, Tan). The truncation
  saturates for huge `x`, and the threshold is a small integer, so the comparison agreed with Go there.
- **The siblings take the opposite fix: a cast at the comparison.** `UntypedFloat` and `UntypedComplex`
  keep an implicit conversion from `float64` (constant initializers such as `=> 3.14` need it), and C#
  chains a built-in widening into it, so making the narrower conversions explicit closes nothing: a
  `float32` operand would still compare against an unrounded `UntypedFloat` in double. The converter
  instead casts a bare named untyped float or complex constant to the other operand's type when that
  type is one a double cannot hold exactly — `float32`, `complex64`, or a 64-bit or native integer —
  the same cast arithmetic beside such a constant already takes:

```go
const tenth = 0.1
const twoTo53 = 9007199254740992.0
f <= tenth      // float32: true, tenth rounds to float32 first
big > twoTo53   // int64 2^53+1: true, compared as integers
```
<!-- illustration: not converter output -->
```csharp
f <= (float32)tenth
big > (int64)twoTo53
```

  A `float64` or narrower-integer operand keeps the bare reference (double holds it exactly), and an
  untyped INTEGER constant is out of scope: its BigInteger-backed form is already cast at the reference.

Guarded by `UntypedIntFloatOperandTests` (GolibTests: 2^64 against `MaxUint64`, a fraction against 0,
`0.5 * 3`) and the `FloatCompareUntypedMaxUint64` behavioral project; `MathHugeArgReduction` stands
guard over the trigonometric reduction at 2^63, 2^64 and 1e300; `UntypedFloatTypedCompare` guards the
comparison cast (float32 and 64-bit integer operands, with arithmetic, literal, computed-constant and
float64 controls).

## Arithmetic around a named untyped integer constant that leaves int64 folds to Go's value
Go evaluates a constant expression exactly, at compile time, in arbitrary precision. A named untyped
integer constant renders as golib's `UntypedInt`, whose operators run at RUN time on an `int64`: they
wrap `+ - *`, truncate `/` and `%` on the signed bits, and mask a shift count to six bits. Most constant
arithmetic never leaves int64, or wraps back to Go's bits (`maxUint64 - 1`), and keeps its operators.
When the int64 evaluation reaches a different value than Go's constant, the converter emits Go's value
with the Go text beside it, typed to the expression the way the float-operand fold above types it:

```go
const maxUint64 = 1<<64 - 1
var quotients = [3]uint64{maxUint64 / 5, maxUint64 / 5 / 5, maxUint64/10 + 1}

const div1e8m = 0xc767074b22e90e21
_ = assert[(div1e8m*5*5*5*5*5*5*5*5)%(1<<64)-1]  // a compile-time assert: the index is 0
```
<!-- source: src/tests/Behavioral/UntypedIntExactConstArithmetic/UntypedIntExactConstArithmetic.cs:15, 26 -->
```csharp
internal static array<uint64> quotients = array<uint64>([/* maxUint64 / 5 */ 3689348814741910323UL, /* maxUint64 / 5 / 5 */ 737869762948382064UL, /* maxUint64/10 + 1 */ 1844674407370955162UL]);
…
_ = assert[(nint)(/* (div1e8m*5*5*5*5*5*5*5*5)%(1<<64) - 1 */ 0L)];
```

- **What it cost.** Go 1.26's `internal/strconv` writes both shapes. As `UntypedInt` arithmetic,
  `maxUint64 / 5` was `-1 / 5`, which is 0, and `1 << 64` was 1, so the assert's index was -1. The
  shortest float formatter (`dboxFtoa64` → `trimZeros`) runs that assert, so every `%v` of a `float64`
  that reached it panicked with `index out of range [-1]`.
- **The decision is a model, not a spelling.** `untypedIntEvaluationDiffers` evaluates the expression
  with `UntypedInt`'s own operator semantics over the exact values go/types records, and compares the
  low 64 bits with Go's constant. It runs only where the expression names an untyped integer constant,
  because that is what makes the arithmetic around it `UntypedInt`. Literal-only arithmetic is already
  folded where C# would overflow, and arithmetic over typed operands runs in the operand's own C# type.
- **Readability.** A folded site keeps its Go expression in the comment. An expression whose int64
  evaluation is already right keeps its operators, so the fold appears only where the operators would
  compute the wrong number.

Guarded by `TestUntypedIntArithmeticThatLeavesInt64FoldsToGoValue` (converter: the quotient, the assert,
and the wrap-equal and in-range controls) and the `UntypedIntExactConstArithmetic` behavioral project
(the quotient table, a named-type mask table, `trimZeros`' four asserts, and shortest float output).

## A constant step that no 64-bit type holds folds to Go's value
An untyped constant expression may pass through a value larger than any C# integer on its way to a small
result. C# has no literal for `1 << 100` and no operator that computes it: the shift ran on an `int` with
the count masked to five bits, so `(1 << 100) >> 98` printed 0 where Go prints 4. An expression with such
a step folds to Go's value, in the type go/types gives it:

<!-- source: src/tests/Behavioral/ConstStepPastInt64/main.go:15, 32-33 -->
```go
fmt.Println("b1", (1<<100)>>98, (1<<64)>>60, (1<<64)%1000, (1<<65-1)&0xff)
…
show("g4", (1<<100)>>98)
show("g5", int8((1<<100)>>98))
```
<!-- source: src/tests/Behavioral/ConstStepPastInt64/main.cs.target:16, 33-34 -->
```csharp
fmt.Println("b1", (nint)(4L), (nint)(16L), (nint)(616L), (nint)(255L));
…
show("g4", (nint)(4L));
show("g5", (int8)((int8)(4L)));
```

- **Only that step folds.** A step that fits in 64 bits is rendered as a 64-bit literal and the operators
  around it stay: `(1 << 40) >> 38` is `(1099511627776L) >> 38`, and `-(1 << 40)` is `-(1099511627776L)`.
- **Literals only.** The fold is for an expression written in literals alone. One that names an untyped
  constant keeps its operators: the constant is an `UntypedInt`, whose arithmetic holds the wider value
  (the section above).
- **In a float or complex slot, names too.** With `const far = 1<<40 + 4`, `f + far<<40` is `f + /* far << 40 */ 1.2089258196190272e+24D`:
  `foldedStepOutOfReach` folds a typed constant expression with a step past 64 bits, or with an operator on whole
  numbers whose operand C# has as a float (`3.0 << 31`). The programs `ConstSubexprOverflow` and
  `ComplexConstOperand` run the forms.
- **Every target.** The fold carries the target's type: `nint` for an `int`, a width cast for `int8`,
  `int16` and `int32`, the `(T)(…)` form for a named integer, `unchecked((uint32)(…UL))` for a narrow
  unsigned target, and a float literal in a float slot (`float64(1 << 70 >> 68)` is `(float64)(4D)`).
- **A unary root too.** `-(1 << 64) >> 60` and `var min int64 = -(1 << 63)` fold from the unary
  expression, where the operand alone has no rendering.
  The sign stays written where both its operand and its result fit `int64`: `-(1<<63 - 1)` folds the
  operand alone and reads `-(9223372036854775807L)`.

Guarded by `TestConstantStepPastInt64FoldsToGoValue` and the `ConstStepPastInt64` behavioral project.
<!-- overflowingConstLiteral (stepUnrenderable), floatContextConstLiteral and convUnaryExpr, all keyed on
     constExprHasBeyondInt64UntypedOperatorSubexpr. C4's measurement on the T39 tree, COORD 223407Z
     2026-12-21: the b1 line printed 0 0 1 1 and was emitted as (1 << 100).Rsh(98). -->

## Literal arithmetic the C# compiler refuses folds to Go's value
Go evaluates constant arithmetic exactly and then checks the result against the target. C# types each
literal first and checks every step in that type, so some arithmetic that is legal in Go does not compile
when it is written out operator by operator. Each shape below folds, and the forms beside it that C#
accepts keep the Go text:

<!-- source: src/tests/Behavioral/ConstExprCSharpRefuses/main.go:25-29 -->
```go
var min int64 = -(1 << 63)
var h uint64 = 0xffffffff * 0xffffffff
var sum uint64 = 4000000000 + 4000000000
var x uint32 = (1 << 64) >> 40
var fl = 1.0 << 3
```
<!-- source: src/tests/Behavioral/ConstExprCSharpRefuses/main.cs.target:23-27 -->
```csharp
internal static int64 min = -9223372036854775808L;
internal static uint64 h = 18446744065119617025UL;
internal static uint64 sum = 8000000000UL;
internal static uint32 x = unchecked((uint32)(16777216UL));
internal static nint fl = (1 << 3);
```

| Go | C# refused | Why |
|:--|:--|:--|
| `-(1 << 63)` to an `int64` | CS0220 | `1 << 63` is not an `int64`; only the negated value is |
| `0xffffffff * 0xffffffff`, `4000000000 + 4000000000` to a `uint64` | CS0220 | both literals are `uint`, and the step overflows `uint` |
| `(1 << 64) >> 40` to a `uint32`, or to a named `uint32` | CS0266, CS0019 | the step has no C# type |
| `1.0 << 3` | CS0019 | C# has no shift on a `double`; the operand renders as the integer it is |

`var keep uint64 = 0xffffffff - 1` stays `0xffffffffU - 1`, and `var keep2 uint64 = 1<<32 - 1` stays
`(uint64)(4294967296L - 1)`: each step fits the type its literals take. A float literal that is the left operand of
a NON-constant shift (`1.0 << s`) is unchanged; go/types gives it the shift's integer type.

Guarded by `TestLiteralArithmeticCSharpRefusesFolds` and the `ConstExprCSharpRefuses` behavioral project.
<!-- uintLiteralArithmeticOverflowsUint32, constExprOperandExceeds (an operand past uint64 exceeds every
     limit), floatLiteralShiftOperand, and the named narrow-unsigned arm of overflowingConstLiteral. -->

## A constant operand that leads with a sign is parenthesized under its cast
Go's `x := -8 & 0xff` is an `int`, and each operand of a bitwise operator takes the `nint` cast. In C#
`(nint)-8` is not a cast of minus eight: it is the name `nint` minus 8 (CS0075), so no such expression
compiled. The left operand is parenthesized, as the right one already was:

<!-- source: src/tests/Behavioral/ConstSignLedOperand/main.go:20-22 -->
```go
x := -8 & 0xff
fmt.Println("n1", x, -7^3, []int{-1 & 7})
fmt.Println("n2", (-7)&3, -(7)&3, n&(-8|3), -7&n)
```
<!-- source: src/tests/Behavioral/ConstSignLedOperand/main.cs.target:17-19 -->
```csharp
nint x = (nint)((nint)(-8) & 0xff);
fmt.Println("n1", x, (nint)((nint)(-7) ^ 3), slice<nint>([(nint)((nint)(-1) & 7)]));
fmt.Println("n2", (nint)((nint)(-7) & 3), (nint)((nint)(-(7)) & 3), n & (nint)((nint)((nint)(-8) | 3)), (nint)(-7) & n);
```

An `int32` or `int64` target (`int32 i32 = (int32)(-8 & 0xff);`), a negated variable and a named constant
were right before and are unchanged.

**The `int64` minimum as an operand.** `-0x8000000000000000` alone was right. As the operand of a shift or
of any other operator it was a minus sign on a `ulong` literal (CS0023). It renders as the signed literal
under Go's `int`, through parentheses too, and `-(2147483648)` to an `int32` (CS0266) is the plain literal:

<!-- source: src/tests/Behavioral/ConstSignLedOperand/main.go:58, 62-63 -->
```go
show("m5", -0x8000000000000000>>63)
…
var m32 int32 = -(2147483648)
var m64 int64 = -(9223372036854775808)
```
<!-- source: src/tests/Behavioral/ConstSignLedOperand/main.cs.target:57, 61-62 -->
```csharp
show("m5", (nint)(unchecked((nint)(-9223372036854775808L)) >> 63));
…
int32 m32 = -2147483648;
int64 m64 = -9223372036854775808L;
```

Guarded by `TestSignLedConstantOperandIsParenthesized`, `TestInt64MinimumOperandRendersSigned` and the
`ConstSignLedOperand` and `NegativeConstOperand` behavioral projects.
<!-- convBinaryExpr.go, the native-int bitwise block, through castOfSigned (parityOperatorEmission.go), which
     claude/c3-negative-operand-cast landed first with NegativeConstOperand; this seat's own edit of that
     line was dropped when the two met. convUnaryExpr.go, the MinInt64 arm (ast.Unparen, and
     the untyped operand takes the Go-int form). C4's finding 27 on the T39 tree, COORD 231243Z 2026-12-21;
     the published 1.26.11.1 converter wrote the same text. -->

## A constant right shift is taken at the width of its operand
Go shifts a constant exactly and converts the result afterwards. C# differs in two ways. It masks a shift
count to the operand's width, so `300 >> 40` on an `int` is `300 >> 8`: 1 where Go has 0. And a cast
applied to the operand before the shift discards the bits the shift was about to bring down:
`var s8 int8 = 0x4000000000000000 >> 60` shifted `(int8)0x4000000000000000`, which is 0 where Go has 4,
and `var hi int16 = 0x12345678 >> 16` did not compile (CS0221). Where either applies, the shift is golib's
`Rsh` on the literal at its own width, and the result takes the target's cast:

<!-- source: src/tests/Behavioral/ConstShiftAtOperandWidth/main.go:27-45 -->
```go
var s8 int8 = 0x4000000000000000 >> 60
…
var a int = 300 >> 40
…
var h D = 0x7F00 >> 40
```
<!-- source: src/tests/Behavioral/ConstShiftAtOperandWidth/main.cs.target:23-41 -->
```csharp
int8 s8 = (int8)((unchecked((nint)0x4000000000000000L)).Rsh((uint64)60));
…
nint a = ((300).Rsh((uint64)40));
…
D h = (D)(int16)((0x7F00).Rsh((uint64)40));
```

`Rsh` answers a count that reaches the width as Go does: 0, or -1 for a negative operand.

- **A named untyped constant shifts as an `int64`.** With `const big = 1 << 62`, `var c1 int8 = big >> 60`
  is `(int8)(((int64)(big)).Rsh((uint64)60))`.
- **A named constant that a `uint32` does not hold is shifted as it is**, and the result takes the type: with
  `const past = 1<<40 + 5`, `var u1 uint32 = past >> 9` is `(uint32)(past >> 9)`. The cast stood on the operand
  before, `(uint32)past >> 9`, and dropped the bits the shift was about to bring down. So is every named constant
  that is shifted by 32 or more into a defined type over `uint32`: `var u4 M = less >> 40` is `(M)(uint32)(less >> 40)`,
  since C# takes the count of a 32-bit shift modulo 32.<!-- 2026-12-28 -->
- **Where C# already computes Go's value the Go text stays.** A count below the operand's width
  (`300 >> 8`, `0x100000000 >> 40`), and a 64-bit target, whose cast widens the operand before the shift:
  `var b int64 = 300 >> 40` is `((int64)300 >> 40)`.
- **A unary root over such a shift folds** when its operand is outside an unsigned target's range:
  `var ub uint8 = -(-0x4000000000000000 >> 60)` is `unchecked((uint8)(4UL))` (it was CS0266;
  `ConstExprCSharpRefuses` main.go:75, main.cs.target:73).

Guarded by `TestConstantRightShiftKeepsTheOperandsWidth` and the `ConstShiftAtOperandWidth` behavioral
project.
<!-- convBinaryExpr.go constShiftOperandOutsideType, constShiftReceiverAtOwnWidth and constRshMaskedReceiver;
     convUnaryExpr.go narrowUnsignedConstOperandExceeds. Found by the seat's own probes, 2026-12-22. Silent at
     2fb0f65ac8, read in the emission: `int8 l = ((int8)unchecked((nint)0x4000000000000000L)).Rsh((uint64)60)`
     and `(nint)(300 >> 40)`. -->

## A float literal that holds an integer is an integer in an integer context

<!-- 2026-12-22, claude/p3-constants-followup, COORD 20261222T113650Z item 5. Before this,
`var t uint64 = 123456789.0 * 1000` emitted `123456789 * 1000`, C# int arithmetic that overflows (CS0220). -->
Go lets a float literal stand for an integer constant when its value is one: `123456789.0 * 1000` is the integer
123456789000 in a `uint64` declaration. The literal renders as its integer in that context, so the product was
C# `int` arithmetic, which the C# compiler refuses when it overflows. The rule that folds literal arithmetic past
`int32` reads such a float literal as the integer it holds:

<!-- source: src/tests/Behavioral/ConstFloatLiteralUnsignedOverflow/main.go:9-13 -->
```go
	var a uint64 = 123456789.0 * 1000
	var b uint32 = 65536.0 * 65535
	var c uint64 = 1e9 * 1000
	var d uint = 123456789 * 1000.0
	var e uintptr = 2e9 + 2e9
```
<!-- source: src/tests/Behavioral/ConstFloatLiteralUnsignedOverflow/main.cs.target:8-12 -->
```csharp
    uint64 a = 123456789000UL;
    uint32 b = unchecked((uint32)(4294901760UL));
    uint64 c = 1000000000000UL;
    nuint d = unchecked((nuint)(123456789000UL));
    uintptr e = (nuint)(/* 2e9 + 2e9 */ 4000000000UL);
```

A product that stays within `int32` keeps its operators (`var a uint64 = 3.0 + 4` is `uint64 a = 3 + 4;`), and a
float context keeps the float literals (`float64 c = 123456789.0D * 1000D;`).

(Guarded by `ConstFloatLiteralUnsignedOverflow`: declarations, conversions and arguments at `uint64`, `uint32`,
`uint` and `uintptr`, the signed forms, and the in-range controls, output-compared vs Go.)
<!-- src/go2cs/convBinaryExpr.go smallLiteralArithmeticOverflowsInt32; unit test
TestConstantTakesTheIntegerItsContextNeeds. -->

## `^` keeps an integer operand in a float context

<!-- 2026-12-22, claude/p3-constants-followup, COORD 20261222T113650Z item 6. Before this, `var t float32 = ^0`
emitted `~0F` (CS0023: `~` cannot be applied to a float). -->
An untyped constant in a float context has its literals suffixed as floats. Go's `^` takes an integer constant
whatever the context: `var t float32 = ^0` complements the integer 0 and converts -1. So the float context stops
at a `^`, and its operand stays an integer that C# converts after the complement:

<!-- source: src/tests/Behavioral/ConstComplementFloatContext/main.go:9-13 -->
```go
	var a float32 = ^0
	var b float64 = ^0
	var c float64 = ^5 + 1
	var d float32 = -(^0)
	var e float64 = ^0 * 2.5
```
<!-- source: src/tests/Behavioral/ConstComplementFloatContext/main.cs.target:8-12 -->
```csharp
    float32 a = ~0;
    float64 b = ~0;
    float64 c = ~5 + 1D;
    float32 d = -(~0);
    float64 e = /* ^0 * 2.5 */ -2.5D;
```

An operand past `int32` keeps the integer rendering it has elsewhere (`^0xFFFFFFFF` is
`~unchecked((nint)0xFFFFFFFFL)`), so the complement is the signed one Go computes.

(Guarded by `ConstComplementFloatContext`: `float32`, `float64` and `complex128` declarations, conversions,
arguments, operands past `int32`, and the integer contexts that were already right, output-compared vs Go.)
<!-- src/go2cs/untypedConstOperations.go propagateUntypedConstContext, the unary case. -->

## A defined narrow unsigned type folds a step that is past `uint32`

<!-- 2026-12-22, claude/p3-constants-followup, COORD 20261222T113650Z item 7. Before this,
`var t Kind = (1 << 40) >> 38` with `type Kind uint8` emitted a `long` shifted by a `ulong` (CS0019). -->
The rule under "A constant expression whose SUBexpression overflows the target type" folds an expression of a
defined `uint8`, `uint16` or `uint32` type when a small-literal step overflows. A step whose operand is itself
past `uint32`, such as `1 << 40`, was left as operators, and its rendering mixed `long` and `ulong`. The whole
expression now folds to Go's value under the type's cast:

<!-- source: src/tests/Behavioral/ConstDefinedNarrowWideStep/main.go:15-19 -->
```go
	var a Kind = (1 << 40) >> 38
	var b Kind = 1 << 40 >> 38
	var c Port = (1 << 40) >> 30
	var d Mode = (1 << 40) / 1024
	var e Kind = (1<<40 - 1) & 0xF0
```
<!-- source: src/tests/Behavioral/ConstDefinedNarrowWideStep/main.cs.target:14-18 -->
```csharp
    Kind a = (Kind)(4UL);
    Kind b = (Kind)(4UL);
    Port c = (Port)(1024UL);
    Mode d = (Mode)(1073741824UL);
    Kind e = (Kind)(240UL);
```

An expression whose every step fits keeps its operators: `var a Kind = (1 << 4) >> 2` is
`Kind a = ((1 << 4) >> 2);`.

(Guarded by `ConstDefinedNarrowWideStep`: declarations, conversions and arguments at defined `uint8`, `uint16`
and `uint32` types, the predeclared types beside them, and the small controls, output-compared vs Go.)
<!-- src/go2cs/convBinaryExpr.go overflowingConstLiteral, the named narrow-unsigned arm
(constExprOperandExceeds). -->

## A constant of a defined type over `uint` or `uintptr` past `uint32` is spelled `UL`

<!-- 2026-12-22, claude/p3-constants-followup, COORD 20261222T113650Z item 8. Before this,
`const c = word * 5000000000` with `type Word uint` emitted `unchecked((Word)15000000000)` (CS0030: no
conversion from `long`). -->
A constant declaration of a defined type folds to its value under the type's cast. A defined type over Go `uint`
or `uintptr` converts from C#'s `nuint`, and C# types a decimal literal past `uint32` that fits `int64` as
`long`, which does not convert. With the `UL` suffix the literal is a `ulong`, which narrows to `nuint`, as a
literal past `int64` already does:

<!-- source: src/tests/Behavioral/ConstDefinedUintBeyondUint32/main.go:19, 35 -->
```go
const product = word * 5000000000
…
const addrProduct = addr * 5000000000
```
<!-- source: src/tests/Behavioral/ConstDefinedUintBeyondUint32/main.cs.target:19, 35 -->
```csharp
internal static Word product => /* word * 5000000000 */ unchecked((Word)15000000000UL);
…
internal static Addr addrProduct => /* addr * 5000000000 */ unchecked((Addr)15000000000UL);
```

A value within `uint32` keeps the bare literal (`small => /* word * 5 */ 15;`), and a defined type over
`uint64` is unchanged, because it converts from `long`.

(Guarded by `ConstDefinedUintBeyondUint32`: products, sums, shifts and conversions of defined `uint`, `uint64`
and `uintptr` constants, with the small and the past-`int64` values beside them, output-compared vs Go.)
<!-- src/go2cs/visitValueSpec.go definedUintConstNeedsULongLiteral; unit test
TestDefinedUintConstantPastUint32IsUnsigned. -->

<!-- Docs review 2026-10-22: point-in-time figures moved out of the prose (not re-measured by any guard).
     Named-const float fold (2026-07-18): math 68 -> 73 / 77 by folding 34 sites.
     Directly float-typed int literal (2026-07-20): behavioral A/B footprint 15 projects.
     Native-width beyond-int64 fold (2026-07-20): CNR byte-identical across all 434 behavioral projects;
     the fold then emitted (nuint)(…UL) without unchecked. -->

---

[← Compiled Library versus Source Code](compiled-library-vs-source.md) · [Index](README.md) · [Native and Narrow Integer Types →](native-and-narrow-integers.md)
