# Nil and Zero Values
<!-- {% raw %} — Jekyll/Liquid guard: this page contains Go composite-literal and template syntax ({{ … }}) that Liquid would otherwise parse; the HTML comment hides the tag on GitHub. -->

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#nil-and-zero-values)
In Go, `nil` is the equivalent of C# `null`. Where possible, converted code uses the golib [`NilType`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/NilType.cs) with a default instance called `nil` (defined in [`go.builtin`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/builtin.cs)). `NilType` provides comparison operators so `x == nil` / `x != nil` work across the runtime types (slices, maps, channels, pointers, interfaces), each of which defines what "nil" means for it (e.g. a `map<K,V>` whose backing dictionary is null is the nil map: reads return the zero value, `len` is 0, ranging yields nothing, and a write panics — matching Go).

The same null-safe-zero-value principle applies to value types whose backing store is a reference. A zero-value `string` converts to `@string s = default`, which runs no constructor, so the backing `byte[]` is null. Rather than [NRE](../Glossary.md#nre) on the first read, `@string` treats a null backing as Go's empty string `""` for every read — length 0, no bytes to index/range, `== ""` is true, prints empty, and concatenation yields the other operand (`var s string; s += "x"` → `"x"`). Constructors still allocate, so only the `default(@string)` zero value relies on this. (Guarded by the `StringZeroValueConcat` behavioral test.)

## `nil` compared with an interface or a func reads `nil`; a typeless zero value reads `default`

In a `==` or `!=` comparison, an untyped `nil` whose other operand is an interface (`error` and `any` included)
or a func renders golib's `nil`, the way Go writes it: `err != nil`, `nil == h`. It binds `NilType`'s
`operator ==(object?, NilType)`, which is `obj is null`, so it is the same reference test the converter made
before. An interface holding a typed nil pointer is a non-null reference, so it still compares unequal to `nil`,
as in Go:

<!-- source: src/tests/Behavioral/NilCompareShapes/main.go:12-15, 50-52 -->
```go
func typedNilErr() error {
	var p *myErr
	return p
}
…
	err := typedNilErr()
	fmt.Println("typed nil pointer in error != nil:", err != nil)
	fmt.Println("nil == typed nil pointer in error:", nil == err)
```
<!-- source: src/tests/Behavioral/NilCompareShapes/main.cs.target:13-16, 53-55 -->
```csharp
internal static error typedNilErr() {
    ж<myErr> p = default;
    return new myErrжerror(p);
}
…
    var err = typedNilErr();
    fmt.Println("typed nil pointer in error != nil:", err != nil);
    fmt.Println("nil == typed nil pointer in error:", nil == err);
```

Both lines print as Go does: `true`, then `false`.

A type parameter keeps its own path whatever its constraint: C# binds no user-defined operator on a type
parameter (CS8761), so a map- or slice-core type parameter reads `IsNil` and an erased pointer core is a pointer.
Pointers already rendered `nil`. A slice, map or channel compared with `nil` reads `nil` too (next section).

Every other typeless zero value (a declaration's zero, a `return` of zero results, a nil argument) renders
`default`, with no `!`: converted projects build with `<Nullable>annotations</Nullable>`, so the
null-forgiving operator says nothing there. `default(T)!` stays where the type must be named.

<!-- parity seat #20 (N1 stage 1 + D1), 2026-10-28: converter convBinaryExpr.go (nilComparandRendersNil) and the
     14 D1 literals; guards NilCompareShapes (behavioral, Output compared with Go) and
     TestNilCompareRendersNilForInterfaceAndFuncOperands. -->

## A func literal compared with nil takes parentheses

<!-- source: src/tests/Behavioral/FuncLiteralOperand/main.go:16, 18 -->
```go
	a := func() int { return 1 } == nil
…
	var b bool = func(x int) int { return x } != nil
```
<!-- source: src/tests/Behavioral/FuncLiteralOperand/main.cs.target:17, 19 -->
```csharp
    var a = ([GoFunc("main.func1")] nint () => 1) == nil;
…
    bool b = ([GoFunc("main.func2")] nint (nint x) => x) != nil;
```

A C# lambda's body runs to the end of the expression, so `() => 1 == nil` is a function that returns a bool: `a`
printed as a func value where Go prints `false`, and a literal with several statements did not parse. The literal
states its result type because an operand has no delegate type to take it from.

Guarded by: `FuncLiteralOperand` (behavioral, Output compared with Go).

## A nil converted to a func-type literal is that delegate's typed nil

`(func(int) int)(nil)` renders `(Func<nint, nint>)(default)`, a cast of `default` to the delegate. It renders the
same way inside a generic body, where the func's parameter is a type parameter, and in the unparenthesized
spelling the compiler accepts and gofmt rewrites:

<!-- source: src/tests/Behavioral/FuncTypeNilConversion/FuncTypeNilConversion.go:86, 125-126 -->
```go
	d1 := func(int) int(nil)
…
func genericNil[T any]() func(T) T {
	f := (func(T) T)(nil)
```
<!-- source: src/tests/Behavioral/FuncTypeNilConversion/FuncTypeNilConversion.cs.target:46, 85-86 -->
```csharp
    var d1 = (Func<nint, nint>)(default);
…
internal static Func<T, T> genericNil<T>() {
    var f = (Func<T, T>)(default);
```

A func-type literal is not a callee `isTypeConversion` classifies, so the conversion would otherwise take the
call path. That path reads the target's parameters as the call's: it cast the nil to a type-parameter parameter,
`(Func<T, T>)((T)(default))` (CS0030). The unparenthesized spelling put the type bare in front of the argument
list, `Func<nint, nint>(default)`, which invokes a type (CS1955). A non-nil operand through the unparenthesized
spelling, `func(int) int(f)`, takes the parenthesized spelling's cast too. Where the conversion is called on the spot,
the cast is grouped, because a C# cast binds looser than an argument list:

<!-- source: src/tests/Behavioral/FuncTypeNilConversion/FuncTypeNilConversion.go:151 -->
```go
	fmt.Println("E1 called where converted:", (func(int) int)(double)(3), func(int) int(double)(4))
```
<!-- source: src/tests/Behavioral/FuncTypeNilConversion/FuncTypeNilConversion.cs.target:119 -->
```csharp
    fmt.Println("E1 called where converted:", ((Func<nint, nint>)(@double))(3), ((Func<nint, nint>)(@double))(4));
```

Guarded by: `FuncTypeNilConversion` (behavioral, Output compared with Go; its A arms cover the variadic targets).

<!-- C1, 2026-12-18: converter convCallExpr.go (funcTypeNilConversion, and the parenthesized func-type callee);
     guard FuncTypeNilConversion's D arms (behavioral, Output compared with Go). reflect and internal/poll, the
     two converted packages holding the shape, convert byte-identically. -->

## A slice, map or channel compared with `nil` reads `nil` too

An untyped `nil` compared with a slice, a map or a channel (named or not, directional or not, on either side)
renders golib's `nil` the same way: `s == nil`, `nil != m`. It binds the type's own `operator ==(T, NilType)`;
for a named slice, map or channel, go2cs-gen emits that operator on the wrapper struct. That is the overload
`x == default` already resolved to, because `NilType` converts implicitly to the type and C# prefers the more
specific conversion, so only the spelling changed. Only the nil value compares equal: a slice with a null
backing array, a map with no backing store, a channel with no core. An empty slice that was made, or a
zero-length slice over real storage, is not nil, as in Go:

<!-- source: src/tests/Behavioral/NilCompareShapes/collections.go:33-34, 37-38 -->
```go
	var s []int
	fmt.Println("nil slice:", s == nil, nil == s, s != nil)
…
	fmt.Println("make([]int, 0):", make([]int, 0) == nil, nil != make([]int, 0, 8))
	fmt.Println("empty literal:", []int{} == nil)
```
<!-- source: src/tests/Behavioral/NilCompareShapes/collections.cs.target:34-35, 38-39 -->
```csharp
    ref var s = ref heap<slice<nint>>(out var Ꮡs);
    fmt.Println("nil slice:", s == nil, nil == s, s != nil);
…
    fmt.Println("make([]int, 0):", new slice<nint>(0) == nil, nil != new slice<nint>(0, 8));
    fmt.Println("empty literal:", slice<nint>([]) == nil);
```

The lines print `true true false`, `false true` and `false`, as Go does. GolibTests `NilHeaderEqualityTests`
checks the operator against Go's answer for every way such a value is made, including a native-backed slice,
`unsafe.Slice` and a slice header reinterpreted through `unsafe.Pointer`. That proof found one disagreement with
Go, now fixed in golib: `unsafe.Slice(nil, 0)` built an empty non-nil slice where Go returns the nil slice.

A slice- or map-core type parameter still reads `IsNil` (CS8761, as above).

<!-- parity seat #24 (N1 stage 2), 2026-10-28: converter convBinaryExpr.go (nilComparandRendersNil gains slice, map
     and chan); golib unsafe.Slice(nil, 0) returns the nil slice (src/core/unsafe/unsafe.cs); guards
     NilCompareShapes/collections.go (behavioral, Output compared with Go),
     TestNilCompareRendersNilForSliceMapAndChanOperands and GolibTests NilHeaderEqualityTests. -->

## A NARROW-UNSIGNED target folds a constant only when nothing else can make it compile

`uint32(1<<32 - 1)`, `*_C_pw_uidp(&sp) = 1<<32 - 2`. Go evaluates an untyped constant expression
at arbitrary precision and requires only the RESULT to fit the target; C# evaluates the operands
themselves, and an operand past `uint32` forces the literal path to emit a bare `long` — which has
no implicit conversion to `uint`/`ushort`/`byte`, so the assignment fails **CS0266** even though
the value fits exactly. The fix folds the whole expression and casts the result:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
//  Go:   *_C_pw_uidp(&sp) = 1<<32 - 2          (_C_uid_t = uint32)
_C_pw_uidp(Ꮡsp).Value = unchecked((uint32)(4294967294UL));
```

**The FIVE conditions, and why each exists.** This arm is deliberately the narrowest in the fold
family, because every widening of it damaged readable emission somewhere else in the corpus. It
applies only when ALL of:

1. **the target is unsigned and narrower than `uint64`** — the wider arms already handle their own;
2. **the target is a plain basic type or an ALIAS to one**, never a NAMED type — `basic` at that
   point is the UNDERLYING type, so `io/fs.FileMode` (a named `uint32`) arrives looking plain, and
   folding it erased the type on every mode expression in the corpus
   (`(fs.FileMode)(ModeDevice | ModeCharDevice)` → a bare `unchecked((uint32)(69206016UL))`). A
   named target keeps the arm below, which carries its type in the fold; an alias has no distinct
   C# type to lose;
3. **no NAMED CONSTANT is referenced** — those render through their `Untyped*` wrappers, which is
   how every wider arm preserves them, and folding replaced `math/bits`' `x>>1 & (m0 & m)` with
   `unchecked((uint32)(1431655765UL))`: arithmetic no reader can trace back to `m0`;
4. **an UNTYPED subexpression exceeds `uint32`** — a typed conversion carries its own width and
   emits correctly unaided, so `runtime`'s `^uint32(0)/8 + 1` never needed the fold, and counting
   it flattened the entire `class_to_divmagic` table into 68 casts;
5. **the threshold is `uint32`, not the target's own width** — `(1<<16) - 1` exceeds a `uint16` but
   the emission already carries an explicit `(ushort)` cast and compiles (measured), so
   `regexp/syntax`'s `Range16` keeps its source form; only a bare `long` has nothing to rescue it.

**How the conditions were found — the method, not just the result.** Each was exposed by a
three-target corpus regeneration, never by the two packages the fix was aimed at. Each condition
removed sites the fold had no business touching, until only the expressions that cannot compile
otherwise were left.
The lesson generalizes past this arm: *a converter change is measured against the corpus, not
against the file that motivated it* — a fold that looks obviously correct at its motivating site
can rewrite hundreds of unrelated ones, and only a full regeneration shows it.

Guarded by the `ConstSubexprOverflow` behavioral test, which already covered the construct
(`u32 := []uint32{1<<32 - 1}`); its golden re-baselined to the folded form with the Output phase
passing unchanged — the value never moved, only the spelling.

## The THREE deref accessors of `ж<T>` — when each is needed, and how the converter picks

Establishing a local `ref` over a heap box (`ref var p = ref Ꮡp.<accessor>`) looks like one
operation but encodes different answers to one question: **is this access the Go DEREFERENCE, and
what does Go say happens on nil at exactly this point?** Consolidated here because the members
landed across separate arcs (their individual sections, linked below, carry the full derivations);
this is the map.

| Accessor | On nil | The Go semantics it encodes | How the converter KNOWS |
|:--|:--|:--|:--|
| `.Value` | **panics immediately** (Go's message, even on bind) | this access IS the deref, and Go panics here — the ordinary pointer USE site (`*p`, `~Ꮡp`, a read through the box) | the DEFAULT everywhere except a pointer's ENTRY alias; no special case applies |
| `.ValueSlot` | the POINTER only — a nil pointer panics here, a nil it points to is the value read (guard: row `NilPointerToReference`) | a read of the HELD value, never a deref: when the pointee is itself reference-like, `*p` legally yields nil (`*(&err)` of a nil `error` panics in neither language), so `.Value`'s null check would fire SPURIOUSLY on a legally-held null. Identical to `.Value`'s slot in every non-throwing case. Also where nil is structurally impossible (a freshly `make`-allocated box, `heap(out …)`) and in the reflection bridge's field paths. | by the POINTEE'S TYPE or by CONSTRUCTION — a box-of-pointer LOCAL, a named-result box, the bridge's field walk. NOT at a pointer's entry alias (see below) |
| `.DerefOrNull()` | **defers** — binds `Unsafe.NullRef<T>`, faults with Go's panic on first USE | Go defers the panic to the body's own deref point: passing a nil `*T` to a function, or calling a method through one, is legal; the body RUNS, a side effect before the deref must happen, and the panic lands where Go's would — after it, or never (delegated `checkValid`-style guards). | STRUCTURALLY — EVERY direct-ж pointer ENTRY alias, RECEIVER and PARAMETER alike, unconditionally (no analysis, because the accessor is faithful whether or not the body guards), plus the pointer-reassignment re-alias and go2cs-gen's `ReceiverMethodTemplate` bridge; see *A nil RECEIVER is nil-deferring, not nil-safe* and *A pointer PARAMETER is nil-deferring for exactly the reason a receiver is* |

Why three and not one: the ENTRY alias and the USE site are different questions, and `.Value`
answers the second. `.ValueSlot` is different in KIND rather than in timing — it marks accesses
that were never dereferences in Go's semantics at all, which no nil-policy accessor can express —
but it is not selected at an entry alias, where nothing can know whether the body will dereference
and the nil-policy question is the only one being asked.

**A fourth accessor, `.DerefOrNil()` — a nil-SAFE accessor handing back a shared
`default(T)` slot — was retired, which is what collapsed the set to three.**
<!-- retired 2026-08-02 --> It was admitted
by a body ANALYSIS: a pointer param the body nil-compares, one passed the untyped `nil` at a
same-package call site, or one whose first mentioning statement re-points it without dereferencing
(`l = l.get()` normalization). Wherever that analysis was RIGHT the silent zero was unobservable;
wherever it was wrong — and it could never be complete, because a body's guard may be DELEGATED to
a callee it merely hands the pointer to — a deref Go says must panic instead read a silent zero.
Unifying every pointer entry alias on `.DerefOrNull()` made the analysis unnecessary in the first
place, so the accessor, the three analyses that fed it (`collectNilSafePtrParams`,
`reassignedBeforeDerefParamName`, and the package-wide nil-argument pre-pass) and their vestigial
receiver arms were deleted together. The golib method survives with
its own unit coverage, but converted code no longer emits it.

## Canonical typed-nil pointer boxing
Go's typed nil is a real value: `any((*T)(nil))` is a **non-nil** interface carrying dynamic type
`*T`, `%T` prints `*T`, and the pervasive descriptor idiom `reflect.TypeOf((*T)(nil)).Elem()`
resolves the pointee type. A bare C# `null` erases all of that, so a nil→pointer **conversion**
renders in pointer context and yields the type's **canonical typed nil instance** — one shared,
write-protected instance per pointer type (`ж<T>.NilBox`; a generated named-pointer wrapper's
`NilInstance`), which the `NilType` implicit conversion returns:

```go
var errorType = reflectlite.TypeOf((*error)(nil)).Elem()
var x any = (*int)(nil)   // x != nil; %T prints *int
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
internal static reflectliteꓸType errorType = reflectlite.TypeOf((ж<error>)nil).Elem();
any x = ((ж<nint>)nil);
```

Supporting semantics, all structural (`m_isNull` — never the value-peeking `IsNull`, which remains
the dereference guard):

- **Pointer identity**: a null reference and a nil box are the same Go nil pointer and compare
  equal; a heap box *holding* a nil value (`ж<ж<T>>` captured local) is a **non-nil pointer holding
  nil** — two such distinct addresses are unequal and neither equals nil (`&p1 != &p2` though
  `p1 == p2 == nil`), including when both slots share the canonical singleton.
- **Interface adapters** null-coalesce their receiver box to the canonical instance, so an
  interface holding a nil `*T` keeps its dynamic type, typed nils compare correctly across the
  `any`/interface boundary (`(*A)(nil)`-error ≠ `(*B)(nil)`-error), and `case *T:` matches with a
  nil pointee.
- The non-generic `INilPointer` surface exposes the structural predicate to runtime machinery
  holding a pointer only as `object` (equality tails, the reflection bridge's `IsNil`/`Elem`).
- **Through a type argument, too.** Generic `==` (`builtin.AreEqual<T>`), a map key and an array
  element compare a pointer-typed `T` inside golib, not through ж's operator, so
  `PointerNilIdentity<T>` applies the same rule there: when the STATIC type `T` is a Go pointer (a ж
  box or a generated named-pointer wrapper), a value is nil when it is null or `IsNilPointer`. The
  test reads the type, never the value, so an interface type argument still keeps a typed nil apart
  from the nil interface. Without it, a generic `OrElse(nil, x)` (`value != *new(T)`)
  returned the nil, generic `==` answered false, and a `map[*T]V` or `map[[1]*T]V` held two nil keys
  (the `NilPtrIdentity` behavioral test).<!-- TS C49 -->

**Every consumer that asks "is this THE nil pointer" must ask the structural predicate.** The
managed-slot `atomic.Pointer<T>` (`core/sync/atomic/type.cs`) canonicalizes the nil pointer to a null
slot so a reference `CompareAndSwap` treats all nil `*T` values as equal — and its `nilCanon` helper
asked the value-peeking `IsNull`, so it collapsed a *pointer to a nil value* to nil as well. `sync.Map`
is built out of exactly that shape and lost both halves of it: `e.p.Store(&i)` with a nil `any` value
dropped the entry outright (`load()`'s `p == nil` then reported not-ok, so `Range` skipped it and
`CompareAndSwap` failed against it), and the `expunged = new(any)` sentinel — a real address holding a
nil interface — became indistinguishable from nil, so a *deleted* entry could not be told from an
*expunged* one and the whole dirty/expunge protocol degenerated. The predicate is
`ж<T>.IsNilPointer`. The same conflation applied to `atomic.Pointer[error]`, `atomic.Pointer[func()]`
and any `**T` slot (`atomic.Pointer[*T]`), all present in the corpus. (Guarded by
`AtomicPointerToNil`: `Load`/`Store`/`Swap`/`CompareAndSwap` over a pointer to a nil `any`, two
distinct `new(any)` sentinels, a pointer to a nil `*int`, and the genuinely-nil slot, output-compared
vs `go run`. Before the fix the guard panics with a nil-pointer dereference on its second line.)

`CompareAndSwap` compares Go pointers, not boxes: `&nodes[1]` written twice is one pointer and two `ж<T>` objects, and
so is a pointer converted twice. The exchange itself compares references, so when it finds another box of the same
pointer (`ж<T>`'s `==`) it is made again with the box it read. <!-- 2026-12-22, C1's probe of the converted array pointer for COORD: `p.Store(&nodes[1]); p.CompareAndSwap(&nodes[1], nil)` returned false and swapped nothing, so `for !p.CompareAndSwap(&nodes[1], x) {}` never ended. The same for `(*int)(n)`, `(*T2)(p)` and an array's converted pointer; a loop that passes the pointer it loaded was right. The CompareAndSwapPointer arms of doc_impl.cs compared pointers already. Guarded by the same row's "cas" lines and its free list. -->

`(*T)(nil)` conversion **expressions** are where the canonical instance is *minted*, and pointer
locals, parameters and fields keep plain `null` — their statically-typed world never needs the
type carried. The type is carried where it becomes observable instead: at the **boundary into
interface space** (below).

A target written as a pointer to a composite **type literal** — `(*[]byte)(nil)`,
`(*map[string]int)(nil)`, `(*struct{ r int })(nil)` — reaches the same rendering by a different
route. `isTypeConversion` resolves a star target through its `types.Object`, which a type literal
does not have, so these shapes fell through to the regular call path and emitted a bare cast of
`default!` (`(ж<slice<byte>>)(default!)`) — a **null reference**, type erased. They are claimed
as conversions, and the typed-nil interception renders the target through `convStarExpr` rather than
the resolved name, because an **anonymous** struct/interface element must be LIFTED to a named C#
type and `convStarExpr` is the site that performs that lift (the plain name path emits an
unresolvable raw `struct{…}` signature). `encoding/gob`'s `bootstrapType` table is the whole idiom
in one place, and it is a package-`init` NRE without this — every `reflect.TypeOf(…).Elem()` in it
saw a null descriptor:

```go
tBytes     = bootstrapType("bytes", (*[]byte)(nil))
tReserved7 = bootstrapType("_reserved1", (*struct{ r7 int })(nil))
```
<!-- source: src/core/encoding/gob/type.cs:272-280 -->
```csharp
internal static typeId tBytes = bootstrapType("bytes", (ж<slice<byte>>)nil);
…
    partial struct eᴛ1 /*dyn*/ {
        internal nint r7;
    }
internal static typeId tReserved7 = bootstrapType("_reserved1", (ж<eᴛ1>)nil);
```

Guarded by `TypedNilInterface` (extended with the slice/map/anonymous-struct type-literal targets),
`PointerToNilPointerIdentity`, and `NamedPointerReinterpret` (the canonical singleton keeps its
`object`-reference nil compare working). <!-- Design: docs/phase4/DESIGN-reflection-bridge.md (internal record). -->

**A nil converted to an unnamed MAP type is a cast, not an invocation.** The star form above is one
half of the type-literal problem; `map[string]int(nil)` — no pointer, the map type literal written
directly — is the other, and it did not merely erase a type, it failed to compile. The
composite-literal arm of `isTypeConversion` claims a target only when target and argument share an
underlying type, and untyped nil's underlying is *itself*, so the shape was never claimed as a
conversion and fell through to the regular CALL path. What that path emits for a call whose callee
is a type is the type followed by an argument list — `map<@string, nint>(default)` — which is
**CS1955**, "non-invocable member `map<TKey, TValue>` cannot be used like a method", and the whole
package fails. An untyped-nil operand against a map-underlying target is therefore claimed
explicitly, and the ordinary conversion renderer emits the cast:

```go
fmt.Println(reflect.TypeOf(map[string]int(nil)))
```
<!-- source: src/tests/Behavioral/UnnamedMapNilConversion/main.cs.target:12 -->
```csharp
fmt.Println(reflect.TypeOf((map<@string, nint>)default));
```

The NAMED twin `myMap(nil)` was always correct — `types.ConvertibleTo` holds for it, so the general
named path claimed it and cast — which is why only the type-LITERAL spelling ever broke. The two
sibling nil-able type literals are deliberately left on the routes they are already on, having no
defect: `[]byte(nil)` emits `slice<byte>(default)`, which is not an invocation of a type but a call
to golib's real `builtin.slice<T>(T[])` conversion helper — the same helper `[]byte("…")` is emitted
against — and yields the nil slice; and `(chan T)(nil)` already renders as a cast. Claiming either
alongside the map would rewrite corpus sites to no effect.

The spelling matters, and it is why the corpus never showed this. The BARE `map[K]V(nil)` — the
broken one — appears in **no** standard-library production source; its GOROOT sites are all in
`_test.go` files, and Go's own suites lean on it heavily (`fmt`'s
`{"%#v", map[int]byte(nil), …}` table row, one of that package's censused conversion roots;
`reflect`'s TypeOf/DeepEqual tables; `encoding/json`'s encode table; `internal/reflectlite`). The
PARENTHESIZED `(map[K]V)(nil)` reaches the conversion fork through `convParenExpr` instead and was
already emitting a cast, so its one production site — `reflect/type.go`'s
`var imap any = (map[unsafe.Pointer]unsafe.Pointer)(nil)` — compiled all along. Claiming the shape
in `isTypeConversion` routes that site through the ordinary renderer too, which changes its
parentheses (`(map<…>)(default!)` → `((map<…>)default!)`) and nothing else. So this is a
converted-test and end-user fix whose only corpus footprint is one line of re-parenthesization.
(Guarded by the `UnnamedMapNilConversion` behavioral test — four unnamed-map nil conversions
including composite and struct-keyed element types, a nilness/length/absent-key read proving the
converted nil IS nil rather than merely typed, and the named-map, named-slice, `[]byte`, `chan` and
`*int` controls, output-compared vs Go.)

## A HAND-OWN's pointer parameter sees `NilBox`, never `null` — and the doctrine alone did not hold it

The rule above — *"every consumer that asks 'is this THE nil pointer' must ask the structural
predicate"* — was written, correct, and violated at every such site on one platform before anything
measured it. That is worth recording, because the reason is a gap between two true sentences in this
same section rather than an author ignoring either of them.

Sentence one: `(*T)(nil)` conversion expressions **mint** the canonical instance, and "pointer locals,
parameters and fields keep plain `null`". Sentence two: `nil` reaches a `ж<T>` through
`implicit operator ж<T>(NilType) => NilBox`. Both hold. What follows from them together is the part
neither states: **a hand-own's `ж<T>` PARAMETER is on the receiving end of a caller's `nil`, so it
sees `NilBox` — a real `StandardBox<T>` whose `.Value` throws — and `Ꮡx is null` is FALSE for it.**
A guard written that way takes the wrong branch and the dereference behind it faults.

Neither half of the predicate is sufficient alone, which is why the corpus form is a pair:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
if (Ꮡrusage is not null && !Ꮡrusage.IsNilPointer) { ... }   // and its inverse
uintptr rusageAddr = Ꮡrusage is null || Ꮡrusage.IsNilPointer ? (uintptr)0 : (uintptr)(nint)(&nativeRusage);
```

A C# `null` is reachable at the same sites (an uninitialised `ж<T>?`) and `.IsNilPointer` on a
genuine null would itself throw. **The ADDRESS arm needs the same predicate as the dereference**: with
only the deref fixed, a syscall wrapper hands the kernel a non-zero pointer where the caller meant
nil — a quietly wrong call rather than a crash.

**History.** Measured corpus-wide over every tracked `.cs` under `src/core` before the fix, the split was total: <!-- 2026-09-02 -->
every site in `syscall/linux/structclass_linux_impl.cs` and
`syscall/linux/zsyscall_linux_amd64_impl.cs` carried the one-sided form, while every
`syscall/windows/*` site used the predicate — one hand-own family written
twice with the check correct on one platform only, invisible on Windows because those functions do
not exist there. Every one of them was a PARAMETER (`Select`, `seedNativeFdSet`, `copyNativeFdSet`,
`FcntlFlock`, `Statfs`, `Fstatfs`, `Sysinfo`, `Adjtimex`, `Fstat`, `fstatat`, `wait4`, `Uname`). The
crash that surfaced it was `syscall.Wait4(pid, &status, 0, nil)` — Go's own `os/exec` wait shape.

**The remedy that makes it stick is a guard, not more prose.** `corpusNilPointerGuard_test.go` walks
every `.cs` under `src/core` in the converter's own `go test` and fails on a `Ꮡ`-prefixed identifier
tested with `is null`/`is not null` alone. It is corpus-wide rather than hand-own-only because the
converter never emits the form (generated code compares with `== nil`), so the walk needs no
exception list and catches the next hand-own wherever it lands; comment lines are skipped, and an
empty walk is a FAILURE rather than a pass so it cannot go green over a hole.

## `reflect.Value.Interface()` is a boundary into interface space, so it packs the typed nil too

The rule above says the canonical instance is minted where the type becomes *observable* — at the
boundary into interface space — and pointer slots themselves keep plain `null`, because their
statically-typed world never needs the type carried. `reflect.Value.Interface()` is one of those
boundaries, and it is the one a *slot read* arrives at: the Value's data came out of a slice
element, an array element, a struct field, a map value or a `reflect.New(...).Elem()`, all of which
hold `null` for a nil `*T`. Handing that `null` straight out erases the type at the one call whose
entire job is to preserve it.

Go's own form makes the obligation explicit. `packEface` builds an interface from a **type** and a
**data word**, so a pointer-kinded Value with a nil data word packs as a non-nil interface holding
`(type=*T, value=nil)`. Managed storage has no data word to keep the type beside, so the bridge
reconstructs it from the Value's static type — which `makeTypedValue` recorded when the Value was
built — and re-encodes a null pointer-kinded read as that type's canonical typed nil:

```go
in := make([]*Int, 1)              // one zero-filled *Int element
v := reflect.ValueOf(in).Index(0)
i := v.Interface()                 // (*Int)(nil), NOT nil
data, err := i.(GobEncoder).GobEncode()   // assertion SUCCEEDS; nil receiver dispatches
```

The consumer that proves it is `encoding/gob`: `encodeGobEncoder` is literally
`v.Interface().(GobEncoder).GobEncode()`, and `big.Int.GobEncode` opens with `if x == nil` because
Go guarantees it will be reached that way. With the type erased, `i == nil` is true, `%T` prints
`<nil>`, the assertion takes its failure arm, and the nil-receiver method never runs — which is the
whole of math/big's `TestGobEncodingNilIntInSlice` / `TestGobEncodingNilRatInSlice`.

Two boundaries of the rule, both load-bearing:

- **Pointer kinds only.** An interface- or func-typed slot holding `null` *is* the nil interface /
  nil func, and Go packs that as the nil eface. Re-encoding those would invert the bug.
- **No new representation.** The value handed out is `ж<T>.NilBox` — the same singleton
  `reflect.Zero` of a pointer kind already yields (`GoReflect.ZeroValueOf`) and every emitted
  `nil`→`*T` conversion already mints. So the packed value compares equal to a language-level
  `(*T)(nil)` and asserts through the ordinary witness machinery. A slot whose static type resolves
  to no canonical nil keeps its `null`, so the rule can only *add* type information, never
  substitute a wrong one.

The fabrication path (`reflect.Zero`) and the write path were already on this encoding; this is the
**read** path joining them, so there is one nil encoding system-wide rather than two.

Guarded by `ReflectTypedNilInterface`, which runs typed nil → `Interface()` → `== nil` → type assert
→ nil-receiver dispatch across every slot kind that funnels through `makeTypedValue`, each paired
with a non-nil sibling so a blanket substitution fails as loudly as the erasure did, and pins
`Elem()` of a typed nil as still **invalid** (how a walker tells a typed nil from a pointer to a zero
value).

**The emission side** — a typed nil crossing into an interface in ordinary converted code, not through
reflection — is covered by the rule in the next section: the pointer box is carried at the boundary.
<!-- history: this paragraph once called the emission side an open design question, with encoding/gob's
     TestNilPointerInsideInterface as its witness; the boundary treatment (OrTypedNil) closed the emission side, and
     that test was re-rooted to the reflection bridge (docs/phase4/BOARD-next-validation-candidates.md, the
     typed-nil identity row). -->

## A pointer crossing into an interface carries its static type, however the pointer was produced
The rule the boxing above is a special case of:

> A Go POINTER entering INTERFACE space is represented by its pointer BOX, carrying its static
> pointee type — however the pointer was produced.

Go's interface value is a (dynamic type, value) pair, so a pointer in one is never merely an
address: `any((*T)(nil))` is a **non-nil** interface whose `%T` prints `*T` and whose `x.(*T)`
assert succeeds with a nil result. Two managed renderings break that, and both silently:

- a bare **`null`** boxes as nothing at all — the type is gone, `x == nil` answers Go's `false`
  with `true`, the assert fails, and the reflection bridge finds no descriptor; and
- a **deref-aliased** pointer (`ref var p = ref Ꮡp.DerefOrNull()`) rendered by its value alias
  boxes a **copy of the pointee** — dynamic type `T` where Go says `*T`, pointer identity gone,
  and a nil one panics at the box instead of crossing intact.

A **non-empty** interface target already satisfies the rule and takes nothing from this: its
conversion goes through a generated adapter that holds the box and null-coalesces it to the same
canonical instance (`AdapterImplTemplate`). The **empty** interface (`any`) has no adapter — C#
boxes the value directly — so the treatment is emitted, as the golib `ж<T>` extension
`OrTypedNil()` (`box ?? ж<T>.NilBox`; `TypedNilBoxAccessor`):

```go
var ip *int
var st struct{ P *AErr }
sl := make([]*BErr, 1)
fmt.Printf("%T %T %T\n", ip, st.P, sl[0])   // *int *main.AErr *main.BErr
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
ж<nint> ip = default;
main_st st = default;
var sl = new slice<ж<BErr>>(1);
fmt.Printf("%T %T %T\n"u8, ip.OrTypedNil(), st.P.OrTypedNil(), sl[0].OrTypedNil());
```

**Why the BOUNDARY and not the producers.** Emitting the canonical instance for a pointer's zero
value instead would be incomplete by construction: `var p *T` is an emission the converter owns,
but a struct's zero value, a `make([]*T, n)` element and a map miss are not — they are C# `default`,
which no emission intercepts. The boundary is finite and enumerable; the producers are not. It is
the same set of slots [an untyped constant boxed as `any`](empty-interface.md#an-untyped-constant-boxed-as-any-boxes-at-gos-default-type)
already routes through, for the same reason (a value's Go dynamic type must survive being boxed):
call arguments including the variadic `...any` of the fmt family, composite-literal elements, keyed
**and positional** struct fields, map keys and values, `var` initializers, assignments, returns,
channel sends, and an explicit `any(p)` conversion. (The positional form is the one `encoding/gob`'s
`TestNilPointerPanics` table is written in — `[]struct{ value any; mustPanic bool }{{nilStringPtr,
true}, …}` — where every nil row has to arrive as a typed nil for gob to panic on it as Go does.)

Three BUILT-INs take an `any` slot without ever passing a declared parameter, so each applies the
boundary at its own emission arm rather than through the parameter loop: `panic`'s value (a
recovered typed nil must still answer `r.(*T)`), an `[]any` `append` element (the existing
element-to-`any` cast then wraps the result), and an `any`-keyed map's `delete` key — which has to
box to the same value the store did, or it matches no entry. None of the three has a corpus site
today (every `panic` argument in the standard library is an address-of composite), but they are the same boundary and
the guard exercises all three.

A **FORWARDED multi-value return** is one more slot in that enumeration, and it was the one the
enumeration missed. `return f()` where `f` returns `(*T, error)` and the function's own results are
`(any, error)` cannot convert in place — C# tuple conversions do not consult user conversions
element-wise — so the call is deconstructed into temporaries and each element converts on its own.
Routing the `any` element through the ordinary interface-conversion machinery is wrong precisely
because `any` has **no adapter to hold the box**: with no arm to take, that route falls through to
its pointer-DEREF prefix and boxes a copy of the pointee. The element already *is* the box, so it
takes the boundary treatment directly:

```go
func parsePublicKey(…) (any, error) {
    …
    return ecdh.X25519().NewPublicKey(der)   // (*ecdh.PublicKey, error) into (any, error)
}
```
<!-- illustration: not converter output -->
```csharp
var (ᴛ1, ᴛ2) = ecdh.X25519().NewPublicKey(der);
return (ᴛ1.OrTypedNil(), ᴛ2);               // NOT (~ᴛ1, ᴛ2) — that boxes a PublicKey VALUE
```

`crypto/x509`'s `parsePublicKey` and `parsePKCS8PrivateKey` are the corpus sites — the only two, and
the deref is what made `%T`, `reflect.TypeOf` and every `case *ecdh.PublicKey` type-switch arm on the
result disagree with Go, since `case ж<ecdhꓸPublicKey>` can never match a boxed value.
(Guarded by the `MultiValueReturnOrder` behavioral test's identity half — a
`(*thing, error)` call forwarded into `(any, error)`, then read back through a type switch and both
assertions; before the fix the switch takes the `case thing` arm and the `*thing` assertion panics.)

A **MULTI-VALUE ASSIGNMENT** is the same slot. C# deconstructs `(key, err) = f()` and converts the element to `object`,
which keeps a null box null, so the element takes a temporary and crosses at its own store. A target with operands of its
own takes the results first, as a [func value](struct-types.md) does there:

<!-- source: src/tests/Behavioral/NilIntoAnyTuples/main.go:28 -->
```go
key, err = f()
```
<!-- source: src/tests/Behavioral/NilIntoAnyTuples/main.cs.target:33-34 -->
```csharp
(var keyᴛ1, err) = f();
key = keyᴛ1.OrTypedNil();
```

<!-- source: src/tests/Behavioral/NilIntoAnyTuples/main.go:36 -->
```go
b.v, b.e = f()
```
<!-- source: src/tests/Behavioral/NilIntoAnyTuples/main.cs.target:43-44 -->
```csharp
var (ᴛ5, ᴛ6) = f();
(b.v, b.e) = (ᴛ5.OrTypedNil(), ᴛ6);
```

The comma-ok forms and a `range` clause that assigns existing variables (`for _, v = range ps`) cross the same way.
(Guarded by `NilIntoAnyTuples`, compared with Go: every kind of result, in statements, `for`, `if` and `switch` clauses,
func literals and generic functions.)

The scope of this arm is a genuine `*T` (a `types.Pointer`). `unsafe.Pointer` and a NAMED pointer
type are classes whose zero value is a null reference too, so each crosses through its own canonical
typed nil; the named pointer's arm is the next section. An address-of (`&x`), a `new(T)`, a `(*T)(nil)` and a
pointer CONVERSION of any of those (`(*Buffer)(&b)`, log/slog's buffer pool) render non-null by
construction and are left bare.

In the standard library the boundary treatment reaches many call and assignment sites, plus
one site where the deref-alias preamble became dead because the pointer now renders as its box —
`net/http`'s `http2h1ServerKeepAlivesDisabled(hs *Server)`, whose `var x any = hs` had been boxing a
`Server` VALUE and then interface-asserting it, so its `doKeepAlives` probe could never match the
pointer method set. Guarded by the extended `TypedNilInterface` (declared/field/element/map-miss
nils through every one of those slots, `%T`, `==`, and a type assert, output-compared vs `go run`;
before the fix it reports `dpi==nil true` where Go says `false` and panics dereferencing a nil box
on the return path).

## A named pointer type crosses into `any` as its own typed nil

A Go defined pointer type (`type P *T`) becomes a generated struct over its `ж<T>` box, and the zero
value of that struct is a `P` that holds no box: it is already the type's typed nil, the same value
a `P(nil)` conversion yields. So a value of a named pointer type enters an empty interface bare, and
the interface holds dynamic type `P` as Go's does: `x != nil` is true, `x.(P)` succeeds with a nil
result, `%T` prints `main.P` and a type switch takes `case P`.

```go
type T struct{ n int }

type P *T

type IP *int
…
func main() {
	var p P
	var x any = p
	report("assign P", x)

	var ip IP
	var y any = ip
	report("assign IP", y)

	var up *T
	var z any = up
```
<!-- source: src/tests/Behavioral/NamedPointerNilInterface/NamedPointerNilInterface.cs.target:101-110 -->
```csharp
    P p = default;
    any x = p;
    report("assign P", x);

    IP ip = default;
    any y = ip;
    report("assign IP", y);

    ж<T> up = default;
    any z = up.OrTypedNil();
```

The unnamed `*T` beside it is different: `ж<T>` is a class, so its nil is a null reference that
would box as Go's nil interface, and it takes the
[pointer arm](#a-pointer-crossing-into-an-interface-carries-its-static-type-however-the-pointer-was-produced)
(`.OrTypedNil()`, `ж<T>.NilBox`).

**No boxing slot needs a form of its own**, for a named pointer type of this package or of another:
an assignment, a return, an argument, a map value, an `[]any` element, a struct-literal `any` field,
a map miss, a struct field and a slice element all pass the value bare.

**A value of type-parameter type** boxed inside a generic body takes golib's `OrTypedNilOf`, which
decides per type argument. A named pointer type argument is a struct, so it is never null and boxes
as itself. An ERASED pointer-core parameter (`[P *T]`) renders as its pointer's `ж<T>` and takes the
pointer arm, `p.OrTypedNil()` ([generic-constraints](generic-constraints.md)).

<!-- source: src/tests/Behavioral/NamedPointerNilInterface/NamedPointerNilInterface.cs.target:37 -->
```csharp
internal static any boxE<E>(E e) {
```

**Limits.** A named `unsafe.Pointer` (`type UP unsafe.Pointer`) is a generated struct too, and
likewise takes nothing. A named pointer type has no methods, so it never reaches a non-empty
interface.

Guarded by: the `NamedPointerNilInterface` behavioral test (every slot above, named and unnamed,
through `== nil`, `%T`, `%v`, three assertions and a type switch, output-compared with `go run`).
<!-- i9, 2026-11-24, R's board row of 2026-11-23: before the converter arm, 17 of the guard's 22 lines differed from Go
(every named-pointer row read nil=true, %T=<nil>, case nil; the comma-ok assertion failed; x==x2 read false). With the
converter arm and without the golib arm, exactly the two generic named-pointer rows still differed. -->
<!-- R, 2026-12-16 (defined pointer as a struct, option A): the wrapper became a struct over its box, whose default is
the typed nil, so the converter's `(p ?? (P)nil)` coalesce was removed from every boxing slot. The re-transpiled guard
dropped all 28 of its coalesce sites and stays output-equal to `go run`. Before, this section described the wrapper
class and its NilInstance. -->


## Pointer-to-interface assignment through selector fields
A selector assignment whose LHS field is an interface (`h.d = s`) uses the type of the **whole selector expression**, not just the selected identifier name, when deciding whether to wrap the RHS in an interface adapter. If the RHS is a pointer-typed identifier, the adapter receives the pointer box so a dereferenced value alias is not copied into a pointer-only implementation. The generated form matches other pointer-to-interface conversion sites:

```go
func assignDescriber(h *holder, s *Setting) {
    h.d = s
}
```
<!-- source: src/tests/Behavioral/PointerInterfaceStructField/main.cs.target:25-27 -->
```csharp
internal static void assignDescriber(ref holder h, ж<Setting> s) {
    h.d = new SettingжDescriber(s);
}
```

(`h` is used only through dereferences, so it arrives as a `ref holder` and the caller passes
`ref (h).DerefOrNull()`; see
[the ж-box ref-lowering](pointers.md#a-pointer-parameter-whose-every-use-is-a-dereference-is-a-ref-parameter--the-ж-box-ref-lowering).)

This is intentionally keyed on selector/index expression type instead of the root identifier, so struct fields such as `go/types`' `operand.expr ast.Expr` and ordinary behavioral fields both take the same path. Guarded by `PointerInterfaceStructField`, including the assignment case after the struct-literal cases.

## A var spec with several names declares a run of same-head names once

Go's `var c, python, java bool` reads as one declaration, and the C# keeps it one:
`internal static bool c, python, java;`. The converter still writes one declaration per name, then merges each
run of consecutive names whose declarations share a head (attributes, modifiers and type) into one line, keeping
every initializer with its name and in Go's order. A comment written after the spec ends the merged line.

<!-- source: src/tests/Behavioral/MultiNameVarSpec/main.go:9-11 -->
```go
var c, python, java bool

var i, j int = 1, 2
```
<!-- source: src/tests/Behavioral/MultiNameVarSpec/main.cs.target:7-9 -->
```csharp
internal static bool c, python, java;

internal static nint i = 1, j = 2;
```

A name whose declaration has a different head starts a new run, so the merge never changes what a name is:
`var mixed, other = 1, "one"` declares an `nint` and an `@string` on two lines, a heap-boxed name (`ref var`, or
a package-level `StaticBox` pair) stands alone, and a name declared over several lines, such as a lifted
anonymous struct or a func literal with a body, is left as written. The merge reads only the text the spec itself
wrote: the post-pass first checks that the output ahead of the spec is unchanged, and declines otherwise.
<!-- The merge: src/go2cs/visitValueSpec.go:2175
     `func (v *Visitor) mergeMultiNameDeclarations(guard string, starts []int, names []string, commentAt int) {`;
     the line it accepts: src/go2cs/visitValueSpec.go:2121
     `func parseMultiNameDeclaration(segment, indent, name string, commentAt int) multiNameDeclaration {`.
     Guard: src/tests/Behavioral/MultiNameVarSpec (Tour visual-parity item 2). -->

<!-- Docs review 2026-10-22: point-in-time figures moved out of the prose (not re-measured by any guard).
     Narrow-unsigned fold: site count 754 -> 46 -> 12 -> 10 -> 2 across six three-target regenerations;
     the local darwin build was green at every step.
     DerefOrNil retirement (2026-08-02): 382 net lines of converter deleted.
     Map nil conversion: roughly twenty-five corpus sites for the slice/chan siblings; thirteen GOROOT
     sites of the bare map[K]V(nil), all in _test.go files.
     Hand-own nil predicate (measured 2026-09-02): 24 one-sided sites (structclass_linux_impl.cs 17,
     zsyscall_linux_amd64_impl.cs 7) against four correct syscall/windows sites.
     Any-boundary panic/append/delete arms: census zero.
     Typed-nil boundary: corpus footprint 465 sites across 145 files (A/B of two seeded whole-stdlib
     reconverts). -->

---

[← Floating-Point Formatting](floating-point-formatting.md) · [Index](README.md) · [Empty Interface (`any`) →](empty-interface.md)
<!-- {% endraw %} -->
