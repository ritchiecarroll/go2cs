# Empty Interface (`any`)
<!-- {% raw %} — Jekyll/Liquid guard: this page contains Go composite-literal and template syntax ({{ … }}) that Liquid would otherwise parse; the HTML comment hides the tag on GitHub. -->

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#empty-interface-any)
In Go, every type satisfies the method-less interface `interface{}`, now spelled `any`. This operates fundamentally like .NET's `System.Object`, so the converter maps the Go empty interface to `any` (a global alias for `object`). For example, a Go `func(i interface{})` becomes `void f(any i)`, and a `map[any]string` becomes `map<any, @string>`.

## A named empty interface is an alias to `object`, whether it is spelled `any` or `interface{}`
A defined type over the empty interface holds every Go value, so it is emitted as a `global using` alias to
`object`, the same route as a defined type over any other named interface. That holds for both spellings,
`type I any` and the inline `type I interface{}`: the empty interface is `any`'s type set, whatever the RHS
syntax. The declaration keeps its Go name wherever the converted code uses it, and an uninhabited
descriptor carrier stamped `[GoLocalName]`, declared on the package's accessibility record in
`package_info.cs`, keeps that name for reflection. Its `Stored` names the type a variable is emitted with, `object` here, and reflection
stores a value and reads the method set by that one.

A type that the program writes with `I` inside, `[]I` or `map[string]I`, is `slice<object>` or `map<@string, object>` in C#, as `[]any` is. So
the converter states it with the carrier where a value of it goes into an `any`:

<!-- source: src/tests/Behavioral/SliceOfDefinedInterface/SliceOfDefinedInterface.cs.target:101 -->
```csharp
any x = global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>));
```

The value stays the plain `slice<object>`, and golib finds its type by the reference (`DeclaredType`), so whatever looks for a slice in an
interface finds one. `%T`, `reflect.TypeOf`, `==`, assertions and type switches ask for the type. A type argument that `reflect.TypeFor`
reads, the record of a struct field and that of a defined type, `type Args []I`, name it too. What a generic function converts to `any` has no
type stated ([Known issues](../KnownIssues.md#generic-code-loses-the-direction-of-a-channel-inside-a-type)). So a `reflect.Type` without the
name can be the one with it, and golib's `==` calls the two equal, but not two that have different names (`GoReflect.SharedTypes.cs`). A map
asks the same: it takes the entry of the type itself, and without one that of a type it is equal to. A type that lacks nothing says so (`abi.Exactly`): that of a declared func, and
that of a struct's field, with what `reflect` builds over it. (Guarded by the `TypesOfGenericCode` behavioral test.)

A type that reflection builds over the carrier, `reflect.SliceOf(field.Type)`, keeps the name as well: it is `[]main.I`, and
not `[]interface {}`. There golib's `NamedTypeValue` holds the value and the type together, because no code had such a value before.
`x.([]I)` and `x.([]any)` name one C# type, so an assertion to a type with the carrier inside states it, and golib compares that with the
value's:

| Go | emitted | on a value that reflection built |
|---|---|---|
| `x.([]I)`, `case []I:` | `x.AsGoType(typeof(slice<Iᴅ>))._<slice<I>>(ᐧ)` | answered as in Go |
| `x.([]any)`, `case []any:` | `x._<slice<any>>(ᐧ)` and `case slice<any>:`, as before | answered as in Go |
| `x.(T)` and `x.([]T)` in generic code | `x._<T>(ᐧ, [])`, since `T` may be either | panics, and names the type |
| `x.([]T)` in a function that calls `reflect.TypeFor[T]()` | `x.IfGoType(typeof(slice<Tᴺ>))._<slice<T>>(ᐧ, [])` | true where it is that type; panics where it may not be |
| `x.(chan any)` | `x.AsGoType(typeof(channel<any>))._ᶜʰ<channel<any>>(ᐧ, GoChanDir.Both)` | answered as in Go |

A function that calls `reflect.TypeFor[T]()` is given the name of `T` in the type parameter `Tᴺ`, `Iᴅ` for `I`. For `T = []I` it
is given `slice<I>`, which does not name `I`, so there a value of another type is not answered with false.

On a value of the program's own the first two answer as in Go too, and generic code by the C# type. A `[]any` asserted to `[]I` succeeds, since
it may come from generic code. Every other value is asserted as before. A package that go2cs 1.26.12.2 or an earlier release converted, and that was compiled
then, binds golib's overloads without the last, defaulted parameter: on a value that reflection built they panic as generic code does, and on
the program's own they answer by the C# type, as they did.

<!-- source: src/tests/Behavioral/NamedEmptyInterface/main.go:9, 13, 17 -->
```go
type I interface{}
…
func show(v I) { fmt.Printf("I: %T %v\n", v, v) }
…
func back(n int8) I { return n }
```
<!-- source: src/tests/Behavioral/NamedEmptyInterface/main.cs.target:1, 13, 17 -->
```csharp
global using I = object;
…
internal static void show(I v) { fmt.Printf("I: %T %v\n"u8, v, v); }
…
internal static I back(int8 n) { return n; }
```
<!-- source: src/tests/Behavioral/NamedEmptyInterface/package_info.cs:70 -->
```csharp
    [GoLocalName("I", Stored = typeof(object))] public partial interface Iᴅ {}
```

Emitted as a nested C# interface instead, it holds nothing, because no primitive or converted struct
implements an interface it was never declared on: every assignment, argument, return and element was CS0029
or CS1503. Only an inline interface with an EMPTY type set takes this route. An inline interface with methods
is a real nested C# interface, and a constraint interface (`interface{ ~int }`) is not the empty interface.
Importers reach the alias through the published type-alias entries
([Empty-interface targets](golib-namespace.md)).

Guarded by: `NamedEmptyInterface` (int8, int, string, a struct and nil assigned to, passed as, and returned as
a named `I` and an anonymous `interface{}` parameter; a type assertion, a type switch, comparison, and
`[]I` and `map[string]I`; each printed as `%T %v` against Go).

## A string literal in an `any` slot boxes through `@string`
A Go string literal normally emits as a `"…"u8` `ReadOnlySpan<byte>` (which converts implicitly to `@string`). But a `ReadOnlySpan<byte>` has **no conversion to `object`**, so a string literal RETURNED (or returned as a tuple element) where the result type is the empty interface fails with CS0029 — testing's `func (f *chattyFlag) Get() any { return "test2json" }`. Such a result must box a golib `@string` (preserving Go string identity for a later `x.(string)` assertion), so `visitReturnStmt` renders the literal as `(@string)"…"u8` for an empty-interface result element:

<!-- illustration: not converter output -->
```csharp
internal static any Get(this ref chattyFlag f) {
    if (f.json) {
        return (@string)"test2json"u8;   // NOT a BARE "test2json"u8 (CS0029)
    }
    return f.on;
}
```

That inline form is the emitter's rendering; converted code does not show it for a bare literal,
because the literal pre-pass decides first (see [Strings](strings.md#a-literal-in-an-any-slot-is-a-plain-c-literal-too-and-go2cs-gen-boxes-it-as-a-go-string)).
An argument of a call go2cs-gen can intercept renders as a bare C# literal that its
`LiteralInterceptorGenerator` boxes as a Go string at the call. A literal at any other `any` position, such as
a `return`, an assignment, a send, a map lookup or a composite element, takes the cached cast `(@string)"…"`.
In the standard library, and under `-hoist-literals`, a literal whose words name it reads a hoisted pre-boxed
field instead (`private static readonly object seedˢ = (@string)"seed"u8;`), boxed once. Every route delivers
an `@string` box, which is the rule this section states.

**The cast and the `u8` suffix are independent decisions.** The cast is what the slot requires: it makes
the literal an `@string`, which boxes with Go's `string` dynamic type. The suffix decides where the
literal's *bytes* come from. A pre-boxed field's initializer runs once and takes `(@string)"seed"u8`, whose
bytes are a compile-time constant in the assembly's data section. An inline site takes `(@string)"…"`:
golib's `StringLiteralCache` converts the C# literal once per process, so each later evaluation is a lookup
and allocates only the box, where `(@string)"…"u8` would build a new `@string` at each evaluation. They are
separate flags of the literal context (`castToGoString`, `u8StringOK`), and the literal pre-pass, which
decides first, registers the inline sites for the cached cast (`packageCastLits`).<!-- 32 B per evaluation
against 72 B for `(@string)"…"u8`: the packageCastLits doc comment (seat #51). The uncached transcode measured
2.1–2.4× ASCII / 4.2× non-ASCII, docs/phase4/DESIGN-string-literal-allocation.md; platform not recorded.
history: the two flags were coupled for a while (the emitter derived "no u8" from "needs the cast"), and every
any position paid the transcode. -->

Concatenation needs its own signal: `convBinaryExpr` suppresses `u8` inside a string
**concatenation** whose slot cannot hold a span, because two u8 operands fold (C# folds UTF-8
literal constants) into a single `ReadOnlySpan<byte>` that then has no boxing conversion — `print("\n" +
"\t")` in runtime's `newstack` diagnostics would be CS1503, a **compile break that re-converting the behavioral tests and comparing their output cannot surface**
(the emitted text is legal-looking; only the corpus build fails). Concat suppression therefore has its own signal,
`BasicLitContext.spanTargetUnsupported`,
which says "this slot cannot hold a bare span" and is set by every span-hostile site — `any` positions,
ValueTuple elements, attribute (struct-tag) arguments, `panic`'s object parameter, a deferred call's
generic type-parameter slot — independently of how a STANDALONE literal renders there. It propagates into
nested operands, so `"a" + "b" + c` stays suppressed all the way down.

`resultParamIsInterface` excludes the empty interface (`andNotEmptyInterface`), so the interface-conversion arm never fires for `any`; the per-element context sets `castToGoString` on (and leaves `u8StringOK` on) instead. Only string basic-literals consult those flags, so a non-string `any` result is unaffected. The multi-result form takes the same box (`return "<no value>", true` from a `(any, bool)` result; a raw C# string there would fail a Go `x.(string)` assertion). Guarded by `InterfaceCasting`.

The same boxing applies to an **assignment** whose target's static type is the empty interface — a plain
local (`arg = "<nil>"`, go/types format.go's sprintf over an `any` range variable, CS0029), a
selector/index target (`h.value = "field"`), and a mixed-statement reassignment all box the literal through
`@string`, with the cached cast: `arg = (@string)"<nil>";`. `visitAssignStmt` threads the same `castToGoString`-on literal context
into each RHS conversion site when `lhsIsEmptyInterface` reports the target is `any` (the NON-empty
interface wrap stays with `convertExprToInterfaceType`, which the empty interface deliberately bypasses).
(Guarded by the `AnyStringLitAssign` behavioral test — an `any` local, an `any`-typed range variable, and
an `any` struct field each assigned a string literal, then type-switched on `string`, output-compared vs Go.)
The same boxing applies to every **composite-literal** position whose declared slot type is the empty
interface — the interface-wrap machinery deliberately bypasses `any` there too, so a string-literal
element otherwise renders either as the u8 span (no conversion to the generated `object` slot —
CS1503/CS0029) or as a bare C# string (compiles, but boxes a `System.String`, so a later Go
`x.(string)` assertion or `case string:` fails at runtime):

```go
type pair struct { label string; value any }
p  := pair{"tag", "val"}          // positional field
n  := &node{inner: "hi"}          // keyed field (typed, elided, and pointer-elided forms alike)
m  := map[string]any{"k": "mv"}   // map value
mk := map[any]int{"ky": 7}        // map key
s  := []any{"a", "b"}             // slice/array element
sp := [3]any{1: "sp"}             // sparse-array element
```

<!-- source: src/tests/Behavioral/AnyStringLitComposite/main.cs.target:30-34, 40 -->
```csharp
    var n = Ꮡ(new node(inner: (@string)"hi"));
    var p = new pair("tag", (@string)"val");
    var m = new map<@string, any>{["k"] = (@string)"mv"};
    var mk = new map<any, nint>{[(@string)"ky"] = 7};
    var s = slice<any>([(@string)"a", (@string)"b"]);
    …
    var sp = new array<any>(3){[1] = (@string)"sp"};
```

Each `any` slot takes the cached cast, such as `(@string)"hi"`, where a
bare `"hi"u8` is CS1503 and a bare `"hi"` boxes the wrong dynamic type. `p`'s FIRST element and the map's key are plain `string` slots,
which take a [plain](strings.md#a-literal-in-a-string-slot-is-a-plain-c-literal) C# literal.

Keyed elements resolve their target slot in `convKeyValueExpr` (struct field via `info.Uses`; map/sparse
element and map key via the threaded composite type) and take the same `castToGoString`-on literal
context; positional struct fields and slice/array elements flip the per-element flags
(`useGoStringArg` on, `u8StringArgOK` left on) that `convExprList` feeds each element's literal context. A TYPE-PARAMETER slot is excluded even though its underlying constraint is an
interface (`isEmptyInterfaceTarget`) — a `~string`-constrained field takes the literal directly. Only
string basic-literals are affected; every non-`any` slot keeps its exact prior form. (Guarded by the
`AnyStringLitComposite` behavioral test — all the shapes above, each read back through a `string`
type-switch to prove runtime identity, output-compared vs Go.)

The same boxing applies to a **channel send** whose element type is the empty interface — both the
statement form and the select-case registration form. Converted with no target-type context, the
literal's default `"…"u8` span would fail against the channel's `in object` send parameter (CS1503):

<!-- source: src/tests/Behavioral/AnyStringLitChanSend/main.go:38-39, 45-47 -->
```go
	ch := make(chan any, 2)
	ch <- "text"
…
	sel := make(chan any, 1)
	select {
	case sel <- "sel":
```

In converted code both sends take the cached cast (see above), never a bare `"text"u8`:

<!-- source: src/tests/Behavioral/AnyStringLitChanSend/main.cs.target:46, 52-53 -->
```csharp
    ch.ᐸꟷ((@string)"text");
…
    var selᴛ1 = sel.ᐸꟷ((@string)"sel", ꓸꓸꓸ);
    switch (select(selᴛ1)) {
```

Both send positions route through a shared `convSendValueExpr` (`visitSendStmt.go`), which resolves
the channel's ELEMENT type and applies the same `isEmptyInterfaceTarget`/`isStringBasicLit` gate as
the assignment and composite-literal positions (a type-parameter element is excluded; only string
basic-literals are affected). The same helper also activates the NON-empty interface element wrap —
see [Maps and Channels](maps-and-channels.md#maps-and-channels). (Guarded by the `AnyStringLitChanSend` behavioral test —
statement and select-case sends read back through a `string` type-switch and an `x.(string)`
assertion to prove runtime identity, output-compared vs Go.)

An explicit conversion through an interface type LITERAL — `interface{}("something")`, as testify's
`objx` writes it — takes the same box. A cast to the literal's C# type alone would deliver a string constant as its u8
span: `(any)("something"u8)`
(CS0030, no conversion from `ReadOnlySpan<byte>` to `object`). The conversion arm therefore boxes a string
CONSTANT through `@string` first, `(any)((@string)("something"u8))`, whether the operand is a literal or a named
constant
and whether the type is written bare or parenthesized (`(interface{})("x")`). Only a constant of the BASIC string type is affected: a constant of a
NAMED string type keeps its own wrapper type, so its dynamic type stays `main.sname` rather than
collapsing to `string`, and a string variable was never a span. The `any(…)` spelling takes a different
route. (Guarded by the `IfaceLiteralStringConversion` behavioral output test — a
literal, a parenthesized interface type, a named constant, a named-type constant, a string variable
and an `any(…)` control, each printed with `%v %T` against Go.)

## An untyped constant boxed as `any` boxes at Go's DEFAULT TYPE

The numeric twin of the `@string` boxing above. Go materializes an untyped constant into an interface
at its **default type**: untyped int → `int` (go2cs `nint`, an `IntPtr`), untyped rune → `rune`
(`int32`), untyped float → `float64`, untyped complex → `complex128`. The boxed CLR type must match, because every observation of an
interface value dispatches on it: `x.(int)` (emitted `x._<nint>()`) panics on a boxed `Int32`
(`interface conversion: interface {} is int32, not int`: a boxed `Int32` is Go's `int32`, and only
`nint` is Go's `int`); a `case int:` type switch falls through; golib `AreEqual` bails early on
`leftType != right.GetType()`; and `fmt`'s `printArg` type-switch drops to its reflection fallback.
Two renderings need a cast, for different reasons:

- A bare int **literal** (or literal-only arithmetic) in the int32 range: `convBasicLit` renders it as
  a plain C# integer literal, which is `System.Int32`. (An int constant *outside* int32 range already
  renders `unchecked((nint)…L)`, and a rune literal renders `(rune)'A'` / a float literal `2.5D` — all already the
  default CLR type, so those need nothing.)
- Any expression referencing a **named untyped constant** (`const fsize = 5`), which `visitValueSpec`
  emits as a golib `UntypedInt`/`UntypedFloat`/`UntypedComplex` **wrapper struct**, never a CLR number — `fsize + 1`
  evaluates through the wrapper's operator overloads and boxes the STRUCT, which matches *no* Go type
  at all (`fmt.Println(c)` of `const c = 2 + 3i` printed `{(2+3i)}`, and `%T` read `UntypedComplex`).
  This holds at every magnitude and for every wrapped kind, which is why the int32-range test
  applies to the literal rendering only.
  <!-- 2026-11-30 (i9, S4 of the pre-freeze hunt, COORD 20261130T221656Z): the complex kind joined the cast on
       claude/i9-constant-fidelity; before it a named untyped complex constant reached any interface slot as the
       wrapper. Guarded by the ConstantFidelity behavioral test, output-compared vs Go. -->


The cast applies at every empty-interface position — call argument (variadic `...any` included),
var-spec, assignment, `return`, channel send, slice/array element, keyed struct-field, map value, map
KEY (composite and index alike), and an explicit `any(...)` conversion:

```go
fmt.Sprintf("%s.v%d.%d", GOARCH, 8, i)   // variadic ...any argument
fmt.Sprintf("%s%c%03d", d, os.PathSeparator, seq)  // named untyped RUNE const under %c
v.Store(42)                  // non-variadic any argument (atomic.Value.Store)
var a any = 7                // var-spec
b = 8                        // reassignment
func r() any { return 42 }   // return
ch <- 3                      // channel send (chan any)
_ = []any{5}                 // slice/array element
_ = map[string]any{"k": 9}   // map value
_ = map[any]string{12: "x"}  // map key (and the matching m[12] lookup)
_ = holder{v: 3}             // keyed struct field
_ = any(7).(int)             // explicit conversion to any
```

<!-- illustration: not converter output -->
```csharp
fmt.Sprintf("%s.v%d.%d"u8, GOARCH, (nint)8, i);
fmt.Sprintf("%s%c%03d"u8, d, (int32)(os.PathSeparator), seq);
Ꮡv.Store((nint)42);
any a = (nint)7;
b = (nint)8;
internal static any r() { return (nint)42; }
ch.ᐸꟷ((nint)3);
_ = new any[]{(nint)5}.slice();
_ = new map<@string, any>{["k"] = (nint)9};
_ = new map<any, @string>{[(nint)12] = "x"};   // and m[(nint)12]
_ = new holder(v: (nint)3);
_ = ((any)(nint)7)._<nint>();
```

A literal takes the bare cast (`(nint)8`); a compound operand or a named untyped constant is parenthesized
(`(nint)(-5)`, `(int32)(os.PathSeparator)`).

`untypedConstBoxCast` (`convCallExpr.go`) drives the decision and returns the C# cast type (or none).
The constant's **kind** comes from `info.Types[arg]` — the type go/types has already DEFAULTED for the
interface slot — so a literal (`42`), a unary (`-5`), a binary (`1 + 2`), and a named untyped const are
all classified by one rule. Whether the rendering is a wrapper struct comes from
`exprRendersUntypedConstWrapper`, which walks the expression for an `*ast.Ident` resolving (via
`Info.Uses`) to a `*types.Const` whose **OWN** declared type is `UntypedInt`/`UntypedRune`/
`UntypedFloat`/`UntypedComplex` — `info.Types[arg]` cannot answer this, since it reports plain `int` for a literal and a
named untyped const alike. A defined-type-over-int constant (`type MyInt int`) is excluded (its box is
the generated wrapper, asserted as `MyInt`). Call arguments reuse the per-argument `castArgToType`
plumbing; the other positions wrap through `boxUntypedConstAsDefaultType`.

**Deliberate exclusions and known residues:**

- A **type-parameter parameter** constrained by `any` (`func f[T any](v T)`) reads as an empty
  interface here too, but its instantiation binds the argument to the concrete `T` (int → the `nint`
  parameter), where a bare int literal already converts implicitly. Every gate uses
  `isEmptyInterfaceTarget` (which excludes type parameters), unlike the u8-span→`@string` case, where
  a `K=string` parameter genuinely needs the cast to bind.
- An untyped **COMPLEX** constant is out of scope: a named one renders as golib's `UntypedComplex`
  ([Constants](constants.md)), a separate gap that a `(complex128)` cast would not close. A complex
  *literal* renders `1D + 2D.i()` and already boxes as `complex128`.
- Untyped **bool** constants need nothing: `true`/`false` render as C# `bool`, already the Go type.
  Untyped **string** constants DO need the cast, but under the mirror-image rule — see below.
- The bare name of a constant whose C# declaration carries its concrete type needs nothing: a **typed** constant
  (`const seqFirst int = iota` → `const nint seqFirst`), or a local untyped one that `visitValueSpec` declares at the
  one type of its uses (`const col = 30` → `const nint col = 30;`). `isTypedConstName` reads that from the
  declaration, and the argument stays as Go has it: `fmt.Println(col)`.
- Arithmetic over such names keeps the cast, `(nint)(typed + 1)`. It changes nothing when every operand is a `nint`, but
  the predicate does not follow the C# type of an operator expression, and a missing cast is a runtime divergence.

**A variadic `...any` slot takes the cast too.** A boxed `Int32` formats identically to `nint` under
`%d`/`%v`, so the cast can look like noise on the most common call pattern, but it is needed wherever the
boxed value is **compared** rather than printed: `encoding/base32`'s
`testEqual("Read after EOF, n = %d, expected %d", n, 0)` would box `n` as `nint` and `0` as `Int32`,
`AreEqual` compares the dynamic types first, and the assert would fire with a message that reads as an
equality (`n = 0, expected 0`). It is also needed on the `%!`-verb path, where `fmt` names the argument via
`reflect.TypeOf(arg).String()` and a boxed `Int32` reports `"int32"` instead of Go's `"int"`. Go's own
standard library almost never passes a bare int literal into a `...any` slot.<!-- history: a variadic ...any
slot was once carved out for literals; removing the carve-out moved two lines in two files
(go/token/position.cs, internal/buildcfg/cfg.cs) plus two `(int32)(os.PathSeparator)` lines in
testing/testing.cs, a %c fix for the Phase-4 test host (testing is hand-owned since). -->

**The `any` map KEY takes the cast too, at the store and the lookup.** golib's `map` uses the default
`Dictionary` comparer (no numeric normalization — `nint(6) != Int32(6)`), so leaving *both* the composite
key and a literal index uncast would keep `map[any]int{6:1}[6]` round-tripping only literal-vs-literal: a
lookup by a real `int` VALUE (`m[n]`, necessarily boxed `nint` — the only form Go can even distinguish)
would MISS. `convIndexExpr` applies the same cast to an untyped-constant index of
an `any`-keyed map, so store and lookup agree on `nint` and both forms hit — while `m[int32(6)]`
correctly misses, as Go requires.

(Guarded by the `UntypedIntInterfaceBox` behavioral test — each position read back through an
`x.(int)` assertion or an `int`/`int32` type switch, output-compared vs Go — and by
`AnyBoxedUntypedConst`, which pins the whole default-type class in one program: variadic and
non-variadic slots, named/literal/rune/float/beyond-int32 constants, `[]any`/`map[any]`/`map[K]any`/
struct-field/chan-send/return/explicit-conversion positions, the `map[any]` store↔lookup round-trip
plus its `int32` miss, and the dynamic types a type switch reports — output-compared vs `go run`.)<!-- the converter
before this rule diverged on 13 of its lines -->

**An untyped `nil` in a VARIADIC slot states its element type for a different reason — arity, not dynamic type.** The constants above are cast so the *box* matches Go's; a bare `nil` is cast so the argument *exists at all*. C# prefers a call's **normal** form over its **expanded** one whenever the argument converts to the params ARRAY, and a typeless `default` converts to `any[]` exactly as readily as to `any` — so `exec(t, db, "INSERT|t|id=10,name=?", nil)` (database/sql's `sql_test.go`) emitted `exec(…, insertTId10Nameˢ, default)` against `params ꓸꓸꓸany argsʗp` and bound it as a **null array**. The callee saw `len(args) == 0` where Go passes one nil element (a bare `nil` is always ONE variadic element; passing the slice itself requires `nil...`), and the fake driver answered `sql: expected 1 arguments, got 0`. That is the significant part: it is a **silent behavioral divergence, not a compile error** — the emission is perfectly valid C# that means something else — which is why the variadic position needs the cast while an ordinary parameter does not (a non-variadic slot has only one form to bind, so `f(nil)` there is already unambiguous and stays bare). The fix reuses the same `castArgToType` plumbing: every trailing argument of an expanded variadic call that is the predeclared `nil` renders `(any)(default)` — at the parameter's ELEMENT type, which `getParameterType` already yields for the variadic slot — and the nil need not be first, so the whole tail is checked. A SPREAD call (`f(args...)`) is excluded: it passes the slice whole, so there is no expansion to disambiguate and `describe(none...)` correctly yields length 0. (Guarded by the `VariadicSlotInterfaces` extension — arity read back for `nil` alone, leading, trailing and repeated, in both an `...any` and a named-interface `...Shape` slot, against no-argument, typed-value and `nil...`-spread controls, output-compared vs `go run`.)

**A SLICE or ARRAY of the ELEMENT type, passed as the SOLE argument of a variadic slot, states its element type for the SAME arity reason — a consequence of C# 14's conversion rules.**<!-- 2026-08-24 --> Go spreads a variadic argument only on an explicit `a...`; a bare `a` is one value, even when its type is exactly `[]E`. `jsValEscaper(a)` with `a []any` against `func jsValEscaper(args ...any)` (html/template `js_test.go`, whose whole table nests each case as `[]any{x}` and expects one more level of array wrapping) therefore means a pack of length one. The emission is `jsValEscaper(a)` with `a` a `slice<any>` against `params ꓸꓸꓸany argsʗp`, and `using ꓸꓸꓸany = Span<any>` — so whether Go's meaning survives depends entirely on whether C# finds the callee applicable in its NORMAL form. Under C# 13 it did not: reaching `Span<any>` from `slice<any>` needed golib's `implicit operator T[]` (slice.cs) followed by array→span, which was itself a **user-defined** operator on `Span<T>`, and C# never composes two user-defined conversions, so only the expanded form was applicable. C# 14 made array→span and string→span **standard** implicit conversions; a user-defined conversion admits one standard conversion on each side, so `slice<any>` → `any[]` → `Span<any>` became implicit, the normal form became applicable, and C# prefers the normal form — the slice silently became the entire argument list. Exactly one level of nesting disappears, never zero and never two: `"[42]"` renders as `" 42 "`, `"[[42,\"foo\",null]]"` as `"[42,\"foo\",null]"`. The remedy is the sibling rule's cast at the same `castArgToType` plumbing — `jsValEscaper((any)(a))` — which removes the normal form from consideration (nothing converts `any` to `Span<any>`) and restores the expanded one. Three deliberate narrowings keep the footprint at the mechanism: a SPREAD call is excluded (it passes the slice whole, and `anys...` really is the pack); a tail of two or more arguments is excluded (the normal form is only applicable at arity one); and a NAMED slice/array type is excluded, because its only route to a span is wrapper→`slice<T>`→`T[]`→span — two user-defined conversions, which C# 14 still does not compose. The cast is always legal where the call already compiled: binding the expanded form at all required an implicit conversion from the argument to the element type, so making it explicit cannot fail where the implicit one succeeded. (Guarded by the `VariadicSlotInterfaces` extension — a `[]any` and a `[2]any` passed whole, their `...` spread controls, a nil-slice pair separating "passed whole" from "spread", a two-argument tail control, and a named-slice control pinning the exclusion; read back both as ARITY and as rendered OUTPUT, output-compared vs `go run`. Without the cast the program diverges on 6 of its lines under C# 14 and none under C# 13.)
Since the pack became golib's `variadic<T>` (`using ꓸꓸꓸany = variadic<any>`), the normal form needs a second
user-defined conversion, `Span<any>` to `variadic<any>`, so C# finds it inapplicable without the cast too; the
cast stays as the explicit statement of Go's one-element meaning, and golib defines no `slice<T>` to
`variadic<T>` conversion, on purpose (golib `variadicPack.cs`). This is reasoned from C#'s conversion rules;
the `VariadicSlotInterfaces` guard holds either way.

**An untyped STRING constant takes the same treatment, under the MIRROR-IMAGE shape rule.**<!-- 2026-07-25 -->
Go's default type for an untyped string constant is `string` — golib `@string` — and here it is the
LITERAL that boxes wrong: `convBasicLit` renders a string literal as a plain C# `"seed"`
(a `System.String`) or, where the position allows it, a `"seed"u8` `ReadOnlySpan<byte>` (a **ref
struct**, which cannot box at all — CS0029). A NAMED string constant needs nothing whether it is typed
or untyped, because it is emitted as an `@string` member — there is no `UntypedString` wrapper struct —
and its concatenations evaluate through `@string`'s own operators. So the string arm of
`untypedConstBoxCast` keys off the literal-only SHAPE (`constExprIsStringLiteralConcat`: string
`BasicLit`s joined by `+` through parens), exactly INVERTING the `exprRendersUntypedConstWrapper` test
the numeric arms apply.

Coverage must be **complete to be self-consistent**: a `BasicLitContext` flag (`castToGoString`, set by
`anyBoxedStringLitContext` and its siblings, which also suppresses the `u8` form) boxes through `@string`
at a struct field, slice element, map value, channel send, `return` and reassignment, and if a **call
argument**, a **var-spec**, an `any`-keyed map **index lookup** or an explicit `any("…")` conversion left the
literal bare, `box{v: "seed"}` would store an `@string` while `eq(b.v, "seed")` passed a `System.String`,
and Go's `true`/`true` would come back `false`/`false` — silently, with `%T` still printing `string` on
both sides. The flag only reaches a `BasicLit`, so a literal CONCATENATION (`"se" + "ed"`) needs a second
mechanism, and where a `u8` form survived (`new box(v: "se"u8 + "ed"u8)`) the emission would not even
compile.

Both mechanisms are kept, each doing what it is good at. The literal context produces the tighter
`(@string)"seed"u8` at the positions that carry it, including those four
(`convExprList` via an `isStringBasicLit` branch beside `markAnyFieldLits`' identical either/or,
`visitValueSpec`'s `isAnyType` context, and `convIndexExpr`'s `any`-key context). `untypedConstBoxCast`
is the general net underneath — it catches the concatenations and any position that lacks the flag — and
all its application sites route through `applyUntypedConstBoxCast`, which skips a rendering that
already leads with the cast so the two can never double up:

<!-- source: src/tests/Behavioral/AnyBoxedUntypedConst/main.go:147-148, 152, 156, 162, 167 -->
```go
	fmt.Println("str var lit   :", variadicEq(s, "seed"))
	fmt.Println("str var cat   :", variadicEq(s, "se"+"ed"))
…
	var sv any = "seed"
…
	ssl := []any{"seed", "se" + "ed"}
…
	fmt.Println("str mapkey    :", smk["seed"], smk[any(s)])
…
	shk := holder{v: "seed"}
```
<!-- source: src/tests/Behavioral/AnyBoxedUntypedConst/main.cs.target:130-131, 135, 139, 143, 148 -->
```csharp
    fmt.Println("str var lit   :", variadicEq(s, "seed"));
    fmt.Println("str var cat   :", variadicEq(s, (@string)("se" + "ed")));
…
    any sv = (@string)"seed";
…
    var ssl = slice<any>([(@string)"seed", (@string)("se" + "ed")]);
…
    fmt.Println("str mapkey    :", smk[(@string)"seed"], smk[((any)s)]);
…
    var shk = new holder(v: (@string)"seed");
```

The literal pre-pass then picks the final spelling of a bare literal (see
[Strings](strings.md#a-literal-in-an-any-slot-is-a-plain-c-literal-too-and-go2cs-gen-boxes-it-as-a-go-string)):
the call argument `variadicEq(s, "seed")` stays a bare C# literal, which go2cs-gen's
`LiteralInterceptorGenerator` boxes as a Go string at the call, and the var-spec and map lookup take the
cached cast `(@string)"seed"`. The concatenation shape always carries the cast. So a `...any` call
argument such as `fmt.Println("x")` reads as it does in Go, and `x.(string)`, `case string:`, `==` and
`%T` still see Go's `string` dynamic type on every route.<!-- An earlier form cast every string literal in a `...any` slot, `fmt.Println((@string)"x")`: 866 lines across 150 behavioral projects at the time; the plain-literal + interceptor route (owner ruling 2026-10-17) replaced it. -->

(Guarded by the `AnyBoxedUntypedConst` extension — literal, concatenation, named-untyped and named-typed
string constants at the variadic, non-variadic, var-spec, `[]any`, `map[any]` key store *and* lookup,
`map[K]any` value, keyed and positional struct-field, channel-send, `return`, explicit-conversion and
type-assertion positions, plus the dynamic type a `case string:` switch reports — output-compared vs
`go run`.)<!-- the converter before this rule left twelve of those renderings bare and emitted four that did not
compile at all — CS0029/CS0030/CS1503 on the "…"u8 span reaching an object slot -->

**The same cast applies to an interface `==`/`!=` comparison against an untyped `int` constant.** Go
compares an interface against a concrete value by its dynamic type *and* value, which the converter
lowers to golib's reflective `AreEqual` (`convBinaryExpr`'s interface-comparison branch — the
`iface == concrete` / `iface == iface` / `iface == ptr` cases). `AreEqual(object, object)` bails early
on `leftType != right.GetType()`, so a comparison operand's boxed *runtime* type must match, exactly as
a stored-then-asserted value's does. A bare C# int literal boxes as `System.Int32`, so `e.Value != 1`
against an `any` field holding a boxed Go `int` (`nint`/`IntPtr`) — container/list's
`TestIssue6349`, uncast `!AreEqual((~e).Value, 1)` — would see `IntPtr != Int32`, report the values
UNEQUAL, and fire the test's error even though the value round-trips as `1`. The interface-comparison
branch casts the concrete constant operand to its default type (`!AreEqual((~e).Value, (nint)1)`),
reusing the same `untypedConstBoxCast` predicate the boxing positions above key off — so the literal
boxes as Go's `int` dynamic type and the runtime-type guard passes. The cast is confined to the
`AreEqual` lowering (interface-vs-concrete / interface / pointer), so a bare int compared against a
*concrete* `int` — which lowers to C#'s native `==`, never `AreEqual` — stays bare (no noise). The
predicate yields nothing for the interface operand itself and for any non-constant operand, so only the
genuine boxed-constant-mismatch site is touched. (Guarded by the
`InterfaceUntypedIntCompare` behavioral test — an `any`-field-holding boxed int compared `==`/`!=`
against an int literal, negative-literal and literal-on-the-left forms, output-compared vs Go; with a bare
literal every comparison would report unequal.) A switch over an interface compares each case label the same
way, and its constant labels take the same cast; see
[expression-switch](expression-switch.md#constant-case-labels-under-an-interface-tag-take-their-default-type).

**A pointer operand is compared as an interface that holds it.** `AreEqual(i, p)` binds an overload of its own,
`AreEqual<T>(object?, ж<T>?)` (and its mirror), which gives a nil `p` its type, as Go's conversion does. So `i == p` is false
where `i` is nil and `p` is a nil pointer, and true where `i` holds a nil pointer of that type. (Guarded by the
`AnyFromInterfacePointerCompare` behavioral test, `nilpointers.go`, output-compared with Go.)

## An ELIDED inner literal of `any` elements boxes them as the typed literal does

The two rules above apply to every element of a slice or array literal whose element type is an empty
interface, including an inner literal whose type is ELIDED: the `{1, 2}` and `{"a", "b"}` of a
`[][2]any{{1, 2}, {"a", "b"}}`. An elided inner literal goes through a smaller renderer than the typed one; with neither
rule there, a string
literal would stay a `u8` span, which has no conversion to `object` (CS0029, BurntSushi/toml's encode test), and an
untyped constant would box as C# `int`, so a later `x.(int)` would read false where Go reads true.
`elidedElemContext` gives such a literal the typed path's element
marking (`markEmptyInterfaceElems`, shared by both renderers), so the two spellings of one Go type emit alike:

<!-- source: src/tests/Behavioral/ElidedAnyCompositeElems/ElidedAnyCompositeElems.cs.target:9 -->
```csharp
    var a = GoReflect.WithElemDims(new array<any>[]{array<any>([(nint)1, (nint)2]), array<any>([(@string)"a", (@string)"b"])}.slice(), 2);
```

A pointer, func or `unsafe.Pointer` element takes its box the same way. An elided literal of any other element type,
and an elided literal with nothing to mark, keep their exact rendering. A type-aware census of the shape found no
site in the converted standard library or the behavioral corpus when the change landed.<!-- read 0 sites in the
converted standard library (production on three targets, tests on two) and 0 across 757 behavioral modules --> Guarded
by `elidedAnyCompositeElems_test.go` and the `ElidedAnyCompositeElems` behavioral test, which fails with
CS0029 x4 without the rule.

## Comparing two interfaces of one UNCOMPARABLE dynamic type panics, as Go does

Go decides an interface `==` in three steps, and only the third can panic:

1. a **nil** operand makes it a nil test — `m == nil` is false for an interface holding a map, and
   never panics;
2. a **dynamic-type mismatch** answers false — `m == 5` never panics either;
3. only once both operands carry the **same** dynamic type does the runtime run that type's equal
   algorithm — and an uncomparable type has none, so it panics
   `runtime error: comparing uncomparable type T`.

`builtin.AreEqual(object?, object?)` implements all three: a **map**, **slice** or **func** held in an
interface, and a **struct or array that transitively contains one**, panic at step 3 rather than answering
a quiet `bool`. Two adapters over a nil named-func delegate are a special case of exactly this rule and
route through the same mint (`RuntimeErrorPanic.ComparingUncomparableType`).

The gate sits **after** both nil legs and the dynamic-type check, which is what makes it safe against
the emitted `AreEqual` call sites<!-- ~1,300 at the time -->: it is reached only where Go itself would have run the
equal
algorithm and found none, and the converter emits `AreEqual` only for a comparison Go's own type
checker admitted. The panic is a recoverable runtime error, so `recover()` observes it exactly as in
Go.

The message spells the dynamic type as Go spells it, which takes two things the managed type alone
cannot supply:

| Go value in an `any` | reported type |
|---|---|
| `map[string]int{}` | `map[string]int` |
| `[]int{1}` | `[]int` |
| `func(){}` | `func()` |
| `withSlice{1, []int{2}}` | `main.withSlice` — the STRUCT, not its field |
| `myMap{}` (`type myMap map[string]int`) | `main.myMap` — its OWN name |
| `[1][]int{{1}}` | `[1][]int` — the LENGTH is part of the type |

The length comes off the live operand (`GoReflect.ArrayDimsOfValue`), because a managed `array<T>`
does not carry it in its `Type` — only the value knows. Comparability itself is **not** restated
here: it delegates to `GoReflect.IsComparable`, already the signal the reflection bridge populates
`abi.Type.Equal` from, so `==` and `reflect.Type.Comparable` answer from one definition. The verdict
is immutable per type and cached in a `ConcurrentDictionary<Type, bool>`, since `==` is a hot path
(roughly every `err == io.EOF` in the corpus) and an uncached walk would re-reflect over a struct's
fields on every comparison.

**A struct's interface-typed FIELD recurses correctly** — `TypeGenerator` already compares such
fields through `AreEqual` (see *the interface field an emitted `Equals` must route through
`AreEqual`*), so `struct{ V any }` holding a map panics naming `map[string]int`, the inner type, just
as Go does.

**Stated residual — an ARRAY that reaches an uncomparable value through an interface.** In Go 1.26.10
(linux/amd64), `[1]any{map…}`, `[1]any{[1]any{map…}}` and `[1]withAny{…}` (a struct with an `any`
field) all panic, both compared with themselves and with a distinct array; here they answer quietly.<!-- the
go2cs side was measured against go1.23.12; the Go side re-checked at go1.26.10 on 2026-10-25 --> Two distinct mechanisms
sit behind that, and
neither is the gate above:

- a SELF-comparison never reaches an element at all — `array<T>`'s structural equality
  short-circuits on backing-store reference identity, so `a == a` is true before any element is
  examined. This is visible in the `[1]withAny{…}` row, whose per-element comparer *would* have
  panicked (the struct routes its `any` field through `AreEqual`), and did not;
- for genuinely distinct arrays, `array<T>` compares elements with `EqualityComparer<T>.Default`
  rather than Go's relation, so an `[N]any` never consults `AreEqual` for its elements.

Closing either means changing `array<T>`'s equality, which also decides `GetHashCode`, array-typed
map keys and `DeepEqual` — and the element-comparer half is the same hole
`GoEqualityComparer.ForKeys<T>()` closed for map keys, whose doc records a deliberate decision to
leave float-containing arrays on the BCL rule. Left as a measured residual with no known consumer
rather than covered speculatively.<!-- the r39d rule -->

(Guarded by the `UncomparableEquality` behavioral test — every panicking shape with its message
asserted verbatim, every nil and type-mismatch non-trigger, and the comparable positive controls,
output-compared vs `go run`.)

## A parenthesized asserted type is rendered without its parentheses

Go lets the asserted type carry parentheses: objx writes `v.data.((Map))`. They are syntax only, so the
converter renders the type unwrapped, `v.data._<Map>()` and `v.data._<Map>(ᐧ)` for the comma-ok form, because a
C# type argument cannot be parenthesized (`_<(Map)>()` is CS1525). A parenthesized pointer type takes the same
route: `p.((*point))` becomes `p._<ж<point>>(ᐧ)`. (Guarded by the `ParenthesizedTypeAssertion` behavioral test.)

A type-switch case type takes the same unwrapping: a type switch written `case (*ast.Node):`, and
every case label is rendered from the bare type, so it reads `case ж<point> v:` as an unparenthesized case does.
With the parentheses kept, C# reads `case (ж<point>) v:` as a cast of `v` (CS0103), `case (nil):` misses the
`case null:` arm, and `case (int):` misses the identifier path that spells it `nint`. The extension covers a
single binding, a multi-type clause, an interface case, `(nil)` and a switch that binds nothing, output vs Go.
<!-- 2026-11-10, TS readiness C38: at master 38caf3558a the extension failed CS1003, CS1026, CS1513 and 2x CS1525.
Census of parenthesized case types: GOROOT 1 (internal/types/testdata/fixedbugs/issue48008.go, never converted),
behavioral corpus 0. -->

## An assertion to a func type takes golib's `_ᶠ`

An assertion whose target is a Go func type, named or not, is emitted through golib's `_ᶠ` forms, `x._ᶠ<F>()`,
`x._ᶠ<F>(ᐧ)` for the comma-ok form and `ᴛ._ᶠ<F>(out var f)` in a folded if-init or a type-switch guard (ᶠ marks a
func value, as in an sstring twin's `Sprintfᶠ`). The general `_<T>` annotates T with `DynamicallyAccessedMembers`,
which a struct target needs. Up to go2cs 1.26.12.3 that annotation named `PublicMethods` too, and on a delegate T it
reached `Delegate.CreateDelegate`'s public static overloads, which carry `RequiresUnreferencedCode`, so
the trim analyzer reported every func-type assertion in a converted program: IL2026 and IL2111, three of each a
site, at build, because a converted executable sets `PublishTrimmed`. `_ᶠ` takes a `Delegate`-constrained T with no
annotation and answers exactly what `_<T>` answers for a delegate: a live delegate by its type, a typed nil func's
carrier by its func type, and a value unwrapped from an interface adapter.

"By its type" is exact, as in Go. .NET lets a delegate stand in for one of a related signature (a `Func<error>` is a
`Func<any>`, and an `Action<any>` is an `Action<error>`), so a C# type test alone would let a `func() error` take
`case func() any:`. golib compares the delegate's own type instead, in `_ᶠ` and, for a type argument, in `_<T>`.

No generated overload exists for `_ᶠ`, so the source interface is named in the call wherever the converter can
name it, `reader._ᶠ<io.Reader, rw>()`, and a failure's text is Go's: `main.Named is main.tag, not main.Handler`.
`error` is named too (`err._ᶠ<error, rw>()`). A source the converter cannot name, the empty interface included,
takes the object form and the text `interface {}`, as `_<T>` gives it; no other `_ᶠ` overload exists for a bare
call to bind, so the widened `((object)x)` form is never needed. Only a func type with methods can be the target
of an assertion from a non-empty interface. (Guarded by the `MethodlessFuncTypeAssert` behavioral test, which
prints each failure's panic text from `any`, an exported and an unexported interface of the package, `error` and
two nil sources, output-compared vs `go run`, and by `TestFuncTypeAssertForms`.)
<!-- 2026-11-28, P2: at master 4a56f17a3a a Debug linux build of go2cs.slnx read 183 IL2026 and 183 IL2111, all
from func-type assertions in 15 behavioral projects; AtomicValueTypedNilFunc alone read 3 and 3. -->

## An assertion states the array lengths of its type

A Go array's length is part of its type: `v.([4]int)` fails for a `[3]int`. C# spells every `[N]E` as the one
`array<E>`, so the C# type test cannot tell the two apart. The assertion therefore states the lengths, and golib
compares them with the value's:

<!-- source: src/tests/Behavioral/AssertExactType/main.cs.target:37-41 -->
```csharp
    var m = new map<@string, any>{["id"] = array<byte>(16, [1]), ["sum"] = array<byte>(32, [2])};
    var (id, isID) = m["sum"]._<array<byte>>(ᐧ, 16);
    fmt.Println(isID, len(id));
    var (sum, isSum) = m["sum"]._<array<byte>>(ᐧ, 32);
    fmt.Println(isSum, sum[0], len(sum));
```

The list holds every unnamed array on the element chain, outermost first, through slices, pointers, channels and map
values: `v.([2][3]string)` is `v._<array<array<@string>>>(ᐧ, 2, 3)` and `v.([][3]int)` is
`v._<slice<array<nint>>>(ᐧ, 3)`. The lengths of a map's key are a list of their own, `keyDims:`. A named array type
(`type quad [4]int`) has a C# type of its own, so nothing is stated for it. An assertion to an unnamed func type
states the lengths in its signature as text, `s._ᶠ<Func<array<nint>, array<bool>>>(ᐧ, "func([3])([2])")`. An
assertion to a type parameter passes the lengths its [array-dims companion](generic-constraints.md#an-unnamed-array-type-argument-carries-its-length-through-an-array-dims-companion)
carries, `v._<T>(ᐧ, Tᴀ.Dims)`.

The stated lengths do three things:

- They decide the answer. An array answers from its own length. A slice, a map, a pointer or a channel answers from
  the lengths recorded where it was made, and otherwise from its elements. A func value answers from the lengths on its lambda or method.
- They build the zero value. After `a, ok := v.([4]int)` fails, `a` has length 4.
- They are in the panic's text, which is Go's: `interface conversion: interface {} is [3]int, not [4]int`. A length
  the value does not record at the depth asked prints as `[?]`.

An assertion to a type that holds no unnamed array is emitted as before. The new golib overloads are hidden from
IntelliSense, and the single-value form names its source interface wherever the converter can, as `_ᶠ` does.

A struct literal type lifts to one C# type for each spelling, so an assertion between two of them compares the
fields: names, tags, embedding, types and array lengths, in order. `any(struct{ a [3]int }{…})` is not a
`struct{ a [2]int }`.

An array that no site sized, such as what a receive from a closed `chan [3]int` gives, agrees too, and the assertion
returns the zero value of the asserted length.

A value that shows no length agrees with any: see
[Known issues](../KnownIssues.md#some-assertions-to-a-type-that-holds-an-array-ignore-its-length). Type-switch labels
follow the same rule: see [Type Switch Statements](type-switch.md). (Guarded by the `AssertExactType` behavioral
test, output-compared vs `go run`, and by `TestAssertedArrayDims`.)
<!-- 2026-12-21, P5 (claude/p5-assert-exact-types; COORD 20261221T221627Z): the class is P5's of the same day. Before,
the length was dropped in every form and both answers were silent. -->

## A conversion to an interface type LITERAL is wrapped whole under a postfix

A conversion to an interface spelled as a literal, `interface{}(m)` or `interface{ Validate() error }(x)`, renders as
a C# cast. A cast binds more loosely than the postfix after it: `(any)(m)._<T>(ᐧ)` asserts on `m` and casts the
result, which C# cannot deconstruct (CS8130, CS8129) and, in an `else if`, reads as an `object` condition (CS0266).
That is grpc's `interface{}(m).(interface{ Validate() error })`, the generated-validator spelling. So when the
conversion is the operand of a type assertion or a selector, the whole cast is parenthesized, as a conversion to a
NAMED interface already is (`any(c)` renders `((any)c)`):

```go
if v, ok := interface{}(m).(interface{ Validate() error }); ok {
```

<!-- source: src/tests/Behavioral/InterfaceLiteralConversionPostfix/main.cs.target:33 -->
```csharp
    var (v, ok) = ((any)(m))._<checkChain_type>(ᐧ); if (ok) {
```

The operand is marked when the assertion or selector is converted, before the conversion renders, so the rule holds
whatever the operand's rendering: a constant starts with a digit and is wrapped the same, `((any)3.5D)._<float64>()`.
A method call or method value on a non-empty literal takes the same parentheses:

<!-- source: src/tests/Behavioral/InterfaceLiteralConversionPostfix/main.cs.target:69 -->
```csharp
    return ((checkChain_type)(x)).Validate();
```

A send is a postfix too: `(chan<- int)(c) <- 9` sends on the converted channel, and renders
`((channel/*<-*/<nint>)(c)).ᐸꟷ(9)`. A conversion that no postfix follows keeps the bare cast.
<!-- G, 2026-12-15, atlas class #1 (claude/g-atlas-hops). Measured at base 79fc3d21bb: the row's program read 29
     compiler errors (CS8130 x10, CS8129 x6, CS0411 x6, CS0266 x4, CS0030 x2, CS0201 x1), the CS0266 at the else-if
     being grpc's own error (30 of 30 grpc sites take this form, H's count). A census by probe over every postfix
     after every conversion form (named and literal targets under selector, index, slice, call, assert and send)
     found only these three unwrapped. The first reading put the cure in the assertion's receiver; the census moved
     it to the conversion, which every assert arm and the selector share. -->
Guarded by: `InterfaceLiteralConversionPostfix` (grpc's if-else chain, a named and a concrete operand, the assigned
and single-value forms, a selected method, a method value, a constant operand, the empty-interface and func-type
assert arms, and a send on a converted channel; values vs Go).

## A conversion of a pointer parameter or receiver boxes the pointer

Go's `any(p)`, `interface{}(p)` and a named pointer type `PP(p)` convert the POINTER. A pointer parameter or pointer
receiver renders by its bare name as the deref'd value alias (`ref var p = ref Ꮡp.DerefOrNull();`), so each of
these conversions takes the box `Ꮡp` instead, parenthesised or not; a method whose receiver is converted this way
takes its receiver as the box (`this ж<P> Ꮡp`). The empty interface literal boxes exactly as `any(x)` does, a
typed-nil-preserving pointer box and an untyped constant at its default type, where it used to box a copy of the
struct (`(any)(~p)`) and an untyped `7` as an `Int32`:

<!-- source: src/tests/Behavioral/InterfaceConversionOperands/main.cs.target:52-61 -->
```csharp
public static any Self(this ж<P> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n++;
    return (any)(Ꮡp.OrTypedNil());
}

public static any SelfParen(this ж<P> Ꮡp) { return (any)(Ꮡp.OrTypedNil()); }
public static any AnyParen(this ж<P> Ꮡp) { return (any)Ꮡp.OrTypedNil(); }
```

Guarded by `InterfaceConversionOperands` (parameters, receivers, the parenthesised forms, a named pointer type, a
nil pointer kept typed, a later write seen through the interface, and the untyped constants).

---

[← Nil and Zero Values](nil-and-zero-values.md) · [Index](README.md) · [Multi-Assignment and Evaluation Order →](multi-assignment.md)
<!-- {% endraw %} -->
