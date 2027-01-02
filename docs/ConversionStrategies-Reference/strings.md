# Strings (`@string` and `sstring`)

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#strings-string-and-sstring)

Go's `string` becomes golib [`@string`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/string.cs), never `System.String`. Go strings are immutable byte sequences, so `len`, indexing, `range`, comparison, concatenation and conversions must follow Go's byte model, not C#'s UTF-16 model. A second type, golib [`sstring`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/sstring.cs), is a stack-only view that allocates nothing, used where the converter can prove a string never escapes.

| Go | C# | Where |
|:--|:--|:--|
| a `string` value | `@string` | everywhere by default |
| a literal in a `string` slot | `"text"`, a C# string converted once and shared | [plain literals](#a-literal-in-a-string-slot-is-a-plain-c-literal) |
| a literal at a value site a bare literal would bind wrongly | `(@string)"text"`, converted once and shared | [plain literals](#a-literal-in-a-string-slot-is-a-plain-c-literal) |
| a literal any other slot reads | `"text"u8` (a `ReadOnlySpan<byte>`) | [`u8` spans](#string-literals-render-as-u8-spans) |
| a literal used as a value in a function body, whose words name it, in the standard library or under `-hoist-literals` | `static readonly @string textˢ`, read through a same-named accessor | [hoisted literals](#a-value-materializing-string-literal-is-hoisted-to-a-static-readonly-field-beside-its-first-use) |
| `const name = "text"` inside a function, in the standard library or under `-hoist-literals` | `static readonly @string nameᶜ`, read through a same-named accessor | [local string constants](#a-function-local-string-const-hoists-to-a-static-readonly-field-under-its-own-name) |
| a raw string that spans lines | `"""…"""u8.Raw()` | [multi-line raw strings](#a-multi-line-raw-string-ends-in-raw) |
| a literal with raw non-UTF-8 bytes | `((@string)(new byte[]{…}))` | [raw-byte literals](#a-string-literal-with-raw-byte-escapes-emits-a-byte-array-string) |
| `type Token string` | `partial struct Token /*@string*/` | [named string types](#named-string-types) |
| `string(b)` read and discarded | `(sstring)b` | [conversion views](#a-non-escaping-stringbyte-local-emits-the-stack-string-sstring) |
| a registered function's `string` parameter | an `sstring` member plus a generated `@string` member | [sstring twins](#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind) |

## `@string` is a byte string, and slicing it is a window

`@string` holds a backing byte array plus an **offset and a length**, the shape of Go's string header. `s[i:j]` returns a window over the same array: it is O(1) and allocates nothing. That keeps the common rune-walking loop linear:

```go
for i := 0; i < len(s); {
	r, size := utf8.DecodeRuneInString(s[i:])
	i += size
}
```

Sharing the array is safe because `@string` is immutable, and every conversion out to mutable storage copies: `[]byte(s)`, `[]rune(s)` and the `byte[]` operator. The backing array is private, so no consumer can read past its window by mistake. `unsafe.StringData` pins a window that does not start at the array's start by copying its bytes first.

The zero value is null-safe and reads as `""`, so `default` stands for Go's zero string. As a generic type argument a string is `@string` too (`Pair<nint, @string>`), which satisfies the `new()` constraint every converted type parameter carries.

## A literal in a `string` slot is a plain C# literal

Outside the standard library, a literal whose slot is exactly Go `string` renders as a bare C# string literal, the way the Go source reads:

<!-- source: src/tests/Behavioral/StringLiteralHoisting/main.go:12-18 -->
```go
func kind(n int) string {
	if n == 0 {
		return "zero value return"
	}

	return "other value return"
}
```
<!-- source: src/tests/Behavioral/StringLiteralHoisting/main.cs.target:8-14 -->
```csharp
internal static @string kind(nint n) {
    if (n == 0) {
        return "zero value return";
    }

    return "other value return";
}
```

A package-level `var` takes it too:

<!-- source: src/tests/Behavioral/PackageVarInitOrder/registry.go:20 -->
```go
var names = []string{"stdin", "stdout"}
```
<!-- source: src/tests/Behavioral/PackageVarInitOrder/registry.cs.target:23 -->
```csharp
internal static slice<@string> names = ["stdin", "stdout"];
```

golib's `implicit operator @string(string)` makes the conversion. For a C# **literal** it goes through `StringLiteralCache` (golib [`StringLiteralCache.cs`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/StringLiteralCache.cs)): the first evaluation transcodes the UTF-16 literal to UTF-8 and stores the result, and every later evaluation returns the stored `@string`. A literal is a frozen object that never moves or dies, so the cache keys on its address and holds it without a leak. A run-time C# string is converted on each evaluation and never stored. So a plain literal costs one conversion per program run, and the emitted code needs no field and no name. The cache is a table of 24 bytes a slot, at most half full. Where a literal in constant use shares its place with another one, the two change places, so that it is found at once. Only where both are in constant use does the table grow, up to 16 slots per literal and 3 MB. `""` is plain too, and it equals the zero `@string` in every Go operation (`==`, `len`, hashing, and `[]byte("")` is non-nil).

The plain form covers returns, assignments, `string` and `...string` arguments, struct fields (keyed or positional), typed slice, array and map elements and keys, package-level `var` initializers, and function-local string constants. A plain literal claims no field, so it adds no initialization-order dependency, and `func init()` bodies and init-reachable functions take it too.

A slot where a bare C# string would bind the wrong C# type keeps a typed form. Where that form is a value, it is the cached cast `(@string)"text"`: the cast converts the C# literal through the same `StringLiteralCache`, so the conversion allocates nothing after the first evaluation either. In an `any` slot C# boxes the value, so there each evaluation allocates one box. `-hoist-literals` makes that box once ([Tuning](../Tuning.md#string-literals) has the costs).

| Slot | Kept form | Why |
|:--|:--|:--|
| an `any` slot go2cs-gen cannot intercept (below), or a non-empty interface slot | `(@string)"text"` | the boxed value would be a `System.String`, the wrong dynamic type |
| a named string type | `((Token)(@string)"x")` | C# applies only one user-defined conversion (CS0029) |
| an argument whose callee parameter mentions a type parameter | `(@string)"text"` | C# would infer the type argument as `string` |
| an `append` element | `append(lines, (@string)"seed")` | golib's `append<T>` is generic in the element type |
| a `print` or `println` argument | `println((@string)"init fn 1")` | golib's `print` takes `params object[]` |
| a literal spread into `append` | `append(eb, ((@string)"oops").ꓸꓸꓸ)` | the spread is a member of `@string` |
| a `range` over a literal | `foreach (var (i, c) in (@string)"go")` | a C# string would range over UTF-16 code units |
| a `go` or `defer` argument that stays in the capture list | `(@string)"text"` | the capture list passes each argument through the launcher's type parameters, which would infer `string` |
| an [sstring twin](#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind)'s parameter | `"text"u8` | a C# string reaches the `sstring` member through a conversion that transcodes on every call; the `u8` form binds a zero-copy view |
| a multi-line raw string | `"""…"""u8.Raw()` | `Raw()` must strip the checkout's CRs |
| a literal with raw non-UTF-8 bytes | the byte-array form | a C# string cannot hold the bytes |

Comparisons, concatenation operands and `[]byte("…")` sources keep the `u8` span. A package `var` initialized by an inferred generic call follows the call's argument rule.

A `go` or `defer` statement's constant argument leaves the capture list when the callee is a declared function, and renders inside the thunk's call: `go fmt.Println("First")` is `goǃ(() => fmt.Println("First"))`. There it is an ordinary call's argument and follows the rows above. A builtin, func-literal, method-group or func-value callee keeps its arguments in the capture list ([go/defer constants](defer-panic-recover.md#a-gos-or-defers-constant-argument-renders-inside-the-thunks-call)).

**The standard library takes the hybrid.** A package whose source is under `GOROOT/src` is converted in hoist mode, under `-stdlib` and under `-tests` alike, so a package's production and test passes always agree (`literalsHoistedFor`). Hoist mode keeps a [hoisted field](#a-value-materializing-string-literal-is-hoisted-to-a-static-readonly-field-beside-its-first-use) for a literal whose words name it, and every other site takes the plain form or the cached cast above. So no single-line literal is copied on each evaluation in either mode. A [multi-line raw string](#a-multi-line-raw-string-ends-in-raw) is: outside hoist mode `Raw()` copies its text each time it runs. `-hoist-literals` gives any other package the same hybrid, and it is recommended for performance-critical code: a hoisted field is a plain static read, where a plain literal makes a cache lookup on every evaluation.

**A wrong binding is a build error.** The analyzer `StringLiteralBindingAnalyzer` (`go2cs-gen`) reports [`GO2CS0004`](../DiagnosticCodes.md), an error, on a C# string literal in converted code that binds where Go's string would not: an `object` or interface parameter, a method type parameter inferred as `string`, or a `System.String` parameter beside an `@string` overload. A parameter marked `[GoTakesCSharpString]` (golib) accepts a C# string by design and is exempt; golib marks `panic`'s state and `len(string)`. Hand-owned assemblies, attribute arguments, `nameof` and parameter defaults are not checked.

The decisions are made in the literal pre-pass (`hoistedLiteralOperations.go`, `packagePlainLits` and `packageCastLits`), and `convExpr`'s `*ast.BasicLit` arm renders a registered node bare or cast. The unit tests in `plainStringLiterals_test.go` cover every row above. `plainLiteralAllocations_test.go` runs one table of cached forms in both modes (`TestPlainModeSharedForms`, `TestHybridHoistModeTakesTheCachedForms`), and `TestStandardLibraryEmitsTheHybrid` pins the standard library's mode. `StringLiteralBindingAnalyzerTests` covers the analyzer.

## A literal in an `any` slot is a plain C# literal too, and go2cs-gen boxes it as a Go string

Outside the standard library, a literal passed to an `any` parameter or a `...any` element renders bare as well, so `fmt.Println` reads as it does in Go:

<!-- source: src/tests/Behavioral/StringLiteralHoisting/main.go:81 -->
```go
	fmt.Println("pre boxed any target")
```
<!-- source: src/tests/Behavioral/StringLiteralHoisting/main.cs.target:66 -->
```csharp
    fmt.Println("pre boxed any target");
```

A bare C# string reaches an `object` slot by a reference conversion, so the callee would see `System.String`, which no Go type switch, assertion or comparison matches. go2cs-gen's `LiteralInterceptorGenerator` prevents that. For every such call it generates a C# [interceptor](https://github.com/dotnet/roslyn/blob/main/docs/features/interceptors.md): a method that replaces the call at that one location, writes a cached, pre-boxed `@string` into the slot and calls the original method. The box is allocated once per literal per file, so the call allocates nothing, as with the pre-boxed field of hoist mode. The generated file sits beside the source file, in namespace `go2cs.Interceptors`; the interceptor carries `[GeneratedCode("go2cs-gen")]` and `[StackTraceHidden]`, so `runtime.Caller` and .NET stack traces skip its frame.

The converter emits the bare literal only where the generator can intercept the call (`interceptableAnyArg`): an ordinary call of a non-generic function, or of a method the generator can resolve. Every other `any` slot takes the cached cast, `(@string)"text"`, which names Go's type at the site (hoist mode keeps a pre-boxed field there):

| Call | Why it takes the cast |
|:--|:--|
| a func value | its C# call is a delegate invocation, which no interceptor can replace |
| a generic function, or a method of a generic type, an instantiated generic interface's included (`var l Limiter[any]; l.When("x")`, and a non-generic interface that embeds `Limiter[any]`), and an interface literal in a generic function that mentions its type parameter (`interface{ M(v any, t T) int }`, lifted as a generic interface) | its interceptor would itself be generic; deferred. The row `GenericInterfaceAnyLiteral` pins the interface case |
| a method that a generic calls on its type parameter through a [shape witness](generic-constraints.md) (`TΔlogger.Take(x, (@string)"d")`) | it calls a static member of a type parameter. The row `WitnessAnyLiteral` pins it |
| a method of a type this package declares, a promoted method, or a method whose receiver is not a plain identifier, or is a variable declared from such a member (`logger := a.Log`, `a` a local pointer to a named struct, or `Log` promoted within this package; not the function's own receiver or parameter, which C# names the struct itself by) | the call binds a member go2cs-gen generates in the same compilation (a `ж<T>` receiver forwarder, a promoted forwarder, a field's ref property), and a generator cannot see another generator's output |

A `go` or `defer` argument that stays in the capture list takes the same cast, because the capture list passes it through the launcher's type parameters. So does a literal outside a call (a `[]any` element, an `any` return, assignment, send or map key), where there is no call to intercept. A function call whose other arguments use generated members is still intercepted: the generator resolves it from its method group, which has one member.

**Every gap is a build error.** The generator reports [`GO2CS0005`](../DiagnosticCodes.md) for a call with a bare literal in an `object` slot that it cannot intercept, with the reason, and [`GO2CS0006`](../DiagnosticCodes.md) when another member of the method group (usually one taking `@string`, which C# prefers to `object`) has captured a literal meant for an `any` slot. `GO2CS0004` stays the net: it accepts a boxed literal only when its call is intercepted, so a build in which the generator does not run fails instead of passing `System.String`.

**A C# file of the user's own is C#.** A file beside the converted ones that declares no package class (a partial `*_package` class in the namespace `go` or below it) is checked only where a literal goes into Go. There it is intercepted or refused as in converted code; a call of .NET or of the user's own code is left alone.

**The build must admit the interceptors.** `InterceptorsNamespaces` must list `go2cs.Interceptors`, or every intercepted call is `CS9137`. `src/Directory.Build.props` sets it for the repository's projects, golib's `go.lib.targets` for a NuGet consumer, and the converter's csproj template for a converted project outside the tree. The same three also make a go2cs-gen that cannot load an error (`CS8032`, `CS8034`, `CS8784`, `CS8785`, `CS9057`), and `go.lib.targets` refuses a compiler older than Roslyn 4.14 ([`GO2CS3001`](../DiagnosticCodes.md)). A .NET 10 SDK build runs its own Roslyn 5.0.

**The cost is design time, and it grows with the sites.** To find each call's callee, the generator binds every call that passes a bare literal to an `any` slot. A generator that binds re-runs on every change to the compilation. So in an IDE, each edit re-binds the `any`-slot literal calls of every file that has one, not only the edited file. That is also what lets `GO2CS0006` see an overload added in another file. A file with no such call pays nothing, because the generator decides that from syntax alone. A build pays the same binding once, and the compiler reuses most of it. For a large project that is IDE-heavy or performance-critical, `-hoist-literals` narrows it: a literal whose words name it takes a pre-boxed field, so only a literal whose name would be degenerate (`"/"`, `"%v"`) still reaches the generator.

**A hoisting package that boxes nothing says so, and the generator skips it.** The converter writes `[assembly: GoHoistedLiterals]` (golib) into the info file of a hoist-mode package that passes no bare literal to an `any` slot: `package_info.cs`, and `package_test_info.cs` for its test assembly, never `package_info_internal_test.cs`, which the same test assembly also compiles. A hoist-mode package whose degenerate-name fallback leaves a bare literal in an interceptable `any` slot carries no stamp, so the interceptor runs; in the standard library that is a handful of packages per target, among them `encoding/gob`, `flag`, `go/ast`, `go/types`, `net/rpc`, `reflect`, `runtime/pprof` and `testing/slogtest`.<!-- 2026-11-15 (user-facing docs audit, seat 3b): was "8 packages per target", an exact corpus figure no standing process re-measures. --> A test assembly's stamp is one decision over every test variant it compiles. The stamp is regenerated on every write, so it never outlives the flag. The generator finds the stamp from syntax and drops the assembly's files before any semantic step, so a stamped package runs no transform at all, even for a file with a call such as `panic("…")`, whose literal argument goes to a parameter that takes a C# string on purpose. The stamp only skips work: a bare literal in an `any` slot of a stamped assembly would still be `GO2CS0004`, a build error. `hoistedLiteralsStamp_test.go` covers the converter's side, and GenTests' `AStampedAssemblyRunsNoTransform` covers the generator.

`plainStringLiterals_test.go` (`TestPlainLiteralsAtInterceptableAnySlots`, `TestAnySlotsGoInterceptorsCannotReachTakeTheCast`) covers the converter's side of the `any` slot, and GenTests' `LiteralInterceptorGeneratorTests` covers the generator, building and running each shape.

## String literals render as `u8` spans

Every literal that is not [plain](#a-literal-in-a-string-slot-is-a-plain-c-literal) renders as a C# UTF-8 literal, and converts to `@string` only where a string value is needed:

```go
ok := s == "ready"
bs := []byte("hello")
rs := []rune("héllo")
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
var ok = s == "ready"u8;
var bs = slice<byte>("hello"u8);
var rs = slice<rune>((@string)"héllo");
```

The span form is used in every slot that reads the bytes in place: comparisons, concatenations and `[]byte` sources, and at an [sstring twin](#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind)'s parameter, where it binds a zero-copy view. A value slot takes the plain form or the cached cast in both modes, the standard library's included. C# folds `"a"u8 + "b"u8` into one literal. A concatenation with a string value binds golib's `operator +(@string, ReadOnlySpan<byte>)`, which copies the literal's bytes straight into the result.

Some slots cannot take a span, and the literal changes form there:

| Slot | Rendering | Why |
|:--|:--|:--|
| an `any` / interface slot | `(@string)"text"`, the cached cast | a span cannot be boxed |
| `panic`, `print`, a vararg `...any` concatenation | `"text"` (a C# string) | the operand of an `object` concat cannot be a span |
| a conversion to a named string type | `((errorString)(@string)"kaboom")` | C# applies only one user-defined conversion |
| `""` returned as a named string type | `(@string)""` | the same one-conversion limit |
| a sliced literal in an `any` / interface slot, or one C# infers a type argument from | `(@string)"abc"u8[1..]` | a span can be neither boxed nor a type argument |
| a sliced literal a `range` reads | `(@string)"héllo"u8[1..]` | a span yields bytes, and Go's `range` over a string yields runes |
| a `switch` tag that is a literal, a concatenation of literals or a sliced literal | `var exprᴛ1 = (@string)"abc"u8[..n];` | the cases compare with `==`, which on two spans compares their addresses |
| a sliced literal in a concatenation | `((@string)"012345678"u8[..n]) + "000"u8[..m]` | a slice of a `u8` literal is not a literal, so C# cannot fold it |
| `[]rune("…")`, or `[]byte` of a constant concatenation | `slice<rune>((@string)"héllo")` | the rune conversion goes through `@string` |
| a comparison whose two operands are both literals, concatenations of literals or sliced literals | `((@string)"ab"u8) > "b"u8` | C# has no `<` on two spans (CS0019), and its `==` on two spans compares their addresses, not their bytes |

A sliced literal keeps its span everywhere else, a slot typed `string` included: `"abc"[i:]` passed to a `string` parameter is `"abc"u8.slice(i)`. A slice of a slice, or of a concatenation of literals, takes the same forms. Spread into an `append`, it is passed as that span with no `.ꓸꓸꓸ`: `append(b, "abc"[:n]...)` is `append(b, "abc"u8.slice(0, n))`, and a temporary that holds it for Go's order of evaluation is passed the same way (`AppendSlicedStringLiteral`).

A literal beside an operand of a named string type keeps the `u8` form in every slot, an interface or
type-parameter slot included. The generated type's own `operator +` takes the span and returns the named
type, so the sum is never a bare span. That holds for a variable operand (`"-" + v` with `v` a
`json.Number`) and for a constant one: with `const nm Name = "nm"`, `gen(nm + "y")` is `gen(nm + "y"u8)`
and `var ia any = nm + "i"` is `any ia = nm + "i"u8;`. With a plain C# string literal there, `@string`'s
operator bound instead and the value arrived as a `string`. A concatenation of literals alone still takes
the slot's form from the table. A raw literal that spans lines, or one holding a raw byte, is an `@string`
there and takes the named type's cast, the CS9342 rule below: `any(nm + raw)` is
`(any)(nm + ((Name)"""…"""u8.Raw()))`. `ConstExprTypeSlots` covers the constant operand, lines e14 to e17
for these literals.

Parentheses are transparent: `(x)` renders exactly as `x` would in the same slot. The behavioral tests `StringLiteralSliceConversion`, `NamedStringConversion`, `NamedStringZeroValue`, `CompositeElementStringConcat`, `AnyStringLitComposite` and `ParenthesizedConcatContext` cover these forms. `SlicedLiteralStringSlots` covers a sliced literal in every slot that takes no span, and `SwitchStringLiteralTag` the switch tags. `InterfaceSwitchConstCase` covers the two-literal comparison, including `"ab"[:1] == "a"`, which compared two spans' addresses before the cast and read false.
<!-- R, claude/r-switch-literals: i9's C2 (inbox/COORD/20261130T213747Z-i9.md). One operand is cast, and golib's
`operator <(@string, ReadOnlySpan<byte>)` and its siblings (string.cs) compare the bytes. -->

## A raw line or paragraph separator in a literal is escaped

Go reads NEL (U+0085), LINE SEPARATOR (U+2028) and PARAGRAPH SEPARATOR (U+2029) as ordinary characters,
so an interpreted string or a rune literal may hold one raw. C# reads each as a line break, and a regular
literal cannot span a line break (CS1010, "Newline in constant"). The converter writes the C# escape, which
denotes the same character:

<!-- source: src/tests/Behavioral/InterfaceSwitchConstCase/InterfaceSwitchConstCase.cs.target:352-353 -->
```csharp
    @string nel = "x\u0085y";
    var lr = (rune)'\u2028';
```
<!-- R, i9's C5 (inbox/COORD/20261130T215400Z-i9.md). -->

A raw Go string keeps the character: it renders as a C# verbatim or raw literal, which may hold a line
break. (Guarded by `InterfaceSwitchConstCase`.)

## A multi-line raw string ends in `.Raw()`

A Go raw string that spans lines emits as a C# raw string literal, and the literal ends in `.Raw()`. Every line of the Go text stays as it was:

```go
return fmt.Sprintf(`%[1]s and %[2]s both match some paths, like %[3]q.
But neither is more specific than the other.
%[1]s matches %[4]q, but %[2]s doesn't.
%[2]s matches %[5]q, but %[1]s doesn't.`,
	p1, p2, commonPath(p1, p2), differencePath(p1, p2), differencePath(p2, p1))
```
<!-- source: src/core/net/http/pattern.cs:453-459 -->
```csharp
        return fmt.Sprintf("""
%[1]s and %[2]s both match some paths, like %[3]q.
But neither is more specific than the other.
%[1]s matches %[4]q, but %[2]s doesn't.
%[2]s matches %[5]q, but %[1]s doesn't.
"""u8.Raw(),
            Ꮡp1.OrTypedNil(), p2.OrTypedNil(), commonPath(ref (Ꮡp1).DerefOrNull(), ref (p2).DerefOrNull()), differencePath(ref (Ꮡp1).DerefOrNull(), ref (p2).DerefOrNull()), differencePath(ref (p2).DerefOrNull(), ref (Ꮡp1).DerefOrNull()));
```

`Raw()` exists because of line endings. A Go raw string never holds a carriage return: the Go compiler drops every CR between the backquotes. C# instead takes a raw literal's line breaks from the source file, and `.gitattributes` pins every `*.cs` to `eol=crlf`, so every checkout gives the literal CRLF. Without `Raw()`, a build of the checked-out file holds `\r\n` where Go holds `\n`, and its length, bytes, comparisons and hashes all differ. A published package and a plain `dotnet build` both compile that checked-out form. `Raw()` (golib `string.cs`) removes every CR, which is exactly Go's rule, so the value is the same on any checkout.

`Raw()` adds no allocation. The implicit span-to-`@string` conversion already copies the literal's bytes once, and `Raw()` makes that same copy while skipping CRs. A raw string inside a `+` chain of constant pieces emits as a C# `string`, and takes the `string` overload of `Raw()`. The strip applies to raw literals only. An interpreted `"\r\n"` holds a real CR and keeps it, and a one-line raw string emits as a verbatim `@"…"` literal with no line break. The behavioral test `RawStringLineEndings` guards this. Its golden is checked by compiling and running the committed CRLF `main.cs`, without a fresh transpile.

## A string literal with raw-byte escapes emits a byte-array `@string`

A C# literal cannot always hold Go's bytes. Go's `\xHH` is exactly one byte, but C#'s `\x` takes one to four hex digits and names a UTF-16 code unit. A `u8` literal also re-encodes any character at or above U+0080 as two or more bytes. So a literal that holds a raw byte emits the exact bytes:

```go
const zipdata = "\x50\x4b\xdb50\xff"
const octal   = "\377\200A"
```
<!-- illustration: not converter output -->
```csharp
internal static readonly @string zipdata = ((@string)(new byte[]{0x50, 0x4b, 0xdb, 0x35, 0x30, 0xff}));
internal static readonly @string octal = ((@string)(new byte[]{0xff, 0x80, 0x41}));
```

The byte-array form is used when:
- a `\xHH` escape is `\x80` or higher, or is followed by a hex digit (C# would read the digit as part of the escape);
- a `\NNN` octal escape is `\200` or higher (octal escapes below `\200` render as `\uXXXX`);
- a folded `const` value (a constant concatenation) is not valid UTF-8, or would need one of the escapes above.

A `var` initializer renders as an expression, so each literal piece of a concatenation takes its own form. The outer parentheses matter: `"…"[i]` must index the `@string`, not the inner `byte[]`. Literals written with real UTF-8 characters (`"Michał"`) keep the readable `u8` form. `convBasicLit.stringLiteralNeedsByteArray` decides it. The behavioral tests `HexByteStringLiteral`, `ByteTableStringConst` and `ByteTableStringVar` guard it.

## Converting between strings and slices

| Go | C# |
|:--|:--|
| `[]byte(s)`, `[]rune(s)` | `slice<byte>(s)`, `slice<rune>(s)`, which copy |
| `string(b)`, `string(r)` | `(@string)b`, `(@string)r`, which copy (or a [view](#a-non-escaping-stringbyte-local-emits-the-stack-string-sstring)) |
| a defined string type to `[]byte` | `slice<byte>((@string)v)`: the explicit `@string` step leaves one implicit conversion |
| to or from a slice of a defined byte type | `widen<byte, Uint8>(slice<byte>((@string)"hello"u8), elemᴛ0 => (Uint8)elemᴛ0)`: an element-wise copy, which is what Go's conversion costs anyway |
| a literal to a named `[]byte` type | `((htmlSig)slice<byte>((@string)"<!DOCTYPE HTML"u8))` |
| a named byte or rune slice to a defined string type | `(IPFamily)(@string)(slice<byte>)ip`: the steps `string(ip)` takes, then the target's own conversion |

`string([]rune)` writes U+FFFD for each invalid rune (a surrogate, or a value outside `0..0x10FFFF`), as Go does. golib's `builtin.ToUTF8Bytes` is the single encoder. The behavioral tests `DefinedElemStringConversion`, `NamedByteSliceFromStringLit` and `InvalidRuneString` cover these.

**A named slice converted to a defined string type takes two explicit steps.** k8s.io/utils/net converts a `net.IP` (`type IP []byte`) to its `type IPFamily string`. Each side is a wrapper struct: the slice converts only to its underlying `slice<byte>`, and the string type converts only from `@string`. C# never chains two user-defined conversions, so the converter writes both steps:

<!-- source: src/tests/Behavioral/NamedSliceToNamedString/main.go:15-30 -->
```go
type IPFamily string
…
	ip := iplike.V4(65, 66)
	f := IPFamily(ip) // foreign named byte slice
```

<!-- source: src/tests/Behavioral/NamedSliceToNamedString/main.cs.target:9-23 -->
```csharp
partial struct IPFamily /*@string*/;
…
    var ip = iplike.V4(65, 66);
    IPFamily f = (IPFamily)(@string)(slice<byte>)ip;
```

A rune slice takes `(slice<rune>)` in the same place. A slice of a defined element type projects its elements back to the basic type first, as `string(x)` does. An unnamed `[]byte` or `[]rune` keeps the direct cast, which needs only one user-defined conversion. Guarded by: `NamedSliceToNamedString` (foreign and local named byte and rune slices, a defined element type, a sub-slice, map key, comparison, method call and copy semantics).

## A named integer converted to `string` hops through its underlying integer

Go's `string(x)` for an integer `x` yields the UTF-8 encoding of that code point. When `x` has a named integer type, its C# value is the type's wrapper struct, which converts implicitly only to its underlying integer, and C# never chains that conversion with `@string`'s. So the converter writes the underlying integer as an explicit step: `(@string)(byte)c`. A typed constant of the named type takes the same step, because it renders as the same wrapper.

<!-- source: src/tests/Behavioral/StringConvNamedInt/main.go:19-28 -->
```go
type Character byte // named type over byte (goccy/go-yaml token.Character)
…
const (
	SequenceEntryCharacter Character = '-'
	SpaceCharacter         Character = ' '
)
```

<!-- source: src/tests/Behavioral/StringConvNamedInt/main.go:53-68 -->
```go
	fmt.Println(string(SequenceEntryCharacter))                                // -
…
	fmt.Println(string(SequenceEntryCharacter + 1))                            // . (constant sum)
…
	var hi Character = 255
	fmt.Printf("%q %q\n", string(hi+2), Label(hi+3)) // "\x01" "\x02"
```

<!-- source: src/tests/Behavioral/StringConvNamedInt/main.cs.target:11-56 -->
```csharp
partial struct Character /*num:byte*/;
…
public static Character SequenceEntryCharacter => /* '-' */ 45;
…
    fmt.Println((@string)(byte)SequenceEntryCharacter);
…
    fmt.Println((@string)((byte)(SequenceEntryCharacter + 1)));
…
    Character hi = 255;
    fmt.Printf("%q %q\n"u8, (@string)((byte)(hi + 2)), (Label)((@string)(byte)(hi + 3)));
```

The step converts the whole operand. A sum is parenthesized before the cast, so it is computed in the named type and wraps there, as in Go: `string(hi+2)` with `hi` at 255 is `"\x01"`. A cast bound to `hi` alone would widen the sum to `int` and produce code point 257. A unary operand is parenthesized the same way: `string(-r)` for a named rune `r` is `(@string)((rune)(-r))`, where `(rune)-r` would not compile, since C# requires a negative operand of a cast to be parenthesized. A [named string target](#named-string-types) takes the same step, then `@string`, then its own cast.

An integer wider than a rune converts through golib's `int64` operator, which gives U+FFFD, Go's answer, for a value no rune holds. C# does not reach it from `uint64`, `uint` or `uintptr` without a cast, so the converter writes one (`unsignedStringOperand`); a value past the largest `int64` turns negative there, and is U+FFFD still:

<!-- source: src/tests/Behavioral/StringOfInteger/main.cs.target:40 -->
```csharp
    fmt.Printf("%q %q %q %q %q\n"u8, (@string)i64, (@string)i, (@string)u32, (@string)(int64)u64, (@string)(int64)u);
```

Guarded by: `StringOfInteger`, `StringConvNamedInt` (named byte, rune and int variables and typed constants, a constant sum, a variable sum that wraps, unary `-` and `^` operands, a struct field initializer, a named string target), `IntegerToNamedString`.

## A value-materializing string literal is HOISTED to a `static readonly` field beside its first use

This is hoist mode: the standard library's form, and `-hoist-literals` gives it to any other package. It is a hybrid. A literal whose words name it, used as a value in a function body, takes a field; every other site takes the same [plain form](#a-literal-in-a-string-slot-is-a-plain-c-literal) or cached cast a default package uses. A package converted without the flag has no such field: a literal in a `string` slot is plain, a literal in an interceptable `any` slot is [plain too](#a-literal-in-an-any-slot-is-a-plain-c-literal-too-and-go2cs-gen-boxes-it-as-a-go-string), and every other slot takes the cached cast (`TestPlainModeClaimsNoField`).

Go keeps literals in read-only memory, so `return "true"` allocates nothing. In C# each conversion of a `u8` literal to `@string` copies it. So a literal that becomes a value is hoisted: a package-wide pre-pass (`hoistedLiteralOperations.go`) gives each such literal one field, declared above the function that first uses it, and every use names the field:

```go
func FormatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
```
<!-- source: src/core/internal/strconv/atob.cs:22-34 -->
```csharp
// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string trueˢ => ref trueˢᵇ;
private static readonly @string trueˢᵇ = "true"u8;
internal static ref readonly @string falseˢ => ref falseˢᵇ;
private static readonly @string falseˢᵇ = "false"u8;

// FormatBool returns "true" or "false" according to the value of b.
public static @string FormatBool(bool b) {
    if (b) {
        return trueˢ;
    }
    return falseˢ;
}
```

**Read through an accessor.** A hoisted field holds a struct, and the JIT will not inline a function that copies a
struct out of a static field. So the field is private, named with the `ᵇ` marker (`StaticBackingFieldMarker`), and
its name goes to an accessor that returns it by reference, which the JIT does inline:

<!-- illustration: the shape src/go2cs/staticReadAccessor_test.go asserts for `return "true"`; the committed corpus
     takes it at the 1.26.10.2 regeneration, so there is no excerpt yet -->
```csharp
internal static ref readonly @string trueˢ => ref trueˢᵇ;
private static readonly @string trueˢᵇ = "true"u8;
```

Every use still reads `trueˢ`, so `FormatBool`'s body is unchanged. In the same mode (the standard library, and any
package converted with `-hoist-literals`), local string constants, package-level string constants and big constants
take the same pair; a package converted without the flag keeps one field per constant. The converted standard library
uses the accessor.
<!-- src/go2cs/hoistedLiteralOperations.go:1972 `func structStaticReadAccessorDecl(`; the measurement:
     docs/phase4/DESIGN-jit-inlining-tiering-publish.md section 1. -->

**What hoists:** a returned value; an assignment to a local, parameter or field; a `string` or `...string` argument; an `any` target (argument, result, send, assignment); a standalone map-index key; a conversion to a named string type. A literal used **only** in `any` slots is hoisted pre-boxed, as `static readonly object xˢ = (@string)"…"u8;`, so those uses allocate nothing.

**What claims no field**, and the form it takes instead:

| Context | Form | Why |
|:--|:--|:--|
| comparisons, including lowered `switch` chains | `"text"u8` | a `u8` span compares in place |
| concatenation operands | `"text"u8` | the concat operator reads the span directly |
| `[]byte("…")` / `[]rune("…")` sources | the span, or `(@string)"text"` for runes | the result must be a fresh mutable copy anyway |
| a format string: the `string` parameter before the `...any` of a callee named `…f` | `"%v"`, or `"%v"u8` at an [sstring twin](#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind) | it slugs badly; at a twin the literal binds a view and costs nothing |
| a slug with no ASCII word, or of 2 characters or fewer | the plain form, or `(@string)"text"` where a bare literal would bind wrongly | the name would say less than the value |
| `""` | `""u8` | it already costs nothing |
| composite-literal elements and keys, `append` elements and spreads | the plain form, or the cached cast | thousands of fields would move table-building work into type initializers |
| `func init()` bodies, functions they reach, and package-level initializers | the plain form, or the cached cast | they run once |
| `print`, `println` and a `range` over a literal | `(@string)"text"` | their slots take the cached cast in both modes |
| a function literal outside any function declaration | the default form | there is nowhere to declare the field |
| raw-byte literals | the byte-array form | a C# string cannot hold the bytes |
| declarations in a hand-owned file or function | unchanged | the converter does not emit them |
| arguments of other builtins (`panic`, `copy`, …) | the builtin's own form | each builtin has its own emission path |

**Naming.** The field is a camelCase slug of the literal's ASCII words, at most 24 characters in total, plus the `ˢ` marker (`HoistedLiteralMarker`). An all-caps word folds whole (`"TESTING KEY"` → `testingKeyˢ`). A literal whose first word alone exceeds 24 characters gets no name and stays inline. Colliding slugs take a package-wide ordinal (`fooˢ`, `fooˢ2`). The marker keeps the names clear of C# keywords and Go identifiers.

**Initialization order.** C# runs static field initializers in text order within a file and in an unspecified order across files. A function that reads a hoisted field is registered as a reader, so a package-level `var` initializer that reaches one moves into the ordered static constructor (`initOrderOperations`), which runs after every field initializer. The `-tests` conversion has no static constructor to move into, so there a function a package-level initializer can reach does not hoist its literals.

**Two-pass `-tests` conversion.** An internal test file emits into the production class, so its pass is seeded with the production literal-to-field map and may only reference those fields, never declare them again. An external `<pkg>_test` package declares its own. Production output is identical whether or not tests are converted.

Emission is one substitution in `convExpr`'s `*ast.BasicLit` arm; the decisions are made before any file emits. The behavioral test `StringLiteralHoisting` covers every row above.

## A function-LOCAL string const hoists to a `static readonly` field under its own name

This is the standard library's form, and `-hoist-literals` gives it to any other package. Elsewhere the constant is a local initialized from a [plain literal](#a-literal-in-a-string-slot-is-a-plain-c-literal) (`@string fnAtoi = "Atoi";`), which allocates nothing per call; hoist mode takes that plain local too in `func init()` and the functions it reaches, which run once.

A string constant declared inside a function would otherwise be a local initialized from a `u8` literal, copied into a new `@string` on every call. It hoists to one field named after the constant, with the `ᶜ` marker (`HoistedConstMarker`, shared with [local big constants](named-numeric-types.md#a-function-local-gobigconst-hoists-its-parse-to-a-static-readonly-field)). The local copies the field, which allocates nothing, so every reference is unchanged:

```go
func Atoi(s string) (int, error) {
	const fnAtoi = "Atoi"
	…
}
```
<!-- source: src/core/internal/strconv/atoi.cs:260-276 -->
```csharp
// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string fnAtoiᶜ => ref fnAtoiᶜᵇ;
private static readonly @string fnAtoiᶜᵇ = "Atoi"u8;

// Atoi is equivalent to ParseInt(s, 10, 0), converted to type int.
public static (nint, error) Atoi(@string s) {
    @string fnAtoi = fnAtoiᶜ;
…
}
```

- The same name in two functions takes an ordinal (`fnAtoiᶜ1`).
- The field is `private`, or `internal` in a test-friend assembly (every standard-library package).
- A named string type keeps its type (`static readonly Kind kᶜ = "kind"u8;`).
- An empty constant stays a local. A package-level constant is already its own field and is unchanged.

The decision is made in the literal pre-pass (`collectLocalConsts`), and the function joins the hoisted-field readers. So the initialization-order rule above applies, and so do the pre-pass's exclusions: hand-owned code and `func init()`. The behavioral test `LocalStringConstHoist` and the unit test `TestLocalStringConstHoistsUnderItsOwnName` cover it.

## Named string types

`type Token string` becomes a `/*@string*/` wrapper struct. The `InheritedType` template gives it the string surface, since C# indexing and `+` do not apply user-defined conversions:
- `byte this[int]` and `this[nint]` indexers;
- a `Range` indexer that returns the wrapper, so a sub-slice keeps the named type;
- `nint Length` for `len`;
- an implicit `ReadOnlySpan<byte>` conversion, so `u8` literals compare and assign;
- `+(T, T)`, `+(T, ReadOnlySpan<byte>)` and `+(ReadOnlySpan<byte>, T)`, so a concatenation keeps the named type and its methods.

```go
type Token string
func (t Token) First() byte { return t[0] }
const done Token = "done"
next := done + "-next"
```
<!-- illustration: not converter output -->
```csharp
partial struct Token /*@string*/;
internal static readonly Token done = "done"u8;
public static byte First(this Token t) => t[0];
Token next = done + "-next"u8;
```

A typed constant keeps its named type, whatever its value expression (a literal, a conversion such as `mapOp("Load")`, or a folded concatenation). It renders through the `u8` bridge, or through `(@string)` for a raw backtick value. A `:=` local keeps its declared type, and heap-boxes like any other local when its address escapes. An untyped string constant stays `@string`. The behavioral tests `NamedStringConsts`, `NamedStringDefine` and `NamedStringConcat` cover these.

**Joined literals reach a defined string type through `@string`.** `"a" + "b"` is a C# string where the literals cannot be
`u8` ones: in a tuple (`return 1, "a" + "b"`, `s, n = "a"+"b", 2`), as a later variadic argument, and as an argument of
a func literal called in place. A C# string converts to golib's `@string` and to no defined string type (CS0029,
CS1503). In a tuple it is `(@string)("a" + "b")`, and as an argument `(name)((@string)("a" + "b"))`; the empty literal takes
the same cast as an argument. Guarded by `NamedStringConcat` (`joined.go`) and `JoinedLiteralNamedString`.

**A named UNTYPED string constant beside a defined string type takes that type's cast.** Go types the constant as the defined type, but it emits as an `@string` static, and C# then sees two equally good operators: the wrapper's span operator (the constant through `@string`'s implicit span conversion) and `@string`'s own (the wrapper through its implicit `@string` conversion), CS9342. So the emission says what Go says, and `+` still reads as `+`: protobuf's protodesc `protoreflect.FullName(unknownPrefix + s)`, with `s partialName`, emits `((partialName)unknownPrefix) + s`. The rule covers a comparison (`m == ((Mode)strconst.Bridge)`), either side of a concatenation, and the right operand of `+=` (`acc += ((partialName)unknownPrefix)`, which C# reads as `acc = acc + …`). A constant EXPRESSION takes the cast whole, `s + ((partialName)(unknownPrefix + "z"))`. Two such constants side by side fold to one untyped string and keep the `@string` form, and a bare literal keeps its `u8` span, which binds the span operator directly. Two literal forms emit as an `@string` instead of a span, so they take the cast as a constant does: a raw string that spans lines (`n + ((descName)"""…"""u8.Raw())`) and an interpreted string holding a raw byte (`b == ((descName)((@string)(new byte[]{0xff})))`). protobuf's `internal/impl` test builds descriptor text this way, with a `protoreflect.FullName` between raw strings. The behavioral tests `NamedStringUntypedConstCompare` and `NamedStringConcat` (`untypedconst.go`, `rawliteral.go`) guard it.

An integer converted to a named string type yields the UTF-8 encoding of that code point, as `string(i)` does. The wrapper converts only from `@string`, so the conversion takes the unnamed form's steps (an untyped constant's default type, a named integer's underlying type), then `@string`, then the named cast: github.com/ncruces/go-strftime's `literalErr(b)` for a byte `b` is `(literalErr)(@string)b`. The behavioral test `IntegerToNamedString` covers byte, rune, int, uint16, a named byte, a sum and constants.

## `sstring`: a string view that allocates nothing

`sstring` is a `readonly ref struct` over a `ReadOnlySpan<byte>`. Because it is a `ref struct`, C# rejects every way a string could escape: storing it in a field, array or map, boxing it, capturing it in a lambda, or using it as a type argument. A misuse is therefore a compile error, never an aliasing bug.

What it supports:

| Operation | Behavior |
|:--|:--|
| from `@string`, `slice<byte>`, `byte[]` | an implicit zero-copy view |
| from a `u8` literal | an implicit zero-copy view |
| from a C# `string` | encodes to UTF-8 (allocates) |
| to `@string`, `slice<byte>`, `byte[]` | copies (this is where an escaping string pays) |
| `len`, `s[i]`, `s[i..j]` | as `@string`; a sub-slice is another view |
| `==`, `<`, … against a `u8` literal, `@string` or `sstring` | compares the bytes in place |
| `+` with any string form | returns a new `@string`, copying each operand once |
| `for i, r := range s` | a `ref struct` enumerator that yields `(byte index, rune)` and allocates nothing |
| `append(b, s...)` | the `ꓸꓸꓸ` spread, a `ReadOnlySpan<byte>` |

The converter emits `sstring` in two places: conversion views (next) and [twins](#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind).

Performance: `src/tests/Performance/PerfStringView` measures the view on keyword comparisons over a runtime-built buffer, and `PerfString` is the `@string` baseline, whose conversions are not eligible.

## A non-escaping `string([]byte)` local emits the stack-string `sstring`

Go skips the copy in `string(b)` when the string is only read while `b` cannot change. The converter recovers that for five shapes (`markSStringEligible` and the `markSString…` passes in the escape analysis):

- **A local** `s := string(b)`, where `b` is an unnamed `[]byte` that the function never writes, and every use of `s` is `len`, an index, a comparison, a `switch` tag or a concatenation operand. It is never passed on, stored, ranged, returned or reassigned, no func literal and no body of a range over a func reads it from outside, and nothing that could write the bytes runs between the conversion and its last read (below).
- **A comparison operand**: `string(b) == other`.
- **A `switch` tag**: `switch string(b) { … }`. A string switch lowers to a temp and `==` comparisons.
- **A concatenation operand**: `string(b) + other`. The result is a new `@string`; only the operand's copy is skipped.
- **An argument to a `unicode/utf8` twin**: `utf8.RuneCountInString(string(b))`. The call binds the [twin](#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind)'s `sstring` member with the view, so `utf8.RuneCount`'s own `RuneCountInString(string(p[n:]))` does not copy the tail. The view is passed only to the utf8 twins, which only read the parameter, so no callee retains it past the call (and an `sstring` is a `ref struct`, which C# will not let a callee store).

In the comparison, `switch` and concatenation shapes, `other` (or every `case` label) must be unable to change `b` before the view is read: a literal, a plain read of a variable or field, or another `string([]byte)`. A function call or a named string type keeps the `@string` copy. A utf8 twin's other arguments must likewise contain no call. Two cases keep the copy there: a call inside a `defer` or `go` statement, whose arguments are evaluated at the statement while the lowering decides when each part runs, and a `fmt` twin, whose body runs caller code (`String`, `Format`) that could change `b`. `SStringTwinPilot` covers the views and the deferred copy.

```go
if string(hdr[:4]) == "ZLIB" { … }
switch string(cmd) {
case "get": …
}
```
<!-- illustration: not converter output -->
```csharp
if (((sstring)(hdr[..4])) == "ZLIB"u8) { … }
var exprᴛ1 = ((sstring)cmd);
switch (ᐧ) {
case {} when exprᴛ1 == "get"u8: { … }
```

A local outlives its statement, so its bytes must also be safe from every other name they have: a method that owns the buffer, a second slice of the array, another goroutine. `viewMayGoStale` walks the statements from the conversion on, in the order they run, round a loop twice. A `break` or a `continue` takes what was written along to where it jumps. All labels of a `switch` run before its `default`, and all values of a `select` before it waits. A call, a channel operation, a `close`, an `append` or `copy`, and a store to anything but a map or a local variable whose address nobody takes count as a write. A read after one makes the local an `@string`, a copy:

```go
b := r.buf
s := string(b)
r.next()          // may write r.buf
return s == "fig" // must see the old bytes
```
<!-- illustration: not converter output -->
```csharp
var b = r.buf;
@string s = (@string)b;
r.next();
return s == "fig"u8;
```

Both bodies are lambdas in C#, and a lambda cannot hold a `ref struct` (CS8175): after `s := string(key)`, the `s` in `sort.Search(n, func(i int) bool { return words[i] >= s })` is an `@string`. A temp that repeated conversions share stays out of them too.

The other shapes read the bytes where they stand and keep nothing. So does a map lookup, `m[string(b)]`, whose key is gone when the lookup returns.

A conversion of a bare, never-written identifier that repeats (two or more uses, or one inside a loop) is hoisted to a single `sstring` temp at function scope (`planSStringHoists`), because the JIT does not hoist a `ref struct` view out of a loop. Each use reads the bytes as they are then, as the conversion it stands for does. The behavioral test `SStringElision` covers every eligible and every rejected shape.

## An sstring TWIN: a registered function gains an `sstring` overload that calls bind

A `string` parameter is an `@string`, so every literal argument is copied into one: `fmt.Sprintf("xxx")` allocates the literal and then the result, where Go allocates only the result. A **twin** gives a registered function a second member that takes `sstring`:

- **The converter** emits the member that carries the Go body, with each registered parameter typed `sstring`:

  <!-- source: src/core/fmt/print.cs:268-276 -->
  ```csharp
  public static @string Sprintf(sstring format, params ꓸꓸꓸany aʗp) {
      …
  }
  ```

- **`StrGenerator`** (go2cs-gen) emits the companions into a generated file. The first is the `@string` member, which forwards under a lower overload priority. The second, for a package-level function only, is the canonical value delegate (attribute names shortened):

  <!-- illustration: not converter output -->
  ```csharp
  [GeneratedCode("go2cs-gen", …), OverloadResolutionPriority(-1)]
  public static global::go.@string Sprintf(global::go.@string format, params global::go.variadic<object> aʗp) => Sprintf((global::go.sstring)format, aʗp);

  public static readonly global::go.Funcꓸꓸꓸ<global::go.@string, object, global::go.@string> Sprintfᶠ =
      [global::go.GoTwinForwarder("Sprintf")] static (global::go.@string format, global::go.variadic<object> aʗp) => Sprintf(format, aʗp);
  ```

**Calls do not change.** Wherever both members apply, the priority picks the `sstring` one. That covers a `u8` literal (through `sstring`'s implicit conversion), an `@string` (as a view) and a C# string. `fmt.Sprintf("xxx"u8)` copies nothing for its argument.

**Function values name the delegate.** With two members there is no single method group, and converting one to a delegate typed on `@string` is CS0123, even with a cast. So the converter renders a func-value use of a package-level twin as `Nameᶠ` (`FuncValueMarker`):

<!-- illustration: adapted, owed a real excerpt -->
```csharp
["printf"u8] = ((Funcꓸꓸꓸ<@string, any, @string>)(fmt.Sprintfᶠ)),
Funcꓸꓸꓸ<@string, any, error> noVetErrorf = fmt.Errorfᶠ;
```

- One delegate object serves every site, so `reflect.ValueOf(fmt.Sprintf).Pointer()` is equal at every site, as in Go.
- The lambda carries `[GoTwinForwarder("Sprintf")]`, so `runtime.FuncForPC(…).Name()` reads `fmt.Sprintf`.
- The lambda's body is an ordinary call, which binds the `sstring` member directly.
- A traceback skips both companions: the forwarder through `[GeneratedCode]`, the lambda through `[GoTwinForwarder]`.
- A twinned method has no canonical delegate. Using one as a method value stops the conversion.

**Deferred and `go` calls** take the temp-parameter lambda form, `defer(ᴛ1 => Count(ᴛ1), …)`. The arguments stay `@string` generic type arguments, since a `ref struct` cannot be one.

**Pointer receivers.** RecvGenerator gives the `sstring` member its `ж<T>` overload. A pointer-receiver call with an `@string` argument binds it through the implicit view, so the forwarder needs none.

**Records.** `package_info.cs` publishes each exported package-level twin to other packages:

<!-- source: src/core/fmt/package_info.cs:55-63 -->
```csharp
// <SStringTwins>
…
[assembly: GoSStringTwin("Sprintf")]
…
// </SStringTwins>
```

A converting package reads the record, or the embedded standard-library metadata under `-recurse=nuget`, and renders its func values of `fmt.Sprintf` as `fmt.Sprintfᶠ`. The section is omitted when a package has no twins.

**The list.** Twins are an explicit registry, `sstringTwins` in `sstringTwinOperations.go`, keyed `"<pkgPath>.<Func>"` or `"<pkgPath>.<Recv>.<method>"` and listing the twinned parameter indices. It holds fmt's format parameters and the helpers they pass them to, plus `unicode/utf8`'s `DecodeRuneInString`, the `decodeRuneInStringSlow` it passes its input to, and `RuneCountInString`: 34 parameters in 31 functions. The converter refuses an entry (`validateSStringTwin`) that:
- is hand-owned, has no body, or is generic;
- registers an index that is out of range or is the variadic tail;
- has a registered parameter that is not `string`;
- has a blank parameter (`_` or unnamed), which the `@string` forwarder could not pass on;
- captures a registered parameter in a closure, or uses it in a `defer` or `go` statement;
- binds a registered parameter to a local, because the implicit `sstring` → `@string` conversion would copy silently;
- passes a registered parameter to a function in the same package, or to a func value, that is not a twin at that index, because the callee takes an `@string` and every call would copy. A call into another package is admitted: that callee's `@string` parameter is its own package's contract.

**Guards.**
- `TestSStringTwinEmission` covers the emission, the value sites (bare and cross-package), the defer and go forms, and the records.
- The `TestSStringTwinCallRule*` tests refuse a same-package copy and a func value, and admit a twin callee and a callee in another package.
- `TestNoSStringTwinMethodGroupInCorpus` fails on any method-group use of a twin in `src/core` or the behavioral goldens.
- The behavioral test `SStringTwinPilot` compares every call form, value site, identity and name against Go.

---

[← Slices and Arrays](slices-and-arrays.md) · [Index](README.md) · [Maps and Channels →](maps-and-channels.md)
