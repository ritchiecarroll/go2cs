# Native and Narrow Integer Types

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#native-and-narrow-integer-types)

In Go the `int` and `uint` types are sized according to the platform build target, i.e., 32-bit or 64-bit. C#'s `int`/`uint` are always 32-bit and `long`/`ulong` are always 64-bit. As of C# 9.0, native-sized integer types exist that behave exactly like their Go counterparts: [`nint` and `nuint`](https://docs.microsoft.com/en-us/dotnet/csharp/whats-new/csharp-9#performance-and-interop). The converter maps Go `int` → `nint` and Go `uint` → `nuint`; `uintptr` maps to golib's distinct `uintptr` struct, which holds a `nuint` (see [Constant Values](constants.md#a-constant-c-cannot-declare-const-is-a-get-only-property-not-a-static-readonly-field)). The fixed-width Go types (`int8/16/32/64`, `uint8/16/32/64`, `byte`, `rune`) are kept as readable C# aliases of the same name (e.g. `global using uint16 = System.UInt16;`).

**Narrow-integer arithmetic.** A subtle semantic gap: Go evaluates arithmetic on a sub-`int`-width integer (`int8`/`uint8`/`int16`/`uint16`) at that operand's own width, with overflow **wrapping** — `var a, b uint8 = 200, 100; a + b` is `44` (300 mod 256). C#, however, **promotes** arithmetic on `byte`/`sbyte`/`short`/`ushort` to `int`, so `a + b` is `300` and is *not* implicitly assignable back to the narrow type. Where a narrow-arithmetic result is used in a context that requires the narrow type — e.g. passed to a narrow-typed parameter — the converter emits an explicit cast back to that type, which both compiles (the implicit `int`→narrow conversion is rejected, CS1503) and restores Go's wrapping:

<!-- illustration: not converter output -->
```csharp
takeU8((uint8)(a + b));   // Go take(a + b), a/b uint8 → 44 (wraps), not 300
takeU8((uint8)((uint8)(~a)));   // Go take(^a) → 55
```

The same cast applies in the **assignment** context — a narrow-arithmetic value assigned to a narrow variable, array/slice element, or struct field (`y := a + b; y = y + 1; arr[0] = a + b; bx.b = a + b`) — and in the **declaration** context — a typed-var initializer (`var z uint8 = a + b`). All emit `(uint8)(a + b)` for the same two reasons. (A double cast is avoided when another path already narrowed the RHS, e.g. a bitwise op with an untyped constant emits its own `(byte)(b | 128)`.)

The cast is applied only when the value's Go type already matches the target (parameter / LHS / declared type), so Go accepts it without a conversion, and only for an arithmetic (binary/unary) expression — a bare identifier is already the narrow type. (Guarded by the `NarrowArithmeticArg` behavioral test, which verifies the wrapped values match Go across all four contexts. Wider integer types — `int32`/`uint32` and up — are not promoted by C# and need no cast.)

A redundant-cast guard on this decision — skip the cast when the converted RHS is *already* a full narrowing (`(byte)(b | 128)`) — must distinguish a WHOLE-expression cast from one that only converts the FIRST operand. `buf[i] = byte(e/100) + '0'` (runtime `print.go`) emits the RHS `(byte)(e / 100) + (rune)'0'`, which *starts* with `(byte)(` but only casts `e/100`; the binary result is still `int` (the `(rune)'0'` promotes it), so the narrowing cast is still required (CS0266). The guard therefore checks that the cast-paren's matching close is at the very end of the RHS (a parenthesis-balance walk that skips `(`/`)` inside char/string literals), not merely that the RHS begins with `(byte)(`. (Guarded by the `NarrowByteArithFirstOperandCast` behavioral test — including a wrapping case; cleared 3 runtime CS0266 in `print.go`'s exponent formatting.)

The **per-argument** cast path (`convExprList`, which applies `castArgToType` — e.g. an `append` element cast to the slice's element type) carries the same redundant-cast guard and shares the same whole-expression test. A bare prefix test would be wrong there: `append(s, uint16(v[0])<<8 + uint16(v[1]))` (`vendor/golang.org/x/text`'s BMP-string decoding, `crypto/x509`) emits `(uint16)(…<<8) + (uint16)v[1]`, whose leading `(uint16)(` covers only the shifted first operand while the sum still promotes to `int` — so a prefix test would skip the element cast that the whole expression still needs. Both sites call the same balance-walk helper, so a first-operand-only cast is never mistaken for a whole-expression narrowing.

The same narrowing applies to a **`return` of narrow-integer arithmetic**. `func lowerASCII(c byte) byte { return c + ('a'-'A') }` (runtime `env_posix`) returns `byte + int` (the untyped char constant promotes to `int`) → CS0266 against the `byte` result type. The cast is applied in `visitReturnStmt` when the function's result type at that position is narrow and the returned expression is binary/unary arithmetic (reusing the same gate — a bare identifier, a call, or an already-whole-expr-narrowed return is untouched, and a non-narrow result type is unaffected). (Guarded by the `NarrowByteArithReturn` behavioral test — a per-branch return plus a wrapping case; cleared the `env_posix.lowerASCII` CS0266.)

The same narrowing applies to a narrow-arithmetic **comparison operand**.<!-- 2026-07-18 --> A narrow (`int8`/`uint8`/`int16`/`uint16`) NON-constant arithmetic/complement result compared *directly* — with no narrow destination to force the cast — keeps its C# `int`-promoted value and so compares WRONG: `int8(MaxInt8) + 1 != MinInt8` evaluates `128 != -128` (true) where Go wraps at int8 width to `-128 != -128` (false). `convBinaryExprCore` wraps each comparison operand (`==` `!=` `<` `<=` `>` `>=`) that is a narrow non-constant arithmetic expression at its own width — `(int8)(v + 1) != MinInt8` — through the same `narrowArithmeticCastTypeFor` helper (`narrowComparisonOperand`), gated to NON-constant operands: a Go constant cannot overflow its type, and a wrap cast on a C# compile-time constant expression is CS0221 (the shift-retype path guards identically). Unlike the destination contexts, this had no compile symptom — the code compiled and only the *value* of the comparison was wrong — so it surfaced only when `math`'s `TestMaxInt`/`TestMaxUint` ran. (Guarded by the `NarrowArithmeticArg` behavioral test's comparison cases `a+b == 44` / `c+d == -56` / `e+f != 4464` / `^a > 50`, output-compared vs Go.)

A related **wide** case: a computed *constant* arithmetic expression assigned to a **native-width integer** (`uintptr`/`uint`/`int` → C# `nuint`/`nint`) whose folded value overflows int32. `pattern = 1<<maxBits - 1` (runtime `mbitmap`, `maxBits` = 57) is a `uintptr` constant, but the converter folds the untyped sub-shift `1<<maxBits` to a **signed** C# `long` literal (`144115188075855872L`, since it exceeds int32 and the untyped operand is treated as signed), so the whole RHS is `long` — which has no implicit conversion to the native target (CS0266). A `UL`/`(nuint)` suffix would not help (`ulong`→`nuint` is also an explicit conversion). The converter wraps the whole RHS in the native target's cast: `pattern = (uintptr)(144115188075855872L - 1)`. This fires **only** when the constant fits int64 but is out of int32 range — exactly the signed-`long` fold range. A value that overflows *int64* (a large unsigned `uintptr` like `1<<63 + 1<<62`) is deliberately left alone: its sub-shift already mis-emits (a `1<<63` int-shift), so casting it would convert a visible compile error into a silent wrong value — that is a separate defect to fix on its own, not to mask. (Guarded by the `NativeIntWideConstAssign` behavioral test — `uintptr`/`uint`/`int` targets with int64-range constants, values verified vs Go; cleared the `mbitmap` CS0266, the last one in `runtime`.)

**A runtime shift count that can reach the operand width uses Go-semantics helpers.**<!-- 2026-07-18; the named-type wrapper operator 2026-08-09 --> Go zeroes a shift whose count reaches or exceeds the operand's bit-width — `x >> n` / `x << n` with `n >= width` is `0` (a SIGNED right shift sign-extends: `0` for a non-negative value, `-1` for a negative one). C#'s native `>>`/`<<` instead **mask** the count (`n & 63` for a 64-bit operand, `n & 31` for 32-bit, and sub-`int` operands promote to `int` and mask by 31), so a native shift by a runtime count silently yields the wrong value once the count can reach the width — `math.FMA`'s double-word funnel shifts (`u2 >> (64 - n)` at `n == 0`: Go `>>64`=0, C# `>>0`=`u2`) and `math.RoundToEven`'s `>> e` (`e` up to 1024 for a NaN) both corrupted. The converter keeps the native shift ONLY when the count is PROVABLY in `[0, width)`: **R1** a constant in range (the majority of shifts — every `x >> 5`; a constant `>= width` routes to the guard, which returns 0); **R2** a syntactic mask `y & M` with constant `M <= width-1`; **R3** a modulo `y % M` with constant `M <= width`. Everything else — a bare variable count (`x >> s`, which genuinely can exceed width, as RoundToEven's `e` proves, so it cannot be trusted) or an arithmetic count (`64 - n`, `shift - e`) — routes through golib's `GoShift.Rsh`/`Lsh` extension methods, `x.Rsh(n)` / `x.Lsh(n)` (the naming echoing Go's `math/big.Int.Rsh`/`Lsh`): one guarded shift per operand width returning 0 (or sign-extending) at `n >= width`. The count is taken as a wide `uint64` so a computed count like `64 - n` that unsigned-wraps to a huge value is compared at FULL magnitude BEFORE narrowing to the `int` shift amount — truncating to `int` first would defeat the guard. A named-type-wrapper left operand keeps its generated-operator path, as does a compound untyped-const `UntypedInt` left operand (its own `operator<<`, the `UntypedIntWideShift` subject) — but the WRAPPER OPERATOR carries the guard itself, because leaving it native left that entire family with the masked answer and no other layer covers it. `NumericTypeTemplate`'s `operator <<` / `operator >>` emit `value.m_value.Lsh((uint64)shift)` / `.Rsh(…)` in place of the native `value.m_value << shift`, so a named integer type shifts with Go's semantics wherever the converter's own provability analysis cannot reach. What motivated it was not a wrong number but a **hang**: `math/big`'s `lehmerSimulate` reads `a2 = B.abs[n-2] >> (_W - h)` on `Word` (`type Word uint`), and for a normalized operand `h == 0`, so the count is exactly 64 — Go yields 0, C# yielded the word itself. The corrupted Lehmer cosequences make `GCD`'s `for len(B.abs) > 1` loop stop converging: an INFINITE LOOP inside `math/big`, reached from `crypto/elliptic`'s generic `CurveParams` path, so `elliptic.P256().Params().Double(Gx, Gy)` never returned. That is `crypto/ecdsa`'s `TestINDCCA/P256/Generic`, which surfaced as a timeout and was never slowness. It is value-dependent, which is why it hid so long — a garbage `a1`/`a2` that fails Collins' stopping condition immediately costs only a Euclidean step, so equal-width operand pairs pass and only pairs that make the condition iterate corrupt anything. `operator >>>` stays native: Go has no unsigned-right-shift operator, so nothing converted ever calls it. Most shifts (constant, named-const, and masked/modulo counts) stay native and byte-identical; only the unprovable variable/arithmetic counts become `.Rsh`/`.Lsh` — the SOUND floor without value-range analysis (a lightweight loop-bound/range recognition could shrink it later). For a runtime count it takes the place of a narrow-shift result retype: a `byte` operand emits `cb.Lsh(k)`, and a narrow untyped constant `((byte)cb).Lsh(k)`, the `Lsh(byte)` overload doing both the width wrap and the `k>=8`→0.<!-- src/tests/Behavioral/UntypedConstDefine/main.cs.target:68 (`fmt.Println((byte)(b + ((byte)cb).Lsh(sh1)));`); before the guard the retype was (byte)(cb << (int)(k)). --> (Guarded by the `GoShiftSemantics` behavioral test — 64/32-bit unsigned shifts by runtime counts 0/1/63/64/65/200, signed sign-extension, and R2/R3 masked/modulo counts staying native, output-compared vs Go; `math`'s `TestFMA` and `TestRoundToEven` depend on it, through their funnel shifts. Extended with the NAMED forms — `type word uint` / `halfword uint32` / `signedword int64` shifted by the same runtime counts, including the `w >> (W - h)` shape `lehmerSimulate` writes, which is the wrapper-operator route rather than the guard route.)

**A signed shift count below zero panics.**<!-- 2026-09-28 --> Go checks a signed, non-constant shift count
at run time and panics with the `runtime.Error` "negative shift amount" (`runtime.panicshift`) when it is
below zero. Widened to `uint64` as the guard above widens a count, a negative count would read as a huge one
and the shift would quietly give 0, or -1 for a signed right shift of a negative value. So the converter widens
a SIGNED count to `int64` (`one.Lsh((int64)(neg))`, `x.LshAssign((int64)(neg))`, and `(int64)(c)`
for a named count, through the wrapper's explicit operator to `int64`).<!-- src/tests/Behavioral/NegativeShiftCount/main.cs.target:44 (`arm("named count", [GoFunc("main.func5")] () => fmt.Sprint(big.Lsh((int64)(c))));`) --> That binds `GoShift`'s signed-count overloads, which raise the panic through golib's
`RuntimeErrorPanic.NegativeShiftAmount`. The runtime registers its own `shiftError` as the value, so
`recover()` sees a `runtime.Error` whose text is Go's. A count of zero or more defers to the unsigned
guard.

R3 keeps only an unsigned `y % M` native. Go's `%` keeps the dividend's sign (`-3 % 8` is -3), so a signed
count can still be negative; an unsigned `y % M` and any `y & M` with `M >= 0` stay native.

**A bounded shift of an untyped constant still runs at the type its context gives it.**<!-- 2026-12-22. Before
this, `x := 1 << (n & 63)` emitted `nint x = 1 << (int)(n & 63);`: 31 gave -2147483648, 32 gave 1 and 40 gave 256,
where Go gives 2147483648, 4294967296 and 1099511627776, with no error. `any(1 << (n & 63))` boxed a
System.Int32. Found by the account A reviewer's generated probe; COORD 20261222T120902Z. --> A count that a mask
or a modulo keeps below the width needs no guard, so the shift is C#'s native operator. With a bare literal on the
left, C# would run that operator in its 32-bit `int`, while Go gives the constant the shift's type, `int` unless
the context says otherwise. So where the bounded shift can leave 32 bits, the constant takes the cast the unbounded
form's receiver already has:

<!-- source: src/tests/Behavioral/ShiftBoundedCountWidth/main.go:18, 28 -->
```go
	x := 1 << (n & 63)
…
	mask := 1<<(n&63) - 1
```
<!-- source: src/tests/Behavioral/ShiftBoundedCountWidth/main.cs.target:16, 26 -->
```csharp
    nint x = (nint)1 << (int)(n & 63);
…
    nint mask = ((nint)1 << (int)(n & 63)) - 1;
```

The same holds for a named untyped constant, a constant under a sign (`(nint)(-1) << (int)(n & 63)`), a compound
assignment, an argument, a result, an interface value and a defined type over `int`
(`(Level)((nint)1 << (int)(n & 63))`). A left shift takes the cast when the constant shifted by the largest count
the bound allows leaves int32; a right shift when that count reaches 32, because C# masks an `int`'s count to five
bits. A shift that cannot differ keeps the literal as written:

<!-- source: src/tests/Behavioral/ShiftBoundedCountWidth/main.go:136-138 -->
```go
	a := 1 << (n & 7)
	b := 1 << (n & 30)
	c := 1 << (n & 31)
```
<!-- source: src/tests/Behavioral/ShiftBoundedCountWidth/main.cs.target:138-140 -->
```csharp
    nint a = 1 << (int)(n & 7);
    nint b = 1 << (int)(n & 30);
    nint c = (nint)1 << (int)(n & 31);
```
<!-- src/go2cs/convBinaryExpr.go boundedShiftLeavesInt32 and shiftCountUpperBound, called from the int/nint arm
of the untyped-constant retype; unit test TestBoundedShiftOfUntypedConstantRunsAtIntWidth
(namedShiftCount_test.go); behavioral row ShiftBoundedCountWidth, which differs from go run on 69 of 153 lines at
the base converter. -->

One shape keeps the unsigned widening, and it does not occur in the standard library's production code: a
type-parameter count, whose sign is not known when converting.

**A NAMED integer receiver takes its count widened too.**<!-- 2026-10-25. Before this, the converter narrowed an
unbounded count to `int` on the way in, so `w << (1 << 32)` read as `w << 0` and gave `w`, and `w << -1` read as a
huge count and gave 0 without Go's panic; the defect was present at 1.24.13.7 too (C2's H12 finding). --> Its
generated operator guards the width, and a count narrowed to `int` on the way in would already be wrong:
`w << (1 << 32)` would read as `w << 0`, and `w << -1` as a huge count that gives 0 without Go's panic. So
`NumericTypeTemplate` gives every integer wrapper `uint64` and `int64` count overloads of `<<` and `>>` beside
the `int` one, routed to `Lsh` and `Rsh` (the `int64` ones panic on a negative count); C# 11 allows a non-`int`
shift count. The converter passes an unbounded count with the guard's own widening, binary and compound alike:
`w << s`, `w << (int64)(n)`, `w <<= s`. A literal or provably in-range count keeps the `int` form, and so does an
untyped constant LEFT operand with a named result (`m & (1 << uint(32-1-i))` on io/fs's `FileMode`): the shift arm
re-types it through the underlying, `(FileMode)((uint32)1 << (int)(…))`, so its `<<` is C#'s native operator, whose
count must be `int`. That shape still masks its count, a known limitation.<!-- The BOARD row of 2026-10-25
carries it. -->
<!-- src/go2cs/convBinaryExpr.go namedShiftWidth / compoundShiftWide, the binary site `if _, width, named :=
v.namedShiftWidth(binaryExpr); named && v.shiftCountGuarded(binaryExpr.Y, width) {`; src/go2cs/visitAssignStmt.go
shiftAssignWide at both compound sites; src/gen/go2cs-gen/Templates/InheritedType/NumericTypeTemplate.cs
`operator <<({targetTypeName} value, uint64 shift)` and its int64 and `>>` twins. Census (std+tests, purego,
CGO_ENABLED=0) of the non-constant-count shifts on a named integer left operand, constant left operands excluded,
that shiftCountGuarded cannot bound: windows and darwin 33 (30 production, math/big's Word 27 of them; 3 test). The
first cut also widened the constant-left shape, and io/fs's emission failed CS0019; that is the exclusion. -->
(Guarded by the converter's `TestNamedShiftCountIsWidened`, GenTests' `NamedShiftCountOverloadTests`, and
`GoShiftSemantics`, extended with `1 << 32`, `1<<32 + 1`, a compound form and a negative count under
`recover`.)

**A map element and a type parameter take the guard too.**<!-- 2026-11-05, P1's BOARD finding of that day. Before,
compoundShiftGuarded excluded a map index, so `m[1] >>= 40` on a uint32 element read as `>> 8`, and an integer type
parameter shifted through .NET's IShiftOperators, whose byte operator is `(byte)(x << (n & 7))`, so `x <<= 9` on a
uint8 type argument read as `<< 1`. Census of std (windows, linux, darwin; tests included on linux) and of the
behavioral corpus: 0 such sites outside MapIndexShiftCount, so the stdlib emission did not move on any target. -->
A map element has no ref for `RshAssign`. One whose map and key can be read twice without effect is written
`m[k] = m[k].Rsh(n)`; any other takes the map and the key, `m.RshAssign(key(), n)`, golib's `IMap` twin, so the key
is evaluated once. An integer type parameter is measured against the narrowest width its constraint allows (8 for
`~uint8 | ~uint32`), and a count not provably below it takes golib's generic guard: `x.Lsh(n)` for a binary shift,
`x = x.Lsh(n)` for a compound one whose target can be read twice, and `GoShift.LshAssign(ref s[f()], n)` otherwise,
since a `ref this` receiver of a type parameter needs a struct constraint a Go constraint never carries. The generic
`Lsh<T>` and `Rsh<T>` take the width from the type argument's size and shift by width - 1 and then by 1 for a count
at or past it, which gives 0, or the sign fill for a signed right shift, without knowing the sign. They are
additive: overload resolution keeps the non-generic overloads for every basic receiver.<!-- src/go2cs/convBinaryExpr.go
compoundShiftGuarded, typeParamShiftWidth, compoundShiftForm and the binary site after emitGuardedShift's basic call;
src/core/golib/GoShift.cs, the "a TYPE PARAMETER target" and "a MAP ELEMENT target" sections; golden
src/tests/Behavioral/MapIndexShiftCount/main.cs.target lines 46 (`x = x.Lsh(n);`), 66 (`m[1] = m[1].Rsh((uint64)40);`)
and 115 (`m.RshAssign(key(), wide);`). -->
(Guarded by the `MapIndexShiftCount` behavioral test, whose 15 arms include both negative counts and a key that
counts its calls, the converter's `TestMapElementAndTypeParameterShiftsTakeTheGoSemanticsGuard`, and GolibTests'
`GoShiftGenericGuardTests`, which also reads each basic receiver's bound overload from an expression tree.)

In the standard library's production code no signed non-constant count is on a named receiver. (Guarded by
the `NegativeShiftCount` behavioral test, which runs each negative-count shape under `recover` against Go,
checks the `runtime.Error` assertion, and keeps non-negative, unsigned-huge and masked controls. Also by
GolibTests' `GoShiftNegativeCountTests`.)

**The signed integer minima sign-fold at the unary level.** Go folds `-literal` into one constant, but the emitter classifies the POSITIVE operand literal alone, and both signed minima's magnitudes overflow their own type: `[]int32{-2147483648}` (internal/fuzz mutator's `interesting32`) saw 2147483648 > MaxInt32 and emitted `-(nint)2147483648L`, which has no implicit conversion back to an int32 slot (CS0266); the int64 minimum's operand 9223372036854775808 does not even parse as int64, routing through the unsigned branch to `-(nuint)9223372036854775808UL` — and C# defines no unary minus on `nuint` at all (CS0023). `convUnaryExpr`'s `token.SUB` handling now mirrors its FLOAT arm: for an INT literal operand it classifies the range on the **unary expression's resolved (sign-folded) constant**. The exact int32 minimum in an int32-typed context emits the plain negated literal `-2147483648` — C# special-cases the negated decimal int-min as an `int` constant, **by value**, so `_` digit separators survive (`-2_147_483_648` compiles, proven by the guard) — and the exact int64 minimum emits `-9223372036854775808L` (the matching `long` special case), wrapped as `((nint)(-9223372036854775808L))` in a Go-`int` context where `long` has no implicit conversion. Decimal source formatting is preserved per the literal-formatting rule; hex/binary re-render as decimal (C# has no signed special case for those forms — `-0x80000000` binds as a `long`-typed expression). Everything else keeps the default path: in-int32 operands never had a problem, and a folded int32-min in a WIDER context (`var x int64 = -2147483648`, or boxed to `any` where Go-`int` must stay `nint`) keeps the implicitly-convertible `-(nint)…L` form. (Guarded by the `IntMinLiterals` behavioral test — int32-min plain and underscored in `[]int32`, int64-min in `[]int64`, the nint-min `:=` form, between-minima and non-minimal negative controls, and min-value comparisons, values vs Go; the pre-fix converter fails it CS0266 ×2 + CS0023 ×2.)

**Constant-literal return inside a lambda with an unsigned result (delegate-type inference, CS8917).** A Go closure assigned to a local — `casePC := func(casi int) uintptr { if pcs == nil { return 0 }; return pcs[casi] }` (runtime `select.go`) — is emitted as a lambda, `var casePC = (nint casi) => { … };`, whenever the local is used other than as a call's callee (stored, passed, reassigned); its delegate type C# must then **infer from the return-expression types**. (A local that is only ever called is a C# local function with a declared return type, `uintptr casePC(nint casi) { … }`, which infers nothing; the cast below is emitted there too and is harmless.) The literal `return 0` is typed `int`; `return pcs[casi]` is typed `nuint` (`uintptr`). C#'s best-common-type algorithm uses the expression types (not constant convertibility), and `int` has no common type with `nuint`/`uint`/`ulong` (there is no implicit `int`→unsigned conversion for a non-constant), so the `var` assignment fails with CS8917 ("no best type found for the lambda"). The converter casts the literal to the result type so both returns share it: `return (uintptr)(0)`. Gated tightly to avoid churn and new errors: only **inside a lambda body** (`conversionInLambda` — a *named* func's `return 0` to a `nuint` result compiles as an ordinary constant conversion and needs no cast), only for a bare **integer literal** (the sole shape that trips the `int`-vs-unsigned inference gap — `byte`/`uint16` widen to `int`, and the signed/`nint`/`long` kinds share a common type with `int`, so those never hit CS8917), and only when the result is a **basic** `uint`/`uint32`/`uint64`/`uintptr` (a *named* type over an unsigned kind is left alone — `(gclinkptr)(0)` would only compile if that type defined an int conversion, so casting it could introduce a new error). Runs after the narrow-arithmetic return cast, with which it is disjoint (that handles binary/unary arithmetic on sub-`int` types; this handles a bare literal to a wide unsigned type). (Guarded by the `ClosureMixedReturnUnsigned` behavioral test — `uintptr`/`uint64`/`uint32`/`uint` mixed-return closures plus a signed control that stays uncast, values verified vs Go; cleared the `select.go` `casePC` CS8917.)

**A beyond-int32 integer constant takes the width of the type it RESOLVED to, not the untyped default.**<!-- 2026-08-08 --> A Go integer constant outside the C# `int32` range cannot be written bare in a native-width slot — `long` has no implicit conversion to `nint` — so the converter wrapped every one of them in `(nint)…L`. That is right only when the constant really is a Go `int`. When it resolved to `int64` the cast is the wrong type: `int64` **is** C# `long`, so the digits alone denote it exactly, and the `(nint)` both truncates on a 32-bit target and reads nothing like the Go source. The compiler says so — `CS8778`, "constant value may overflow `nint` at runtime" — and most of the corpus's such warnings came from one table, `math/rand`'s `rngCooked [607]int64`:

<!-- illustration: not converter output -->
```csharp
// before — every element carries the untyped-int DEFAULT type
internal static array<int64> rngCooked = new int64[]{
    -(nint)4181792142133755926L, -(nint)4576982950128230565L, (nint)1395769623340756751L, …

// after — the element type the Go source declares, and the Go source's own digits
[GoLazy] partial class lazyᴛrngCooked { internal static array<int64> rngCooked = new int64[]{
    -4181792142133755926L, -4576982950128230565L, 1395769623340756751L, …
```

The table is pure data, so its declaration sits in a `[GoLazy]` holder class and is
[built on its first read](variable-initialization-order.md#a-pure-data-var-is-built-on-its-first-read-never-in-the-static-constructor).
<!-- src/core/math/rand/rng.cs:21 (`[GoLazy] partial class lazyᴛrngCooked { internal static array<int64> rngCooked = array<int64>([`) and :22 (`-4181792142133755926L, -4576982950128230565L, 1395769623340756751L,`). -->

The cause is a deliberate go/types behavior that stays invisible until you look for it: `updateExprType0` short-circuits with *"if x is a constant, the operands were constants"* and does **not** descend into the operands of a constant expression, because in Go they never materialize at runtime. So in `[...]int64{-4181792142133755926, 1395769623340756751}` the NEGATED element records `untyped int` while its positive sibling records `int64` — purely because one is wrapped in a unary minus. Every element of `rngCooked` is negative, which is why that whole table lost its element type while positive-only tables elsewhere kept theirs. `convBasicLit` therefore resolves the literal's integer type from **two** routes, exactly as it already does for the float `F`/`D` suffix: the type go/types recorded directly, and failing that the contextual type `markUntypedConstContexts` propagated (which already pushes an integer context through unary `+`/`-`/`^` and arithmetic operands). An `int64` resolution emits the bare `…L`; everything else keeps `nint` — it must, because an `any` slot has to box a Go `int` as `nint` so a later `x.(int)` succeeds — but as `unchecked((nint)…L)`, which is what makes a beyond-int32 **constant** conversion legal without the warning (`nint` is 64-bit on every platform go2cs targets, so the value is exact). The same `unchecked` covers the other two emitters of a native-width constant: `convBinaryExpr`'s constant FOLD (`unchecked((nint)(4611686018427387903L))` — `bufio`'s `maxInt/2`) and `csNintLiteral`'s array LENGTH (`unchecked((nint)140737488355327)` — runtime's `(*[maxAlloc/2 - 1]byte)` casts). The fold keeps its parenthesized `(T)(…)` body: `wholeExprIsCastOfType`, the redundancy guard the cast paths share, peels an `unchecked(` wrapper first, so enclosing paths still recognize the cast and do not re-wrap it into `(nint)(unchecked((nint)(…)))`. (Guarded by `nativeIntConstWidth_test.go` — the negated `int64` element and its positive sibling, the `int` var and the `any` slot both taking `unchecked`, the fold NOT double-wrapped, an in-range constant untouched, plus a unit test pinning the recognizer's peel.) Every other emitter of a constant cast to `nint` or `nuint` takes the same `unchecked` when, and only when, the constant does not fit the 32-bit type (`nativeIntCastBeyond32Bit`, applied through `uncheckedIfBeyond32Bit`): an unsigned literal above `MaxUint32` in a `uint`/`uintptr` slot (`unchecked((nuint)0x8000000000000001UL)`, both parse branches of `convBasicLit` through one helper), a computed constant assigned to a native-width variable (`u = unchecked((nuint)(144115188075855872L + 5))`), a computed constant whose operand fold widened it (`unchecked((nuint)(4294967296L + 1))` as a `[]uint` element), and the exact `int64` minimum in a Go `int` slot (`unchecked((nint)(-9223372036854775808L))`). An in-range cast such as `(nint)(2147483648L - 1)` keeps its plain form, and golib's `uintptr` is a struct whose user-defined conversion draws no such warning, so its casts are never wrapped. (Guarded by `TestConvertedCodeWarnings` — one row per emitter and the in-range controls.)

> One sticking point: not all C# indexing constructs accept a `nint`. Explicit indexers support `nint`, but [implicit index support](https://docs.microsoft.com/en-us/dotnet/csharp/language-reference/proposals/csharp-8.0/ranges#implicit-index-support) (the `Index`/`Range` syntax) currently only works with `int`, so range-operation indices are cast to `int` where needed.
<!-- history: an earlier go2cs compiled Go int to long/ulong, or to custom @int/@uint structs selected by a TARGET32BIT directive; nint/nuint replaced both. -->

## Narrow arithmetic narrows itself where its consumer is not wrap-invariant

A non-constant `int8`, `uint8`, `int16` or `uint16` arithmetic result carries its own cast back to its type
wherever the value that reaches its consumer would differ from Go's. The casts above cover a typed narrow
destination; this rule covers every other consumer: an `any` or interface argument, a generic argument, a
widening or float conversion, an index or slice bound, a shift count, a `/`, `%` or `>>` operand, a switch tag
or case value, a map key, a channel send, a map-literal value, a keyed array element and a parenthesized
operand. In these examples `a` is an `int8` holding 100 and `u` is a `uint8` holding 200, so Go's `a + a` is
-56 and `u + u` is 144.

<!-- source: src/tests/Behavioral/NarrowArithmeticSinks/main.go:63 -->
```go
var x any = a + a
```
<!-- source: src/tests/Behavioral/NarrowArithmeticSinks/main.cs.target:63 -->
```csharp
any x = (int8)(a + a);
```

<!-- source: src/tests/Behavioral/NarrowArithmeticCompileSinks/main.go:22-23 -->
```go
mk := map[uint8]string{144: "wrapped"}
fmt.Println("map key:", mk[u+u])
```
<!-- source: src/tests/Behavioral/NarrowArithmeticCompileSinks/main.cs.target:18-19 -->
```csharp
var mk = new map<uint8, @string>{[144] = "wrapped"};
fmt.Println("map key:", mk[(uint8)(u + u)]);
```

`"map key:"` is a plain C# literal that go2cs-gen boxes as a Go string for `fmt.Println`
([strings](strings.md#a-literal-in-an-any-slot-is-a-plain-c-literal-too-and-go2cs-gen-boxes-it-as-a-go-string)).

**Why.** C# evaluates `a + a` as the `int` 200 where Go wraps to -56. Deferring the wrap is exact only while
the consumer reads the low bits and something above it narrows the final result. Anywhere else the
unwrapped value is observable: an interface boxes `200` as an `int32`, so `%T` and a type switch see the
wrong type; `int(u+u)` reads 400; `s[u+u]` panics; a switch takes the wrong case; and a map key, range bound,
channel send, map-literal value or keyed array element does not compile.

**One decision, before emission.** A per-file pre-pass (`markNarrowArithmeticContexts`, beside
`markUntypedConstContexts`) classifies each narrow arithmetic expression by its consumer, seen through
parentheses, and `convBinaryExpr` / `convUnaryExpr` emit the cast on the expression itself:

- **Wrap-invariant** consumers add nothing: a same-width `+ - * & | ^ &^` (and its compound assignment,
  `x += e`), the left operand of a native `<<`, a unary `- ^ +`, or a conversion to an integer no wider than
  the operand. Each reads only the low bits, and the result above it is narrowed in turn. A unary `+` or
  signed `^` therefore passes its operand's risk up: `^(a + b)` counts as a result that can leave the range.
- **Value** consumers read the whole value but not its C# type: a widening or float conversion, an index, a
  slice bound, a shift count (including the right side of `<<=` / `>>=`), a `/`, `%` or native `>>` operand
  (and the right side of `/=` / `%=`), a switch tag or case value. Only a result that can leave the narrow range in C# takes the cast: `+`, `-`, `*`, a
  unary `-`, and a signed `/` (`int8(-128) / -1` is 128 in C#).
- **Typed** consumers take the value at its Go type: every other consumer, including a comparison, an
  interface or generic argument, a map key (a type parameter with a map core included), a switch case
  value or tag compared through an interface, the receiver of a guarded shift (below), and every typed
  destination. Here every narrow result takes the cast,
  because a result that is only int-TYPED (`>>`, `%`, an unsigned `/`, a signed unary `^`, a unary `+`) still
  boxes, infers and binds as `int32`.

**A constant expression takes the cast only where its type is handed over.** `u8 + 1` with
`const u8 uint8 = 3` cannot wrap: Go rejects a constant that leaves its type, so the `int` C# computes holds
Go's value, and a typed destination converts it without a cast. Its C# type is still `int`, and that shows
where Go passes the value with its type: an interface slot (a conversion, an assignment, a result, an
argument, a field, an element or a key, a channel send), a type-parameter argument, a `panic` value, a
comparison with an interface, and a `switch` between an interface and a constant case. There it boxed and
inferred as `int32`. Those slots cast the expression, and every other slot keeps the Go text:

<!-- source: src/tests/Behavioral/ConstExprTypeSlots/main.go:58-59, 62, 189 -->
```go
show("a1", any(uint8(3)+1))
fmt.Println("a2", gen(uint16(1)+1))
…
show("a5", u8+1)
…
fmt.Println("f14", x8 == u8+1, any(x8) == any(u8+1), x8+(u8+1), x8<<(u8+1), []int{1, 2, 3, 4, 5}[u8+1])
```
<!-- source: src/tests/Behavioral/ConstExprTypeSlots/main.cs.target:75-76, 81, 233 -->
```csharp
show("a1", (any)((uint8)((uint8)3 + 1)));
fmt.Println("a2", gen((uint16)((uint16)1 + 1)));
…
show("a5", (uint8)(u8 + 1));
…
fmt.Println("f14", x8 == u8 + 1, AreEqual(((any)x8), ((any)((uint8)(u8 + 1)))), (uint8)(x8 + (u8 + 1)), (uint8)(x8 << (int)(u8 + 1)), slice<nint>([1, 2, 3, 4, 5])[u8 + 1]);
```

**Builtin `min` and `max` are such a slot.** golib's `min` and `max` are generic, so C# infers their type
from the arguments as it does a type parameter's, and `min(u8 + 1, 9)` took `int` from its first argument
where Go's call is a `uint8`. The constant expression is cast; an argument written in untyped constants
alone already took the call's type:

<!-- source: src/tests/Behavioral/ConstExprTypeSlotKinds/main.go:141-142 -->
```go
show("d54", min(u8+1, 9))
show("d55", max(i8-1, -9))
```
<!-- source: src/tests/Behavioral/ConstExprTypeSlotKinds/main.cs.target:169-170 -->
```csharp
show("d54", min((uint8)(u8 + 1), (uint8)9));
show("d55", max((int8)(i8 - 1), (int8)(-9)));
```

A constant of a named narrow type (`sm + 1` with `type Small uint8`) needs nothing: the generated type's
own operators return it. Guarded by `TestNarrowConstantTakesItsGoTypeInATypeSlot`,
`TestNarrowConstantArgumentOfMinMaxIsCast` and the behavioral
projects `ConstExprTypeSlots` and `ConstExprTypeSlotKinds`, which name each slot kind and the typed slots
beside them.
<!-- narrowConstantProducer / narrowConstantReachesTypeSlot in narrowArithmeticOperations.go. Before the
     cut, on the T39 tree: any(uint8(3) + 1) held an int32, gen(uint16(1) + 1) instantiated on int32, and
     panic(bb + 1) with a byte constant was recovered as int32 (C4's measurement, COORD 223407Z 2026-12-21). -->

**A guarded shift's receiver.** A shift whose count is not provably below the width renders as golib's
`receiver.Rsh(n)` or `receiver.Lsh(n)`, and the receiver's C# type picks the overload. An int-promoted
receiver would bind the `int32` one, which neither wraps nor narrows, so the receiver is cast and
parenthesized: `(a + a) >> n` becomes `((int8)(a + a)).Rsh(n)`. The narrow overload then returns Go's type
and width, so a guarded shift needs no cast of its own.

<!-- source: src/tests/Behavioral/NarrowArithmeticSinks/main.go:166 -->
```go
var x int8 = (a + a) >> n
```
<!-- source: src/tests/Behavioral/NarrowArithmeticSinks/main.cs.target:163 -->
```csharp
int8 x = (int8)(((int8)(a + a)).Rsh(n));
```

At a typed destination of the identical Go type the cast takes the destination's own spelling (`byte` for a
`[]byte` element fed `uint8` arithmetic), so the destination casts described above see a whole-expression cast
of their own type and add nothing: their emission does not change. A value consumer whose destination has
the identical type (the divisor of `x /= e`, a parameter of a named func type) takes its spelling too. For the same reason the cast is always
written `(T)(…)`, even around a rendering that is already parenthesized. A parenthesized Go operand drops its
own parentheses once its content is a cast: `(a+a)/2` becomes `(int8)((int8)(a + a) / 2)` when the quotient
itself reaches a typed consumer. The one exception is a guarded shift's receiver, which is parenthesized
again because a cast binds looser than the `.Rsh(n)` member access.

**Not covered here.** A named narrow type (`type T uint8`) is excluded: its generated wrapper operators already
cast back. So are the operators whose emission already narrows its whole result: `& | ^ &^`, a native
`<<`, a guarded `>>` or `<<`, and an unsigned unary `^`. So is a constant expression, which cannot overflow its type in Go (and whose cast would be
CS0221). A named interface declared inline, `type I interface{}`, rejects every basic value, narrow or not,
because it emits as a C# interface; `type I any` emits as `object` and is covered.

Guarded by: `NarrowArithmeticSinks` (the runtime consumers, one recovered arm per class, each red before the
rule), `NarrowArithmeticCompileSinks` (the consumers that did not compile before the rule),
`NarrowArithmeticArg` (the typed destinations, unchanged).
<!-- Ruled 2026-09-27 (ledger 15:18, mailbox 8d62b909a1) from C2's sizing (inbox COORD 20260927T201231Z-C2:
     345 at-risk GOROOT sites across windows+linux+darwin, prod + tests). Before the rule an interface sink
     printed `200 int32` for Go's `-56 int8`; NarrowArithmeticSinks' 25 arms were all red at master
     1aebd6a885 and NarrowArithmeticCompileSinks failed CS1503 x3 / CS0266 x3. The inline empty-interface
     rejection is independent of arithmetic (a plain int8 value fails CS0029 the same way at master). -->

## A signed division or remainder that can overflow calls golib's `quo` or `rem`

An unnamed `int`, `int32` or `int64` (so also `rune` and C#'s `nint`) division or remainder, or one over a
type parameter whose type set holds one of those, becomes golib's `quo(a, b)` or `rem(a, b)` where the
divisor may be -1 and the dividend may be the most negative value:

- The divisor is not a constant, and not `len` or `cap`, which is never negative.
- The dividend is not a constant other than the most negative value, and not `len` or `cap`: `5000 / b`
  and `len(s) % b` keep C#'s operator, as they keep Go's plain `IDIV`.

A constant -1 divisor folds when converting. `a / -1` is `unchecked(-a)`. `a % -1` is zero, spelled
`(T)0` when reading `a` can neither panic nor have an effect (an identifier, a literal, or a field chain
that never goes through a pointer). Otherwise it is `a * 0`, so `f() % -1` still calls `f` and
`p.x % -1` with a nil `p` still panics. Every other division keeps C#'s operator.

<!-- source: src/tests/Behavioral/MinIntDivide/main.go:157 -->
```go
arm("int64", func() string { return fmt.Sprint(i64/int64(m1), " ", i64%int64(m1)) })
```
<!-- source: src/tests/Behavioral/MinIntDivide/main.cs.target:162 -->
```csharp
arm("int64", [GoFunc("main.func3")] () => fmt.Sprint(quo(i64, (int64)m1), " ", rem(i64, (int64)m1)));
```

Here `i64` holds `math.MinInt64`, `m1` is an `int` holding -1, `arm` runs the function under `recover` and
prints its result under the label.

**Compound assignment never reaches C#'s `/=` or `%=`.** Its target is evaluated once:

- A target that can be read twice without effect (an identifier, a field chain of identifiers, or an
  index of such a base by such an index) takes `x = quo(x, b)` or `x = rem(x, b)`.
- Any other target takes golib's `ref this` twin, `x.QuoAssign(b)` or `x.RemAssign(b)`, as a guarded
  compound shift takes `RshAssign`: a pointer's value, a field of a call's result, and golib's
  ref-returning element indexers all bind.
- A map element has no ref, so it takes the map and the key: `m.QuoAssign(key, b)`.
- A constant -1 folds: `x /= -1` is `x *= -1` (C#'s unchecked multiply wraps the most negative value to
  itself, as Go's quotient does), and `x %= -1` is `x = 0`.

<!-- source: src/tests/Behavioral/MinIntDivide/main.go:192 -->
```go
sl[counted(1)] /= m1
```
<!-- source: src/tests/Behavioral/MinIntDivide/main.cs.target:197 -->
```csharp
sl[counted(1)].QuoAssign(m1);
```

**Why.** Go's spec wraps the one overflowing signed quotient, the most negative value divided by -1, to that
same value, and makes any value modulo -1 zero, with no panic. .NET throws `OverflowException` for both at
32 and 64 bits. That is not a Go panic: `recover()` cannot see it, and the program dies. Division by zero is
unaffected: it still throws `DivideByZeroException`, which golib reports as Go's integer divide-by-zero
panic.

**Where the check lives.** Go's own code generator emits the -1 check only where the divisor may be -1 and
the dividend may be the most negative value, so that is the only place the helper appears:

- `quo` and `rem` (golib's `builtin.cs`) have `nint`, `int32` and `int64`
  overloads: `b == -1 ? unchecked(-a) : a / b` and `b == -1 ? 0 : a % b`. Their XML documentation says why,
  so a hover over a call explains it. A generic overload serves a type parameter: it takes the -1 arm
  when the type argument is `long`, `int` or `nint` and the type's own operator otherwise, with the type
  test folded by the JIT.
- A NAMED integer type keeps `a / b`: go2cs-gen's `NumericTypeTemplate` gives a wrapper over `int32`, `int64`,
  `nint` or `rune` the same -1 arm inside its own `/` and `%` operators.
- A narrower signed type needs nothing: C# promotes it to `int`, where `-128 / -1` is 128, and the
  narrow-arithmetic rule above casts the result back to Go's wrapped value.
- A `len` or `cap` divisor is never negative, and a constant divisor is known when converting.

**When a Go name would bind first.** C# resolves a bare `quo` or `rem` to a member of the package class
before the `using static go.builtin` import, and a C# local is in scope in its whole block, including its
own initializer. So the helper is written `builtin.quo` or `builtin.rem` when the package declares a
function, method, variable or constant of that name (`go/constant` declares its own `quo`), or when the
enclosing function declares anything of that name anywhere: a variable (`if rem := n % size; rem != 0` in
`crypto/internal/fips140/ecdsa`), a constant, a type, or a type-switch binding:

<!-- source: src/tests/Behavioral/MinIntDivideShadow/main.cs.target:18 -->
```csharp
fmt.Println(builtin.quo(i32, (int32)m1), builtin.rem(i32, (int32)m1));
```

**Limits.** A compound `x /= b` on a type parameter whose target cannot be read twice keeps C#'s `/=`: a
`ref this` receiver of a type parameter needs a `struct` constraint that a Go constraint never carries.
No standard-library site has that shape.

Guarded by:
- `MinIntDivide`, with each arm under `recover`:
  - the types: int, int32, int64, rune, named int64 and int32, the narrow types, and type parameters;
  - compound assignment through every target shape: a pointer, an index expression, an index by a
    call, a map key by a call, a field of a call's result, and a promoted field;
  - the constant -1 folds, including a nil selector, an effectful dividend and an out-of-range index;
  - constant and `len`/`cap` dividends, and ordinary divisors;
  - a local `rem`, a local constant, and a type-switch binding named `quo`;
  - division by zero.
- `MinIntDivideShadow`: a package declaring its own `quo` and `rem`.
- GolibTests' `SignedDivisionTests`: the helpers, the generic and compound twins, and a control proving
  the plain operators throw.
<!-- Owner ruling 2026-09-27 (ledger 15:42, mailbox 446950ea43), from C2's sizing (inbox COORD
     20260927T193256Z-C2): at master every int, int32, int64 and named-over-int64 arm died with
     OverflowException (exit 2), unseen by recover(). Measured cost 0-3% on a 4M-element micro-benchmark. -->

## A float converted to an integer type calls golib's `trunc`

`int64(f)` with a float `f` is written `trunc<int64>(f)`. A defined target keeps its cast around the call, and a defined
float type needs none:

<!-- source: src/tests/Behavioral/FloatToIntegerConversion/main.go:21 -->
```go
return int(c), level(c), mask(r), time.Duration(c + 1), span(r), uint32(r)
```
<!-- source: src/tests/Behavioral/FloatToIntegerConversion/main.cs.target:18 -->
```csharp
return (trunc<nint>(c), (level)trunc<int32>(c), (mask)trunc<uint8>(r), (time.Duration)trunc<int64>(c + 1D), (span)trunc<int64>(r), trunc<uint32>(r));
```

**Why.** A value that fits converts the same either way: the fraction is discarded. For a value that does not fit, and for
NaN, Go leaves the result to the compiler, and gc takes what the processor's conversion instruction gives. A C# cast
saturates instead and reads NaN as 0, so `uint32(f)` with `f` -1.0 was 0, and Go on amd64 gives 4294967295.

`trunc` takes the same instructions as gc: the 64-bit one for `int`, `int64` and `uint32`, the 32-bit one for `int32` and
the narrower types, which keep its low bits, and gc's split at 2^63 for the unsigned 64-bit types. On arm64 those
instructions saturate, and so does Go there, so a program gives what Go gives on the machine it runs on. The call is no
slower than the cast, which adds the saturation.

**When a Go name would bind first**, the call is `builtin.trunc`, by the rule of `quo` and `rem` above:

<!-- source: src/tests/Behavioral/FloatToIntegerConversion/main.cs.target:23 -->
```csharp
return (builtin.trunc<nint>(trunc(f)), builtin.trunc<uint8>(f));
```

A constant is folded when converting, and a type parameter on either side takes golib's `ConvertToType` or
`ConvertNumeric`, which give the same values. `reflect.Value.Convert` calls `trunc` in golib's bridge.

Guarded by:
- `FloatToIntegerConversion`: every integer type, defined types on both sides, float32, a local `trunc` and reflect, each
  over values that do and do not fit, both infinities and NaN.
- `TestFloatToIntegerConversionIsTrunc` (src/go2cs): the emitted forms, and the conversions that keep theirs.
- GolibTests' `TypeParamFloatConversionTests`: `trunc` against gc's measured table for the host's architecture.
<!-- 2026-12-26 (lane R, issue 47; the name is COORD's, 20261226T204139Z). Before, a plain cast at 91 sites in 44 files of the
     library on windows. Measured on windows/amd64, best of 9 over 4,096 values, ns per value: int64 cast 1.03-1.22, trunc
     0.71-0.85; uint64 1.77-1.90 and 0.82-0.83. -->

## A complex128 division calls golib's `quo`, Go's runtime division

Go divides complex values through its runtime's `complex128div`: Smith's algorithm, then the C99 Annex G.5.1
correction that turns a NaN quotient into infinities and zeros where one applies, so `(1+0i)/0` is `(+Inf+NaNi)`.
The converted `complex128` is `System.Numerics.Complex`, whose own `/` has no such correction and answers
`(NaN+NaNi)`, and takes the other Smith branch when the divisor's parts have equal magnitude. So an unnamed
`complex128` division that is not a constant becomes golib's `quo(a, b)`, a line-for-line port of
`complex128div`:

<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.go:42 -->
```go
fmt.Println(one/z, i/z, oneI/z, z/z)
```
<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.cs.target:39 -->
```csharp
fmt.Println(quo(one, z), quo(i, z), quo(oneI, z), quo(z, z));
```

Go prints `(+Inf+NaNi) (NaN+Infi) (+Inf+Infi) (NaN+NaNi)` here, and so does the converted program.

A compound `x /= b` takes the forms of the signed-division rule above: `x = quo(x, b)` for a target that can be
read twice, `m.QuoAssign(key, b)` for a map element, and the `ref this` twin `x.QuoAssign(b)` for any other target:

<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.go:57 -->
```go
*p /= complex(2, 0)
```
<!-- source: src/tests/Behavioral/ConstantFidelity/ConstantFidelity.cs.target:53 -->
```csharp
p.Value.QuoAssign(complex(2D, 0D));
```

A named `complex128` type keeps Go's `a / b` spelling: go2cs-gen writes its division operator through the same
`quo`. `complex64` is golib's own struct, and its `/` converts both operands to `complex128`, divides through
`quo` and rounds back, as the Go compiler does. A type parameter whose type set holds `complex128`
(`[T ~complex64 | ~complex128]`, `[T complex128]`) divides through the generic `quo<T>`, whose `complex128` arm
calls the same port and whose other instances fall through to their own operator; a compound `x /= b` on such a
target is `x = quo(x, b)` where the target can be read twice and keeps `/=` otherwise. A constant quotient is
folded when converting (see
[A complex constant emits a complex VALUE](constants.md#a-complex-constant-emits-a-complex-value-rendered-from-its-two-exact-halves)).

Guarded by: the `ConstantFidelity` behavioral test (unnamed, `complex64`, named and generic quotients, every compound
form), output-compared vs Go.
<!-- 2026-11-30 (i9, S5 of the pre-freeze hunt, COORD 20261130T221656Z, claude/i9-constant-fidelity). The port is
     golib builtin.ComplexDivision.cs against runtime/complex.go at the go1.26.11 pin; the emission is
     complexDivision.go. Census before the change, five targets: no non-constant complex division in std
     production code, one behavioral site (NamedNumericIncDec, a named type, whose emission does not move). -->

<!-- Docs review 2026-10-22: point-in-time figures moved out of the prose (not re-measured by any guard).
     GoShift wrapper operator (2026-08-09): TestINDCCA/P256/Generic was a 20-minute timeout on the board;
     the fixed path ran in 0.31 s against Go's 0.66 s (platform not recorded).
     GoShift footprint: of ~3,556 corpus shifts, ~80% stay native, ~20% become .Rsh/.Lsh.
     Negative shift count (2026-09-28): 65 signed non-constant counts on linux and 64 on windows at
     GOARCH=amd64, none on a named receiver, 2 more type-parameter counts.
     Int-min literals: full-stdlib A/B footprint exactly the one mutator.cs line.
     CS8778 (2026-08-08): 607 of the corpus's 620 warnings were rngCooked; 620 -> 0 after the change;
     wholeExprIsCastOfType then had 17 call sites. -->

---

[← Constant Values](constants.md) · [Index](README.md) · [Named Numeric Types and Constant Contexts →](named-numeric-types.md)
