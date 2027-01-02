# Generic Constraints

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#generic-constraints)
A Go generic constraint becomes a C# `where` clause. Most type-set constraints lift to the matching golib/.NET interface — a `[]T` element constraint to `ISlice<T>`, `[N]E` array-core to `IArray<E>`, `map[K]V` to `IMap<K,V>`, `chan T` to `IChannel<T>` — plus, for operator-bearing type sets, the `System.Numerics` operator interfaces (`IAdditionOperators`, `IComparisonOperators`, …) so the body's `+`/`<`/`==` on the type parameter compile. The Go built-in `comparable` emits no C# constraint at all (see [The `comparable` constraint](#the-comparable-constraint)).
<!-- src/tests/Behavioral/ReverseSortNaNOrder/ReverseSortNaNOrder.cs.target:58 `internal static bool eq<T>(T a, T b) {`
(Go: `func eq[T comparable](a, b T) bool`). history: comparable once mapped to golib's CRTP comparable<T>. -->

## An array-core constraint `~[N]E` lifts to `IArray<E>`

A type-set constraint whose core is an ARRAY — `func polyAdd[T ~[256]fieldElement](a, b T) T` (ML-KEM's
`ringElement`/`nttElement` in `crypto/internal/fips140/mlkem` share the core `[256]fieldElement`) — must
map to `where T : IArray<E>`, NOT to the operator interfaces the general type-set path would produce. An
array is a *comparable* type in Go, so the operator-set resolver would lift `IEqualityOperators<T, T,
bool>`; the named-array generated wrapper (which the converter emits for `ringElement` etc.) does not
implement that interface, so every instantiation would fail CS0315, and the interface exposes no array
surface, so the body's `t[i]` (CS0021), `for i := range t` (CS8130 on the index deconstruction), and
`for _, x := range t` (CS1579/CS8183) would have nothing to bind against. `getArrayConstraintElem` (in
`constraintOperations.go`, a branch of `getGenericDefinition`) detects a single-array-core type set,
extracts the element type, and emits `where T : /* ~[N]E */ IArray<E>, new()`. The array wrapper already
declares `IArray<E>, ISupportMake<wrapper>` (the go2cs-gen `Array` inherited-type template), whose
`ref E this[nint]` indexer and `(index, value)` enumeration (`IArray<E>.GetEnumerator`) supply exactly the indexing/ranging
surface the body needs, and the `new()` (appended by the same path) covers `var f T`/`T{}` construction.
<!-- history: at the fix (Go 1.23/1.24 corpus) this greened crypto/internal/mlkem768, and the reconvert A/B changed only
mlkem768.cs's four constraint lines; census 254 -> 255. In Go 1.26.10 the package is crypto/internal/fips140/mlkem:
src/core/crypto/internal/fips140/mlkem/field.cs:134 `IArray<fieldElement>, new()`. --> (Guarded by
`GenericArrayConstraint` — two array-wrapper types over a shared
`~[4]fieldElement` core through a generic function that indexes, index-ranges, value-ranges, and
constructs the type parameter, values vs Go.)

### Slicing a type-parameter array shares its storage

`a[1:]`, `a[lo:hi]` and `a[0:1:2]` over a value of such a type parameter emit `a[1..]`, `a.slice(lo, hi)` and
`a.slice(0, 1, 2)`, the forms a concrete array takes. `IArray<E>` declares all four slicing members (the `Range`
indexer and `slice(low)`, `slice(low, high)`, `slice(low, high, max)`) as default members. `array<E>`, `slice<E>` and
every generated named-array wrapper implement them with their own public members, so the slice shares the
argument's storage and a write through it reaches the array, as in Go. The parameter itself is the function's own
copy (`a = a.ΔCopy();` at entry, when the body slices it or takes an element's address), so the caller's array
does not change.
<!-- src/tests/Behavioral/TypeParamArraySlice/main.cs.target:14 `a = a.ΔCopy();`, :16 `var s = a[1..];`, :62
`var s = a.slice(lo, hi);`. history (P5, 2026-12-02, COORD 20261202T024844Z, P2's find at 021158Z): before the
default members the Range indexer did not compile (CS1503), and `a.slice(...)` bound
SliceExtensions.slice(this IEnumerable<T>), which slices a COPY, so a write through the slice was lost. -->
(Guarded by `TypeParamArraySlice`: seven slicing forms over `~[2]int` and `~[3]int`, named and unnamed type
arguments, values vs Go.)

### Slices beside arrays of one element type lift to `IArray<E>` too

`[T []int | [4]int]` emits `where T : /* []int | [4]int */ IArray<nint>, new()`: golib's `ISlice<E>` is an `IArray<E>`, so
a slice and an array both satisfy it, and it has what Go allows the body: an index, `len`, `cap` and an element's address.
Go refuses `range` and slicing over such a set. The body treats the value as an array, so `x = x.ΔCopy();` at entry keeps
the caller's array as it was; for a slice `ΔCopy` copies the header, and a store reaches the caller's elements, as in Go.
`arrayTermsElem` (`constraintOperations.go`) decides it, for the clause and for `arrayCore` alike. (Guarded by
`TypeParamSliceOrArray`.)
<!-- history: such a set emitted no constraint, and the body's index did not compile (CS0021): Go's
test/typeparam/index2.go. -->

### The address of an element of a type-parameter array

`p := &d[1]` with `d T` and `type digest interface{ [4]byte | [8]byte }` as the constraint of `T` takes the
element's address through the box of the array that holds it, as a concrete array's does:

<!-- source: src/tests/Behavioral/TypeParamArrayLengths/main.cs.target:31-36 -->
```csharp
internal static (T, byte) local<T>(T dʗp)
    where T : /* digest */ IArray<byte>, new()
{
    ref var d = ref heap(dʗp.ΔCopy(), out var Ꮡd);

    var p = Ꮡd.at<byte>(1);
```

`arrayCore` (`constraintOperations.go`) decides that the value is an array. It takes any number of lengths: Go gives such
a type parameter no core type, but its value is an array whichever length the type argument has. `Ꮡ(d[1])` would box a
copy of the element.
(Guarded by `TypeParamArrayLengths`: a
local, a field, a pointer to the caller's array, a captured parameter, a slice of arrays and field chains, values vs Go.)

### The address of an element of a type-parameter slice

`p := &s[2]` with `[S ~[]E]` names the element in the slice's own storage, as a plain slice's does, by `Ꮡ(s, 2)`:

<!-- source: src/tests/Behavioral/TypeParamSliceElementAddress/main.cs.target:17-22 -->
```csharp
internal static void elem<S, E>(S s, E v)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var p = Ꮡ(s, 2);
    assign(p, v);
}
```

A field below the element (`&s[1].Y`), a method value or deferred call on it (`s[1].Inc`), and an element or slice of an
array inside it (`&s[1][2]`, `s[1][:2]`) start from the same address. The underlying type of a type parameter is its
constraint and not a slice, so every place that asks for a slice asks `isTypeParamSlice` (`convUnaryExpr.go`) too.
`Ꮡ(s[2])` would box a copy of the element: writes through the pointer were lost without a message.
(Guarded by `TypeParamSliceElementAddress`, values vs Go.)<!-- 2026-12-24: std with its tests has no such address (0 of 17,861 uses over an index). -->

### The values of an `append` to a type-parameter slice take the element's type

`append(s, v)` with `[S ~[]Shower]` converts each value as an `append` to a plain `[]Shower` does. A value of another type
than the element's takes a cast, and a pointer or a constant what it takes for an interface anywhere else:

<!-- source: src/tests/Behavioral/TypeParamSliceAppend/main.cs.target:87-94 -->
```csharp
internal static S shows<S>(S s, Val v, ж<Ptr> p)
    where S : /* ~[]go2cs/TypeParamSliceAppend.Shower */ ISlice<Shower>, ISupportMake<S>, ISliceWrap<S, Shower>, new()
{
    s = append(s, (Shower)(v));
    s = append(s, (Shower)(new PtrжShower(p)), (Shower)(v));
    s = append(s, (Shower)(new PtrжShower(Ꮡ(new Ptr(9)))), (Shower)(new Val(8)));
    return append(s, (Shower)(default));
}
```

C# learns nothing about the element from `S`: golib's `append` infers it from the values alone, so without the casts the
result is a slice of the first value's type. `convCallExpr.go` reads the element from the parameter's core slice
(`typeParamSliceCore`), casts every constant to a number or string element, and leaves the rest to `castAppendValues`,
which treats the parameter as it treats a defined slice type.
(Guarded by `TypeParamSliceAppend`: constants, variables, pointers, funcs, nil, defined element types, values vs Go.)

## A type set of COMPOSITE terms lifts nothing — the union survives only as a comment

The array-core entry above is one SHAPE of a wider rule; `runtime/pprof`'s
`testProfileRecordNullPadding[T runtime.StackRecord | runtime.MemProfileRecord |
runtime.BlockProfileRecord]` shows the rest — a union whose terms are all plain structs (five call
sites, each `error CS0315` without the rule).

The root is what `IEqualityOperators<T, T, bool>` MEANS on each side. Go's `==` works on any comparable
type, so listing `Struct`, `Array`, `Pointer` and `Channel` in the operator-set resolver's
`comparableOperatorTypes` would lift that interface for them. But a C# `where` clause is a claim about
the type ARGUMENT implementing a BCL interface, not about an operator being available, and nothing on
the Go side of the corpus implements it: a converted struct, `array<T>`, `ж<T>` and `channel<T>` all
compare through `Equals`/`AreEqual`. Such a lifted clause would be unsatisfiable by construction, and
the diagnostic would name the concrete struct rather than the constraint that could not admit it.

Two rules, both in `constraintOperations.go`. The composite kinds are not in `comparableOperatorTypes`,
so the rule is stated once where the operator sets are defined instead of per constraint shape (the
array-core branch's `suppressLiftedConstraints` applies the same rule to one shape; a union of *named
array types* takes no such branch). With no operator lift and no interface to name,
`getGenericDefinition`'s generic tail would emit the Go union text VERBATIM as a C# constraint list —
`where T : runtime.StackRecord | runtime.MemProfileRecord | …`, `error CS1003`, a syntax error rather
than a type error. So `constraintTypeSetIsInexpressible` closes it, asked LAST after every shape with a
real emission has been tried: a non-empty type set whose
operator set is empty emits the union as a breadcrumb comment plus the one constraint C# can still
express —

<!-- source: src/core/runtime/pprof/pprof_test.cs:3571-3572 -->
```csharp
internal static void testProfileRecordNullPadding<T>(ж<testing.T> t, @string name, Func<slice<T>, (nint, bool)> fn)
    where T : /* runtime.StackRecord | runtime.MemProfileRecord | runtime.BlockProfileRecord */ new()
```

— the same answer, for the same reason, the built-in [`comparable`](#the-comparable-constraint) arm
reaches: Go's own checker validated every instantiation before conversion, so the C# clause has nothing
left to enforce. `new()` is kept (unlike that arm) because a composite type set admits no pointer type
argument. A composite type set is a subset of no other operator set, so a lift for it would be the
comparable operators ALONE, with no arithmetic siblings.<!-- census at the fix: the corpus footprint was a single
line, the only converter-emitted IEqualityOperators clause not on a numeric or ordered union. --> (Guarded by
`Constraints` — a struct-only `recordA | recordB | recordC` union through a generic function instantiated
at each term; without the rule it reproduces CS0315 at all three sites.)

The breadcrumb is spelled as Go writes the constraint: a foreign term by its package NAME
(`runtime.StackRecord`) and a term of the constraint's own package bare, never by import path
(`crypto/x509.parsedURI`). A NAMED methodless union carries its union beside its name, so the reader
sees the type set at the declaration and the elided-constraint ratchet (repoguard) can tell it from a
lost constraint:

<!-- source: src/tests/Behavioral/Constraints/Constraints.cs:90-91 -->
```csharp
internal static T firstOf<T>(slice<T> p)
    where T : /* RecordUnion = recordA | recordB | recordC */ new()
```

(`constraintUnionText`, guarded by `TestNamedUnionConstraintBreadcrumbCarriesItsUnion` and the
`Constraints` golden.)<!-- history: with the bare name the ratchet gated internal/trace/event.cs's two EventDetails
clauses; with the import-path form it gated crypto/x509/constraints.cs. -->

A constraint with ONE struct term, `[T ~struct{ X, Y int }]`, is the smallest such type set and takes the same clause.
Go allows no field access through the parameter, so nothing in the body asks the constraint for more. A conversion
between `T` and a struct type, named or not, is golib's `structcast` (*A struct conversion with a generic side calls golib's
structcast* in [struct-types.md](struct-types.md)), and so is a value that Go assigns to or from the unnamed type with no
conversion written. The result shares an array with the operand, so a struct that may hold one is copied there. A literal
`T{X: 5}` is the literal of the constraint's own struct type and its conversion:

<!-- source: src/tests/Behavioral/StructTypeParameterForms/main.cs.target:41 -->
```csharp
{ return builtin.structcast<farther_type, T>(new farther_type(X: 5)); }
```

<!-- source: src/tests/Behavioral/StructTypeParameterForms/main.cs.target:71 -->
```csharp
    return builtin.structcast<cells, T>(v).ΔCopy();
```

`v == struct{ X, Y int }{1, 2}` moves the unnamed operand to `T` in the same way, since golib compares two C# types as unequal.
(Guarded by `StructTypeSetConstraint`, `StructTypeParamConversion` and `StructTypeParameterForms`.)

A conversion between two generic structs, `other[E](x)`, hands over a copy where `x` is a variable, since `E` can be an array:
`builtin.structcast<hold<E>, other<E>>(x).ΔClone()` in a `return`. A type defined over a generic struct, `type Over[T any] A[T]`,
takes the stamp `[GoValueClone("Value")]` where its base takes one, so `return *o` and `Over[T](*a)` copy as well. (Guarded by
`GenericDefinedStructCopy`.)

## A type set holding `bool` lifts no equality constraint

The same rule covers `bool`. `System.Boolean` implements no `IEqualityOperators<T, T, bool>`, and neither does the
struct the converter emits for a defined bool type, so a type set holding `bool` lifted a clause that no `bool` argument
satisfies: `error CS0315` at every call, as at otel's `attribute/internal` `sliceElem`
(`bool | int64 | float64 | string`). `Bool` is therefore not in `comparableOperatorTypes` either. Such a set lifts no
operator interface, and equality on the parameter routes through `AreEqual`, which it already did:

<!-- source: src/tests/Behavioral/UnionBoolConstraint/UnionBoolConstraint.cs.target:33-35 -->
```csharp
public static bool Eq<T>(T a, T b)
    where T : /* sliceElem = bool | int64 | float64 | string */ new()
{ return AreEqual(a, b); }
```

A set without `bool` keeps every operator it had (`int64 | float64` still lifts the arithmetic, equality and ordering
interfaces).
(Guarded by `UnionBoolConstraint`: otel's `sliceElem` and `SliceValue`, `==` and `!=` over unions holding `bool`,
`~bool` alone and a defined bool type, values vs Go.)<!-- 2026-12-01 (R, H's wall 8, COORD 235827Z): census in the
seat's RED/CURE messages; std 0 sites on five targets, otel 1.44.0 four type parameters and one interface. -->

A parameter whose set is bool alone also takes constants, conditions, logical operators and conversions. A bool that Go types
as the parameter goes through golib's `BoolToType<T>`, and a value of it that C# needs as a bool through `TypeToBool`:

```go
func other[T ~bool](a T) T {
	if !a { return true }
	return a == false
}
```

<!-- illustration: the emission of the Go function above -->
```csharp
if (!builtin.TypeToBool(a)) {
    return builtin.BoolToType<T>(true);
}
return builtin.BoolToType<T>(AreEqual(a, builtin.BoolToType<T>(false)));
```

(See `boolTypeParam.go`; guarded by `BoolTypeParam`.)

## A single-term pointer constraint `[P *T]` erases the parameter to `ж<T>`

A type parameter constrained to a single, non-tilde pointer term — go/types' flat-copy helper
`func clone[P *T, T any](p P) P { c := *p; return &c }` (predicates.go) — cannot be modeled as a C#
type parameter: no C# constraint fixes a parameter to a *specific constructed type*, and `ж<T>`
implements no interface through which `*p`/`&c` could be expressed generically. The operator-lift
fallback would emit `where P : /* *T */ IEqualityOperators<P, P, bool>, new()` with the deref dropped
(`c = p` — CS0029 P→T) and the box mismatched (`return Ꮡc` — CS0029 ж<T>→P), and the call site's
synthesized `clone<ж<ΔSignature>, ΔSignature>(asig)` would fail CS0311 (ж<> implements no
IEqualityOperators).

The Go spec makes the faithful lowering an *identity*, not an approximation: a non-tilde term's type
set is a **singleton**, so `P`'s only permissible type argument is `*T` itself. The converter therefore
**erases** such a parameter (`pointerCoreConstraint` in `constraintOperations.go`): it leaves the
emitted `<…>` list and `where` clauses (a breadcrumb comment preserves the Go constraint), renders as
`ж<T>` everywhere it appears (a `getAliasQualifiedTypeName` arm beside the `*types.Pointer` arm), and the parameter
classification treats a `p P` exactly like a `p *T` (`paramPointerType` — deref alias, `Ꮡ` box naming),
so the entire existing pointer machinery applies unchanged:

<!-- source: src/core/go/types/predicates.cs:612-619 -->
```csharp
internal static ж<T> clone<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}
```

Call sites drop the erased position from any synthesized explicit type-argument list
(`renderedTypeArgs`, applied at convCallExpr's two synthesis blocks and convSelectorExpr's
method-group form): `clone(asig)` emits `clone<ΔSignature>(asig)`, and a callee whose remaining
parameters make C# inference sufficient stays bare (`setThrough(Ꮡn, 55)`). An EXPLICITLY written Go
instantiation equally drops erased positions — full (`setThrough[*int, int](…)` →
`setThrough<nint>(…)`), partial (`clone[*thing](…)` → bare `clone(…)`, the rest inferring), and the
function-VALUE form (`fv := clone[*thing, thing]` → `var fv = clone<thing>;`) — via
`explicitTypeArgsAfterErasure` in convIndexExpr/convIndexListExpr. A C# consumer calls the emitted
method naturally — `T` sits in a real parameter position, so inference works without spelling the
phantom `P`.

The pointer classification flips at every use shape, not just the deref/address pair: returning the
parameter WHOLE yields its box (`return a` → `return Ꮡa;`), passing it onward to another erased
callee — including self-recursion — supplies the box (`cloneChain<T>(clone<T>(Ꮡp), …)`; the
interface-shaped argument arm carves out erased params exactly like instantiated pointers), copying
it into a local is a Go pointer copy (`q := p` → `var q = Ꮡp;`, writes through `q` land in the
caller's referent), and a nil comparison takes the box form over the nil-deferring entry alias
(`if p == nil` → `ref var p = ref Ꮡp.DerefOrNull(); … if (Ꮡp == nil)` — a nil argument reaches the
guard instead of throwing at entry, e.g. `orZero[*int, int](nil)`). The NAMED constraint-interface
spellings — `[P PtrOf[T]]` and the embedded `[P interface{ PtrOf[T] }]`, where
`type PtrOf[T any] interface{ *T }` — resolve to the identical singleton type set and erase
identically. The constraint interface's own DECLARATION follows the existing constraint-interface
convention (`partial interface PtrOf<T> { /* Type constraints: *T */ }`): a pointer term is
a type-set term, not an embeddable interface (an interface inheriting `ж<T>` is CS0527), and a GENERIC
constraint interface carries its own `<T>` list, so the
arity-0 `<ΔT>` marker list and its generated operator machinery are both suppressed for it.
A slice, a map, a channel, a func, an array or a struct type that stands alone in a constraint (`interface{ []byte }`, with no
tilde and no union) follows the same convention (guarded by `TypeLiteralConstraint` and `TypeParamArrayConstraint`, red at their
bases with CS0527).

**An erased parameter crossing into an interface is the pointer.** Go's interface holds the `*T`, so
at a REAL empty-interface boundary a `P` value takes the `*T` treatment: the box crosses under the
pointer's typed-nil mark (`p.OrTypedNil()`), not the type-parameter arm (`OrTypedNilOf`), and with no
use of the value alias left the parameter takes its Go name. That holds for an argument (variadic
`...any` and `append([]any{…}, p)` included), a return, an assignment or `var`, a conversion `any(p)`,
a comparison with an interface, a slice element, a struct field, a map key or value, and a channel
send. A TYPE-PARAMETER slot is not an interface, though go/types answers `IsInterface` for it: an
assignment to a `P` variable, `append` into a `[]P` and an argument to `func f[U any](u U)` take
the pointer itself, the box with no mark, as a `*T` value does there. A LOCAL of type `P` (`q := p`)
holds the box already, so it renders as itself, never `Ꮡq`:

<!-- source: src/tests/Behavioral/PointerCoreConstraints/main.go:91 -->
```go
func anyType[T any, P interface{ *T }](p P) string      { return typeOf(p) }
```
<!-- source: src/tests/Behavioral/PointerCoreConstraints/main.cs.target:117-119 -->
```csharp
internal static @string anyType<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf(p.OrTypedNil()); }
```
<!-- source: src/tests/Behavioral/PointerCoreConstraints/main.cs.target:191-196 -->
```csharp
internal static @string viaLocalCopy<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = p;
    return typeOf(q.OrTypedNil()) + " "u8 + typeOf(idP<T>(q).OrTypedNil());
}
```
**Why.** The boundary sites asked whether the value's Go type was a `*types.Pointer`, and an erased
`P` is a type parameter, so it took the type-parameter arm over the deref-aliased VALUE: the interface
held the struct (`%T` read `main.ev` where Go reads `*main.ev`, an assertion back to the pointer
failed, `fmt.Sprint` printed `{1}` where Go calls the pointer's `String`), and the alias the render
forced dereferenced a nil `P` at entry. Each site now asks `paramPointerType`, which already answered
for the deref alias and box naming. A plain `*T` parameter converted, `any(p)`, had the same fault
in loud form: its operand rendered the value alias under the pointer mark (CS0411); the conversion
now renders the box as an interface argument does. A method-carrying pointer constraint
(`interface{ *T; fmt.Stringer }`) is not erased (GO2CS2005), so no non-empty interface is reached.
(Guarded by `PointerCoreConstraints`, every site above and a nil `P`, and by
`TestErasedPointerCoreIntoInterfaceIsTheBox`.)<!-- G, 2026-12-03, fable-reviewer's FOUND 2 on the IIFE seat
(a4d8298ae5..2d0be40dbe). At a01a3c2624 the row's pin failed all 19 arms; the row failed CS0103 (an erased local
passed to an erased parameter, `idP<T>(Ꮡq)`) and CS0411 (`any(p)`); without those two arms it compiled and printed
`main.ev main.ev false {1}` where Go prints `*main.ev *main.ev true ev1`, then panicked on the nil P. Census over
go1.26.11 std, five targets plus the windows tests: one erased declaration (go/types clone), no site into an
interface. -->

**An erased parameter written as a type is the pointer type.** A `P` spelled in the source, as a type argument of a
generic type or function (`intSlot[P]{p: p}`, `identity[P](p)`) or as a container's element, key or value type,
renders as `ж<T>`, since the C# parameter list has no `P` left to name. A field of that type is the pointer, so
`*s.p` reads `s.p.Value`; and a `P` value going into a struct field, slice, array, map key, map value, map index or
channel of `P` or of `*T` is the box, as a plain `*T` parameter's is. That holds on every path a literal has: a keyed
element (`[...]P{1: p}` emits `{[1] = Ꮡp}`), the inner literal of a nested elided one (`{p}` inside a `[][]P`
literal emits `[[Ꮡp]]`), and an anonymous struct or a local struct, slice, array or map type over `P`, whose lifted
declaration binds what the pointer type names and not `P` (`struct{ p P }` under `[P *cell]` lifts as a non-generic
`anonStruct_st`, under `[P *T, T any]` as `localPair_st<T>`; `type ps []P` under `[P *cell]` is `/*[]ж<cell>*/`):

<!-- source: src/tests/Behavioral/PointerCoreConstraints/erasedtypeargs.go:26-30 -->
```go
func viaIntSlot[P *int](p P) int {
	s := intSlot[P]{p: p}
	*s.p += 1
	return *s.p
}
```
<!-- source: src/tests/Behavioral/PointerCoreConstraints/erasedtypeargs.cs.target:43-51 -->
```csharp
internal static nint viaIntSlot(ж<nint> Ꮡp)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var s = new intSlot<ж<nint>>(p: Ꮡp);
    s.p.Value += 1;
    return s.p.Value;
}
```
**Why.** The type-driven renderers erase `P` (`getAliasQualifiedTypeName`), but a type written in the source is an
identifier, and `convIdent` rendered it by name (CS0246). The value sites asked whether a type was a
`*types.Pointer`, which an erased `P` is not, so they passed the deref alias where the box belongs, and the
dereference of a `P` field took the pointer-type spelling `ж<s.p>`. They now ask `paramPointerType` and
`typeIsErasedPointerCore`. Three literal paths asked the same question separately and are now answered the same way:
the keyed element arm of `convKeyValueExpr` handled a map's value but not an array's or slice's, so a keyed element
of a plain `*T` parameter (`[]*T{2: p}`) passed the deref alias as well (CS0029); the elided inner literal's
`elidedPointerElemContext` asked only for a `*types.Pointer` (CS0029); and the lifted type's parameter list
(`localTypeUsedTypeParams`) listed `P`, which the C# parameter list does not have (CS0246). (Guarded by
`PointerCoreConstraints`, every form above, values vs Go, and by `TestErasedTypeParamIsThePointerTypeWhereWritten`
and `TestErasedTypeParamGoesIntoACompositeLiteralAsTheBox`.)<!-- P1, 2026-12-17, the reviewer's three loud
siblings on the NOTE 6 seat (c62dc1ce29): keyed elements, nested elided literals, an anonymous struct. All three
failed the build by name at that tip; the keyed form failed for a plain *T parameter at that tip too. -->

**The address of an erased parameter is the address of the parameter variable**, as it is for a plain `*T`
parameter: the parameter is renamed `pʗp`, a heap local `p` holds it, and `&p` is that local's box `Ꮡp`, so a
write through `**q` reaches the value `p` points to and `*q = other` re-points `p` itself. A local named pointer type
over `P` (`type pp *P`, then `pp(&p)`) wraps the same box:

<!-- source: src/tests/Behavioral/PointerCoreConstraints/foldlocals.go:26-30 -->
```go
func addrErased[P *cell](p P) int {
	q := &p
	(**q).v = 3
	return (*p).v
}
```
<!-- source: src/tests/Behavioral/PointerCoreConstraints/foldlocals.cs.target:29-37 -->
```csharp
internal static nint addrErased(ж<cell> pʗp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref heap(pʗp, out var Ꮡp);

    var q = Ꮡp;
    ((q.ValueSlot).Value).v = 3;
    return (p.Value).v;
}
```
(Guarded by `PointerCoreConstraints`, the address, re-point, pass-on and named pointer arms, values vs Go, and by
`TestErasedAndLocalShapesBindAsTheirOuterForms`.)<!-- 2026-12-17, P1 pair A fold (the reviewer's NOTE5 on
1a2ef8c37c): addressTakenPointerParams asked for a *types.Pointer, which an erased P is not, so the parameter kept
the dereferenced-local form and the address declared `p` a second time (the converter test counts two `var p =`
declarations at the base). The refusal walk (GO2CS2022) was not involved: a pointer type over an erased P is a
pointer over its pointer type, which a class can name. -->

Erasure is deliberately gated to the identity case: **function** type parameters whose constraint
type-set is a single non-tilde pointer term. The other pointer sets are not erased — an approximate
`~*T` admits *named* pointer types, which emit as `/*ж<E>*/` structs over the box (not identity with
`ж<E>`); pointer unions have no single identity; and erasing a generic *named type's* parameter would
change its emitted arity at every use. One of those whose terms share a core type takes golib's
`ICorePointer` (next section); any other warns instead of silently mis-emitting. None occurred in the standard library
at the census, where go/types' `clone` was the only compiled occurrence of the pattern.<!-- exhaustive GOROOT
census at the fix; the full study is DESIGN-pointer-core-typeparam.md on the fix branch. go/types' clone is still
GOROOT/src/go/types/predicates.go:566 `func clone[P *T, T any](p P) P {` in Go 1.26.10. --> (Guarded by
`PointerCoreConstraints` — clone/read/write/round-trip through `[P *T]` and the swapped-order
`[T any, P *T]`, flat-copy independence verified, values vs Go.)

An element beside the pointer term that adds no term of its own, `any`, `comparable` or a methodless interface with
no terms such as `type Cmp interface{ comparable }`, leaves the type set as it is. `[T interface{ *int; any }]` is
erased as `[T *int]` is, so the function's C# generic parameter list loses `T` as it does for `[T *int]`, and a call
passes no type argument for it. `[T interface{ ~*node; any }]` and a generic type's `[P interface{ *node; Cmp }]`
take `ICorePointer` as `[T ~*node]` and `[P *node]` do. The pair `[T any, P interface{ *T; comparable }]`, the common
spelling, is erased as `[T any, P *T]` is. Beside methods, `any` still adds nothing (`interface{ *T; any; Set(int) }`
converts as `interface{ *T; Set(int) }` does), but `comparable` does not: `interface{ *T; comparable; Set(int) }` is
refused with `GO2CS2005`. (Guarded by `TypeParamPointerCoreConv`: an exact term beside `any` dereferenced and written,
an approximate one converted and dereferenced, a generic type's exact and approximate terms beside `Cmp`, and the pair
on a function and on a generic type, values vs Go; and by `TestPointerTermBesideNoTermElementConverts`.)<!--
2026-12-16 (P1, COORD 061733Z, from P3's NOTE on the nil compare seat's fold 2): erasure required one embedded
element and the core walk failed on the sibling, so the row's five arms
failed CS1061 x2, CS0030 x2, CS0119 x2, CS1929 x2 and CS0118 x2 at the union of the two pointer seats. Census with
tests: 0 type parameters whose constraint holds a pointer term beside an element that adds no term in std on
windows (969 packages), linux (972) and darwin (970), and 0 in atlas ranks 1-25 on linux and windows (50 loads).
P3's read 91 of the seat (COORD 153624Z): the pair arm, the unit arm and the clause on comparable beside methods
(P3 probe NT2) were folded on the next branch. -->

### A pointer type set that is not erased compares with `nil` through golib's nil check

A type parameter whose type set is all pointers but is not erased, an approximate `[T ~*int]`, a union such as
`[T ~*int | ~*string]` or `[T *A | *B]`, or a generic type's `[P ~*int]`, is a C# `T` that is unconstrained, or
constrained to `ICorePointer` (next section) when its terms share one core type. C# binds no `==` on it either way, so `p == nil` cannot be the `p == default` a concrete pointer uses (CS8761). The comparison asks golib's
one nilness rule instead, which answers a `ж<T>` box and a defined pointer type such as `type IntPtr *int` alike:

<!-- source: src/tests/Behavioral/TypeParamPointerCoreNil/main.go:17-19 -->
```go
func isNil[T ~*int](p T) bool { return p == nil }

func notNil[T ~*int](p T) bool { return nil != p }
```

<!-- source: src/tests/Behavioral/TypeParamPointerCoreNil/main.cs.target:15-21 -->
```csharp
internal static bool isNil<T>(T p)
    where T : /* ~*int */ ICorePointer<T, nint>
{ return GoReflect.IsNilGoValue(p); }

internal static bool notNil<T>(T p)
    where T : /* ~*int */ ICorePointer<T, nint>
{ return !GoReflect.IsNilGoValue(p); }
```

`return nil` and `var z T = nil` are `default`, which is nil for every such type argument: a null `ж<T>` box, or a
defined pointer type's struct holding no box, and a `case nil:` in
a switch on the parameter takes the same check. A `comparable` embedded beside the pointer terms
(`interface{ ~*int; comparable }`), directly or through a named interface, leaves the type set as it is and takes the
same check, as does `any` beside them, and so does a parenthesized `(nil)`. (Guarded by `TypeParamPointerCoreNil`: both operand orders,
nil assigned and compared, an approximate union, a `case nil` switch, a generic type's field, `*int` and `IntPtr`
type arguments, a nil read out of a slice, an embedded `comparable`, one through a named interface, `any` and a parenthesized nil, values vs Go.)

A type set that mixes the kinds that have a nil, such as `[T ~*int | ~[]int]`, has no core type and takes the same check
(`typeParamMixesNilableKinds`). A `case nil:` asks what `p == nil` asks (`typeParamNilCheck`), for a slice, a map and a
channel set too: `AreEqual`, which compares every other label, takes an empty slice for a nil one.

<!-- source: src/tests/Behavioral/TypeParamNilKinds/main.cs.target:22 -->
```csharp
internal static bool isNil<T>(T p) { return GoReflect.IsNilGoValue(p); }
```

<!-- source: src/tests/Behavioral/TypeParamNilKinds/main.cs.target:105-113 -->
```csharp
internal static @string sl<S>(S p)
    where S : /* ~[]int */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    switch (p) {
    case var ᴛ when ᴛ.IsNil: {
        return "nil";
    }}

    return "value";
```

(Guarded by `TypeParamNilKinds`, output-compared against `go run`.)<!-- 2026-12-15 (P1, COORD 213214Z): the exact pointer
union came first (typeParamPointerTerms, PointerUnionNilCompare); the approximate set fell through to
`p == default`, CS8761 x6 on the row at 2fee9c02ae. Census with tests: 0 such comparisons in std on windows, linux
and darwin, and 0 in atlas ranks 1-25 on linux and windows. 2026-12-16 (P1, COORD 002727Z, from P3's NIT1 on
246f87f62a): the embedded comparable (the pointer-terms walk rejected it) and the parenthesized nil (the nil test read
the raw operand) both emitted `p == default`; folded with a row arm each, red first. The mixed set is disclosed, and
its fix belongs with the ICorePointer family. 2026-12-16 (P1, COORD 032755Z, from P3's
close-check NIT1): comparable through a named interface and `any` beside the term still emitted `p == default`; the
walk now skips any embedded element that adds no term, with a row arm each, red first. At the union with the
ICorePointer seat the single-core sets of this row take that constraint; the nil check is unchanged. -->

### A pointer type set with one core type converts through `ICorePointer`

A type parameter whose type set is all pointers with one core type but is not erased, an approximate `[T ~*node]`, a
union over one pointer such as `[T *node | NodePtr]` with `type NodePtr *node`, or a generic type's `[P *node]`, takes
either the box `ж<node>` or a named pointer type as its argument. Go converts it to and from `*node` and dereferences
it, and C# casts neither way between a type parameter and a class (CS0030). The parameter is constrained to golib's
`ICorePointer<T, node>`, which the box and every named pointer struct implement, and the conversions are its members:

<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/main.go:11-14 -->
```go
func value[T ~*node](p T) int { return (*node)(p).v }

// Conversion from the core pointer type to the type parameter.
func wrap[T ~*node](q *node) T { return T(q) }
```

<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/main.cs.target:14-20 -->
```csharp
internal static nint value<T>(T p)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return (p?.Box).v; }

internal static T wrap<T>(ж<node> q)
    where T : /* ~*go2cs/TypeParamPointerCoreConv.node */ ICorePointer<T, node>
{ return T.FromBox(q); }
```

`Box` is the box the pointer holds, read with `?.` because `T` may be the box `ж<node>`, whose zero value is a C#
null (a named pointer's zero value is a struct whose `Box` is null); `FromBox` is a static
factory, the identity for `ж<node>` and the constructor for a named pointer. A conversion to a named pointer is
`new NodePtr(p?.Box)`, one between two such parameters `U.FromBox(p?.Box)`, and `*p` reads the interface's `Value`. A
`*node` assigned to a `T`, used to initialize one or returned as one is `T.FromBox(q)` as well. The
constraint carries no `new()`, which the abstract `ж<node>` cannot meet. An ERASED `[T *node]` converted to `*node` is
the parameter's box itself, `(p).v`. (Guarded by `TypeParamPointerCoreConv`: both directions, a named pointer
on either side, two parameters, a dereference read and written, an exact union, a generic type's field at its zero
value, a `*node` assigned, initialized and returned as `T`, and the erased case, values vs Go.)<!-- 2026-12-16 (P1, COORD 221622Z, design ruled 234420Z): at 2fee9c02ae the
row failed CS0030 x10 and CS1061 x5; the erased conversion fell past isTypeConversion and cast the dereferenced alias.
Census with tests: no conversion or dereference of a non-erased pointer type parameter in std on windows, linux and
darwin, and none in atlas ranks 1-25 on linux and windows; std's one erased site is go/types clone. A constraint
that carries methods beside the pointer term is still refused (GO2CS2005). COORD 032755Z put the assignment arm in
this seat: at the prior tip the field set, the initialized var and the return failed CS0029 x3. -->

The same box serves every other place such a parameter meets its pointer. An address taken through the dereference
names the pointee rather than a copy of it, and a dereference of a field of the parameter's type reads and writes the
interface's `Value`:

<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/main.go:80-93 -->
```go
func addrField[P ~*deep](p P) *int { return &(*p).v }

func addrSelf[P ~*deep](p P) *deep { return &*p }

func addrNested[P ~*deep](p P) *int { return &(*p).in.v }

func addrExact[P *deep](p P) *int { return &(*p).v }

// A dereference of a field whose type is the parameter, read and written.
type derefHolder[P ~*deep] struct{ p P }

func (h derefHolder[P]) read() int { return (*h.p).v }

func (h derefHolder[P]) write(d deep) { *h.p = d }
```

<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/main.cs.target:114-142 -->
```csharp
internal static ж<nint> addrField<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p?.Box).Ꮡv; }

internal static ж<deep> addrSelf<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p?.Box).nilcheck(); }

internal static ж<nint> addrNested<P>(P p)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (p?.Box).Ꮡin.Ꮡv; }

internal static ж<nint> addrExact(ж<deep> p)
    /* where P : *deep (erased: P renders as ж<deep>) */
{ return p.Ꮡv; }

partial struct derefHolder<P>
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{
    internal P p;
}

internal static nint read⁔<P>(/*this*/ derefHolder<P> h)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ return (h.p.Value).v; }

internal static void write⁔<P>(/*this*/ derefHolder<P> h, deep d)
    where P : /* ~*go2cs/TypeParamPointerCoreConv.deep */ ICorePointer<P, deep>
{ h.p.Value = d; }
```

`&*p` checks the box for nil, so it panics on a nil `p` as Go does; the erased `[P *deep]` takes the plain pointer
parameter's form. A `*deep` passed as a `P` argument, listed in a `[]P` or a positional `derefHolder[P]{q}`, or
appended to a `[]P` is `P.FromBox(q)`. A `P` declared, assigned, returned or passed where `*deep` is expected, which
Go allows because `*deep` is unnamed, is `(p?.Box)`, and a `*deep` parameter the callee takes by `ref` receives
`ref (p?.Box).DerefOrNull()`. `len(p)` under `[P ~*[3]int]` is `3`, the length of every type in the set. A `len` or
`cap` whose operand calls or receives, such as `len(f())`, evaluates the operand once and yields the length, so a nil
result does not panic, as in Go; the call is `len(f(), 3)`, which a plain or named `*[3]int` result takes too.
(Guarded by the same row's address, field-dereference, assignability and `len` arms, values vs Go.)<!-- 2026-12-16
(P1, COORD 095139Z ruling on P3 092753Z MF1/SF2/SF3/NIT4/NOTE5): at 918ef457b3 the row failed CS1525 at the field write
`ж<h.p> = d`, and the emission took the address of a copy (`Ꮡ((p.Value)).Ꮡv`, `Ꮡ(p.Value)`), passed
`q.OrTypedNil()` into P, and assigned a bare P to ж<deep>. The erased `&(*p).v` lost its write at master. A len or
cap operand that calls or receives keeps Go's evaluation and reads `(x?.Box).Value`, as a named array pointer does.
2026-12-16 (P1, COORD 13:25Z order item 3, NIT3): that read threw a nil dereference where Go yields the length;
golib's two-argument `len(f(), N)` / `cap(f(), N)` evaluate the operand once and return N. -->

A `range` over such a `P` goes through its pointer, as one over a `*[3]int` does. The loop reads the interface's
`Value`, which names the array rather than a copy of it, so a write through `p` during the loop is seen by the value
variable; the erased `[P *[3]int]` ranges over its deref alias. A range that keeps at most the index iterates the
constant length and never reads `p`, so it is fine over a nil `p`, as in Go:

<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/main.go:160-177 -->
```go
func sumRange[P ~*[3]int](p P) int {
	s := 0
	for i := range p {
		s += i
	}
	for _, v := range p {
		s += v
	}
	for i, v := range p {
		(*p)[2] = 10
		s += i * v
	}
	n := 0
	for range p {
		n++
	}
	return s*10 + n
}
```

<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/main.cs.target:228-247 -->
```csharp
internal static nint sumRange<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    nint s = 0;
    foreach (var i in range(/* p */ 3)) {
        s += i;
    }
    foreach (var (_, v) in range(p.Value)) {
        s += v;
    }
    foreach (var (i, v) in range(p.Value)) {
        (p.Value)[2] = 10;
        s += i * v;
    }
    nint n = 0;
    foreach (var _ᴛ1 in range(/* p */ 3)) {
        n++;
    }
    return s * 10 + n;
}
```

(Guarded by the same row's range arms: approximate, erased, a named pointer argument and a nil one, values vs
Go.)<!-- 2026-12-16 (P1, COORD order 13:25Z, NOTE 4): at 2a1a215ca3 all six loops of these arms were
emitted as C# comments with a WARNING each, and the run exited 0. visitRangeStmt unwrapped a pointer operand by its
underlying type, which for a type parameter is its constraint. -->

An index or a slice of such a `P` goes through the same `Value`, so `p[1] = 9` writes the array `p` points to and
`p[:]` shares it: `p.Value[1] = 9`, `p.Value[..]`, and `p.Value[1].x += 10` for an array of structs. Go has no
`p.arr` for a type parameter, so the address of an array field's element is taken through `(*p)`, and it goes through
the pointer's box, as `&(*p).v` does: `&(*p).arr[1]` is `(p?.Box).at(arrHolder.Ꮡarr, 1)`, and a nested
`&(*p).in.arr[0]` is `(p?.Box).Ꮡin.at(arrHolder.Ꮡarr, 0)`. The address of an element of the array `P` points to,
`&p[i]`, is taken through the box too, `(p?.Box).at<nint>(i)`, so a write through it reaches the array; `&p[1].x` is
`(p?.Box).at<cell>(1).Ꮡx`. The erased `[P *[3]int]` takes the plain pointer's `Ꮡp.at<nint>(i)`. (Guarded by the same
row's index, slice and element address arms, values vs Go, and by
`TestTypeParamArrayElementAddressAliases`.)<!-- 2026-12-16 (P1, COORD order 13:25Z item 4, NIT2 and NOTE5): at
a12693c69e an index and a slice indexed P itself (CS0021), and the element address took a copy's field,
`Ꮡ(p.Value).arr.at<nint>(1)` (CS1061 on the array value). 2026-12-17 (P1, COORD 232748Z fold, P3's MUST-FIX 1 and
NOTE 3): at f98bfbe65c `&p[1]` boxed a copy of the element, `Ꮡ(p.Value[1])`, and the erased form's `Ꮡ(p[1])` did the
same at master 2fee9c02ae; the row's four arms printed 5 [1 2 3] 3 [{1} {2}] where Go prints 45 [1 41 4] 9 [{2} {7}],
on both forms. The pointer-to-array arm of the index address and exprIsIndexableElement asked for a *types.Pointer,
which a type parameter is not. -->

An element address two levels deep, or under an array field of an element, chains on the same box:
`&p[1][2]` is `(p?.Box).at<array<nint>>(1).at<nint>(2)` and `&p[1].in[0]` is `(p?.Box).at<cell>(1).at(cell.Ꮡin, 0)`,
the chains a plain `*[2][3]int` takes. An erased `P` reached other than by its own name, such as `ps[0]` with
`ps []P`, `*pp` with `pp *P`, a call result or a local copy `q := p`, is the pointer's box, so it is indexed through
`Value` as a plain pointer is: `ps[0][1] = 50` is `ps[0].Value[1] = 50`. The parameter's own name is the deref alias
and indexes directly. (Guarded by the row's nested-index arms, values vs Go, and by
`TestTypeParamPointerIndexedThroughItsBox`.)<!-- 2026-12-17 (P1, pair B: P3's NIT and NOTE from its 054155Z read of
aa2ae8173b). At 6726efdc13 `&p[1][2]` emitted `Ꮡp.Value[1].at<nint>(2)` under `~*[2][3]int` (CS0103) and
`p[1].at<nint>(2)` under `*[2][3]int` (CS0021), and `ps[0][1]`, `(*pp)[1]`, `getE(p)[1]`, `m["a"][2]`, a local copy
and a field indexed the erased box itself (CS0021); the row's arms did not build (16 errors in the probe).
arrayOperandRoutesThroughBox and convIndexExpr's pointer arm asked for a *types.Pointer, which a type parameter is
not. -->

A slice expression takes the same routes. Reached other than by its own name, an erased `P` is sliced as a
pointer-to-array box is, through golib's slice methods on the box, and the own name, the array itself, is sliced
directly (`p[..]`). Converting the own name to its plain pointer type, `(*[3]int)(p)`, is the identity, so it is the
box, and the core form `[P ~*[3]int]` converts through `ICorePointer`, `(p?.Box)`:

<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/slicedconv.go:8-13 -->
```go
func sliceOther[P *[3]int](ps []P, pp *P, m map[string]P) int {
	s := ps[0][:]
	s[0] = 41
	t := (*pp)[1:]
	t[0] = 42
	u := reachSame(ps[0])[2:]
```
<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/slicedconv.cs.target:10-14 -->
```csharp
    var s = ps[0].slice();
    s[0] = 41;
    var t = ((pp)).slice(1);
    t[0] = 42;
    var u = reachSame(ps[0]).slice(2);
```
<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/slicedconv.go:55-57 -->
```go
func convTilde[P ~*[3]int](p P) int {
	(*[3]int)(p)[0] = 9
	return (*[3]int)(p)[0]
```
<!-- source: src/tests/Behavioral/TypeParamPointerCoreConv/slicedconv.cs.target:67-71 -->
```csharp
internal static nint convTilde<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    (p?.Box).Value[0] = 9;
    return (p?.Box).Value[0];
```
(Guarded by the row's slice and conversion arms, values vs Go, and by
`TestTypeParamPointerSlicedAndConvertedThroughItsBox`.)<!-- 2026-12-17 (P1, pair C: P3's two NOTEs from its 210913Z
close-check of pair B, both older than it). At 505ea078f4 `ps[0][:]` emitted `ps[0][..]` and `(*pp)[1:]` emitted
`(pp)[1..]`, slicing the box (CS0021), and `(*[3]int)(p)` cast the deref alias of an erased parameter,
`((ж<array<nint>>)(p))` (CS0030); the core form's same cast of a type parameter to a class was CS0030 too. The row's
arms had 17 errors at that tip, the address-of arms' CS0128 among them. convSliceExpr's pointer arm asked for a
*types.Pointer, and isTypeConversion did not claim a pointer-to-type-literal target over a type parameter, so the
conversion arms that already handled `(*node)(p)` never saw it. -->

## A slice assigned to a type parameter over it converts through `S.Wrap`

Go assigns a `[]E` to a type parameter `S ~[]E` without a conversion, at every position that assigns: an assignment, a
declaration, a return, a composite literal, an argument, a send and a tuple. In C# a type parameter has no conversion
from `slice<E>` (CS0029, or CS0030 with a cast), so the converter writes one with golib's `ISliceWrap<S, E>`, which a
plain slice and every named slice type implement. It wraps the same window, so the two values share their elements and
a nil slice stays nil:

<!-- source: src/tests/Behavioral/SliceIntoTypeParameter/main.go:22-25 -->
```go
func apply[T source[E], S ~[]E, E any](target T, destination *S) func() {
	*destination = target.Get()
	return func() { *destination = target.Get() }
}
```

<!-- source: src/tests/Behavioral/SliceIntoTypeParameter/main.cs.target:26-36 -->
```csharp
internal static partial Action apply<T, S, E>(T target, ж<S> destination)
    where T : source<E>
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    target = target.ΔCopy();

    assign<S>(destination, S.Wrap(target.Get()));
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("apply[...].func1")] () => {
        assign<S>(destination, S.Wrap(target.Get()));
    };
}
```

One element of a tuple that a call returns is wrapped where the tuple is taken apart. `return fetch(s, fail)`, with
`fetch` returning `([]E, error)` and the function `(S, error)`, is:

<!-- source: src/tests/Behavioral/SliceIntoTypeParameter/main.cs.target:91-96 -->
```csharp
internal static partial (S, error) forward<S, E>(source<E> s, bool fail)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var (ᴛ1, ᴛ2) = fetch(s, fail);
    return (S.Wrap(ᴛ1), ᴛ2);
}
```

The conversion `S(x)` takes the same form, from a slice, from another type parameter over the same elements and from a
string (`S ~[]byte`). The other direction, an `S` where a `[]E` is wanted, was already converted by the slice's own
members. A map or a channel assigned to a type parameter over it has no such factory and does not compile:
see [Known issues](../KnownIssues.md#a-map-or-a-channel-assigned-to-a-type-parameter-over-it-does-not-compile).
(Guarded by `SliceIntoTypeParameter`, each position and the shared elements vs Go.)<!-- 2026-12-22, P1
(claude/p1-generic-constraint-forms): urfave/cli v2's SliceFlag.Apply (`*destination = target.Get()`) failed CS0029.
coreTypeParamAssign.go markSliceIntoTypeParamSlots walks the slots with chanDirectionCargo.go's shared walk. -->

## The pointer-method idiom `[T any, PT interface{ *T; M() }]` erases `PT` and calls its methods through a shape witness

Go's idiom for "construct a `T`, then call a pointer-receiver method on it" pairs a type parameter with a second one
constrained to `*T` plus methods. Both spellings are common, the inline one and a named constraint:

<!-- source: src/tests/Behavioral/PointerMethodConstraint/main.go:33-42 -->
```go
type Setter[T any] interface {
	*T
	Set(string)
}

func New[T any, PT Setter[T]](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}
```

The `*T` term is a single non-tilde term, so `PT`'s only type argument is `*T` itself, exactly as for
[`[P *T]`](#a-single-term-pointer-constraint-p-t-erases-the-parameter-to-жt): `PT` is erased and renders as `ж<T>`.
The methods are what `[P *T]` does not have. C# checks a constraint nominally and `ж<T>` implements no interface of
the user's, so the methods cannot be reached through a `where` clause on the erased parameter. The converter puts a
shape witness in `PT`'s place instead: a type parameter `PTΔSetter : struct, SetterΔshape<ж<T>, T>`, whose static
methods take the receiver as their first argument. `PT(&v)` converts a `*T` to `PT`, which is the identity once `PT`
is `ж<T>`, so it emits as the operand alone:

<!-- source: src/tests/Behavioral/PointerMethodConstraint/main.cs.target:39-46 -->
```csharp
public static partial T New<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    PTΔSetter.Set(Ꮡv, s);
    return v.ΔCopy();
}
```

A call site passes the witness for the pointer the constraint names. One witness per pointer type serves every
instantiation, because the constraint's own `*T` term is the argument, so its type arguments follow from the pointer
(`New[Ref]` emits `New<Ref, RefжSetterΔshape>("1234567")`). The witness structs and the witness interface are
emitted in `package_info.cs`:

<!-- source: src/tests/Behavioral/PointerMethodConstraint/package_info.cs:193-210 -->
```csharp
    public interface SetterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }
…
    public readonly partial struct RefжSetterΔshape : SetterΔshape<ж<Ref>, Ref> { public static void Set(ж<Ref> self, @string p0) => self.Set(p0); }
```

The inline spelling lifts its constraint to a named interface, `<function>_<parameter>` (`FromStrings_PT`, recorded
by `[assembly: GoInlineConstraintLift]`), and takes a witness over it in the same way. The same lowering serves a
value-receiver method beside a pointer one (`*T`'s method set holds both), two or more methods, a constraint that
embeds another such constraint, a generic type `Box[T any, PT Setter[T]]` (its witness parameter is a type
parameter of the struct), a generic function passed as a value (`apply(New[Ref], "abc")`), a `PT` parameter tested
against `nil`, and a deferred call or a goroutine started through `PT`, whose witness call is wrapped in a lambda.

A `PT` value is the box, so every place that wants a pointer takes the identifier itself: a `*T` parameter converted
to `PT` (`PT(v)` emits `v`, and the parameter needs no deref alias), a `PT` local passed to another generic, compared
(`AreEqual(q, r)`), boxed into an interface or asserted back (`x._<ж<T>>()`), and a `PT` parameter passed on with
explicit type arguments (`rec[T, PT](n-1, p)`), from a closure too. The same holds for any erased parameter, such as
`[P *T]`. The pointer term may be spelled through a generic alias (`type Ptr[T any] = *T`, `interface{ Ptr[T]; M() }`
or `[P Ptr[T]]`): it is the pointer, and converts exactly as `*T` does.

The constraint may be another package's, as in libopenapi's `func extractComponentValues[T low.Buildable[N], N any]`, where
`low` declares `type Buildable[T any] interface{ Build(…) error; *T }`. The function takes the witness `low` publishes for its
own generics (`low.BuildableΔshapeDyn<ж<param>, param>`), and where `low` publishes none, its own package declares the witness
interface (`lowꓸBuildableΔshape`). (Guarded by `PointerMethodForeignConstraint`, values vs Go.)

Another package's unexported type, reached by inference, is a pointer type argument like any other. A method value
taken through `PT`
(`f := p.Set`) binds the box, [as below](#a-method-value-taken-through-a-witnessed-type-parameter). A `PT` converted
to a non-empty interface converts at run time through its dynamic type, as in the unwitnessed function below.

`PT` passed on to a generic function whose constraint `PT`'s own satisfies without being it or embedding it passes a
**bridge** witness: C# checks a witness interface by name, so the caller's witness cannot stand for the callee's, and
the bridge is a static witness of the callee's interface that forwards each method to the caller's. `SetGetter[T]`
lists `Set` without embedding `Setter[T]`:

<!-- source: src/tests/Behavioral/PointerMethodConstraint/forwards.go:26-30 -->
```go
func CoverForward[T any, PT SetGetter[T]](s string) string {
	var v T
	setOne[T, PT](&v, s)
	return PT(&v).Get()
}
```

<!-- source: src/tests/Behavioral/PointerMethodConstraint/forwards.cs.target:29-36 -->
```csharp
public static partial @string CoverForward<T, PTΔSetGetter>(@string s)
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    setOne<T, SetterΔshapeViaSetGetter<ж<T>, T, PTΔSetGetter>>(Ꮡv, s);
    return PTΔSetGetter.Get(Ꮡv);
}
```

The bridge is declared once in `package_info.cs`, generic over the callee interface's own type parameters, so every
forward between the two interfaces with the same arrangement of type arguments shares it:

<!-- source: src/tests/Behavioral/PointerMethodConstraint/package_info.cs:216 -->
```csharp
    public readonly partial struct SetterΔshapeViaSetGetter<TΔself, T, W> : SetterΔshape<TΔself, T> where W : struct, SetGetterΔshape<TΔself, T> { public static void Set(TΔself self, @string p0) => W.Set(self, p0); }
```

The call adds no witness parameter to the caller, and no reflection runs: `W.Set` is a static call on the caller's own
witness. Two inline constraints spelled the same are one type in Go and [one lift in C#](#two-equal-inline-constraints-share-one-lift),
so a forward between them hands over the caller's own witness. A callee whose type arguments reorder the caller's
names the positions (`PutterΔshapeViaHolderΔ1Δ0`). The bridge covers two constraints the converting package declares,
each of whose type arguments is one of the callee constraint's, with the same pointer term, and with every method of
the callee's in the caller's at an identical signature. The signatures are compared with both constraints at the
callee's own type parameters, since the bridge is declared over them, so it does not serve a method that matches only
at this instantiation: `Conv(string) string` against a callee's `Conv(A) A` called at `A = string`, or a caller that
passes one type argument at two of the callee's positions. Such a forward, and one that names a generic type, gives
the caller one more witness parameter instead, for the callee's constraint, as
[below](#a-generic-type-takes-the-witness-of-its-own-constraint).
<!-- 2026-12-16, C1 (claude/c1-note1-rawgo; COORD 20261216T074048Z ruled the pick GO with the Via bridge). Before it
     the three forwards in PointerMethodConstraint/forwards.go were refused at forwards.go(20,2), (28,2) and (56,9)
     by the tip converter, and the bridge cure converts, builds and prints Go's 38 lines. shapeWitnessSatisfies
     takes a bridgeable pair as satisfied, so the families pass mints no extra witness parameter for it.
     2026-12-27, P2 (issue 143): two inline constraints spelled the same took a bridge until they shared a lift.
     2026-12-24, R (claude/r-jan-inline-constraint): the forwards no bridge serves were refused (GO2CS2013) until the
     refusal pass read the extra parameters the families pass already computed for them; now they convert. -->

A function its own package never instantiates with a pointer (`inspector.All` in golang.org/x/tools, instantiated
only by its importers) has no witness when its body selects no method through `PT`, and keeps its erased form: `PT` is
`ж<T>`, the box of a type parameter, which implements no interface in C#. A `PT` converted to a non-empty interface
there converts at run time, as `((any)(p).OrTypedNilOf())?._<Positioner>()`: the box's dynamic type is the caller's
`ж<Item>`, whose methods the assertion binds from its own assembly, and a nil `PT` is Go's non-nil interface over a
nil pointer. A body that selects a method through `PT` (`n.Pos()`) is witnessed from its own source instead, whoever
instantiates it, since erasure would read the method off the dereferenced `T`, which has none of the constraint's
methods in C#. The declaring package then publishes the dynamic witness of the constraint, the inline one by its lift,
and a call from another package names it, or the pair the declaring package emits:
`shape.IdentInline<elem.Item, shape.IdentInline_PΔshapeDyn<ж<elem.Item>, elem.Item>>(i)`. So is a constraint that
mentions `PT` itself (`interface{ *T; Next() PT }`), whose lift says `ж<T>` for it, and a generic type one of whose methods
selects one through the type's own `PT` (`func (b Box[S, P]) Do() string { return P(&b.s).Name() }`). A generic type
that its own package never instantiates, and whose methods select none, has no witness: each method's receiver keeps `PT` as the type declares
it (`Size⁔<S, P>(/*this*/ Slot<S, P> s)`), so its methods convert and an importer's instantiation binds them. A generic type its own package
instantiates with a pointer, or that has a witness, drops `PT` from the type and from each method (`partial struct Tagged<T>`,
`Ptr⁔<T>(/*this*/ ж<Tagged<T>> Ꮡt)`), each keeping the constraint in a comment by the name the type's `where` clause
would use (`/* where PT : Tagged_PT<T> (erased: PT renders as ж<T>) */`), and a written instantiation names only the
arguments the C# type keeps: `Tagged[Label, *Label]{…}` is `new Tagged<Label>(…)`. A receiver's type parameters
belong to its own type, matched by position, so a receiver that renames them (`func (h *Holder[A, B]) Peek() B`) is
erased as the type is, and a type nothing instantiates keeps its `PT` even beside a selected declaration whose
parameter has the same name and position. A deferred
call
through `PT` evaluates its receiver when the deferred call runs, not at the `defer` statement; the receiver is the
`ж<T>` the body built, so the two agree unless the body reassigns that variable after the `defer`.

Neither C# type spells Go's type arguments, so the type's name would not be Go's: `Tagged<T>` has no argument where
`PT` was, and `Box<T, PTΔSetter>` holds the witness struct there. The type's record in `package_info.cs` therefore
carries Go's parameter list, a C# type parameter by name or a pointer to one, and golib builds the reflect and `%T`
name from it: `[GoTypeArgs("T", "*T")] public partial struct Box<T, PTΔSetter> {}` prints
`main.Box[main.Label,*main.Label]` as Go does, and `Tagged[Label, *Label]` prints `main.Tagged[main.Label,*main.Label]`.
A `Box` instantiated where `PT` has another constraint (`Box<T, PTΔSetter>` in a function of `PT SetGetter[T]`) is named
from the same stamp, so no witness appears in the name.
`%v` prints no type name; `%#v` does, through the same name. A generic func type becomes a delegate, which has no
record, so the delegate's own declaration carries the stamp: `[GoTypeArgs("T", "*T")] public delegate T FnOf<T>(T _)`
prints `main.FnOf[main.Num,*main.Num]`. A generic type whose own methods call through a method constraint carries
a witness type parameter that is not one of Go's arguments (`Funcs<T, TΔAgent>` for `type Funcs[T Agent]`), so it
takes the stamp too: `[GoTypeArgs("T")]`, and `Funcs[*pod]` prints `main.Funcs[*main.pod]`.
<!-- Carrier stamp: 2026-12-16, C1, NOTE 4 of P3 SEAT READ 85, ruled onto the stamp seat by COORD
     20261216T140906Z. Before it `Funcs[*pod]` printed main.Funcs[*main.pod,main.podжAgentΔshape]. From here the
     stamp is emitted where a parameter is erased OR the declaration is a witness carrier, so the "no other record
     moves" below no longer holds: every carrier's record gains it. -->
<!-- Delegate stamp: 2026-12-16, C1, folding P3 SEAT READ 85 SHOULD-FIX 1 (before it %T of a non-nil
     Fn[Num, *Num] printed main.Fn[main.Num]). -->
<!-- 2026-12-16, C1 (claude/c1-typename; COORD 20261216T103551Z ruled GO with the stamp). Before it %T printed
     main.Tagged[main.Label] and main.Box[main.Label,main.LabelжSetterΔshape] (the retired Known issues entry
     #pointer-method-type-name). The stamp is emitted only where a parameter is erased (goTypeArgsAttr,
     shapeWitness.go), so no other record moves. -->

Guarded by the `PointerMethodConstraint` behavioral test (both spellings and every shape above, values against Go),
the `UnwitnessedPointerMethodNearMiss` behavioral test (the shapes beside the unwitnessed refusals that do convert,
the interface conversions among them, from the declaring package and from an importing one, values against Go), and by
`TestPointerMethodCoreRecognizesTheIdiom`,
`TestPointerMethodIdiomIsSelectedAndForwarded` (the forwards no bridge serves, by the witness each adds),
`TestPointerMethodNarrowerForwardPassesABridge` (the bridges of a narrower named constraint, of two inline constraints
spelled alike and of a reordering callee, the caller's arity kept, each bridge declared once),
`TestPointerMethodTypeArgsAreStamped` (the stamp on the erased and the witnessed form, none on a type with no
erased parameter), GolibTests `ShapeWitnessTypeNameTests` (the name read from the stamp, and an unstamped control),
`TestUnwitnessedPointerMethodConvertsToInterface` (the conversion's emission, the method call witnessed from its own
source, the method value refused, a method through a self-referential constraint refused, a method of a generic
type selecting through its receiver's `PT` refused, an unselected generic type's receiver keeping its `PT` beside a
same-named witnessed parameter of a function and of a type under a named constraint, and a receiver that renames its
type's parameters owned by that type's witness) and the `ShapeWitnessForeignElement` behavioral test (`Slot` and the
slice kind `Slots`, instantiated only by an importer: `PT` converted to an interface, a write through an element's
`PT`, values against Go) and
`TestHomeInstantiatedInlineIdiomTypeConverts` (an instantiated generic type under an inline constraint: the lift in
each comment and the written instantiation's kept arguments) and
`TestPointerMethodIdiomHelperShapesEmitTheBox` (each helper shape's emitted box) in
`pointerMethodConstraint_test.go`.

### A pointer to another package's type takes its pair witness in the instantiating package

A shape witness for a pointer type argument is a pair struct, `EжIΔshape`, implementing the constraint's witness
interface at `ж<E>`. When `E` is a type of a package the instantiating package imports, the instantiating
package emits the pair: it can name `E`, while `E`'s package cannot name the constraint without an import cycle. The
pair's name carries `E`'s package name (`metaꓸObjectMeta`). Go accepts a type of the instantiating package spelled that
way, but go2cs refuses it (`ꓸ` is a letter it writes into generated names: `GO2CS2015`). The pair declaration sits inside the instantiating package's namespace, where a relative
name's first segment can bind to a nearer namespace, so it names `E` from the global root
(`global::go.<path>_package.<Type>`). client-go's tools/cache is the shape, instantiating its own handlers with
`*metav1.ObjectMeta`:

<!-- source: src/tests/Behavioral/WitnessForeignPointerHome/cache/cache.go:72-73 -->
```go
	h := FilteringHandler[*meta.ObjectMeta]{
		FilterFunc: func(o *meta.ObjectMeta) bool { return o == nil || o.GetNamespace() != "skip" },
```

<!-- source: src/tests/Behavioral/WitnessForeignPointerHome/cache/cache.cs:91-92 -->
```csharp
    var h = new FilteringHandler<ж<meta.ObjectMeta>, metaꓸObjectMetaжObjectΔshape>(
        FilterFunc: [GoFunc("Run.func1")] (ж<meta.ObjectMeta> o) => o == nil || o.GetNamespace() != "skip"u8,
```

The pointer-method idiom takes the same pair (`Move[T any, PT Setter[T]]` over `meta.ObjectMeta` emits
`Move<meta.ObjectMeta, metaꓸObjectMetaжSetterΔshape>`). A pointer to a type of a second imported package that shares the first one's package name and type name takes the
constraint's dynamic witness, since the first has the pair's name.

Another package's unexported type can be a type argument too: it reaches the caller through an exported declaration of its
package, whose own conversion declares every type of such a declaration public. An alias is one of them: `urfave/cli` v3 declares `type StringFlag = FlagBase[string, StringConfig, stringValue]`, and an importer writes
only `&cli.StringFlag{…}`:

<!-- source: src/tests/Behavioral/AliasOverHiddenWitness/lib/lib.go:62 -->
```go
	IntFlag         = FlagBase[int, IntegerConfig, intValue[int]]
```

<!-- source: src/tests/Behavioral/AliasOverHiddenWitness/main.go:49 -->
```go
		level: &lib.IntFlag{Name: "level", Value: 4},
```

<!-- source: src/tests/Behavioral/AliasOverHiddenWitness/main.cs:53 -->
```csharp
        level: Ꮡ(new lib.FlagBase<nint, lib.IntegerConfig, lib.intValue<nint>, lib.ValueCreatorΔshapeDyn<lib.intValue<nint>, nint, lib.IntegerConfig>>(Name: "level", Value: 4))
```

A generic type that holds a witnessed declaration over its own type parameter takes a witness parameter of its own
even where its package instantiates it only with values, because it must name that declaration's witness:

<!-- source: src/tests/Behavioral/WitnessForeignPointerHome/cache/cache.go:95-97 -->
```go
type Wrapped[T Object] struct {
	Inner Handler[T]
}
```

<!-- source: src/tests/Behavioral/WitnessForeignPointerHome/cache/cache.cs:119-123 -->
```csharp
partial struct Wrapped<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    public Handler<T, TΔObject> Inner;
}
```

Guarded by the `WitnessForeignPointerHome` behavioral test (both shapes and the pointer-method idiom over another
package's type, output-compared vs Go) and `TestShapeWitnessForeignPointerHome` (the unexported and same-name
refusals, and the selection of a type that holds a witnessed declaration).

The pair's members call `E`'s methods in extension form (`self.GetName()`), and an extension method binds only where
the namespace of the class declaring it is in scope: the file's own namespace, one that encloses it, or a `using`.
The pair is declared in the instantiating package's `package_info.cs`, whose imports are alias usings, and an alias
using brings no extension method into scope. So when `E`'s methods are declared in a namespace that neither is nor
encloses the instantiating package's (client-go's tools/cache over `*metav1.ObjectMeta` from k8s.io/apimachinery),
the pair did not compile (CS1929). `package_info.cs` now imports the
namespace of `E`'s package and of each package that declares one of the methods the pair calls, a promoted method's
included, with a `using` directly below its file-scoped namespace declaration:

<!-- source: src/tests/Behavioral/WitnessForeignMethodHost/client/tools/cache/package_info.cs:67-70 -->
```csharp
namespace go.WitnessForeignMethodHost.client.tools;

using go.WitnessForeignMethodHost.api.core;
using go.WitnessForeignMethodHost.apimachinery.meta;
```

The `using` sits inside the namespace rather than with the compilation-unit directives, because the file's
`[assembly:]` records name package classes bare: there, a package in an imported namespace named like a standard
one (a local `fmt`) made those names ambiguous (CS0104). Inside the namespace the usings are read after its own
members and before the enclosing namespaces, so the rest of the file may still name a root-level class bare unless an
imported namespace has a class of that name: there the class is written from the root. A package that imports the
standard `flag` beside a package `flag` in `metav1`'s namespace is the case. The `using` is rooted too where a
`go/*` import (`go/token`) puts a namespace `go` inside the root one:

<!-- source: src/tests/Behavioral/WitnessForeignMethodHost/client/tools/events/package_info.cs:85 -->
```csharp
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(global::go.flag_package));
```

A namespace that is the package's own or encloses it is already in scope and gets no line. Two imported namespaces
may each hold a package class of the same name (`v1_package` here): the pair names `E` from the global root, so only
the extension lookup reads the usings. Guarded by the `WitnessForeignMethodHost` behavioral test (a pair over
`*metav1.ObjectMeta`, and one over a second package `v1`'s `*Pod` that promotes those methods from an embedded
`ObjectMeta`, output-compared against `go run`; red at master with CS1929 and CS1061), whose `events` package has
the two shadowing imports.

### A shape witness names another package's unnamed type by the lift that package publishes

A witness spells the constraint's method signatures in `package_info.cs`, for a constraint of any package. A signature can
name an alias of an unnamed struct or interface (`type Point = struct{ X, Y int }`) from a package that the witness's own
package does not import. The converted source files of that package name such a type by its alias, a `using` that
`package_info.cs` does not have, and the type written out has no C# name. So the witness names the C# type that the
alias's package declares for it, `Pointᴛ1`, from the global root:

<!-- source: src/tests/Behavioral/WitnessFuncMapTypes/store/store.go:47-50 -->
```go
type Surface interface {
	At() geom.Point
	Move(by geom.Point) alt.Spot
	Turn(p alt.Same) alt.Same
```

The generic struct `type Held[S store.Surface] struct{ Surface S }` is in package `loc`, which imports `store` only. Its
witness declares `static abstract go.WitnessFuncMapTypes.geom_package.Pointᴛ1 At(T self);`. An alias of an alias, and a second
package's alias of the same struct (`alt.Same`), name the one lift that the first package published, which go2cs reads from
the lift and alias records in the `package_info.cs` of the packages the program imports. An `unsafe.Pointer` in a signature is
`unsafe_package.Pointer` in the witness, for the same reason. An unnamed struct that the interface writes out itself has the
name that the package of the interface gave it (from go2cs 1.26.12.3; before it a [known issue](../KnownIssues.md#an-interface-method-that-writes-an-unnamed-struct-out-does-not-build-in-every-package)).

Guarded by the `WitnessFuncMapTypes` behavioral test (packages `geom`, `alt`, `store` and `loc`; a value, a pointer and the
interface as the type argument, values against Go).
<!-- 2026-12-25, P6 (J289 and J291; COORD 20261225T173005Z). Before it the first form stopped with CS1056 and the second with
     CS0246; 1.26.11.1 built both with a value type and refused a pointer (GO2CS2005). shapeWitnessAliasTarget and
     shapeWitnessLift, src/go2cs/shapeWitness.go. -->

### A pointer as the type argument of a constraint at that pointer, `f[T I[T]]`

A pair witness has one name for each pointer and interface, so it needs one set of type arguments for the interface. The
pointer's methods settle them where the interface's methods name the parameter. With `type sizer[T any] interface{ size()
int }` they do not, but `func largest[T sizer[T]](xs []T) T` instantiates it at the pointer itself, which is one set again:

<!-- illustration: the bodies left out -->
```csharp
internal readonly partial struct fileжsizerΔshape : sizerΔshape<ж<file>, ж<file>> { … }
internal readonly partial struct boxжsizerΔshape<E> : sizerΔshape<ж<box<E>>, ж<box<E>>> { … }
```

`shapeWitnessOpenConstraint` (`shapeWitness.go`) adds it to what `openProxyConstraint` reads from the methods. Such an
interface at any other argument, `[T sizer[int]]` at `*file`, is still refused with `GO2CS2013`.
<!-- src/tests/Behavioral/SelfArgumentConstraint/package_info.cs; history: Go's test/typeparam/issue47925b.go, c and d,
refused with GO2CS2013. --> (Guarded by `SelfArgumentConstraint`: functions, a generic type, a generic element, another
package's declarations and a nil pointer, values vs Go.)

### A pointer to a generic type takes one pair witness, generic over the element

A shape witness names its pointer, `boxжsizerΔshape` for `*box` under `sizer`. When the pointer's element is generic,
one pair struct serves every instantiation: it is declared over the element's own type parameters, and each use names
it at the element's arguments. A use inside generic code names it at the enclosing declaration's type parameters:

<!-- source: src/tests/Behavioral/WitnessConstraintForms/generic.go:63 -->
```go
func rackOf[T any](vals ...T) *rack[*box[T]] {
```

<!-- source: src/tests/Behavioral/WitnessConstraintForms/generic.cs.target:106-110 -->
```csharp
internal static ж<rack<ж<box<T>>, boxжsizerΔshape<T>>> rackOf<T>(params variadic<T> valsʗp) {
    var vals = valsʗp.slice();

    return Ꮡ(new rack<ж<box<T>>, boxжsizerΔshape<T>>(items: [Ꮡ(new box<T>(vals: vals)), Ꮡ(new box<T>(vals: vals))]));
}
```

<!-- source: src/tests/Behavioral/WitnessConstraintForms/package_info.cs:141-142 -->
```csharp
    internal readonly partial struct boxжsizerΔshape<T> : sizerΔshape<ж<box<T>>> { public static nint Len(ж<box<T>> self) => self.Len(); }
    internal readonly partial struct cacheжstoreΔshape<V> : storeΔshape<ж<cache<V>>, @string, V> { public static V Get(ж<cache<V>> self, @string p0) => self.Get(p0); public static void Put(ж<cache<V>> self, @string p0, V p1) => self.Put(p0, p1); }
```

The constraint's type arguments are written over the element's parameters, read from the element's methods: `*cache[V]`,
whose `Get` takes a `string` and returns a `V`, implements `store[string, V]`, so its pair is
`cacheжstoreΔshape<V> : storeΔshape<ж<cache<V>>, @string, V>`. The pair repeats the `where` clause of the element's
declaration, since C# checks `ж<named<T>>` wherever it is written. Two elements are refused with `GO2CS2013`: one whose
clause another package keeps in a form this package cannot repeat, and one whose methods leave a type argument of the
constraint undetermined.

An element that takes witness parameters itself has no pair, since a pair has no witness to hand on. A pointer to it takes
the constraint's dynamic witness over the whole instantiation, in every package that names it: `Store[*Word, *Equal[*Word]]`,
with `type Equal[T Item[T]] struct{ … }`, is
`Store<ж<Word>, ж<Equal<ж<Word>, WordжItemΔshape>>, ComparatorΔshapeDyn<ж<Equal<ж<Word>, WordжItemΔshape>>, ж<Word>>>`.
Under a constraint with an unexported method it is refused with `GO2CS2013`. A struct like `Equal`, self-constrained and
with methods over `T` but no field that names it, takes a shape witness rather than the constraint proxy: its methods must
take the `T` the other parameter is. (Guarded by `PointerToWitnessedGeneric`, one package and across two, values vs Go, and one C# type
for one Go type where the library, a generic function of it and its importer each name the instantiation;
`TestShapeWitnessPointerToWitnessedGeneric`.)

A constraint written in place on a function or a type (`[T interface{ Len() int }]`) is lifted to an interface,
and the declaration takes a witness over the lift as it does over a named one. An unexported declaration, or one of
package `main`, takes a witness over another package's constraint where a pointer instantiates it
(`shelf[*tag]` for `type shelf[T lib.Stringish] struct`, `tagжlibꓸStringishΔshape`).

(Guarded by `WitnessConstraintForms`, output-compared vs Go, and by `shapeWitness_test.go` in the converter.)

### Another package's witness declaration takes its pair, or its dynamic witness `IΔshapeDyn`

A package that instantiates ANOTHER package's witness declaration at a pointer names the witness that package
declares. When the declaring package's own source instantiates the same pair, it names that pair
(`decl.LжObjectΔshape`); otherwise it names the declaring package's dynamic witness, `IΔshapeDyn<ж<E>>`. The choice is
read from the declaring package's source, never from what is on disk, so the C# names a package emits do not depend
on which other packages are converted beside it. A carrier over its own type parameter that holds another package's
carrier (`Cache[T decl.Object]` holding `decl.Store[T]`) takes a witness parameter and forwards it:

<!-- source: src/tests/Behavioral/WitnessDynCrossAssembly/user/user.go:15-18 -->
```go
	var c holder.Cache[*elem.Cfg]
	c.Put(&elem.Cfg{Name: &a})
	var d holder.Cache[*decl.L]
	d.Put(&decl.L{N: "L"})
```

<!-- source: src/tests/Behavioral/WitnessDynCrossAssembly/user/user.cs:13-16 -->
```csharp
    holder.Cache<ж<elem.Cfg>, decl.ObjectΔshapeDyn<ж<elem.Cfg>>> c = default;
    c.Put(Ꮡ(new elem.Cfg(Name: Ꮡa)));
    holder.Cache<ж<decl.L>, decl.LжObjectΔshape> d = default;
    d.Put(Ꮡ(new decl.L(N: "L")));
```

`decl` imports neither `elem` nor `holder`, so no assembly could declare a pair for `*elem.Cfg` under `decl.Object`.
The dynamic witness binds each method on first call, from the generated method set of the type argument's element
(`GoShapeWitness.Bind` over `GoReflect.GeneratedMethodSet`), and caches the delegate; a type with no such method
panics as a Go runtime error. It is declared beside the interface's other witnesses only where an exported carrier of
a package other than `main` takes that interface, since only another package can need it.

A generated method set holds exported methods only. Where the constraint has an unexported method, the dynamic witness
converts the value to the constraint and calls each method on that:

<!-- source: src/tests/Behavioral/GenericConstraintProxy/holder.go:26 -->
```go
	h := lib.Holder[*own]{V: o}
```

<!-- source: src/tests/Behavioral/GenericConstraintProxy/holder.cs:26 -->
```csharp
    ref var h = ref heap<lib.Holder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>>(new lib.Holder<ж<own>, lib.MarkedΔshapeDyn<ж<own>>>(V: o), out var Ꮡh);
```

The package that names the witness records the conversion, so the adapter that reaches the method exists, and
`GoShapeWitness.As` finds it at run time. go2cs-gen registers the adapter of a pointer to a type that is not generic. The
adapter of a generic type, or of a value type of a third package, is registered in `package_info.cs`, once for each type
argument the source names. A type argument over a type parameter of the function around it (`lib.Holder[*box[E]]`) is not
known there, and is refused with `GO2CS2016`
([known issue](../KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
Guarded by: `GenericConstraintProxy` (`closed.go`, `holder.go`), compared with Go, and the converter's
`TestForeignPromotionRecords` and `TestForeignUnexportedPromotionSites`.

An exported generic of a package other than `main` is witnessed from its declaration alone, whether or not its own
package instantiates it, when a selected type parameter is not the inline-spelled pointer-method idiom's: its
importers instantiate it, and its C# arity must not depend on which of them are converted. Such a generic may also
be constrained by another package's interface. That interface's witnesses are declared by its own package when that
package has an exported witnessed generic under it; otherwise the generic's package declares them under a qualified name
(`apiꓸObjectΔshape`, `apiꓸObjectΔshapeOf`, `apiꓸObjectΔshapeDyn`). client-go's gentype and listers are the shape:

<!-- source: src/tests/Behavioral/WitnessDeclIntrinsic/lib/lib.go:38-43 -->
```go
// Lister is constrained by ANOTHER package's interface, whose package declares no generics.
type Lister[T api.Object] struct{ items []T }

func (l *Lister[T]) First() string { return *l.items[0].GetName() }

func New[T api.Object](items ...T) *Lister[T] { return &Lister[T]{items: items} }
```

<!-- source: src/tests/Behavioral/WitnessDeclIntrinsic/main.cs:20 -->
```csharp
    var l = lib.New<ж<api.Node>, lib.apiꓸObjectΔshapeDyn<ж<api.Node>>>(Ꮡ(new api.Node(ID: "n")), Ꮡ(new api.Node(ID: "m")));
```

Go's own `error` is such an interface for every package, since no package declares it: the package of the generic declares its
witnesses, under the plain name. `func Zero[T error]() string` in `lib` is called from another package as
`lib.Zero<ж<APIError>, lib.errorΔshapeDyn<ж<APIError>>>()`. (Guarded by `ErrorConstraint`, compared with Go, and the
converter's `TestShapeWitnessPredeclaredError`.)

A generic that is not exported, or lives in `main`, is witnessed under another package's constraint by the same
rule as under its own: when its body needs the constraint's methods and a parameter or result reaches the type
parameter by aliasing. The shape that needs it appends to a `[]T` it is handed and returns it; the caller assigns
the result back, and a caller with spare capacity sees the first write through its own slice. Without a witness,
the slice would pass through a widening copy to `[]Keyed` and that write would be lost, so the converter refused it
(GO2CS2006). In a program, another package's value type takes a value pair (`keysꓸKeyᴠkeysꓸKeyedΔshape`), and so does
a func type anywhere, since a delegate has no generated method set. In a library, another package's value type takes
the dynamic witness (`keysꓸKeyedΔshapeDyn<keys.Key>`), the one an importer names for the same instantiation, so
`made.Shelf[elem.Val]` is one C# type on both sides. Another package's pointer takes a pointer pair, and `package_info.cs` imports the namespaces hosting the element's methods inside its file-scoped
namespace, as for a pointer pair above:

<!-- source: src/tests/Behavioral/WitnessForeignConstraintAppend/main.go:19 -->
```go
func mergeUnique[T keys.Keyed](merged []T, batch *[]T, seen map[keys.Key]bool) []T {
```

<!-- source: src/tests/Behavioral/WitnessForeignConstraintAppend/main.cs:14-15 -->
```csharp
internal static partial slice<T> mergeUnique<T, TΔKeyed>(slice<T> merged, ref slice<T> batch, map<keys.Key, bool> seen)
    where TΔKeyed : struct, keysꓸKeyedΔshape<T>
```

<!-- source: src/tests/Behavioral/WitnessForeignConstraintAppend/main.cs:47 -->
```csharp
        merged = mergeUnique<keys.Key, keysꓸKeyᴠkeysꓸKeyedΔshape>(merged, ref batch, seen);
```

(Guarded by `WitnessForeignConstraintAppend`, pointer and value instantiations and the spare-capacity write,
output-compared against `go run`; red at its base with GO2CS2006 x2. Its sibling package `fmt` holds the `using`
inside the namespace; with it above, `package_info.cs` fails with CS0104.)

A generic TYPE takes a witness the same way (`WitnessConstraintForms`). `WitnessDynCrossAssembly` holds a package that
instantiates its own exported type with a value of another package, and an importer that names the same instantiation.

The body of such a generic takes what its witnessed type parameters need. A value of one converted to a non-empty
interface has no C# constraint to convert through, so it converts at run time through its dynamic type, the
conversion an assertion uses; a nil pointer stays Go's non-nil interface:

<!-- source: src/tests/Behavioral/WitnessKeptBody/lib/lib.go:43 -->
```go
func (c *Client[T, L]) First() api.Object { return c.items[0] }
```

<!-- source: src/tests/Behavioral/WitnessKeptBody/lib/lib.cs:57 -->
```csharp
{ return ((any)(c.items[0].ΔCopy()).OrTypedNilOf())?._<api.Object>(); }
```

A multi-value call stored into interface slots converts the same way, element by element. The call's results are
taken into temporaries first, so the witnessed element converts at run time and the others pass as they are, in a
tuple assignment and in a forwarded return alike:

<!-- source: src/tests/Behavioral/WitnessTupleInterfaceSlot/lib/lib.go:29 -->
```go
	return s.List()
```

<!-- source: src/tests/Behavioral/WitnessTupleInterfaceSlot/lib/lib.cs:35-36 -->
```csharp
    var (ᴛ3, ᴛ4) = s.List();
    return (((any)(ᴛ3).OrTypedNilOf())?._<Object>(), ᴛ4);
```

A witnessed position is never projected to its constraint. A func-typed argument whose result is the witnessed type
parameter passes as it is, since the call names the type argument itself beside its witness:

<!-- source: src/tests/Behavioral/WitnessFuncArgPosition/main.cs:23 -->
```csharp
    fmt.Println(lib.First<ж<pod>, lib.ObjectΔshapeDyn<ж<pod>>>(fn));
```

A witnessed type parameter handed to another generic of the same package (gentype's `Client` embedding the
unexported `alsoLister` and handing it its type parameters) witnesses that generic at the position too. An interface
type argument that is the constraint, or embeds it, takes the generic witness, whose calls dispatch through the
interface; under a dynamic witness it binds the interface's own method.

An interface that only has the constraint's methods, `errsink.Interface` for `proxysink.Backend[error]` in httprc, implements
nothing in C#, where an interface implements another only by listing it (CS0311). Such a type argument selects the package's
generic for a witness, as a value that no clause admits does (`shapeWitnessNoClauseAdmits`), and takes the constraint's dynamic
witness: `setupSink<error, errsink.Interface, proxysinkꓸBackendΔshapeDyn<errsink.Interface, error>>`. A function that reaches
the type parameter as the result of a `func() H` alone keeps its projection (`funcResultProjection`). (Guarded by
`InterfaceAsTypeArgument`, values vs Go, and `TestShapeWitnessSelectsStructuralInterfaces`.)

A witnessed type parameter handed to another package's generic whose package declares its own witnesses for the same
interface (tools/cache calling consistencydetector, each declaring `runtimeꓸObjectΔshape`) gives its declaration one
more witness parameter, of that package's family, which it passes on. An instantiation fills it with the witness that
package's own source names for the type argument, the one its generic takes when named directly, so a value built
inside keeps one C# type however it is reached. A generic that hands the type parameter on again takes the families of
the generic it hands it to:

<!-- source: src/tests/Behavioral/WitnessKeptBody/lib/lib.go:63-66 -->
```go
func names[T api.Object](list check.ListFunc[T]) []string { return check.Names(list) }

// ObjectNames instantiates names with the interface itself.
func ObjectNames(objs []api.Object) []string { return names(func() []api.Object { return objs }) }
```

<!-- source: src/tests/Behavioral/WitnessKeptBody/lib/lib.cs:77-85 -->
```csharp
internal static partial slice<@string> names<T, TΔObject, TΔcheckꓸObject>(check.ListFunc<T> list)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{ return check.Names<T, TΔcheckꓸObject>(list); }

public static partial slice<@string> ObjectNames(slice<api.Object> objs) {
    var objsʗ1 = objs;
    return names<api.Object, apiꓸObjectΔshapeOf<api.Object>, check.apiꓸObjectΔshapeOf<api.Object>>([GoFunc("ObjectNames.func1")] () => objsʗ1);
}
```

A generic type that holds another family's carrier takes the same parameter, so the field's C# type is the one an
importer names for `check.Store[*api.Node]` directly:

<!-- source: src/tests/Behavioral/WitnessCrossFamily/lib/lib.go:9 -->
```go
type Client[T api.Object] struct{ S check.Store[T] }
```

<!-- source: src/tests/Behavioral/WitnessCrossFamily/lib/lib.cs:9-14 -->
```csharp
partial struct Client<T, TΔObject, TΔcheckꓸObject>
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{
    public check.Store<T, TΔcheckꓸObject> S;
}
```

<!-- source: src/tests/Behavioral/WitnessCrossFamily/main.cs:13-15 -->
```csharp
    lib.Client<ж<api.Node>, lib.apiꓸObjectΔshapeDyn<ж<api.Node>>, check.apiꓸNodeжapiꓸObjectΔshape> c = default;
    c.Put(Ꮡ(new api.Node(Name: "a")));
    check.Store<ж<api.Node>, check.apiꓸNodeжapiꓸObjectΔshape> s = c.Store();
```

A type parameter whose constraint is not a named interface (`T interface{ api.Object; comparable }`) forwarded into a
carrier is refused with `GO2CS2013`: it has no witness interface of its own to forward.

#### A generic type takes the witness of its own constraint

Go names a generic type by its type arguments alone. In C# the witness is one of them, so it has to be the same one
wherever the type is named: the witness for the constraint the TYPE declares. A function with another constraint that
names the type takes that witness as one more parameter, after its own. `Hold` asks for more than `Holder` does:

<!-- source: src/tests/Behavioral/WitnessTypeOwnConstraint/lib/lib.go:12-12 -->
```go
type Holder[S Labeler] struct{ s []S }
```

<!-- source: src/tests/Behavioral/WitnessTypeOwnConstraint/lib/lib.go:23-24 -->
```go
func Hold[S Both](s ...S) *Holder[S] {
	h := &Holder[S]{}
```

<!-- source: src/tests/Behavioral/WitnessTypeOwnConstraint/lib/lib.cs:33-39 -->
```csharp
public static partial ж<Holder<S, SΔLabeler>> Hold<S, SΔBoth, SΔLabeler>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    var s = sʗp.sslice();

    var h = Ꮡ(new Holder<S, SΔLabeler>());
```

An importer names the same type, so an assertion on the result holds:

<!-- source: src/tests/Behavioral/WitnessTypeOwnConstraint/main.cs:83 -->
```csharp
    var (h, same) = a._<ж<lib.Holder<tag, lib.LabelerΔshapeDyn<tag>>>>(ᐧ);
```

The rule reaches through other functions (`Rehold[S Both]` returning `Hold(s...)` takes `SΔLabeler` too), a generic type
that holds or answers the other one, and a constraint each of the two writes in place, which is one type in Go and two
lifts in C#. A function that only calls the type parameter's methods names no type, so it forwards its own witness or a
bridge and takes no more. Where the type's constraint is unexported, it is made public with the declaration that names
its witness. An INTERFACE type argument that has the constraint's methods without embedding it takes the dynamic
witness: `rotate.NewRotating(h, n)` with `h` an `api.HandlerOutputter`, under `H interface{ api.Handler; api.Outputter }`
written in place, as github.com/olekukonko/ll does. Guarded by the `WitnessTypeOwnConstraint` behavioral test
(output-compared vs Go) and `TestShapeWitnessTypeTakesItsOwnConstraint`.
<!-- 2026-12-24, R (claude/r-jan-inline-constraint). At 464c3f097c Hold answered Holder<S, SΔBoth>, a second C# type:
     `lib.Hold(tag{1})` in an `any`, asserted to *lib.Holder[tag], was false without a word and a type switch took its
     default branch, and `var h *lib.Holder[tag] = lib.Hold(...)` was CS0029. go2cs 1.26.11.1 had no witness and was
     right. shapeWitnessComputeNamed marks the positions whose witness enters a type's name. -->

#### A method of two embedded interfaces is declared again

Go merges a method that two embedded interfaces each declare. The C# interface keeps both and prefers neither, so a
call through it is ambiguous (CS0121). `Close` is in `source` and in `sink`:

<!-- source: src/tests/Behavioral/WitnessTypeOwnConstraint/twice.go:18-21 -->
```go
type pipe interface {
	source
	sink
}
```

The converted interface declares such a method once more, and so does its witness interface:

<!-- source: src/tests/Behavioral/WitnessTypeOwnConstraint/package_info.cs:186 -->
```csharp
internal interface pipeΔshape<T> : sourceΔshape<T>, sinkΔshape<T> { new static abstract error Close(T self); }
```

The one member of each witness fills all three. One interface that two paths reach is one declaration, and nothing is
declared again for it. Guarded by the `WitnessTypeOwnConstraint` behavioral test (`twice.go` and `twiceforms.go`, output-compared vs Go) and
`TestShapeWitnessRedeclaresAMethodOfTwoBases`.
<!-- 2026-12-24, C4 (claude/c4-jan-two-declarations): at 2f38cb506a `h.v.Close()` in a method of `type channel[S pipe]`, with a
     pointer for S, was CS0121. go2cs 1.26.11.1 had no witness and built it. A constraint that also has a type term
     (`*T`) or `comparable` keeps a plain interface without the declaration, and its generic witness is still CS0121. -->

#### A method value taken through a witnessed type parameter

`f := x.M` has no C# method group of the right shape: the witness's static member takes the receiver as its first
argument. It converts to a lambda that passes the receiver on. Go evaluates and copies the receiver when the method
value is taken, not when it is called, so the receiver goes into a temporary ahead of the statement:

<!-- source: src/tests/Behavioral/WitnessMethodValue/flow/flow.go:23-23 -->
```go
func (m MapLattice[K, E, L]) Equals(a, b map[K]E) bool { return maps.EqualFunc(a, b, m.l.Equals) }
```
<!-- source: src/tests/Behavioral/WitnessMethodValue/flow/flow.cs:28-35 -->
```csharp
internal static bool ΔEquals⁔<K, E, L, LΔSemilattice>(/*this*/ MapLattice<K, E, L, LΔSemilattice> m, map<K, E> a, map<K, E> b)
    where LΔSemilattice : struct, SemilatticeΔshape<L, E>
{
    m = m.ΔClone();

    var recvʗ1 = m.l.ΔReceiver();
    return maps.EqualFunc<map<K, E>, map<K, E>, K, E, E>(a, b, [GoWrapper("MapLattice[...].Equals.func1")] (E p1, E p2) => LΔSemilattice.ΔEquals(recvʗ1, p1, p2));
}
```

`ΔReceiver` (golib) is that copy. It clones a type argument that holds an array, and it panics with Go's nil
dereference where the type argument is an interface and the value holds none: Go panics there too, before any call.
An erased `PT` is a pointer, which Go binds as it is, so the temporary holds the box with neither. A method expression
(`T.M`) takes the same lambda with the receiver as its first parameter. Through a type parameter that keeps its C#
constraint, the method value is a method group over the value (`slot.ΔCopy().Name`), which C# evaluates once. Guarded
by `WitnessMethodValue`, output-compared against Go.

A generic interface over a method constraint is selected with the generics around it, from its declaration where it is
exported. It has no bodies that call `T`'s methods, so it takes no witness parameter and its C# arity stays Go's: only
its `where` clause drops, since the holder or function that hands it a witnessed `T` meets none. A comment keeps Go's
constraint in the declaration. A program can so instantiate it with a value or a pointer:

<!-- source: src/tests/Behavioral/WitnessGenericInterface/lib/lib.go:9-20 -->
```go
// Handler uses T only as a plain parameter.
type Handler[T Object] interface{ OnAdd(o T) }

// Informer holds the interface.
type Informer[T Object] struct{ h Handler[T] }

func (i *Informer[T]) SetHandler(h Handler[T]) { i.h = h }

func (i *Informer[T]) Add(o T) {
	fmt.Println("adding", o.Name())
	i.h.OnAdd(o)
}
```

<!-- source: src/tests/Behavioral/WitnessGenericInterface/lib/lib.cs:11-24 -->
```csharp
partial interface Handler<T> 
    /* where T : Object (not a C# clause: a pointer does not implement Object) */{
    void OnAdd(T o);
}

partial struct Informer<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal Handler<T> h;
}

internal static void SetHandler⁔<T, TΔObject>(/*this*/ ref Informer<T, TΔObject> i, Handler<T> h)
    where TΔObject : struct, ObjectΔshape<T>
{ i.h = h; }
```

An interface under a named pointer-method constraint drops `P` as a type under it does
(`Maker[T any, P Setter[T]] interface{ Make(s string) P }` is `Maker<T>`, whose `Make` answers `ж<T>`). An interface
one of whose methods names a generic that carries a witness takes that witness parameter, as client-go's
`TypedResourceEventHandler[T]` does. A function that names the interface as another parameter's constraint takes a witness for each of the two,
`roundTrip[E key, D keyHolder[E]]` at `*small` and `*pocket` being `roundTrip<ж<small>, ж<pocket>, smallжkeyΔshape, pocketжkeyHolderΔshape>`. The standard
library's functions keep both clauses and the C# signature they are published with: `testRoundTrip[E encapsulationKey, D decapsulationKey[E]]`
(crypto/mlkem's tests) is called at the interface forms, `testRoundTrip<encapsulationKey, decapsulationKey<encapsulationKey>>`. Guarded by the
`WitnessGenericInterface` behavioral test, a library and its consumers output-compared against `go run`, and by `WitnessEveryParameter`.

The generic witness names the interface in its own clause, so it repeats the clauses the interface's declaration has on
its type parameters. For `type Keyer[K cmp.Ordered] interface{ Key() K }` that is `KeyerΔshapeOf<T, K>` with `where T :
Keyer<K> where K :` and the operators of `cmp.Ordered`. The behavioral program is `WitnessOperatorClause`.

A pointer-method idiom generic whose constraint is spelled inline keeps the predicate of its own package: it is
witnessed where its package instantiates it with a pointer, since its pointer instantiations convert without a witness
otherwise. Spelled with a named generic constraint, as zap's `ObjectValues[T any, P ObjectMarshalerPtr[T]]` is, an
importer's pointer instantiation has no conversion without a witness. So an exported generic under a named
pointer-method constraint is witnessed from its declaration, as above, and an importer passes the dynamic witness:

<!-- source: src/tests/Behavioral/WitnessNamedPointerMethod/lib/lib.go:8-14 -->
```go
type MarkerPtr[T any] interface {
	*T
	Marker
}

// Values marks each element through its address, so every write lands in xs.
func Values[T any, P MarkerPtr[T]](xs []T) []string {
```

<!-- source: src/tests/Behavioral/WitnessNamedPointerMethod/main.cs:29 -->
```csharp
    fmt.Println(lib.Values<item, lib.MarkerPtrΔshapeDyn<ж<item>, item>>(xs));
```

A package's test files pair their own types with the witness interface its production files declare
(`itemжMarkerPtrΔshape : MarkerPtrΔshape<ж<item>, item>`), so the test build selects exactly what the production
build does. Guarded by the `WitnessDynCrossAssembly`, `WitnessDeclIntrinsic`, `WitnessKeptBody`,
`WitnessCrossFamily` and `WitnessNamedPointerMethod` behavioral tests (output-compared vs Go) and
`TestShapeWitnessForeignInstantiations`, `TestShapeWitnessSelection`, `TestShapeWitnessSitesAreNotRefused`,
`TestShapeWitnessUnnamedConstraintForward`, `TestShapeWitnessNamedPointerMethodIsIntrinsic` and
`TestShapeWitnessTestVariantPairsNameProductionsWitness` in `shapeWitness_test.go`.

A witness that production declares for a pair of its own types is not declared again by the test files. They name
production's, so a value a test builds has the type production's signatures ask for. Guarded by
`TestTestsRecurseVariantsUseProductionsWitnesses` and `TestTestsRecurseProductionsWitnessesBuildAndRun` in
`moduleTestsDriver_integration_test.go`.

### A value whose C# type cannot implement the constraint takes a pair witness

Go checks a method constraint against the type argument's method set alone. A C# `where S : fmt.Stringer` clause needs
the type argument to name the interface, and two kinds of value cannot: a func type, which converts to a delegate, and
a value type of another package, whose assembly was compiled without knowing the constraint. A generic of the package
being converted is therefore witnessed wherever some call or type in the package gives it such a value, whatever its
signature:

<!-- source: src/tests/Behavioral/ValueTypeMethodConstraint/main.go:100-105 -->
```go
func total[S Server](v int, ss ...S) (sum int) {
	for _, s := range ss {
		sum += s.Serve(v)
	}
	return
}
```

<!-- source: src/tests/Behavioral/ValueTypeMethodConstraint/main.cs.target:180-191 -->
```csharp
internal static partial nint /*sum*/ total<S, SΔServer>(nint v, params variadic<S> ssʗp)
    where SΔServer : struct, ServerΔshape<S>
{
    nint sum = default;
    var ss = ssʗp.sslice();

    foreach (var (_, s) in range(ss)) {
        sum += SΔServer.Serve(s, v);
    }
    return sum;
}
```

`S` stays the value's own C# type, so `%T`, a type switch on `any(s)`, a map key and a `[]S` are Go's. The pair is a
value pair, named `E`, `ᴠ` and the interface, and its members call the type's own methods. A package other than `main`
gives a value type its dynamic witness instead, the one its importers name, so both spell one C# type:

<!-- source: src/tests/Behavioral/ValueTypeMethodConstraint/main.cs.target:234 -->
```csharp
    fmt.Println(same(h)(2), total<HandlerFunc, HandlerFuncᴠServerΔshape>(3, h, h), total<HandlerFunc, HandlerFuncᴠServerΔshape>(1));
```

<!-- source: src/tests/Behavioral/ValueTypeMethodConstraint/package_info.cs:141 -->
```csharp
    public readonly partial struct HandlerFuncᴠServerΔshape : ServerΔshape<HandlerFunc> { public static nint Serve(HandlerFunc self, nint p0) => self.Serve(p0); }
```

A type argument whose C# type does implement the interface takes the open witness of the same call
(`EqualerΔshapeOf<own, own>`), and a pointer its pointer pair. A generic func type has one generic pair for all its
instances (`PipeᴠdoesΔshape<nint>`). A generic that no call gives such a value keeps its nominal clause and its text.

A generic of ANOTHER package that carries a witness already takes that package's dynamic witness
(`lib.Set<time.Duration, lib.fmtꓸStringerΔshapeDyn<time.Duration>>`). One that does not was compiled with a nominal
clause, and no caller can add a witness parameter to it. An interface satisfies its own constraint, in Go and in C#, so
the call is converted as the Go call `lib.Describe[fmt.Stringer](time.Second)` is. The value goes in through its value
adapter, a `[]S` as a new slice of adapters, and a result of type `S` is asserted back:

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/main.go:26 -->
```go
	fmt.Println(lib.Describe(time.Second), lib.Describe(own(2)), lib.Describe(time.Monday))
```

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/main.cs.target:23 -->
```csharp
    fmt.Println(lib.Describe<fmt.Stringer>(new time_DurationᴠStringer(time.Second)), lib.Describe((own)2), lib.Describe<fmt.Stringer>(new time_WeekdayᴠStringer(time.Monday)));
```

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/main.go:30 -->
```go
	a, b, s := lib.Both(time.Second, time.Hour)
```

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/main.cs.target:27 -->
```csharp
    var (a, b, s) = (lib.Both<fmt.Stringer>(new time_DurationᴠStringer(time.Second), new time_DurationᴠStringer(time.Hour)) switch { var ᴛr => (ᴛr.Item1._<time.Duration>(), ᴛr.Item2._<time.Duration>(), ᴛr.Item3) });
```

golib reads through a value adapter wherever a program asks for the value's own type, so the callee's body answers as in
Go as long as it only passes its `S` values on. The body may name `S` in a func literal's signature and as a type
argument, and the constraint may hold `comparable` beside its methods.

A body that can tell the interface from the value takes a witness from its own declaration instead, so `S` stays the
caller's type. It observes a zero value of `S` (`var s S`, `any(x).(S)`, a named result); it makes a `[]S`, a map or a
channel of `S`; it declares a type that names `S`; it converts something that holds an `S` to an interface
(`fmt.Printf("%T", &s)`); it names a method of the type parameter (`S.String`) or a type switch case (`case S:`); or it reads
the memory of an `S` through package `unsafe` (`unsafe.Sizeof(s)`, `unsafe.Pointer(&s)`, `*(*S)(p)`). A body that does one of
these through another generic function, `slices.Contains(ks, k)` with `ks` a `[]K` among them, takes it too, and so does a
function whose signature puts `S` inside a func type (`func Each[S fmt.Stringer](f func(S), s S)`):

<!-- source: src/tests/Behavioral/ForeignValueConstraintBody/lib/lib.go:49-50 -->
```go
func Count[K Keyed](xs ...K) int {
	seen := map[K]bool{}
```

<!-- source: src/tests/Behavioral/ForeignValueConstraintBody/main.go:26 -->
```go
	fmt.Println(lib.Count(lib.ID(1), lib.ID(1), lib.ID(2)), lib.Count(time.Second, time.Second, time.Minute), lib.Count(own(1), 1))
```

<!-- source: src/tests/Behavioral/ForeignValueConstraintBody/main.cs.target:24 -->
```csharp
    fmt.Println(lib.Count<lib.ID, lib.KeyedΔshapeOf<lib.ID>>((lib.ID)1, (lib.ID)1, (lib.ID)2), lib.Count<time.Duration, lib.KeyedΔshapeDyn<time.Duration>>(time.Second, time.Second, time.Minute), lib.Count<own, lib.KeyedΔshapeDyn<own>>((own)1, (own)1));
```

A generic function of a third package may stand between the two, and hand its own `S` to such a body and to an ordinary
one. Its `S` has a witness then, so C# knows no method of it, and the ordinary function gets the interface: `S`'s own
value as `any`, asserted to the constraint at run time. A nil interface stays nil.

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/lib/mid/mid.go:11 -->
```go
func Report[S fmt.Stringer](s S) string { return fmt.Sprint(lib.Size(s), " ", lib.Name(s)) }
```

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/lib/mid/mid.cs:15 -->
```csharp
    return fmt.Sprint(lib.Size<S, SΔlibꓸStringer>(s), " ", lib.Name<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>()));
```

So does a type parameter whose own constraint does not name the callee's: it has a pointer term
(`PT interface{ *T; fmt.Stringer }`), or it writes the method out, which declares an interface of its own in C#:

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/lib/hand/hand.go:48 -->
```go
func Written[S interface{ String() string }](s S) string { return lib.Name(s) }
```

<!-- source: src/tests/Behavioral/ForeignValueTypeConstraint/lib/hand/hand.cs:72-74 -->
```csharp
public static partial @string Written<S>(S s)
    where S : Written_S
{ return lib.Name<fmt.Stringer>(((any)(s).OrTypedNilOf())?._<fmt.Stringer>()); }
```

And an interface that has the constraint's methods and is another C# interface goes in through its adapter:
`hand.Written<hand.Written_S>(fmt_StringerᴠWritten_S.ᐧFrom(s))`. One whose C# declaration already leads
to the constraint, by an embed or by a structural base, keeps the call as it is: `named.Read(f)` with `f` an `fs.File`,
against `func Read[S io.Reader](s S)`.

A caller in another package names a parameter that such a function gains, so C# code that writes the type arguments of an
exported one names the witness with them, as above.

The standard library's functions keep the C# signature of the published `go.*` packages, so none gains a witness this way:
`crypto/hkdf`'s `Extract` takes a `func() H` and calls it at `hash.Hash`.

Such a function used as a VALUE is a func value that makes the same call. The key gives every use of one instantiation one
func value, as in Go:

<!-- source: src/tests/Behavioral/ForeignValueSlice/main.go:65 -->
```go
	do := lib.Do[time.Duration]
```

<!-- source: src/tests/Behavioral/ForeignValueSlice/main.cs.target:70 -->
```csharp
    var @do = global::go.golib.GoFuncValue.Of<Action<time.Duration>>("ForeignValueSlice/lib.Do[time.Duration]", [GoWrapper("Do[...]", "ForeignValueSlice/lib")] (time.Duration ᴛ0) => lib.Do<fmt.Stringer>(new time_DurationᴠStringer(ᴛ0)));
```

A value of a named func type takes the dynamic witness as another value does, `lib.Mux<H, lib.HandlerΔshapeDyn<H>>`, in a call and in a type, so
that each package names one C# type for it. A delegate has no generated method set, so the witness binds its methods from the method table that
reflect reads. (Guarded by `WitnessEveryParameter`, also under Native AOT.)
Guarded by the `ValueTypeMethodConstraint`, `ForeignValueTypeConstraint`, `ForeignValueConstraintBody` and
`ForeignValueSlice` behavioral tests (output-compared vs Go) and `shapeWitnessValuePair_test.go`.

### A constraint with a type parameter that no method names takes the dynamic witness

`type Marker[U any] interface{ Name() string }` holds in Go for a `Far[int]` at every `U`. A C# struct can implement
`Marker<U>` at one choice only (CS0695), and no one proxy class can stand for a pointer at every `U`. The struct implements it at
its first choice, its own type parameters in order, and the function takes a shape witness, which names the constraint's dynamic
witness for every other choice and for a pointer:

<!-- source: src/tests/Behavioral/UnnamedConstraintParameter/main.cs.target:143-144 -->
```csharp
    var g = NameOf<Far<nint>, @string, MarkerΔshapeDyn<Far<nint>, @string>>;
    var h = NameOf<Far<nint>, nint, MarkerΔshapeOf<Far<nint>, nint>>;
```

<!-- source: src/tests/Behavioral/UnnamedConstraintParameter/package_info.cs:198-199 -->
```csharp
    public readonly partial struct MarkerΔshapeDyn<T, U> : MarkerΔshape<T, U> { static global::System.Func<T, @string> ᴛName; public static @string Name(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛName, typeof(T), "Name")(self); }
    public readonly partial struct MarkerΔshapeOf<T, U> : MarkerΔshape<T, U> where T : Marker<U> { public static @string Name(T self) => self.Name(); }
```

In a program, a func type under a constraint of its own keeps a pair, and so does another package's value type. The pair takes
a type parameter of its own for the one that no method names. `type Gen[U any] func(U) string` has a `U` already, so the
constraint's is spelled `UΔMarker`:

<!-- source: src/tests/Behavioral/UnnamedConstraintParameter/package_info.cs:195 -->
```csharp
    public readonly partial struct GenᴠMarkerΔshape<U, UΔMarker> : MarkerΔshape<Gen<U>, UΔMarker> { public static @string Name(Gen<U> self) => self.Name(); }
```

An exported function of a library under such a constraint takes the witness from its own source, since an importer may call it
at any choice. A function whose body calls no method of the constraint has no C# clause and takes none.

(Guarded by `UnnamedConstraintParameter`, output-compared vs Go: values, pointers, func types, unexported methods, methods from
another package's embeds, a constraint at the type parameter itself and one with `comparable`, in one package and across three.)

### A generic type's pointer-core parameter that no witness carries is cast through `object`

A generic NAMED type erases its pointer-core parameter only where a shape witness is placed. Under an inline
pointer-method constraint, one is placed only where the type's own package instantiates it at a pointer.
`objectValues[T any, P interface{ *T; ObjectMarshaler }]` is the common shape that falls outside: the concrete pointer
arrives from importers, through an exported constructor that returns an interface. Its `P` stays a C# type parameter,
and its `where` clause is dropped with the pointer term, so in C# `P` reaches nothing. In Go its type set is exactly
`{*T}`, so in every instantiation `P` is `ж<T>`, and the body's two value uses convert on that fact:

<!-- source: src/tests/Behavioral/PointerCoreTypeDynamic/marsh/lib.go:38-46 -->
```go
func (os objectValues[T, P]) MarshalArray(enc *Encoder) error {
	for i := range os {
		var p P = &os[i]
		if err := enc.AppendObject(p); err != nil {
			return err
		}
	}
	return nil
}
```

<!-- source: src/tests/Behavioral/PointerCoreTypeDynamic/marsh/lib.cs:38-46 -->
```csharp
internal static error MarshalArray⁔<T, P>(/*this*/ objectValues<T, P> os, ж<Encoder> enc) {
    foreach (var i in range(len(os))) {
        P p = (P)(object)(Ꮡ(os, i));
        var err = enc.AppendObject(((any)(p).OrTypedNilOf())?._<Marshaler>()); if (err != nil) {
            return err;
        }
    }
    return default;
}
```

- A `*T` bound for `P`, whether declared, assigned, returned, stored in a field or converted with `P(&x)`, is cast
  through `object`. The cast cannot fail and changes no reference. It is applied once wherever two routes meet the same
  value. A methodless `[P *T]` on a generic type is instead constrained to `ICorePointer<P, T>`
  ([above](#a-pointer-type-set-with-one-core-type-converts-through-icorepointer)), so a `*T` bound for it is
  `P.FromBox(v)`.<!-- 2026-12-16 (P1, COORD 032755Z): the holder's field set was (P)(object)(v) until the FromBox
  arm; PointerCoreTypeDynamic/marsh lib.cs re-baselined with it. -->
- A `P` bound for a non-empty interface takes the run-time conversion an assertion uses. It reads `ж<T>`'s method set
  when it runs, so the importer's pointer-receiver methods are found there. Go's conversion cannot fail, since the
  constraint names the interface.
- The zero `P` is a nil `*T`. `OrTypedNilOf` gives it the canonical typed nil, so as the interface it is Go's non-nil
  interface over a nil pointer, and its method runs with a nil receiver.

The run-time conversion binds through the same shells a type assertion builds, and it holds under Native AOT: the row
publishes AOT and prints Go's output. <!-- 2026-12-05 (G): zap layer B seat, PointerCoreTypeDynamic published with
PublishAot (trimmed, self-contained, win-x64; a 142 MB native exe) and with the template-default publish; both matched
Go line for line. Every IL trim warning named golib or converted-stdlib code, none the row's assemblies. -->

A method CALL through such a `P` still needs a witness and is not converted. Under a named constraint, a type that an
exported generic of its package reaches is witnessed instead (the section above).

Guarded by the `PointerCoreTypeDynamic` behavioral test (two packages: element pointers that alias the importer's
slice, the interface argument, a `P` return, `P(&x)`, the typed-nil interface, `any`, and a `[P *T]` holder; values
against Go) and by `TestUnerasedPointerCoreValuesConvert` in `pointerCoreTypeDynamic_test.go` (the inline spelling,
each value use's emission, the holder's `P.FromBox`, and no double cast or double `FromBox`).

## An integer named-numeric wrapper implements the integer operator interfaces

A `[GoType num:]` wrapper (`type stringID uint64`) declares the *common* numeric operator
interfaces so it can serve a `cmp.Ordered`-shaped constraint (`IAddition`/`ISubtraction`/
`IMultiply`/`IDivision`/`IEquality`/`IComparison`/`IIncrement`/`IDecrementOperators`), and for an
integer underlying also the *integer-only* three — `IModulusOperators`, `IBitwiseOperators`,
`IShiftOperators<T, int, T>` — whose operators (`%`, `&|^~`, `<<`, `>>`) are kind-gated. Without
them a named integer type could not satisfy a converter-emitted `~integer` operator constraint:
internal/trace's `type dataTable[EI ~uint64, E any]` instantiated with `type stringID uint64` is
CS0315 on exactly those three interfaces. `InheritedTypeTemplate` *declares* the three integer
interfaces for an integer underlying (float/complex keep only the common set), on the same kind-gate
`NumericTypeTemplate` uses for the operators. `IShiftOperators` additionally requires
`operator >>>` (unsigned right shift), which the integer operator block carries; Go emits no `>>>`, but
the member is needed to satisfy the interface. Guarded by `NamedNumericOperatorConstraint` (a generic
`mix[K ~uint64 | ~int32]` applying modulus/bitwise/both-shifts on the type parameter, instantiated
with a named `uint64` and a named `int32`, values vs Go).<!-- at the fix: cleared internal/trace's 48 CS0315
(49 -> 1, the residual the unrelated ΔLabel CS0542); corpus-verified against math/big (Word), archive/tar and time
(Duration). -->

## A named-numeric wrapper is `IComparable<T>` as well as ordered by operators

Ordering has two surfaces in .NET and the wrapper carries both. `IComparisonOperators<T,T,bool>`
(above) serves a constraint lifted from `cmp.Ordered`; `IComparable<T>` is what the BCL's own
ordering binds — `Array`/`List.Sort`, `SortedSet<T>`, `Comparer<T>.Default` — and, decisively for
converted code, what golib's N-argument `min`/`max` are constrained on. (The two-argument forms take
`IComparisonOperators`, because a *type parameter* constrained by `cmp.Ordered` has no
`IComparable<T>` conversion; the `params ReadOnlySpan<T>` forms cannot, since a span element must
compare through a member, not an operator.) Without `IComparable<T>` a named numeric would bind
`min(a, b)` and fail `min(a, b, c, d)`: `min(a-got, got-a, a-got+q, got-a+q)` over
`crypto/internal/fips140/mlkem`'s `type fieldElement uint16` (its `field_test.go`) would be CS0315, "no
boxing conversion from `fieldElement` to `System.IComparable<fieldElement>`". `InheritedTypeTemplate`
declares `IComparable<T>` on the
**same kind-gate** as `IComparisonOperators` — every numeric kind except complex, which Go orders no
more than C# does — and `NumericTypeTemplate` emits its single member inside the same gated block:

<!-- illustration: not converter output -->
```csharp
public int CompareTo(fieldElement other) => m_value.CompareTo(other.m_value);
```

Forwarding to the *underlying* value's `CompareTo`, rather than writing the comparison out of the
wrapper's own `<`/`>`, is what keeps a named float on the BCL total order (NaN below everything) —
which is what makes `min` yield NaN when any argument is NaN, as Go's does. Every underlying a
`[GoType num:]` wrapper can name satisfies it: the aliases are BCL primitives, `uintptr` is a golib
struct that declares `IComparable<uintptr>` itself, and a wrapper over another wrapper picks up the
member this template gives it. The wrapper is `IEquatable<T>` and ordered,
matching the golib `uintptr` and `@string` structs, which are both. (Guarded by the
`MinMaxBuiltin` behavioral test — `min`/`max` at two and four arguments over named unsigned,
floating and signed underlyings, values vs Go; without `IComparable<T>` it is CS0315 across the three
kinds.)<!-- at the fix: CS0315 x10; the mlkem site was crypto/internal/mlkem768 in the Go 1.23/1.24 corpus. -->

## An untyped constant argument to `min`/`max` takes the call's type

Go converts an untyped constant argument of `min`/`max` to the call's type: the type of its typed
arguments, or the constant's default type when every argument is constant. golib's `min`/`max` are
generic, so C# infers `T` from the arguments as emitted, and a bare integer literal is a C# `int`. The
converter therefore casts each untyped-constant argument to the call's type wherever the bare form
would infer a different `T`:

<!-- source: src/tests/Behavioral/MinMaxBuiltin/main.go:144-145 -->
```go
x := max(u8, 1)
x += 100
```
<!-- source: src/tests/Behavioral/MinMaxBuiltin/main.cs.target:97-98 -->
```csharp
var x = max(u8, (uint8)1);
x += 100;
```

Left bare, `max(u8, 1)` infers `T = int`: `%T` prints `int32`, the value boxes as the wrong type in an
interface, and `x += 100` gives 300 where Go's `uint8` wraps to 44. With `uint32`, `uint64`, `uint` or
`uintptr` there is no implicit conversion from `int` at all, so the bare call does not compile, and
`min(s, "a")` over strings binds neither `@string` nor the literal's UTF-8 span. The cast is emitted
for every sized or unsigned integer type, `uintptr`, `string` (`(@string)("a"u8)`), every named type
(`(fieldElement)1`), and an all-constant `int` call, whose literals would infer `int32` where Go's
default type is `int`: `max((nint)1, (nint)2)`.

The bare form is kept wherever it already infers the call's type, so that output reads as the Go does:
the float types (the literal carries the context's `F` or `D` suffix), `int32` and `rune` (a C#
integer literal is an `int`), and `int` or `int64` beside a typed argument when every constant fits in
an `int`, which then widens to `nint` or `long`. The same arm casts a NAMED untyped constant argument,
which renders as its `UntypedInt` static (see
[Named Numeric Types and Constant Contexts](named-numeric-types.md)).

Guarded by: `MinMaxBuiltin` (each shape prints `%T` and `%v` against Go: int8 through uint64,
uintptr, int and uint, float32 and float64, a mixed float/int constant, strings, the three named
kinds, all-constant calls, and a later wrap in `uint8`).

## Lifted shift constraint uses the BCL shape `IShiftOperators<T, int, T>`

The lifted Integer operator set constrains shifts as `IShiftOperators<T, int, T>` — the shift **count** is `int`, not the type parameter. Every [BCL](../Glossary.md#bcl) binary integer implements exactly that shape (`IShiftOperators<TSelf, int, TSelf>`); only C# `int` itself happens to also satisfy the self-typed form, so a self-typed constraint would make every non-`int` instantiation fail (CS0315 — strconv's `bsearch[S ~[]E, E ~uint16 | ~uint32]` on `ushort`/`uint`). The shape is also exactly what emitted bodies need: the converter coerces every shift count to `int` (`x << (int)(k)`), so a generic body can only ever perform `T << int`. The generated named-constraint interface template (`Integer` in go2cs-gen) and its dynamic-conversion placeholder shift operators use the same `int`-count shape, keeping the two emitters consistent. (Guarded by the `GenericTypeInference` extensions `bsearchLike`/`halve` — `~uint16 | ~uint32` instantiations with a shift on the type parameter, values vs Go.)

## Builtins over constrained slice type parameters

golib's builtins carry **interface-typed overloads** so a value held as a constrained type parameter (`S ~[]E`, boxed to its `ISlice<E>` constraint) binds directly: `copy(ISlice<T1> dst, ISlice<T2> src)` (plus an `ISlice<byte>`/`@string` form), `clear(ISlice<T> s)`, and two-argument `min`/`max` constrained on `IComparisonOperators` (Go's `cmp.Ordered` lifts to operator interfaces; a constrained `E` has no `IComparable<E>` conversion). **All four `min`/`max` overloads PROPAGATE NaN**, which is Go's own spec rule — if any argument is a NaN the result is a NaN — and which neither natural C# spelling gives for free: the operator form `x < y ? x : y` answers the NON-NaN side whenever the NaN sits on the left, because every C# comparison involving a NaN is false; and the params form's `IComparable<T>` total order sorts NaN BELOW everything, which happens to be Go's answer for `min` and is the OPPOSITE of Go's answer for `max`. Both test explicitly, through one shared per-`T` fact (`builtin.OrderedFacts<T>`) that classifies the floating kinds — the two BCL primitives, and the generated single-field `/*num:floatNN*/` wrapper a NAMED Go float becomes, recognized by walking that one field so a wrapper-over-a-wrapper resolves for free. The gate is a `static readonly` per closed `T`, so it folds at JIT time and no integer instantiation pays for it, and the fact carries a same-width reinterpret rather than an operator because `CompareTo`/`Equals` cannot see a NaN at all (`double.NaN.CompareTo(double.NaN)` is 0 and `double.NaN.Equals(double.NaN)` is true, both by BCL design). Measured by `slices`' `TestMinMaxNaNs`, which replaces each element of a float64 slice with NaN in turn and requires `slices.Min` AND `slices.Max` to propagate it; guarded by `GolibTests.OrderedMinMaxNaNTests`, which holds all four overloads including a named-float wrapper. The box wraps the same backing array, so interface writes land in the caller's storage — `copy`/`clear` into an `S` are true write-throughs (span windows, memmove semantics for overlap). Overload resolution keeps concrete calls on the exact `slice<T>` overloads (an exact parameter beats a boxing conversion), so nothing outside generic bodies changes.<!-- at the fix: cleared ~37 of the slices package's constraint seams. --> (Guarded by the `GenericTypeInference` extension `CopyClearMinMax` — copy into and clear through constrained values, write-through verified by value vs Go.)

**S-preserving sub-slice and append.** Go's sub-slice of a named slice type yields the *same named type sharing the same backing* — pdqsort's recursion depends on it (`pdqsort(s[:mid])` with `s S`). The `ISliceWrap<TSelf, T>` static-abstract factory (`TSelf Wrap(in slice<T> source)`) supplies the non-copying reconstruction: `slice<T>` implements it as identity, every generated named-slice wrapper wraps the window in its own type, and the `~[]E` where-clause carries it (`ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>`). A sub-slice of a constrained type parameter emits golib's `subslice<S, E>(s, lo, hi)` (type arguments explicit — `E` is constraint-only) which routes `S.Wrap(window.Reslice(…))`; the new `slice<T>(ISlice<T> view)` constructor SHARES storage (unboxes a `slice<T>`, reconstructs any other implementer from its source array and window). `append` on a constrained value binds golib's `append<S, T>(S, params ReadOnlySpan<T>)` (S from the first argument, T from the span — fully inferrable) and wraps the result back to S; its body routes to the core `slice<T>.Append` directly, since a recursive `append(…)` call would resolve back to itself (`slice<T>` satisfies the constraints). The named-slice WRAPPER template's sub-slice members likewise route through the wrapped `m_value` (sharing); routing them through `ToSpan()` would hand out *detached copies*, a silent write-through divergence for named slice types generally. (Guarded by the `GenericTypeInference` extensions `SumHalves` — recursion over sub-slices of S with a write through the deepest view, verified against the caller's array — and `AppendKeep`.)
**No bound of a constrained sub-slice is a SENTINEL.** An omitted LOW is emitted as the `0` it means (Go's `s[:h]` *is* `s[0:h]`, so no overload is needed), and an omitted HIGH selects a two-argument `subslice<S, E>(s, low)` overload. With `-1` standing for "omitted", `s[i:]` and `s[i:-1]` would be the identical call at the boundary, so no golib logic could separate them, and clamping a negative low to 0 would make `slices.Insert(s, -1, …)` and `slices.Replace(s, -1, 2, …)` — whose bodies OPEN with `_ = s[i:]` and `_ = s[i:j]` as their bounds check — silently succeed where Go panics. `subslice3` needs no companion — Go's grammar requires the high bound in a full slice expression — and all three route `slice<T>.Reslice` directly rather than the `slice()` extension, whose own `-1` defaulting convention would re-open the collision one layer down. `subslice` is emitted only for type-parameter receivers. **Residual:** the ORDINARY (non-type-parameter) path emits `s[Low..]`, whose `int`→`Index` conversion throws `ArgumentOutOfRangeException` for a negative bound — a .NET exception, not a Go panic, so it is neither `recover`-able nor contained the way `RuntimeErrorPanic.SliceBoundsOutOfRange` is; and `SliceExtensions.slice`'s `-1` default collides at exactly `-1` for the three-index form. (Measured by `slices`' `TestInsertPanics` and `TestReplacePanics`; guarded by `GolibTests.ConstrainedSubsliceBoundsTests`, which holds the negative, out-of-range, valid and backing-shared cases together.)
<!-- history (2026-08-26): the omitted-high form travelled as high = -1 and the omitted-low form as low = -1, and the
method clamped every negative low to 0; the remedy's corpus footprint was core/slices/{slices,iter}.cs and two
behavioral goldens. At the time neither residual was reachable from a banked row. -->

Every generated named-slice wrapper also implements the non-generic `IArray` surface explicitly. The public typed `Source` remains `T[]` for the concrete wrapper, but the interface member is emitted as `Array IArray.Source => ((IArray)m_value).Source!;`, matching golib's `IArray.Source` contract and keeping `len(IArray)`, element-address helpers, and interface-typed builtins bound to the wrapper. Pointer elements use the same form, e.g. `type queue []*item` emits `ISlice<ж<item>>` plus the explicit `Array IArray.Source` member. (Guarded by `NamedSlicePointerElements`.)

**A slice or map set's element is named as its own type.** The element, key or value in the `ISlice` or `IMap` constraint renders from the Go type, so one that this package declares keeps its plain name: `[S ~[]Shape]` converts to `ISlice<Shape>, ISupportMake<S>, ISliceWrap<S, Shape>`, and `[M ~map[[2]int]string]` to `IMap<array<nint>, @string>`. (Guarded by `TypeParamLocalElement`.)

**A composite literal of a type parameter's own type.** Go lets a generic function write `S{e}` with `S ~[]E`. C# has no collection initializer for a type parameter. The literal converts as one of the core type, and the parameter's own `Wrap` gives it the type `S`: `S.Wrap(slice<E>([e]))`. A map literal `M{"k": v}` with `M ~map[K]V` converts to `builtin.MapToType<M, K, V>(new map<K, V>{["k"u8] = v})`. An empty literal is empty and not nil, as in Go, so `M{}` converts to `make<M>()`. golib's `make<T>` always calls the type's own `Make`, because `new T()` on a defined map type is a nil map. (Guarded by `TypeParamCompositeLit`.)

An array literal `A{x, y}` with `A ~[2]T` goes through golib's `ArrayToType<A, T>`. The core type's literal has the length the constraint states, so it is right where `A` is an unnamed array too, whose C# type carries no length, and `A{}` has two elements:

<!-- source: src/tests/Behavioral/TypeParamArrayLit/main.cs.target:26, 35, 41 -->
```csharp
{ return builtin.ArrayToType<A, T>(array<T>([x.ΔCopy(), y.ΔCopy()])); }
…
{ return builtin.ArrayToType<A, nint>(new nint[]{}.array(2)); }
…
{ return builtin.ArrayToType<A, @string>(new golib.SparseArray<@string>{[2] = "c"u8, [0] = "a"u8}.array(3)); }
```

Where the element is itself an unnamed array, `T` = `[2]int`, C# has the length in the value alone, and an element that the literal leaves out has none to be built with. An unexported generic function takes it from the array-dims companion, as `[2]T{x}` does. Elsewhere `ArrayToType` gives it the length of an element that is there, and a defined `A` knows its own. A literal that has the length nowhere (`A{ {}, {} }` with `A ~[2][2]T`), or that leaves out a struct or a named generic array holding a `T`, panics by name: `refuseUnsized: true`, or `builtin.RefuseUnsized<T, A>(…, true)` around it. In a function with a companion the condition is `Tᴀ.Dims.Length == 0`, which holds where an exported generic function calls it with a parameter of its own. An empty literal `A{}` is not refused, and is as `[2]T{}` is.

(Guarded by `TypeParamArrayLit`, output-compared against `go run`, and by `TestArrayLiteralOfATypeParameterSizesOrRefusesWhatItLeavesOut`.)

A type parameter that stands for a pointer has such a literal where the element's type is left out: `map[string]P{"a": {f: 1}}` with `P ~*S` means `&S{f: 1}`. It converts as the pointer's own literal, `Ꮡ(new S(f: 1))`, which is the whole value where `P` is erased to the pointer, and goes through `P.FromBox(…)` where it is not. (Guarded by `ElidedPointerLiteral`, red at its base with CS0144 and CS0304.)

**S where `[]E` is expected.** Go assignability lets a named-slice-typed value pass where the unnamed `[]E` is expected (`rotateRight(s[m:i], …)`, `pdqsortOrdered(x, …)`); the converter materializes such an argument through the SHARING `slice<T>(ISlice<T>)` constructor — `pdqsortOrdered(new slice<E>(x), …)` — a cast cannot apply (interface-constrained source; C# forbids user conversions from interfaces). The constructor unboxes a boxed `slice<T>` directly and otherwise takes the implementer's full-window interface sub-slice, which every golib implementer returns as a boxed shared `slice<T>` — NOT `Source`, which materializes a detached copy (caught by the write-through gate: the helper's write must land in the caller's array). The 3-index form on a constrained value emits `subslice3<S, E>`, and a constrained spread (`append(s, v.ꓸꓸꓸ)` — a `Span<E>`) binds an exact `params Span<T>` twin of the constrained append (betterness otherwise picked the legacy `params T[]` candidate with `T = Span<E>`, a ref struct as type argument — CS9244). (Guarded by the `GenericTypeInference` extension `PassSlice` — S passed to a concrete `[]E` helper, write-through verified by value vs Go — and by the `ConstrainedSliceParamInPlace` behavioral test, which drives a *full in-place mutation* through the materialized `slice<E>` — an element reversal and a real insertion sort mirroring `slices.Sort`/`SortStableFunc` and `internal/fmtsort`'s make+append-built `SortedMap` — over plain, named, and `[]string` sequences, asserting the caller observes the reordering. A detached copy would leave the caller's slice untouched.)

**Explicit `[]E(x)` conversion of a `~[]E` type parameter.** The *explicit* twin of the assignability case above — Go that spells out the slice conversion (`reverse([]E(x))`, `x` of type `S ~[]E`) rather than relying on assignability — takes a different converter path. `isTypeConversion`'s `*ast.ArrayType` arm rejects it (a type parameter's `Underlying()` is its constraint *interface*, not `[]E`, so the identical-underlyings gate fails), and the general call assembly would render `slice<E>(x)` — the golib *array-only* builtin `slice<T>(T[])`, which the `ISlice<E>`-typed source `S` cannot satisfy (CS1503). The converter therefore intercepts this shape in the general call path (mirroring the sibling `string|[]byte`-union `[]byte(x)` special case at `convCallExpr.go`): when the conversion target is a slice-type literal and the sole argument is a `*types.TypeParam` with a `~[]E` slice core (`typeParamSliceCore` — the *same* recognizer the implicit path uses), it emits the SHARING `new slice<E>(x)` constructor, so explicit and implicit `~[]E`→`[]E` conversions land identically on the sharing ctor and preserve Go's slice-conversion aliasing. Genuine conversions are untouched: named-slice casts (`[]CaseRange(special)`) take the `isTypeConversion` cast path; string/nil sources are not type parameters; the `string|[]byte` union is handled by the block just above (`typeParamSliceCore` is nil for it). <!-- at the fix: output-neutral, every one of 1696 stdlib .cs files byte-identical across an old-vs-fixed reconvert, the behavioral corpus unchanged. --> (Guarded by the `ConstrainedSliceParamInPlace` behavioral test's `explicitReverseSeq` case — `reverse([]E(x))` over plain and named `~[]E` sources.)

**S put where a field, an element or a channel holds `[]E`.** The same constructor converts it, so the field shares its
backing with `s`. A map takes `AsMap()`:

<!-- source: src/tests/Behavioral/TypeParamWideIndex/main.go:147 -->
```go
	return box[E]{v: s}, &box[E]{s}, pair[S, E]{slice: s, v: s[1:]}
```

<!-- source: src/tests/Behavioral/TypeParamWideIndex/main.cs.target:231 -->
```csharp
    return (new box<E>(v: new slice<E>(s)), Ꮡ(new box<E>(new slice<E>(s))), new pair<S, E>(Δslice: s, v: new slice<E>(builtin.subslice<S, E>(s, 1))));
```

`markSliceIntoTypeParamSlots` records these slots once per file, and `convExpr` converts the value there. (Guarded by
`TypeParamWideIndex`.)

**An untyped-int literal in a `~[]E`-locked type-parameter slot is cast to the resolved element type.** A bare untyped-integer literal passed where the parameter is the **element type parameter `E` of a sibling `~[]E`-constrained type parameter** — `Index[S ~[]E, E comparable](s S, v E)` called `Index(s, 2)`, or the variadic element of `Insert[S ~[]E, E any](s S, i int, v ...E)` called `Insert(b, len(b)-1, 0)` (the `slices` shape) — drives C# generic inference from the *literal's own C# type*. Go infers `E` from `S`'s core type (`[]int` → `E` = Go `int` → `nint`), but C# has **no analogue for `~[]E` core-type inference**: the emitted `where S : ISlice<E>` does not flow `S`'s concrete element to `E`, so C# infers `E` SOLELY from the value literal. A bare C# int literal is `System.Int32`, so `Index(s, 2)` with `s []int` would make C# infer `E=int`, and `slice<nint>` would then fail the `~[]int` constraint — `CS0315` (no boxing conversion `slice<nint>`→`ISlice<int>`), `CS0411` (inference failed), or `CS1503` (arg conversion). go/types has already resolved the literal to `E`'s instantiation (`Info.Types[lit].Type` — `int` for the `[]int` caller, `byte` for a `[]byte` caller, `int64`→`long`, `uint`→`nuint`, …), so `convCallExpr` emits the literal AT that C# type via the shared `castArgToType` plumbing: `Index(s, (nint)2)`, `Insert(b, len(b) - 1, (byte)0)`. The **sibling-lock gate** (`typeParamIsSliceElementOfSibling`) is what keeps the footprint minimal and correct: the cast fires ONLY when the parameter's type parameter is the slice-element of another type parameter's `~[]E` constraint — the one shape C# cannot infer. Everything C# already infers correctly is left with its bare literal: a **freely-inferred** type parameter (`First[T any](v ...T)` — `T=int32` satisfies `any`, and the value is identical), one **determined directly by another argument** (`setThrough[P *T, T any](p P, v T)` — C# infers `T` from the pointer), and an **explicitly-instantiated** call (`NewOption[nint](42)` — the type argument is already pinned). A resolved **`int32`/`rune`** kind is skipped even inside the gate (a bare int literal already IS `System.Int32` — the `[]int32` element case stays a plain literal), and a value `convBasicLit` already casts (`(nint)…L` for an out-of-int32 constant) is not double-wrapped (the `wholeExprIsCastOfType` skip in `convExprList`). The literal-constant test reuses `isUntypedNumericConstArg`, the same recognizer the `append`-element and narrow-int casts key off, so a *tightened* local const — already declared at its concrete type — is excluded. The whole `slices`-package `Index`/`Insert`/`Replace`/`Contains`-family value-argument seam depends on it.<!-- at the fix: cleared the entire CS0315 cluster in the slices test host (53 -> 40 residual errors, the remainder unrelated classes); zero drift on the behavioral corpus. --> (Guarded by the `GenericUntypedIntArg` behavioral test — `Index`/`appendAll` over `[]int`, a named `numbers []int`, `[]byte`, and `[]int32` element types with bare int-literal args; the `[]int32` case proves the no-cast arm.)

**Range-over-func on named/generic Seq types, in the `foreach` form.** Most range-over-func loops convert to a call of the iterator ([A range-over-func loop converts to a call of its iterator](labels-and-loop-variables.md#a-range-over-func-loop-converts-to-a-call-of-its-iterator)); this rule is the emitted form of a loop that rule keeps. Such a `for v := range seq` (and the two-value `for k, v := range seq2`) on an `iter.Seq[E]`-shaped value emits through golib's yield-adapting `range()` overloads. Three pieces make the named/generic form work: detection unwraps the type's `Underlying()` (a defined or instantiated func type is a `Named`, not a bare `Signature`); a NAMED func type renders as a C# *delegate*, which has no conversion to the overloads' `Action<Func<…>>` parameter — its method GROUP does, so the emission appends `.Invoke`; and because C# cannot infer a type parameter from a method group's parameters, the element types are spelled out from the yield signature: `foreach (var v in range<nint>(count(3).Invoke))`. `break` inside the body ends the foreach, which cancels the adapter's producer — the yield function receives `false`, matching Go's semantics; a two-value `range<K, V>` overload adapts pair-yields onto the tuple machinery. An adjacent gate: a call's result being a generic instantiation adds explicit type arguments only for conversions and GENERIC callees (`NewOption<nint>(42)` — an untyped-const arg would infer C# `int` where Go infers `nint`), never for a plain function returning a generic named type (`countdown<nint>(5)` is CS0308). (Guarded by `RangeFuncLoweredCaptures` — `keptDefer` and `keptPark` range a named `Seq[V]` in the `foreach` form, values vs Go; the `GenericTypeInference` extensions — a generic `Seq[V]` ranged with `break` and a two-value `KVSeq[K, V]` — guard the same named types in the call form.)

**An EXPLICITLY-instantiated generic function through a package selector renders its type arguments once.** Go's `pkg.Func[T](…)` is an `IndexExpr` (or `IndexListExpr` for `pkg.Func[K, V]`) whose base `X` is the selector `pkg.Func`. `convIndexExpr`/`convIndexListExpr` renders the `[T]` as `<T>` itself. But the base is *also* a generic-function value, and `convSelectorExpr` spells a generic function's inferred type arguments when it appears as a method-group **value** (the `slices.SortFunc(all, slices.Compare)` path, needed because C# can't infer a method group's type parameters), so appending there too would produce `pkg.Func<T><T>()` — CS1525 (`reflect.TypeFor[X]()` → invalid expression term), CS0119 (a plain-return generic like `saferio.SliceCap[T]`), or CS8124 (`<T>()` parsed as a one-element tuple), across encoding/gob, xml, asn1, json, text/template, database/sql/driver, debug/macho·pe·elf, and unique. The index expression therefore converts its base with a `suppressGenericTypeArgs` context flag, so `convSelectorExpr` skips the value-path append when it is the base of an explicit instantiation (the standalone method-group-value case carries no flag and appends). A *local* generic function (`Func[T]()`, base is an `Ident` not a selector) never hit this, since only `convSelectorExpr` appends. (Guarded by the `CrossPkgUser` extension — `CrossPkgLib.Wrap[int](5)` (IndexExpr) and `CrossPkgLib.Pair[string, int](…)` (IndexListExpr), both rendering single type-argument lists, output vs Go.) <!-- at the fix: ~67 errors. -->

## A `~chan E` type parameter takes the `IChannel<E>` surface

A type parameter whose type set is a channel (`[C ~chan E, E any]`, or a named constraint over one such as
`interface{ ~chan E }`) is constrained to `IChannel<E>, ISupportMake<C>`, as the plain `chan E` constraint is. Its
operations cannot use the forms a concrete channel takes, which need a `channel<T>` (or a named-channel wrapper) and do
not bind a type parameter, so each goes through the interface: a send is `c.Send(v)`, a receive `c.Receive()` and the
comma-ok receive `c.Receive(ꟷ)`, `close(c)` is `c.Close()`, and `range c` names the element type
(`foreach (E v in c)`), since `IChannel` enumerates as the non-generic `IEnumerable`. `len`, `cap` and `make(C, n)` bind
golib's `IChannel` and `ISupportMake` overloads unchanged.

<!-- source: src/tests/Behavioral/ApproxChanConstraint/ApproxChanConstraint.cs.target:23-32 -->
```csharp
public static E Recv<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return c.Receive(); }

public static (E, bool) RecvOk<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{
    var (v, ok) = c.Receive(ꟷ);
    return (v, ok);
}
```

The typed receive and its comma-ok twin are default members of `IChannel<T>`. `channel<T>` and every generated
named-channel wrapper implement them with their own public `Receive()` and `Receive(bool)`; the defaults are a fallback
through the untyped `ChanRecv`, and they are defaults rather than abstract members so the interface stays additive.
The channel core is found by `typeParamChanCore`, the twin of `typeParamSliceCore` and `typeParamMapCore`, reading the
type set through its named terms. (Guarded by `ApproxChanConstraint`: send, receive, comma-ok, `len`/`cap`, `close`
A comparison with `nil` takes golib's one nilness rule, `GoReflect.IsNilGoValue(c)`, as a pointer-term type parameter's
does. A `select` and a conversion take the channel itself ([next section](#a-map-or-a-channel-goes-into-a-type-parameter-over-it-and-out-again)). through a named constraint and deferred and spawned, `range`, `make(C, n)` a fan-in and `nil` comparisons, over a defined channel type and `chan string`, values
vs Go.)<!-- 2026-12-01 (R, P6's C2, COORD 07:46:56Z): census 0 sites in the standard library on five targets with tests
and in the nine nugetgo modules, otel, logrus and testify; the two IChannel<T> defaults were accepted as additive. -->

### A map or a channel goes into a type parameter over it, and out again
`M(in)`, `return in` and `var m M = in` with `M ~map[K]V` make an `M` that shares the map, as Go's do. C# has no conversion to a type parameter. golib's `MapToType` and `ChanToType` give the plain value the parameter's type, and a defined type's wrapper is a struct over that one value, so nothing is copied. They need no clause beyond the parameter's own. The way out is `AsMap` and `AsChannel`, members of `IMap` and `IChannel`. A directional target is stamped after it, and a `select` case takes the channel as its operand:

<!-- source: src/tests/Behavioral/TypeParamMapChanConversion/main.cs.target:15-17, 32, 156, 147, 182-183 -->
```csharp
internal static M conv<M, K, V>(map<K, V> @in)
    where M : /* ~map[K]V */ IMap<K, V>, ISupportMake<M>, new()
{ return builtin.MapToType<M, K, V>(@in); }
…
{ return m.AsMap(); }
…
{ return builtin.ChanToType<C, E>(c); }
…
{ return c.AsChannel().AsRecvOnly(); }
…
    var cᴛ1 = c.AsChannel();
    switch (builtin.trySelect(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
```

Under the experimental M:N scheduler (`GO2CS_MN=1`), a send or a receive through such a type parameter outside a `select` does not park: it is a plain call, and the goroutine keeps its thread until it returns ([Async twins](../AsyncTwins.md)).

(Guarded by `TypeParamMapChanConversion`, output-compared against `go run`, and by `TestMapAndChannelIntoTypeParameter` and `TestChanTypeParamSelectAndConversion`.)

## A type parameter constrained to a func type is a delegate, and its conversions are written out

`[F ~func(int) int]` stays a C# type parameter, `where F : Delegate`, so a named func type passed for it keeps its identity:
`%T` names it and its methods are found. C# gives such a parameter no call, and no conversion to or from the func type.
Go writes neither. `makeFuncTypeParamConversionsExplicit` (`funcTypeParams.go`) therefore writes each conversion Go makes
into the syntax tree before anything reads it, at a call, a `range`, an assignment, a declaration, a result, an argument, a send
and an element, and golib's `GoFuncConversion.As` is the one form of all of them and of the ones the program writes:

```go
func back[F ~func(int) int](n int) F {
	return func(v int) int { return v + n }
}
```
<!-- source: src/tests/Behavioral/ConstraintFuncType/main.cs:32-36 -->
```csharp
internal static F back<F>(nint n)
    where F : /* ~func(int) int */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<F>(new Func<nint, nint>([GoFunc("back[...].func1")] (nint v) => v + n));
}
```
The same in an iterator, whose own `range` is over the type parameter:
```go
func Filter[T any, I ~func(func(T) bool)](seq I, keep func(T) bool) I {
	return func(yield func(T) bool) {
		for v := range seq {
```
<!-- source: src/tests/Behavioral/ConstraintFuncType/lib/lib.cs:7-13 -->
```csharp
public static I Filter<T, I>(I seq, Func<T, bool> keep)
    where I : /* ~func(func(T) bool) */ global::System.Delegate
{
    return global::go.golib.GoFuncConversion.As<I>(new Action<Func<T, bool>>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Filter[...].func1")] (Func<T, bool> yield) => {
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var iᴛ1 in range(global::go.golib.GoFuncConversion.As<Action<Func<T, bool>>>(seq), loopᴛ1)) {
            var v = iᴛ1.ΔCopy();
```

`As` returns the value itself where it already is the target's delegate, which every unnamed func type is, and otherwise a
delegate of the target type over the same method, so `runtime.FuncForPC` names the Go function; nil stays nil. A union of func types
of different signatures takes the same clause and no conversion, since Go calls no such value.

**Methods beside the func type** (`[F interface{ ~func(int) int; Name() string }]`). A delegate implements no interface, so the lifted
interface says the methods alone, the clause stays `Delegate`, and a [shape witness](#a-self-referential-constraint-takes-a-shape-witness-where-a-t-is-held)
calls them, as it does for a named func type under a constraint with methods only:

<!-- source: src/tests/Behavioral/FuncConstraintForms/methods/methods.cs:36-41 -->
```csharp
internal static partial @string inline<F, FΔinline_F>(F f)
    where F : /* interface{~func(int) int} */ global::System.Delegate
    where FΔinline_F : struct, inline_FΔshape<F>
{
    return FΔinline_F.Name(f) + fmt.Sprint(global::go.golib.GoFuncConversion.As<Func<nint, nint>>(f)(1));
}
```

**Another type beside the func type** (`[F int | func() int]`) has nothing in C# that both are, and `new()` admits no delegate, so the
parameter has no clause; the constraint stays as a comment. Go allows little on such a value: it is passed, stored, compared with nil and
taken apart through `any`.

**A struct or interface written in the func type** (`[F ~func(struct{ N int }) int]`) is one Go type with the one that a func literal
passed for `F` writes, so both take one C# type (`collectSharedAnonTypes`).

**Several values at once** (`n, f = two()`, with `two() (int, func() int)`) have no expression that holds the one to convert. The
conversion is written around the call, for an assignment, a declaration, a `return`, an argument list and a form that says `ok`:

<!-- source: src/tests/Behavioral/FuncConstraintForms/several/several.cs:22 -->
```csharp
    (n, f) = ((Func<(nint, Func<nint>), (nint, F)>)(ᴛ => (ᴛ.Item1, global::go.golib.GoFuncConversion.As<F>(ᴛ.Item2))))(two());
```

A `range` clause that assigns to such a variable, `for i, f = range fs`, ranges over variables of its own and assigns from them where
the body begins. (Guarded by `ConstraintFuncType` and `FuncConstraintForms`, values vs Go.)
<!-- C4, 2026-12-28, claude/c4-fix-func-constraint-forms (issue 141): these four were refused by name (GO2CS2025). -->

## A type set is read through its named terms
Every question the converter asks of a type parameter's set (is it integer, numeric with a float, string, string or `[]byte`, a slice, a map) is answered from the set's terms as Go forms them. A term that is itself a named constraint, as in golang.org/x/exp/constraints (`type Integer interface{ Signed | Unsigned }`, `type Number interface{ Integer | Float }`), or an embedded one (`interface{ Ints }`), gives its own terms; `comparable` and a method-only interface give none. So `Number` reads as a numeric set with a float, exactly as `~int | ~float64` does:
```go
type Number interface{ Integer | Float }
func isZero[T Number](v T) bool { return v == 0 }

type Ints2 interface{ Ints }
func head[S Ints2](s S) int { return s[0] }
```
<!-- source: src/tests/Behavioral/NestedConstraint/main.cs:45-123 -->
```csharp
internal static bool isZero<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(0)); }
…
internal static nint head<S>(S s)
    where S : /* Ints2 */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{ return s[0]; }
```
Without it the comparison bound `AreEqual(object, object)`, whose dynamic-type check answered false where Go answers true, and the set's literals, conversions, slices and maps did not compile.

A conversion out of a set that admits a float, `int(v)` or `U(v)` between two numeric type parameters, depends on the source's kind, which only the instantiation knows: a float truncates toward zero, while an integer must keep every bit a route through `float64` would lose. Both, and a conversion to a NAMED numeric type such as `time.Duration(v)`, go through golib's `builtin.ConvertNumeric<TTo, TFrom>(v)`, which reads the source by its kind once per type: the built-in kinds by type, and a defined numeric type by what its go2cs-gen wrapper's own conversions do. A variable converted into such a set, `T(n)`, takes `ConvertToType<T>` with the operand widened to `long`, `ulong` or `double`; a `uintptr` operand widens to `ulong` through its implicit `nuint` operator, as a narrow unsigned one does, since a plain cast of it to the type parameter does not compile (CS0030).

Guarded by `NestedConstraint` (x/exp's Integer, Ordered and Float and a user Number, at int, int8, uint64, float32, float64, a defined int and a defined float; slice and map sets and a string-or-bytes set through named terms; `int(v)`, `int8(v)` and `U(v)` across the instantiations, including an int64 beyond 2^53; `time.Duration(v)`, `Count(v)` and `Celsius(v)`; output-compared against `go run`) and by `TypeParamNumericConversion` (an `int`, a named float, a named integer, a `uintptr`, a `float32` and a `uint64` converted into a float-admitting set; `U(x)` between two such parameters at every pairing of sign, width and kind; conversions out to `int`, `uint8`, `float32` and `float64`; output-compared against `go run`).
<!-- 2026-11-30 (C1, COORD ruling 23:03:04Z, from P3 224559Z item A and 224713Z). One walk, constraintTermTypes
     (convSliceExpr.go), asked by every type-set predicate, and type-set slice/map arms in getGenericDefinition for a set
     with no `[]`/`map[` in its text. Census (go/types): std 0 on windows, linux and darwin amd64; in the behavioral tree
     GenericTypeInference, GenericFuncCall and PointerCoreConstraints reach a nested set and transpile byte-identical. -->

### Several lines of a constraint are intersected
`interface{ ~complex128 | ~string; Cplx }` holds the types that both lines admit, `~complex128` alone. `constraintTermTypes` forms that intersection with Go's rule for `~T` and `T`, and the lifted operators are those of the types that are left:

<!-- source: src/tests/Behavioral/ConstraintIntersection/main.cs.target:18-23 -->
```csharp
partial interface Narrowed<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex128 | ~string
    // Derived operators: +, ==, !=
    //  Type constraints: Cplx
    // Derived operators: +, -, *, /, ==, !=
}
```

<!-- source: src/tests/Behavioral/ConstraintIntersection/main.cs.target:96-98 -->
```csharp
internal static T arith<T>(T v)
    where T : /* Narrowed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(2) + builtin.ConvertToType<T>(1) - quo(v, builtin.ConvertToType<T>(k)); }
```

Read as one list, the string took the arithmetic operators away and left the constant a plain number, which compared as false. Lines with nothing in common keep their list: no type argument meets such a constraint, and no terms at all would read as a constraint that admits every type.

Guarded by `ConstraintIntersection`, output-compared against `go run`, and by `TestConstraintTermsIntersect`.

## Integer type-parameter conversions route through golib (the `E(100)` family)

C# has no cast to or from a type parameter, so the Go conversions in `rand.N[Int intType]` — `Int(x)`, `uint64(n)` — and an untyped constant compared against the parameter (`n <= 0`, which Go types AS `Int` but C# leaves as `int`, unacceptable to the lifted `IComparisonOperators<Int, Int, bool>`) have no direct C# form (CS0030/CS0019). Three coordinated pieces, gated on a constraint whose every type-set term has an **integer underlying** (`typeParamIsInteger`): a conversion **to** the parameter emits golib's runtime-typed `ConvertToType<Int>(…)` (typeof-dispatch that JIT-folds to a single branch per instantiation; signed kinds sign-extend, unsigned zero-extend — Go's exact conversion semantics; a `/*num:**/` wrapper instantiation goes through the `IGoNumericWrapper<T>` members go2cs-gen gives it, below); a conversion **from** the parameter to a basic integer emits `ConvertToUInt64<Int>(n)` (plus a plain numeric cast when the target is not `uint64`); and a **constant operand** of a binary op against the parameter materializes via `ConvertToType<Int>(0)` — except a SHIFT count, which Go types independently and the emission already coerces to `int`. Result: `if (n <= ConvertToType<Int>(0)) … return ConvertToType<Int>(ConvertToUInt64<Int>(n) / 2);`. (Guarded by the `GenericTypeInference` extension `halveN` — `~int32 | ~int64` with the compare, both conversions, and a negative value proving sign-extension, values vs Go; math/rand/v2's `N` takes this path.)

### A float converted to an integer type parameter takes gc's answer for the process's architecture

`T(value.(float64))` with `T ~int32` emits the same
`ConvertToType<T>(value._<float64>())`, and golib's `double` overload decides it. An in-range value truncates
toward zero, as Go's float-to-integer conversion does. An out-of-range value or NaN is implementation-defined in
Go, and gc's answer differs by GOARCH, so golib gives the answer for the architecture the process runs on:
- **amd64** (and any architecture not measured): the 64-bit kinds read CVTTSD2SQ's "integer indefinite"
  (`long.MinValue`), int32 reads CVTTSD2SL's (`int.MinValue`), and the unsigned 64-bit kinds take gc's split at 2^63.
- **arm64**: FCVTZS and FCVTZU saturate and NaN reads 0. int64 and int32 clamp, and the unsigned 64-bit kinds clamp
  to [0, MaxUint64], so `uint64(-1.9)` is 0 on arm64 and MaxUint64 on amd64.

On both, the 8- and 16-bit kinds keep the low bits of the int32 result and uint32 the low bits of the int64 one,
because gc converts them through those widths. A C# cast would saturate the narrow kinds, which matches neither.
A `float32` argument widens to `double` exactly and converts the same, and a named integer wrapper
(`type count int32`) converts to its underlying kind first. The integer overloads keep every integer argument,
because `long` and `ulong` are better conversion targets than `double`. Guarded by the `TypeParamFloatConversion`
extension (in-range values only, which agree on every architecture, over every integer kind and a named wrapper,
values vs Go) and GolibTests' `TypeParamFloatConversionTests`: gc's amd64 table (38 values over 11 kinds), both
architectures' tables (15 out-of-range values each), the host's own architecture through `ConvertToType<T>`, and the
binding and wrapper arms.
<!-- 2026-11-10, TS readiness C36: at master 38caf3558a the repro failed CS1503 ('double' to 'ulong'). amd64 is
go1.26.10 linux/amd64 output for int(f) ... uintptr(f), identical direct and through a type parameter. arm64 is
go1.26.10 darwin/arm64 on a hosted osx-arm64 runner (os-matrix behavioral-smoke run 42857184743, the
FloatToIntArchProbe program on the never-merged claude/c1-ts-c36-arm64-probe); golib's own line on that runner was
gc amd64's exactly, and the osx-x64 leg of the same run, the control, matched Go. linux/arm64 shares gc's arm64
lowering but was not measured on a linux runner (that leg refuses behavioral stages). Corpus census: 23
ConvertToType call sites in src/core, every argument an integer, so none rebinds; apicompat .3 -> cut clean. -->

### A conversion out of a complex type parameter reads it at `complex128`
`complex128(v)`, `complex64(v)`, `C64(v)` and `U(v)` with `T ~complex64 | ~complex128` go through golib's `ConvertToComplex128`, since C# casts nothing out of a type parameter (CS0030). `complex128` holds a `complex64` exactly, so what follows rounds as Go's own conversion does:

<!-- source: src/tests/Behavioral/ComplexTypeParamConversion/main.cs.target:22, 50 -->
```csharp
{ return builtin.ConvertToComplex128(v); }
…
{ return builtin.ConvertToType<B>(builtin.ConvertToComplex128(v)); }
```

Guarded by `ComplexTypeParamConversion`, output-compared against `go run`.

### Any constant Go types as the parameter is materialized, once, at its top-most node

Go gives an untyped constant the type of the type parameter it meets, not only as a binary operand: `return 1`
in a function returning `T`, `var x T = 1 << n`, an argument `pair(x, 2)`, an element of `[]T{1, 2}`, and the
left operand of `1 << n`, which takes the shift's type. C# leaves each one an `int` literal (CS0029, CS0030 or
CS0019), so `convExpr` wraps every constant expression whose type is a numeric type parameter in
`ConvertToType<T>(…)`, at the top-most constant node only: `return 1 << 3` is `ConvertToType<T>(1 << 3)`, never
a wrap inside a wrap. The shift case then binds golib's generic guard, `ConvertToType<T>(1).Lsh(n)`
(`.Lsh((int64)(n))` for a signed count), so a count at or past the type argument's width yields 0 and a negative
count panics, as in Go; a bare `1 << (int)(n)` on `T` would also have been masked by .NET's `IShiftOperators`.
The binary-operand wrap above, the per-argument cast and the bitwise compound right-side cast step aside for an
operand that is already `T`. Guarded by `TypeParamUntypedConst` (fifteen arms over `~uint8 | ~uint32 | ~int8 |
~int64`, values vs Go) and `typeParamUntypedConst_test.go`.

"Numeric" is `typeParamIsNumeric`: every term of the type set has an integer, float or complex underlying. A set
that mixes them, or holds only floats, takes the same wraps, because golib's `ConvertToType<T>` has a `long`, a
`ulong`, a `double` and a `complex128` overload, one for every constant such a set admits: `v * 3` with `T ~int32 | ~float64` is
`v * builtin.ConvertToType<T>(3)`, `v * 0.5` with `T ~float32 | ~float64` is `v * builtin.ConvertToType<T>(0.5D)`.
A set with a complex term takes them too: `var sum T = 0` is `T sum = builtin.ConvertToType<T>(0);`, and `v == 1i`
with `T ~complex64 | ~complex128` is `AreEqual(v, builtin.ConvertToType<T>(1D.i()))`. Each overload builds a
`complex64` or a `complex128`, and a defined complex type through the `IGoComplexWrapper<T>` go2cs-gen gives it.
A constant with an imaginary part goes in folded to its exact value, and the row `ComplexTypeParamConst` runs each
position.<!-- src/tests/Behavioral/ComplexTypeParamConst/main.go --> Equality takes the generic
`AreEqual<T>` once the constant is a `T`, so runtime's `fmin`, whose `x != 0` was `!AreEqual(x, 0)` (the object
overload, a boxed `double` against a boxed `int`), is now
`!AreEqual(x, builtin.ConvertToType<F>(0))`.<!-- src/core/runtime/minmax.cs fmin and fmax. --> A `var x T = 2`
whose `T` is numeric declares a `T`: `isInterface` answers true for a type parameter (its underlying type is its
constraint), and the declaration arm used to read that as the empty interface and declare `any x`. A `~string`
parameter keeps that emission until its constant has a `T` materialization. Guarded by the mixed and float arms
of `NamedNumericOperatorConstraint` (an arithmetic operand on either side, a comparison, a return, a `var`, an
argument and `-0 != 0`, instantiated with named `int32` and `float64` types and `float32`, values vs Go).
<!-- 2026-11-28 (P2, COORD 20261128T121455Z item 1). At the base the arms failed with 4 CS0019, 1 CS0029, 1 CS0030
and 9 CS0311 (the `any` var). Census (go/types over std, GOOS windows, linux and darwin): 2 constants typed as a
non-integer numeric type parameter, both runtime/minmax.go; no `var x T = const` with a numeric T. The two-seeded
-stdlib footprint read exactly that on all three targets: runtime/minmax.cs -2/+2, marker gate 0. -->

Inside the wrap a constant keeps its Go spelling where C# computes the same value: a literal (`3`, `0.5D`), a
named constant other than an untyped float one, and an operator form whose value fits `int32` (`1 << 3`; a
subtree whose own value leaves `int32` is untyped, so `overflowingConstLiteral` has already folded it, and
`1 << 40 >> 20` is `1099511627776L >> 20`). An operator form past `int32` is FOLDED to Go's exact value instead,
because C# would compute it in `int`: `v + 1<<40` is `v + builtin.ConvertToType<T>(1099511627776L)`, where the
operator form masks the shift count to 5 bits and reads 256, and `1 << 31` is `2147483648L`, not -2147483648. A
float operator form folds too, at any value, an integral one to its integer (`1 << 40 * 1.5` is `1649267441664L`,
and `(0.1 + 0.2) * 10` is `3`, which a double computes as 3.0000000000000004). A value that fits no 64-bit integer
belongs to a float set only, and folds as a double with its exact digits: `v / (1 << 64)` is
`v / builtin.ConvertToType<T>(18446744073709551616D)`, where C# would read the shift as `1 << 0`. So does a literal
or a named constant past 64 bits, which otherwise keep their form: no golib overload takes a `GoBigConst` and a C#
integer literal that large does not compile (CS1021), so `return big` with `big = 1 << 70` is
`builtin.ConvertToType<T>(/* big */ 1180591620717411303424D)`. A named UNTYPED FLOAT constant folds too, to its
double: it renders as golib's `UntypedFloat`, which converts implicitly to `long` as well as to `double`, and C#
overload resolution prefers `ConvertToType<T>(long)` for it, so `return quarter` with `quarter = 0.25` would read 0 at a
float64 `T`. It is `builtin.ConvertToType<T>(/* quarter */ 0.25D)`, returned, converted (`T(quarter)`) or an
operand alike. (A golib `UntypedFloat` overload cannot cure it: `long` and `UntypedFloat` convert implicitly to each
other, so every `ConvertToType<T>` of an `int` would become ambiguous.) A named untyped INTEGER constant past `int64`
folds for the same reason: it binds the `long` overload with its bit pattern, which converts signed, so
`return ubig` with `ubig = 1<<63 + 1<<39 + 1` would read negative at a float64 `T`; it is
`builtin.ConvertToType<T>(/* ubig */ 9223372586610589697UL)`, as the literal already was. Where the set holds a float32 kind
(`~float32`, `float32`) and the constant's float32 value, rounded once from the exact constant, differs from the
float32 rounding of its double, the call carries both: `return tie` with `tie = 1 + 2^-24 + 2^-60` is
`builtin.ConvertToType<T>(/* tie */ 1.0000000596046448D, 1.0000001F)`, because the double is the float32 tie
`1 + 2^-24`, which rounds to 1, where Go gives `1 + 2^-23`. golib's two-value overload hands a float32-kind `T`, a
type defined over float32 included, the float32 value, and any other kind the double. An INTEGER constant takes the
integer two-value form where its set mixes an integer kind with float32: `return 1<<60 + 1<<36 + 1` in a function
over `~int64 | ~float32` is `builtin.ConvertToType<T>(1152921573326323713L, 1.1529216e+18F)`, so the integer kind
takes the exact `long` (or `ulong`) and never a double, which would read `...712`, and the float32 kind Go's
single rounding, where the double would round to even at the tie it lands on. The two-value overloads are hidden
(`[EditorBrowsable(Never)]`) and carry no public-surface row. A constant
CONVERTED to a numeric type parameter, `T(9)` or `T(0.5)`, takes the same `ConvertToType<T>` (a cast is CS0030),
whichever kinds the set holds. Guarded by `NamedNumericOperatorConstraint`'s `shifted`, `signBit`, `narrowed`,
`nine`, `isZero`, `halved`, `unit`, `scaledUp`, `below` and `tripled` arms (named `int64` and `float64` types, values vs Go) and `typeParamUntypedConst_test.go`; the past-64-bit and float32 cases by
`Float32AndWideConstants` (`tieAs`, `onlyF32`, `bigAs` and `litAs` at `float32`, `float64` and a type defined over
float32; `mixed` and `mixedU` at their integer kind and at `float32`; `quarterAs`, `quarterConv` and `plusQuarter`
at `float64` and `float32`; `ubigAs` and `plusUbig` at `uint64` and `float64`, values vs Go).
<!-- 2026-12-01 (i9, P3's read of 1fa7fcb9df item 2, COORD 20261201T150553Z): at 1fa7fcb9df ubigAs[float64] and
plusUbig[float64] read -9.223371487098962e+18 where Go prints 9.22337258661059e+18; the uint64 rows were right. -->

<!-- 2026-12-01 (i9, P3's read of 2f58bed471 items 1 and 7, and a named-untyped-float defect found re-baselining).
At 2f58bed471 (its converter and golib) the program read mixed[int64] and mixedU[uint64] one low, and quarterAs,
quarterConv and plusQuarter 0 0 0 1 where Go prints 0.25 0.25 0.25 1.25; the last also at master, whose
typeParamConstText kept every named constant's form. -->

<!-- 2026-11-28 (P2; P3's MUST on 21982e5b12, COORD 20261128T151238Z, the narrower fold accepted at 154516Z).
Census (go/types over std, GOOS windows, linux and darwin, the exact fold predicate): 0 sites; the one past-int32
constant typed as a type parameter is internal/trace's `maxID >= math.MaxInt`, a named constant, kept. The
two-seeded -stdlib footprint read 0 files on all three targets, marker gate 0.
Same day, P3's CHANGES on e089200e42 (COORD 20261128T170519Z): a value past 64 bits left the operator form, and an
integral float form inside int32 kept its double arithmetic; both fold now. The census
re-run with the new predicate read 0 sites again, and the two-seeded footprint 0 files on all three targets. -->
<!-- 2026-11-05: at the base the program's emission failed with 10 CS0029, 2 CS0030 and 1 CS0019. Census (top-most
constant typed as an integer type parameter, three GOOS, tests included): std 10 sites and the behavioral corpus 6,
all non-shift binary operands the binary-operand wrap already materialized, so neither corpus moved. -->

## A named-wide-integer or type-parameter slice index casts to `nint`

Go permits any integer type as a slice/array index, converting it to `int` for the access. The C#
`slice<E>`/`array<E>` indexer takes `nint`, and the existing wide-*basic* index cast already routed
`uint`/`uint32`/`uint64`/`uintptr`/`int64` through `(nint)`. Two more index kinds need it, both from
internal/trace's `dataTable`:
- a **named type over signed `int64`** — `type ProcID int64` indexing `spans[procID]` (CS1503).
  There is no `this[long]` overload, `int64→nint` does not narrow implicitly, and `int64→ulong`
  (which would bind `this[ulong]`) is a signed→unsigned conversion — so it has no bare path.
  `(nint)(procID)` composes as one *user* conversion (named→long) plus one *built-in* (long→nint).
  Every other kind is deliberately **excluded** — no churn, and casting some would even break: an
  *unsigned* named type (`type kindT uint`/uint32/uint64) binds the golib `this[ulong]` overload
  bare, and a nuint-backed wrapper (`uint`/`uintptr`) is *CS0030* under a `(nint)` cast; an
  `int`/`int32`/`nint` underlying narrows implicitly (`type rank int` stays bare). So only signed
  `int64` both *needs* and *accepts* the cast;
- a numeric **type parameter** — `dataTable[EI ~uint64]` doing `d.dense[id]`. A constrained type
  parameter has no C# cast at all, so it routes through golib's `ConvertToUInt64<K>` bridge (the
  `E(100)` integer-type-param family above) and then narrows: `s[(nint)(builtin.ConvertToUInt64<I>(i))]` for an
  `I ~int32 | ~int64`. A type parameter that can be a `uint`, a `uint64` or a `uintptr` is written
  `s[global::go.golib.SliceBound.Index(i)]`, which narrows too and keeps a number above the largest `int` for the panic: Go
  names it as it is, `index out of range [18446744073709551605] with length 3`, and a negative index as `[-11]`. An
  arithmetic index `id/8` is still `EI`, so it wraps the same way.

An array reached through a pointer (`p[i]`, where `p` is a `*[5]int`) takes the same casts (`isIndexedStorage`):

<!-- source: src/tests/Behavioral/ArrayPointerInt64Index/main.cs.target:31 -->
```csharp
    g.Value[(nint)(i64)] = 9;
```

Guarded by: `ArrayPointerInt64Index` (output compared with Go).

A value whose type is a type parameter over slices, arrays or strings (`S ~[]E`, `A ~[3]E`, `T ~string | ~[]byte`) takes
them too. golib's `IArray<T>` and `IByteSeq<T>`, which the constraint names, have the `nint` indexer and the `ulong` one,
which checks the index at its full value. A bound is written as over a plain slice: a signed one of a wide type takes the
`(nint)`, and a `uint`, `uint64` or `uintptr` stands as it is:

<!-- source: src/tests/Behavioral/TypeParamWideIndex/main.go:75 -->
```go
	return s[i], s[j], s[i:]
```

<!-- source: src/tests/Behavioral/TypeParamWideIndex/main.cs.target:97 -->
```csharp
    return (s[i], s[(nint)(j)], s.slice(i));
```

Guarded by: `TypeParamWideIndex` (output compared with Go) and `GolibTests.UnsignedIndexOverTypeParameterTests`.

A type parameter takes the same bridge wherever Go converts an integer to a size or an index: the length, capacity or
size hint of `make` (a type parameter has no conversion to `nint`, so the call bound `slice<T>(T[])` and failed, CS1503),
a string's index, and the element address `&a[i]`:

<!-- source: src/tests/Behavioral/IntegerTypeParamSizes/main.cs.target:18 -->
```csharp
    var s = new slice<T>((nint)(builtin.ConvertToUInt64<T>(n)));
```

Guarded by: `IntegerTypeParamSizes` (sizes and indices of signed, unsigned and defined types, and the panic of each one
out of range).

The companion **shift-*count*** case —
`1 << (id % 8)` where the count is a numeric type parameter, coerced to `int` by `intCastOperand`
(the same coercion the shift-width machinery uses) — routes through the same bridge, with the constant
operand materialized as the type parameter:
`(uint8)1 << (int)(builtin.ConvertToUInt64<EI>((id % builtin.ConvertToType<EI>(8))))` (a bare `(int)(EI)` is CS0030).
<!-- src/core/internal/trace/base.cs:167 `(uint8)1 << (int)(builtin.ConvertToUInt64<EI>((id % builtin.ConvertToType<EI>(8))))`.
at the fix: cleared ~11 of internal/trace's index CS1503/CS0030 (17 -> 6) and its last two shift-count CS0030
(6 -> 4). --> Guarded by `NamedNumericSliceIndex` (a generic `lookup[K ~uint64]`
indexing by the type parameter and an arithmetic result, a `pick` indexing by a named `int64`, a
`num:nint` `rank` index that must stay bare, and a `bitset[K ~uint64]` shifting by the type parameter,
values vs Go).

## Method-set interface constraints bind the interface directly; pointer instantiations project through the adapter

A type parameter constrained by a **regular method-set interface** (a pure method set, no type-term
unions — go/ast's `walkList[N Node](v Visitor, list []N)`) emits `where N : Node` against the
arity-0 emitted interface. Only union+method **constraint interfaces** take the generic CRTP form
(`ConstraintTest1<ΔT>`); a phantom `Node<N>, new()` here would be doubly wrong: `Node` is emitted
arity-0 (CS0308), and the instantiation may itself be an
*interface* (walkList takes `N=Stmt/Expr/Spec/Decl`), which can never satisfy `new()`. The
interface-typed and interface-inheriting instantiations then satisfy the constraint natively
(`Stmt : Node` is emitted inheritance).

A **pointer** instantiation (`walkList(v, n.Names)` with `N=*Ident`) cannot: the `ж<Ident>` box
does not implement the interface — its generated pointer adapter does. Where `N` stands alone in the signature, the call
passes such an adapter. A `[]N` parameter is the caller's `[]*Ident`, so `N` has to be the pointer itself: the function
takes a [shape witness](#the-pointer-method-idiom-t-any-pt-interface-t-m--erases-pt-and-calls-its-methods-through-a-shape-witness), through which its body calls the methods and converts to the interface:

<!-- source: src/core/go/ast/walk.cs:18-58 -->
```csharp
internal static void walkList<N, NΔNode>(Visitor v, slice<N> list)
    where NΔNode : struct, NodeΔshape<N>
{
    foreach (var (_, vᴛ1) in range(list)) {
        var node = vᴛ1.ΔCopy();

        Walk(v, ((any)(node).OrTypedNilOf())?._<Node>());
    }
}
…
        walkList<ж<Ident>, IdentжNodeΔshape>(v, n.Names);
```

The callee has the caller's slice: a write that either makes to it, during the call or after, is seen by the other, as in Go.
A function that takes the witness names it at every call, for an interface or a value as well
(`walkList<Expr, NodeΔshapeOf<Expr>>(v, n.Elts)`). An unexported function, or one of a program, takes it where a pointer
reaches it in its package; an exported one of a library always, so its C# arity does not depend on who calls it.
<!-- 2026-12-27 (C3, issue 80). Until then the call widened the slice, an element-wise copy of adapters, and refused a callee that
     could show the difference (GO2CS2006); what it could not see converted and was wrong with no message. The design of
     2026-12-16 for a view in golib (claude/c1-widen-view-design) is not needed: a view would have made the proxy a struct. -->

A constraint that is an alias of an interface without a name (`type Messager = interface{ Message() string }`) is no exception. The
interface gets its C# name (`Messagerᴛ1`) only while its file is written, so its witnesses are named after the alias, through an
alias of the alias too, and another package names them in the class of the package that declares the alias:

<!-- source: src/tests/Behavioral/ConstraintAliases/aliaspointer.go:58 -->
```go
fmt.Println(list([]*note{a, b}), list([]word{"p", "q"}))
```

<!-- source: src/tests/Behavioral/ConstraintAliases/aliaspointer.cs:54-89 -->
```csharp
internal static partial @string /*out*/ list<T, TΔMessager>(slice<T> items)
    where TΔMessager : struct, MessagerΔshape<T>
…
        @out += TΔMessager.Message(item) + ";"u8;
…
    fmt.Println(list<ж<note>, noteжMessagerΔshape>(slice<ж<note>>([a, b])), list<word, MessagerΔshapeOf<word>>(slice<word>([(@string)"p", (@string)"q"])));
```

An alias with type parameters (`type Holder[T any] = interface{ Get() T }`) has the pair and the dynamic witness, and no
`HolderΔshapeOf`, since C# has no interface of that name.

**A hand-over that C# would not admit takes the witness on both sides.** `func list[E Entity](xs []E)` calls `join(xs)`, and
`Entity` writes out the method of `join`'s constraint and does not embed it. Go compares the methods, and a C# clause compares the
names (`CS0314`), so both functions take the witness, in a program that calls them with values alone too
(`shapeWitnessHandoverDemand`). (Guarded by `AliasConstraintHandedOn`.)

**A caller does not have to be able to name the element's type.** Another package's unexported type reaches a caller through a
function's result, a variable or a field, and its package's conversion declares it public for that, so the call names it
(`lib.Join<ж<lib.plain>, lib.NamerΔshapeDyn<ж<lib.plain>>>(lib.Plains())`). A struct without a name, `struct{ lib.Namer }`, or
a pointer to one, takes the constraint's dynamic witness over its lifted type. (Guarded by `SliceOfATypeWithoutAName`.)

(Guarded by `SlicesOfPointersToGenerics`, `ExplicitConstraintInstantiation`, `GenericInterfaceConstraint` and
`NonSelfConstraintSliceArg`, output-compared with Go; and `TestASliceOfPointersGoesInAsItIs`. `src/tests/ConstraintTable` reads
576 programs over the forms of the two constraints.)

A callee that calls no method through its type parameter drops the C# clause, so its call passes the caller's slice as
it is (`lib.Zero(ps)` for `func Zero[T Namer](xs []T) any { var z T; return z }`). A func that returns the type parameter is
passed as it is too, and the pointer is the type argument (`lib.Zero(mk)` for `func Zero[E Failure](f func() E) string`), so `%T`,
`reflect.TypeFor[E]`, `x.(E)` and `errors.As` see the pointer's type, not the constraint. (Guarded by
`UnneededConstraintFuncResult`, compared with Go.)

Where the body does call a method, a func that returns the type parameter reaches it projected to the constraint's
interface (`builtin.widen`), and the type parameter is that interface. A body that also tests a value against the type
parameter would then accept every type that has the methods, so it takes the shape witness
(`shapeWitnessTestsType`): a type switch case or an assertion whose type names the type parameter, and
the address of a variable of the type parameter passed to an interface parameter, as in `errors.As(err, &e)`. The last holds
for every such function, since `errors.As` can store no pointer in the constraint proxy a value argument is passed in.
A call that writes its type arguments, `one[*APIError](mk)`, names the constraint in C# where the func is projected, as the
inferred call binds it.
(Guarded by `TypeParamValueTests`, compared with Go.)

The func may have any parameters and any other results. golib has a helper for each number of parameters
(`builtin.widenResult`, and `widenVariadicResult` for a variadic func), and where Go's func has several results the
helper converts the tuple, item by item. A nil func stays nil.

<!-- source: src/tests/Behavioral/FuncResultShapes/main.go:134 -->
```go
	show(fixedAndVariadic(func(p string, n ...int) (*Local, error) { return &Local{fmt.Sprint(p, n)}, nil }))
```

<!-- source: src/tests/Behavioral/FuncResultShapes/main.cs:231-234 -->
```csharp
    show(fixedAndVariadic(builtin.widenVariadicResult<@string, nint, (ж<Local>, error), (Backend, error)>([GoFunc("parameters.func6")] (ж<Local>, error) (@string p, params ꓸꓸꓸnint nʗp) => {
        var n = nʗp.slice();
        return (Ꮡ(new Local(fmt.Sprint(p, n))), default);
    }, elemᴛ0 => (new LocalжBackend(elemᴛ0.Item1), elemᴛ0.Item2))));
```

A func that also takes the type parameter, `func(b B) B`, is not projected: the function's type argument is then the
constraint proxy, and a func literal states the proxy where Go has the pointer, as a parameter and as a result. (Guarded by
`FuncResultShapes`, compared with Go.)

The witness carries a constraint that is a named interface of the callee's own package, or of any package for an exported
generic of a package other than `main`. A callee that keeps the slice is served as one that reads it: zap's
`Objects` converts its values to a slice type and keeps that in the field it returns.

<!-- source: src/tests/Behavioral/WitnessRetainedSlice/lib/lib.go:19-21 -->
```go
func Marks[T core.Marker](key string, values []T) Field {
	return Field{key, marks[T](values)}
}
```

<!-- source: src/tests/Behavioral/WitnessRetainedSlice/main.cs:51 -->
```csharp
    var f = lib.Marks<ж<item>, lib.coreꓸMarkerΔshapeDyn<ж<item>>>("k", xs);
```

A value type argument of another package takes the dynamic witness as well (`lib.coreꓸMarkerΔshapeDyn<val>`), which
binds the value's own methods, under a generic constraint too, whose type arguments follow it
(`shape.GetterΔshapeDyn<elem.Num, nint>`). A value declared in the package that holds the witnesses takes that package's
generic witness instead (`shape.NamedΔshapeOf<shape.OwnVal>`), the one its own conversion names, so both assemblies name
one C# type and `==` across them holds as in Go. Under a generic constraint that package records the one instantiation the
value's own methods settle (`lib.ComparerΔshapeOf<lib.Cents, lib.Cents>` for a `Cents` with `Compare(Cents) int`), a
generic type by its definition (`lib.MergerΔshapeOf<lib.Last<E>, E>` for a `Last[E]` with `Merge(a, b E) E`). Where the
methods settle none that one record can state (`Maps[K, V]` with `Merge(a, b map[K]V) map[K]V`, or `CloneableMap[K, V]`
with `Clone() CloneableMap[K, V]` under `V Cloneable[V]`), every package takes the dynamic witness for the value, the one
that declares it included: `lib.CloneableΔshapeDyn<lib.CloneableMap<@string, nint>, lib.CloneableMap<@string, nint>>`. A
package that declares the constraint itself names its own dynamic witness for another package's value in the same way.
A pointer can leave a generic constraint unsettled too: with `type listResult[T any] interface{ nextCursorPtr() *string }`,
whose method never names `T`, a `*result` is a `listResult[T]` for every `T`. No one pair witness serves it, so every
package takes the dynamic witness over the instantiation: `listResultΔshapeDyn<ж<result>, nint>`. (Guarded by
`PhantomConstraintPointer`, values vs Go.) Under a constraint with an unexported method such a pointer is refused with
`GO2CS2013` where the open type argument is a type parameter of the function around the call.
(Guarded by `ShapeWitnessForeignElement`, `SelfConstraintValues`, `GenericHomePairs` and `GenericValueHomeWitness`, values
vs Go.) (Guarded by `WitnessRetainedSlice` — a kept slice of pointers and of values from another
package, and a kept slice in one package, each written after the call, values vs Go.)

An **anonymous inline** constraint carrying methods — `func Show[T interface{ Name() string }]`,
`type Box[T interface{ Name() string }] struct` — is lifted to a named interface, exactly as an
anonymous parameter interface is, and named `<declaration>_<parameter>` (`Show_T`, `Box_T`;
`liftTypeParamConstraints`). Unlifted, the constraint would be named by its Go text, and
`where T : interface{Name() string}` is a C# syntax cascade that takes the whole package down; lifted,
it takes the same arms a named constraint takes. The lift is public when the declaration
is exported (CS0703 otherwise). A constraint that names the declaration's own parameters
(`[T interface{ Less(T) bool }]`) lifts generic over the ones it captures (`Min_T<T>`,
`liftCapturedTypeParams`), and each use composes its own arguments, so a receiver that renames the
parameter still binds. A method of a generic type reaches the constraint as its receiver's own copy, a
different object and possibly in another file: a lift capturing no parameter is found by its signature
in the package registry, and one capturing a parameter, which is never registered by signature, by its
DECLARATION (`constraintLiftKey`: the type and the parameter's index). Operator-only type
sets carry no methods and are not lifted.

#### Two equal inline constraints share one lift

In Go two constraints written in place alike are one type, so a function hands its type parameter to another with the same
constraint. C# checks the clause by the interface's name, so equal constraints of one package have one lift, that of the first
declaration, and each use closes it over its own parameters:

<!-- source: src/tests/Behavioral/EqualInlineConstraints/main.go:26 -->
```go
func fold[K comparable, N interface{ Add(N) N }](m map[K]N, zero N) N {
```

<!-- source: src/tests/Behavioral/EqualInlineConstraints/main.go:33 -->
```go
func sum[T interface{ Add(T) T }](a, b T) T { return a.Add(b) }
```

<!-- source: src/tests/Behavioral/EqualInlineConstraints/main.cs.target:46-48 -->
```csharp
internal static partial T sum<T, TΔfold_N>(T a, T b)
    where TΔfold_N : struct, fold_NΔshape<T, T>
{ return TΔfold_N.Add(a, b); }
```

Equal means identical once each captured parameter is read as its place among the captured ones: `fold`'s `N` and `sum`'s `T`
are both the first. The lift is public where one of the declarations is exported. Constraints that list the same terms in another
order keep a lift each, and so do two packages: across packages the caller's witness goes through a bridge or one more witness.
Guarded by the `EqualInlineConstraints` behavioral test and `TestForwardedInlineLiftNamingAnotherParameter`.
<!-- 2026-12-27 (P2, issue 143 and the constraints of arrow-go's array package): src/go2cs/equalInlineConstraints.go. Before it each
     constraint had a lift of its own, and the forward was CS0314. -->

A **value** instantiation of a method-set constraint that names no type parameter — named or lifted,
`slot[T nameI]` at `tagged` — is recorded at the instantiation (`recordValueConstraintImplementation`,
on `constraintProxyFor`'s per-instantiation path), not only where a call converts an argument to the
type parameter, since a generic TYPE instantiated at a value type with no such call would be CS0315. A
FUNCTION's clause is emitted only where its body needs it (`methodSetConstraintNeeded`), and the
record follows the clause: `errors.AsType[E error]` drops it, so `AsType[alert]` records nothing. An
instantiated GENERIC constraint is left to `recordClosedConstraintImplementation`, below.

The body needs the clause wherever it converts the type parameter to a method-set interface, and an
element of a call's results converts like a single value: assigned into slots, declared by a typed
`var`, returned from the function, or passed straight on as a call's arguments. So does what a range gives
a variable that exists, `for _, v = range s` (the `RangeIntoInterface` behavioral test). A body that reaches T
only that way keeps the constraint, here as a shape witness, since the exported function takes a func that returns T:

<!-- source: src/tests/Behavioral/WitnessTupleInterfaceSlot/lib/lib.go:55-58 -->
```go
func ReachAssign[T Reacher](f func() (T, error)) string {
	var r Reacher
	var err error
	r, err = f()
```

<!-- source: src/tests/Behavioral/WitnessTupleInterfaceSlot/lib/lib.cs:65-70 -->
```csharp
public static partial @string ReachAssign<T, TΔReacher>(Func<(T, error)> f)
    where TΔReacher : struct, ReacherΔshape<T>
{
    Reacher r = default;
    error err = default;
    var (ᴛ9, ᴛ10) = f();
```

A **value** instantiation of a **generic** method-set constraint — `Sum[A Adder[A]]` at `vec` —
satisfies `where A : Adder<A>` only as `vec : Adder<vec>`, a base go2cs-gen declares from a
`[assembly: GoImplement<vec, Adder<vec>>]` record. A non-generic constraint (`where T : Namer`) gets
its record where the argument converts to the type parameter, but that site sees the constraint over
the callee's own parameter, `Adder[A]`, which no concrete type implements, so that site alone would
never record the generic form and every such instantiation would be CS0315. `recordClosedConstraintImplementation`, on
the per-instantiation path every form reaches (`constraintProxyFor`), closes the constraint over the
argument and records it, once per pair: rendering a self-referential closed form re-enters the same
path, so the once-guard is also what ends that recursion. This is
the shape Go 1.26's self-referential constraints are written in, and an `Adder[A any]` constraint takes
the same path. (Guarded by `SelfRefGenerics`, output-compared vs Go.)

A constraint naming ANOTHER type parameter of the same declaration (`[K any, T into[K]]`) is closed over
the whole instantiation instead, where every argument is known (`recordInstantiatedConstraint`, called
beside the per-argument record at both instantiation forms): `apply(Name("abc"), 2)` infers `K = int`,
and `where T : into<K>` is checked as `Name : into<nint>`, so the record is
`GoImplement<Name, into<nint>>`. A generic type instantiated the same way (`holder[int, Name]`) is
recorded the same way. An argument that holds the parameter inside another type (`into[[]K]`, or `[T merger[T]]`
whose method takes a `[]T`) is closed in the same way: `nested(many{2}, []int{1})` records
`GoImplement<many, into<slice<nint>>>`.
<!-- source: src/tests/Behavioral/GenericConstraintRecord/main.go:8-22 -->
```go
type into[K any] interface {
	Into(K) K
}

type Name string

func (n Name) Into(k int) int { return len(n) + k }

type Pair struct{ a, b string }

func (p Pair) Into(k string) string { return p.a + k + p.b }

func apply[K any, T into[K]](v T, k K) K {
	return v.Into(k)
}
```
<!-- source: src/tests/Behavioral/GenericConstraintRecord/main.cs.target:21-25 -->
```csharp
internal static partial K apply<K, T>(T v, K k)
    where T : into<K>
{
    return v.Into(k);
}
```
<!-- source: src/tests/Behavioral/GenericConstraintRecord/package_info.cs:40-41 -->
```csharp
[assembly: GoImplement<Name, into<nint>>]
[assembly: GoImplement<Pair, into<@string>>]
```
Guarded by `GenericConstraintRecord` (a function and a generic type over `into[K]`, beside the
self-referential `lesser[T]`, output-compared against `go run`) and by `GenericConstraintProxy` (the nested arguments).
<!-- 2026-12-02 (P6, COORD 113306Z, finding 4 of 104952Z). Before this only an inline lift's other parameter was closed
     (the union-method seat), so a named generic method-set constraint over a sibling parameter wrote no record: CS0315 x4 on
     GenericConstraintRecord at the stacking base. Census before the change (go/types, every instantiation whose constraint is a
     named generic interface with methods and a bare argument naming another type parameter of the same list): none in the
     standard library on windows, linux, darwin amd64 or linux arm64 (the self-referential control reads 154 on linux), and in
     1133 behavioral modules only this row. -->

A generic function can give a type over its own type parameters as the argument: `unnamed[Node[V]]()` where the constraint is
`interface{ Length() int }`, `pull[[]T](pages[T]{n})` where it is `source[T]`. The record cannot name `V` or `T`, so it is written by
the type's DEFINITION, as a conversion to the interface inside that function would write it (`recordsConstraintByDefinition`):

<!-- source: src/tests/Behavioral/GenericTypeArgumentConstraint/package_info.cs:41-44 -->
```csharp
[assembly: GoImplement(typeof(Node<>), typeof(Lengther))]
[assembly: GoImplement(typeof(Node<>), typeof(unnamed_V))]
[assembly: GoImplement(typeof(pages<>), typeof(source<slice<go.golib.GoTypeParameter0>>))]
[assembly: GoImplement(typeof(sets<,>), typeof(list<>), InterfaceArguments = new[] { 1 })]
```

It covers a generic type of this package. A type of another package, and a type with no type parameters given to a constraint over
the function's own (`pull[T, none]`), get no record from the type argument. Guarded by `GenericTypeArgumentConstraint` (red at its
base with six CS0315).

An INLINE constraint naming its own parameter (`type Ord[T interface{ Less(T) bool }]`, lifted to
`Ord_T<T>`) is closed over each instantiation exactly as the named `Lesser[T]` is: `inlineConstraintNamed`
presents the lift as a synthetic generic interface (`Ord_T[T]`, its method set rewritten over fresh
parameters by `substituteTypeParams`, since go/types offers no substitution for an anonymous interface
over a parameter bound elsewhere), and `recordClosedConstraintImplementation` and `constraintProxyFor`
read it through `effectiveConstraint`. `Ord[age]` records `GoImplement<age, Ord_T<age>>`, `Ord[*node]`
takes the proxy `nodeжOrd_T`, and `Ord[wrap[string]]` records the closed pair the generator re-opens
over `wrap<E>` (below). The lift's name is assigned by the declaration's own visit, so an instantiation
in a file visited first DEFERS: its record replays after the file-visit barrier
(`replayDeferredConstraintRecords`, before any metadata file is written), and a proxy name carries the
deferred marker the barrier resolves. A constraint declared in ANOTHER package takes the lift name
its package PUBLISHED: the lift is generic over the parameter it captures, so it is published by
DECLARATION, never by signature, as `[assembly: GoInlineConstraintLift("Ord", 0, "Ord_T")]` (the
owning type or function's Go name, the type parameter's index, the lift). An importer finds the
declaration by the type parameter itself in its package's scope and reads the record
(`importedInlineConstraintLift`), so `lib.Ord[age]` records `GoImplement<age, lib.Ord_T<age>>` and
`lib.Ord[*node]` takes the lift's generic proxy (below). A package that published none (an older
conversion) leaves the anonymous form.

A GENERIC value type implementing a generic interface at its own instantiation
(`var l Lesser[wrap[string]] = wrap[string]{1}`, or the constraint above at `wrap[string]`) is recorded
CLOSED (an attribute's type arguments cannot be open), and a partial can extend only the open
definition, so a closed interface there — `partial struct wrap<E> : Lesser<wrap<@string>>` — would
forward a call that cannot bind (CS1929). go2cs-gen therefore RE-OPENS the interface over the target's
own parameters (`wrap<E> : Lesser<wrap<E>>`), at any depth of nesting (`ReopenInterfaceOverTarget`),
validated member by member against the target's Go methods, so every closed record of `wrap` shares
one partial and an argument that only coincides with the target's (a `namer[E]` whose `Get` returns
`string`) keeps the closed form. The methods it has from an embedded struct, interface or func type count
(`holder[T]` over `struct{ Pipe[T] }`, with `type Pipe[T any] func(T) T`). A Go method names its receiver's type
parameters itself, so `cell[T]` may have `func (c cell[E]) Once(v E) E`; the forwarder in a struct that embeds a `cell`
is written in the embedding struct's names. (GenTests
`GenericValueInterfaceReopenTests` and `GenericPointerInterfaceReopenValidationTests`; behavioral test
`EmbeddedFuncTypePromotion`.)

A same-package generic whose interface method names its OWN type parameter satisfies a NON-generic interface for
one instantiation only (`Stack[T]`'s `Push(T)` against `Push(int)`). No re-open applies, so that pair takes a
CLOSED CARRIER: an adapter class written for the one instantiation, named from the type's bare name and
recorded with `Closed = true`. The interface may be named, an instantiation of a generic interface that does not
re-open (urfave/cli's `SliceFlag[T, S, E]` as `SliceFlagTarget[E]`, whose S is `[]E`), or ANONYMOUS:
`var p interface{ Push(int) } = &Stack[int]{}` lifts the interface to a named C# interface of the package
(`main_p`), which is never generic, so it is carried the same way, `new Stackжmain_p(Ꮡ(new Stack<nint>()))`.
(Guarded by `GenericImplCarrierShapes`, pointer and value forms beside a named interface, output-compared against
`go run`.)
<!-- 2026-11-30, P2 hunt 3c shape A: the anonymous interface fell outside the carrier's named-interface check and
took the generic adapter, whose Push(T) could not implement Push(nint) (CS0029). -->

A method the generic struct PROMOTES counts as its own: with `type b[K, V any] struct{ a[V]; k K }`, `b[string, int]` has
`a[V]`'s `val() V` as `val() int`. The carrier calls the forwarder go2cs-gen writes for the promotion, by pointer on the
box and by value on a copy of the held struct, whose forwarder may take it by `ref`:

<!-- illustration: not converter output -->
```csharp
nint global::go.main_package.vals.val()
{
    var copy‿ = m_value;
    return copy‿.val();
}
```
(Guarded by the `GenericEmbedOneInstantiation` behavioral test: embeds by value and by pointer, two levels, another
package's generic, and type assertions.)

### A pair only its own type arguments satisfy takes an adapter of its own

An adapter written for one instantiation carries no type arguments in its name, so a package that converts two of
them to one interface needs two names. The second record in `package_info.cs` is numbered:

<!-- source: src/tests/Behavioral/ClosedAdapterInstantiations/package_info.cs:62-65 -->
```csharp
[assembly: GoImplement<pair<point, @string>, valuer>(Closed = true)]
[assembly: GoImplement<pair<point, bool>, valuer>(Pointer = true, Closed = true)]
[assembly: GoImplement<pair<point, nint>, valuer>(Closed = true, Ordinal = 2)]
[assembly: GoImplement<pair<point, nint>, valuer>(Pointer = true, Closed = true, Ordinal = 2)]
```

go2cs-gen names the class from the record's `Ordinal`, and a conversion that uses it spells the number after the
adapter's name: `new pairᴠvaluer(new pair<point, @string>(…))` beside `new pairᴠvaluerᴛ2(new pair<point, nint>(…))`, and
by pointer `new pairжvaluerᴛ2(Ꮡ(new pair<point, nint>(…)))`. The number follows the order the records are written in, so one
instantiation keeps the plain name and a package with no such pair is unchanged. The rule covers every adapter that
belongs to one instantiation, by value and by pointer:
- a type of the package behind an interface that names the type's own parameter (the closed carrier above);
- another package's type behind an interface only its arguments satisfy: `lib.Entry[string, int]`, whose `Key` returns
  `K`, as an interface whose `Key` returns `string`;
- another package's type that promotes a required method from an embedded struct, or whose own type parameter is
  carried by a shape witness;
- a generic interface with a type parameter that none of its methods names (`Tagged[T]` with only `Tag() string`):
  nothing says which of the type's parameters it takes, so each conversion keeps its own adapter;
- one type with no type parameters behind two instantiations of `Tagged`, whose adapters differ in the interface only;
- an interface value converted to another interface that only its type arguments satisfy: `lib.Getter[[]int]` as
  `Lister[int]`, whose `Get` returns `[]E` (`lib_GetterᴠListerᴛ2.ᐧFrom(…)`).

Guarded by `ClosedAdapterInstantiations`, output-compared against Go.
<!-- 2026-12-22 (P1): the pairs, measured red at the seat base: CS0102, CS0111, CS0579 and CS8646 for two adapters of
     one name, CS0246 for Tagged. urfave/cli v2 has the first (its slice flags). assignClosedAdapterOrdinals
     (src/go2cs/closedCarrier.go) numbers the records; ImplementGenerator.cs reads GoImplementAttribute.Ordinal. -->

The POINTER form takes the same re-open. `var a Source[*Node] = &sliceSource[*Node]{…}` beside
`var b Source[int] = &sliceSource[int]{…}` records two closed pointer pairs, and the local generic
pointer adapter is ONE class over the type's open parameters that each cast site instantiates
(`new sliceSourceжSource<ж<Node>>(box)`). Until 2026-11-29 the adapter kept the record's CLOSED
interface (`sliceSourceжSource<T> : Source<ж<Node>>`), so a forward returning `T` could not convert
(CS0029, one instantiation alone) and the second record minted the same class again under its own
key (CS0102). The interface is now re-opened over the type's parameters
(`sliceSourceжSource<T> : Source<T>`), validated against the POINTER method set: a method the
converter emits as `this ref sliceSource<T>`, or one declared over the box itself
(`this ж<boxed<T>>`), counts, and an argument that only coincides keeps the closed interface. A
record marked `Closed` (the carrier that keeps a per-instantiation adapter) is not re-opened. A
generic over an interface over a COMPOSITE of its parameter re-opens the same way
(`chunker[T]` implementing `Source[[]T]` takes `chunkerжSource<T> : Source<slice<T>>`). An argument
equal to more than one of the type's arguments (`pair[int, int]`, whose `Next` returns `V`) is tried
at each of their parameters, and the mapping the type's own methods validate is taken
(`pairжSource<K, V> : Source<V>`). (Guarded by `GenericPtrIfaceAdapter`, output-compared vs
`go run`, and GenTests `GenericPointerInterfaceReopenTests`, red at the old generator with CS0102 and
CS0029, and for the equal arguments with CS0695.)

A type whose interface methods are PROMOTED from an embedded generic struct (`LastSuccess[T]{ Atomic[T]; gets
int }`, from k8s.io/kube-openapi's pkg/cached) re-opens as well. The re-open looks for each method on the type and
then through its embedded fields, value or pointer embeds and embedded interfaces alike, each at the embed's own
type arguments (`HasGoMethod` and `PromotesGoMethod` in `ImplementGenerator.cs`). It compares signatures with tuple
element names dropped, because a named Go result (`Get() (value T, etag string, err error)`) and an unnamed one
are the same C# tuple type; before that, a named result alone kept the closed interface. The forwarders the
re-opened adapter calls are the struct-embedding generator's, which writes the box-receiver descent shim for a
generic enclosing struct and through a generic value embed too (see
[struct embedding](struct-embedding.md)). (Guarded by `PointerAdapterClosedGeneric`, output-compared against
`go run`, and GenTests `GenericPointerInterfaceReopenValidationTests`, red at the old generator with CS0029 and
CS1929.)
<!-- 2026-12-13 (adapter-classes seat, cure B): this paragraph replaced "Three pointer shapes keep the closed
     interface and do not build", whose first shape was this promoted one; the row was red at the seat base with
     CS0029, CS0411 and CS1929 (the promoted Store). Its second shape, methods promoted from an embedded interface
     over the type's parameters, re-opens per the paragraph after the next one (P2 hunt 3c shape B), so the claim
     was dropped here. -->

An interface that needs its one argument at two of the type's parameters at once (`Pair[T]` with `First() T` and
`Second() T`, met by `both[K, V]`, whose `First` returns `K` and whose `Second` returns `V`, at `both[int, int]`)
does not re-open: every mapping fails one of the two methods, and C# has no constraint that says `K` equals `V`. It
takes the closed carrier above, `new bothжPair(Ꮡ(new both<nint, nint>(1, 2)))`.
<!-- 2026-11-30 (visitor docs fixes; P3's NIT 1 on the gen seat, COORD inbox 20261129T185254Z-P3.md): built at
     bf079ea94a, the open adapter bothжPair<K, V> fails CS0029 twice (K to nint, V to nint). Recorded on the BOARD,
     "one interface argument met at two type parameters" (2026-11-29, P6). 2026-12-22 (P1): cured by the closed carrier
     for a generic interface (closedCarrierReopens); held by ClosedAdapterInstantiations. -->

A type whose methods all come from an embedded INTERFACE over its own parameters (`Wrapper[T]{ Getter[T] }`,
`gy[T]{ Source[T] }`) re-opens. No record can name that promotion (`typeof(Getter<T>)` leaves `T` unbound), so
the converter writes the promoted methods as the struct's own value methods instead,
`public static T Get<T>(this Wrapper<T> recvᴛ) => recvᴛ.Getter.Get();`, and those are Go methods over the open
definition that the re-open validates. The conversions' closed records (`GoImplement<Wrapper<nint>,
Getter<nint>>`, value and pointer) then take `partial struct Wrapper<T> : Getter<T>` and the adapter
`WrapperжGetter<T> : Getter<T>`. (Guarded by `GenericImplCarrierShapes`: one and two type parameters, the
value stored by value and by pointer, and a type assertion back, output-compared against `go run`.)
<!-- 2026-11-30, P2 hunt 3c shape B: the value partial forwarded to a Get the struct did not declare (CS1929),
and the converter warned that the promotion could not be recorded. -->

A generic function used as a VALUE has no call site to convert at. One that takes a shape witness is named with it, and its
method group is the value (`names`, `mix` and `walk` below). Another is written as the call: where a pointer
type argument would take the constraint proxy, the element-wise widening or the func-result projection at a call,
`lib.One[*item]` (or an inferred `var f func(*item) string = lib.One`, or `apply(lib.One, x)`) is a lambda with Go's
parameter types whose body makes the call the converter makes for `lib.One(x)`:

<!-- source: src/tests/Behavioral/ConstraintFuncValue/main.cs.target:43-48 -->
```csharp
    var one = global::go.golib.GoFuncValue.Of<Func<ж<item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue.item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0) => lib.One<itemжNamerᴾ>(ᴛ0));
    var pick = global::go.golib.GoFuncValue.Of<Func<ж<item>, ж<item>, ж<item>>>("ConstraintFuncValue/lib.Pick[*ConstraintFuncValue.item]", [GoWrapper("Pick[...]", "ConstraintFuncValue/lib")] (ж<item> ᴛ0, ж<item> ᴛ1) => ((ж<item>)(lib.Pick<itemжNamerᴾ>(ᴛ0, ᴛ1))));
    Funcꓸꓸꓸ<ж<item>, @string> names = lib.Names<ж<item>, lib.NamerΔshapeDyn<ж<item>>>;
    Funcꓸꓸꓸ<ж<item>, ж<item>, @string> mix = lib.Mix<ж<item>, lib.NamerΔshapeDyn<ж<item>>>;
    var walk = lib.Walk<ж<item>, lib.NamerΔshapeDyn<ж<item>>>;
    var mk = lib.Make<ж<item>, lib.NamerΔshapeDyn<ж<item>>>;
```

`lib.Make` takes a func that returns its type parameter, so it has a shape witness and is written as the instantiation
itself. For the others the written instantiation, `lib.One<ж<item>>`, fails the constraint (CS0311), and the proxied one's method group does
not convert to the delegate (CS0123). The parameters are typed so the lambda is valid where nothing gives it a target
type (`var`). Where such a value still widens a slice, `GO2CS2006` examines its callee as it
does for a call (`reverse used as a func value receives its ns argument as []N at every call through it; …`).
(Guarded by `ConstraintFuncValue`, two packages, output-compared against `go run`, and
`TestSliceWideningFuncValueWriteRefused`.)
<!-- 2026-12-18, C1 NOTE 2 (COORD 20261216T183809Z, ordered 20261218T011919Z): the row failed 11 times at 354c485e9d
     (CS0311, CS0123, CS8917) with no GO2CS diagnostic. -->

A lambda is a method per site, and a func value's identity is its method, where Go has one function per
instantiation: `reflect.ValueOf(f).Pointer()` is equal for two sites and for two packages that take `lib.One[*item]`,
and different for `lib.One[*twin]`. So each lambda is handed to golib's `GoFuncValue.Of` with the instantiation's Go
name, every package spelled by import path, and the first lambda registered under that name (and that delegate type)
is the delegate every site gets. A type declared inside a function spells alike in two functions, so a name that
mentions one also carries its C# name. The lambda carries Go's name for the function, `[GoWrapper("One[...]",
"ConstraintFuncValue/lib")]`, so `runtime.FuncForPC` reads `ConstraintFuncValue/lib.One[...]` as Go does, and its
frame is left out of a traceback, as Go leaves out its instantiation wrapper. (Guarded by the same row: equality
across sites, inferred and explicit, a second instantiation, a second package, the names, and a lookup by `Pointer()`
in a slice of funcs; and by `TestFuncValueKeySpellsFunctionLocalTypes`.)
<!-- 2026-12-18, C1 NOTE 2 fold (COORD 20261218T034933Z, the A-reviewer's SHOULD-FIX 1): at ea67a343c7 the row printed
     `false false false true`, `main.main.func0 main.main.func4 main.main.func17`, `false` and `-1` where Go prints
     `true true false true`, `ConstraintFuncValue/lib.One[...] ConstraintFuncValue/lib.Walk[...] main.own[...]`, `true`
     and `1`. -->

A proxy is named after the element's C# name, the name go2cs-gen gives the proxy class. A type declared inside a
function is lifted under that function's prefix, so `type item` in `first` is `first_item`, and its proxy is
`first_itemжNamerᴾ`. Two functions that each declare `item` get two distinct proxies:

<!-- source: src/tests/Behavioral/LocalTypeConstraintProxy/LocalTypeConstraintProxy.go:35-37 -->
```go
	type item struct{ *base }
	f := one[*item]
	return f(&item{&base{"first value"}}) + " / " + one(&item{&base{"first call"}})
```
<!-- source: src/tests/Behavioral/LocalTypeConstraintProxy/LocalTypeConstraintProxy.cs.target:53-54 -->
```csharp
    var f = global::go.golib.GoFuncValue.Of<Func<ж<first_item>, @string>>("go2cs/LocalTypeConstraintProxy.one[*go2cs/LocalTypeConstraintProxy.item] ж<first_item>", [GoWrapper("one[...]")] (ж<first_item> ᴛ0) => one<first_itemжNamerᴾ>(ᴛ0));
    return f(Ꮡ(new first_item(Ꮡ(new @base("first value"))))) + " / "u8 + one<first_itemжNamerᴾ>(Ꮡ(new first_item(Ꮡ(new @base("first call")))));
```

Where two such pairs of a package would have one name, `*item` under `api.Object` and under `meta.Object`, or the pointers to
two packages' `Node` under one constraint, each name takes its package, `itemжapiꓸObjectᴾ` and `itemжmetaꓸObjectᴾ` (the import
path stands for it where two of the packages have one name), and the record gives the name to go2cs-gen as `ProxyName`. The
converter reads the pairs off the package's instantiations before it writes anything (`proxyNameCollisions.go`), so every other
proxy keeps the plain name. Row: `PointerUnderConstraintsOfOneName`.

Both halves of the name are the C# names, also where go2cs renames a type because C# keeps its name: `*record` under the constraint
`safe` has the proxy `ΔrecordжΔsafeᴾ`, and `*Main` under `counted` has `ΔMainжcountedᴾ` (`declaredSimpleName`). Row: `ReservedNameShadows`, file
`renamedtypes.go`.

A value of an instantiation under a SELF-referential constraint is wrapped the same way when the type parameter is a
direct parameter. The lambda passes the box, which converts to the self-referential proxy, and casts the result back,
as a call does:

<!-- source: src/tests/Behavioral/LocalTypeConstraintProxy/LocalTypeConstraintProxy.go:54-55 -->
```go
	pick := smaller[*ranked]
	return smaller(a, b).label + " " + pick(b, a).label
```
<!-- source: src/tests/Behavioral/LocalTypeConstraintProxy/LocalTypeConstraintProxy.cs.target:75-76 -->
```csharp
    var pick = global::go.golib.GoFuncValue.Of<Func<ж<third_ranked>, ж<third_ranked>, ж<third_ranked>>>("go2cs/LocalTypeConstraintProxy.smaller[*go2cs/LocalTypeConstraintProxy.ranked] ж<third_ranked>", [GoWrapper("smaller[...]")] (ж<third_ranked> ᴛ0, ж<third_ranked> ᴛ1) => ((ж<third_ranked>)(smaller<third_rankedжLesser>(ᴛ0, ᴛ1))));
    var evalᴛ1 = ((ж<third_ranked>)(smaller<third_rankedжLesser>(a, b)));
```

A method value has the same two types to join. Where `type chain[T chain[T]] interface{ Is(T) bool; Next() T }` is instantiated
with `*node`, its C# method takes the proxy, and Go's `w.Is` is a `func(*node) bool`. The value is a lambda with Go's parameters
over the interface that `w` holds at that point, and a nil `w` panics there, as in Go:

<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/methodvalue.go:45 -->
```go
	f := w.Is
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/methodvalue.cs.target:69-70 -->
```csharp
    var recvʗ1 = builtin.nonnil(w);
    var f = [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ1.Is(p1);
```

A method of the interface that names no such parameter stays a method group. `defer w.Is(s)` takes the thunk,
`defer((ᴛ0, ᴛ1) => ᴛ0.Is(ᴛ1), builtin.nonnil(w), s, ref ᒐ)`. (Guarded by `ParameterizedInterfaceAdapters`, compared with
`go run`, and `TestMethodValueOverAProxyTakesThePointer`.)

A self-referential type parameter that the function also reaches through a slice, a func, a `*T` or a variadic `...T`
[takes a shape witness](#a-self-referential-constraint-takes-a-shape-witness-where-a-t-is-held) instead of the proxy, so
its value is a plain method group, `each<ж<node>, nodeжLesserΔshape>`.

Guarded by: `LocalTypeConstraintProxy`, output-compared against `go run`. Its local types sit in two functions under a
non-self constraint and in a third under a self-referential one, and the embedded type is named `base`, a C# keyword.
<!-- 2026-12-19, C1 N2 (COORD 20261218T100635Z). At 740d94f1fe the converter spelled the proxy from the Go name
     (`one<itemжNamerᴾ>`, CS0246 x4 and CS1503 x4 in the TestFuncValueKeySpellsFunctionLocalTypes repro), and any value
     of a self-referential instantiation panicked the converter: the slice-widening pre-pass visitor
     (newGenericRouteVisitor) has no package and no package set, so constraintProxyFor took the foreign branch and
     registered into a nil set. That visitor is now a route probe: constraintProxyFor answers whether the self-referential
     route applies and records nothing, since its options are zero and it would have cached an empty record set for the
     interface's package. With the probe and no wrapper, the value emitted `smaller<ж<third_ranked>>` (CS8917 x2). -->

A written instantiation follows the same routes as an inferred call. When the callee has a `[]N` parameter, the type
arguments are the pointer and its witness, and the slice is passed as it is; a `nil` argument passes `default`. When the
callee reaches the type parameter directly, the type argument is the proxy:

<!-- source: src/tests/Behavioral/ExplicitConstraintInstantiation/ExplicitConstraintInstantiation.go:33-38 -->
```go
	fmt.Println(lib.Walk[*item](nil))
	fmt.Println(lib.Walk[*item](xs))
	fmt.Println(lib.Walk(xs))

	// A written instantiation of a callee that reaches T directly.
	fmt.Println(lib.One[*item](xs[0]))
```
<!-- source: src/tests/Behavioral/ExplicitConstraintInstantiation/ExplicitConstraintInstantiation.cs.target:47-51 -->
```csharp
    fmt.Println(lib.Walk<ж<item>, lib.NamerΔshapeDyn<ж<item>>>(default));
    fmt.Println(lib.Walk<ж<item>, lib.NamerΔshapeDyn<ж<item>>>(xs));
    fmt.Println(lib.Walk<ж<item>, lib.NamerΔshapeDyn<ж<item>>>(xs));

    fmt.Println(lib.One<itemжNamerᴾ>(xs[0]));
```

A type parameter that no parameter or result mentions takes the proxy as well, since the box would not satisfy the
constraint. `viaGeneric` makes a `[]T`, so it takes
[the shape witness](#a-generic-function-that-builds-a-container-of-its-type-parameter-takes-a-shape-witness) instead, and
the type argument is the pointer itself:

<!-- source: src/tests/Behavioral/ExplicitConstraintInstantiation/ExplicitConstraintInstantiation.go:41-42 -->
```go
	fmt.Println(viaGeneric[*item]())
	f := viaGeneric[*item]
```
<!-- source: src/tests/Behavioral/ExplicitConstraintInstantiation/ExplicitConstraintInstantiation.cs.target:53-54 -->
```csharp
    fmt.Println(viaGeneric<ж<item>, lib.NamerΔshapeDyn<ж<item>>>());
    var f = viaGeneric<ж<item>, lib.NamerΔshapeDyn<ж<item>>>;
```

So does a callee that [makes the type parameter's zero value](#a-generic-function-that-uses-the-zero-value-of-its-type-parameter-takes-a-shape-witness),
because the proxy's is a null reference.

Guarded by: `ExplicitConstraintInstantiation`, output-compared against `go run`, which also covers exported functions
whose results mention anonymous structs, in the main package and in `lib`.
<!-- 2026-12-19, C1 N3 (COORD 20261218T100635Z). At 8445db4272 `lib.Walk[*item](nil)` and `viaGeneric[*item]()`
     both emitted the box as the type argument (`lib.Walk<ж<item>>`, `viaGeneric<ж<item>>`, CS0311): a written
     instantiation never reached the call-site routing, and a type parameter no argument reaches had no route. Three
     cures: typeParamUnreached sends an unreached T to the proxy route; sliceOnlyConstraintTypeArg renders a written
     `[]T`-only type argument as the constraint and elementWiseSliceWidening reads the callee's generic signature
     instead of the instantiated one; a nil argument skips the widening, whose `widen(default, …)` was CS0121-ambiguous
     between the slice and func overloads. CS0050 did not reproduce on this base: an exported function's anonymous
     struct result lifts public (`Anon_R0`), including slice, pointer, map, tuple and unexported-field forms and reuse
     of a lift first made inside a function. The func-typed result `func() struct{M int}` is refused as raw Go text
     here and is cured by the nested-lift seat (claude/c1-nested-lift, 4e8f826ba9). -->
### A pointer under a generic, in-place or another package's constraint takes the proxy too

The constraint a pointer meets need not be a named interface without type parameters. Each form below takes a proxy
named for the element and the constraint, as `itemжNamerᴾ` is:

<!-- source: src/tests/Behavioral/GenericConstraintProxy/main.go:34-35 -->
```go
	fmt.Println(size(&sized{1}), lib.Size(&sized{2}), inner(&sized{3}), lib.Inner(&sized{4}))
	fmt.Println(walk[item](&steps{2}, item{5}), lib.Walk[item](&steps{2}, item{6}), innerMove[item](&steps{2}, item{7}))
```

<!-- source: src/tests/Behavioral/GenericConstraintProxy/main.cs.target:61-62 -->
```csharp
    fmt.Println(size<sizedжlenerᴾ>(Ꮡ(new sized(1))), lib.Size<sizedжLenerᴾ>(Ꮡ(new sized(2))), inner<sizedжinner_Tᴾ>(Ꮡ(new sized(3))), lib.Inner<sizedжInner_Tᴾ>(Ꮡ(new sized(4))));
    fmt.Println(walk<item, stepsжmoverᴾ>(Ꮡ(new steps(2)), new item(5)), lib.Walk<item, stepsжMoverᴾ>(Ꮡ(new steps(2)), new item(6)), innerMove<item, stepsжinnerMove_Mᴾ>(Ꮡ(new steps(2)), new item(7)));
```

- **A generic constraint** (`[T any, M mover[T]]`) is closed over the call's type arguments, and the record says so:
  `GoImplement<steps, mover<item>>(Closed = true, ConstraintProxy = true)` gives `class stepsжmoverᴾ : mover<item>`.
- **A constraint written in place** (`[T interface{ Len() int }]`) is met through its lift, `inner_T`. An exported
  function's lift is published by its declaration (`GoInlineConstraintLift`), and an importer names it from there.
- **Another package's constraint** is recorded by the package that writes the call, which declares the proxy.

A pointer to a struct that has the constraint's method only from an **embedded interface** (`type embI struct{ lib.Namer }`,
at any depth) has no such method in C#, because the converted struct exposes the field and declares nothing for the promotion. Each
way to carry the pointer calls the field's value instead: the proxy (`m_box.Value.Namer.Name()`), a pair witness
(`self.Value.Namer.Name()`), and the dynamic witness through the method set that go2cs-gen generates for the struct. The
field is read at each call, so a new value put there is seen, and a nil one panics as in Go. (Guarded by
`ConstraintStructEmbeddedInterface`, compared with Go, the converter's `TestShapeWitnessCallsAnEmbeddedInterface`, and
GenTests `GoMethodSetTests`.)

A pointer to a **generic** element takes one proxy class for every instantiation, declared over the element's type
parameters (`class boxжlenerᴾ<T> : lener`), so generic code can name it at its own parameters:

<!-- source: src/tests/Behavioral/GenericConstraintProxy/elements.go:23-27 -->
```go
func open[T any](v T) int {
	b := &box[T]{}
	fmt.Println(walk[T](b, v))
	return size(b) + size(same(b))
}
```

<!-- source: src/tests/Behavioral/GenericConstraintProxy/elements.cs.target:34-38 -->
```csharp
internal static nint open<T>(T v) {
    var b = Ꮡ(new box<T>());
    fmt.Println((walk<T, boxжmoverᴾ<T>>(b, v)).OrTypedNilOf());
    return size<boxжlenerᴾ<T>>(b) + size<boxжlenerᴾ<T>>(same(b));
}
```

The record names the element's definition. A constraint that is generic as well needs its arguments over the element's
parameters, which a `typeof` cannot name, so golib's placeholder types stand for them by position:

<!-- source: src/tests/Behavioral/GenericConstraintProxy/package_info.cs:55-57 -->
```csharp
[assembly: GoImplement(typeof(box<>), typeof(aller<slice<go.golib.GoTypeParameter0>>), Closed = true, ConstraintProxy = true)]
[assembly: GoImplement(typeof(box<>), typeof(lener), ConstraintProxy = true)]
[assembly: GoImplement(typeof(box<>), typeof(mover<go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true)]
```

`GoTypeParameter0` is the element's first parameter, and go2cs-gen writes `class boxжmoverᴾ<T> : mover<T>` for the last
line. The converter reads the arguments from the element's methods (`openProxyConstraint`), because the call alone
cannot tell a `string` the method names from one that is the element's `T`. An element that has more than eight type
parameters is refused with `GO2CS2005`. A constraint with a type parameter that none of its methods names has no such record
and takes a witness ([below](#a-constraint-with-a-type-parameter-that-no-method-names-takes-the-dynamic-witness)).

A placeholder is an empty struct, and C# checks what stands in a `typeof` against the constraints of the generic type. So where
the interface's own type parameter has a constraint with terms or methods (`type Acc[T Number] interface{ … }`), the record names
the interface's definition and writes the arguments beside it, each generic type among them as its definition with its arguments after it:

<!-- source: src/tests/Behavioral/GenericConstraintProxy/package_info.cs:65 -->
```csharp
[assembly: GoImplement(typeof(sum<>), typeof(adder<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
```

<!-- source: src/tests/Behavioral/GenericConstraintProxy/package_info.cs:69 -->
```csharp
[assembly: GoImplement(typeof(tagged<>), typeof(stocker<,>), InterfaceTypeArguments = new[] { typeof(go.GenericConstraintProxy.lib_package.Num<>), typeof(go.golib.GoTypeParameter0), typeof(go.golib.GoTypeParameter0) }, Closed = true, ConstraintProxy = true)]
```

(Guard: `GenericConstraintProxy`, `numeric.go`.)

**The type parameter asked of an interface value** (`v.(T)`, `case T:`) matches the pointer Go looks for: golib's assertion
finds the box the value holds, with or without an interface's adapter around it, and puts it into a proxy of its own. A
miss panics with the pointer's Go name, `interface conversion: interface {} is *main.other, not *main.sized`. A type
built of the type parameter (`v.([]T)`, `case *T:`) would name the proxy in C#, so a function that asks for one
[takes a shape witness](#a-generic-function-that-builds-a-container-of-its-type-parameter-takes-a-shape-witness).

(Guarded by `GenericConstraintProxy`, output-compared vs Go, and in the converter by
`TestSiblingConstraintNestedAndPointerArguments` and `TestClosedGenericConstraintPointerArgument`.)

A constraint with type TERMS beside its methods (`interface{ ~int; String() string }`) takes its
implementer as a type argument instead: see
[A constraint with a type term and methods takes its implementer as a type argument](#a-constraint-with-a-type-term-and-methods-takes-its-implementer-as-a-type-argument).
<!-- This paragraph said the shape did not build (CS8920, CS0535) until C1's class C cured it; P6's union-method seat
     (COORD 20261202T045711Z) points it at the rule. -->

## A method expression on a type parameter is a lambda over its receiver `p0`
<!-- 2026-12-01, P6 type-param idioms seat (fdd9de1ac2, and P3's SF1 on it). -->

Go's `T.String`, with T a type parameter constrained by a method-set interface, is a function value taking the
receiver as its first argument. C# has no method group for a type parameter's interface method, so the expression
emits a typed delegate over a lambda whose first parameter `p0` is the receiver and whose remaining parameters are
the method's own; a direct call `T.String(x)` invokes that delegate:

<!-- source: src/tests/Behavioral/TypeParamMethodExpression/main.go:41 -->
```go
func Apply[T fmt.Stringer](x T) string { return T.String(x) }
```

<!-- source: src/tests/Behavioral/TypeParamMethodExpression/main.cs.target:49-51 -->
```csharp
public static partial @string Apply<T>(T x)
    where T : fmt.Stringer
{ return ((Func<T, @string>)([GoWrapper("Apply[...].T.String")] (p0) => p0.String()))(x); }
```

The call through `p0` binds against the constraint `where T : fmt.Stringer`, so it reaches the same method a call
through a T value reaches. Inside a declaration that carries a SHAPE WITNESS for the parameter, T has no such
constraint: a generic type instantiated at a pointer argument (`Bag[*Ref]`, where only `*Ref` has `String`) takes an
extra witness parameter, `Bag<T, TΔStringer> where TΔStringer : struct, StringerΔshape<T>`, and its methods call
through the witness. The method expression does the same:

<!-- source: src/tests/Behavioral/TypeParamMethodExpression/main.cs.target:81-83 -->
```csharp
internal static partial @string First⁔<T, TΔStringer>(/*this*/ Bag<T, TΔStringer> b)
    where TΔStringer : struct, StringerΔshape<T>
{ return ((Func<T, @string>)([GoWrapper("Bag[...].First.T.String")] (p0) => TΔStringer.String(p0)))(b.xs[0]); }
```

Guarded by the `TypeParamMethodExpression` behavioral test (a method value and a direct call on a type parameter,
a method with its own argument, value, named and pointer type arguments with an explicit interface argument, and a
generic type's methods at a pointer argument with a witness and at a value argument without one, output-compared
vs Go).

## A type-parameter value converted to an interface its constraint does not reach goes through `any`

C# checks a constraint nominally, so a value of type `T` converts to an interface only when `T`'s constraint
is that interface, embeds it, or inherits it as a structural base. Go converts whenever the method set
suffices, so a constraint that spells the methods itself (`T interface{ String() string }` handed to a
`fmt.Stringer`), or one with more methods than the target, has no C# conversion at all. The converter routes
such a value through `any` and golib's run-time interface assert, which binds the dynamic type's methods from
its own assembly, exactly as `any(v).(fmt.Stringer)` does:

<!-- source: src/tests/Behavioral/TypeParamInterfaceConversion/main.go:60-63 -->
```go
func show[T interface{ String() string }](v T) string {
	var s fmt.Stringer = v
	return s.String()
}
```
<!-- source: src/tests/Behavioral/TypeParamInterfaceConversion/main.cs.target:67-72 -->
```csharp
internal static partial @string show<T>(T v)
    where T : show_T
{
    v = v.ΔCopy();

    fmt.Stringer s = ((any)(v).OrTypedNilOf())?._<fmt.Stringer>();
```

The explicit conversion takes the same route, so `fmt.Stringer(v)` and `var s fmt.Stringer = v` agree:

<!-- source: src/tests/Behavioral/TypeParamInterfaceConversion/main.go:68 -->
```go
		b.WriteString(fmt.Stringer(v).String())
```
<!-- source: src/tests/Behavioral/TypeParamInterfaceConversion/main.cs.target:83 -->
```csharp
        Ꮡb.WriteString(((fmt.Stringer)((any)(v).OrTypedNilOf())?._<fmt.Stringer>()).String());
```

A constraint that embeds the interface keeps the plain conversion:

<!-- source: src/tests/Behavioral/TypeParamInterfaceConversion/main.go:146 -->
```go
func control[T embeds](v T) namer { return v }
```
<!-- source: src/tests/Behavioral/TypeParamInterfaceConversion/main.cs.target:223-229 -->
```csharp
internal static namer control<T>(T v)
    where T : embeds
{
    v = v.ΔCopy();

    return v;
}
```

Why: no `[GoImplement]` record can serve, because the generic body never sees the dynamic type, and an
inheritance edge on the constraint would invent a relation the Go tree lacks. The run-time assert answers the
question Go answers, from the type argument the call actually supplied, including one declared in another
assembly. `OrTypedNilOf()` keeps a nil pointer's dynamic type, and `?.` keeps a null as Go's nil interface (an
interface type argument holding nil converts to nil in Go too). A conversion whose target is itself a type parameter
(`U(v)`) is not an interface conversion and keeps its own route. A POINTER type argument arrives as the
constraint proxy, which holds a nil pointer as `ж<T>.NilBox` (as the ordinary pointer adapter does), so
`ret[*P](nil)` is a non-nil interface holding `(*P)(nil)`, as in Go. The ZERO value of such a type argument would
be a null proxy, which converts to Go's nil interface, so a function that makes one
[takes a shape witness](#a-generic-function-that-uses-the-zero-value-of-its-type-parameter-takes-a-shape-witness).

Limit: the assert costs a type test and, the first time per dynamic type and interface, a binder lookup that
golib caches. Only the sites the constraint does not reach pay it.

Guarded by: `TypeParamInterfaceConversion` (every conversion site Go has: assignment, explicit conversion,
return, argument, slice, map, channel and struct-field elements, a multi-value return, a generic type's method,
`error` as the target, a pointer type argument and a typed nil one, an interface type argument nil and not, with the
embedding and structural-base constraints as controls), output-compared vs Go; `TestTypeParamTargetConversionKeepsItsNumericRoute`
(`U(v)` keeps `builtin.ConvertToType<U>`).
<!-- 2026-12-02, H (COORD 080655Z): P3's FOUND 3 (073741Z). At master 4e3850f0b8 every implicit site failed to
compile (CS0266, CS1503, CS0029; 12 in the row) and the explicit `namer(v)` was a C# cast that threw
InvalidCastException at run time. The proxy's nil-box half: with the converter cure alone, `ret[*P](nil)`
panicked "interface is nil, not main.namer", because ConstraintProxyImplTemplate stored a null box and the
assert's interface tier keeps the adapter view for a null box. typeParamReachesInterface (interfaceConversion.go)
is the predicate. -->

## A SELF-REFERENTIAL generic method-set constraint uses a box-wrapping proxy as the type argument

The widen-to-the-interface escape above works only when the constraint interface is **non-generic**
(`N=Node`, so `N` can *be* `Node`). crypto/elliptic's `nistCurve[Point nistPoint[Point]]` — where
`nistPoint[T]` is a **generic, self-referential** method-set interface (`Add(T,T) T`,
`SetBytes([]byte) (T,error)`, …) — cannot: you can't substitute `Point = nistPoint<Point>` (infinite
regress), and the golib box `ж<P224Point>` cannot *nominally* implement `nistPoint<ж<P224Point>>`
(it is a sealed golib type in another assembly, and Go's structural satisfaction has no C# analog).
Four coordinated pieces make it convert **and dispatch**:

1. **The constraint interface is emitted GENERIC.** A method-set interface whose own Go type
   parameter is used in its member signatures carries its `<T>` (and constraints) in C#, exactly like
   a generic struct — `partial interface nistPoint<T> { … T Add(T, T); (T, error) SetBytes(slice<byte> _); }`.
   Without it the declaration is arity-0 yet the constraint that references it spells the arity-1
   `where Point : nistPoint<Point>` (CS0308) and every bare `T` is undefined (CS0246). (Go's
   operator-only constraint interfaces are arity-0 *in Go*, so this is disjoint from the `<ΔT>`
   operator machinery.)

2. **One GENERIC adapter class** implements the outer interface: `nistCurveжCurve<Point> : Curve,
   IжAdapter where Point : nistPoint<Point>` wrapping `ж<nistCurve<Point>>` — NOT a class per
   instantiation. The converter's `GoImplement` records are per-instantiation but all resolve to the
   open form here, so `ImplementGenerator` de-dups on the open `(struct, interface)` pair and forwards
   its type parameters and the struct's own constraint (`GetGenericConstraintClause`). The converter
   composes the reference name+args separately (`nistCurveжCurve<…>`, base+`ж`+iface, then the closed
   args) so the type arguments do not bake into the identifier (`nistCurve<…>жCurve` is CS1526).

3. **A self-referential PROXY stands in for the type argument.** For each concrete pointer type used
   to instantiate the generic (`nistCurve[*P224Point]`), the converter renders the type argument as a
   generated proxy `P224PointжnistPoint` (element-simple+`ж`+iface-simple) instead of the box `ж<P224Point>`,
   and records `[assembly: GoImplement<P224Point, nistPoint<P224Point>>(ConstraintProxy = true)]` (the
   interface's own argument is a placeholder). `ImplementGenerator.EmitConstraintProxy` emits:

   <!-- illustration: not converter output -->
   ```csharp
   internal sealed class P224PointжnistPoint : nistPoint<P224PointжnistPoint>, IжAdapter {
       private readonly ж<P224Point> m_box;
       public P224PointжnistPoint(ж<P224Point> box) => m_box = box;
       public static implicit operator P224PointжnistPoint(ж<P224Point> box) => new(box);
       public static implicit operator ж<P224Point>(P224PointжnistPoint proxy) => proxy.m_box;
       // T rewritten to the proxy itself; the implicit conversions marshal every T-boundary:
       P224PointжnistPoint nistPoint<P224PointжnistPoint>.Add(P224PointжnistPoint a, P224PointжnistPoint b) => m_box.Add(a, b);
       (P224PointжnistPoint, error) nistPoint<P224PointжnistPoint>.SetBytes(slice<byte> b) => m_box.SetBytes(b);
       // …
   }
   ```

   The proxy implements the interface **over itself**, so `Point = P224PointжnistPoint` satisfies
   `where Point : nistPoint<Point>` (CS0311 otherwise) *and* resolves every `p.Add(…)`/`newPoint().SetBytes(…)`
   call inside `nistCurve`'s body. The implicit `ж<P224Point>`↔proxy conversions do all the T-boundary
   marshalling automatically: each forwarder is a bare `m_box.M(args)` (arguments unwrap to the box on
   the way in, results rewrap to the proxy on the way out — including element-wise inside a
   `(T, error)` tuple), and a value flowing into a `Point`-typed position (`base: Ꮡ(new P224Point(…))`)
   converts implicitly at the site. The proxy forwards to the element's **exported** `ж`-extensions even
   cross-assembly (`m_box.SetBytes` binds nistec's extension from crypto/elliptic).

4. **A `func()`-typed field's method-group initializer is re-wrapped as a lambda.** `nistCurve`'s
   `newPoint func() Point` becomes `Func<P224PointжnistPoint>`, but a method group (`newPoint: nistec.NewP224Point`,
   returning `ж<P224Point>`) cannot convert to it — a C# method-group conversion does not apply the
   user-defined implicit operator (CS0407). Inside a constraint-proxy composite the converter re-wraps
   such an initializer as a lambda, `newPoint: () => nistec.NewP224Point()`, whose *return* position
   does apply the conversion.

5. **The proxy forwards the WHOLE method set, embedded interfaces included.** A Go constraint
   interface may embed others, and Go embedding emits as C# interface inheritance — so the members a
   proxy must forward are not the ones the constraint DECLARES but the ones its method set CONTAINS.
   Walking `GetMembers()` only would forward the declared half, and any member reached through
   an embed would be absent: the proxy would not implement its own interface (CS0535, one per
   inherited member). `net/http` shows it at full size; its `clientserver_test.go` declares

   ```go
   type TBRun[T any] interface {
       testing.TB
       Run(string, func(T)) bool
   }
   ```

   giving proxies for `*testing.T` and `*testing.B` that must forward `Run` and every member of the
   embedded `testing.TB`. `AllInterfaces` is transitive, so a two-level embed needs no recursion of the
   emitter's own.<!-- at the fix: each proxy was missing all 18 members of testing.TB, 36 diagnostics, the last wall
   but one in front of a 1,352-verdict suite. -->

   Each member is qualified by **its own declaring interface**, not by the constraint: C# explicit
   interface implementation must name the interface that declares the member, so `void Derived.M()` is
   CS0539 when `M` comes from `Base`. A generic embed is closed over the proxy exactly as the
   constraint itself is (`Bar<T>` embedded in `Foo<T>` forwards as `Bar<proxy>.M`), reusing the same
   `RenderWithProxy` substitution. The constraint's OWN members are emitted first in declaration order,
   so a proxy that embeds nothing forwards exactly its declared members in order; the embedded
   sets follow, ordered by rendered reference so the emission does not depend on the order
   `AllInterfaces` happens to report. The interface-ADAPTER path beside it walks base interfaces the
   same way.

(Guarded by `GenericPointerInterfaceImpl` — a self-referential `curve[Point point[Point]]` implementing
`Curve` via pointer receiver, instantiated two ways, with a `newPoint func() Point` field and a
`(T, error)`-returning constraint method, values vs Go — and by `ConstraintProxyEmbeddedInterface` for
the method-set walk: a constraint embedding `Middle` embedding `Base`, so one member arrives one level
deep and another two, recorded from two instantiation sites to exercise the per-pair de-duplication,
output-compared vs `go run`. Reverting the walk reproduces CS0535 on `Middle.Size()` and `Base.Name()`
— both levels. Embedding the constrained generic is
[the next section](#a-struct-embedding-the-constrained-generic-promotes-its-members--three-residual-crypto-curve-fixes).)

6. **An interface that constrains ITSELF takes the proxy as the record's placeholder.** Go 1.26 lets
   a generic type name itself in its own type-parameter list — `type GraphNode[N GraphNode[N]]
   interface { Next() N; Owner() *Graph[N] }`, and `type Graph[N GraphNode[N]] struct`, a cycle that
   earlier Go versions reject as "invalid recursive type". The interface declaration carries
   `where N : GraphNode<N>`, and C# enforces it on an attribute's type arguments too, so the element
   placeholder in `GoImplement<gnode, GraphNode<gnode>>` would be CS0315 on the record itself. For such an interface
   (`interfaceConstrainsItself`) the placeholder is the proxy, `GraphNode<gnodeжGraphNode>`: it
   implements the interface over itself, so it satisfies the bound by construction, and the generator
   reads only the interface's open definition. Every other record keeps the element. The proxy is
   generated into the class that carries the record, so the placeholder is named bare. (Guarded by
   `SelfRefGenerics`: the cycle at a pointer instantiation, values vs Go.)

### A FOREIGN interface's proxy is the interface package's: concrete when it published one, else its generic proxy

The proxy is the type argument, so it is part of the instantiated type's identity: `lib.Ord2[*elem.Node]`
is ONE C# type only if every package that names it names ONE proxy. So no package ever declares a
proxy for an interface another package declares; a second importer would declare a second one. The
choice is made in `foreignConstraintProxy`, by two rules:

1. **A concrete proxy the interface's package PUBLISHED for the element wins.** That package records the
   pair wherever it closes the constraint over the element, which it can do only for an element it
   imports, and every instantiator imports it, so every importer reads the same record
   (`publishedConstraintProxyElements`, from whichever source `loadImportedTypeAliases` reads, applying
   nothing). std's crypto/ecdh and crypto/ecdsa name `fips140/ecdh`'s and `fips140/ecdsa`'s
   `P256PointжPoint` this way. The element's package cannot publish one for a foreign interface: that
   would be the consumer-local proxy this rule forbids. Two published proxies of one name (two elements
   called `Node`) are refused by name, leaving the box.
2. **Otherwise the interface package's GENERIC proxy, closed over the element**:
   `lib.Ord2<lib.жLesser<elem.Node>>`. go2cs-gen publishes `жLesser<E> : Lesser<жLesser<E>>` beside every
   interface a package declares and closes over the parameter it constrains (`where T : Lesser<T>`, named
   or an inline lift; `ConstraintProxyGenerator`, driven by the constraint clauses, so the converter
   writes no record for it). It cannot forward by itself, because the element's Go methods are extension
   methods over `ж<Node>` and an extension method does not bind through a type parameter. So each
   forwarder calls a static slot typed over the box, and every package that instantiates the constraint
   records the pair, `GoImplement<elem.Node, lib.Lesser<elem.Node>>(ConstraintProxy = true)`, which
   for a FOREIGN interface the generator turns into a `[ModuleInitializer]` binding the slots
   (`lib.жLesser<elem.Node>.ᴛLess = static (recv, ᴛ0) => recv.Less(ᴛ0);`). A module initializer runs
   before any code of its assembly, so no value of the type exists unbound, including one made by
   reflection. Every binder binds the same methods, so a second changes nothing. A slot nobody bound
   panics naming the proxy, the element, the interface and the method.

**Cost:** a generic-proxy forwarder makes one delegate call per forwarded method, where a concrete
proxy calls the extension directly. The standard library pays nothing, since all of its
foreign-interface sites take rule 1.

A WRITTEN instantiation in a type position, such as a type assertion or a conversion, renders through
the resolved type whenever an argument takes a proxy (`proxiedTypeInstantiation`, gated to that case).
The AST walk would render the box, `lib.Ord2<ж<elem.Node>>`, which is another type. To reflection, a proxy
is the pointer it stands for: `%T` prints `lib.Ord2[*ForeignConstraintProxy/elem.Node]`, and
`reflect.Set` of a `*elem.Node` into the proxy-typed field stores it wrapped. (Guarded by
`ForeignConstraintProxy`: two, three and four packages, named and inline, b1's value received,
assigned, boxed, asserted, `%T` and `reflect.TypeOf` compared, and a reflect-created value filled
through `reflect`, output-compared vs Go. Also GenTests `ForeignConstraintProxyTests`, which executes
separately built assemblies.)

Where the interface itself is instantiated, `var d lib.Keyed[*S] = &S{7}`, the record of the conversion names the proxy by its
package class, `GoImplement<S, go.lib_package.Keyed<go.lib_package.жKeyed<S>>>(Pointer = true)`: the `lib.` of the file's own using
directive means nothing in `package_info.cs` and in the generated files (`qualifiedConstraintProxyArg`; guarded by
`ForeignSelfConstraintValue`, red at its base with CS0246).

Inside the brackets of an instantiation's name, Go qualifies every defined type by its import path, at
any depth: `%T` of a `main.Plain[[]lib.Item]` prints `main.Plain[[]example/lib.Item]`, and a map,
channel, func or nested instantiation argument does the same. Outside the brackets the package name
stays (`[]lib.Item`). golib's type naming carries the bracket depth across the composite argument, so a
composite argument names its defined types by path like a named one. An anonymous struct argument is spelled
as Go spells it, `main.Plain[struct { X example/lib.Item }]`, never by the C# type go2cs declares for it. An
unnamed array argument prints its length as `?`, a known limit
([Known issues](../KnownIssues.md#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value)). (Guarded by
`TypeArgumentImportPath`, output-compared vs Go, and GolibTests `TypeArgumentImportPathTests`.)
<!-- 2026-12-18, C1 NOTE 3: before this, an unnamed (composite) type argument fell back to GoTypeName,
     which qualified by package NAME; measured red at 354c485e9d (2 of 4 GolibTests). -->

### A generic function that uses the zero value of its type parameter takes a shape witness

Go's zero value of `T` = `*pod` is a nil `*pod`: its methods run with a nil receiver, and an interface that holds it is
not `nil`. The adapter and the constraint proxy that carry a pointer to a method-set constraint are C# objects, whose
zero value is a null reference: a nil interface, with no method to call. So a function takes a
[shape witness](#the-pointer-method-idiom-t-any-pt-interface-t-m--erases-pt-and-calls-its-methods-through-a-shape-witness)
where its body makes a zero `T` and uses a `T` as a method receiver or as an interface:

<!-- source: src/tests/Behavioral/ExplicitConstraintInstantiation/zero.go:41-46 -->
```go
func send[T namer](xs []T) namer {
	c := make(chan namer, 1)
	var z T
	c <- z
	return <-c
}
```
<!-- source: src/tests/Behavioral/ExplicitConstraintInstantiation/zero.cs.target:56-63 -->
```csharp
internal static namer send<T, TΔnamer>(slice<T> xs)
    where TΔnamer : struct, namerΔshape<T>
{
    var c = new channel<namer>(1);
    T z = builtin.GoZero<T>();
    c.ᐸꟷ(((any)(z.ΔCopy()).OrTypedNilOf())?._<namer>());
    return ᐸꟷ(c);
}
```

A zero `T` comes from a `var`, a named result, `new(T)`, a `make` whose length is not the constant 0, a slice's capacity
past its length that a reslice shows (`s = s[:1]`), an array, a map, a channel, a struct field or an assertion to `T`. The converter does not trace which value reaches the use. A function
that only makes the zero value (`func pick[T namer](_ T) T { var z T; return z }`) keeps its route, since the null
reference converts back to a nil pointer.

Guarded by: `ExplicitConstraintInstantiation` (`zero.go`: a `var`, a named result, `new`, `make`, a map miss and a send,
under named, in-place, generic, self-referential and `comparable` constraints, over a pointer and a value, here and in another package),
output-compared vs Go.
<!-- 2026-12-22 (COORD 20261222T085216Z, from the account A reviewer's audit): the []T widening bound T to the interface,
     and `zeroSlice(ps) == nil` was true. The proxy route refused the same body by name (GO2CS2005, ruling 2 of
     DESIGN-constraint-proxy-nonself.md); the refusal stays in nonSelfConstraintProxyRefusals.go behind the witness, and no
     conversion measured reaches it. Which part of a body reads the zero value is not traced, so a function can take the
     witness where the adapter would also do: the results are the same, and the call copies no slice. -->

### A generic function that builds a container of its type parameter takes a shape witness

With a pointer as `T`, a `[]T` made in the function is Go's `[]*item`, and an assertion, a type switch, reflect and `%T`
find it as that. Under the constraint proxy it would be a slice of the proxy class, which only the function itself knows. So
a function whose body does one of these takes a
[shape witness](#the-pointer-method-idiom-t-any-pt-interface-t-m--erases-pt-and-calls-its-methods-through-a-shape-witness),
and its `T` is the pointer itself:

- it makes a slice, a map or a channel of `T`, or declares a type that names `T`;
- it hands a value whose type holds `T`, such as `&x`, a `func(T)` or an `[1]T`, to an interface: a result, an argument, a
  field, a channel or a `panic`. `errors.As(err, &e)` is one;
- it asks for such a type: `a.([]T)`, `case *T:`, or `a.(Outer[T])` with a generic interface;
- it hands its `T` to a generic function that does one of them;
- another type parameter is constrained to a type that holds `T`, as `S` is in `func First[S ~[]E, E Namer](s S) S`. The
  argument for `S` is the caller's `[]*item`, so the one for `E` is `*item`. This holds under a self-referential constraint
  too (`func sorted[S ~[]E, E interface{ Less(E) bool }](s S) S`). The pointer of the pointer-method idiom, `P` in
  `[T counter[T], P interface{ *T; add(int) }]`, is no such type parameter, since it is the box of `T`.

<!-- source: src/tests/Behavioral/PointerArgumentContainers/main.go:28-31 -->
```go
func list[T namer](x T) any {
	fmt.Println(x.Name())
	return []T{x}
}
```
<!-- source: src/tests/Behavioral/PointerArgumentContainers/main.cs.target:44-51 -->
```csharp
internal static partial any list<T, TΔnamer>(T x)
    where TΔnamer : struct, namerΔshape<T>
{
    x = x.ΔCopy();

    fmt.Println(TΔnamer.Name(x));
    return slice<T>([x]);
}
```

A body that uses `T` alone keeps the proxy: `return x` as an `any`, `fmt.Println(x)` and `a.(T)` unwrap it.

Guarded by: `PointerArgumentContainers`, output-compared with Go, over 30 forms here and in another package (`siblings.go`
for the last item), by `PointerMethodConstraint` (`onward.go`, for the pointer-method idiom), and by the
converter's `TestShapeWitnessContainerSelection`.
<!-- 2026-12-26 (C3, issues 85 and 110). The rule was there for a library's functions, for the interface another package's
     value takes (foreignGenericValueCall.go). It holds for a program's functions too, and for assertions and
     self-referential constraints. 569 of the 571 packages of the test rows with
     generic code convert to the same text, and so do the library's 24 with a method constraint on a type parameter. The last item: C3, J410 and J411 of the review, 2026-12-27.
     The pointer-method idiom counted as one from 5bae8b19e4 on, so 1.26.12.2 refused what 1.26.12.1 converted (P5, J544, 2026-12-28). -->

### A self-referential constraint takes a shape witness where a T is held

A proxy is a separate C# object around the caller's pointer, so it serves a `T` that the generic only takes and
returns, and a `T` behind a func in a type's field (`newPoint func() Point`), where every use is a call that converts. A `T` that is HELD needs the pointer itself: a value read
back out of a field must be the pointer put in, a map keyed by it must find it, and a `[]*node` the caller passes must
be the slice the function sorts. A func the caller passes (`func() *node`) is no func over the proxy either. So a
declaration whose fields, parameters or results put a self-referential `T` in a struct field, a slice, an array, a map,
a channel, a pointer or another generic type, and a function with a `T` in a func parameter or result, takes a
[shape witness](#the-pointer-method-idiom-t-any-pt-interface-t-m--erases-pt-and-calls-its-methods-through-a-shape-witness),
which leaves `T` the box and moves only the method call:

<!-- source: src/tests/Behavioral/SelfConstraintStorage/storage.go:11-21 -->
```go
type tree[T Lesser[T]] struct {
	root T
	kids []T
}

func (t *tree[T]) min(v T) T {
	if v.Less(t.root) {
		return v
	}
	return t.root
}
```
<!-- source: src/tests/Behavioral/SelfConstraintStorage/storage.cs.target:21-37 -->
```csharp
partial struct tree<T, TΔLesser>
    where TΔLesser : struct, LesserΔshape<T, T>
{
    internal T root;
    internal slice<T> kids;
}

internal static partial T min⁔<T, TΔLesser>(/*this*/ ref tree<T, TΔLesser> t, T v)
    where TΔLesser : struct, LesserΔshape<T, T>
{
    v = v.ΔCopy();

    if (TΔLesser.Less(v, t.root)) {
        return v;
    }
    return t.root.ΔCopy();
}
```

`tree[*node]` is then `tree<ж<node>, nodeжLesserΔshape>`, and `t.root == a` compares the two pointers. The rule reads
the declaration, not its uses, so every package spells the same type. More cases follow it:

* **A method that hands out storage of `T`** (`Children() []N`) takes the witness even where the generic holds no `N`:
  the witness returns the element's own slice, which the proxy cannot.
* **`comparable` beside the methods** (`interface{ comparable; Comparer[E] }`, a set's element) takes it too, since `==`
  on the box is Go's pointer comparison.
* **An exported function of a package other than `main`** (`func Max[E Comparer[E]](a, b E) E`) takes it even where it
  only passes `T` along, because its importers may instantiate it with a value type whose own package cannot name the
  constraint. An unexported one keeps the proxy for its own package's pointers, and takes the witness where such a value
  instantiates it (`set[time.Time]`, `later(t1, t2)` over two times).
* **A constraint that embeds another package's closed interface** (`interface{ testing.TB; Run(string, func(T)) bool }`)
  gives a witness without that interface's unexported method, which no code of this package can call.
* **A function over a type that keeps the proxy** (`func sign[P Point[P]](c *Curve[P])`, where `Curve` reaches its `P`
  only through `newPoint func() (P, error)`) keeps it too.
* **A constraint that takes `T` beside other type arguments** (`[T Pairing[T, K], K any]`) takes the witness in every package and
  form, as `PairingΔshape<T, T, K>`: go2cs-gen writes a proxy for an interface of one type parameter only. A value of such
  an interface over a pointer, `Pairing[*P, string]`, names the pointer itself and is held by an adapter. Guarded by
  `ConstraintOfTwoParameters`.
* **A constraint whose method names a type constrained the same way** (`Owner() *Graph[N]` with
  `Graph[N GraphNode[N]]`) keeps the proxy: `Graph` would carry the witness, and the witness would need itself as a type
  argument.

An importer names the declaring package's witness: `lib.Heap[*item]` is
`lib.Heap<ж<item>, lib.LesserΔshapeDyn<ж<item>, ж<item>>>`, and a value type that `lib` does not declare takes the same
one, `lib.Tree<time.Time, lib.ComparerΔshapeDyn<time.Time, time.Time>>`. A value type `lib` declares takes the generic
witness, `lib.Tree<lib.Cents, lib.ComparerΔshapeOf<lib.Cents, lib.Cents>>`: `lib` records that `Cents` implements
`Comparer<Cents>`, the one instantiation its methods settle, whether or not its own source instantiates it.

Guarded by `SelfConstraintStorage` (fields, slices, a variadic list, a tree, a set with a map key, and a graph whose two
constraints name each other), `SelfConstraintCrossPackage` (another package's heap, minimum and tree, and a type here
that embeds the heap) and `SelfConstraintValues` (values of the constraint's package, of a third package and of the
standard library, and a constraint a third package declares), each output-compared against Go, and by `TestShapeWitnessSelection`.

### A value of an interface that constrains its own type parameter is the proxy

A generic interface can constrain its type parameter by itself, `type Keyed[T Keyed[T]] interface { Double() T; Key() string }`, and
a program can declare a variable of it as well as use it as a constraint. Over a pointer, `Keyed[*S]` renders its type
argument as the proxy, `Keyed<SжKeyed>`, and that is the interface the proxy implements. So the proxy holds the pointer
there, as an adapter does for other interfaces, and go2cs writes no adapter for the pair. A method that returns `T`
returns the proxy, and the call converts it back to the pointer:

<!-- source: src/tests/Behavioral/SelfConstrainedInterfaceValue/main.go:46-48 -->
```go
type holder struct{ k Keyed[*S] }

func (h holder) next() Keyed[*S] { return h.k.Double() }
```
<!-- source: src/tests/Behavioral/SelfConstrainedInterfaceValue/main.cs.target:67 -->
```csharp
internal static partial Keyed<SжKeyed> next(this holder h) { return new SжKeyed(((ж<S>)(h.k.Double()))); }
```

For another package's interface it is that package's generic proxy, `new lib.жKeyed<S>(s)`. The proxy is registered as
the pair's adapter, so an assertion of a `*S` to `Keyed[*S]` finds it. Where the interface does not constrain its own
parameter (`type Lesser[T any] interface { Less(T) bool }`) and a program uses it both as a constraint
(`[T Lesser[T]]`) and as a type (`var l Lesser[*S]`), the value takes an adapter over the pointer itself,
`Lesser<ж<S>>`, whose class is numbered (`SжLesserᴛ2`) because the proxy has the name `SжLesser`.

(Guarded by `SelfConstrainedInterfaceValue`, output-compared against Go.)

### What a proxy forwards, and the instantiations go2cs refuses

Where a constraint keeps the proxy, it is a separate C# object per pointer, wrapping the element's box. So each forwarder marshals every
position of a constraint method that mentions the self parameter `N`, in both proxy kinds
(`MarshalAcrossProxy` in go2cs-gen):

* **The whole `N`, or a tuple of such values**: the proxy's implicit conversions, as above.
* **A func, at any depth, named or not** (`Next() func() N`, `Each(func(func(N) bool) bool)`, `Path() iter.Seq[N]`): re-wrapped in a lambda over
  the target's own parameter types, and a nil func stays nil
  (`ᴛNext(m_box) is { } ᴛf0 ? new Func<жFlow<E>>(() => ᴛf0()) : null`).
* **A Go array** (`Triple() [3]N`): copied element by element, which is exact, because Go copies arrays too.
* **A type that names `N` only as a type argument whose parameter is itself self-constrained**
  (`Owner() *Graph[N]` with `Graph[N GraphNode[N]]`) is the same C# type on both sides and passes as written.

Every other position SHARES the element's storage in Go: a `[]N`, `map[K]N`, `chan N` or `*N`, or a generic
type carrying `N` through a parameter that is not self-constrained (`List[N]`). A slice of proxies is a
different array from the slice of boxes the element holds, so a forwarded copy would compile and silently
break Go's aliasing. Most such constraints take the shape witness above. The converter refuses, before any file is written, every instantiation
that would still name such a proxy, because a method of the constraint names a type constrained the same way (`refuseUnforwardableConstraintProxies`, `error GO2CS2002`, naming the site, the
interface and each method). It refuses, with the same code, two instantiations of a generic that keeps the proxy: another
package's self-referential constraint over an element that is still open over the enclosing function's type parameters
(`lib.Source[*node[T]]` inside a function of `T`), because a module initializer cannot bind the slots of an open type;
and a VALUE type whose own package does not import the constraint's (`lib.Source[time.Time]`), because no C# assembly can
then make the type implement the constraint. An instantiation over a VALUE element needs no proxy and converts, and its
`Children()` slice aliases the element's backing array exactly as in Go. Because go2cs-gen publishes the
generic proxy for every self-referential constraint, it also gives such a method no slot and makes its
forwarder throw the same refusal. The interface's own package still compiles: without the slot rule, a single
`Children() []N` would break that package's build (CS0029), even when only value elements used it. By
default the refusal is fatal to the conversion; `-warn GO2CS2002` downgrades it to a warning, and each refused site
then panics with the refusal text when it is reached. The converted standard library reaches no refused shape.
<!-- census of 2026-10-19 (Go 1.24 corpus): 6 self-referential interfaces in std, 12 in the behavioral tree, 0 sharing
shapes. src/go2cs/conversionDriver.go:430 `return refusePackage(options, diagnosticProxyRefused, refusal)`, fatal outside -recurse: src/go2cs/recurseRefusal.go:44 `log.Fatalf("Refusing to convert: %s\n", err)`. -->

(Guarded by the converter's `constraintProxyForwarding_test.go`,
GenTests `ProxyContainerForwardingTests`, which executes both proxy kinds, and behavioral
`ProxyContainerForwarding`, where a value element's shared `Children()` slice and a pointer element's func
and array results are output-compared with Go; `RefusalDowngradeProxy` holds the refused shape under `-warn`.)

### A func LITERAL at a proxied delegate position declares its parameters AT the proxy

Item 4 above moves a METHOD GROUP's T-boundary into a lambda body, because a method-group conversion
will not apply the user-defined conversion. A func literal meets the same wall one position further
in and cannot take that remedy — it already *is* the lambda, and it renders its own parameter list
from the Go signature. At `T = itemжNamedᴾ`, a constraint proxy, a `func(a, b *item) int` argument would emit
`(ж<item> a, ж<item> b) => …` against a delegate requiring `Func<itemжNamedᴾ, itemжNamedᴾ, nint>`, and
**C# applies no user-defined conversion at a parameter DECLARATION**: CS1678 + CS1661, one pair per
call site. A function that takes a [shape witness](#a-self-referential-constraint-takes-a-shape-witness-where-a-t-is-held) has
the pointer itself for `T`, and its literal is the plain one:<!-- net/http's `run[T TBRun[T]](t T, f func(t T, mode testMode), opts ...any)` was
the first case, 48 of its 81 body diagnostics; it takes the witness since 2026-12-22, and a function with a []T since 2026-12-27. -->

<!-- source: src/tests/Behavioral/NonSelfConstraintSliceArg/main.go:103 -->
```go
fmt.Println("literal:", join(items, func(a, b *item) int { return strings.Compare(b.n, a.n) }))
```
<!-- source: src/tests/Behavioral/NonSelfConstraintSliceArg/main.cs.target:140 -->
```csharp
fmt.Println("literal:", join<ж<item>, itemжNamedΔshape>(items, [GoFunc("main.func1")] (ж<item> a, ж<item> b) => strings.Compare(b.n, a.n)));
```

Where a proxy is left, the remedy is the same principle: **move the conversion to a position C# performs it.** The parameter
is declared at the proxy under a synthesized name and the body opens with the natural-typed alias, through the proxy's
own implicit operator: `(itemжNamedᴾ aΔp, itemжNamedᴾ bΔp) => { var a = (ж<item>)aΔp; var b = (ж<item>)bΔp; … }`.

Everything after those lines is the body exactly as it would have been emitted, so no member access,
capture, or nested literal inside it renders differently. Declaring the parameter at the proxy and
letting the body use it *directly* would not work: the forwarders are explicit interface
implementations, reachable through a type parameter's constraint but not by member lookup on the
concrete proxy type.

Restricted to a parameter whose type **is** the proxied type parameter exactly. One that merely
MENTIONS it (`[]T`, `map[K]T`, `func(T)`) is excluded — `slice<ImplжConstrained>` and
`slice<ж<Impl>>` are distinct instantiations with no conversion between them, so no single assignment
could stand in the prologue, and guessing would trade a clear diagnostic for a wrong one.

⚠ **Both halves key on the RENDERED name.** A literal's signature is generated from synthesized vars
carrying the shadow-renamed name, so keying the proxy map on the Go name misses every renamed
parameter — and misses it *asymmetrically*, because the body prologue reads the same map from the
AST, where the Go name is present: the prologue would be emitted while the declaration stayed at its
natural type, producing a local with the same name as the parameter beside it. A literal whose `t` shadows an outer
`t` is the renamed case.

### The anchored adapter REFERENCE keeps the shadow marker

The `-tests` metadata-anchored resolution composes the adapter class reference a cast site will use
(`anchoredAdapterMemberName`) while go2cs-gen composes the class it emits. The two must agree
character for character, including the shadow marker: the generator names a local adapter
from `adapterBaseName` — the C# type name verbatim, `Δhandler` — and a foreign one from
`GetSimpleName(structName)`, neither of which strips it, so the reference side keeps it too.
net/http's internal test variant declares `type handler struct{ i int }` (server_test.go),
shadow-renamed to `Δhandler`, so the generator mints `ΔhandlerжΔHandler`, and a stripped reference,
`handlerжΔHandler`, would name a class that is never emitted (CS0426).

The rule: **the marker belongs to the C# IDENTITY of the type, not to a rendering
convention.** `adapterStructKey` strips it for GROUPING, which is right — a collision
group must not depend on which side got renamed — but that key must not double as the emitted name.
Only the `-tests` anchored path composes the reference this way: a production conversion resolves
through `adapterResolvedName`, which never strips. A mismatch here reads like an adapter minted for one
test variant and referenced from the other, and it is not — the record is bridge-anchored in
`package_info_internal_test.cs` and the class is minted in `http_internal_test_package`, exactly where
the reference looks for it. Only the NAME can differ.
<!-- history: the reference side stripped the marker, CS0426 x9 in net/http; the corpus could not move and CNR
confirmed it
did not. -->

⚠ One adjacent surface is deliberately NOT addressed and is worth naming, since a reader meeting it
will otherwise read it as this defect: a `T` RETURNED out of a constrained generic into concrete code
arrives as the proxy TYPE, whose forwarders are explicit interface implementations and so are
unreachable by member lookup there (`r := second(p); r.Name()` — CS1929, resolving instead to the
element's own extension whose receiver it cannot satisfy). The proxy carries an implicit conversion
back to `ж<element>`, but C# does not apply a user conversion during member lookup. Nothing in the
corpus or in `net/http` reaches it; the guard's `second` builds its result inside the generic context
on purpose.

## A struct embedding the constrained generic promotes its members — three residual crypto-curve fixes

crypto/elliptic's `p256Curve struct { nistCurve[*nistec.P256Point] }` (Go 1.24's source; from Go 1.25
`p256` is a `*nistCurve[*nistec.P256Point]` itself) — a **non-generic** struct embedding a **concrete
instantiation** of the self-referential-constrained generic above — must PROMOTE
`nistCurve`'s internal fields (`newPoint`, `params`) and methods (`Add`/`Double`/`Params`/`ScalarMult`/…)
onto `p256Curve`, exactly as an embed of a plain struct does, so `p256.params = …` binds and the generated
`p256Curve→Curve` interface adapter can forward `curve.Add(…)` to the promoted shim. Because the type
argument is the box-wrapping proxy of the previous section, its rendered name **embeds the marker glyph
`ж`** (`nistCurve<P256PointжnistPoint>`) — the thread that runs through the rules the
crypto-curve family (elliptic, ecdh, nistec) needs to compile:

1. **The proxy marker glyph `ж` is not a pointer prefix.** The generator's simple-name / underlying-name
   helpers (`GetSimpleName`, `GetUnderlyingTypeName`) match the pointer prefix of `ж<T>` as the
   two-character `ж<`, so a marker embedded mid-identifier (`P256Point`**`ж`**`nistPoint`) is left intact.
   Scanning for a *bare* `ж` would mis-slice an embed typed `nistCurve<P256PointжnistPoint>` into garbage
   (its simple name `oint.Value`, its underlying name an unresolvable string), and the embed would promote
   **nothing** (CS1061 on `params`, CS1929/CS1501 on every forwarded method).

2. **A generic-instantiation embed resolves to its declaration and substitutes its type arguments.** An
   embed of a generic INSTANTIATION (`nistCurve<P256PointжnistPoint>`) resolves to the generic DECLARATION
   (`nistCurve<Point>`) by base-name + arity (`FindStructDeclaration` — an instantiation can never
   string-match a declaration that carries its type PARAMETERS), and a generic struct's extension methods
   match on the type-parameter-bearing receiver (`nistCurve<Point>`, not the bare `nistCurve`). The
   promoted field and method signatures are harvested from the declaration, so they carry its type
   PARAMETER (`Func<Point>`, `pointFromAffine` returning `(Point, error)`); the template rewrites each to
   the instantiation's type ARGUMENT before emission —

   <!-- illustration: not converter output -->
   ```csharp
   internal ref global::System.Func<P256PointжnistPoint> newPoint => ref nistCurve.newPoint;
   internal static (P256PointжnistPoint p, error err) pointFromAffine(this ref p256Curve target, ж<bigꓸInt> Ꮡx, ж<bigꓸInt> Ꮡy)
       => target.nistCurve.pointFromAffine(Ꮡx, Ꮡy);
   ```

   — so no promoted member references the out-of-scope `Point`. (The member ACCESS hop keeps the bare
   property name `nistCurve`; only the emitted TYPE is substituted.) When the ENCLOSING struct is itself
   GENERIC — `wrapped<T>` embedding `tag<T>` (the `GenericStructFields` guard) — the promoted method is
   a GENERIC extension method carrying the struct's own type parameters (`static T show<T>(this wrapped<T>
   target) => target.tag.show();`, the substitution then an identity `T`→`T`), else the `T` in the
   receiver and return is an undefined type name (CS0246).

3. **The constraint proxy imports its element's package namespace.** The proxy forwards each interface
   method to the boxed element's box extension methods (`m_box.Bytes()`), which live in the element type's
   PACKAGE class (`nistec_package`, namespace `go.crypto.@internal`). The `[assembly: GoImplement<…>(ConstraintProxy = true)]`
   attribute driving the proxy sits in `package_info.cs`, whose usings never cover a FOREIGN element, so the
   forwarders would bind nothing (`ж<P224Point>` "has no `Bytes`", CS1929/CS1501). `EmitConstraintProxy` emits
   `using <element-namespace>;` for the box element's namespace.

4. **An open-generic interface cast is CONVERTED but not RECORDED.** Inside a generic method the receiver
   itself is cast to the interface — crypto/ecdh's `return newBoringPrivateKey(c, …)` with `c *nistCurve[Point]` (Go
   1.23's source; from Go 1.24 crypto/ecdh's `nistCurve` is not generic).
   The converter must still WRAP it in the generic adapter (`new nistCurveжΔCurve<Point>(Ꮡc)` — the adapter
   the CLOSED per-instantiation records already generate), but must NOT RECORD it as an implementation: a
   record emits `[assembly: GoImplement<nistCurve<Point>, ΔCurve>]`, whose type-PARAMETER argument `Point`
   is out of scope in an assembly attribute (CS0246). `convertToInterfaceType` skips the record for an
   open-generic target while still firing the adapter-wrapping conversion.

(Fix 2 is guarded by the `GenericEmbedPromotion` behavioral test — a non-generic struct embedding a concrete
`curve[*p224]` over a self-referential proxy: reading a promoted internal field, calling a promoted method
whose parameter is the type argument (passed the promoted proxy-typed field), and reaching the promoted
methods through a non-generic interface adapter, values vs Go. Fixes 3 and 4 need a cross-package element /
a generic-method interface cast the single-package baseline cannot express; they are validated by the census
— elliptic, ecdh, and nistec emit their DLLs.) <!-- census at the fix: 254 -> 257 packages. -->

## Constraint-only type parameters need explicit type arguments

Go infers a type parameter that appears only in *constraints* through core types — `func Twice[S ~[]E, E Integer](s S)` infers `E` from `S`'s underlying element; the `slices` package's whole `Sort[S ~[]E, E cmp.Ordered] → pdqsortOrdered` chain relies on this. C# never infers a type parameter that does not appear in the parameter list (CS0411 — at *every* call site, concrete instantiations included). When the callee declares such a constraint-only type parameter, the converter renders the call's type arguments explicitly from the instantiation `go/types` already resolved (`info.Instances`): `Twice<Point, int32>(p, 2)` at a concrete site, `Scale<S, E>(s, c)` inside a generic body. Calls to generics whose every type parameter is argument-visible keep their bare Go-shaped form — C# infers them as Go does, no churn. (Guarded by the `GenericTypeInference` extension — a constrained `S`/`E` pass-through chain plus a concrete call to a constraint-only-param generic, values vs Go, the shape of the `slices`/`maps` `Sort` chain.)<!-- at the fix: cleared the 14 CS0411s in the slices/maps wave. -->

The same explicit-type-argument rule applies to a generic function referenced as a **method-group value**, not just a call. `slices.SortFunc(all, slices.Compare)` (runtime/pprof) passes `slices.Compare[S ~[]E, E cmp.Ordered]` as `SortFunc`'s comparison delegate; C# cannot infer a generic method group's constraint-only `E` when converting it to `Func<…>` (CS0411). `convSelectorExpr` spells the arguments on the selector — `slices.Compare<slice<uintptr>, uintptr>` — when the selector is NOT the callee of a call (`!context.isCallExpr`, so convCallExpr's own type-arg site still owns the call form) and `info.Uses[Sel]` is a generic function with an `info.Instances` instantiation; every `Compare(...)` **call** stays bare. No behavioral test guards the qualified form: the shape needs a cross-package generic function with a constraint-only type parameter passed as a method-group value, which the single-package baseline cannot express (the same-package form is guarded below).<!-- at the fix: byte-identical across the behavioral corpus and an A/B of pprof+slices+sort+maps+cmp+net+go/types, a single line moving. -->

**The bare-IDENT variant takes the same rule.** `convIdent` carries the same call-vs-value flag `convSelectorExpr` has — `IdentContext.suppressGenericTypeArgs`, set by convCallExpr for a call's CALLEE and by convIndexExpr/convIndexListExpr for the base of an explicit instantiation — so a same-package generic function passed as a method group (`apply(s1, Reverse)` against `Reverse[S ~[]E, E any]`, slices' `TestInference`) spells its arguments out (`reverse<slice<nint>, nint>`) exactly as the qualified form does, and the two spellings of one Go reference cannot disagree. The flag is what keeps every direct call bare while the value form spells its arguments.<!-- history: added 2026-08-26 in the generic-inference arc that unblocked slices. --> The append rides on whichever spelling the ident's own tail arms produce (a `-tests` Δ-rename, a white-box bridge qualification), so a renamed generic function passed as a method group is covered too.

Three further shapes in the same family, all met in `slices`' converted test suite (each a CS0411/CS0305, or a CS1503 cascade behind one, without its rule):<!-- at the fix: 16 errors across roughly six exported generics. -->

- **An explicitly-instantiated generic function argument is still a method group.** `EqualFunc(s1, s2, equal[int])`, `CompareFunc(s1, s2, cmp.Compare[int])`, `CompactFunc(s, equal[int])`, `equalToCmp(equal[int])` — writing the type arguments fixes the group's *shape*, not its C#-inference status, so the enclosing generic call still needs its own arguments spelled. `exprIsMethodGroup` therefore peels `ParenExpr`/`IndexExpr`/`IndexListExpr` before classifying (indexing a function *value* is not legal Go, so peeling can never reclassify an ordinary map/slice index).
- **A type parameter reachable only through an UNSUPPLIED parameter position.** `Insert[S ~[]E, E any](s S, i int, v ...E)` called as `Insert(s, 0)` hands C# an empty `params variadic<E>`, and `E` is inferable from nothing — while `calleeHasConstraintOnlyTypeParam` cannot see it, because `E` *does* appear in a parameter type. `calleeTypeParamUnsuppliedByCall` asks the question C# inference actually asks — which parameter positions did this call supply — and since every non-variadic parameter is always supplied in a well-typed Go call, it can fire on nothing but an empty variadic. `Insert(s, 0, 7, 8)` keeps its bare form.
- **A PARTIAL explicit instantiation.** Go allows a written prefix and infers the rest through core types (`Equal[Slice]` against `Equal[S ~[]E, E comparable]`, slices' own `iter_test`); C# has no partial instantiation, so the prefix alone is CS0305, "requires 2 type arguments". `completedInstantiationTypeArgs` replaces the written list with the resolved one *only* when the resolved list is longer — a complete instantiation, which is nearly all of them, renders verbatim and byte-identically. The comparison is made after erasure filtering on both sides, so an erased pointer-core position cannot make a complete instantiation look partial.
  A written ANONYMOUS type argument is lifted before the list is rendered (Go 1.26 reflect's `testTypeAssert[interface{ A() }](t, vv, nil, false)`). The completed list renders each position from its go/types TYPE, and only visiting a type expression lifts an anonymous interface or struct, so an unvisited written argument would render as raw Go text, `interface{A()}`, an unresolved dynamic type that fails reflect's whole `-tests` conversion. `liftWrittenTypeArgs` visits each written argument that spells an anonymous type. It emits `testTypeAssert<TestTypeAssert_type, testTypeWithMethod, …>`, the lift and name a complete list gives. Guarded by `TestPartialInstantiationLiftsAnonymousTypeArg` and the `PartialInstantiationAnonymousTypeArg` behavioral project, which asserts through each lifted interface and gets Go's answers.
  An INFERRED type argument is lifted the same way where the call names it through the address of a literal: go-github's `addOptions(u, &struct{ … }{…})`, with `func addOptions[P structPtr[T], T any](s string, opts P)`. `P` is erased, so the call writes `T` out, and it is written before the literal is visited. `liftInferredAnonStructTypeArgs` lifts the literal's struct first, under the name the literal gives it. The `GenericCallOfLiteralAddress` row holds the forms.
  The lift is ONE C# type for every function of the package that writes the struct's Go text, as it is one type in Go, so an assertion made in one function finds the value another one made. Nothing about it may therefore come from the function that is converted first. Its `[GoValueClone]` mark reads each type parameter as an unconstrained one: `struct{ V T }` under `[T ~int]` holds no array there and does under `[T any]`, and a copy that took the first one's answer shared the array with the original, without a word. Its type parameters stand in the order in which the struct mentions them, not in the function's (`[K, V any]` against `[V, K any]`, CS1503). A parameter erased to a pointer (`[P *T]`) renders as that pointer in the lift, so it is part of the lift's key (`liftSignature`), and a function whose `P` is a parameter like any other has a lift of its own.

Every one of the four is an ADDITION to the trigger set rather than a replacement, and each is gated on a property that is arithmetic rather than heuristic (is this argument a function reference; did this position receive an argument; is the written list shorter than the resolved one), which keeps them to exactly the shapes that need them; the production code of `slices` and `maps`, which leans hardest on this inference, emits no differently for them. <!-- at landing: CNR over 645 behavioral packages moved only the guard project; a seeded reconvert of the stdlib re-emitted 4,173 artifacts, 0 changed, 0 new; marker gate 0 violations across 78 marked files. --> Guarded by the `MethodGroupGenericArg` extension, which without these rules fails with exactly the `slices` error set — CS0411 ×4 (instantiated method-group argument, empty variadic, bare-ident generic value ×2) plus CS0305 ×1 (partial instantiation).

### A type argument inferred through a generic interface

`count[E any](l lister[E])` called as `count(b)`, with `b` a `*box[int]`, fixes `E` from the methods of `b`. C# infers
from a value whose struct implements the interface, as `pair` does here, but nothing from a pointer's box. That
argument is converted to the interface anyway, and the converter converts it to the parameter's INSTANTIATED type, so
the adapter's own type carries the argument and the call keeps its short form:

<!-- source: src/tests/Behavioral/InferredInterfaceArgument/main.cs.target:91-92 -->
```csharp
fmt.Println(count(new boxжlister<nint>(b)), count(new wordsжlister(w)), count(p), count(new names(new @string[]{"x"}.slice())), count(new pairжlister(Ꮡp)));
fmt.Println(count(new boxжlister<@string>(Ꮡ(new box<@string>(["y"])))), count(new wordsжlister(Ꮡ(new words()))), count<nint>(new boxжlister<nint>(b)));
```

That is the text of a call that spells its type argument (`count[int](b)`), less the type argument. (Guarded by
`InferredInterfaceArgument`: pointers, values, a defined slice, a variadic parameter, a method of a generic type,
`defer`, and a generic interface in another package, vs Go.)<!-- 2026-12-22, P1 (claude/p1-generic-constraint-forms):
CS0411 or CS1503 before; markInterfaceParamArg took the parameter's open type and minted no conversion. -->

### A NAMED composite argument at an UNNAMED composite parameter

`keys[V any](m map[int]V)` called `keys(names)` with `type Names map[int]string`: Go infers `V` through the named
type's underlying type. The named type emits as a wrapper struct (`partial struct Names`) that reaches
`map<nint, V>` only by a user-defined implicit conversion, and C# type inference never looks through a user-defined
conversion, so the bare call is CS0411 (the hashset module's test has the shape).
`callPassesNamedCompositeToCompositeParam`
adds the shape to the trigger set: an argument whose type is a NAMED map, slice, channel or array, at a parameter
whose declared type is an UNNAMED map, slice, channel or array mentioning a type parameter. The call then spells
the resolved arguments, `keys<@string>(names)`, `total<float64>(scores)`, `drain<nint>(feed)`, `first<nint>(grid)`,
and the conversion applies once the parameter type is closed.

Three neighbours keep their bare form. An unnamed argument (`keys(map[int]string{...})`) already has the
parameter's shape. A named argument at a bare type-parameter position (`ident[T any](v T)`) infers the wrapper
itself. A named FUNC type emits as a delegate that the parameter's delegate type infers from (measured compiling
without the
rule). The standard library and the behavioral corpus have no other site of the shape.<!-- type-aware census at the fix:
no site in the converted standard library (production on three targets, tests on two) or the behavioral corpus. -->
Guarded by `namedCompositeGenericArg_test.go` and the `NamedCompositeGenericArg` behavioral test, which without the
rule fails with CS0411, one per composite kind.

## The `comparable` constraint

Go's built-in `comparable` admits every `==`-able Go type — numerics, strings, pointers, channels, and comparable structs/arrays/interfaces. No C# constraint can express that set: a CRTP `comparable<T>` interface would be implemented by *nothing* (no real instantiation, such as `maps.Keys[M ~map[K]V, K comparable]`, could satisfy it), and lifting `IEqualityOperators` would reject structs, which Go admits. A `comparable` type parameter therefore emits **no C# constraint at all** — no `where` clause — relying on the two facts that make it sound: Go's checker already validated every instantiation, and emitted equality on type parameters routes through `AreEqual`, never operator `==`.

The arm emits no `new()` either. golib's `@new<T>` constructs through the runtime, and no comparable-constrained body constructs its parameter; and a `new()` would be a defect: Go pointers are comparable, a Go pointer type argument instantiates at the abstract `ж<T>`, and no abstract class satisfies a constructor constraint (`unique`'s `HashTrieMap[*abi.Type, any]` is the corpus witness, CS0310, with `slices`/`maps`/`cmp` instantiations at pointer element types behind it). Guarded by the corpus compile plus the `Constraints`-family behavioral goldens, which pin the clause-free form.
<!-- history: golib's old comparable<T> CRTP interface was implemented by nothing; until the per-kind box split
(2026-08-26) this arm emitted `where K : /* comparable */ new()`. -->

An interface that **embeds** `comparable` inherits that fact whole, and both sides of the emission
have to say so. `type netipTypeCmp interface { comparable; netipType }` (net/netip's `fuzz_test.go`) is the shape:
a bare `comparable` in the DECLARATION's C# base list would be CS0305, and a CONSTRAINT deciding the
interface is not a method set would take the generic CRTP form `netipTypeCmp<P>` against a declaration
emitted arity-0, CS0308. `comparable` contributes no methods, so it is dropped from the base list
(leaving the interface's C# surface exact) and DISCOUNTED when deciding whether an interface is a
pure method set — which puts the constraint in the arity-0 `where P : netipTypeCmp` form the
declaration actually emits. An interface mixing `comparable` with a real type-term union still
restricts its type set and keeps the generic treatment.

**A constraint written through a name is the interface the name stands for.** An alias of `comparable`, of a type-set
constraint or of an interface literal (`type CmpAlias = comparable`, `type NumAlias = Number`), and a defined type over
one (`type Cmp2 Cmp`), name an interface only a constraint can use: Go allows no value of it, and C# declares it
generic in its implementer or not at all, so no `global using` can name it. The declaration keeps its Go text as a
one-line comment (`// type CmpAlias = comparable`) and publishes no alias record, and a constraint written through
it is decided by the interface it names. A constraint that narrows by no term, `comparable` or `any` however it is
reached (an alias, `type Cmp interface{ comparable }`, an inline `interface{ comparable }`), takes no clause, as the
bare `comparable` does; a type set takes its operators; another package's alias of an interface literal names the
interface that package lifted. An alias of a method-set interface (`type Stringish = fmt.Stringer`) keeps its
`global using` and takes the method-set arm, an alias of an instantiated one too (`type IntGetter = Getter[int]` is
`where G : IntGetter`), and a generic alias of one names the interface it instantiates (`[G GA[int]]` with
`type GA[T any] = Getter[T]` is `where G : Getter<nint>`). An alias inside a constraint is read the same way:
embedded beside a method (`interface{ NumAlias; Show() string }`), as a union term (`NumAlias | ~string`) or inline
(`[T interface{ NumAlias }]`), it brings the terms and operators of the type it names.

<!-- source: src/tests/Behavioral/ConstraintAliases/main.go:41 -->
```go
func eqAlias[T CmpAlias](a, b T) bool { return a == b }
```
<!-- source: src/tests/Behavioral/ConstraintAliases/main.cs.target:42 -->
```csharp
internal static bool eqAlias<T>(T a, T b) { return AreEqual(a, b); }
```
(Guarded by `ConstraintAliases`, every form above and the same aliases exported from a sub-library, values vs Go, and
by `TestConstraintThroughAnAliasIsTheInterfaceItNames`.)<!-- 2026-12-17 (P1, NOTE1 of P3's close-check 025657Z, COORD
order 13:25Z): at c62dc1ce29 `type CmpAlias = comparable` emitted `global using CmpAlias = go.comparable;`, CS0305; the
row's sub-library stopped at CS0305 x3 (comparable<T> and two generic lifts behind `global using`). Behind it, an alias
constraint skipped getGenericDefinition's arms (neither *types.Interface nor *types.Named), `[T Cmp]` emitted `where T
: /* Cmp */ Cmp, new()` (CS0315 for nint and @string), `interface{ comparable }` emitted its Go text (CS1002), and an
alias of any emitted `where T : AnyAlias` (CS0702). The fold (COORD 131603Z, the A-reviewer's NA probes): at 2cfe52558b
getConstraintsFromType counted an alias as one operator-free term, so `[G IntGetter]` took the composite arm's `/*
IntGetter */ new()` (CS1929, CS0310; the base before NOTE1 built it), `[G GA[int]]` CS1929, and an alias nested in a
constraint derived no operators (CS0019 x7). -->

`AreEqual` itself is not a performance tax on that path: a generic overload `AreEqual<T>(T, T)` — automatically preferred by overload resolution exactly where both operands share the type parameter — takes `EqualityComparer<T>.Default.Equals` for value-type arguments, which the JIT specializes per type and devirtualizes to the type's own `IEquatable<T>` (operator-comparable speed, no reflection or boxing; golib wrappers emit `operator ==` and `Equals` as consistent pairs, so semantics match). Reference/interface type arguments delegate to the reflective `AreEqual(object, object)` overload, preserving its typed-null and runtime-type semantics. (A constraint-differentiated overload pair is not expressible — C# treats `where` clauses as outside the signature, CS0111 — and a source-generated `==` twin is unnecessary given the `EqualityComparer<T>.Default` JIT intrinsic.) (The behavioral `GenericVariadicFunc` golden captures the erased form with unchanged output.)

**A defined string, bool or channel type compares the value it holds.** Such a wrapper (`type Name string`) has no
`Equals` or `GetHashCode` of its own, and .NET's box both sides and read the field by reflection. So its generated `==` is
`left.m_value == right.m_value` (a defined array's compares the two arrays), and golib reads the value in place wherever it
compares or hashes one: in a generic `==`, in a map's keys, in an array's elements and in the hash of a struct with such a
field (`DefinedEquality`, chosen once for each type). An interface key that holds one takes its hash from
`IGoBasicValue`, which the wrapper interfaces carry. No generated type has a member for it, and a type that states its own
`IEquatable<T>` keeps it. Guarded by the behavioral row `DefinedTypeMapKeys`, `GolibTests.DefinedTypeKeyTests` and
`GenTests.EqualityWithoutBoxingTests`.

**Floating-point equality follows Go's IEEE-754 `==`, not `Equals`.** The `Equals`-based fast path
above is wrong for exactly one family: `double`/`float` report `NaN.Equals(NaN)` as *true* (and
`Complex`/golib `complex64` inherit that componentwise), while Go's `==` — the operation `AreEqual`
stands in for — is IEEE: NaN compares unequal to everything, itself included. `Equals` would invert
every generic NaN probe of the `x != x` form: `cmp.isNaN` emits `!AreEqual(x, x)`, so `cmp.Less` would
lose its NaN-first ordering (sort's `TestFloat64s` — `Float64s` → `slices.Sort` — would produce a
NaN-scrambled order) *and* `cmp.Compare` would report NaN equal to everything, letting the mis-sort slip
past `TestSortFloat64sCompareSlicesSort`'s own equality check. The generic overload therefore special-cases
`double`, `float`, `complex128`, and `complex64` to the operator compare (JIT-constant `typeof(T)`
guards, box-cast elided). The reflective object overload (boxed/interface comparisons) is
IEEE-correct as it stands: on .NET 7+ the primitives DECLARE `op_Equality` (the
`IEqualityOperators` implementation), so its cached operator lookup finds the real operator rather
than falling to `Equals`. Concrete (non-generic) float comparisons need nothing — `f != f`
emits the C# operator directly. (Guarded by the `ReverseSortNaNOrder`
behavioral test — generic `isNaN`/`less`/`eq` legs over `float64`/`float32`/`complex128`/
`complex64`, boxed-`any` NaN equality, and a NaN-aware interface sort, values vs Go.)

## Generic struct equality is decided per FIELD, not per type parameter
A generic converted struct's synthesized `Equals` (see [Struct Types](struct-types.md#struct-types)) cannot be
gated on the struct's TYPE PARAMETERS alone. A whole-struct gate that requires every parameter to carry an
`IEqualityOperators`-implementing constraint (and every *constraint* of every parameter to implement it)
leaves the whole struct's `Equals` body the constant **`false /* missing equality constraints */`**, and
since a `comparable` parameter deliberately emits no C# constraint
([The `comparable` constraint](#the-comparable-constraint)),
that would be essentially every generic struct in the corpus, breaking equality that never depends on
the parameter at all. `unique.Handle[T]`'s only field is `*T` (`ж<T>`), whose pointer-identity `==` is
valid for **every** T, and its documented contract is that "two handles compare equal exactly if the
values used to create them would"; `internal/weak.Pointer[T]`'s only field does not mention T at all.
Even `internal/trace.dataTable[EI, E]` — whose `EI` explicitly lists `IEqualityOperators` — would fail
the every-constraint quantifier because `IAdditionOperators` and its siblings do not *themselves*
implement the equality interface.
<!-- history: the whole-struct gate was the only gate before the per-member fallback; at the fix every one of the 22
generic converted type declarations carried a constant-false Equals. -->

When that gate fails, the struct decides **per member** (`GetEqualityFallbackMembers` in
`StructDeclarationSyntaxExtensions`): a member whose type supports `==` independent of the
unconstrained parameters keeps the same `this.f == other.f` compare a non-generic struct emits, and
only a member whose type IS an unconstrained type parameter falls back to golib's
**`AreEqual`** — the identical routing the converter emits for Go `==` on any type-parameter
operand, giving `EqualityComparer<T>.Default` speed on value types while preserving IEEE float
semantics (raw `EqualityComparer` reports NaN equal to itself, inverting Go — see the
floating-point note above) and typed-null/runtime-type semantics for reference and interface
instantiations. Real emissions (from the converted stdlib's generated sources):

<!-- illustration: not converter output -->
```csharp
// unique.Handle<T> — ж<T> has pointer-identity == for every T:
public bool Equals(Handle<T> other) =>
    this.value == other.value;

// database/sql.Null<T> — mixed: the T field routes through AreEqual, the rest keep ==:
public bool Equals(Null<T> other) =>
    global::go.builtin.AreEqual(this.V, other.V) &&
    this.Valid == other.Valid;

// net/http.mapping<K, V> — golib slice/map fields carry their own ==, so no member falls back:
public bool Equals(mapping<K, V> other) =>
    this.s == other.s &&
    this.m == other.m;
```

The member classifier asks only "does `==` COMPILE for this member type": a type parameter
qualifies through ANY `IEqualityOperators`-implementing constraint (matching C# operator
resolution, not the whole-struct gate's every-constraint test); reference types (classes incl.
`ж<T>` and `unsafe.Pointer`, interfaces, arrays, delegates), enums, pointers, and built-in value
types always qualify; a converted struct qualifies by its **attribute** — both struct templates
emit a same-type `operator ==` unconditionally, and for a struct of the *same compilation* the
attribute is the only visible evidence, because that operator does not exist yet while the
generator runs; any other value type qualifies only by actually declaring a same-type
`op_Equality`. The fallback set is computed only when the whole-struct gate fails; a struct that passes
it, and every non-generic struct, compare every member with `==`.
`GetHashCode` needs no matching change (`golib.HashCode.Combine` always compiled and hashes
consistently with both compare forms). (Guarded by the `GenericStructEquality` behavioral test —
the `Handle` pointer-identity shape, the plain-T fallback shape, a T-independent-field struct, the
`Null`-shaped mix, a nested generic struct field, and a generic struct as a map key, all
output-compared vs Go.)

## A generic struct implementing an interface BY VALUE partials at its OPEN definition
A Go method on a generic type is declared for every instantiation, so `func (g G[T]) M()` makes
`G[int]`, `G[string]` and `G[G[int]]` all satisfy an interface with `M`. The converter records a
`[assembly: GoImplement<…>]` per instantiation it sees. One `partial struct` per record, spelled with
the record's TYPE ARGUMENTS (`partial struct G<IntPtr> : I`), would not work: C# reads that argument
list as a **type-parameter list**, so the declaration disagrees with the converter's own
`partial struct G<T>` (CS0264) and the mismatched parts stop merging — every member the template writes
then lands in the containing **static** package class instead (CS0715 on the operators, CS0708 on
`Equals`/`GetHashCode`/`ToString`, CS0563 and CS0540 in the cascade). `ImplementGenerator`'s value-form
arm therefore emits ONE partial against the open definition, keyed
by `(OriginalDefinition, interface)` so all instantiations of a pair fold into it; the member and
value-pair dedupe indexes key on the same open form, since two interfaces over one open generic
share a single partial. Constraints are deliberately omitted — a partial declaration may leave them
off and they merge from the converter's declaration, so omission can never raise CS0265. This is the
value-form sibling of the pointer-adapter arm (`emittedGenericPointerAdapters`, crypto/elliptic's
`nistCurve[Point]`).

A **single-letter** generic needs one more rule, in the shared `GetSimpleName` helper. Asked to drop a
type-argument list, the helper tests the *simple* name's `IndexOf('<') > 0`; a `> 1` test would keep
`G<T>`'s arguments (its `<` sits at index 1), and `StructTypeTemplate`, which derives the constructor
name from that call, would emit `public G<T>(NilType _)`, which is not a constructor to C#: the
`partial struct G<T>` scope never opens and the same spill follows. Indexing the simple name rather
than the full one also avoids a miscut on a dotted generic (`a.Map<K, V>` indexed at 5 into an
8-character `Map<K, V>`, yielding `Map<K`).

`internal/reflectlite` (`type B[T any] struct{}`) and `runtime/debug`
(`type G[T any] struct{}` with `var dummy I = G[int]{}` and `var dummy2 I = G[G[int]]{}`) are the
standard-library packages with this shape.<!-- history: the two were recorded behind one CS0715 root; at the fix
runtime/debug moved from build-blocked to a measured 2 of 9 and internal/reflectlite cleared this root and stopped
on five unrelated ones. Every multi-character generic in the corpus (meta<T>, nistCurve<Point>, Handle<T>) cleared
the old > 1 guard, which is why the defect survived to the first single-letter one. -->
Guarded by the `GenericValueInterfaceImpl` behavioral test — a single-letter generic held as an
interface at three instantiations, a sibling type named exactly like the type parameter (the
`runtime/debug` shape that made the spilled members render as `debug_test_package.T`), struct
equality, struct-versus-interface comparison, and interface dispatch over a mixed slice, all
output-compared against `go run`.

## A conversion at a generic type's OWN type parameters is recorded by the type's DEFINITION
Inside a generic function, a value of a local generic type instantiated at that function's own type
parameters can be converted to an interface:

```go
func NewIter[T any](values []T) Iter {
    it := sliceIter[T](values)
    return &it
}
```

The cast site emits `new sliceIterжIter<T>(…)`, naming the generic adapter, but no
`[assembly: GoImplement<…>]` record can carry the pair: an assembly attribute's type argument cannot name
`T`, which is in scope only inside `NewIter` (CS0246). Without a record the adapter was generated only when
some OTHER conversion closed the same pair (`sliceIter[int]` in `main`, or crypto/elliptic's per-curve
`nistCurve[*nistec.P224Point]` records); a type reached only through its parameters failed CS0246 at the cast, and
the value form CS0029.

The converter therefore records such a pair by its definition, through the non-generic
`GoImplementAttribute`, which takes `typeof` arguments and so can spell an unbound generic. The guard's records,
with the closed `sliceIter[int]` record beside the open one:

<!-- source: src/tests/Behavioral/OpenGenericPointerImplement/package_info.cs:39-42 -->
```csharp
[assembly: GoImplement(typeof(counter<>), typeof(Iter), Pointer = true)]
[assembly: GoImplement(typeof(pair<,>), typeof(Namer))]
[assembly: GoImplement(typeof(sliceIter<>), typeof(Iter), Pointer = true)]
[assembly: GoImplement<sliceIter<nint>, Iter>(Pointer = true)]
```

`ImplementGenerator` reads the unbound generic as its definition, so the record takes the same
local-generic arms as a closed record of the pair: the pointer adapter keyed by `(OriginalDefinition,
interface)` and the value partial at the open definition (previous section). An open record and a closed
record of one pair generate ONE adapter, byte-identical to the closed record's own.

The scope is a generic converted to an interface with NO type parameters. A **foreign** generic's conversion,
by pointer or by value, takes it only when every method the interface requires is declared on the generic's definition
with a signature free of its type parameters (`foreignGenericAdapterIsOpen` in `interfaceConversion.go`).
Then every instantiation satisfies the interface the same way. The converter records the definition,
package-qualified, and names the adapter at each cast site with the instantiation's arguments as C# type
arguments. `ImplementGenerator` emits ONE generic adapter, package-prefixed like every foreign adapter
(`fieldlib_ExpectedжField<T>`, wrapping `ж<global::…fieldlib_package.Expected<T>>`). Several instantiations of
one pair in one package therefore share it (`Expected[string]` and `Expected[map[string]string]` as
`TypeValidatedField`):

<!-- source: src/tests/Behavioral/GenericForeignAdapterInstantiations/package_info.cs:39 -->
```csharp
[assembly: GoImplement(typeof(go.GenericForeignAdapterInstantiations.fieldlib_package.Expected<>), typeof(go.GenericForeignAdapterInstantiations.fieldlib_package.Field), Pointer = true)]
```

<!-- source: src/tests/Behavioral/GenericForeignAdapterInstantiations/main.cs.target:18-20 -->
```csharp
    show("string", new fieldlib_ExpectedжField<@string>(Ꮡname));
    show("map", new fieldlib_ExpectedжField<map<@string, @string>>(Ꮡdeps));
    show("int", new fieldlib_ExpectedжField<nint>(Ꮡsize));
```

One shape keeps its earlier emission:

- A **foreign** generic whose required method MENTIONS a type parameter keeps one non-generic adapter per
  closed instantiation (`internal/sync.HashTrieMap[any, any]` as sync's `mapInterface`, whose `Load(key K)` an
  adapter open over `K` could not implement as `Load(any)`). Go lets exactly one instantiation satisfy such an
  interface, so the un-suffixed closed name cannot collide. A method promoted other than from one embedded
  interface field, and a definition that does not implement the interface, take this route too, as does a closed conversion to a GENERIC interface that only
  its own type arguments satisfy (`Box[int]` as `Getter[int]` where `Box` declares `Get() int`). Every other
  conversion to a generic interface, open or closed, takes the open route described below.
<!-- 2026-12-15, P5 L4e (COORD 20261215T044535Z, FINDING 2): the bullet claimed the closed name "cannot collide" for a
     generic interface too and closed with "An open conversion of such a pair still records the open instantiation,
     `GoImplement<…lib_package.Box<T>, Getter>`, which names `T` out of scope", which the L4e cure retires. The
     collision is measured on the probe arm ctlbox2 (Box[int] and Box[string], pointer casts to Getter[int] and
     Getter[string]): CS0102 x1, CS0111 x4, CS0579 x2, at the L4d converter and at the cure alike. Pinned by
     TestForeignClosedPointerAdaptersShareOneName (src/go2cs). -->
<!-- 2026-12-16, P5 F2 cure (COORD 20261216T002756Z ruled (a)): the bullet named a closed conversion to a generic
     interface as a collision (`Box[int]` and `Box[string]` both as `lib_BoxжGetter`) and linked the Known issue, now
     under Issues in older versions. Closed sites take the open route at their closed arguments, by value too, and the
     argument-dependent pair keeps the closed route. Guarded by TestForeignClosedInstantiationsShareTheOpenAdapter (the
     flipped pin) and the ForeignGenericClosedAdapterPairs row. -->

A LOCAL generic converted to a generic interface over its OWN type parameters (`Result[T]` as `Value[T]`, a
`*once[T]` as `Value[T]`, from k8s.io/kube-openapi's pkg/cached) is recorded by BOTH definitions, since
`typeof(Value<T>)` would leave `T` unbound. The interface's arguments may be any of the type's parameters in any
order; when they are not the type's parameters in order, the record lists the parameter position each argument
takes, and `ImplementGenerator` constructs the interface from those positions:

<!-- source: src/tests/Behavioral/GenericStructInterfaceRecord/package_info.cs:39-41 -->
```csharp
[assembly: GoImplement(typeof(Result<>), typeof(Value<>))]
[assembly: GoImplement(typeof(listMerger<,>), typeof(Value<>), Pointer = true, InterfaceArguments = new[] { 1 })]
[assembly: GoImplement(typeof(once<>), typeof(Value<>), Pointer = true)]
```

`listMerger[T, V]` satisfies `Value[V]`, its second parameter, so go2cs-gen builds `listMergerжValue<T, V> :
Value<V>`. (`swapFunc[K, E]` satisfies `Pair[E, K]`, but no method of `Pair` names its second parameter: it takes the
adapter described next.) An argument that is not one of the type's parameters (`listFunc[T]` as `Value[[]T]`) has no
position to name. That record spells the
interface over the type's parameters, read from the type's own methods, with golib's placeholder for each:
`GoImplement(typeof(once<>), typeof(Value<slice<go.golib.GoTypeParameter0>>))`, from which go2cs-gen writes
`once<T> : Value<slice<T>>`. A type instantiated at such an argument itself (`box[[]T]` as `Value[[]T]`) takes the
record of `box[T]`. An interface with a constraint of its own on the parameter keeps today's behavior: an adapter
nothing produces (CS0246), unless another cast of the package instantiates the pair. Guarded by the
`GenericStructInterfaceRecord` behavioral test (value, pointer, second-parameter and permuted forms,
output-compared against `go run`, red at the seat base with CS0029 and CS0246) and by
`TestGenericInterfaceRecordNamePositions` in the converter. A pair that the package converts with two different choices
of the type's parameters (`pair[A, B]` as `Named[A]` in one place and as `Named[B]` in another) takes the adapter
described next, which holds for every choice (`TestGenericInterfaceRecordServesTwoChoices`).

A type with NO type parameters can implement a generic interface too, when the interface's methods do not name its
parameters or name them in ways the type's do not contradict. `return None{}` in a function that returns `Option[T]`
converts `None` to an `Option[T]` for every `T`:

<!-- source: src/tests/Behavioral/PlainTypeGenericInterface/main.go:35-40 -->
```go
func find[T any](v T, ok bool) Option[T] {
	if ok {
		return Some[T]{v}
	}
	return None{}
}
```

A partial of `None` would have to name every `Option<T>`, so `None` does not implement the interface itself. The record
pairs the type with the interface's definition, and go2cs-gen writes one adapter generic over the INTERFACE's
parameters, `NoneᴠOption<T> : Option<T>` around a `None`, or `CountжOption<T>` around a `ж<Count>` for a pointer. The
cast site instantiates it at the interface's arguments, whatever they are (`Option[[]T]` takes `NoneᴠOption<slice<T>>`):

<!-- source: src/tests/Behavioral/PlainTypeGenericInterface/main.cs.target:51-56 -->
```csharp
internal static Option<T> find<T>(T v, bool ok) {
    if (ok) {
        return new SomeᴠOption<T, T>(new Some<T>(v.ΔCopy()));
    }
    return new NoneᴠOption<T>(new None());
}
```

<!-- source: src/tests/Behavioral/PlainTypeGenericInterface/package_info.cs:41-44 -->
```csharp
[assembly: GoImplement(typeof(Count), typeof(Option<>), Pointer = true)]
[assembly: GoImplement(typeof(Deep), typeof(Option<>))]
[assembly: GoImplement(typeof(None), typeof(Option<>))]
[assembly: GoImplement(typeof(None), typeof(Pair<,>))]
```

The type may also settle some of the interface's parameters, or have parameters of its own. `One`, with `Get() int`, is a
`Getter[K, int]` for every `K`; `Some[int]{3}` is an `Option[T]` for every `T`, and its own argument is an `int`. The
adapter is generic over the type's parameters and, after those, over the interface's parameters that no method of the
type settles:

<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/main.go:54 -->
```go
func someInt[T any]() Option[T]     { return Some[int]{3} }
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/main.go:64 -->
```go
func someKV[K, V any](v V) Getter[K, V]      { return Some[V]{v} }
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/main.cs.target:77 -->
```csharp
internal static Option<T> someInt<T>() { return new SomeᴠOption<nint, T>(new Some<nint>(3)); }
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/main.cs.target:87 -->
```csharp
internal static Getter<K, V> someKV<K, V>(V v) { return new SomeᴠGetter<V, K>(new Some<V>(v.ΔCopy())); }
```

`SomeᴠGetter<T, K> : Getter<K, T>` holds a `Some<T>`. The record names both definitions and gives the interface's
arguments in order. golib's placeholders stand in them for the adapter's parameters, counted from 0: the type's own first, then
the open ones. For `Some`, `GoTypeParameter0` is its `T` and `GoTypeParameter1` is the open parameter. An argument that
a method settles is written out, over the type's parameters where it names them (`Get() []T` as a `Getter[K, []T]`):

<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/package_info.cs:45 -->
```csharp
[assembly: GoImplement(typeof(Cnt), typeof(Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/package_info.cs:51-52 -->
```csharp
[assembly: GoImplement(typeof(Some<>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(Some<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/package_info.cs:54 -->
```csharp
[assembly: GoImplement(typeof(Vals<>), typeof(Getter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(slice<go.golib.GoTypeParameter0>) })]
```

The methods may ask for an argument of the type's own as well. `duo[A, B]`, whose method is `Text() B`, is a `texter` with
`Text() string` only where `B` is a string. A function generic over `T` can return a `duo[T, string]`, and the adapter is
generic over the parameters that are left:

<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/partial.go:59 -->
```go
func text[T comparable](v T) texter            { return duo[T, string]{v, "text"} }
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/partial.cs.target:76 -->
```csharp
internal static texter text<T>(T v) { return new duoᴠtexter<T>(new duo<T, @string>(v.ΔCopy(), "text")); }
```

`duoᴠtexter<A> : texter` holds a `duo<A, @string>`. The record writes the type's arguments out, with the same placeholders:

<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/package_info.cs:71 -->
```csharp
[assembly: GoImplement(typeof(duo<,>), typeof(texter), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
```

An argument may be a generic type with a constraint that no placeholder meets, such as `list[N]` for `type list[N num] []N`.
C# checks no constraint of a definition, so the record writes `typeof(list<>)` and, after it, the arguments of `list`, and the
generator puts the two together.

The converter reads the arguments of both sides from the two declarations, by making the method signatures equal
(`typeUnification.go`), so every conversion of a pair gives the same record. A conversion whose types are all fixed,
`duo[int, string]` as a `texter` outside a generic function, keeps the closed adapter class described above.

A pair has one adapter, whatever its sites look like: the package's own `Some[T]` returned as `Option[T]` is a
`SomeᴠOption<T, T>` where another site of the package leaves the parameter open. The definition records of generic types
join the groups that keep two adapters of one name apart, so `Some` as this package's `Getter` and as `lib.Getter` is
`SomeᴠGetter` and `Someᴠlib_Getter` (`TestGenericDefinitionRecordsJoinTheNameGroups`).

A constraint is another matter: C# asks the type itself for the interface, and an adapter class does not give it. So
`quad[A, B]`, passed to `func getOf[K, V any, G Getter[K, V]]`, implements `Getter<A, B>`, the one choice of its parameters that
the record without `InterfaceTypeArguments` holds, and a package that converts it too has both records:

<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/package_info.cs:110-111 -->
```csharp
[assembly: GoImplement(typeof(quad<,>), typeof(Getter<,>))]
[assembly: GoImplement(typeof(quad<,>), typeof(Getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2), typeof(go.golib.GoTypeParameter1) })]
```

Guarded by the `PlainTypeGenericInterface` behavioral test (value, pointer, promoted, array and named-int types, two
interface parameters, `==`, assertions, type switches and `%T`) and `PlainTypeForeignGenericInterface` (the type, the
interface or both from another package, two interfaces named `Option`, a function-local interface, composite arguments),
`FixedTypeAsGenericInterface` and `ParameterizedInterfaceAdapters` (the shapes above, and interfaces and types declared in
a generic function),
all output-compared against `go run`; by GenTests' `WiderInterfaceAdapterTests`; and by
`TestPlainTypeBehindGenericInterfaceIsRecordedByDefinition`, `TestAdapterOfATypeWithAWitnessTakesIt` and
`TestDefinitionRecordReadsAsClosed` in the converter.
<!-- 2026-12-22 (C3, claude/c3-generic-interface-return; found by Go's test/typeparam/issue52026 and issue49049): the
     closed route recorded `GoImplement<None, Option<T>>`, a type parameter in an assembly attribute (CS0246). The
     collision parse now reads these records too, since two interfaces of one name behind one type compose one
     adapter name whichever way they are recorded. -->

A type that is a shape-witness carrier (its type parameter's constraint takes a witness, so its C# arity is not its Go
arity) hands its witnesses to the adapter, after its own parameters. `sized[T sizer]`, which calls `Size` on its `T`, is an
`Option[T]` for every `T`:

<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/constrained.go:54 -->
```go
func sizedPointer[T any]() Option[T]           { return sized[*byPointer]{&byPointer{1}} }
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/constrained.cs.target:95 -->
```csharp
internal static Option<T> sizedPointer<T>() { return new sizedᴠOption<ж<byPointer>, byPointerжsizerΔshape, T>(new sized<ж<byPointer>, byPointerжsizerΔshape>(Ꮡ(new byPointer(1)))); }
```
<!-- source: src/tests/Behavioral/ParameterizedInterfaceAdapters/package_info.cs:116 -->
```csharp
[assembly: GoImplement(typeof(sized<,>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter2) })]
```

An interface that is a carrier takes the record only for the identity: the interface takes the type's parameters in order, and
the two definitions place their witnesses alike (the same positions, the same constraints). Each witness parameter
then lands on its own, and the record counts it. client-go's tools/cache returns `&typedSharedIndexInformer[T]{…}`
as `TypedSharedIndexInformer[T]`:

<!-- source: src/tests/Behavioral/PointerAdapterGenericInterface/cache/cache.go:61-63 -->
```go
func NewTypedInformer[T Object](informer Informer) TypedInformer[T] {
	return &typedInformer[T]{Informer: informer, items: new([]T)}
}
```

<!-- source: src/tests/Behavioral/PointerAdapterGenericInterface/cache/package_info.cs:44-45 -->
```csharp
[assembly: GoImplement(typeof(typedInformer<,>), typeof(TypedInformer<,>))]
[assembly: GoImplement(typeof(typedInformer<,>), typeof(TypedInformer<,>), Pointer = true)]
```

go2cs-gen builds `typedInformerжTypedInformer<T, TΔObject> : TypedInformer<T, TΔObject>`, which the cast site names,
and for the value form (`typedInformer[T]{…}` returned as the same interface) the partial struct
`typedInformer<T, TΔObject> : TypedInformer<T, TΔObject>`.
Any other choice of a carrier's parameters (a permutation, a subset, or an interface whose parameter takes no witness
where the type's does) stays unrecorded, as before. Guarded by the `PointerAdapterGenericInterface` behavioral test
(pointer and value forms, output-compared against `go run`, red at master with CS0246 and CS0029) and by `TestShapeWitnessSameLayout` and
`TestGenericInterfaceRecordNameWitnessCarrier` in the converter.

**Another package's carrier, named in the importer, carries its witness.** A package that names another package's
carrier at a concrete type spells the carrier's witness after the declared
arguments, the same as a carrier of its own. This holds for the record of a cast in the importer and for an alias
the importer declares. client-go's informers declare an alias per resource,
`type PodHandlerFuncs = cache.TypedResourceEventHandlerFuncs[*v1.Pod]` (441 in 50 packages), and a program built on
them converts that struct to `TypedResourceEventHandler[*v1.Pod]`:

<!-- source: src/tests/Behavioral/WitnessForeignCarrierAlias/main.go:17 -->
```go
type PodHandlerFuncs = cache.TypedResourceEventHandlerFuncs[*pod]
```

<!-- source: src/tests/Behavioral/WitnessForeignCarrierAlias/main.cs:1 -->
```csharp
global using PodHandlerFuncs = go.WitnessForeignCarrierAlias.cache_package.TypedResourceEventHandlerFuncs<go.ж<go.main_package.pod>, go.WitnessForeignCarrierAlias.cache_package.ObjectΔshapeDyn<go.ж<go.main_package.pod>>>;
```

The witness is the interface package's dynamic one (`ObjectΔshapeDyn`), since the importer's type is not the
interface package's own. Before, the qualified spelling of a foreign instantiation listed the declared arguments only,
so the alias and both records (value and pointer) named a two-parameter type with one argument, CS0305. Guarded by
the `WitnessForeignCarrierAlias` behavioral test (alias, value and pointer casts, output-compared against
`go run`, red at the seat base). A cast at the importer's own type parameter, inside a generic function, takes the
open route of the next paragraph.

**Another package's generic, converted inside a generic function at the function's own type parameters, records
the two definitions.** A generic function that converts another package's generic type, instantiated at its own
type parameters, to that package's generic interface gets one generic adapter, minted in the importing package and
forwarding through the other package's extension host. This is the form a client-go program takes when it
registers a handler from a generic helper:

<!-- source: src/tests/Behavioral/ForeignGenericOpenInterfaceCast/main.go:16-31 -->
```go
func register[T cache.Object](inf *cache.Informer[T], tag string) {
	inf.AddHandler(cache.HandlerFuncs[T]{
		AddFunc: func(obj T) { fmt.Println(tag, "value add", obj.GetName()) },
	})
	inf.AddHandler(&cache.HandlerFuncs[T]{
		AddFunc: func(obj T) { fmt.Println(tag, "pointer add", obj.GetName()) },
	})
}

// A generic type with no witness, from another package, to its generic interface: by value and by pointer.
func wrap[T any](v T) lib.Getter[T] { return lib.Box[T]{V: v} }

func wrapPointer[T any](v T) lib.Getter[T] { return &lib.Box[T]{V: v} }

// The interface takes the type's SECOND parameter.
func values[K comparable, V any](k K, v V) lib.Valuer[V] { return lib.Pair[K, V]{Key: k, Val: v} }
```

The importer records the two definitions, package-qualified, with the interface's argument positions when they
are not the type's parameters in order, exactly as a local generic's record does (above):

<!-- source: src/tests/Behavioral/ForeignGenericOpenInterfaceCast/package_info.cs:39-43 -->
```csharp
[assembly: GoImplement(typeof(go.ForeignGenericOpenInterfaceCast.cache_package.HandlerFuncs<,>), typeof(go.ForeignGenericOpenInterfaceCast.cache_package.Handler<,>))]
[assembly: GoImplement(typeof(go.ForeignGenericOpenInterfaceCast.cache_package.HandlerFuncs<,>), typeof(go.ForeignGenericOpenInterfaceCast.cache_package.Handler<,>), Pointer = true)]
[assembly: GoImplement(typeof(go.ForeignGenericOpenInterfaceCast.lib_package.Box<>), typeof(go.ForeignGenericOpenInterfaceCast.lib_package.Getter<>))]
[assembly: GoImplement(typeof(go.ForeignGenericOpenInterfaceCast.lib_package.Box<>), typeof(go.ForeignGenericOpenInterfaceCast.lib_package.Getter<>), Pointer = true)]
[assembly: GoImplement(typeof(go.ForeignGenericOpenInterfaceCast.lib_package.Pair<,>), typeof(go.ForeignGenericOpenInterfaceCast.lib_package.Valuer<>), InterfaceArguments = new[] { 1 })]
```

Each cast names the adapter with the function's own type arguments, the witness included (`TΔObject`, the
witness of `T cache.Object`):

<!-- source: src/tests/Behavioral/ForeignGenericOpenInterfaceCast/main.cs.target:22 -->
```csharp
    inf.AddHandler(new cache_HandlerFuncsᴠHandler<T, TΔObject>(new cache.HandlerFuncs<T, TΔObject>(
```

<!-- source: src/tests/Behavioral/ForeignGenericOpenInterfaceCast/main.cs.target:27 -->
```csharp
    inf.AddHandler(new cache_HandlerFuncsжHandler<T, TΔObject>(Ꮡ(new cache.HandlerFuncs<T, TΔObject>(
```

<!-- source: src/tests/Behavioral/ForeignGenericOpenInterfaceCast/main.cs.target:34-38 -->
```csharp
internal static lib.Getter<T> wrap<T>(T v) { return new lib_BoxᴠGetter<T>(new lib.Box<T>(V: v.ΔCopy())); }

internal static lib.Getter<T> wrapPointer<T>(T v) { return new lib_BoxжGetter<T>(Ꮡ(new lib.Box<T>(V: v.ΔCopy()))); }

internal static lib.Valuer<V> values<K, V>(K k, V v) { return new lib_PairᴠValuer<K, V>(new lib.Pair<K, V>(Key: k.ΔCopy(), Val: v.ΔCopy())); }
```

A type argument may also be a composite of the function's type parameters, and two of them may be the same
parameter. The route matches each interface argument to the type argument identical to it, and where two type
arguments are identical it takes the position the definitions implement: `Pair[T, T]` as `Valuer[T]` names the
second, the parameter `Value` returns.

<!-- source: src/tests/Behavioral/ForeignGenericOpenInterfaceCast/main.go:33-46 -->
```go
// A COMPOSITE of the function's type parameter as the type argument, by value and by pointer, and a type whose two
// arguments are the same parameter (the interface takes the second).
func nested[T any](v T) lib.Getter[[]T] { return lib.Box[[]T]{V: []T{v}} }

func keyed[T any](v T) lib.Getter[map[string]T] {
	return &lib.Box[map[string]T]{V: map[string]T{"k": v}}
}

func same[T comparable](v T) lib.Valuer[T] { return lib.Pair[T, T]{Key: v, Val: v} }

// A FUNC type over the function's type parameter as the type argument, by pointer.
func deferred[T any](v T) lib.Getter[func() T] {
	return &lib.Box[func() T]{V: func() T { return v }}
}
```

These take the same three records and instantiate the same adapters at their own arguments, a func type as
`Func<T>`:

<!-- source: src/tests/Behavioral/ForeignGenericOpenInterfaceCast/main.cs.target:40-52 -->
```csharp
internal static lib.Getter<slice<T>> nested<T>(T v) { return new lib_BoxᴠGetter<slice<T>>(new lib.Box<slice<T>>(V: [v.ΔCopy()])); }

internal static lib.Getter<map<@string, T>> keyed<T>(T v) {
    return new lib_BoxжGetter<map<@string, T>>(Ꮡ(new lib.Box<map<@string, T>>(V: new map<@string, T>{["k"] = v.ΔCopy()})));
}

internal static lib.Valuer<T> same<T>(T v) { return new lib_PairᴠValuer<T, T>(new lib.Pair<T, T>(Key: v.ΔCopy(), Val: v.ΔCopy())); }

internal static lib.Getter<Func<T>> deferred<T>(T v) {
    v = v.ΔCopy();

    return new lib_BoxжGetter<Func<T>>(Ꮡ(new lib.Box<Func<T>>(V: [GoFunc("deferred[...].func1")] () => v.ΔCopy())));
}
```

go2cs-gen builds both adapters in the importer, since the other package's struct cannot take the interface as a
partial: `lib_BoxᴠGetter<T> : lib_package.Getter<T>` holds the `Box<T>` value, `lib_BoxжGetter<T>` holds the
`ж<Box<T>>`, and each forwards `Get` through `lib`'s extension host (`libᴛBox.Get`). The route is taken only when every
method the interface requires is declared on the type's definition itself; a promoted method keeps the earlier
emission, and so does a shape-witness carrier whose interface arguments are not the type's own parameters in their
order. A closed cast whose pair only its own arguments satisfy keeps its closed record and adapter. A closed pointer adapter of another package's generic is scoped `internal` when any of its
type arguments, at any depth, is not public: `&cache.HandlerFuncs[*pod]{…}` with the importer's unexported `pod`
gets an internal `cache_HandlerFuncsжHandler`, since a public adapter's constructor could not take an internal
type (CS0051). Before, an open cast recorded nothing and named the closed casts' adapter, which does not take the
open type (CS1503); in the pointer form the record named `T` out of scope, and the adapter go2cs-gen generated
from it failed CS0246. Guarded by the `ForeignGenericOpenInterfaceCast` behavioral test (the carrier's value and
pointer forms, `Box[T]` by value and by pointer, `Pair[K, V]` as `Valuer[V]`, the composite, func-typed and repeated arguments,
beside closed controls of each, output-compared against `go run`, red at its base with CS1503, CS0246, CS0111,
CS0579 and CS0102) and by `TestForeignGenericOpenInterfaceCastRecordsDefinitions` and
`TestForeignGenericOpenInterfaceCastCompositeArguments` in the converter.
<!-- 2026-12-15, P5 L4e fold residual (P3 close-check 20261215T091222Z, SF1 residual): the func-typed arm added to both
     snippets and to the guard sentence. Red at 999ea18a75 with the arm in the row, built on linux: rc 1, CS0246 x7,
     CS0426 x7, CS0111 x4, CS0579 x2, CS0102 x1 (Box<Func<U>> recorded with U unbound); the eligibility now also takes a
     closed-looking target that mentions a type parameter. At the cure the row builds and matches go run ("func 5"). -->

A CLOSED conversion takes the same route at its closed arguments, by value and by pointer, wherever the
definitions confirm that every instantiation satisfies the interface the same way. The closed adapter's name
carries no type arguments, so two closed instantiations of one pair would otherwise declare one class twice.
That holds for a generic interface over the type's own parameters and for an interface with no type parameters
whose methods do not mention them (the `foreignGenericAdapterIsOpen` scope above, which the value form now
takes too):

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/main.go:10-28 -->
```go
	// Two closed instantiations of one foreign generic, by value, to one non-generic interface.
	var a lib.Aggregation = lib.Hist[int64]{Count: 3}
	var b lib.Aggregation = lib.Hist[float64]{Count: 2.5}
	fmt.Println("aggregation", lib.Kind(a), lib.Kind(b))

	// Two closed instantiations, by pointer, to one generic interface over both arguments.
	si := &lib.Stream[int, string]{}
	sb := &lib.Stream[bool, float64]{}
	var x lib.Bidi[int, string] = si
	var y lib.Bidi[bool, float64] = sb
	x.Send(1)
	x.Send(2)
	y.Send(true)
	fmt.Println("bidi", si.Sent(), sb.Sent(), x.Recv() == "", y.Recv())

	// The same two, to a generic interface over the second argument only.
	var r lib.Receiver[string] = si
	var s lib.Receiver[float64] = sb
	fmt.Println("receiver", r.Recv() == "", s.Recv())
```

One record of the definitions serves each pair:

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/package_info.cs:39 -->
```csharp
[assembly: GoImplement(typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Hist<>), typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Aggregation))]
```

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/package_info.cs:43-44 -->
```csharp
[assembly: GoImplement(typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Stream<,>), typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Bidi<,>), Pointer = true)]
[assembly: GoImplement(typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Stream<,>), typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Receiver<>), Pointer = true, InterfaceArguments = new[] { 1 })]
```

and each cast instantiates the one adapter at its own arguments:

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/main.cs.target:10-11 -->
```csharp
    lib.Aggregation a = new lib_HistᴠAggregation<int64>(new lib.Hist<int64>(Count: 3));
    lib.Aggregation b = new lib_HistᴠAggregation<float64>(new lib.Hist<float64>(Count: 2.5D));
```

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/main.cs.target:16-17 -->
```csharp
    lib.Bidi<nint, @string> x = new lib_StreamжBidi<nint, @string>(si);
    lib.Bidi<bool, float64> y = new lib_StreamжBidi<bool, float64>(sb);
```

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/main.cs.target:23-24 -->
```csharp
    lib.Receiver<@string> r = new lib_StreamжReceiver<nint, @string>(si);
    lib.Receiver<float64> s = new lib_StreamжReceiver<bool, float64>(sb);
```

A pair only its own arguments satisfy fails the definitions' check and keeps the closed route, where it cannot
meet a second instantiation: `Box[int]` as `IntGetter`, whose `Get() int` matches `Box[T]`'s `Get() T` only at
`int`. So does a shape-witness carrier, and so does an interface argument that is not one of the type's own
arguments. Guarded by the `ForeignGenericClosedAdapterPairs` behavioral test (red at its base with CS0102,
CS0111, CS0579 and CS8646 by value and CS1503 by pointer, output-compared against `go run`) and by
`TestForeignClosedInstantiationsShareTheOpenAdapter` in the converter, whose `IntGetter` arm is the
argument-dependent control.

A conversion inside a generic function, at the function's own type parameter, names the same adapter at that
parameter: `*dest = lib.Hist[N]{Count: n}` is `new lib_HistᴠAggregation<N>(new lib.Hist<N>(Count: n))`.
<!-- 2026-12-16, P5 F2 cure (COORD 20261216T002756Z ruled (a)). The F2 census at master (atlas ranks 1-70) found 11
     collision groups, all in grpc's closure: 6 of GenericClientStream/GenericServerStream as the generic streaming
     interfaces and 5 of otel metricdata types as the non-generic Aggregation marker, by value. The row's two halves
     are those two shapes. -->

A method the interface needs may be PROMOTED from an embedded interface field, as google.golang.org/grpc's
`GenericClientStream` embeds `ClientStream` and so reaches `CloseSend` for `BidiStreamingClient`. The closed
conversions still take the open route, by pointer and by value:

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/main.go:30-43 -->
```go
	// Two closed instantiations, by pointer, whose interfaces need a method PROMOTED from an embedded interface.
	pi := &lib.Pipe[int, string]{Closer: shut{"pi"}}
	pb := &lib.Pipe[bool, float64]{Closer: shut{"pb"}}
	var u lib.Duplex[int, string] = pi
	var w lib.Duplex[bool, float64] = pb
	var t lib.Tail[string] = pi
	u.Send(7)
	w.Send(false)
	fmt.Println("duplex", u.Close(), w.Close(), t.Close(), pi.Sent(), pb.Sent(), t.Recv() == "")

	// The value twin: two closed instantiations to a non-generic interface whose only method is promoted.
	var n lib.Named = lib.Labeled[int64]{Named: shut{"int64"}, V: 4}
	var m lib.Named = lib.Labeled[float64]{Named: shut{"float64"}, V: 0.5}
	fmt.Println("named", n.Name(), m.Name())
```

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/package_info.cs:40-42 -->
```csharp
[assembly: GoImplement(typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Labeled<>), typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Named))]
[assembly: GoImplement(typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Pipe<,>), typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Duplex<,>), Pointer = true)]
[assembly: GoImplement(typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Pipe<,>), typeof(go.ForeignGenericClosedAdapterPairs.lib_package.Tail<>), Pointer = true, InterfaceArguments = new[] { 1 })]
```

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/main.cs.target:29-31 -->
```csharp
    lib.Duplex<nint, @string> u = new lib_PipeжDuplex<nint, @string>(pi);
    lib.Duplex<bool, float64> w = new lib_PipeжDuplex<bool, float64>(pb);
    lib.Tail<@string> t = new lib_PipeжTail<nint, @string>(pi);
```

<!-- source: src/tests/Behavioral/ForeignGenericClosedAdapterPairs/main.cs.target:36-37 -->
```csharp
    lib.Named n = new lib_LabeledᴠNamed<int64>(new lib.Labeled<int64>(Named: new shut("int64"), V: 4));
    lib.Named m = new lib_LabeledᴠNamed<float64>(new lib.Labeled<float64>(Named: new shut("float64"), V: 0.5D));
```

go2cs-gen's generic adapter forwards the promoted member as its closed adapter does, by pointer through the box's
value (`m_box.Value.Close()`, the member TypeGenerator promotes onto the struct) and by value through the embedded
field (`m_value.Named.Name()`), so the forward names no type argument. A method promoted any other
way (through an embedded struct or pointer, or more than one field deep) keeps the closed route. Guarded by the
`ForeignGenericClosedAdapterPairs` behavioral test (its `duplex` and `named` lines, red before with CS0102 and
CS0579) and by `TestForeignClosedInstantiationsTakeTheOpenAdapterThroughPromotion` in the converter.
<!-- 2026-12-16, P5 F2 fold (the grpc closure proof). The grpc v1.83.2 closure converted with the F2 cure (b1c0a69bb9)
     kept 6 of its 11 collision groups, all in interop/grpc_testing: GenericClientStream and GenericServerStream as the
     six streaming interfaces. The F2 census had attributed them to the open-site requirement and to argument widening;
     both were cured and these stayed closed because every required ClientStream/ServerStream method is promoted, which
     the open route refused (len(selection.Index()) != 1). Measured on a scratch repro before the cut: the open adapter
     forwards the promoted member as m_box.Value.CloseSend(), the closed adapter's own line, with no generator change;
     0 errors, output equal to go run. Scope kept to the measured promotion (one embedded interface field). -->
<!-- 2026-12-15, P5 L4e fold (P3 cure read 20261215T064758Z SF1; COORD 20261215T070429Z: extend if the cure generalises):
     replaced "an interface argument that is none of the type's parameters (`Box[[]T]` as `Getter[[]T]`) has no position to
     name and stays unrecorded, as for a local generic", which was also wrong as written: the site took the closed route and
     recorded Box<slice<T>> with T in an assembly attribute. Red at 866122ae8e with the three new arms in the row, built on
     linux: rc 1, CS0246 x14, CS0102 x2, CS0111 x7, CS0579 x4, CS8646 x1. At the fold the row builds and matches go run
     ("composite [4] m 9"). Local generics kept the identity rule (Value[[]T] stayed unrecorded there) until 2026-12-23. -->
<!-- 2026-12-15, P5 L4e (COORD 20261215T035347Z): replaced the sentence "A cast at the importer's own type parameter,
     inside a generic function, does not build yet ([Known issues](…))". Red per arm at the L4d converter with the
     scope-fixed generator, each arm alone beside the closed controls, built on linux: the carrier by value CS1503 x1,
     by pointer CS0246 x18, CS0111 x4, CS0579 x2, CS0102 x1 and a cascade CS0051; Box[T] by value CS1503 x1, by
     pointer CS0246 x7, CS0111 x4, CS0579 x2, CS0102 x1; Pair[K, V] as Valuer[V] CS1503 x1. At the cure every arm and
     all arms together build and match go run. The CS0051 scope fix is the seat's FINDING 1 (closed pointer control
     &cache.HandlerFuncs[*pod] as Handler[*pod], unexported pod), cured in ImplementGenerator.cs
     (TypeArgumentsPublic). -->
<!-- 2026-12-13 (adapter-classes seat, cure C): replaced the bullet "An interface over the type parameter
     (`Getter[T]`) cannot be named by `typeof` in its closed form either; that pair is unrecorded, as before." -->

A generic func type is a delegate, so its values reach an interface through one adapter over the definition. The
adapter takes the witness arguments the func type itself takes, `type bound[T Module] func(T, int) string` below:

<!-- source: src/tests/Behavioral/WitnessedFuncTypeAdapter/main.cs.target:43 -->
```csharp
{ return new boundᴠNamed<T, TΔModule>(f); }
```

(Guarded by `WitnessedFuncTypeAdapter`.)

Guarded by the `OpenGenericPointerImplement` behavioral test (pointer and value forms, a type reached only
through its parameters, and a closed record beside the open one, output-compared against `go run`), by
`GenericForeignAdapterInstantiations` (three instantiations of one foreign generic through one interface, and
a closed-route `Box[string]` as `Getter`, output-compared), by `TestOpenGenericImplementIsRecordedByDefinition`
and `TestForeignGenericAdapterRoute` in the converter, and by GenTests `OpenGenericImplementRecordTests` for the
one-adapter claim.

## The `string | []byte` union
C# generic constraints are conjunctive ("and"), so they cannot express Go's `string | []byte` union directly. The two members share no operators (the union is neither comparable nor additive), so a conforming body may only use the read operations common to both — indexing, `len`, and sub-slicing. These are captured by the golib read-only byte-sequence interface [`IByteSeq`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/IByteSeq.cs), which both `@string` and `slice<T>` implement; the converter emits it for the union and suppresses the (spurious) lifted operator constraints:
```go
func HashStr[T string | []byte](sep T) (uint32, uint32) { /* uses sep[i], len(sep) */ }
```
<!-- source: src/core/internal/bytealg/amd64/bytealg.cs:36-37 -->
```csharp
public static (uint32, uint32) HashStr<T>(T sep)
    where T : /* string | []byte */ IByteSeq<T, byte>, new()
```
The constraint is **self-referential** — the C# rendering of the CRTP shape, `IByteSeq<TSelf, T> : IByteSeq<T> where TSelf : IByteSeq<TSelf, T>`, instantiated at the type parameter itself. `@string` implements `IByteSeq<@string, byte>` and `slice<T>` implements `IByteSeq<slice<T>, T>`, so the sub-slice indexer returns the **concrete** sequence type rather than the interface. That extra type parameter exists purely to keep the union allocation-free (see [Allocation-free union-constrained bodies](#allocation-free-union-constrained-bodies)).

`len` resolves through a `len<TSeq>(TSeq) where TSeq : IByteSeq` overload that is dispreferred for concrete `slice<byte>`/`@string` arguments, so existing call sites keep their specific overloads (no ambiguity). Go's `[]byte(s)` and `string(s)` over a constrained value render as the golib extensions `s.ToSlice()` and `s.ToGoString()`, each generic over the caller's concrete type; both preserve Go's per-instantiation semantics exactly (`[]byte([]byte)` shares its backing, `[]byte(string)` copies, `string(string)` is free, `string([]byte)` copies). The behavioral test `StringByteUnionConstraint` exercises both the `string` and `[]byte` instantiations across all of these.

### Allocation-free union-constrained bodies
A single-parameter interface (`IByteSeq<T>`) with an `IByteSeq<T> this[Range]` sub-slice indexer would force a **box** in every member whose signature names the sequence type, and Go bodies over this union sub-slice constantly. With that shape:

| Emitted shape | Boxed | Why |
|:--|--:|:--|
| `((bytes)(s[a..b]))` | one box (`slice<byte>` or `@string`) | the range indexer returns the INTERFACE, so the struct result is boxed — and the cast then unboxes it |
| `len(s)` | one box per call | the overload takes `IByteSeq<T>`, an interface parameter |
| `new slice<byte>(s)` — Go's `[]byte(s)` | one box per call | the constructor takes `IByteSeq<T>` |
| `new @string(s)` — Go's `string(s)` | one box per call | the constructor takes `IByteSeq<byte>` |

A `parseRFC3339`-shaped body (seven sub-slices, eight `len` calls, six `[]byte(s)` conversions per parse) allocates hundreds of bytes per parse that way, for Go code that allocates nothing. The remedy is one idea applied four times: *never name the sequence type as an interface in a signature a generic body reaches*.
<!-- history: IByteSeq was originally single-parameter. Measured before the redesign (platform not recorded): 720
B/parse
on slice<byte> and 776 B/parse on @string; the range-indexer box was 48 B (slice<byte>) / 24 B (@string). -->

- **Sub-slicing** moves to the self-referential `TSelf this[Range]`. Both implementers' public range indexers already return their own type, so this is satisfied implicitly, and the call becomes a `constrained.` direct dispatch on the value type. The result IS the type parameter, so the converter emits the range expression bare (above).
- **`len`** takes the constrained type parameter (`len<TSeq>(TSeq) where TSeq : IByteSeq`) instead of the interface.
- **`[]byte(s)` / `string(s)`** become the `ToSlice`/`ToGoString` **extension methods** rather than constructors. C# has no generic constructor, so a constructor can only accept the interface; and a static factory cannot even be *named* here, because converted code carries `using static go.builtin`, which shadows the `slice` and `@string` type names with the builtin conversion methods (`slice<byte>.From(s)` is CS0119 — "is a method, which is not valid in the given context"). An extension call is member access on the receiver, so it sidesteps both problems. Each folds `typeof(TSeq) == typeof(…)` to a per-instantiation constant, so the sharing case reduces to a field copy.

Measured: **0 B/parse** on `slice<byte>`; on `@string` what remains is exactly the six `byte[]` copies the six `[]byte(string)` conversions must materialize (Go copies too), since an `@string` sub-slice is a window over its backing and allocates nothing. Guarded by GolibTests `ByteSeqAllocationTests`, which asserts the zero, the six-object count on `@string`, and a deliberately-boxed control that must still report at least 700 B/parse. <!-- @string history from the guard's comments: 776 B/parse originally, 416 B after the boxing went, 192 B once sub-slicing stopped copying. --> That control pins its box behind a `[MethodImpl(NoInlining)]` boundary on purpose: the JIT elides a box/unbox pair written adjacently in one method, so an inline control would understate the box's cost. An interface indexer boxes inside a callee and returns, which is why the cost is really paid.<!-- an inline control measured 384 B/parse (platform not recorded). -->

## A `~string` type parameter takes `IByteSeq`, and a string meets it through `StringToType`
A `string | []rune` constraint (charmbracelet/x/cellbuf's `func runeContainsAny[T string | []rune](r rune, s T) bool`) has no golib
interface, since no member is common to the two. Its conversions ask the type argument at run time: `[]rune(s)` is
`ConvertToRunes(s)`, the slice itself or the string's runes decoded, and `string(s)` is `RunesToString(s)`. (Guarded by the
`RuneStringConstraint` behavioral test.)

A type parameter whose every term is a string (`~string`, `string`, a named constraint such as `type Str interface{ ~string }`, one that reaches it through another (`interface{ Str }`), or one beside `comparable`) gets the same self-referential `IByteSeq<T, byte>` as the `string | []byte` union, and keeps the lifted operators, since a string set is comparable, ordered and additive. Indexing, `len`, sub-slicing and `string(t)` (as `t.ToGoString()`) then work as they do for the union. `range t` reads `t.ToGoString()`, because Go ranges a string by rune and `IByteSeq` enumerates nothing.

A string VALUE meeting `T` cannot be a C# cast: `T` is a type parameter, and `@string` is not `T` even when `T` is instantiated at a defined type such as `type Mode string`. Each such site goes through golib's `builtin.StringToType<T>(@string)`, which returns the string itself when `T` is `@string` and otherwise calls the `IGoStringWrapper<T>` member that go2cs-gen gives every defined string type:
```go
const c = "on"
func eqConst[T ~string](t T) bool  { return t == c }
func konst[T ~string]() T           { return "k" }
func before[T ~string](t T) bool    { return t < "m" }
func toStr[T ~string](t T) string   { return string(t) }
```
<!-- source: src/tests/Behavioral/ApproxStringDefinedType/main.cs:14-16, 61-71 -->
```csharp
internal static bool eqConst<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(t, builtin.StringToType<T>(c)); }
…
internal static T konst<T>()
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.StringToType<T>((@string)"k"u8); }

internal static bool before<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t < builtin.StringToType<T>("m"); }

internal static @string toStr<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t.ToGoString(); }
```
The same conversion covers Go's `T(s)` and `var s T = "a"`, which declares `T` rather than `any`, and a switch over `T`: a label that meets `T` is a call, never a C# constant, so it takes a `when` guard (`case var ᴛ when AreEqual(ᴛ, builtin.StringToType<T>("off"u8))`, and in a tagless switch `case {} when t > builtin.StringToType<T>("m")`). A numeric type parameter's labels take the same guard over `ConvertToType<T>`. Conversions out of `T` read it through the byte sequence: `[]byte(t)` is `t.ToSlice()`, `[]rune(t)` is `slice<rune>(t.ToGoString())`, `Mode(t)` is `((Mode)t.ToGoString())` and `copy(b, t)` is `copy(b, t.ToGoString())`. A `min` or `max` of three or more arguments over any type parameter nests as two-argument calls, `min(min(a, b), builtin.StringToType<T>("m"u8))`: golib's many-argument overload asks `IComparable<T>`, which the emitted constraint does not carry, and Go's rule over n values is its pair rule applied left to right (NaN and signed zero included). The comparison is the reason the conversion is not optional: without it `t == c` compared a `Mode` with an `@string` through `AreEqual`'s object overload and answered false where Go answers true.

`StringToType<T>` panics by name only for a type argument that lacks the `IGoStringWrapper<T>` member, and go2cs-gen gives that member to every defined string type, hand-owned files included; the one type that could lack it is a hand-written struct that does not pass through go2cs-gen, and no string-only constraint in std is instantiated with one.
<!-- the throw: src/core/golib/builtin.TypeParamConversions.cs:585 `StringWrapperOf<T>.Instance ?? throw new PanicException`; the member:
     src/gen/go2cs-gen/Templates/InheritedType/InheritedTypeTemplate.cs:807 `.FromString(@string value) => new`.
     Census of string-only constraints in std instantiated with a hand-written struct: 0 (C1, the CS0315 ~string seat). -->

The conversion is a separate method rather than a `ConvertToType<T>(@string)` overload: `@string` converts implicitly from a rune, so an `@string` overload would make the numeric `ConvertToType<T>(int literal)` calls ambiguous.

A constraint with METHODS beside its `~string` term (`interface{ ~string; String() string }`) keeps `IByteSeq<T, byte>` beside its lifted interface: see [A constraint with a type term and methods takes its implementer as a type argument](#a-constraint-with-a-type-term-and-methods-takes-its-implementer-as-a-type-argument).
<!-- history: before 2026-11-30 a lone ~string constraint emitted ISlice<byte>, which @string does not implement, so any
     instantiation failed CS0315, the built-in string included (BOARD 2026-11-28 P2 row, COORD ruling 2026-11-30 20:32Z). -->

Guarded by `ApproxStringDefinedType` (every shape above plus `len`, indexing, sub-slicing, concatenation, rune ranging over non-ASCII text, `cmp.Ordered` and a named `Str` constraint, tagged and tagless switches over a string and a numeric type parameter, `T` as a map key, a typed constant, the conversions out of `T`, three-argument `min` and `max`, and the two indirect constraints, instantiated at `Mode` and at `string`, output-compared against `go run`), by GenTests `StringWrapperConversionTests` for the generated member, and by `typeParamUntypedConst_test.go` in the converter.

## A conversion to or from a slice type parameter goes through its core slice
`string(x)`, `T(s)` and `[]E(x)` with `T ~[]byte` or `S ~[]E` have no C# cast (CS0030), and golib's `@string` constructor takes no `ISlice<byte>` (CS1503). The constraint carries both directions. From the parameter, golib's sharing constructor reads the value as its core slice, `new slice<byte>(x)`. To the parameter, the static `Wrap` its constraint names (`ISliceWrap<T, E>`) gives a slice the type `T`. Both keep the backing array and nil, as Go does. A string end copies, as Go's does:

```go
func toS[T Bytes](x T) string    { return string(x) }
func from[T ~[]byte](s string) T { return T(s) }
func toCore[T ~[]byte](x T) []byte { return []byte(x) }
```
<!-- source: src/tests/Behavioral/SliceTypeParamConversion/main.cs:17-19, 26-28, 48-50 -->
```csharp
internal static @string toS<T>(T x)
    where T : /* Bytes */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return (@string)new slice<byte>(x); }
…
internal static T from<T>(@string s)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap(slice<byte>(s)); }
…
internal static slice<byte> toCore<T>(T x)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return new slice<byte>(x); }
```

A constraint whose terms have different underlying slices, `~[]byte | ~[]rune`, has no core slice, and a conversion of it does not build. (`sliceTypeParamConversion.go`; behavioral test `SliceTypeParamConversion`.)

An array type parameter converts both ways too. From `T ~[4]byte`, the constraint `IArray<byte>` gives the elements, copied: `[4]byte(t)` is `t.ToSpan().ToArray().array(4)`. The length is the constraint's, since a zero `T` made from its C# type alone can have none. To `T`, golib's `ArrayToType<T, byte>` builds the value, as it does for a literal of `T`: `T(a)` is `builtin.ArrayToType<T, byte>(a.Clone())`. A slice converts to `T` through the array first, with Go's panic where it is too short. (`arrayTypeParamConversion.go`; behavioral test `TypeParamArrayLit`, `conversions.go`.)

## A constraint inherits the interfaces that its type parameters are handed to

`func show[T fmt.Stringer](t T)` takes a `T` of `func sum[T Num](xs ...T)` in Go, since `Num` has a `String` method. C# checks
`where T : fmt.Stringer` against the interfaces that `Num` names. So a constraint of the package, named or written in place, inherits
each interface that one of its type parameters is handed to in the package, unless it embeds it:

<!-- source: src/tests/Behavioral/ConstraintHandedOn/main.cs.target:72-78 -->
```csharp
partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ :
    fmt.Stringer
{
    //  Type constraints: ~int | ~int64 | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
    new @string String();
}
```

It keeps its own members, declared `new`, so a call through the type parameter binds what it bound before, and a type argument fills
both with its one method. A base that is less visible than the constraint is made public (CS0061). Equal constraints written in place are
one interface, which needs no base for a call from one to the other. Where two are each handed to the other the first call alone builds, and
another package's constraint gains no base ([Known issues](../KnownIssues.md#another-packages-constraint-handed-to-a-narrower-one-does-not-build)).

The terms of another package's constraint count as this package's do: `interface{ cmp.Ordered; fmt.Stringer }` derives `<` and `+`.
A method that two embedded interfaces declare is redeclared in a constraint as in any interface
(`interface{ *T; one; two }`, both with `Close`). (Guarded by `ConstraintHandedOn`, output-compared vs Go.)

## A constraint with a type term and methods takes its implementer as a type argument

A Go constraint that lists both a type term and methods (`interface{ ~string; String() string }`, `interface{ ~int; String() string }`) has no type parameter of its own in Go, but it lifts to a C# interface over its implementer, `Stringer<ΔT>`, because the term's operators (`+`, `<` and the rest) are static abstract members that must name the implementing type. A type parameter it constrains is checked as `where T : Stringer<T>`. Beside the lifted interface the constraint keeps the surface the same term takes without methods: `IByteSeq<T, byte>` for `~string` or `~string | ~[]byte`, so `len`, indexing, sub-slicing, `string(t)` and `[]byte(t)` read through the byte sequence; `ISlice<E>`, `ISupportMake<T>` and `ISliceWrap<T, E>` for `~[]E`; and `IMap<K, V>`, `ISupportMake<T>` for `~map[K]V`:
<!-- source: src/tests/Behavioral/ApproxStringMethodConstraint/main.go:7-16 -->
```go
type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

type Stringer interface {
	~string
	String() string
}

func show[T Stringer](t T) string { return t.String() + "/" + string(t) }
```
<!-- source: src/tests/Behavioral/ApproxStringMethodConstraint/main.cs.target:11-19 -->
```csharp
partial interface Stringer<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

…
internal static partial @string show<T>(T t)
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return t.String() + "/"u8 + t.ToGoString(); }
```

A slice term beside a method ranges, takes `len` and indexes through `ISlice`:
<!-- source: src/tests/Behavioral/ApproxStringMethodConstraint/main.go:56-67 -->
```go
type Lener interface {
	~[]int
	Len() int
}

func sum[T Lener](t T) (int, int) {
	n := 0
	for _, x := range t {
		n += x
	}
	return n, t.Len() + len(t) + t[0]
}
```
<!-- source: src/tests/Behavioral/ApproxStringMethodConstraint/main.cs.target:77-85 -->
```csharp
internal static partial (nint, nint) sum<T>(T t)
    where T : Lener<T>, ISlice<nint>, ISupportMake<T>, ISliceWrap<T, nint>, new()
{
    nint n = 0;
    foreach (var (_, x) in range(t)) {
        n += x;
    }
    return (n, t.Len() + len(t) + t[0]);
}
```

A type argument meets the constraint as `Mode : Stringer<Mode>`, so its implementation record names the interface with that argument. The record is written in the `typeof` form, because C# refuses an interface with static abstract members as an attribute's generic type argument; go2cs-gen reads both forms the same way:
<!-- source: src/tests/Behavioral/ApproxStringMethodConstraint/package_info.cs:44-46 -->
```csharp
[assembly: GoImplement(typeof(Level), typeof(Leveler<Level>))]
[assembly: GoImplement(typeof(Mode), typeof(Stringer<Mode>))]
[assembly: GoImplement(typeof(Mode), typeof(inline_T<Mode>))]
```

An inline constraint (`func inline[T interface{ ~string; String() string }]`) lifts to `inline_T<ΔT>` and is recorded the same way, as the last line shows.

An array term beside a method keeps `IArray<E>`, so the body indexes, ranges and takes `len`. A union of terms that share no surface (`~struct{ n int } | ~[2]int`) adds nothing beside the lifted interface: the body can only call the methods, and `where T : named<T>` is what binds them, where a method-free union of composite terms emits no constraint at all ([above](#a-type-set-of-composite-terms-lifts-nothing--the-union-survives-only-as-a-comment)):
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.go:8-25 -->
```go
type triple interface {
	~[3]int
	Put(*string)
}

type Tri [3]int

func (t Tri) Put(s *string) { *s = fmt.Sprint("tri:", t[0]+t[1]+t[2]) }

func sumArray[T triple](v T) string {
	var s string
	v.Put(&s)
	total := 0
	for _, e := range v {
		total += e
	}
	return fmt.Sprint(s, " len=", len(v), " mid=", v[1], " total=", total)
}
```
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.cs.target:22-23 -->
```csharp
internal static partial @string sumArray<T>(T v)
    where T : triple<T>, IArray<nint>, new()
```
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.go:47-50 -->
```go
type named interface {
	~struct{ n int } | ~[2]int
	Name() string
}
```
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.cs.target:82-84 -->
```csharp
internal static partial @string describe<T>(T v)
    where T : named<T>, new()
{ return "<"u8 + v.Name() + ">"u8; }
```


A constraint that is generic itself names its own type arguments, so it takes no implementer: a method naming the type parameter (`[T interface{ ~[2]int; Equal(T) bool }]`, lifted to `oneSelf_T<T>`) or a generic named constraint (`[T equaler[T]]`) is checked as `where T : oneSelf_T<T>, IArray<nint>, new()`, and each type argument is recorded with the constraint closed over it, `GoImplement<Pair, equaler<Pair>>`, the generic attribute form, since such an interface carries no static operators. Because it carries none, the clause adds the operators of the term after its surface, as the methodless `[T ~int]` clause does: `[T lesser[T]]` over `~int` is checked as `where T : lesser<T>, IAdditionOperators<T, T, T>, …, IComparisonOperators<T, T, bool>, new()`, so a body's `a < b` and `b + 1` bind. An array term has no operators to add.

An inline constraint whose method names the type parameter lifts to an interface declared over that parameter (`twins_T<T>`), not over its implementer, so its name already carries the type argument and nothing is appended. Each type argument is recorded against the interface closed over it, `GoImplement<Pair, twins_T<Pair>>`, and the term keeps its surface:
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.go:76-81 -->
```go
func twins[T interface {
	~[2]int
	Same(T) bool
}](v T) bool {
	return v.Same(v) && len(v) == 2 && v[0] == v[1]
}
```
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.cs.target:107-119 -->
```csharp
internal partial interface twins_T<T> /*dyn*/ {
    //  Type constraints: ~[2]int
    // Derived operators: none
    bool Same(T _);
}

internal static partial bool twins<T>(T v)
    where T : twins_T<T>, IArray<nint>, new()
{
    v = v.ΔCopy();

    return v.Same(v) && len(v) == 2 && v[0] == v[1];
}
```
<!-- 2026-12-02 (P6, P3 EARLY READ 073741Z NIT 1 / FOUND 2, COORD 080641Z). Before this the method arm appended the implementer to a
     lift that already carried it, `where T : twins_T<T><T>` (CS1003), and an inline lift that kept a type term beside its methods
     wrote no closed record; the union spelling (`same_T`) read `/* same_T<T> */ new()`, leaving `a.Same(b)` unbound. -->

A method that names ANOTHER type parameter lifts the same way, over that parameter (`keyOne_T<K>`), and the record is closed over the whole instantiation, `GoImplement<Pair, keyOne_T<nint>>` for `keyOne[int](Pair{7, 8})`:
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.go:103-108 -->
```go
func keyOne[K comparable, T interface {
	~[2]int
	Key() K
}](v T) (K, int) {
	return v.Key(), len(v)
}
```
<!-- source: src/tests/Behavioral/UnionMethodConstraint/main.cs.target:161-173 -->
```csharp
internal partial interface keyOne_T<K> /*dyn*/ {
    //  Type constraints: ~[2]int
    // Derived operators: none
    K Key();
}

internal static partial (K, nint) keyOne<K, T>(T v)
    where T : keyOne_T<K>, IArray<nint>, new()
{
    v = v.ΔCopy();

    return (v.Key(), len(v));
}
```
<!-- 2026-12-02 (P6, P3 EARLY READ 083348Z SHOULD-FIX, COORD 085903Z). Before this the union spelling read `/* keyOf_T<K> */ new()` and
     the single-term one `keyOne_T<K><T>` (CS1003) at master and class C; with the doubled list removed and no record it was CS0315
     (`Pair` to `keyOf_T<nint>`). The record is written where both arguments are known (recordInstantiatedInlineConstraint). -->

A package that converts another package's type at that package's constraint (`lib.Show(lib.Kind("k"))`) writes no record of its own when the declaring package already records the pair: the record is read back in its `typeof` form and keyed on the interface without its type argument, which is the record's own target, so the importer's qualified spelling (`Stringer<go.lib_package.Kind>`) and the library's bare one (`Stringer<Kind>`) name one pair. A second record would make go2cs-gen compose a value adapter class in the importer, and an adapter class cannot implement the term's static operators.

#### Another package's value type under a term and a method

`time.Duration` has the methods of `interface{ ~int64; fmt.Stringer }`, but no package can add the interface to it in C#. So a
declaration that such a type can reach takes a [shape witness](#a-value-whose-c-type-cannot-implement-the-constraint-takes-a-pair-witness):
an exported function that uses a method of the constraint, an exported generic type, and an unexported one that its own package
gives such a type. The methods go through the witness, and the clause keeps what the term gives, the operators or the slice, map,
array or byte surface:

<!-- source: src/tests/Behavioral/TermMethodForeignType/lib/lib.go:122-127 -->
```go
func Shown[T interface {
	~int64
	fmt.Stringer
}](v T) string {
	return v.String() + fmt.Sprintf(" %T %v", v, v/3600+1 > 2)
}
```

<!-- source: src/tests/Behavioral/TermMethodForeignType/lib/lib.cs:207-209 -->
```csharp
{
    return TΔShown_T.String(v) + fmt.Sprintf(" %T %v"u8, v, v / builtin.ConvertToType<T>(3600) + builtin.ConvertToType<T>(1) > builtin.ConvertToType<T>(2));
}
```

<!-- source: src/tests/Behavioral/TermMethodForeignType/main.go:95 -->
```go
	fmt.Println(lib.Shown(3*time.Second), lib.Shown(wait(7200)), lib.Unused(time.Hour), lib.Unused(wait(1)))
```

<!-- source: src/tests/Behavioral/TermMethodForeignType/main.cs.target:130 -->
```csharp
    fmt.Println(lib.Shown<time.Duration, lib.Shown_TΔshapeDyn<time.Duration>>((time.Duration)(3000000000L)), lib.Shown<wait, lib.Shown_TΔshapeDyn<wait>>((wait)7200), lib.Unused(time.Hour), lib.Unused((wait)1));
```

`Unused` calls no method, so it keeps its one parameter and its clause names the term alone. A union of a number and a struct
beside a method (`interface{ Small | Wide; Add(T) T }`) shares no operator, and its clause is the witness only.
Guarded by the `TermMethodForeignType` and `ForeignTermMethodConstraint` behavioral tests and by
`TestShapeWitnessSelectsForeignTerms` in `shapeWitnessValuePair_test.go`.
<!-- 2026-12-27 (P2, issue 143). Before it the importer wrote a record for time.Duration at the interface, and the adapter class
     go2cs-gen made of it could not implement the term's static operators (CS0535). -->

No pointer can satisfy a type term, so go2cs-gen writes no generic constraint proxy (`жStringer<E>`) for such an interface: a proxy class could not implement the term's static operators, and no pointer argument needs one. A constraint generic in Go (`Lesser[T]`) keeps the generic attribute form, `GoImplement<age, Lesser<age>>`.

Guarded by `ApproxStringMethodConstraint` (the `~string` set with `+`, `<`, `len`, an index, a sub-slice, `string(t)` and `[]byte(t)`; the inline spelling; the `~int` twin with `int(t)` and `t + 1`; constraints generic themselves over `~[2]int`, over `~int` with `<`, `+`, `*`, `-` and `%`, and over `~string` with `+`, `len` and `<`; and `~[]int`, `~map[string]int` and `~string | ~[]byte` sets through range, `len`, an index and a map read; instantiated at defined types with the method and output-compared against `go run`), by `ApproxStringMethodConstraintImport` (a library that records its own pair and an importer that must not record it again), by `UnionMethodConstraint` (the `~[3]int`, `~[]int` and `~struct{ n int } | ~[2]int` sets beside a method, and the inline union and single-term spellings whose method names the type parameter or another one, output-compared against `go run`), and by `approxStringMethodConstraintPin_test.go` in the converter.
<!-- 2026-12-01 (C1, class C, COORD 093855Z). Before this, the record was written bare (GoImplement<Mode, Stringer>, CS0305 and
     go2cs-gen's implementation with ΔT unbound, CS0246/CS0535), and the constraint had no IByteSeq, so len, the index and the byte
     conversions did not bind. The cure arrived in three compiles: the record's type argument (CS8920 next), the typeof form, then the
     generator's proxy skip, which reads the definition's `operators` key because the operator bases are another generator's output.
     2026-12-02 (C1, P3 111321Z item 1): a constraint generic itself took no operators in its clause, so `a < b` under
     `[T lesser[T]]` over `~int` had nothing to bind (RED 79c9584de2); the clause now takes the methodless arm's operator list. -->

## Explicit type arguments come from the callee's instantiation
A generic function's explicit type arguments are read from the CALLEE's resolved instantiation (`info.Instances`), not from the RESULT type's arguments -- the two lists differ whenever the callee has more type parameters than the result names. reflect's `rangeNum[T, N](num N, t Type) iter.Seq[Value]` called `rangeNum[int8](v.Int(), v.Type())`: the result `Seq[Value]` carries ONE argument where the method needs TWO (CS0305). The result's own arguments still gate *whether* to emit, so a generic callee returning a plain named type keeps C# inference:
<!-- source: src/core/reflect/iter.cs:51 -->
```csharp
        return rangeNum<int8, int64>(v.Int(), v.Type());
```
Guarded by `GenericTypeInference` (`seqOf[T ~int64, N ~int32 | ~int64](n N) Seq[T]`).

## A CONSTANT argument that fixes a type parameter is retyped to the instantiation
Go infers a type parameter from an untyped constant's default type; go2cs then maps that Go type to C#. The two do not meet: an untyped int defaults to Go `int`, which is go2cs `nint`, but the constant emits as a bare C# literal whose own type is `int` (System.Int32). C# infers the type argument from the ARGUMENT, so `wantValue(0)` makes C# choose `T = int` where Go chose `nint`.

Where the mismatch only reaches a VALUE, C# repairs it -- `int` -> `nint` is implicit, so a result that IS the bare type parameter converts at the use site. It does not repair what the callee observes of its own type argument (`%T`, a type switch, an interface box); the next section gives every such call explicit type arguments instead. What cannot be repaired is an **invariant** position: C# generics have no variance for these, so `Action<int, bool>` is not `Action<nint, bool>` and `slice<int>` is not `slice<nint>`. Wherever the type parameter reaches a CONSTRUCTED type, the wrong instantiation is terminal (CS1503/CS0315/CS0411).

Two gates therefore retype the constant to the C# spelling of the type Go resolved (`untypedIntGenericArgCastType`, applied through the per-argument `castArgToType` plumbing):

1. **The sibling `~[]E` lock.** `Index[S ~[]E, E comparable](s S, v E)` (slices): Go fixes `E` from `S`'s core type, but `where S : ISlice<E>` carries no such flow, so C# infers `E` from the value alone and `slice<nint>` then fails the `~[]int` constraint.
2. **An invariant RESULT position** (`typeParamReachesInvariantResult`): the parameter appears inside a func, slice, array, map, chan or pointer result. `internal/concurrent`'s own test suite ships the control pair that isolates this exactly -- `expectMissing[K, V comparable](t, key K, want V) func(got V, ok bool)` called `expectMissing(t, s, 0)` mis-inferred `V` and its returned delegate then rejected the map's `nint` (CS1503 x16), while `expectDeleted(..., 15) func(deleted bool)` -- the same untyped literal, `V` absent from the result -- compiled untouched.

<!-- illustration: not converter output -->
```csharp
wantValue((nint)0)(i, false);        // V reaches func(V, bool) -- retyped
wantPresent<nint>(15)(true);         // V absent from the result -- explicit type argument (next section)
bareResult<nint>(42);                // result IS V -- explicit type argument (next section)
wantValue<nint>(0)(i, false);        // Go wrote the type argument -- bare
sliceOf((nint)9);                    // []V is invariant -- retyped
wantInt64((int64)1234567890123L);    // the cast follows the RESOLVED width, not always nint
```

The cast type comes from the resolved type, so it is `nint`, `long`, `byte`, `nuint` and so on as the instantiation requires; a resolved `int32`/`rune` is skipped because a bare C# literal already IS System.Int32. A generic NAMED result is skipped too -- invariant likewise, but the explicit type-argument rule above already pins that instantiation, and retyping the argument as well would be redundant. Non-constant arguments never qualify: their emitted C# already carries the mapped Go type. Folded constant EXPRESSIONS do qualify (`3 + 4`, `1 << 10`), since they emit as bare C# arithmetic in exactly the same way.

Guarded by `GenericUntypedIntArg` (the `~[]E` lock) and `GenericUntypedConstInfer` (the invariant-result gate, its control shapes, and the nint/long/byte widths), both output-compared vs `go run`.

## A method of a generic receiver retypes its arguments as a generic function does
A method of a generic type is a generic extension method over the receiver's type parameter (`set<T>(this ref bitset<T> b, T v, T mask)`), so C# infers `T` from every argument, the receiver included. The receiver fixes `T` exactly, and every other argument must then convert to it implicitly. A bare `0` is a C# `int`, which does not convert to a named `uint32` type, so `st.set(0, 3)` binds no candidate. go/types hands the converter the INSTANTIATED method, whose parameters are already substituted (`streamState`), so the argument rules keyed on a type-parameter parameter would never see it. They read the parameter at the method's origin instead, and all three apply: an untyped numeric constant takes the instantiated type, a string literal of a named string type takes it, and an untyped nil takes it.

<!-- source: src/tests/Behavioral/GenericUntypedConstInfer/GenericUntypedConstInfer.go:105-128 -->
```go
type streamState uint32

type bitset[T ~uint32] struct{ v uint32 }

func (b *bitset[T]) set(v, mask T) T {
	b.v = (b.v &^ uint32(mask)) | uint32(v)
	return T(b.v)
}

type pathName string

type namer[S ~string] struct{ last S }

func (n *namer[S]) put(s S) S {
	n.last = s
	return s
}

type keeper[P any] struct{ kept P }

func (k *keeper[P]) keep(p P) P {
	k.kept = p
	return p
}
```
<!-- source: src/tests/Behavioral/GenericUntypedConstInfer/GenericUntypedConstInfer.go:194-199 -->
```go
	var st bitset[streamState]
	fmt.Println("recv-numeric", st.set(3, 0), st.set(0, 1), st.set(0, 3))
	var nm namer[pathName]
	fmt.Println("recv-string", nm.put("c"), nm.last == "c")
	var kp keeper[*int]
	fmt.Println("recv-nil", kp.keep(nil) == nil, kp.kept == nil)
```
<!-- source: src/tests/Behavioral/GenericUntypedConstInfer/GenericUntypedConstInfer.cs.target:180-185 -->
```csharp
    bitset<streamState> st = default;
    fmt.Println("recv-numeric", st.set((streamState)3, (streamState)0), st.set((streamState)0, (streamState)1), st.set((streamState)0, (streamState)3));
    namer<pathName> nm = default;
    fmt.Println("recv-string", nm.put((pathName)((@string)"c")), nm.last == "c"u8);
    keeper<ж<nint>> kp = default;
    fmt.Println("recv-nil", kp.keep((ж<nint>)(nil)) == nil, kp.kept == nil);
```

Only the numeric line fails to compile without its casts; the string and nil lines bind either way, and take the cast because one rule serves all three. Each rule keeps its own narrowing: a numeric constant whose default type IS the instantiation stays bare, and a string literal is cast only for a NAMED string type.

A method of a generic INTERFACE is not one of these. It is an instance member of the C# interface (`T add(T v)` on `accum<T>`), and the receiver's type already fixed `T`, so nothing is inferred from the argument and it keeps an ordinary call's spelling: `ac.add(2)` for an `accum[streamState]`.

Guarded by `GenericUntypedConstInfer` (one line per face, and the `recv-iface` line for the interface), output-compared vs `go run`. <!-- P6 x/net roots, 2026-12-11 (atlas rank 9, x/net v0.58.0): quic's `s.state.set(0, mask)` on atomicBits[streamState] read CS0411 x3; COORD 204118Z ruled one helper (paramIsTypeParameter) behind all three faces, one row line per face. The inferred generic FUNCTION form was already cast (probe, 2026-12-11). The interface arm is COORD 013704Z item 2, from P3 002532Z NIT 2; at 6d4b386429 the recv-iface line emitted ac.add((streamState)2). -->

## A type parameter fixed only by untyped constants gets explicit type arguments
The cast above repairs the invariant positions; it leaves the callee itself instantiated wrong. `show[E any](e E)` called `show(3)` is `show[int]` in Go, and `fmt.Sprintf("%T", e)` inside it prints `int`. Emitted bare, C# infers `E` from the literal and instantiates `show<int>`, so the same line prints `int32`. A named untyped constant is worse: it emits as its golib `UntypedInt` wrapper, so `show(named)` instantiates `show<UntypedInt>` and prints the wrapper's fields.

When every argument that reaches a type parameter is an untyped constant at a position whose type IS that parameter (a variadic element included), and at least one of those constants would infer a different C# type, the call emits the instantiation go/types resolved (`calleeTypeParamFixedByUntypedConst`). The argument text does not change:

<!-- source: src/tests/Behavioral/UntypedConstTypeArg/main.cs.target:35-44 -->
```csharp
fmt.Println(show<nint>(3));
fmt.Println(show(2.5D));
fmt.Println(show((rune)'a'));
fmt.Println(show(1D + 2D.i()));
fmt.Println(show<nint>(named));
fmt.Println(show<nint>(1 << 10));
fmt.Println(show((@string)"s"));
fmt.Println(show(true));
fmt.Println(many<nint>(1, 2, 3));
fmt.Println(keyed<@string, nint>((@string)"k", 4));
```

Calls stay bare where C# already infers Go's type: a float (`2.5D`), rune, string, bool or complex constant, whose emission carries its type; an integer resolved to `int32`; an integer outside the `int32` range, which emits with a cast (`toFloat64(unchecked((nint)(9007199254740993L)))`, from the `TypeParamFloatConversion` golden); a parameter some typed argument also reaches, at any position (`pair(x, 3)` with `x int8`), since C# infers from that argument, including through an alias (`lib.Twice(f, 3)` with `f lib.Mapper[int]`) and through an erased pointer-core parameter's `ж<T>` (`setThrough(Ꮡn, 55)`, above); and a constant the two cast gates above already retype, so those calls keep their emission. Measured over std and its tests on windows, linux and darwin, the shape occurred only in `_test.go` files, so the converted stdlib did not change. <!-- at landing: 20 calls. -->

Guarded by `UntypedConstTypeArg` (`%T` of int, float, rune, complex, string, bool, named and shifted constants through generics, a variadic and a two-parameter callee, and typed-argument controls), output-compared vs `go run`.

**A bare `nil` fixes no type parameter.** In `sum(k, k, nil)` with `func sum[T num](a, b T, m map[int]T) T`, the third
parameter names `T`, but `nil` has no type for C# to infer from. The call counts as one that leaves `T` to its constants:

<!-- source: src/tests/Behavioral/UntypedConstBesideNil/main.cs.target:113 -->
```csharp
fmt.Println(sq<nint>(1 << 20, default), sq<nint>(3000000, default), sum<nint>(k, k, default), sum<nint>(k + 1, 2000000000, default), sum<nint>(-5, 1 << 30, default));
```

A `nil` that is written with a type takes the instantiated one (`nilArgumentType`), for the callee's own `T` has no meaning
at the call: a pointer parameter passed by reference, a pointer in a variadic list, and an argument of `go` or `defer`.

<!-- source: src/tests/Behavioral/UntypedConstBesideNil/main.cs.target:119 -->
```csharp
fmt.Println(keep((@string)"a", ref ((ж<@string>)default).DerefOrNull()), keep(n, ref ((ж<nint>)default).DerefOrNull()), keep<nint>(5, ref ((ж<nint>)default).DerefOrNull()), inGeneric((int32)3));
```

Guarded by `UntypedConstBesideNil`, output-compared vs `go run`.

## A sign over a parenthesized sign is still an untyped integer constant
The explicit type arguments above depend on recognising the argument as an untyped integer constant that C# would infer as `int`. That test (`genericInferenceArgCastType`) looked through one sign and through parentheses, but not through a sign whose operand is a parenthesized sign, so `viaGen(-(-5))` was emitted bare, C# instantiated `viaGen<int>`, and `%T` inside the callee printed `int32` where Go prints `int`. `any(-(-5))` was already right, because the conversion to `any` takes the `(nint)` cast by another route. The test now looks through any nesting of signs and parentheses, so the forms agree:

<!-- source: src/tests/Behavioral/ConstSignOverSignTypeSlot/main.go:26-28, 48 -->
```go
	fmt.Println("gen -(-5):", viaGen(-(-5)))
	fmt.Println("gen +(-5):", viaGen(+(-5)))
	fmt.Println("gen ^(-5):", viaGen(^(-5)))
…
	fmt.Println("any -(-5):", viaAny(-(-5)))
```

<!-- source: src/tests/Behavioral/ConstSignOverSignTypeSlot/main.cs.target:31-33, 53 -->
```csharp
    fmt.Println("gen -(-5):", viaGen<nint>(-(-5)));
    fmt.Println("gen +(-5):", viaGen<nint>(+(-5)));
    fmt.Println("gen ^(-5):", viaGen<nint>(~(-5)));
…
    fmt.Println("any -(-5):", viaAny((nint)(-(-5))));
```

A constant outside the `int32` range keeps its own cast and the bare call, as before, and a float or rune constant keeps the type its literal carries.

Guarded by `ConstSignOverSignTypeSlot` (`%T` of signs over signs, over parentheses, over named constants and over arithmetic, through a one-parameter and a two-parameter callee, with the `any` forms as controls), output-compared vs `go run`. <!-- P3 constants follow-up, 2026-12-22, item 2 of COORD 113650Z: silent, the same at the assembly tip f2016d7b96 (the row builds there and prints int32 on those lines). -->

## A concatenation of string literals reaches a type parameter as a Go string
`"a" + "b"` is one untyped string constant in Go, and a type parameter takes it as `string`. The converter emits the concatenation as written, and in C# it is a `System.String`: `same(v, "a" + "b")` with `same[T comparable](a, b T)` and a Go string `v` then has two candidates for `T` and fails to compile (CS0411), and `pick("a" + "b")` would instantiate `pick<string>`, not `pick<@string>`. A single literal in that position already takes the `(@string)` cast; a concatenation whose operands are all string literals (parentheses aside) now takes it too, around the whole expression, so the text of the concatenation stays as the Go has it:

<!-- source: src/tests/Behavioral/GenericStringConstConcatArg/main.go:20 -->
```go
	fmt.Println(same(v, "a"+"b"), same("a"+"b", v), same(v, "a"+"c"), same(v, ("a"+"b")))
```

<!-- source: src/tests/Behavioral/GenericStringConstConcatArg/main.cs.target:33 -->
```csharp
    fmt.Println(same(v, (@string)("a" + "b")), same((@string)("a" + "b"), v), same(v, (@string)("a" + "c")), same(v, (@string)("a" + "b")));
```

Where the type parameter is fixed to a defined string type by another argument, the constant goes to that type through the Go string, since the defined type's wrapper converts from `@string` and not from a C# string:

<!-- source: src/tests/Behavioral/GenericStringConstConcatArg/main.go:29 -->
```go
	fmt.Println(same(n, "a"+"b"), same("a"+"b", n), same(n, "a"+"c"), same(n, "ab"), same(n, ("a"+"b")+""))
```

<!-- source: src/tests/Behavioral/GenericStringConstConcatArg/main.cs.target:41 -->
```csharp
    fmt.Println(same(n, (Name)((@string)("a" + "b"))), same((Name)((@string)("a" + "b")), n), same(n, (Name)((@string)("a" + "c"))), same(n, (Name)((@string)"ab")), same(n, (Name)((@string)(("a" + "b") + ""))));
```

A concatenation with a non-constant operand (`"a" + v`) is already a Go string and is left alone.

Guarded by `GenericStringConstConcatArg` (the concatenation at either position of a comparable pair, alone, in a variadic, as a key and as a value, `%T` of the results, and the same forms against a defined string type), output-compared vs `go run`. <!-- P3 constants follow-up, 2026-12-22, item 9 of COORD 113650Z: loud (CS0411) at the assembly tip f2016d7b96. -->

## An untyped argument beside a typed one takes the type Go infers
Go converts an untyped constant to the type it infers from the typed arguments: `second(small(5), 200+50)` is `second[small]`, and gives a `small`. C# infers from the constant's own type as well. `200 + 50` is a C# `int`, and a type defined over `int8`, `uint8`, `int16` or `uint16` converts to `int`, so the bare call instantiated `second<int>` **with no message**: `%T` printed `int32`, and the value no longer wrapped at 8 bits. Beside an unsigned number of 32 bits or more, a type defined over a float, a complex, `int32` or such an unsigned number, or a string or bool type of the program's own, C# infers nothing (CS0411).

A plain literal and a named numeric constant had their casts already (above). Every other untyped argument at a position whose type is a type parameter is now cast to the type go/types recorded (`untypedArgInferenceType`): a constant expression, a sign over one, a literal in parentheses, a named string constant, and the untyped bool of a comparison or a logical expression, which is no constant:

<!-- source: src/tests/Behavioral/GenericUntypedConstInfer/typed.cs.target:75-76, 81 -->
```csharp
    var wraps = second(s, (small)(200 + 50));
    wraps += 10;
…
    typed("bools:", second((flag)true, (flag)(n > 2)), second((flag)(n < 2), (flag)true), second((flag)true, (flag)((flag)((bool)((flag)(!(bool)(n > 2)))  ||  (bool)(n == 4)))), second((flag)false, (flag)((flag)((bool)true  &&  (bool)(1 < 2)))));
```

The text stays as it was beside a type of Go's own where C# infers that type or converts the result to it: `int`, `int32`, `int64`, a float, a complex, a `string`, a `bool`. The one exception is integer arithmetic beside a float, a shift, `%`, a bitwise operator or a division of two integer constants (`grow([]float32{1}, 1<<3)`, `slices.Contains(list, 7/2)`), which C# computes as an `int`; it takes the cast.

Beside an `any` Go infers `any` and boxes the constant at its default type. C# infers `object` from `second(any(1), 1+2)` too, but boxed the constant as a C# `int`: `%T` printed `int32` **with no message**, and the value was not equal to `any(3)`. In `slices.Contains(list, 1+2)` over a `[]any` it infers the constant's type (CS0315). Every untyped constant and untyped bool there takes `any`, through its default type, `(any)((nint)(1 + 2))`.

Guarded by `GenericUntypedConstInfer` (`typed.go`: two parameters in either order, a variadic, `~[]T`, a pointer, a func, a map value and a method, over number, string and bool types, with the forms that keep their text; `beside.go`: `any`, and integer arithmetic beside a float), output-compared vs `go run`, and by `TestAnUntypedArgumentBesideATypedOneTakesTheInferredType`. <!-- 2026-12-24 (C4, January): 2,781 calls, eleven generic shapes over fifteen defined and six unnamed types with every form of constant, linux/amd64 beside go1.26.12: all equal; at 464c3f097c the program does not build. A type defined over uintptr with a constant past int32 does not build in a plain conversion either (`Ptr(1<<40+1)`, CS0030), so it does not here. -->

## Increment/decrement on a type parameter
`i++` / `i--` on a constrained type parameter binds `IIncrementOperators<T>` / `IDecrementOperators<T>`, which the lifted **Arithmetic** operator set includes (reflect `rangeNum`'s loop; CS0023 without them). They live in the numeric-only Arithmetic set -- never the string-including Sum set, since `@string` implements neither. The list is emitted in two places that must stay in sync: the converter's `getLiftedConstraints` (`constraintOperations.go`) and the go2cs-gen `InterfaceTypeTemplate`.

## Unary negation on a type parameter
`-x` on a constrained type parameter binds `IUnaryNegationOperators<T, T>`, which the lifted
**Arithmetic** operator set includes (math/rand/v2's
`func keep[T int | uint | int32 | uint32 | int64 | uint64](x T) T { return -x }`, CS0023). Like
increment/decrement it is numeric-only — `@string` has no negation — so it never joins the Sum set.

Satisfying it needed a matching change on the generator side, because a NAMED Go numeric type is
instantiated through its go2cs-gen wrapper. Go defines `-x` on EVERY numeric type, unsigned
included, as the wrap-around `0 - x`; C# has no unary minus for `ulong` at all and widens
`uint`/`ushort`/`byte` to a signed type, so `NumericTypeTemplate` emits the unsigned form as that
subtraction under `unchecked` — exactly Go's semantics — so a generic over `~uint64` instantiated with a named
unsigned type (internal/trace's `dataTable[EI ~uint64, E]` over `type stringID uint64`) satisfies
the constraint instead of failing CS0315:

<!-- illustration: not converter output -->
```csharp
// generated for `type counter uint64`
public static counter operator -(counter value) => (counter)unchecked((uint64)((uint64)0 - value.m_value));
```

The list is emitted in THREE places that must stay in sync: the converter's `getLiftedConstraints`
(`constraintOperations.go`), the go2cs-gen `InterfaceTypeTemplate` "Arithmetic" constraint list, and
`InheritedTypeTemplate`'s `NumericInterfaces` declaration list (whose operator bodies come from
`NumericTypeTemplate`). Guarded by `GenericNegation`, which negates across the primitive widths and
through named types over both a signed (`~int32`) and an unsigned (`~uint64`) underlying type,
output-compared against Go so the unsigned wrap is verified rather than merely compiled.

## `uintptr` as a generic numeric type argument
The golib `uintptr` struct declares the full generic-math interface set the lifted numeric constraints demand (`IAdditionOperators` through `IComparisonOperators`, `IShiftOperators<uintptr, int, uintptr>` with a `>>>` operator, `IIncrementOperators`/`IDecrementOperators`) -- matching operators alone never satisfy a C# where-clause (CS0315 at reflect's `rangeNum<uintptr, uint64>`). At runtime, `ConvertToType`/`ConvertToUInt64` have `uintptr` fast paths. Guarded by `GenericTypeInference` (`growShrink[U ~uint32 | ~uintptr]`).

A NAMED numeric type argument (`type small uint8`, `type celsius float64`) matches no rung of golib's `typeof(T)` ladder, so `ConvertToType`, `ConvertToUInt64`, `ConvertToFloat64` and `ConvertToFloat32` end in `IGoNumericWrapper<T>`, which go2cs-gen implements explicitly on every real (not complex) `/*num:…*/` wrapper. Each member converts through the same ladder for the wrapper's own kind and wraps or unwraps the result, so `conv[small](300)` is 44 as Go's truncation gives:

<!-- source (not checked): go2cs-gen build output for GenTests' NumericWrapperConversionTests wrapper `small` -->
```csharp
small global::go.golib.IGoNumericWrapper<small>.FromUInt64(ulong value) => new(global::go.builtin.ConvertToType<uint8>(value));

ulong global::go.golib.IGoNumericWrapper<small>.ToUInt64(small value) => global::go.builtin.ConvertToUInt64(value.m_value);
```

Each member takes its operand as an argument, so golib calls it on one cached default of the wrapper and a conversion boxes nothing. A float kind converts an integer by the source's signedness, as Go's `float64(x)` does: `ConvertToType(long)` and `ConvertToType(ulong)` reach `FromInt64` and `FromUInt64`.

The fallback used to be reflection over the wrapper's `Value` and one-argument constructor, through `System.Convert`, which is checked: an out-of-range named conversion threw `OverflowException`, a named `uintptr` had no conversion, and every converted type parameter flowing in raised IL2091 for the `DynamicallyAccessedMembers` annotation the reflection needed. Guarded by `NamedNumericOperatorConstraint`, GenTests' and GolibTests' `NumericWrapperConversionTests`.

> Generated `/*num:**/` wrapper structs declare the generic-math interfaces (`InheritedTypeTemplate`'s `NumericInterfaces`, plus the integer-only three; see *An integer named-numeric wrapper implements the integer operator interfaces* above), so a NAMED numeric wrapper satisfies a union-generic constraint as a type argument. `NamedNumericOperatorConstraint` instantiates one with named `uint64` and `int32` types.
<!-- earlier text recorded this as a latent banked gap (CS0315 for a named numeric wrapper as a union-generic type argument). -->

## Union-constrained sub-slices ARE the type parameter
A sub-slice of a `string | []byte` union-constrained value is typed by Go as the type parameter again, so it assigns back to, passes as, and returns as the parameter (time format_rfc3339). The emission is the bare C# range expression:
<!-- source: src/tests/Behavioral/StringByteUnionConstraint/main.cs:59 -->
```csharp
return parse(s[0..2]) + parse(s[3..5]);
```
<!-- illustration: not converter output -->
```csharp
s = s[19..];                        // Go: s = s[19:]
```
Nothing converts it, because nothing needs to: the constraint is the **self-referential** `IByteSeq<T, byte>` (above), whose `TSelf this[Range]` indexer returns `T` itself, so the range expression already has the type parameter's type. All four bound shapes take this route — `s[..hi]`, `s[lo..hi]`, `s[lo..]` and `s[..]` — and a three-index slice cannot occur on a string-including union (Go forbids it on strings), so `Slice3` never reaches it. Downstream members bind through the constraint on the resulting value directly: `s[i..j].ToGoString()` for Go's `string(s[i:j])` (bytealg's Rabin-Karp), `src[lo..hi].ꓸꓸꓸ` for the variadic spread (below).

Func-literal parameters typed as the union type parameter render as the parameter itself (the enclosing method's type parameter is in scope inside a lambda or local function), matching the Go; `digitSum`'s literal emits as a local function:
<!-- source: src/tests/Behavioral/StringByteUnionConstraint/main.cs:52 -->
```csharp
[GoFunc("digitSum[...].func1")] nint parse(T part) {
```

<!-- history: when IByteSeq was single-parameter, its Range indexer returned the interface, and the emission wrapped
every
sub-slice in ((T)(…)) to recover the type Go gives the expression (CS0266/CS0310/CS0029 without it). The
self-referential constraint retired the box and left the cast an identity conversion; the cast was then retired in
turn. The StringByteUnionConstraint golden was the A/B: the cast's removal moved those lines and nothing else. -->

Guarded by `StringByteUnionConstraint` — `trimHead`/`headSum` (assigned back, passed on, returned), `digitSum` (both bounds, through a func-literal parameter), `prefixMatch` (low omitted) and `wholeSpan` (both omitted), output-compared against `go run`.

## Spreading a union-constrained value
A union-constrained value may also be **spread** into a variadic — encoding/json's `appendString[Bytes []byte | string]` does `append(dst, src[lo:hi]...)` (and the open-ended `append(dst, src[lo:]...)`). The sub-slice is typed as the type parameter again (above), so the spread renders as `src[lo..hi].ꓸꓸꓸ`. A bare type-parameter value has no members of its own, so the spread `ꓸꓸꓸ` (which yields the `Span<byte>` the `append<T>(slice<T>, params Span<T>)` overload binds) must be declared on the **constraint interface** — a member access on a constrained type-parameter value resolves through its constraint. `IByteSeq<T>` therefore exposes `Span<T> ꓸꓸꓸ { get; }`; both implementers already satisfy it (`slice<T>` as `Span<T>`, `@string` as `Span<byte>`), so the interface member is implicit and adds no cast (CS1061 otherwise — the type parameter `Bytes` had no `ꓸꓸꓸ`). (Guarded by the `StringByteUnionConstraint` extension `appendRun` — a bounded and an open-ended sub-slice of the union value spread into `append`, both instantiations value-compared vs Go.)

The same spread of a **defined string's own value**, outside any type parameter, renders as `p.ꓸꓸꓸ` on the go2cs-gen wrapper, so the wrapper declares that member **public**, as `@string` and a named slice's wrapper do; it still implements `IByteSeq<byte>`'s (CS1061 otherwise — an explicit-only member does not bind at the call site):
```go
type Path string

func (p Path) appendTo(buf []byte) []byte {
	return append(buf, p...)
}
```
<!-- source: src/tests/Behavioral/NamedStringSpread/main.cs.target:7-13 -->
```csharp
partial struct Path /*@string*/;
…
internal static slice<byte> appendTo(this Path p, slice<byte> buf) {
    return append(buf, p.ꓸꓸꓸ);
}
```
<!-- The x/text census found it: internal/catmsg's `type Raw string` in `append(b, r...)`. -->
(Guarded by the `NamedStringSpread` row — a defined string spread directly, through a method, a range variable, a zero value and a `~string` type parameter, output-compared vs `go run` — and by GenTests `NamedStringSpreadTests`.)

## An unnamed array type argument carries its length through an array-dims companion

C# spells every Go `[N]E` as the one `array<E>`, so a type argument alone cannot say how long an
UNNAMED array is: the length is instance state. Most code never needs it, because a value carries it.
A generic that builds a type DESCRIPTOR from its type argument alone does need it — `unique.Make`
calls `abi.TypeFor[T]()` and reads the descriptor's size first, and a `[2]string` descriptor with no
length has size zero, which sends every pair of values to Make's zero-size arm and gives them one
handle. The converter therefore adds a **companion type parameter** `Tᴀ : IGoArrayDims` that carries
the dims from the call site to the type-only descriptor.

Go:
```go
func wrapMake[T comparable](v T) unique.Handle[T] {
	return unique.Make(v)
}

ab := unique.Make([2]string{"a", "b"})
abc := unique.Make([3]string{"a", "b", "c"})
```
C# emitted today. A call site whose type argument is an unnamed array supplies a **phantom** class
named for its dims (`ᴀ2` for `[2]`, `ᴀ2_3` for `[2][3]`), declared once per package side beside the
first function that uses it; an unexported generic whose type parameter reaches the descriptor carries
the companion and forwards it:
<!-- source: src/tests/Behavioral/UnnamedArrayTypeArgDescriptor/main.cs.target:12-18 -->
```csharp
internal static unique.Handle<T> wrapMake<T, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    return unique.Make<T, Tᴀ>(v);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }
```
<!-- source: src/tests/Behavioral/UnnamedArrayTypeArgDescriptor/main.cs.target:25-28 -->
```csharp
    var ab = unique.Make<array<@string>, ᴀ2>(array<@string>(["a", "b"]));
    var ac = unique.Make<array<@string>, ᴀ2>(array<@string>(["a", "c"]));
    var ab2 = unique.Make<array<@string>, ᴀ2>(array<@string>(["a", "b"]));
    var abc = unique.Make<array<@string>, ᴀ3>(array<@string>(["a", "b", "c"]));
```

**An EXPORTED generic keeps its Go signature and gains an overload.** A caller in another assembly
may not know about the companion, so an exported function that needs it emits two methods: the
arity-1 method Go declares, now a one-line forwarder passing golib's `ᴀnone` (no dims), and the
arity-2 method carrying the body, hidden from IntelliSense:
<!-- source: src/core/unique/handle.cs:35-38, 41-42 -->
```csharp
public static Handle<T> Make<T>(T value) => Make<T, ᴀnone>(value);
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static Handle<T> Make<T, Tᴀ>(T value)
    where Tᴀ : IGoArrayDims
{
…
    // Find the map for type T.
    var typ = abi.TypeFor<T, Tᴀ>();
```
The package publishes which functions have the overload, and at which type-parameter index, as an
assembly record in its `package_info.cs`; a consumer reads the record and calls the arity-2 method only
when it has an unnamed array type argument (or a companion of its own to forward), and the arity-1
method otherwise:
<!-- source: src/core/unique/package_info.cs:34 -->
```csharp
[assembly: GoArrayDimsCompanion("Make", 0)]
```
<!-- source: src/tests/Behavioral/UnnamedArrayTypeArgDescriptor/main.cs.target:63-64 -->
```csharp
    fmt.Println("foreign Same:", wrap.Same<array<@string>, ᴀ2>(array<@string>(["k", "l"]), array<@string>(["k", "l"])), wrap.Same<array<@string>, ᴀ2>(array<@string>(["k", "l"]), array<@string>(["k", "m"])));
    fmt.Println("foreign non-array:", wrap.Same((@string)"str", (@string)"str"), wrap.Same<nint>(1, 2));
```
(The cast on `"str"` makes C# infer `@string`, not `string`, as the type argument.)

**Why.** The need starts at a **sink** — a function that builds a descriptor from a type argument
alone. The hand-owned sink is `abi.TypeFor<T, Tᴀ>()` (`internal/abi/type_impl.cs`), which answers the
descriptor a live `[N]E` value answers: the same box for equal dims, whichever assembly declared the
phantom, so `unique.Make` keys one map per array type. The need propagates backwards through every
generic whose type parameter reaches a sink, inside the package and across packages through the
records. Identity is the property: two equal `[2]string` values from two assemblies must reach one
handle. A pointer to an array, a struct holding an array and a DEFINED array type need no companion —
their own C# types carry the length (`pair` above is `partial struct pair /*[2]@string*/`).

**Limits.** Scope is `abi.TypeFor` and its consumers (`unique.Make`); `reflect.TypeFor` is not a sink
yet. An exported function whose body the converter does not emit (a hand-owned or manually converted
function) never gets an overload, and a function value of an exported generic with no unnamed array
argument binds the arity-1 method. A `-tests` conversion takes production's records for production's
exported functions, so a test file cannot change which production functions are overloaded. Dims for a
non-array type argument panic by name (`abi.TypeFor: array dims [2] for …, which is not an array`).

<!-- Design: docs/phase4/DESIGN-array-type-argument-length.md rev 2 (approved by P3, rulings by COORD:
overload over a zero-value shape; scope abi.TypeFor + unique.Make; arity-2 method tier 2,
EditorBrowsable(Never), in the ApiCompat baseline; the abi overload tier 3). Cures unique's
TestMakeAllocs half 2 (the zero-size handle). -->

Guarded by: `UnnamedArrayTypeArgDescriptor` (direct, method value, local forwarder, foreign
`Wrap`/`Same`, pointer, struct and defined-array controls, output-compared against `go run`);
`GolibTests.AbiArrayDimsCompanionTests` (descriptor identity against a live value, a different length
is a different box, equal dims from two phantoms reach one box, `ᴀnone` moves nothing, the non-array
refusal, `unique.Make` keyed on the value); the converter unit tests
`TestArrayDimsOverloadForAnExportedSinkReachingGeneric`, `TestArrayDimsOverloadNeedsTheRecord` and
`TestArrayDimsOverloadForwarderLine`.

## A zero value an array type argument would leave short panics by name, or is warned at conversion

The array-dims companion reaches only an unexported generic FUNCTION. A method of a generic type takes
no companion (its type parameters are the receiver's, and a method's arity is what interfaces and
method values bind), and the companion sizes a bare `T`, not a struct that holds one. Where such a zero
value is built, the converter emits golib's `builtin.GoZero<T>()` (`@new<T>()` for `new(T)`), the same
line it emits for any type parameter's zero. Both are the plain zero for every type argument but
`array<E>`, where they panic by name, since a length-0 array would be a wrong value no later code can
tell from a right one. The test folds away for every other type argument, and a type parameter whose constraint
admits no unnamed array (one with a method, or a union with no array term, such as a numeric constraint) is not tested
at all: a struct holding it and a map read of it keep the plain form. A struct that holds type
parameters by value reads `builtin.GoZero<S, T1, …>()` (`@new<S, T1, …>()`), which passes the held
parameters after its own type, at most three, and tests each the same way.

Go:
```go
func (t *Table[K, T]) Zero() T {
	var z T
	return z
}

func (t *Table[K, T]) Get(k K) (T, bool) {
	v, ok := t.m[k]
	return v, ok
}

func (t *Table[K, T]) GetCell(k K) (T, bool) { // cells map[K]Cell[T]; type Cell[T any] struct{ V T }
	c, ok := t.cells[k]
	return c.V, ok
}

func (t *Table[K, T]) New() *T {
	return new(T)
}

func (t *Table[K, T]) Store(v T) *T {
	p := new(T)
	*p = v
	return p
}

func (t *Table[K, T]) AddrZero() T {
	var z T
	p := &z
	return *p
}

func (t *Table[K, T]) Has(k K) bool {
	_, ok := t.m[k]
	return ok
}
```
C# emitted today:
<!-- source: src/tests/Behavioral/ArrayTypeArgZeroRefusals/main.cs.target:32-88 -->
```csharp
public static T Zero<K, T>(this ref Table<K, T> t) {
    T z = builtin.GoZero<T>();
    return z;
}
…
public static (T, bool) Get<K, T>(this ref Table<K, T> t, K k) {
    var (v, ok) = t.m[k, builtin.GoZero<T>, ꟷ].ΔCopy();
    return (v, ok);
}
…
public static (T, bool) GetCell<K, T>(this ref Table<K, T> t, K k) {
    var (c, ok) = t.cells[k, builtin.GoZero<Cell<T>, T>, ꟷ];
    return (c.V.ΔCopy(), ok);
}
…
public static ж<T> New<K, T>(this ref Table<K, T> t) {
    return @new<T>();
}

public static ж<T> Store<K, T>(this ref Table<K, T> t, T v) {
    v = v.ΔCopy();

    var p = Ꮡ(v.ΔCopy());
    return p;
}

public static T AddrZero<K, T>(this ref Table<K, T> t) {
    ref var z = ref heap(builtin.GoZero<T>(), out var Ꮡz);
    var p = Ꮡz;
    return p.ValueSlot.ΔCopy();
}
…
public static bool Has<K, T>(this ref Table<K, T> t, K k) {
    var (_, ok) = t.m[k, ꟷ];
    return ok;
}
```
An address-taken zero (`var z T; p := &z`, or a named result a closure addresses) boxes the same zero:
`heap(builtin.GoZero<T>(), out var Ꮡz)`, or `heap(GoArrayZero.Of<T, TDims>(), …)` where a companion
sizes it.

In an unexported generic FUNCTION the companion sizes these zeros instead, and nothing is tested: `var z T`,
`new(T)`, a map read of `T`, and a result named in the signature (a blank `_` included), which Go declares at its zero before the body runs
whether or not the body assigns it, each give the function the companion and read `GoArrayZero.Of<T, Tᴀ>()`. So does
an element built at its zero, which the companion reaches through the element factory: of `make([]T, n)`
(`new slice<T>(n, () => GoArrayZero.Of<T, Tᴀ>())`), of an array of `T` at any depth, and of a literal that leaves one out:
<!-- source: src/tests/Behavioral/GenericArrayTypeArgZero/main.cs.target:32-38 -->
```csharp
internal static T /*r*/ named<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T r = GoArrayZero.Of<T, Tᴀ>();

    return r;
}
```
<!-- 2026-12-01, P6, P3 123531Z item 2 (COORD 132432Z): a named result was not a zero sink, so
     `func named[T any]() (r T)` took no companion and its zero refused where Go prints [0 0]. zeroSinkTypeParams
     (src/go2cs/arrayDimsCompanion.go) now marks named results, a function literal's included.
     P3 150533Z items 1 and 3 (COORD 162252Z): a blank named result marked the companion but the naked return emitted
     `default` for it; visitReturnStmt.go now emits zeroValueInitializer for a blank result. Corpus member:
     errors.asType, whose blank `_ E` returns builtin.GoZero<E>() as AsType's `var zero E` already did. -->

A `new(T)` whose zero the next statement overwrites, `p := new(T); *p = v` as in `Store`, builds no zero at all: the
pair becomes one box built from a copy of the stored value, `var p = Ꮡ(v.ΔCopy());`, so it runs for an array type argument as in
Go. The pairing needs the store on the very next statement of the same block, a stored value of type `T` that does not
read `p`, and a `T` whose zero would be tested; any other shape keeps `@new<T>()` and its separate store.

The map read passes `builtin.GoZero` as its miss factory, called only on a miss, because the map's own
miss zero must not panic: golib's map, channel and type-assertion zeros read an internal unchecked form.
The map asks that factory last. For an array element it first takes the length it knows, from the entry it holds or from
the record the site that made it left (`GoReflect.MapElemArrayDims`), so a cache's `Get` misses with a whole zero once
the cache holds an entry; only an empty map that generic code made refuses.
A comma-ok read whose value a miss never shows keeps the plain read: a blank value, as in `Has`; `if v, ok := m[k]; ok { … }`
or `ok && …` with no `else` that reads `v`; and `if v, ok := m[k]; !ok || … { … }` whose body does not read `v`, the
form `maps.Equal` and `maps.EqualFunc` use (every later operand of such a chain runs only on a hit).

**A struct that holds an array is built.** The panic and the warning are for a type argument that is itself an
unnamed array. A struct such as `type S struct{ id [3]int; n int }` knows its array's length: its constructor builds it,
and only `default` skips that. The converter writes the constructor where it sees the struct (`make([]S, n)` is
`new slice<S>(n, () => new())`). In `func zeros[T any](n int) []T { return make([]T, n) }` it sees only `T`, so golib
asks, once per closed `T`, whether the struct's own zero differs from `default`, and builds each element where it does:
the elements of `make([]T, n)` with its spare capacity, of `[2]T`, and those a literal leaves out. A generic struct's
`T` field is read the same way by the constructors go2cs-gen writes, so `var b Box[S]`, `Box[S]{}`, `new(Box[S])` and a
miss of `map[K]Box[S]` hold a whole `S`. For every other type argument the test is a constant that the JIT removes.

**A constraint that states the array type states its length.** With `[T ~[4]byte]` or `[T [4]byte]`, every zero above is golib's
`ArrayZero` of that length, which leaves a defined array type its own, and none is refused or short:

<!-- source: src/tests/Behavioral/TypeParamArrayConstraint/methods.cs.target:63-65 -->
```csharp
internal static ж<T> New<T>(this ref store<T> c)
    where T : /* four */ IArray<byte>, new()
{ return Ꮡ(builtin.ArrayZero<T, byte>(4)); }
```

A package-level struct's field starts from it, and go2cs-gen's constructors leave that value standing where a literal omits the field:

<!-- source: src/tests/Behavioral/TypeParamArrayConstraint/tilde.cs.target:29-34 -->
```csharp
partial struct cell<T>
    where T : /* Quad */ IArray<byte>, new()
{
    internal nint n;
    internal T v = builtin.ArrayZero<T, byte>(4);
}
```

A struct type written inside a function, or unnamed, has no such initializer, since one C# struct can serve functions with
different constraints: its zero names the fields where it is made, `new local_loc<T>(v: ...)`. A closed channel and an assertion to
`T` take the length as they do for a written `[4]byte`: `new channel<T>(0, ChanCargo.Of(null, new nint[] { 4 }))`, `x._<T>(ᐧ, 4)`.
A struct that also holds a parameter with no such constraint (`pair[A, B]` with `B any`) keeps the test for that one.
(`arrayCoreZero`, `arrayTypeArgZero.go`; behavioral test `TypeParamArrayConstraint`.)

**A concrete instantiation is warned.** Outside generic code (`var c Cell[[2]int]`) no type parameter is
left to test when the program runs, so the converter reports warning `GO2CS2019` at each instantiation
site of a generic struct that holds its type parameter by value with an unnamed array type argument.
A named array type argument converts to a struct that knows its own length and is not warned; neither is
a pointer or slice type argument, nor a struct that holds the parameter only through a pointer, nor a parameter whose
constraint states the array type.

**Limits.** All of these are for a type argument that is itself an unnamed array. A zero that Go builds and never shows refuses too: a `var zero T` returned only on one branch (a stack's
`Pop`, whose other branch returns an element) refuses on every call. A named result that the first statement overwrites
unread, in a function with no `defer`, builds none (`V v = default!;`), so a cache's `v, ok = c.m[k]; return` runs. Refusing where the zero is read instead was measured and declined: it puts a test on every length
read of every array. A channel that generic code made (`make(chan T)`) takes the length from the
first value sent to it, and a receive once it is closed refuses only if there was none. Not covered: a failed type
assertion to the type parameter in a method or an exported function, a composite literal
that leaves a type-parameter field out, and the elements of `make([]T, n)` and of an array of `T` (`var a [2]T`), in a
method or an exported function of an importable package (a slice or array whose elements are all assigned before they are read is right); and a generic struct holding both its type
parameter and an array field of its own (it is built through its constructor before the zero check is
reached). A `[0]E` type argument panics too, where Go's empty array is right: `[0]E` and `[2]E` are one
C# type argument, `array<E>`, so no zero site can tell them apart. A copy of a concrete instantiation holding an
array does not build (`ΔClone` is not defined on the generic struct). See
[Known issues](../KnownIssues.md#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array).

<!-- 2026-12-01, P6, COORD ruling 033453Z (the hunt's g27 family): refuse at the zero site rather than at the call
     site, since the panic then fires only where the wrong value would be built, calls through interfaces
     included. DESIGN-array-type-argument-length.md 3.3 said methods are refused; before this the code did
     neither. Code: src/go2cs/arrayTypeArgZero.go; golib builtin.GoZero and @new in src/core/golib/builtin.cs.
     COORD 074642Z: the refusal moved inside builtin.GoZero<T>() and @new<T>() so the emitted line reads as it always
     did; it was GoArrayZero.Unsized<T>() before. golib's own callers take GoZeroUnchecked<T>().
     The new-then-store pairing (collectUnsizedNewStores) followed: with the refusal inside @new, unique's newEntryNode
     (`k := new(T); *k = key`) refused for an array key (GolibTests UniqueMakeWithDimsKeysOnTheValue); a census of Go's
     tree found two type-parameter members, that one and a bcache test.
     COORD 132432Z on P3 123531Z item 1: a read-site refusal was built and declined for its cost on sized arrays; the
     numbers are in KnownIssues.md beside the entry, the cut on claude/p6-g27-read-refusal-cut. -->

Guarded by: `ArrayTypeArgZeroRefusals` (a method's `var` zero, map miss, struct-of-T map miss, named
result, blank named result, `new(T)`, address-taken `var` zero, named result a deferred closure addresses, and a struct zero
each panic by name, and so does a non-empty stack's pop, whose zero Go never shows (pinned as a limit); a cache hit
runs, and so do a closed channel something was sent to and one made with a length;
a `new(T)` the next statement overwrites runs; an unexported generic function's address-taken `var` zero is sized by its companion;
a hit, a blank miss, an ok-guarded miss, slice and int arguments run; the element length of a method's `make([]T, n)` and
`[2]T` is pinned at 0 as a limit, and so are `iter.Pull` and `iter.Pull2` over an array element, which refuse;
`maps.Equal` over array values runs; exit and stdout compared against an expected output); the converter unit test
`TestArrayTypeArgZero` (the emitted forms, the two exempt reads, exactly two `GO2CS2019` warnings at the
two unnamed-array sites) and `TestUnsizedNewStore` (the paired box, and the shapes that keep `@new<T>()`);
`GolibTests.GoZeroArrayRefusalTests` (every overload, array and non-array, and the unchecked
zero golib's map reads); `ZeroValueNeedyStructPaths` (every zero above with a struct that holds an array, also under a constraint that no array meets,
where the zero of a struct over the parameter is `golib.GoTypeArgZero.Of<cell<T>>()`, output-compared
against `go run`), `GolibTests.GoTypeArgZeroTests` and `GenTests.GoZeroConstructionHookTests`; `GenericArrayTypeArgZero` (an unexported generic function's named result, read unassigned and
assigned, and its blank named result, sized by its companion; every element form above, over plain, nested and
struct-holding arrays with ordinary types beside them; non-generic blank results of an array and of a struct
holding one; `maps.Equal` over array values on a miss and a hit; output-compared against `go run`).


## A blank type parameter is named `_ΔtN`

Go lets a type parameter be the blank identifier wherever one is declared: on a generic function, on a generic type,
and on a method's receiver, which need not name the receiver type's arguments. C# has no blank type parameter. Emitted
as `_`, the name collides with a blank value parameter beside it, repeats in an all-blank list, and turns every
`_ = x` discard in the body into an assignment to a type. Each blank type parameter is therefore renamed `_ΔtN`,
`N` being its position in its own list. A blank type parameter is never referenced, so the name only has to be
distinct:

```go
func (b Box[_]) Kind(_ int) string { return "box" }
func (p Pair[_, V]) Value() V      { return p.v }
func pair[_, _ any]() string       { return "pair" }
type Tag[_ any] struct{ name string }
```

<!-- illustration: four lines gathered from two rows, the BlankReceiverTypeParam and BlankTypeParam emissions -->
```csharp
public static @string Kind<_Δt0>(this Box<_Δt0> b, nint _) { return "box"; }
public static V Value<_Δt0, V>(this Pair<_Δt0, V> p) { return p.v.ΔCopy(); }
internal static @string pair<_Δt0, _Δt1>() { return "pair"; }
partial struct Tag<_Δt0> {
```

The rename happens where the file is parsed, before go/types runs (`nameBlankTypeParams`, in the loader's
`ParseFile` hook beside the address-of unparenthesizing), so every later pass sees an ordinary named type
parameter. The name cannot collide with a Go identifier: one spelled `_ΔtN` is refused (GO2CS2015, the
`deltaBlankTypeParamPattern` shape), and the identifiers the rename itself wrote are exempt from that refusal.
(Guarded by `BlankReceiverTypeParam`: `Box[_]` with a blank value parameter, a pointer receiver whose body
discards, `Pair[_, _]` and `Pair[_, V]`; and `BlankTypeParam`: a generic function with a blank and a named type
parameter, an all-blank list, a generic struct and a generic func type; both output-compared against `go run`.
Converter unit tests `TestBlankTypeParamsAreNamedWhereTheFileIsParsed` and
`TestBlankTypeParamNamesAreRefusedOnlyInSource`.)

## A type parameter named like a predeclared identifier or a C# keyword takes the Δ prefix

Go lets a type parameter take a predeclared name. Inside its declaration `string` is then the type parameter, and
everywhere else it is the Go string. A type name is emitted from its text, so the two could not be told apart; the type
parameter takes the prefix of any other rename:

```go
func tp2[int any](v int) int { return v }
```

<!-- source: src/tests/Behavioral/PredeclaredNameShadows/typeparams.cs.target:14-18 -->
```csharp
internal static Δint tp2<Δint>(Δint v) {
    v = v.ΔCopy();

    return v;
}
```

A type parameter named like a C# keyword (`func conv[in, out any]`), like a word C# reserves where a type stands (`record`,
`union`), or like a name golib has taken (`slice`) is renamed the same way, `conv<Δin, Δout>`. The `@` that a variable named `in`
takes is no remedy here: go2cs-gen spells a type's parameters from symbols, which don't have it. A field, a function or a
variable of that name keeps its own spelling. (Guarded by `TypeParamKeywordNames`, which has another package's generics too.)

A variable, constant or type switch guard named `nil` inside a function is renamed `Δnil` in the same pass: golib's
`nil` is a member that C# finds by its simple name, so a local of that name would hide it for the whole block, a use above the
declaration included. The rename happens where the file is parsed, beside the one above (`namePredeclaredShadows`), and
follows the parser's own scopes, so a field, a method or a use outside the declaration keeps its name. (Guarded by
`PredeclaredNameShadows`, output-compared against `go run`, and `TestPredeclaredShadowsAreRenamedWithTheirUses`.)

The key of a struct literal names a field, so it keeps its name beside a variable named `nil`. The pass runs before the
types are known, so it reads a literal's type from the syntax: written out, a name the package declares, or, for an element
whose type is left out, the element type of the literal around it. Where the literal around it has a generic type that the
package declares, the type arguments stand for that type's parameters: over `type keyedMap[K comparable, V any] map[K]V`,
the values of `keyedMap[string, keyed]` are read as `keyed`. A key of a map whose key type is not a struct stays the
variable: `keyedMap[int, string]{nil: "x"}` in the same function is emitted with `{[Δnil] = "x"}`.

```go
func genericKeys(nil int) string {
	…
	byName := keyedMap[string, keyed]{"k": {nil: nil + 2}}
	…
}
```

<!-- source: src/tests/Behavioral/PredeclaredNameShadows/nils.cs.target:88-100 -->
```csharp
internal static @string genericKeys(nint Δnil) {
    …
    var byName = new keyedMap<@string, keyed>(new map<@string, keyed>{["k"] = new(nil: Δnil + 2)});
    …
}
```

A generic slice or map type that another package declares is not read, and an element there with its type left out
does not build: see
[Known issues](../KnownIssues.md#a-field-named-nil-in-a-literal-with-its-type-left-out-inside-a-generic-slice-or-map-does-not-build).
(Guarded by `PredeclaredNameShadows`'s `genericKeys` and the same unit test.)
<!-- 2026-12-25 (P3, J301, COORD 20261225T173023Z): at 094c687c2f the element of `list[rec]{ {nil: nil} }` was written
     `new(Δnil: Δnil)` (CS1739), which 1.26.11.1 had right. -->

---

[← Maps and Channels](maps-and-channels.md) · [Index](README.md) · [Type Aliasing →](type-aliasing.md)
