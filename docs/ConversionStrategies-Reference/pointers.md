# Pointers
<!-- {% raw %} — Jekyll/Liquid guard: this page contains Go composite-literal and template syntax ({{ … }}) that Liquid would otherwise parse; the HTML comment hides the tag on GitHub. -->

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#pointers)
Pointer conversions use the golib heap box [`ж<T>`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/%D0%B6.cs) (read "zhe"). Taking the address of a value uses the address-of operator `Ꮡ` (e.g. `Ꮡx`); an escaping local is allocated via `heap(...)`, and addresses of a struct field or array element are taken through `.of(Type.ᏑField)` / `.at<T>(index)`.

The box's value accessors follow one naming scheme <!-- history: unified 2026-07-02; the checked accessor was previously `val`. -->: **`Value`** is the strict dereference (`ref`-returning; panics on a nil pointer, as Go does), **`ValueSlot`** is its twin for a held value that may legally be nil (the identical real slot; only the pointer's own nil panics), and **`DerefOrNull()`** is the null-box-tolerant extension every pointer ENTRY alias binds through (an *extension method* is the only ref-returning form C# permits on a possibly-null receiver; it returns a NULL ref when nil, so the alias binds and the panic lands at the body's own deref). The same `Value` name is used by the generated named-type wrappers for their underlying-value accessor and by the golib `uintptr` struct for its raw word — converted code has exactly one spelling for "the value behind this thing". A Go struct **field** named `val` still emits as `.val` (it is the user's identifier, not the accessor):

<!-- illustration: not converter output -->
```csharp
ref var a = ref heap(new array<@string>(2), out var Ꮡa);  // escaping local
var p = Ꮡa.at<@string>(0);                                 // &a[0]
var pField = Ꮡsettings.of(settingsᴛ1.ᏑRetries);            // &settings.Retries
```

**A heap-boxed *range variable*** needs the box allocated **per iteration**. When a `for i := range s` (or `for _, f := range s`) variable has its address taken, it escapes — but the foreach already declares that name, so a single `ref var i = ref heap(…)` before the loop would clash (CS0136). The converter iterates a *temp* and, inside the body, allocates a fresh box each pass and copies the temp into it:

```go
for i := range s {
    p := &i      // i escapes
    use(p)
}
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
foreach (var iᴛ1 in range(s)) {
    ref var i = ref heap(new nint(), out var Ꮡi);   // a FRESH box each iteration
    i = iᴛ1;

    var p = Ꮡi;
    use(p);
}
```

The per-iteration box is required for Go 1.22 loop-variable semantics: each iteration's variable is distinct, so a stored `&i` must point to a different box each pass (`for i := range s { ptrs = append(ptrs, &i) }` yields `0 1 2`, not `2 2 2`). A non-escaping companion variable still declares directly in the foreach. (Guarded by the `RangeVarHeapBox` behavioral test — both a within-iteration `&i` and the stored-pointer distinctness case; runtime exercises it in `for i := range stackpool` and `for _, f := range s.Fields`.) A heap-boxed `for i := …; cond; post` **clause** variable takes the same per-iteration box through its carrier rewrite — see [*For-clause variables are per-iteration*](labels-and-loop-variables.md#for-clause-variables-are-per-iteration-go-122-loop-variable-semantics).

The `at<T>(index)` element-address accessor has `int`, `nint` and `ulong` overloads, and each checks the index at its FULL value against the length before anything narrows it, as Go does (goPanicIndex / goPanicIndexU): an out-of-range index panics with Go's `index out of range [i] with length n`, recoverable. A wide **unsigned** index (`uint`/`uint32`/`uint64`/`uintptr`) takes `(ulong)` and binds the `ulong` overload, so an index at or above 2^63 keeps its value. (A `(nint)` cast read it as negative and reported `[-N]`.) It is a cast rather than bare because the C# expression can be wider than its Go type: `g % 2` for a `uint` g is a C# `long`. Any other non-`int` integer index (`int64`, or a small kind) takes `(nint)`, which loses nothing. An `int` index, or an untyped int constant (which renders as a plain int literal), is emitted as-is:

<!-- illustration: not converter output -->
```csharp
var pi = Ꮡa.at<nint>((ulong)(i));       // &a[i]      where i is a uintptr
var pe = Ꮡa.at<nint>((ulong)(g % 2));   // &a[g%2]    where g is a uint (g%2 widens to long in C#)
```

The field forms `Ꮡp.at(S.Ꮡa, i)` (an array field reached through a pointer) carry the same three overloads. This is the element-address analogue of the indexed-literal key cast (`SparseArray<T>`, in [Slices and Arrays](slices-and-arrays.md#slices-and-arrays)) and the `IBinaryInteger<T>` width-agnostic length params on `unsafe.Add`/`Slice`/`String`. (Guarded by the `ArrayWideIndexAddress` and `PointerElementAtUnsignedIndex` behavioral tests.)

A **string** indexed by a wide/unsigned integer keeps its full value too. An `@string` *variable*'s indexers (`int`, `nint`, `ulong`) each bounds-check before any narrowing, so an unsigned index is emitted bare onto `this[ulong]` and an `int64` takes `(nint)`. A string LITERAL renders as a `ReadOnlySpan<byte>` (`"…"u8`) whose indexer takes `int` and throws a CLR exception `recover()` cannot see, so a NON-constant index on a literal renders as golib's `LiteralByteAt(<literal>, <index>)`, which applies the same check and allocates nothing: runtime `heapdump.go`'s `"0123456789abcdef"[pc&15]`. A constant index is in range by Go's own compile-time check and keeps `"…"u8[i]`. A sliced literal (`"abc"[i:][k]`) is a span too, but not a constant, so every index into one, a constant index included, goes through `LiteralByteAt` (guarded by `SlicedLiteralStringSlots`). (Guarded by the `ArrayWideIndexAddress` extension, literal and variable string bases with `uintptr`/`uint64` indexes, and by `UnsignedIndexPastIntRange` and `SliceBoundsEscapeRoutes`.)

The address of a **slice** element uses the call form `Ꮡ(slice, index)` (golib overloads `Ꮡ<T>(IArray<T>|slice<T>|array<T>, int|nint|ulong)`) rather than `at<T>`. Every overload checks the index at its full value against the slice's LENGTH, so `&s[5]` on a slice of length 3 and capacity 10 panics as Go does. An unsigned index (`uint`/`uint32`/`uint64`/`uintptr`) is emitted bare onto the `ulong` overload and an `int64` takes `(nint)`. Go `int` (→ `nint`) and the small integer types that implicitly widen to `int` bind directly. (Mirrors the runtime's `&datap.pclntable[funcoff]` / `&filetab[fileoff]`, indexed by `uint32` offsets. Guarded by the `ElementAddressUnsignedIndex` and `SliceBoundsEscapeRoutes` behavioral tests.)

The `Ꮡ(slice, index)` form applies to **any slice-typed base expression**, not just a named slice variable — a method-**call** result (`&b.stk()[0]`, runtime `mprof.go`; `&StringByteSlice(s)[0]`, `syscall`), a builtin/`make` result, an `unsafe.Slice(…)` result (`reflect`), or a **slice-expression** base (`&x[0:cap(x)][cap(x)-1]`, `math/big`). Such bases have no bare identifier, so an identifier-gated slice arm would drop them into the *array* branch — a slice's type name also starts with `[` — whose naive fallback textually prefixes `Ꮡ` onto the postfix chain: `Ꮡb.stk().at<uintptr>(0)` binds as `(Ꮡb).stk()…`, referencing a box that does not exist (CS0103), or copy-boxes the slice header (a lost write). The element address of the returned slice **view** reaches the shared backing array per Go aliasing, so a write through the pointer is visible via the original storage. (Guarded by the `NestedFieldElementAddr` extension — `&st.stk()[0]` through a pointer local, write-through vs Go.)

The bounds of a **3-index (full) slice** `s[low:high:max]` lower to the golib `.slice(nint low, nint high, nint max)` method (the `sliceBoundOperand` helper): `arr[:n:n]` (n an `int`) → `arr.slice(0, n, n)`, the omitted low written as the `0` it means. A `uint32` or an `int64` does not convert to `nint` implicitly and takes `(nint)`. `(nint)` rather than `(int)`: an `(int)` cast truncated `s[0:w:w]` at w = 1<<32+5 to `len 5 cap 5`. A `uint`, `uint64` or `uintptr` bound is written as it is (a named one as `(uint64)(i)`) and binds overloads over golib's `SliceBound`, to which every kind of bound converts by itself, since the three bounds can mix kinds. `SliceBound` keeps apart a value above the largest `int`, so `s[:h]` with h = 1<<63 + 5 panics with `[:9223372036854775813] with capacity 3` as in Go, and not with the negative number the same bits are. A bound whose type is a type parameter that can be one of the three is `global::go.golib.SliceBound.Of(h)`, which asks the type argument for its sign. (A 2-index `s[lo:hi]` keeps the C# `[..]` range only when each bound is a constant that fits in an `int`; any other bound takes the same method, `.slice(lo, hi)`, through `sliceMethodCall`.) (Guarded by the `Slice3IndexWideBound` behavioral test — `uintptr`/`uint`/`uint64` full-slice bounds on an array and a slice + an int control, values verified vs Go — and by `UnsignedSliceBounds`, the panics of every receiver.)

**Address of an element of an array *field* reached through a pointer or boxed struct.** When the array being indexed is a field of a heap-boxed value — `&mp.future[i]` where `mp` is a `*memRecord`, or `&g.future[i]` where `g` is an address-taken global — the *array field's* address goes through the box-field accessor first, then the element index: `Ꮡmp.of(memRecord.Ꮡfuture).at<cycle>(i)` (pointer parameter), `mp.of(...)` (pointer local), `Ꮡg.of(rec.Ꮡfuture).at<cycle>(i)` (boxed global). A naive `Ꮡ` prefix on the field read (`Ꮡ(~mp).future`) instead binds `.future` to the box value `Ꮡ(~mp)` (a `ж<memRecord>`, which has no `future` member) → CS1061. This requires a matching golib detail: `ж<T>.at<TElem>(index)` resolves the array through the `Value` property, which every box kind answers from its real storage — a field-reference pointer produced by `of(...)` is a `FieldRefBox` holding no value of its own, and the real array lives behind `Value` (the same resolution `of(...)` itself uses). Reading a box's raw `m_val` field instead would, for a field reference, read an empty default — a null-deref at runtime even though the C# compiles. (`array<T>` is a readonly struct over a shared backing `T[]`, so the value `Value` yields still aliases the real elements; writes through the returned element pointer land.) (Guarded by the `PointerFieldArrayElementAddress` behavioral test — pointer parameter and pointer local both taking `&p.future[i]` and mutating through it.)

The RECEIVER's own array field is the one case that does **not** take this route: a Go pointer receiver renders as `this ref T recv`, which has no box companion, so `of(...)` would name a box that does not exist (`Ꮡr.of(RegArgs.ᏑInts)`, CS0103). It uses the element-aliasing two-arg `Ꮡ(recv.field, (int)(i))` instead — correct because copying an `array<T>` wrapper shares its backing `T[]`. See *Element address of an ARRAY FIELD of the receiver* under [Combined field-element address](slices-and-arrays.md#combined-field-element-address-baseatfield-i) for the write-dropping copy this avoids (`compress/flate` losing all LZ77 matching).

## A colliding pointer-adapter name qualifies its FOREIGN interface side

A pointer-interface adapter class is named `[<pkg>_]<structSimple>ж<ifaceSimple>`. The STRUCT side is
package-qualified when foreign (`bytes_ReaderжReader`), which keeps two same-named foreign structs
adapting to one interface apart. Composed from its bare last-dot segment alone, the INTERFACE side
would collide in the mirror-image case: ONE struct cast to TWO interfaces whose simple
names match composes one class name twice (`CS0102`, `CS0111` per member, `CS8646`).

`compress/flate` is the case that surfaced it. It declares its own `Reader` (`io.Reader` +
`io.ByteReader`), and its tests hand a `*bufio.Reader` and a `*bytes.Reader` to `NewReader`, which
casts to both that and `io.Reader` — so without a qualifier `bufio_ReaderжReader` and
`bytes_ReaderжReader` would each be emitted twice and the test build would fail. The rule is
**collision-conditional**: only within a group of records composing the same name does the interface
side take a package qualifier (`bufio_Readerжio_Reader`), and the LOCAL member of a group keeps the
bare name (at most one member can be local, so that stays unambiguous and preserves the Go-like short
form). Qualifying unconditionally was measured and rejected: it would rename hundreds of adapter names
across thousands of construction sites. The production corpus contains **no** collisions, so the rule is
byte-neutral there by construction; it takes a test closure's extra casts to make one. <!-- 644 distinct
adapter names across 3,688 construction sites; the 302-package production corpus, at the time. -->

Grouping keys on the whole composed name, struct side included. `compress/gzip` records both
`<Reader, io.Reader>` and `<bufio.Reader, flate.Reader>` — two records whose interfaces share a simple
name but whose struct sides differ, composing `ReaderжReader` and `bufio_ReaderжReader`. Keying on the
interface name alone would call that a collision and rename a validated package's adapters for nothing.

The converter and the generator must agree on every name, and neither may guess, so both read the same
authority: the final `[assembly: GoImplement<…>(Pointer = true)]` lines. That set is not known while
cast sites are being rendered — it is settled only after the whole package is visited and
`writePackageInfoFile` has applied its alias-covered skip and its interface-inheritance prune — so a
cast emits a deferred marker (mirroring the DYNTYPE marker of the anonymous-struct barrier) that
`resolveAdapterNameMarkers` rewrites once the records are final. The marker's payload is hex-encoded
for the same reason DYNTYPE's is: a rendered type name passes through string transformation passes
before reaching the file. Only the INTERFACE side is ever rewritten — the struct side is emitted
verbatim, because it is the reference's *path*, not just a name fragment: rewriting it turned
`new os.FileжWriter(f)` (namespace `os`, adapter class `FileжWriter`, generated in os's own assembly)
into a bare `FileжWriter` that resolves nowhere. (Guarded by `AdapterNameInterfaceCollision` — a local
`Reader` and `io.Reader` reached from one `*src`, verified by reverting the fix: `CS0102` + `CS8646`
on `srcжReader`.) <!-- This unblocked compress/flate's Phase-4 test host. -->

An IMPORTER that reuses a foreign adapter names it as the DECLARING package's records collide, never as its
own do. The collision is a fact about the declaring package's record set, which the importer never holds for
that pair, so it is read where that set is loaded: `loadPackageImplementLines` runs the same
`adapterNameCollisionSet` over the declaring package's own-struct pointer records and keeps, for each record
in a colliding group, its interface's package prefix; the cast composes `new objs.Itemжkinds_Object(item)`
with it. client-go/dynamic is the case: it casts `*unstructured.Unstructured` to `runtime.Object` and
`metav1.Object`, which unstructured had minted as `Unstructuredжruntime_Object` and `Unstructuredжv1_Object`,
and composed `UnstructuredжObject` (CS0426). No committed standard-library package records a colliding group,
so the stdlib emission does not move. (Guarded by `ForeignAdapterNameCollision`: `objs.Item` cast to
`kinds.Object` and `meta.Object` in `objs` and again in `main`, output vs Go.)
<!-- 2026-12-14, P6, client-go L3b. Census over committed src/core package_info.cs: 984 own-struct pointer
     adapter groups, 0 colliding; positive control AdapterNameInterfaceCollision's srcжReader group in
     src/tests. At 523b7d87e0 the guard failed CS0426 x5 on objs.ItemжObject. -->

The VALUE adapter (`[<pkg>_]<structSimple>ᴠ<ifaceSimple>`, minted when a foreign struct or a func type
converts by value) follows the same collision-conditional rule. One foreign struct converted by value to
a local interface and to a foreign one of the same simple name composes one class name twice; within such
a group the foreign interface takes its package qualifier and the local one keeps the bare name:

```go
var local Clock = clock.Real{Base: 20}
var foreign clock.Clock = clock.Real{Base: 30}
```

<!-- source: src/tests/Behavioral/ValueAdapterNameCollision/main.cs.target:28-29 -->
```csharp
Clock local = new clock_RealᴠClock(new clock.Real(Base: 20));
clock.Clock foreign = new clock_Realᴠclock_Clock(new clock.Real(Base: 30));
```

The cast site emits its own deferred marker carrying the name it would have composed, so a pair outside
any group resolves to that name verbatim and every non-colliding emission stays byte-identical. A side
that is a lifted anonymous interface keeps the inline composition, because its dynamic-type marker must
reach that earlier barrier intact. A closed generic interface's argument list never reaches the name, on either side, as for the pointer adapter: the adapter is one non-generic class implementing the closed interface (`clock_RealᴠNower : Nower<nint>`), so the key carries no arity, and a closed generic interface and a plain one of the same simple name compose one name and group (`clock_RealᴠSource` and `clock_Realᴠifc_Source`). One struct converted to two instantiations of one generic interface takes two classes, the second one numbered (`clock_RealᴠTaggedᴛ2`), and so does the pointer adapter (see [the adapters of one instantiation](generic-constraints.md#a-pair-only-its-own-type-arguments-satisfy-takes-an-adapter-of-its-own)). The generator groups value records by the same key and names its
class by the same rule. Limit: value records have no separate production facet, so a test variant's
extra value casts are grouped with production's. (Guarded by `ValueAdapterNameCollision`: red at the
base with `CS0102`, `CS0111` and `CS8646`; the stripped name by `ValueAdapterClosedGeneric`, red at its base with `CS1526`, and the key by `TestValueAdapterCollisionKeysTheStrippedName`.) The prefix is the package CLASS's name less its suffix, so an interface of a package named for a C# keyword takes `event_`, never the escaped `@event`, and an import alias never reaches it (guarded by `ValueAdapterIfaceNameCollision`, whose library is its own module, imported under an alias, beside an `event` package; output-compared vs Go, and by `ValueAdapterInterfaceNameCollisionTests` on the generator side). <!-- k8s.io/client-go flowcontrol, clock.RealClock to its own
Clock and to clock.Clock; P4 seat (b) of the client-go residual roots, 2026-12-10. -->

Both rules qualify a foreign side by its package NAME alone, so two foreign packages that share a name
still compose one class: two same-named types adapted to one interface (`a/util.Kind` and `b/util.Kind`
both become `util_KindᴠShower`), or, on both sides at once, two generations of one generated package each
converting to its own interface (github.com/google/s2a-go's v1 and v2 `common_go_proto`, reached from
google.golang.org/grpc). Within a group whose foreign members share a package name, each side takes the
shortest namespace suffix that separates them, chosen once for the whole group and read innermost first,
and it applies to the value and the pointer form alike:

```go
var s1 show.Shower = pb.Kind(1)
var s2 showv2.Shower = pbv2.Kind(2)
```

<!-- source: src/tests/Behavioral/AdapterStructSideCollision/main.cs.target:54-55 -->
```csharp
show.Shower s1 = new proto_pb_Kindᴠapi_show_Shower(((pb.Kind)1));
showv2.Shower s2 = new v2_pb_Kindᴠv2_show_Shower(((pbv2.Kind)2));
```

This is the one case where the struct side is rewritten: the part rewritten is a foreign struct's
package-prefixed name in the converting package's own adapter, never a reference path into another
assembly. The cast site's marker carries the struct's full spelling so the resolver can extend its
prefix. A group that the package name already separates keeps the name it always had. (Guarded by
`AdapterStructSideCollision`, both sides in the pointer and the value form, and by
`AdapterStructSideCollisionSingle`, the struct side alone in both forms: each is red at its base with
`CS0102` and prints Go's output; the arithmetic is guarded by `adapterStructSideCollisions_test.go` and,
on the generator side, by `AdapterStructSideCollisionTests`.) <!-- H, the struct-side adapter seat,
2026-12-13; reach measured over the atlas top-25: grpc only, through s2a-go, pointer form. -->

The `Value`-not-`m_val` rule of `ж<T>.at` (see [the top of this page](#pointers)) applies to the **dereference operator** `~` too. A value read through a pointer — `(~c).field`, the form the converter emits for `c.field` where `c` is a `*T` — must resolve through `Value`. For a *field-reference* pointer (`c := &b.w` → `Ꮡb.of(box.Ꮡw)`) or an array-element pointer, the real storage lives behind `Value` and `m_val` is an empty default, so `operator ~` returning `m_val` would read a **zero-valued copy** (`(~c).a` → `0`) — it compiles but is silently wrong. `ж<T>.operator ~` therefore reads the box's real slot — `ValueSlot`, after a structural nil check (see *A pointer's nilness and identity are STRUCTURAL* below) — which resolves struct-field / array-element references and, for a standard pointer, is the box's own value; the `IPointer<T>.operator ~` reads the same way. This surfaced when a defined-type-over-struct's forwarded fields were read back through a `*wrapper`, but it is general to any `*x.field` value read. (Guarded by the `NamedTypeOverStruct` behavioral test's read-back path.)

The `at<E>(i)` **element type `E` is rendered fully-qualified** — `at<sync.atomic_package.Int32>`, not the file-local alias `at<atomic.Int32>`. A namespace-rooted type resolves inside `namespace go;` without any `using <pkg>` alias, whereas the alias form needs the file to import that package. A file can index a cross-package-typed array field of a struct without ever naming the element type (so Go requires no import, and the converter emits no `using atomic`), which would leave the alias unresolved (CS0246, e.g. runtime's `tracecpu.go` indexing `trace.cpuLogWrite`). A current-package or basic element renders identically either way, so this is churn-free. (Guarded by the `ArrayOfCrossPackageType` behavioral test's `&x.c[i]` element-address case.)

Using `ж<T>` rather than the C# `ref` keyword avoids the escape-analysis complications of passing a `ref` into code that expects a heap-allocated pointer. This is a simplification that can cost an unnecessary heap allocation when an address is taken; a future escape-analysis pass could keep such values on the stack when it is provably safe, similar to how [Go does this](https://golang.org/doc/faq#stack_or_heap) at compile time. The ref-lowering below is the first such pass: an unexported function's dereference-only pointer parameter takes a C# `ref`, and an address-taken local that feeds only such parameters stays a plain local.

> Note: a package-level global whose address is taken is backed by a real heap box so that writes through `&global` (and `&global.field`) are observed, rather than mutating a copy. So is every exported global of a value type, since another package may take its address: `&otherpkg.V`, `&otherpkg.S.Field` and `&otherpkg.Arr[i]` bind that package's box. A pointer- or interface-typed exported global has no box, so another package's `&otherpkg.P` boxes a copy ([Limitations](../Limitations.md)). A global built on its first read keeps that box inside its `[GoLazy]` holder, so `&global` names the same box before and after the first read — see [A pure-data var is built on its first read](variable-initialization-order.md#a-pure-data-var-is-built-on-its-first-read-never-in-the-static-constructor).
>
> That box is golib's `StaticBox<T>` (`internal static readonly ж<T> ᏑX = new StaticBox<T>(…);`, read as `ref ((StaticBox<T>)ᏑX).ValueSlot`), a `StandardBox<T>` that also says it is package-level storage, as Go keeps a global outside every heap span. One Go answer turns on that: synctest leaves a package-level `sync.WaitGroup` Unbubbled, so a global WaitGroup used in a bubble records no association and its `Wait` is never durable. A field of a global answers the same through its view; an element of a global array does not, since its view holds the array's backing rather than the box.

## Pointer equality canonicalizes the STORAGE, not the referent — slice/array element identity

Go compares pointers by **address**: `unsafe.StringData(s) == unsafe.StringData(t)` is true whenever both strings share the same backing data (a header copy `t := s`, or `strings.Map`'s identity fast path returning `s` unchanged — strings' `TestMap` asserts exactly that). `ж<T>.Equals` already models address identity per referent shape — struct-field refs compare (source, field-identity), array-index refs compare (backing, index), heap boxes compare wrapped-object identity. `@string.buffer` materializes a **fresh `PinnedBuffer` view per access**, so comparing the `IArray` *instance* would never find two `StringData` results over the very same bytes equal ("unexpected copy during identity map"); the array-index arm (and the matching `GetHashCode`) therefore canonicalizes a `PinnedBuffer` to the object its `GCHandle` pins (`PinnedTarget`, normally the string's backing `byte[]`) before the reference comparison, so equal addresses compare equal while everything previously-equal stays equal — the canonicalization only ever *adds* true results for same-storage-same-index pairs, and distinct-but-equal arrays still compare unequal (Go pointer semantics, never value comparison). `strings.Map`'s fast path needed no change at all: it already returned `s`, sharing the backing array through the `@string` struct copy — only the identity *comparison* was blind. (Guarded by the `StringDataIdentity` behavioral output test — header-copy identity true, repeated-call identity true, a runtime copy false, content equality unaffected; before the fix the two identity cases printed `false`.)

**The same class covers ORDINARY slice and array element pointers.** <!-- history: the larger miss, fixed 2026-07-24; Ꮡ(target, index) then took only an IArray<T> and boxed a slice header afresh on every call. --> `Ꮡ(target, index)` has `slice<T>` and `array<T>` overloads beside `IArray<T>`, and a `slice<T>` is a HEADER (backing array + low + len + cap) over storage it merely *shares*, so element identity must come from that storage, never from the header: comparing per-call header boxes would make `&s[0] == &s[0]` **false**, Go's most basic pointer identity. The blast radius would be wider than comparison alone, because `GetHashCode` canonicalizes the same way: two aliasing element pointers would land in different `map[*T]` buckets, so `m[&s[2]] = "two"` then `m[&s[2]] = "TWO"` would *add a second entry* instead of overwriting. `array<T>` (and the generated named-array wrappers) is reached the same way through `ж<T>.at` (`&a[i]` on a boxed array), which hands the element box a copy of the wrapper struct.

The element-reference box `ElemRefBox<T>` classifies its referent when it is constructed, reducing it to the **actual storage object plus the ABSOLUTE element index within it** — the referent as stored is never the storage itself:

| Referent | Canonical storage | Index |
|---|---|---|
| `PinnedBuffer` (per-access view) | the object its `GCHandle` pins (`PinnedTarget`) | unchanged |
| `slice<T>` | its backing `T[]` (`m_array`) | `Low + index` |
| a named slice type | the backing of the `slice<T>` its full-window interface sub-slice hands back | `Low + index` |
| `array<T>`, named-array wrapper | the raw backing via non-generic `IArray.Source` | unchanged |
| any foreign `IArray` | the referent itself (prior behavior) | unchanged |

Folding the window offset into the index is what makes every Go alias of one element compare equal, not just the same-header case: a re-slice (`&s[1:][0] == &s[1]`), a re-slice of a re-slice, an in-capacity `append` result (`&append(s[:0:1], 9)[0] == &s[0]`), and a slice over an array (`&a[:][i] == &a[i]`) all reduce to the same `(T[], absolute index)` pair. A named slice type wraps a `slice<T>` it does not expose, so it is unwrapped via `view.Slice(0, view.Length)` — the same trick `slice<T>`'s `ISlice<T>` constructor uses; `Source` cannot serve, because a slice header's `Source` deliberately materializes a **detached copy** (only `array<T>`'s is raw).

Canonicalizing `array<T>` to its backing is sound precisely because Go's by-value array COPY is emitted as golib's `.Clone()` (see [Slices and Arrays](slices-and-arrays.md#slices-and-arrays)), giving the copy its own backing — two distinct Go arrays can never canonicalize to the same storage. Like the `PinnedBuffer` case, the canonicalization only ever *adds* true results for same-storage-same-index pairs: distinct backings still compare unequal (`&z[0] != &s[0]`), distinct indices still compare unequal (`&s[0] != &s[1]`), and the struct-field and heap-box arms are untouched. This is golib behavior; the emitted code does not depend on it.

**One box per element, for an element type that has had a field view.** `&a[i]` mints a fresh
`ElemRefBox<T>` per expression for most element types; equality is the (backing, absolute index) pair,
so two boxes for one element already compare equal. Once an element type is *Slotted* — it has had a field
view (`BoxShape<T>.Slotted`, set by a `[GoBoxViews]` attribute on `T` or by the first `of(…)` asked of any
`ж<T>`; see
[the field-view cache](multi-assignment.md#ꮡxoftꮡf-returns-one-view-per-box-field--the-field-view-cache))
— `Ꮡ(array<T>, i)` answers ONE persistent box per (backing, absolute index) instead, so the field views
cached on that box (`&a[i].f`) are found again by the next expression rather than re-minted. The boxes live
in a `ConditionalWeakTable` keyed on the backing and grown in 64-slot chunks on the first address taken
inside each chunk, so a dropped array is collected with its boxes and a big array addressed once pays one
chunk, not its length. Only the object count changes, never Go's semantics. (Guarded by GolibTests'
`ElemBoxPersistTests`: identity across expressions and all three index overloads, the view cache hitting
with zero bytes allocated, Go's aliasing and equality, the chunk cost, a type with no field view keeping
fresh boxes, and a dropped backing being collected.)
<!-- The table: src/core/golib/ж.ElemRefBox.cs:215 (`internal static ж<T> OfArrayElement(array<T> array, int index)`),
     the chunk: src/core/golib/ж.ElemRefBox.cs:207 (`private const int ElementBoxChunk = 64;`), the first of the
     three Ꮡ(array<T>, …) overloads: src/core/golib/builtin.cs:2980 (`return PointerToElement(ElemRefBox<T>.OfArrayElement(target, index));`).
     Commits 8a714cf6dd, edb753ebca, 29d469bc11. The slice<T> overloads keep a fresh box per expression. -->

(Guarded by the `SlicePointerIdentity` behavioral output test — self identity, distinctness, re-slice and re-slice-of-re-slice aliasing, the in-capacity `append` result, array-vs-slice-over-that-array, struct elements, a write through an element pointer observed through both views, and `map[*int]` store/overwrite/lookup/miss including a lookup keyed through a *different* window — vs `go run`. Counter-proven: pre-fix **every** identity assertion printed `false`, both map lookups returned empty, and `len(m)` grew from 2 to 3 on the overwrite.)

The same "a box is a temporary, the storage is the object" reasoning answers **lifetime** questions —
when the referent dies, and whether two boxes name the same allocation — which `runtime.SetFinalizer`
and `sync.Cond`'s copy detector both depend on, and which is also why `Ꮡ(IArray<T>, index)` must take
its target **by value**: see
[A pointer's REFERENT, not its box, answers every lifetime and identity question](manual-conversions.md#a-pointers-referent-not-its-box-answers-every-lifetime-and-identity-question).

A value of a NAMED pointer type (`type itemPtr *item`) is already a pointer value, so it compares as
written: `ip == itemPtr(pi)` emits `ip == new itemPtr(pi)`. Deciding "already a pointer" by testing
the type itself for `*types.Pointer` would miss it, since a named pointer is not one — its UNDERLYING
is — so the operand would render in pointer context as `Ꮡip`, the box of a value local that does not
exist (CS0103). The test reads the underlying. A parameter or a heap-escaping local renders its box. (Guarded by
the `NamedPointerEquality` behavioral output test — same-pointer equality, two
distinct allocations, nil, `!=` and self-comparison, against Go.)

## Comparing two element addresses allocates nothing — `Ꮡelem`

Go's `&x[i]` is an interior pointer, so `&x[i] == &y[j]` costs nothing, and the standard library compares element
addresses on hot paths: math/big's `alias` and `addVW`, the crypto alias packages' `InexactOverlap`, regexp,
cryptobyte and syscall. `Ꮡ(x, i) == Ꮡ(y, j)` answers correctly (see above) but mints an element box per operand,
and a named slice or array wrapper boxes its header as well to reach the `IArray<T>` overload. When BOTH operands of
`==` or `!=` are element address-ofs, each renders as golib's `Ꮡelem` instead, which applies `Ꮡ`'s index check and
returns the element's identity as a value, an `ElementAddress<T>` (the backing storage and absolute index):

| Go | Before | After |
|---|---|---|
| `&z[0] != &x[0]` | `Ꮡ(z, 0) != Ꮡ(x, 0)` | `Ꮡelem(z, 0) != Ꮡelem(x, 0)` |
| `&x[0:cap(x)][cap(x)-1] == …` on a named slice | `Ꮡ(x.slice(0, cap(x)), cap(x) - 1) == …` | `Ꮡelem<Word>(x.slice(0, cap(x)), cap(x) - 1) == …` |
| `&p[1] == &s[2]`, `p` a `*[3]int` | `p.at<nint>(1) == Ꮡ(s, 2)` | `p.Ꮡelem<nint>(1) == Ꮡelem(s, 2)` |
| `&h.q[2] == …`, `h.q` a named array field of the receiver | `Ꮡ(h.q.Value, 2) == …` | `Ꮡelem(h.q.Value, 2) == …` |

A named slice wrapper gets the element type written (`Ꮡelem<Word>`) because C# type inference ignores the
wrapper's implicit conversion to `slice<T>`; a named array reaches `array<T>` through `.Value`. golib deliberately
has no `IArray<T>` overload of `Ꮡelem`: it would bind a wrapper by boxing it, which is the allocation this removes,
and it would make an explicit-type call ambiguous (CS0121) for a wrapper that converts to both kinds.

The rewrite is whole or nothing. `ElementAddress<T>` has no conversion to or from `ж<T>`, so a compare with only one
element address-of operand, a nil operand, `any(&x[0]) == any(&y[0])`, `(*T)(&x[0]) == &y[0]` and a `switch &x[0]
{ case &y[0]: }` all keep the boxed form; only parentheses are removed to find the operands. Element address-ofs
that reach their array through a box the converter publishes lazily (a named array behind a pointer or an escaped
local), a nested element (`&m[i][j]`), the receiver copy form and a captured box inside a lambda also keep the boxed
form. So does a compare with a slice or array operand in a function that declares anything named `elem`, or in a
package with a package-level `elem`: the converter names that variable's box `Ꮡelem`, and a bare `Ꮡelem(…)` call
would bind the variable instead of golib's method (CS0149). The pointer-to-array form `p.Ꮡelem<E>(i)` is a member
access and is unaffected, but it falls back with its partner.

`ElementAddress<T>` answers what `ElemRefBox<T>.Equals` answers, in the same order: every zerobase element is one
address, a native element is its address, and a managed element is its (backing, absolute index) pair. One answer
differs, in Go's favor: `Ꮡ` mints a `NativeBox<T>` for a native slice element, which compares false against the
element box a native array view hands out over the same address; two `ElementAddress<T>` values over one address
compare true. A zero-size element of a real array backing keeps its index under both (Go answers true there; see
[`GoZeroSizeFacts`](../../src/core/golib/GoZeroSize.cs)).

(Guarded by the `ElementAddressCompare` behavioral output test against Go, whose `AllocsPerRun` lines for a slice
and a pointer-to-array compare read 144 and 176 before the change and 0 after, and by GolibTests' `ElementAddressCompareTests`, which checks
`Ꮡelem(a, i) == Ꮡelem(b, j)` against `Ꮡ(a, i) == Ꮡ(b, j)` shape by shape, the index panics, and zero heap bytes
over 28,000 compares.)<!-- design and census: docs/phase4/DESIGN-element-address-compare.md -->

## A pointer's nilness and identity are STRUCTURAL — the `IsNull` / `IsNilPointer` split

`ж<T>` answers two different questions that a single predicate used to conflate, and the conflation was a defect *class*: `IsNull` was `m_isNull || m_val is null`, so it reported **true** for three unrelated things —

1. **THE nil pointer** (`m_isNull`: nil-constructed, or the canonical `NilBox`) — the only one that is actually nil;
2. **a real address whose reference-typed pointee is legitimately nil** — `&i` with `i == nil`, `new(any)`, a closure-captured `p *T` local (`ж<ж<T>>`). In Go these are ordinary non-nil addresses, and `*p` yields the nil *value* rather than panicking;
3. **a struct-field or array-element reference box** over a reference-typed `T` — `&s.next`, `&elems[i]` — whose storage lives in the referenced struct/array, leaving `m_val` an unused `default` that reads as null for any reference type. A perfectly valid address, misread as nil purely because of where its storage is.

`IsNilPointer` (`m_isNull`) is the STRUCTURAL predicate, and everything about pointer **identity** keys off it — equality, `GetHashCode`, `PointerOrderToken`, the reflection bridge's `IsNil`/`Elem`, and the dereference guard on `operator ~`. `IsNull` keeps only case 2 (case 3 is excluded structurally, as is a native address, for the same reason), and is consulted only where peeking at the value is the actual question: the strict `Value` getter, `PinnedBuffer`, and the `uintptr`/`void*` address conversions — where a reference-typed pointee has no reportable address at all, so `0`/`null` is the only answer the managed model can give, and for the value-typed pointees that actually cross into native code the two predicates coincide (`unsafe.Pointer`'s pointee is `uintptr`, so every `IsNull` in that class *is* the structural question).

Consumers of the structural predicate: `operator ~` (both the `ж<T>` and the `IPointer<T>` interface form) guard on the structural predicate and read `ValueSlot`, so `*p` on a real address whose pointee is nil yields nil — and a *field-reference* deref reads the field instead of throwing; `DerefOrNil`/`IsNilStandardPointer` likewise, so the pointer-walk re-alias hands back the **real** slot (a write through it persists) rather than the throwaway; and the reflection bridge's interface-routed slot read (`GoReflect.ReadPointerSlot` → `IGoReflectPointer.ReadReflectSlot`) and `deepValueEqual`'s cycle-detection `identityRoot` ask `INilPointer.IsNilPointer` instead of the value-peeking property (which would drop `&i`-shaped values out of cycle detection).

**Two identity rules follow from it.** (a) A standard heap box's identity is never *derived from the value it holds*: for a reference-typed `T` that would make two distinct boxes wrapping one referent compare **equal** — `&c == &d` **true** for two distinct `*int` variables holding the same pointer, `map[**int]V{&c: …, &d: …}` collapsed into a **single** entry, and a pointer's **hash mutating when its pointee is assigned**, so a key inserted while its pointee was nil could never be found again. A pointer's identity is its storage: a standard box *is* the storage, so it hashes and compares by its own identity, and `&x == &x` holds because an addressed Go variable is heap-boxed **once**. (b) Conversely, two boxes **aliasing the same native address** (`m_nativeAddr`) are the same pointer — a `uintptr` round-trip mints a fresh box each time, and Go requires `(*T)(unsafe.Pointer(p)) == (*T)(unsafe.Pointer(p))`.

This is golib behavior; the emitted code does not depend on it. (Guarded two ways, because the converter routes every reference-typed-pointee deref through `.ValueSlot` — verified with a 6-shape probe including generics — so `operator ~` is unreachable from converted Go and only golib-internal, hand-owned and reflection-bridge code takes it. The Go-expressible half is in the `PointerToNilPointerIdentity` behavioral output test: distinct-variable identity, `map[**int]` two-key distinctness, hash stability across a pointee assignment, and reference-typed field-reference deref + map keying — pre-fix `&c == &d` printed `true`, the two-key map held **1** entry, and the stable-key lookup read back empty. The unreachable half is in `GolibTests.PointerNilPredicateTests`, which drives `operator ~` (both forms), `DerefOrNil`, `ReadPointerSlot` through a hand-written stand-in for a generated named-pointer wrapper, and native-alias identity — 7 of its 10 assertions fail pre-fix.)

## Reading a pointer and taking a field pointer allocate NOTHING — the two costs hidden inside `ж<T>`

Go's `*p` and `&x.f` are free, and in go2cs neither allocates either. Each has a hidden cost inside `ж<T>` that the box must avoid, and the bill shows only where something counts it: `os.TestWriteStringAlloc` bounds `f.WriteString(s)` at **zero** allocations, and a byte-exact decomposition of that call (markers around every frame of `WriteString → File.Write → poll.FD.Write → syscall.Write`, arithmetic closing to the byte) found most of its cost in these two places, not in the defer machinery. <!-- Measured 2026-08-03 (r39-osalloc; the platform was not recorded): 9,184 B/call through the test pipeline, 9,208 under the standalone probe (which writes to its own file rather than the host's t.TempDir() one); 5,728 of it (62 %) in these two places; the defer frame for that shape 192 B (near 2 %). Record: docs/phase4/BOARD-next-validation-candidates.md, "r39-osalloc". -->

**1. `IsNull` must not box the whole pointee on every dereference — the larger share.** <!-- 4,760 B (52 %) of the probe's 9,208. --> `Value`'s standard-box branch guards on `IsNull`, whose last term is the value-peeking `m_val is null` (case 2 of the split above — a real address whose reference-typed pointee is legitimately nil). On an **unconstrained** type parameter `is null` compiles to `box !T; ldnull; ceq`, so a term that is constant-false for every struct `T` would still allocate *and memcpy* a full copy of the pointee, on every read. A pointer to a large record would pay its own size per dereference: `os.file` is several hundred bytes, and the write path walks eight `of()` links, each bottoming out in one of these. <!-- os.file measured at 592 bytes (platform not recorded). --> The term is guarded by a per-`T` `s_valueCanBeNull` (`!typeof(T).IsValueType || Nullable.GetUnderlyingType(typeof(T)) is not null`), computed from the type rather than by boxing `default(T)`, so type initialization allocates nothing either. The guard also makes the peek read the RIGHT storage: a `T` containing no references keeps its value in the pinnable `m_slot` and leaves `m_val` the unused default, so an unguarded `m_val is null` would answer for the wrong slot (every `ж<Nullable<T>>` would report nil — unreachable from converted code, since Go has no `Nullable`).

**2. `of(…)` must not mint the untyped accessor wrapper per CALL — the smaller share.** <!-- 968 B (11 %) of the probe's 9,208. --> `of<TElem>` stores an `object`-taking wrapper around the typed field accessor. The wrapper closes over nothing but that accessor, so it is a pure function OF it — and the accessor is a static method group, which the compiler already caches to a singleton. Minting the wrapper per call would buy a fresh display class plus a fresh delegate <!-- 88 bytes measured --> for a value identical every time, on every `&x.field`. It is memoized per accessor in a `ConditionalWeakTable`; the keys are weak, so an accessor that is genuinely per-call leaves no permanent entry. Pointer equality is unaffected — it compares the field IDENTITY token (the original accessor), not the wrapper.

The same two costs would otherwise be paid by every pointer read and every field address in every converted package. The rest of `os.File.WriteString`'s cost lies elsewhere: the `ж<T>` boxes themselves, the syscall seam's `unsafe.Pointer`/`heap` boxes, the defer machinery (the display class and delegate of each capturing defer) and the `unsafe.StringData` pin. <!-- Together these two took about two thirds of the cost out of os.File.WriteString; the row did not reach zero, and the arc for the remainder is recorded in docs/phase4/BOARD-next-validation-candidates.md. -->
<!-- At landing: 9,208 → 3,168 B/call (−65.6 %), probe and pipeline agreeing to the byte, the test printing `expected 0 allocs for File.WriteString, got 3168`. Remainder then: boxes 1,488 B (608 of it one ж<FD> whose inline m_val slot a field reference never used — ж<T> was then one class serving every box kind; it has since been split into per-kind classes, StandardBox/FieldRefBox/ElemRefBox/…, src/core/golib/ж.*.cs), the syscall seam 784 B, defer 192 B, the StringData pin 136 B. -->

Neither changes the emitted code. (Guarded by `GolibTests.PointerDereferenceAllocationTests`: four measured-byte assertions plus a semantics pair — three dereference shapes that must allocate nothing, and `of(…)` against a bare box of the same type, stated as a COMPARISON rather than a byte count so it survives any future change to `ж<T>`'s layout.) <!-- Neutered-fix readings at landing (platform not recorded): 528 B/deref for a 512-byte pointee, 288 B/deref for a reference-bearing one, 32 B/deref through a field-pointer chain, 200-vs-112 B/call for of(…) against a bare box. -->

## A pointer parameter whose every use is a dereference is a `ref` parameter — the ж-box ref-lowering

The emitted-form rule<!-- design: [`docs/phase4/DESIGN-zh-box-reduction.md`](../phase4/DESIGN-zh-box-reduction.md), §10.1/§10.3/§10.4 (internal record, unlinked 2026-10-26, OQ-1) -->: an **unexported package-level function's** pointer parameter whose every body use is a dereference (`*p`, `p.f`, `p[i]`, `range p`), a derived address feeding another lowered position (`&p.f` → a lowered argument), or a forward into another lowered position, emits as a C# **`ref T` parameter** instead of the boxed `ж<T>` — and every call site passes a `ref` expression instead of minting or carrying a box. A `ref T` argument is an alias into the caller's storage the GC tracks and updates, so no pinning, no box, no allocation, and writes through it land in the caller's storage by construction. The signature reads as Go's `*T`, `ref` reads as Go's `&`, and the entry deref preamble disappears because the parameter *is* the alias:

```go
func p224Sub(out1, arg1, arg2 *p224MontgomeryDomainFieldElement) { ... }
p224Sub(&e.x, &t1.x, &t2.x)
```

<!-- illustration: adapted, owed a real excerpt -->
```csharp
internal static void p224Sub(ref p224MontgomeryDomainFieldElement out1, ref p224MontgomeryDomainFieldElement arg1, ref p224MontgomeryDomainFieldElement arg2) { ... }
p224Sub(ref nonnil(ref e).x, ref nonnil(ref t1).x, ref nonnil(ref t2).x);
```

**What disqualifies (the whitelist argument — any use the classifier does not positively recognize keeps the box):** pointer identity or nilness (`p == nil`, map keys), escapes (returned, stored, captured by a closure or a defer/go argument frame), representation observations (`unsafe.Pointer(p)`, `uintptr(p)`, interface conversions, a method call ON `p`), re-pointing (`p = q`), and function-identity escapes (exported functions, func-value uses, `//go:linkname` registry membership, named pointer types, bodiless assembly stubs, declaration in — or a curated call from — a `[module: GoManualConversion]` hand-owned file). Blank/unnamed pointer parameters are never candidates (no uses, nothing to gain, and the boxed path owns the synthesized-name conventions). The fixed point is two-sided: a call site whose argument shape has no `ref` emission row (including the tuple-splat `f(g())` form) strips the position rather than dead-ending emission.

**The call-site emission rows** (each self-checks and falls back to the boxed emission wrapped `.DerefOrNull()` — total over classifier-admitted shapes without coverage ever being a soundness premise):

| Go argument | lowered emission |
|:--|:--|
| `&e.x` / `&p[i]` (base is a pointer's deref alias or a lowered `ref` param) | `ref nonnil(ref e).x` / `ref nonnil(ref p)[i]` |
| `&x.f` / `&s[i]` (value-rooted base: local, value param, global, slice) | `ref x.f` / `ref s[i]` — `nonnil` elided, the base cannot be null |
| `&x` (address-taken local/param/result — reverted or kept-box) | `ref x` (the plain local, or the entry ref alias into the surviving box — same storage either way) |
| a pointer variable/field/deref/assert (carries a box) | `ref (q).DerefOrNull()` — reads the box at CALL time, so a re-pointed pointer is never stale |
| a lowered `ref` parameter forwarded | `ref p` — it already is the ref |
| `(*T2)(&v.x)` (the named-array-wrapper reinterpret — the hoisted-temp rule) | `var ᴛ1 = nonnil(ref v).x.Value;` … `ref ᴛ1` — the wrapper's `Value` yields its `array<T>` header, a copy whose `T[]` backing is SHARED, so element writes flow through and whole-header writes are lost in both emissions equally (byte-parity with the old `Ꮡ((Ꮡv.of(…)).Value.Value)` form). Go requires identical underlying types for pointer conversions, so the wrapper family closes under `.Value` reads and single user-defined conversions; anything else (e.g. a named-SLICE reinterpret) keeps the boxed fallback |
| `&T{…}` composite literal | `var ᴛ1 = new T(…);` … `ref ᴛ1` — observationally identical to a distinct heap box, since a lowered callee can never compare, store, escape or convert the address |
| the literal `nil` | `ref ((ж<T>)default).DerefOrNull()` — binds the null ref; the callee's first use faults with Go's panic |

**Address-taken locals revert for free.** A local (or value parameter, or named result) whose EVERY address-connected use feeds a lowered position — directly, outside defer/go, outside any closure — loses its `heap()` box entirely: the declaration reverts to a plain local, removing **two** counted objects per unmanaged local (the box and its eager pinnable slot). Any surviving box use (a stored address, a closure crossing, a pointer-receiver method) keeps the box, and the lowered sites alias the same storage through the entry ref alias. The reversion also collapses the per-iteration loop-variable boxing scaffold where the loop var's address only feeds lowered positions (`ForVariants`).

**The nil rule.** Go panics eagerly at `&e.x` when `e` is nil — before the callee is entered. A naive null byref would instead let the callee run side effects Go never runs and let a callee `recover` catch a panic it can never catch. <!-- the design review's S-F1 third behavior --> Lowered field/element address formation over a *nullable* base (a pointer's deref alias — null exactly when the pointer is nil) is therefore eagerly checked by golib's `nonnil(ref e)` — one branch, zero allocation, throwing the exact panic `ж<T>.Value` raises — and elided where the base provably cannot be null (a value local/parameter/result, an addressed global's ref property). A plain nil pointer ARGUMENT (`f(q)` with nil `q`) still enters the callee and faults at first use, exactly as Go. Measured gc subtlety recorded with the guard: Go evaluates sibling function CALLS among the arguments in lexical order *before* non-call operands like `&e.x`, so "later arguments unevaluated" holds only for non-call operands.

**`defer f(&x)` / `go f(&x)` are boxed sites, categorically.** The defer/go machinery stores eagerly-evaluated argument values in a frame, and a managed `ref` cannot be stored there (the compiling alternative — a copy-box — silently loses writes) <!-- the review panel's 0-vs-7 refutation -->. The eager arguments keep the boxed emission, the statement always takes the temp-param lambda form (a `ref`-parameter method group cannot convert to `Action<…>`), and the thunk derives each ref at invoke time: `defer(ᴛ1 => setErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ);` — preserving Go's defer-time argument evaluation. An address flowing to a lowered position under defer/go keeps its box (the locals carve-out), and an address-carrying use of a candidate's OWN parameter inside a defer/go argument frame vetoes that parameter. <!-- the X2-defer-arg mirror -->

**A hand-owned function can take part.** A pointer that goes to `unsafe.Slice` keeps its box by the rule above. Where that costs much, a hand-written file declares the function with `ref` parameters and its name goes into the converter's list `refLoweringHandOwnRefs`; the calls then pass the place. The three row functions that multiply numbers of RSA's sizes are written so (`addMulVVW1024`, `1536` and `2048` in `crypto/internal/fips140/bigmod`):

<!-- source: src/core/crypto/internal/fips140/bigmod/nat.cs:920-922 -->
```csharp
        for (nint i = 0; i < nΔ4; i++) {
            T[(nint)nΔ4 + i] = addMulVVW1024(ref T[i], ref xLimbs[0], yLimbs[i]);
        }
```

The body must neither keep the place nor hand it on as a pointer. (Guarded by `TestHandOwnRefsAreDeclaredByRef` and `TestHandOwnRefsLowerWhateverTheBodyDoes`.)

**Determinism across emissions:** classification reads only the production package's own files — never `_test.go` — so the `-stdlib` and `-tests` emissions of production sources agree by construction (a white-box `export_test.go` func-value alias cannot un-lower what `-stdlib` lowered; unit-guarded).

Effect on `crypto/internal/fips140/nistec/fiat`: it transpiles with **no** `.of(` field-ref argument feeds, and the only `heap(` sites left are the fixed-size byte buffers of `Bytes`/`SetBytes`. <!-- At landing (Go 1.23 path crypto/internal/nistec/fiat): zero heap( and zero .of( sites, down from 158 address-taken locals and 56 field-ref argument feeds, per the design's §3.6 projection. At 1b101a3de: 0 .of( sites and 8 heap( sites (p224/p256/p384/p521.cs, two each). --> (Guarded by the `RefLoweredParams` behavioral test — write-through, forwarding chains, the mixed kept/reverted local, the defer/go carve-out in all three observable directions, the func-value exclusion — and `RefLoweredNilTiming` — the eager-panic differential in three nil spellings plus the deferred-fault half, all output-compared against `go run`. The classifier and its fixed point are unit-guarded in `refLoweringAnalysis_test.go`; the corpus-wide census instrument is `-ref-census`.)

## The lowered emission, row by row — the seven argument shapes in emitted code

The seven argument shapes, each with its emitted form and the golden that pins it. Every snippet is verbatim from a committed `.cs.target`; only the *current* form is stated here. <!-- The seven rows of [`DESIGN-zh-box-reduction.md`](../phase4/DESIGN-zh-box-reduction.md) §3.3, quoted through [`EXEMPLARS-a2-ref-lowering.md`](../phase4/EXEMPLARS-a2-ref-lowering.md), which carries the before/after pair and the history for each (internal records, unlinked 2026-10-26, OQ-1). -->

| # | Go argument | boxed emission | lowered emission | golden |
|:-:|:--|:--|:--|:--|
| 1 | `&e.x` — field of a deref'd parameter or receiver (a **nullable** base) | `Ꮡe.Ꮡx` — 1 box | `ref nonnil(ref e).x` | `RefLoweredParams`, `GenericReceiverFieldAddress` |
| 2 | `&x` — an address-taken local, value parameter or named result | `Ꮡx`, the `heap()` box minted at the declaration | `ref x` — the plain local; the box and its eager `T[1]` slot are gone | `ForVariants` |
| 3 | a pointer variable/field/deref/assert `q` — it carries a box | `q` | `ref (q).DerefOrNull()` — read at CALL time, so a re-pointed pointer is never stale | `PointerParamNilWalk`, `PointerFieldArrayElementAddress` |
| 4 | `&s[i]` / `&x.f` over a **value-rooted** base (local, value param, global, slice) | `Ꮡ(s, i)` — 1 box + 1 interface temp; `Ꮡx.Ꮡf` for the field form | `ref s[i]` / `ref x.f` — `nonnil` elided, the base provably cannot be null | `AddressOfParamWrite`, `PointerFieldArrayElementAddress` |
| 5 | `(*T2)(&v.x)` — a pointer conversion over a generated named-**array** wrapper | `Ꮡ((Ꮡv.of(…)).Value.Value)` — 2 boxes | hoisted temp: `var ᴛ1 = v.x.Value;` … `ref ᴛ1` | `NamedArrayWrapper` |
| 6 | a non-variable pointer expression — `&T{…}`, `new(T)`, any call result | `Ꮡ(new T(…))` / carries the returned box | hoisted temp, same shape as row 5: `var ᴛ1 = new T(…);` … `ref ᴛ1` | `RefLoweredParams` |
| 7 | the literal `nil` | `default` | `ref ((ж<T>)default).DerefOrNull()` — binds the null ref; the callee faults at first use | `GuardedNilPointerParamDeref` |

A lowered parameter forwarded into another lowered position is `ref p` — it already is the ref. Rows 5–7 share one justification: a lowered callee can never compare, store, escape or convert the address, so a caller-side temporary is observationally identical to a distinct heap box.

**Row 1 — the parameter *is* the alias, and it survives generic instantiation** (`GenericReceiverFieldAddress`; the callee's `ж<T> Ꮡp` box and its `DerefOrNull()` preamble are gone, and the caller's 128-byte-per-evaluation field box becomes free):

<!-- source: src/tests/Behavioral/GenericReceiverFieldAddress/main.cs:11, 14-18 -->
```csharp
internal static void setT<T>(ref T p, T val) { assign(ref p, val); }
…
public static void Set<T>(this ж<Box<T>> Ꮡb, T val) {
    ref var b = ref Ꮡb.DerefOrNull();

    setT(ref builtin.nonnil(ref b).v, val);
}
```

**Row 2 — an address-taken local comes home from the heap** (`ForVariants`; two counted objects per unmanaged local removed, and the per-iteration boxing scaffold of a labeled loop collapses to one plain loop variable):

<!-- source: src/tests/Behavioral/ForVariants/ForVariants.cs:9-96 -->
```csharp
nint i = 0;

while (i < 10) {
    f(ref i);
    i++;
}
…
internal static void f(ref nint y) {
    fmt.Print(y);
}
```

**Row 3 — the callee lowers, the call site unwraps** (`PointerFieldArrayElementAddress`; `c` comes from `.at(…)` indexing and so still carries a box — each function makes its own deal and the convention change composes across the boundary):

<!-- source: src/tests/Behavioral/PointerFieldArrayElementAddress/main.cs:19-24 -->
```csharp
internal static void bump(ref cycle c) { c.n++; }

internal static void viaParam(ж<rec> p, nint i) {
    var c = p.at(rec.Ꮡfuture, i);
    bump(ref (c).DerefOrNull());
}
```

The same row, dereferenced per call rather than bound once, is what keeps a **reassigned** pointer honest (`PointerParamNilWalk`, whose walk loop emits `advance(ref (Ꮡp).DerefOrNull())`); note also what does *not* lower there — a pointer escaping through a **return** keeps its box identity, so `advance`'s `(ж<node>, nint)` result is unchanged.

**Row 5 — two boxes become one temp** (`NamedArrayWrapper`; the wrapper's `Value` yields an `array<T>` header whose `T[]` backing is SHARED, so element writes flow through and whole-header writes are lost in *both* emissions equally — byte-parity, not a new behavior. Type-gated by `refConvPairingSupported` to the identical-underlying-array family; a string or numeric wrapper's value is a plain copy and keeps its identity box end to end):

<!-- source: src/tests/Behavioral/NamedArrayWrapper/main.cs:114-118 -->
```csharp
scal sm = new();
var ᴛ1 = sm.s.Value;
fromBytes(ref ᴛ1, 7);
var ᴛ2 = (nonMont)((sm.s).Value);
@double(ref sm.s, ref ᴛ2);
```

**Row 7 — a lowered parameter still accepts Go's `nil`** (`GuardedNilPointerParamDeref`; the synthesized argument binds a null box and defers the fault to the first actual use inside the callee, which is Go's "a nil pointer only panics when dereferenced" timing. `RefLoweredNilTiming` pins it against `go run`):

<!-- source: src/tests/Behavioral/GuardedNilPointerParamDeref/main.cs:7, 12, 22 -->
```csharp
internal static nint digits(nint @base, ref nint invalid) {
…
}
…
nint c2 = digits(10, ref ((ж<nint>)default).DerefOrNull());
```

**The counter-examples are guarded beside the lowered ones** (`RefLoweredParams`), so the boundary is itself under test: a parameter compared to `nil` keeps its box (its *identity* is observed); one used as a func value keeps it (a method group cannot close over a `ref`); a `defer`/`go` site keeps it and derives the ref at invoke time (`defer(ᴛ1 => bump(ref ᴛ1.DerefOrNull()), Ꮡresult, ref ᒐ);`); in-lambda call sites are uniformly boxed-fallback wrapped `.DerefOrNull()`; string/numeric wrapper reinterprets sit outside row 5's family; and a blank or unnamed pointer parameter is never a candidate.

## A parenthesized dereference is the same dereference — `*(p)`

The converter reads a dereference's operand through its parentheses, so `*(p)` takes every rule `*p` takes. This matters most for a ref-lowered or deref-aliased pointer parameter, whose `*p` is the alias itself. gnostic-models' jsonschema writer ranges over `*(array)`, with `array *[]*NamedSchema`; before, the parenthesized operand missed the parameter rule and fell to the generic accessor, which applied the box's `ValueSlot` to the already-dereferenced alias (`range((Δarray).ValueSlot)`, CS1061 with CS8130/CS8183 behind it). The name's own parentheses are [removed first](#parentheses-around-a-pointer-variable-change-nothing), so the output has none:

<!-- source: src/tests/Behavioral/DefinedMapAliasParenDeref/lib/lib.cs:62, 71 -->
```csharp
    foreach (var (_, pair) in range(Δarray)) {
…
    nint n = len(Δarray);
```

(Guarded by the `DefinedMapAliasParenDeref` behavioral test: `range *(array)` and `len(*(array))` beside an unparenthesized `range *array` on the same parameter; output-compared vs Go.)

## Pointer-typed globals and double-pointer walks (`&head`, `*pp`, `ValueSlot`)
A package-level global of **pointer type** whose address is taken — `var head *node` with `pp := &head` — is heap-boxed like any addressed global, yielding a **double box**: `ж<ж<node>> Ꮡhead`. Three rules make the classic linked-list walk (`for pp := &head; *pp != nil; pp = &(*pp).next { … *pp = n }`) faithful:

1. **One star is ONE deref.** `*pp` on a `**T` yields a `*T` — a single `.Value`/`.ValueSlot` hop, never two. <!-- history: an older arm added an extra .Value per pointer depth, double-dereferencing every single-star of a double-pointer field; runtime mheap.go's specialsIter walk failed CS0029 in both assignment directions. --> A genuine `**pp` is two nested `StarExpr`s, each contributing its own hop. Likewise a *field read through an explicit single star* on a `**T` — `(*outer.ptr).Value` — keeps the base pointer-typed after one star, so normal pointer-base field handling supplies the remaining auto-deref: `(~(outer.ptr.Value)).Value`.
2. **A deref whose *result* is still reference-like reads `ValueSlot`, not `Value`.** Go's `*pp` may legally yield nil (`*pp != nil` is the loop condition); only *dereferencing* that nil panics. golib's strict `Value` accessor nil-checks the slot, so a deref (or boxed-global property) producing a pointer/slice/map/chan/func/interface value routes through `ж<T>.ValueSlot` — the **identical real slot, without the check of the value it holds**; a `pp` that is itself nil has no slot, and panics there too — and reads *and writes* both persist: `pp.ValueSlot = n` lands in the original global storage. A deref producing a plain **value** keeps the strict `Value` (a nil `*node` deref must panic, as in Go). The boxed global's ref-property follows the same split: `internal static ref ж<node> head => ref Ꮡhead.ValueSlot;` for the pointer-typed global, `=> ref Ꮡg.Value;` for a value-typed one.
3. **`&global` on an addressed global is the identity box, never a copy.** `&allm` (where `var allm *m` is boxed) emits `Ꮡallm` — the existing box — not `Ꮡ(allm)`, which would heap-allocate a *copy* and silently disconnect writes. And `&(*pprev).alllink` (address of a field behind one explicit star) peels the star and goes through the field-box accessor: `(pprev.ValueSlot).of(m.Ꮡalllink)` (rule 2 — `*pprev` yields a pointer).
4. **`&p` of a pointer parameter or receiver boxes the parameter.** `func(head *node) { for pp := &head; … }` declares the variable at entry, `ref var head = ref heap(headʗp, out var Ꮡhead);`, in a declared function, a method and a function literal alike, so a store through `pp` re-points `head`. A parameter without a `&p` stays the pointer it arrives as. (Guarded by the `PointerParamAddressOf` behavioral test, whose `literals.go` holds the literals.)

The full emitted walk:

<!-- illustration: not converter output -->
```csharp
internal static ж<ж<node>> Ꮡhead = new StaticBox<ж<node>>(default(ж<node>));
internal static ref ж<node> head => ref Ꮡhead.ValueSlot;

for (var pp = Ꮡhead; pp.ValueSlot != nil; pp = (pp.ValueSlot).of(node.Ꮡnext)) {
    if ((~(pp.ValueSlot)).val == v) {
        pp.ValueSlot = (pp.ValueSlot).Value.next;   // *pp = (*pp).next — write lands in real storage
        ...
```

This is exactly the runtime's `allm`/`itabTable` shape (`for pprev := &allm; *pprev != nil; pprev = &(*pprev).alllink`). (Guarded by the `GlobalPointerWalk` behavioral test — ordered insertion, head/middle removal, and a method call through the pointer global, all via `**node` writes, output-compared against Go.)

## Capturing the address of a heap-boxed local in a closure
A local whose address is taken (`&m`) is heap-boxed: the converter emits `ref var m = ref heap(new T(), out var Ꮡm)`, where `Ꮡm` is the box and `m` is a `ref`-local alias of `Ꮡm.Value`. When a **function literal captures such a local and takes its address inside the closure**, the variable must be referenced through the box, not snapshot-copied. A C# `ref`-local cannot be captured by a lambda (CS8175), and a snapshot capture (`var mʗ1 = m;`) would be wrong twice over: it copies the *value* out of the box (so writes through the captured `&m` are lost), and the copy declaration is a statement that has nowhere valid to land when the literal sits in an expression position — e.g. a func literal passed as a **call argument** (`run(func(){ use(&m) })`) or a local initializer (`f := func(){ use(&m) }`).

So a heap-boxed local whose address is taken inside a lambda is marked *box-ref* and the snapshot is suppressed. The box `Ꮡm` is a plain local (a capturable reference), so the C# closure captures it by reference — matching Go's capture-by-reference semantics. Inside the closure the converter then renders every form through the box:

<!-- illustration: not converter output -->
```csharp
ref var n = ref heap(new box(), out var Ꮡn);
run(() => {
    set(ref (Ꮡn).DerefOrNull());   // &n → the box Ꮡn (set's pointer parameter is ref-lowered, so the call unwraps it)
    Ꮡn.Value.y = Ꮡn.Value.x + 1;   // value use of n → Ꮡn.Value
});
// &c.x (value struct field) → Ꮡc.of(box.Ꮡx)
```

This also covers `&m.field` (a value-struct field address inside the closure: `Ꮡm.of(box.Ꮡfield)`). The detection is scoped to the bare `&m` and value-struct `&m.field` forms (the ones with a box-ref emission form); an element address `&m[i]` keeps the existing snapshot path. The behavioral test `FuncLitArgCapture` guards the call-argument, value-use, field-address, and initializer cases.

## A capture that is WRITTEN after the capture point routes to shared storage, not a snapshot
Go closures share the ONE variable with the enclosing function. The value snapshot the converter uses for captured structs/arrays/slices/maps/chans (`var tʗ1 = t;` hoisted before the lambda, in-lambda references renamed to `tʗ1`) is therefore only *observationally* correct while **neither side writes the variable after the snapshot point**. Once anything does, the snapshot silently diverges — the program compiles and runs, with wrong values:

- a closure's writes land in a divorced copy: `bump := func() { t.total += 100 }` never affects `t` (probe-proven: Go 106, snapshot 6);
- body writes after the lambda's creation are invisible to a read-only closure: `get := func() int { return t.total }; t.total += 10` reads the stale copy (Go 15, snapshot 5);
- a **deferred** literal observes the variable's registration-time value instead of Go's final value (`defer func(){ fmt.Println(t.total) }(); t.total = 42` — Go 42, snapshot 5);
- two closures over one variable each get their own copy, so a writer and a reader stop communicating entirely.

The converter detects **written-after-capture** per variable during analysis (`varShareFacts`, one cached scan of the enclosing declaration) and routes such captures to shared storage. Writes counted, conservatively by syntax: an assignment or `++`/`--` whose target roots at the variable's own storage (`t = …`, `t.f.g = …`, array `a[i] = …` — but *not* through a deref, an implicit pointer deref `p.f = …`, or a slice/map element, which a snapshot copy shares anyway); a pointer-receiver method call on the variable held as a value (Go's implicit `&t`); a `for t = range` clause; a `return x` where the variable is a **named result** (Go assigns the results before the deferred calls run, so `defer func() { log(len(xs)) }()` followed by `return load(), nil` logs the length of what is returned; `return xs, nil` gives `xs` no new value and does not count); an explicit `&t` anywhere or an uncalled pointer-receiver method value (an **alias** — later writes through it are syntactically invisible, so it counts at any position, e.g. `p := &t; get := func(){…}; p.total = 50`); and any of these inside any func literal (the literal may run at any time). A plain body write counts only if positioned after a referencing literal or sharing a `for`/`range` loop with one (a later iteration's write follows an earlier iteration's creation).

The routing, by variable shape:

<!-- illustration: not converter output -->
```csharp
// Heap-boxed variable (escaping struct local, aliased int, …) → by-box (boxRefVars):
ref var t = ref heap<Tally>(new Tally(5, "s"), out var Ꮡt);
void bump() {
    Ꮡt.Value.total += 100;      // value use → Ꮡt.Value: writes the ONE box the body reads
}

// Unboxed variable (value parameter; slice/map/chan local, whose copy diverges on
// reassignment) → NATIVE C# capture — no snapshot, no rename; the display class
// shares the local exactly as Go shares the variable:
internal static void probeB1(Tally t) {
    void bump() {
        t.total += 100;          // captures the parameter itself
    }
    bump();
    t.total++;                   // 106, matching Go
```

This applies only to genuine **closure-body** references (a func literal's body, directly or as a go/defer statement's literal callee). A go/defer statement's non-literal callee/receiver expression and its call arguments keep their statement-time evaluation — `defer fmt.Println(t.total)` still prints the registration-time value, which IS Go's argument semantics. Read-only-after-capture variables keep the snapshot (observationally identical, zero churn — the vast majority of stdlib captures). A **loop-statement-defined** variable (for-init or range clause) also keeps it when nothing writes it after the capture in the same iteration: its per-lambda snapshot approximates Go 1.22's per-iteration variable, and a write in a later pass reaches the next iteration's variable, not this one. One written after the capture in the same iteration is shared (see [A loop variable written after capture in the same iteration is shared](labels-and-loop-variables.md#a-loop-variable-written-after-capture-in-the-same-iteration-is-shared)). A literal's own parameters/results are not captures and are excluded. (A `for`-init variable captured by closures gets Go 1.22's per-iteration copy through a carrier rewrite — see [For-clause variables are per-iteration](labels-and-loop-variables.md#for-clause-variables-are-per-iteration-go-122-loop-variable-semantics).)

The native route makes the emitted C# read exactly like the Go for the parameter case; the by-box route reuses the box-ref machinery above (including `ValueSlot` for inherently-heap locals: a captured slice that the closure reassigns emits `Ꮡs.ValueSlot = append(Ꮡs.ValueSlot, …)` against a materialized `heap<slice<T>>` box). (`bump` is only ever called, so it emits as a C# local function — see *A func literal that is only ever CALLED emits as a C# LOCAL FUNCTION* below; the routing is the same for a lambda.) (Guarded by the `ClosureWriteVisibility` behavioral test — probes covering boxed/plain × local/param × closure-writes/body-writes-after × plain/defer/go/IIFE/loop-created contexts, plus slice/map reassignment, alias writes, two-closure sharing, and the read-only/defer-argument/range controls that must KEEP snapshot semantics.)

**A NAMED RESULT routed to shared storage declares its box too.** The `defer func(){ hook(written, err) }()` idiom is exactly the written-after-capture shape above with the captured variable being a *named result* — Go's deferred closure must observe the FINAL named-result values. When the escape analysis marks such a result (an interface-typed result is blanket-marked the first time it is reused on a mixed `v, err := …` define; a value-type one when `&x` is taken), the render sites go through the box (`Ꮡerr.ValueSlot` inside the deferred literal), so the named-result declaration must declare that box too — a plain `error err = default;` would leave `Ꮡerr` undeclared (CS0103; internal/poll `SendFile`'s deferred `TestHookDidSendFile` is the corpus case <!-- the single error that skip-cascaded every os-dependent package, ~80 at the time -->). A box-backed named result (`identHasHeapBox`, the same gate plain locals use) declares the box, in three shapes:

- **No defer frame** (plain function, or a closure writing the result): the full escaping-local form at the declaration site — `ref var err = ref heap<error>(out var Ꮡerr);` — body and bare returns keep reading the plain alias, nested closures read/write `Ꮡerr.ValueSlot`. A value-type result with `&x` gets `ref var x = ref heap(new nint(), out var Ꮡx);`, making the write through `&x` visible to the bare return.
- **namedReturnDeferMode** (a function whose results are declared before the frame's `try`): the decls sit OUTSIDE the `try`, and the deferred closures that read them are lambdas, which cannot capture a `ref` local (CS8175) — so the outside line creates only the box (`heap<error>(out var Ꮡerr);`), the `try` re-derives the value alias inside (`ref var err = ref Ꮡerr.ValueSlot;`, exactly like a deref'd pointer parameter's `ref var fd = ref Ꮡfd.DerefOrNull();`), and the post-`finally` return reads through the box: `ᒐdone: return (written, Ꮡerr.ValueSlot, handled);` (internal/poll `sendfile_windows.cs`).
- **Func-literal sibling** (a literal with named results + defer + post-capture writes): same split, except the literal's body is itself a lambda conversion, so every in-`try` use already renders through the box — including the explicit-return rewrite's assignment targets (`(var v, Ꮡe.ValueSlot) = pair(n);`) — and the literal's trailing `return (w, Ꮡe.ValueSlot);` reads the box.

The box-read accessor follows the box-ref rule above: `.ValueSlot` for an inherently-heap or `unsafe.Pointer` result (reading the held reference is not a dereference), `.Value` for a value-type box. Results NOT escape-marked are untouched — `written` in the same defer stays a plain local captured natively by the C# closure, which already observes the final value. (Guarded by the `NamedResultDeferCapture` behavioral test — value + error named results logged by a deferred closure with post-capture writes and bare returns, the `&x` value-result, the func-literal sibling, and a non-defer closure write; output-compared vs Go, proving the deferred observation of FINAL values.) <!-- Stdlib footprint at landing: 12 functions across 10 files — internal/poll, net/http, go/parser, crypto/tls, internal/fuzz, debug/buildinfo, both go importers, net/textproto. -->

**A PARAMETER routed to shared storage declares its box too** — the third position of the same family (plain locals, named results, parameters). A parameter can be escape-marked without any capture-mode method call: a body-top-level mixed `:=` REDECLARES the parameter object (the spec's redeclaration rule includes the parameter lists when the block is the function body), so the define walker escape-analyzes it — and an interface-typed one is blanket-marked. When such a parameter is also captured by a closure and written after the capture point, the routing above sends it by-box (`Ꮡctx.ValueSlot` inside the lambda) — so the parameter prologue must declare that box, or the lambda names an undeclared one (CS0103): database/sql `beginDC`'s `ctx` (redeclared by `ctx, cancel := context.WithCancel(ctx)` after `withLock`'s closure captured it) and go/types `nify`'s `x, y` (swapped by `x, y = y, x` and redeclared by `xorig, x := x, Unalias(x)` after the trace defer captured them). `paramNeedsHeapBox` (and its func-literal analogue `funcLitHeapBoxParamIdents`) also fires for a box-ref-routed parameter, emitting the exact capture-mode form — the signature takes the incoming value as `ctxʗp` and the preamble declares `ref var ctx = ref heap(ctxʗp, out var Ꮡctx);` (inside the frame's `try` when the function has a frame, where the box is an ordinary capturable local). Body statements keep reading/writing the plain ref alias — the redeclare emits `(ctx, var cancel) = …` against it — so both sides hit the ONE box, and a deferred observer sees Go's FINAL values. The check rides the declaring-ident lookups, so a box-ref'd value RECEIVER (never `ʗp`-renamed by the signature paths) can never take the param form. (Guarded by the `WrittenCaptureParam` behavioral test — the beginDC redeclare shape, the nify deferred-observer shape (named result + defer frame), a closure-write read back by the body, the func-literal sibling, and an inherently-heap slice param; all output-compared vs Go.) <!-- Stdlib footprint at landing: exactly database/sql/sql.cs + go/types/unify.cs. -->

## A write that ENCLOSES the literal counts as written-after-capture — the self-recursive closure

The write scan above compares *positions*: a body write counts when it sits after a referencing literal, or shares a loop with one. Go's standard recursive-closure idiom defeats a pure position test, because the write **starts before** the literal it contains:

```go
var check func(uint32, []bool) bool
check = func(pc uint32, m []bool) (ok bool) {
	…
	ok = check(inst.Out, m) && check(inst.Arg, m)   // recurses through the variable
	…
}
```

The assignment statement's position is that of `check` on its left, which precedes the literal on its right — yet the RHS is evaluated *first*, so the store to `check` unambiguously happens after the literal exists. Scored as read-only-after-capture, the capture would take the snapshot path (`var checkʗ1 = check;` hoisted **above** the assignment) and every recursive call would invoke the still-**null** delegate: a `NullReferenceException` on the first recursion. In regexp's `makeOnePass` that is the entire ambiguity check, so `^.$` — and most of the package — would fail to compile. So the scan also counts a write whose syntactic extent *contains* a referencing literal (`w.pos < lit.pos < w.end`), which routes the capture to shared storage; `check` escapes, so it takes the by-box form and the recursion resolves against the box the assignment fills:

<!-- source: src/core/regexp/onepass.cs:326-476 -->
```csharp
ref var check = ref heap<Func<uint32, slice<bool>, bool>>(out var Ꮡcheck);
…
check = [GoFunc("makeOnePass.func1")] (uint32 pc, slice<bool> mΔ1) => {
    …
ok = Ꮡcheck.ValueSlot(inst.Out, mΔ1) && Ꮡcheck.ValueSlot(inst.Arg, mΔ1);
…
};
```

The same edge covers **mutually** recursive closures (`even`/`odd`, each literal enclosed by the write to its own name while reading the other), and it generalizes beyond closures: any write that evaluates a referencing literal as part of itself — `t.mutate(func(){ use(t) })` — counts. (Guarded by the `ClosureWriteVisibility` probes Q1/Q2 — a self-recursive sum and a mutually recursive parity pair; the pre-fix converter compiles both and nil-derefs at the first recursive call.)

## A nested closure's capture snapshot reads the enclosing closure's snapshot
When a heap-boxed **ref-local is used by VALUE** (its address is not taken) and captured by NESTED closures, it is not box-ref'd — it is snapshot-copied: the converter declares `var mʗ1 = m;` before the closure and the closure uses `mʗ1`, so the uncapturable `ref`-local `m` is never referenced inside the lambda. The snapshot chain must be threaded through each level. A capture generated for an **inner** closure that lands inside an **outer** closure's body must read the outer closure's snapshot, not the enclosing method's ref-local — the shape testing/fuzz.go's `run` closure has, capturing `fn := reflect.ValueOf(ff)` (a heap-boxed `reflect.Value`) and spawning `go tRunner(t, func(t){ … fn.Call(args) })` from inside itself, where the method-level `fn` is a ref-local uncapturable inside a closure (CS8175). The guard's own shape emits it:

<!-- source: src/tests/Behavioral/FuncLitArgCapture/main.cs:37-47 -->
```csharp
ref var p = ref heap<payload>(new payload(vals: [1, 2, 3, 4]), out var Ꮡp);
var @out = new channel<nint>(1);
var outʗ1 = @out;
var pʗ1 = p;
[MethodImpl(MethodImplOptions.NoInlining), GoFunc("nestedStructCapture.func1")] void outer() {
    var outʗ2 = outʗ1;
    var pʗ2 = pʗ1;
    goǃ([GoFunc("nestedStructCapture.func1.1")] () => {
        outʗ2.ᐸꟷ(pʗ2.sum());
    });
}
```

`pʗ1` is the outer closure's snapshot, taken before the outer closure, and the goroutine's snapshot `pʗ2` reads `pʗ1`, not `p`.

`generateCaptureDeclarations` finds the RHS by walking the conversion stack outward past pass-through levels (a `go`/`defer` statement's own `enterLambdaConversion`, which carries an empty rename map) to the first enclosing lambda that renamed the variable. It skips the capture's OWN owner state — `pendingCaptures` is shared across a function's lambdas, so an outer lambda's snapshot can be generated while converting an inner func-literal argument (`go dnsWaitGroupDone(ch, func(){})`, net/lookup.go), leaving the owner's state on the stack with a rename equal to the name being declared; adopting it would emit a self-reference `var fʗ1 = fʗ1;` (CS0841). <!-- Landing CNR: byte-identical corpus-wide except where a nested closure re-captures a heap-boxed local. --> Guarded by `FuncLitArgCapture` (a heap-boxed struct re-captured in an inner goroutine — CS8175 without the fix — and the `go f(x, func(){})` self-reference shape) and by `DeferValueFieldPtrReceiver` (a defer inside a lambda).

A **pointer (or other inherently-heap) local** captured by a closure that takes its address needs the box too, but reaches it by a different route. A local of an *inherently heap-allocated* type — a pointer, slice, map, channel, interface, or func — is already a reference, so it normally gets **no** heap box (the `convertToHeapTypeDecl` path returns nothing for such types). But when one is captured by a closure that takes its address (`mToFlush := &node{…}; run(func(){ prev := &mToFlush; … *prev = mToFlush.next })`), the closure needs a *shared* box so writes through `&mToFlush` inside it reach the outer function's storage. The converter detects this as the same *box-ref* mark used above (an inherently-heap local whose address is taken inside a lambda), and for a box-ref local it emits the heap box even though the type is inherently heap — `ref var mToFlush = ref heap<ж<node>>(out var ᏑmToFlush)` — so the box `ᏑmToFlush` (a `ж<ж<node>>`, i.e. a `**node`) exists for the closure to reference. Without it the closure would emit `ᏑmToFlush` for `&mToFlush` against a never-declared box (CS0103); a same-function `&ptr` with **no** closure takes the `Ꮡ(ptr)` copy form (a copy is fine there — no shared storage is needed).

Reading such a box needs care, because for a box-of-pointer the held value can legitimately be nil while the box itself is a real allocation. `Ꮡm` here is a `ж<ж<node>>` (a `**node`), so `Ꮡm.Value` reads the *held pointer value* — not a dereference of `Ꮡm` — and in Go reading `*(&p)` when `p` is a nil `*T`/slice/map yields the nil value, with no dereference and no panic. The strict `ж<T>.Value` getter (which panics on a null stored value by design, so a genuine `*p` on a nil pointer still throws) would wrongly panic on that read. So the converter emits the golib `ж<T>.ValueSlot` accessor for these box-of-pointer reads — identical to `.Value` but without the check of the held value, returning the *real* slot so reads and writes both persist (and unlike the retired `DerefOrNil`, which yielded a throwaway slot for a genuinely-nil box). `ValueSlot` is selected here for a box-ref **local** of inherently-heap type, and of `unsafe.Pointer`, a C# class whose nil is null too (a defined type over it is a struct and keeps `.Value`; behavioral row `NilUnsafePointerInClosures`); a deref'd pointer *parameter* reaches the same slot through `DerefOrNull()`, whose non-nil path IS `ValueSlot` — see [The THREE deref accessors of `ж<T>`](nil-and-zero-values.md#the-three-deref-accessors-of-жt--when-each-is-needed-and-how-the-converter-picks). The `heap(out …)` / `heap(target, out …)` helpers likewise return `ref pointer.ValueSlot`: a freshly allocated box is structurally non-nil, so the getter's nil check there is always spurious (identical to `.Value` for a value-type box; it just avoids a spurious panic when establishing the `ref var mToFlush = ref heap<ж<node>>(out var ᏑmToFlush)` alias). A genuine dereference of the held pointer (the second `.Value` in `ᏑmToFlush.ValueSlot.Value.v`) stays strict and still panics on nil — preserving Go's "panic ⇒ panic" semantics, and complementing the deliberate strict-`.Value` design at every genuine USE site. (Guarded by the `ClosureCapturedPointerAddress` behavioral test — a closure that takes the address of a captured pointer local, walks a linked list by reassigning *through* that address and mutating each node, with the outer function observing both the reassignment-to-nil and the persisted mutations, proving the box is shared rather than copied. Mirrors runtime's `trace.go` `mToFlush := allm; systemstack(func(){ prev := &mToFlush; … mToFlush = mToFlush.next })`, which failed CS0103.) <!-- ~4 CS0103 at the time. -->

A pointer-receiver method called **through a FIELD of such a boxed pointer local**, inside the closure, field-refs through the **held pointer**, not the box. The receiver of `c.flushGen.Store(…)` (runtime `mcache.go`'s `allocmcache`, inside `systemstack`) is taken via the &-machinery, and inside a lambda the box-ref address form substitutes the capturable box for the uncapturable ref-local alias. For a *value*-struct local (box `ж<T>`) and a deref'd pointer *parameter* (box `ж<T>` — the Go pointer itself) the bare box is the correct `.of()` receiver — but a boxed pointer LOCAL's box is `ж<ж<T>>`, one level above the `ж<T>` the field accessor projects from, and feeding it to `.of` fails inference (CS0411 — the one error that skip-cascaded every package behind `runtime` <!-- ~237 at the time -->). Such a base declines the bare-box form and falls through to the pointer-variable field arm, whose ident render reads the box the same way every other in-lambda value use does: `Ꮡc.ValueSlot.of(mcache.ᏑflushGen).Store(…)` — `.ValueSlot` because reading the held pointer out of the box must not nil-check (the dereference happens in `.of`, preserving panic semantics), and because that slot IS what the enclosing `ref var c = ref heap<ж<mcache>>(out var Ꮡc)` alias reads. When such a local is **named after its own type** (`gauge := newGauge()`), the accessor's owning-type name additionally qualifies with the package class (`Ꮡgauge.ValueSlot.of(main_package.gauge.Ꮡv)`): the enclosing `ж<gauge>`-declared local stays visible inside the lambda, so the bare type name binds the uncapturable ref-local (CS8175) with no identical-simple-name fallback — the declared type differs from the type name. (Guarded by the `ClosurePtrLocalFieldMethod` behavioral test — the `allocmcache` shape: a pointer local written inside a closure and immediately method-called through a value field, read back after the closure, plus the named-after-type variant; output-compared vs Go, proving the write-through and the field-method call both bind the one shared box.)

A **deref'd pointer parameter or pointer receiver** captured by a closure is box-ref'd the same way, even when only its *value* is used inside the closure (not its address). Such a parameter is emitted as the box `ж<T> Ꮡp` with `ref var p = ref Ꮡp.DerefOrNull()`, and the `ref`-local alias cannot be captured (CS8175). Inside the closure a value use becomes `Ꮡp.Value.field` and an address use `Ꮡp`, so the closure captures the box by reference — matching Go capturing the pointer. (Guarded by the behavioral test `PointerParamCapturedInClosure`; the runtime captures `*maptype` / `*m` parameters this way pervasively.)

A pointer **receiver** captured by a closure needs an extra step the parameter case does not: the box `Ꮡp` only exists if the method is emitted **direct-ж** (the box passed *as* the receiver, `this ж<T> Ꮡp`). A normal pointer-receiver method is `this ref T p` (a value-ref receiver, with the `ж<T>` companion generated separately), which has no box for the closure to reference. So "the receiver is referenced inside a function literal" is a **direct-ж trigger** — a fourth one alongside taking a field's address (`&p.field`), returning the receiver (`return p`), and using the receiver as a bare pointer value (`p.next = p`, `p != q`). Mirrors runtime's `func (p *_panic) nextFrame() { systemstack(func(){ … p.lr … }) }`. A closure parameter that shadows the receiver name resolves to a distinct object, so it does not falsely trigger the promotion. (Guarded by the `ReceiverCapturedInClosure` behavioral test — receiver captured by an immediately-invoked closure that reads/writes through it, by one that takes a field's address, and by one that is *returned* so the box must outlive the call.)

Once a method is direct-ж, its receiver is the box `Ꮡc`, but the deref'd value alias `ref var c = ref Ꮡc.DerefOrNull()` is what most uses see. When such a receiver is passed **whole** as a pointer argument — `stackcache_clear(c)` in `func (c *mcache) prepareForSweep()` — the argument must be the box `Ꮡc`, not the value alias `c` (a value cannot bind a `ж<mcache>` parameter → CS1503). A deref-aliased pointer *parameter* is already handled (it is an `identIsParameter`), but a direct-ж *receiver* is not a parameter, so the call-argument conversion recognizes it explicitly and emits the box. (Guarded by the `DirectBoxReceiverPassedWhole` behavioral test.)

The receiver placed whole into a **composite-literal element** whose field is a pointer — `func (f *_func) funcInfo() funcInfo { …; return funcInfo{f, mod} }` (runtime `symtab.go`; `funcInfo`'s first field is the embedded `*_func`) — needs the same box, and is itself a **direct-ж promotion trigger** (`bodyUsesReceiverAsPointerValue`'s composite arm): a boxless `ref` receiver has no `Ꮡf` to place in the field (CS1503). Once promoted, the composite renders the box through the existing pointer-field element machinery: `new ΔfuncInfo(Ꮡf, mod)`. Both positional and keyed elements trigger, gated on the **field's declared type being a Go pointer** (resolved positionally or by key from the composite's struct type — the element expression's own type is always `*T` for a pointer receiver): a receiver placed into an *interface*-typed field also typechecks in Go, but that emission compiles, and promoting for it would re-route every such method stdlib-wide (the field gate trims the audit only slightly — the shape is genuinely pervasive: <!-- first-cut audit 73 files, 68 with the field gate -->  go/types' Checker methods, net/textproto's dotReader{r: r}, zstd readers — every audited site the same signature+box re-routing) — its pointer-identity semantics are logged as a separate question. (Guarded by the `DirectBoxReceiverPassedWhole` extension — positional + keyed composites, identity verified by writing through the wrapped pointer and reading the original.)

The same composite arm also fires when the receiver is stored **as an element of a SLICE or ARRAY literal whose element type is a pointer** — `func (s *UserTaskSummary) Descendents() []*UserTaskSummary { descendents := []*UserTaskSummary{s}; … }` (internal/trace `summary.go`). Without promotion the boxless `ref` receiver renders the value alias `s` into a `ж<T>[]` slot (CS0029); once promoted direct-ж, the element renders the box: `slice<ж<UserTaskSummary>>([Ꮡs])` (and `[2]*T{s, other}` → `array<ж<T>>([Ꮡs, other])`, where the parameter `other` keeps its Go name). Gated on the **slice/array element type being a pointer** (the `*types.Slice`/`*types.Array` arms of `bodyUsesReceiverAsPointerValue`), mirroring the struct-field pointer gate. (Guarded by the `ReceiverPointerValue` extension — the receiver stored into a `[]*ring` and a `[2]*ring` literal, `chain[0]` identity verified by mutating through the stored pointer and reading back through the receiver.)

The same pointer-element boxing must also fire for an **ELIDED (type-inferred) nested composite** — the inner `{c}` of `[][]*Certificate{{c}}` (crypto/x509 `Verify`). The inner literal has no `Type` node; its inferred element type is `*Certificate`, and its sole element `c` is the deref-aliased `*Certificate` receiver. The typed composite path boxes a bare pointer-typed ident element (`argTypeIsPtr`), but the untyped-elided slice/array path rendered its elements with a **nil** context, so that treatment never ran and `c` emitted the value alias into a `ж<Certificate>[]` array (CS0029). The elided path supplies a context that boxes a bare pointer-typed ident when the element type is a pointer — `slice<ж<Certificate>>([Ꮡc])` — returning nil (unchanged nil-context rendering) when the element type is not a pointer or no element is a bare pointer ident, so non-pointer elided literals stay byte-identical. (Guarded by the `ElidedNestedPtrComposite` behavioral test — `[][]*Node{{n}}` where `n` is a pointer receiver.)

A **MAP** composite literal whose value or key type is a pointer boxes its element the same way — but through `convKeyValueExpr` (the `[key] = value` form), not the slice/array element loop above. `map[K]*T{k: c}` where `c` is a deref'd pointer parameter renders the value alias `c` into a `ж<T>` map slot (CS0029); the map-source branch of `convKeyValueExpr` sets the `isPointer` ident context for the VALUE when the map's declared element type is a pointer, so a bare-ident pointer value emits its box `Ꮡc` — `new map<@string, ж<node>>{["a"u8] = Ꮡa}`. A pointer-KEY map (`map[*T]V{c: 1}`) boxes the key the same way (`new map<ж<node>, nint>{[Ꮡa] = 1}` — the `ж<T>` dictionary key matches by box identity). Gated on the map's declared **element/key type being a pointer** (not an interface — an interface-valued map still routes through the interface conversion) *and* the element expr's own type being a pointer, so a value already rendered as a box (`&x`, a pointer local) is unaffected. (Guarded by the `MapPointerElementLiteral` behavioral test — a pointer-value map and a pointer-key map built from `*node` parameters, aliasing verified by mutating through a stored value and looking up by pointer-key identity.)

**Reassigning a pointer parameter to a new pointer.** A `*T` parameter that walks memory by reassignment — `bits = addb(bits, n)` (a `*byte` step in the runtime's bitmap scanners) or `p = p.next` (a list walk) — cannot write through its value alias: `ref var bits = ref Ꮡbits.DerefOrNull()` makes `bits` the pointed-to *value*, and a pointer RHS (`ж<byte>`) does not fit it (CS0266/CS0029). The reassignment instead repoints the **box** and re-aliases the value var — `Ꮡbits = addb(Ꮡbits, n); bits = ref Ꮡbits.DerefOrNull();` — reusing the same box-reassignment path that handles a direct-ж receiver's `r = r.prev` (the RHS already emits the box form). (Guarded by the `PointerParamWalk` behavioral test, a circular-list walk that reassigns the parameter and reads the pointed-to value each step.) Reassigning a *pointer local* (not a parameter) is unaffected — a local already holds the box.

**Copying a pointer parameter into a `var` copies the box.** `r := p` and `r = p` are Go pointer copies, and the assignment path renders the deref-aliased parameter as its box (`var r = Ꮡp;`). A `var` declaration copies the same way: `var current *Node = node` renders `ж<Node> current = Ꮡnode;` with the same pointer-copy context (`appendRhsPtrContext`). Without it the declaration bound the value alias, `ж<Node> current = node;` (CS0029), and so did the untyped `var r = p` and each name of `var x, y *T = a, b`. The copy is the same pointer, so `current == start` holds. A pointer *local* copies as itself. An interface-typed declaration already took the box through the interface conversion. (Guarded by the `PointerCopyWalk` extensions `depth` and `ends`: a typed copy walked to the end with its identity compared, an untyped copy, and a two-name spec, values vs Go.)
<!-- 2026-11-10, TS readiness C41: at master 38caf3558a the extension failed 5x CS0029. Census (go/types, tests included,
three GOOS): GOROOT has 5 var specs copying a pointer parameter, all into an INTERFACE-typed var, so none moves; the
behavioral corpus has 0 besides the new extension. -->

**A repoint inside a `for` clause keeps the pair in that clause, as one expression list.** A `for` INIT or POST holds no `;`, so the box-repoint and the re-alias cannot be two statements there. They are written as a C# expression list, which is legal in both clauses and accepts a `ref` reassignment — the tree-walker idiom `for n = n.Parent; n != nil; n = n.Parent` emits `for (Ꮡn = n.Parent, n = ref Ꮡn.DerefOrNull(); Ꮡn != nil; Ꮡn = n.Parent, n = ref Ꮡn.DerefOrNull())`, and a tuple repoint appends one re-alias per repointed parameter (`(Ꮡa, Ꮡb) = (Ꮡb, Ꮡa), a = ref Ꮡa.DerefOrNull(), b = ref Ꮡb.DerefOrNull()`). This is Go's order: the alias is current before the CONDITION runs, on a `continue`, and after the loop. The order is the rule, not a style choice — the post's re-alias was once injected as the first statement of the loop body, and a condition that reads through the pointer (`for ; p != nil && p.val < limit; p = p.next`) then read the PREVIOUS node through the stale alias and the program printed the wrong numbers with no diagnostic; the init wrote the two steps with nothing between them (CS1003). A post that is lowered out of the header (its arguments spill a multi-value call) closes the body with the pair as two statements, `Ꮡp = pick(ᴛ1, ᴛ2); p = ref Ꮡp.DerefOrNull();`, still ahead of the condition. (Guarded by the `PointerParamWalk` extensions `firstAtLeast`, `lastVal`, `after`, `initOnly`, `from`, `swapWalk`, `nested`, `spillWalk` and `spillSkip`, values vs Go, and by the `TestAPointerParameterRepointedInAForClauseReAliasesInThatClause` converter test.)

**A select receive repoints the box, too.** `case p = <-ch:` on a deref-aliased `*T` parameter (or a pointer receiver the method repoints) cannot receive into the value alias either: the `when` guard receives into the box and the clause body opens with the re-alias, the order an assignment takes — `case 0 when chᴛ1.ꟷᐳ(out Ꮡp): { p = ref Ꮡp.DerefOrNull(); …`, and `out Ꮡp, out ok` for the two-value form. The case used to bind the alias, `out p`, which handed a `ref node` slot to an `out ж<node>` (CS1503) and, had it compiled, would have written the received pointer over the caller's node. Inside a func literal the repointed parameter is its own box (see `closureRepointedPointerParams`) and the case receives into it with no re-alias; it used to emit `out p.DerefOrNull()`. (Guarded by the `PointerParamWalk` extensions `selectWalk`, `selectOk`, `selectSkip` (a `break` and a `continue` out of the clause), `hop` and `selectClosure`, values vs Go, and by the `TestSelectReceiveRepointsADerefAliasedPointer` converter test.)

**Reassigning the RECEIVER is itself a direct-ж trigger.** Go's pointer receiver is an ordinary local, so a method may repoint it to walk a structure — `func (s *fakeStmt) QueryContext(…) { for { …; if s.next == nil { break }; s = s.next } }` (database/sql's `fakedb_test.go`) — and the rebind is local to the callee. The emission is the receiver twin of the parameter case directly above (`Ꮡs = s.next; s = ref Ꮡs.DerefOrNull();`), and `visitAssignStmt`'s arm for it has existed as long as the parameter's — but it is reachable only through the box `Ꮡs`, which exists only when the method is emitted **direct-ж**. So the repoint is itself a trigger: a method whose receiver is repointed but which returns nothing, compares nothing to nil and takes no field address matches none of the other predicates, and without this one would keep the boxless `this ref T s` and assign a `ж<T>` into a `ref T` (CS0029). `bodyReassignsReceiver` is that trigger, matching by **object identity** so an inner `:=` that shadows the receiver's name — a different variable — does not promote the method. The trigger is invisible on the production corpus by construction: every stdlib method that repoints its receiver is *also* carried by a neighbouring predicate (`container/ring`'s `Move` and `go/types`' `LookupParent` return it; `math/big`'s `fmtX`, `net/http`'s `addBytes` and `time`'s two `(*Location)` lookups likewise already emit `this ж<T> Ꮡx`), which is why the gap first surfaced in a test file — and why adding the trigger moves no production emission. (Guarded by the `PointerReceiverRepoint` behavioral test — three methods that repoint the receiver to walk a list, one summing, one advancing a bounded number of steps and reading a field afterward, one *writing* through the receiver at every step so a stale alias would scale the head repeatedly; all deliberately free of every other trigger, with the caller's head pointer proven unmoved by the callee's rebind, output-compared vs Go.)

**A box accessor's qualifier names the class that DECLARES the type, which under `-tests` can be the bridge.** The accessor `Type.Ꮡfield` in `receiver.of(Type.Ꮡfield)` package-qualifies whenever a bare name could be shadowed (see [Field address of a collision-renamed heap-boxed local](#field-address-of-a-collision-renamed-heap-boxed-local-uses-the-raw-box-name)). For a type an internal `_test.go` declares, the production `<pkg>_package` class is the wrong qualifier — the white-box emission unit is the bridge (`<pkg>_internal_test_package`), so the reference resolves to nothing (CS0117). `database/sql`'s `fakedb_test.go` is the corpus instance and it is forced into the qualifying path: `type table struct { mu sync.Mutex; … }` sits beside `func (db *fakeDB) table(string) (*table, bool)`, so the *type* is Δ-renamed, and Δ-renamed always qualifies — every one of the six `t.mu.Lock()`/`Unlock()` sites would emit `sql_package.Δtable.Ꮡmu`. The qualifier resolves through `packageScopeClassName`, the same helper that already draws the production/bridge line for package-level *value* references, so both halves stay addressable from the one bridge file. Production conversions are unaffected by construction — outside `-tests` there is no class override and the helper returns the production class. (Guarded by the `TestTestVariantBoxAccessorNamesBridgeDeclaringClass` converter test, which asserts both directions: the bridge class appears and the production class does not.)

**Reassigning a captured pointer parameter inside a closure.** The repoint-and-re-alias above (`Ꮡp = …; p = ref Ꮡp.DerefOrNull();`) rebinds a `ref`-local. Inside a CLOSURE that captured the parameter that is illegal: the re-aliased value var is an ENCLOSING `ref`-local, and C# forbids referencing an outer `ref` local inside a lambda (CS8175 — crypto/x509 `buildChains`'s `considerCandidate` closure does `if sigChecks == nil { sigChecks = new(int) }` on the captured `*int` parameter). The box reassignment `Ꮡp = …` is legal (it writes the captured box field, hoisted to a closure field), so only the ref-local refresh is dropped inside a lambda:
<!-- source: src/core/crypto/x509/windows/verify.cs:785-788 -->
```csharp
if (sigChecks == nil) {
    sigChecks = @new<nint>();
}
sigChecks.DerefOrNull()++;
```
Outside a lambda the assignment is followed by `sigChecks = ref ᏑsigChecks.DerefOrNull();`; inside one that line is CS8175, so it is not emitted.
The suppression is sound because no LEGITIMATE re-alias ever occurs inside a lambda: a lambda's OWN pointer parameter is passed as the box `ж<T>` (never deref-aliased), and a heap-boxed value local is written THROUGH its box (`Ꮡb.Value = …`, never box-repointed).

**A pointer parameter that a func literal assigns takes no entry alias at all.** Dropping the re-alias inside the lambda is not enough by itself: the enclosing body still reads the entry alias, which goes on naming the OLD target once the closure has repointed the box. That was a silent wrong read, and an endless loop where the body walks a structure until a callback moves it (`for len(n.kids) > 0 { n.each(func(k *node) bool { n = k; return true }) }` re-read the root forever). Go has one variable, shared by the body and every closure, so such a parameter keeps its box as that variable: `closureRepointedPointerParams` collects every pointer parameter (and direct-ж receiver) that an assignment or range assignment inside any func literal targets — a closure, a deferred literal or a go-statement literal alike — and the declaration emits it with no alias, in the same Go-named form as a parameter whose alias is dead. Every value read goes through the box in the body as well as in the literal:
<!-- source: src/tests/Behavioral/PointerParamClosureRepoint/main.cs.target:21-32 -->
```csharp
internal static nint deepest(ж<node> n) {
    for (nint i = 0; i < 10; i++) {
        if (len(n.DerefOrNull().kids) == 0) {
            return n.DerefOrNull().val;
        }
        n.DerefOrNull().each([GoFunc("deepest.func1")] (ж<node> k) => {
            n = k;
            return true;
        });
    }
    return -1;
}
```
A value read takes the accessor the alias it replaces was declared with, the nil-deferring `DerefOrNull()`: a nil pointer stays legal to hold and to pass, so a pointer method called on it runs and faults at its own first dereference, as in Go (the strict `.Value` faulted at the read, before the method ran; `nilTag` guards it). Its non-nil path is the slot itself, so a pointee that is itself a reference (`*error`, `*[]T`) reads its held value even when that value is nil (`return e.DerefOrNull() == nil;`). A rebinding in the body itself keeps the alias: it re-aliases in the same statement, so the alias is current at every point the body can observe it. (Guarded by `PointerParamClosureRepoint` — a callback walk, a read, a write, a copy and a range assignment after a closure moved the parameter, a go-statement and a deferred literal that repoint it, a receiver repointed by a callback, `*error` and `*[]int` parameters, a nil argument passed to a nil-tolerant method and to one that prints before it dereferences, and a `goto` body walk as the control, output-compared vs Go — and by `ClosureReassignsPtrParam`, a closure that reassigns a captured `*int` parameter.)

**A range ASSIGNMENT into a pointer parameter is a repoint.** `for _, n = range n.kids` writes the parameter itself, so it takes the box and re-aliases after the assignment, as `n = …` does: `Ꮡn = vᴛ1; n = ref Ꮡn.DerefOrNull();` (inside a literal, or for a parameter a literal repoints, the box alone). It used to assign the `ж<node>` element into the value alias, CS0029. A range assignment into the RECEIVER is a direct-ж trigger for the same reason the assignment is (`bodyReassignsReceiver`). (Guarded by `PointerParamClosureRepoint`'s `rangeBody` and `lastKid`.)

The same repoint-and-re-alias applies when the parameter is reassigned **from a tuple** — `(left, x, idx) = binarySearchTree(x, idx, n/2)` (runtime `mgcstack.go`) or `pp, _ = pidleget(0)` (`proc.go`). Box-reassignment triggers that matched the RHS **element-wise** would never fire for a tuple *deconstruction* (one call RHS, several LHS) — the ж<T> tuple component would be assigned into the deref'd value alias (CS0029) — and element 0's raw expression type is the whole `*types.Tuple` (never a pointer). So the per-element RHS type comes from the call's result tuple, and the emitted form is the single-assign form verbatim: `(left, Ꮡx, idx) = binarySearchTree(Ꮡx, idx, n / 2); x = ref Ꮡx.DerefOrNull();` — the same nil-deferring re-alias every repoint takes (`(Ꮡpp, _) = pidleget(0); pp = ref Ꮡpp.DerefOrNull();`). The triggers are gated to a **reassigned** element: a `:=`-declared pointer element binds the tuple's ж<T> component into a fresh pointer local — which *is* the box — directly, and an inner `:=` local shadowing a parameter's name must not repoint the parameter's box (crypto/x509's `c, _, err := …cert(i)`). (Guarded by the `PointerParamNilWalk` extension — a nil-compared tuple-reassign walk plus a reassign-then-mutate-through probe, values vs Go.)

**Assigning `nil` to the parameter itself is a box repoint, not a write to the pointee.** Both triggers above gate on the RHS being *pointer-typed*, and the untyped `nil` literal has no type of its own — so on its own `p = nil` would miss them, render against the deref'd **value** alias, and emit `p = default`, which **zeroes the pointed-to struct** while leaving the box `Ꮡp` non-nil: the caller's `!= nil` would still pass and it would walk a wiped-out object. This is regexp's `makeOnePass`, whose `p = nil` (the "not one-pass after all" bail-out) would hand `compileOnePass` an `onePassProg` with an **emptied `Inst` slice** instead of a nil pointer — an index-out-of-range in `cleanupOnePass` on every pattern the one-pass analysis rejects, which is most of them. A nil RHS is treated as pointer-valued whenever the corresponding target is pointer-typed, so it takes the ordinary repoint-and-re-alias form (nil-DEFERRING, as every repoint is):

```go
// regexp/onepass.go — makeOnePass
if !check(pc, m) { p = nil; break }
…
if p != nil { for i := range p.Inst { p.Inst[i].Rune = onePassRunes[i] } }
```
<!-- illustration: not converter output -->
```csharp
if (!check(pc, m)) {
    Ꮡp = default; p = ref Ꮡp.DerefOrNull();  // the POINTER goes nil; the pointee is untouched
    break;
}
…
if (Ꮡp != nil) { foreach (var i in range(p.Inst)) { p.Inst[i].Rune = onePassRunes[i]; } }
```

A pointer **local** assigned nil is unaffected — a local already *is* the box, so `p = default` is correct there. (Guarded by the `PointerParamNilWalk` extension `dropIfShort` — nils the parameter, returns it, and the caller then proves the original node's value survived; the pre-fix converter compiles it and reports a non-nil result with a zeroed pointee.)

**Nil-terminated walk.** A pointer-parameter walk that stops at a nil terminator — `func sumList(p *node) int { for p != nil { total += p.val; p = p.next } }` — needs two extra pieces, *modeled together*:

1. **Compare the box, not the value alias.** The loop guard `p != nil` must emit `Ꮡp != nil` (the box). Each binary operand's pointer context is otherwise taken from the *other* operand's pointer-ness, and `nil` is not a pointer type — so the param would convert in value form (`p != nil`, comparing a `node` struct value, the wrong thing). The converter forces the box form for a deref'd pointer *parameter* in a `==`/`!=` comparison. This is safe only for a parameter: a pointer *local* is already the box, and forcing it would emit a non-existent `Ꮡlocal`.
2. **Nil-deferring re-alias.** On the final step `p.next` is nil, so `Ꮡp = p.next` repoints the box to nil; re-aliasing through the plain `Ꮡp.Value` getter would then throw a nil-pointer dereference before the guard is re-checked. The deref/re-alias instead routes through the golib `ж<T>` extension `Ꮡp.DerefOrNull()`, which binds `Unsafe.NullRef<T>` when the box is nil — legal to HOLD, faulting only on USE — rather than throwing at the bind. The entry alias uses it too, so an empty-list call (`sumList(nil)`) binds without faulting at entry.

<!-- source: src/tests/Behavioral/PointerParamNilWalk/main.cs:13-22 -->
```csharp
internal static nint sumList(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    nint total = 0;
    while (Ꮡp != nil) {
        total += p.val;
        Ꮡp = p.next; p = ref Ꮡp.DerefOrNull();
    }
    return total;
}
```

`DerefOrNull()` is **not** a substitute for a genuine dereference: reading or writing `*p` on a nil pointer (`~Ꮡp` / `Ꮡp.Value`) still panics, preserving Go semantics — and so does a read THROUGH the bound null ref, which is the whole point. Neither piece needs a predicate: piece 1 (the box-form comparison) is a property of the expression, and piece 2 is what EVERY pointer entry alias and repoint emits, because a repoint is not a dereference in Go and a nil argument is not an error in Go (see *A pointer PARAMETER is nil-deferring for exactly the reason a receiver is*). <!-- history: both were once gated on the body nil-COMPARING the parameter, which covered the reassigned walk above and a nil-testing body invoked with a literal-nil argument (`defer closeIt(nil, 3)` → `p == nil`), at the cost of a shared default(T) slot that let an unguarded deref of an actually-nil argument read a silent zero where Go panics. --> (Guarded by the `PointerParamNilWalk` behavioral test — a nil-terminated sum, a mutate-through-the-parameter pass, and an empty-list call — plus `DeferTypelessReturns`' deferred nil-argument call. `PointerParamWalk` covers the never-nil circular walk.)

A **package-level global** referenced inside a closure is *not* captured at all — it is a C# static, accessed live. A value snapshot (`var gʗ1 = g`) would copy the struct (so `&gʗ1` has no box → CS0103, and writes through the global from inside the closure would be lost) and is semantically wrong, since Go reads/writes the live global. For an address-taken (heap-boxed) global the closure references the static box `Ꮡg` directly — a method call routes as `Ꮡg.method()` and a field address as `Ꮡg.of(T.Ꮡfield)`. (Guarded by `GlobalCapturedInClosure`; the runtime does this in every `systemstack(func(){ … mheap_ … })`.)

## A func literal that is only ever CALLED emits as a C# LOCAL FUNCTION
A C# lambda that captures anything allocates **two** heap objects every time the lambda expression is evaluated: a display class holding the captured variables, and a delegate bound to it. That is charged per call of the *enclosing* function, whether or not the closure is ever invoked. <!-- 88 bytes for the two-word case, measured (platform not recorded). --> Go allocates neither when its escape analysis proves the closure does not outlive the frame, which is why `time`'s `TestUnmarshalTextAllocations` asserts `want 0 allocs`, and why `parseRFC3339`'s `parseUint := func(…)` was charged to that row. <!-- 88 of the row's 216 bytes. -->

A `name := func(…){…}` whose variable is **only ever the callee of a call** is therefore emitted as a C# *local function* instead:
<!-- illustration: not converter output -->
```csharp
//  Go:   ok := true
//        parseUint := func(s bytes, min, max int) (x int) { … ok = false … return x }
var ok = true;
nint /*x*/ parseUint(bytes sΔ1, nint minΔ1, nint max) {
    nint x = default;
    …
    ok = false;          // the SAME `ok` — both sites are rewritten to one struct-closure field
    …
    return x;
}
nint year = parseUint(s[0..4], 0, 9999);
```
Roslyn compiles a local function that is never converted to a delegate with a **by-ref struct closure**: the captured variables move into a struct that lives in the enclosing frame and is passed as a hidden `ref` parameter. There is still exactly one storage location per captured variable — the enclosing method's own uses are rewritten to the same field — so sharing, write-visibility and the capture-snapshot machinery are all unchanged. Only the heap objects are gone. The result type is rendered by the same helper `visitFuncDecl` uses, so a named Go result keeps its `/*x*/` comment and a local function reads exactly like a declared one; a single-return literal keeps the expression-bodied collapse (`byte num2(slice<byte> bΔ1) => …;`).

**The "only ever called" proof is what keeps that compilation available**, not a convenience: converting a local function to a delegate anywhere makes Roslyn fall back to a heap display class, and a local function has no value form to give a store, a return, an argument or a comparison in the first place. Every reference other than the declaring occurrence must be a call callee — which also subsumes reassignment (`f = …` is a non-call use of `f`) and address-taking, so the emitted name can never be required as a first-class value. Three further gates: the statement must be a `:=` **define** with one LHS ident and one RHS literal (a mixed `f, err := …` re-use records the name in `Uses`, not `Defs`, and binds no fresh object); it must be in statement position, since a local function is a declaration and cannot sit in a `for`/`if`/`switch` init clause; and the enclosing function declaration must be known (a literal inside a package-level `var` initializer is left alone).

A literal that **defers or recovers** is no bar: its frame is an ordinary local of the local function, declared in the local function's own body like any other, so the whole shape stays allocation-free —

<!-- source: src/tests/Behavioral/LocalFunctionEmission/main.cs.target:78-88 -->
```csharp
[GoFunc("p6.func1")] nint /*r*/ guard(nint n) { nint r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("p6.func1.1")] () => {
        var e = recover(); if (e != nil) {
            r = -1;
        }
    }, ref ᒐ);
    if (n < 0) {
        throw panic("negative");
    }
    r = n * 2; goto ᒐdone;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return r; }
```

Go's two-step recursion idiom (`var f func(int) int; f = func(int) int {…}`) is an ASSIGN, not a DEFINE, so it is not this shape at all and keeps the lambda — correctly, since the recursive reference reads `f` as a value. (Guarded by the `LocalFunctionEmission` behavioral test: the `parseUint` shape with a named result and a mutated capture, the expression-bodied collapse, a struct-and-array capture mutated through the local function, two nested levels, and the deferring/recovering literal above — plus four negative controls, one per disqualifying reason: value use, reassignment, the recursion two-step, and argument position. The golden pins the emitted form; the stdout comparison against `go run` pins the capture semantics.)

## A variable DECLARED INSIDE a closure is not captured BY it
The escape analysis heap-boxes a local when something *outside* its frame can reach its storage; a closure is one such route, because the emitted C# serves the shared variable through a `ж<T>` box. The closure arm of that analysis skips an object whose declaration lies inside the literal: matching on any mention of the object lexically inside a function literal's body would treat a literal's own local as if the literal closed over it, since for a variable declared *there* that mention is its own declaration. Without the skip:
<!-- illustration: not converter output -->
```csharp
//  Go:   testing.AllocsPerRun(100, func() { var t Time; t.UnmarshalText(in) })
Δtesting.AllocsPerRun(100, () => {
    ref var tΔ1 = ref heap(new Δtime.Time(), out var ᏑtΔ1);   // ← a box, and ᏑtΔ1 is never used
    tΔ1.UnmarshalText(inʗ1);
});
```
The box `ᏑtΔ1` would be **referenced nowhere in the emitted body** — `UnmarshalText` is a `this ref Time` extension, which binds the variable directly — while the identical two statements written outside a closure emit a plain `Δtime.Time tΔ1 = default;`. With the skip, the emission is that plain local. <!-- That box was the other 128 of time's 216 bytes. -->

The narrowing direction of an escape rule is the dangerous one — an under-box drops writes silently — so the proof is stated rather than assumed. Go scoping puts a literal's own local out of reach of every other frame, so there is nothing for a shared box to make visible; and every route by which such a local can *still* genuinely escape is decided by an arm that walks the **whole enclosing function body**, literal bodies included: `&x` / `&x.f` / `&x[i]` (the address-of arm), a pointer argument (the call arm), a `go`/`defer` use (their own arms), a capture-mode method call, and a pointer-receiver **method value** — Go's `(&x).M` written without the `&`. None of them is lost. The skip also keeps descending rather than stopping, so a literal **nested** inside the skipped one — which does close over the variable — still gets its own turn through the arm and still marks the escape.

(Guarded by the `ClosureLocalNoHeapBox` behavioral test. Five of its eight probes are the boxes that must SURVIVE, one per escape route, and each writes through the escaping alias and reads the value back so an over-narrowed rule prints a wrong number rather than merely emitting a different shape; the two positive probes are the pointer-receiver-method and copy-only shapes that emit plain locals. Its N3 probe is the nesting case, and it is also the interaction test with the local-function rule above: the nested literal is emitted as a local function and captures the surviving box.)

## Capture-mode methods called through a value field of the receiver
A pointer-receiver method that takes the address of one of its own fields (`func (c *Counter) Add(d int32) int32 { return bump(&c.n, d) }`) is *capture-mode*: it is emitted with the heap box **as** its receiver (`this ж<Counter> Ꮡc`) so `&c.n` can field-reference the real storage as `Ꮡc.of(Counter.Ꮡn)`. When another struct embeds such a type as a **value field** and drives it through that field — `func (f *Flag) Incr() int32 { return f.c.Add(1) }` — the call needs a `ж<Counter>` aliasing the real `f.c`. The enclosing method is therefore itself promoted to capture-mode (direct-ж), and `f.c.Add(1)` is emitted as `(&f.c).Add(1)`:
<!-- illustration: adapted, owed a real excerpt -->
```csharp
public static int32 Incr(this ж<Flag> Ꮡf) {
    return Ꮡf.of(Flag.Ꮡc).Add(1);   // f.c.Add(1) — nested field-address box
}
```
The nested `Ꮡf.of(Flag.Ꮡc).of(Counter.Ꮡn)` chain resolves each level through `ж<T>.Value` (which honors a parent that is itself a field/array reference), so writes land on the real embedded field rather than a copy. A plain (non-capture) value method called through the same field — `f.c.Get()` — is left as a normal `f.c.Get()` value call.

This field-address routing applies only to **value** fields. When the field is itself a **pointer** — e.g. cpuProfile's `log *profBuf`, accessed as `cpuprof.log` where `cpuprof` is a heap-boxed global — its C# value is *already* a `ж<profBuf>` box, so a direct-ж method binds to it directly: `cpuprof.log.close()`. Taking the field's address (`Ꮡcpuprof.of(cpuProfile.Ꮡlog)`) would double-box to `ж<ж<profBuf>>` (CS1929). The heap-boxed-receiver routing recognizes that a field selector or indexed element whose own type is a Go pointer is already a box and skips the `&`-machinery for it. This discriminates a pointer *field* of a boxed global (already a box) from a deref'd pointer *parameter* (`s` in `s.Prev()`, a value alias whose box is `Ꮡs`): the latter is a bare identifier, not a selector/index, so it is correctly still routed through `Ꮡs`. The same exclusion applies when the pointer field is reached through a pointer **local** rather than a boxed global — `s := sl.mspan; s.gcmarkBits.bytep(…)` where `s` is a `*mspan` local — which otherwise routed through the pointer-local-field address path (`s.of(mspan.ᏑgcmarkBits)`); the field value `(~s).gcmarkBits` is already the `ж<gcBits>`. (Guarded by the `PointerFieldOfBoxedGlobal` behavioral test, covering both the boxed-global `cpuprof.log.write`/`.close` form and the pointer-local `s.log.push` form; runtime exercises both pervasively, e.g. `mspan.sweep`.)

The same applies when the value field belongs to a **package global** rather than a receiver — `ctrl.total.Add(5)` where `var ctrl controller` and `total` is a field of one of the runtime's own atomic types (for `sync/atomic` see [below](#a-syncatomic-method-takes-the-field-in-place)). The method's box address goes through the field-address machinery, `Ꮡctrl.of(controller.Ꮡtotal).Add(5)`, not a bare `Ꮡ` prefix on `ctrl.total` (which would bind to the box variable `Ꮡctrl`, whose value type has no `total` member → CS1061). This is the form runtime uses pervasively for `gcController`, `sched`, `memstats`, etc. The **method call itself** triggers heap-boxing the global: when a pointer-receiver method is called on a (possibly nested) value field of a package value global, the escape pass marks that global address-taken so its box exists — the call site needs the box even when the global is never explicitly `&`-addressed elsewhere. This is gated on the method being ж-only (a pointer receiver): a same-package method known to be capture-mode, **or** any pointer-receiver method whose package's capture-mode set is not locally available — the latter covers cross-package atomic methods (`func (x *Uint32) Store`), which are likewise emitted with only a box receiver, so a plain value/ref of the field cannot bind them (CS1929). The walk to the global root bails at any pointer hop (a field reached through a pointer already has a real address and is handled by the pointer-local / receiver paths), so a receiver/parameter field such as `f.c` is never disturbed. (Guarded by the `AtomicValues` behavioral test's global-atomic-field case; runtime exercises this for `prof.signalLock`, `trace.seqlock`, `scavenge.gcPercentGoal`, etc.)

It also applies when the receiver is an **indexed element** of such a field — `trace.stackTab[i].dump()` (boxed global) — where the element's address goes through the box-field accessor: `Ꮡ(trace.stackTab, i).dump()` for a slice field, or `Ꮡtrace.of(T.ᏑstackTab).at<E>(i).dump()` for an array field. The same routing covers an indexed element of an array/slice reached through a **pointer** — `bh.Value[i].Load()`, where `bh` is a pointer and the element is an atomic value — emitted `bh.of(T.Ꮡval).at<E>(i).Load()`. This is gated on the called method being **direct-ж** (a box receiver): an ordinary `ref` method binds to an addressable element directly, so it is left as `container[i].method()` and only a direct-ж method (which truly needs the box) is routed — avoiding needless churn on the common case. (Guarded by the `IndexedElementDirectBoxMethod` behavioral test — a direct-ж method on an array-element-through-a-pointer-parameter, with mutation persistence verified; runtime hits this on `mprof`'s `bh.Value[i].Load()`/`.StoreNoWB()`.)

A capture-mode method called on a **value local of an inherently-heap type** — a named *slice*/*map*/*chan* — also forces the box, which `identHasHeapBox` otherwise refuses. An inherently-heap type is already a reference, so a var of it is normally *not* boxed even when it "escapes" (the escape pass marks every inherently-heap local escaping and returns early). But a capture-mode pointer-receiver method — internal/trace/internal/oldtrace's `orderEventList` (a named `[]orderEvent`) with heap.Interface `Push`/`Pop` that forward the receiver to `heapUp(h, …)`/`heapDown(h, …)` — is emitted with a `ж<orderEventList>` receiver, so a plain value cannot bind it (CS1929 — `var frontier orderEventList; frontier.Push(…)`). The escape pass therefore records the capture-mode reason **in that inherently-heap early-return branch** (the only place these vars are seen, before the general address-of scan), and `identHasHeapBox` honors it — emitting `ref var frontier = ref heap<orderEventList>(out var Ꮡfrontier)` so the calls route `Ꮡfrontier.Push(…)`/`Ꮡfrontier.Pop()` through the box. A named slice/map/chan with no capture-mode method called on it stays unboxed (already a reference — no churn). (Guarded by the `NamedSliceCaptureMethod` behavioral test — a named-slice value local with `*stack` `push`/`pop` that forward the receiver to helpers, mutated and read through the same box, output-compared vs Go.)

A capture-mode method called on a **value PARAMETER** boxes the parameter **at entry** — go/format's `format(…, cfg printer.Config)` calling `cfg.Fprint(&buf, fset, file)`, where `(*printer.Config).Fprint` is transitively direct-ж (its body calls the defer/recover-wrapped `fprint` on its own receiver), so its only emitted receiver form is the box `ж<Config>` and the raw value parameter cannot bind it (CS1929 ×2). Parameters are deliberately **never** fed through the full escape analysis, so the escape pass runs only narrow, named parameter checks (`markCaptureModeBoxedParams`) rather than the general escape walk — this one being `bodyCallsCaptureModeMethodOn`, the same predicate the local-var arms use. (The companion check for a plain `&param` is `objectAddressTaken` — see [An address-taken VALUE PARAMETER heap-boxes too](multi-assignment.md#an-address-taken-value-parameter-heap-boxes-too).) For a marked param the **signature renames the incoming value to the `ʗp` form** (the variadic-prologue rename convention) and the parameter preamble declares the boxed alias:

<!-- illustration: not converter output -->
```csharp
internal static (slice<byte>, error) format(…, printer.Config cfgʗp) {
    ref var cfg = ref heap(cfgʗp, out var Ꮡcfg);
    …
    cfg.Indent = indent + indentAdj;        // body writes hit the boxed storage…
    var err = Ꮡcfg.Fprint(…);               // …the same storage the callee mutates through the receiver
```

Entry-time boxing is the load-bearing choice: Go auto-addresses the parameter (`cfg.Fprint(…)` ≡ `(&cfg).Fprint(…)`), so a body write **before** the call (`cfg.Indent = …`) must be seen by the callee, and the callee's writes through the receiver pointer must be seen by the rest of the body — while the **caller's** argument stays untouched (by-value parameter). A call-site `Ꮡ(cfg)` copy-box compiles but silently drops the callee's writes for the rest of the function. An ARRAY param folds its Go by-value clone into the box init (`ref var b = ref heap(bʗp.Clone(), out var Ꮡb);` — the plain `b = b.Clone();` preamble line is skipped), and an inherently-heap-typed param records the capture-mode box reason exactly like the value-local arm above. Beyond this trigger and the address-taken one, a param that leaks into `identEscapesHeap` some other way — a mixed `data, pc, line := …` define re-uses the param object, so the define walker escape-analyzes it (debug/gosym's `slice`) — keeps its unboxed emission (`paramNeedsHeapBox` re-verifies the predicate against the declaring ident). <!-- Whole-stdlib reconvert diff at landing: exactly go/format's internal.cs changed, nothing else. --> (Guarded by the `CaptureModeValueParam` behavioral test — a defer-promoted direct-ж method plus a transitively-promoted one called on a value parameter, with a pre-call write observed by the callee, callee writes read back after, and the caller's copy proven untouched, output-compared vs Go — and by the `CaptureModeValueParamLib`/`CaptureModeValueParamUser` cross-package pair mirroring the format→printer shape: a foreign `Config` value param, `Fprint` → defer/recover `fprint` transitive promotion, trace accumulation across two calls proving write-visibility through the foreign `ж<Config>` extension.)

When the same function **also contains a func literal or defer that references the boxed parameter**, the in-lambda references must route **through the box** — the capture analysis marks such a param box-ref (the same arm family as a deref'd pointer parameter, whose `ref var p = ref Ꮡp.DerefOrNull()` alias shares the exact shape). The boxed param's Go name is a `ref`-local alias, which a C# lambda cannot capture (CS8175), and the general capture-snapshot fallback (`var tʗ1 = t;` before the lambda) compiles but **divorces the closure from the boxed storage** Go shares between the closure and the direct-ж callee: a closure read misses the callee's writes through the receiver pointer, a closure write is invisible to the callee, and a deferred closure observes entry-time values instead of return-time state. With the box-ref mark, a closure read emits `nint get() => Ꮡt.Value.total;` (a local function — `get` is only ever called), a closure write `Ꮡt.Value.total += 100;`, and a deferred observer `defer(() => { (result, log) = (Ꮡt.Value.total, Ꮡt.Value.log); }, ref ᒐ);` — the box `Ꮡt` is a plain `ж<T>` local, captured by reference, so every reference (body, closure, callee) hits the one boxed storage, matching Go's one-parameter-variable semantics. A **deferred direct-ж method value on the param itself** (`defer t.Add(n)`) routes through the box (`defer(Ꮡt.Add, n, ref ᒐ)`), binding the receiver address at defer time exactly like Go. The composition is user-code-facing. <!-- Whole-stdlib reconvert diff at landing: zero files — no stdlib function composed a capture-mode-boxed param with a closure. --> (Guarded by the `CaptureModeParamClosure` behavioral test — four compositions with write-visibility checks in both directions: a closure read that must see the callee's later write, a closure write the callee must observe (and vice versa), a deferred closure reading return-time state, and a deferred method value whose writes a sibling deferred observer reads; each output-compared vs Go, with the caller's copy proven untouched. Under the pre-fix snapshot emission all four compiled and produced wrong values.)

Entry-time boxing extends to a **function literal's own value parameter** — otherwise `f := func(t Tally, m int) {…; t.Add(m); …}` would render the raw `Tally` value against `Add`'s only `ж<Tally>` receiver form (CS1929). The escape pass marks literal params with the same one-narrow-predicate check as declaration params (walking `FuncLit` nodes **before** the define walk, so a mixed `t, y := …` re-use cannot pre-empt the verdict; a leaked-but-not-capture-mode param keeps its unboxed emission via the same declaring-ident re-verification). The literal's signature takes the incoming value under the `ʗp` name and its **first block statement** is the boxed re-declaration — the exact preamble form, injected before the single-return collapse (which it thereby suppresses, correctly keeping the body a block):
<!-- illustration: not converter output -->
```csharp
(nint, @string) f(Tally tʗp, nint m) {   // only ever called, so a local function
    ref var t = ref heap(tʗp, out var Ꮡt);
    t.total++;                    // body writes hit the boxed storage…
    Ꮡt.Add(m);                    // …the same storage the callee mutates
    return (t.total, t.log);
}
```
This applies uniformly to every literal form: an assigned literal, a call argument, a `defer func(t Tally) {…}(x)` / `go …` argument-passing target (each deferred/goroutine run boxes its own copy at entry), and — unlike the variadic prologue, which excludes them — an **IIFE**, whose names-only parameter list emits the `ʗp` name so the rebinding composes with the delegate cast. A literal with both a variadic tail and a boxed param stacks the two `ʗp` prologues (variadic slice first, matching the declaration preamble order). A **nested closure** over the literal's boxed param takes the box-ref route (never a value snapshot, which compiled but orphaned the callee's writes — `var tʗ1 = t; tʗ1.Add(9)` lost both directions of write-visibility), while the literal's **own body** keeps the plain ref-alias renders above (`t.total++`, not `Ꮡt.Value.total++`): a box-ref var whose declaring literal is the lambda currently being converted renders plain, since its box and alias are locals of that very lambda — only genuinely nested lambdas read through the box. This is user-code-facing. <!-- Whole-stdlib reconvert diff at landing: zero files — no stdlib literal called a capture-mode method on its own value param. --> (Guarded by the `CaptureModeFuncLitParam` behavioral test — assigned, IIFE, deferred-argument, nested-closure, and variadic-composition shapes, each with write-visibility checked in both directions and the caller's copy proven untouched, output-compared vs Go.)

And it applies when the field belongs to a **pointer local** — `h.s.inc()` where `h` is a `*holder` local and `inc` has a pointer receiver. A pointer local holds the box `ж<holder>` directly, so the value `~` dereference of the field (`(~h).s`) is an rvalue; the `this ref` method needs an addressable receiver (CS1510 on the generated `ref`). The field's box address is taken instead — `h.of(holder.Ꮡs).inc()` — binding the `ж` overload. (A pointer *parameter* is deref-aliased to a value, so `p.s.inc()` already works without this and is left alone. This is the form runtime uses for `(*c).gp.set(…)` / `.cas(…)` in coro.)

Finally, the same rvalue problem occurs when the field belongs to a pointer reached through *another field* — `o.h.wait.add(…)` where `o.h` is a `*holder` field and `wait` is a value (atomic) field. `o.h` dereferences to an rvalue, so `(~o.h).wait` is not addressable. The receiver is routed through the box-field accessor `o.h.of(holder.Ꮡwait)`, which aliases the **real** field storage — *not* a `Ꮡ(value)` copy, which compiles but silently boxes a copy so the atomic write is lost (a behavioral bug, not a compile error). Both the explicit address form (`&o.h.wait`) and a pointer-receiver method call on the field are routed this way. This is deliberately scoped to a base that is itself a *field selector*: a bare-ident base is the method's own receiver or a deref'd pointer *parameter* (both emitted as an addressable `ref`, so `f.c.Get()` binds directly — routing them through `&` would emit `Ꮡf.of(…)` but a value-ref receiver has no `Ꮡf` box) or a pointer *local* (handled above). (Guarded by the `AtomicFieldThroughPointer` behavioral test — a mutate-then-read proves the real field is updated, not a copy; runtime exercises this for atomic fields reached through pointer chains such as `sgp.g.selectDone.CompareAndSwap` and `gp.m.mLockProfile.recordLock`.)

The base may also be a pointer **rvalue** — a pointer-returning **call** (`getg().schedlink.set(…)`, `q.tail.ptr().schedlink.set(…)`, `Δp.chunkOf(ci).scavenged.setRange(…)`, `getg().m.p.ptr().wbBuf.get2()`) or a pointer **element index** (`batch[i].schedlink.set(…)`). Go auto-derefs the pointer to reach the value field, so the converter renders the read as `(~rvalue).field`; the `~` deref is an rvalue, so a pointer-receiver method on it cannot bind (`CS1510` on the generated `ref`). Unlike a deref-aliased *parameter* (whose box is `Ꮡp`) or a *field* deref (handled above), the call/index value **already is** the `ж<T>` box, so the receiver is materialized straight through it via the box-field accessor — `getg().of(g.Ꮡschedlink).set(…)`, `batch[i].of(g.Ꮡschedlink).set(…)` — never a `Ꮡ(value)` copy (which would lose the write). The routing is scoped to a base that is **not** an ident and **not** a field selector (those are the param/receiver/local/field cases above) and is **not a type conversion**: a conversion `(*T)(p)` renders as a C# *cast* (`(ж<T>)(uintptr)(…)`), a low-precedence form on which a trailing `.of(…)` would mis-bind to the inner operand, so a pointer-reinterpret keeps its existing `Ꮡ(…)` form (the runtime-unsafe reinterpret seam). (Guarded by the `PointerRvalueFieldReceiver` behavioral test — a pointer-receiver method on a value field reached through a returning call, a method-call chain, and a pointer-element index, each with write-through verified; runtime exercises this for `guintptr.set` via `getg()`/`batch[i]`/`q.tail.ptr()`, `pallocData.setRange` via `chunkOf`, and `wbBuf.get2`/`discard` via `getg().m.p.ptr()`.)

**A TYPE-ASSERTION base is a pointer rvalue too.** <!-- history: added 2026-07-31. --> The shape list
that admits a base into that box-field routing enumerates ident / selector / call / index / star, and a
type assertion is none of them — so without its own arm `&c.(*UDPConn).conn` (net `udpsock_test`,
reaching the promoted `conn.Write` through an asserted `PacketConn`) would drop to the `Ꮡ(value)`
copy-box fallback and name a `.conn` member that `ж<UDPConn>` does not have (**CS1061**; had it bound,
it would write into a copy). The list is
about C# **precedence**, not about which node kinds have happened to come up: a base whose rendering is
postfix chains `.of(…)` cleanly, and a type assertion always renders as the postfix `c._<ж<UDPConn>>()`,
which *is* the box. Only the type-CONVERSION `CallExpr` stays excluded, for the cast-precedence reason
stated above. `exprIsValueFieldOfPointerRvalue`, the sibling predicate that decides the *routing*,
accepts a type assertion through its default arm — so the two agree rather than one
routing a shape the other could not render. <!-- This was the address-of copy-boxing family's next
uncovered base shape; each fix in that family covers one base shape, so the next uncovered one is worth
looking for. --> (Guarded by the
`PointerRvalueFieldReceiver` extension — `iface.(*node).s.set(55)`, with the write read back through
the original pointer.)

It has a **second consumer**: `compress/flate`'s `flate_test.go` reaches `dict.availWrite()` through an
asserted `*decompressor`, which the copy-box fallback would serve as a copy —

<!-- illustration: not converter output -->
```csharp
Ꮡ((~r._<ж<…decompressor>>()).dict).availWrite()                      // copy
r._<ж<…decompressor>>().of(…decompressor.Ꮡdict).availWrite()         // the real field
```

— and a copy survives there only because `availWrite` is a **read**. That is this family's signature
exactly: the copy gives the right answer until someone writes through it. <!-- Found by the validated
sweep in an already-banked package; compress/flate re-validated at its banked 64/64 with the corrected
emission. -->

The bare-ident-base exclusion above holds **only for `ref` methods** (which bind on the addressable value alias directly). A **direct-ж** (box-receiver) method — `func (s *scavengeIndex) find(…)` and the like, emitted with a `ж<T>` receiver — needs the *box*, so calling it on a value field-chain rooted at a deref-aliased pointer **parameter or (direct-ж) receiver** is `CS1929`: `Δp.scav.index.find(force)` (root `p`, a `*pageAlloc` receiver), `mp.trace.seqlock.Load()` (root `mp`, a `*m` parameter), `h.userArena.readyList.remove(s)`. These are routed through the box-field accessor too — `Ꮡp.of(pageAlloc.Ꮡscav).of(pageAlloc_scav.Ꮡindex).find(force)` — never a `Ꮡ(value)` copy (which would lose an atomic write). The `&`-machinery recurses through the value field-chain to the param/receiver box: `&Δp.scav.index` builds `Ꮡp.of(…).of(…)`, where the box base is the **raw** parameter name (`Ꮡp`, not the shadow-renamed `ᏑΔp` — a deref param `p`→`Δp` is `ref var Δp = ref Ꮡp.DerefOrNull()`, box `Ꮡp`). The routing is gated to direct-ж so a `ref` method on the same chain keeps binding directly (no churn); a receiver root additionally requires the *enclosing* method to be direct-ж (only then does its receiver box `Ꮡrecv` exist). (Guarded by the `FieldChainBoxReceiver` behavioral test — a direct-ж method on a value field-chain rooted at a pointer parameter and at a direct-ж receiver, both with write-through verified; runtime exercises this pervasively for `scavengeIndex`/`mSpanList`/`timers` methods and `m.trace` atomic fields.)

For the **receiver-root** case, the enclosing method only *becomes* direct-ж through the capture-mode pre-pass's transitive fixpoint: a pointer-receiver method that calls a direct-ж method on a value field-chain of its own receiver — `func (p *pageAlloc) free(…) { … p.scav.index.free(…) }` — is promoted to direct-ж so its receiver box `Ꮡp` exists for the routing above. This detection walks the **full** value field-chain `recvName.f1.…fn.method` (every hop a value, non-pointer field), not just one level: `p.scav.index.free(…)` roots `free` at the receiver `p` through two value fields (`scav`→`index`). A one-level chain (`b.u.Load()` on an embedded atomic) is the simplest case; the walk covers any depth. A pointer field anywhere in the chain stops the walk — that subexpression is already a box and roots the call elsewhere (the pointer-field paths above), so it must not trigger promotion. The promotion is transitive: once `pageAlloc.free` is direct-ж, its caller `func (h *mheap) freeSpanLocked(…) { … h.pages.free(…) }` is in turn promoted (it calls a direct-ж method on `h.pages`), and so on up the call graph until a root holding the value through a real box/pointer. (The multi-level receiver-root promotion is covered by the `FieldChainBoxReceiver` test's `deep.bumpDeep` case — `d.mid.c.inc()`, a direct-ж `inc` on a two-level value field-chain of a receiver with no other direct-ж trigger, write-through verified; runtime exercises it on `pageAlloc.free`/`freeSpanLocked`.)

### A `sync/atomic` method takes the field in place

The methods of `sync/atomic`'s `Bool`, `Int32`, `Int64`, `Uint32`, `Uint64`, `Uintptr` and `Value` have a second form that takes the value by `ref`, and none of them keeps its receiver. So a call of one on a field needs no address object: it is written as in Go, and works on the field itself.

<!-- source: src/tests/Behavioral/AtomicFieldInPlace/main.go:58-60 -->
```go
func (s *server) hit() int64          { return s.stats.hits.Add(1) }
func (s *server) hitNext() int64      { return s.next.stats.hits.Add(1) }
func through(s *server) int64         { return s.stats.hits.Add(1) }
```
<!-- source: src/tests/Behavioral/AtomicFieldInPlace/main.cs.target:64-66 -->
```csharp
internal static int64 hit(this ж<server> Ꮡs) { return Ꮡs.stats.hits.Add(1); }
internal static int64 hitNext(this ref server s) { return s.next.stats.hits.Add(1); }
internal static int64 through(ж<server> s) { return s.stats.hits.Add(1); }
```

The field may hang off a pointer (a receiver, a parameter, a local, a field or a call result) or a package variable, through any number of direct value fields. The first field is the generated property on the pointer, which answers it at Go's offset even where the pointer points into C memory. The rest of the path uses the C# layout of the struct values it goes through, so one with a managed field in it (a string, a pointer, a map) keeps the address object: `Ꮡs.Ꮡmixed.Ꮡuses.Add(1)`. A receiver or a parameter is read through its ref alias, `rw.readerCount.Add(1)`, when its own struct has no managed field.

The object also stays for a local struct variable, a slice or array element and a promoted field; for a method value and for a `go` or `defer` of the method, which outlive the statement; and for `atomic.Pointer[T]`. `Mutex` takes the field in place only behind a receiver or a pointer parameter, because `Lock` can park. (Guarded by the `AtomicFieldInPlace` behavioral test and by `TestAtomicFieldCallTakesTheFieldInPlace`.)

## `unsafe.Alignof` / `unsafe.Offsetof` name a TYPE, resolved through `go/types`
Go defines `Sizeof`, `Alignof` and `Offsetof` against the **static type** of their operand — and never
evaluates that operand (all three are compile-time constants for any type of non-variable size). golib
matches that shape: `Alignof(Type, string? fieldName = null)` and `Offsetof(Type structType, string
fieldName)` take a `System.Type`, so the converter has to turn the Go operand into a type argument.

It does that from `go/types`: **`unsafe.Alignof(x)` emits `@unsafe.Alignof(typeof(T))`** for `T` the
C# rendering of the operand's static type — one rule for *every* operand shape, because Go's
`Alignof(s.f)` is the required alignment of the **field's own type**, which is exactly what golib's
two-argument overload resolves to anyway. **`unsafe.Offsetof(s.f)` emits `@unsafe.Offsetof(typeof(S),
"f")`**, where `S` comes from `types.Selection.Recv()` with any implicit pointer dereference stripped,
and a *promoted* field becomes the sum over its embedding chain, since Go measures it against the operand's
own struct: `unsafe.Offsetof(d.B)` with `B` in the embedded `Embedded` emits
`(@unsafe.Offsetof(typeof(S<K>), "Embedded") + @unsafe.Offsetof(typeof(Embedded), "B"))`. golib answers each step, and `Alignof`, from
the Go layout `Sizeof` and `reflect` use (guarded by `GenericUnsafeLayout`, over the type arguments of a generic type). The field name is the emitted identifier with any keyword escape removed,
since reflection sees `@out` as `out`.
<!-- 2026-12-22 (lane R, Go's test/fixedbugs/issue53137.go): the promoted form had measured against the declaring struct,
     and each step read the CLR's layout through Marshal.OffsetOf. Guarded by UnsafeOperations (offsetof.go). -->

Reading the shape off the **converted C# text** instead (splitting on `.`) would mistake any dotted
*rendering* for a selector: a conversion operand renders with a leading cast, so `unsafe.Alignof(uint32(0))`
would become `(uint32)0.GetType()`, which C# parses as `(uint32)(0.GetType())` (CS0030). `.GetType()` is
also the wrong instrument on its own terms — it reports the **dynamic** type of a boxed or interface-typed
operand where Go uses the static one, and it evaluates the operand, which Go does not.
<!-- history: the shape was once derived by splitting the converted C# text on `.`; that was the sole build
blocker on crypto/md5 (its benchmarkSize alignment probe), read a ж dereference Ꮡx.Value as struct Ꮡx with
field Value, and rejected a two-level cpu.X86.HasAVX outright. unsafe.Sizeof was unaffected: it emitted the
generic @unsafe.Sizeof(x). --> Guarded by the `UnsafeOperations` behavioral
test, extended with a conversion operand, an index operand, a selector through a pointer, a two-level
selector, and a field whose name is a C# keyword; all output-compared vs `go run`.

**This shape is the FALLBACK, not the normal path** — expression sites fold to the constant (next
section), and only a variable-size operand still reaches the `typeof(T)` emission.

## `unsafe.Sizeof` / `Alignof` / `Offsetof` FOLD to a constant at expression sites
Go computes all three at compile time from the operand's **static type**, never evaluates the operand,
and yields a **typed `uintptr` constant** for any operand type of non-variable size. *Declaration*
sites emit that constant — `internal static uintptr offsetX86HasAVX => /*
unsafe.Offsetof(cpu.X86.HasAVX) */ 66;` in `runtime/cpuflags.cs`. **Expression sites emit the same
form**, so one Go construct has one behavior:

```go
var hdr Header32
data := make([]byte, unsafe.Sizeof(hdr))
// …
f.Type = Type(bo.Uint16(data[unsafe.Offsetof(hdr.Type):]))
```
<!-- source: src/core/debug/elf/file.cs:358-362 -->
```csharp
var data = new slice<byte>((nint)(/* unsafe.Sizeof(hdr) */ (uintptr)52));
…
f.Type = (Type)bo.Uint16(data[(int)(/* unsafe.Offsetof(hdr.Type) */ (uintptr)16)..]);
```

The value comes from `go/types`, which folds against the `types.Sizes` for the **loaded target
`GOARCH`** — the Go compiler's own layout rules — so the emitted number is what the *Go* program
computes, not a measurement of the emitted C#. The literal keeps its `uintptr` type because Go's
constant is typed: a bare number would let `uadd := unsafe.Sizeof(*t)` infer C# `int`, and an `int`
*variable* has no implicit conversion to golib's `uintptr` struct (`internal/abi`'s `FuncType.InSlice` hands
it to a `uintptr` parameter — CS1503). The cast is inert everywhere else: C#'s constant-expression conversion
would have bound a bare literal anyway, and a cast binds tighter than every binary operator, so no site
needs extra parentheses.

Three things this fixes, beyond removing a reflection call from a construct Go settles at compile time:

- **A latent throw.** golib's `Sizeof` rides `Marshal.SizeOf<T>`, which **throws** for a non-blittable
  `T` — and a converted Go struct is non-blittable as soon as it holds a `slice<T>`, `@string`,
  interface, or `ж<T>` field. `debug/elf`'s `Header32` holds an `array<byte>` (a `byte[]` inside), so
  its `unsafe.Sizeof(hdr)` answered **56** where Go says 52 (a 4-byte-too-long header read), and the
  reader's own `Section`/`Prog` — embedded struct + `io.ReaderAt` + `ж<SectionReader>` —
  **throw** `ArgumentException: … cannot be marshaled as an unmanaged structure`. <!-- At Go 1.23,
  runtime.mapiterinit's unsafe.Sizeof(hiter{})/goarch.PtrSize != 12 guard sat in front of every map range,
  and hiter holds four ж<…> fields; Go 1.24's swiss-table maps removed it. -->
- **Semantic fidelity.** A reflection answer measures the *CLR-marshalled* layout, which differs from
  Go's whenever golib's field representation differs — `string` is 16 bytes in Go/amd64, `@string` is a
  managed struct. `debug/elf` uses these values as **on-disk format offsets**; they must be Go's.
- **Promoted fields.** Go measures `unsafe.Offsetof(e.count)` against the **operand** struct: with
  `count` at 8 inside an embedded `Padded` that itself sits at 8, the answer is **16**. The reflection
  form could see only one hop of the embedding chain; `go/types` folds the whole path.

A **variable-size** operand still emits the run-time form (with a converter warning naming the site),
because Go itself does not fold it: since Go 1.18 the operand may be **type-parameter-typed**, and the
call is then not a constant. A handful of such sites exist in the stdlib — `slices`' `overlaps`
(`unsafe.Sizeof(a[0])` on `[]E`), `internal/saferio` (`unsafe.Sizeof(v)` on `E`), and
`runtime/minmax` <!-- four at Go 1.23: those three files, runtime/minmax twice --> — and they are why golib's `@unsafe`
run-time forms are retained rather than
deleted.

<!-- Measured over the full stdlib (seeded A/B reconvert, Go 1.23.1, windows/amd64): 262 expression
sites folded across 61 files in 16 packages — runtime 129, debug/elf 70, syscall 17,
internal/poll 13, then a long tail; declaration sites byte-identical. -->
<!-- Design record:
[`docs/phase4/DESIGN-unsafe-constant-folding.md`](../phase4/DESIGN-unsafe-constant-folding.md) (internal record, unlinked 2026-10-26, OQ-1). -->
Guarded by
`UnsafeOperations`, extended with all three builtins in call-argument, arithmetic, comparison,
assignment and compound-assignment, and `make`-size positions, over structs whose Go layout is
padding-, embedding- and array-sensitive (and non-blittable once converted); output-compared vs
`go run`.

## The run-time `unsafe.Sizeof` answers through Go's layout rule, not the CLR's marshaller

Constant folding (above) removes the reflection call from every site Go itself settles at compile time,
which leaves the handful of operands whose type is a **type parameter** — Go's own spec calls them
variable-size and does not fold them either. `Marshal.SizeOf<T>` would throw for those, because a type
parameter binds at run time to exactly the shapes `Marshal.SizeOf` refuses: a generic type
(`ж<Section>`, `slice<T>`) raises *"The specified Type must not be a generic type"*, and a struct
holding a managed reference raises *"cannot be marshaled as an unmanaged structure"*.

The corpus case is one line, `internal/saferio.SliceCap[E]`, which asks `unsafe.Sizeof` of an `E` only
to decide how large a chunk it may pre-allocate, and three packages reach it:
`debug/macho` (E = the `Load` **interface**), `internal/xcoff` (E = `ж<Section>`), and
`go/internal/gccgoimporter` through `debug/elf` (E = `ΔSection`, a struct over an embedded header, an
`io.ReaderAt` and a `ж<SectionReader>`).

So the run-time form answers through **`GoReflect.TryGoSizeOf`** — the same Go-layout walk the
reflection bridge already stamps into a descriptor's `Size_`, and the same one `reflect.Type.Size()`
reads:

<!-- source: src/core/unsafe/unsafe.cs:2755-2763 -->
```csharp
public static uintptr Sizeof<T>(T x) {
    // TryGoSizeOf answers derivability separately from the size, which matters here: the old
    // signed form reported a type of 2^63 bytes and up as -1, indistinguishable from "unknown".
    nint[]? dims = GoReflect.ArrayDimsOfValue(x);

    return GoReflect.TryGoSizeOf(typeof(T), dims, out nuint size)
        ? (uintptr)size
        : throw new PanicException($"runtime error: unsafe.Sizeof: the Go size of {GoReflect.GoTypeName(typeof(T), dims)} cannot be derived (GoReflect.TryGoSizeOf declined it)");
}
```

`typeof(T)` is Go's rule verbatim — `Sizeof` is defined against the operand's **static** type, and the
converter's inferred type argument is that type. Dims come from the live value because `array<T>`
carries its Go length in the instance, not the type. A shape whose Go size is not derivable
(`TryGoSizeOf` answers false: a type past the address space, an array whose length nothing can reveal,
the depth bound) is **refused by name** rather than answered. No other number is Go's: the CLR's
marshalled size of `dnsmessage`'s `SVCParam` is 48 where Go says 32, and of a struct holding a
`[1<<62]int64` field, 16. <!-- history: an earlier signed GoSizeOf reported "unknown" as -1, which could
not be told apart from a type of 2^63 bytes or more; until 2026-11-16 the false answer fell back
to Marshal.SizeOf<T>(), and that generic call made ILC compile a struct-marshalling thunk for every T
reaching this method -- a "will always throw" stub in every Native AOT image for a T holding a slice,
string or array value field (SVCParam, string, debug/macho.Symbol, debug/pe.COFFSymbol), though every
corpus T answers through TryGoSizeOf. Guarded by GolibTests UnsafeSizeofRefusalTests. -->

This makes the answer *correct* as well as non-throwing, which matters beyond the three packages:
`Marshal.SizeOf` reports a **bool** as 4 bytes where Go says 1, so it would measure any struct containing
one wrong — silently. A Go size has one definition in the runtime. <!-- The unification
golib/GoReflect.TypeLayout.cs had recorded as deferred pending a named consumer. --> Corpus reach is small
by construction: the run-time
call sites are few against the folded ones. <!-- 7 run-time call sites against 283 folded at landing -->

Guarded by: `UnsafeSizeofRefusalTests` (GolibTests), which refuses a type `TryGoSizeOf` declines by name and
answers Go's size for the derivable shapes.

## Converting a Go pointer to `unsafe.Pointer`
`unsafe.Pointer` is the golib class `unsafe_package.Pointer : StandardBox<uintptr>` (a `ж<uintptr>` heap box over a numeric address). A `uintptr`/`unsafe.Pointer` argument converts through the implicit `uintptr ↔ Pointer` operators, but a **Go pointer** argument (`*T`, emitted as the managed box `ж<T>`) has no such conversion — a plain cast `(@unsafe.Pointer)(ж<T>)` is `CS0030` (when `T` is unrelated to `uintptr`) or a runtime `InvalidCastException` (the base→derived downcast `(@unsafe.Pointer)(ж<uintptr>)` compiles but the object is a plain `ж<uintptr>`, not a `Pointer`). So `unsafe.Pointer(ptr)` for a pointer `ptr` is emitted through the referent-**retaining** mint: <!-- history: since 2026-08-27 (the I5 ruling); before that it was @unsafe.Pointer.FromRef(ref (box).Value), which flattened the pointer to a transient number in a fresh box. -->
```go
func (u *UnsafePointer) Load() unsafe.Pointer { return Loadp(unsafe.Pointer(&u.value)) }
```
<!-- source: src/core/internal/runtime/atomic/types.cs:467-469 -->
```csharp
internal static @unsafe.Pointer Load⁔(/*this*/ ж<UnsafePointer> Ꮡu) {
    return Loadp(@unsafe.Pointer.FromBox(Ꮡu.Ꮡvalue));
}
```
> `FromBox` carries the transient numeric address (**not GC-stable** — the caveat of every `unsafe.Pointer`-as-`uintptr` use) **and the source box itself** (`Pointer.RetainedSource`, the retention pattern `NativeBox` uses). The retained referent is what makes the bare-`unsafe.Pointer` atomic primitives real: `*(*unsafe.Pointer)(ptr) = val` must write the memory the pointer names, not the argument box's own `uintptr` slot, so `StorepNoWB`/`Loadp` recover the referent (`StoreThrough`/`LoadThrough`, dispatching through golib's internal `IUntypedSlotAccess` seam on `ж<T>`) and reach the very slot the pointer names. <!-- Without the retained source they were silently non-functional: internal/runtime/atomic's TestStorepNoWB, the 14/15. --> A pointer with no recoverable referent panics **by name** instead of losing the write. A nil box mints the 0 address, never a nil-deref panic — Go's `unsafe.Pointer(nil)`, matching the pointer-parameter emission. The `*unsafe.Pointer` siblings (`Casp1`/`storePointer`/`casPointer`) were always correct by signature — they carry an aliasing `ж<unsafe.Pointer>`. A pointer **receiver** keeps `FromRef` (a `this ref T` receiver has no box to retain) — the one non-retaining mint, a recorded residual, loud at the primitives if ever reached. (The reinterpret pattern `*(*U)(unsafe.Pointer(&x))` is handled separately and is not affected. Guarded by `GolibTests`' `UnsafePointerRetentionTests`, failing-first against the `FromRef` emission, plus `internal/runtime/atomic`'s own test suite.)

**A NIL pointer converts to address 0, not a throw.** golib's `ж<T> → uintptr` (and `ж<T> → void*`) operator takes the pointed-to storage's address via a `fixed` block — but a **nil** box has no storage to pin, so `&value.Value` dereferences it and throws. Go's `uintptr(unsafe.Pointer(nil))` is simply **0**, and the syscall wrappers pass nil pointers exactly this way: `syscall.Write` hands `writeFile` a nil `*Overlapped` for a synchronous write, then passes `uintptr(unsafe.Pointer(overlapped))` (= 0) to the `SyscallN` trampoline. The operators return `0`/`null` for a nil box before pinning — so on Windows a converted `os.Stdout.Write` (hence `fmt.Println`) whose stdout is a pipe reaches the OS `WriteFile` with its nil `overlapped` argument. (Guarded by the `NilPointerUintptr` behavioral **output** test — `uintptr(unsafe.Pointer(nilPtr)) == 0` and a non-nil control, vs Go.)

**A PACKAGE-SCOPE `uintptr(unsafe.Pointer(...))` must not crash the converter.** The `unsafe.Pointer` conversion path has a special case that rewrites `unsafe.Pointer(arg)` into the ref-based extension call `(uintptr)@unsafe.Pointer.FromRef(ref arg)` when the *enclosing function is a pointer-receiver method* whose single argument aliases the receiver (pointer-receiver methods are emitted as ref-based extension functions, so the pointer must be reconstructed from a `ref`). A **package-level** `var` initializer is converted with no enclosing function, so `currentFuncSignature` is `nil` there and an unguarded receiver probe (`v.currentFuncSignature.Recv()`) would nil-panic *during conversion* (`go/types.(*Signature).Recv`). The special case can never apply at package scope — there is no receiver — so it is guarded by `v.currentFuncSignature != nil` (the same idiom `convUnaryExpr` and `captureModeOperations` use), which falls through to the ordinary emission: `var gPtr uintptr = uintptr(unsafe.Pointer(&global))` → `(uintptr)Ꮡglobal`, identical to the in-function non-receiver form. `cmp`'s `cmp_test.go` is the corpus case: it declares `var nonnilptr uintptr = uintptr(unsafe.Pointer(&negzero))` and `var nilptr uintptr = uintptr(unsafe.Pointer(nil))` at package scope.

**A null `Pointer` *reference* (from `unsafe.Pointer(nil)`) also converts to 0.** Distinct from the nil-*box* case above: the untyped `nil` literal in `unsafe.Pointer(nil)` renders as `(@unsafe.Pointer)default`, and `default` of the reference type `Pointer` is a C# **null**, not a `ж<T>` box. golib's `Pointer → uintptr` and `void*` conversion operators honor the null-tolerance `Pointer`'s own `==`/`!=` operators have (`value?.IsNull ?? true`) — `value is null ? 0/null : value.Value` — rather than dereferencing `value.Value` and throwing `NullReferenceException`, so `uintptr(unsafe.Pointer(nil))` yields 0 whether the nil arrives as a nil box or a null `Pointer` reference. (Both the package-scope crash and this null-reference conversion are guarded by the extended `NilPointerUintptr` behavioral **output** test — package-level `var gPtr = uintptr(unsafe.Pointer(&global))` (non-zero) and `var gNil = uintptr(unsafe.Pointer(nil))` (0), vs Go; the pre-fix converter panics on the package-scope declaration and, once past that, the pre-fix golib NREs on `gNil`.)

**A pointer to a Go fixed array resolves to the array's DATA, pinned across the FFI call.** The other half of that `fixed`-block operator is wrong for a `ж<array<T>>` (`unsafe.Pointer(&arr)` where `arr` is a Go `[N]T`): `&value.Value` is the address of the golib `array<T>` **struct wrapper** — which holds the backing `T[]` as a reference field, an offset, and a length — *not* the address of the array data, and the `fixed` releases it before the operator even returns. A native syscall handed that address writes over the wrapper's fields (clobbering the `T[]` reference), so a later `buf[i]` reads through a corrupted array and faults. This is exactly the go-isatty MSYS/cygwin-pipe probe: `IsCygwinTerminal` fills a `[262]uint16` with a `FILE_NAME_INFO` via `GetFileInformationByHandleEx(…, uintptr(unsafe.Pointer(&buf)), …)`, then reads `l := *(*uint32)(unsafe.Pointer(&buf))` (the `FileNameLength`) and slices `buf[2 : 2+l/2]` — the garbage `l` drove `array<uint16>.get_Item(Range)` off the end (`AccessViolationException`). The converted **fatih/color** sample went **empty on a pipe** because of it: fatih/color's `NoColor` probe evaluates `!isatty.IsTerminal(fd) && !isatty.IsCygwinTerminal(fd)`, so only a *pipe* (where `IsTerminal` is false, unlike a console, and `GetFileType` is `FILE_TYPE_PIPE`, unlike a file) reaches the faulting FFI call — file-redirect and real-console output were fine, matching the observed matrix. The operators special-case a value that is a Go fixed array — an `IArray` that is **not** an `ISlice` (a `slice<T>`'s `&s` is its header, exactly as in Go, so slices stay on the value-slot path) — and return the pinned address of element 0 of the backing `T[]`, via a `PinnedBuffer` (a `GCHandle.Alloc(…, Pinned)`) cached on the box. The pin lives for the box's lifetime — so the syscall write lands in the real backing array and every managed read afterward (the `l` reinterpret and the `buf[2:]` slice) observes it — and is released when the box is collected (the `PinnedBuffer` finalizer frees the handle). This is golib behavior (the emitted code does not depend on it); non-array pointers keep the transient `fixed`-address behavior. (Guarded by the `FixedArrayBufferPointer` behavioral **output** test — the `*(*uint32)(unsafe.Pointer(&buf))` read-back idiom, the array still readable through its own indexer afterward, and address-stability across repeated conversions, vs Go; end-to-end, the converted fatih/color sample prints byte-identically to `go run` through a pipe on Windows.)

**The address of a named array is the array's data too, also before anything has used the array.** <!-- history: 2026-11-15 (P5, the lost-write seat, option 1). Before it the pin read `Source` on the boxed copy, which filled a backing of the copy's own; five shapes lost the write (BOARD, 2026-11-15, "a write at the ADDRESS of a named array that has not been used yet is lost"). --> A defined array type, `type small [8]byte`, converts to a wrapper struct that go2cs-gen writes, and the wrapper allocates its elements on the array's first use. The pin of the entry above is of those elements. A pointer box can only read its value as an array through a boxed COPY of the wrapper, so for a named array that nothing has used yet the box first publishes the elements into its own storage, through the same gate the element pointer `&p[i]` uses (`publishArrayBacking` in golib's `ж.cs`), and pins what it published. A write at the address reaches the variable whether or not the program touched the array before.

```go
type small [8]byte

func fill(p unsafe.Pointer, b byte) {
	*(*byte)(p) = b
}

var local small
fill(unsafe.Pointer(&local), 41)
fmt.Println("la", local[0]) // la 41
```

<!-- source: src/tests/Behavioral/NamedArrayAddressWrite/main.cs.target:31-33 -->
```csharp
    ref var local = ref heap(new small(), out var Ꮡlocal);
    fill(@unsafe.Pointer.FromPinnedBox(Ꮡlocal), 41);
    fmt.Println("la", local[0]);
```

The same holds for a package variable, a struct field, `new(small)`, and the address converted to a number or to a raw pointer. A first use of the variable on one goroutine at the moment another takes its address for the first time ends on the same elements: the publish stores the wrapper's one holder into the variable with a compare-and-swap, as the wrapper's own first use does, and whichever comes second takes the holder it finds (see [The array-backing publish is atomic per box](struct-embedding.md#the-array-backing-publish-is-atomic-per-box)). <!-- history: 2026-11-15 (P5, option 2). Until then this entry carried a limit: the publish copied the whole wrapper back under the pointer box's lock, the wrapper's own first use takes no lock, and the two could end on different elements (47,334 of 200,000 arrays at the element door, linux/amd64). --> Guarded by `GolibTests`' `NamedArrayPinPublishTests` (seven shapes that lost the write, two controls), `NamedArrayHolderPublishRaceTests` (the address taken on one thread and the first use on another) and the `NamedArrayAddressWrite` behavioral **output** test, whose seven lines are compared with `go run`.

**EVERY managed address handed to native code is pinned for the pointer's lifetime — a `fixed` block cannot outlive its own statement.** <!-- history: added 2026-08-03 (r38-os-fin); before it only the fixed-array case above was pinned, under a soundness note in syscall/dll_windows.cs that called the window "short and allocation-free". --> The fixed-array entry above is one case of a general rule: a transient `fixed` address is unsafe for a BLOCKING syscall, because the window between capture and the trampoline's `calli` stays open for as long as the kernel takes. `os`'s `TestPipeEOF` (on Windows) parks in `ReadFile` on a pipe for 10 ms per read while the rest of a parallel suite allocates around it, and a gen0 collection in that window would move both the `*uint32` byte-count box `syscall.Read` passes and the caller's read buffer — measured directly, a `heap(new uint32(), out var Ꮡdone)` box and a `Ꮡ(buf, 0)` element pointer BOTH report a different address after one forced collection. Unpinned, the kernel would write to neither: `done` would stay 0, `syscall.Read` would return `(0, nil)`, and `internal/poll`'s `FD.eofError` would turn that into a premature `io.EOF`, while the buffer's half writes 4 KB into freed heap. <!-- The board row "bufio.Reader.ReadBytes over a converted os.Pipe returns a premature io.EOF, and only under parallel load" was exactly this, monotone in the parallelism level (0 of 4 at -parallel 1, 1 of 3 at 4, 5 of 5 at 8, 100% at the default), independent of finalizers; the buffer half was the moving-site ExecutionEngineException recorded beside it. --> **golib pins before it reads an address**: `ж<T>`'s `uintptr`/`void*` operators call `EnsureStableAddress`, which takes a lifetime `GCHandle` on the ROOT storage the pointer names — a standard heap box pins its own value slot, an element reference pins the canonical backing array, a field reference recurses to the allocation that contains the field — on exactly the terms `pinnedArrayData` already used for the fixed-array case, and released when the box is collected. What makes this possible is that a standard heap box's value STORAGE is a one-element array for a `T` that contains no references (`ж<T>.m_slot`): a box is a class with reference fields and `GCHandle` refuses to pin anything that contains pointers, so the value had nowhere pinnable to live. It is allocated EAGERLY and never migrated — `heap<T>(out ж<T>)` hands the caller a `ref` alias before any address is taken (`ref var done = ref heap(new uint32(), out var Ꮡdone)`), so moving the storage on first address-take would leave that alias on the abandoned copy, which is this very bug one level down. A `T` that DOES carry references gets no slot and keeps the transient address: its C# layout is not a native layout either, so no syscall can meaningfully be handed its address — the change is additive, and `RuntimeHelpers.IsReferenceOrContainsReferences<T>()` is a JIT constant, so neither the branch nor the allocation costs such a box anything. This also makes Go's unsafe.Pointer RULE 3 (pointer arithmetic through `uintptr`) sound. This is golib behavior; the emitted code does not depend on it. (Guarded by `src/tests/GolibTests/NativeAddressStabilityTests.cs`, a neutered-fix control across all four box kinds plus the reference-bearing negative case: with `EnsureStableAddress` removed every address assertion fails on the first forced collection.) <!-- Operationally, os's residual went from 13 rows to 3 in one change: TestPipeEOF and the whole child-stdout family, whose empty child output was the same premature EOF read through exec's pipe. -->

**A STRUCT handed to the kernel by address must be blittable — otherwise the wrapper is hand-owned.** The fixed-array entry above covers a pointer to a fixed ARRAY; this is the same problem one level up, for a whole struct, and it has no golib-level answer. A generated syscall wrapper passes `uintptr(unsafe.Pointer(&s))` and the kernel writes the NATIVE record at that address. That is safe only when the converted struct's C# layout matches the native one — which it does for a scalar/handle struct (`SecurityAttributes` is two `uint32`s and a `uintptr`, so `CreatePipe`, and therefore `os.Pipe`, works through the ordinary converted wrapper), and never when a field is a golib `array<T>` (Go's inline `[N]T`) or a `ж<T>` (Go's pointer field): both are MANAGED REFERENCES occupying one word where Windows expects inline bytes or a raw address. The kernel then writes the native-sized record over a smaller managed object — corrupting the heap past its end and leaving fabricated object references in the reference-typed fields. **It does not fail at the call.** It fails at the next read of one of those fields, arbitrarily far away and with a diagnostic that names the wrong code: `syscall.GetTimeZoneInformation` writes 172 bytes of `TIME_ZONE_INFORMATION` (two inline `WCHAR[32]` name buffers) over a ~64-byte `Timezoneinformation`, and the crash surfaces as an `ACCESS_VIOLATION` inside `slice<ushort>..ctor` on `zoneinfo_windows.go`'s next `syscall.UTF16ToString(z.StandardName[:])` — so every converted program calling `time.Now().Weekday()` / `Location()` / `Local` on Windows would die, in `time`, with no mention of `syscall`. The remedy is per-wrapper hand-ownership, not a converter or golib change: a `manualConversionFuncs` entry turns the generated wrapper into a placeholder, and a `*_impl.cs` companion supplies a blittable `[StructLayout(LayoutKind.Sequential)]` mirror (`fixed` buffers for the inline arrays, so they stay inline), a direct `[DllImport]`, and an explicit field-for-field copy back into the converted struct at the boundary — see `src/core/syscall/windows/zsyscall_windows_impl.cs`, and `src/core/syscall/windows/exec_windows.cs`'s `StartProcess`/`_STARTUPINFOEXW` for the first instance. **Verify at VALUE level, never at fault level:** a mirror with the wrong offsets returns garbage without crashing, so "it no longer faults" proves nothing. (Guarded by the `LocalTimeZone` behavioral **output** test, which compares the zone ABBREVIATION — which comes from the name buffers — the offset in seconds — from `Bias`/`StandardBias`/`DaylightBias` — and a fixed instant rendered through the local zone — which selects between them via `StandardDate`/`DaylightDate` — against `go run`.) A census of `src/core/syscall` finds more non-blittable converted structs, and more wrappers passing one by address, than have been fixed <!-- 32 structs and eleven wrappers at the time; an earlier count of ten collapsed the findFirstFile1/findNextFile1 pair into a single row -->; the ones not yet fixed are latent and are fixed when a test suite reaches them rather than speculatively, since each needs its own value-level verification. **`src/core/syscall` is not the class's boundary, and the class runs in BOTH directions.** `internal/syscall/windows` holds more wrappers of the same shape <!-- six at the time -->, and where the kernel merely READS the record go2cs hands it the diagnosis above inverts: nothing is written over the managed object, so there is no delayed corruption — instead the native reader picks each field out of the C# storage at the NATIVE offset, and because the CLR auto-layouts a struct containing references (grouping them first) an ordinary integer field ends up under a pointer field. `internal/syscall/windows.SHARE_INFO_2` is 48 managed bytes against 56 native ones, and netapi32 reads `shi2_path` at offset 40 — which in C# is `MaxUses` (1) followed by `CurrentUses` (0) — so it dereferences the pointer value `1` and the process dies AT the call with `0xC0000005`; the same reordering makes `shi2_passwd` an 8-byte over-read past the end of the record. This shape is loud and immediate rather than distant, which makes it easy to misread as a regression in whatever changed most recently. Note also what is NOT the defect: a managed reference standing in for an `LPWSTR` is survivable on its own — it is a readable address, and a control that keeps the native field ORDER returns `ERROR_INVALID_NAME` instead of faulting — so the reordering, not the reference, is what a remedy must answer. `os`'s own `readdir` is the worked precedent for the read direction (`src/core/os/windows/dir_windows_impl.cs` walks the kernel's buffer at native offsets rather than reinterpreting it as the managed surrogate). The write direction has no answer yet where the wrapper receives an opaque `*byte`: `Reinterpret` correctly declines to alias a reference-bearing struct as `byte`, and the address route it falls back to has already discarded the managed identity that a field-for-field copy would need.

**Second and third members of the class: `findFirstFile1` / `findNextFile1`.** <!-- history: hand-owned 2026-08-01. --> The same seam over a bigger record — `WIN32_FIND_DATAW` is 592 bytes with `cFileName[260]` and `cAlternateFileName[14]` INLINE (520 and 28 bytes of storage), where the converted `win32finddata1` carries two one-word `array<uint16>` references — and the first member a real test suite actually *reached*: `path/filepath.EvalSymlinks` → `toNorm` → `normBase` asks `FindFirstFile` for the on-disk spelling of every path element, so the whole `EvalSymlinks` family would take the C# test host down mid-run, leaving every later test with no result at all. Both faces of the corruption appeared from that one package — an `IndexOutOfRangeException` inside `PinnedBuffer` where the clobbered reference still resolved to something (`normBase`'s `UTF16ToString(data.FileName[:])`), and an outright `ACCESS_VIOLATION` in `slice<ushort>..ctor` where it did not (`copyFindData`'s `src.FileName[..]`). Only the two `*1` wrappers are hand-owned: Go itself puts the native-layout boundary exactly there — `syscall_windows.go`'s `FindFirstFile` allocates a `win32finddata1`, calls the wrapper, then `copyFindData`s out — so the public `FindFirstFile`/`FindNextFile` and `copyFindData` above them are pure Go logic and convert faithfully. Two details generalize to the next member of the class: the *name* argument is pinned with a `fixed` block wrapped around the call rather than handed golib's TRANSIENT `ж`→`uintptr` address (`Value` on an element box resolves to a ref INTO the caller's backing array, so `fixed` pins that array and the whole NUL-terminated name stays contiguous behind the pointer for the call); and both inline buffers are copied WHOLE, NULs included, because Go reads them as `UTF16ToString(data.FileName[:])` — which stops at the first NUL — while the SAME `win32finddata1` is reused across every `FindNextFile` of an enumeration, so a copy that stopped at the terminator would leave the previous entry's runes behind it. `Reserved0` (offset 36) is copied verbatim but deliberately not asserted: Windows documents it as the reparse-point tag only when `FileAttributes` carries `FILE_ATTRIBUTE_REPARSE_POINT` and UNDEFINED otherwise, so a reparse-free tree has no stable value to compare — its offset is instead pinned from both sides by the verified `FileSizeLow` (32) and `FileName` (44), which leave it and `Reserved1` the only eight bytes between them. (Guarded by the `FindFirstFileData` behavioral **output** test, which builds a purpose-made tree and compares, per entry, the long name in both ASCII and non-ASCII — `FileName` at 44 — the 8.3 short name — `AlternateFileName` at 564 — the directory bit — `FileAttributes` at 0 — the byte size — `FileSizeLow` at 32 — and a DISTINCT fixed instant stamped per entry — `LastWriteTime` at 20 — plus `ERROR_FILE_NOT_FOUND` for a missing file, the `ERROR_NO_MORE_FILES` end of an enumeration, and `filepath.EvalSymlinks` restoring canonical case through the whole `path/filepath` path, all against `go run`.)

**Fourth member, and the first carrying TWO defects: the sockaddr family.** <!-- history: hand-owned 2026-08-11 (lane L10). --> `net.Listen` on Windows is what forced this one, and it never even reached the seam — it died one layer earlier. Go writes the port in network byte order through a two-byte alias over the raw struct's port field, `p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))`, and the auto conversion of that rebuilds an `array<byte>` from a raw address, which materializes `default(array<byte>)` — a LENGTH-ZERO array — so `p[0]` panics with `index out of range [0] with length 0`. <!-- measured inside golib's array<T> indexer, called from syscall's converted encoder, at the time --> An `array<T>` is a managed container with its own header, not two inline bytes, so no address reinterpret can ever produce one; the encoders are hand-owned and write the field arithmetically instead, leaving `raw` in exactly the state Go leaves it. Behind that sat the ordinary form of this class: `RawSockaddrInet4`'s `Addr [4]byte` / `Zero [8]uint8` are `array<byte>` managed references, so `unsafe.Pointer(&sa.raw)` names a ~24-byte object with object references where Windows wants a 16-byte `sockaddr_in` with the octets inline — the case golib's own `ж.cs` describes when it explains why a reference-bearing pointee gets no pinnable storage ("such a value's C# layout is not a native layout either, so no syscall can meaningfully be handed its address"). **Two departures from the precedent above are worth cribbing.** The mirror is a LOCAL at each call site rather than a field the way `Timezoneinformation`'s is: a sockaddr's native image is needed for the duration of one call, and a stack buffer is trivially stable for exactly that long, where a managed field's address would need a pin whose lifetime nothing owns. And no new `[DllImport]`/`[LibraryImport]` is declared at all — golib models `unsafe.Pointer` as a box over a plain address (`unsafe`'s `Pointer : ж<uintptr>`, whose `uintptr` operator returns the stored address), so the package's OWN generated `bind`/`connect`/`connectEx` wrappers already accept any address and were never the broken part; handing them the mirror's address reuses their errno handling verbatim and keeps the hand-owned surface to the layout translation, which is the only thing that was wrong. `Getsockname`/`Getpeername` are the exception, and for a precise reason: their generated wrappers take a typed `ж<RawSockaddrAny>` rather than an address, so those two call the package's `Syscall` trampoline directly, mirroring the generated wrappers' error handling. (Guarded by the `SockaddrRoundTrip` behavioral **output** test — `socket`/`bind`/`getsockname`/`listen`/`connect`/`getpeername` on loopback over both IPv4 and IPv6 — which prints kernel-derived values and cross-checks them rather than checking for absence of a fault: the client's `getpeername` must equal the listener's bound address field for field, closing encode → kernel → decode → encode → kernel → decode. Ephemeral ports are never printed, only whether the two ends agree about them, so the output is host-independent.)

**The DECODE is hand-owned too, which a converter capability makes possible.** <!-- history: hand-owned 2026-08-14 (netpoll lane S2b), three days after the encoders. --> `(*RawSockaddrAny).Sockaddr` carries the same port alias as the encoders and panics identically. Its body holds the only `ΔSockaddr` casts in the package, so displacing it would drop the three `GoImplement<…>(Pointer = true)` records and `net` would mint duplicates (the trap written up below) — except that `recordSamePackageImplements` records the POINTER method set, so the records do not depend on that body. `net`'s ACCEPT path is what needs it: it decodes the `GetAcceptExSockaddrs` output through this one method, the single route to a `Sockaddr` that the hand-owned `Getsockname`/`Getpeername` do not cover. **Its shape differs from every other member of this class, and that is the transferable part.** The others translate a MANAGED struct into a native image to hand the kernel; this one runs in the opposite direction with no kernel call in it at all — it FLATTENS the managed `RawSockaddrAny` back into the 116-byte native image its fields are a transcription of (`Family` at 0, `Addr.Data` covering 2..15, `Pad` covering 16..115) and hands that to `readNativeSockaddr`, the same decode `Getsockname`/`Getpeername` already route through. Two things force the flatten rather than a field-by-field read: the auto body's `Reinterpret<RawSockaddrAny, RawSockaddrInet4>` cannot alias one reference-bearing struct as another (their managed layouts share no offsets at all), and a `sockaddr_in6`'s 16-byte address spans offsets 8..23 — `Addr.Data[6..13]` **and** `Pad[0..7]` — so a decode written against the managed fields has to know that boundary anyway. Reusing the one native decode keeps that knowledge in a single place. (Guarded by four lines in `SockaddrRoundTrip` driving the method directly on hand-built `RawSockaddrAny` values: IPv4, an IPv6 case whose address deliberately crosses the `Data`/`Pad` boundary, an AF_UNIX name, and an unknown family that must answer `EAFNOSUPPORT`. The Go side writes those fields BY NATIVE OFFSET, so the test states the layout it depends on instead of assuming it.)

**An ARRAY of native records adds a stride and a size that is both an INPUT and an OUTPUT — `WSAEnumProtocols` / `WSAStartup`.** <!-- history: hand-owned 2026-08-16. --> Every earlier member of this class passes ONE struct; `WSAEnumProtocols` passes an array of them, and the two things that follow from that are the transferable part. **(1) The size is a byte count the CALLER computed, and it is already native.** Go writes `len := uint32(unsafe.Sizeof(buf))` over its `[32]WSAProtocolInfo` and the converter answers with Go's own arithmetic — `20096`, i.e. 32 × 628, correct as a native size and four fifths of it past the end of the ~3.8 KB managed array the same call hands over (`WSAPROTOCOL_INFOW` ends in `szProtocol[256]` INLINE and nests a `GUID`'s `[8]byte` and a `WSAPROTOCOLCHAIN`'s `[7]uint32`, three inline arrays the conversion collapses to one-word references, so the managed record is ~120 bytes). This is `Process32First`'s dwSize rule — *the size a native call is told must be the NATIVE size* — but it arrives from the caller rather than from the wrapper, so the mirror does not compute it: it SIZES ITS OWN STAGING BLOCK FROM IT, which makes the two agree by construction and needs no cross-check. **(2) The same field is an OUTPUT, and must pass back UNTRANSLATED.** On `WSAENOBUFS` Windows rewrites it with the size the catalog needs, in NATIVE strides, and the Go caller compares that against its own `unsafe.Sizeof` arithmetic — so a boundary that helpfully "corrected" it to managed sizes would be the defect, not the fix. Both directions are native-side arithmetic; the mirror is only a layout translator and touches neither. The record COUNT Windows returns is likewise a count of native records, so the copy-back walks the staging block at `sizeof(NativeWSAProtocolInfoW)` and steps the caller's pointer with `unsafe.Add`, which resolves through the backing array (the mechanism the netpoll `stageBuffers` already relies on for `&o.bufs[0]`). **A third property is new and worth naming: the address was not merely wrong, it was TRANSIENT.** `Ꮡbuf.at<WSAProtocolInfo>(0)` cannot be pinned at all — `PinnedBuffer.PinOnly` refuses a reference-bearing element type — so unlike `Timezoneinformation`, where a stable-but-mislaid-out address was handed over, here no address the box can produce survives the call. That closes the door on any remedy short of a native staging block; there is nothing to pin.

**⚠ And a struct-passing defect can be SILENT because nothing READS the out-struct — `WSAStartup` is the demonstration.** It is the same class over `WSADATA` (408 bytes native, `szDescription[257]` and `szSystemStatus[129]` inline, against a ~40-byte managed `WSAData` whose CLR auto-layout groups its two `array<byte>` references first), it runs inside `internal/poll`'s `InitWSA` once per process that imports `net`, and an unfixed wrapper writes ~408 bytes over that ~40-byte object. Nothing notices, for one reason only: `InitWSA` discards the `WSAData` it passes. The moment a program READS `data.Description` the corruption surfaces as an `ACCESS_VIOLATION` in `slice<byte>..ctor` — the exact `GetTimeZoneInformation` signature — and it does so BEFORE the `WSAEnumProtocols` on the next line is reached, which is why the two are hand-owned together. The lesson generalizes past Winsock: **a passing suite is not evidence that a wrapper of this shape is sound, and neither is the absence of a fault — only a read of the out-struct's far fields is.** (Both guarded by the `WsaProtocolInfo` behavioral **output** test, which asserts only host-INVARIANT properties so Go and the conversion must agree on any machine: the negotiated 2.2 version words and a printable NUL-terminated `Description` for `WSAStartup`; and, because the query names `IPPROTO_TCP` alone, `SocketType == SOCK_STREAM`, `Protocol == IPPROTO_TCP` and an INET address family for EVERY returned entry — three fields that sit past the nested `GUID` and `WSAPROTOCOLCHAIN` whose inline arrays the managed layout collapses, so a record read at managed strides cannot agree with them by luck — plus a printable `ProtocolName` pinning the far end of the record 512 bytes further on, a required size that is a whole number of native records, and the `XP1_IFS_HANDLES` verdict itself, which is what `useSetFileCompletionNotificationModes` → `FD.skipSyncNotif` is derived from.)

**A LINKED output cannot be handed back at all — `GetAddrInfoW` / `FreeAddrInfoW`.** <!-- history: hand-owned 2026-08-16. --> Every earlier member of this class copies ONE record, or an array of them, into storage the CALLER already owns. `GetAddrInfoW` returns a chain the KERNEL owns: native `ADDRINFOW` records (48 bytes on x64 — four ints, a `size_t`, and three raw pointers) linked by `ai_next`, each pointing at a `sockaddr` whose type is selected by `ai_family`. The wrapper is defective in the established way at both ends — the converted `AddrinfoW` holds `Canonname`, `Addr` and `Next` as MANAGED REFERENCES, so the hints Windows reads are garbage and the `*ADDRINFOW` it writes lands in a reference slot, which is the `Fatal error. 0xC0000005` inside `Syscall6` that crypto/tls's `TestVerifyHostname` measured — but **fixing the call alone would not have been enough, and that is the transferable part.** `net`'s consumer reads the sockaddr THROUGH the result (`(*syscall.RawSockaddrInet4)(unsafe.Pointer(result.Addr))`), and `RawSockaddrInet4`'s `Addr [4]byte` / `Zero [8]uint8` are golib `array<T>` values — a backing-array REFERENCE plus bounds — so reading that struct out of a native `sockaddr_in` fabricates two managed references from address and port bytes, which is the fabricated-reference deref of the sha3 case below and which has no general fix. So the hand-own transcribes the WHOLE chain into managed `ж<AddrinfoW>` boxes and the sockaddr with it, typed by `ai_family` exactly as the native `ai_addr` is, and frees the native chain EAGERLY at the copy — which makes `FreeAddrInfoW` a hand-owned no-op, because nothing native escapes the call and handing a managed object's address to `ws2_32`'s real free would release memory it does not own. Two properties are worth carrying past Winsock. **(1) A managed pointer CAN cross an `unsafe.Pointer` field, through the token table.** `AddrinfoW.Addr` is Go's `syscall.Pointer` (`type Pointer *struct{}`), and the consumer projects it to a scalar and converts the scalar back to a typed pointer — precisely the round trip golib's `ManagedPointerTokens` exists to make work — so the sockaddr box is registered under its own pointer-order token and the field carries that token. The hand-owned reflection bridge is the other minter of those tokens, and this shape is the one the table was written for rather than a new use of it. The token must be wrapped in a `Pointer` built over a NATIVE-address `ж<EmptyStruct>`, because the generated named-pointer wrapper's `uintptr` conversion takes the address of the storage its box addresses — which for a native box IS the number handed in, so the token survives the field round trip unchanged. **(2) The token table is WEAK by design, so the strong reference is the hand-own's business.** A `ConditionalWeakTable` keyed on the record box holds each sockaddr for exactly as long as its record is reachable, which is the Go lifetime; without it the box behind a live token could be collected and the consumer's cast would silently fall back to a native-address box over a token — a wild read where the defect had been a loud one. (Guarded by the `LookupServicePort` behavioral **output** test, which asks `net.LookupPort` for `tcp`/`udp`/`tcp4`/`tcp6` services: that is the one reach into this pair needing neither DNS nor a network, and it exercises the hints mirror, the chain copy, the token handoff and BOTH sockaddr flavors — a byte-order slip prints a swapped port rather than failing, so the comparison is at value level. Proven failing-first: with the hand-own removed the guard reports `exit code mismatch: C# -1073741819 vs Go 0`, i.e. the access violation itself.)

**⚠ A `**T` OUT-parameter has no address the kernel may write — a SECOND class beside the layout one, with a census of its own.** <!-- history: found 2026-08-16. Until 2026-10-16 the operator's nil test was the value-peeking IsNull, so it answered 0 for a ж<ж<T>> whose held pointer was null: the kernel was told "no output wanted", the call succeeded, and the caller read back its nil. The measured instance was crypto/x509's Windows system verifier (createStoreContext's CertAddCertificateContextToStore(..., &storeCtx), whose ppStoreContext is OPTIONAL; crypto/tls's TestQUICHandshakeError). Rewritten 2026-11-15 (user-facing docs audit, seat 3b) against ж.cs's `implicit operator uintptr`: the nil test is IsNilPointer, and a reference-bearing standard box (PointerStorage.None) answers its PointerOrderToken. --> `&p`, where `p` is a `*T`, is a `ж<ж<T>>`: a box over a reference-bearing pointee. `ж<T> → uintptr` answers such a box with an ORDER TOKEN, a number that orders and compares like an address but names no storage (a nil box, by `IsNilPointer`, still answers 0, which is what `syscall.Write`'s nil `*Overlapped` needs). A kernel told to write its output at the token faults, or corrupts memory when the page happens to be mapped (see [A pointer `reflect` handed out as an `unsafe.Pointer` must convert BACK](#a-pointer-reflect-handed-out-as-an-unsafepointer-must-convert-back--the-order-token-is-remembered-not-redefined)). And no better answer exists: a real address of the slot would be a slot the collector reads as an object reference, with a kernel writing a native pointer into it. So the remedy is the same per-wrapper hand-own as the layout class — receive into a native slot, then build a native-address `ж<T>` from it — never a change to the operator. A census of the emitted wrappers finds these of this shape <!-- 13 at the time -->: `CertAddCertificateContextToStore`, `CertGetCertificateChain`, `ConvertSidToStringSid`, `ConvertStringSidToSid`, `DnsQuery`, `_DnsQuery`, `GetFullPathName`, `getQueuedCompletionStatus`, `GetQueuedCompletionStatus`, `NetGetJoinInformation` and `NetUserGetInfo` in `syscall`, plus `CreateEnvironmentBlock` and `NetUserGetLocalGroups` in `internal/syscall/windows` — and two already hand-owned for other reasons (`GetAddrInfoW`, `GetAcceptExSockaddrs`). Each is fixed when a test suite reaches it, as for the layout census. <!-- An earlier version of this list placed NetGetJoinInformation and NetUserGetInfo in internal/syscall/windows; the split is 11 + 2. -->

**The out-parameter class is CLOSED at the boundary, because no answer of the operator can serve it.** <!-- history: settled 2026-08-17 (lane claude/x509-cryptoapi), when the operator answered 0 while the held pointer was null and a live managed address once it was not; it answers an order token in both cases since 2026-10-16. --> The order token names no storage, and the alternative, the slot's managed address, is a slot the collector reads as an object reference, handed to a kernel that writes eight raw bytes into it (and not even pinned: `GCHandle` pins only reference-free storage). That settles the layer question: **no single address is both kernel-writable as eight raw bytes and managed-readable as a `ж<T>`**, so there is nothing the operator could return that would serve the boundary. Reconciling the two representations needs a SYNC POINT — the moment the raw word becomes a pointer box — and that moment is "after the call returns", which only the wrapper knows. So `ж.cs` is unchanged, and the remedy is one shape applied per wrapper: a native cell local to the call, its address handed over, and a publish afterwards through **`ValueSlot`, never `Value`** (the nil guard on `Value` value-peeks, so it would panic on the very write that fills the slot in — the same reason `GetAcceptExSockaddrs` writes its two `**RawSockaddrAny` results that way). A ZERO report publishes the nil pointer with no special case, because `ж<T>`'s native constructor already treats address 0 as nil (Go's `(*T)(unsafe.Pointer(uintptr(0))) == nil`), which is what lets each wrapper write one unconditional assignment for both the written and unwritten cases. A nil slot is a real caller, not a defensive branch — `crypto/x509`'s `createStoreContext` passes literal nil for every intermediate it adds. The census's wrappers that a test suite reaches are hand-owned: `ConvertSidToStringSid`/`ConvertStringSidToSid` (the round trip), `NetGetJoinInformation` (over a third DLL with a different free routine) and `NetUserGetInfo` in `src/core/syscall/windows/zsyscall_windows_ptrout_impl.cs`; the two crypt32 members `crypto/x509` reaches, `CertAddCertificateContextToStore` and `CertGetCertificateChain`, in `zsyscall_windows_certchain_impl.cs`; and `NetUserGetLocalGroups` in `src/core/internal/syscall/windows/windows/zsyscall_windows_ptrout_impl.cs`. `_DnsQuery` is hand-owned differently (`zsyscall_windows_dnsrecord_impl.cs`): its `**DNSRecord` pointee is a linked native chain whose converted record holds managed references, so publishing the address alone would replace a silent nil with a fabricated-reference landmine; the chain is transcribed into managed boxes and freed eagerly instead, the `GetAddrInfoW` way. The rest are left for stated reasons. **Verify at VALUE level, exactly as for the layout class:** the guard (`PointerOutParameter` behavioral output test) round-trips four well-known SIDs string→`*SID`→string, requires a malformed SID to still be REJECTED, and WALKS `NetGetJoinInformation`'s returned buffer to its NUL rather than testing it for nil. Proven failing-first, and the failure is not a crash — with the cell address neutered the program exits 0 and prints `stable: true false`, two empty strings agreeing with each other and with nothing else, plus a plausible-looking `ERROR_INVALID_PARAMETER` from advapi32 (whose out-parameter, unlike `ppStoreContext`, is REQUIRED). The golib contract itself is pinned from the other side by `GolibTests`' `AddressOfAPointerToPointerIsNotAKernelWritableSlot` and `PublishingANativeAddressThroughValueSlotIsTheBoundaryRemedy`, so a later reader cannot "fix" the operator into the dangerous answer. ⚠ **The out-parameter alone does not make `crypto/x509`'s system verifier work**: `CertGetCertificateChain` is also a member of the LAYOUT class. `CertChainPara` is passed by address while holding `ж<ж<byte>> UsageIdentifiers` and `ж<Filetime> CacheResync`, and `systemVerify` writes the NATIVE `Size` (80) into a much smaller managed object, so an unmirrored call blocks inside the kernel with every field past the first read at the wrong offset. `zsyscall_windows_certchain_impl.cs` therefore hand-owns `CertGetCertificateChain`, `CertVerifyCertificateChainPolicy` and `CertFreeCertificateChain` together: the parameter record is transcribed into native memory for the call, and each pointer crypt32 hands back becomes a managed transcription that remembers its ORIGINAL native address in a weak side table, because the later policy and free calls need that pointer back (a transcription alone would leak every context; a native box alone reads every field at the wrong offset). See also [An OPAQUE `*struct{}` conversion mints a recoverable token](#an-opaque-struct-conversion-mints-a-recoverable-token--syscallpointerunsafepointerp-keeps-its-referent). <!-- history: when this paragraph was first written the layout wall was open (stack-proven with dotnet-stack); see the BOARD's CryptoAPI census. -->

**⚠ A hand-own removes its body's EMISSION, and with it any `[assembly: GoImplement]` its body witnessed — check before listing a function in `manualConversionFuncs`.** This is a general trap the sockaddr work surfaced, not a sockaddr detail. Every `GoImplement` record the converter writes comes from a CAST it converted, so a function whose body holds the only casts of a type to an interface is also the only thing recording that pair. `RawSockaddrAny.Sockaddr` is exactly that function for all three `Sockaddr` types, and hand-owning it, before the method-set recorder below, dropped the three `GoImplement<…, ΔSockaddr>(Pointer = true)` records from `syscall`'s `package_info.cs`. The consequence is not a build failure, which is what makes it dangerous: a MEASURED reconvert of `net` against the shortened `package_info` showed `net` quietly minting its own `syscall_SockaddrInet4жΔSockaddr` adapters instead of using `syscall`'s — the SECOND-IDENTITY regression `samePackageImplements.go` exists to prevent, where reflect and fmt see the wrapper in place of the value's own type and a direct-boxed value compares unequal to an adapter-wrapped one. Declaring the records in the `*_impl.cs` does NOT fix it: a dependent package's converter run reads `package_info.cs`, not the manual file. Recording them from the method set is the answer: `recordSamePackageImplements` covers the POINTER method set as well as the value one, so these three pairs are recorded from `types.Implements(*T, Sockaddr)` and do not depend on any body being converted. <!-- Proven by re-running exactly the probe that measured the regression: with RawSockaddrAny.Sockaddr suppressed through manualConversionFuncs, syscall's package_info.cs still carried all three (Pointer = true) records and a reconvert of net still referenced syscall.SockaddrInet4жΔSockaddr rather than minting its own. --> **The general trap is narrower but not gone**, and the check is unchanged for the cases the recorder's gates exclude — a pair whose interface or target is UNEXPORTED, a named FUNC target, a generic, or a promotion deeper than one embed hop is still witnessed only by its casts, as is any pair whose interface is declared in a DIFFERENT package (the recorder is same-package only, so a body holding the only `*T → io.Reader` cast is exactly as load-bearing as before). The cheap check before hand-owning anything: grep the body for interface conversions, and if it has any, reconvert one DEPENDENT package and diff.

**The netpoll seam behind the sockaddr one.** With `bind` succeeding, `net.Listen` walks on to `internal/poll`'s `pollDesc.init` and the ten bodyless `//go:linkname` netpoll entry points (`runtime_pollServerInit` and its siblings), which the `PartialStubGenerator` would emit as "external (assembly or cgo) function is not implemented". The converted runtime has the counterparts (`runtime/netpoll.cs` carries `poll_runtime_pollServerInit`), but nothing wires a linkname across assemblies, and wiring it would not be enough either: the Windows implementation bottoms out in `netpollinit` → `stdcall2(_CreateIoCompletionPort)` → `asmstdcall`, itself a stub. So the ten `runtime_poll*` contracts are hand-owned against .NET's own completion-port machinery in `internal/poll/windows/runtime_netpoll_impl.cs` — the managed-API-boundary pattern `sync`'s Mutex and `runtime`'s traceback surface use — rather than emulating Go's poller; see [The managed netpoller](manual-conversions.md#the-managed-netpoller--the-ten-runtime_poll-contracts-on-nets-completion-machinery). <!-- history: recorded 2026-08-11 so it would not be rediscovered; resolved for the listener lifecycle 2026-08-13 (arc S1); the overlapped submissions execIO issues were the follow-on OVERLAPPED lifetime seam (S2). -->

**The same fork one step further out: REINTERPRETING an OS byte buffer as a Go struct (`os.readReparseLink`).** <!-- history: hand-owned 2026-08-02. --> The entries above are about a struct handed TO the kernel; this is the mirror — a byte slice the kernel FILLED, reinterpreted as a Go struct whose trailing inline array stands in for variable-length data written after it. `internal/syscall/windows`'s `SymbolicLinkReparseBuffer` / `MountPointReparseBuffer` both end in `PathBuffer [1]uint16`, and `Path()` reads the real name through `(*[0xffff]uint16)(unsafe.Pointer(&rb.PathBuffer[0]))[n1:n2]`. In the conversion that field is a golib `array<uint16>` — an 8-byte MANAGED REFERENCE where the OS wrote 2+ bytes of inline UTF-16 — so golib's `PointerExtensions.Reinterpret` correctly declines to alias managed storage for a reference-bearing struct and falls back to the raw-address route; `&rb.PathBuffer[0]` then resolves an object reference synthesized out of path bytes and faults with an `ACCESS_VIOLATION` inside `array<uint16>.get_Item`. That would kill the C# test host mid-run at `os`'s `TestReadlink`, the same silent loss of every later result `findFirstFile1` causes for `path/filepath`. <!-- at test 50 of 178, when measured --> No converter or golib change can rescue it — a managed array reference can never be laid out like an inline OS array — so it takes the `dir_windows_impl.cs` remedy rather than the blittable-mirror one: `manualConversionFuncs` turns `os.readReparseLink` (and `readReparseLinkHandle`, which Go 1.24 split out of it and `os.Root` reaches directly) into placeholders and `src/core/os/windows/file_windows_impl.cs` decodes the record straight out of the byte slice at its documented offsets (`REPARSE_DATA_BUFFER` header 8 bytes; then `SubstituteNameOffset`/`Length` at +0/+2, `PathBuffer` at +12 for the symlink shape and +8 for the mount point), with every read an ordinary bounds-checked slice index — no pointer, no pinning, no `unsafe` block. `openSymlink` and `normaliseLinkPath` stay auto: they pass scalars, handles and strings. `syscall.Readlink` has the same shape over its own private `reparseDataBuffer` / `symbolicLinkReparseBuffer` / `mountPointReparseBuffer` copies and is not hand-owned: its emission reads the record's scalar fields through the field property (`data.SubstituteNameOffset`, see [A field reached through a pointer REINTERPRETED from `unsafe.Pointer`](#a-field-reached-through-a-pointer-reinterpreted-from-unsafepointer-reads-at-its-go-offset--the-field-property)) and the name through an `AliasPointer` window. <!-- Before the field property it carried the identical defect, latent because no test suite reached it. -->

**The same fork, in the idiom Go used before `unsafe.Slice` existed: `(*[N]T)(unsafe.Pointer(p))[:]` over a NATIVE pointer.** <!-- history: found 2026-08-17 (lane claude/x509-cryptoapi). --> This one is worth naming separately because the Go source looks utterly ordinary — it is the standard pre-1.17 way to read a NUL-terminated `*uint16` the OS handed back, and Go's own standard library still writes it. golib's `array<T>.AliasPointer` answers it **when the pointer has managed element storage behind it** by windowing the real backing array, clamped, so an overrun is a Go-style index panic. When the pointer is a genuinely NATIVE address there is no `T[]` to window, so it returns a native array view over that address (`builtin.NativeArrayPointer<T>`), whose elements read and write the native memory. A pointer with neither, a number with no provenance, reaches `ж<array<T>>`'s `uintptr` conversion, which refuses it with a Go panic naming the missing element storage instead of fabricating a `T[]` reference out of address bytes. <!-- src/core/golib/array.cs AliasPointer (the TryGetElementStorage arm, then nativeElementAddress -> builtin.NativeArrayPointer, then the operator); ж.cs `RuntimeErrorPanic.NativeArrayViewWithoutElementStorage`. Before the native view, the fallback dereference fabricated a T[] out of address bytes and died with "Fatal error. System.AccessViolationException at go.slice'1[UInt16]..ctor", measured from a guard's first draft reading NetGetJoinInformation's result. Rewritten 2026-11-15, seat 3b. --> **The DNS answer walk in `net/windows/lookup_windows.cs` is this idiom** (SRV `Target`, NS `Host`, TXT `StringArray`, all `*uint16`/`**uint16` written by `DnsQuery`), and it stays on the managed route because `_DnsQuery` transcribes the native record chain into managed boxes at the boundary (as `GetAddrInfoW` does for `ADDRINFOW`), so each `AliasPointer` windows real managed storage. The `syscall` and `internal/syscall/windows` uses of `AliasPointer` are all over MANAGED element pointers (`Ꮡ(tv, 0)`, `Ꮡ(rb.PathBuffer, 0)`) and take the safe route. <!-- Before the DNS hand-own the three DNS sites (then lookup_windows.cs lines 395, 465 and 500) and reflect's t.t.GCData read were the live sites over genuinely native pointers; at 3e3f18925a the DNS sites are lines 437, 499 and 537, over the transcription. -->

**The same fork at its largest, and the first member whose defect is in NO wrapper: `net.adapterAddresses` and the `IP_ADAPTER_ADDRESSES` chain.** <!-- history: hand-owned 2026-08-17. --> Every entry above names a wrapper. This one does not, and that is the point worth carrying: `internal/syscall/windows`'s `GetAdaptersAddresses` is handed a byte buffer and fills it, which is exactly what a byte buffer is for — the wrapper is correct and stays auto-converted. The defect is entirely in the CALLER, `net`'s own `adapterAddresses`, which walks the filled buffer as a linked record (`for aa := (*windows.IpAdapterAddresses)(unsafe.Pointer(&b[0])); aa != nil; aa = aa.Next`). `IpAdapterAddresses` is the corpus's most reference-dense converted struct — nine `ж<T>` fields, an `array<byte>` `PhysicalAddress` and an `array<uint32>` `ZoneIndices` where the native record has raw pointers and inline storage — so golib declines to alias the byte run as it and the reinterpret falls to a native-address box, after which the loop's OWN nil test fabricates a managed reference out of adapter bytes: `ACCESS_VIOLATION` in `ж<IpAdapterAddresses>.op_Equality`, killing the process. It was the wall standing behind the `GetAddrInfoW` fix — `dnsReadConfig` is `getSystemDNSConfig`'s only source of DNS servers on Windows — so without it no converted program on Windows could resolve a host name at all, and it also backs `net.Interfaces`, `net.InterfaceAddrs` and `Interface.MulticastAddrs`. The remedy is `GetAddrInfoW`'s, one structure size up: `manualConversionFuncs` turns `net.adapterAddresses` into a placeholder, and `src/core/net/windows/interface_windows_impl.cs` holds the buffer in NATIVE memory that never escapes the function, transcribes the whole chain into managed `ж<T>` boxes, and frees the native buffer eagerly in a `finally`. Three things generalize past this record. **(1) The output is a chain of chains.** Each adapter record carries SIX nested linked lists (unicast, anycast, multicast, DNS-server, prefix, WINS-server and gateway — five of which share one native shape), and every consumer reaches THROUGH a record into them, so a top-level copy alone would have moved the fabrication one hop out instead of removing it. **(2) Whether a managed pointer needs a `ManagedPointerTokens` handoff is decided by the GO DECLARATION, not by the data.** `AddrinfoW.Addr` is an untyped `syscall.Pointer` that the consumer casts by hand, so it needs a token; `SocketAddress.Sockaddr` is a TYPED `*syscall.RawSockaddrAny`, which converts to a `ж<syscall.RawSockaddrAny>` field carrying a managed box directly — no `unsafe.Pointer` round trip to survive, and therefore no token, no weak table and no anchor. Reaching for the token machinery here would have been ceremony. **(3) The transcription writes the image an EXISTING hand-own reads.** The consumers call `.Sockaddr()` on that field, which is `syscall`'s hand-owned decode — it flattens the managed `RawSockaddrAny` back to its 116-byte native image and decodes that — so the sockaddr transcription is the same inverse-flattening `syscall`'s own `GetAcceptExSockaddrs` performs for the accept path (Family at 0, `Addr.Data` covering 2..15, `Pad` covering 16..115), duplicated rather than shared because exposing it would put a non-Go symbol on a published package's public surface. Finally, the copy is FAITHFUL rather than minimal: `Length`, `AdapterName`, `DnsSuffix`, `Description`, `Flags`, `ZoneIndices`, `FirstPrefix`, the link speeds and the WINS list are carried although no consumer reads them today, because this record is the public shape behind `net.Interfaces` and a declared field left nil would be a SILENT divergence for the next consumer rather than a loud one. (Guarded by the `IpAdapterAddresses` behavioral **output** test. Its assertions are derived facts both sides compute over the same live host — the host's own adapter set is never printed, since it varies by machine and can change between the two runs — and they pin named native offsets: the loopback MTU is exactly `0xffffffff` reported as `-1`, `FriendlyName` at +72 must be non-empty, printable, unique and round-trip through `InterfaceByName`, `PhysicalAddressLength` at +88 must stay within the inline `[8]byte` at +80, and `127.0.0.1/8` plus `::1/128` are end-to-end proofs of both sockaddr flavors including the `OnLinkPrefixLength` read 56 bytes into a unicast entry. Proven failing-first: with the auto body restored the guard reports `exit code mismatch: C# -1073741819 vs Go 0`.)

**The same fork, with NO kernel anywhere in it: reinterpreting one MANAGED array as an array of another element type (`sha3.xorIn`/`copyOut`).** <!-- history: hand-owned 2026-08-16, on the Go 1.23 corpus. --> The two entries above both involve the OS, which makes it easy to file this whole family under "syscall marshalling". It is not about the OS at all. Go's sponge implementation views its own `[25]uint64` state as raw bytes —

```go
ab := (*[25 * 64 / 8]byte)(unsafe.Pointer(&d.a))
subtle.XORBytes(ab[:], ab[:], buf)   // absorb
copy(b, ab[:])                        // squeeze
```

— purely managed storage on both sides. A `byte[]` view over a `uint64[]` has no managed spelling (the same fact that made `crypto/subtle`'s `words()` — a `uintptr[]` view over a `byte[]` — hand-owned), so `pointerReinterpretManagedSource` excludes pointer-to-ARRAY targets and the site keeps the raw-address route: `(ж<array<byte>>)(uintptr)(new unsafe.Pointer(Ꮡd.of(state.Ꮡa)))`. That box is fine as an *address*; the defect is what happens when it is **dereferenced**. `~ab` reads an `array<byte>` STRUCT — a backing-store REFERENCE plus bounds — out of the keccak state's own DATA, i.e. fabricates a managed reference, and the first use of it is an `AccessViolationException` inside `slice<byte>`'s constructor that kills the process. **At Go 1.23 `crypto/tls` reached it on every TLS 1.3 ClientHello** (`mlkem768.NewKeyFromSeed → kemKeyGen → sha3.Sum512`, Go 1.23's `crypto/internal/mlkem768`). <!-- where it claimed 10 of the package's 17 remaining divergences. At go1.26.10 the ML-KEM code is crypto/internal/fips140/mlkem (mlkem768.go: NewDecapsulationKey768 → newKeyFromSeed → kemKeyGen), over crypto/internal/fips140/sha3, which takes the hand-owned keccakf route described below rather than this one. -->

**The emission is not wrong** -- there is no correct alternative, so at Go 1.23 the site was hand-owned (`src/core/vendor/golang.org/x/crypto/sha3/xor.cs`, `[module: GoManualConversion]`), and the remedy is `crypto/subtle`'s: `MemoryMarshal.AsBytes` over the array's own span is a genuine ALIASING view of the same backing storage, so the absorb's XOR lands in the real state and the squeeze reads it. Go's `cpu.IsBigEndian` branch is left exactly as converted; only the reinterpreting branch changes. (Guarded by `GolibTests.Sha3ReinterpretVectorTests` -- FIPS-202 vectors plus lengths straddling SHA3-256's 136-byte rate and an unaligned sub-slice, checked against the OS SHA-3 implementation; the vendored package has no `_test.go` in GOROOT and is not importable from a behavioral test, and an MSTest tier binding a converted package follows GolibTests' own reference to `core/sort` (`GolibTests.csproj`). Neutering the fix is a RUN control: the auto-converted `xor.cs` does not merely fail the vectors, it KILLS the test host with the AccessViolation above.) *(Since Go 1.24 `golang.org/x/crypto/sha3` is not vendored and this file does not exist; the standard library's Keccak lives in `crypto/internal/fips140/sha3`, whose hand-owned `keccakf.cs`/`keccakf_impl.cs` take the reverse view — the `[200]byte` state as `[25]uint64` — by the same `MemoryMarshal.Cast` remedy. The MSTest guard was re-pointed to `crypto/sha3`, whose `Sum256`/`Sum512`/`SumSHAKE256` drive the same xorIn/copyOut pair; the disposition is recorded at `src/tests/GolibTests/GolibTests.csproj:231-245`.)*

**The same fork one RANK up — a NESTED array view, and why a native-backed array view does not reach it (`internal/chacha8rand.setup`/`block_generic`).** sha3's is a `[200]byte` view of a `[25]uint64`: same rank, different element type. chacha8rand opens one `[32]uint64` allocation as `(*[16][4]uint32)(unsafe.Pointer(buf))` and that again as `(*[16][2]uint64)(unsafe.Pointer(b32))` — different element type **and** different RANK. The failure is the mild end of the fabrication: the buffer is ZEROED at the first call, so the `array<array<uint32>>` struct read out of it has a null backing, i.e. **length zero**, and the first index panics `index out of range [0] with length 0` rather than access-violating. `TestBlockGeneric` is the test that reaches it, and the panic site — golib's `array<T>.get_Item` — is the same one `html`'s map-miss produced from a completely unrelated root, which is worth stating plainly: **`get_Item` is the DETECTOR of an unshaped array, never the defect**; two correlated crashes at one golib line were two different producers.

**A native-backed array view would not reach it either**<!-- design: docs/phase4/DESIGN-native-array-view.md (internal record) -->, and the reason generalizes: a native-backed `array<T>` can hold blittable elements in raw bytes, and `array<uint32>` is not blittable — a `[16][4]uint32` view needs sixteen `array<uint32>` STRUCTS, which is exactly the thing that cannot live in the buffer. So the two functions are hand-owned: `manualConversionFuncs["internal/chacha8rand"]` suppresses both functions and `chacha8_impl.cs` provides them, taking `MemoryMarshal.Cast<uint64, uint>` over the array's own span — the sha3/subtle remedy, one rank up. `block` was already hand-owned there (Go implements it in ASSEMBLY on amd64/arm64) in a scratch-and-pack shape, and the new `block_generic` computes IN PLACE through the aliasing view using the package's own auto-converted `qr`, so `TestBlockGeneric` still compares two implementations that share no code — what it newly proves is that the aliasing view WRITES THROUGH. <!-- Measured: internal/chacha8rand 3 → 4 of 4, "status": "validated", 0 disclosed. --> The seam's kernel-free reproduction is preserved directly in golib by `GolibTests.ArrayShapeReinterpretTests`, which measures the raw route's length-zero answer and pins the span view's write-through in both directions — so the witness stays in golib's own tests whatever the conversion does.

**The same fork with a LOUD failure instead of a silent one — a reinterpret to a LARGER struct, and an assert that kills the process (`reflect.rtype.FieldByIndex`).** Every entry above turns on a fabricated managed reference; this one is decided a step earlier, by SIZE, and it is worth stating separately because the remedy is cheaper and the diagnosis is misleading in a new way. Go's `(*structType)(unsafe.Pointer(t))` re-views an `*rtype` as the struct-kind specialization that begins with the same `abi.Type`. `ReinterpretAliasesStorage` requires the destination to FIT in the source, and `structType` is strictly LARGER than `rtype` — it carries `PkgPath` and `Fields` past the embedded `Type` — so the alias arm never engages and the pair takes the raw-address route. The derived box therefore names storage that is not a `structType`, and the descent `Ꮡt.of(structType.ᏑType)` yields an `abi.Type` with no managed cargo: `sysType` is null. The very first statement of the auto body, `toType(&t.Type)`, then trips `canonType`'s synthType-was-bypassed assertion — a `System.Diagnostics.Debug.Assert`, which in a Debug build **terminates the process** (`0x80131623`).

That failure mode is the part worth carrying. It is not a fault at a later read, and it is not a test failure: the host DIES, so every remaining test in the file reports no result at all. `encoding/xml` reaches it from `getTypeInfo → addFieldInfo` on any `Unmarshal` of a struct with a promoted field, and every test after the first such call would report **no result** rather than a failure — which reads like a missing or mis-run suite rather than one dead call, the same silent loss `findFirstFile1` and `readReparseLink` cause. <!-- 15 encoding/xml verdicts came back empty, when measured --> A comment in `value_impl.cs` asserted this branch was dead ("synthType always stamps sysType… every canonType caller feeds a synthType box or nil"); it was not, and an assert that documents itself as unreachable is exactly the one to distrust.

The remedy is smaller than the blittable-mirror and byte-buffer answers above, because nothing native is involved and no layout has to be transcribed: the reinterpret exists only to reach a descriptor the receiver ALREADY holds. `manualConversionFuncs` turns `rtype.FieldByIndex` into a placeholder and `value_impl.cs` seeds from `common()` — the rtype's own synthType-stamped `abi.Type`, which IS the value Go's `&t.Type` names after the reinterpret — so no `structType` is ever synthesized. Go's index walk is kept verbatim, and each hop goes through the already-hand-owned `rtype.Field`, so the promoted-field projection stays the one `GoReflect` provides. <!-- Measured: encoding/xml 369 → 384 of 386, canaries fmt 63/63 and encoding/json 491/491 unmoved. --> **The general lesson for this family: when the reinterpret's target is a struct-kind SPECIALIZATION that only extends the source, prefer reaching the shared prefix directly over re-viewing the whole record** — the specialization's extra fields are exactly what makes the alias unrepresentable, and they are usually not what the code wanted.

⚠ **What did NOT land, and why it is recorded rather than shipped.** The failure MODE is the expensive half: an `AccessViolationException` cannot be recovered, carries no diagnostic, and names whichever consumer first touched the fabricated reference rather than the reinterpret that built the box. A refusal was therefore built and measured -- `ж<T>` raising a contained panic instead of reading. **Two counter-examples, both found by gates rather than by reasoning, sank it.** (1) `RuntimeHelpers.IsReferenceOrContainsReferences<T>()` alone is too wide: `time.syncTimer`'s `~Ꮡc.Reinterpret<channel<Time>, unsafe.Pointer>()` lands on the same address route because `unsafe.Pointer` is a CLASS, and reading it yields the real channel object -- type-CONFUSED rather than fabricated, which is the managed-referent model the corpus is built on. Refusing it took down `time.NewTimer` and every `crypto/tls` test that opens a pipe. Adding a `typeof(T).IsValueType` term fixed that. (2) The narrowed form still regressed `ArrayCastDerefClone`, the behavioral guard for this very fork: its `*(*Row)(unsafe.Pointer(&r))` over a ZERO-valued array reads an `array<nint>` whose fabricated backing reference is **null**, which `array<T>`'s null-safe zero value absorbs -- so the site produced garbage harmlessly, which is exactly the "compiles and does not crash" bar raw-metal stubs are held to, and the refusal turned it into `exit 2`. **The distinction the remedy actually needs is not the pointee's TYPE but whether the fabricated reference comes out NULL** -- and that cannot be tested without first materializing a `T` with a wild reference in a stack slot, which is itself unsafe. So the class keeps the AccessViolation for now; the corpus files carrying the shape (most of them under `runtime`, plus <!-- 43 files, 26 under runtime, at the time --> `internal/syscall/windows/registry`'s `SetDWordValue`/`SetQWordValue` and `reflect`/`runtime`'s `name.pkgPath`) are each fixed when a suite reaches them, and the null-check sketch is the starting point for whoever revisits it.

**Atomic pointer ops on a MANAGED pointer field read/write the reference, not a `uintptr`.** The lock-free-cache idiom `atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&x.field)))` / `atomic.StorePointer(…, unsafe.Pointer(v))` — where `x.field` has type `*T` and so holds a `ж<T>` reference — cannot go through the literal conversion: `new @unsafe.Pointer(v)` round-trips the managed reference through its (transient) address, and `(ж<@unsafe.Pointer>)(uintptr)(FromRef(ref …field))` dereferences raw memory, losing GC identity (it NRE'd on the very first read — x/sys/windows's `LazyDLL`/`LazyProc` proc caches at package-init). `convCallExpr.managedAtomicPointerLoad` recognizes the load through `&Z` with `Z` of an unnamed pointer type, and `atomicSlotWrite` (`unsafeSlotWrite.go`) the writes through any `**T`, and each emits golib's managed-referent overloads on the **field box** directly: `atomic.LoadPointer(Ꮡx.of(T.Ꮡfield))` → `ж<ж<T>>` → `Volatile.Read` of the `ж<T>`, returned as the `unsafe.Pointer` that retains it (`FromPinnedBox`), and `atomic.StorePointer(Ꮡx.of(T.Ꮡfield), v)` → `Volatile.Write` of the plain `ж<T>` (the stored value unwrapped from its `unsafe.Pointer(…)` conversion). `SwapPointer` and `CompareAndSwapPointer` take the same route (`Interlocked.Exchange`, and a compare by Go pointer equality), and a stored or compared value that is not an `unsafe.Pointer(…)` conversion of the slot's own type, such as an `unsafe.Pointer` variable, is passed as the box it retains: `atomic.CompareAndSwapPointer(Ꮡnp, @unsafe.Pointer.To<node>(cur), Ꮡ(new node(14)))`. The load returns the `Pointer` so it can be passed on where Go passes an `unsafe.Pointer` (it was CS1503 as a `ж<T>`). (Guarded by the `UnsafePointerCastStore` behavioral output test, which runs the four operations through the cast on a local, a global and a field, from nil and live.) The overloads are additive — a `ж<ж<T>>` argument never matches the existing `ж<@unsafe.Pointer>` (`= ж<Pointer>`) signature, so ordinary `unsafe.Pointer` atomics are untouched. The load stays `unsafe.Pointer`-typed to Go, so a caller's `== nil` still renders `(uintptr)… == nil`; the `ж<T> → uintptr` operator (above) yields 0 for a nil box, so the nil test is correct with no change to the surrounding emission. Blast radius is only the packages using the idiom (x/sys/windows and a handful of stdlib sites), each a pure re-shaping to the managed overload; the behavioral corpus is byte-identical. (Guarded by the `ManagedAtomicPointer` behavioral **output** test — a `*proc`-field lock-free cache initialized once and re-read, vs Go; it NRE'd before the fix.) A stored value that is a pointer PARAMETER, or the pointer RECEIVER of a direct-ж method, renders in pointer context, as its box: either bare name is the deref'd value alias, which bound neither overload (protobuf's `StoreMessageInfo`, CS1503 twice, while the `LoadPointer` twin, with no value argument, compiled). Parentheses around the operand (`unsafe.Pointer((mi))`) do not change it. A parameter's alias then goes unused and the parameter keeps its Go name: `atomic.StorePointer(Ꮡms.ᏑatomicMessageInfo, mi);`; a receiver stores its box, `atomic.StorePointer(ms.ᏑatomicMessageInfo, Ꮡmi);`. (Guarded by the `AliasEmbedMapPtrAtomicStore` behavioral output test.)

The mint depends on how the pointer argument **renders**. A genuine box — an address-of expression, a local pointer variable, a pointer field, a call result, and a pointer *parameter*, which renders as its box `Ꮡp` in pointer context — mints through a retaining door (`FromBox` / `FromPinnedBox`). A **deref-aliased** pointer *receiver* — a `this ref T` receiver, which has no box and renders as the pointed-to value alias — takes its ref directly: `FromRef(ref p)`. <!-- history: that arm was first written for pointer parameters under the earlier FromRef(ref (box).Value) mint, where .Value on a deref alias was CS1061 (runtime select.go unsafe.Pointer(pc0) and heapdump.go unsafe.Pointer(pstk), both *uintptr parameters, which take the element-aliasing AliasPointer route). --> Detection reuses `exprIsDerefAliasedPointer` (the same discriminator the pointer-reinterpret block uses). The `guintptr`/`muintptr` receiver family (`runtime2.go` `(*uintptr)(unsafe.Pointer(gp))` inside `guintptr.cas`) takes this form too — `ref (gp).Value` would bind the generated wrapper's `Value` *property* (CS0206); the CAS it feeds (`atomic.Casuintptr`) is a `partial` asm stub, so the copy-box semantics match the established reinterpret precedent (compile-milestone bar; the faithful managed-referent `ж<T>` model for those types remains a separate effort). (The bare `unsafe.Pointer(p)` pin stays exercised across the stdlib — runtime `select.go`/`heapdump.go`, and `runtime2.go`'s genuine `*guintptr`→`*uintptr` reinterpret here, whose differing element types keep it off the identity path. The `UnsafePointerParamPin` behavioral **output** test guards the same-type **identity collapse** of the `(*uintptr)(unsafe.Pointer(p))` shape it originally used — see *A SAME-TYPE reinterpret … collapses to the pointer itself* below — where the whole conversion elides to the box; a `(*byte)(unsafe.Pointer(&value))`-style DIFFERENT-type reinterpret still pins through `FromRef`.)

**Inside a pointer-receiver method, only the receiver and a pointer parameter take `FromRef` when the conversion is consumed as a number.** `convCallExpr`'s receiver arm (an `unsafe.Pointer(x)` whose result is consumed as a number, in a method whose receiver is `*T`, with `x` a `*T`) emits `(uintptr)@unsafe.Pointer.FromRef(ref x)`. That is right only when `x` renders as the pointed-to value: the receiver (`ref var h = ref Ꮡh.DerefOrNull()`) and a pointer parameter. Keyed on the TYPE alone, it also took a local copy, `p := h; poke(unsafe.Pointer(p), 8)`: `p` holds the BOX, so `FromRef(ref p)` was the address of the local's own slot and the write never reached `h` (Go `7 8`, converted `7 0`, compiling and silent). The arm now asks `exprIsReceiverOrDerefdPointerParam` first: the receiver matched by OBJECT identity, so a receiver whose C# name was renamed (`Δp` in runtime's `notInHeap.add`, where `p` is also a type and a method) still takes it, or a pointer parameter. A local, a field or anything else falls through to the retaining door above: `poke(@unsafe.Pointer.FromPinnedBox(p), 8)`. Guarded by the `UnsafePointerReceiverCopy` behavioral output test (the receiver, a parameter, the folded `(*int)(unsafe.Pointer(p))`, a field, a renamed receiver, and two local copies). Wherever the receiver's box is in scope the converter emits the box in place of `FromRef`: see [a pointer receiver inside its own method](#unsafepointeruintptrp--n-is-emitted-as-unsafeaddp-n--the-moved-pointer-keeps-what-p-carries).

**Returning an `unsafe.Pointer` parameter whole is a plain value return.** The return path boxes a *pointer parameter* returned whole (`return p` → `return Ꮡp` — the value alias cannot bind the pointer result), and the pointer-result check counts the `UnsafePointer` basic as a pointer. But an `unsafe.Pointer` parameter renders as a plain **value** param (`@unsafe.Pointer zero`) with *no* box, so a `Ꮡ` prefix would reference a nonexistent `Ꮡzero`/`Ꮡv`/`Ꮡfd` (CS0103 — runtime `map.go` `mapaccess1_fat`/`mapaccess2_fat`'s `return zero`, `mem_windows.go`, and `panic.go` `readvarintUnsafe`'s tuple return). The box form applies only when the returned parameter's own type is a **genuine `*T`** (deref-aliased, so `Ꮡp` exists); an `unsafe.Pointer` param returns as-is. (Guarded by the `UnsafePointerParamPin` extension — the whole-return, tuple-return, and genuine-`*T`-control shapes, values vs Go.) <!-- cleared 4 runtime CS0103, 63 → 59 -->

The **reverse** direction — reinterpreting a raw address *as* a pointer, `(*T)(p)` where `p` is an `unsafe.Pointer` (or `uintptr`) — is the reinterpret pattern referenced above. Its result is the pointer type `ж<T>`. A plain `(ж<T>)p` cast is `CS0030`: because `unsafe.Pointer` is `Pointer : ж<uintptr>`, reaching `ж<T>` needs the two chained user-defined conversions `Pointer → uintptr → ж<T>`, and C# performs at most one user-defined conversion in a cast. The converter emits golib's typed conversion, `@unsafe.Pointer.To<T>(p)` ([its own section](#tp-over-an-unsafepointer-is-emitted-as-unsafepointertotp--the-typed-pointer-keeps-what-p-carries)), which takes the pointer and what it carries. <!-- history: until 2026-11-14 the converter routed explicitly through `uintptr`, `(ж<T>)(uintptr)(p)`, and every form in this paragraph was spelled with that cast. --> <!-- history: a span view routed through the number, `(T*)(uintptr)(p)`, until W12 retired it. --> golib's `explicit operator ж<T>(uintptr value)` (with `uintptr(Pointer) => Value`, the address the pointer holds) is the conversion of a number: a native-address box, or the very box a managed pointer's order token names (see [A reinterpreted raw address ALIASES native memory instead of boxing a copy](#a-reinterpreted-raw-address-aliases-native-memory-instead-of-boxing-a-copy)). <!-- history: the operator boxed a COPY of the T read there when this arm was written. --> The deref `*((*unsafe.Pointer)(k))` then adds `.Value`: `(@unsafe.Pointer.To<@unsafe.Pointer>(k)).Value` — Go's read of the `unsafe.Pointer` stored at `k`. This is the identical routing the *dereference* path (`(*int)(p)` inside `*(...)`) uses via its `isPointerCast` flag, extended to the two shapes that do **not** set that flag: a bare call **argument** `atomicwb((*unsafe.Pointer)(ptr), new)` (runtime `atomic_pointer.go`) and an **extra-paren** deref `*((*unsafe.Pointer)(k))` (`internal/runtime/maps`' indirect key, `*((*unsafe.Pointer)(slotKey))` — `convStarExpr`'s dereference branch sees a `ParenExpr`, not the `CallExpr`, so it never marks the cast). Gated to a **pointer-result** conversion whose **argument** is a raw address (`unsafe.Pointer`/`uintptr` basic); the pointer-to-*named*-type value conversion `(*Base)(defPtr)` (below) has a `*T` argument, is handled earlier, and is not affected. Like every reinterpret through the `uintptr` round-trip, this is memory-layout-dependent code whose runtime values are **not the contract** — golib's own `map<K,V>` is what actually runs; the converted map implementation only needs to compile. (Guarded by the `UnsafePointerReinterpret` behavioral **Compile + Target** test — both the extra-paren deref and the bare-argument shapes.) <!-- cleared all 21 unsafe.Pointer → ж<unsafe.Pointer> CS0030 in runtime, 137 → 114 -->

**A SAME-TYPE reinterpret `(*T)(unsafe.Pointer(p))` where `p` is already `*T` collapses to the pointer itself.** Converting a `*T` to `unsafe.Pointer` and back to the *same* `*T` is a no-op identity in Go — the language spec makes `(*Builder)(abi.NoEscape(unsafe.Pointer(b)))` exactly `b.addr = b` (strings.Builder's copy-by-value guard; the type's own TODO says to revert it to that once escape analysis improves). The `uintptr` round-trip above is **wrong** for this shape: a round-trip that copies would make `b.addr` a fresh box over a *copy* of the receiver, never reference-equal to it — and the guard's own `b.addr != b` self-check would FALSE-PANIC on the second call to any `strings.Builder` method (a `Grow` then a `WriteString`, or `strings.Join`'s repeated `WriteString`): `panic: strings: illegal use of non-zero Builder copied by value`. <!-- It surfaced in the converted fatih/color -recurse sample the moment color was enabled, when golib's ж<T>(uintptr) dereferenced-and-copied. --> `convCallExpr.pointerReinterpretIdentitySource` intercepts this exact shape at the top of the conversion path — a `(*T)(…)` whose source, after peeling an optional escape-analysis identity wrapper (`abi.NoEscape` or a package-local `noescape`, matched by name **and** `unsafe.Pointer→unsafe.Pointer` signature), is `unsafe.Pointer(p)` with `p` of the *identical* pointer type `*T` — and emits `p`'s **box** directly (in the `isPointer` context, so a deref-aliased receiver/param renders `Ꮡb`, not its value alias `b`):
<!-- illustration: adapted, owed a real excerpt -->
```csharp
internal static void copyCheck(this ж<Builder> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();
    if (b.addr == nil) {
        b.addr = Ꮡb;                       // was (ж<Builder>)(uintptr)(abi.NoEscape((uintptr)@unsafe.Pointer.FromRef(ref b)))
    } else if (b.addr != Ꮡb) {
        throw panic("strings: illegal use of non-zero Builder copied by value");
    }
}
```
This preserves pointer identity AND shared storage (a write through the reinterpreted pointer flows back, unlike a copy). A **different** element type is a genuine reinterpret and keeps the `uintptr` round-trip; the interception is `(*T)`-target- and same-element-type-gated (`types.Identical(srcElem, targetElem)`), so it fires ONLY for the identity. Across the stdlib it gives a small set of sites (`strings.Builder.copyCheck`, `internal/reflectlite`, `internal/syscall/windows/registry`, `os`, `syscall`, and some `runtime` sites) the correct box form, and nothing else changes; the bare `unsafe.Pointer(p)` pin and the genuine-reinterpret round-trip both remain and stay compile-guarded by the full build. <!-- At landing, over the 302-package stdlib: exactly 8 sites (three of them runtime); the bare unsafe.Pointer(p) pin in 61 files and the genuine-reinterpret round-trip in 130. --> (Guarded by the `PointerReinterpretIdentity` behavioral **output** test — a Builder-style `copyCheck` self-reference called repeatedly must NOT panic, and a genuine copy-by-value MUST still be caught, vs Go — plus the identity-collapse arms of `UnsafePointerParamPin` (param/receiver/field), `PointerSelectorDeref`, and `PointerCastSliceRange`.)

**The identity also collapses when the source pointer is reached DIRECTLY — `*(*T)(p)` / `(*T)(p)` with `p` already `*T`.** This is the same no-op, minus the `unsafe.Pointer` hop: Go's way of re-reading a pointer at a fixed type. Unrecognised, the deref path would make it worse than the round-trip above: `convStarExpr`'s casted-pointer-deref branch sets `isPointerCast`, and taking that flag *alone* as licence to emit the raw-address bridge `(ж<T>)(uintptr)(p)` is wrong, because `isPointerCast` means only "this conversion is the operand of a deref" — it says nothing about the source being an **address**, and the bridge is only ever correct for one that is. A typed Go pointer is a managed **box**, and a deref-aliased pointer parameter renders as that box's *value alias*, so the `(uintptr)` leg has no conversion at all:

<!-- illustration: not converter output -->
```csharp
// Go:  func derefStruct(p *Pt) Pt { return *(*Pt)(p) }
internal static Pt derefStruct(ж<Pt> Ꮡp) {
    ref var p = ref Ꮡp.Value;
    return ~(ж<Pt>)(uintptr)(p);           // CS0030: cannot convert 'Pt' to 'uintptr'
}
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
internal static Pt derefStruct(ж<Pt> p) {
    return ~p;                             // the box, dereferenced in place
}
```

`pointerReinterpretIdentitySource` accepts either source form — the direct pointer, or one unwrapped from `unsafe.Pointer(p)` — so the identity is intercepted before the bridge is ever considered. Emitting the box is correct for all three uses at once: a **value read** copies (`~Ꮡp`, plus the array `.Clone()` where the element is an array), an **lvalue write** lands on the real storage (`(Ꮡp).Value = …`) rather than on the round-trip's copy, and **pointer identity** is preserved. Note the recognition must stay pinned to a genuine `(*T)(…)` **conversion** — its `Fun` must denote a type. Matching on argument type alone collapses any one-argument *call* that takes and returns the same pointer type, silently deleting it (`advance(a)` → `a`, `Ꮡp.Swap(Ꮡa)` → `Ꮡa`). <!-- The no-regression check caught exactly that, across 13 behavioral projects. --> The corpus-wide footprint is tiny <!-- two lines in one file --> — `time.NewTimer`/`AfterFunc`'s `(*Timer)(newTimer(…))`, where `newTimer` already returns `*Timer`, loses a redundant identity cast — because the CS0030 shape needs a pointer *parameter*, which the stdlib's own reinterprets never use; the defect bites converted end-user code and behavioral guards. (Guarded by the `TypedPointerCastDeref` behavioral **output** test — struct, named-numeric, via-`unsafe`, non-deref, lvalue, and local-pointer shapes, plus the one-argument-call over-match control — and by the strengthened `ArrayCastDerefClone`; both verified to FAIL with the fix neutered, with that exact CS0030.)

**Still routed through the bridge (a known gap):** a typed-pointer source whose element type *differs* but shares an underlying — Go permits `(*T)(p)` there — is only partly covered by the named↔named and named↔basic re-box routes below; a pair of array types has its own route, also below. A tag-differing struct pair (`types.Identical` counts tags, Go's conversion rule does not) and a named ↔ unnamed struct pair fall through to the raw-address bridge and mis-render. None occurs in the stdlib corpus, and narrowing the bridge gate without a correct box→box route for them merely trades one broken form (`(ж<Row>)(uintptr)(p)`) for another (`(ж<Row>)p`), so the gate is left as-is and the shapes are recorded here.

A deref whose **starred inner is a func type** (or any non-identifier type) — `*(*func())(add(…))`, runtime `panic.go`'s deferred-slot read `return *(*func())(add(p.slotsPtr, i*…)), true` — misses the identifier-gated cast-deref branch and falls to the default deref path, which must **wrap the cast before `.Value`**: C# postfix binds tighter than a cast, so a naked `.Value` re-binds onto the cast's *inner* operand (`(ж<Action>)(uintptr)(add(…)).Value` reads the inner `@unsafe.Pointer`'s `uintptr` — CS0029 `ж<Action>`→`Action` in the tuple return). The default deref wraps any type-conversion operand: `(((ж<Action>)(uintptr)(add(…))).Value, true)`. **Indexing** a reinterpret result directly needs the same wrap: for `(*[2]uint64)(x)[0] = 0` (runtime `malloc.go`), appending the pointer-to-array auto-deref `.Value` and the index to the cast render — `(ж<array<uint64>>)(uintptr)(x).Value[0]` — would read the inner `@unsafe.Pointer`'s `uintptr` and index it (CS0021), so the index emission wraps a type-conversion base the same way: `((ж<array<uint64>>)(uintptr)(x)).Value[0]`. (Guarded by the `UnsafePointerReinterpret` extensions — the func-type deref in a tuple return and the indexed reinterpret write/read.)

The unsafe builtins `unsafe.Add`, `unsafe.Slice`, and `unsafe.String` accept a length/offset of **any integer type** (Go's `IntegerType` constraint, which includes `uintptr`/`uint`). golib's implementations therefore take a generic `IBinaryInteger` length, truncated to the `int` offset — so `unsafe.Slice(p, uintptrLen)` binds without an explicit cast (a plain `nint` parameter rejected a `uintptr`/`uint` argument with CS1503). (Guarded by `UnsafeBuiltinIntegerLen`.)

Passing an `unsafe.Pointer` **argument to an `unsafe.Pointer` parameter** keeps the `@unsafe.Pointer` struct value — `add(p, x)`, not `add(p.Value, x)`. The struct is an exact match for the parameter. (Guarded by `UnsafePointerArgPassing`.)

**A pointer to an array converted to a pointer to another array type is the same pointer.** With `type arr [3]int`, `type sib [3]int`, `var b arr` and `var a [3]int`:

| Go | C# |
|:--|:--|
| `(*[3]int)(&b)` | `Ꮡb.Reinterpret<arr, array<nint>>()` |
| `(*sib)(&b)` | `Ꮡb.Reinterpret<arr, sib>()` |
| `(*arr)(&a)` | `Ꮡa.Reinterpret<array<nint>, arr>()` |

`Reinterpret` answers a box of the destination type over the source's own elements (`SharedArrayBox<T>`, golib): the two wrappers are different C# types, so they cannot be one slot, but a Go array's elements never move once they exist, because an assignment to the array copies into them. So an element or a whole array written through either pointer is read through the other, and the elements of a variable that nothing has used yet are created on the variable, not on a copy. The rest of the pointer is the source's: two conversions of one pointer are equal and are one map key, `&(*[3]int)(&b)[1] == &b[1]`, `unsafe.Pointer` of either has one number, a weak pointer or a cleanup made from the converted pointer follows the variable, a conversion back is the pointer it started from, and a nil pointer converts to nil. `reflect.Value.Convert` takes the same route. A generated array type gives the shared elements through `IGoArrayStorage<TSelf, E>`. A conversion passed straight to a parameter that was lowered to `ref` makes no pointer; it keeps the hoisted temp of [row 5](#the-lowered-emission-row-by-row--the-seven-argument-shapes-in-emitted-code). (Guarded by the `ArrayPointerConversion` behavioral test, output-compared with Go, and `SharedArrayPointerTests` in GolibTests; the element writes also by `NamedArrayWrapper`.) <!-- 2026-12-22, claude/c1-array-pointer-conversion-own. The form before was a new box over the shared backing, `Ꮡ((Ꮡb).Value.Value)` and `Ꮡ((sib)(…).Value.Value)`: elements flowed through, but the pointer was equal to nothing, a nil source panicked, `(*arr)(&a)` was CS0030, and `*(*[3]int)(&h.s) = v` in a file that does not import unsafe was CS0103. The shape came from crypto/internal/edwards25519 scalar.go at Go 1.23, where fiatScalarFromBytes parses INTO `&s.s` on a virgin receiver. -->

**The `uintptr → ж<T>` raw-address reinterpret operator is `explicit` by design.** It mints a pointer from an arbitrary address (the runtime-unsafe reinterpret seam) <!-- history: when this rule was written it boxed a copy of the value read there. --> — never something to happen silently, and every converter-emitted reinterpret already uses explicit cast syntax (`(ж<T>)(uintptr)(p)`). As an *implicit* conversion it also poisoned overload resolution: a `uintptr` argument converted to **both** an `@unsafe.Pointer` parameter (via the numeric `uintptr ↔ Pointer` operators, which stay implicit) and any `ж<T>` parameter, so a **free function and a same-named pointer-receiver method** — runtime's `func add(p unsafe.Pointer, x uintptr)` (stubs.go) vs `func (p *notInHeap) add(bytes uintptr)` (malloc.go), both emitted as static `add` overloads in the package class — were ambiguous (CS0121) at every free-call site whose argument is a **pin of a boxless receiver**: inside a `ref` method, `unsafe.Pointer(b)` emits the `uintptr`-typed `(uintptr)@unsafe.Pointer.FromRef(ref b)` (runtime `mprof.go`'s stack-record walkers, `add(unsafe.Pointer(b), …)`; at Go 1.23 also `map.go`'s `b.keys()`/`b.overflow()`/`b.setoverflow()` <!-- 6 sites at the time -->). With the operator explicit, the `uintptr` argument binds only the `@unsafe.Pointer` overload. The reverse `ж<T> → uintptr` (box → address) operator remains implicit — producing a number is not a silent deref. (Guarded by the `FuncVsMethodOverload` behavioral **output** test — the free `add` + direct-ж method `add` overload pair with the boxless-receiver pin call shape, plus both method-call forms, values vs Go.) <!-- cleared all 6 runtime CS0121, 59 → 53 -->

**A cross-package type reference emits its `using <alias> = <namespace>;` even when the file did not import the package under a usable name.** A foreign type renders in short-alias form — `pkg.Type` (`time.Duration`, `abi.Kind`) for a named type, `@unsafe.Pointer` for the `unsafe.Pointer` basic — which resolves only through a file-local alias (`using time = time_package;`, `using @unsafe = unsafe_package;`). That alias is normally generated from a *canonical* (unaliased) `import`, but a file can reference a foreign type with no such import through three routes: **type inference** — a *same-package* function returns a foreign type, so the caller infers a local of that type but never writes `pkg.` and need not import the package (runtime `preempt.go`: `fd := funcdata(f, i)`, where `funcdata` returns `unsafe.Pointer`); a **blank import** (`_ "pkg"`, side-effects-only — **no `using` is emitted for it at all**: a `using _ = <ns>;` would hijack C#'s `_` DISCARD for the whole file, so a deconstruction discard (`(w, _) = w.ensure(…)`, runtime `tracetime.go`) would bind the namespace alias instead (CS0118 + CS0029); the import is recorded as a comment, and a genuine type reference still gets its canonical alias from this machinery — e.g. `symtabinl.go`'s `_ "unsafe"` for `//go:linkname`); or an **aliased import** (`import u "unsafe"`, whose alias `u` differs from the canonical `pkg.Name()` prefix the type reference uses). Without a supplied alias each is CS0246, so the converter walks every emitted type (`collectTypePackages`, called from `getAliasQualifiedTypeName` — named types by `pkg.Path()`, an `unsafe.Pointer` basic by the pseudo-path `"unsafe"`, recursing through pointer/slice/array/map/chan/generic/func-signature so a `[]time.Duration` element registers too) and, at file close (`visitFile`), supplies the canonical `using <alias> = <namespace>;` for every referenced foreign package the file did not already import canonically. It is idempotent-safe — a canonical import records its path in `canonicalAliasImported`, so `visitFile` never re-emits (duplicates) it — and a non-canonical alias (`using u = unsafe_package;`) coexists with the added canonical one without conflict. It is also **collision-guarded**: the synthesized `using <alias> = <namespace>;` is skipped when its canonical `<alias>` was already bound to a *different* namespace by a real import — cryptobyte's `asn1.go` imports both `encoding_asn1 "encoding/asn1"` (referenced by type, so it reaches this loop) and the subpackage `.../cryptobyte/asn1` (unaliased → alias `asn1`), so synthesizing `using asn1 = encoding.asn1_package` would duplicate the subpackage's `using asn1` (CS1537). The real imports' emitted aliases are tracked per file (`importAliasesEmitted`); the parent stays reachable through its `encoding_asn1` alias, so skipping the canonical one is safe (a non-colliding canonical alias is still supplied — no churn). (The *separate* defect that the type reference itself renders `asn1.ObjectIdentifier` rather than the file's `encoding_asn1.ObjectIdentifier` — `getAliasQualifiedTypeName` uses the canonical alias, not the file's non-canonical one — is tracked independently.) This is the *type-reference* analog of the method-call `addMethodPackageNamespaceUsing`. (Guarded by `UnsafePointerInferredNoImport` — the `unsafe.Pointer` basic arm, scalar/composite/blank-import variants — and `InferredForeignTypeNoImport` — the generic named arm, an inferred `*strings.Reader` in an `fmt`-only consumer.)

**That supplied alias must carry the collision rename.** When the referenced package's using alias is `Δ`-renamed because a same-named CHILD namespace is visible from the import closure (`go.sync`, contributed by `sync/atomic`; `go.unicode`, by `unicode/utf8` — the same CS0576 collision that renames a *canonical* import's alias, above), `getAliasedTypeName` already renders the short-form type reference through the renamed qualifier (`Δsync.Mutex`, `Δunicode.Range16`). Composed from `packageUsingAlias` alone — the bare, unrenamed name — the `visitFile` supply loop's alias would be `using sync = sync_package;` (or `using unicode = unicode_package;`) while the reference reads `Δsync.Mutex`: the alias would bind nothing (CS0246), and would itself collide with the child namespace (CS0576). So the supplied alias is routed through `importQualifier` (`getSanitizedImport(importQualifier(alias))`, the same rename every canonical import applies), so the emitted `using Δsync = sync_package;` matches the reference. `importQualifier` is a no-op for any package whose alias is not renamed, so a non-colliding supplied alias stays byte-identical. The trigger is a file that reaches a renamed package's type through the supply route rather than a canonical import — overwhelmingly a **dot import** (`. "sync"` / `. "unicode"`), where the dot brings names in via `using static` yet the converter still qualifies the type, and no canonical `using <pkg> = …` is emitted to carry the rename. Production stdlib code essentially never dot-imports, so a wrong supplied alias stays latent as an *unused* one (reflect's `value.go`/`makefunc.go` infer `sync` without importing it, and never reference the alias); it matters in an EXTERNAL (`_test`) variant that dot-imports the package under test, which `unicode`'s `letter_test.go` does (`. "unicode"` + qualified `Range16`/`RangeTable`/`CaseRange`). <!-- When this was fixed every compiling site had the alias unused, so the change only ever flipped an unused alias (compile-neutral) or fixed a broken one. --> (Guarded by the `DotImportRenamedPackage` behavioral test — `. "sync"` with a `*Mutex` type reference forcing the qualified `Δsync.Mutex` position, output-compared vs Go; neutering the fix reproduces the reported `CS0246: 'Δsync' could not be found`.)

**`uintptr(unsafe.Pointer(x))` builds no `Pointer` object — the operand converts straight to `uintptr`.** <!-- history: added 2026-08-03 (r39c). --> Rendering Go's most common syscall idiom as `(uintptr)new @unsafe.Pointer(x)` would build a provably dead object. golib's `Pointer` is a `ж<uintptr>` whose value-taking constructor takes only a `uintptr`, so the operand is ALREADY converted — by `implicit operator uintptr(ж<T>)`, the very operator the enclosing cast would use — before the wrapper exists; the wrapper stores that finished number in its own one-element slot, and the cast reads it straight back out. The round-trip is the identity, exactly: `uintptr(Pointer)` returns `value.IsNull ? 0 : value.Value`, and the constructor marks the box nil precisely when the address is 0 (`base(value, value == 0)`, with `ж<uintptr>`'s value-peeking `IsNull` arm unable to fire for a value-typed pointee). So the wrapper is not emitted. (Outside this peephole a POINTER operand of `unsafe.Pointer(x)` mints through a retaining door such as `@unsafe.Pointer.FromPinnedBox(x)`, and `Pointer` has an `INilPointer` constructor; neither changes the peephole's own result.) In a syscall funnel call the operand is also captured for the statement-scoped `GC.KeepAlive` drain described below:

```go
r1, _, e1 := SyscallN(procCopySid.Addr(), uintptr(destSidLen), uintptr(unsafe.Pointer(destSid)), uintptr(unsafe.Pointer(srcSid)))
```
<!-- source: src/core/syscall/windows/zsyscall_windows.cs:204-208 -->
```csharp
var ᴋ0 = destSid;
var ᴋ1 = srcSid;
    var (r1, _, e1) = SyscallN(procCopySid.Addr(), (uintptr)destSidLen, (uintptr)ᴋ0, (uintptr)ᴋ1);
System.GC.KeepAlive(ᴋ0);
System.GC.KeepAlive(ᴋ1);
```
<!-- Go: GOROOT syscall/zsyscall_windows.go:219 at go1.26.10 (`r1, _, e1 := SyscallN(procCopySid.Addr(), uintptr(destSidLen), …)`; at Go 1.24.13 it was :218, `Syscall(procCopySid.Addr(), 3, …)`); C#: src/core/syscall/windows/zsyscall_windows.cs:204-208 (`SyscallN(procCopySid.Addr(), (uintptr)destSidLen, (uintptr)ᴋ0, (uintptr)ᴋ1)`) at 3e3f18925a. The example this replaced, ConvertSidToStringSid's `Syscall(…, (uintptr)Ꮡsid, (uintptr)ᏑstringSid, 0)`, is now a hand-own (zsyscall_windows_ptrout_impl.cs). -->

**The pin is what makes this safe to elide, and it is not the wrapper's.** Every managed address handed to native code is pinned for the POINTER's lifetime (*EVERY managed address handed to native code is pinned…*, above) — but `EnsureStableAddress` / `pinnedArrayData` set `m_pin` on the **operand** box, released when the operand is collected. The `Pointer` wrapper owns no pin, holds no reference to the operand, and tracks no lifetime; its `ж<uintptr>` slot holds a number. Eliding it therefore cannot shorten any pin, move any address, or change any value — a strictly-dead allocation, which is why this is a peephole and not a semantic change.

The rule is keyed at the **wrapper's own emission site** (`unsafePointerBoxEmission`, marked per-CallExpr by `markDeadUnsafePointerBox` from the enclosing conversion), so it is self-limiting: the `unsafe.Pointer` arms that render a raw address by other means — `@unsafe.Pointer.FromRef(ref x)` for a deref-aliased pointer receiver, `((@unsafe.Pointer)(uintptr)v)` for a named uintptr/pointer operand, and `(@unsafe.Pointer)default` for the literal `nil` — never consult the mark and are byte-identical. The enclosing conversion must be one that renders a `(uintptr)` cast around the operand, which is the basic `uintptr(…)` target and the named-over-uintptr target that hops through its underlying (`Handle(…)`, `syscall/security_windows.cs`'s `LocalFree` defers). An operand that binds looser than a cast is parenthesized (a dereference: `uintptr(unsafe.Pointer(*pp))` is `(uintptr)(pp.ValueSlot)`); <!-- history: until 2026-11-14 the example here was the sum `unsafe.Pointer(uintptr(p) + off)`, which is now emitted as unsafe.Add and is not a cast operand. --> an address-of operand is not, because `&x` renders as the primary box form `Ꮡx` / `Ꮡ(…)` / `Ꮡs.at<T>(i)`.

The peephole takes three wrapper objects off every zsyscall wrapper call chain; a seeded A/B whole-stdlib reconvert changed exactly those sites and nothing else. <!-- Corpus footprint at landing: 494 sites across 45 files — 249 in syscall/zsyscall_windows.cs alone, 65 in internal/syscall/windows/zsyscall_windows.cs, 25 each in runtime/heapdump.cs and runtime/os_windows.cs — plus 10 across four behavioral goldens. Measured with a GC.GetAllocatedBytesForCurrentThread probe over 2,000 calls (platform not recorded): syscall.Write 1,072 → 544 B/op (−49.3 %), os.File.WriteString 9,208 → 8,680 B/op, i.e. 528 bytes. --> (The hand-owned `crypto/internal/fips140/subtle/xor_generic.cs` keeps its three sites, as it must: the converter regenerates it into the `xor_generic.cs.auto` review sibling instead of over it.) (Guarded by the `UintptrUnsafePointerIdiom` behavioral **output** test — address identity across two takes of one global, a pointer parameter, the nil pointer's 0, an array-element stride, an existing `unsafe.Pointer` value round-trip, a dereferenced pointer-to-pointer operand, and a write read back through the same pointer, all vs `go run` — plus the re-baselined `NilPointerUintptr`, `NilPointerParamUnsafePointer`, `FixedArrayBufferPointer` and `UnsafeOperations` goldens, which diverge the moment the peephole is neutered.)

**Sixth member — the DATAGRAM pair, and the first where the SEND and the RECEIVE need different remedies.** <!-- history: hand-owned 2026-08-23 (lane R). --> `internal/syscall/windows`' `WSASendtoInet4/6` are bodyless linkname partials, so without a hand-own every UDP send on Windows throws the PartialStubGenerator's stub.

The SEND is the family's ordinary shape and takes the family's ordinary remedy: the dead generated body passed `Ꮡto.sockaddr()` — a pointer INTO A MANAGED BOX — straight to `WSASendTo`, so the hand-own writes the address image into a `stackalloc` buffer through `syscall`'s `GoWriteNativeSockaddrInet4/6` seam first. One definition of the layout, shared with the Linux half (`internal/syscall/unix/linux/net_linux_impl.cs`), so neither can drift.

What is new is the SUBMIT. A Windows datagram send is an *overlapped* operation, and the three helpers it needs (`operationFor`/`Rearm`/`stageBuffers`) are private to `syscall`'s WSA hand-own while the declarations they serve live in `internal/syscall/windows`. Publishing them would put a Go-shaped seam on `syscall`'s public surface, which that file's own header exists to refuse. The resolution extends golib's platform-neutral `GoAsyncIO` by two primitives stated without naming Winsock:

<!-- illustration: not converter output -->
```csharp
public static nuint RearmOperation(nuint descriptor, object key, nint mode);   // the native OVERLAPPED, prepared for a new submit
public static nuint StageOperationBuffer(object key, int byteCount);            // N bytes whose lifetime is the operation's
```

The caller writes the `WSABUF` bytes into the staged memory itself, exactly as it writes the sockaddr image. `syscall`'s own helpers become in-package callers of the same two primitives, so there is ONE record store rather than two that must agree — which is the property that makes this an extension rather than a parallel mechanism.

**The RECEIVE is the same family and a DIFFERENT remedy, and the distinction is worth carrying.** The generated `WSARecvFrom` hands the kernel the pinned address of a MANAGED `RawSockaddrAny` (40 bytes, with `array<int8>` references where Go has inline octets) and tells it the buffer is 116 bytes, so the kernel's write would overflow the managed object into the GC heap. Because a received address arrives *asynchronously*, the stack-buffer remedy does not apply: `syscall`'s hand-owned `WSARecvFrom` (`zsyscall_windows_wsa_impl.cs`) lets the kernel write into the operation's native staging and transcribes that image into the managed `RawSockaddrAny` at HARVEST time — where `internal/syscall/windows.WSAGetOverlappedResult` observes the completion — the same pair `AcceptEx` uses for its output buffer; a synchronous completion is transcribed inline. (Guarded by `UdpLoopbackRoundTrip`.)
<!-- history: the receive first panicked `index out of range [0] with length 0` inside rawToSockaddrInet4. A 2026-08-23 correction noted that this read panic was not this family but `(ж<array<T>>)(uintptr)` reinterpreting native bytes as a managed array reference (measured in GolibTests with no kernel involved; 61 corpus sites, 35 in runtime), and that the WRITE direction (sockaddrInet4ToRaw) had been UNEXERCISED rather than working: its only callers are the WriteMsg family. -->


## A defined type over `unsafe.Pointer` converts from a Go pointer through the same retaining mint

Go converts any pointer to a type whose underlying type is `unsafe.Pointer`, so `type stringptr unsafe.Pointer` takes `stringptr(p)` directly. The go2cs-gen wrapper for such a type takes only its underlying `@unsafe.Pointer`, so the pointer is first minted exactly as `unsafe.Pointer(p)` mints it (the retaining `FromPinnedBox`, from the box a parameter or receiver passes), and the wrapper holds that:
```go
type stringptr unsafe.Pointer

func pack(s string) stringptr { return stringptr(unsafe.StringData(s)) }

func fromParam(c *cell) stringptr { return stringptr(c) }

func (c *cell) self() stringptr { return stringptr(c) }
```
<!-- source: src/tests/Behavioral/NamedUnsafePointerConversion/main.cs.target:12-28 -->
```csharp
partial struct stringptr /*global::go.unsafe_package.Pointer*/;
…
internal static stringptr pack(@string s) { return new stringptr(@unsafe.Pointer.FromPinnedBox(@unsafe.StringData(s))); }
…
internal static stringptr fromParam(ж<cell> c) { return new stringptr(@unsafe.Pointer.FromPinnedBox(c)); }
…
internal static stringptr self(this ж<cell> Ꮡc) { return new stringptr(@unsafe.Pointer.FromPinnedBox(Ꮡc)); }
```
The mint must retain: the `stringptr` is often the only reference to what it points at, and a pointer minted from the bare address loses its referent to the collector. Under an enclosing `uintptr(…)` only the address is read, so `uintptr(stringptr(c))` builds no wrapper, as `uintptr(unsafe.Pointer(c))` builds no `Pointer`. An operand that is already an `unsafe.Pointer` or a `uintptr` keeps the conversion it had, while a POINTER operand takes the mint whatever it points at: a pointer to a pointer (`impl.Pointer(&x.p)` with `p *T`, protobuf's opaque-API getters), to an `unsafe.Pointer`, to a `uintptr` or to the type itself. Each of those pointees converts to the type too, so the conversion arm once claimed them and cast the box (CS0030; `NamedUnsafePointerConversion`'s `ptrfield.go`). A DEFINED pointer type is a pointer operand too (`type intptr *int`, `stringptr(intptr(&n))`): its wrapper converts to its box implicitly, and C# infers no type argument through a user-defined conversion, so the mint names the element type, `new stringptr(@unsafe.Pointer.FromPinnedBox<nint>(new intptr(Ꮡn)))`. The conversion arm cast that wrapper as well (CS0030; `namedptr.go`). The same operand converting to `unsafe.Pointer` itself, or to an alias of it, takes the same mint, `@unsafe.Pointer.FromPinnedBox<cell>(p)`: the conversion arm cast the wrapper through its number, `(@unsafe.Pointer)(uintptr)(p)`, which compiles and keeps no box. The emission spells `@unsafe.Pointer`, and Go allows the conversion to ANOTHER package's such type from a file that does not import `unsafe` (`spl.Ptr(&n)`), so the conversion records the file's use of `unsafe` and the file gets `using @unsafe = unsafe_package;`, exactly as for a short-form type it names without importing the package. The wrapper is a C# struct, and its Go kind is still `reflect.UnsafePointer`: golib's `GoReflect.KindOf` knows it by the definition its marker names, so `reflect` and `fmt` read the pointer it holds and not a struct with one field (guarded by `NamedUnsafePointerReflect`).
<!-- golang.org/x/tools' internal/event/label stores a string's data pointer this way; the x/text census found it as CS1503 at `new stringptr(box)`. Red-first: the base converter's emission of the row fails 7 x CS1503; the cut's emission with the retaining mint swapped for `new @unsafe.Pointer(box)` loses 62-63 of 64 cells after a GC, 3 runs of 3. The defined-pointer-type arm, red-first: the converter at 067fb4c649 emits `(stringptr)new intptr(Ꮡn)` and the build fails 6 x CS0030, one per conversion in `namedptr.go`; reading a `*intptr` target back as `**int` panics at master through `unsafe.Pointer(&ip)` as well, a separate defect, so the arm reads it back as `*intptr`. The imported arm, red-first: the converter at 3cf74ab3f7 emits imported.cs with no `using @unsafe` and the build fails 3 x CS0103 (`unsafe`). The unsafe.Pointer-target arm, red-first: at b70fe57d49 `unsafe.Pointer(p)`, `ptr(p)` and `stringptr(unsafe.Pointer(p))` over a `cellptr` emit `(@unsafe.Pointer)(uintptr)(p)`, and in Release 16 of 16 only-reference cells per spelling are finalized after churn, 3 runs of 3, with garbage read back; the cut reads 0 of 16 for each, as Go does. With `FromPinnedBox` planted to keep no box, all four spellings read 16 of 16 finalized, 6 runs of 6, so the arm catches the mint as well as the route. The cut moves `DefinedNamedPointer`'s five `unsafe.Pointer(np)` sites onto the mint, and the std census found two more (net, lookup_windows.go). Before the fix only a file that ALSO passed such a value as some call's sole argument got the `using`, by coincidence, because that call renders its argument's underlying type; the arm's calls take two arguments so nothing else supplies it. -->

A number goes into such a type, and comes out of it, through `unsafe.Pointer`, since the wrapper converts to and from `unsafe.Pointer` alone and C# never chains two conversions a type declares (CS0030). `uintptr(p)` is `(uintptr)(@unsafe.Pointer)(p)` and `stringptr(n + 8)` is:
<!-- source: src/tests/Behavioral/NamedUnsafePointerConversion/main.cs:54 -->
```csharp
    [GoFunc("wordArm.func1")] stringptr small(uintptr n) => (stringptr)(@unsafe.Pointer)(uintptr)(n + 8);
```
(Guarded by the row's `wordArm`; go.starlark.net's `intImpl` keeps a small integer in its pointer.)

Guarded by: `NamedUnsafePointerConversion` (a string's data pointer, a parameter, a receiver, a local and a fresh allocation; 64 pointers that are the only reference to their cells, read back after allocation churn and `runtime.GC()`; `unsafe.Pointer`, alias and defined-from-`unsafe.Pointer` controls; in `imported.go`, a file without an `unsafe` import converting to the `spllib` sub-library's such type as a call argument, as a `return`, and as a pointer the library retains; in `namedptr.go`, defined pointer types to an `int`, to such a pointer and to a struct, a write through the pointer, a nil one and the address it carries, and 16 only-reference cells per spelling, through the defined type over unsafe.Pointer, unsafe.Pointer, its alias and both, counted by finalizer; in `imported.go`, another package's defined pointer types over an unexported element and over a type from a package the file does not import), output-compared vs `go run`.

## Pointer-derived funnel arguments and bridged `unsafe.Pointer` arguments keep their box alive across the call — the statement-scoped `GC.KeepAlive` drain

Go's `//go:uintptrkeepalive` contract (cmd/compile's `escape.rewriteArgument`, `cmd/compile/internal/escape/call.go`): an argument that is a `uintptr(<operand of type unsafe.Pointer>)` conversion to a syscall funnel keeps the pointed-to object alive for the duration of the call — the inline `uintptr(unsafe.Pointer(&x))`, the two-step `_p0 = unsafe.Pointer(&p[0]) … uintptr(_p0)` that mksyscall emits for every `[]byte` argument, and a pointer-typed variable passed as `uintptr(unsafe.Pointer(p))` alike. The funnel set is package-qualified through go/types (`syscallFunnelCall`, `syscallKeepAliveAnalysis.go`): `syscall.Syscall/Syscall6/9/12/15/18/SyscallN/RawSyscall/RawSyscall6`, `internal/runtime/syscall.Syscall6`, darwin's lowercase libc trampolines `syscall`, `syscall6`, `syscall6X`, `syscallX`, `syscallPtr`, `rawSyscall`, `rawSyscall6` (runtime linknames declared by package `syscall`), and `crypto/x509/internal/macos`'s own `syscall` (corefoundation.go). In C# the argument is a NUMBER over a pinned box, and nothing references the box once the argument is evaluated, so a collection during the call retires the pin the kernel is reading through. Emitted form: each pointer-derived argument is captured into a `ᴋN` temp declared before the statement, the call takes `(uintptr)ᴋN`, and `System.GC.KeepAlive(ᴋN);` follows the statement (`convSyscallFunnelCall`, drained by `visitStmt`):

```go
func recvfrom(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (n int, err error) {
	var _p0 unsafe.Pointer
	if len(p) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := syscall6(abi.FuncPCABI0(libc_recvfrom_trampoline), uintptr(fd), uintptr(_p0), uintptr(len(p)), uintptr(flags), uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(fromlen)))
	n = int(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}
```

<!-- source: src/core/syscall/darwin-amd64/zsyscall_darwin_amd64.cs:236-258 -->
```csharp
internal static (nint n, error err) recvfrom(nint fd, slice<byte> p, nint flags, ж<RawSockaddrAny> from, ж<_Socklen> fromlen) {
    nint n = default;
    error err = default;

    @unsafe.Pointer _p0 = default;
    if (len(p) > 0) {
        _p0 = @unsafe.Pointer.FromPinnedBox(Ꮡ(p, 0));
    } else {
        _p0 = @unsafe.Pointer.FromBox(Ꮡ_zero);
    }
    var ᴋ16 = _p0;
    var ᴋ17 = from;
    var ᴋ18 = fromlen;
        var (r0, _, e1) = syscall6(abi.FuncPCABI0(libc_recvfrom_trampoline), (uintptr)fd, (uintptr)ᴋ16, (uintptr)len(p), (uintptr)flags, (uintptr)ᴋ17, (uintptr)ᴋ18);
    System.GC.KeepAlive(ᴋ16);
    System.GC.KeepAlive(ᴋ17);
    System.GC.KeepAlive(ᴋ18);
    n = (nint)r0;
    if (e1 != 0) {
        err = errnoErr(e1);
    }
    return (n, err);
}
```

The MANAGED-callee member of the same class (runtime's `TestSmhasherWindowed` is the corpus case <!-- measured 2026-09-05 -->): a callee that returns an `unsafe.Pointer` may hand back one that carries nothing. `noescape` is the corpus's own: it takes its pointer through a `uintptr` and back, which is how Go hides a pointer from escape analysis, so in `memhash32(noescape(unsafe.Pointer(&i)), seed)` the pointer `memhash32` receives is a number, and the frame-minted box `Ꮡi` has no reference left after `FromPinnedBox` returns. <!-- Until 2026-11-13 the converter itself stripped the box here, by casting every value-consumed call result of type unsafe.Pointer to (uintptr); that cast is gone (the next section), and this drain stays for a callee that drops the box on its own. --> An `unsafe.Pointer`-returning CALL argument (not a conversion, not a builtin) over `unsafe.Pointer(&x)` of a frame-minted local — a parameter re-minted as a box included — names `Ꮡx` for a `System.GC.KeepAlive(Ꮡx)` after the statement (`bridgedWrapperKeepAliveBoxes`); a `return f(…)` hoists the call into a `ᴛN` temp so the KeepAlive sits between the call and the return:

```go
func int32Hash(i uint32, seed uintptr) uintptr {
	return memhash32(noescape(unsafe.Pointer(&i)), seed)
}
```

<!-- source: src/core/runtime/alg.cs:395-401 -->
```csharp
internal static uintptr int32Hash(uint32 iʗp, uintptr seed) {
    ref var i = ref heap(iʗp, out var Ꮡi);

    var ᴛ2 = memhash32(noescape(@unsafe.Pointer.FromPinnedBox(Ꮡi)), seed);
    System.GC.KeepAlive(Ꮡi);
    return ᴛ2;
}
```

Boundaries, each guarded in `syscallFunnelSet_test.go`: a BARE `f(unsafe.Pointer(&x))` argument is not bridged (the Pointer retains its box through the call) and records nothing; a package-level variable's box is a static field and records nothing; an outer CONVERSION (`n := uintptr(noescape(unsafe.Pointer(&i)))`, runtime's `stdcallN` / `mstart0` shape) records nothing, because a stored number is outside the class — a KeepAlive after the store would hold the box exactly as far as the store. The drain is per STATEMENT: a box named inside an `if` condition is kept alive by the first statement after the call (inside the body or after the `if` — a use on any path after the call keeps the local live at it); a box named in a `for` INIT clause is kept alive by the loop's body, and a POST clause that names one moves to the end of the body, where its KeepAlive follows it; a deferred or spawned funnel call is refused by name (the contract is statement-scoped and a `defer` runs at unwind); a function literal converts its body against an EMPTY pending list and restores the enclosing statement's afterwards, so a box the enclosing call named before its literal argument was converted is never drained inside the lambda. `src/archived/scripts/syscall-keepalive-census.ps1` (archived; no gate runs it) walks the converted emission: every captured temp has exactly one KeepAlive (arm 1), hand-own pointer arguments are held across their call (arm 2), and no raw pointer-derived funnel argument remains (arm 3) <!-- arm 3 was red on the pre-cut darwin emission, which had never been through the funnel path: RED 104 -->.

### A call of a function marked `//go:uintptrescapes` keeps its pointer arguments the same way

Go gives a function its author marks `//go:uintptrescapes` the funnel's promise: what a `uintptr(unsafe.Pointer(p))` in the argument list names stays alive, and in its place, until the call returns. Windows' `(*syscall.Proc).Call` and `(*syscall.LazyProc).Call` carry the mark, and so do those of `golang.org/x/sys/windows`. `uintptrEscapesCalls.go` finds it in the callee's source, in any loaded package, as gc does: on the declaration that follows it, with or without a blank line between. The call converts as any other call does, with each pointer's box named and kept:

```go
p.Call(uintptr(unsafe.Pointer(&s[1])), 5)
```

<!-- source: src/tests/Behavioral/UintptrEscapesArguments/main.cs:147-149 -->
```csharp
    var ᴋ8 = Ꮡ(s, 1);
    p.Call((uintptr)ᴋ8, 5);
    System.GC.KeepAlive(ᴋ8);
```

A call that `defer` or `go` starts keeps the box in its thunk, which runs after the statement:

<!-- source: src/tests/Behavioral/UintptrEscapesArguments/main.cs:272-273 -->
```csharp
    var ᴋ30 = Ꮡ(Ꮡs.ValueSlot, 0);
    goǃ((ᴛ1, ᴛ2) => { signal(ᴛ1, ᴛ2, 30); System.GC.KeepAlive(ᴋ30); }, done, (uintptr)ᴋ30);
```

Where no statement can stand before the call and after it, as in a `case` label or the initial value of a package variable, the expression itself keeps the box, through golib's `GoHeldPointer`: `Take` names it, and `Until` reads the name once the call has returned.

<!-- source: src/tests/Behavioral/UintptrEscapesArguments/main.cs:96 -->
```csharp
internal static uintptr earlyValue = global::go.golib.GoHeldPointer.Until(call((uintptr)global::go.golib.GoHeldPointer.Take(Ꮡ(early, 1), out var ᴋ0), 34), ᴋ0);
```

**Limits.** A call through a func value, a method value or an interface keeps nothing, and neither does `f(words...)` with numbers taken earlier: Go promises nothing there either. Guards: rows `UintptrEscapesArguments` and, on Windows, `WindowsProcCallBuffers`; `uintptrEscapesCalls_test.go`.

**The address of a pointer variable is the variable's box, never the address of the .NET reference.** A Windows function that returns a structure stores its address in a pointer of the caller: `var p *T` and `uintptr(unsafe.Pointer(&p))`. In an argument of a funnel function, and of `Call` on a `Proc` or `LazyProc` of `syscall` and `golang.org/x/sys/windows`, the conversion is emitted as the box (`markSystemCallPointers`), as it is for every other pointee. The box's number is a token, because a pointer has no address in .NET, and `NativeStructMarshal.CallDeep` resolves it: the function writes a word of a copy, and a changed word becomes a pointer to native memory in the variable. Anywhere else `unsafe.Pointer(&p)` stays `@unsafe.Pointer.FromBox(Ꮡp)`, whose number is where the reference lies at that moment, and so does an address taken into a variable before the call.

```go
var a *sid
r, _, _ := syscall.SyscallN(toSid.Addr(), uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(&a)))
```

<!-- source: src/tests/Behavioral/WindowsPointerOutArgument/main.cs.target:38-43 -->
```csharp
    ref var a = ref heap<ж<sid>>(out var Ꮡa);
    var ᴋ0 = text;
    var ᴋ1 = Ꮡa;
        var (r, _, _) = syscall.SyscallN(toSid.Addr(), (uintptr)ᴋ0, (uintptr)ᴋ1);
    System.GC.KeepAlive(ᴋ0);
    System.GC.KeepAlive(ᴋ1);
```

Guarded by: `WindowsPointerOutArgument` (Windows; `SyscallN`, `LazyProc.Call` and `Proc.Call`; a local, a field, an element, a `**T`, a variable that already points at Go memory, and a call that fails), output-compared vs `go run`, and `TestSyscallPointerArgumentIsItsBox` on every host.

**A pointer field of a struct that Windows allocated has a getter and a setter, not a `ref`.** In that memory the field is an address, where the C# struct holds a reference, so no `ref` can stand for it. A struct type with a pointer field, declared in the package, is marked `[GoCgoStruct]` when a system call of the package returns a pointer to it (the argument is a `**T`), and so are the structs its pointer fields name (`foreignStructs.go`). It is the marker of a C struct under cgo: `go2cs-gen` writes `p.Name` as a property over `cgoPointerField`, which reads the reference of a struct in Go memory and the address of one in foreign memory. Every store goes through the setter. It writes nil and an address outside Go memory, and refuses a Go pointer by name; a `ref` to the field does not compile, so none can be written behind it. A parameter through which a field is read is a pointer-typed local, because the usual alias is a `ref` to the whole struct.

```go
func setName(p *credential, q *uint16) { p.Name = q }
```

<!-- source: src/tests/Behavioral/WindowsForeignStructFields/main.cs.target:148 -->
```csharp
internal static void setName(ж<credential> p, ж<uint16> q) { p.Name = q; }
```

`*p` decodes a copy. Refused by name, as before: a store through `&p.Name`, `*p = T{}`, an array field, a pointer in a struct inside the struct, and a list of such structs that is not empty. A type that no system call returns keeps its `ref` properties, and its stores cost nothing more.

Guarded by: `WindowsForeignStructFields` (Windows; each form of read and store) and `TestAStructASystemCallAllocatesIsMarked` on every host.

## A call that returns an `unsafe.Pointer` is emitted as the call itself — the pointer keeps what it carries

Go's `unsafe.Pointer` keeps its referent alive, wherever it came from: a conversion, or the result of a call. A converted `unsafe.Pointer` [carries the box it was minted from](#converting-a-go-pointer-to-unsafepointer), and the box holds the pin that keeps its storage where the pointer's number says it is. So a call whose result type is `unsafe.Pointer` is emitted as the call, with nothing between it and whatever consumes it: a `return`, a variable, an argument, a comparison.

```go
func added(b []byte) unsafe.Pointer { return unsafe.Add(unsafe.Pointer(&b[0]), 4) }

func held(b []byte) unsafe.Pointer {
	p := unsafe.Add(unsafe.Pointer(&b[0]), 8)
	return p
}

func same(p unsafe.Pointer) unsafe.Pointer { return p }

func own(b []byte) unsafe.Pointer { return same(unsafe.Pointer(&b[0])) }
```

<!-- source: src/tests/Behavioral/UnsafePointerCallResultLifetime/main.cs.target:12-21 -->
```csharp
internal static partial @unsafe.Pointer added(slice<byte> b) { return @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 4); }

internal static partial @unsafe.Pointer held(slice<byte> b) {
    @unsafe.Pointer p = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 8);
    return p;
}

internal static partial @unsafe.Pointer same(@unsafe.Pointer p) { return p; }

internal static partial @unsafe.Pointer own(slice<byte> b) { return same(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0))); }
```

`Ꮡ(b, 0)` is the element pointer `&b[0]`, and `FromPinnedBox` is the mint of `unsafe.Pointer(p)` that pins and carries its box.

**Why.** A `(uintptr)` cast on the call's result turns the pointer into a number, and the number converts back to a fresh pointer that carries nothing. Nothing then holds the pin, the collector may move the storage, and a write through the pointer no longer reaches it. <!-- The converter emitted that cast on every true call returning unsafe.Pointer until 2026-11-13. A program with no cgo lost a write through `p := f(q)` after a collection and died with an internal CLR error where Go printed its answer: docs/phase4/DESIGN-unsafe-pointer-call-result.md. -->

**`unsafe.Add` is such a call.** Over a pointer that carries a box it returns a pointer that still does: a native box at the new address, which retains what the pointer carried. When what it carried is itself a native box that owns no pin (the result of an earlier `unsafe.Add`, or of a typed conversion), the new box retains what that box retained, so a pointer advanced in a loop (`p = unsafe.Add(p, 1)`) is one box away from the Go value at every step and keeps no earlier step alive. A bare number and C memory keep the plain number; over an order token the moved pointer keeps the box the token names.

**Limits.** The conversion `unsafe.Pointer(x)` has its own emission, above. A consumer that needs a number builds its own cast, as `uintptr(f())` does, and a number stored in a `uintptr` keeps nothing alive, as in Go. A pointer conversion `(*T)(f())` takes the pointer itself, [through `unsafe.Pointer.To<T>`](#tp-over-an-unsafepointer-is-emitted-as-unsafepointertotp--the-typed-pointer-keeps-what-p-carries). A callee that takes its pointer through a `uintptr` returns a pointer that carries nothing; the [`GC.KeepAlive` drain](#pointer-derived-funnel-arguments-and-bridged-unsafepointer-arguments-keep-their-box-alive-across-the-call--the-statement-scoped-gckeepalive-drain) covers the frame-minted box of such a call's argument. A statement that discards the result is the bare call.

Guarded by: the behavioral program `UnsafePointerCallResultLifetime`; `TestDiscardedUnsafePointerResultStatement`; `UnsafeAddCarryTests`.

## `(*T)(p)` over an `unsafe.Pointer` is emitted as `unsafe.Pointer.To<T>(p)` — the typed pointer keeps what `p` carries

Go's `(*T)(p)` turns an `unsafe.Pointer` into a typed pointer to the same memory, and the typed pointer keeps that memory alive. The converter emits golib's typed conversion, `@unsafe.Pointer.To<T>(p)`, which receives the pointer itself: its number and [the box it carries](#converting-a-go-pointer-to-unsafepointer).

<!-- source: src/tests/Behavioral/UnsafePointerTypeAlias/main.go:24-26 -->
```go
func readU32(p ptr, o uintptr) uint32 {
	return *(*uint32)(unsafe.Add(p, o))
}
```
<!-- source: src/tests/Behavioral/UnsafePointerTypeAlias/main.cs.target:23-25 -->
```csharp
internal static uint32 readU32(ptr p, uintptr o) {
    return ~@unsafe.Pointer.To<uint32>(@unsafe.Add(p, o));
}
```

`ptr` is the program's own alias for `unsafe.Pointer`, `@unsafe.Add` is Go's `unsafe.Add`, and `~` reads through the pointer, like Go's `*`.

**What `To<T>` answers.** A pointer whose source is itself a pointer to `T` answers that pointer. A pointer that carries a box, such as an address inside a Go value plus an offset, answers a pointer at that address which retains the box: the memory stays alive, and stays where the address says it is. Anything else (a bare number, an order token, C memory) converts as its number does.

**Why.** The form this replaces cast the pointer to a number first, `(ж<T>)(uintptr)(p)`, and a number carries nothing. A pointer derived from Go memory then came back as a pointer that kept nothing: the collector could move or free the storage, and a write through the pointer did not reach it. <!-- 2026-11-14, docs/phase4/DESIGN-interior-pointer-root.md 4.1 and 10.1. A probe program's write through a typed pointer, derived by unsafe.Add from a struct pointer, read 0 where Go reads 22 before this emission and 22 after it. -->

**Every spelling of the conversion takes it:** the operand of a dereference (`*(*T)(p)`, read or written), a conversion used as a value or as a call argument, and a named type over a pointer, which applies its own conversion to the result (`(named)@unsafe.Pointer.To<int32>(p)`).

**Limits.** Two conversions keep their own emission. A slice of an array-pointer conversion, `(*[N]T)(p)[lo:hi]`, is [a view door](#a-slice-taken-through-ntp-aliases-the-memory-p-names-the-view-doors), which takes the pointer itself. A conversion whose operand is `unsafe.Pointer(q)` over a managed pointer `q` is [the managed reinterpret](#a-reinterpret-of-a-managed-pointer-aliases-the-box--it-never-round-trips-through-the-address), which never leaves the box. A pointer made from a number carries nothing into the conversion. [Pointer arithmetic written in one expression](#unsafepointeruintptrp--n-is-emitted-as-unsafeaddp-n--the-moved-pointer-keeps-what-p-carries) is not made from a number.

Guarded by: `TestTypedPointerDoorReplacesTheNumberCast`; `TestNativeFieldArrayViewEmitsTheDoorAndElementRef`; `InteriorPointerRootTests`; the behavioral programs `UnsafePointerTypeAlias`, `UnsafeOperations` and `ExplicitDerefConversionStore`.

## `unsafe.Pointer(uintptr(p) + n)` is emitted as `unsafe.Add(p, n)` — the moved pointer keeps what `p` carries

Go writes pointer arithmetic as one expression: convert the pointer to a number, add an offset, convert the sum back. Go treats that expression as one pointer operation, and its result keeps the memory alive (package `unsafe`, rule 3). The converter emits it as one operation too, `@unsafe.Add(p, n)`, so golib moves the pointer itself and the moved pointer carries [the box `p` carried](#converting-a-go-pointer-to-unsafepointer).

<!-- source: src/tests/Behavioral/FuncVsMethodOverload/main.go:34-39 -->
```go
func (p *nih) add(bytes uintptr) *nih {
	if bytes == 0 {
		return p
	}
	return (*nih)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + bytes))
}
```
<!-- source: src/tests/Behavioral/FuncVsMethodOverload/main.cs.target:16-21 -->
```csharp
internal static ж<nih> add⁔(/*this*/ ж<nih> Ꮡp, uintptr bytes) {
    if (bytes == 0) {
        return Ꮡp;
    }
    return @unsafe.Pointer.To<nih>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡp), bytes));
}
```

`Ꮡp` is the receiver's box, `@unsafe.Pointer.FromPinnedBox(Ꮡp)` is `unsafe.Pointer(p)`, `@unsafe.Add` moves it by `bytes`, and `To<nih>` is [the typed conversion](#tp-over-an-unsafepointer-is-emitted-as-unsafepointertotp--the-typed-pointer-keeps-what-p-carries) of the result.

**The form.** A conversion to `unsafe.Pointer` whose operand is a chain of `+` and `-` with `uintptr(p)` as its first term, where `p` is an `unsafe.Pointer`. Everything after the first term is the offset, emitted as it is written: `unsafe.Pointer(uintptr(p) + i<<2 + 1)` is `@unsafe.Add(p, (i << 2) + 1)`. A difference keeps Go's wrapping arithmetic: `unsafe.Pointer(uintptr(p) - n)` is `@unsafe.Add(p, (uintptr)0 - n)`. The pointer comes first in the sum, which is also what `go vet` asks of pointer arithmetic.

**Why.** The form this replaces made the pointer from the sum, `(@unsafe.Pointer)((uintptr)p + n)`, and a number carries nothing. The pointer then kept nothing alive, and a typed pointer converted from it named storage the collector could move or free. <!-- 2026-11-14, docs/phase4/DESIGN-interior-pointer-root.md 4.2 and 10.7. The leftmost-term rule is go vet's unsafeptr check (isSafeArith); at the cut no corpus site had the pointer anywhere else in a sum. -->

**A pointer receiver inside its own method.** `unsafe.Pointer(recv)` in a method is emitted from the receiver's box, `@unsafe.Pointer.FromPinnedBox(Ꮡrecv)`, with no cast. That is the pointer that keeps the receiver alive and names it for as long as the pointer lives, as Go's does, so it holds wherever the conversion goes:

- as the first argument of `unsafe.Add`: `@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡrecv), n)`;
- as the `p` of the arithmetic form, as in the sample above;
- as a call argument, a return, or a value stored in a struct field that outlives the method: protobuf's `pointer{p: unsafe.Pointer(ms)}` is `new pointer(p: @unsafe.Pointer.FromPinnedBox(Ꮡms))`;
- as the operand of Go's own `uintptr(...)`: `uintptr(unsafe.Pointer(recv))` is `(uintptr)Ꮡrecv`, the one use that is a number in Go too.

A pointer parameter that the method dereferences is emitted the same way. Only a receiver with no box, a `this ref T` receiver, still renders from its value alias as [`FromRef(ref recv)`](#converting-a-go-pointer-to-unsafepointer), an address that keeps nothing. When the conversion was the method's only use of the value alias, the alias line (`ref var recv = ref Ꮡrecv.DerefOrNull();`) is not emitted. <!-- 2026-11-14, DESIGN-interior-pointer-root.md 4.3 as ruled (the node rule): the box at three uses known at the node. 2026-12-07, 10.12's dated line (W11): the box at every use, after protobuf's messageState.pointer() stored the receiver's FromRef number in a struct and read the message through it after a collection. The repoguard mint guard names any FromRef site that comes back. -->

**Equality.** A moved pointer equals any pointer to the same place, as in Go: `unsafe.Add(p, 0) == p`, and `unsafe.Add(unsafe.Pointer(&a[0]), 8) == unsafe.Pointer(&a[1])` for an array of 8-byte elements. Equal pointers hash alike, so a `map[unsafe.Pointer]T` finds a key by either. A pointer moved over a struct that holds references is token arithmetic, and it equals only a pointer moved the same distance. One pair is not mapped: a field's address taken through a typed view of memory of another type (`&h.f`, with `h := (*T)(p)`) against `unsafe.Add(p, off)` to the same place. That pair may compare unequal; it never compares equal with unlike hashes.

**Limits.** Three forms stay numbers, and a pointer made from one keeps nothing: a sum whose first term is not the pointer (`unsafe.Pointer(n + uintptr(p))`), a masked or rounded number (`unsafe.Pointer(uintptr(p) &^ 7)`), and a sum over a number held in a variable (`u := uintptr(p)`, then `unsafe.Pointer(u + n)`), which Go also says keeps nothing. Over a nil pointer the result is the offset as a number, as in Go: `uintptr(unsafe.Add(nil, 24))` is 24.

Guarded by: `TestPointerArithmeticFormEmitsUnsafeAdd`; `TestReceiverPointerEmitsItsBoxAtEveryUse`; `TestInteriorPointerMintCensus` (any converted method that emits `FromRef`, by name); `InteriorPointerRootTests` (`AMovedPointerEqualsAPointerAtTheSameAddress`, `EqualPointersHashAlikeAndFindEachOtherInAMap`, `AddOverANilPointerAnswersTheOffset`); the behavioral programs `InteriorPointerShapes` (reads and writes at a computed address inside a variable, a slice and an array field, and an interior pointer held across a collection as the only reference), `UnsafeOperations`, `UintptrUnsafePointerIdiom`, `FuncVsMethodOverload`, `UnsafePointerKeywordParam`, `ReflectNewAtField` and `UnsafePointerReceiverOutlives` (a receiver's pointer stored in a struct, returned and handed on, read after a collection).

## A numeric value pun READ is a bitcast — `*(*uint64)(unsafe.Pointer(&f))` boxes nothing

Go's `math.Float64bits` is one line, `return *(*uint64)(unsafe.Pointer(&f))`, and Go compiles it to a
register move. The general pointer-reinterpret emission (this section's neighbours) would treat it like
any other address-of:
- `f` would be heap-boxed because its address is taken;
- it would be read back through `~Ꮡf.Reinterpret<float64, uint64>()`.

That is **three counted objects per call** where Go has none: the box, its pinnable slot, and the
reinterpreting field reference (GolibTests' `ValuePunBitcastTests` measures that body at exactly 3), paid
by every caller, including encoding/binary, strconv's float formatting, log/slog's float `Value`s and gob.

**A pun that is only READ, between two same-size predeclared sized numerics** (int8…int64, uint8…uint64,
float32, float64), renders as golib's value bitcast (`Unsafe.BitCast`) instead. Its `&x` does not count as
address-taken, so `x` stays an ordinary parameter or local when that was its only address use:

```go
func Float64bits(f float64) uint64 { return *(*uint64)(unsafe.Pointer(&f)) }
```
<!-- source: src/tests/Behavioral/UnsafeOperations/UnsafeOperations.cs:50-52 -->
```csharp
public static uint64 Float64bits(float64 f) {
    return builtin.bitcast<float64, uint64>(f);
}
```

**The shapes that keep the aliasing reinterpret, deliberately:**
- a pun that is WRITTEN, e.g. runtime/minmax.go's `*(*uint32)(unsafe.Pointer(&x)) |= …`, whose write
  must land in `x`;
- a pun whose result is addressed;
- a named type;
- `int`/`uint`/`uintptr`, whose width is the target's;
- `bool`, complex and every composite.

A pun read whose `x` is ALSO addressed elsewhere still bitcasts, and its box stays for that other use.
The recognition is a per-package pre-pass (`valuePunOperations.go`), and escape analysis skips the `&x`
it consumes. The `//go:cgo_unsafe_args` lift is the precedent for both.

**Stdlib footprint:** the production pun reads, identical on windows, linux and darwin, are:
- math's float bit conversions;
- runtime's `float64bits`/`float64frombits` and its two histogram infinities;
- reflect's two float32 register moves;
- internal/runtime/atomic's `Float64.Load`/`Store`.

<!-- The census is in docs/phase4/probes/c2-value-pun-census/. --> <!-- At fa18863b94: 12 production pun reads (math ×4), 5 files plus their position maps (9 per target), each target −49/+29. -->

**Guarded by:**
- the `ValuePunBits` behavioral test (an accepted read, an address kept elsewhere, and a write), and
  `UnsafeOperations`, whose golden moves on its own three pun reads;
- the converter's `TestValuePunReadRendersAsABitcastWithoutABox`, controlled both ways;
- GolibTests' `ValuePunBitcastTests`.

## The pointer-word read — `*(*unsafe.Pointer)(unsafe.Pointer(&x))` emits a CARRYING pointer, never a byte pun

Go's idiom for reading the pointer word stored at some location — `time.syncTimer`'s
`*(*unsafe.Pointer)(unsafe.Pointer(&c))` reading a channel's header word, `runtime/stack.go`'s
`*(*unsafe.Pointer)(&pp)` re-typing a `uintptr` — has ONE destination the managed storage
reinterpret can never serve: `unsafe.Pointer` itself is a CLASS in the surrogate model, so golib's
alias gate refuses it, and a fallback that deref-copies whatever bits sit in the source's first
reference-sized slot INTO a `Pointer` reference materializes a reference from bytes — a CLR
type-safety break: junk dispatch on a quiet heap, an `AccessViolationException` when the punned bits
land unmapped, reachable on every `NewTimer`. <!-- history: that was the fallback before 2026-08-25;
measured live on NewTimer (the asynctimerchan=2 witness, 2026-08-24: two pipeline runs died in
Pointer.op_Implicit; three structurally-faithful quiet-heap repros passed). -->

`reinterpretManagedEmission` (convCallExpr.go) therefore special-cases a target pointee of the
`unsafe.Pointer` basic and emits the word the two ways the managed model can carry one:

```go
u := uintptr(0xC0FFEE)
q := *(*unsafe.Pointer)(unsafe.Pointer(&u))   // the word IS the number

c := make(chan int, 1)
p := *(*unsafe.Pointer)(unsafe.Pointer(&c))   // the word is a REFERENCE
```

<!-- illustration: not converter output -->
```csharp
@unsafe.Pointer q = ~Ꮡ(new @unsafe.Pointer(~Ꮡu));           // exact fidelity: Pointer(value)
@unsafe.Pointer p = ~Ꮡ(new @unsafe.Pointer((uintptr)Ꮡc));   // the source BOX's pin token
```

The uintptr arm is exact Go semantics, a defined uintptr included (`(uintptr)(~Ꮡh)`). The managed arm carries the source box's
`ManagedPointerTokens` pin token — non-nil for a live value, stable for the box's lifetime, and
provenance-resolvable back to the storage it names. One corner is knowingly inexact and stated at
the emission: a nil channel's word is 0 in Go while a box token is non-zero; the one stdlib
consumer (`newTimer`) reads only the nil-bit and recomputes it from the GODEBUG setting, and no
stdlib site passes a nil channel through this shape.

**Deliberately NO golib-side guard backs this up**, and the history is the load-bearing part: a
runtime refusal (return a zero-holding box for any reference-typed destination) was tried first and
the full behavioral suite failed `PointerCastSliceRange` — the `ж<T> → ж<U>` DOUBLE-pointer pun
(reflect `MapOf`'s `**(**mapType)(unsafe.Pointer(&imap))`) reads one ж instantiation's reference
slot as another and works precisely because the generic layouts coincide, a distinction golib
cannot draw generically and the converter draws exactly. Guarded by
`tests/Behavioral/UnsafePointerWordRead` (both arms vs `go run`, token stability across re-reads);
the corpus regen moved every member of the shape (`sleep.cs` and the runtime sites) and nothing
else <!-- 11 members: sleep.cs + ten runtime sites -->. The runtime sites are dormant raw-metal. A STORE through the derived pointer is the next section's.

## The pointer-word STORE — `*(*unsafe.Pointer)(unsafe.Pointer(&x)) = w` writes `x` itself

The read above renders the conversion as a fresh box carrying the word, and a store into that box
would be lost: nothing else reads it. So a store through the conversion at one level is emitted
against the storage the conversion names, as the inverse of the read: the word Go stores at `*p`
becomes the value of `*p`'s own type.

```go
var q *node
*(*unsafe.Pointer)(unsafe.Pointer(&q)) = unsafe.Pointer(&node{16})
*(*unsafe.Pointer)(unsafe.Pointer(&q)) = w           // w an unsafe.Pointer variable
*(*unsafe.Pointer)(unsafe.Pointer(&h.np)) = unsafe.Pointer(&node{18})
var u uintptr
*(*unsafe.Pointer)(unsafe.Pointer(&u)) = w
*(*unsafe.Pointer)(unsafe.Pointer(pq)) = nil         // pq a **node
```

<!-- source: src/tests/Behavioral/UnsafePointerCastStore/main.cs.target:190, 200, 205, 225, 243 -->
```csharp
        q = Ꮡ(new node(16));
…
        q = @unsafe.Pointer.To<node>(w);
…
        hʗ3.np = Ꮡ(new node(18));
…
        u = (uintptr)w;
…
        pq.ValueSlot = nil;
```

A pointer slot takes the pointer itself when the value is `unsafe.Pointer(p)` of the slot's own type,
`nil` for nil, and otherwise the box the word retains (`To<T>`, `FromPinnedBox`'s inverse). A slot
reached through a pointer variable is written through `.ValueSlot`, as `convStarExpr` writes a held
reference, so a nil held pointer is overwritten rather than read. A `uintptr` slot takes the word's
number. A map or channel slot is one word, the reference itself: a nil word clears it (`m = default;`)
and the word read out of another variable of the same type, `*(*unsafe.Pointer)(unsafe.Pointer(&m2))`,
is that variable (`m = m2;`).

Every other use names the variable: a conversion kept in a variable, a field or an element, handed to a function, compared or
returned, the target of a tuple assignment, any other word into a map, a channel, a func or an integer of a pointer's size, and
the first word of a struct or an array, read or written. It is emitted as the conversion of any other pointer is, and golib
answers a pointer to the variable, through which `LoadWord`, `StoreWord` and the atomic functions read and write it:

<!-- source: src/tests/Behavioral/UnsafePointerKeptSlot/main.cs.target:225-226 -->
```csharp
        var a = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(Ꮡp));
        @unsafe.Pointer.StoreWord(a, @unsafe.Pointer.FromPinnedBox(Ꮡy));
```

A write into a slot that is not one word is refused at conversion, `GO2CS2027`, before any file is written: a named pointer
type (a C# struct over the box), a small integer, a string, slice or interface header, a struct or an array that begins with
one of these, and a conversion to more than one level that no variable holds. The emitter and the refusal read one function,
`plainSlotStore` (`unsafeSlotWrite.go`), so no store is both unwritten and unrefused. A func word takes the func-word route
first. What golib cannot store it refuses by name when the program runs: see
[Known issues](../KnownIssues.md#unsafe-pointer-slot-write).

The reverse, an `unsafe.Pointer` variable read or written as a `*T`, `*(**T)(unsafe.Pointer(&up)) = &x`, is golib's
`PointerWordView`, the view of a pointer variable as one of another pointer type. (Guarded by the
`UnsafePointerSlotWrite`, `UnsafePointerCastStore` and `UnsafePointerKeptSlot` behavioral output tests and `unsafeSlotWrite_test.go`.)

**A pointer read by its variable's address.** `*(**T)(unsafe.Pointer(&p))`, with `p` an `unsafe.Pointer` or a `uintptr`, is Go's longer
spelling of `(*T)(p)`, which keeps `p` from escaping to the heap: goccy/go-json's decoder writes each value as
`**(**T)(unsafe.Pointer(&p)) = v`. `normalizePointerWordDerefsInLoad` (`pointerWordDeref.go`) rewrites the one to the other in the
loaded syntax, so every rule sees the conversion. A dereference that is itself written to, or whose address is taken, names the
variable `p` and is left as it is. (Guarded by the behavioral `PointerWordDeref` and
`TestAPointerReadByItsVariablesAddressEmitsAsTheConversion`.)

Where the address was taken earlier, `w := &u` and then `*(**T)(unsafe.Pointer(w))`, comes out of a function, or is that of a field, an
element, eight bytes of a buffer or a word of C memory, the word holds the pointer's number. golib reads it as `(*T)(unsafe.Pointer(u))` does
and writes a stored pointer's number back (`PointerWordView`'s number view). The view follows the variable, and its own number is the
variable's. A func is read and stored so by its word (below), and a struct whose one field is a pointer or a func as that field: the
converter announces the stores through it as it does for a header (`isOneWordView`, `headerStore.go`).
`unsafe.Slice((**T)(unsafe.Pointer(&words[0])), n)` is a slice of the pointers that the n numbers name when it is made, and ends with the
storage that holds them. .NET keeps references and numbers apart, so a pointer stored into that slice does not reach the numbers.
(Guarded by `PointerWordDeref`'s `kept.go` and `through.go`; `PointerWordViewTests` in GolibTests.)

## A pointer to a DEFINED type over `unsafe.Pointer` converts to `*unsafe.Pointer` by aliasing its storage

Go code that keeps a pointer in a field of a defined type, `type Pointer unsafe.Pointer`, reaches that field
through `(*unsafe.Pointer)(&mi.p)` so `sync/atomic` can load, compare-and-swap and store it. The carrying form of
the section above does not apply: the field's storage already holds an `unsafe.Pointer`, inside the go2cs-gen
wrapper struct the defined type becomes, so the target names that storage itself. The conversion is emitted as
the storage reinterpret, and golib's `Reinterpret` aliases the field through its offset-0 interior step:

<!-- source: src/tests/Behavioral/NamedUnsafePointerAtomicAlias/main.go:24-34 -->
```go
type atomicInfo struct{ p Pointer }

func (mi *atomicInfo) Get() Pointer {
	return Pointer(atomic.LoadPointer((*unsafe.Pointer)(&mi.p)))
}

func (mi *atomicInfo) SetIfNil(p Pointer) Pointer {
	if atomic.CompareAndSwapPointer((*unsafe.Pointer)(&mi.p), nil, unsafe.Pointer(p)) {
		return p
	}
	return mi.Get()
```
<!-- source: src/tests/Behavioral/NamedUnsafePointerAtomicAlias/main.cs.target:12-32 -->
```csharp
partial struct Pointer /*global::go.unsafe_package.Pointer*/;

partial struct Pointer2 /*global::go.unsafe_package.Pointer*/;

partial struct Pointer3 /*global::go.unsafe_package.Pointer*/;

partial struct ViaAlias /*global::go.unsafe_package.Pointer*/;

partial struct atomicInfo {
    internal Pointer p;
}

internal static Pointer Get(this ж<atomicInfo> Ꮡmi) {
    return (Pointer)atomic.LoadPointer(Ꮡmi.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>());
}

internal static Pointer SetIfNil(this ж<atomicInfo> Ꮡmi, Pointer p) {
    if (atomic.CompareAndSwapPointer(Ꮡmi.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>(), nil, (@unsafe.Pointer)p)) {
        return p;
    }
    return Ꮡmi.Get();
```

A pointer held from the conversion keeps aliasing the field in both directions, so a write to `mi.p` is read
through it and a store through it is read from `mi.p`:

<!-- source: src/tests/Behavioral/NamedUnsafePointerAtomicAlias/main.cs.target:58-64 -->
```csharp
    var pp = Ꮡmi.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>();
    mi.p = q;
    fmt.Println("read-through", @unsafe.Pointer.LoadWord(pp) == (@unsafe.Pointer)q);
    @unsafe.Pointer.StoreWord(pp, (@unsafe.Pointer)p);
    fmt.Println("write-through", mi.p == p);
    atomic.StorePointer(pp, (@unsafe.Pointer)q);
    fmt.Println("store", mi.p == q, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)mi.p));
```

The carrying form would be wrong here twice over: `Ꮡ(mi.p)` is a box of the wrong type (`ж<Pointer>`, which no
`*unsafe.Pointer` parameter takes), and it holds a copy of the field, which an atomic operation through it never reaches. The
rule is one pointer level only; the source may be any box, and the row covers a field, a heap local, a slice
element, `new(Pointer)` and a `*Pointer` parameter.
<!-- protobuf's internal/impl pointer_unsafe_opaque.go:34,38 (atomicLoadOpaquePointer / atomicCompareAndSwapOpaquePointer)
was the measured member: CS1503 x2 at master d9b1b9f4d5. Census at the same master: std (windows, linux, darwin) 0 sites,
the grpc and protobuf closure exactly those 2. Of two candidate shapes, Reinterpret was chosen over a generated accessor
for the wrapper's m_value because golib's FromNumber already aliases each box kind at offset 0 (measured for four). -->

The REVERSE conversion, `(*Pointer)(&up)` with `up` an `unsafe.Pointer`, is the same storage reinterpret the
other way round, `Ꮡup.Reinterpret<@unsafe.Pointer, Pointer>()`. `unsafe.Pointer` is a CLASS in golib, and the
wrapper struct's whole layout is the one reference its field holds, so golib aliases the source slot for a
destination that is a single-field struct over the source's own reference type (`ReinterpretAliasing.Holds`). Any
other pair with a reference-typed side stays refused by name. A store through the derived pointer lands in `up`,
and converting it back yields the original pointer:

<!-- source: src/tests/Behavioral/NamedUnsafePointerReverseAndNil/main.go:48-53 -->
```go
	var up unsafe.Pointer
	rp := (*Pointer)(&up)
	*rp = p
	fmt.Println("reverse-store", up == unsafe.Pointer(p))
	up = nil
	fmt.Println("reverse-read", *rp == nil)
```
<!-- source: src/tests/Behavioral/NamedUnsafePointerReverseAndNil/main.cs.target:53-58 -->
```csharp
    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    var rp = Ꮡup.Reinterpret<@unsafe.Pointer, Pointer>();
    rp.Value = p;
    fmt.Println("reverse-store", up == (@unsafe.Pointer)p);
    up = default;
    fmt.Println("reverse-read", rp.Value == default);
```

A nil `unsafe.Pointer` has two representations in golib, a null reference (the wrapper's zero value) and a
nil-constructed box (what `nil` converts to), and a nil stored through the aliased `*unsafe.Pointer` puts the
second into the wrapper. go2cs-gen therefore gives a defined type over `unsafe.Pointer` its own equality: `==`,
`== nil`, `Equals` and `GetHashCode` all go through golib's box operator, which treats both representations as nil.
After a nil store the wrapper equals nil and its zero value, finds its own map key, and compares equal through an
interface:

<!-- source: src/tests/Behavioral/NamedUnsafePointerReverseAndNil/main.go:37-45 -->
```go
	atomic.StorePointer(pp, nil)
	m := map[Pointer]int{q: 1}
	v, ok := m[mi.p]
	fmt.Println("map-key", v, ok, len(m))
	m[mi.p] = 2
	fmt.Println("map-store", len(m), m[q])
	var e any = mi.p
	var z any = q
	fmt.Println("iface", e == z)
```

A defined type over the defined type, `type Pointer2 Pointer`, is the same kind of type: it takes its base's
declaration form, `/*global::go.unsafe_package.Pointer*/`, and so the same wrapper and the same equality. A
conversion between the two, in either direction, passes through the `unsafe.Pointer` they share, since C# does
not chain the two wrappers' own conversions. The indirect form `(*unsafe.Pointer)(unsafe.Pointer(&mk.p))` is the
same storage reinterpret as the direct one:

<!-- source: src/tests/Behavioral/NamedUnsafePointerAtomicAlias/main.go:71-77 -->
```go
	// The indirect form, through unsafe.Pointer(&x), and a defined type over the defined type.
	var mk atomicInfo
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&mk.p)), unsafe.Pointer(p))
	fmt.Println("indirect", mk.p == p)
	var mp struct{ p Pointer2 }
	atomic.StorePointer((*unsafe.Pointer)(&mp.p), unsafe.Pointer(q))
	fmt.Println("defined2", mp.p == Pointer2(q), Pointer(mp.p) == q, *(*int)(unsafe.Pointer(mp.p)))
```
<!-- source: src/tests/Behavioral/NamedUnsafePointerAtomicAlias/main.cs.target:81-86 -->
```csharp
    ref var mk = ref heap(new atomicInfo(), out var Ꮡmk);
    atomic.StorePointer(Ꮡmk.Ꮡp.Reinterpret<Pointer, @unsafe.Pointer>(), (@unsafe.Pointer)p);
    fmt.Println("indirect", mk.p == p);
    ref var mp = ref heap(new main_mp(), out var Ꮡmp);
    atomic.StorePointer(Ꮡmp.of(main_mp.Ꮡp).Reinterpret<Pointer2, @unsafe.Pointer>(), (@unsafe.Pointer)q);
    fmt.Println("defined2", mp.p == ((Pointer2)(@unsafe.Pointer)q), ((Pointer)(@unsafe.Pointer)mp.p) == q, ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)mp.p));
```
The same declaration form holds at any depth and through any route to `unsafe.Pointer`: a third level
(`type Pointer3 Pointer2`), a defined type over an alias of it (`type ViaAlias UP` with `type UP = unsafe.Pointer`),
and a defined type over another package's defined type. In the last, `spl` is the imported package that declares
`type Ptr unsafe.Pointer`, and a nil of the wrapper compares as `default`:

<!-- source: src/tests/Behavioral/NamedUnsafePointerConversion/foreign.go:10-20 -->
```go
// Foreign2 is a defined type over another package's defined type over unsafe.Pointer.
type Foreign2 spl.Ptr

func foreignArm() {
	n := 5
	var z Foreign2
	f := Foreign2(unsafe.Pointer(&n))
	s := spl.Ptr(f)
	g := Foreign2(s)
	fmt.Println("foreign2", z == nil, f != nil, g == f, spl.ReadInt(s, 1), *(*int)(unsafe.Pointer(g)))
}
```
<!-- source: src/tests/Behavioral/NamedUnsafePointerConversion/foreign.cs.target:9-18 -->
```csharp
partial struct Foreign2 /*global::go.unsafe_package.Pointer*/;

internal static void foreignArm() {
    ref var n = ref heap<nint>(5, out var Ꮡn);
    Foreign2 z = default;
    Foreign2 f = (Foreign2)@unsafe.Pointer.FromPinnedBox(Ꮡn);
    spl.Ptr s = (spl.Ptr)(@unsafe.Pointer)f;
    Foreign2 g = (Foreign2)(@unsafe.Pointer)s;
    fmt.Println("foreign2", z == default, f != default, g == f, spl.ReadInt(s, 1), ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)g));
}
```
<!-- 2026-12-12, P6, P3 NIT on e8d118f7e9: Pointer3, ViaAlias and Foreign2 were cured by the same visitIdent arm and
had no row line; at the 53e2f2614a converter each declared `/*num:@unsafe.Pointer*/` and its generated wrapper failed
CS0246 x5, measured by transpiling these sources with that converter and building with GoTargetOS=linux. -->

<!-- 2026-12-12, P6, P3 NIT 1 on 53e2f2614a. Before the cure Pointer2 was declared `/*num:@unsafe.Pointer*/`: the
generated wrapper could not see the file-local `@unsafe` alias (CS0246 x5 in the generated file) and the `num:` form
gave a pointer the arithmetic set; once declared, the direct cast between the two wrappers was CS0030. Census at the
same base: no declaration of that form and no such cast in src/core or the behavioral tree, so no existing site
changes. -->

Guarded by: `NamedUnsafePointerAtomicAlias` (load, compare-and-swap, a held pointer read and written both ways, a
store, a `*Pointer` parameter, a heap local, a slice element and `new(Pointer)`; the indirect form; a defined type
over the defined type, a third level and a defined type over an alias of `unsafe.Pointer`; non-nil values),
`NamedUnsafePointerConversion` (`foreign.go`: a defined type over another package's defined type, nil compare and
the casts both ways) and `NamedUnsafePointerReverseAndNil` (nil through a store, a swap and a
compare-and-swap; nil as a map key and through `any`; the reverse conversion over a heap local, a struct field, a
slice element and `new`, and back; the same nil, map-key and reverse lines over the defined type over the defined
type), all output-compared vs `go run`.
<!-- 2026-12-12, P6 (COORD 20261212T084729Z order 1): the two notes on the BOARD's 2026-12-12 P6 entry. Before the
cures the reverse conversion panicked by name ("cannot read native memory as main.Pointer") and the nil arms read
false; the row's RED commit is the measurement. Census at the same base: no emitted Reinterpret pair in src/core or
the behavioral tree has a reference-typed source and a single-field struct destination over it, so no existing site
changes route. -->

## The pointer WORD through a `*unsafe.Pointer` — the word doors, and the managed slots they skip

`*p` and `*p = v`, where `p`'s static type is exactly `*unsafe.Pointer`, are emitted as calls: the word doors
`unsafe.Pointer.LoadWord(p)` and `unsafe.Pointer.StoreWord(p, v)`. <!-- W1 and W2 of
docs/phase4/DESIGN-cgo-phase3-marshaling.md, 18.3 to 18.7 (seat S-B1). --> A
`*unsafe.Pointer` can name a WORD of memory (Go memory reinterpreted from a number, or C memory), and turning a
word into a CLR `Pointer` object and back cannot happen behind a `ref`: a write through `p.Value` gives the box no
way to know what to publish. So the doors decide by the box. A box over a CLR `Pointer` slot is read and written
through the slot itself (`ValueSlot`, never `Value`), so a slot that holds nil, Go's nil `unsafe.Pointer`, loads nil
and takes a store (`tests/Behavioral/UnsafePointerWordNilSlot`). A native box publishes the BaseOf projection, a
pinned address or an order token, and keeps the referent in a per-slot bag.

```go
func load(k unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(k) }
func store(dst *unsafe.Pointer, val unsafe.Pointer) { *dst = val }
```

<!-- illustration: not converter output -->
```csharp
return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(k));
@unsafe.Pointer.StoreWord(dst, val);
```

**A provably MANAGED slot keeps its plain emission** (`unsafePointerWordSlotIsManaged`, unsafePointerWordDoor.go).
That is a slot the converter itself allocated in managed memory, which no native box can be. Over it the doors would
take their managed arm, the slot itself, so the call buys no behavior and costs the Go-like shape. Exactly two shapes:

1. **The reinterpret CARRYING arm** of the section above: `(*unsafe.Pointer)(unsafe.Pointer(p))` of a Go pointer
   `p` whose pointee is not `unsafe.Pointer`, and its deref at more than one level (`**(**unsafe.Pointer)(…)`).
   It is rendered as a fresh `Ꮡ(<rvalue>)` box (`new Pointer(..)`, `OfFunc(f)`, `FromPinnedBox(..)`).
2. **`&x`**, through the identity round trip `(*unsafe.Pointer)(unsafe.Pointer(&x))`, where `x` is a LOCAL
   variable or a PARAMETER. Its box is the converter's own `heap(..)`. Only as the operand itself: under a star
   (`**&x`, `x` a local `*unsafe.Pointer`) the slot is read OUT of `x`, which may hold a native box. A store through
   it writes the box through its slot, `(Ꮡx).ValueSlot = v`, as every held reference is stored, and a load reads
   `~Ꮡx`, the slot too: `.Value` would read the held value first and panic on a nil `unsafe.Pointer`, where Go
   stores.

The following stay on the doors:
- a package variable, or a package variable's address;
- a field or an element;
- a call result;
- a `*unsafe.Pointer` variable or parameter, and a slot read out of one (`**&x`);
- every pointer derived from a number.

A mistake in the predicate fails LOUD. With the native box's unsafe.Pointer exemption gone, a `.Value` over a native
box is refused by name, so a slot wrongly called managed is a refusal and never a wrong read. The one silent case is
master's, not the predicate's: a STORE through shape 1 writes into the fresh box, which nothing else reads, so the
write is lost (runtime's `debugcall.cs` and the per-OS `cgocall.cs`, a pointer word stored into a func variable).
Guarded both ways by `unsafePointerWordDoor_test.go` (six managed arms unrewritten, six native-reachable arms
rewritten, each half made red by forcing the predicate). `tests/Behavioral/UnsafePointerWordRead` and
`unsafePointerWordRead_test.go` keep the carrying arm's emission unchanged.

### A word that is a pointer-, map-, channel- or func-typed variable is read and written as that variable

A variable whose Go type is a pointer, a map, a channel or a func is one machine word in Go, and
`*(*unsafe.Pointer)(p)` reads or writes that word. In C# such a variable holds a reference: it has no address and
no word of bytes, and the pointer to it is an order token. Where the converter can see `&x` it folds the form
(`FromPinnedBox`, shape 2 above). Where only reflect has the address, `reflect.New(t).UnsafePointer()` or
`Value.Addr().UnsafePointer()`, the emission is the ordinary door pair, and golib answers it.

```go
p := reflect.New(reflect.TypeOf(&b))
tok := p.UnsafePointer()
fmt.Println("var nil:", *(*unsafe.Pointer)(tok) == nil)

*(*unsafe.Pointer)(tok) = unsafe.Pointer(&b)
```

<!-- source: src/tests/Behavioral/ReflectPointerWordView/main.cs.target:37-41 -->
```csharp
var p = reflect.New(reflect.TypeOf(Ꮡb));
@unsafe.Pointer tok = p.UnsafePointer();
fmt.Println("var nil:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(tok)) == nil);

@unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(tok), @unsafe.Pointer.FromPinnedBox(Ꮡb));
```

`To<unsafe.Pointer>` over the order token of a live box whose pointee is a pointer, map, channel or func (a
registry entry at that very number, so offset 0) answers a VIEW of the variable: a native box over the token that
keeps the variable alive. It is minted before the number conversion, because a variable at element or field 0
shares its number with its container, whose interior walk refuses the conversion. A live `unsafe.Pointer` variable
registered at the number is the conversion's own exact alias and wins. The word doors read the view where they
would otherwise refuse the slot as one that nothing holds still:
- a load reads the held value. A held pointer projects as the fold does, `FromPinnedBox` of that pointer; a held
  map, channel or func is nil or not and carries the value;
- a store writes back the live Go object the stored pointer names whose type the variable accepts (its retained
  source, or a live registrant at its number), and nil as nil. Any other store is refused by name;
- a swap or a compare-and-swap is the load and the store under the variable's lock, comparing projected words.

A pointer-shaped FIELD or ELEMENT is the same view, reached through the interior walk `reflect.NewAt` uses: at
offset 0 of a live registrant (a struct's first field), or at a live token plus an offset, which is how
json-iterator reaches a field (`unsafe.Pointer(uintptr(ptr) + field.Offset)`). The walk must land exactly on a
pointer, map, channel or func node; a node typed `unsafe.Pointer` keeps the conversion's own exact alias. A NAMED
map or channel type (`type Labels map[string]int`) converts to a struct over the map or channel, so its Go kind,
not its C# shape, makes it a view: its load is nil or not exactly as the map's or channel's is.

Limits: a string or slice field read as one word is not a view, and is refused by name as before; a store of a
pointer the variable cannot hold is refused by name; and the NUMBER a load answers for a held map, channel or func
is an identity of the boxed value, not the address of Go's header, so only its nil test is Go's. <!-- Step 2, 2026-12-14 (P5, claude/p5-field-word-view; COORD 20261214T113219Z). The
first paragraph and the narrowed Limits replace "a pointer-shaped variable reached at a non-zero offset is not a
view (the conversion answers it as before)". unsafe.cs PointerVariableAt. Measured on AtlasNamedRefusals at the
cut against master's unsafe.cs as the control: the pointer field at its offset, the map field's nil test, the
pointer embed and the pointer field through an interface's data word are served at the cut and refused at master;
the named map field, the string and slice fields and a store of a pointer the field cannot hold refuse at both.
Named map and channel, same day (COORD 20261214T122302Z item 2, "widen the predicate if Go reads the word and the
widening is principled"): IsPointerShapedVariable admits a struct whose GoReflect.KindOf is Map or Chan. The named
map line, refused before the widening on the same scratch probe, reads Go's value after it; the row now serves it
and a named channel field beside it. A named pointer type stays out: a load projects a pointer's word from the box
it holds, which such a struct is not. -->
<!-- G1, 2026-12-05 (i9, COORD-approved remedy "a word view
at To<unsafe.Pointer>(number) for a live pointer-shaped box at offset 0"). Measured on the probe-addr package: the
three json-iterator-shaped cases (TestPtrWordViaReflectElem, TestPtrWordViaReflectNew, TestMapWordViaReflectNew)
panicked "the slot is a native box over Go storage that nothing holds still" at the G2 tip and pass on the cut,
11/11. A first cut keyed only at the word doors' Unheld arm left an element-0 conversion refused inside To (the
container's arithmetic arm), which is why the mint moved there. -->

Guarded by: `tests/Behavioral/ReflectPointerWordView` (element words read and written, a reflect-made pointer
variable through nil, store, typed read, write through the loaded word and a nil store, and the nil test of map,
channel and func variables, all against `go run`).

## A func value carried as a number — one word per static function, through `GoFuncCookie`

C translated to Go by ccgo (modernc.org/libc, modernc.org/sqlite) keeps a C function pointer as a `uintptr`.
It mints the number with `__ccgo_fp(f)`, which reads an interface's data word, and it calls through the
number by turning it back into a Go func value through an anonymous `struct{ uintptr }`. Go's func value is
one pointer word to a funcval, and a top-level function has ONE static funcval: every site answers the same
number, and C code compares those numbers. A managed func value is a delegate, a reference with no address,
so golib's `GoFuncCookie` mints the number instead:
- a delegate with no target (a converted top-level Go func) answers one word per METHOD, held for the
  process, under every delegate type that spells its signature;
- a closure or a bound method value answers one word per delegate instance, held weakly, as Go's heap
  funcval is collectable;
- a word read back as a func is the minted delegate, or one rebound over the same target and method when
  the reading side names the signature through another delegate type.

The rule, in four directions, is that **a func value's storage is its word.** Each shape is recognised by
its types in a package pre-pass (`funcWordOperations.go`):

| class | Go | converted |
|:--|:--|:--|
| m1 | `(*[2]uintptr)(unsafe.Pointer(&f))[1]`, returned by a function of one interface parameter (ccgo's `__ccgo_fp`, also after a local `type iface [2]uintptr`) | `(uintptr)GoFuncCookie.Of((Delegate)f)` |
| m2 | `*(*uintptr)(unsafe.Pointer(&x))` read, `x` a func, `S{fn}` or an `S` value, `S` one func or type-parameter field | `(uintptr)GoFuncCookie.Of(fn)` |
| r1, r2 | `*(*F)(unsafe.Pointer(&S{x}))`, `S` one `uintptr` field, and `(*struct{ f F })(…).f` | `GoFuncCookie.Func<F>(x)` |
| w1 | `*(*uintptr)(unsafe.Pointer(&f)) = x` | `f = GoFuncCookie.Func<F>(x);` |
| w2 | `*(*F)(unsafe.Pointer(&v)) = fn`, `v` a `uintptr` | `v = (uintptr)GoFuncCookie.Of(fn);` |
| w3 | `*(*F)(e) = fn`, `e` any other `unsafe.Pointer` | `@unsafe.Pointer.StoreFunc(e, fn);` |
| w4 | `*(*unsafe.Pointer)(unsafe.Pointer(&f)) = p`, `f` a func variable | `f = @unsafe.Pointer.FuncOfWord<F>(p);` |

```go
func ccgoFP(f interface{}) uintptr {
	return (*[2]uintptr)(unsafe.Pointer(&f))[1]
}

func callR1(x uintptr, a, b int) int {
	return (*(*func(int, int) int)(unsafe.Pointer(&struct{ uintptr }{x})))(a, b)
}
```
<!-- source: src/tests/Behavioral/FuncWordShapes/main.cs:18-22 -->
```csharp
internal static uintptr ccgoFP(any fʗp) {
    ref var f = ref heap(fʗp, out var Ꮡf);

    return (uintptr)GoFuncCookie.Of((Delegate)f);
}
```
<!-- source: src/tests/Behavioral/FuncWordShapes/main.cs:44-46 -->
```csharp
internal static partial nint callR1(uintptr x, nint a, nint b) {
    return GoFuncCookie.Func<Func<nint, nint, nint>>(x)(a, b);
}
```

A declared function is minted through the method-group conversion `(F)name`, which C# caches per site, never
`new F(name)`, which allocates a delegate at every evaluation. A delegate built over another (`new F(g)`,
how a func value converts to another delegate type) stands for `g` and answers its word. A number that is
no func word, read as a func, panics by name, as does a word whose func is gone or cannot be bound.

**A func stored through a pointer whose target the store does not name (w3)** is one golib call. ccgo fills a C
method table this way: a func stored at a computed address inside a variable of words.

```go
	*(*func(int, int) int)(unsafe.Add(unsafe.Pointer(&gwords), 8)) = add
```
<!-- source: src/tests/Behavioral/FuncWordShapes/main.cs:107 -->
```csharp
    @unsafe.Pointer.StoreFunc(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡgwords), 8), (Func<nint, nint, nint>)add);
```

The store's type says the value is a func. It does not say what `e` names, and that is known only when the store
runs, so `StoreFunc` decides there:

- `e` names a word (C memory, or Go memory that holds no reference: a `uintptr` variable, a field of a struct of
  numbers, an element of a word array): the func's word is stored;
- `e` names a func (a func variable, or a func field or element inside a value that holds references): the func
  itself is stored, as the slot's own delegate type;
- `e` names a `uintptr` field or element inside a value that holds references: the word is stored;
- anything else panics by name. No case writes a word over a reference.

A word does not keep its func alive, as a `uintptr` does not in Go. A static function's word is good for the life
of the process. A closure's word is good while something else holds the closure; after that a call through the
word panics by name. A store through `&f`, with `f` a variable of the stored func type itself, is not w3: it is a
store into `f`'s own box. <!-- 2026-11-14, DESIGN-interior-pointer-root.md 4.8 B1 and 10.4. Before it the store was
`@unsafe.Pointer.To<F>(e).ValueSlot = fn`, a native box over a delegate: a managed reference written into raw memory.
Census at go1.26.10: 0 such stores in the standard library, tests included, on windows/amd64, linux/amd64,
darwin/amd64 and linux/arm64; 9 in modernc.org/sqlite v1.62.0 (vfs/patches64.go:18-26), all of top-level functions. -->

**A pointer word stored into a func variable (w4)** sets the func. Go stores `p` as `f`'s word. A func value's word
in go2cs is its `GoFuncCookie` (`unsafe.Pointer.OfFunc`), so `FuncOfWord` reads `p` at run time:

- a func value's word (one func copied into another through their words) is that func;
- 0 is the nil func;
- any other word panics by name: Go's `funcval` built by hand, whose word names code by a PC, or C memory.

```go
	var cp func(int, int) int
	*(*unsafe.Pointer)(unsafe.Pointer(&cp)) = *(*unsafe.Pointer)(unsafe.Pointer(&stored))
```
<!-- source: src/tests/Behavioral/FuncWordShapes/main.cs:93 -->
```csharp
    cp = @unsafe.Pointer.FuncOfWord<Func<nint, nint, nint>>(~Ꮡ(@unsafe.Pointer.OfFunc(stored)));
```
<!-- 2026-11-22, TC-13 (BOARD 2026-11-20, "a store of a pointer word INTO a func variable lands in a fresh box"; COORD's
ruling the same day). Before it the store kept the pointer reinterpret, `(Ꮡ(@unsafe.Pointer.OfFunc(f))).Value = p`,
which wrote p into a fresh box nothing reads: f stayed nil, and the next call through it was a nil func call, the
one `*unsafe.Pointer` store whose failure was SILENT. The corpus held 4 such stores, all in runtime: debugcall.cs
(debugCallWrap2's dispatchF) and the per-OS cgocall.cs (cgocallbackg1's cb), each a funcval built over a PC from
abi.FuncPCABIInternal, which golib's synthetic-PC registry answers. Binding a func to a PC (Delegate.CreateDelegate
over the resolved method) was ruled out for now: both sites are dormant (debugger call injection; cgo callbacks are
Phase 5), no user Go code can build that shape, and the binding is unread under Native AOT. So the two sites refuse
by name instead of calling nil. Red first: the behavioral row and the golib rows were predicted before their
red runs; the converter's TestFuncWordShapes row was run red with no prediction written first, and its asserts were the claim.
Census at go1.26.11, the corpus toolchain's GOROOT, all 7714 .go files under src (a first read at go1.24.13, the wrong
pin, gave the same counts): a w4 store with more than one target, 0; an atomic store or swap through
`(*unsafe.Pointer)(unsafe.Pointer(&x))`, 4, all over pointer fields, none over a func variable (syscall/dll_windows.go:290
and :349, and the same two in cmd's vendored x/sys/windows); a single-target w4 store, 2 (runtime/cgocall.go:465,
runtime/debugcall.go:266), which are the 4 emitted sites. Their regen: docs/phase4/DATA-tc13-regen-2026-11-22.md. -->

**The shapes that keep today's pointer reinterpret, deliberately:**
- a recovery from a pointer or from memory (runtime's mcleanup and panic);
- the `*unsafe.Pointer` READ, which already carries the same word through `unsafe.Pointer.OfFunc` (the section
  above).

<!-- The design, its census per target and its predictions are docs/phase4/DESIGN-sqlite-cs-funcptr.md. -->

**Guarded by:**
- the `FuncWordShapes` behavioral test, one site per class with Go's answers, and `InteriorPointerShapes` (its
  shape 1 is the w3 store into a package variable, read back and called);
- the converter's `TestFuncWordShapes`, which also asserts the near misses and the m1 call site's form;
- GolibTests' `GoFuncCookieTests` and `FuncStoreThroughPointerTests` (each case of w3, the refusals, and a
  closure's word after the closure is dropped), and `FuncOfWordTests` (w4: the copy, a closure, nil, and the two
  refusals).

## A pointer `reflect` handed out as an `unsafe.Pointer` must convert BACK — the order token is remembered, not redefined

A Go pointer to managed storage has no machine address to report, so every projection of one to a scalar answers with a stable **order token** instead: `INilPointer.PointerOrderToken`, whose own remarks say plainly that tokens "are order keys, never an identity substitute". `reflect.Value.UnsafeAddr` projects through it (`reflect/value_impl.cs`'s `reflectPointerToken`), because `reflect.NewAt` resolves a number exactly, through the token table. `reflect.Value.Pointer` and `reflect.Value.UnsafePointer`, and through them `fmt`'s `%p` and `internal/fmtsort`'s ordering of pointer-keyed map entries, answer the pointer's own number instead: `ManagedPointerTokens.PointerNumber`, the number `unsafe.Pointer(p)` carries, so Go's `fmt.Sprintf("%p", p) == fmt.Sprintf("%v", unsafe.Pointer(p))` holds. For a reference-bearing pointee that number is the order token. For reference-free storage it is the pinned address, and the first such projection pins the box for the rest of the box's life; the pin dies with the box. <!-- COORD's %p ruling, 2026-11-22, option A, on C2's BOARD entry of the same day. docs/phase4/DATA-pfmt-identity-2026-11-22.md: the red read false on every machine-address row; arm L, 100,000 pins come and go with their boxes; the pointer-keyed-map arm reads 0.91x to 0.98x of the token build. -->

It is not sufficient for the other direction Go permits: converting the scalar back to a pointer and dereferencing it. `go/types`' own test suite does precisely that to reach the unexported `Config._Trace` field:

```go
func boolFieldAddr(conf *Config, name string) *bool {
	v := reflect.Indirect(reflect.ValueOf(conf))
	return (*bool)(v.FieldByName(name).Addr().UnsafePointer())
}

*boolFieldAddr(&conf, "_Trace") = manual && testing.Verbose()   // check_test.go:166
```

which converts to

<!-- source: src/core/go/types/check_test.cs:385-388 -->
```csharp
internal static ж<bool> boolFieldAddr(ж<types.Config> conf, @string name) {
    var v = reflect.Indirect(reflect.ValueOf(conf.OrTypedNil()));
    return @unsafe.Pointer.To<bool>(v.FieldByName(name).Addr().UnsafePointer());
}
```

The conversion back, `@unsafe.Pointer.To<T>`, is the number conversion: it and `ж<T>`'s `explicit operator ж<T>(uintptr)` share one body, `ж<T>.FromNumber`, which is `PointerNumbers.FromNumber` for every T. <!-- src/core/unsafe/unsafe.cs:928 `return ж<T>.FromNumber(number, p.m_retainedSource);` (To<T>(Pointer? p), after the pointer-variable view, which answers only for T = unsafe.Pointer); src/core/golib/ж.cs:1258 `return FromNumber(value, carried: null, bare: false);` (the uintptr operator). The sample spelled the cast (ж<bool>)(uintptr)(…) until the interior-pointer cut (837a413fdc); the .4 -tests regen moved the cited test file to the new spelling. --> That body builds a **native-address** box over whatever number it is handed (`m_nativeAddr`), so the `.Value` store writes a `bool` at the numeric value of an order token — an access violation when that page is not mapped, and silent heap corruption when it is. Without the table below it kills `go/types`' converted test host outright at the first test that reaches the idiom, `TestCheck/blank.go`; the fault arrives as a bare `System.AccessViolationException` in `testFilesImpl` with no frame below it, because the faulting store is inlined at the call site. <!-- with 542 verdicts behind it, when measured -->

The information needed to do better is never actually lost. `reflect.Value.Addr` surfaces the **real aliasing box** — an addressable Value already carries `addrBox`, minted by `GoReflect.FieldAliasBox` — and only the projection to a scalar discards it. So golib's `ManagedPointerTokens` (`golib/ж.PointerTokens.cs`) remembers the association the projection drops: the token that was handed out, and the box it named. `reflectPointerToken` registers on the way out, and the `uintptr → ж<T>` operator consults the table **first**, so a token that came from there recovers its own box and aliases the original storage exactly as Go's pointer would. Everything else keeps the native-address route.

Two properties are deliberate. **The token VALUE does not change.** The obvious alternative — minting self-identifying handles from a reserved numeric range — would also change what `%p` prints and what order pointer-keyed maps print in, because for a reference-bearing pointee those read the very same token; carrying the association out of band instead leaves every existing observable byte-identical, and costs one dictionary probe on a conversion that was already allocating an object. **Entries are weak, and verified on resolve**: the table must never be the reason a box stays alive, and a resolve re-derives the box's current token and requires equality, so a stale entry cannot answer. The type-descriptor path (`typeDescriptorNumber`, whose numbers follow the types' NAMES so that fmtsort orders them) returns before registration and is untouched: the number is the type's, one for every descriptor of it, and names no box to recover.

Corpus footprint of the idiom: in all of GOROOT it is `go/types`' `check_test.go` (bool and string), its `cmd/compile/internal/types2` twin, and four descriptor-walking sites in `reflect/type.go`; `sync/atomic`'s two uses only test alignment (`p&7 != 0`) and never dereference. (Guarded by the `ReflectFieldAddrWrite` behavioral **output** test — writes to a bool, a string and an int field through `Addr().UnsafePointer()`, each read back through the ORIGINAL struct to prove aliasing rather than a detached copy, two derivations of one field compared for pointer equality, and the untouched neighbours asserted unchanged, all vs `go run`. It faults with an access violation on pre-fix golib.)

### Converting back as ANOTHER layout-identical type answers the direct reinterpret's view

The convert-back is not limited to the field's own type. gojq's code tests read a defined-type field through its underlying type, `*(*int)(unsafe.Pointer(v.FieldByName("op").UnsafeAddr()))` over `op opcode`. Go's direct form of the same pointer, `(*int)(unsafe.Pointer(&r.op))`, emits `Reinterpret<opcode, nint>()` over the field pointer, which aliases the field (`ReinterpretAliasing.HoldsForRoot`). So the uintptr route answers the same view: where the number is the resolved box's OWN order token and that rule holds over the same root, `explicit operator ж<T>(uintptr)` returns the root, or a `FieldRefBox<T>` over it, instead of a native box over the token. One rule decides both routes. A pair the direct form refuses keeps today's carrier. A real address keeps the native route: the step is keyed on the number (`ManagedPointerTokens.IsTaggedToken`, which every managed order token passes and no real address does), so a native box, whose token IS its address, and a view whose token is a native address (a field of an element over native storage) are both excluded, whatever the box kind. A pinned real address is not the box's token. Before this, the number reached a native box over the token: reflect hands out the order token for a reference-free field box too, which the interior step's flag (`IsOrderTokenAt`, reference-bearing only) does not cover. Its first dereference panicked, and a non-first field met the token-arithmetic refusal. Two residuals are disclosed. First, for reference-free storage `v.UnsafeAddr()` is the order token while `uintptr(unsafe.Pointer(p))` is the pinned address, so Go's identity between them reads false on the C# side, and `reflect.NewAt` over the pinned number plus an offset still resolves exactly only, so it falls to a zero box. Second, a reference-free field inside a struct that holds a reference has no storage that can be held still: its `uintptr` is an address nothing pins, so every reflect projection of it keeps the order token, and `%p` of it differs from `unsafe.Pointer` of it. `v.Addr().UnsafePointer()` over a reference-free root is the pinned address, and it converts back through the pinned record: through the field's own type exactly, and through another layout-identical type by the native route over the same pinned memory. (Guarded by the `ReflectUnsafeAddrDeref` behavioral **output** test, 6 re-typed arms and 5 exact-type controls; GolibTests `UintptrReinterpretViewTests`; and the `PointerPrintIdentity` output test, 14 identity lines and the convert-back over a reference-free root.)<!-- BOARD 2026-11-07, gojq class E. -->

## The number of a number field beside a reference is its place in the variable — `uintptr(unsafe.Pointer(&t.n))`

A variable that holds a reference has an order token for its number, and the bytes of a number field in it have an address.
With the address as the field's number, three things Go promises were false for `type T struct { a int32; b int64; p *int }`:
`uintptr(unsafe.Pointer(&t.b)) - uintptr(unsafe.Pointer(t))` was not 8, the number of the first field was not that of `t`, and the
number changed when the collector moved `t`, so that a map keyed on it lost its entries. The number of such a field is now its
place: the variable's token plus the offset Go gives the field, at any depth, and for an element of a slice or an array
likewise. A field with no address, a string or a pointer, always had such a number.

**The number names the field.** A pointer made from it is the field again (`ж<T>.FromNumber`), and so is one made from it and
an offset, `unsafe.Pointer(uintptr(unsafe.Pointer(&t.a)) + 8)`, a word computed for `atomic.CompareAndSwapUintptr`, or the `Data` of
a header that a program builds.

**Carried in an `unsafe.Pointer`, the pointer stays the field's.** `p := unsafe.Pointer(&t.a)` and then `(*uint32)(p)`, in a function that is
handed p too, answers what `(*uint32)(unsafe.Pointer(&t.a))` does: the field read as a `uint32`, which goes where the collector takes `t`
(`PointerNumbers.ViewOfRoot`). Where the field's own bytes cannot be read as the other type, an array or a struct that the field does not begin,
the place is what is converted, and a view of the bytes holds the variable where it is (`FieldHold`). A number longer than the field is read
over the fields behind it where .NET has them at Go's offsets, two `uint32` as one `uint64` (`NativeDerivation.HoldTo`), and panics by name where
it does not: `a *uint64 made from a pointer to a field cannot be read or written outside the field`. A struct longer than the field is not refused,
since the program may use only the fields that begin it; those are right, and a field further on is so only where .NET has it as in Go. Guarded by the row `CarriedPointerToField`
and GolibTests' `CarriedFieldPointerTests`.

**The kernel and C get the address.** A door that hands a number to either of them asks `FieldPlaces.HoldForCall` first. For
the place of a field it holds the field still for the length of the call and hands over where the bytes are. It is the
program's own memory and never a copy, since a futex word is shared with other threads. The doors are the arguments of a system
call and of a call into a Windows library or into macOS's libc (`NativeStructMarshal.Call`, `CallLibc`, `CallLibcWithDouble`, `HoldFields`), a
pointer inside a struct that crosses (`encodeWord`, and `encodeNumber` for an `unsafe.Pointer`), an argument of a cgo call (`GoCgoArgs`), and golib's own readers of bytes
(`memmove`, `memequal`, `memclrNoHeapPointers`, the runtime's `read` and `write1`). Hand-written code that puts a pointer into a
native struct writes `(byte*)(void*)p`, which is the address, and not `(byte*)(nuint)(uintptr)p`, which is the number.

**The first field and the variable share one number.** In Go they share one address, and a door is handed the number alone. A
variable with no address crosses as a copy at Go's layout, and a field as itself. Each thread therefore remembers its last eight
conversions, and the number means what it was made from last. For an older number, the variable crosses if it can be
copied, and otherwise the field.

**An address the kernel keeps** after the call has returned needs `runtime.Pinner`, as in Go. A pin holds a variable that holds
references where it is (`GoPinTable`, `ObjectPin`).

**An array in a variable** has the variable's places too. Its elements lie in storage of their own here, and one rule says where that
storage is: the place of element 0 is the place of the array in the variable that holds it, and everything in the array counts on from
there by Go's offsets, however deep it lies. For `t.rows[1].a[2]`, `t.m[1][2]`, an element of a slice of arrays and an array of a
defined type the rule is the same (`HeldArrays`). Places decide `==`, the key of a map, and what a moved pointer names:
- `unsafe.Add(unsafe.Pointer(&t.arr[3]), 8)` is `unsafe.Pointer(&t.n)`, where n follows arr, and reads and writes t.n;
- `*(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), i*8))` walks a `[3][4]int` through all of its rows;
- `(*T)(unsafe.Pointer(&t.arr[0]))` is `t`, where arr is T's first field (`PointerNumbers.Around`).

**An array of arrays over memory of another kind**, `(*[2][3]byte)(unsafe.Pointer(&flat))` with flat a `[6]byte`, or the field of a struct laid over
a `[]uint64`, is an array of rows that lie in those bytes (`InlineRows.OverMemory`): a write through either is seen through the other.

The record of a storage's place is kept with the storage's identity (`ManagedPointerTokens.PlaceOfStorage`) and holds the variable weakly. The first
question about a place settles it. A pointer that was made through the array's field knows the variable; an element of a slice,
`&s[0]` with `s := t.rows[:]`, does not, and where it is asked first the storage counts from itself for as long as it lives. Pointers
stay right then: `==` compares the innermost array that both are in, and a move from the element finds the variable once another pointer
has named it. Until then a move out of the array panics by name, and two moved elements of two slices are unequal
([Known issues](../KnownIssues.md#a-pointer-moved-past-the-end-of-an-array-is-unequal-to-the-pointer-of-what-lies-beside-it)). The numbers are
at no distance from the variable's.

**The exception is the number of an array whose elements have an address.** `uintptr(unsafe.Pointer(&t.buf[1]))` with buf a `[64]byte`
is where the byte lies in memory and not a place, because a program may leave the number in memory that the kernel or C reads. So the
number of such an array is not the struct's plus the offset
([Known issues](../KnownIssues.md#the-distance-between-two-addresses-in-a-struct-that-holds-a-pointer-can-be-wrong)). Elements that are
structs with arrays in them, in a variable that holds references, have places for numbers, and their memory is found from the
number as a number field's is.

Guarded by the behavioral rows `FieldNumberPlaces` and `FieldNumberSyscalls` (linux: read, write, ioctl, clock_gettime, socket options,
readv, writev, sendmsg, recvmsg, futex, a moved number, a pinned one) and by GolibTests' `FieldPlacesTests`, `HeldArraysTests` and `OnePlaceTests`, and by the rows
`ManyWaysToAnElement`, `InlineMatrixPlaces` and `MatrixInOtherMemory`.
<!-- 2026-12-27 (P6, issue 72). golib: FieldPlaces.cs, FieldHold.cs, ж.cs's NumberIsItsPlace. 2026-12-28: HeldArrays.cs.
     2026-12-28 (P6, issues 72, 101 and 201): one rule for every array, in place of one for arrays of structs with arrays. Checked with
     C3's generated programs, 24 seeds of pointers into structs and arrays beside go run. -->

## A slice read as a slice of elements of another size is read, not stored

fzf keeps a line's bytes, or its runes, in one `[]byte` field, and cuts either in place:

<!-- source: src/tests/Behavioral/UnsafeSliceOfOtherSize/main.go:18-27 -->
```go
func lineOf(runes []rune) Line {
	return Line{slice: *(*[]byte)(unsafe.Pointer(&runes))}
}

func (l *Line) optionalRunes() []rune {
	if l.inBytes {
		return nil
	}
	return *(*[]rune)(unsafe.Pointer(&l.slice))
}
```
<!-- source: src/tests/Behavioral/UnsafeSliceOfOtherSize/main.cs.target:14-27 -->
```csharp
internal static Line lineOf(slice<rune> runesʗp) {
    ref var runes = ref heap(runesʗp, out var Ꮡrunes);

    return new Line(Δslice: ~Ꮡrunes.Reinterpret<slice<rune>, slice<byte>>());
}

internal static slice<rune> optionalRunes(this ж<Line> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    if (l.inBytes) {
        return default;
    }
    return ~Ꮡl.ᏑΔslice.Reinterpret<slice<byte>, slice<rune>>();
}
```

Go reads the three words of the slice variable as they are, so `len` and `cap` now count bytes. golib makes the slice over the same
backing array (`SliceElementViewBox`). The CLR scales an access by the static element type and checks it against the array's own
count, so an access stays inside the array while the array's real elements are no smaller than the ones read. golib checks that at
each read, with the array's own type, so the way back to runes passes and a `[]byte` made with `make` does not.

The conversion is a pointer to the variable, and golib serves only a read through it. `*(*[]byte)(p)` is `~p`, and an element,
`(*(*[]byte)(p))[0]`, is `p.Value[0]`. Everything else, `*p` with `p` a variable or `*p = b`, is `p.ValueSlot`, which may be a store,
and is refused by name: a `[]byte` stored in a `[]rune` variable would let the variable's own reads pass the array's end
([Known issues](../KnownIssues.md#a-slice-read-as-elements-of-another-size-is-read-where-it-is-converted)). Guarded by the row `UnsafeSliceOfOtherSize` and GolibTests' `SliceElementViewTests`.

## A slice read as a slice of another element type shares its array

Kubernetes' conversion-gen converts a slice by its header when the two element types have one layout:

<!-- source: src/tests/Behavioral/UnsafeSliceElementView/main.go:142-143 -->
```go
		in := ConfigA{Env: live()}
		out := *(*[]EnvB)(unsafe.Pointer(&in.Env))
```
<!-- source: src/tests/Behavioral/UnsafeSliceElementView/main.cs.target:155-156 -->
```csharp
        ref var @in = ref heap<ConfigA>(new ConfigA(Env: live()), out var Ꮡin);
        var @out = ~Ꮡin.ᏑEnv.Reinterpret<slice<EnvA>, slice<EnvB>>();
```

In Go both slices then share one array. A `slice<T>` holds a `T[]`, so the two headers differ only in the CLR type of
that array, and golib aliases the pair (`ReinterpretAliasing.ElementsCompatible`) when both element types are value
types of one size and either hold no references or have the same fields at the same CLR offsets. The second slice then
holds an array whose own type is the first element type. That is sound for value types: the CLR checks an array's element
type only where the element is a reference, and the collector walks the array by the array's own type. A type that holds
a slice of itself is compared once. A Go array's length is not part of its C# type, so two array fields are compared by
the lengths their declarations give: a `[3]byte` field read as a `[4]byte` field is refused by name.

Elements without references are read as their bytes, as in Go, even when the two types place their fields differently: a
`[]struct{ A int32; B int64 }` read as a `[]struct{ B int64; A int32 }` gives `B` the bytes of the first eight. Elements
that hold references at different offsets are refused by name, since .NET does not place those fields where Go does. Elements that are themselves references, such as a `[]*A` read as a `[]*B`, keep the
refusal by name ([Known issues](../KnownIssues.md#a-slice-of-pointers-or-a-map-read-as-one-of-another-type-is-refused)).

### A map read as a map of another type keeps a store for each

`*(*map[core.Name]Q)(unsafe.Pointer(&m))` is the same map in Go. Its emission is the same `Reinterpret`, and it is allowed
when the two key types and the two element types are pairs as above. The slot that holds the map is aliased, so a struct with
a map field, a slice of such structs and a store through the pointer need nothing more. The entries cannot be: a .NET
`Dictionary<NameA, Q>` makes arrays of its own key and value types. So a `map<NameB, Q>` that finds the store of a
`map<NameA, Q>` in its slot takes a store of its own, filled from that one on first use and kept beside it
(`LinkedMapStores`). From then on a store, a delete or a `clear` through either map is made in both. The map has one identity,
the first store's, for `reflect`'s `Pointer` and for `==`.

A map read this way takes twice the memory, and each change to it is made twice. No other map pays for it: until a program
reinterprets one map type as another, a map operation tests one static flag.

## An OPAQUE `*struct{}` conversion mints a recoverable token — `syscall.Pointer(unsafe.Pointer(p))` keeps its referent

Windows type definitions use `type Pointer *struct{}` for a "pointer to one of many types" field — `CERT_CHAIN_POLICY_PARA.pvExtraPolicyPara`, `WSAMsg.Name` — and Go populates it with `T(unsafe.Pointer(p))` over whatever record the API expects. The numeric chain `(T)(ж<EmptyStruct>)(uintptr)(new @unsafe.Pointer(p))` would project p's box to a scalar at the `@unsafe.Pointer` constructor (the class holds only a number — `Pointer : ж<uintptr>`). For a pointee **carrying managed references** that scalar is a transient GC-heap address with no recoverable box behind it: golib's `uintptr` operator pins only reference-free storage, so the number that reaches the boundary is neither stable nor resolvable, and the referent's liveness ends at the JIT's discretion.

The corpus case is crypto/x509's `checkChainSSLServerPolicy`. Its `SSLExtraCertChainPolicyPara` holds `ServerName *uint16`, a managed reference, so through the numeric chain the SSL policy parameter would cross into `CertVerifyCertificateChainPolicy` as a wrong-layout transient address: `Fatal error 0xC0000005` inside `Syscall6`. <!-- It was the last crypt32 member standing between crypto/tls and a roster row. -->

The conversion emits golib's referent-preserving mint whenever the target's underlying type is `*struct{}` and the source is `unsafe.Pointer(p)` over a Go pointer whose box the emitter has in hand:

```go
sslPara := &syscall.SSLExtraCertChainPolicyPara{ AuthType: syscall.AUTHTYPE_SERVER, ServerName: servernamep }
para := &syscall.CertChainPolicyPara{ ExtraPolicyPara: (syscall.Pointer)(unsafe.Pointer(sslPara)) }
```

<!-- illustration: not converter output -->
```csharp
var sslPara = Ꮡ(new syscall.SSLExtraCertChainPolicyPara(AuthType: syscall.AUTHTYPE_SERVER, ServerName: servernamep));
var para = Ꮡ(new syscall.CertChainPolicyPara(ExtraPolicyPara: ((syscall.Pointer)ManagedPointerTokens.MintOpaque(sslPara))));
```

`ManagedPointerTokens.MintOpaque` (`golib/ж.PointerTokens.cs`) keeps the numeric route **byte for byte** for every pointee that route already answered exactly — nil is 0, a native-backed box is its real address, a reference-free pointee pins and reports stable storage — and diverges only for the reference-bearing class, where three things happen at the mint: the scalar becomes the box's own `PointerOrderToken`; the token is `Register`ed so a boundary wrapper recovers the box with `Resolve` (the same round trip the reflect projection above and the ADDRINFOW hand-own's sockaddr fields take — this is the table's third minter); and the minted `ж<EmptyStruct>` holds the referent reachable for its own lifetime through a `ConditionalWeakTable`, so the opaque pointer keeps its pointee alive exactly as the Go pointer it stands for would — the referent is otherwise reachable only through a local the JIT is free to retire before the syscall that consumes the token.

The consuming side is `syscall`'s hand-owned `CertVerifyCertificateChainPolicy` (`zsyscall_windows_certchain_impl.cs`): a scalar the table recognizes as an `SSLExtraCertChainPolicyPara` box is transcribed — server name and all — into native mirrors for exactly the duration of the call; a scalar it does not recognize passes through unchanged, which is both the nil pointer and any genuinely native (or pinned reference-free) address, for which pass-through is the correct native call.

Scope is deliberate on three edges. The target must be `*struct{}`-underlying: such a type names an opaque pointer **by construction** (there is nothing to dereference), so no reader can depend on the scalar being a dereferenceable address; wider named-pointer targets keep their existing routes. The source must be the `unsafe.Pointer(p)` call form — a stored `unsafe.Pointer` variable or a `uintptr` has already lost its referent and keeps the numeric chain. And the emission-level fix, rather than a hand-own of the one x509 function, is what covers every author of the Go shape — `internal/poll`'s six `WSAMsg.Name` mints (whose `RawSockaddrAny` referents stay alive for the message's lifetime, ready for the WSA-msg wrappers), converted test suites, and user code. (Guarded by the `SystemCertVerify` behavioral **output** test's policy rows, which drive the same mint from test code against a trusted-by-waiver chain: with `CERT_CHAIN_POLICY_ALLOW_UNKNOWN_CA_FLAG` set, a MATCHING server name answers `0` and a MISMATCHED one answers `CERT_E_CN_NO_MATCH` — an answer crypt32 can only give if the name crossed the boundary intact — and with nothing waived the same chain answers `CERT_E_UNTRUSTEDROOT`. Pre-fix, the first policy call dies with the access violation above.)

## Pointer DISPLAY never dereferences out-of-range; `unsafe.StringData("")` is nil

Printing a pointer through `PrintPointer` (what `ж<T>.ToString()` and builtin `print`/`println` use; Go's own
`%p` goes through the converted `fmt`) only needs an address-like `0x…` token, and reading `ptr.Value` to derive
one would fail —
and an array/slice-ELEMENT reference can legally sit outside its backing store's valid range (the
zero index of an EMPTY pinned buffer, or one-past-the-end pointer arithmetic), where that read
throws `IndexOutOfRangeException` and kills the host (strings' `TestClone`). <!-- Phase-4 row R9 -->
`PrintPointer` checks an element reference's index against its backing store first and prints
the BACKING STORE's identity when the element is unreadable — stable per pointer box, never a
throw. Relatedly, `unsafe.StringData` of an EMPTY string returns **nil**: Go documents the
empty-string result as unspecified-may-be-nil, its runtime returns nil (probed — so distinct empty
strings' data pointers compare EQUAL, which `TestClone` asserts), and golib's
pin-a-fresh-buffer-per-call implementation could never satisfy that identity. Addresses differ run
to run, so behavioral coverage checks printed SHAPE and nil-identity (`UnsafePointerPrint`); the
out-of-range print itself has no Go-parity spelling from converted code (the
`unsafe.Add`-through-`unsafe.Pointer` seam loses the element box), so that property is guarded at
the golib level by `GolibTests.PointerPrintTests` — a golib UNIT-test project (beside
`ChannelTests` under `src/tests/`) for runtime properties no Go↔C# output comparison can
reach.

**`unsafe.String(ptr, 0)` reads nothing, so it must not pin `ptr` either.** That same empty-buffer
element reference reaches the string builtin, by a route the standard library takes constantly on
Windows: `syscall.UTF16ToString` truncates its argument at the first NUL and returns
`unsafe.String(unsafe.SliceData(buf), len(buf))`, so an **all-NUL** `[N]uint16` — every unset
`WCHAR` field of a Win32 record (`WIN32_FIND_DATAW.cAlternateFileName` on a volume with 8.3 name
generation disabled, `MIB_IFROW.wszName`, `PROCESSENTRY32.szExeFile`, `STARTUPINFO.lpDesktop`) —
arrives as a zero-length `buf`. `SliceData` is documented to return a **non-nil** pointer to an
unspecified address for a non-nil slice of capacity 0 (only a *nil* slice yields nil), which this
model materializes as an index-0 box into a zero-length backing array; pinning
that referent (`fixed (byte* p = &ptr.Value)`) to build the string would throw
`IndexOutOfRangeException` where Go returns `""`, so `unsafe.String` returns the empty string for the zero-length case
**before** the pointer is touched, which is precisely Go's rule: a run-time panic occurs only when
`ptr` is nil *and* `len` is not zero, so a length of zero dereferences nothing whatever the pointer
is. `SliceData` is deliberately left alone — Go specifies the non-nil-pointer-to-unspecified-address
result for `cap == 0`, so returning nil there to dodge the deref would trade a throw for a wrong
answer. `unsafe.Slice(ptr, 0)` needs no matching guard: its element-window route
(golib's `ElementWindow.TryGet`) already yields an empty aliasing window over a zero-length backing without a
deref. (Guarded by the `UnsafeStringEmpty` behavioral **output** test — the all-NUL `[14]`/`[260]`
buffers, terminated/unterminated/leading-NUL controls that keep truncation honest, and the
`SliceData`/`StringData` zero-length matrix with non-zero-length positive controls, compared vs
`go run`; verified to throw with the guard removed.)

**`unsafe.SliceData` is an INTERIOR POINTER, not a pin.** Go defines it as `&slice[:1][0]`, so the
faithful model is the array-element reference `Ꮡ(s, 0)` — the exact box the converter emits for
`&s[0]`. A pinned-buffer box over `slice.buffer` would be wrong three ways at once: <!-- history: that was
the earlier implementation. -->

| The pin | The consequence |
|:--|:--|
| `GCHandle.Alloc(…, Pinned)` refuses storage whose element type carries a managed reference | `SliceData` over **any** such slice threw `ArgumentException: Object contains references`. `log/slog`'s `GroupValue` is the corpus witness — `groupptr(unsafe.SliceData(as))` over `[]Attr`, rebuilt by `unsafe.Slice` in `Value.group()` — and it infrastructure-errored every grouping path in the package (several `testing/slogtest` cases). |
| The pin covered the whole backing array from index 0, ignoring the slice's LOW bound | `SliceData(s[2:])` addressed element 0 rather than element 2, and did not compare equal to `&s[2]` as Go's pointer identity requires. |
| `PinnedBuffer` implements `IArray<byte>` alone | `ж<T>.Value`'s `array is IArray<T>` test failed for every element type but `byte`, so the derived pointer was undereferenceable — `InvalidOperationException` instead of the element. |

Pinning was never what `SliceData` *means*. An address is needed only when the pointer is converted
to `uintptr`/`void*`, and `ж` already pins on demand at exactly those conversions
(`EnsureStableAddress`), declining gracefully for storage that cannot be held still. The element
reference additionally makes the round trip **alias** rather than snapshot — `unsafe.Slice`'s
element-window arm (`ElementWindow.TryGet`) rebuilds a window over the original backing, so a write through the
rebuilt slice reaches the source, which is Go's semantics. `StringData` keeps its pin: a `@string`
is a `byte[]`, always pinnable, and its emptiness identity is the property `TestClone` asserts.
(Guarded by the `UnsafeSliceDataAliasing` behavioral **output** test — a `[]struct{string;int}`
round-tripped through `SliceData`/`Slice` and written through, `SliceData(s) == &s[0]` identity, a
re-sliced source's low bound, an `[]int64` and a `[]*T` deref, and the plain `[]byte` control —
plus `UnsafeStringEmpty`, which pins the zero-length behavior above unchanged.)

**An argument whose type Go declares is cast to its underlying type.** `Slice`, `SliceData`, `String` and `Add` are generic methods in C#. A named type's wrapper tells the inference nothing about the element (CS0411), and it is no `IBinaryInteger` for a length (CS0315). So with `type units []uint16`, `type size int` and `type ptr *byte` the converter writes the underlying type, and a length of a type parameter's type goes through its number, as `int(n)` does (`castUnsafeBuiltinArgs`). Only the pointer of `String` needs no cast: its parameter is a plain `ж<byte>`, and the wrapper converts to that:

| Go | C# |
|:--|:--|
| `unsafe.SliceData(d)`, `d` of type `units` | `@unsafe.SliceData((slice<uint16>)(d))` |
| `unsafe.Slice(p, n)`, `n` of type `size` | `@unsafe.Slice(p, (nint)(n))` |
| `unsafe.Slice(q, 2)`, `q` of type `ptr` | `@unsafe.Slice((ж<byte>)(q), 2)` |
| `unsafe.Slice(p, n)`, `n` of type `N ~int` | `@unsafe.Slice(p, (nint)builtin.ConvertToUInt64<N>(n))` |

## Reinterpreting a pointer to a defined type with identical underlying — `(*Base)(p)`
A Go conversion `(*Base)(p)` where `p` is a `*Def` and `Base`/`Def` share an *identical underlying* type (one is a defined type over the other, e.g. `type pinnerBits gcBits`, or both over the same type) reinterprets the pointer. C# has no conversion between the two distinct generic instantiations `ж<Def>` and `ж<Base>`; only the generated wrapper's **value** conversion `Def ↔ Base` exists. The arm's first form performed the reinterpret on the value and re-boxed it (these arms ALIAS — see [These three arms ALIAS instead of boxing a copy](#these-three-arms-alias-instead-of-boxing-a-copy) below):
```go
func (s *mspan) newPinnerBits() *pinnerBits { return (*pinnerBits)(newMarkBits(s.nelems * 2)) }   // newMarkBits returns *gcBits
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
internal static ж<pinnerBits> newPinnerBits(this ref mspan s) {
    return Ꮡ((pinnerBits)(~newMarkBits(((uintptr)s.nelems) * 2)));   // deref the ж<gcBits> box, value-convert, re-box
}
```
The argument is **dereferenced first** (`~box`) when it renders as a genuine pointer box — a call result, a local box, or a pointer field — because the value conversion operates on the underlying value, not on `ж<Def>` (a plain `(pinnerBits)(ж<gcBits>)` is `CS0030`). A deref-aliased pointer **parameter/receiver** already renders as the pointed-to value (`Δp`, not a box), so it value-converts directly with no `~` — the original `(*atomic.Uint32)(p)` receiver case (runtime/mprof `goroutineProfileStateHolder`). Both forms boxed a **copy** (`Ꮡ`): the shared underlying is the wrapped value, and a defined-over-struct wrapper holds it in a `readonly` field, so there is no write-through to lose; this matches the long-standing copy semantics of this branch (the runtime intrinsics behind these are assembly stubs). Both ships stay in managed `ж<>` land — no raw-address round-trip. (Guarded by `NamedPointerReinterpret`.)

The **third direction** — a pointer to a BASIC type reinterpreted to a defined type over that
basic — takes the same value-convert-and-re-box route: fmt's `(*stringReader)(&str)` (`type
stringReader string`) would emit `Ꮡ((stringReader)(str))` — the address-of collapsing with the value
deref — and instead aliases like the others: `Ꮡstr.Reinterpret<@string, stringReader>()`. (While it
copied, the copy was faithful for the pattern: the source string is never re-read.)
Guarded by `NamedPointerReinterpret` (`tail`/`consume`). The **deferring-receiver rule** is a
sibling of these box-form decisions: a method that defers or recovers at FUNCTION level and also
references its receiver takes the direct-ж receiver (`this ж<T> Ꮡx`) rather than `this ref T`,
whose deref alias then emits inside the frame's `try` (`bodyWrappedInDeferContext`; fmt `ss.Token`,
guarded by `DeferCallOrder` `acc.add`). The direct-ж form is the alloc-free, race-free one, and it
is also what a deferred closure needs, since a lambda cannot capture a `ref` local.

The same block also covers a **named-numeric pointer reinterpreted to its underlying *basic* type** — `(*uint64)(head)` where `head` is a `*lfstack` (`type lfstack uint64`). This is the runtime's atomic-on-a-named-integer pattern: `atomic.Load64((*uint64)(head))` / `atomic.Cas64((*uint64)(head), …)` on the named atomic types **`lfstack`** (uint64, `lfstack.go`), **`sweepClass`** (uint32, `mgcsweep.go`), **`profAtomic`** (uint64, `profbuf.go`), and **`sysMemStat`** (uint64, `mstats.go`). `ж<lfstack>` and `ж<uint64>` are distinct generic instantiations with no conversion (`CS0030`); the reinterpret condition is generalized from *Named↔Named* to also fire when the **result** elem is a **basic** type whose underlying equals a **named** argument elem's (`namedToBasic`), and again for the reverse (`basicToNamed`).

<a id="these-three-arms-now-alias-instead-of-boxing-a-copy-2026-08-03-r38-gob"></a>
### These three arms ALIAS instead of boxing a copy
<!-- history: changed from value-convert-and-re-box on 2026-08-03 (r38-gob). -->

A *value-convert-and-re-box* copy can look justified at particular call sites — "no write-through to
lose", "the intrinsics are asm stubs", "the source string is never re-read" — **but that is a property of
the call sites, not of the conversion**, and Go's `(*U)(p)` says the opposite: the derived pointer names
**p's own storage**, so a write through it is visible through `p`. `encoding/gob` is where the difference
is not theoretical. `Gobber.GobDecode` decodes straight back through a reinterpret used as a **call argument** —

```go
type Gobber int
func (g *Gobber) GobDecode(data []byte) error {
	_, err := fmt.Sscanf(string(data), "VALUE=%d", (*int)(g))   // writes THROUGH the reinterpret
	return err
}
```

— which is neither a deref context nor a raw-address source, so it takes this arm. As a copy it would
emit `fmt.Sscanf(…, Ꮡ((nint)(g)))`: `Sscanf`'s write would land in a throwaway box, `g` would never
change, and the decoder would return 0 for 23. So all three arms route through golib's **aliasing**
reinterpret — `reinterpretManagedEmission`, the same emission this file produces for the identical
conversion in a deref or raw-address context:

<!-- source: src/core/encoding/gob/gobencdec_test.cs:118-121 -->
```csharp
internal static error GobDecode⁔(/*this*/ ж<Gobber> Ꮡg, slice<byte> data) {
    var (_, err) = fmt.Sscanf((@string)data, "VALUE=%d"u8, Ꮡg.Reinterpret<Gobber, nint>().OrTypedNil());
    return err;
}
```

`PointerExtensions.Reinterpret` is where the "can the managed model express this alias?" decision already
lives (`ReinterpretAliasesStorage`), so the converter delegates rather than re-deciding; it reports false
for the two shapes that must keep the re-box — an IDENTITY conversion (intercepted upstream by
`pointerReinterpretIdentitySource`) and an **array** pointee, whose lazily-materialized backing store a
storage reinterpret bypasses — so the chain-defined `type pallocBits pageBits` pair the written-RHS gate
deliberately leaves on this arm falls through unchanged. A useful second-order effect: the entry deref
alias these functions would carry (`ref var head = ref Ꮡhead.DerefOrNull();`) is dead, because the body
names only the box, so the alias-liveness scan drops it.

**The copy is never harmless.** Beyond the runtime's asm-stub atomics (`lfstack`, `sweepClass`,
`profAtomic`, `sysMemStat`, `pinnerBits`), a copy would break real write-through in **`flag`** (every
`newBoolValue`/`newIntValue`/… returns `(*boolValue)(p)`, so a parsed flag would never reach the user's
variable), **`crypto/tls`** (`clientShares.ReadUint16((*uint16)(&ks.group))` would parse key-share groups
and signature schemes into a copy), **`crypto/cipher`** (`(*cbcEncrypter)(newCBC(b, iv))`, whose IV
mutates per block), **`image/png`** (`(*encoder)(buffer)` over a pooled `EncoderBuffer`), **`go/types`**
(`(*term)(t)`), and **`crypto/internal/boring/bbig`**. <!-- Whole-stdlib A/B (converter-vs-converter, both
sides seeded per ritual 1a): every hunk this substitution and nothing else, 14 files, 41 hunks; the
reconverted corpus built with 0 errors, 304/304. --> (Guarded by the extended `NamedNumericPointerReinterpret`
behavioral **output** test: the
read
path it always covered, plus write-back through an argument-position reinterpret — the gob shape — a
named→named struct reinterpret held in a local and written through a field selector, and a basic→named
`(*namedString)(&s)`; verified to FAIL on stdout with the fix neutered.)

### A pointer to a channel or to a pointer, read as a pointer to a defined type over it, aliases too
`(*Events)(&c)`, with `type Events chan int` and `c` a `chan int`, and `(*PT)(ip)`, with `type PT *int` and `ip` a `**int`, name the one
variable: what is stored through the new pointer is read through the variable, and the reverse. A defined channel type and a defined
pointer type are structs whose one field is the `channel<T>` or the `ж<T>`, the layout that golib's `Reinterpret` aliases, so
the conversion takes the arm that slices and maps take (see `NamedSlicePointerReinterpret` in [slices-and-arrays.md](slices-and-arrays.md)).

```go
func refOf(ip **int) *PT { return (*PT)(ip) }
```

<!-- source: src/tests/Behavioral/DefinedPointerStorageReinterpret/kept.cs.target:36 -->
```csharp
internal static ж<PT> refOf(ж<ж<nint>> ip) { return ip.Reinterpret<ж<nint>, PT>(); }
```

<!-- source: src/tests/Behavioral/DefinedPointerStorageReinterpret/kept.cs.target:68-72 -->
```csharp
    ref var c = ref heap<channel<nint>>(out var Ꮡc);
    var q = Ꮡc.Reinterpret<channel<nint>, Events>();
    fmt.Println("kept channel", q.ValueSlot == nil);
    c = new channel<nint>(2);
    q.ValueSlot.ᐸꟷ(5);
```

A defined func type and a defined interface type have no such struct, and a pointer to one of them is not made from a pointer to a variable of
the unnamed type (`CS0030`).

**The rule in the converter**: `isSlotReinterpretedUnderlying` (convCallExpr.go) names the four kinds of type, a slice, a map, a channel and a pointer.
(Guarded by the behavioral test `DefinedPointerStorageReinterpret`, `keptArm`: the pointer kept in a variable, a field, an argument
and a result, a store from each side, a nil, a slice's element and a struct's field, output-compared vs Go.)

## A prefix upcast to the first field's DEFINED type views that field — `(*messageState)(unsafe.Pointer(m))`

protobuf's impl reaches every message's state through `(*messageState)(unsafe.Pointer(m))`, where the message's
first field is a `MessageState` and `type messageState MessageState`; `(*message)(unsafe.Pointer(ms))` casts back.
In Go both name the same bytes at offset 0. The message holds references, so the pair cannot alias, and the address
route refused the first read ("its CLR layout is not its Go layout").

golib serves it as the view `&m.state` is, re-viewed as the defined type, when the destination and the first
field's type are the same struct BY DEFINITION: following go2cs-gen's defined-type wrapper (`type d s` is a struct
holding one `m_value` of `s`, which the generator marks as defined over `s`) brings both to one struct, in either
direction or through a chain (`DefinitionIdentity`). The view
is found by the struct's field-box table, so a write through either pointer is the other's, and the reverse cast
returns the ORIGINAL box (the first-field parent walk the prefix downcast already takes, `PrefixChain`, now crosses
a definition hop). Layout alone relates nothing: a struct with the same fields, or a plain one-field struct over
the first field, keeps today's refusal at the dereference. The first field's own type, with no definition between,
is not served this way. (COORD ruling 2026-12-06, the keying ruled; `ж.PointerExtensions.cs`,
`FirstFieldDefinition`.)

The same upcast reaches the same view when the pointer is an `unsafe.Pointer` VALUE. impl's MessageStateOf is
`(*messageState)(unsafe.Pointer(p))` with `p` a `protoimpl.Pointer`, which the converter emits as
`unsafe.Pointer.To<messageState>(p)`, and there the message's type is known only at run time. When `p` names a
managed struct box at offset 0, and that struct's first Go field is the destination by definition, `To` answers the
view the typed form answers, so the two spellings are one pointer. Offset 0 means the box's own address, or, for a
struct that holds a reference, the box's own order token (never a sum on it). The answer for each struct type is
cached, and nothing in it is a generic virtual method, so Native AOT closes nothing new. Every other `To` keeps the
number conversion. (`unsafe.cs`, `To<T>`; `ж.PointerExtensions.cs`, `FirstFieldDefinitionOf`.)

Guarded by: GolibTests' `FirstFieldDefinitionViewTests` (both directions, a chain, the reverse identity, the two
refused lookalikes, the relation itself; through `To`, the token and the address forms, `To` and the typed form as one
pointer, a layout-only first field and a second field refused) and the behavioral `InterfaceHeaderWords` and
`UnsafePointerToFirstFieldDefinition` (the message-state shape against Go, typed and through a pointer value).
<!-- 2026-12-07, claude/g-unsafe-to-first-field-view, COORD W10 ruling (protobuf's runtime wall past TypeLoad:
     ProtoReflect -> LoadMessageInfo -> atomic.LoadPointer(nil)). Red at f452b7c77e: the row exits 2 with a nil
     dereference where Go exits 0; three of the To tests fail at the base, the two refusals pass. Census of the To
     shape: protobuf 56 sites, 3 whose target is related by definition, 1 reached (MessageStateOf); std 718, 1
     related (runtime getPinnerBits, whose source is already a *pinnerBits), 0 reached. The whole-struct definition
     form (`type D S`, (*D)(p) over an *S) is not served: no live site reaches it. -->
<!-- 2026-12-06, claude/g-iface-header-box. Census of std emission: of 188 Reinterpret pairs, 0 are first-field
     definition pairs (the script found the probe's 2); the exact first-field upcasts are 2 (rtype -> Type, which
     already aliases as a one-field wrapper, and runtime's specialPinCounter -> special, cold) and are not served.
     Regressed: with the arm off, the three positive tests fail; restored sha-identical. -->

## The pointer to an array's first element is the pointer to the struct that begins with the array — `(*record)(unsafe.Pointer(&r.arr[0]))`

In Go the array, its first element and a struct that begins with the array are one address. Here an array is an object of its own, and the
struct holds a reference to it, so the element's storage leads nowhere near the struct. The element's pointer remembers instead where it
came from: `r.at(record.Ꮡarr, 0)` keeps the pointer to the field `arr`, in a field the pointer object already had, and that pointer keeps
`r`. A cast to a struct that begins with an array, or to one of a single field, first looks outward along these (`StartsIn`) for a pointer of
the type it was asked for, and answers that pointer itself (`PointerExtensions.HolderOf`). So `(*record)(unsafe.Pointer(&r.arr[0])) == r`, and
a write to a field after the array reaches `r`. An array's own pointer is found the same way from a field of its first element,
`(*[3]cell)(unsafe.Pointer(&t.c[0].w)) == &t.c`. The gate is the destination's type, so the JIT folds the question out of every other cast.

The same walk serves a nested struct, a promoted array, an array of arrays or of structs, an array pointer made from the element
(`(*[1]int64)(unsafe.Pointer(&r.arr[0]))`, `StandardBox<T>.InsideAnother`), a view of another element type (`(*[16]byte)(...)`, `SourceAtSamePlace`), and a
number or a pointer from `reflect` (`ж<T>.FromNumber`). An `unsafe.Pointer` value asks it for every struct (`unsafe.Pointer.To`).

A slice of the array holds its elements alone, so a pointer that comes through one does not know the struct. Its elements read and write in
place; a field after the array is not in that storage, and is refused by name (`NativeExtent`) instead of reading what comes after it.

Guarded by: the behavioral `StructFromFirstElement`, every form against Go, and GolibTests' `StructFromFirstElementTests` (the refusal through
a slice, and the size of the element's pointer).

## An interface's (Type, Data) header read through `unsafe` — `(*eface)(unsafe.Pointer(&i))`

protobuf's protoreflect (`typeOf`, `valueOfIface`, `getIface`) and reflect2 (`unpackEFace`, `packEFace`) view an
interface variable as Go's two words. An interface here is one object reference, so the address route refused the
first read. golib's `InterfaceHeaderBox` serves `Reinterpret<I, H>` when `I` is an interface and `H` has exactly two
non-blank fields, both `unsafe.Pointer` (or one of the two shapes below), with any blank an EMPTY array
(protoreflect's `_ [0]any`), so the words sit at offsets 0 and 8. Go's own typed shapes (`abi.EmptyInterface`, runtime's `eface`) are not that shape and keep
their emission. It builds the header from the live interface, and again when the interface holds another value. A read of
an interface that has not changed writes nothing and takes no lock, since any number of goroutines may read one header
(xsync's `MapOf`); so it is with every such view of an interface, a `reflect.Value`, a slice or a string (golib's
`HeaderViewBox`):

- **Type** is an `unsafe.Pointer` to the canonical `*abi.Type` of the dynamic type, the descriptor `reflect.TypeOf`
  hands out, so one type has one word and `unpackEFace(x).rtype == unpackEFace(reflect.TypeOf(x)).data`, by `==`
  and by `uintptr`. golib is below internal/abi, which registers the provider (`go.golib.InterfaceHeaders`, first
  registrant wins) and which golib initializes on first use. A nil interface reads nil words.
- **Data** of a Go pointer is the pointer, the box; reflect's `Type` holds its `*rtype` through an adapter, and the
  word is the `*rtype`, not the adapter. A named pointer type (`type P *T`) is a pointer too: it is emitted as a
  generated struct over the `ж<T>` box, and its Data is the box the struct holds, nil for P's nil, so
  `unpackEFace(P(p)).data == unsafe.Pointer(p)` as in Go. Every other dynamic type reads a pointer to a box
  holding a copy, one box while the pointer to the header and the value are the same. Go's word for a live `struct{ P *T }` or `[1]*T` is the P. Here it is the copy's address too, and the
  copy remembers the P (`InterfaceHeaders.OnePointerIn`): a program that keeps the word in a variable and loads a pointer
  through that variable's address, `*(*unsafe.Pointer)(unsafe.Pointer(&word))`, gets the P (`Pointer.LoadWord`), which is
  json-iterator's read wherever reflect2's `LikePtr` answers true. The P packed as Data under such a type is the value
  that holds it (`OnePointerValueOf`).
- **The numbers** (`uintptr(word)`) are the ones a Go program can compare, and they survive a collection: reflect2 and
  goccy/go-json key a cache on `uintptr(type word)`. `unsafe.Pointer.FromInterfaceWord` mints both words. Type, and
  Data of a pointer, have the number `unsafe.Pointer(p)` has; an `unsafe.Pointer` is its own Data. A map, chan or func is
  one word, with one number (`ManagedPointerTokens.OneWordNumber`): the map's store, the channel's core or the func's
  cookie, 0 for nil. `*(*unsafe.Pointer)(p)` over the variable answers it too, and so does a map's or chan's
  `reflect.Value.Pointer`. An array or struct that reduces to one nil pointer (`[1]*T`, `struct{ P *T }`) has the nil word
  too. Data of any other value is a copy no program holds a second pointer to: its number is the copy's address today.
  A func rebound as another func type keeps its word (`GoFuncCookie.ResolveAs`), and a value of a type over
  `unsafe.Pointer` is its own Data.
- **The words read as numbers through an array**, `(*[2]uintptr)(unsafe.Pointer(&i))[1] == 0`, is how zerolog asks whether an
  error it logs is a nil pointer (`isNilValue`; it panicked for every logged error before 2026-12-24). An interface has no
  bytes, so the element door has nothing to refer to. The converter emits an element of a `*[2]uintptr` that is read for its
  value as `@unsafe.Pointer.ElementValue(p, 1, 2)`, which answers a number: over an interface variable the word's number, over
  anything else what `ElementRef` reads. `*(*[2]uintptr)(p)` answers both numbers. A number keeps nothing alive, so the
  copy that a Data word names is held by the interface's value (`InterfaceHeaders.TryNumberSourceOf`): one value has one
  number, as in Go, and the number still names the copy when it is converted back to a pointer. Every other form over an
  interface is refused by name, never answered wrong: a store, the element's address, the array pointer kept in a variable,
  sliced or ranged, one word alone (`*(*uintptr)(unsafe.Pointer(&i))`), and another number type (`[2]uint64`). Guard:
  `InterfaceWordNumbers`.

A WHOLE store, `*(*H)(unsafe.Pointer(&x)) = h` with `x` an interface, commits: the converter emits it as
`global::go.golib.HeaderStore.Store(Ꮡx.Reinterpret<any, H>(), h);` (`interfaceHeaderStore`), which stores and calls
`OnHeaderStore`, because a store through `Value`'s `ref` is invisible to the box (the wall
`nativeBackedArrayPointerStore` answers for another shape). The interface becomes nil for a nil Type, the pointer
for a pointer type (for a named pointer type, the box wrapped into its struct, and the struct's default, its typed nil, for a
nil Data word), the typed nil for a func type and a nil Data word, otherwise a copy of the value Data's box holds; into a non-empty interface it goes through
golib's own assertion. A nil Data word is the zero value of any type Go stores directly, whatever value the word came
from: a map, a chan, a `[1]*T`, a `struct{ P *T }` (`InterfaceHeaders.OneWordZeroOf`, from the Type's descriptor, which knows
an array's length). The word of a map, chan or func may come from a variable instead of an interface, and is that value
under the Type (`InterfaceHeaders.OneWordValueOf`, `OneWordValueAs`). `unsafe.Pointer.StoreWord` into a variable of such a
type takes the same words: json-iterator writes nil into a map for a JSON `null`. A Type word this runtime did not mint, a Data of another type, and a value that does not
implement the interface are refused by name. The limits are in
[Known issues](../KnownIssues.md#an-interfaces-type-and-data-words-through-unsafe-have-four-limits).

A FIELD store, `e.rtype = r; e.data = d` (reflect2's `packEFace`), commits too. The converter follows the assignment with
`global::go.golib.HeaderStore.Commit(e);` (`headerStore.go`) when the pointer's struct has the shape of an interface header and the package
being converted, or the one that declares the struct, converts an `unsafe.Pointer` to a pointer to it somewhere; a pointer that is no variable, `(*eface)(unsafe.Pointer(&i)).data = d`,
is read once into a temporary, after the calls that Go runs before it. A pointer of a defined type, `(*pp).data` and a field promoted through an embedded header
pointer commit the same way. The store through a field's address, one in a `for` clause, which has no room for the
commit, and one beside a target that may be the interface itself, which the commit would overwrite
(`overwritesInterface`), are warned of (`GO2CS2029`). One word at a time passes through headers no interface value has: a Type beside a nil Data,
or beside the old value's. The box holds such a header (`OnHeaderFieldStore`): the header reads back its own words, the
interface keeps its last value, and the store of the other word commits the two. If both words have been stored and still
name no value, the store is refused by name. A direct assignment to the interface in between wins over a held header.
`(*eface)(p).rtype, (*eface)(p).data = r, d` reads two views before it stores through either, so the second commit takes the
word it did not store from the first view, or from the interface as that view left it.

```go
func packEFace(rtype unsafe.Pointer, data unsafe.Pointer) interface{} {
	var i interface{}
	e := (*eface)(unsafe.Pointer(&i))
	e.rtype = rtype
	e.data = data
	return i
}
```

<!-- illustration: converted from reflect2 v1.0.2's unsafe_eface.go, which the repository holds no converted copy of -->
```csharp
internal static any packEFace(@unsafe.Pointer rtype, @unsafe.Pointer data) {
    ref var i = ref heap<any>(out var Ꮡi);
    var e = Ꮡi.Reinterpret<any, eface>();
    e.rtype = rtype;
    global::go.golib.HeaderStore.Commit(e);
    e.data = data;
    global::go.golib.HeaderStore.Commit(e);
    return i;
}
```

**A pointer stepped to another element.** reflect2 computes element i of a slice as `Data + i*size` and hands the result to
an interface header, to `*(*unsafe.Pointer)(p)` or to `reflect.typedmemmove`. `unsafe.Pointer` arithmetic keeps the box it
started from (`Pointer.Moved`), so each of these resolves the NUMBER, never that box:

- An element that holds a reference has an order token. The token plus whole strides is a sibling's
  (`ElementStorages.Element`), which `GoReflect.ResolveNewAtPointee` and `Pointer.PointerVariableAt` ask after the walk
  down from the box. An element with no reference has an address, and the result is a view at the stepped address
  (`GoReflect.TryStepped`). `reflect.NewAt` and the `typedmemmove` bridge take both through `steppedPointerAt`.
- An element that is itself an ARRAY has neither: Go lays out `[][2]int` as one run, where each element here holds its own
  backing. `Moved` therefore steps between the element boxes, by the element's Go size (`IArrayElementStep`), and takes the
  rest of the offset inside the sibling.
- A step that reaches no element is refused by name where an interface header takes it.

**A Data word of the Type's own kind.** Go reads the memory at the Data word as the Type. gopher-lua keeps the numbers that a
Lua program computes in a `[]float64` and stores the address of one, `header.word = unsafe.Pointer(&page[n])`, beside the Type
word of `type LNumber float64`. The commit converts such a value to the Type where the two are of one kind, a defined type and
its underlying type among them. A number of another kind and the same size is read as the Type, bit for bit, as Go reads it:
an int64 beside `float64` gives the float64 of those bits, and a struct whose first field is of the Type gives that field.
Anything else, a number of another size, another struct or a string among them, is refused by name. Where only that one word was stored it is held first, since the Type word may
follow, and a second store of the same word beside a non-nil Type is refused. A read of the interface in between gives its
last value.

**A non-empty interface's own header.** Go's first word of a non-empty interface is an `*itab`, not the type. reflect2's
`IFaceToEFace` reads it through `type iface struct { itab *itab; data unsafe.Pointer }`, with
`type itab struct { ignore, rtype unsafe.Pointer }`. `InterfaceHeaderBox` serves that shape over a variable of an interface
type with methods: `itab` is nil for a nil interface, and otherwise one pointer per interface type and dynamic type, to an
itab whose `rtype` is the type word above. Its first field, Go's `*interfacetype`, reads nil. A store of the itab stores the
type it holds, and a store of `data` alone keeps it (reflect2's `assertType`). The converter gives a store to either field
the same `HeaderStore.Commit` (`isInterfaceHeaderStruct`). A field of an itab declared with other fields panics by name.

**A type word declared as a pointer to a type**, goccy/go-json's `struct{ typ *runtime.Type; ptr unsafe.Pointer }`. The first word is
one pointer per descriptor, to compare, keep and store in another header; a read through it panics by name, unless the
declared type's storage can be a view of the descriptor. The standard library's own headers, whose first word is an
`*abi.Type`, are left to the code written by hand for them.

**The other way: an interface read out of a header the program built.** `*(*any)(unsafe.Pointer(&h))`, with
`h := eface{typ: t, ptr: p}`, answers the interface that a whole store of `h` makes, with the same refusals. golib's
`InterfaceValueBox` is the pointer: each read takes the words that the header holds then. A store,
`*(*any)(unsafe.Pointer(&h)) = v`, is emitted `HeaderStore.Into(...).Value = v` (`interfaceIntoHeader`) and writes both words. One
made through a pointer that was kept or passed on reaches `h` at the pointer's next use, and the conversion warns there
(`GO2CS2029`). Guards: GolibTests' `AHeaderReadsAsTheInterfaceItNames`, the converter's `TestInterfaceStoredIntoAHeaderIsWritten` and
the behavioral `InterfaceFromHeader` (untyped, typed and itab headers; stores; a tuple; an element and a field; against Go).

**A Type word declared `uintptr`.** `xsync` hashes a map's keys through `type iface struct { typ uintptr; word unsafe.Pointer }`.
Over a variable of type `any`, `typ` is the number of the type word above, so one type has one number. A store commits as for
the other shapes, and a number that names no type is refused by name. Over an interface type with methods Go's first word
is an itab's address, and this shape is not served there. The behavioral `RuntimeLinknamePull` reads and stores it.

**The two words as an array.** `w := (*[2]unsafe.Pointer)(unsafe.Pointer(&i))` is golib's `InterfaceWordsBox`. A whole store of
the array is `w.Assign(v)`, and a generic one `assign(p, v)`: both end in `array`'s `Assign`, which tells the box, and the box commits
the two words as a header struct's are committed (`InterfaceHeaderShape.Commit`). A parameter of that type which is stored through, or is given to a
function that stores through it, stays a box (`isViewedInterfaceWords`), since a `ref` alias would store into the copy. A store of one
word, `w[1] = d`, is not committed, and the next access of the box refuses it by name.

**An interface reached through a pointer value.** `(*iface)(ptr)` over a field's address, or a cast to a defined pointer type,
`efacePtr(unsafe.Pointer(&v))`, is not `Reinterpret` but a number or pointer conversion. golib compiles the header view for
the header types a compilation registers, as it does for slice headers: go2cs-gen registers each struct shaped as an
interface header that a package reads fields of through a pointer (`FieldAccessGenerator.IsInterfaceHeaderShaped`), and
`SliceHeaderViews.TryMint` answers the view where the pointer names an interface variable.

**A pointer to a header is a pointer to what it heads.** MakeSlice packs `&sliceHeader{Data, Len, Cap}` under the type
`*[]T`. The commit answers a new variable holding the slice those words name, sharing its elements
(`HeaderValues.TryRead`); a header VIEW of a slice variable answers that variable. MakeMap packs `&m`, where `m` is
the map's word in an `unsafe.Pointer` variable, under `*map[K]V`: the commit answers a variable holding that map
(`GoReflect.MapBoxOfWordSlot`). `unsafe.Pointer(&m)` keeps `&m` as written, in a positional struct literal too: `eface{t, p}`
is emitted `new eface(t, p)`, since `p.Value` is the number alone. Go would make the header struct and the slice one variable; here a later store to one is not
seen through the other.

Guarded by: GolibTests' `InterfaceHeaderBoxTests`, the converter's
`TestInterfaceHeaderStoresCommitThroughAViewedInterfaceOnly` (the two whole stores commit, and so does a field store; a
listNode-like struct and a padded shape keep their emission), and the
behavioral `InterfaceHeaderWords` (reflect agreement for int32, string, a struct, `*T`, a map and nil; typeOf;
round trips; a pointer pack; a Data word of the Type's own kind; against Go), the last with GolibTests' `InterfaceHeaderSameKindTests`. The field stores: `TestInterfaceHeaderFieldStoresCommit` and the behavioral
`ReflectSliceLinknamePull` (`packEFace` of a pointer, a string, a defined int and a nil pointer; Data before Type; a store over
another type's value; both words in one statement, through one view or two; through a parameter; against Go). A non-empty
interface's header and an interface reached through a pointer value: `InterfaceHeaderBoxTests`, GenTests'
`AnInterfaceHeaderShapedRecordIsRegisteredAsAHeaderView` and the same row's `faces`. Stepped pointers, MakeSlice and MakeMap:
GolibTests' `SliceElementHeaderTests` and the same row's `elements` and `made`. A named pointer type: GolibTests' `InterfaceHeaderNamedPointerTests` and
the behavioral `InterfaceHeaderNamedPointer` (`type P *pair`, `type Q *int` and `type PA *[4]int` packed with nil and live Data words,
type assertions, a write through the result, reflect, and the unpacked Data word of P(p) and P(nil), against Go).
The numbers: GolibTests' `InterfaceWordNumberTests` and the behavioral `InterfaceWordNumbers` (a cache keyed on the type
word across a collection; a map, chan and func loaded, unpacked, packed, stored and reflected; nil words; against Go).
<!-- 2026-12-20, claude/i9-unsafe-word-followups (A's closing reads, COORD's list). Red at aacb204830: 46 of a 61-row probe, and
     7 of 11 json-iterator `null` rows, "the stored pointer names no live Go object". -->
<!-- 2026-12-19, claude/i9-type-word (G's design read, COORD ruling: .5). Red at e1e1c70955: 19 of the row's 21 lines,
     the cache missing every type after a collection. Both words came from FromBoxObject, whose number is the box's
     transient slot address; json-iterator stopped escaping HTML once its string encoder was looked up again. -->
<!-- 2026-12-08, claude/p5-eface-namedptr (COORD dispatch, i9's probe). Red at 93f68bcabe: packs refused by name
     ("its Data word names no value", "holds a pair where the Type names P") and the unpack of P(p), P(nil) and
     Q(p) read false where Go reads true, because IsGoPointer is false for the wrapper class. -->
<!-- 2026-12-06, claude/g-iface-header-box, COORD ruling (protobuf option 1, golib intrinsics; the converter arm
     accepted at the correction). Red at 00b3f3e93b: the row's first read panicked "cannot read native memory as
     main.eface" (exit 2, Go 0). Census of std emission: 3 interface-to-struct reinterprets, none of the shape and
     none a whole store; the one two-unsafe.Pointer struct in std (runtime's listNode) is never reinterpreted from
     an interface. The first build of the row read `reflect agrees false` for every kind: the Data word boxed
     reflect.Type's adapter afresh on each read; it now reads the Go value the carrier stands for. Regressed:
     with both arms off, the ten positive GolibTests fail; with the converter arm off, its test fails. -->

<a id="the-club-41-mop-up-batch-flagflatebinarysyntax-roots"></a>
## Nine coupled rules from the flag, flate, binary and syntax packages
<!-- history: landed together as the "club-41 mop-up batch" of the shallow-stack campaign. -->
Nine coupled rules, each first needed by one of those packages:
- **Named func types implementing interfaces** (flag's `funcValue`): a delegate cannot be a
  partial struct — the generator routes Delegate records to the VALUE adapter
  (`new funcValueᴠValue(v)`), whose Go methods are package extensions binding on the wrapped
  copy; non-struct record kinds SKIP rather than throw (a throw kills the package's entire
  generator run). Guarded by `FirstClassFunctions` (`handler.tag`).
- **Ref receivers never take box renders**: a `ref` receiver has NO box — the
  escape-heap and lambda-capture convIdent arms fall through to the value alias (flate init's
  `d.fill = (*compressor).fillStore` emitted a nonexistent `Ꮡd`, CS0103). Guarded by
  `FirstClassFunctions` (`worker`).
- **Func-field callees drive argument treatment**: `getFunctionSignature` resolves a
  FUNC-typed field's signature (`d.fill(d, b)` — the receiver arg renders as the box for a
  `ж<T>` slot, CS1503).
- **Integer wrappers carry the UntypedInt bridge** (`(token)(endBlockMarker)` — C# never
  chains two user conversions, CS0030). Guarded by `SortArrayType` (`levelToken`).
- **Package aliases shadowed by method names** qualify through the `_package` class
  (`sort_package.Sort(…)` — flate's `byLiteral.sort` bound the method group, CS0119).
  Guarded by `SortArrayType` (`PeopleByAge.sort`).
  Same-package tests also participate in that shadow set even during an **ordinary production
  conversion**. Under recompile fallback an in-package `_test.go` declaration lands in the SAME C#
  package class and can shadow a production alias; under white-box reference it lives in a bridge,
  but external-test references still need one stable production spelling — yet go/packages'
  production package omits test files. hash/maphash's `smhasher_test.go`
  declares `func (k *bytesKey) bits() int` while `maphash_purego.go` imports `math/bits`, so
  `bits.Mul64(a, b)` binds the method group in the test assembly (CS0119, plus CS8130 on both
  deconstructed results). Every production package conversion therefore performs a cheap,
  build-constraint-aware directory scan of its in-package `_test.go` function/method names and
  folds them into `packageFuncMethodNames`; it loads and type-checks no test dependency graph.
  External-package tests are excluded because they emit into another C# package class. This makes
  production output mode-stable: ordinary and `-tests` conversion both emit
  `go.math.bits_package.Mul64(a, b)`. When a test-only declaration is specifically responsible, the
  statement also explains the otherwise surprising spelling:

  <!-- source: src/core/hash/maphash/maphash_purego.cs:117 -->
  ```csharp
  var (hi, lo) = bits.Mul64(a, b);
  ```

  This remains a REFERENCE-spelling change only — never a symbol rename, so production names stay
  pinned (see `testMethodRenames`). On entry to `processTestConversion` the sibling list is cleared:
  the in-package variant sees the declaration in its own typed universe, while the external
  variant's declarations live in a different C# class. Guarded by
  `TestSiblingTestDeclaratorsContributeAliasShadow`, including build-excluded and external-test
  negatives plus the exact explanatory comment; hash/maphash's normal-vs-`-tests` production file
  is also byte-identical.
  A **Δ-renamed foreign CONST reached through that fallback** must still substitute the
  renamed member: the composed lookup key (`time_package.Second`) misses the alias map
  (keyed on the plain package name, `time.Second`), so `getAliasedTypeName` retries with
  the `PackageSuffix` stripped and, on a CONST hit, keeps the `_package` qualifier while
  substituting the alias — `time_package.ΔSecond` (crypto/tls's `Config.time` method ×
  time's `Second` const-vs-`Time.Second()` collision; the raw name bound the
  `Second(this Time)` extension method group, CS0019 ×2). Gated to consts: const entries
  exist only for collision-renamed members, while type entries cover every exported type,
  whose raw `_package`-qualified renders already bind. Guarded by
  `ShadowedImportConstLib`/`ShadowedImportConstUser` (the lib Δ-renames `Peak` for its own
  `Meter.Peak` collision; the user's `gauge.ShadowedImportConstLib` method shadows the
  import and `Span(2) * ShadowedImportConstLib.Peak` reaches the renamed const through the
  fallback, output-compared vs Go).
- **Blank params synthesize names when the body discards** (`_ = b[7]` bound the blank
  `littleEndian` receiver, CS0029) — encoding/binary's bounds-check hints. Guarded by
  `TypeSwitch` (`marker.tag`).
- **Defined-over-named-struct composites wrap the underlying** (`decoder{order: o}` →
  `new decoder(new coder(order: o))`, CS1739). Guarded by `NamedPointerReinterpret` (`view{}`). A longer chain names each wrapper but the last, `new label(new mark(new point(X: 1)))` for `type label mark`, `type mark spot`, `type spot point`: C# applies one implicit conversion by itself (row `DefinedTypeChain`). For a chain that ends at an array, `type board grid` with `type grid [2]int`, go2cs-gen also gives `board` the conversions to and from the array, `(board)a` and `(array<nint>)b` (row `DefinedArrayConversion`).
  The same wrap holds for a literal **outside the declaring package**, which reads the
  declaration from that package's loaded syntax (`foreignTypeSpecRHS`): go-winio's
  `guid.GUID{Data1: …}`, where pkg/guid declares `type GUID windows.GUID`, reads
  `new guid.GUID(new win.GUID(Data1: …))`, and the base's package gains its `using` alias.
  It also holds for both **elided** spellings: `[]T{{A: 1}}` → `new(new inner(A: 1))` and
  `[]*T{{A: 1}}` → `Ꮡ(new T(new inner(A: 1)))`. All three wrap through one answer
  (`namedStructWrapBase`), so the spellings cannot drift. A type whose declaration the loader holds
  no syntax for keeps the bare keyed ctor, and an EMPTY literal outside the declaring package or
  elided keeps `new pkg.T()` / `new()`: the parameterless ctor already builds the zero value.
  Guarded by `KeyedLiteralNamedForeignStruct` (a foreign base and an unexported same-package base,
  typed, partial, pointer and elided, the empty forms pinned, values vs Go).
- **Labeled switches declare their break target** (`break_BigSwitch:;` after the switch —
  both switch visitors mirror visitForStmt, CS0159). Guarded by `SwitchBreakInCase`
  (`pick`).
- **Short declarations keep the named-numeric cast** (`p := printFlags(0)` re-imposes
  `((printFlags)0)`, CS1503) and **empty-interface switch tags compare via AreEqual**
  (`switch err := recover(); err { case ErrLarge: }`, CS0019).

## Slice-to-array: the VALUE form copies, the POINTER form ALIASES
Go has two slice-to-array conversions and they are different conversions, so each gets its own
golib entry. Both panic Go-style on a short slice.
- The Go 1.20 **value** form `[4]byte(slice)` emits `new array<byte>(s, 4)` — the COPY
  constructor `array<T>(slice<T>, nint)`. Go's conversion copies, so this is exactly faithful
  (netip `AddrFromSlice`, CS1955).
- The Go 1.17 **pointer** form `(*[4]byte)(slice)` emits `Ꮡ(array<byte>.Alias(s, 4))` — an
  ALIASING window over the slice's own backing store. The Go spec is explicit that here "the
  slice and array share their underlying array", so the array is a *view*, and `array<T>` carries
  a `(low, length)` window for exactly this one construction; every other construction spans its
  whole backing, where the window is inert.

**A pointer form that is only read where it stands needs no pointer.** `*(*[8]byte)(b)` used as a value is Go's spelling
of `[8]byte(b)` before Go 1.20, and it emits the same copy. An index that is only read, and a method with a value
receiver, copy no array: they read through `array<T>.Read`, which shares the slice's storage as `Alias` does.

| Go | C# |
|---|---|
| `a := *(*[8]byte)(b)` | `var a = new array<byte>(b, 8);` |
| `(*[8]byte)(b)[i]`, read | `array<byte>.Read(b, 8)[i]` |
| `(*tag)(b).first()`, `first` with a value receiver | `((tag)array<byte>.Read(b, 2)).first()` |
| `*(*[2]byte)(b) = v` | `(Ꮡ(array<byte>.Alias(b, 2))).Assign(v);` |
| `(*[4]byte)(b)[3] += 36` | `(Ꮡ(array<byte>.Alias(b, 4))).Value[3] += 36;` |

Both read any slice. A shared window needs a C# array behind the slice, which the bytes of a variable,
`unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)`, do not have, and `Read` copies the elements there. A use that writes,
addresses or slices the array, or calls a method with a pointer receiver on it, keeps `Alias`, as does an index that
calls a function: Go reads the element after the call, which may have written the slice.
<!-- 2026-12-22, claude/c1-array-copy-spelling: src/go2cs/sliceArrayRead.go. Census by go/types the same day, `std` with
     its tests on linux, windows and darwin: 78 slice-to-array-pointer conversions, none dereferenced or indexed where it
     stands, so no corpus line changes. The row: SliceToArrayPointerAlias, functions reads and written; Read:
     GolibTests UnsafeSliceArrayPointerTests.AnArrayOnlyReadSharesASliceAndCopiesAView. -->

**A copy under a pointer that is written through would be a silent wrong answer, not a performance detail** — every write through the
pointer would be discarded. <!-- history: it was a copy until 2026-07-31. --> `image/png`'s encoder is the corpus
witness: its `cbTCA8` row loop converts each four-byte destination window and writes the
un-premultiplied pixel through it,

```go
d := (*[4]byte)(dst)
s := (*[4]byte)(src)
…
d[0] = uint8((uint32(s[0]) * m / a) >> 8)
```

so against a copy *every* pixel write goes nowhere and any RGBA image that is not fully opaque
encodes as an all-zero image. `TestWriteRGBA`'s "50/50 Transparent/Opaque RGBA" and "RGBA with
variable alpha" subtests catch it, and the two other subtests would pass against a copy by luck: the
opaque one takes the `cbTC8` path entirely, and the fully-transparent one wants all-zero output,
which is what a lost write also produces.

The window is where the aliasing is, not merely the sharing: the png loop converts `cr[0][1:]`
and re-slices it forward, so the array's element 0 is not element 0 of the backing store. Three
consequences follow and all three are Go's:
- `array<T>.Clone()` — Go's by-value array copy — materializes the *window*, so a copy is a full,
  offset-free array again;
- `p[:]` bounds its capacity at the array's end (`cap` 4, not the rest of the slice);
- `&(*[4]byte)(s)[0] == &s[0]`: the element box's canonicalization (`ElemRefBox<T>`) resolves an element pointer taken
  through
  a window to the same absolute element as one taken through the slice.

Guarded by `SliceToArrayPointerAlias` (offset write-through, read-back through the pointer,
value-conversion copy, deref copy, `p[:]` aliasing and `len`/`cap`, element identity, and the
png-shaped windowed loop) and by `NamedPointerReinterpret` (`sliceToArray`). The POINTER-sourced
sibling `(*[N]T)(unsafe.Pointer(p))` is
[below](#an-element-pointer-reinterpreted-as-an-array-pointer-aliases-the-elements-storage).

A **defined** array target takes the same two entries and wraps the result in its type:
`statelessResetToken(p.statelessResetToken)` over a `[16]byte` (golang.org/x/net quic) emits
`(statelessResetToken)new array<byte>(p.statelessResetToken, 16)`, and `(*T)(s)` emits
`Ꮡ((T)array<byte>.Alias(s, N))`. The defined type's wrapper converts from `array<E>` without a copy,
so the value form still copies exactly once and the pointer form still shares the slice's storage in
both directions. Guarded by `SliceToNamedArray`.
<!-- before 2026-12-06 a defined target fell through to a plain `(T)s` cast, CS0030 (x/net v0.58.0 quic/conn_id.go:248);
     the arm and its definedArrayTargetName helper are in src/go2cs/convCallExpr.go. -->

**A nil slice converts to a nil pointer.** Go's spec: "if the slice is nil, the result is a nil
pointer". Only a ZERO-length target can meet a nil slice, since its length is 0 and any longer target
panics on the length check first, so `(*[0]T)(s)` emits `array<T>.AliasPointer(s, 0)`, which returns
nil for a nil slice and the boxed (empty) window otherwise, evaluating `s` once. A defined target
passes its own conversion: `(*z0)(s)` emits `array<T>.AliasPointer(s, 0, static ᴛ => (z0)ᴛ)`. Every
other length keeps `Ꮡ(array<T>.Alias(s, N))`. Guarded by `NilZeroArrayPointer`.
<!-- 2026-12-07: before this, the zero-length pointer form boxed Alias's empty array, so (*[0]T)(nilSlice) == nil read
     false, silently. Census (go/types) the same day: 0 zero-length sites in std on four targets and in every behavioral
     row. Ruled 2026-12-07T06:50Z (golib surface: PublicSurface.golib.txt). A NAMED POINTER type target,
     `type p0 *[0]int; p0(s)`, is a separate latent CS0030 (a plain `(p0)s` cast), logged and out of scope. -->

## An element pointer reinterpreted as an array pointer ALIASES the element's storage
`(*[N]T)(unsafe.Pointer(p))` with `p` a `*T` is the same conversion reached from a POINTER instead
of a slice, and it emits the same kind of window — `array<T>.AliasPointer(p, N)`, which yields the
`ж<array<T>>` directly. It is what Go's stdlib reaches for whenever a `*T` really names a run of
elements: os's `TestReadStdin` fake fills internal/poll's read buffer with
`copy((*[10000]uint16)(unsafe.Pointer(buf))[:n:n], s16)`, and `syscall.Readlink` decodes a reparse
record through `(*[0xffff]uint16)(unsafe.Pointer(&data.PathBuffer[0]))[:n:n]`.

The raw-address route (`(ж<array<T>>)(uintptr)(…)`) cannot express the shape in either of its two
forms. Dereferenced, that box reads an `array<T>` STRUCT — a
backing-store reference plus bounds — out of the pointed-at *data*, i.e. a fabricated managed
reference. Sliced, the `isPointerCast` fusion in `convSliceExpr` caught it first (until that lowering was retired) and
produced a `slice<T>` COPY of the memory, so every write through it was discarded: `TestReadStdin`'s subtests
would all read back zeros (`have [0 0 0…] want [abc…]`). <!-- all 462 of them, when measured -->

Three rules bound the arm, and each is a real limit of the managed model rather than a convenience:
- **Same element type only.** `array<T>.AliasPointer` windows the pointer's own `T[]` backing; a
  `T[]` view over differently-typed storage does not exist in C#. `(*[2]byte)(unsafe.Pointer(&x.Port))`
  over a `uint16` keeps the address route — that is the raw-metal fork, unchanged.
- **The window is decided at RUNTIME.** Only a pointer that actually addresses managed array/slice
  storage has a backing to window; a heap box, a struct field or a native address falls back to the
  identical address route inside golib, so nothing that worked before changes shape. A field reached by
  field selections off a variable, with a numeric element, takes the field view instead
  ([A same-type array view of a struct field](#a-same-type-array-view-of-a-struct-field)).
- **`N` is CLAMPED to the storage that exists.** Go's `N` in this idiom is a promise, not a length —
  it is spelled `10000` / `1<<16` / `0xffff` over buffers a few elements long and the result is
  always immediately re-sliced to the real count. Honoring it literally would put the window's own
  bounds past its backing store, where a full-slice expression is an exception rather than a window.
  So `len(*p)` reports the addressable extent, not Go's `N`, in the huge-`N` case; an overrun is
  then a Go-style index panic instead of the silent corruption the same overrun is in Go. (Where `N`
  fits — the ordinary `(*[4]byte)(unsafe.Pointer(&s[i]))` — `len` is exactly Go's.) An element of an array
  that lies inside another array is the exception. Go's elements go on into the next inner array, whose storage
  is another one in go2cs, so `(*[6]byte)(unsafe.Pointer(&m[0][0]))` with `m` a `[2][3]byte` would read as 3
  elements. The converter passes how many arrays `m` holds, `array<byte>.AliasPointer(p, 6, outer: 2)`, and a view
  that passes the inner array refuses by name. An `N` larger than all of `m` is the promise above, and is clamped.

Explicit bounds over ANY window — `Alias`'s as well as `AliasPointer`'s — resolve through the window,
in `SliceExtensions.slice(this array<T>, …)` as in the Range indexer: slicing the RAW backing store,
ignoring `m_low`/`m_length`, would address the source's elements rather than the array's (`p[1:3]` of a
window over `buf[1:]` would yield `buf[1:3]`, not `buf[2:4]`). The explicit-bounds path is the one the
`[:n:n]` idiom takes.

Guarded by `ArrayPointerElementAlias` (write-through at element 0 and at an offset, the huge-`N`
`[:n:n]` copy shape, indexed write-through, read-back through the pointer, deref copy, `p[:]` and
`p[1:3]` aliasing with `len`/`cap`, element identity, a Go fixed-array source, and a re-sliced
view).

## A direct-ж method on a value field-chain boxes through the &-machinery
A direct-ж (box-receiver) method called on a field of a plain VALUE param — netip's
`ip.addr.halves()`, where Go auto-addresses `&ip.addr` — routes the receiver through the
&-machinery: `Ꮡ(ip).Ꮡaddr.halves()`. This boxes a COPY, which is faithful because
the enclosing Go value param is itself a copy: writes through the method could only ever reach
the local copy in Go too. (Pointer-rooted chains and indexed elements take their own
long-standing arms; this is the remaining value-rooted case.) Guarded by
`StructPointerPromotionWithInterface` (`rig`/`probeRig`).

## Field address of a collision-renamed heap-boxed local uses the raw box name
A heap box always keeps the RAW Go identifier (`ref var Δslice = ref heap<T>(out var <box>slice)`), so taking the address of a FIELD of a collision-renamed boxed local routes through `boxBaseName` -- the raw-name box, never the Δ-renamed alias (CS0103; reflect `SliceOf`'s `&slice.Type`). This matches the whole-value `&p` form and the renamed receiver/parameter boxes:
<!-- source: src/tests/Behavioral/CollisionRenamedLocalBox/main.cs.target:51, 54 -->
```csharp
    ref var p = ref heap<box>(new box(n: 0), out var Ꮡp);
…
    bump(Ꮡp.Ꮡn);
```

The local `p` collides with the type `p`, so its value alias is `Δp`, and `&p.n` goes through the RAW-name
box `Ꮡp`, never `ᏑΔp`. Guarded by `CollisionRenamedLocalBox` (`bump(&p.n)` on the renamed local `p`).
Its callees keep the pointer they are given, so neither is ref-lowered and the box stays; a callee that
only writes through its pointer is ref-lowered, and its caller passes `ref Δp.n` with no box at all.

## A capture-mode method on a shadow-renamed heap-boxed local uses the rendered box name
A capture-mode method — one that escapes its receiver's address, e.g. `cryptobyte.Builder.AddASN1`, which hands `&b` to a callback — called on a heap-boxed VALUE local routes through the receiver box: `var b Builder; b.AddASN1(…)` → `Ꮡb.AddASN1(…)`. Unlike a deref-aliased pointer *parameter* (whose box keeps the RAW name, `Ꮡp`), a heap-boxed value LOCAL keeps its box under the RENDERED name — an escaping local is `ref var b = ref heap(new T(), out var Ꮡb)`, so when the local is SHADOW-renamed its box takes the renamed name. crypto/x509 `marshalCertificate`'s inner `serialiseConstraints` closure declares `var b cryptobyte.Builder`, renamed `bΔ1` to dodge the enclosing method's own `var b` declared LATER (a C# lambda cannot re-declare an enclosing-scope local, CS0136); its box is `ᏑbΔ1`. Emitting the raw-name box `Ꮡb` there both mis-references the outer `b`'s box (declared later in the method → CS0841/CS0103) and, where a same-named outer box does resolve, calls the method on the wrong operand — go/types `conversions.go` called `x.convertibleTo` on the receiver box `Ꮡx` instead of the inner operand box `ᏑxΔ2`:
<!-- illustration: adapted, owed a real excerpt -->
```csharp
ref var bΔ1 = ref heap(new cryptobyte.Builder(), out var ᏑbΔ1);
…
ᏑbΔ1.AddASN1(cryptobyte_asn1.SEQUENCE, (ж<cryptobyte.Builder> bΔ2) => { … });   // was Ꮡb (CS0841)
```
The receiver-box render resolves the box base through `boxBaseName` with the lambda capture-remap DISABLED, so it yields: the shadow-rendered *declaring* name (`bΔ1`) for an escaping local; the raw name (`Ꮡp`) for a pointer parameter; and — critically — the *declaring* name for a variable CAPTURED by the closure, not its value-snapshot capture name. A heap-boxed local captured by a closure has its box captured directly (`Ꮡonce` in sync `OnceFunc`'s returned closure), so the capture-remapped `Ꮡonceʗ1` (a non-existent box) must not appear. Guarded by `ShadowedHeapBoxReceiver` (an inner closure's `var b` capture-mode method, shadow-renamed against an outer same-named `var b` declared later).

## Nested dereferences parenthesize before the outer `.Value`
A deref whose operand is ITSELF a deref renders with the prefix `~` form, on which a naked postfix `.Value` mis-binds (postfix beats unary: `~X.Value` is `~(X.Value)`). The outer deref wraps the inner one -- reflect `MapOf`'s `**(**mapType)(unsafe.Pointer(&imap))`:
<!-- source: src/tests/Behavioral/PointerCastSliceRange/PointerCastSliceRange.cs:31 -->
```csharp
var back = (~Ꮡip.Reinterpret<ж<array<nint>>, ж<array<int64>>>()).Value.Clone();
```
Guarded by `PointerCastSliceRange` (compile-shape).

## Function literals returning `unsafe.Pointer` state their return type
A literal with a single `unsafe.Pointer` result can mix return arms of DIFFERENT C# types (reflect `deepEqual`'s `ptrval`: `(uintptr)v.pointer()` on one arm, the raw `v.ptr` on the other), which defeats C# lambda return-type inference (CS8917). The emitted lambda states its return type explicitly; each arm then converts implicitly through the golib operators:
<!-- source: src/tests/Behavioral/PointerCastSliceRange/PointerCastSliceRange.cs:35 -->
```csharp
[GoFunc("main.func1")] @unsafe.Pointer pick(bool u) {
```
(`pick` is only ever called, so it emits as a C# local function, which states its return type by
construction; a literal in value position takes the lambda form `@unsafe.Pointer (bool u) => { … }`.)
Guarded by `PointerCastSliceRange` (compile-shape).

## Interface-returning literals with distinct arm types state their return type too
The same inference gap hits an interface result whose arms return DIFFERENT concrete types — net ipsock.go's `inetaddr := func(ip IPAddr) Addr` returns three pointer-adapter classes (`TCPAddrжΔAddr` / `UDPAddrжΔAddr` / `IPAddrжΔAddr`), which share only the interface (CS8917). When a single non-empty-interface result's return arms carry two or more distinct types, the lambda states the return type explicitly (`Addr (IPAddr ip) => …`); each arm then converts implicitly. A single-typed literal keeps the inferred form when its arm is a pointer adapter or the interface itself (a value arm is below). (Guarded by the `InterfaceCasting` extension `makeAnimal` — an adapter arm plus a value arm, runtime-verified.)

**And the opposite end of the same gap: arms that are ALL untyped `nil`.** `client := func(*TCPConn)
error { <-serverDone; return nil }` (net `net_test`) renders its only arm as `default`, which carries
no natural type at all — so where the rule above has too many candidate types, this has none, and it
is the same CS8917. The interface arm also states the return type when the literal is in
assignment position, has a return, and **every** single-result arm is untyped nil. Drift-free by
construction: an all-`default` arm set never had an inferable natural type, so every site the rule
touches is a site that did not compile. It is the single-result twin of the multi-result
`!hasFullyTypedArm` rule immediately below, and it stays out of argument/return position for the same
reason that one does — those literals are target-typed by their delegate, so nothing is inferred.
(Guarded by the `FuncLitStringConcatReturn` extension: an all-`nil` literal in both `:=` and `var`
form, plus a mixed-arm control that must KEEP inferring.)

**A single arm that hides the declared interface states the return type too.** C# infers a `var` lambda's delegate
from its one arm. A struct, a generic struct or a named non-struct type renders as a C# value type, so
`Func<Handler, canonical>` does not pass as `Func<Handler, Handler>`, and the local fails where it is passed on as the
declared func type (CS0029). A pointer arm renders as an adapter class, which delegate covariance does convert, but the
value stays a func type of its own (see
[a return arm with a type of its own](struct-types.md#a--bound-func-literal-states-its-declared-result-type-when-its-body-cannot-supply-it)).
On the right of `:=`, a literal whose arm type is not the declared interface states its declared result:

<!-- source: src/tests/Behavioral/FuncLitValueInterfaceResult/FuncLitValueInterfaceResult.cs.target:48-52, 73-77 -->
```csharp
public static Func<Handler, Handler> Struct(@string host) {
    var fn = [GoFunc("Struct.func1")] Handler (Handler h) => new canonical(h, host);

    return fn;
}
…
public static Func<Handler, Handler> Pointer(@string s) {
    var fn = [GoFunc("Pointer.func1")] Handler (Handler h) => new ptrOnlyжHandler(Ꮡ(new ptrOnly(s)));

    return fn;
}
```

A local that is only called is emitted as a C# local function, which states its result by construction, and Go's
`var fn = func…` form declares the func type on the local, so neither is affected. (Guarded by the
`FuncLitValueInterfaceResult` behavioral test: a struct, a generic struct and a named `int` returned through the
interface, a pointer, the interface control, an only-called local and the `var` form, output-compared against
`go run`; and by the converter test `TestFuncLitReturningAValueAsAnInterfaceStatesItsResult`.)
<!-- 2026-12-05, i9 (claude/i9-funclit-value-result): gorilla/handlers v1.5.2 CanonicalHost, `fn := func(h
     http.Handler) http.Handler { return canonical{h, domain, code} }; return fn`, failed CS0029 at canonical.cs(19)
     (C2's target atlas, class func-literal-result-covariance). The base converter's emission of the behavioral
     test fails CS0029 x3 (struct, generic struct, named int); the pointer and interface arms compiled. A scan of std
     with tests, by the same predicate, found two sites, both in testing/match_test.go, which the corpus does not
     convert. -->

## Multi-value literals with no fully-typed arm state their return type — named results included
The single-result inference gaps above generalize to any MULTI-result literal where EVERY return arm carries a typeless element — `return nil, nil, nil, nil, err` on the error arms and `return dnsNames, ips, emails, uriDomains, nil` on the success arm (crypto/x509 `parseNameConstraintsExtension`'s `getValues := func(subtrees) (dnsNames []string, ips []*net.IPNet, emails, uriDomains []string, err error)`). A C# tuple literal with any untyped element has no natural type, so no arm fixes the lambda's return type and delegate-type inference fails (CS8917). The lambda states its tuple return type explicitly, and each `nil` then takes its target element type:
<!-- illustration: not converter output -->
```csharp
(slice<@string> dnsNames, slice<ж<net.IPNet>> ips, slice<@string> emails, slice<@string> uriDomains, error err) getValues(cryptobyte.String subtrees) { … }
```
(`getValues` is only ever called, so the corpus site emits as a local function with the tuple as its
declared result; a literal in value position takes the lambda form `(…) (cryptobyte.String subtrees) => { … }`.)
NAMED results are included: the trigger — a multi-result literal with a return arm but NO fully-typed arm — is identical whether the results are named or not. A bare `return` (which returns the named results) never matches the result arity, so it neither marks has-return nor a false fully-typed arm; a named literal that DOES have a fully-typed explicit arm keeps inferred typing (no return-type prefix, no churn). Guarded by `NamedResultLambdaInfer` (a five-result named-result closure whose error arms return `nil,nil,err` and success arm `e,o,nil`).

## String-returning literals in assignment position state their return type
A literal with a single Go `string` result can mix return arms of DIFFERENT C# types even though every arm is a Go string: a bare string literal is a `"…"u8` `ReadOnlySpan<byte>`, a literal+variable concat binds golib's `operator +(@string, @string)` (so it is `@string` regardless of u8 suppression), and a call into a hand-written stub can return C# `string` (the baseline `fmt.Sprintf` does). `@string` and `string` convert implicitly in BOTH directions, so a lambda mixing those arms has no unique best common type and its delegate type is not inferable — CS8917 on `pick := func(v any) string {…}` whose `case string:` arm returns `"string:" + t` alongside `fmt.Sprintf` arms. In assignment position (`var pick = …`, where C# must infer the delegate type), the lambda states its return type explicitly and each arm then converts to `@string` in place:
<!-- source: src/tests/Behavioral/FuncLitStringConcatReturn/main.cs:8 -->
```csharp
[GoFunc("main.func1")] @string pick(any v) {
```
(The guard's `pick` is only ever called, so it emits as a local function with the declared result; a
value-used literal takes `var pick = @string (any v) => { … };`.)
Argument/return/composite-element literals are target-typed by their receiving delegate type (no inference to fail — and an explicit return type could only add an identity-match constraint against stub delegate types), so they keep the plain form; the Go `var` declaration form emits an explicit delegate type (`Func<@string, bool, @string> pad = …`) and is likewise immune. Gated to the basic string kind — a named string type would need its own conversions. Guarded by `FuncLitStringConcatReturn` (`:=` literals mixing concat, u8-literal, and stub-`Sprintf` arms — including a type-switch body and a right-side literal concat — plus the `var` form; runtime-verified).

The TUPLE-ELEMENT sibling: in a MULTI-result literal, a bare string literal element is worse than typeless — it is *wrongly* typed. Inside a tuple the literal emits as a bare C# `string` (u8 spans cannot be tuple elements), so an arm with no `nil` and no string variable — internal/fuzz `fuzzOnce`'s `return dur, coverageSnapshot, ""` (`func(entry CorpusEntry) (dur time.Duration, cov []byte, errMsg string)`) — counted as "fully typed" in the multi-result scan above and suppressed the explicit tuple return type, letting inference *succeed with the wrong element type*: the destructured `errMsg` was C# `string`, which has no `!=` against a `"…"u8` span (CS0019 rather than CS8917). A basic-string constant literal element whose declared result element is Go `string` also marks its arm not-fully-typed, so the same explicit-tuple emission fires:
<!-- illustration: not converter output -->
```csharp
(time.Duration dur, slice<byte> cov, @string errMsg) fuzzOnce(CorpusEntry entry) { … }
```
(`fuzzOnce` is only ever called, so it emits as a local function with that declared result;
the lambda form is `var fuzzOnce = (time.Duration dur, …) (CorpusEntry entry) => { … };`.)
and each `""` converts to `@string` in place via target typing. Same assignment-position gate; a literal whose string elements are all variables keeps inferred typing. <!-- Full-stdlib A/B footprint at landing: exactly internal/fuzz worker.cs plus two latent-identity repairs, internal/coverage/decodecounter sget and net ipsock.go addrErr, both re-proven green. --> Guarded by the `FuncLitStringConcatReturn` extensions `fuzzish` (named results, `!= ""` on every destructured element) and `sget` (unnamed `(string, error)`); the pre-fix converter fails them with exactly CS0019 ×4.

The NUMERIC sibling: an untyped numeric constant literal element against a differently-SIZED declared result element is wrongly typed the same way. The literal emits bare, so the arm infers the literal's natural C# type — an INT literal is C# `int`, a FLOAT literal C# `double` — where the Go result is e.g. `int64`: net/http ServeContent's `sizeFunc := func() (int64, error) { …; return 0, errSeeker }` had no `nil`/string-literal element on its error arms, counted "fully typed", and inferred `Func<(int, error errSeeker)>` — rejected at the `serveContent(…, sizeFunc, …)` call because delegate types are invariant (CS1662/CS0029/CS1503, and the leaked `errSeeker` element name rides the inferred tuple). Such an element also marks its arm not-fully-typed, so the same explicit-tuple emission fires:
<!-- illustration: not converter output -->
```csharp
var sizeFunc = (int64, error) () => { …; return (0, errSeeker); };
```
A declared element the literal's natural type already matches (`int32` for an INT literal, `float64` for a FLOAT literal) infers correctly and stays inferred, and Go `int` (C# `nint`) is deliberately exempt — `return 0, err` against `(int, error)` results is pervasive and correct (the element converts implicitly at every use site), so marking it would churn stdlib-wide for no observed defect, the same reasoning that keeps `lambdaConstReturnCastType` away from signed single results. A SUB-negated literal (`return -1, …`) is unwrapped and marked the same way. (<!-- Full-stdlib A/B footprint at landing: net/http fs.cs sizeFunc — the target — plus three latent same-shape repairs, internal/coverage/decodecounter rdu32 ×3 and net/http h2_bundle allocatePromisedID (both (uint32, error)) and internal/zstd fetchHuff ((uint16, error)). -->Guarded by the `FuncLitNumericTupleReturn` behavioral test — the sizeFunc shape and a float64 shape both PASSED to typed function parameters, the `-1` arm, and the int/float64-identical controls that must keep inferred typing; the pre-fix converter fails it with exactly the fs.cs trio CS1662/CS0029/CS1503 ×2.)

That Go-`int` exemption is **narrowed, not absolute**: it holds only while every numeric arm at the declared-`int` position is a literal. When such a position carries BOTH a bare-`0` arm (naturally C# `int`) AND a **non-literal** Go-`int` arm (`i + 1` → C# `nint`) — and the other tuple slots on the non-literal arms are typeless (`default`), leaving a single naturally-typed literal arm to drive inference — C# infers the delegate's first element as `int`, so the `nint` arm then fails to convert (CS0029/CS1662) and the assignment-inferred delegate is rejected at the invariant use site (CS0407). This is bufio `ExampleScanner_*`'s `onComma := func(…) (advance int, token []byte, err error) { …; return i+1, data[:i], nil; …; return 0, data, ErrFinalToken; }`. The multi-result scan therefore additionally records, per declared-`int` position, whether an int-LITERAL arm and a non-literal `nint`-expression arm both occur; when they do, the explicit `(nint, …)` return type is forced (`(nint advance, slice<byte> token, error err) (…) => …`) and each arm converts in place. The all-literal `return 0, err` shape has no non-literal arm, so it keeps its inferred emission untouched — the corpus is undisturbed (the behavioral corpus is byte-identical <!-- across all 451 projects at landing -->). (Guarded by the `FuncLitNumericTupleReturn` extension — the `mixedIntArms`/`onComma` shape assigned and passed to a typed parameter, alongside the unchanged all-literal `intControl`; the pre-fix converter fails it with CS0029/CS1662/CS1503.)

A fully typed arm can still infer the **wrong** tuple when one of its elements has a natural C# type other than the declared element's: an INT literal at a Go `int` position (the exemption above: C# `int`, not `nint`), an untyped literal or constant expression at a NAMED declared element (`return 3, err` against `(Kind, error)` emits `(3, err)`, naturally `(int, error)`), any numeric constant expression other than a lone literal (an untyped named constant emits as golib's `UntypedInt` or `UntypedFloat` — `const c = 5; return c, err` is naturally `(UntypedInt, error)`, and so is `-c` or `math.MaxInt8` — and an expression of literals emits as written, so `return 1 << 3, err` is naturally `(int, error)`; a call or conversion inside, or a typed named constant, makes it typed), or a value of a different Go type that Go assigns to a non-interface result (a `type Raw []byte` value returned as `[]byte`; a channel's direction does not count, C# does not carry it). Beside one EXACTLY typed arm this is harmless: C# picks the declared tuple as the arms' best common type and the narrower arms convert to it, which is the pervasive `return 0, err` / `return n, nil` shape. When **no** fully typed arm is exact, the lambda's inferred delegate carries the wrong tuple, and the declared result tuple is stated. The delegate type is only observable where the literal is used as a value (assigned, passed or stored): a literal bound to a name that is only ever called is a local function with an explicit result type and never reaches this arm, so the cure changes exactly the value uses. These were two module blockers: backoff's `f := func() (int, error) { if n > 0 { return 42, nil }; return 1, errors.New("e") }` handed to `Retry[T any](o Op[T])` (the nil arm has no natural type, the other infers `(int, error)`: CS0407 at `new Op<nint>(f)`), and go-sqlmock's `scan := func() ([]byte, error) { var raw Raw; return raw, fill(&raw) }` passed to a `func() ([]byte, error)` parameter (CS1503):

<!-- source: src/tests/Behavioral/FuncLitValueResultTyping/main.cs.target:97-102 -->
```csharp
    var scan = [GoFunc("sqlmockShape.func1")] (slice<byte>, error) () => {
        ref var raw = ref heap<Raw>(out var Ꮡraw);
        var evalᴛ1 = fill(ref (Ꮡraw).DerefOrNull());
        return (raw, evalᴛ1);
    };
    use(scan);
```
(<!-- Census at landing (base 235de739d3): zero such literals in std production on windows/amd64, linux/amd64, darwin/amd64, linux/arm64 and darwin/arm64, and one in the behavioral corpus, FuncLitNumericTupleReturn's intControl, a local function the arm never reaches. Std footprint 0 on all five targets. -->Guarded by the `FuncLitValueResultTyping` behavioral test: both module shapes, an all-literal `(int, error)` arm, the named-literal `Kind`/`Flag`/`Label` arms, seven untyped-constant arms, the literal expressions `1 << 3` and `2 * 3`, and a `(int, int)` pair whose `return x, 4` arm is not exact, each used through its value; the invoked-only, exact-arm, returned and channel-direction controls keep their emission, and the float expression `1.5 * 2` gains a stated tuple and keeps compiling. The pre-fix converter fails it with CS0407 and CS1503 ×15.)

A **func value** element marks its arm not-fully-typed too: a func literal, a method value (`timer.Stop`), a named function used as a value (`time.Now`) or an instantiated generic function used as a value (`id[int]`, emitted `id<nint>`) renders as a C# lambda or method group, and neither has a type of its own inside a tuple literal. A method expression (`(*T).Len`) does not count: it renders as a cast to its signature's delegate, which is typed. A literal whose every arm holds one, declared with `:=` and used as a value (so it is not emitted as a local function), has no arm to infer from (CS8917, then CS8130 at each deconstruction). x/time/rate's `(*Limiter).WaitN` has the shape, `newTimer := func(d time.Duration) (<-chan time.Time, func() bool, func()) { …; return timer.C, timer.Stop, func() {} }`, passed on to `lim.wait`:

<!-- source: src/tests/Behavioral/FuncLitTupleResultInfer/main.cs.target:33-39 -->
```csharp
var mk = [GoFunc("main.func1")] (/*<-*/channel<time.Time>, Func<bool>, Action) (time.Duration d) => {
    var chΔ1 = new channel<time.Time>(1);
    chΔ1.ᐸꟷ(time.Unix(0, (int64)d));
    var cʗ2 = cʗ1;
    return (chΔ1.AsRecvOnly(), cʗ1.Stop, [GoFunc("main.func1.1")] () => {
        cʗ2.n += 10;
    });
```

A literal with another, fully typed arm keeps inferred typing. <!-- 2026-11-27, P6: found by the M:N real-module scout (x/time v0.16.0 rate.cs:269, CS8917); rendersAsTypelessFuncValue in convFuncLit.go. -->Guarded by the `FuncLitTupleResultInfer` behavioral test (the method-value-plus-literal shape passed as a value, a `(func() int, int)` literal passed as a value, and an `id[int]` arm passed as a value).

## Numeric-returning literals with untyped-constant arms state their return type
The SINGLE-result numeric sibling of the string arm above <!-- history: added 2026-07-17, the Phase-4 blocker-map row B7b (strings ×3, bytes ×2) -->: a literal with a declared numeric result whose return arm references a **named untyped constant** — strings/bytes TestMap's `maxRune := func(rune) rune { return unicode.MaxRune }`. The const reference emits as a golib `Untyped*` wrapper reference (`Δunicode.MaxRune`, an `UntypedInt` static), and the wrapper's implicit conversions run in **both** directions with every numeric type. So in natural-inference position an all-const arm set infers the wrapper delegate — `var maxRune = (rune r) => Δunicode.MaxRune;` is `Func<rune, UntypedInt>`, rejected at the invariant-delegate `Map(maxRune, …)` call (CS1503) — and a mixed const/typed arm set (TestMap's `encode`, mixing `unicode.MaxRune`/`utf8.RuneSelf` with the `rune` parameter) has no unique best common type at all (CS8917). When any top-level return arm is a bare named untyped-const reference, the lambda states the declared return type explicitly and each arm converts in place:
<!-- source: src/tests/Behavioral/FuncLitUntypedConstReturn/main.cs:55 -->
```csharp
var maxFn = [GoFunc("main.func1")] rune (rune _) => maxRune;
```
Same gates as the string arm: assignment position only (argument/return/composite-element literals are target-typed — no inference to fail). A basic numeric result and a defined one are treated alike.

**Literal-only arm sets are NOT automatically safe.** <!-- history: corrected 2026-08-15 (the crypto/tls lane); this section used to end "literal-only arm sets stay inferred (no churn): an int literal is already C# `int`". --> They *are* concretely typed — but a BARE int literal is C# `int`, which is the declared type only when the Go result is `int32`. `crypto/tls` `TestCipherSuites`' comparator is the counterexample:
```go
isBetter := func(a, b uint16) int { …; return -1; …; return +1; …; return 0 }
…
if !slices.IsSortedFunc(prefOrder, isBetter) { … }
```
Every arm rendered as C# `int` against a Go `int` (C# `nint`) result, so the inferred delegate was `Func<ushort, ushort, int>`. Every *call* of the variable accepted it (`int` converts to `nint`); the delegate-VALUED use did not, delegate types being invariant — `CS1503: cannot convert from 'System.Func<ushort, ushort, int>' to 'System.Func<ushort, ushort, nint>'`, one of the package's four build errors. So a third arm joins: when **every** top-level single-result return arm is an untyped constant that is emitted with another C# type than the declared result's, the declared type is stated:
<!-- illustration: not converter output -->
```csharp
var isBetter = nint (uint16 a, uint16 b) => { …; return -1; …; return +1; …; return 0; };
```
**The gate is keyed to what the converter EMITS, not to the literal's Go-side natural type.** Two wider cuts were written and each measured to over-apply before this one:

| shape | emitted arm | C# infers | prefix? |
|:--|:--|:--|:--:|
| `func(…) int { return -1 }` | `-1` (bare) | `int` — wrong | **yes** |
| `func(bool) int64 { return 9 }` | `9` (bare) | `int` — wrong | **yes** |
| `func(bool) int32 { return 100 }` | `100` (bare) | `int32` — right | no |
| `func() float32 { return 0.5 }` | `0.5F` | `float` — right | no |
| `func() float64 { return 3 }` | `3D` | `double` — right | no |
| `func(int) time.Duration { return 0 }` | `0` (bare) | `int` — wrong | **yes** |
| `func(int) int { return 1 + 2 }` | `1 + 2` (bare) | `int` — wrong | **yes** |
| `func(int) uint8 { return 1 + 2 }` | `(uint8)(1 + 2)` | `byte` — right | no |
| `func(int) float32 { return 1 << 3 }` | `1 << 3` (bare) | `int` — wrong | **yes** |
| `func(int) float64 { return 3 / 2 }` | `3 / 2` (bare) | `int` — wrong | **yes** |
| `func(int) complex64 { return 2 }` | `2F` | `float` — wrong | **yes** |

A **defined** numeric result (the row of `time.Duration`) is stated for every arm set of untyped constants, whatever the width, because no literal has a defined type's own C# type: `backoff := func(int) time.Duration { …; return 0 }`, passed as a value, was a `Func<nint, int>` (CS1503). <!-- 2026-12-23, P5: grpc v1.83.2's internal/xds/clients/xdsclient/test, ads_stream_backoff_test.go, three sites; funcLitConstantArmsMisinfer in convFuncLit.go. -->

An untyped constant arm is judged by its emission (`constantArmIsBare`, convFuncLit.go). An **expression** of literals emits as written: at an integer result it has the literals' C# type, except at the 8 and 16-bit kinds, where it carries a cast; at a floating result a literal in it carries the width, unless the expression is a shift, or a quotient or remainder of whole numbers (Go divides `3 / 2` as integers whatever the result type, so its literals take no suffix), and a complement (`^7`); at a complex result it is folded to its two parts, and only a lone real literal is bare. An arm of another kind (a variable, a conversion, `2 * time.Second`) has the declared type. <!-- 2026-12-23, P5 (J36): measured over 17 arm sets at each of the 15 numeric kinds and a defined type over each: 510 func literals, %T of each equal to go run. The first cut read a lone literal only, so `func() int { return 1 + 2 }` printed int32 from %T of its result. -->

Beside an arm that has the declared type, a bare arm needs the statement only where C# cannot choose the declared type by itself. `int` converts to `nint`, `long` and the floating types, so a mixed `func(…) int` keeps the plain form. It does not convert to an unsigned or narrow type: at `uint32` there is no common type (CS8917), and at `uint16` C# takes `int`. At a defined type over `int32` or a floating or complex kind, the arm's type is the underlying one and the two convert both ways, so there is no common type either.

**A defined string or bool result.** An arm that is an untyped constant (`return on`, `return prefix + "x"`, `return "s"`) or an untyped bool (`return count > 2`) emits at C#'s own type or at `@string`, never at the defined one, and the two convert both ways. So the result is stated as soon as one arm is such a value (`funcLitReturnsUntypedAtDefinedType`): `var constant = [GoFunc("definedResults.func2")] flag () => {`. Where every arm was one, the literal was a `Func<bool>` with no message, and `%T`, a type switch and the type's methods were wrong; beside a typed arm it did not build (CS8917). Typed arms alone keep the inferred form. Guarded by `FuncLitUntypedConstReturn` (`defined.go`, output compared with Go) and `TestFuncLitStatesADefinedStringOrBoolResult`. <!-- 2026-12-24, C4 (claude/c4-day-literal-result): random func literals, 4,429 lines beside go1.26.12, 32 of the functions wrong or not built at 4fa527aad2, and the same ones with 1.26.11.1. The library has no func literal with a defined string or bool result. -->

Three further things bound the rule. A bare `return` against named results emits the declared-typed names and counts as a typed arm. A literal bound to a name that is only ever CALLED never reaches this code at all: `localFunctionDefine` has already emitted it as a C# local function carrying an explicit result type, so the arm can only fire where the delegate type is genuinely observable. And literal SIGNS and parentheses are looked through: Go writes an explicitly-positive literal precisely where it pairs with a negative one, which is the comparator shape this arm exists for. (The table rows sit side by side in the `FuncLitUntypedConstReturn` behavioral test, so the split stays pinned to the emission rather than to this table.)

A constant operator **expression** arm containing a named untyped constant counts the same as the bare reference (bytes TestMap's `invalidRune := func(r rune) rune { return utf8.MaxRune + 1 }`): the operator result keeps the wrapper type, so the inferred delegate would be `Func<int, UntypedInt>` against Map's `Func<int, int>` parameter (CS1503). The arm test (`returnArmKeepsUntypedWrapper`) walks paren/unary/binary trees for an untyped-named-const leaf, **except** when a constant fold (`overflowingConstLiteral` / `floatContextConstLiteral`) rewrites the whole arm to a plain literal — that emission is concretely typed and needs no prefix. All other gates unchanged. (Guarded by the `FuncLitUntypedConstReturn` behavioral test — the single-arm CS1503 shape, the mixed-arm CS8917 shape, an `int64` result with a beyond-int32 const arm, the const-expression arm (`return maxRune + 1`), plus literal-only and argument-position controls that must keep the plain form; output-compared vs Go.)

## A literal in GENERIC-RESULT inference position states its return type
The arms above all describe **natural-inference** position — a literal assigned to a `var`, where no
delegate target exists. A literal passed as an ARGUMENT is normally target-typed by its parameter and
needs no prefix, and the earlier rules say exactly that. There is one argument shape where that is
false: the callee is **generic** and the parameter's declared signature returns a **type parameter**
— `sync.OnceValue[T any](f func() T)`, `sync.OnceValues[T1, T2 any](f func() (T1, T2))`. There the
parameter type is not yet a concrete delegate; C# must infer the type argument **from the lambda's
own return expressions**, so the Go result type go/types already resolved is ignored. Two shapes then
break (both live in sync's `oncefunc_test.go`):

- **No arm yields a C# type at all** — a body terminated by `panic` (`func() int { calls++; panic("x") }`
  emits a statement lambda whose only exit is a `throw`), or one whose sole arm is an untyped `nil`
  (`return default`). Inference has nothing to work from: CS0411 ×4.
- **An arm's NATURAL C# type differs from the declared Go result** — `func() int { return 42 }` is
  naturally `Func<int>`, where Go's `int` is `nint`: the wrong delegate is inferred and the
  declaration it initializes rejects it (CS0029).

A func literal in that position states its declared result type, which fixes the type argument to
exactly Go's for every arm shape (so, unlike the natural-inference arms, no arm inspection is needed):

```go
var onceValue = sync.OnceValue(func() int { return 42 })
f := sync.OnceValue(func() int { calls++; panic("x") })
g := sync.OnceValues(func() (any, any) { buf[0] = 1; return nil, nil })
```
<!-- illustration: not converter output -->
```csharp
internal static Func<nint> onceValue = Δsync.OnceValue(nint () => 42);
var f = Δsync.OnceValue(nint () => { Ꮡcalls.Value++; throw panic("x"); });
var g = Δsync.OnceValues((any, any) () => { bufʗ3[0] = 1; return (default, default); });
```

The gate is the **result** position specifically. A type parameter appearing only in the func-typed
parameter's own PARAMETER list — the `slices.SortFunc(x, func(a, b E) int)` shape — is inferred from
the lambda's already-typed parameters and stays unprefixed; marking those would churn every such call
site in the corpus for no defect. <!-- Full-stdlib footprint at landing: two files, both package-level
sync.OnceValue initializers (internal/sysinfo's CPUName, internal/syscall/windows's
SupportUnixSocket/SupportTCPInitialRTONoSYNRetransmissions). --> (Guarded by
`GenericResultLambdaInfer` — the `nint`/`any`/panic-terminated/two-result shapes, a concrete
multi-result instantiation, and the parameter-position negative control, output-compared vs Go.)

## A returned FUNC LITERAL is typeless in C#

Every arm above asks the same question — *does this return expression carry a natural C# type?* — and
each was written against the Go-side shapes seen so far: an untyped `nil`, a bare constant, an untyped
const wrapper. A Go **function literal** is a fourth shape, and it is typeless for a reason none of
those tests notice: it is fully typed in Go, and it renders as a bare C# lambda, which has no natural
type at all.

A function's own returns need no help — a declared C# result type target-types them, so a method whose
body sits in a frame simply returns the literal (`context`'s `afterFuncContext.AfterFunc`, which
returns a `Func<bool>` literal from a defer-holding body). The one site that does need help is **a
literal returned from inside another literal.** `lambdaConstReturnCastType` already casts a bare
integer literal returned inside a lambda for exactly this reason (CS8917). Its sibling
`lambdaFuncLitReturnCastType` names the declared result type of a returned func literal, under the same
gates — inside a lambda conversion only (a named function's returned literal is target-typed by its
declared C# return type), and only when the declared result is a NAMED func type, whose emitted
delegate name is what a cast needs:

```go
mergeCancel := func(ctx, cancelCtx Context) (Context, CancelFunc) {
    …
    return ctx, func() { stop(); cancel(Canceled) }
}
```
<!-- source: src/core/context/example_test.cs:289-301 -->
```csharp
[GoFunc("ExampleAfterFunc_merge.func1")] (context.Context, context.CancelFunc) mergeCancel(context.Context ctx, context.Context cancelCtx) {
    …
    return (ctx, (context.CancelFunc)([GoFunc("ExampleAfterFunc_merge.func1.2")] () => {
        stopʗ1();
        cancelʗ2(context.Canceled);
    }));
}
```

(`mergeCancel` is itself only ever called, so it takes the local-function emission above — still a
lambda conversion, which is what the gate tests.) Without the cast the tuple has no natural type, so
neither does the enclosing conversion — CS8917 on the declaration and CS8130 at every deconstruction
of its result. Naming the type is also the more faithful rendering: Go's declared result there *is*
`CancelFunc`, a defined func type, which is its own delegate. An UNNAMED `func() bool` result would need the synthesized
`Func<…>`/`Action` spelling and has no corpus site today, so it is deliberately left.

## Publicization decides WHAT a type's modifier is; the test-bridge arm only decides WHERE

`visitTypeSpec` writes a converted type declaration's access modifier from one of two sources, and they
answer different questions. `packagePublicizedTypes` answers *what* the modifier must be — an
unexported type reached by an exported field, var, or callable signature has to be `public` or C#
rejects the referrer (CS0050/CS0051/CS0052). `testInlineTypeAccess` answers *where* it is written: a
white-box bridge type carries its modifier inline rather than through `package_info.cs`'s
`<TypeAccessibility>` section, because its metadata anchor can be a different test class.

Asking the inline arm FIRST would make it answer both — from the name alone — so a publicized bridge type
would stay `internal`. `context`'s internal test file declares `type testingT interface{…}` and the
exported `func XTestParentFinishesChild(t testingT)` that `x_test.go` calls; the publicization pre-pass
records `testingT` (it runs over the test-augmented package, so the exported `*types.Func` arm fires),
but the emission ignored it: `internal partial interface testingT` under a `public` method, CS0051 ×4.
So publicization outranks, and the inline arm supplies the DEFAULT:

<!-- illustration: not converter output -->
```csharp
public partial interface testingT {   // was: internal
```

This is why `signatureReferencesUnexportedProductionType` (which downgrades an exported *test-file*
function whose signature names an unexported PRODUCTION type) is correctly restricted to production
types: a test-declared type is handled by publicization.

## A white-box PRODUCTION↔PRODUCTION pointer pair is already implemented — do not record it again

Under the `whitebox-reference` test model the internal bridge is the SAME Go package as production, so
a `*prodT → prodIface` cast inside an internal `_test.go` reads as local and records its own
`[assembly: GoImplement<T, Iface>(Pointer = true)]`. Production, though, is a **referenced assembly**
that already generated that adapter from its own record — and `InternalsVisibleTo <assembly>.tests`
makes even an unexported adapter class reachable. The duplicate record makes go2cs-gen emit a SECOND
adapter under a test anchor, and that copy resolves its forwarding members in the TEST class's scope:
`context`'s `contains(pc.children, cc)` converts `*cancelCtx`/`*timerCtx` to `canceler` for a map key,
and the duplicate bound `Done` to the unrelated `afterFuncContext.Done` extension (CS1929) while
emitting `cancel` with an **empty body** — a silently degraded override, not merely a build error.

The converter suppresses only the RECORD, which is what makes the rule small: `resolveAdapterNameMarkers` resolves
a pair that reached no record to the unqualified name it would have had, and that name is production's
own adapter, so the cast site repoints with no other change.

<!-- illustration: not converter output -->
```csharp
!contains((~pc).children, new global::go.context_package.cancelCtxжcanceler(cc))   // production's, not a copy
```

It is gated on production ACTUALLY carrying the pair — its `package_info.cs` is loaded by
`convertTestVariant` into `importedPointerImplements` — never assumed: a pair only the test converts
still needs its local record. Reaching that set relies on `canonicalImplementRecordIfaceName`, which keys an interface
name from its `<pkg>_package` segment onward, so a leading `global::go.` (which names no package and
never appears in a parsed record) and an intermediate namespace (`net.http_package.ΔHandler` against the
record's `http_package.ΔHandler`) both reduce to the record's spelling. This is the POINTER twin of
the value arm's `whiteboxProductionTarget` carve-out — note the pointer target arrives as a
`*types.Pointer`, so the shared `whiteboxProductionTarget` flag (computed from the unwrapped VALUE
form) is structurally false there and the check must unwrap and ask directly.

**A pair only the white-box test converts forwards as a FRIEND.** When production never makes the
conversion itself, the test's record stands and go2cs-gen generates the adapter into the TEST assembly,
over a production struct it knows only from metadata. go-sql-driver/mysql's driver_test.go is the
shape: `_ driver.Pinger = &mysqlConn{}`, which database/sql only ever type-asserts. Every method of an
unexported Go type is C# `internal`, and the adapter's foreign-struct scan admitted only PUBLIC
extensions (the rule that keeps a consumer with no grant off an internal twin it cannot see), so each
member fell to `m_box.Value.Ping(ctx)`. That binds a `this ref T` method (the ref-returning `Value`) but
not a direct-ж one (`Ping(this ж<mysqlConn> …)`, the escaping-receiver form): CS1929 at every member.
The scan now also admits an internal extension where the declaring assembly grants this one access
(`ForeignExtensionBinds`; the test model's `InternalsVisibleTo`), so the adapter forwards `m_box.Ping(ctx)`.
A consumer with no grant reads exactly the public forms it always did. The same arm's scans of the
foreign struct's own embeds (`GetForeignBoxReceiverMethodNames`, `GetForeignValueReceiverMethods`) ask the
same predicate. A LOCAL test struct embedding a production type does not: its internal method already
binds through the promoted forwarder TypeGenerator writes on the test struct (`m_box.n()`).
<!-- 2026-12-05: found by H running mysql's own tests through -tests (CS1929 x6). A std census of white-box
test conversions (*T -> non-empty interface, T and a needed pointer method production-declared and internal, the
pair never converted by production) left image/gif, internal/fuzz and net, all ref-form. Guarded by GenTests
WhiteboxFriendBoxForwardTests (a friend binds the box and compiles; a non-friend keeps m_box.Value) and the
ConvertedTestHarness -tests fixture (friend.go / friend_test.go: red CS1929 at the base generator, validated at
the fix). -->

## A GoImplement record is gated on the method set actually satisfying the interface
Every `[assembly: GoImplement<T, Iface>]` record makes the `ImplementGenerator` emit implementation glue whose members forward to T's like-named methods — so a record whose Go method set does NOT satisfy the interface generates a forwarder to a method that does not exist. The corpus case: net/http's `err = http2GoAwayError{LastStreamID: …, ErrCode: cc.goAway.ErrCode, …}` — the keyed composite's sparse-array `ident` context leaks the `error`-typed LHS onto each FIELD value, and the `ErrCode` field's value recorded `GoImplement<http2ErrCode, error>` even though `http2ErrCode` has only `String()`/`stringToken()` (its generated `Error() => this.Error()` was CS1929). `convertToInterfaceType` folds a `types.Implements` check over the recorded form's method set (T for a value record, `*T` for a `ж<T>` record) into `recordableBase`, which gates both the record and the matching adapter-wrapping emissions. A conversion the Go checker admitted always passes the check, so the gate can only drop pairs a caller composed from mismatched types; a type-param-carrying target skips the check (`types.Implements` is undefined for uninstantiated generics, and the open-generic conversion emission must stay). <!-- The full-stdlib A/B for this change was exactly one removed line — the false http2ErrCode record. --> (Guarded by the NEGATIVE `KeyedLiteralIfaceAssign` behavioral test: a keyed literal assigned to an `error` variable whose field-value type has `String()` but no `Error()` — a reintroduced record fails the compile phase.)

## Promoted methods through a FOREIGN pointer embed forward via the embedded box
A struct embedding a FOREIGN pointer (`net/http`'s `http2timeTimer struct { *time.Timer }`, `net/http/internal`'s `FlushAfterChunkWriter struct { *bufio.Writer }`, `bufio.ReadWriter { *Reader; *Writer }`) promotes the embed's pointer-receiver methods, but those land as ж-extensions visible to the consuming assembly only through METADATA — direct-ж primaries (`Reset(this ж<Timer> …)`) and the public `RecvGenerator` twins of `this ref` methods (`Write(this ж<Writer> …)`). The `ImplementGenerator`'s syntax-tree hop scan sees none of them, so without more the value-form partial would deref to the value (`this.Timer.Value.Reset(d)` — CS1929, the extension receiver strands) and the FOREIGN-struct pointer adapter would fall back to the struct itself (`m_box.Value.Write(p)` — CS1061, `ReadWriter` declares nothing). So both arms probe the embed's type SYMBOL: the single-hop paths union the foreign element's metadata box methods into the hop's box-method set (`this.Timer.Reset(d)`; `m_box.Value.Writer` in the local pointer arm), and the foreign-struct pointer arm routes each member still on the plain fallback through the UNIQUE pointer embed whose metadata box methods declare it (`m_box.Value.Writer.Write(p)`; Go's depth-one promotion ambiguity rules make the unique-embed requirement faithful). An embed package class outside extension-lookup reach (not the emitting namespace, the shared root `go`, or an enclosing segment) forwards through its package-class static with the box as the receiver argument, mirroring the foreign-extension arm. (Guarded by the `ForeignPtrEmbedIfaceLib`/`ForeignPtrEmbedIfaceUser` pair — a local struct embedding a foreign pointer adapted by value AND by pointer, plus a foreign two-pointer-embed struct adapted by pointer, output-compared vs Go.)

## Promoted methods through embedded INTERFACE fields route per-member to the declaring field
A struct whose embeds are INTERFACE fields (httputil's `dumpConn struct { io.Writer; io.Reader }` adapted to `net.Conn`) satisfies interface members through the fields' method sets. Gated to a SINGLE field, the pointer adapter's embedded-interface-field arm would give a multi-field struct no forwarding at all (`m_box.Read(…)` — CS1061), so the arm resolves per member: each still-unbound interface member forwards through the UNIQUE embedded field whose interface declares it (`m_box.Value.Reader.Read(p)` / `m_box.Value.Writer.Write(p)`); a member declared by several fields is left unbound (Go's promotion ambiguity rules reject it unless the struct overrides, and a struct override is already resolved earlier). The single-field behavior is unchanged (zip's `nopCloser`, slogtest's Δ-renamed `Handler` field). (Guarded by the `IfaceFieldEmbedAdapter` behavioral test — a two-interface-field struct adapted by pointer to a third interface needing members from both fields plus one declared on the struct, output-compared vs Go.) The field has the name of its interface, so one that is a C# keyword is written with its `@` (`m_box.Value.@this.Pull()`), here, in the value adapter and where a whole interface is promoted; the name read from the symbol has none, and without it the generated file does not parse (CS0501, CS1520). (Guarded by the same test's `keywordnames.go`.)

## A value implementation beside a single value embed routes interface-field members to the field
A struct with one value embed and an embedded INTERFACE field, converted BY VALUE to an interface that
needs members from both (ugorji/go/codec's `bytesExtWrapper struct { interfaceExtFailer; BytesExt }`,
reached through gin), satisfies each member from the embed that declares it: Go promotes `WriteExt`
from the `BytesExt` field and `ConvertExt` from `interfaceExtFailer`, both at depth one. The value form's
`ImplementGenerator` partial forwards an unbound member through the single value embed
(`this.AddrPort.String()`, see the single-hop arm above), and it sent EVERY member that way, including the
interface field's (`this.interfaceExtFailer.WriteExt(v)`, CS1929 x4 in the codec). It now looks each member
up in the struct's embedded interface fields first and forwards one that exactly one field declares through
that field (`this.Writer.Write()`); the rest keep the value embed's forward, as a package-class static call
when the embed is foreign. A member the value embed and an interface field both declare at depth one is not
in Go's method set, so it never reaches the generator, and the struct's own method still wins over both.
The pointer adapter already routed per member (`m_box.Value.BytesExt.WriteExt(v)`, the section above).
(Guarded by the `ValueAndInterfaceEmbedUnion` behavioral test: two wrappers, each a value failer beside an
interface field, called through a union interface on the value and the pointer arm and after a store
through the pointer, output-compared vs Go; and by `ValueEmbedBesideInterfaceFieldTests` in GenTests,
which covers a local and a foreign value embed and a struct that declares the member itself.)

## A pointer parameter used only through its box gets no deref VALUE alias
Every named pointer parameter is emitted as its box `ж<T> Ꮡp` with an entry-time value alias
`ref var p = ref Ꮡp.DerefOrNull()` (so a value use `p.field` reads through `p`). But a parameter that the body
touches **only** through its box — `unsafe.Pointer(p)` → `@unsafe.Pointer.FromPinnedBox(Ꮡp)`, `p == nil` →
`Ꮡp == nil`, or passing `p` on as a `*T` argument → `Ꮡp` — never references that value alias, so the
alias is a dead local, and a dead local that dereferences the box at entry (the strict
`ref var p = ref Ꮡp.Value` this rule was written against) NREs on a nil argument even though Go never
touches the pointee: on Windows, `syscall.writeFile(…, overlapped *Overlapped)`, called with a nil
`overlapped` and using it only as `unsafe.Pointer(overlapped)`, would fault at entry — the failure of any
converted `fmt.Println` whose stdout is a pipe (`syscall.Write` → `writeFile`). So the converter skips the
alias for a **named** param whose value alias is unreferenced, as it does for an **unnamed/blank** pointer
param (never referenced). After the body is converted, `bodyReferencesIdentAsValue` scans the emitted body text for
the value-alias name as a **standalone identifier** — the address marker `Ꮡ` is a Unicode *letter*, so
the box form `Ꮡp` is excluded by the preceding-letter boundary, while a genuine value use always emits
the bare name and matches. The scan only ever ADDS spurious matches (a field selector `x.p`, a string, a
comment), which keep the alias, so a live alias is never dropped (no CS0103) — it removes strictly unused
locals. Because a param with no alias leaves `implicitPointers` empty (which otherwise triggers the
signature rebuild that renames pointer params to the box `Ꮡ<name>` the body references), a
`skippedDeadPointerAlias` flag forces that rebuild. Full-stdlib/behavioral blast radius is broad
(many functions forward a pointer param onward as a pointer), all pure alias removals. <!-- 72 behavioral files at
landing -->
This shares its root with the receiver case below (an eager deref alias NREs on a nil pointer); the
converse **live**-alias nil case — invoking a pointer method/function that *does* dereference a nil
receiver/param — is the nil-deferring `DerefOrNull()` entry alias's (see
[A pointer PARAMETER is nil-deferring for exactly the reason a receiver is](#a-pointer-parameter-is-nil-deferring-for-exactly-the-reason-a-receiver-is) below). (Guarded by the
`DeadPointerParamAlias` behavioral test — a pointer param used only in `p == nil`, one forwarded as a
pointer, and one dereferenced (alias kept), each called with nil and non-nil, output-compared vs Go; the
nil calls NRE'd before the fix.) With no alias the parameter then keeps its Go name: see
[A pointer parameter with no deref alias keeps its Go name](#a-pointer-parameter-with-no-deref-alias-keeps-its-go-name).

⚠ **Keeping a dead alias is not free, so the scan excludes the one spurious match that is systematic: a
C# NAMED-ARGUMENT LABEL** (`isNamedArgumentLabel`). The converter renders a Go composite literal's field
keys as named arguments to the fieldwise constructor go2cs-gen generates, and Go's own idiom is to name
the field after the value it is initialized from — so a pointer parameter whose name matches one of the
literal's FIELDS matched the whole-word scan on the label alone. internal/concurrent's
`newIndirectNode(parent *indirect) { return &indirect{node: …, parent: parent} }` never dereferences
`parent` (the C# passes the box, `parent: Ꮡparent`), yet `parent:` kept the alias alive;
`ref var parent = ref Ꮡparent.Value` then deref'd the box at ENTRY, and the ROOT node — created as
`newIndirectNode(nil)`, a legitimately nil parent — threw inside `NewHashTrieMap`, taking down `unique`'s
package initializer, `net/netip`'s, and every dependent (found through encoding/gob's `TestNetIP`). A
label is the identifier immediately followed by ONE `:` — never `::` — whose preceding non-space
character opens or continues an argument list; every other colon form the converter emits is excluded by
that (a `case X:` arm and a goto label are preceded by a keyword or a statement boundary, an interpolated
format specifier `{x:F2}` by a brace, and a conditional's `cond ? a : b` spaces its colon). A parameter
genuinely used elsewhere still matches there, so this discards the label occurrence and never the scan.
Whole-stdlib A/B (two seeded reconverts on the two binaries): every diff hunk the removal of one dead
`ref var` line and nothing else, and the reconverted corpus built with **0 errors** — the removed
aliases are all genuinely unreferenced. <!-- 302 packages; 39 files; the corpus built 304/304 --> (Guarded by the same
`NilPointerParamUnsafePointer` behavioral test, extended with the composite-literal shape and a
dereferencing positive control whose alias must survive; the exclusion's own boundaries — `::`, a
`case X:` arm, a spaced conditional colon, an interpolated format specifier, and a label that does not
mask a real use elsewhere — are pinned by the `TestBodyReferencesIdentAsValueIgnoresNamedArgumentLabels`
converter unit test, since a behavioral program cannot put most of them in that position.)

## A pointer parameter with no deref alias keeps its Go name
The box name `Ꮡp` tells a pointer parameter's box from its value alias `p`. A parameter with no alias (the
rule above) has nothing to tell apart, so it keeps its Go name, and only a parameter whose alias exists is
spelled `Ꮡp`. A test's `t.Errorf(…)` stays `t.Errorf(…)`:

```go
func isNil(c *counter) bool { return c == nil }
```

converts to `internal static bool isNil(ж<counter> c) { return c == nil; }`, where a function that also reads
through the pointer keeps both names: `ж<counter> Ꮡc` and `ref var c = ref Ꮡc.DerefOrNull();`.

The decision is the alias scan's, made after the body is converted. Once the function's text is complete,
`renameUnaliasedPointerParams` renames the box token in that text alone: the signature, the preamble, the
body and the frame. So every site that spelled the parameter takes the name, including the entry path a
defer→finally lowering re-roots on, a closure's capture and a call argument. The rename is by whole token: a
field accessor `T.Ꮡp` follows a `.`, and a longer identifier (`Ꮡpʗ1`, `ᏑpΔ1`) is another token. The name is
the analyzed one, so a collision rename stands (`randΔ1` for a parameter named like an imported package).
Receivers keep `Ꮡ` (`this ж<T> Ꮡr`). So does a bodyless declaration (assembly, cgo or a linkname pull), whose
implementing part is a hand-owned file that spells the box name. Func literals already name their pointer
parameters plainly (`ж<T> pΔ1`, read as `(~pΔ1).f`). (Guarded by the `PointerParamNames` behavioral test: a
parameter compared with nil, one passed on with a pointer method called on it, one with its alias, a nested
scope that reuses the name, a closure capturing it, a method of an imported pointer type (`b.WriteString`,
the `t.Errorf` shape), a deferred pointer method, and one function with an aliased and an unaliased
parameter, output-compared vs Go.)

## A pointer RECEIVER compared to `nil` compares its box, not its deref'd value
A method with a pointer receiver — `func (f *File) checkValid() error { if f == nil { … } }` — is emitted
as `checkValid(this ж<File> Ꮡf, …)` with the body alias `ref var f = ref Ꮡf.DerefOrNull()`. Go's `f == nil` is a
**pointer** comparison (nil-pointer check — and Go legitimately calls methods on nil-pointer receivers), so
it must compare the box `Ꮡf == nil`, not the deref'd struct value `f`. Emitted in value form, `f == nil`
binds the generated `File.operator==(File, NilType)` — which compares against `default(File)` and, for a
**promoted-embed** struct (`File` embeds `*file`), dereferences that zero value's null embed box → a
`NullReferenceException` (the first crash of a converted `fmt.Println`, via `os.Stdout.Write` →
`checkValid`); even for a plain struct it is the wrong answer (`&box{}`, a non-nil pointer to a zero struct,
compares *equal* to `default(box)` → `true` where Go gives `false`). The converter forces the box
form for a deref'd pointer **parameter** (`isDerefdPointerParamIdent`, driving the `==`/`!=` operand
context in `convBinaryExpr`); the receiver is deliberately not a "parameter" in that model
(`paramNames` excludes the receiver), so it needs its own recognizer, `isDerefdPointerReceiverIdent`
(object-identity match via `isPointerReceiver`/`identResolvesToReceiver`, so a local shadowing the receiver
name keeps its own render). It is scoped to the comparison operands only — unlike a pointer parameter the
receiver is **not** folded into `nilSafePtrParamNames`, so its deref-alias form is unchanged (only the
receiver's `==`/`!=` operand switches to the box); `convIdent` renders `Ꮡf` for the receiver through its
existing direct-ж-receiver arm. Like a deref'd pointer parameter, the box form applies to **every**
`==`/`!=` comparison, not just against nil: a pointer receiver can only be `==`-compared to another
pointer or to nil, so the box is always the correct (pointer-identity) operand — `func (b *Reader)
Reset(r io.Reader) { if b == r … }` (bufio) becomes `AreEqual(Ꮡb, r)`, comparing the pointer to the
interface's held pointer, where `AreEqual(b, r)` would compare a *struct value* to the interface
(never equal — a recursion-guard bug). The full-stdlib A/B is small and
mechanical — every changed line adds only the box to a receiver operand (mostly nil-checks, a few
pointer-identity). <!-- 161 receiver operands across 77 files (155 nil-checks, 6 pointer-identity) -->
(Guarded by the `PointerReceiverNilCompare`
behavioral test — a plain-struct `*box` where `&box{}` must compare `!= nil`, `== nil`/`!= nil` receiver
methods, and a promoted-embed `*embedder` whose pre-fix value comparison NRE'd, output-compared vs Go; and
by the re-baselined `RingPointerMethods` whose `r != nil` receiver walk renders `Ꮡr != nil`.)

## A pointer RECEIVER's deref alias is nil-DEFERRING — the panic moves to the body, it does not vanish
Go legitimately **calls** methods through a nil pointer: the method RUNS, and the nil-pointer panic
happens only where the body actually dereferences the pointee. An entry alias that dereferences —
`ref var b = ref Ꮡb.Value;` — would panic every nil-tolerant method before it begins, whichever way
its guard is spelled:

| Guard shape | Go | eager entry alias |
|:--|:--|:--|
| INLINE — `func (b *Buffer) String() string { if b == nil { return "<nil>" } … }` (bytes `TestNil`) | returns `"<nil>"` | entry panic |
| DELEGATED — `func (f *File) Chdir() error { if err := f.checkValid("chdir"); … }`, where `checkValid` is what asks `f == nil` (os `TestNilFileMethods`, all fifteen `*File` methods) | returns `ErrInvalid` | entry panic |
| NONE, but a side effect first — `fmt.Println(…)` then `f.name` | prints, THEN panics | entry panic, nothing printed |

The nil-SAFE `DerefOrNil()` is the wrong instrument for the other two rows: it hands back a shared
throwaway `default(T)` slot, so an unguarded deref reads a **silent zero where Go panics** — acceptable
only where the converted guard provably excludes the read (the nil-terminated pointer walk it exists
for), never as a corpus-wide default. <!-- history: the first row was closed in 2026-07 by folding a
nil-COMPARED receiver into nilSafePtrParamNames so its alias took DerefOrNil(); widening that to every
receiver was measured and reverted. -->

The instrument that works is a **nil-DEFERRING** accessor, `DerefOrNull()`, which binds
`Unsafe.NullRef<T>()` for a nil box. A null ref is legal to HOLD and to pass on as `ref T`; it faults
on USE. So the panic is not discarded and not moved earlier — it lands exactly where Go's does:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
public static (nint n, error err) Read(this ж<File> Ꮡf, slice<byte> b) {
    nint n = default;
    ref var f = ref Ꮡf.DerefOrNull();          // binds; never throws

    {
        var errΔ1 = Ꮡf.checkValid(readˢ); if (errΔ1 != nil) {   // through the BOX — Go's guard, reached
            return (0, errΔ1);
        }
    }
    (n, var e) = Ꮡf.read(b);
    return (n, f.wrapErr(readˢ, e));           // the first real deref — panics here, as Go does
}
```

The first field read, field write, or whole-struct copy through that ref raises
`NullReferenceException`, which `RuntimeErrorPanic.TryAsPanic` already maps to Go's own
`runtime error: invalid memory address or nil pointer dereference` — recoverable and printed
verbatim. A field far past the null page still faults as a clean `NullReferenceException`, because the JIT
emits an explicit check rather than relying on the guard page<!-- Measured with a synthetic struct whose field sits 200 KB past the null page, against the 64 KB guard page; platform not recorded. -->, and a converted Go struct cannot reach even that offset — Go's inline `[N]T` becomes
a golib `array<T>`, an 8-byte managed reference — so there is no null-page cliff to fall off.

**Where it is emitted.** The entry alias exists in **two** places and both take the accessor, or the
fix is half-done:
- the converter's own preamble for a direct-ж receiver (`visitFuncDecl`, unconditionally for
  `i == 0 && Recv != nil && directBoxReceiver`; plus a repointed receiver's re-alias in
  `visitAssignStmt`, so the two halves of one alias cannot disagree);
- **go2cs-gen's `ReceiverMethodTemplate`**, the bridge that reaches a `ref T`-receiver method through a
  box. Left eager, that bridge panicked one call frame *earlier* than Go — the `ValAnnounce` arm of the
  guard below caught exactly this and was the reason the generator half was found at all.

Because the accessor is unconditional there is no predicate to get wrong. <!-- history: it subsumed
isComparedDirectBoxReceiverIdent, the 2026-07 receiver-specific arm of collectNilSafePtrParams, which was
deleted. --> A non-nil receiver is unaffected: `DerefOrNull()` routes it to `ValueSlot`, the identical real
slot — the same slot a reference-pointee receiver would otherwise take through `.ValueSlot`, with the
genuinely-nil case handled rather than silently read. Pointer PARAMETERS take the same accessor (the next
section).

(Guarded by the `NilReceiverMethods` behavioral test, output-compared vs `go run`: a delegated
`checkValid`-style guard that must return the error, an unconditional deref that must panic with Go's
message, a side effect that must be observed BEFORE that panic, and a non-nil receiver read through
both emission shapes — each panic case run through both the direct-ж preamble and the generated
`ref`-receiver bridge. `PointerReceiverNilCompare` and bytes' `TestNil` continue to cover the inline
guard.)

## A receiver written through an ALIAS takes the form of the type the alias denotes
Go lets a method name its receiver type through an alias, and the method belongs to the type the alias
denotes:

```go
type Node struct{ kind int }
type AttrNode = Node

func (n *AttrNode) Mode(def int) (int, bool) {
    if n == nil {
        return def, false
    }
    return n.kind, true
}
```

`Mode` is a method of `Node`, callable on a nil `*Node`. It is emitted exactly as it would be under the
type's own name, with the alias kept in the signature as Go wrote it:

<!-- source: src/tests/Behavioral/AliasReceiverForms/main.cs:23-30 -->
```csharp
public static (nint, bool) Mode(this ж<AttrNode> Ꮡn, nint def) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (Ꮡn == nil) {
        return (def, false);
    }
    return (n.kind, true);
}
```

The receiver is the box when the body observes it as a pointer (a comparison with nil, a return, a store,
a capture, the address of one of its fields), and `this ref AttrNode n` otherwise: the by-reference
receiver rule is the same one, read through the alias. Both places that read the receiver's element type
for that decision resolve an alias first (`scanFileForCaptureModeMethods`, and
`receiverFieldChainAddressForm` for `&n.kind`). <!-- history: C48, 2026-11-11. The selection kept a method
only when the receiver pointer's element was a *types.Named; for `*AttrNode` it is a *types.Alias, so the
method was dropped before its body was read and emitted `this ref AttrNode n`. The nil guard then compiled
against the struct's own comparison with nil and read the struct through the nil reference (one unit of
the TypeScript-Go type-check slice panicked in ast.(*Node).GetResolutionModeOverride); every other pointer
use of such a receiver was a compile error. Census at master 742a3dbb24: 0 alias-typed receivers in the
standard library on four targets and in the behavioral tree. docs/phase4/DESIGN-alias-receiver-form.md. -->

A function literal inside such a method is named as Go names it, for the type the method belongs to:
the `[GoFunc]` name of a literal in `func (n *AttrNode) Frame()` is `(*Node).Frame.func1`, and in
`func (n AttrNode) ValueFrame()` it is `Node.ValueFrame.func1`, the names `runtime.FuncForPC` reports in Go.
The literal-naming pass reads the receiver from the type checker (`receiverGoName`), not from the receiver's
syntax. <!-- history: C48 part B re-cut, 2026-11-30. The GoFunc names (funcLitGoNames.go) landed after
part A and spelled the receiver from its syntax, so master 4e3850f0b8 named these literals
`(*AttrNode).Namer.func1`; Go names them `main.(*Node).Namer.func1` (go1.26.11, run here). -->

A receiver that is an alias of the POINTER type (`type P = *T`, `func (p P) M()`) is the next section.

(Guarded by the `AliasReceiverForms` behavioral test, output-compared vs `go run`: fifteen receiver
shapes through aliases, each called on a nil and on a real pointer, with a named-receiver control and a
value-receiver control, and the frame names of literals in three methods declared through the aliases; and by
the converter tests `TestAliasReceiverTakesTheNamedForm` and
`TestAliasReceiverEmitsAsNamedReceiver`, the second of which converts one source with alias-typed and
with named receivers and requires the same emission.)

## A pointer type written through an ALIAS is a pointer wherever the converter asks
An alias may denote a pointer type, and Go accepts such an alias as a receiver:

```go
type Node struct{ kind int }
type NodePtr = *Node

func (p NodePtr) Mode(def int) (int, bool) {
    if p == nil {
        return def, false
    }
    return p.kind, true
}
```

`Mode` is the pointer method `(*Node).Mode`. It is emitted as it is when the source writes `*Node`, with
the alias kept where Go writes it:

<!-- source: src/tests/Behavioral/PointerAliasForms/main.cs:23-30 -->
```csharp
public static (nint, bool) Mode(this NodePtr Ꮡp, nint def) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return (def, false);
    }
    return (p.kind, true);
}
```

The file declares `global using NodePtr = go.ж<go.main_package.Node>;`, so `NodePtr` names the box. A
receiver its body never observes as a pointer is taken by reference, and there the element is named,
because `ref` has no alias spelling: `SetKind(this ref Node p, nint kind)`. The same holds away from
receivers. A parameter, a local, a field, an element, a map value and a channel element of the alias type
are pointers and keep the alias name (`viaParam(NodePtr Ꮡq)`, `internal NodePtr attrs;`,
`slice<NodePtr>`), a call on one reaches a pointer method without taking the variable's address, and a
type parameter constrained by the alias (`[P NodePtr]`) is erased to the pointer exactly as `[P *Node]` is.
A function literal in a method declared through the alias is named for the method Go declares: the
`[GoFunc]` name in `func (p NodePtr) Frame()` is `(*Node).Frame.func1`, as in the section above.

**The rule in the converter**: a read that decides what a type IS resolves an alias first
(`types.Unalias(x).(*types.Pointer)`). Only the two type-name renderers read the type as written, which
is what keeps the alias name in the emission. `TestPointerTypeReadsResolveAliases` fails on a new bare
read. <!-- history: C48 part B, 2026-11-11. To go/types `type NodePtr = *Node` is a *types.Alias, and 151
assertions `.(*types.Pointer)` in 41 converter files, plus three type switches over a constraint's term,
answered "not a pointer" for it. A receiver `func (p NodePtr) M()` was read as a value receiver, a call on
a field of the alias type took the field's address (`h.Ꮡattrs.M()`), and a parameter of the alias type got
no box and no entry alias. The fixture did not compile (34 errors at 17 sites), and a probe with no
alias-typed receiver at all, only variables of the alias type calling ordinary pointer methods, read 14
errors at master 742a3dbb24. The standard library spells no pointer through an alias in a default build
(runtime's `dlogger = *dloggerImpl` is behind the debuglog tag), which is how the class stayed unseen.
docs/phase4/DESIGN-alias-receiver-form.md, the second amendment of 2026-11-11. Re-cut on master
4e3850f0b8 for train 22 (third amendment, 2026-11-30): the test named 16 bare reads added since, in the cgo,
door B, typed-nil boxing, slice widening and promotion code; 13 resolve the alias, and 3 read
`underlyingOf(x)`, which is `x.Underlying()`, so the test now accepts it as resolved. -->

(Guarded by the `PointerAliasForms` behavioral test, output-compared vs `go run`: seventeen receiver
shapes through the alias, each on a nil pointer, a real pointer and a real pointer to a zero value, with a
pointer-receiver and a value-receiver control; then the alias as a parameter, a local, a field, an
element, a map value, a channel element, a typed nil in an interface, a type-switch case and a type
parameter's constraint, and the frame names of literals in two methods declared through the aliases. And by
the converter tests `TestPointerAliasEmitsAsPointer`, which converts the
source as written and with `*Node` and requires one emission, and `TestPointerTypeReadsResolveAliases`.)

## A defined type over a named pointer type is a pointer struct over the same box
A defined type over a named pointer type is a pointer type in Go: under `type P *pair` and `type P2 P`, `P2`'s
underlying type is `*pair`. It is nil-able, reaches `pair`'s fields, converts to and from `*pair` and `P`, and has
no methods. The converter emits it in the named pointer's own form, a pointer struct over the underlying pointer,
at any depth and across packages:

<!-- source: src/tests/Behavioral/DefinedNamedPointer/main.cs:19-27 -->
```csharp
partial struct P /*ж<pair>*/;

partial struct P2 /*ж<pair>*/;

partial struct P3 /*ж<pair>*/;

partial struct X /*ж<pair>*/;

partial struct B /*ж<global::go.DefinedNamedPointer.lib_package.T>*/;
```

`P3` is `type P3 P2`, `X` is `type X AP` over an alias of the unnamed pointer (`type AP = *pair`, so `X`'s
underlying type is `*pair` too), and `B` is `type B lib.P` over another package's `type P *T`. The structs are
unrelated in C#, so a conversion between two of them, `P2(np)` or `P(q)`, passes the box from one to the other. A nil
named pointer is the struct's default (`P np = default;`), which holds no box, and its conversion to the box answers
that null box, which golib reads as nil, so nil survives the round trip:

<!-- source: src/tests/Behavioral/DefinedNamedPointer/main.cs:98-101 -->
```csharp
        P np = default;
        var q = new P2((ж<pair>)np);
        var back = new P((ж<pair>)q);
        return fmt.Sprint(q == nil, " ", back == nil, " ", (ж<pair>)(back) == nil, " ", (ж<pair>)(q) == nil);
```

**The rule in the converter**: `visitIdent` and `visitTypeSpec`'s selector arm emit a defined type whose
underlying type is a pointer as the pointer struct the StarExpr arm emits for `type P *pair`;
`namedPointerToNamedPointer` (convCallExpr.go) renders a conversion between two named pointer types over one
pointer type as `new Target((ж<T>)operand)`; and go2cs-gen's pointer struct converts to its box, to `uintptr` and to
`void*` with `value.m_value`, a null box for a nil `P`, so it reaches `unsafe.Pointer` and `uintptr` as 0, as in Go.

**A named pointer type with type parameters** is the same struct with the same parameters and constraints, and so is a
defined type over an instantiation of one. Go's `type ref[T any] *T`, `type pairRef ref[pair]` and
`type again[T any] ref[T]`:

<!-- source: src/tests/Behavioral/GenericNamedPointers/main.cs:12-15 -->
```csharp
partial struct @ref<T> /*ж<T>*/;

partial struct pairRef /*ж<pair>*/;
partial struct again<T> /*ж<T>*/;
```

A field of the pointee is reached as through any named pointer, `pr.a = 7`. The one form that is not is a pointer type over its
own type parameter: the fields of `again<pair>` are those of the type argument, which go2cs-gen does not see at the
declaration, so the converter writes `ag.Value.b = 9` for Go's `ag.b = 9` (`pointsToOwnTypeParam`, fieldAccess.go).

A pointer type that a generic function or method declares takes the function's type parameters, as every other local type
does, whether it names them or not: in Go, `ptr` of `func local[T any]() any { type ptr *int; … }` is a type of its own for
each instantiation, and `%T` prints `main.ptr[int]`.

<!-- source: src/tests/Behavioral/GenericNamedPointers/main.cs:69-73 -->
```csharp
internal partial struct local_ptr<T> /*ж<nint>*/;

internal static any local<T>() {
    return (local_ptr<T>)nil;
}
```

A pointer type over an unnamed struct gives the struct a C# name and the parameters it uses, and a value written out in the
same package names it. Go's `type entry[K comparable, V any] *struct{ Key K; Val V }`, and a use:

<!-- source: src/tests/Behavioral/GenericNamedPointers/unnamed.cs:7-12 -->
```csharp
    partial struct Δtype<K, V> /*dyn*/ {
        public K Key;
        public V Val;
    }

partial struct entry<K, V> /*ж<Δtype<K, V>>*/;
```

<!-- source: src/tests/Behavioral/GenericNamedPointers/unnamed.cs:109 -->
```csharp
    var q = new entry<nint, nint>(Ꮡ(new Δtype<nint, nint>(3, 4)));
```

Two such types whose structs differ only in the names of the parameters share one, as they do in Go
(`collectGenericPointerStructs`, genericStructLift.go). [What does not convert or build](../KnownIssues.md#an-anonymous-struct-or-interface-over-a-type-parameter-is-refused)
is a known issue.

(Guarded by the `GenericNamedPointers` behavioral test, output-compared vs `go run`, with pointers of another package, and by
`TestGenericNamedPointersDeclareTheirTypeParameters` and `TestGenericPointersOverAnUnnamedStruct`.) <!-- 2026-12-27 (P1,
#150): GO2CS2022 refused these until go2cs 1.26.12.2; the code is retired. history of the non-generic form: P5-DEFINED-NAMEDPTR,
2026-12-08 (COORD ruling 20261208T153623Z, option A, the class wrapper of the underlying pointer's shape). Before
it the converter emitted `partial struct P2 /*P*/;`, a struct holding P's class, and the build read CS0019 (`??` on
P2), CS1061 (field A on P2) and CS0030 (P2 to ж<pair>, and between P and P2). The nil-safe outbound operator was
proved by its negative control: with `value.m_value` restored, the row's lines 5, 7 and 10 panic with a nil
dereference where Go prints the nil comparisons. Census: std has no defined type over a named pointer type and 8
named pointer types in production code; the 100-module atlas has none and 13. The `uintptr` and `void*` operators
followed the same day (P3 review finding, COORD ruling 20261208T222554Z, fold): with `value.m_value` a nil `P`
or `P2` through `unsafe.Pointer` faulted where Go prints 0; red at a6fde202ba in row line 13 and in
NamedPointerNilOperatorTests. They are the only operators of the pointer class that read a possibly-null wrapper:
the instance members (Value, of, at) are dereferences, which Go also panics on for a nil pointer. -->

(Guarded by the `DefinedNamedPointer` behavioral test, output-compared vs `go run`: P2 and P3 nil in an
interface and compared nil, field writes through each, conversions between P and P2 both ways and P3 straight to
P, a nil P converted to P2 and back, `%T` of each through an interface, the cross-package `B` over `lib.P`, P2
through the interface header, `X` over an alias of `*pair` (a field write and a nil round trip), and a nil P and P2
through `unsafe.Pointer` and `uintptr`; by GenTests' `NamedPointerNilOperatorTests`, which runs the generated
conversions of a nil wrapper; and by the converter test `TestGenericNamedPointerRefused`.)

## A pointer PARAMETER is nil-deferring for exactly the reason a receiver is
Go's nil rule does not distinguish the two. Passing a nil `*T` to a function is as legal as calling a
method through one: the body RUNS, and the nil-pointer panic happens only where the body actually
dereferences the pointee. So the entry alias for a pointer PARAMETER takes the same
`DerefOrNull()` the receiver does, unconditionally, with no admitting analysis — because the accessor
is faithful whether or not the body guards.

Getting here took three arms of a body ANALYSIS, each one a real fix for a real crash and each one
provably incomplete, which is the argument for retiring all of them at once:

| Arm | The shape it admitted | Why it could not be the answer |
|:--|:--|:--|
| nil-COMPARED param (`collectNilSafePtrParams`) | `for p != nil { …; p = p.next }`; `if p == nil { … }` | a body that never spells the comparison is not a body that cannot take nil |
| nil-ARGUMENT call site (`collectNilArgPtrParams`) | `digits(ch, 10, nil)` — text/scanner's optional out-param | SAME-package call sites only; the converter sees one package at a time, so a cross-package nil argument stayed broken |
| RE-POINTED before first read (`reassignedBeforeDerefParamName`) | `l = l.get()` — Go's nil-receiver NORMALIZATION idiom (`time.Location.lookup`, whose entry fault failed seven of `time`'s tests) | narrow by construction: first top-level statement only, and every use inside it non-dereferencing |

The shape none of them can reach is `internal/sync`'s `newIndirectNode(parent *indirect[K, V])`, which
STORES its parameter and never dereferences it: every `HashTrieMap` — the map behind `unique`, which
`net/netip` and so `net` use — creates its root as `newIndirectNode(nil)`, a perfectly ordinary nil
argument with no comparison anywhere in the callee. An eager `ref var parent = ref Ꮡparent.Value;` would
fault at entry, and every `net` test would fail before the first one ran. <!-- history: at Go 1.23 this was
internal/concurrent's NewHashTrieMap, reached from net's package initializer through netip → unique; net
compiled with 0 errors and scored 0/138. -->

Nothing analyzable distinguishes that callee from one that derefs immediately. What distinguishes them
is what the BODY does, at the point it does it — which is precisely what the nil-deferring accessor
defers to:

```go
// internal/sync/hashtriemap.go: HashTrieMap's lazy init
ht.root.Store(newIndirectNode[K, V](nil))
...
func newIndirectNode[K comparable, V any](parent *indirect[K, V]) *indirect[K, V] {
	return &indirect[K, V]{node: node[K, V]{isEntry: false}, parent: parent}
}
```
<!-- illustration: not converter output -->
```csharp
internal static ж<Δindirect<K, V>> newIndirectNode<K, V>(ж<Δindirect<K, V>> parent) {
    return Ꮡ(new Δindirect<K, V>(node: new node<K, V>(isEntry: false), parent: parent));
}
```
This body never dereferences `parent`, so it gets no entry alias at all (*A pointer parameter
used only through its box gets no deref VALUE alias*, above) and keeps its Go name; a body that does dereference
names the box `Ꮡparent` and binds `ref var parent = ref Ꮡparent.DerefOrNull();`, never the eager `ref Ꮡparent.Value`.
<!-- go1.26.10: GOROOT/src/internal/sync/hashtriemap.go:50 (`ht.root.Store(newIndirectNode[K, V](nil))`),
:549-551 (newIndirectNode). Emission quoted from src/core/internal/sync/hashtriemap.cs.auto:631-633 (the
auto sibling; internal/sync's hashtriemap.cs is hand-owned at 3e3f18925a). At Go 1.24.13 the root was set
in NewHashTrieMap's initializer, `root: newIndirectNode[K, V](nil)`, with the signature
`newIndirectNode[K, V comparable]`; at Go 1.23 the file was internal/concurrent/hashtriemap.go. -->

A func literal cannot capture the alias and reads the parameter through its box, `Ꮡt.Value`, which has the nil test. The
receiver of a call of a pointer method is not a read, so there the call is on the box itself:

<!-- source: src/tests/Behavioral/NilDereferenceOfUnusedValue/literals.go:86 -->
```go
in("receiver", func() { fmt.Print(t.quiet(at(1)), " ") })
```
<!-- source: src/tests/Behavioral/NilDereferenceOfUnusedValue/literals.cs.target:179-181 -->
```csharp
@in("receiver", [GoFunc("(*table).around.func1")] () => {
    fmt.Print(Ꮡt.quiet(at(1)), " ");
});
```

**What the accessor costs.** For a NON-nil pointer, nothing observable: `DerefOrNull()` routes to
`ValueSlot`, the identical real slot, so every read, every write-through and every re-alias behaves
exactly as `.Value` did. For a nil pointer it binds `Unsafe.NullRef<T>`, which is legal to hold and
faults on USE — so an unguarded deref still raises Go's
`runtime error: invalid memory address or nil pointer dereference` (via
`RuntimeErrorPanic.TryAsPanic`), recoverable, at the body's own deref point, AFTER any side effect the
body performed first. The retired nil-SAFE accessor could not say that: its shared `default(T)` slot
read a silent zero where Go panics, which is why it was only ever admissible under a proof.

**One shape, everywhere a pointer is aliased.** The unification also takes the pointer-reassignment
re-alias in `visitAssignStmt` (single-assign, tuple-deconstruction, and the `p = nil` repoint alike):
a repoint is not a dereference in Go, so re-aliasing must not fault, and the two halves of one alias
must not disagree about whether nil is legal to hold. And it takes the `isInherentlyHeapAllocatedType`
→ `.ValueSlot` arm at THIS site, which is the one place the unification goes beyond swapping an
accessor. `.ValueSlot` remains type-selected everywhere it belongs — a box-of-pointer LOCAL, a
named-result box, `heap(out …)`, the reflection bridge's field paths — but at an entry alias it was
selected AFTER the nil-safe analysis, i.e. the old code already ranked nil-ability above pointee-kind.
Keeping it ranked first under an unconditional nil policy would have inverted that order and handed a
handful of corpus aliases (`internal/weak`'s `ptr`, runtime `mbitmap`'s `header`, dwarf's
`fixups`, … <!-- 9 aliases across 8 files -->) a NEW entry-time fault on exactly the nil arguments the previous
converter tolerated —
measured, and the reason the arm is not selected here.

**Measured footprint** (seeded whole-stdlib A/B reconvert when the accessor was unified): a single shape,
the accessor token at a `= ref <box>.<accessor>;` position — `.Value`, `.DerefOrNil()` or `.ValueSlot`
becoming `.DerefOrNull()` — with zero unclassified lines and no file changing its line count. The
remaining entry-position `.Value` sites are genuine USE sites, where Go does panic, and no converted
file emits `DerefOrNil()`. <!-- history: measured 2026-08-02; the behavioral corpus re-baselined in the same
one shape, and the converter shed the accessor constant, three analyses, their helpers, the package-wide
pre-pass and the visitor state behind them. -->
<!-- Figures at landing: 457 files, 2,551 lines, 2,555 accessor sites. Transitions: .Value to
.DerefOrNull() 2,079; .DerefOrNil() to .DerefOrNull() 413; .ValueSlot to .DerefOrNull() 59. The
entry/re-alias census moved from Value 2,849 / ValueSlot 81 / DerefOrNil 420 / DerefOrNull 2,030 to
Value 766 / ValueSlot 22 / DerefOrNil 0 / DerefOrNull 4,585. Seven DerefOrNil() sites then survived in
committed *_test.cs under container/ring, go/token, index/suffixarray and testing/quick (a -stdlib
reconvert does not re-emit banked test sources); none remain under src/core at 1b101a3de. Behavioral
re-baseline: 71 .cs, 138 lines, 69 goldens. The converter lost 382 net lines. -->

(Guarded by the `NilPointerParamMethods` behavioral test, output-compared vs `go run`: a nil argument
through a DELEGATED guard that must return the error, a nil argument STORED and never dereferenced —
the `newIndirectNode` shape — an unconditional deref that must panic with Go's message, a side effect
that must be observed BEFORE that panic, a nil-terminated walk, a `*error` parameter that legally
HOLDS nil, the normalization idiom, and every non-nil argument unchanged. Neuter-proven: restoring the
eager param arm diverges from Go on 42 output lines. `GuardedNilPointerParamDeref`,
`PointerParamNilWalk`, `NilReceiverNormalization` and `PointerToInterfaceParamDeref` continue to cover
the shapes the retired arms were built for.)

## A receiver or parameter RE-POINTED before first use — the normalization idiom
Go's other nil idiom does not test the pointer at all: it *normalizes* it, by re-pointing through a
helper that does the testing. `time`'s `Location.lookup` is the canonical case — `Time{}` carries a nil
`*Location` meaning UTC, and `get` maps nil to `&utcLoc`:

```go
func (l *Location) lookup(sec int64) (name string, offset int, start, end int64, isDST bool) {
	l = l.get()
	if len(l.zone) == 0 { … }
```

No comparison predicate can see this — `lookup` never writes `l == nil` — so under an eager alias the
receiver would **fault before its first statement**, where Go returns UTC. That one site would fail
seven of `time`'s tests (`TestDefaultLoc`, `TestSecondsToUTC`, `TestNanosecondsToUTC`, `TestParse`,
`TestTimeGob`, `TestTimeIsDST`, `TestZoneBounds`), every one of them dying at entry.

It was closed first by a dedicated predicate (`reassignedBeforeDerefParamName`: the FIRST top-level
body statement that mentions the pointer must be an `=` that re-points it, with every use of it inside
that statement leaving the pointee untouched — a pointer-receiver method call like `l.get()`, a nil
comparison, or the bare pointer as an argument; a field selection, a value-receiver method, or a `*p`
disqualified it). That predicate is gone: the unconditional nil-deferring alias covers the idiom
without needing to recognize it, and covers the variants it could not admit (a normalization on the
SECOND statement, or one nested in an `if`). Both halves read the same way:

<!-- illustration: not converter output -->
```csharp
internal static (@string name, nint offset, int64 start, int64 end, bool isDST) lookup(this ж<ΔLocation> Ꮡl, int64 sec) {
    …
    ref var l = ref Ꮡl.DerefOrNull();          // binds for Time{}'s nil loc; no fault at entry
    Ꮡl = Ꮡl.get(); l = ref Ꮡl.DerefOrNull();   // the repoint is not a deref either
```

One subtlety the predicate era got right and this must keep: a normalizer that CAN return nil
(`GenericFuncCall`'s `renew` — `p = escape(p); *p += 10`, where `escape` is identity) must still panic
at the `*p`, and it does — the re-alias binds a null ref and the dereference through it faults with
Go's message, exactly where Go's does. (Guarded by the `NilReceiverNormalization` behavioral test —
normalize-then-read, normalize-then-*write* through the re-aliased receiver with a read-back proving
the real slot was addressed, the same shape on a nil-legal pointer *parameter*, and a control that
reads BEFORE normalizing and still panics through a nil receiver exactly as Go does.)
## A reinterpreted raw address ALIASES native memory instead of boxing a copy
`(ж<T>)(uintptr)` is the reinterpret seam: it turns a raw address back into a pointer. It must not
box a **copy** of the pointed-at value, as an operator of this shape would —

<!-- illustration: not converter output -->
```csharp
public static unsafe explicit operator ж<T>(uintptr value) => new ж<T>(*(T*)value.Value);
```

— which silently discards the address. That is fine only for an immediate single read. It makes
three things impossible: pointer arithmetic (there is no address left to advance), observing writes
that native code makes afterward, and — worst — handing the pointer **back** to the OS, which then
operates on the address of a *managed box field* instead of the native block.

`syscall.Environ` does all three. It walks the `GetEnvironmentStringsW` block and frees it:

```go
envp, e := GetEnvironmentStrings()
defer FreeEnvironmentStrings(envp)
for *envp != 0 { … end = unsafe.Add(end, size) … }
```

Against a copy, the walk would scan the GC heap and the deferred `FreeEnvironmentStringsW` would ask
Windows to free GC memory — an outright `STATUS_HEAP_CORRUPTION` (0xC0000374) process kill on a bare
`os.Environ()`.

So `ж<T>` has a native reference kind (`NativeBox<T>`) alongside the standard value, struct-field and array-element
refs: a box that **aliases a native address**. `Value`/`ValueSlot` read that memory through
`Unsafe.AsRef`, `IsNull` is address-based (address 0 is the nil pointer, matching Go's
`(*T)(unsafe.Pointer(uintptr(0))) == nil`), and the `uintptr`/`void*` operators round-trip the
address **exactly** — which is what Go's `uintptr(unsafe.Pointer(p))` guarantees. `unsafe.Add`,
`unsafe.Slice` and `unsafe.String` honor the kind.

`unsafe.Add` has an `unsafe.Pointer` overload too. Go's `unsafe.Add` is **byte** arithmetic and
its argument is always an `unsafe.Pointer`, but golib models `unsafe.Pointer` as `ж<uintptr>` whose
*value* is the address — so the generic `ж<T>` overload, which resolves a managed array-element
reference, would find none and return a **nil** pointer, and stepping through a native block would
dereference address 0 on the very first step.

`unsafe.Slice` over a genuinely native address yields a **native-backed** slice over that memory
(`slice<T>.OverNativeMemory`), so writes reach the memory as in Go.
<!-- see [`DESIGN-native-backed-slice.md`](../phase4/DESIGN-native-backed-slice.md) (internal record, unlinked 2026-10-26, OQ-1) -->
`unsafe.String` copies the
bytes into a managed string, which is faithful because a Go string is immutable. <!-- Both used to
snapshot native memory into a managed buffer, so writes through an unsafe.Slice result did not reach
it; src/core/unsafe/unsafe.cs, Slice, records that limitation as retired. -->

## An address of MANAGED storage that outlives its statement must carry a PIN

The native-address box above is exactly right when the address IS native memory — there is nothing
behind it the collector could move. It is a **dangling pointer** when the address points into managed
storage, and the reinterpret fallback produces precisely that: where `(*U)(unsafe.Pointer(p))` cannot
alias `p`'s storage in the managed model, golib names it by address instead
(`PointerExtensions.Reinterpret` → `(ж<U>)(uintptr)box`), and the `uintptr` operator's

<!-- illustration: not converter output -->
```csharp
fixed (void* ptr = &value.Value)
    return (uintptr)ptr;
```

pins for **that statement** and no longer. The derived pointer outlives it. Once a collection moves
the storage, reads through the pointer return whatever now occupies the old address — and **writes
land in whatever now owns it**. The second is the one that matters: it is not a wrong value, it is
silent heap corruption, and the crash surfaces later, somewhere unrelated. The corpus's clearest
instance of the shape is `os_windows_test.go`'s `createMountPoint`, whose four `uint16` field stores
go through a `[]byte` scratch buffer addressed as a reparse record:

```go
byteblob := make([]byte, buflen)
buf = (*windows.MountPointReparseBuffer)(unsafe.Pointer(&byteblob[0]))
buf.SubstituteNameOffset = target.substituteName.offset   // … and three more
```

<!-- source: src/core/os/os_windows_test.cs:258-260 -->
```csharp
var byteblob = new slice<byte>(buflen);
buf = Ꮡ(byteblob, 0).Reinterpret<byte, windows.MountPointReparseBuffer>();
buf.SubstituteNameOffset = target.substituteName.offset;
```

**The rule: the pin's lifetime is the DERIVED POINTER's, not the address-taking statement's.** The
fallback asks the source box for a pinned address (`ж<T>.TryPinnedReinterpret`), and the derived
box OWNS that pin — a `PinnedBuffer.PinOnly` handle held in the box's `m_pin` field and released by
its finalizer when the box is collected. This is the same field and the same idiom as the fixed-array
syscall-buffer pin (`pinnedArrayData`, above); the two uses are disjoint, since a native box never
takes the lazy one.

Only an **array/slice-element** reference can be pinned, and that is not a shortcut — it is the only
reference kind whose storage is an object the runtime can be asked to hold still. A native alias has
nothing managed behind it; a nil box has no storage; and the storage of a standard heap box and of a
struct-field reference alike was then a field of a `ж<T>` object, which `GCHandle` refuses to pin.
Those kinds keep the address route, so
the pin is strictly additive: where a pin cannot be taken, nothing is newly wrong. That is also what keeps
`reflect`'s prefix-downcast idiom
(`(*structType)(unsafe.Pointer(t))` over a `*abi.Type`, structurally unrepresentable and deliberately
on the address route) working — a blanket "fail loudly" is not available. (The address
route has a pin of its own: the `uintptr` operator calls `EnsureStableAddress` before it
takes a managed address, and a standard heap box over a reference-free `T` keeps its value in a
pinnable one-element slot — see *EVERY managed address handed to native code is pinned for the
pointer's lifetime*, above. The reinterpret arm's own `TryPinnedReinterpret` is still element-storage
only.)

The pin is **cross-checked before it is trusted**. It is taken on the backing store
the element box's canonical (storage, absolute index) pair names, which proves something only if the referent
really lives inside that object,
so the address reached through the box's own value slot must be the same byte as the address of that
backing's element; a view whose `Source` is a detached copy fails the test and gets no pin.

Guarded by `tests/Behavioral/ReinterpretPinLifetime`, which is deterministic in both directions — it
writes through the derived pointer before and after enough allocation churn to move and recycle the
buffer, and reads back through both the derived pointer and the original slice; without the pin the C#
prints `read: false true true` / `write: false false false false false false` where Go prints all
`true`. <!-- 5 of 5 runs pre-fix; 8 of 8 matching Go post-fix (platform not recorded) --> Its sibling
`ReinterpretPointerLifetime` guards the
other half of the same contract — the ALIASING route, for reinterprets the managed model *can*
represent.

<!-- What this is NOT evidence of: os's test host was separately observed dying with an
ExecutionEngineException whose crash site moved between runs, and createMountPoint was the standing
suspect. A pre-fix control run of the whole os suite at af5df9e16 (golib stashed back to base, the rebuilt
golib.dll verified to lack the fix) reproduced no such crash, and two complete post-fix runs bracketed its
agreeing count from both sides, so that attribution was retracted; see the os section of
docs/phase4/BOARD-next-validation-candidates.md. The pin defect is real and deterministic on its own
evidence; it simply was not shown to be that host-killer. -->

**Not fixed by the pin, and a different class:** a destination struct holding a managed reference where
Go has an inline array (`PathBuffer [1]uint16` → `array<uint16>`) fabricates an object reference
out of whatever bytes sit at that offset when the field is read. Pinning makes those bytes the *real*
buffer's rather than recycled memory, but a fabricated reference is a CLR type-safety break either
way. That is the raw-metal-on-non-native-types fork (`os.readReparseLink`'s remedy is a hand-owned
decode; `os_windows_test.go`'s `createMountPoint` is test code that cannot be hand-owned).

The scalar fields of such a struct read and write at their Go offset through the field property, and
an element or slice of its array field through the field view, so `createMountPoint`'s stores land where Go
puts them: [A field reached through a pointer REINTERPRETED from `unsafe.Pointer`](#a-field-reached-through-a-pointer-reinterpreted-from-unsafepointer-reads-at-its-go-offset--the-field-property).

## A field reached through a pointer REINTERPRETED from `unsafe.Pointer` reads at its Go offset — the field property

A local whose every assignment in its function is `(*T)(unsafe.Pointer(e))`, where `T` is a struct that holds a
managed reference (an array, string, slice, map, interface or pointer field), reads and writes its fields as Go
spells them: `rec.Kind = x`, `rec.Off += 1`, `rec.In.X`. Such a pointer may alias native or pinned memory, where
the struct's CLR layout is not Go's (the CLR places the reference first), so neither the whole-value read
`rec.Value` nor the field's CLR slot can serve the site.

<!-- source: src/tests/Behavioral/FieldAccessReinterpret/main.go:36-91 -->
```go
type record struct {
	Kind   uint32
	Length uint16
	Off    uint16
	Path   [4]uint16
	tail
}
…
	blob := make([]byte, 24)
	rec := (*record)(unsafe.Pointer(&blob[0]))

	rec.Kind = 0x01020304
	rec.Length = 0x0506
	rec.Off = 7
	rec.Off += 1
	rec.Path[1] = 0x0a0b
	n := copy(rec.Path[2:], []uint16{0x0c0d})
	rec.B = 0x1112
```
<!-- source: src/tests/Behavioral/FieldAccessReinterpret/main.cs.target:12-74 -->
```csharp
partial class main_package {
…
    var blob = new slice<byte>(24);
    var rec = Ꮡ(blob, 0).Reinterpret<byte, Δrecord>();

    rec.Kind = 0x01020304;
    rec.Length = 0x0506;
    rec.Off = 7;
    rec.Off += 1;
    rec.Path[1] = 0x0a0b;
    nint n = copy(ref rec.Path, 2, 4, slice<uint16>([0x0c0d]));
    rec.tail.B = 0x1112;
```

`record` holds its array inline under `-inline-arrays=+...`, because every use its package makes of `Path` allows it there
([inline arrays](slices-and-arrays.md#a-struct-read-from-native-memory-holds-its-arrays-inline-and-seeds-make-two-packages-agree)). A struct whose array stays outside,
since the package keeps `&out.Path`, reaches the elements through a view of the field:

<!-- source: src/tests/Behavioral/FieldAccessReinterpret/main.cs.target:83-87 -->
```csharp
    var @out = Ꮡ(other, 0).Reinterpret<byte, outside>();
    var whole = @out.ᏑPath;
    @out.Kind = 0x01020304;
    @out.of(outside.ᏑPath).ElementRef(1) = 0x0a0b;
    nint m = copy(@out.of(outside.ᏑPath).slice(2), slice<uint16>([0x0c0d]));
```

`rec.Kind` is a C# 14 extension PROPERTY on `ж<Δrecord>` that go2cs-gen emits, a `ref` with `ж<T>.field`'s two
arms:

<!-- illustration: not converter output -->
```csharp
extension(global::go.ж<global::go.main_package.Δrecord> ʗp)
{
    public ref uint Kind
    {
        [GeneratedCode("go2cs-gen", …), MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => ref ʗp is global::go.NativeBox<global::go.main_package.Δrecord>
            ? ref ʗp.field(global::go.main_package.Δrecord.ᏑKind)
            : ref ʗp.Value.Kind;
    }
    …
}
```

On a `NativeBox<T>`, `field` answers the field at its Go offset (the offset resolved once per accessor from the
struct's Go layout). On any other box the property reaches the struct's own slot directly, `ʗp.Value.Kind`, with no
accessor delegate and with `Value`'s nil check. Being a `ref`, one property serves a read, a write, a compound
assignment, a nested field and a `ref` argument; it allocates nothing. The getter is inlined, and where the JIT
keeps its frame the runtime's frame filter skips it, so a traceback shows the caller. The same property serves
every field read through a pointer<!-- since parity seat #31 -->
([Implicit Pointer Dereferencing](implicit-dereferencing.md#implicit-pointer-dereferencing)); this section's
rule decides only the forms below that need the Go offset beyond a field: an array field's elements and a
collision-named field.

- **The record.** A package names its struct types in its `package_info.cs`, one
  `[assembly: GoFieldAccess(typeof(T))]` per type, and go2cs-gen emits one extension block per type into an
  `internal static class GoFieldAccess` of the USING compilation. A test assembly that recompiles the production
  files carries their records too: its conversion re-converts them, and its seeded test-info file keeps
  production's records. `internal` keeps two packages that extend one foreign type from meeting. The
  committed corpus may still carry an older per-file record on a package class, `[GoFieldAccess(…)]`; go2cs-gen
  reads both forms.
- **A foreign type** gets a property for each field whose `Ꮡ` accessor it can see; a type of the same package
  gets one for every declared field, since the type generator emits the accessors in the same run. A generic
  struct is recorded by its open definition, `typeof(pair<,>)`, and gets `extension<T>(ж<G<T>> p)` with its
  constraints. So is a type declared inside a generic function, whose C# form takes the function's type parameters
  that it mentions: `typeof(count_node<>)` for a `node` in `func count[T any]` (`GenericFuncLocalNodes`).
- **A field named like a member of `ж<T>`** (`Value`, `of`, `at`, `IsNull`, …) gets no property, because an
  instance member binds first and the property would silently lose to it; the site emits
  `p.of(T.ᏑValue).Value`. The list is `src/go2cs/fieldAccessCollisions.txt`, read by the converter, go2cs-gen
  and the guard that fails when `ж<T>` gains a member the list lacks.
- **A field that shadows a method an embedded type promotes** (`abi.ArrayType`'s field `Len` against the
  `Len()` its embedded `abi.Type` promotes) takes the same explicit form: Go selects the shallower field, but
  the box carries the promoted method as an extension method, and C# binds `a.Len` to that method group.
- **A field of a struct a hand-owned file declares** (runtime's `iface`, `eface` and `funcinl`, in the
  hand-owned `runtime2.cs`) takes the same explicit form. A hand-owned file's structs have no `package_info`
  record to make them `internal`, so each is a private type nested in the package class, which the generated
  extension class cannot name. A field promoted into such a struct keeps the dereference.
- **An element of an array field**, `p.arr[i]`, emits `p.of(T.Ꮡarr).ElementRef(i)`, and a slice of one,
  `p.arr[lo:hi]`, emits `p.of(T.Ꮡarr).slice(lo, hi)`, where the struct keeps the array outside; an array held inline is
  indexed as in Go, `p.arr[i]`. The field view is a native window over native memory
  ([An element pointer reinterpreted as an array pointer](#an-element-pointer-reinterpreted-as-an-array-pointer-aliases-the-elements-storage)).
- **A field promoted through value embeds** walks them by name, `rec.tail.B` (Go's own explicit spelling of
  `rec.B`); the embed's property is its `ref` accessor's. A field promoted through a POINTER embed lives in
  another allocation and keeps the dereference.
- **`&p.f`** reads `p.Ꮡf`<!-- parity seat #32 -->, a `ж<F>` address property go2cs-gen emits beside each field
  property: `get => ʗp.of(T.Ꮡf‿)`, the field's view, at the Go offset on a `NativeBox<T>`. `T.Ꮡf‿` is the field's
  ONE accessor token, a `static readonly FieldRefFunc<T, F>` the type generator emits beside the `Ꮡf` accessor on
  `T`, in `T`'s own assembly, so every site in every assembly hands the view cache one delegate object and its
  compare is a reference compare on both runtimes
  ([the field-view cache](multi-assignment.md#ꮡxoftꮡf-returns-one-view-per-box-field--the-field-view-cache)). Its
  name ends in U+203F, which C# accepts in an identifier and Go does not, so no Go field's accessor can spell it.
  An assembly built before the token has none: the property there passes the accessor's method group, which the
  cache matches by its method. A field the rules above keep on the explicit form keeps `p.of(T.Ꮡf)` for its
  address too, and so do a field whose address property would be named like a member of `ж<T>` (`Ꮡelem`), a named
  pointer type (its wrapper declares `of`, not the property) and the field an element address fuses with,
  `&p.arr[i]` as `p.at(T.Ꮡarr, i)`.
- **A header-shaped struct** gets GET/SET properties instead of `ref` ones. Such a struct is an `unsafe.Pointer`
  or `uintptr` field followed by one or two `int` fields: internal/unsafeheader's `Slice` and `String`, runtime's
  `slice` and `stringStruct`, and reflect's `SliceHeader` and `StringHeader`. The setter is
  `set { ʗp.field(T.ᏑLen) = value; ʗp.OnHeaderStore(); }`. golib views a slice or string variable as such a
  header (`(*unsafeheader.Slice)(unsafe.Pointer(&s))`), and the setter is the only point at which golib can commit
  each store to the variable. A `ref` cannot be intercepted, and the last store of a field-by-field build is
  followed by no access of the box. Reads, stores and compound assignments bind the property as before; a `ref`
  to such a field does not compile. The converter decides by the pointee's shape, however the pointer was reached,
  since the header box may be made in another function (`headerStore.go`):
  - a field store through a pointer (`h.Len = n`, `(*h).Len`, a tuple target, `+=`, `++`) names the property;
  - a whole store, `*h = o`, emits `HeaderStore.Store(h, o)`, and `*h = *g` emits `HeaderStore.Copy(h, g)`, which
    keeps `g`'s box alive across the store: a header whose `Data` is a number names memory only while the box it was
    read from lives. A whole store in a parallel assignment goes to a temporary and is stored after the statement,
    through the pointer read before it;
  - a parameter or receiver the function stores through is declared as a pointer-typed local, and a receiver as a
    box receiver, because a `ref` alias to the struct writes the box's copy and commits nothing. A func literal captures that
    parameter as it is; only one that is also assigned another pointer is boxed at entry, so the literal and the function share it;
  - a field that a `select` receives into, `case h.Len = <-ch:`, gets the value from a temporary in the case's body, since a property
    is no `out` argument;
  - the pointer is always the box. A defined pointer type (`type P *sliceHeader`) is a struct around it, so the store
    casts it, `((ж<sliceHeader>)p).Len = n`; a field promoted through an embedded pointer names that pointer,
    `w.sliceHeader.Len = n`; and `(*pp).Len`, `pp` a `**sliceHeader`, stores through `*pp`. An unnamed struct of the
    shape has the property too, and an unnamed struct stored into a named header converts at the call,
    `HeaderStore.Store<sliceHeader>(h, o)`;
  - a header that is a named field of a struct is stored through the field's address, `oh.Ꮡh.Len = 2` and
    `HeaderStore.Store(oh.Ꮡh, o)`, when the package, or the one that declares the struct, converts an `unsafe.Pointer`
    to that struct: over other memory the struct's own property for the field answers a copy of the header. An embedded
    header, `oh.Len = 2`, has no expression of its own, and its field's address is spelled out:
    `oh.of(outer.Ꮡheader).Len = 2`;
  - a pointer whose type is a type parameter (`func set[P ~*sliceHeader](p P, o sliceHeader)`) hands out its box,
    `HeaderStore.Store((p?.Box), o)` and `(p?.Box).Len = n`. The parentheses matter: C# would skip the store in
    `p?.Box.Len = n` where `p` is nil, and Go panics.

  `Data` may point into an array of another element type, as in fsnotify v1.9, whose `[]uint16` header is given the address
  of a byte in a `[]byte`. The slice then views that array's memory, held in place while the slice lives, and shares it in
  both directions; a `Cap` past the array's end is not committed. Element types that hold references are refused by name.
  The number may come from a struct laid over the bytes, `raw := (*info)(unsafe.Pointer(&buf[8]))` and
  `uintptr(unsafe.Pointer(&raw.Name))`: taking it records the array that `raw` was made from (`PinnedRuns.RememberSource`).

  A header whose `Data` is a number passes only that number to the next one (`bh.Data = (*reflect.SliceHeader)(p).Data`),
  and the header it was read from is dead once it is read. golib's `HeaderNumberHold` keeps the element box behind the
  last few numbers a thread read, until the store that takes the number commits, so a collection between the two finds
  the bytes in place. `unsafe.Pointer(h.Data)` carries the box itself and releases the hold. A number computed from a held
  one (`h2.Data = h1.Data + n`) names an element of the same array. A box that nothing settles stays, with its pinned
  bytes, until its goroutine ends or four more numbers wait after it: the hold gives a new number a free place first and
  then the oldest one's. The hold moves with a goroutine that changes thread. A store whose `Data` is a number the hold
  let go is refused by name, because the bytes may have moved, and it stays refused. golib remembers the last 256 such
  arrays by address. So a goroutine that reads a number, hands it to another as a `uintptr` and ends leaves a number
  that is refused.

  Two views of one variable are two boxes, as in `(*reflect.StringHeader)(unsafe.Pointer(&s)).Data = d` followed by
  `(*reflect.StringHeader)(unsafe.Pointer(&s)).Len = n`. While the variable does not show the stored words (an
  incomplete header, or an empty slice or string, whose window does not say what `Data` was given), golib's
  `HeaderPending` records the box, and the next view of the same variable through the same struct takes the words over.
  A goroutine keeps the last sixteen, and they go when it ends. So a program that gives twenty variables their `Data`, then
  all twenty their `Len`, then their `Cap`, each through a new view, has none of the twenty right (each later store takes
  the place the next variable's words were in), and a header one goroutine starts and another completes through a new view
  leaves the slice as it was. Neither is reported. One view kept in a variable (`h := (*reflect.SliceHeader)(...)`) has neither
  limit.

  A field's ADDRESS is another matter (`p := &h.Len; *p = n`): the store through it goes past the property. For a slice's
  length and capacity golib answers with a pointer to the slice variable's own word, `SliceWordBox`, so there is nothing to
  commit, and `(*int)(unsafe.Add(unsafe.Pointer(&b), 8))` is the same pointer. golib's slice keeps `Data` as a reference and
  its string keeps the length as an `int`, so the address of either is that of the header box's copy, and a store through it is
  lost. The conversion warns where the address is
  taken, when the package, or the one that declares the struct, views a slice or string
  through that struct (`GO2CS2029`, `reportLostHeaderStores`). A view made only in a third package is not found. Generic code
  may be handed such a pointer as a `*T`, so its store `*p = v` is `assign(p, v)` where the type set of `T` holds
  more than numbers, strings and bools (`mayBeViewedTypeParam`), and `*a, *b = *b, *a` is `swap(a, b)`: both
  are plain stores for a pointer that views nothing. A `range` or a `select` that stores into `*h` or `e.data` tells golib in
  the same words, first in the loop's or the case's body. Reflection
  stores through `IGoReflectBox.WriteBoxSlot`, which tells the header box.

  A header struct declared over another named type of the program (`type H reflect.SliceHeader`) has no header view:
  golib panics by name where the pointer is first used. A header VALUE whose `Data` is a number, held or passed on after
  the pointer it was read through is gone (`h := *(*reflect.StringHeader)(unsafe.Pointer(&s))`), does not keep the
  memory it names in place: a garbage collection can move it. Go's rules for `unsafe.Pointer` forbid such values for the
  same reason (reflect's header types are only for pointers over a real slice or string). The commit and its three limits belong to golib: the header boxes in
  `ж.SliceHeaderBox.cs` and `ж.StringHeaderBox.cs`. Guarded by the behavioral row `HeaderStoreCommits`, the converter's
  `TestSliceAndStringHeaderStoresCommit` and `TestHeaderStoreThatCannotCommitIsWarned`, GenTests' three header arms and GolibTests' `HeaderWriteThroughTests` and `SliceWordPointerTests`; internal/unsafeheader's `TestWriteThroughHeader` validates against Go.
  **A header whose `Data` points to an element.** `struct{ Data *byte; Len, Cap int }` is a slice's header too, and
  `struct{ Data *byte; Len int }` a string's. Many a struct starts with a pointer and an `int` or two, so the shape alone does
  not decide: the package, or the one that declares the struct, has to convert an `unsafe.Pointer` to it
  (`isTypedHeaderView`). Such a struct keeps its `ref` properties, and the commit is a statement of its own after the
  store, `h.OnHeaderStore();`, as for an interface's header. Generic code may name the element,
  `struct{ Data *T; Len, Cap int }`. Guarded by the behavioral row `TypedSliceHeaders`.

  **The other way, a slice or a string read out of a header the program built.** `*(*[]byte)(unsafe.Pointer(&h))`, with
  `h` a `reflect.SliceHeader`, a struct of the program's with the same words, or gin's
  `struct{ string; Cap int }{s, len(s)}`, answers the slice the words name, and `*(*string)(unsafe.Pointer(&h))` the
  string. `Data` may be a `uintptr`, an `unsafe.Pointer` or a `*T`, and the pointer to the header may be carried through
  an `unsafe.Pointer`. The lengths may be `uintptr`s, and `[3]uintptr{data, len, cap}` is a header too. A struct of a
  string and an int is a header of a slice only: a `*string` to it is its first field, as in Go. Any other value read as a
  slice or a string panics by name. The result shares the Go array `Data` points into, strings and pointers included. Over native
  memory a slice views it and a string copies it. Over an array of another element type (an `[]int32` read as a `[]byte`
  with its length times four) it views the array's bytes, when they hold no references. A header that names nothing
  panics by name, `go2cs: a reflect.StringHeader read as a string names no value that can be built: ...`: a length or a
  capacity past the array, a nil `Data` with a length, a string header read as a slice, whose capacity Go reads from the word
  after it. So `h.data, h.len = unsafe.Pointer(&b[6]), 2`, with `h.cap` left at `cap(b)`, panics, where Go builds a slice
  whose capacity runs past the array. The pointer converted from the header follows it, so `h.Len = n` is seen by the next
  `*p`. A store of the slice through that pointer (`*p = append(*p, x)`) does not change `h`, and another pointer to `h` does
  not see it. The run time cannot report that: the next read through the same pointer is right, and the read that goes wrong
  is of `h`'s own field, a plain C# field read. So the conversion warns (`GO2CS2029`, `reportLostHeaderValueStores`) at the
  store, and where the converted pointer goes on to code that may store through it: an argument, a result, a field, an element, a
  channel, an interface, a package variable, the pointer's own address, or a method with a pointer receiver. The header's address passed on as an
  `unsafe.Pointer` or a pointer to the header is mostly read (`String(unsafe.Pointer(&h))`), so there the conversion looks into
  the function it goes to, and the functions that one calls, and warns only when one stores a slice or a string through it. It
  sees a declared function or method of the package being converted, a function literal, a method value, and what a variable of
  the file was given of these, and no function reached through a parameter, a field, an interface or a variable of another
  file. The pointer is followed through conversions and through
  the variables of the file, to every address such a variable is given; one whose header is not seen gives no warning, since a header that is a view of a slice
  or string variable commits the store.

  A number in `Data` keeps nothing alive or in place, as Go's rules for `unsafe.Pointer` say of a `uintptr`: keep the pointer
  it was taken from until the header is read. A number read or computed from another header (`Data: h.Data + n`) names its
  element while `HeaderNumberHold` keeps that header's box. One computed from an address the program took itself,
  `uintptr(unsafe.Pointer(&b[0])) + n`, names its element while the array has not moved: `PinnedRuns` remembers the last 256
  arrays whose address was taken, weakly, and finds an older one through a pointer that is still alive. One of 64 bytes or more that
  is alive when 256 others came after it stays on a second list of 4,096, so a buffer that the system filled with pointers into
  itself is found long after. The array of a package variable
  is held still from the first time an address in it is taken, since Go never moves one, and so are the bytes of a string in one from
  the first time a header's `Data` names them. That holds for a number
  whose own box `HeaderNumberHold` has let go, while the array is alive where it was. The slice or string
  read from the header then holds the array still. A variable's memory counts as an array of one, so a number computed into a
  struct variable or into the middle of an `int64` names those bytes, when they hold no references. The number of a number field in a
  variable that holds references, `uintptr(unsafe.Pointer(&t.b))`, names the field too. Any other number in the collector's heap
  is refused by name: it is never read as native memory. A number C memory answered for stays one after the pointer to it is collected. A slice or a string
  that lies in native memory itself (`*(*[]byte)(p)`, `p` into `mmap`'s) is refused by name, a zeroed one too, since the
  collector does not see a reference stored there. golib's
  `HeaderValues` (`ж.HeaderValueBox.cs`); guarded by the behavioral row `HeaderReadBack`, GolibTests' `HeaderValueTests` and
  the converter's `TestHeaderValueStoreIsWarned` and `TestHeaderValuePointerPassedOnIsWarned`.
  <!-- 2026-12-22, P6 (claude/p6-header-read-back): the address route read the header's words as golib's own slice or
       string struct. With a uintptr Data that was silent (an empty string, or a number where .NET expects a reference);
       the other headers were refused by name.
       2026-12-22, P6 (claude/p6-header-read-back-fold, COORD 20261222T175432Z, P3 20261222T174949Z, findings 1 to 5): the
       warning where the converted pointer is passed on, the live array whose box left the hold, C memory's numbers, and the
       two sentences on a computed number and on native memory. -->

  A slice reached by POINTER rather than by its variable's address takes the same view: a slice field at its byte
  offset in a struct, or the slice behind an interface's data word, which reflect2 reads as `(*sliceHeader)(ptr)`.
  The view reads the field or the boxed slice as it is now, and a header store through a field's view commits into
  the field. A store through an interface's data word is refused by name: that word names a copy of the slice the
  interface holds, so the store could never reach the interface. A pointer to an interface variable is not a slice
  header (Go reads the interface's two words there), so no view is built over it. A variable of a defined slice
  type (`type Tags []string`) has the same view, which wraps the stored slice in the defined type. A field that is not a slice, and
  a three-word struct that is not a header, are refused as before. The header type must be one
  the package reads a field of through a pointer (a `GoFieldAccess` record, as reflect2's `sliceHeader` is): go2cs-gen
  registers each such struct shaped as a slice header, and golib builds the view only for a registered type. Guarded
  by GolibTests' `SliceHeaderViewTests`, GenTests' `FieldAccessGeneratorTests` and the behavioral row
  `AtlasNamedRefusals`.
  <!-- 2026-12-13, P5, the slice-header view seat (T35): unsafe.To's three entrances (token arithmetic, the
       offset-0 order token, a carried source) reach SliceHeaderBox through SliceHeaderViews; before it only the
       direct cast of a variable's address did. The registration is the AOT size fix: a first cut named the header
       box from the generic number conversion, and Native AOT compiled it for every pointee type (+9,983,200 B on
       the json-iterator probe, 217,296,800 to 227,280,000). P3's review of the seat (SF1, SF2): a view keyed on the
       value a box holds was built over an interface variable holding a slice, and a store through the data word
       committed into the copy the word names; the source is now tested by its pointee type and that store is
       refused, both pinned by SliceHeaderViewTests rows that fail with the change neutered. -->

**A func variable read as a func of another type.** `*(*func(K) uintptr)(unsafe.Pointer(&f))`, with `f` a
`func(uint64) uintptr`, is how haxmap gives a generic map one hash function for each size of key. A Go call passes registers
and does not look at the types. Here the func is a .NET delegate, and one of another type cannot stand in its place, so the
pointer is a `FuncViewBox`: a read answers a func of the wanted type that calls the one the variable holds now, with
each parameter and result converted (`GoFuncViews`). A value converts where the two types take the same registers with
the same widths: an `int` as a `uint64`, a `*T` as an `unsafe.Pointer`, a `[]int` as a `[]uint` over the same array, a struct
as another of the same parts. Any other pair panics by name when the func is read (`int and float64 are not passed in the same
registers`). So do an array as another array, an `error` as an `any` and a slice of pointers as one of other pointers, which Go passes
alike, a variadic func, one with another number of parameters or results, and one with eight results or more. A store through the pointer,
`*p = g`, is followed by `p.OnHeaderStore();`, which stores the func the other way round into the variable; `*(*F)(e) = g`, with `e`
an `unsafe.Pointer`, is `unsafe.Pointer.StoreFunc(e, g)`, which does the same.
`runtime.Caller`, `runtime.FuncForPC` and a traceback see the first func alone. A func read under Native AOT is interpreted, which is
slower than a call. Guarded by the behavioral row `FuncReadAsOtherFunc` and GolibTests' `OtherTypeReadTests`.

**A type descriptor read as a struct of the program's own.** dolthub/maphash and cockroachdb/swiss take the hash function
of a map out of the map's type: `(*mapiface)(unsafe.Pointer(&m)).typ.hasher`, where `m` is an `any` and `typ` points to a
struct that repeats runtime's `maptype`. `internal/abi`'s own descriptor is a managed object with other fields, so its words
are laid out once at Go's offsets (`DescriptorWords`, filled in by `descriptorWords` in `internal/abi/type_impl.cs`), and
golib's `DescriptorViews` fills one struct for each descriptor and type the program reads it as. The words are those of `abi.Type`
and, behind it, the element of a pointer, slice, channel or array, and all of a map's: key, elem, group, hasher, sizes
and flags. The hash function reads the key at the pointer it is given, and spreads .NET's hash of it with the seed. Equal keys have
equal hashes, and the numbers are not Go's, which change from run to run too. A hash of a key that cannot be
hashed panics as in Go. The `Hash` word of a type is a hash of its name. A struct with a field that has no
value here is no view, and a read of it panics by name as before: the fields of a struct type, the methods of an interface type, the
parameters of a func type, and the map's own header behind the type. The program's struct is a copy, so a store into it changes no type;
in Go that memory cannot be written. Guarded by the behavioral row `MapTypeHashFunc` and GolibTests' `OtherTypeReadTests`.

**Limits.** A field whose own CLR form is a managed reference (an array, a string) still cannot be read WHOLE
over native memory: `field` refuses it by name, `runtime error: cannot read native memory as main.record: its
CLR layout is not its Go layout (field Path is a managed reference where Go stores the value inline)`, as the
whole-value read did. A struct that the package converts whole through `unsafe.Pointer` holds its arrays
inside it instead and reads whole; `reparse` below is one, so its `Path[0]` is read through the inline array's
indexer. <!-- I0's admission and emission: docs/phase4/DESIGN-array-value-storage.md 7.7 and its part-D block. -->
Over managed memory every field reads as before. A local assigned anything else (a
`new(T)`, a parameter, a field), a range variable, a multi-value assignment other than the call below, or a
local whose address is taken takes the general form instead: `p.f` for a direct field, and the box form for a
collision-named field or an array field's element.

**One step across a return, for native bytes only.** A local assigned from a CALL takes the same property form,
single- or multi-value (the local at position `i` takes result `i`), when the callee lays the struct over BYTE
STORAGE: a static, non-generic function or concrete method of the same package with unnamed results, every
return of which gives that position `nil`, `(*T)(unsafe.Pointer(&b[i]))` with `b` a byte array or byte slice,
or a callee local whose every assignment is that form. This is os's `TestRootSymlinkRelativity`: its helper
`readSymlinkReparseData` returns a `*windows.SymbolicLinkReparseBuffer` over the `[N]byte` that
`DeviceIoControl` fills, and the caller reads `osRDB.Flags`.

<!-- source: src/tests/Behavioral/FieldAccessReinterpret/main.go:66-122 -->
```go
func readReparse(flags uint32, fail bool) (*reparse, error) {
	var buf [64]byte

	if fail {
		return nil, errors.New("no record")
	}

	buf[8], buf[9] = byte(flags), byte(flags>>8)
	buf[12] = 'x'
	rec := (*reparse)(unsafe.Pointer(&buf[0]))
	return rec, nil
}
…
	got, err := readReparse(0x0201, false)

	for i := 0; i < 1000; i++ {
		sink = make([]byte, 1024)
	}

	runtime.GC()
	fmt.Println("returned:", got.Flags, got.Path[0], err)
```
<!-- source: src/tests/Behavioral/FieldAccessReinterpret/main.cs.target:98-105 -->
```csharp
    var (got, err) = readReparse(0x0201, false);

    for (nint i = 0; i < 1000; i++) {
        sink = new slice<byte>(1024);
    }

    runtime.GC();
    fmt.Println("returned:", got.Flags, got.Path[0], err);
```

The box owns its pin: the reinterpret of a managed element pins the backing and hands the pin and its source to
the native box it returns, so the returned record keeps the callee's array still and alive across the
collection. A nil result reads as Go's nil dereference panic. The step is ONE: a callee that returns another
call, a named-result callee (a bare return or a deferred write reaches its result), a generic or cross-package
callee, a call through a func value and a callee over any storage that is not bytes (an `unsafe.Pointer`
parameter, a `uintptr`, a `[]uint64` element) all take the general form. Those reinterpret managed storage of
another Go type, which the general form reads correctly, and only a struct laid over raw bytes reaches the
refusal.
<!-- Ruled 2026-10-24 (COORD, G's amendments, the tight cut). Census of the predicate over std with tests
     (purego, CGO_ENABLED=0), sites the step admits beyond the in-function rule: as first ruled (any
     unsafe.Pointer reinterpret in the callee) windows 328 / linux 327 / darwin 322, 316 of them runtime
     production (efaceOf, the *uintptr.ptr() getters, mget, getCleanupContext...) plus sync's indexLocal and
     reflect's toRType; with the byte-storage cut windows 4 (os/root_windows_test.go:149-150) / linux 0 /
     darwin 0. Two-seeded -stdlib A/B at f8fe15c97e, three targets: 0 production .cs. Roster test emission
     (every row, -tests convert, freeze vs seat binary): windows os/root_windows_test.cs and its
     package_test_info.cs only; linux and darwin 0. -->

Guarded by: `tests/Behavioral/FieldAccessReinterpret` (byte-level, against Go; with the route off it exits
with the refusal above), the converter's `TestFieldAccessReadsThroughTheFieldProperty` and
`TestFieldAccessCrossesOneReturn` (the return step and its negatives), GenTests'
`FieldAccessGeneratorTests` (the collision guard among them), and GolibTests' `FieldAccessTests` (Go offsets,
the refusal, zero bytes allocated per call).
<!-- Ruled 2026-10-16: the provenance rule (a reinterpret-only local, a reference-bearing T), uniform scope
     with no exclusions, and the ref-property shape over a box member. Census at 967214ff01 (emitted sites):
     windows 200 field, 11 element, 16 address sites over 58 struct types; linux 182/7/17 over 53; darwin
     203/9/18 over 63; zero collision-name hits on all three; 14 promoted per target, all value embeds.
     Two-seeded -stdlib footprint (three targets, 2026-10-17, cut base 967214ff01, golib excluded): 66 files
     +526/-484, 402 changed site lines, 42 records, 2 ElementRef sites; 46 lines take the explicit form, 60
     occurrences: 53 shadowed promoted methods (Elem 39, Len 12, Key 2) and 7 hand-owned runtime2.cs fields.
     The first round ran without those two arms and failed to compile internal/runtime/maps and runtime. -->

### A DEFINED type over a struct takes the properties of the struct beneath

`type d s` has `s`'s fields, so a reinterpreted `pd := (*d)(unsafe.Pointer(&sv))` reads `pd.x` exactly as a
`*s` would, and the converter records `d`. In C# `d` is a wrapper, declared `partial struct d /*s*/;`, whose
`ref` forwarders (`ref x => ref m_value.x`) and static `Ꮡx` accessors `TypeGenerator` writes in the same
generator run, so `FieldAccessGenerator` reading `d`'s declared members finds none. It follows the definition
instead (`InheritedStructDefinition`, through a chain such as `type e d`), bound where `d` is declared so a
definition over a generic instance (`type gd g[string]`) or in the type's own parameters (`type gp[T any] g[T]`)
types its fields, and reads the struct's fields. Each property is written on `ж<d>` and binds `d`'s forwarders:
`ʗp is NativeBox<d> ? ref ʗp.field(d.Ꮡx) : ref ʗp.Value.x`. A defined type of this package over a FOREIGN struct
reads the struct from metadata the same way. A wrapper has no field-token holder, so the address property names
the forwarded accessor. An embedded field of the struct gets no property: the wrapper forwards it as a ref
property with no `Ꮡ` accessor for the native arm to name, so `pd.E.f` through a defined type stays a CS1061.
A defined type declared in ANOTHER package needs none of this: its forwarders are in metadata.

Guarded by: `tests/Behavioral/DefinedTypePointerFields` (each shape against Go, the source value read back).
<!-- 2026-12-06, claude/g-defined-ptr-field-access. Red at 961eca583c: 14 sites, CS1061 on ж<d>, ж<e>, ж<gd>,
     ж<gp<nint>> and CS1929 on ж<ld>; the foreign dtpflib.D compiled. Census of every [GoFieldAccess] record
     naming a same-package defined type over a struct: src/core 2296 records, 0; src/tests 590, 0 (controls:
     1150 and 768 defined-type declarations, 4 of 4 found in a repro). Found by the protobuf scope: impl's
     MessageStateOf reads ms.atomicMessageInfo through (*messageState)(p), type messageState MessageState. -->

## The address of an array window is its own element 0
`p := (*[N]T)(s[k:])` is a window on the slice's whole backing, and `uintptr(unsafe.Pointer(p))` is the address of
`s[k]`: the pin holds the backing, and the number is the window's element 0 in it (`PinnedBuffer.WindowPointer`). An
offset into the pinned object is measured from its first byte, `PinnedBuffer.Pointer`, never from the window. A defined
array type answers the same through its span (`IArray.WindowLow`). Guarded by `ArrayWindowAddress`.

## A pointer to an array is identified by where the array starts
A Go array is its elements, and `(*[N]T)(s)`, `&a` and `(*[N]T)(a[:])` are their address. An `array<T>` is a header over
a `T[]`, and each conversion makes a box of its own around one, so two pointers to an array are compared, and hashed as
map keys, by the backing and the index of element 0 in it (`ж.ArrayIdentity.cs`), whichever kind of box holds the
header. The backing does not change under a key: a whole assignment copies into it, and a defined array that nothing has
used yet publishes its backing at the first question. As an `unsafe.Pointer`, an array variable and a window answer the
order token of their element 0, so `unsafe.Pointer(&a) == unsafe.Pointer(&a[0])`. A pointer moved with `unsafe.Add` keeps
the value it was moved in, and is compared and hashed as the managed pointer to that place (`DerivedPlaces.cs`). Guarded by
`ArrayPointerIdentity`.

An array inside a struct or another array has two order tokens: the field's counts from the struct, and an element's from
the array's own storage. Go has one address, so `unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0])`, and both equal
`unsafe.Pointer(&x)` when `arr` is the first field. `unsafe.Pointer`'s equality and hash therefore ask for the place
(`GoReflect.ArrayPlaces.cs`): from what the pointer names, Go's layout is walked down by the pointer's offset, and where the
walk enters an array the place counts from that array's element 0. A pointer that reaches no array keeps its token, and a
pointee that holds none is not walked, which is decided once for each type. The place is a stable map key because the
elements do not move: every whole store copies into the array's own storage. Typed pointers need no walk, since a `*T` and a
`*U` are never compared. Guarded by `ArrayPlaceIdentity` and GolibTests `ArrayPlaceTests`.
<!-- 2026-12-26 (P6, issue 71). An array held inline in its struct (go.arrays) is the struct's own memory and is not entered. -->

## `unsafe.Slice` over MANAGED element storage ALIASES it

A copy of the elements is the wrong answer for `unsafe.Slice(&s[i], n)`, where the pointer addresses an element of a
managed slice or array.
Go's result shares that storage, so writes through the rebuilt slice must land in the original
backing — a snapshot would silently swallow every one of them. crypto/subtle is the case: `XORBytes`
hands `xorBytes` bare pointers, which rebuilds its three slices and writes the whole result through
`dst`, so against a snapshot **`XORBytes` would write nothing at all** (its test matrix compares `dst`
against its untouched `0xdd` fill).

`ж<T>` answers with the window when it has real managed element storage
(golib's `ElementWindow.TryGet`): the referent is reduced to the same canonical (storage, absolute
index) pair pointer equality uses — so a pointer taken through a re-sliced view addresses the same absolute element Go's
would — and the result is a `slice<T>` over that backing with `len == cap == n`, exactly Go's shape.
A REINTERPRETING pointer to such an element (`(*U)(unsafe.Pointer(&s[i]))`, U another element type)
aliases too. Where U is the element's size and the layout rule the cast itself is made under admits the
pair and both are value types (every pair of reference-free elements that are not arrays, and a one-field struct over the element
type), golib's
`ReinterpretWindow.TryGet` reads the element's own array as a `U[]` at the same index, as
`slice.AliasOfElement` does, so `unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), len(b))` writes through to
`b` and sees writes to it. Where U is another size (`[]Point` as bytes) the slice is the native window below.
A pair of reference-bearing elements the rule does not admit is refused by name, as is a pair where either
side is a reference type (`(**int)(unsafe.Pointer(&s[0]))` over a `[]PT` with `type PT *int`, PT being a
struct over its box): the CLR checks every element access of a reference-typed array against the array's
own element type, so a value-type array cannot be read as one. Guarded by GolibTests'
`UnsafeSliceReinterpretAliasTests`, each case written through the view and read through the source, and the
reverse, with the values `go run` prints.
<!-- 2026-12-21, i9 Note A seat (claude/i9-unsafe-slice-alias), ruled by COORD 2026-12-20 ("alias, not refuse").
     Before it the same-size cast was a FieldRefBox view of one element, which ElementWindow does not take, so
     unsafe.Slice copied: a probe of eight shapes printed `1 2 8 8` for Go's `255 -56 8 8` (byte read as int8),
     `3 2` for `30 20` (struct P read as Q), `2 18446744073709551615` for `-9223372036854775808 5` (int64 as
     uint64) and `0 0` for `65535 9` (array elements), and equals Go on all eight with the window. The guard reads
     7 of 9 red with ReinterpretWindow neutered and 9 of 9 green with it. The emission does not change. -->

A pointer to an ARRAY of the element type, `unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4)`, answers the same window,
through the array's own pointer to its element 0.

Elements that are arrays, `unsafe.Slice((*[2]uintptr)(unsafe.Pointer(&words[0])), n)` or `unsafe.Slice(&a, 1)`, are each a window
on the storage of the array the pointer names, and on what follows it there (golib's `ArrayElements`). Every store of a whole
element writes into the element's storage, so it reaches `words` or `a` as in Go. A pointer whose array has no such storage (C
memory, a number read as an array, an array held inline in a struct, a defined array type over elements) is still refused by name.
Guarded by the behavioral `UnsafeSliceOfArrays` and GolibTests' `UnsafeSliceOneElementTests`.
<!-- 2026-12-26 (P1, claude/p1-jan-x-sys-auxv); refused by name before it. -->

Every other pointer names its storage by address: a heap box, a struct field, or a REINTERPRETING pointer that neither
window takes. The box that holds the storage still says how many bytes follow the address
(`IHeldStorage.HeldBytesFrom`), and the slice is a native window over them, anchored on that box, as the array-pointer
view doors' is. A length past the storage, and a pointer whose storage cannot be held still, are refused by name. There
is no copy: it lost every write through the slice, and past the storage's end it read whatever object came next.
Guarded by `UnsafeSliceArrayPointer` and GolibTests `UnsafeSliceArrayPointerTests`.

The snapshot this arm once took for every reinterpreting pointer is why
`crypto/internal/fips140/subtle/xor_generic.cs` is **hand-owned**
(`[module: GoManualConversion]`). Its word-at-a-time loop reinterprets the byte slices as
`[]uintptr` —

```go
func words(x []byte) []uintptr {
	return unsafe.Slice((*uintptr)(unsafe.Pointer(&x[0])), uintptr(len(x))/wordSize)
}
```

— which the converted form then snapshotted, so for every length that is a multiple of 8 the XOR
went to a detached buffer and `dst` stayed untouched, while other lengths landed only their trailing
`n % 8` bytes. The hand-owned file does the same reinterpret the managed way,
`MemoryMarshal.Cast<byte, ulong>` over the slices' own spans — a genuine aliasing view, so the word
writes land in place. It keeps Go's word-at-a-time behavior (and with it the performance contract
crypto/cipher's CTR and GCM modes depend on) and drops only Go's `supportsUnaligned`/`aligned` gate,
which exists for architectures whose unaligned word loads fault. (crypto/subtle's own suite covers it,
over the full 1..1024 × 8 × 8 × 8 alignment matrix.) <!-- validated 7/7, no disclosures -->


## A reinterpret of a MANAGED pointer aliases the box — it never round-trips through the address
The section above is about a pointer whose source genuinely *is* an address. The mirror case is
`(*U)(unsafe.Pointer(p))` where `p` is an ordinary Go pointer `*T` — the shape `reflect` uses to view
one struct as another (`toRType`: `(*rtype)(unsafe.Pointer(t))`). Both pointee types are managed, so
there is no native memory anywhere in the expression, so it must not route through the raw-address
seam:

<!-- illustration: not converter output -->
```csharp
return (ж<view>)(uintptr)(new @unsafe.Pointer(Ꮡh));   // through the address: unsound
return Ꮡh.Reinterpret<header, view>();                // the emission: aliases the box
```

The address form is **not merely indirect, it is unsound**. golib's `implicit operator uintptr(ж<T>)`
ends in `fixed (void* ptr = &value.Value) return (uintptr)ptr;` — `fixed` pins only for the duration
of its own statement. The address escapes it, and `(ж<U>)(uintptr)` then builds a *native-backed* box
holding no reference to the source. The derived pointer therefore neither keeps its pointee alive nor
survives the collector moving it. Consumed immediately it happens to work; **retained**, it dangles,
and the read comes back silently wrong once another allocation reuses the address.

That is exactly what `reflect` does — `canonType` caches the reinterpreted `rtype` for process
lifetime — so after enough heap churn `TypeOf(x).Kind()` would report `Invalid` mid-process, which
inverts `fmt.Sprint`'s "space only between two non-strings" rule.
<!-- See [`docs/phase4/FINDING-managed-box-uintptr-lifetime.md`](../phase4/FINDING-managed-box-uintptr-lifetime.md) (internal record, unlinked 2026-10-26, OQ-1). -->

The golib extension `Reinterpret<T, TDst>()` decides by **provenance first**:

| Source pointer | Result |
|---|---|
| A nil box, or a plain `null` reference (both are Go's nil pointer) | `ж<TDst>.NilBox` — Go's `(*U)(unsafe.Pointer((*T)(nil))) == nil` |
| Aliases a NATIVE address (`m_nativeAddr` — a Win32 API's returned block) | the same address; the interop contract above is untouched |
| Owns MANAGED storage, and the reinterpret is representable (below) | a box aliasing that storage, through ж's existing struct-field-ref kind |
| Anything else | the pre-existing address route |

The managed arm recomputes its `ref` from a live object reference on every access
(`Unsafe.As<T, TDst>(ref …ValueSlot)`), so it is GC-safe and needs no pin. It composes through the
field-ref and array-element reference kinds — a reinterpret of `&s.f` or `&a[i]` aliases the real
storage rather than a copy — and two reinterprets of one box compare equal, as Go requires (ж
equality compares the source object plus the accessor, and the accessor is a static method).

It is an **extension method on `ж<T>?`**, which is what lets a `null` source be tolerated at all: a
zero-valued pointer field is a plain `null`, and an instance call on it throws where Go yields nil.
That is why the emission carries both type arguments.

**Why the managed arm is gated.** Go's rule for `(*TDst)(unsafe.Pointer(p))` is that `TDst` is no
larger than `T` and the two share an equivalent layout — but that rule cannot be inherited, because a
go2cs surrogate's C# layout is not its Go layout: a Go `[2]byte` is 2 bytes while `array<byte>` is a
single reference to a backing store, a Go `string` is 16 bytes while `@string` is 8, a Go `[]byte` is
24 while `slice<byte>` is 32. A **valid** Go reinterpret can therefore become an oversized
`Unsafe.As` that reads past the value slot into the box's own private fields and materializes a
*fabricated managed reference* — a CLR type-safety break, strictly worse than the contained
wrong-read the address route gives. So the alias is taken only where it is demonstrably safe: both
pointees value types; the destination fits inside the source; and either neither type contains
managed references, or the two are layout-compatible in the senses the converter generates (the same
type, a single-field wrapper over the other — Go's struct-embedding idiom and the generated
named-type wrappers — or an identical recursive field-type sequence, each looked at inside such a
wrapper: `(*types.Term)(unsafe.Pointer(t))` over another struct of `types.Term`'s fields, with
`type Term term` in go/types). Everything else falls back to
the address route, so the change is additive: where it does not apply, behavior is exactly what it
was. (Guarded by `StructViewOfDefinedStruct`, values vs Go, and GolibTests' `ReinterpretClrFieldOrderTests`.)

This mirrors **Go's own rule** on the other axis too: a pointer obtained through `unsafe.Pointer` is a
real reference the collector tracks, while a `uintptr` is a number that does not keep its referent
alive — so an arithmetic-derived source (`(*U)(unsafe.Pointer(uintptr(p) + off))`) keeps the address
route.

What this deliberately does **not** cover: Go's prefix-downcast idiom, where the runtime allocates a
larger struct, hands out a pointer to its embedded header, and casts back
(`(*structType)(unsafe.Pointer(t))` with `t` a `*abi.Type`). In Go the larger allocation is really
there; in the managed model a `ж<abi.Type>` holds only an `abi.Type`, so there is nothing behind it
to downcast to. Those sites keep the address route and remain the raw-metal class — which is why the
two of them that converted code actually *reaches*, `abi.Type.StructType()` and `ArrayType()`, are
hand-owned and SYNTHESIZED instead (see
[*`abi.Type`'s SPECIALIZATIONS are synthesized, not downcast*](manual-conversions.md#abitypes-specializations-are-synthesized-not-downcast--structtype--arraytype)).

Emission detail: the peeling is shared with the identity-reinterpret elision
(`pointerConversionSource` — it unwraps an optional `abi.NoEscape`/`noescape` wrapper and an
`unsafe.Pointer(p)` *conversion*, but never a function that merely returns `unsafe.Pointer`, e.g.
`mallocgc`). Identical element types stay the identity elision described above; differing element
types are the genuine reinterpret. The interception sits at the **two points that emit the address
route** — the conversion path and the regular-call path, since `(*U)(unsafe.Pointer(…))`
mis-classifies as a non-conversion and reaches only the latter — deliberately *not* upstream with the
identity elision: the re-box routes above render their own conversions correctly, and diverting them
breaks named ARRAY wrappers, whose lazily-materialized backing store a storage reinterpret bypasses.

**A source that is itself a pointer conversion is parenthesized.** In
`(*int8)(unsafe.Pointer((*int32)(up)))` the source `(*int32)(up)` is itself a conversion. The emission
wraps such a source the way other member accesses on a conversion are wrapped
(`parenthesizeConversionBase`), so the reinterpret applies to the converted pointer:
<!-- history: when this rule was written the source rendered as a C# cast, and a cast binds looser than
member access: written bare, `(ж<int32>)(uintptr)(up).Reinterpret<int32, int8>()` applied `.Reinterpret`
to `up`, an `unsafe.Pointer`, and did not compile (CS1929). Since 2026-11-14 the source renders as a call,
`@unsafe.Pointer.To<int32>(up)`, and the parentheses are kept. -->

<!-- source: src/tests/Behavioral/NestedPointerConversionReinterpret/main.cs:13 -->
```csharp
var q = (@unsafe.Pointer.To<int32>(up)).Reinterpret<int32, int8>();
```

(Guarded by the `NestedPointerConversionReinterpret` behavioral output test: it reads and writes
through the `int8` view, checks the write in the `int32`, and reads a `uint16` view of the same bytes.)

**A pointer-to-ARRAY target is excluded at the CONVERTER, not at the golib gate.** For
`(*[N]T)(unsafe.Pointer(p))` the interception can only ever lose. golib never takes the managed arm
for it — `array<U>` is an 8-byte struct holding a backing-store *reference*, so it fails the size
gate against any smaller pointee and the reference gate against any numeric one, and `Reinterpret`
falls straight through to the address route it was meant to replace. But the address route's **text**
was not inert when this was measured: a slice-of-pointer-cast fusion in `convSliceExpr` keyed on a leading
`(ж<…>` to lower `(*[N]T)(ptr)[:n]` into a `slice<T>` over a `ReadOnlySpan<T>` of the pointed-to memory (the
view doors replaced it, and it is retired). Emitting `Reinterpret` defeats the match and
leaves `(~box).slice(…)` over an `array<T>` whose backing reference was read out of the **pointee's
data**: a fabricated managed reference, i.e. an `AccessViolationException` that kills the process
rather than the contained wrong read the address route gives. Measured end to end on
`internal/syscall/windows/registry.GetStringValue` — the read behind `time.initLocalFromTZI` and
`mime.initMimeWindows`, so essentially every Windows program that formats a local time or looks up a
MIME type: same probe, `Windows 10 Pro` before and a hard fault after. `pointerReinterpretManagedSource`
therefore returns nil for an array-underlying target, keeping the address-route emission, fused
or not. (`reparse_windows.path()` → `os.Readlink`, registry `Get`/`SetStringValue`, `os/user`, and
`reflect.gcSlice` were on that route; further corpus sites were already on the address route and
were unchanged. <!-- registry ×4; 17 further corpus sites --> The same-element-type members of this
shape take the element-aliasing `AliasPointer` route — *An element pointer reinterpreted as an
array pointer ALIASES the element's storage*, above.)
Since 2026-11-15 the slice on that address route is no longer a span: it is
[a view door](#a-slice-taken-through-ntp-aliases-the-memory-p-names-the-view-doors), which takes the pointer
itself and aliases the memory. The exclusion stands for the same reason: a door needs the pointer, not a
reinterpreted box.

(Guarded by the `ReinterpretPointerLifetime` behavioral output test — an aliasing case, plus a
lifetime case whose reinterpreted pointer is the only surviving reference across heavy allocation
churn; before the fix it printed `lifetime: true false false` against Go's `true true true`. The
gate's fallback is guarded by `FixedArrayBufferPointer`, whose fixed-array pin must survive, and the
array-target exclusion by `PointerCastSliceReinterpret`, an output test over the NON-IDENTITY
pointer-cast slice that `PointerCastSliceRange` explicitly defers to "the stdlib exercises that
shape" — which is exactly how the fabrication reached the corpus untested.)

## A slice taken through `(*[N]T)(p)` ALIASES the memory p names: the view doors
Go's `(*A)(p)[lo:hi]`, with `A` an array type and `p` an `unsafe.Pointer` (or a defined type over one, such as
`type Pointer unsafe.Pointer`), is a slice of the memory `p` names. Nothing is copied: a write through the slice is a write to that memory. The idiom is how C-shaped Go
reaches memory by address. modernc.org/libc declares `type RawMem [1<<50 - 1]byte`, an array far larger than
any memory, only to cut slices from it, and its `memcpy` is one `copy` between two such slices:

<!-- source: src/tests/Behavioral/ArrayPointerViewDoors/main.go:81 -->
```go
		copy((*RawMem)(unsafe.Pointer(dest))[:n:n], (*RawMem)(unsafe.Pointer(src))[:n:n])
```
<!-- source: src/tests/Behavioral/ArrayPointerViewDoors/main.cs.target:64 -->
```csharp
        copy(@unsafe.Pointer.View<byte>((@unsafe.Pointer)dest, 0, n, n, 1125899906842623), @unsafe.Pointer.View<byte>((@unsafe.Pointer)src, 0, n, n, 1125899906842623));
```

The conversion and the slice are emitted together as one call of a **view door** on `@unsafe.Pointer`
(`src/core/unsafe/unsafe.cs`). The door takes the pointer itself, the bounds as written, and the array's
length `N` as a constant (`1125899906842623` is `1<<50 - 1`). `N` is only a bound: nothing of length `N` is
allocated or spanned.

| Go | C# |
|---|---|
| `(*A)(p)[lo:hi]` | `@unsafe.Pointer.View<E>(p, lo, hi, N)` |
| `(*A)(p)[lo:hi:max]` | `@unsafe.Pointer.View<E>(p, lo, hi, max, N)` |
| `(*A)(p)[lo:]` | `@unsafe.Pointer.View<E>(p, lo, N)` |
| `copy((*A)(p)[lo:], src)` | `@unsafe.Pointer.CopyInto<E>(p, lo, N, src)` |
| `copy(dst, (*A)(p)[lo:])` | `@unsafe.Pointer.CopyFrom<E>(dst, p, lo, N)` |

`E` is the array's element type, also for a named array (`byte` for `RawMem`). A door does what Go does, in
Go's order: the nil check, then the bounds against `N` with Go's own slice panics for an array, then the view.
The length is taken at full width and refused by name past what a slice can hold.

**The open form.** `(*RawMem)(p)[:]` has a length no slice can hold. Go only writes it under `copy`, which
takes the other operand's length, so `copy` with an open view on either side is its own door and no slice of
length `N` is ever built:

<!-- source: src/tests/Behavioral/ArrayPointerViewDoors/main.go:107 -->
```go
	c = copy((*RawMem)(unsafe.Pointer(p))[:], wd)
```
<!-- source: src/tests/Behavioral/ArrayPointerViewDoors/main.cs.target:87 -->
```csharp
    c = @unsafe.Pointer.CopyInto<byte>((@unsafe.Pointer)p, 0, 1125899906842623, wd);
```
<!-- source: src/tests/Behavioral/ArrayPointerViewDoors/main.go:120 -->
```go
	c = copy(v, (*RawMem)(unsafe.Pointer(q))[:])
```
<!-- source: src/tests/Behavioral/ArrayPointerViewDoors/main.cs.target:98 -->
```csharp
    c = @unsafe.Pointer.CopyFrom<byte>(v, (@unsafe.Pointer)q, 0, 1125899906842623);
```
A string source has its own overload, so the literal stays a `u8` span
(`@unsafe.Pointer.CopyInto((@unsafe.Pointer)p, 2, 1125899906842623, "lo"u8)`). Away from `copy`, an open
form of an array small enough to exist is the whole array from its low bound, `View<E>(p, lo, N)`.

**What the view is** depends on what `p` points to, and the door decides at run time:

- **An element of a Go array or slice of `E`, or a Go array of `E` named by its own address:** a managed
  window on that array. Writes reach it and nothing has to be held still. Its capacity ends where the Go
  array ends, and a view or a copy that would pass that end is refused by name, because the managed array is
  all the storage there is.
- **C memory, or a number that carries no pointer:** a native window over the address, with Go's capacity
  `N - lo`. Nothing knows where such memory ends, as in Go.
- **An address inside a Go value** (`unsafe.Add` over a pointer to the value, pointer arithmetic written in one
  expression, or an element of a view of the value): the pointer carries the value it was derived from, and the
  view is a native window from that address to the end of the value's storage, held still as in the next case.
  A view or a copy that would pass that end is refused by name, and so is an address before the value or past
  its end, where Go would read or write whatever lies there.
- **Any other Go value its pointer can hold still** (a number, a struct of numbers, an array of another
  element type, a named array by its own address): a native window over the value's own bytes. Taking the
  value's address pins it, and the view keeps the box that owns the pin, so the value stays where it is for
  as long as any slice cut from the view lives. Writes reach the value. The window ends where the value's
  storage ends, and a view or a copy that would pass that end is refused by name. This is what lets C-shaped
  code `memcpy` into a Go variable: sqlite seeds its random number state that way.
- **A Go value nothing can hold still** (it holds a reference): a copy of the elements read at the pointer. A
  read is exact; a write would not reach the value, so a `copy` door refuses such a destination by name
  instead of losing the write. An array assigned whole after its address was taken is answered the same way
  when the view is of another element type: the address is of the elements the array had, and no window is
  cut over them.
<!-- 2026-11-15, the review of V2 (docs/phase4/DESIGN-array-pointer-doors.md section 13): the interior-address
case was a window with Go's capacity until fix 2, and the assigned-array case a window on the old elements until
fix 1. That a whole assignment gives an array new elements at all is the BOARD's row of the same date. -->

**What keeps its own emission.** The door replaces one emission, the slice built from a span over the
pointer cast to a number, which copied. A conversion that another rule already renders whole keeps that
rule: a conversion back to the pointer's own type slices the box; two array types of one shape are
[the managed reinterpret](#a-reinterpret-of-a-managed-pointer-aliases-the-box--it-never-round-trips-through-the-address);
a same-element view of an unnamed array is `array<T>.AliasPointer`; and a view of one field's bytes is
[the field view](#the-bytes-of-one-field-through-ntunsafepointerpf-the-field-view),
`@unsafe.ArrayPointer<T>.Of(field, N)`. No operand keeps the copying span; the span is retired. A slice over an
`unsafe.Pointer` operand (its underlying type, so a defined `type P unsafe.Pointer` too) that no door takes and no
other rule renders is refused by name at the site: an element that holds a reference with "over a managed element has
no managed aliasing pair", and any other with "cannot share its operand's memory". Any other operand is not a view
of raw memory and slices as ordinary Go: a slice, `(*[8]byte)(s)[2:6]` (Go 1.17's slice-to-array-pointer conversion,
which aliases `s`), or a defined pointer type, `type BP *[8]byte`, whose `(*[8]byte)(bp)[lo:hi]` slices the array
`bp` points to (over a named array, `type BPA *A8`, `(*A8)(bpa)[lo:hi]` is `((ж<A8>)(bpa)).Value[lo..hi]`, the cast
parenthesized before the wrapper member). The refused operand is a `FromRef` mint, whose address is true for one statement only, so a window over it would
outlive the statement that made it true. No Go operand reaches that refusal today: a pointer receiver, the last one, mints from its own box (see *A pointer receiver
inside its own method*), so `internal/abi`'s `Methods` and `ExportedMethods` take the view door. A function whose spans all became doors
no longer needs the `unsafe` modifier and loses it.
<!-- history: until W12 (2026-12-09) a FromRef operand kept the copying span, and the doors admitted only the
basic unsafe.Pointer, so a slice with a high bound over a defined pointer type took the span and did not build
(CS0030: no conversion from the wrapper to uintptr). A defined pointer type's view, `(*[8]byte)(bp)[lo:hi]` with
`type BP *[8]byte`, took the span too, compiled, and copied (a lost write). Behavioral row:
NamedUnsafePointerArrayView, which also holds the slice operand `(*[8]byte)(b)[2:6]` (P3's review of the first W12
cut found it refused there). A defined pointer to a named array, `type BPA *A8`, copied the same way, and its open
slice `(*A8)(bpa)[:]` did not build: `.Value` bound to the operand inside the cast (CS0030). The first W12 fold cured
the copy but left the cast unparenthesized; P3's NIT asked for the pin, and the C# compile found it. -->
<!-- Guard of the parentheses: arrayPointerViewDoor_test.go controls 13 (`definedNamedPointer`, both forms) and
NamedUnsafePointerArrayView's bpa arms; the helper is convSliceExpr.go sliceReceiver. -->
<!-- history: until 2026-11-15 every form here was `new slice<E>(new ReadOnlySpan<E>((E*)(uintptr)p + lo, n))`,
a COPY: a write through the slice never reached the memory, the open form built nothing usable, and a named
array was read as a managed wrapper out of C memory. Design and measurements:
docs/phase4/DESIGN-array-pointer-doors.md. -->

Guarded by: the behavioral program `ArrayPointerViewDoors` (native pages from `syscall.Mmap` and Go memory,
written through a view and read back from the memory, against Go); `ArrayPointerViewDoorTests` in
GolibTests, whose `TenThousandRoundsOfWriteCollectReadKeepEveryViewOnItsValue` holds the pinned case across
forced compacting collections, whose `WithoutItsAnchorTheSameWindowDoesNotKeepTheValue` is its control, and
whose `AViewAtAnAddressInsideAGoValueEndsWhereTheValueEnds` and its three siblings hold the interior address; the
converter's `TestArrayPointerViewDoorReplacesTheCopyingSpan`, one arm per form and one control per route that keeps
its own emission; the behavioral program `NamedUnsafePointerArrayView`, every array use through a defined pointer
type against Go; and repoguard's `TestArrayPointerViewDoors`, which refuses any copying span in the corpus and a
`FromRef` mint at a door.

## An index, an element's address or a whole array through `(*[N]T)(p)` reaches the memory p names: the element doors
Go's `(*A)(p)[i]`, with `A` an array type and `p` an `unsafe.Pointer`, is the element at `p + i*size`. No array
of type `A` has to exist there: C-shaped Go uses an array type as a way to index memory. modernc.org/libc
stores a terminator at an index of its `RawMem`, and sqlite indexes small unnamed arrays through the helper
its generator writes for turning a number into a pointer (`ptr` below):

<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:92 -->
```go
	(*RawMem)(unsafe.Pointer(p))[len(wd)] = 0
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:82 -->
```csharp
    @unsafe.Pointer.ElementRef<byte>((@unsafe.Pointer)p, len(wd), 1125899906842623) = 0;
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:107-108 -->
```go
	(*[4]int32)(ptr(p))[1] = 7
	fmt.Println("store, then read        :", (*[4]int32)(ptr(p))[1], (*[4]int32)(ptr(p))[0], peek(p, 8))
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:95-99 -->
```csharp
    @unsafe.Pointer.ElementRef<int32>(ptr(p), 1, 4) = 7;
    var evalᴛ2 = ptr(p);
    var evalᴛ3 = ptr(p);
    var evalᴛ4 = peek(p, 8);
    fmt.Println("store, then read        :", @unsafe.Pointer.ElementRef<int32>(evalᴛ2, 1, 4), @unsafe.Pointer.ElementRef<int32>(evalᴛ3, 0, 4), evalᴛ4);
```

The conversion and the form applied to it are emitted together as one call of an **element door** on
`@unsafe.Pointer` (`src/core/unsafe/unsafe.cs`). The door takes the pointer itself and the array's length `N`
as a constant. As with [the view doors](#a-slice-taken-through-ntp-aliases-the-memory-p-names-the-view-doors),
`N` is only a bound, and no box of the whole array is made.

| Go | C# |
|---|---|
| `(*A)(p)[i]` | `@unsafe.Pointer.ElementRef<E>(p, i, N)` |
| `(*[2]uintptr)(p)[i]`, read for its value | `@unsafe.Pointer.ElementValue(p, i, 2)` |
| `&(*A)(p)[i]` | `@unsafe.Pointer.Element<E>(p, i, N)` |
| `*(*A)(p)`, read for its value | `@unsafe.Pointer.LoadArray<E>(p, N)` |
| `*(*A)(p) = v` | `@unsafe.Pointer.StoreArray<E>(p, N, v)` |

`E` is the array's element type, also for a named array. Each door does what Go does, in Go's order: the nil
check, then the index against `N` with Go's index panic, then the element.

**A pointer to an array longer than any .NET array.** bbolt holds a mapped file as `data *[0xFFFFFFFFFFFF]byte`. No `array<byte>` of
that length exists, so `data[i]` is `data.ElementRef(i)` and not `data.Value[i]`, whatever `data` was bound to; `data[i:j]` is a
window of any length over the file. `MappedOverTwoGB` holds both.

**The index is a location.** `ElementRef` answers a `ref E`, so a read, a store, a compound assignment, an
increment and a field of a struct element are all the one emitted form:

<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:111-113 -->
```go
	(*[4]int32)(ptr(p))[1] += 3
	(*[4]int32)(ptr(p))[1]++
	(*[4]int32)(ptr(p))[2] |= 0x0102
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:101-103 -->
```csharp
    @unsafe.Pointer.ElementRef<int32>(ptr(p), 1, 4) += 3;
    @unsafe.Pointer.ElementRef<int32>(ptr(p), 1, 4)++;
    @unsafe.Pointer.ElementRef<int32>(ptr(p), 2, 4) |= (int32)(0x0102);
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:138 -->
```go
	(*[3]pair)(ptr(p))[1].a = 5
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:128 -->
```csharp
    @unsafe.Pointer.ElementRef<pair>(ptr(p), 1, 3).a = 5;
```

**The address of an element** is a pointer to `E`, `ж<E>`, from `Element`. A store through it reaches the
memory, and it can be converted and advanced like any other pointer:

<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:130-131 -->
```go
	e := &(*[4]int32)(ptr(p))[2]
	*e = 9
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:120-121 -->
```csharp
    var e = @unsafe.Pointer.Element<int32>(ptr(p), 2, 4);
    e.Value = 9;
```

**A whole array** is loaded as a new Go array value, a copy of the `N` elements, and stored by copying `N`
elements to where the pointer points. A named array is loaded as its own type, and its value is stored as it
is:

<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:156 -->
```go
	*(*[4]byte)(ptr(q + 4)) = *(*[4]byte)(ptr(p))
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:143 -->
```csharp
    @unsafe.Pointer.StoreArray<byte>(ptr(q + 4), 4, @unsafe.Pointer.LoadArray<byte>(ptr(p), 4));
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:177-178 -->
```go
	*(*sixteen)(ptr(nm)) = id
	back := *(*sixteen)(ptr(nm))
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:165-166 -->
```csharp
    @unsafe.Pointer.StoreArray<byte>(ptr(nm), 16, id);
    var back = (nativeMemory_sixteen)@unsafe.Pointer.LoadArray<byte>(ptr(nm), 16);
```
`sixteen` is declared inside the Go function `nativeMemory` as `type sixteen [16]byte`, so its C# name carries
the function's.

**What the element is** depends on what `p` points to, and the door decides at run time. The cases are the
view doors', for one element:

- **An element of a Go array or slice of `E`, or a Go array of `E` named by its own address:** that array's
  element. An index past the end of the Go array is refused by name.
- **C memory, or a number that carries no pointer:** the element at the address. The index form allocates
  nothing here: it is a reference computed from the number.
- **An address inside a Go value, or any other Go value its pointer can hold still** (a number, a struct of
  numbers, an array of another element type): the element's bytes inside the value, which is held still for
  as long as the element's pointer lives. An index past the end of the value's storage is refused by name.
- **A Go value nothing can hold still** (it holds a reference): the index and the address answer what Go's own
  definition of the form answers through the pointer conversion, `(*E)(unsafe.Add(p, i*size))`. A whole load is
  an exact copy. A whole store would land in a copy, so it is refused by name instead of lost.

**The length is the type's.** Go answers `len` and `cap` of `*(*A)(p)` and of `(*A)(p)` from the type `A`
and evaluates nothing, so the emission is the constant, whatever the address holds. A range over the
dereference that reads only the index runs `N` rounds the same way:

<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:268 -->
```go
	fmt.Println("len, cap Go, 64 behind  :", len(*(*[4]byte)(g)), cap(*(*[4]byte)(g)), cap((*[4]byte)(g)))
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:247 -->
```csharp
    fmt.Println("len, cap Go, 64 behind  :", /* len(*(*[4]byte)(g)) */ (nint)4, /* cap(*(*[4]byte)(g)) */ (nint)4, /* cap((*[4]byte)(g)) */ (nint)4);
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:274 -->
```go
	for i := range *(*[4]byte)(g) {
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:254 -->
```csharp
    foreach (var i in range(/* *(*[4]byte)(g) */ 4)) {
```
Where Go does evaluate the dereference it is a load: a range that reads the values ranges a copy of the
array, and an operand with a call in it runs the call once.

<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:291 -->
```go
	for _, b := range *(*[4]byte)(g) {
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:271 -->
```csharp
    foreach (var (_, b) in range(@unsafe.Pointer.LoadArray<byte>(g, 4))) {
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:270 -->
```go
	fmt.Println("len with a call         :", len(*(*[4]byte)(ptr(p))))
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:249 -->
```csharp
    fmt.Println("len with a call         :", len(@unsafe.Pointer.LoadArray<byte>(ptr(p), 4)));
```
The conversion itself, ranged for its values, is different again: Go reads each element through the pointer
as the loop reaches it, so a store in the body is seen. That is a view, and the range takes the view door over
the array's `N` elements:

<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.go:313 -->
```go
	for i, b := range (*[4]byte)(g) {
```
<!-- source: src/tests/Behavioral/ArrayPointerElementDoors/main.cs.target:290 -->
```csharp
    foreach (var (i, b) in range(@unsafe.Pointer.View<byte>(g, 0, 4, 4))) {
```

**What keeps its own emission.** The doors replace one emission: the box of the whole array made from the
pointer, `@unsafe.Pointer.To<array<E>>(p)`, and its `.Value`. A conversion that another rule already renders
whole keeps that rule, as it does under a slice: a conversion back to the pointer's own type, two array types
of one shape, a same-element view of an unnamed array, and a view of one field's bytes. An element that
holds a reference (a pointer, a string, an interface, or an element that is itself an array) keeps the box of
the whole array: memory that is no Go array of that type has no such elements to hand out. That box is made
with the array's lengths, `@unsafe.Pointer.ToArrayOf<E>(p, N)`, as the next section says. A `FromRef` mint as
the operand keeps the box too, because its address is true for one statement only. And a conversion that is
kept (bound to a variable, passed or returned) is still the pointer conversion: the doors take the forms
applied to the conversion directly.
<!-- history: until 2026-11-15 every form here was `(@unsafe.Pointer.To<array<E>>(p)).Value[i]`, `.at<E>(i)`,
`~@unsafe.Pointer.To<array<E>>(p)` or a store to its `.Value`. Over C memory each was refused by name ("cannot
view native memory as array<...>"), and a named array was read as a managed wrapper out of the memory. `len` of
the dereference answered the length of whatever array was behind the address. Design and measurements:
docs/phase4/DESIGN-array-pointer-doors.md section 16. -->

Guarded by: the behavioral program `ArrayPointerElementDoors` (native pages from `syscall.Mmap`, Go arrays by
their number and Go values of another type, each form stored through and read back from the memory, against
Go); `ArrayPointerElementDoorTests` in GolibTests, whose `AnIndexedLoopOverNativeMemoryAllocatesNothing`
holds the index over C memory at no allocation per access and whose `TheAddressOfAnElementOfAGoValueKeepsTheValue` holds
the pinned case across a collection; the converter's `TestArrayPointerElementDoorReplacesTheWholeArrayBox`,
one arm per form and one control per route that keeps its own emission; and repoguard's
`TestArrayPointerViewDoors`, which refuses a `FromRef` mint at any door.

## A pointer to an array converted to a pointer to a shorter array

`(*[16]byte)(unsafe.Pointer(&k))` with `k` a `[32]byte` is 16 long in Go for `len(*v)`, `v[:]`, a range, a copy and a
store, and it is `k`'s own address. `array<E>` is one C# type for every length, so the conversion takes N:
`@unsafe.Pointer.ToArray<byte>(p, 16)`, and for an element that holds a reference, or is an array,
`@unsafe.Pointer.ToArrayOf<E>(p, N, …)` with the lengths of the arrays inside after N. golib answers the pointer
itself where the lengths agree, and otherwise a pointer over the first N elements. A pointer to an array is where its
elements start, so two such pointers are equal and one map key, and converting back to the longer array gives a pointer
equal to the source. A store of a whole array writes N elements and leaves the others.

<!-- source: src/tests/Behavioral/NilArrayPointerFromUnsafePointer/main.go:44-45 -->
```go
	strs := (*[2]string)(np)
	nested := (*[2][3]int32)(np)
```
<!-- source: src/tests/Behavioral/NilArrayPointerFromUnsafePointer/main.cs.target:38-39 -->
```csharp
    var strs = @unsafe.Pointer.ToArrayOf<@string>(np, 2);
    var nested = @unsafe.Pointer.ToArrayOf<array<int32>>(np, 2, 3);
```

An array inside an array has storage of its own in go2cs, so no pointer can read `[2][3]byte` as `[3][2]byte` or as
`[6]byte`, or a `[][3]byte` as a `[][2]byte`. Such a pointer keeps the address, compares and converts back like Go's,
and refuses by name at its first read or write.

Guarded by the behavioral program `ArrayPointerShorterView` and, for the refusals, by GolibTests
`ArrayPointerLengthTests`; the emission by `TestKeptArrayDoorIndexesThroughElementRef`.

## The bytes of one field through `(*[N]T)(unsafe.Pointer(&p.f))`: the field view

Go reads and writes the bytes of one field by converting the field's address to a pointer to an array of
another element type: the two bytes of a port, the two halves of a 64-bit word. The converter emits the
field view, `@unsafe.ArrayPointer<T>.Of(field, N)`, which names the field once, as the Go line does. An index
of the view is `ElementRef`, a reference to the element in place, so a read, a store, a compound assignment
and `++` are each one expression:

<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.go:37-48 -->
```go
func directRead(h *hdr) byte {
	return (*[2]byte)(unsafe.Pointer(&h.port))[1]
}

func directWrite(h *hdr, v byte) {
	(*[2]byte)(unsafe.Pointer(&h.port))[0] = v
}

func directOpAssign(h *hdr) {
	(*[2]byte)(unsafe.Pointer(&h.port))[1] += 2
	(*[2]byte)(unsafe.Pointer(&h.port))[1]++
}
```
<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.cs.target:19-30 -->
```csharp
internal static byte directRead(ж<hdr> h) {
    return @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2).ElementRef(1);
}

internal static void directWrite(ж<hdr> h, byte v) {
    @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2).ElementRef(0) = v;
}

internal static void directOpAssign(ж<hdr> h) {
    @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2).ElementRef(1) += 2;
    @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2).ElementRef(1)++;
}
```

`h.Ꮡport` is the address of the field, Go's `&h.port`. A view bound to a local is the same call, and the
local indexes through `ElementRef` too. This is the step `runtime`'s `cheaprand` takes on a 32-bit target:

<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.go:95-102 -->
```go
func localWord(h *hdr) uint32 {
	t := (*[2]uint32)(unsafe.Pointer(&h.word))
	s1, s0 := t[0], t[1]
	s1 ^= s1 << 17
	s1 = s1 ^ s0 ^ s1>>7 ^ s0>>16
	t[0], t[1] = s0, s1
	return s0 + s1
}
```
<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.cs.target:74-81 -->
```csharp
internal static uint32 localWord(ж<hdr> h) {
    var t = @unsafe.ArrayPointer<uint32>.Of(h.Ꮡword, 2);
    var (s1, s0) = (t.ElementRef(0), t.ElementRef(1));
    s1 ^= (uint32)((s1 << 17));
    s1 = s1 ^ s0 ^ s1 >> 7 ^ s0 >> 16;
    (t.ElementRef(0), t.ElementRef(1)) = (s0, s1);
    return s0 + s1;
}
```

The address of an element is `.at<T>(i)` and a slice of the view is `.slice(...)`, both over the same bytes.
`len` of the view is the constant `N`.

**The whole array through the view.** The view has no array value of its own: Go's `*[N]T` there points at
bare elements. A form that needs all N elements goes through the elements. A dereference read as a value is
`Load`, which copies the N elements into a new array, as Go's `*p` copies. A store through the dereference is
`Store`, which writes the N elements in place:

<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.go:131-137 -->
```go
// The load is a copy: a store through the view after it does not reach it.
func wholeIsACopy(h *hdr) (byte, byte) {
	p := (*[2]byte)(unsafe.Pointer(&h.port))
	a := *p
	p[0]++
	return a[0], p[0]
}
```
<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.cs.target:109-114 -->
```csharp
internal static (byte, byte) wholeIsACopy(ж<hdr> h) {
    var p = @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2);
    var a = @unsafe.ArrayPointer<byte>.Load(p);
    p.ElementRef(0)++;
    return (a[0], p.ElementRef(0));
}
```

<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.go:157-160 -->
```go
func wholeStoreLocal(h *hdr, v [2]byte) {
	p := (*[2]byte)(unsafe.Pointer(&h.port))
	*p = v
}
```
<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.cs.target:140-145 -->
```csharp
internal static void wholeStoreLocal(ж<hdr> h, /*[2]*/ array<byte> v) {
    v = v.Clone();

    var p = @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2);
    @unsafe.ArrayPointer<byte>.Store(p, v);
}
```

`v = v.Clone()` is the array parameter's own copy, as for any array passed by value. The load is taken in
every position that reads the value: the right side of an assignment or a declaration, a returned value, an
argument, an operand of `==`, an element or a field value of a composite literal, a sent value, and any of
these inside parentheses. A load is already a copy, so no `.Clone()` follows it.

A range over the view reads each element when its round comes, as Go's range over a pointer to an array
does, so it ranges the view's window, `p.slice()`. A range over the dereference ranges a copy that Go takes
before the first round, so it ranges a load. A store made inside the loop is seen by the first and not by
the second:

<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.go:185-215 -->
```go
// A range over a pointer to an array reads each element when its round comes.
func rangeValueSeesAStore(h *hdr) int {
	p := (*[2]byte)(unsafe.Pointer(&h.port))
	sum := 0

	for i, b := range p {
		if i == 0 {
			p[1] = 0x40
		}

		sum += int(b)
	}

	return sum
}

// A range over the dereference ranges a copy, taken before the first round.
func rangeDerefIsACopy(h *hdr) int {
	p := (*[2]byte)(unsafe.Pointer(&h.port))
	sum := 0

	for i, b := range *p {
		if i == 0 {
			p[1] = 0x50
		}

		sum += int(b)
	}

	return sum
}
```
<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.cs.target:168-196 -->
```csharp
internal static nint rangeValueSeesAStore(ж<hdr> h) {
    var p = @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2);
    nint sum = 0;

    foreach (var (i, b) in range(p.slice())) {
        if (i == 0) {
            p.ElementRef(1) = 0x40;
        }

        sum += (nint)b;
    }

    return sum;
}

internal static nint rangeDerefIsACopy(ж<hdr> h) {
    var p = @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2);
    nint sum = 0;

    foreach (var (i, b) in range(@unsafe.ArrayPointer<byte>.Load(p))) {
        if (i == 0) {
            p.ElementRef(1) = 0x50;
        }

        sum += (nint)b;
    }

    return sum;
}
```

The dereference of a view local, indexed or sliced, is the view's own element and window, with no copy:

<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.go:219-229 -->
```go
func derefIndex(h *hdr) byte {
	p := (*[2]byte)(unsafe.Pointer(&h.port))
	(*p)[0] = 0x77
	(*p)[1]++
	return (*p)[0]
}

func derefSlice(h *hdr) []byte {
	p := (*[2]byte)(unsafe.Pointer(&h.port))
	return (*p)[:1]
}
```
<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.cs.target:198-208 -->
```csharp
internal static byte derefIndex(ж<hdr> h) {
    var p = @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2);
    p.ElementRef(0) = 0x77;
    p.ElementRef(1)++;
    return p.ElementRef(0);
}

internal static slice<byte> derefSlice(ж<hdr> h) {
    var p = @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2);
    return p.slice(0, 1);
}
```

Go reads no memory for `len(*p)` or for a range that takes only the index, and both emit the constant:

<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.go:252-261 -->
```go
func derefUnread(h *hdr) int {
	p := (*[2]byte)(unsafe.Pointer(&h.port))
	n := len(*p) * 10

	for i := range *p {
		n += i
	}

	return n
}
```
<!-- source: src/tests/Behavioral/FieldViewOverGoStruct/main.cs.target:229-238 -->
```csharp
internal static nint derefUnread(ж<hdr> h) {
    var p = @unsafe.ArrayPointer<byte>.Of(h.Ꮡport, 2);
    nint n = /* len(*p) */ 2 * 10;

    foreach (var i in range(/* *p */ 2)) {
        n += i;
    }

    return n;
}
```

**What the view is** depends on where the struct is, and the helper decides at run time:

- **A struct in native memory** (a `sockaddr` libc returned, a struct laid over a byte slice): the bytes at
  the field's Go offset in that memory. The offset is resolved from the struct's Go layout, because the CLR
  may lay a converted struct out in another order.
- **A Go struct with no reference in it** (on the heap, a package variable, an element of a slice of such
  structs): the field's own bytes. Taking the view pins the struct, and the view keeps the box that owns the
  pin, so the struct stays alive and where it is for as long as the view or anything cut from it lives. The
  view ends where the struct's storage ends: a view longer than its field reads the fields after it, as Go
  does, and one that would pass the end of the struct is refused by name.
- **A Go struct that holds a reference** (a string, a pointer, a slice, or a fixed array, which converts to a
  managed array): the field's own bytes, found again at every access. Such a struct has no address, because
  the collector may move it and nothing can hold it still, so the view keeps the field's pointer and no
  address: element `i` is byte `i` times the element size of the field, read or written where the field is at
  that moment. A store through the view is a store to the field, the field's own accesses and the view's see
  each other, and a collection between a store and a read changes nothing. The view must fit inside its
  field, and the field must not be a struct that holds a reference; otherwise it is refused by name, as
  below. A field that is itself an array of numbers is storage of its own: the view is over that array, as
  for a struct with an address.

It is how `golang.org/x/sys` writes the port of a socket address: two bytes in network order, through a view
of the port field of a struct whose address field is an array.

<!-- source: src/tests/Behavioral/FieldViewOverReferenceStruct/main.go:24-29 -->
```go
type rawInet4 struct {
	family uint16
	port   uint16
	addr   [4]byte
	zero   [8]uint8
}
```
<!-- source: src/tests/Behavioral/FieldViewOverReferenceStruct/main.go:48-57 -->
```go
func encodePort(raw *rawInet4, port int) {
	p := (*[2]byte)(unsafe.Pointer(&raw.port))
	p[0] = byte(port >> 8)
	p[1] = byte(port)
}

func decodePort(raw *rawInet4) int {
	p := (*[2]byte)(unsafe.Pointer(&raw.port))
	return int(p[0])<<8 + int(p[1])
}
```
<!-- source: src/tests/Behavioral/FieldViewOverReferenceStruct/main.cs.target:31-40 -->
```csharp
internal static void encodePort(ж<rawInet4> raw, nint port) {
    var p = @unsafe.ArrayPointer<byte>.Of(raw.Ꮡport, 2);
    p.ElementRef(0) = (byte)(port >> 8);
    p.ElementRef(1) = (byte)port;
}

internal static nint decodePort(ж<rawInet4> raw) {
    var p = @unsafe.ArrayPointer<byte>.Of(raw.Ꮡport, 2);
    return ((nint)p.ElementRef(0) << 8) + (nint)p.ElementRef(1);
}
```

Over such a struct the view is equal to the field's pointer, as in Go: `unsafe.Pointer(p) ==
unsafe.Pointer(&raw.port)` is true, two views of one field are one pointer, and views of two fields or of two
structs are different pointers. A whole-array load and store go through the same helpers as over any root.

The field may be reached through more than one selection, and from a variable of any kind:

<!-- source: src/tests/Behavioral/FieldViewOverReferenceStruct/main.go:186-191 -->
```go
func (sa *sockInet4) sockaddr() {
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.port))
	p[0] = byte(sa.port >> 8)
	p[1] = byte(sa.port)
	sa.raw.addr = sa.addr
}
```
<!-- source: src/tests/Behavioral/FieldViewOverReferenceStruct/main.cs.target:160-167 -->
```csharp
internal static void sockaddr(this ж<sockInet4> Ꮡsa) {
    ref var sa = ref Ꮡsa.DerefOrNull();

    var p = @unsafe.ArrayPointer<byte>.Of(Ꮡsa.Ꮡraw.Ꮡport, 2);
    p.ElementRef(0) = (byte)(sa.port >> 8);
    p.ElementRef(1) = (byte)sa.port;
    sa.raw.addr.Assign(sa.addr);
}
```


**Scope.** The field view is a chain of one or more field selections whose root is a variable (`&p.f`,
`&sa.raw.port`, `&s.f` for a struct variable, `&global.f` for a package variable), an element type that is
a number, and a field whose type is not that element type. A view of the same element type is
[`array<T>.AliasPointer`](#an-element-pointer-reinterpreted-as-an-array-pointer-aliases-the-elements-storage).
A promoted field, and a field whose root is an index, a call or a dereference (`&s[i].f`, `&f().x`), is not
the field view. Indexed where it is written it takes
[the element doors](#an-index-an-elements-address-or-a-whole-array-through-ntp-reaches-the-memory-p-names-the-element-doors),
which answer over every root. Bound to a local it is the pointer conversion
[`unsafe.Pointer.To<array<T>>`](#tp-over-an-unsafepointer-is-emitted-as-unsafepointertotp--the-typed-pointer-keeps-what-p-carries),
which answers where the memory is an array of that type or native, and not over a Go value of another type.
Sliced open where it is written (`(*[N]E)(unsafe.Pointer(&w.f))[:]`), that conversion over an array field of
another element type reads the field as an array it is not, and the process can end with an access violation
that `recover` does not take ([Limitations](../Limitations.md)). Reach the field from a variable or a pointer
instead, which is the field view: write an embedded field out (`&w.inner.f`), or bind the element or the
result first (`p := &s[i]`, then `&p.f`).
<!-- 2026-11-15, P5: measured over a promoted field, a slice element's field and a call's result, one arm per
     process, each under a recover (docs/phase4/data/array-pointer-doors/reinterpret-box-1115/probe-open/). The
     route through the array view door is ruled for .5 (COORD 13:44Z, BOARD row of 2026-11-15). -->

**Limits over a struct that holds a reference.** The view has no storage it can name, so three forms that
need some are refused by name at run time: a slice of the view (`p[lo:hi]`, `p[:]`), the address of an
element (`&p[i]`), and a range that reads the values (`for _, v := range p`). The index, the whole-array
load and store, `len`, and a range that takes only the index are served. A view longer than its field is
refused by name where it is made: over a struct with an address it reads on into the fields after it, and
here those fields have no address to read. A field that is a struct holding a reference is refused the
same way, because its bytes are not contiguous. None of this applies to a field that is an array of
numbers, whose view is over the field's own array. The number of such a pointer,
`uintptr(unsafe.Pointer(p))`, is that of the field's own pointer, which is
[its place in the variable](#the-number-of-a-number-field-beside-a-reference-is-its-place-in-the-variable--uintptrunsafepointertn).

**Limits.** One whole-array form is not routed: a tuple assignment that stores through the dereference of
two views, `*p, *q = *q, *p`. Its right side loads; its left side keeps the view's array value, which the
view does not have, and the statement is refused by name at run time. A local bound to the view and later
pointed at something else is an ordinary pointer to an array: it indexes through its array value,
`q.Value[i]`, and takes none of the forms above.
<!-- history: until 2026-11-15 the view answered over native memory only. Over a Go struct it was the pointer
conversion to the array type, a box that read the field's bytes as an array header: of 15 forms probed over
such a root, 13 panicked and one, a range by value, ran no rounds and said nothing. And the view indexed
where it is written emitted `(...Of(field, N)).Value[i]`, which was refused over native memory as well.
From then until part C of the same day, a form that read the whole array through the view (`*p`, a range
that reads the values, `(*p)[i]`) was refused by name on every root; the composite-literal position was
added for golang.org/x/sys/windows' SockaddrBth.sockaddr, found by census.
Until the box-kind seat of the same day the view over a struct that holds a reference was refused by name
(26 known sites, all in golang.org/x/sys/unix, syscall's displaced recvfrom code and runtime's cheaprand),
and the field view's shape was one field selected from a pointer-typed variable: a field two selections
deep or selected from a struct variable took the pointer conversion, which panicked when kept in a local
over a Go value of another type (section 19).
Design and measurements: docs/phase4/DESIGN-array-pointer-doors.md section 18 (part C: 18.7); the native half:
docs/phase4/DESIGN-native-array-view.md. -->

Guarded by: the behavioral programs `FieldViewOverGoStruct` (every form over a heap struct, a package
variable, an element of a slice and a struct over a byte slice, against Go), `FieldViewOverReferenceStruct`
(a struct that holds a reference: the port, the field's own accesses beside the view's, a collection between
a store and a read, the view's address, and the chain shapes) and `NativeFieldPortAlias` (pages from
`syscall.Mmap`); `FieldArrayViewOverGoStructTests`, `ReinterpretedFieldArrayViewTests` and
`NativeFieldArrayViewTests` in GolibTests; and the
converter's `TestNativeFieldArrayViewEmitsTheDoorAndElementRef`,
`TestNativeFieldArrayViewIndexedDirectlyReadsThroughElementRef` and
`TestNativeFieldArrayViewWholeArrayGoesThroughTheHelpers` and
`TestNativeFieldArrayViewTakesAChainOfFieldSelections`.

## A pointer parameter that a view reaches reads its elements through the pointer

A view such as `(*[25]uint64)(unsafe.Pointer(&d.a))` has no array value of its own: its elements are the memory
it names. When a package passes one to a `*[N]E` parameter of its own functions, directly or through a variable
that holds it, the converter keeps the parameter a pointer and reads it in place, wherever the caller's pointer
came from. The shape is `golang.org/x/crypto/sha3`'s, a pointer that is either a fresh array or a view:

<!-- source: src/tests/Behavioral/ArrayViewParameter/main.go:17-28 -->
```go
// mix reads and writes every element.
func mix(a *[25]uint64) {
	for i := range a {
		a[i] = a[i]*31 + uint64(i)
	}
}

// twice passes the pointer on.
func twice(a *[25]uint64) {
	mix(a)
	mix(a)
}
```
<!-- source: src/tests/Behavioral/ArrayViewParameter/main.go:196-205 -->
```go
func (d *state) permute() {
	var a *[25]uint64
	if uintptr(unsafe.Pointer(&d.a))%8 != 0 {
		a = new([25]uint64)
	} else {
		a = (*[25]uint64)(unsafe.Pointer(&d.a))
	}
	twice(a)
	d.n++
}
```
<!-- source: src/tests/Behavioral/ArrayViewParameter/main.cs.target:14-23 -->
```csharp
internal static void mix(/*[25]*/ ж<array<uint64>> a) {
    foreach (var i in range(/* a */ 25)) {
        a.ElementRef(i) = a.ElementRef(i) * 31 + (uint64)i;
    }
}

internal static void twice(/*[25]*/ ж<array<uint64>> a) {
    mix(a);
    mix(a);
}
```
<!-- source: src/tests/Behavioral/ArrayViewParameter/main.cs.target:186-197 -->
```csharp
internal static void permute(this ж<state> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    ж<array<uint64>> a = ж<array<uint64>>.NilBoxOfDims(25L);
    if ((uintptr)Ꮡd.Ꮡa % 8 != 0) {
        a = Ꮡ(new array<uint64>(25));
    } else {
        a = @unsafe.ArrayPointer<uint64>.Of(Ꮡd.Ꮡa, 25);
    }
    twice(a);
    d.n++;
}
```

The parameter is the pointer, `ж<array<uint64>>`, with no value alias, and the call passes it as it is. Every
form reads through it: an index is `a.ElementRef(i)`; `*a` read for its value is
`@unsafe.ArrayPointer<E>.Load(a)` and `*a = v` is `@unsafe.ArrayPointer<E>.Store(a, v)`; a range over the
pointer reads each element when its round comes, `foreach (var (i, x) in @unsafe.ArrayPointer<E>.Elements(a, N))`,
and a range over `*a` copies once, `range(@unsafe.ArrayPointer<E>.Load(a))`, as Go's does; a slice is
`a.slice(lo, hi)` and an element's address `a.at<E>(i)`. Each answers an ordinary array as well, so a function
that is also called with `&m` reads `m` the same way. A function no view reaches keeps the usual form, a
`ref array<E>` parameter or a value alias.

**Why.** A pointer parameter normally opens with `ref var a = ref Ꮡa.DerefOrNull();`, or is lowered to
`ref array<E>` at every call, and both read the pointer's array value once. A view has none to read, so that read
panics by name. Reading through the pointer works for every kind of pointer the parameter can hold.

**Limits.** They hold for one kind of view, a field of a struct that also holds a reference or an array; a view with an
address reads as an ordinary array wherever it goes. The calls followed are the package's own direct calls of its functions
and methods. A view passed from another package, through a function value, a method value or an interface, or stored in a
struct field first, reaches a parameter that opens with the value alias, which panics by name, and so do a slice of the
view and an element's address. See
[the Known issues entry](../KnownIssues.md#an-array-view-passed-to-a-parameter-is-read-in-place-only-within-its-own-package).
<!-- 2026-12-16, P6 sha3 seat (claude/p6-sha3-native-array off master 2fee9c02ae), COORD ruling 20261216T082307Z.
     Design: docs/phase4/DESIGN-array-pointer-doors.md section 24. Before it the callee read `.Value` through a
     ref-lowered call or an entry alias, and golang.org/x/crypto/sha3's five legacy Keccak tests panicked in C#. -->

Guarded by: the behavioral program `ArrayViewParameter` (a view of a plain struct and of a struct that holds a
reference, through every form above, against Go, with an ordinary array through the same functions), and the
converter's `TestArrayViewParameterReadsThroughItsBox`.

## A same-type array view of a struct field

`(*[N]T)(unsafe.Pointer(&p.f))` where `f` is itself a `T` reads `f` and the fields after it as the array's
elements: over `struct{ A, B int }`, `ar[0]` is `A` and `ar[1]` is `B`. For a numeric `T` reached by field
selections off a variable, the converter emits the same field view as for a view of another element type, so a
read, a write through to the next field, a range and the whole-array forms all work, and a view that would pass
the end of the struct is refused by name:

<!-- source: src/tests/Behavioral/ArrayAliasScalarField/main.go:38-45 -->
```go
	p := &P{1, 2}
	ar := (*[2]int)(unsafe.Pointer(&p.A))
	fmt.Println("1 first field as [2]int:", ar[0], ar[1], len(ar))

	ar[1] = 9
	fmt.Println("2 write through to the next field:", p.B, *ar)

	fmt.Println("3 same address as the struct read as [2]int:", ar == (*[2]int)(unsafe.Pointer(p)))
```
<!-- source: src/tests/Behavioral/ArrayAliasScalarField/main.cs.target:39-46 -->
```csharp
    var p = Ꮡ(new P(1, 2));
    var ar = @unsafe.ArrayPointer<nint>.Of(p.ᏑA, 2);
    fmt.Println("1 first field as [2]int:", ar.ElementRef(0), ar.ElementRef(1), /* len(ar) */ (nint)2);

    ar.ElementRef(1) = 9;
    fmt.Println("2 write through to the next field:", p.B, @unsafe.ArrayPointer<nint>.Load(ar));

    fmt.Println("3 same address as the struct read as [2]int:", ar == @unsafe.Pointer.ToArray<nint>(@unsafe.Pointer.FromPinnedBox(p), 2));
```

**Why not the element alias.** [`array<T>.AliasPointer`](#an-element-pointer-reinterpreted-as-an-array-pointer-aliases-the-elements-storage)
is the route for a `*T` of the same element type, and it windows element storage only. A field is no element
storage, so it fell to the raw route, whose array has no elements: the first index panicked with
`index out of range [0] with length 0`. The alias route declines a field address through the field view's own
predicate, so the two cannot both claim one conversion. An element address, `&xs[i]`, keeps the alias.

**Limits.** An element's address is the field's pointer, `&ar[1] == &p.B`, as in Go. But over a struct that holds a
reference the view ends at the field, as for every field view; and a non-numeric element, a promoted field, a field of
a slice or array element or of a call's result, or
a named array type keeps its old route, which does not read the fields after it. Both are in [Known issues](../KnownIssues.md#a-same-type-array-view-of-a-struct-field-has-three-limits).
<!-- 2026-12-09, P5 ARRAY-ALIAS-SCALAR-FIELD (COORD 012941Z, from i9's probe): the field view's predicate dropped its
     "element type differs" exclusion and array<T>.AliasPointer's source predicate declines a shape the field view
     admits. Census before the cut: std 0 on four flavours, golang.org/x/sys 1, behavioral goldens 0. Scope probe with
     the base and cut converters: only same-type numeric field sites moved; element, non-numeric, promoted,
     slice-element-field, named-array-target and unsafe.Pointer-operand controls byte-identical. The named array
     target is a limit, not only a control (P3 072507Z): `(*A2)(unsafe.Pointer(&p.A))` emits
     @unsafe.Pointer.To<A2>(...) and refuses by name at run time. -->

Guarded by: the behavioral program `ArrayAliasScalarField` (first and later fields, a write through to the next
field, the equality with the struct read as the array, a one-element view of a byte field, a struct variable and
a range, a field two selections deep and a package variable, against Go); `FieldArrayViewOverGoStructTests` in GolibTests (`ASameTypeViewReadsTheFieldAndTheFieldAfterIt`,
`ASameTypeViewPastTheStructsEndIsRefusedByName`, and the two pins of the limits); and the converter's
`TestNativeFieldArrayViewTakesASameTypeField`, whose controls are the shapes that keep the alias.

<a id="a-pointer-cast-slice-with-a-low-bound-offsets-the-span"></a>

## A pointer-cast slice with a LOW bound starts its view at that element
`(*[N]T)(ptr)[lo:hi]` is the elements `lo..hi`, so [the view door](#a-slice-taken-through-ntp-aliases-the-memory-p-names-the-view-doors)
is handed the low bound and starts there; a view built from element 0 with length `hi` would hold the
**wrong elements** whenever `lo` is not 0. A byte view of wider elements shows it:

<!-- source: src/tests/Behavioral/PointerCastSliceReinterpret/main.go:66 -->
```go
	tail := (*[8]byte)(unsafe.Pointer(&words[0]))[3:7]
```
<!-- source: src/tests/Behavioral/PointerCastSliceReinterpret/main.cs.target:32 -->
```csharp
    var tail = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(words, 0)), 3, 7, 8);
```
A same-element-type view such as the reparse buffer's `(*[0xffff]uint16)(unsafe.Pointer(&rb.PathBuffer[0]))[n1:n2:n2]`
(`*[0xffff]uint16` over a `*uint16`) takes the element-aliasing route instead:
`array<uint16>.AliasPointer(Ꮡ(rb.PathBuffer, 0), 65535).slice(n1, n2, n2)` (above).
<!-- history: before the view doors this was a span, `(byte*)(uintptr)(…) + 3, 7 - 3`, and before that the
span was always built from element 0 with length hi; the example then was reparse_windows'
`(uint16*)(uintptr)(new @unsafe.Pointer(Ꮡ(rb.PathBuffer[0]))) + (int)(n1), (int)(n2) - (int)(n1)`. -->

Two consequences a dropped low bound would have: `internal/syscall/windows`'s
`(*symbolicLinkReparseBuffer).path()` slices `[n1:n2:n2]` to skip the print name, so `os.Readlink`
would return the reparse buffer from offset 0 instead of the substitute name; and `internal/abi`'s
`FuncType.OutSlice()` slices `[InCount : InCount+outCount]`, so it would return the **in**-parameters
followed by the out-parameters and `reflect.Type.Out(i)` would index the wrong half (`reflect.gcSlice`
`[begin:end:end]` likewise would read the GC bitmap from the wrong start). (Guarded by the non-zero-low
arms of `PointerCastSliceReinterpret`: the reparse `[n1:n2:n2]` shape and a byte reinterpret of a
wider element sliced `[3:7]`, both matching Go. `StdLibInternalAbi`'s golden
pins the corrected `OutSlice`; its own stdout does not depend on the offset.)

<a id="every-spelling-of-a-pointer-cast-slice-takes-the-span-and-a-max-bound-sets-its-capacity"></a>

## Every spelling of a pointer-cast slice takes the view door, and a MAX bound sets its capacity
The view door is chosen from the Go expression, not from the text the conversion rendered. Extra
parentheses around the conversion and an explicit dereference of it are the same expression to Go, and both
take the door: ccgo writes `((*rawmem)(unsafe.Pointer(r)))[:size:size]` and
`(*(*RawMem)(unsafe.Pointer(s)))[:n:n]`. A slice of a NAMED array type takes its element type from the
array (`[]byte` for `rawmem`, a `[1<<50 - 1]byte`), never the array's own name. And a three-index slice
hands the door its max, so its capacity is `max - lo` as in Go:

<!-- source: src/tests/Behavioral/PointerArrayViewForms/main.go:22-27 -->
```go
	b := ((*[1<<50 - 1]byte)(unsafe.Pointer(p)))[:n:n]
	c := (*(*[1<<50 - 1]byte)(unsafe.Pointer(p)))[:n:n]
	d := (*rawmem)(unsafe.Pointer(p))[2:6]
	e := ((*rawmem)(unsafe.Pointer(p)))[:4]
	f := (*(*rawmem)(unsafe.Pointer(p)))[1:3:5]
	g := (*[1<<50 - 1]byte)(unsafe.Pointer(p))[2:3:7]
```
<!-- source: src/tests/Behavioral/PointerArrayViewForms/main.cs.target:17-22 -->
```csharp
    var b = @unsafe.Pointer.View<byte>((@unsafe.Pointer)p, 0, n, n, 1125899906842623);
    var c = @unsafe.Pointer.View<byte>((@unsafe.Pointer)p, 0, n, n, 1125899906842623);
    var d = @unsafe.Pointer.View<byte>((@unsafe.Pointer)p, 2, 6, 1125899906842623);
    var e = @unsafe.Pointer.View<byte>((@unsafe.Pointer)p, 0, 4, 1125899906842623);
    var f = @unsafe.Pointer.View<byte>((@unsafe.Pointer)p, 1, 3, 5, 1125899906842623);
    var g = @unsafe.Pointer.View<byte>((@unsafe.Pointer)p, 2, 3, 7, 1125899906842623);
```
Before the recognition read the expression, the parenthesized form fell through to
`((ж<array<byte>>)…).slice(0, n, n)`, reading an `array<byte>` out of the pointee's own bytes (a nil
dereference here, a fabricated reference in general); the dereferenced form copied the whole array first
(`~`); a named array emitted `slice<rawmem>`; and `g` read capacity 1 where Go reads 5. A two-index view's
capacity is the array's, `N - lo`, where the span it replaced gave `hi - lo`. (Guarded by the
`PointerArrayViewForms` behavioral output test, which prints what Go prints.)

## The bytes of a struct that holds a pointer, where the function is finished with it, are a slice of their own
A struct that holds a pointer has no address, so a byte view of it has nothing to show and panics by name at its first read. Where the function
does not look at the struct again, the view is made as a slice with the same bytes in its own memory, which the program cannot tell from Go's:

<!-- source: src/tests/Behavioral/GoImageCopyThroughView/main.go:42-49 -->
```go
	prog := Prog{Len: uint16(len(f))}

	if len(f) > 0 {
		prog.Filter = &f[0]
	}

	b := (*[unsafe.Sizeof(prog)]byte)(unsafe.Pointer(&prog))[:unsafe.Sizeof(prog)]
	return b
```
<!-- source: src/tests/Behavioral/GoImageCopyThroughView/main.cs.target:33-40 -->
```csharp
    ref var prog = ref heap<Prog>(new Prog(Len: (uint16)len(f)), out var Ꮡprog);

    if (len(f) > 0) {
        prog.Filter = Ꮡ(f, 0);
    }

    var b = @unsafe.GoImageBytes(Ꮡprog, 0, (nint)(/* unsafe.Sizeof(prog) */ (uintptr)16));
    return b;
```
A nil pointer is written as zeros, and any other as the address it points to; the slice keeps what holds that address still. A pointer to a value with no
address is refused by name.

**When.** The view is `(*[N]byte)(unsafe.Pointer(&x))`, or its dereference, sliced; `N` is the size of `x`; `x` is a variable of the function, with no
address in C#, whose fields are numbers, unnamed arrays of numbers, pointers, or structs of those. The function's text has to show that it is finished with `x`:
no use of it after the view, no loop that comes round to the view with the same `x`, no `goto`, no function literal around a use of it, no named result,
and no other place that takes its address or the address of a part of it. Anything else keeps the view that panics: a copy would miss a later write to
the struct, or lose one made through the view. <!-- 2027-01-01 (P5): golang.org/x/net's setAttachFilter, 45 rows of its bpf package. goImageFinishedStruct.go. -->
(Guarded by the `GoImageCopyThroughView` behavioral output test, by `TestAByteViewBecomesACopyOnlyOfAFinishedStruct`, which has the forms that stay, and by
GolibTests' `GoImageCopyTests`.)

## A store through an EXPLICIT dereference of a pointer conversion reaches the pointee
`(*(*T)(p)).F = x` and `(*(*[N]T)(p))[i] = x` are the same stores as `(*T)(p).F = x` and
`(*[N]T)(p)[i] = x`. The conversion's dereference used to render as a copy, `~cast`, so the
store did not compile (CS0131, and CS1510 for a pointer-receiver method call on it). A selector
or index whose base is such a dereference now renders the conversion and selects through its box, a field by its field property:

<!-- source: src/tests/Behavioral/ExplicitDerefConversionStore/main.go:25-27 -->
```go
	(*(*frame)(ptr(bp))).Pgno = 7
	(*(*frame)(ptr(bp))).Read += 3
	(*(*frame)(ptr(bp))).bump()
```
<!-- source: src/tests/Behavioral/ExplicitDerefConversionStore/main.cs.target:21-23 -->
```csharp
    (@unsafe.Pointer.To<frame>(ptr(bp))).Pgno = 7;
    (@unsafe.Pointer.To<frame>(ptr(bp))).Read += 3;
    (@unsafe.Pointer.To<frame>(ptr(bp))).bump();
```
ccgo emits this shape for every store into a stack frame struct (`(*(*TWalSehFindFrame)(
__ccgo_ptr(bp))).Fpgno = pgno`). (Guarded by the `ExplicitDerefConversionStore` behavioral output
test: the struct field store, op-assign and method call, the array element store and op-assign,
each beside the implicit form as its control.)

An increment or decrement statement is a store too, so `*(*T)(x)++` takes the box's `.Value` exactly as
the assignment forms do:

<!-- source: src/tests/Behavioral/AddressOfFieldThroughConversion/main.go:134 -->
```go
	*(*int32)(unsafe.Pointer(&(*rec)(gp).cnt))++
```
<!-- source: src/tests/Behavioral/AddressOfFieldThroughConversion/main.cs.target:104 -->
```csharp
    (@unsafe.Pointer.To<rec>(gp).Ꮡcnt).Value++;
```
The statement used to render `~<pointer>++`, the dereferenced value, which C# rejects (CS1059): the
increment statement did not tell the dereference it was a write, as the assignment statement does.
<!-- 2026-11-15, sqlite-cs wall W9b: found by the native fixture's union increment, which did not build at master. Census of Go source: 0 sites in std outside cmd/, 0 in the behavioral corpus outside the two fixtures, and 0 in every Go file of sqlite 1.62.0 and libc 1.80.1. -->
(Guarded by the `AddressOfFieldThroughConversion` behavioral output test's increment line, `++` and `--`
through a conversion with `*ip++` and `*ip--` through an ordinary pointer as the control, and by
`AddressOfFieldThroughConversionNative`'s union increment and decrement.)

## The address of a field reached through a pointer conversion is the field's own address
`&(*T)(p).f` is the address of field `f` inside the memory `p` points at. It renders as the
conversion followed by the field-address accessor, the same form a pointer-returning call takes
(`&mk().f` is `mk().Ꮡf`):

<!-- source: src/tests/Behavioral/AddressOfFieldThroughConversion/main.go:65 -->
```go
	atomic.StoreInt32(&(*rec)(gp).id, 3)
```
<!-- source: src/tests/Behavioral/AddressOfFieldThroughConversion/main.cs.target:49 -->
```csharp
    atomic.StoreInt32(@unsafe.Pointer.To<rec>(gp).Ꮡid, 3);
```
A parenthesized conversion keeps its parentheses, `(@unsafe.Pointer.To<rec>(gp)).Ꮡid`; a field of a
value field chains the accessor, `@unsafe.Pointer.To<outer>(op).Ꮡin.Ꮡcnt`; and a conversion
between two named pointer types takes the managed reinterpret, `Ꮡh.Reinterpret<rec2, rec>().Ꮡcnt`.

**Why.** The form this replaces was `Ꮡ(<conversion>.Value.f)`. The address-of builtin takes its
argument by value and boxes a copy, so every write through the result was lost, and the result was
never the same pointer as the field's address. sqlite's mutex owner checks
(`atomic.StoreInt32(&(*mutex)(unsafe.Pointer(m)).id, tls.ID)`), libc's pthread mutex owner and
count, and ccgo's union writes all take this shape; in the standard library it is
`internal/abi`'s `Uncommon()` and the linux/amd64 signal context. <!-- 2026-11-15, sqlite-cs wall W9b. Found by a recursive-mutex probe whose owner id never reached the mutex. -->
(Guarded by the `AddressOfFieldThroughConversion` behavioral output test, over the Go heap: an
atomic store, a union write, a kept address compared with `&g.id`, a parenthesized CAS, a nested
field, a named pointer conversion, and a pointer-returning call as the control; the same address
with its star written out, `&(*(*rec)(gp)).id`, alone and under `unsafe.Add`, and reinterpreted to a
type other than the field's; and by `AddressOfFieldThroughConversionNative`, linux only, which runs
the first four over pages the kernel owns and then ccgo's own union spelling over a `uintptr`: a
member stored, read, compound-assigned and incremented, a pointer-sized member, a second union, the
address as a number, an atomic operation on it and a kept address.)

## The address of a field whose base crosses a pointer is taken through that pointer
`&r.e.f` where `e` is promoted through an embedded `*E`, `&m[k].f.g` over a map of pointers, and
`&(*p)[i].f.g` over a slice behind a pointer each name memory the base does not hold: the field lives
behind the pointer the chain crosses. The address is taken through that pointer. When the hop is the
base's own embedded pointer, a copy of the base's base shares the pointer, so the address roots there
and field-refs past it:

<!-- source: src/tests/Behavioral/AddressThroughPointerHop/main.go:38 -->
```go
	p := &r.e.f
```
<!-- source: src/tests/Behavioral/AddressThroughPointerHop/main.cs.target:45 -->
```csharp
    var p = Ꮡ(r).of(Outer.Ꮡe).Ꮡf;
```
A pointer value is the base itself, never a copy of it: a map of pointers whose element embeds a
pointer is `mo["a"].of(Outer.Ꮡe).Ꮡf`, and an element of a slice behind a pointer is the element's
own address:

<!-- source: src/tests/Behavioral/AddressThroughPointerHop/main.go:192 -->
```go
	sp := &(*lp.p)[1].f.f
```
<!-- source: src/tests/Behavioral/AddressThroughPointerHop/main.cs.target:218 -->
```csharp
    var sp = Ꮡ((lp.p.ValueSlot), 1).Ꮡf.Ꮡf;
```
A pointer method called through the same chains takes the same address (`Ꮡr.of(Outer.Ꮡe).Ꮡf.Inc()`),
and so do a method value, a deferred call, a kept address and a pointer-returning call's field
(`getBox().Ꮡm.Ꮡf.Ꮡf`). A generic owner names its instance as C# does, `Ꮡ(o).of(GO<T>.Ꮡe).Ꮡv`; an
element of an array field promoted through the embedded pointer roots on the same shared copy,
`Ꮡ(r).at(OuterA.Ꮡea, 1).Ꮡf`; and a deferred promoted method behind the hop binds the hop's box,
`defer(moʗ1["a"].of(OuterI.Ꮡin).of(Emb.ᏑS).Inc, ref ᒐ)`, since the plain member chain there would be a
method group over a value (CS1113). A promoted method CALL whose receiver address took the hop goes on the
plain member chain, which writes through the pointer the same way; a hop taken inside the receiver's
index or argument (`arr[pick(&mf["a"].f.S)].Inc()`) leaves the receiver its own form,
`Ꮡarr.at<Emb>(pick(mf["a"].Ꮡf.ᏑS)).of(Emb.ᏑS).Inc()`.

**Why.** The form this replaces was the struct arm's last resort, `Ꮡ(value).f`, which boxes a COPY of
the base. Where the base crosses a pointer the copy holds a copy of the pointee's fields, so every write
through the address, and every pointer method called through the chain, was lost: the program compiled
and printed the value from before the write. The address-chain hunt found it in 259 of its 9,906
cells: a promoted field of an embedded pointer, a map's pointer value, a pointer field or call result,
and a slice element, under a value or pointer receiver, a parameter, a result, a global, a range
variable and a deep embedding. Stopping at the embedded hop, instead of recursing to the root's own
address, keeps the address off whatever holds the root: an array element of a local the source never
addresses has no box to name. <!-- 2026-12-02, address-chain hunt (docs/phase4/data/hunt-2026-12-01/address-chains, root A1): 258 of the 259 A1 cells match Go with the fix, no OK cell moves; the 259th, `(r).e.f.Inc()` on a parenthesized pointer receiver, reduces to the paren-receiver shape of cell 1357 (U1). Std census, GO2CS_APH_CENSUS at the fallback on five flavours: 43 fallback sites per flavour, none crossing a pointer, so the standard library emits no A1 site and the fix moves no std file. -->
(Guarded by the `AddressThroughPointerHop` behavioral output test: a local, pointer methods, each leaf
type, a kept address, a value and a pointer receiver, a parameter, a named result, a global, a range
variable and a loop, a two-level embedding, a map of pointers with and without an embedded pointer, a
pointer-returning call, a slice behind a pointer, a generic owner, an array element on a value receiver, a
deferred promoted method behind the hop, and a hop inside a promoted call's receiver index.) <!-- 2026-12-02, P3 050322Z: FOUND 3 (generic owner, spelled in C# by P6's K6 hunk taken byte-identical from cdd0fb2326), FOUND 4 (master CS0103: `Ꮡr.ea.at<Inner>(1).Ꮡf` with no Ꮡr), the deferred hop (master CS1113), NIT 2 (the hop is the recorded embed selector, not a flag). -->


### A pointer receiver indexed through a parenthesized dereference is the receiver
`(*(r))[i]` on a pointer receiver of a named slice, array or map type is `r`'s own element: the
parentheses around the receiver no longer hide it, so the receiver's ref alias is indexed:

<!-- source: src/tests/Behavioral/PointerReceiverIndexedElement/main.go:16 -->
```go
	(*(r))[1].Inc()
```
<!-- source: src/tests/Behavioral/PointerReceiverIndexedElement/main.cs.target:16 -->
```csharp
    (r)[1].Inc();
```
A pointer method called on an element of a pointer receiver of a named array type takes the element's
address, `Ꮡ(r.Value, 0).bump()`, the same form `&r[0]` takes, and so does the receiver parenthesized
without a dereference, `(r)[1].Inc()`:

<!-- source: src/tests/Behavioral/PointerReceiverIndexedElement/main.cs.target:29 -->
```csharp
    Ꮡ(r.Value, 1).Inc();
```

**Why.** A pointer receiver renders as `this ref T r`, a value with no box. The parenthesized
dereference fell to the general dereference, `r.ValueSlot`, and the element call to the element box,
`r.at<C>(0)`: members the ref alias does not have (CS1061 on both). <!-- 2026-12-02, address-chain hunt root K5: all 43 K5 cells compile and match Go with the fix (master: CS1061 on each). -->
The address of a field selected off the parenthesized dereference, `&(*(r)).c`, is not this form: it is
`&r.c` before any rule reads it (see *A field selected off an explicit dereference is the implicit field*
below), so the ref alias is never boxed as a copy of `*r`. <!-- 2026-12-02, P3 050322Z SHOULD-FIX 1 kept this address loud (CS1061) with a guard while the family was a compile error at master in every spelling; the explicit-dereference normalization (COORD 12-02, the FINDING sized in its own seat) makes it the implicit form, and the guard, which no operand reaches any more, is removed. -->
(Guarded by the `PointerReceiverIndexedElement` behavioral output test: a named slice, array and map,
each dereferenced in parentheses and indexed; an array receiver parenthesized and indexed, called and
taken as a method value; and an element of a named array of structs called through a pointer method,
a method returning a field's address and a method value.)

## The address of an array element under a slice element, a pointer or a box is that box's element
An array element's address roots on the nearest place in its chain that has a box of its own: a slice element
(`Ꮡ(s, i)`), a field reached through a pointer, a heap-boxed local, or an addressed package variable. The chain's
value fields and array elements below that place become `.of(T.Ꮡf)` and `.at<E>(i)` steps, so the pointer aliases
the element and a write through it reads back through the root.

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:38 -->
```go
	p := &local[1].cells[2]
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:50 -->
```csharp
    var p = Ꮡ(local, 1).at(row.Ꮡcells, 2);
```

Through a pointer parameter the slice field is read from the pointee, and the same form follows:

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:54 -->
```go
	p := &t.rows[i].cells[j]
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:68 -->
```csharp
    var p = Ꮡ(t.rows, i).at(row.Ꮡcells, j);
```

An array of arrays in an addressed package variable chains one `.at` per index on the variable's box:

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:161 -->
```go
	p := &gg[1][1]
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:183 -->
```csharp
    var p = Ꮡgg.at<Row>(1).at<S>(1);
```

A NAMED array field keeps the explicit `.of(field).at<E>(i)` steps, because the fused `at(field, i)` infers its
element type from the field and a named array gives it none:

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:117 -->
```go
	p := &r.f[1]
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:132 -->
```csharp
    var p = Ꮡr.of(R.Ꮡf).at<S>(1);
```

A field behind an element's EMBEDDED POINTER, under an array that has no box, lives in the pointee, so a box of a
copy of the element reaches it:

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:192 -->
```go
		p := &r[1].e
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:221 -->
```csharp
        var p = Ꮡ(r[1]).of(Elp.Ꮡe);
```

A pointer to an array is itself the box the chain roots on:

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:216 -->
```go
	p := &pr[1].cells[2]
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:251 -->
```csharp
    var p = pr.at<row>(1).at(row.Ꮡcells, 2);
```

A pointer-method VALUE reached through an element's embedded pointer binds that pointer, read at the binding, as Go
evaluates it there; no box of the element is needed:

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:230 -->
```go
	f := r[0].Bump
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:266-267 -->
```csharp
    var recvʗ1 = r[0].Ep;
    var f = recvʗ1.Bump;
```

The same holds for a value field of the element, any number of fields down: the field's embedded pointer is the
receiver.

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:276 -->
```go
	f := r[0].in.Bump
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:326-327 -->
```csharp
    var recvʗ1 = r[0].@in.Ep;
    var f = recvʗ1.Bump;
```

A deferred promoted method keeps the element box whatever the index holds, a shift or a string key with a bracket in
it included:

<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.go:244 -->
```go
		defer pss[i>>1][0].mids[1].inc()
```
<!-- source: src/tests/Behavioral/SliceElementArrayAddress/main.cs.target:283 -->
```csharp
            defer(Ꮡ(pssʗ2[(i >> 1)], 0).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc, ref ᒐ);
```

(Guarded by the `SliceElementArrayAddress` behavioral test, output-compared against `go run`.)
<!-- 2026-12-01, H (COORD 171241Z and 203717Z): P3's FOUND of 163403Z (`&slice[i].arr[j]`) and G's address-chain roots
K3, K1, K4 and K7 (claude/g-hunt-programs 449e954fc5). Before the cure the chain fell to the naive prefix: `Ꮡlocal[1].cells.at<nint>(2)`
(CS0103), `t.rows[i].cells.at<nint>(j)` (CS1061), `Ꮡr.at(R.Ꮡf, 1)` (CS0411), `Ꮡgg[1].at<S>(1)` (CS0021) (RED 51662e18f7,
RED2 df5aec7e5c, RED3 ab4f4ed65e). arrayOperandRoutesThroughBox (convUnaryExpr.go) is the walk. G's grid at the cure: K1 464,
K4 58, K7 10 and K3 236 of 261 cells match Go; no other cell moves. P3's early read of 08eea315ba (COORD 230557Z): the
pointer-to-array root (was `Ꮡpr.Value[1].cells.at<nint>(2)`, CS0103), the method value through an embedded pointer (was
`Ꮡr.at<Elp>(0).Bump`, CS0103) and a deferred promoted method, which keeps the element box as a method group
(`defer(Ꮡ(psʗ2, 0).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc, ref ᒐ)`, was CS1113), RED4 8d1259dd47. P3's early read of b62a5bd050 (2026-12-02 002826Z): a shift in the outer index made the
element box read as a copy box (`pssʗ2[(i >> 1)][0].mids[1].counter.inc`, CS1113), and a value field between the
element and the embedded pointer named the array's missing box (`Ꮡr.at<wrap>(0).Ꮡin.Bump`, CS0103). P3's early read of 78af5ec62a (013917Z): a bracket
inside a string key (`mss["a)b"][1].mids[0].counter.inc`, CS1113); the box scan skips string and character literals. P3 025707Z: a verbatim key opening with a quote (`@"""q"`) was taken for
a raw string until verbatim was decided first. -->

## Parentheses around an address-of operand change nothing
Go's `&(x)` is `&x`, and `&((*T)(p).f)` is `&(*T)(p).f`. The converter removes the parentheses around
the operand of every `&`, and around each base on the operand's selector and index path, where the file
is parsed, so the parenthesized operand converts exactly as the plain one does:

<!-- source: src/tests/Behavioral/AddressOfParenthesizedOperand/main.go:46 -->
```go
	atomic.StoreInt32(&((*lock)(lp).owner), 21)
```
<!-- source: src/tests/Behavioral/AddressOfParenthesizedOperand/main.cs.target:39 -->
```csharp
    atomic.StoreInt32(@unsafe.Pointer.To<@lock>(lp).Ꮡowner, 21);
```
A parenthesized local is heap-boxed and addressed through its box (`&(n)` is `Ꮡn`), a field of a
value is `Ꮡpt.ᏑX` for `&((pt).X)`, and an element is `Ꮡarr.at<nint>(2)` for `&((arr)[2])`. Parentheses
that are part of the expression stay: around a conversion, `&((*T)(p)).f`, and around a dereference,
`&((*pp).X)`.

**Why.** Every address-of rule matches the operand's shape, and so do the two analyses that read it:
the one that heap-boxes an address-taken local, and the one that records which types have their
fields addressed (`GoFieldAccess`). A parenthesized operand matched none of them and fell to
`Ꮡ(x)`, which boxes a copy, so every write through the address was lost; a type whose only field
address was parenthesized got no field-access record at all. ccgo spells libc's pthread mutex owner
and count this way, `atomic.CompareAndSwapInt32(&((*pthreadMutex)(unsafe.Pointer(m)).owner), 0,
tls.ID)`, nineteen sites on linux, and sqlite's recursive init mutex deadlocked on re-entry.
Removing the parentheses once, before `go/types` runs, means every rule and both analyses see the
one form; removing them in the address-of visitor alone would leave both analyses blind.
In the standard library the only emitted site whose copy was observable is the TXT record read in
`net`'s windows lookup, whose hand-converted file already spells it as the element's address. <!-- 2026-11-18, batch 312 blocker (COORD), census over go1.26.11 std on four targets and the sqlite-cs closure: std 5 sites on windows/amd64 and 4 on the others, the sqlite closure 19 on linux and 0 on windows and darwin. -->
(Guarded by the `AddressOfParenthesizedOperand` behavioral output test: a CAS, a store and a kept
address of a field reached through a conversion, a type whose only field address is parenthesized, a
field of a value two ways, an element two ways, a local, and a field reached through a pointer; and by
`TestAddressOfOperandParenthesesAreRemovedAtParse`, which pins the parsed form.)

## Parentheses around a pointer variable change nothing
Go's `(p)` is `p`. A pointer parameter has two C# names, the box `Ꮡp` and the reference `p` to what it points at, so
the converter removes the parentheses around every variable that holds a pointer, or a value of a type parameter,
before it reads a function body, and `(p)` takes the box wherever `p` does:

<!-- source: src/tests/Behavioral/ParenthesizedPointer/main.go:31-32 -->
```go
	x := (p)
	x.n++
```
<!-- source: src/tests/Behavioral/ParenthesizedPointer/main.cs.target:64-65 -->
```csharp
    var x = Ꮡp;
    x.n++;
```
A dereference, `(*p).n`, keeps its parentheses.

<!-- Before it, `x := (p)` was `var x = (p);`, a copy of the struct, and a later write through x was lost; a call, a
return, a comparison and an element did not compile. converter parenPointerNames.go; behavioral ParenthesizedPointer;
TestAParenthesizedPointerNameEmitsAsThePlainOne. Found with hugo's common/hugio tests, `qt.New((t))`. -->

## Parentheses around a pointer method's operand change nothing
A pointer method called on an addressable value takes the value's address, so Go's `(r).get()` is
`(&r).get()`, exactly as `r.get()` is. Where the file is parsed, the converter removes the parentheses
around the base of every selector and index whose bare form is the same expression (an identifier, a
selector, an index), as it does for an [address-of operand](#parentheses-around-an-address-of-operand-change-nothing),
so a parenthesized receiver converts as the plain one does:

<!-- source: src/tests/Behavioral/ParenPointerMethodOperand/main.go:55-57 -->
```go
	(r).get().Inc()
	((r)).get().Inc()
	(r).bump()
```
<!-- source: src/tests/Behavioral/ParenPointerMethodOperand/main.cs.target:59-61 -->
```csharp
    Ꮡr.get().Inc();
    Ꮡr.get().Inc();
    r.bump();
```
The same holds for a package variable (`Ꮡg.get()`), an array element (`Ꮡarr.at<C>(1).get()`), a value
parameter or receiver (heap-boxed, as it is for the plain call), a method value (`f := (r).bump` binds
`Ꮡr.bump`) and a deferred call. Parentheses that are part of the expression stay: around a
dereference, `(*q).get()`, and around a conversion, `((*T)(p)).f`.

**Why.** The receiver rules match the operand's shape, and so does the analysis that heap-boxes a
variable a pointer method is called on. A parenthesized operand matched none of them: the method was
called on the value and did not compile, and a method value or deferred call through the parentheses
bound a copy of the variable, so the method's writes were lost. The parser knows no types, so the
parentheses go around every selector's and index's base, a field's or a value method's too; no package
of the standard library writes one. <!-- 2026-12-01, G's address-chain hunt root K2 (300 cells, CS1929), COORD 203736Z. Census over go1.26.11 std on windows/amd64, linux/amd64, darwin/amd64 and linux/arm64: zero parenthesized selector or index bases of any kind. In the behavioral corpus ShadowedAssignTargetShapes moved three lines. At base the method value emitted `Ꮡ((r)).bump` and the deferred call `Ꮡ((Ꮡr.Value)).bump`, both copies. -->
(Guarded by the `ParenPointerMethodOperand` behavioral output test: G's witness, a local under one and
two pairs of parentheses, a package variable, a pointer, the receiver of a pointer method and of a value
method, a value parameter, array and slice elements, a parenthesized index base, a method value, a
deferred call, and as near misses a parenthesized field, value methods and a pointer result; and by
`TestSelectorAndIndexBaseParenthesesAreRemovedAtParse`, which pins the parsed form.)

## A field selected off an explicit dereference is the implicit field: `&(*r).c` is `&r.c`
Go's `(*x).f` and `x.f` name the same field when `x` is a pointer to a struct. On an address-of
operand's path the converter rewrites the explicit form to the implicit one after the load, beside the
range-over-func lowering, so every address rule and every analysis that boxes what is address-taken
sees the one form. A pointer receiver takes its box, as `&r.c` gives it:

<!-- source: src/tests/Behavioral/AddressOfFieldOffExplicitDeref/main.go:24 -->
```go
func (r *St) rStarNested() { p := &(*r).in.x; p.Inc() }
```
<!-- source: src/tests/Behavioral/AddressOfFieldOffExplicitDeref/main.cs.target:34-35 -->
```csharp
internal static void rStarNested(this ж<St> Ꮡr) {
    var p = Ꮡr.Ꮡin.Ꮡx;
```
A parameter, a local, a pointer field and a package variable take the forms their implicit spelling
takes, `q.Ꮡin.Ꮡx`, `q.at(St.Ꮡa, 0)` for `&(*q).a[0]`, `o.p.Ꮡin.Ꮡx` for `&(*o.p).in.x`, and so does
the parenthesized dereference, `&(*(r)).c`. A double pointer keeps its dereference, since `(*pp).c` is
not `pp.c`:

<!-- source: src/tests/Behavioral/AddressOfFieldOffExplicitDeref/main.cs.target:106 -->
```csharp
    var p = (pp).Ꮡc;
```

An element of a pointer to an array is the same: `(*p)[i]` is Go's long spelling of `p[i]`, so its address, and
the receiver of its pointer method, are the pointer's element, at any depth:

<!-- source: src/tests/Behavioral/ExplicitDerefElementAddress/main.go:148 -->
```go
	r := &(*p)[1][0]
```
<!-- source: src/tests/Behavioral/ExplicitDerefElementAddress/main.cs.target:179 -->
```csharp
    var r = p.at<array<nint>>(1).at<nint>(0);
```
A pointer to a slice keeps its dereference, since Go indexes a slice through a pointer only that way. <!-- 2026-12-22, the A reviewer's probe of ordinary code: `&(*p)[1][0]` was `Ꮡ(p.Value)[1].at<nint>(0)` (CS0021). The rewrite had covered an index only under a field. Found with it: `&(*p)[1]` was `Ꮡ(p.Value).at<nint>(1)`, a box over a copy of the array value, and a defined array type with no elements yet made them in that copy, so `type row [2]int; var r row; p := &r; *(&(*p)[0]) = 5` left r zero with no diagnostic; and a method that keeps its receiver, `(*p)[1].keep()`, kept the copy's. Guarded by the `ExplicitDerefElementAddress` behavioral output test and by `TestAddressOfFieldOffExplicitDerefIsTheImplicitForm`. -->

**Why.** The address rules match the operand's shape rooted at a variable, and the explicit
dereference matched none of them past its first field. On a pointer receiver even `&(*r).c` was
`r.Ꮡc` over the `this ref` value (CS8917), because the scan that gives a method its receiver box
looks for `&r.f`; `&(*q).a[0]` was `Ꮡ(q).a.at<C>(0)` (CS1061); and `&(*q).in.x` compiled to
`Ꮡ((q).@in).Ꮡx`, a box over a COPY of `q.in`, so the write through it was lost. The parentheses
around an address operand are removed where the file is parsed, before `go/types` runs; this
rewrite needs the types (`x` must be a pointer to a struct, not a `**T` or a type parameter), so it
runs after the load, and the rewritten selector is checked apart, its selection (the implicit one)
brought into the load's information alone. The base is any expression whose type is a pointer to a struct: a variable, a field
reached through another dereference (`(*(*q).q).in.x`, whose inner `(*q).q` is rewritten in turn), a
dereferenced double pointer (`(**pp).in.x` is `(*pp).in.x`), a call or an index. Go evaluates it once
in either spelling, and the rewrite moves it rather than copying it. A field selected off an explicit
address of a variable is that variable's field, `(&s).in.x` is `s.in.x`, which boxed a copy in that
spelling too. A base holding a function literal is rewritten as any other: its nodes are unchanged,
so only the selector's own record is replaced, and the literal is never declared twice. <!-- 2026-12-02, the account A review of 8894c5d336 (CLEAR WITH NITS), SHOULD-FIX: such a base was declined (checking it again in the load's information would declare the literal's parameters anew), so `&(*func() *St { return g }()).in.x`, `&(*id(g, func() int { return 1 })).in.y` and `&(*ps[func() int {…}()]).in.x` still boxed a copy, as at c7c20458cb; the reviewer's fix, a check apart whose selector entries alone are copied back, removes the reason for the decline (COORD 12-02). --> <!-- 2026-12-02, the account A review of c7c20458cb, FOUND 1 (COORD 140508Z): the rewrite first admitted only a variable named by identifiers, so `&(*f()).in.y`, `&(**pp).in.x`, `&(*(*q).q).in.x` and `&(*ps[0]).in.y` still boxed a copy, and `&(*f()).a[0]` was `Ꮡ(f().Value).a.at<nint>(0)`; every implicit twin was right. --> <!-- 2026-12-02, COORD: the FINDING from the A1/K5 fold (an address of a field of a dereferenced receiver or parameter), sized and fixed in its own seat. Std census over go1.26.11: 0 two-field or parenthesized sites, 2 one-field sites, both over a `**T` this leaves alone. A named pointer type's two-field chain, `&q.in.x` with `type PS *St`, boxed a copy in the IMPLICIT spelling too, at master (COORD 12-02, sized after the explicit form): exprIsValueFieldOfPointer's root test read only an unnamed `*T`; it now routes the named wrapper as a pointer local, `q.of(St.Ꮡin).Ꮡx`. And `&q.a[1]` on a named pointer emitted `q.at(St.Ꮡa, 1)`, which the generated wrapper did not declare (CS1501, loud, at master): PointerTypeTemplate now forwards the box's field-element `at` overloads (COORD 12-02). Std reach: 29 named pointer wrappers, 6 outside _test files. -->
(Guarded by the `AddressOfFieldOffExplicitDeref` behavioral output test: a pointer receiver one field,
parenthesized, two fields, an element and an element's field; a parameter the same ways; a local; a
pointer field; a package variable; a named pointer type; a generic receiver; a double pointer; and a
struct with a field named `Value`, which the explicit form's `(r).Value` named (P3's probe pk); a named
pointer type two fields deep, implicit and explicit, as an address, a call and a local; a named
pointer type's array element, implicit and explicit; a field reached through another dereference, a
dereferenced double pointer, a call as an address and as an argument, an index, an element off a call,
a dereferenced address and an explicit address; a base holding a function literal (called, as an
argument and as an address, passed as an argument, in an index, with a parameter shadowing the
enclosing one, and an element off one); and by `TestAddressOfFieldOffExplicitDerefIsTheImplicitForm`, which pins the emitted
forms and holds each of those bases to its implicit twin's line.)

## `&*p` is `p`, after Go's nil check
The address of the variable a pointer indirection denotes is the pointer itself, so `&*p` yields `p`.
Go still evaluates `*p`, so a nil `p` panics at the expression although nothing is read through it.
It renders as the pointer's box followed by golib's `nilcheck()`, which throws Go's nil dereference
panic for a nil pointer and otherwise returns the same box:

<!-- source: src/tests/Behavioral/AddressOfFieldThroughConversion/main.go:110 -->
```go
	s := &*r
```
<!-- source: src/tests/Behavioral/AddressOfFieldThroughConversion/main.cs.target:84 -->
```csharp
    var s = r.nilcheck();
```
A pointer conversion is the operand as it stands, `@unsafe.Pointer.To<rec>(gp).nilcheck()`; a named
pointer type (`type recp *rec`) is a generated wrapper over the box and the expression yields a plain
`*rec`, so the wrapper is converted first, `((ж<rec>)np).nilcheck()`; and a type parameter whose only
type is a pointer (`[P *T]`) is erased to that pointer, so it is the box already.
Parentheses between the two operators change nothing: `&(*p)` is the same expression and renders the
same way. The runtime replaces a slice header in place through one, `&(*arenaList)` in
`(*mheap).sysAlloc`.

**Why.** The form this replaces was `Ꮡ(~p)`: the address-of builtin over the dereferenced VALUE, a new
box holding a copy of the pointee, so every write through the result was lost and the result was never
equal to `p`. ccgo spells the member of a C union that is the whole object this way,
`*(*uint64)(unsafe.Pointer(&*(*struct{ Fi [0]uint64; Ff float64 })(p))) <<= n`, which is how libc's
`fmod` and `remquo` shift the bits of a double; with the copy, both lost their writes. The member is
named for the operation Go's compiler lowers the form to (NilCheck: panics if the pointer is nil,
returns it unmodified), and it is an extension, not an instance member, so a null reference, the other
managed spelling of a nil pointer, takes Go's panic and not a `NullReferenceException`.
<!-- 2026-11-15, sqlite-cs wall W9b, the third of three spellings G's corpus read named (COORD ruling 20261115T065612Z: a golib member, not an inline throw). Census of Go source: 10 sites in std, all in crypto/internal/boring/sha.go (build tag boringcrypto, not in the corpus); 0 in the behavioral corpus. -->
<!-- 2026-11-15, corrected the same day: that census was a text search (`&*` before a name or a parenthesis) and counted lines. Read off the syntax tree (docs/phase4/probes/p2-addr-deref-census) std has 16 sites: 15 in crypto/internal/boring/sha.go and runtime/malloc.go:899, `&(*arenaList)`, which is the one changed line of the seat's -stdlib footprint on each target (predicted 0; BOARD, the dated block under the W9b row). -->
`nilcheck()` is called on the box, so a function that writes `&*p` over a parameter keeps that parameter a box: the
parameter is not lowered to a `ref` one. A method that writes `&*r` over its receiver takes the receiver as a box too.
Where the callee's own parameter is lowered, `f(&*p)` passes `ref (p.nilcheck()).DerefOrNull()`. (Guarded by the
`ReAddressedPointer` behavioral test, and by `TestReceiverUsedAsPointerValue` for the receiver.)

The pointer constraints the type-parameter erasure declines (`~*T`, a union of pointers, a pointer
constraint with methods) keep their current emission as a whole, this form included.
(Guarded by the `AddressOfFieldThroughConversion` behavioral output test: a write through `&*r`
compared with `r`, the whole-object union stored and shifted through a conversion, a named pointer,
two indirections, a type parameter, a parenthesis between the two operators over a struct pointer and
over a slice pointer, and the panic text of a nil pointer; by
`AddressOfFieldThroughConversionNative`, linux only, for libc's shift over pages the kernel owns; and
by GolibTests' `PointerNilCheckTests`, one arm per spelling of a Go pointer and of nil.)

## A dereference whose value the program does not use is written with its nil check
`_ = *p` and `_ = p.v` are nil checks in Go: a nil `p` panics at that line although nothing takes the value. A pointer
parameter that needs no box is a C# reference to the struct, and C# carries out no read through a reference where nothing
takes the value, so the check is written in words with golib's `nonnil`:

<!-- source: src/tests/Behavioral/NilDereferenceOfUnusedValue/main.go:115 -->
```go
func param(p *node)           { _ = p.v; steps++ }
```
<!-- source: src/tests/Behavioral/NilDereferenceOfUnusedValue/main.cs.target:300-303 -->
```csharp
internal static void param(ref node p) {
    _ = builtin.nonnil(ref p).v;
    steps++;
}
```
A local variable that only `_ =` reads counts as well: `x := p.v; _ = x` checks `p` where `x` is set. A pointer that an
expression dereferences twice is checked once. A value that the program does use needs nothing, since its read throws; and
so does an operand of a call or of an index, which C# reads to pass it on.

A method value of an interface is the same kind of check: `f := s.Speak; _ = f` panics in Go where `s` is a nil interface.
C# drops a delegate that nothing uses, so the check is written there too. A method value of a type parameter's variable
does not get it: [Known issues](../KnownIssues.md#a-method-value-of-a-nil-interface-that-is-never-used-does-not-panic).


<!-- source: src/tests/Behavioral/NilDereferenceOfUnusedValue/methodvalues.go:52 -->
```go
	try("local", func() { f := s.Speak; _ = f })
```
<!-- source: src/tests/Behavioral/NilDereferenceOfUnusedValue/methodvalues.cs.target:83-88 -->
```csharp
    @try("local", [GoFunc("methodValues.func1")] () => {
        
        var sʗ2 = sʗ1;
        var f = builtin.nonnil(sʗ2).Speak;
        _ = f;
    });
```

The address of a field dereferences too: at `x := &p.w` a nil `p` panics, whether or not `x` is used. There the box
itself refuses, at `var x = p.Ꮡw;`, both for a nil variable and for the box that stands for the word `nil` or for a nil
embedded pointer.

A value that may be nil itself (a slice, a map, a pointer, a func) or that is of a type parameter's type is read and
written through `ValueSlot`: `*p = x` is `p.ValueSlot = x;`. `ValueSlot` takes the value as it is, nil or not, and
refuses the nil pointer itself. That one is a single object for all nil pointers of a type, so it has no slot to give:
a store into it would be read back through every other nil pointer. (Guarded by `NilPointerPanic`, slots.go.)

Guarded by: `NilDereferenceOfUnusedValue`, `NilEmbeddedPointerAddress`, `TestADiscardedDereferenceChecksItsPointer`,
`TestAnUnusedMethodValueChecksItsInterface`.

## `unsafe.Pointer(p)` on a pointer PARAMETER renders the box, never a deref
A pointer parameter is emitted as the box `ж<T> Ꮡp` plus a deref'd VALUE alias
(`ref var p = ref Ꮡp.DerefOrNull()`; the strict `ref Ꮡp.Value` when this rule was written). Taking its address through
that alias —
`@unsafe.Pointer.FromRef(ref p)` — forces the alias to be materialized, so the entry-time deref
raises a nil-pointer panic for a **nil** argument, even though Go never touches the pointee and
`uintptr(unsafe.Pointer(nil))` is defined to be `0`.

Nil out-pointers are idiomatic in the syscall wrappers. `DuplicateHandle` takes `lpTargetHandle
*Handle` as nil together with `DUPLICATE_CLOSE_SOURCE` to close a handle *without* receiving a
duplicate, and `syscall.StartProcess` does exactly that in a deferred call — so spawning any child
process panicked there.

The address comes from the **box**: `@unsafe.Pointer.FromPinnedBox(Ꮡp)` (`(uintptr)Ꮡp` under an enclosing
`uintptr(…)`, per the dead-wrapper peephole above). golib's
`implicit operator uintptr(ж<T>)` already yields precisely the address Go wants — `0` for a nil box,
the aliased address for a native pointer (above), the pinned storage otherwise. Rendering the box
also removes the bare value reference from the body, so an otherwise-unused alias is dropped as dead
by the scan described under *A pointer parameter used only through its box gets no deref VALUE alias*
and the entry deref disappears with it. This holds for every pointee shape, including a named-numeric
pointee (`*Handle`) and a pointer-to-pointer (`**uint16`).

A pointer **receiver** with a box renders it the same way. Only a `this ref T` receiver keeps the `FromRef`
form, because it has no box to address.
Guarded by `NilPointerParamUnsafePointer` (nil and non-nil arguments across all three pointee shapes,
plus a case where the value alias stays genuinely live so the box rendering must not drop it).

## A reference-type-pointee pointer parameter uses the nil-check-free `.ValueSlot` deref alias

(This arm is superseded: every pointer parameter's entry alias is now the nil-deferring
`DerefOrNull()`, whose non-nil path IS `ValueSlot` — see *A pointer PARAMETER is nil-deferring for
exactly the reason a receiver is*, above. The record of why the arm existed follows.) The entry
deref-alias for a pointer parameter was `ref var p = ref Ꮡp.Value`. The `.Value` getter
throws `NilPointerDereference` when the box reports `IsNull` — for a MANAGED box, `m_val is null`.
That is correct when the pointee is a VALUE type (a null `m_val` means a genuinely nil pointer). But
when the POINTEE is itself a reference type — `*error`, `*[]T`, `*map[K]V`, `**T`, `*func(…)`,
`*chan T` — the box holds the reference VALUE directly, and that value is legitimately null when it
is the zero value (a nil interface/slice/map). The pointer is still a valid, non-nil box (`Ꮡ(err)`),
so establishing the entry ALIAS is a read of the held value, not a dereference of the box: in Go,
`*(&err)` of a nil `error` yields nil, no panic. `.Value`'s `IsNull` check misfires on `m_val is
null` and panics spuriously at function entry — text/scanner's `digits(…, invalid *bool)` and, for a
reference pointee, text/tabwriter's `handlePanic(err *error)` (deferred from `Write`, whose `err` is
a nil named-return interface) crashed with a nil-pointer panic before `recover()` even ran. The fix:
when the pointee `isInherentlyHeapAllocatedType`, emit the nil-check-free `.ValueSlot` accessor
(`ref var err = ref Ꮡerr.ValueSlot`), mirroring `namedResultBoxAccessor` — a named result of the same
type already reads this way. `.ValueSlot` returns the same real `m_val` slot as `.Value` in every
non-throwing case, so write-through and non-null reads are byte-behaviorally identical; only the
spurious-panic case changes. The swap was value-preserving corpus-wide (full behavioral suite Output
0-fail). <!-- 49 stdlib files + 10 behavioral goldens --> (Guarded by the `PointerToInterfaceParamDeref`
behavioral test
— a `*error` parameter read through inside a deferred recover/re-panic where the pointee is nil at
address-of time; before the fix the entry alias NREs, after it prints the re-panic message,
output-compared vs `go run`.) ⚠ That fixed only the spurious CRASH. The SEPARATE latent defect it left — a
non-heap-promoted
address-taken named return, where `Ꮡ(err)` boxed a COPY so `*err = …` in the deferred handler wrote
the copy while `return err` read the original — is closed too: an address-taken named result is
heap-boxed (`heap<error>(out var Ꮡerr);` in text/tabwriter's `flush`; see *A NAMED RESULT routed to
shared storage declares its box too*, above).

The value-type nilable case — a genuinely nil `*rune`/`*bool`/`*int` optional-out-param, deref'd only
under a body VALUE guard — was once handled by a companion **call-site nil-argument**
detection, and is now subsumed by the unconditional nil-deferring entry alias (see *A pointer
PARAMETER is nil-deferring for exactly the reason a receiver is*). The problem it solved is worth
keeping on the record, because it is the cleanest demonstration of why an entry-alias policy cannot be
an analysis: `collectNilSafePtrParams` scanned only the body for `param == nil`/`!= nil`, so
text/scanner's `digits(ch0 rune, base int, invalid *rune)` — whose sole deref `*invalid == 0` sits
behind `ch >= max` (never `invalid != nil`) and which is called `digits(ch, 10, nil)` — kept the
strict `.Value` entry hoist and NRE'd at entry, where Go never dereferences (`ch >= max` is false on
the nil-call path). The remedy was a package-wide pre-pass (`collectNilArgPtrParams`) recording, per
`*types.Func`, the pointer-parameter positions ever passed the untyped `nil` at a call site — which
worked, but only for SAME-package call sites, because the converter processes one package at a time.
A parameter passed nil solely from another package stayed strict and stayed broken; that residual is
what `.DerefOrNull()` closes structurally, and the pre-pass was deleted with the rest of the analysis.
(Still guarded by the `GuardedNilPointerParamDeref` behavioral test — a `*int` out-param deref'd under
an `i >= base` guard, called once with a real pointer and once with nil; NREs at the entry hoist under
either predecessor, matches `go run` now without one.)

**A `*bool` on the right of `&&` or `||` is compared, not named.** `p != nil && *p` is `Ꮡp != nil && p == true`
(`guardedBoolDeref`, `operandOrder.go`). The C# compiler writes `a && b` as `a & b` when `b` is a plain local or parameter,
where the read cannot be observed. It does so for a `ref` local and a `ref` parameter too, and there the read of a null
reference faults: `Ꮡp != nil && p` threw for a nil `p` (esbuild's `lowerFunction`, SDK 10.0.404, Debug and Release). Any
other operand is read behind the left one, so `!p`, `p.flag`, a comparison and a named bool's conversion `(bool)f` keep
their form. The same row guards it.

## A pointer-element composite literal takes the box for a deref-aliased ident

A bare identifier element of a pointer-element composite literal (`[]*CommentGroup{c}`) renders
the pointer VALUE — the box `Ꮡc` — not the deref'd receiver ref-local `c`. Every named pointer
parameter is deref-aliased in C# (`ref var c = ref Ꮡc.DerefOrNull()`), and the bare name is the value
alias; the array element type is `ж<CommentGroup>`, so the alias form was CS0029 (go/ast's
`CommentMap.addComment` — the sibling `append(list, Ꮡc)` already took the box through the
call-argument pointer arm). The routing mirrors the struct-field pointer arm: the element index
is marked `argTypeIsPtr`, which convExprList turns into the pointer ident context:
<!-- source: src/core/go/ast/commentmap.cs:30 -->
```csharp
list = [c];
```
Gated to bare idents of pointer type — keyed elements (maps) and address-of/composite elements
manage their own pointer rendering. Guarded by the `PointerParamWalk` extension `collect` (the
literal arm and the append arm, aliasing proven by a post-collect write through the original).

## A pointer value passed to an `any` argument takes the box
A deref-aliased pointer passed WHOLE (as an argument, not `p.field`) to an EMPTY-interface (`any`)
parameter renders the pointer VALUE — the box `Ꮡp` — not the deref'd value alias `p`. Go boxes the
*pointer* into the interface, so dropping the box stores the pointed-to VALUE and loses pointer
identity: a later `x.(*T)` assertion (rendered `._<ж<T>>()`) then finds a bare `T` and panics
("interface conversion: … is T, not *T"). This is fmt's own `sync.Pool` round-trip —
`func (p *pp) free() { … ppFree.Put(p) }` (Put's parameter is `any`) feeding `newPrinter`'s
`ppFree.Get().(*pp)` — which crashed the SECOND time through the pool, blocking every multi-call fmt
program. Both a pointer RECEIVER and a plain `*T` PARAMETER take the box:
```go
func (p *pp) free()  { poolPut(p) }   // p is *pp (pointer receiver); poolPut(x any)
func keep(q *pp)     { poolPut(q) }   // a plain *T parameter, same shape
```
<!-- source: src/tests/Behavioral/PointerValueToInterfaceArg/main.cs:31-38 -->
```csharp
internal static void free(this ж<pp> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.buf = p.buf[..0];
    poolPut(Ꮡp.OrTypedNil());
}

internal static void keep(ж<pp> q) { poolPut(q.OrTypedNil()); }
```
The call is `poolPut(Ꮡp.OrTypedNil())`, not `poolPut(p)`: a `pp` value would lose the pointer's identity.
(The `OrTypedNil()` suffix is the other half of the same boundary — see
[A pointer crossing into an interface carries its static type](nil-and-zero-values.md#a-pointer-crossing-into-an-interface-carries-its-static-type-however-the-pointer-was-produced),
which generalized this arm from the call-argument slot to every empty-interface slot.)
This mirrors the composite-literal element arm above: the argument index is marked `argTypeIsPtr`,
which convExprList turns into the pointer ident context, so `convIdent` emits the parameter box
(`Ꮡp`) or the current method's direct-ж receiver box. It fires ONLY for the empty interface — a
NON-empty interface already routes the pointer through its `*T`→interface adapter (`interfaceTypes`),
and the two arms are mutually exclusive. A pointer LOCAL is excluded (it already holds its box
directly — the bare name IS the box), an `unsafe.Pointer` argument is excluded (not a `*types.Pointer`),
and the treatment fans out across a variadic `...any`. The receiver form reaches through a closure
too — `Ꮡs.Value.d.note(Ꮡs.OrTypedNil())` for `s.d.note(s)` inside a nested lambda (the database/sql `(*Stmt)`
shape). Guarded by `PointerValueToInterfaceArg` (a minimal sync.Pool-shaped free list round-tripping
a `*pp` via both a pointer receiver and a pointer param, each `.(*pp)`-asserted after the `any` hop —
the 2nd pool Get panicked before the fix) and the `NestedLambdaReceiverField` receiver-in-closure case.

---

[← Interfaces](interfaces.md) · [Index](README.md) · [Implicit Pointer Dereferencing →](implicit-dereferencing.md)
<!-- {% endraw %} -->
