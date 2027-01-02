# Expression Switch Statements

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#expression-switch-statements)
Go expression-based `switch` statements are flexible: cases do not fall through automatically (no `break` needed), and the `fallthrough` keyword runs the next case body bypassing its expression. Based on the [Manual Tour of Go Conversions](https://github.com/ritchiecarroll/go2cs/tree/master/src/archived/Examples/Manual%20Tour%20of%20Go%20Conversions), converting to `if / else if / else` is the best choice for most cases. When every case label is a C# **compile-time constant** and there is no `fallthrough`, a traditional C# `switch` works. "Constant" here means a C# `const` — a literal, a computed literal expression (`a + b`), or a *typed* basic-type const — not merely a Go constant. A case label that references a plain variable, a struct field (`case frame.fp`), an *untyped* / named-type / cross-package const emitted as `static readonly` (`case goarch.PtrSize`), or an address-of expression (`case &g`) is **not** a C# constant, so a C# `switch` case label there is invalid (CS9135 / CS0150). Such a switch, when it has no `fallthrough`, is still a C# `switch`, a **pattern switch** that binds the tag in each clause and tests it in a `when` guard: `switch (tag) { case var ᴛ when ᴛ == frame.fp: { … break; } … }`. C# tries the guards in label order, stops at the first that holds, and tries `default` last wherever it is written, which is Go's order label for label. A clause's labels join with `||`, and the same constant-vs-runtime-value test chooses each clause's operator: a clause whose labels are all C# constants keeps a constant pattern (`case 3 or 4:`), any other compares with `==` (or `AreEqual` for an interface tag). A pattern switch nested in another's clause names its variable `ᴛ2`, `ᴛ3`, since the outer `ᴛ` is in scope there, counted past the function's type-switch case labels ([below](#a-nested-pattern-switch-tag-is-numbered-past-the-functions-type-switch-labels)). A Go `break` in a clause exits the switch and a `continue` the enclosing loop, exactly as written. (Guarded by `SwitchLabelSideEffectOrder`, whose labels log every evaluation, output-compared vs Go.) A **string** tag governs on `ᐧ` instead and compares in each guard, `switch (ᐧ) { case {} when cmd == "get"u8: … }` ([below](#a-string-tag-compares-under-the-expressionless-governor)). A switch **with** `fallthrough` still lowers to an `if / else if` chain over a temp (`var exprᴛ1 = tag; if (exprᴛ1 == frame.fp) …`), or over the tag itself when it is read in place ([below](#a-tag-that-is-one-plain-name-is-read-in-place-or-named-after-it)): its cases are expanded to standalone `if` statements with a local fall-through flag — the most complex (and least pretty) scenario. In that chain a Go `break` inside a case has no enclosing C# switch to target (CS0139), so a case body that contains such a break is wrapped in a `do { … } while (false)` — the break exits that one-shot loop, i.e. the case. The wrap is emitted only for a case whose body actually has a switch-targeting `break` (one not caught by a nested loop/switch/select), so every other case is unchanged. (A `break` inside a *nested* loop within the case still targets that loop, as in Go.) In that if-chain form a **trailing `default:` reached via fallthrough** is emitted as a *guarded* `if (fallthrough || !match) { … }` — the guard is needed so the default does not run after a matched-but-non-fallthrough case, but C# cannot prove it always executes. So when such a guarded-default switch is the last statement of a **value-returning** function and every case is terminal, C# reports CS0161 ("not all code paths return a value") even though the Go `default` makes the switch exhaustive (runtime `startpanic_m`). Because a guarded-terminal-default switch cannot be legally followed by reachable Go code (it always returns/exits), the converter emits an unreachable `return default;` after the if-chain to satisfy C#'s definite-return analysis — gated on the enclosing function/literal actually returning a value (via its own return signature), so a `void` function or a switch that isn't terminal is unaffected. (Guarded by the `SwitchFallthroughDefaultReturn` behavioral test.) A comparison case may use a C# relational/constant pattern (`case {} when x is < 0`) only when the compared-to operand is a C# compile-time constant; for a variable (`case x == y`) or a `static readonly` const (untyped/cross-package), it falls back to a `when` guard (`case {} when x == y`) — a relational pattern there is invalid (CS9135).

## A string tag compares under the expressionless governor
C# chooses a switch's GOVERNING type through a user-defined implicit conversion whenever exactly one reaches a
classic governing type (an integer, `char`, `bool`, `string` or an enum), even in a pattern switch. golib's
`@string` has one, to `System.String`, so `switch (tag)` over a Go string would bind `ᴛ` as a decoded .NET
string: `ᴛ == "get"u8` does not compile, and where a label does compile (`ᴛ == s`, `s` an `@string`) the guard
compares UTF-16 text, under which two different invalid UTF-8 byte strings both decode to U+FFFD and compare
equal. A tag whose Go underlying type is string (a named string type and `sstring` included) therefore never
governs the switch. The switch governs on `ᐧ`, the form an expressionless `switch {` takes, and each guard compares
the tag itself, when it is read in place ([below](#a-tag-that-is-one-plain-name-is-read-in-place-or-named-after-it)),
or a temp that holds the tag's own type:
<!-- illustration: not converter output -->
```csharp
switch (ᐧ) {
case {} when cmd == "get"u8: {
    return 1;
}
case {} when cmd == alt: {
    return 2;
}}
```
The `==` is golib's byte-wise `@string` equality, as in the chain, and the clauses keep the pattern switch's block
structure, Go's default position and bare `break`/`continue`. A named numeric is re-governed too, to its
underlying integer (a `typeof` probe reads `byte` for a `num:uint8` wrapper), which compares the same values, so
it keeps the pattern switch. Guarded by `SwitchLabelSideEffectOrder`'s `bytesNotText`, which switches on two
different invalid UTF-8 strings: a decoded compare takes the wrong arm in both, and the Output phase names them.

## A tag that is one plain name is read in place, or named after it
Go evaluates a switch tag once. When the tag is one plain name, the converter avoids the anonymous `exprᴛN` temp
in one of two ways.

**Read in place.** A local variable or parameter is compared directly in every label test when reading it again
cannot give a value different from the one Go read:
- it is not a package variable or a field;
- its address is never taken, directly or through a pointer-method call;
- no func literal reads or writes it, so no closure or goroutine can change it;
- no case label calls a function (a type conversion is not a call) or receives from a channel, since either runs
  between two label tests;
- in a switch with `fallthrough`, no clause body assigns it, because that chain tests a later label after an
  earlier body has run.

The Tour of Go's switch is read in place:
<!-- source: src/tests/Behavioral/TempNamedAfterIdentifier/main.go:15-22 -->
```go
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS")
	case "linux", "windows", "freebsd":
		fmt.Println("known")
	default:
		fmt.Println("other")
	}
```
<!-- source: src/tests/Behavioral/TempNamedAfterIdentifier/main.cs.target:14-27 -->
```csharp
    @string os = runtime.GOOS;
    switch (ᐧ) {
    case {} when os == "darwin"u8: {
        fmt.Println("macOS");
        break;
    }
    case {} when os == "linux"u8 || os == "windows"u8 || os == "freebsd"u8: {
        fmt.Println("known");
        break;
    }
    default: {
        fmt.Println("other");
        break;
    }}
```

**Named after it.** Any other tag that is one plain name, a constant or a package variable included, keeps a temp
named after it. Here a label calls a function, so `s` is copied once:
<!-- source: src/tests/Behavioral/TempNamedAfterIdentifier/main.cs.target:87-89 -->
```csharp
    var sᴛ1 = s;
    switch (ᐧ) {
    case {} when sᴛ1 == strings.ToLower("A"): {
```
A selector, call or index keeps `exprᴛN`, because a name taken from one segment would hide what was read. The `N`
of a named temp counts up within the function. The `exprᴛN` counter still counts the switch, so no other temp is
renumbered, and a function can show `exprᴛ2` with no `exprᴛ1`.

A `select` case follows the second rule and always keeps its temp: a case whose channel is one plain name takes that
name (`quitᴛ1` for `<-quit`; a send `c <- 1` gives `cᴛ1`), and the same channel in two cases gives `chᴛ1` and
`chᴛ2`. Any other channel keeps `selᴛN`. Guarded by `TempNamedAfterIdentifier` (output-compared with Go) and the
converter test `TestSwitchAndSelectTempsAreNamedAfterTheIdentifier`.

## A nested pattern switch tag is numbered past the function's type-switch labels

A pattern switch at the top of a clause binds its tag as `ᴛ`. One nested in another's clause cannot reuse `ᴛ`,
which is still in scope, so at depth `d` it takes `ᴛ<L+d>`, where `L` is the number of type-switch case labels in the
enclosing function. A binding-less type-switch label declares `ᴛ0`, `ᴛ1`, … for the whole of its section
([Type Switch](type-switch.md)), so a tag numbered from `ᴛ2` collided with the third label of an enclosing type
switch:

<!-- source: src/tests/Behavioral/TempNameFamilies/second.go:13-24 -->
```go
func f8(x, a, b any) {
	switch x.(type) {
	case error, fmt.Stringer, fmt.Formatter:
		switch a {
		case 1, str("p"):
			switch b {
			case 2, str("q"):
				fmt.Println("F8")
			}
		}
	}
}
```

<!-- source: src/tests/Behavioral/TempNameFamilies/second.cs.target:14-33 -->
```csharp
internal static void f8(any x, any a, any b) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<error>(out var _):
    case {} ᴛ1 when ᴛ1._<fmt.Stringer>(out var _):
    case {} ᴛ2 when ᴛ2._<fmt.Formatter>(out var _): {
        switch (a) {
        case var ᴛ when AreEqual(ᴛ, (nint)1) || AreEqual(ᴛ, ((str)(@string)"p")): {
            switch (b) {
            case var ᴛ5 when AreEqual(ᴛ5, (nint)2) || AreEqual(ᴛ5, ((str)(@string)"q")): {
                fmt.Println("F8");
                break;
            }}

            break;
        }}

        break;
    }}

}
```

Here `str` is a defined `string` type. The function has three type-switch labels, so the depth-2 tag is `ᴛ5`; in a
function with no type switch it stays `ᴛ2`. A function whose pattern switches nest two or more deep also starts its
statement temps past `L + D`, `D` being the deepest nesting, so a hoist never lands on a tag
([Multi-assignment](multi-assignment.md#every-statement-temp-is-numbered-past-the-pattern-temps-its-function-declares)).

Guarded by: `TempNameFamilies` (output-compared with Go).
<!-- 2026-12-10, P6-TEMP-FAMILY-UNIFY (T34, COORD 20261210T123944Z; census 20261210T124145Z): the nested tag counted
     from ᴛ2 regardless of the enclosing type switch's labels, CS0136 at second.cs(22,22) on base 532778f87f. The rule
     lives in tempNumbering.go (switchTagTempName). -->

## A switch on a `static readonly` constant tag compares in `when` guards
A switch TAG that is itself a constant emitted as `static readonly` -- an untyped const's `UntypedInt` wrapper (`switch goarch.PtrSize`, reflect abi.go) or a `uintptr`-struct const -- cannot govern a C# switch on constant labels: the int case labels are not constants OF the wrapper struct type, and a constant pattern fails the same way (CS9135). The recorded tag type is no help (go/types records the untyped constant's DEFAULT type in tag position), so the gate is on the object resolution: a constant-valued tag that is not a true C# `const` takes the pattern switch with every clause in a `when` guard (the wrapper's `==` operators) and no constant pattern:
<!-- source: src/tests/Behavioral/CrossPkgUser/main.cs:200-201 -->
```csharp
switch (CrossPkgLib.Precision) {
case var ᴛ when ᴛ == 1: {
```
A variable tag stays switchable. Guarded by `CrossPkgUser` / `CrossPkgLib`.

## A leading constant-true case stays opaque to the compiler
Go's `switch { case true: ... case cond: ... }` (time parseStrictRFC3339 deliberately disabling its strict checks) compiles the LATER cases as dead code; a foldable `when true` makes C# reject them outright (CS8120). A constant-true case condition on a NON-LAST clause therefore emits the golib `ᐧᐧ` marker -- a `static readonly bool` the compiler cannot fold:
<!-- source: src/tests/Behavioral/ExprSwitch/ExprSwitch.cs:245 -->
```csharp
case {} when ᐧᐧ: {
```
The marker is deliberately SEPARATE from the const `ᐧ` switch governor: that const's foldability is itself load-bearing (`case ᐧ when ...` label patterns need a constant, and an infinite `for (...; ᐧ ;...)` relies on the fold for reachability proofs -- CS9135/CS0161 when it was made readonly in place). Guarded by `ExprSwitch`.

## No constant pattern against a named-numeric wrapper
A constant expression whose CONTEXTUAL type is a wrapper struct -- golib `uintptr` or any `/*num:...*/` named numeric (time's `Duration`) -- can never be a C# constant, so no constant/relational pattern can compare against it: `d is >= 0` types the literal 0 as Duration (CS9135). The lowering keeps the plain operator form (`d >= 0`, the wrapper's operators). Guarded by `ExprSwitch` (the `pace` switch).

## A clause that compares one call several times keeps one comparison for each label

A clause of a tagless switch whose labels compare one operand with constants becomes a single pattern, `x is > 3 or < 0`,
and a pattern reads its operand once. Go evaluates the operand again for each label that it tests, so an operand that
calls something, or receives from a channel, keeps the comparisons apart:

<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/main.go:133 -->
```go
case next() > 3, next() < 0, next() == 3:
```
<!-- source: src/tests/Behavioral/CaseAndPackageOperandOrder/main.cs.target:219 -->
```csharp
case {} when (next() > 3) || (next() < 0) || (next() == 3): {
```

Guarded by `CaseAndPackageOperandOrder`, whose `next` counts its calls.

## A complex or `uintptr` label compares with `==`, never as a constant pattern

C# has no constant of a struct type, and three Go basic types are structs in C#: `uintptr` (golib) and the
complex types (`complex128` is `System.Numerics.Complex`, `complex64` is golib's). A switch label whose type is one
of them, by its underlying type, never becomes a constant pattern (`beta is 0D`) or a constant case label
(`case 0D:`); the clause keeps Go's operator in a `when` guard. A tagless switch tests the type of the
comparison's operand, a tagged one the type of each label:

<!-- source: src/tests/Behavioral/ComplexSwitchLabels/main.go:5-16 -->
```go
func scale(beta complex128, c []complex128) {
	switch {
	case beta == 0:
		for j := range c {
			c[j] = 0
		}
	case beta != 1:
		for j := range c {
			c[j] *= beta
		}
	}
}
```
<!-- source: src/tests/Behavioral/ComplexSwitchLabels/main.cs.target:7-20 -->
```csharp
internal static void scale(complex128 beta, slice<complex128> c) {
    switch (ᐧ) {
    case {} when beta == 0D: {
        foreach (var j in range(len(c))) {
            c[j] = 0D;
        }
        break;
    }
    case {} when beta != 1D: {
        foreach (var j in range(len(c))) {
            c[j] *= beta;
        }
        break;
    }}
```

A tagged switch over a complex tag compares each label with the tag, and a clause with several labels joins
them with `||`:

<!-- source: src/tests/Behavioral/ComplexSwitchLabels/main.go:42-52 -->
```go
func tagged(c complex128) string {
	switch c {
	case 0:
		return "zero"
	case 1, 1i:
		return "unit"
	case complex(2, 3):
		return "two-three"
	}
	return "other"
}
```
<!-- source: src/tests/Behavioral/ComplexSwitchLabels/main.cs.target:52-65 -->
```csharp
internal static @string tagged(complex128 c) {
    switch (c) {
    case var ᴛ when ᴛ == 0D: {
        return "zero";
    }
    case var ᴛ when ᴛ == 1D || ᴛ == 1D.i(): {
        return "unit";
    }
    case var ᴛ when ᴛ == complex(2D, 3D): {
        return "two-three";
    }}

    return "other";
}
```
<!-- gonum's blas/gonum level3cmplx128.go and level3cmplx64.go (the grpc closure) were the measured members: 28 labels,
CS9135, at master d9b1b9f4d5. The uintptr arm of the same predicate is older; the complex arm and the tagless screen joined
it in one predicate, switchLabelHasNoCSharpConstant (visitSwitchStmt.go). Census at that master: std (windows, linux,
darwin) 0 complex labels; behavioral only DefinedComplexConst, a named complex tag already on the == form. -->

Guarded by: `ComplexSwitchLabels` (tagless `==` and `!=` over complex128 and complex64, a tagged complex128 switch
with single, multi-value and computed labels, and a tagless `||` of two comparisons), output-compared vs `go run`;
`DefinedComplexConst` (a defined complex tag).

## An index-expression case label falls back to equality
A case label that INDEXES a package-level array/slice variable (`case Typ[UntypedNil]:` — go/types
operand.go, where `Typ` is the universe `*Basic` array) is a runtime value, never a C# constant. The
constant-pattern form is doubly broken there: C# parses `case Typ[UntypedNil]:` in pattern position
as an array TYPE (CS0246 + CS0270). `canUsePatternMatch` rejects an `*ast.IndexExpr` label the same way
it rejects a non-constant identifier/selector, so the clause takes the `==`/`AreEqual` comparison the
multi-value arm already produced:
<!-- illustration: not converter output -->
```csharp
case var ᴛ when AreEqual(ᴛ, Typ[UntypedNil]): {   // NOT `case Typ[UntypedNil]:`
```
(Guarded by the `IndexExprCaseLabel` behavioral test — single- and multi-label clauses indexing a
package-level array var, output-compared vs Go.)

## Literal case labels under a named-type tag compare through a cast

A tagged switch whose tag type is a NAMED (non-interface) type — net/http's
`func (code socksReply) String()` switching on `code` — renders the tag as a generated wrapper
struct. An untyped-LITERAL label adopts the tag's named type in Go (go/types records it on the label
expression), but its C# render is a bare literal of the UNDERLYING type, which can neither be a
constant pattern (`case 0x01:` — CS9135, constant pattern against the wrapper) nor compare bare
(`ᴛ == 0x01` is ambiguous between the wrapper's `==` and the underlying's built-in `==`, both
reachable through the wrapper's two-way implicit operators — the same ambiguity family as the
named-string consts). Two converter pieces:

1. the pattern-match decision excludes any named-wrapper tag (`tagIsNamedWrapper`, beside the
   existing `namedTypes`/`tagIsStaticReadonlyConst` gates — those could not catch the mixed
   const-ident + literal switch, because the per-label screening short-circuits once `allConst`
   goes false and never reaches its named-type check);
2. a CONSTANT label that is not an ident/selector/conversion-call (those already render AT the
   wrapper type) casts to the tag type:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
switch (code) {
case var ᴛ when ᴛ == socksStatusSucceeded: {     // named-const label — no cast
    return succeededˢ;
}
case var ᴛ when ᴛ == (socksReply)(0x01): {       // literal label — cast to the tag type
    return generalSocksServerˢ;
}
```
<!-- from src/core/net/http/socks_bundle.cs (`socksReply.String`); the `ˢ` names are the hoisted string literals. -->

The same cast applies to an ALL-literal switch over a named type, which would otherwise take the
ambiguous bare `==` form. (Guarded by `NamedNumericSwitchLiteral`
— a mixed named-const + literal switch including a multi-label clause, and an all-literal switch,
output-compared vs Go.)

A **string literal** needs no cast: it renders as a `"…"u8` span, and the wrapper of a defined string type has an `==` of its own
for one, the same that `v == "get"` takes outside a switch. The cast would make a string at every test. A label
whose type matters keeps it: a conversion, a constant that is not a plain literal, a literal with bytes that are no UTF-8.

<!-- source: src/tests/Behavioral/SwitchStringLabels/main.cs.target:26-30 -->
```csharp
    switch (ᐧ) {
    case {} when v == "get"u8 || v == "head"u8: {
        return "read";
    }
    case {} when v == ""u8: {
```
(Guarded by `SwitchStringLabels`: every kind of string label under a defined string type and under an interface, output-compared vs Go.)
<!-- at landing: full-stdlib footprint 12 files: socks_bundle, archive/zip, encoding/xml, go/printer, go/types,
internal/poll and the syscall zsyscall shims. -->

## Constant case labels under an interface tag take their default type

Go compares an interface tag with each case label as `==` does: an untyped constant label is first
converted to its default type, and the comparison then needs the same dynamic type and the same value. So
`switch x { case 1: }` matches an `int` 1 and nothing else, not an `int32` 1 or an `int64` 1.

A label renders as C# writes the constant, which is not always that type. A small integer literal is a C#
`int` (`System.Int32`), a named untyped constant is a golib `UntypedInt` or `UntypedFloat` wrapper, and a
string literal is a `"…"u8` span. Rendered bare, `case 1:` is an Int32 constant pattern: a boxed Go `int`
(a `nint`) never matches it, and a boxed `int32` does. A wrapper label matches no dynamic value at all.
Only the span is right as it stands: golib's `AreEqual(object, ReadOnlySpan<byte>)` asks whether the interface holds
a `string` of those bytes, and makes no string to ask it.

Each other label takes the cast the interface `==` takes (`untypedConstBoxCast`, the rule in
[empty-interface](empty-interface.md)), in the constant switch, in the guarded pattern switch and in the
fallthrough chain:

<!-- source: src/tests/Behavioral/InterfaceSwitchConstCase/InterfaceSwitchConstCase.cs.target:22-34 -->
```csharp
    switch (x) {
    case (nint)1: {
        return "int";
    }
    case 2.5D: {
        return "float";
    }
    case (rune)'a': {
        return "rune";
    }
    case var ᴛ when AreEqual(ᴛ, "a"u8): {
        return "string";
    }
```

A `(nint)` constant is still a C# constant, so a multi-value clause keeps its pattern:
`case (nint)10 or (nint)11 or (nint)12:`. A float literal (`2.5D`) and a rune literal (`(rune)'a'`) already
render at their default type and stay as written, and so do a typed constant, a conversion and a constant of a
named type. A tagless switch whose case is `y == 2` with `y` an interface renders the comparison as a pattern,
and its constant takes the same cast: `case {} when y is (nint)2:`. A tagless switch compares each label with
`true`, so a label that is itself an interface (`switch i := any(true); { case i:`) is `case {} when AreEqual(i, true):`.
(Guarded by `GoTestProgramShapes`.)

A NAMED untyped complex constant (`case C:` with `const C = 2 + 3i`) is not covered: it renders as a wrapper
the cast does not reach. It is the same gap as boxing that constant into any interface (`fmt.Println(C)`),
a separate item.

A label of an interface type under a CONCRETE tag (`switch f { case zero:` with `f` a `real` and `zero` an interface
variable) goes through `AreEqual` too, as `f == zero` does: `case var ᴛ when AreEqual(ᴛ, zero):`. The other labels of
the same clause keep `==`.

(Guarded by `InterfaceSwitchConstCase`: every untyped constant kind and the typed near misses at every
width, named constants, constant expressions, multi-value and mixed clauses, `default` first, in the middle
and last, `fallthrough`, a call as the tag, the tagless form, and interface labels under a concrete tag,
output-compared vs Go.)
<!-- R, claude/r-switch-literals, 2026-11-30/12-01, i9's S3 and C1 (inbox/COORD/20261130T213747Z-i9.md and
214546Z-i9.md). Red at 8bee22e556: the row did not compile (C1's CS1503 at 10 sites); with only the string
sites patched, the base emission differed from Go on 20 of 121 output lines, including `int32(1)` matching
`case 1`. Source census, five targets, std with and without tests: 0 sites. -->

## A case label that binds as loosely as `==` keeps its parentheses

<!-- 2026-12-22, claude/p3-constants-followup, COORD 20261222T113650Z items 1 and 3 and 120902Z. Before this,
`switch v { case a && b: }` emitted `case var ᴛ when ᴛ == a && b`, which C# reads as `(ᴛ == a) && b`: with
a, b := true, false and v false the case missed where Go hits, and `case b || a:` hit where Go misses, with no
error. A comparison label did not compile (`ᴛ == x == y`, CS0019). The same at master. -->
A label that is not a C# constant is tested as `ᴛ == label` in a `when` clause. Go compares the whole label with
the tag, so a label whose top operator binds as loosely as `==`, or more loosely, is one parenthesized operand of
that comparison. Those operators are `==`, `!=`, `&`, `^`, `|`, `&&` and `||`:

<!-- source: src/tests/Behavioral/SwitchLabelOperatorPrecedence/main.go:76-81 -->
```go
	switch v {
	case a && b:
		return "a && b"
	case a || b:
		return "a || b"
	}
```
<!-- source: src/tests/Behavioral/SwitchLabelOperatorPrecedence/main.cs.target:75-81 -->
```csharp
    switch (v) {
    case var ᴛ when ᴛ == (a && b): {
        return "a && b";
    }
    case var ᴛ when ᴛ == (a || b): {
        return "a || b";
    }}
```

Without the parentheses C# reads `ᴛ == a && b` as `(ᴛ == a) && b`. A comparison as a label is the same case, and
unparenthesized it did not compile:

<!-- source: src/tests/Behavioral/SwitchLabelComparison/main.go:23-28 -->
```go
	switch v {
	case name == "go":
		return "name == go"
	case name != "go":
		return "name != go"
	}
```
<!-- source: src/tests/Behavioral/SwitchLabelComparison/main.cs.target:24-30 -->
```csharp
    switch (v) {
    case var ᴛ when ᴛ == (name == "go"u8): {
        return "name == go";
    }
    case var ᴛ when ᴛ == (name != "go"u8): {
        return "name != go";
    }}
```

A constant label of that form (`case true && false:`, `case 1 == 1.0:`) takes the same parentheses. A label
whose top operator binds tighter than `==` keeps the Go text: `case x < y:` is `ᴛ == x < y`, `case !a:` is
`ᴛ == !a`, and a label that is already a cast or a call is unchanged. Each label of a list is parenthesized on
its own: `case a && b, c || d:` is `ᴛ == (a && b) || ᴛ == (c || d)`.

(Guarded by `SwitchLabelOperatorPrecedence`, where the unparenthesized form compiled and gave Go's answer on the
wrong side, and by `SwitchLabelComparison`, where it did not compile; both output-compared vs Go.)
<!-- src/go2cs/visitSwitchStmt.go caseLabelAsEqualityOperand; unit test
TestCaseLabelIsParenthesizedAsAnEqualityOperand. -->

## A constant case label C# has no constant for compares with `==`

<!-- 2026-12-22, claude/p3-constants-followup, COORD 20261222T113650Z item 4. Before this,
`case uint64(math.MaxUint64) - 1:` and `case ^int(0):` were emitted as C# constant patterns and failed CS0150
("a constant value is expected"). -->
Go folds every constant label. C# accepts a case label only when it is a constant expression in C#'s own sense, and
two renderings of a Go constant are not: a conversion or an arithmetic step over a constant that C# declares as a
property or a `static readonly` field (`math.MaxUint64` is a golib `UntypedInt`), and a complement at Go's `int`
or `uint` width, which is a cast to `nint` or `nuint`. Such a label is compared with `==` in a `when` clause,
and the labels C# does accept stay constant patterns beside it:

<!-- source: src/tests/Behavioral/SwitchLabelBeyondCSharpConstant/main.go:18-25 -->
```go
	switch v {
	case uint64(math.MaxUint64) - 1:
		return "max - 1"
	case uint64(math.MaxUint64):
		return "max"
	case 0:
		return "zero"
	}
```
<!-- source: src/tests/Behavioral/SwitchLabelBeyondCSharpConstant/main.cs.target:15-24 -->
```csharp
    switch (v) {
    case var ᴛ when ᴛ == (uint64)Δmath.MaxUint64 - 1: {
        return "max - 1";
    }
    case var ᴛ when ᴛ == (uint64)Δmath.MaxUint64: {
        return "max";
    }
    case 0: {
        return "zero";
    }}
```

(Guarded by `SwitchLabelBeyondCSharpConstant`: conversions of `math` limits, complements at `int`, `uint` and a
defined type, a named constant under a sign, and the literal labels that stay patterns, output-compared vs Go.)
<!-- src/go2cs/visitSwitchStmt.go compoundLabelHasNoCSharpConstant and isStaticReadonlyConstObject; unit test
TestCaseLabelWithoutACSharpConstantIsCompared. -->

## A trailing `default` in a switch WITH `fallthrough` is guarded on `!match`
A Go `switch` with no fallthroughs is a C# switch, whose `default` runs only when no case matched. A
`fallthrough` takes the `if / else if / … / else { default }` chain, and it also **breaks the chain**: the case that `fallthrough` targets is emitted as a SEPARATE, `!match`-guarded `if`
(`if (fallthrough || !match && <labels>) { … }`) so it can be entered both by falling through and by a
direct match. A trailing `default` after such a case cannot be that `if`'s bare `else` — which
would fire whenever the fallthrough-target `if` is false, i.e. **after any matched NON-fallthrough case**, not
only when nothing matched. fmt's `printValue` is exactly this shape:

```go
switch f.Kind() {
case reflect.Int, …: p.fmtInteger(…)          // a matched non-fallthrough case
case reflect.Pointer: … ; fallthrough
case reflect.Chan, reflect.Func, reflect.UnsafePointer: p.fmtPointer(f, verb)
default: p.unknownType(f)                        // must not run after fmtInteger
}
```

so a bare `else` would format an `int` slice element with `fmtInteger` AND then `unknownType`,
breaking `%v` of every composite. The trailing default is emitted `else if (!match) { /* default: */ }`
(matchVarName; `fmt/print.cs`'s `printValue` carries it). This is byte-equivalent to the
bare `else` in a pure else-if chain (the default is reached only when `!match` either way) and correct
in the broken chain, so it is a safe general lowering. Like the fallthrough-reached default, the guarded
form leaves C# unable to prove exhaustiveness, so a value-returning terminal switch still gets its
trailing `return default;`. Guarded by `SwitchFallthroughDefault` (a `fallthrough`+`default` switch
where a matched non-fallthrough case must NOT run the default, output-compared vs Go).

## Conditions that can hold together: the first clause that matches is the only one
The labels of a tag are constants and exclude one another. The conditions of a switch without a tag do not, nor do labels
that are variables or calls, and Go takes the first that holds and tests none after it:

<!-- source: src/tests/Behavioral/SwitchFallthroughDefault/main.go:29-39 -->
```go
	switch {
	case x < 2:
		fmt.Print("small ")
	case x < 4:
		fmt.Print("falls ")
		fallthrough
	case x < 6:
		fmt.Print("middle ")
	case x < 8:
		fmt.Print("large ")
	}
```

The `if` of a `fallthrough`'s target stands by itself, so an `else if` below it says only that the target did not match. A
clause there asks `!match` as well:

<!-- source: src/tests/Behavioral/SwitchFallthroughDefault/main.cs:28-41 -->
```csharp
    var matchᴛ1 = false;
    if (x is < 2) { matchᴛ1 = true;
        fmt.Print("small ");
    }
    else if (x is < 4) { matchᴛ1 = true;
        fmt.Print("falls ");
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && x is < 6) {
        fmt.Print("middle ");
    }
    else if (!matchᴛ1 && x is < 8) { matchᴛ1 = true;
        fmt.Print("large ");
    }
```

Where a `default` in the middle takes part, the labels are evaluated once, in order and up front, into the number of the
clause that matched, and each clause compares that number. A label that is a call is so asked once, and none after the one
that holds:

<!-- source: src/tests/Behavioral/SwitchFallthroughDefault/main.cs:74 -->
```csharp
    var matchᴛ2 = (ask("zero", x == 0)) ? 1 : (ask("big", x > 5)) ? 3 : (ask("odd", x % 2 == 1)) ? 4 : 0;
```

A switch whose labels are constants keeps the plain chain. Guarded by `SwitchFallthroughDefault`.
<!-- 2026-12-24, COORD: visitSwitchStmt.go clauseNeedsMatchGuard, switchLabelsExclude, matchIsIndex. Before, `first(0)` printed
     "small large 0", silently, as 1.26.11.1 does; found by random control flow beside Go. -->

## A NON-TRAILING `default` is guarded on the PRECOMPUTED any-case-match, never the running flag
Go allows `default` in **any** clause position and still picks it only when no case matches — position
is presentation, not semantics. The if-chain lowering emits clauses in **source order**, so a default
that is not last is guarded by a predicate that has only seen the arms emitted *before* it. Every clause
after such a default is then dead code, and the default body runs for values those clauses own. Two
shapes reach the chain, and the corpus held a live instance of each:

**Fallen into.** `encoding/json`'s `decode.go` `array` is the witness:

```go
switch v.Kind() {
case reflect.Interface:
	if v.NumMethod() == 0 { … return nil }
	fallthrough
default:
	d.saveError(&UnmarshalTypeError{Value: "array", Type: v.Type(), …})
	d.skip()
	return nil
case reflect.Array, reflect.Slice:
	break
}
```

The default participates in fallthrough, so it **cannot** be reordered — the `fallthrough` link is
source-order-sensitive. Guarded by the running match flag, for a slice or array target the flag is
still `false` there (only the `Interface` arm has run), so the error arm would fire and the
`Array, Slice` arm below it would be unreachable: `json.Unmarshal` would fail **every** JSON array
whose target is not a bare `interface{}` — `json: cannot unmarshal array into Go value of type
[1]interface {}` for a fixed-size array (which is how `net/rpc/jsonrpc` passes its `[1]any` params),
and the identical error for every `[]T`. The default therefore reads the **precomputed** any-case-match
built for the mirror shape — the OR of every case condition in the switch, materialized ahead
of the chain — so it fires only when nothing matches:

<!-- illustration: not converter output -->
```csharp
var exprᴛ1 = v.Kind();
var matchᴛ2 = exprᴛ1 == reflect.ΔInterface || (exprᴛ1 == reflect.Array || exprᴛ1 == reflect.ΔSlice);
if (exprᴛ1 == reflect.ΔInterface) { … fallthrough = true; }
if (fallthrough || !matchᴛ2) { /* default: */ … }
if (exprᴛ1 == reflect.Array || exprᴛ1 == reflect.ΔSlice) { … }
```
<!-- condensed from src/core/encoding/json/decode.cs (`array`). -->

**Participating in no fallthrough at all.** A non-constant-label tagged switch with no `fallthrough` at
all is a pattern switch, where `default` stays in Go's position and C# tries it last. One that has
fallthroughs elsewhere *moves* such a default clause to the end. A **constant**-label switch
that has fallthroughs elsewhere also lowers to the chain, outside that reorder gate, and an un-moved
default emitted as a **bare block** would run unconditionally: `internal/bisect`'s `parsePattern`
leads with `default: return …parseError`, so every bisect pattern parse would return "invalid pattern
syntax" and all six digit arms below it would be dead code. (`regexp/syntax`'s `parseEscape` has the
identical shape, and its default body re-tests `!isalnum(c)`, which happens to exclude every one of its
own case labels.)

Such a default is guarded **in place** — `if (!matchᴛ2) { /* default: */ … }` — rather than reordered.
Widening the reorder gate would not do: reordering moves the clause's *statements*, but
comments attach by source position, so `parseEscape`'s default-clause commentary would migrate up into
the octal arm above it. Guarding in place needs no code motion, keeps the emitted C#
in Go's clause order, and costs nothing structurally — emitting an `if` instead of a bare block is
precisely what lets the following clause keep its `else`, which is the CS8641 problem the reorder
exists to avoid in the first place.

Guarded by `JsonFixedArrayUnmarshal`, which unmarshals JSON arrays into `[1]any`, `[2]int`, `[3]string`,
nested `[2][2]int` and a struct array — including the over-length (truncate) and under-length
(zero-fill) cases — and, in the other direction, asserts that the `default` arm still produces Go's
exact error for the targets it genuinely owns, so the guard cannot be an over-broad one.

## A switch that is terminating by the Go spec ends with `return default;`
A guarded default, in any position, leaves C# unable to prove that the if-chain always leaves the
function, so a value-returning function that ends in such a switch needs the unreachable trailing
`return default;` the sections above describe. The converter's own per-clause test is conservative:
a clause that ends in a `for` with no condition reads as falling out of the switch, and a default
that is not the last clause did not set the flag at all. So the trailing return also asks the Go
specification's rule for a terminating statement (`isGoSpecTerminating`, given the switch's label so a
`break Label` counts). The switch has a default, no clause breaks out of it, and every clause ends in a
terminating statement or a `fallthrough`. modernc.org/libc's `(*mutex).lock` is the witness:

```go
switch typ {
default:
	fallthrough
case 0:
	return 10
case 1:
	for n := 0; ; n++ {
		if n == 3 {
			return int32(20 + n)
		}
	}
}
```

Before this, the function did not compile (CS0161). A switch with a clause that falls out is not
terminating and keeps its own final return. Guarded by `TerminatingSwitchDefaultFallthrough`, which has a
leading default, a middle default and a non-terminating control, output-compared vs Go.

## A clause's `else` may only be dropped when EVERY preceding clause terminates
This governs only a switch with `fallthrough`<!-- since seat #28 -->: the shape below has none, so it
emits as a pattern switch, as the excerpt from `src/core` below shows. In the if-chain lowering the converter omits the `else` before a clause when the preceding clause
ended in a `return` — the chain is then unnecessary, since control cannot reach the later clause
anyway. Dropping the `else` is sound only when **every** preceding clause terminates; a *shallow* "the
last statement emitted was a return" flag reports only the **immediately** preceding clause.

For a `case` the difference is invisible: its condition cannot match a value an earlier case already
matched, so an unchained `if` simply evaluates to false. For `default:` it is silently fatal —
`default` has no condition and therefore *always* runs. os's `(*Process).wait` (Windows) is exactly this shape:

```go
switch s {
case syscall.WAIT_OBJECT_0:      // a bare `break` — falls OUT of the switch
	break
case syscall.WAIT_FAILED:
	return nil, NewSyscallError("WaitForSingleObject", e)
default:
	return nil, errors.New("os: unexpected result from WaitForSingleObject")
}
```

The `break` case is not a Go terminating statement, so in the if-chain the default keeps its `else`. As a
pattern switch, each clause is its own `case`, so there is no `else` to lose:

<!-- source: src/core/os/windows/exec_windows.cs:41-51 -->
```csharp
    switch (s) {
    case var ᴛ when ᴛ == syscall.WAIT_OBJECT_0: {
        break;
        break;
    }
    case var ᴛ when ᴛ == syscall.WAIT_FAILED: {
        (ps, err) = (default, NewSyscallError(waitForSingleObjectˢ, e)); goto ᒐdone;
    }
    default: {
        (ps, err) = (default, errors.New(osUnexpectedResultFromˢ)); goto ᒐdone;
    }}
```

With the shallow flag, the returning `WAIT_FAILED` case would drop that `else`, and the default would
run as an unguarded block straight after the success path: every child-process wait would fail, and
the code would compile cleanly. The decision uses the accumulated `allCasesTerminal` check that the
trailing-`return default;` logic relies on (genuine Go terminating-statement analysis, so an
`if { return }` with no `else` is correctly non-terminating), with the immediately-preceding-return
condition kept as one arm of the test, so the rule can only *add* an `else`. Guarded by
`SwitchFallthroughDefaultReturn`'s `waitShape` (non-constant case labels force the if-chain; it fails
without the rule).

## A `break` in a case that also `fallthrough`s must skip the fallthrough
A case body containing a Go `break` is wrapped in `do { … } while (false)` so the `break` has a C#
target in the if-chain lowering (the case above shows the wrapper). A case ending in `fallthrough`
raises a `fallthrough` flag the next clause's guard reads. **A case with both** cannot put the flag
*after* the wrapper:

<!-- illustration: not converter output -->
```csharp
if (exprᴛ1 == stdISO8601ColonTZ || …) { matchᴛ1 = true;
    do {
        if (len(value) >= 1 && value[0] == (rune)'Z') { value = value[1..]; z = UTC; break; }
    } while (false);
    fallthrough = true;                    // ← would be reached by the break as well
}
```

or the `break` — which in Go exits the **switch** — would fall through instead. `time.Parse` is
exactly this shape: RFC3339's `Z07:00` layout element consumes a literal `Z` and breaks, and a
fallthrough would hand the remaining text to the numeric-offset arm, which rejects it (C# reporting
`cannot parse "Z07:00" as "Z07:00"` for every `Z`-terminated RFC3339 value routed through
`Time.UnmarshalText`).

Because Go's spec requires `fallthrough` to be the final non-empty statement in its clause, "control
reached the end of the body" *is* "the fallthrough statement was reached" — which is what lets the flag
be raised at the end rather than at the statement. In a break-wrapped case that equivalence holds only
**inside** the wrapper, so the assignment goes there and a `break` skips it:

<!-- source: src/core/time/format.cs:1363-1370 -->
```csharp
            do {
                if (len(value) >= 1 && value[0] == 'Z') {
                    value = value[1..];
                    z = UTC;
                    break;
                }
                fallthrough = true;
            } while (false);
```

A case with a `fallthrough` and no switch-`break` is unaffected (no wrapper exists), as is a case whose
only `break` belongs to a nested loop — `caseBodyHasSwitchBreak` already stops at a nested
loop/switch/select/closure, so no wrapper is emitted and the flag sits at the end of the body. Guarded by
`SwitchBreakBeforeFallthrough` (the `Z`-consuming break-then-fallthrough arm, a fallthrough arm with no
break, a nested-loop `break` that must still fall through, and a break with no fallthrough behind it —
output-compared vs Go).

## A `continue` in a break-wrapped case targets the LOOP, not the wrapper
A pattern switch needs none of this: its `break` exits the switch and its `continue` binds the loop,
both emitted bare. The wrapper, and so this rule, remain for a switch with `fallthrough`.

The `do { … } while (false)` switch-break wrapper is itself a C# **iteration statement**, and C# binds
`continue` to the innermost enclosing one — so a bare C# `continue` for a Go `continue` (meaning:
continue the enclosing `for`) inside a wrapped case would continue the *wrapper* instead, which exits
on its `false` condition and falls through past the switch into the rest of the loop body — the
symmetric twin of the fallthrough hazard above. `net/http`'s `ParseSetCookie` is the live corpus shape:
the `max-age` and `expires` cases each hold both a switch-`break` (the malformed-attribute bail-out)
and a loop-`continue` (the parsed-attribute accept), so a *successfully parsed* Max-Age/Expires would
run its case to completion and then fall through into `c.Unparsed = append(c.Unparsed, …)`.

Such a `continue` therefore lowers to a `goto` targeting a labeled empty statement at the very **end of the
enclosing loop's body**, where control reaches the loop's post-statement and condition exactly as
`continue` would. Section (h) of the guard keeps a `fallthrough`, and so the chain:

<!-- source: src/tests/Behavioral/SwitchBreakContinueWrapper/main.cs:136-160 -->
```csharp

    for (nint i = 0; i < len(words); i++) {
        var exprᴛ8 = words[i];
        var matchᴛ1 = false;
        if (exprᴛ8 == "skip"u8) { matchᴛ1 = true;
            do {
                if (i == 0) {
                    fmt.Println("h: breaking at", i);
                    break;
                }
                fmt.Println("h: continuing at", i);
                goto continueᴛ9;
            } while (false);
        }
        else if (exprᴛ8 == "stop"u8) {
            fmt.Println("h: stop at", i);
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && exprᴛ8 == "keep"u8) { matchᴛ1 = true;
            fmt.Println("h: stop-or-keep at", i);
        }

        fmt.Println("h: after switch", i);
continueᴛ9:;
    }
```

The `break` exits the `do { … } while (false)` wrapper, which is Go's break-of-switch and the wrapper's purpose. The
`goto continueᴛ9` is Go's continue-of-loop: a bare C# `continue` would bind to the wrapper. Section (a) is the same
switch without the `fallthrough`: there the `break` and the `continue` are emitted bare inside the C# switch.

Mechanics, each load-bearing:

- **The label is minted per loop** (`continueᴛN`, the standard temp-name convention; nested loops each
  get their own) and **emitted only when some wrapped case actually targets it** — the loop's body
  suffix carries a marker that resolves to the labeled empty statement or to nothing once the body has
  been emitted, so every wrapper site *without* a loop-continue stays byte-identical (no label, no
  goto; an unconditional label would also draw CS0164).
- **The label precedes the per-iteration copy-backs.** A Go 1.22+ transformed loop (a body closure
  captures the clause variable) re-declares the variable from a carrier each pass and must copy the
  final value back before the post clause; the bare-`continue` emission writes those copy-backs inline
  at the continue site, but the goto path instead flows *through* them — the label sits with the
  `continue_<label>:` target, ahead of the copy-backs — so a wrapped continue in such a loop cannot
  leave the carrier stale (which would re-run the same index).
- **A continue belonging to a nested real loop inside the wrapped case stays a bare `continue`.** The
  emitter keeps a stack of continue targets — loop entries (for/range) and wrapper entries — and only a
  continue whose *innermost* entry is a wrapper takes the goto, targeting the nearest loop entry
  beneath; a for/range loop nested in the case body pushes its own entry and its continues bind it
  natively, exactly as Go requires.
- **Labeled `continue L` is untouched** — it already lowers to `goto continue_L`, which passes through
  the wrapper correctly, and the range/`foreach` form takes the same end-of-body label as `for`.

Guarded by `SwitchBreakContinueWrapper`: the defect shape in a `for` and in a `range` loop, an
unwrapped-continue control, a break-only wrapped control (byte-identity), a nested inner loop whose
continue must keep binding inward, a labeled `continue outer` through a wrapper, and the
per-iteration-capture loop whose wrapped continue must flow through the carrier copy-back — all
output-compared vs Go.

## A func literal called in a case label declares its captures ahead of the switch
A case label may call a func literal, `case func() string { x[0] = 'b'; return "b" }():`. The copy a C# lambda makes of a
captured variable is a statement, which a label has no room for, so it goes before the switch (`caseLabelExpr`). Only the
captures move: the call itself still runs when its label is tested, in Go's order.

<!-- source: src/tests/Behavioral/CaseLabelFuncLiteral/main.cs.target:18-24 -->
```csharp
    var xʗ1 = x;
    var exprᴛ1 = ((@string)x);
    switch (ᐧ) {
    case {} when exprᴛ1 == func([GoFunc("main.func1")] @string () => {
        xʗ1[0] = (byte)'b';
        return "b";
    })(): {
```

Guarded by: `CaseLabelFuncLiteral` (output compared with Go).

## A named constant label is compared at the tag's type
Go gives an untyped constant the type of the value it is compared with, so `tenth` (0.1) in `switch f { case tenth: }`
is the `float32` 0.1 when `f` is one. The C# constant is an `UntypedFloat`, which holds a `double`, and `f == tenth`
would compare at that width and find them different. The label is cast to the tag's type, as the operand of `==` is
(`lossyUntypedFloatComparand`), wherever a `double` does not hold the tag's values exactly:

<!-- source: src/tests/Behavioral/NamedConstComparedType/main.cs.target:19-27 -->
```csharp
    switch (f) {
    case var ᴛ when ᴛ == (float32)half: {
        return "half";
    }
    case var ᴛ when ᴛ == (float32)tenth: {
        return "tenth";
    }}

    return "none";
```

A named complex constant is cast beside a `complex128` too, `x == (complex128)a`: `Complex` and `UntypedComplex` each
declare an `==` and convert to each other, so C# cannot choose between the two (CS9342).

Guarded by: `NamedConstComparedType` (output compared with Go).

## A label that is a pointer is compared as the pointer
A pointer parameter and a receiver render as the struct they point to, `ref var a = ref Ꮡa…`, and the box beside it is the
pointer. A label takes the box, as the tag does (`switchTagExprContexts`), in every form of the switch. A label compared
with an interface then takes what an operand of `==` takes (`boxPointerIntoEmptyInterface`), so a nil pointer is not
taken for a nil interface:

<!-- source: src/tests/Behavioral/AnyFromInterfacePointerCompare/switchlabels.cs.target:170-180 -->
```csharp
internal static @string labelReceiver(this ж<sq> Ꮡs, shape o) {
    switch (o) {
    case var ᴛ when AreEqual(ᴛ, Ꮡs): {
        return "receiver";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil interface";
    }}

    return "other";
}
```

A method whose receiver is a tag or a label takes its box, `this ж<T> Ꮡs`, as one that compares the receiver with `==`
does (`bodyUsesReceiverAsPointerValue`).

Guarded by: `AnyFromInterfacePointerCompare`, `switchlabels.go` (output compared with Go).

---

[← Defer / Panic / Recover](defer-panic-recover.md) · [Index](README.md) · [Type Switch Statements →](type-switch.md)
