# Multi-Result Values and Comma-Ok Forms

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#multi-result-values-and-comma-ok-forms)
Many Go functions return either a single value or a "value, ok"/"value, error" tuple, where only the declared return arity selects the behavior. You cannot differentiate C# overloads by return type alone, so the runtime types expose a second overload distinguished by an extra discard argument. For map access, the "comma-ok" read routes through a two-value indexer using the discard sentinel `ꟷ`:

<!-- illustration: not converter output -->
```csharp
var v1 = m["Answer"];            // single value: zero value if the key is absent
var (v2, ok) = m["Answer", ꟷ];   // comma-ok: (value, present?)
```

These two forms can behave differently — case in point, [type assertions](https://golang.org/ref/spec#Type_assertions): the single-value form panics on failure, while the comma-ok form returns safely with a boolean success result. Type assertions convert similarly, through a generated `_<T>()` accessor:

<!-- illustration: not converter output -->
```csharp
var t = i._<MyType>();              // panics on failure
var (t, ok) = i._<MyType>(ᐧ);       // comma-ok, safe
```

The asserted type is a **type position**, so an assertion to a **pointer** type renders the pointer *type* `ж<T>`, not a value dereference: `i.(*box)` → `i._<ж<box>>()`. (The starred-operand-is-a-type case previously emitted the type form only inside a `(*T)(p)` cast; a non-parenthesized `*type` fell through to the value-deref path and emitted `box.Value` — CS0426, since `Value` is not a member type of `box`.) (Guarded by the `TypeAssert` behavioral test's `*box` assertion; runtime hit this in `netpoll.go`'s `arg.(*pollDesc)`.)

**An assertion to a NAMED interface resolves at RUN TIME.** `h.(encoding.BinaryMarshaler)` — where `h` is a `hash.Hash32` whose dynamic type is `*digest` — needs no compile-time record: golib's `AdapterBinder` builds a wrapper for a structurally matching dynamic value from the interface's OWN assembly (see [*Every eligible interface carries runtime duck-typing shells*](interfaces.md#every-eligible-interface-carries-runtime-duck-typing-shells--the-sole-resolver-of-a-structural-assert)). That covers a dynamic type the asserting package cannot name — `math/bits` asserting `err.(runtime.Error)` on `runtime`'s unexported `errorString` — and one from a package converted later (`io/fs` asserting `fs.ReadDirFS` on `os.dirFS`). The `GoImplement` records that remain are the DEMANDED ones — an explicit conversion, a `var _ I = T{}` witness, a resolved-concrete empty-source assert — plus the `Promoted` and `ConstraintProxy` records; `ImplementGenerator` still emits a nominal adapter for each, the fast path for a declared conversion.

An earlier design recorded STRUCTURAL implementers at compile time instead — at each assertion site (`recordAssertConcreteImplementers`), at each named-interface declaration (`recordLocalConcreteImplementers`) and in the `-tests` type-side scan (`recordTestPackageImplementers`), with a shape gate and a name-collision prune between them. It was retired<!-- 2026-07-25 --> because each recorder guessed an assertion's dynamic type by enumerating the types it could name, and so was blind by construction to a dynamic type in a later-converted assembly. (Guarded by behavioral tests that carry ZERO nominal records for the pairs they assert — `DerivedInterfaceStructuralProbe`, `OptionalInterfaceStructuralAssertion`, `InterfaceToInterfaceAssertion`, `AnonIfaceThroughPointerAdapter`, `IfaceToIfaceNarrow` — so their output comparison IS the shell-resolution proof.)

<!-- Retired text, moved here on 2026-10-22 (docs review) from the page body; kept as the record of the
     compile-time structural recorders and their measured footprint.

**An assertion to a NAMED interface must record the concrete implementation, even from a non-empty interface source.** At run time `_<T>()` resolves a NAMED target interface *only* through a compile-time `GoImplement` adapter (golib `TryTypeAssert`'s structural duck-typing path exists only for anonymous interfaces — a named interface with no generated `ᴛAs` method is treated as a miss, not converted). So `h.(encoding.BinaryMarshaler)` — where `h` is a `hash.Hash32` whose dynamic type is `*digest` — needs `[assembly: GoImplement<digest, encoding.BinaryMarshaler>(Pointer = true)]` or it panics at run time (`interface conversion: … not encoding.BinaryMarshaler`), *after compiling cleanly*. The converter recorded such implementations only for an **empty**-interface source; a non-empty interface source (the common `hash.Hash32`/`sort.Interface`/… case) recorded nothing, because `getUnderlyingType` on an interface-typed expression yields the interface, not the concrete dynamic type. `convTypeAssertExpr` now, for a non-empty interface source asserting to a **named** target interface, enumerates the package's concrete types that implement **both** the source and target interfaces — exactly the dynamic types the assertion can succeed on — and records a `GoImplement` for each (probing the value then the pointer form, so a pointer-receiver `MarshalBinary` records against `*digest`). The both-interface filter keeps the set tight (adler32 → just `digest`); an **anonymous** target interface is excluded (it resolves through its `ᴛAs` method and needs no adapter, so recording one would be dead machinery). Known limitation: only the current package's scope is scanned, so an external `p_test` assertion whose concrete type lives in the package under test, or a dynamic type imported from a third package, is not yet covered. This unblocked the `hash/*` marshal round-trips (`TestGoldenMarshal`). (Guarded by the `InterfaceToInterfaceAssertion` behavioral test — a `Stringish`-typed value asserted to a named `Marshaler` it implements, plus a comma-ok miss on a type that does not, output-compared vs `go run`; the pre-fix converter panics at the assertion.)

**A named interface's DECLARATION site also records its same-package structural implementers.** The assertion-site recorder above fires only where a package itself performs the assertion, so it generates an adapter only when the ASSERTING package can NAME the concrete dynamic type. When it cannot, the code compiles yet the assertion misses at run time: `math/bits` asserts `err.(runtime.Error)` on `runtime`'s `overflowError`/`divideError` panic values, whose dynamic type is the unexported `errorString`. `runtime` never itself casts `errorString` to `runtime.Error` — its plain `error` casts recorded only `errorString → error`, never `errorString → runtime.Error`, which `errorString` satisfies STRUCTURALLY through its value-receiver `RuntimeError()` method — and `math/bits` cannot name the unexported `errorString`, so no site ever recorded the pair and `err.(runtime.Error)` returned `ok = false`, NRE-ing on `e.Error()`. `visitInterfaceType` now, at each non-lifted non-constraint named-interface DECLARATION, records a `GoImplement` for every SAME-PACKAGE concrete type whose method set structurally satisfies the interface (`recordLocalConcreteImplementers`), sharing the value-then-pointer `recordIfImplements` probe with the assertion-site recorder. The producer runs in the concrete's HOME assembly — exactly where the go2cs-gen adapter must be generated — so the fix needs zero generator/`golib` change; `errorString` records against `ΔError` in `runtime`'s own `package_info.cs` and `math/bits` resolves through it. The scan is deliberately EAGER: same-package, non-interface, non-generic concrete types, structural (no cast required), with NO gate on the assertion actually occurring and NO gate on the concrete being exported (`errorString` is unexported yet escapes via the exported panic value). It COMPLEMENTS the assertion-site recorder (commit fcfe4a948) — which still covers cross-package concrete dynamic types the declaration-site scan cannot see (an external `p_test` assertion, or an imported dynamic type).

Measurement (an isolated A/B full-stdlib reconvert) put the blast radius at just **102 net-new `GoImplement` records, 7.1 % over a 1442-record base** — no VOLUME gate was needed. Most of the gross additions are a CLEANUP, not new surface: a concrete→interface pair a downstream consumer used to record redundantly at its own cast site (`go/parser` held 49 `*ast.Ident`/… → `ast.Expr`/`Stmt`/`Decl` records) now lives once in the producing package (`go/ast`, +96), and consumers drop the duplicate through the existing `importedValueImplements` dedup — the record migrates to the assembly where the adapter belongs.

One narrow SHAPE gate WAS forced, by the build rather than by volume: `recordIfImplements` skips a pair whenever the go2cs-gen adapter could not FORWARD one of the interface's methods (`adapterCannotForward`). The generator names a forwarding target in exactly one step — `this.M()` for a method whose receiver is the type itself, or `this.Field.M()` for one reachable through a SINGLE embedded field (its receiver is that field's own type). Two shapes fall outside that and compile to an adapter referencing a non-existent member:
- a method PROMOTED FROM AN EMBEDDED INTERFACE field (go/types gives it an interface receiver) — **CS1929**, `context.afterFuncCtx`, whose `Deadline` promotes from `cancelCtx`'s embedded `Context` interface while `Done`/`Err`/`Value` are concrete `cancelCtx` methods;
- a method reached through TWO OR MORE embedded structs (its receiver is neither the type nor any direct-field type; the generator hops to the first field only, one level too shallow) — **CS1503**, a `rig{Device{Sensor}}` whose `Label` lives on the twice-embedded `Sensor` (guarded directly by the `CrossPkgUser` behavioral test).

The gate lives in the shared helper so both recorders honour it, and it only ever SHRINKS the recorded set — it drops zero pre-existing records (the compiling corpus is green without any of these shapes), so the corpus stays a strict subset of what already compiled: no new CS1929 or CS1503. This unblocked `math/bits`' `TestDiv*Panic{Overflow,Zero}` assertions (5 of 6 validate end-to-end through the reconstructed adapter; the 6th, `TestDiv32PanicZero`, is gated by an unrelated `golib` gap — a hardware `DivideByZeroException` is not re-presented as a Go `runtime.Error`, and `Div32` alone relies on the implicit division panic rather than an explicit `panic(divideError)`). (Guarded by the `OptionalInterfaceStructuralAssertion` behavioral test — a `widget` that structurally implements a narrower `Tagger` interface, never cast to it, held as `any` through a `[]any` and asserted to `Tagger`; the `any`-typed operand makes the assertion-site recorder record nothing, so the declaration-site producer is the SOLE source of the `widget → Tagger` adapter, output-compared vs `go run`.)

**A second gate is a NAME collision, resolved at write time.** The `adapterCannotForward` shape gate was measured against a corpus build that reported only the long-standing `reflect/value.cs` `.Clone` blocker — but MSBuild SKIPS a failed project's dependents, and `flag` and `compress/zlib` both reach `reflect` through `fmt`, so neither was ever built. With `.Clone` fixed, `compress/zlib` surfaced **CS0102 + CS0111 ×5**: go2cs-gen composes an adapter class name from the LAST DOT SEGMENT of each side (the same naming `adapterTypeRef`/`valueAdapterTypeRef` emit at cast sites), so `zlib`'s OWN `Resetter` and the `compress/flate` `Resetter` that its `*reader` also implements both compose `readerжResetter` in `zlib_package` — two `.g.cs` files declaring one class. The FORM is part of the name (the `ж` pointer prefix vs the `ᴠ` value infix), so only same-form pairs collide.

The loser must be chosen by ORIGIN, not by record order: `writePackageInfoFile` now tracks, per recorded pair, whether EVERY producer was the declaration-site structural recorder (`structuralOnlyImplementations`; a DEMANDED record from any emitted cast/assertion site wins permanently), and its collision prune drops a structural-only pair whose adapter name a demanded pair already owns. That is the safe direction: no emitted C# names a structural-only pair's adapter — it exists solely so a run-time assertion can resolve — whereas dropping a DEMANDED pair strands a real cast site on a class the generator never emits (CS0246). Two colliding structural-only pairs are broken by keeping the lexicographically first, so the outcome is deterministic regardless of map iteration order. A pair the ALIAS dedup will skip (the qualified duplicate of a record already carried under a package type alias) is excluded from ownership — `CrossPkgUser`'s `type Tagged = CrossPkgLib.Labeled` records `badge` under both names, and the qualified one would otherwise evict a local `Labeled` pair while itself emitting `badgeᴠTagged`. Corpus-wide the prune removes exactly one record. (Guarded by `CrossPkgUser`: `*dial` satisfies both the local `Labeled` and the foreign `CrossPkgLib.Labeled` and is cast to the foreign one, so the two pairs compose one `dialжLabeled`; without the prune the build fails `CS0102: 'main_package' already contains a definition for 'dialжLabeled'`.)

**RETIRED (2026-07-25) — the two recorders above, plus the test-package scan, are GONE; a named-interface assert now resolves at RUN TIME.** Everything from "An assertion to a NAMED interface must record…" through the ORIGIN paragraph is HISTORY, kept because it explains records that still exist. Its founding premise — that `TryTypeAssert` can only resolve a named target through a compile-time `GoImplement` adapter — stopped being true when the tiered interface shells landed (see *Every eligible interface carries runtime duck-typing shells*): `golib`'s `AdapterBinder` now constructs a wrapper for a structurally-matching dynamic value from the interface's OWN assembly, so the three STRUCTURAL producers — `recordAssertConcreteImplementers` (assertion site), `recordLocalConcreteImplementers` (declaration site) and `recordTestPackageImplementers` (`-tests` type-side scan) — were deleted along with `recordIfImplements`, `adapterCannotForward` and the `structuralOnlyImplementations` collision prune they existed to arbitrate (~495 lines). They were never sound, only useful: each GUESSED an assertion's dynamic type by enumerating types it could name, and was blind by construction to a dynamic type in a later-converted assembly (`io/fs` recorded `subFS`, never `os.dirFS`). What REMAINS is every DEMANDED record — an explicit conversion, a `var _ I = T{}` witness, a resolved-concrete empty-source assert — plus the `Promoted` and `ConstraintProxy` records; `ImplementGenerator` is untouched, so a declared conversion still gets its nominal adapter, still the ~1.1 ns fast path. The corpus effect, measured on a seeded 305-package reconvert: **1535 → 1324 records, −335 / +124 across 53 packages**. Of the 335 dropped, 73 RELOCATE — the pair moves from the provider package to each consumer that demands it, so the emitted reference changes shape (`io.SectionReaderжReader` → `io_SectionReaderжReader`, and `(Scored)(Verdict)4` → `new CrossPkgLib_VerdictᴠScored(…)`) — and 262 are simply gone; a scan of all 1919 corpus `.cs` finds **261 of those 262 named by no emitted C# whatsoever**, which is the direct measurement of how speculative they were. Of the 124 added, 117 are the consumers' half of those relocations and 7 are base-interface records the interface-inheritance prune had been suppressing under a now-deleted derived-interface record (`flag.textValue → Value`, `net.UnknownNetworkError → error`, `runtime.errorString → error`, …). (Guarded by five EXISTING behavioral tests that now carry ZERO nominal records for the pairs they assert — `DerivedInterfaceStructuralProbe`, `OptionalInterfaceStructuralAssertion`, `InterfaceToInterfaceAssertion`, `AnonIfaceThroughPointerAdapter`, `IfaceToIfaceNarrow` — so their output comparison IS the shell-resolution proof; and operationally by the banked suites, `testing/quick` 8/8 being the direct one, since its `myStruct → Generator` record was the test-package scan's sole consumer.)
-->

**A local named-FUNC value record is exempt from the interface-inheritance prune.** Independently, `flag` failed **CS0246** on `boolFuncValueᴠValue` — a PRE-EXISTING defect the same masking hid, reproducible with the structural recorder reverted. A C# delegate cannot be a partial struct, so a `GoImplement` pair whose concrete is a named func type generates a per-interface `ᴠ` ADAPTER CLASS rather than an entry folded into the type's own base list. `flag`'s `boolFuncValue` is recorded against both `boolFlag` and `Value`, and `boolFlag` EMBEDS `Value`, so the subsumption prune dropped the `Value` pair as "covered by inheritance" — true for a partial struct, false for an adapter class, which is per-exact-interface. The ж-pointer form and the foreign-value form were already exempt (`adapterClassImplementations`); the local named-func value form now registers there too, so `flag.cs`'s `new boolFuncValueᴠValue(…)` keeps its record. This is the same reasoning that exempts `net_ConnᴠWriter.ᐧFrom(…)`, applied to the one adapter-class shape the list had missed.

**The run-time structural match for an ANONYMOUS interface is SIGNATURE-aware, not name-only.** *(The tiers this rule gates are described under* Every eligible interface carries runtime duck-typing shells*: one per-interface itab cache, and a shell `AdapterBinder` builds. The signature-aware matching rule below is current.)*<!-- history: the ᴛAs conversion was retired 2026-07-25 in favour of the duck-typing shells, and the two memoized tiers were folded into one per-interface itab cache on 2026-07-26. --> An assertion to an anonymous (dynamically declared) interface — `x.(interface{ Unwrap() []error })` — does not resolve through a compile-time `GoImplement` adapter; it resolves at run time in `golib`, where `Cache<TInterface>.Implements` decides whether the value implements the interface before a shell is built. A gate that compared only method **names** would conflate shapes, so two anonymous interfaces that share a name but differ in signature — `errors.Is`'s emitted `is_typeᴛ1 { error Unwrap(); }` and `is_typeᴛ2 { slice<error> Unwrap(); }` — would be CONFLATED: a value whose `Unwrap` returns `[]error` would match *both*, and the wrong adapter (`error Unwrap()` bound to a `[]error`-returning method) could not be built. The check matches each interface method by NAME **and SIGNATURE** (parameter and return types), scoped to the value's actual Go method set: `TypeExtensions.StructurallyImplements` resolves the value's receiver element (a pointer box `ж<X>` exposes X's value- and pointer-receiver methods; a plain value `X` exposes only its value-receiver methods) and requires, for every interface method, an extension method with the same name whose signature matches (the candidate's first parameter is the receiver, which the interface method lacks). This also fixes a second defect on the SAME path: `GetExtensionMethodNames` collapses a closed `ж<X>` to the open `ж<>` generic definition (correct for MinBy-precedence single dispatch, wrong for a name-set membership test), so the old check admitted the pointer-receiver methods of *every* type — e.g. `ж<errorString>`, whose `errorString` has no `Unwrap`, matched `is_typeᴛ1` because `fmt`'s `*wrapError.Unwrap` was in the collapsed set. Open-generic receiver methods (methods on a Go generic type, whose signature carries type parameters that cannot be compared against a concrete interface signature) keep the prior name-only match. On the same fix, `error._<T>()` (the single-value assertion `err.(T)` on an `error`) now routes an INTERFACE target `T` — including a dyn anonymous interface — through this general machinery instead of casting the carrier to `error<T>` (which threw `InvalidCastException` when the dynamic value was a generated pointer/interface adapter rather than an `error<T>`), first unwrapping a pointer-sourced `IжAdapter` to its receiver box so the structural probe sees the dynamic `*T`. This unblocked `errors.Join`/`TestJoin` end-to-end and made `errors.Is` route wrapped/multi errors to the correct `Unwrap` arm. (Guarded by the `AnonInterfaceSignatureAssert` behavioral test — a value whose `Unwrap` returns `[]error` and one whose `Unwrap` returns `error`, each asserted against BOTH `interface{ Unwrap() error }` and `interface{ Unwrap() []error }`; the correct shape matches and dispatches, the wrong one misses. Output-compared vs `go run`; the pre-fix `golib` crashes the C# process at the conflated assertion.)

**An interface that EMBEDS another interface must collect only the base's INSTANCE, ORDINARY members — reflection's default `BindingFlags` leak the base's STATICS.** Go's `interface{ error; Temporary() bool }` (`net.Error`'s shape) converts to a `partial interface classify_type /*dyn*/ : error`, so both halves of the duck-typing machinery have to walk the C# base interface to see `Error()`. Both walks collected too much. golib's `TypeExtensions.GetInterfaceMethods` called `baseInterface.GetMethods()` with **default** flags (`Public | Instance | Static`) where the direct-member call above it correctly passes `BindingFlags.Public | BindingFlags.Instance` — and golib's hand-written `error` interface exposes static conversion helpers (`error.As<T>`).<!-- src/core/golib/error.cs:43 (`public static error As<T>(T target)`). The earlier text also named fmt.Stringer.As<T>, which the tip does not declare, and the retired ᴛAs method TypeGenerator stamped onto every dyn interface. --> So `StructurallyImplements` demanded a static `As` from the dynamic value's Go **method set**, which no Go type can ever satisfy: *every* embedding interface's structural probe answered FALSE, and an assert against a value that plainly has both methods returned a MISS. Symmetrically, go2cs-gen's `InterfaceDeclarationSyntaxExtensions.GetInterfaceMethods` walked `AllInterfaces` members with no `IsStatic` / `MethodKind` filter, so the Δ wrapper FORWARDED those statics — the two surviving `As` overloads emitted duplicate `AsByPtr`/`AsByVal` delegate types and `s_AsByPtr`/`s_AsByVal` fields (**CS0102** ×6, so the project did not even compile). Both walks now filter to instance, ordinary members; property/event accessors and constructors are likewise never Go interface methods. Note the base walk must stay TRANSITIVE — .NET's `Type.GetInterfaces()` already flattens an inheritance chain, so a 3-deep `interface{ named; Depth() int }` → `named : stringish` collects all three levels. (Guarded by the `DerivedInterfaceStructuralProbe` behavioral test: an anonymous interface embedding `error` asserted against a `*tempErr` that has `Error`+`Temporary` and a `*plainErr` that has only `Error`, plus a 3-deep embedding chain with a deepest-level negative control, output-compared vs `go run`. Pre-fix the project fails to compile; with only the gen half fixed it compiles and prints `not temporary` where Go prints `temporary=true msg=boom`.)

**A typed-error assert (`err.(*T)` / `err.(T)`) resolves through the SAME machinery — the `error<T>` carrier is only a special case.** `errorExtensions._<T>(this error)` is the overload C# picks whenever the assert operand is statically an `error` (`builtin._<T>(this object)` is less specific), and its body used to be a direct cast, `((error<T>)target).Target`. That only ever matched `golib`'s own reflective carrier — the object `error.As` builds — which **converted code never constructs**: an `error` produced from a Go pointer is a generated `IжAdapter` (`new fs.PathErrorжerror(Ꮡ(new PathError{…}))`), and one produced from a value is the implementing struct itself. So every single-value typed-error assert against real converted code threw `InvalidCastException` ("`PathErrorжerror` to `error<ж<fs.PathError>>`") — and because that is a raw CLR fault rather than a `PanicException`, Go's `recover` could not even see it. `os`'s `dirFS.Open` path-fixup (`err.(*PathError).Path = name`) died on it, taking `io/fs`'s `TestGlob`, `TestReadDirPath` and `TestReadFilePath` down as infrastructure errors. The comma-ok form was never affected: `err._<T>(ᐧ)` has no `errorExtensions` overload and already bound to `builtin`'s adapter-aware `TryTypeAssert`. `_<T>` now unwraps the `error<T>` carrier when the dynamic value actually IS one, and otherwise defers to `target._<error, T>()` (golib's `builtin._<TSource, T>`, which runs the same `TryTypeAssert` as `_<T>(this object)` and names `error` as the source type in the panic text) — the one type-assertion machinery — so a statically-`error` operand and an `any`-typed one can never disagree about the same assert. The interface half of this rule is described above; this paragraph covers the concrete-type half.<!-- the interface half: commit cb0f58078 --> The two runtime-`Type` overloads (`err._(type)`, `err._(type, out result)`) were routed through `builtin.TryTypeAssert(object, Type, out object)` for the same reason, replacing a reflection lookup of `error<>`'s explicit conversion operator that had the identical carrier-only blind spot. (Guarded by the `TypedErrorAssertThroughAdapter` behavioral test — pointer- and value-sourced errors asserted back to their concrete types through an `error` boundary, a write through the asserted `*T` observed on the interface value, comma-ok misses in both directions, and a failed single-value assert proven to be a *recoverable* panic; output-compared vs `go run`, and the pre-fix `golib` crashes the C# process with exit code 2.)

**Constructing the run-time duck-typing shell is FAIL-SOFT — a structural false positive must MISS, not crash.** golib's structural probe is deliberately imprecise in one place: for an **open-generic receiver method** it matches by NAME ONLY, because the candidate's signature carries the receiver's type parameters and cannot be compared against the interface's concrete signature (see `StructurallyImplements`' remarks). So a Go generic's `Get() T` matches `interface{ Get() string }` for *every* instantiation — `box[int]` included, where Go plainly says no. A MISS is normal control flow at every emitted assertion and type-switch site, so shell construction runs through one fail-soft helper, `AdapterBinder.TryCreate`, and any construction failure answers `ok=false` rather than escaping as an exception: a generic constraint violation, an already-faulted type initializer, a result that is not the asserted interface, or missing dynamic-code support. It narrows nothing: a genuine duck-typed assertion still resolves and dispatches. (Guarded by the `StructuralAssertFailSoftMiss` behavioral test — a real match then a false-positive probe, on each close-over path, by value and by pointer over a receiver box.)
<!-- History, moved out of the rule 2026-11-15 (user-facing docs audit, seat 3b): before the fail-soft helper, the probe said yes,
     builtin.TryTypeAssert closed the generated ᴛAs over box<int> and invoked it, the wrapper's static initializer found no bindable
     extension overload and threw NotImplementedException, and reflection re-wrapped that as TargetInvocationException, a process
     crash ("Exception has been thrown by the target of an invocation.", exit 2) where go run prints a clean comma-ok miss. The first
     helper was TryConstructInterfaceWrapper (with CreateInterfaceHandler applying the same discipline); both and the ᴛAs route were
     retired 2026-07-25 when anonymous interfaces moved onto the runtime duck-typing shells, and the rule moved to
     src/core/golib/AdapterBinder.cs TryCreate. -->

<!-- Closed problem statement, moved here on 2026-10-22 (docs review); the run-time resolution above replaced it.

**CLOSED 2026-07-25 (kept as the measured statement of the problem) — a NAMED interface had no run-time wrapper, so a cross-package structural satisfaction missed.** Every named interface now carries runtime duck-typing shells (see *Every eligible interface carries runtime duck-typing shells…* below), `io/fs` validates 18/18, and the `ᴛAs` machinery described here no longer exists — anonymous interfaces use the same shells. The two recorders above (assertion-site and declaration-site) can only see the *converting* package's scope, so an assert whose dynamic type comes from a package converted **later** — or from one the asserting package does not import at all — records nothing, and the run-time fallback cannot cover for it: `builtin.TryTypeAssert`'s structural path needs the generated `ᴛAs`/`Δ<Iface><T>` duck-typing wrapper, which `TypeGenerator` emits **only** for `/*dyn*/` (anonymous) interfaces — 33 of them corpus-wide, against 267 named ones. Measured ground truth (`io/fs`, 2026-07-24): `os.dirFS` structurally satisfies `fs.ReadDirFS`/`fs.StatFS` and `ж<os.File>` satisfies `fs.ReadDirFile`, and golib's structural PROBE agrees — `builtin.Implements<fs.ReadDirFS>(dirFS)` returns `true` for all three — yet each assert returns a MISS, because `GetInterfaceConversionMethod` finds no `ᴛAs` on the named target and bails. `io/fs`'s `ReadDir` therefore falls back to `fsys.Open` + `file.(ReadDirFile)`, misses again, and returns `readdir .: not implemented` with zero entries; `fs.Glob` swallows that error (`TestGlob` sees an empty match set) and `fs.WalkDir` hands it to the callback (`TestIssue51617` sees only `.`). Nominal recording can never be complete here — an interface's dynamic type may live in any assembly, including one built after the asserting package — so the durable fix is to give NAMED interfaces the same run-time duck-typing wrapper `dyn` ones already get, with method collection made TRANSITIVE (a named interface inherits members through C# interface inheritance: `ReadDirFS : FS` needs `Open` as well as `ReadDir`). That is a corpus-wide `go2cs-gen` change and is **not yet done**; `io/fs` validates 16/18 with these two tests open.
-->

The types that support these tuple-returns are defined in the [`golib`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core/golib) library; ordinary user-code tuple returns convert as normal C# tuples without special handling.

**A package-level `var a, b = f()` reads ValueTuple components.** C# static field initializers cannot deconstruct a tuple, so a per-name field emission would assign the WHOLE result tuple to the first field (CS0029 — edwards25519's `var identity, _ = new(Point).SetBytes(…)` exposed it). With exactly one non-blank name the component read is appended to the inline call (`internal static ж<box> defaultBox = makeBox(7).Item1;` — a blank name gets no field, since Go's `_` has no storage and a field nothing assigns is C#'s CS0649; its `_ᴛNʗ` name is still minted so later names do not shift, and the call still runs once). With two or more non-blank names the call is evaluated ONCE into a hidden tuple field and each name reads its component (`internal static (nint, @string) tupleᴛ1ʗ = pair(); internal static nint n = tupleᴛ1ʗ.Item1;` — C# static initializers run in textual order, so the reads follow the temp). Gated to package scope, no explicit type, one call initializer typed as a tuple; in-function `var x, y = f()` keeps the existing path. A spec whose call must wait for vars declared later or in another file — edwards25519's among them — is [relocated as one unit](variable-initialization-order.md#a-tuple-deconstructing-package-var-relocates-as-one-unit) into an `initᴛ` method instead.<!-- src/tests/Behavioral/GlobalTupleVarDecl/GlobalTupleVarDecl.cs.target:20 (`internal static ж<box> defaultBox = makeBox(7).Item1;`) --> (Guarded by the `GlobalTupleVarDecl` behavioral test — both shapes plus a call-count probe proving single evaluation, output-compared vs Go.)

**Every trailing argument of a variadic pointer parameter gets the box treatment.** The per-parameter argument loop visits declared parameters only, so `checkInitialized(p, q)` binding two deref-aliased pointer parameters to `...*Point` boxed only the first (`checkInitialized(Ꮡp, q)` — CS1503). The pointer-argument box treatment now fans out from the variadic parameter's index to every trailing argument, mirroring the type-parameter `@string` fan-out; the spread form (`f(s…)`) is excluded as before, and non-variadic calls are byte-identical. (Guarded by the `VariadicPointerParam` extension `pairTotal` — three deref-aliased pointer params forwarded to the variadic, value vs Go.)

**A call-result delegate of a NAMED func type must resolve its signature through `Underlying()`.** All the per-argument treatments above (pointer boxing, interface conversion, `u8` suppression) are driven by `getFunctionSignature`, which for a callee that is itself a call — `valueEncoder(v)(e, v, opts)`, encoding/json — read `info.TypeOf(fun).(*types.Signature)`. When the inner function returns a **named** methodless func type (`valueEncoder` returns `encoderFunc`), `info.TypeOf` is a `*types.Named`, so that assertion failed and the signature came back nil — the per-argument loop never ran, and the pointer receiver `e` (a deref'd `ref var e = ref Ꮡe.Value`) passed its value alias where the `ж<encodeState>` slot wanted the box `Ꮡe` (CS1503). The `*ast.CallExpr` arm now asserts on `Underlying()`, looking through the named func type to its signature (a no-op when the result is already an unnamed signature). Byte-identical across the behavioral corpus and across an A/B of encoding/json+gob+text/template+net/http+reflect — a single line moves (json's `valueEncoder(v)(e,…)` → `(Ꮡe,…)`). (Guarded by the `NamedFuncResultPointerArg` behavioral test — `adder()` returning a named `addFunc` called immediately with a `*State` receiver that must box, mutation through the box observed vs Go.)

**An immediately invoked function literal's pointer arguments get the box treatment too.** A non-variadic literal called where it is written (`func(q *St) *St { … }(s)`) is intercepted before the per-argument loop and cast to its delegate, and its arguments took the default context, so a deref-aliased pointer parameter or a direct-ж receiver passed whole rendered its value alias, `func(…)(s)`, where the literal's `ж<St>` parameter wanted the box `Ꮡs` (CS1503), whether or not the literal's parameter shadowed it. `iifeArgsContext` marks each argument a pointer parameter receives as the loop's pointer arm does, so the literal reads `func(…)(Ꮡs)`, as a named local function `f(Ꮡs)` already did. An argument an interface parameter receives runs the loop's own interface arm, `markInterfaceParamArg`, which both paths call: the pointer crosses as its box with its typed-nil mark (`func(…)(Ꮡp.OrTypedNil())`), a non-empty interface gets its adapter (`new SvжStringer(Ꮡp)`), and an untyped constant its Go type (`(nint)5`). There the value alias had compiled and put the struct *value* in the interface, so `x.(*Sv)` failed with no error. A literal is never generic or variadic, so the loop's instantiated-pointer test and variadic fan-out do not arise; the erased pointer-core type parameter and a parenthesized argument take neither path's box yet. A literal under `defer`/`go` takes the ordinary path. (Guarded by `TestIIFEPointerParamArgumentIsTheBox` and the `AddressOfFieldOffExplicitDeref` row's pointer- and interface-parameter arms — a parameter, a shadowed parameter and a direct-ж receiver into a pointer parameter; a parameter into `any` and into a Stringer, a direct-ж receiver into `any`, an untyped constant and a nil pointer into `any`, each vs Go.)

**A variadic *closure* rebinds its `params` array to a slice at the top of its body.** A variadic parameter `a ...T` arrives in C# as a `params ꓸꓸꓸT` array named `<name>ʗp` (a distinct name, so it doesn't collide with the slice the body expects); the body then references the bare `<name>` as a `slice<T>`. A top-level function emits a `var <name> = <name>ʗp.slice();` prologue as its first block statement, but a **function literal** emitted no such prologue, so any closure that referenced its variadic parameter used an undefined bare name (CS0103 — internal/dag's `errorf := func(format string, a ...any) { … fmt.Sprintf(format, a...) }` spread `a…` against a name that was never declared). A function literal now emits the same rebinding prologue. Because the prologue is prepended *before* the single-return→expression-body collapse, a variadic closure whose body is a lone `return f(a...)` keeps its block form (the rebound name is a statement-scoped local) rather than collapsing to an undefined expression. An **IIFE** literal is excluded — it emits parameter *names* only (the raw `a`, with the delegate cast supplying the `params` type), so there is no `<name>ʗp` array to `.slice()`. (Guarded by the `VariadicClosureSpread` behavioral test — a single-return closure spreading `a...` into `fmt.Sprintf`, a closure ranging its variadic slice, and a single-return closure forwarding `a...` to another variadic; output-compared vs Go.)

**An UNNAMED or BLANK variadic parameter emits no rebinding at all.** Go permits a variadic parameter with no name (`func cmdPipeTest(...string)`) or with the blank name (`func f(_ ...int)`); either spelling leaves the parameter unreferenceable from the body, so the rebound `slice<T>` local is dead by construction. Emitting it anyway was broken rather than merely redundant. An **unnamed** parameter named that local with the EMPTY string — `var  = ʗp.slice();`, which the C# parser reads as an assignment to a nonexistent `var` (three CS0103 in `os/exec`'s converted test sources: `cmdPipeTest`, `cmdStdinClose`, `cmdStderrFail`) — and inside a **function literal** it was doubly wrong: the literal's signature builder normalizes the absent name to `_` and declares `params ꓸꓸꓸnint _ʗp`, while the prologue kept rendering `ʗp` from the raw name, so the dead local carried both an empty name *and* a name the signature never declared. A **blank** parameter emitted `var _ = _ʗp.slice();`, which compiles but declares a REAL local named `_` (a plain `var _ = e;` declaration is a variable, not a discard) that then hijacks every `_ = …` discard the body writes — the same CS0029 class `bodyUsesBlankDiscard` exists to prevent for a blank *parameter* name. Both spellings now emit no rebinding; the signature is untouched, keeping the `params` array under its own `ʗp` name and simply leaving it unread, exactly as the Go parameter does. This is the same rule, for the same reason, that an unnamed/blank **pointer** parameter's deref alias already takes (it would otherwise emit `ref var  = ref Ꮡ.Value;`). A **named** variadic still rebinds — the skip is scoped to the two unreferenceable spellings, not to variadic parameters at large. (Guarded by the `UnnamedParams` behavioral test, which pins all three shapes — unnamed, blank, and a named control that IS read — at declaration, method and function-literal positions, output-compared vs Go.) In the standard library the one production site, `syscall/syscall_linux.go`'s `func cgocaller(unsafe.Pointer, ...uintptr) uintptr`, is bodyless (a `//go:uintptrescapes` linkname target, emitted `internal static partial uintptr cgocaller(@unsafe.Pointer _Δp0, params ꓸꓸꓸuintptr ʗp);`) so it has no prologue to skip on any target; the other sites are in `os/exec`'s test sources.

**A variadic parameter whose address is taken is declared in a heap box.** The box holds the slice the pack gives, so a
store through the pointer and a later read of the parameter see one variable, as in Go. In a spread call that slice is
the caller's, so a store to an element still reaches the caller:

<!-- source: src/tests/Behavioral/VariadicParamAddress/main.go:11-14 -->
```go
func store(vals ...int) {
	p := &vals
	*p = append(*p, 9)
	fmt.Println("store", vals, len(vals), p == &vals)
```
<!-- source: src/tests/Behavioral/VariadicParamAddress/main.cs.target:13-18 -->
```csharp
internal static void store(params ꓸꓸꓸnint valsʗp) {
    ref var vals = ref heap(valsʗp.slice(), out var Ꮡvals);

    var p = Ꮡvals;
    p.ValueSlot = append(p.ValueSlot, (nint)9);
    fmt.Println("store", vals, len(vals), p == Ꮡvals);
```

A function literal is written the same way. A function that only lends the address to a helper that does not keep it
(`withDefaults(ref opts)`) needs no box, and neither does one that never takes the address: both keep
`var xs = xsʗp.slice();`. (Guarded by the `VariadicParamAddress` behavioral test and by the converter's
`TestVariadicParamAddress`.)

**A non-escaping variadic parameter binds through the stack-only `sslice<T>` view.** The C# signature
already receives the arguments as a `params` pack (golib's `variadic<T>`; `Span<T>` before it, see the
pack paragraph below), so a prologue whose uses are proven frame-local
emits `var xs = xsʗp.sslice();` instead of `xsʗp.slice()`. A literal pack's `.slice()` copies its
elements; the stack view avoids that allocation and, for a spread call `f(s...)`, keeps the callee
aliased to the caller's backing array as Go requires. The proof is intentionally narrow: direct
`len`, element indexing, and range are eligible. `cap` is not: the view of a spread spans the caller's length
window, so `cap` read through it would be the length (Go reads the caller's capacity, 7 for
`make([]int, 2, 7)`), and a pack whose `cap` is read binds `.slice()`. Passing or spreading the slice, assigning
or returning it, `append`, address-taking, slicing, interface boxing, channel/go use, or a nested function
literal falls back to the heap `slice<T>`. Address-taking is every use that needs a pointer into an element: `&in[0]`, a
field or an array's element of it (`&in[0].f`, `&in[0].a[1]`), and a pointer method that keeps its receiver, is
deferred or is a value (`in[0].mu.Lock()`, `defer in[0].inc()`, `f := in[0].inc`), guarded by `VariadicParamAddress`
(`fields.go`). A function that defers or recovers runs its body inline in
the `try` of its `GoFrame` (see [Defer / Panic / Recover](defer-panic-recover.md)), so the slice
rebinding is the first statement inside that `try`. No delegate captures the ref-like `params`
parameter, and an otherwise-eligible body keeps `.sslice()` plus Go spread aliasing. Uses that genuinely
require a heap slice still fall back to `.slice()`. Function literals use the same eligibility map and
the same frame.
Golib's `cap<T>(in sslice<T>)` remains for an sslice local; `append` deliberately has no sslice
grow path, so any append remains a heap case. (Guarded by `VariadicPointerParam`: safe range/len/index
sites emit `.sslice()` and its `cap` site `.slice()`, a spread element replacement is observed through the
caller's slice against
`go run`, deferring declarations rebind `.sslice()` inside their `GoFrame` and preserve spread element
writes, and nested captures still pin the `.slice()` fallback.)

**A pack that is only COPIED FROM or FORWARDED takes the view too.**<!-- 2026-09-24, REC-C section A --> Two
widenings of the same proof are:
<!-- recorded in [`DESIGN-slice-idiom-allocations.md`](../phase4/DESIGN-slice-idiom-allocations.md) §A (internal record, unlinked 2026-10-26, OQ-1) -->
**Copy source**:
`copy(dst, xs)` reads the pack and binds golib's `copy(…, in sslice<T>)`. **Pass-through**: `f(x, xs...)`
spreads the pack into another variadic (`f(x, xs.ꓸꓸꓸ)`; since the `variadic<T>` pack, a forward binds the
pack itself, below), and builtin
`append(dst, xs...)` binds golib's `appendꓸꓸꓸ(…, in sslice<T>)`. Neither can let the pack outlive the
frame: the callee receives a `params` pack C# will not let it retain, and a callee that keeps its pack
binds its heap slice in its own prologue. The forward is also a SEMANTICS fix. Go's `f(xs...)` passes the slice
itself, so a callee that writes an element writes the caller's storage, and a copy made by the forwarding
function would hide that write. Still refused: `append` INTO the pack, the pack as `copy`'s
DESTINATION, a spread from a `defer` or `go` statement (whose arguments are captured), and every use the
paragraph above lists. Exact overloads are load-bearing for the ALLOCATION as well as for binding: without
them the `ISlice<T>` forms still bind, through sslice's implicit conversion to `slice<T>`, which copies.
In the standard library and the behavioral goldens each such site is a one-line `.slice()` -> `.sslice()`
swap.<!-- Stdlib footprint at fa18863b94: 161 prologues on windows and 158 on linux and darwin; behavioral: 8 goldens.
--> (Guarded by the
`VariadicPackPassThrough` behavioral test, whose `forward` case diverges from `go run` on the old emission;
by the converter's `TestVariadicPackViewAdmitsOnlyNonRetainingUses`, controlled both ways; and by
GolibTests' `SSliceSpreadTests`.)

**The pack is golib's `variadic<T>`, which carries a spread caller's slice.**<!-- 2026-11-20, wall E (inbox/P2/20261120T121230Z-COORD.md; surface ruling 20261120T135029Z) --> A
`params Span<T>` could hold only elements, so a callee whose prologue needed a heap slice (it keeps,
returns, captures, appends to or `copy`-writes its pack) copied a spread's elements, and the caller's
slice no longer saw the callee's writes or its returned slice (a lost write in the sqlite row scan). The
pack is now a `readonly ref struct variadic<T>` (golib `variadicPack.cs`) built by a collection builder
for loose arguments and by `slice<T>.ꓸꓸꓸ` for a spread, which carries the slice header whole. Its
`.slice()` hands a spread back as the caller's slice itself and copies a literal pack's elements, keeping
Go's nil for `f()`; `.sslice()` views the elements, which for a spread are the caller's window. Three
rules follow in the converter:
- **A forward binds the pack itself.** A pack whose only use, outside any loop, is a spread into another
  non-builtin variadic binds `var xs = xsʗp;`, and `g(xs.ꓸꓸꓸ)` passes the same pack on (its `ꓸꓸꓸ`
  returns itself), so a spread reaches `g` as the caller's slice. A forward beside any other use, a
  second forward, or a forward in a loop keeps the heap prologue, whose slice `g` then shares.
- **An element write takes the heap prologue for a pack of numbers or a type parameter.** C# may hand
  an all-constant argument list of a basic type over as read-only static data, and a write into it
  faults; so an element write (an assignment target, `++`, `--`) never goes through the stack view when
  the element type is a basic non-string type or a type parameter, and the heap prologue copies such a
  literal pack first (golib marks it `IsCompilerStorage`, and its `Span<T>` conversion copies it too).
- **`reflect` follows Go.** `Value.Call` packs its loose arguments into a fresh array (Go builds a new
  slice too); `Value.CallSlice` passes the caller's slice through `GoReflect.InvokeVariadicSlice`.
The public signatures change from `Span<T>` to `variadic<T>` as one announced binary break, and the
alias form is unchanged in shape: `using ꓸꓸꓸT = variadic<…>;`. (Guarded by the
`VariadicSpreadHeapAlias` behavioral test, whose shapes (pass-on, slicing, return, append within and past
capacity, closure, boxing, nil, empty and no arguments, a read-only literal, forwarding, constants
written) diverge from `go run` on the `Span<T>` emission; by the `VariadicSpreadShares` behavioral test, whose 21
shapes (keep, return, capture, append within capacity, copy, element and address writes, forwarding, a method, a
generic, a func value, an interface method, a method value, an array and a field array sliced, a subslice) diverge
from `go run` on 20 lines when the heap prologue copies a spread;
and by `TestVariadicPackViewAdmitsOnlyNonRetainingUses`,
extended for the forward and write rules and made to fail with each disabled.)

**The `ꓸꓸꓸT` alias identifier mirrors the GO name; its referent must be using-independent.** The readable `params ꓸꓸꓸT` form is a namespace-scope C# using alias (`using ꓸꓸꓸstring = variadic<@string>;`), so it applies only where a legal alias identifier exists — everything else falls back to the inline `params variadic<T>`. Two separate constraints decide that, and only the first is about the *name*. **(1) The identifier** cannot contain `<`, `>` or `.`, so it transliterates the element's **Go** name, joining any package qualifier with `TypeAliasDot` — Go's `ps ...unsafe.Pointer` becomes `params ꓸꓸꓸunsafeꓸPointer psʗp`, the same `pkgꓸType` convention `package_info.cs` already uses for its global usings. Go names are preferred over the emitted C# ones: they need no `@` keyword-escape stripping (`@` is legal only at identifier start — `ꓸꓸꓸ@string` is a lex error, CS1002/CS0116 — while the `variadic<>` referent keeps the escape), carry no `_package` class suffix, and undo a Δ collision-rename, so go/types' `...Type` reads `ꓸꓸꓸType` rather than `ꓸꓸꓸΔType`. Any Go identifier is a legal C# one and the ellipsis prefix defuses keywords (`...event` → `ꓸꓸꓸevent`); types with no Go name — a basic type, a universe type (`error`), a lifted anonymous struct (internal/fuzz's `CorpusEntry`) — transliterate the emitted C# name instead. Because only the *name* is constrained, a qualified referent still reads like Go: a **same-package** element is qualified with the package class (a bare nested name like `statDep` does not resolve at namespace scope, CS0246) yet still emits `params ꓸꓸꓸShape shapesʗp` over `using ꓸꓸꓸShape = variadic<main_package.Shape>;`. **(2) The referent** is resolved by C# with the compilation unit's own using directives *not* in effect, so it may not name another file-local alias. A cross-package element renders in the short alias form (`@unsafe.Pointer`, `ast.Expr`), which is exactly that — left as-is it fails CS0246, and `go2cs-gen` (which copies these usings into its generated files) cannot resolve the symbol either and falls back to unescaped text, `variadic<unsafe.Pointer>`, whose bare keyword cascades to CS8956. Such a referent is therefore rewritten to the alias's own target — `variadic<unsafe_package.Pointer>`, `variadic<global::go.go.ast_package.Expr>` — which is using-independent by construction, being what the `using <alias> = <target>;` line itself resolves. The mapping is recorded where the import using is *emitted* rather than re-derived, so the `-tests` package-under-test rebinding is honored automatically; an alias not yet bound when the declaration is visited (visitFile synthesizes canonical aliases for inference-only foreign references *after* the walk) degrades to the inline form. A **pointer** element is the one constructed form that does transliterate: go2cs already writes `*T` as `ж<T>`, so `bs ...*box` reads `params ꓸꓸꓸжbox bsʗp`. Its pointee resolves through the same routine and so takes the same namespace-scope qualification — the alias referent says `variadic<ж<main_package.box>>` where the inline form could say bare `ж<box>`, since only the inline form sits inside the package class — and the two rules compose, giving go/doc's `...*ast.File` a `ꓸꓸꓸжastꓸFile = variadic<ж<global::go.go.ast_package.File>>`. A pointee with no alias form of its own (a type parameter, a constructed pointee such as `*[]byte`) takes the whole element inline with it. Genuinely inline-only, then: a **type parameter** (never in scope inside a referent — `First<T>(params variadic<T> valsʗp)`) and every **other constructed** element, for which no established transliteration exists (`map<@string, any>`, `slice<byte>`, `Action<ж<options>>`). Two element types transliterating to one identifier in a single file would bind it twice (CS1537), so the first claim wins and the loser stays inline. Deriving from Go names is also what keeps os/signal's long-standing `using ꓸꓸꓸosꓸSignal = variadic<osꓸSignal>;` and text/template's `ꓸꓸꓸreflectꓸValue` **byte-identical** through this path — they already followed the convention, because their bare C# names come from **global** usings in `package_info.cs`, which *do* carry over into a using-alias referent. (Guarded by the `VariadicSlotInterfaces` behavioral test — a same-package interface element — and by `VariadicPointerParam`, which pins all three outcomes in one file: an aliased pointer (`ꓸꓸꓸжbox`), an aliased cross-package element (`ꓸꓸꓸunsafeꓸPointer`), and an inline constructed one (`variadic<slice<byte>>`); the type-parameter arm of that fallback is held by `GenericVariadicFunc`. All output-compared vs Go. Stdlib footprint: every previously-inline site becomes an alias except the type-parameter and non-pointer-constructed ones — same-package elements read bare (`ꓸꓸꓸAttr`, `ꓸꓸꓸtraceArg`, `ꓸꓸꓸWriter`, `ꓸꓸꓸType`), cross-package ones carry their qualifier (`ꓸꓸꓸunsafeꓸPointer` in runtime, `ꓸꓸꓸastꓸExpr` in go/types), and pointers take the `ж` form — `unicode.In(r, ranges ...*RangeTable)` becomes `params ꓸꓸꓸжRangeTable rangesʗp`.) A **lifted** anonymous element takes the same namespace-scope qualification as a same-package named one, because the lift is a nested type of the package class: `nodes ...interface{ End() int }` lifts to `greatestEnd_nodes` and emits `params ꓸꓸꓸgreatestEnd_nodes nodesʗp` over `using ꓸꓸꓸgreatestEnd_nodes = variadic<main_package.greatestEnd_nodes>;`, where the bare `variadic<greatestEnd_nodes>` is CS0246 (internal/printer's `greatestEnd`).<!-- TS readiness C37 --> Only a lift the current conversion claimed is qualified, with the class the file emits into. A production lift a `-tests` variant reuses, and a production alias lift reached through a `global using` (internal/fuzz's `CorpusEntry`), keep their spelling. (Guarded by `TestVariadicAliasOfALiftedElementIsPackageQualified`: a lifted interface, a lifted struct, a second file reusing the first file's lift, and a named-struct control. No variadic element in std, its tests or the behavioral corpus is an anonymous struct or interface, so the stdlib footprint is zero.)

**A named result is DECLARED only when something reads it.**<!-- 2026-08-08 --> Go's named results are ordinary addressable locals, so the converter declared every one of them at function entry. But Go names results for *documentation* far more often than it uses them — `func EncodeRune(r rune) (r1, r2 rune)` never mentions `r1`/`r2` again — and the emitted `rune r1 = default;` is then dead on arrival. That one shape was nearly every `CS0219` ("assigned but its value is never used") warning in the corpus.<!-- At the change (2026-08-08): 1,218 of the corpus's 1,219 CS0219. --> Nothing is lost by omitting it, because the names survive exactly where a reader reads them — on the C# tuple return type — so the emission moves closer to the Go source, not further from it:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
// before
public static (rune r1, rune r2) EncodeRune(rune r) {
    rune r1 = default;
    rune r2 = default;

    if (r < surrSelf || r > maxRune) {

// after — the names still read off the signature
public static (rune r1, rune r2) EncodeRune(rune r) {
    if (r < surrSelf || r > maxRune) {
```

The declaration is kept whenever anything can read it, and the check is deliberately conservative in every unclear case — a retained dead declaration costs one line, a dropped live one is `CS0103`. It stays when the body **references** the result (read, assigned, address-taken, or captured by a closure — a capture is a use, so that walk descends into function literals); when the body has a **naked `return`**, which reads every named result by definition (that walk stops at a nested `*ast.FuncLit`, whose bare returns belong to the literal — the `iter.Pull` shape above depends on this); when the result is **heap-box backed**, whose box is the storage the render sites reference; and when the function defers or recovers, which lowers it to a **GoFrame** (`namedReturnDeferMode`): the declarations sit before the `try` precisely so deferred closures can mutate them, and the frame's named exit emits a trailing `return <names>;` after the `try`. There the *generated* code reads the locals and the Go body need never mention them, so liveness is switched off wholesale rather than inferred. The same rule and the same opt-out apply to function **literals** (`namedReturnDeclLines`). Keeping the check rather than suppressing the code corpus-wide also preserves `CS0219` as a live signal: a genuinely dropped assignment to a named result still surfaces. (Guarded by `namedResultLiveness_test.go`, which pins one function per liveness reason plus the dead shape and the outer-dead/inner-naked case, and is proved in BOTH directions by negative control. The `CS0219` warnings left in the corpus are not named-return prologues: they are in hand-owned files the converter never re-emits, Go's own `var` witnesses for a constant-folded `unsafe.Sizeof`/`Offsetof`, and a folded local const.<!-- At the change: CS0219 1,219 -> 52 (33 hand-owned, 18 Sizeof/Offsetof witnesses, 1 folded local const). -->)

## A grouped var spec with one multi-result call deconstructs
A grouped `var (name, offset, abs = t.locabs() ...)` spec is not a `:=`, so the assignment tuple machinery never saw it -- the per-name path assigned the WHOLE result tuple to the first name and silently DEFAULTED the rest (time appendFormat read a zero abs; a silent-wrongness class beyond the CS0029 that exposed it). Function-local specs emit the C# tuple deconstruction, matching the `:=` form; package-level specs use the once-evaluated hidden-field component reads:
<!-- source: src/tests/Behavioral/GlobalTupleVarDecl/GlobalTupleVarDecl.cs:31 -->
```csharp
var (ln, ls) = pair();
```
Guarded by `GlobalTupleVarDecl` (both levels, with a call-count check proving single evaluation).

**The function-local gate asks whether a name has a BOX, not whether it "escapes".**<!-- 2026-07-31 -->
That branch is gated to specs no name of which needs a `ref heap<T>` box declaration, and it read the
raw `identEscapesHeap` flag — which the escape analysis **blanket-sets** for every *inherently*
heap-allocated local (pointer, slice, map, chan, **interface**, **func**), because those are already
references and get no box unless their address is genuinely taken. So the gate rejected specs that are
entirely plain, and every tuple with an interface or func result fell back to the very per-name path
this branch exists to replace:

<!-- illustration: not converter output -->
```csharp
context.Context ctx = context.WithCancel(context.Background());   // the WHOLE tuple  (CS0029)
Action cancel = default;                                          // silently defaulted
```

`identHasHeapBox` is the predicate that answers the gate's actual question, and it is what the branch
calls. This is the trap `paramAddressTakenNeedsBox` already documents from the other side — *a
verdict the box gate then refuses leaves `identEscapesHeap` set with no box behind it* — and it stayed
hidden because `(int, string)`-shaped tuples, the ones anyone reaches for when probing, work fine.
net's `var ctx, cancel = context.WithCancel(context.Background())` is the corpus site. (Guarded by the
`GlobalTupleVarDecl` extension — a local `var si, fi = ifaceAndFunc()` returning an interface and a
func, both read back.)

## A typed var spec with one multi-result call deconstructs, then converts each result
A function-local `var a, b T = pair()` declares both names with the type `T` and assigns each one result of the call, converted to `T` as an assignment does. It is emitted as a deconstruction into temporaries followed by one typed declaration per name. Each temporary is named after its variable with a `ᴛ` suffix, and a blank name becomes the C# discard `_`.

```go
type I interface{ Name() string }

func ab() (A, *B) { return A{"a"}, &B{2} }

var x, y I = ab()
```

<!-- source: src/tests/Behavioral/MultiVarDeclTuple/main.cs.target:98-100 -->
```csharp
var (xᴛ1, yᴛ1) = ab();
I x = xᴛ1;
I y = new BжI(yᴛ1);
```

Each result goes through the conversion its own type needs. A pointer to an interface goes through its adapter (`BжI` above). A value of `any` takes the empty-interface boxing. A func value of another func type takes the nil-safe delegate copy ([A wrapped func value is nil-safe](struct-types.md#a-wrapped-func-value-is-nil-safe-and-a-same-delegate-value-is-not-wrapped)), so a nil func value stays nil:

<!-- source: src/tests/Behavioral/MultiVarDeclTuple/main.cs.target:108-110 -->
```csharp
var (fᴛ1, gᴛ1) = funcs();
Action<error> f = (fᴛ1 is {} fnᴛ1 ? new Action<error>(fnᴛ1) : null);
Action<error> g = (gᴛ1 is {} fnᴛ2 ? new Action<error>(fnᴛ2) : null);
```

Without this form, the declaration assigned the whole result tuple to the first name and the zero value to the rest. C# accepts that without complaint wherever the tuple converts to `T`, as it does for `any` and other interfaces, so `var a, b any = pair()` printed `{1 x} <nil>` where Go prints `1 x`. A func-typed `T` failed to compile (CS0029). <!-- 2026-11-27, P6 F6: found from the F2/F3 seat's review probe (`var a, b func(error) = pair()`), confirmed silent for `any` by COORD at 317b273e58; typedTupleElementConversion in visitValueSpec.go. -->

The same form takes Go's comma-ok expressions, which go/types types as a two-result tuple in a declaration exactly as in `:=`. A map index and a channel receive render their two-value forms, and a type assertion renders its tuple as it does anywhere:

<!-- source: src/tests/Behavioral/MultiVarDeclTuple/main.cs.target:138-140 -->
```csharp
var (mvᴛ1, mokᴛ1) = m["k", ꟷ];
any mv = mvᴛ1;
any mok = mokᴛ1;
```

A name whose address is taken is declared through its heap box and then assigned from its temporary, so a write through the pointer is seen by the name:

<!-- source: src/tests/Behavioral/MultiVarDeclTuple/main.cs.target:121-124 -->
```csharp
var (hᴛ1, kᴛ1) = pair();
ref var h = ref heap<any>(out var Ꮡh);
h = hᴛ1;
any k = kᴛ1;
```

A typed package-level spec (`var ga, gb any = anys()`) goes through the package-level tuple path described above: the call is evaluated once into a hidden holder field, and each named field reads its component, converted to the declared type. Go 1.26.11's own compiler fails with an internal compiler error on a package-level call whose results need an interface conversion, so the behavioral test covers only a call whose results already have the declared type:

<!-- source: src/tests/Behavioral/MultiVarDeclTuple/main.cs.target:37-39 -->
```csharp
internal static (any, any) tupleᴛ1ʗ = anys();
internal static any ga = tupleᴛ1ʗ.Item1;
internal static any gb = tupleᴛ1ʗ.Item2;
```

A comma-ok index on a constrained type parameter with a map core (`M ~map[K]V`) takes the two-value indexer too. The package-level path also takes a comma-ok map index and channel receive, typed or untyped, each evaluated once into the hidden holder:

<!-- source: src/tests/Behavioral/MultiVarDeclTuple/main.cs.target:49-51 -->
```csharp
internal static (nint, bool) tupleᴛ3ʗ = pm["k", ꟷ];
internal static any gmv = tupleᴛ3ʗ.Item1;
internal static any gmok = tupleᴛ3ʗ.Item2;
```

An UNTYPED function-local spec goes through the same branch, each name typed by its own result. With no address-taken name it is the plain deconstruction, the same as the `:=` form; with one it takes the temporaries and the box:

<!-- source: src/tests/Behavioral/MultiVarDeclTuple/main.cs.target:181-183 -->
```csharp
var (baᴛ1, bbᴛ1) = anys();
ref var ba = ref heap<any>(out var Ꮡba);
ba = baᴛ1;
```

Parentheses around the initializer are dropped, at both levels. In valid Go a var spec with several names and one value is always one of these tuple forms, so a spec that reaches the per-name emission anyway fails the conversion of its file by name (GO2CS2008) instead of assigning the whole tuple to its first name.

Guarded by `MultiVarDeclTuple`, compared with Go. It covers `any`, an interface whose two results both need a conversion, an interface where one result already has the declared type, func-typed targets including a nil value, blank names, an address-taken name, `any` over a non-nil and a nil pointer (a nil pointer is a non-nil interface), the map, type-assertion and channel comma-ok forms, a type-parameter map, untyped comma-ok and boxed specs, parenthesized initializers, and package-level specs (a call, a type assertion, and typed and untyped map index and receive). <!-- 2026-11-27, P6 F6 fold (COORD 124619Z review): the box, comma-ok, package-level and pointer arms; round 2 (COORD 185239Z review): the type-parameter map, the package-level comma-ok and parenthesized forms, the untyped local forms and the guard. -->

## A comma-ok right side in parentheses is still a comma-ok

Go lets the right side of a comma-ok assignment sit in parentheses, `m, ok := (<-ch)`, and it means the same as
without them. The converter decides whether an assignment's single right side yields two values by reading through
the parentheses, so a receive, a map index, a type assertion and a two-result call take their two-value forms there
too. The parentheses stay in the emitted text, around the two-value form:

<!-- source: src/tests/Behavioral/ParenCommaOkMethodExprElems/main.go:35-58 -->
```go
	m, ok := (<-ch)
	…
	m, ok = (<-ch)
	…
	v, found := (mm[key()])
	…
	s, sfound := (ms[key()])
	…
	i, isInt := (x.(int))
	…
	str, isStr := (x.(string))
```

<!-- source: src/tests/Behavioral/ParenCommaOkMethodExprElems/main.cs.target:33-52 -->
```csharp
    var (m, ok) = (ᐸꟷ(ch, ꟷ));
    …
    (m, ok) = (ᐸꟷ(ch, ꟷ));
    …
    var (v, found) = (mm[key(), ꟷ]);
    …
    var (s, sfound) = (ms[key(), ꟷ]);
    …
    var (i, isInt) = (x._<nint>(ᐧ));
    …
    var (str, isStr) = (x._<@string>(ᐧ));
```

The two-value forms need the converter to know it is rendering a tuple result, and that knowledge is applied to
the expression inside the parentheses, not to the parentheses themselves. A tuple-yielding expression takes none of
the rewrites a parenthesized expression can otherwise get (a pointer cast, a narrowed arithmetic result), so the
parentheses are kept as they are.

Without this, the right side was read as a single value. With an `int` or `string` on the left, the assignment was
split into one declaration per name, each evaluating the map index again: `v, found := (mm[k])` compiled, called
`key()` twice, and gave `found` the map's value instead of the presence flag. The receive and the deconstructions
of the other forms failed to compile. The parenthesized initializer of a `var` spec is covered by the typed var spec
rule above.

The call arm is the same rule: `a, b := (two())` deconstructs one call, `var (a, b) = (two());`, where reading the
right side as a single value emitted one declaration per name, each calling `two()`, and did not compile. A blank
name on the left, `_, okB := (mi["zz"])`, takes the presence flag, `var (_, okB) = (mi["zz", ꟷ]);`; read as a single
value it compiled and gave `okB` the map's value, printing `0` where Go prints `false`. The if-init form and a map
whose type is a type parameter take the same two-value forms.

Guarded by `ParenCommaOkMethodExprElems`, compared with Go: a receive declared and reassigned, a map index with an
`int` and with a `string` value (declared, and reassigned on a missing key), a type assertion to `int` and to
`string`, a blank left side, a two-result call, the if-init form, a type-parameter map, and controls for a pointer
type assertion in parentheses, a parenthesized `var` spec and the forms without parentheses. The call counters in
the map-index and call arms show each right side runs once.
<!-- 2026-12-10, P6 ATLAS-SSH-EMIT (COORD 20261209T232646Z): golang.org/x/crypto/ssh channel.go's
     `m, ok := (<-ch.msg)` failed CS8130/CS0411/CS8129; the int-valued map-index sibling was the silent wrong
     value. visitAssignStmt reads ast.Unparen for the tuple decision; renderTupleResultThroughParens keeps the
     parentheses. html/template's escape_test.go `action, ok := (tmpl.Tree.Root.Nodes[0].(*parse.ActionNode))`
     emits byte-identically before and after.
     Fold, P3 review (COORD 20261210T064928Z): measured at master, the blank left side compiled and printed 0, and the
     call, if-init and type-parameter arms each failed CS0029; all four take the two-value forms at the fix with no
     converter change. -->

---

[← Short Variable Redeclaration (Shadowing)](shadowing.md) · [Index](README.md) · [Slices and Arrays →](slices-and-arrays.md)
