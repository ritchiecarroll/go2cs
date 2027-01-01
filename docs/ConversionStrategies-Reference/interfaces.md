# Interfaces
<!-- {% raw %} — Jekyll/Liquid guard: this page contains Go composite-literal and template syntax ({{ … }}) that Liquid would otherwise parse; the HTML comment hides the tag on GitHub. -->

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#interfaces)
Go interfaces are duck-typed: a type implements an interface simply by having the methods. The converter emits each **user-defined** interface as a bare partial interface, and the **`ImplementGenerator`** source generator discovers which concrete types satisfy it and emits the implementing glue plus the implicit conversions. As a result, assigning a concrete value to an interface variable is direct — no reflection lookup or `.As(...)` call is needed:

<!-- source: src/tests/Behavioral/DefinedTypeOverInterface/main.go:17-19, 21-25, 49-50 -->
```go
type Stringer interface {
	String() string
}
…
type Named Stringer

type point struct{ x, y int }

func (p point) String() string { return fmt.Sprintf("(%d,%d)", p.x, p.y) }
…
	var n Named = point{3, 4} // concrete point -> Named (defined over the Stringer interface)
	fmt.Println(n.String())
```
<!-- source: src/tests/Behavioral/DefinedTypeOverInterface/main.cs.target:10-18, 44-45 -->
```csharp
partial interface Stringer {
    @string String();
}

partial struct point {
    internal nint x, y;
}

internal static @string String(this point p) { return fmt.Sprintf("(%d,%d)"u8, p.x, p.y); }
…
    Named n = new point(3, 4);
    fmt.Println(n.String());
```

`Named` is defined over `Stringer`, so in C# it is another name for that interface. Assigning
`new point(3, 4)` to it needs no cast: `ImplementGenerator` emits the implicit conversion.

The universe `error` interface is hand-written in `golib` rather than generated from a converted declaration (the other well-known interfaces, such as `fmt.Stringer`, are converted like any other), but concrete types implement it the same duck-typed way.<!-- Earlier strategies used a generic `As`/reflection mechanism; that was superseded by the compile-time source generators. `fmt.Stringer` and `io.Reader` were hand-written baseline stubs until the stub baseline retired (2026-08-01, commit 2e8066da6). -->

Each discovered "concrete type implements interface" pairing is recorded as an assembly-level attribute in the package's `package_info.cs`, e.g. `[assembly: GoImplement<point, Stringer>]`, which `ImplementGenerator` consumes.

Two refinements to the recording pipeline (io's `NopCloser`/`eofReader`)<!-- 2026-07-03 -->: **(a) the interface-inheritance prune drops only COMMON implementations, and only from the LOWER interface.** When an interface embeds others (`ReadCloser` = `Reader` + `Closer`), a type recorded on both the derived and an embedded interface needs only the derived pair — C# interface inheritance covers the embedded one. The prune intersects the two sets and removes the overlap from the *embedded* interface's set, never touching the derived set: intersecting **in place on the derived set** (the HashSet mutates its receiver) would *empty* the derived interface's recordings whenever the overlap is empty, so `GoImplement<nopCloser, ReadCloser>` would vanish and `return nopCloser{r}` fail CS0029. **(b) An INDEX-expression assignment target records against its ELEMENT type.** `mr.readers[0] = eofReader{}` assigns to a `[]Reader` element. The interface detection types the whole index expression rather than the container's root identifier (`mr` — never an interface, since Go forbids indexing one, so testing it would record no pair and emit the concrete literal bare), and the conversion-recording path keeps the element type rather than redirecting to the container. (Guarded by the `InterfaceCasting` extensions — `rdCloser`, an inheriting interface returned concretely while the embedded `rdr` has its own recording, plus an interface-slice element assignment.)

The prune matches a FOREIGN base by its **canonical name**: the inheritance tracking stores both the alias render the declaration emits (`fs.FileInfo`) and the `getFullyQualifiedTypeName` render (`go.io.fs_package.FileInfo`) — the implementation-map keys are canonical, so the alias form alone never matched a foreign embed and both the derived and base impls emitted the same explicit members (zip's `headerFileInfo : fileInfoDirEntry` + `fs.FileInfo`, CS8646 ×6/CS0111 ×2). Structural bases track their canonical names the same way. (Guarded by `CrossPkgUser`'s `stamped` — a local interface embedding the foreign `CrossPkgLib.Labeled`, with `seal` recorded against both; only the derived record survives.)

**An embedded INTERFACE FIELD forwards the members it declares in the pointer adapter.** zip's `type nopCloser struct { io.Writer }` satisfies `io.WriteCloser` with `Write` living on the embedded interface VALUE (Go promotes the field's method set) and `Close` on the struct. The `IжAdapter` forwards still-unbound members that the field's interface declares through the field itself — `m_box.Value.Writer.Write(…)` (CS1929 with no forward). A field counts only when it carries the embed mark, never by its name: in `type Chain struct { Pos; Node Node }` the field `Node` is an ordinary one, and `Position` comes from `Pos`, by value and by pointer (the `NamedInterfaceField` behavioral test). The forward is gated to a SINGLE embedded interface field, and filtered to members the field's interface (including its inherited interfaces) actually declares. (Guarded by `InterfaceCasting`'s `wrapSink{Animal}` cast by pointer to the wider `speakShutter` — both the promoted and the own member called through the interface, runtime-verified vs Go.) The value form routes such members the same way, past the struct's value embed.

**An interface embedded through a type ALIAS is found by its embed marker, and forwarded through the alias-named field.** protobuf's `internal/impl` embeds `protoreflect.ExtensionDescriptor` in `extensionTypeDescriptor`, and protoreflect declares `type ExtensionDescriptor = FieldDescriptor`: the field is named after the alias while its C# type is `FieldDescriptor`. go2cs-gen found an interface embed by "field name equals type name" and named the promoted path after the type, so the pointer adapter missed the forward (`m_box.Number()`, CS1929) and the value form called a `FieldDescriptor` member the struct does not have (CS0103, CS1061). An interface field the converter marks as embedded (`/*embed*/`, read by `MemberMarkers.IsGoEmbedded`) now counts as an embed whatever its name, and the forward takes the field's own name when the struct embeds that interface once: `m_box.Value.ExtensionDescriptor.Number()`. The same holds below struct embeds (`type outerDesc struct{ innerDesc }` over `type innerDesc struct{ lib.ExtensionDescriptor }`): TypeGenerator declares the promoted accessor on the outer struct under the field's own name, so the search walks embedded structs to the shallowest depth holding such an embed, as Go's selector does, and the forward reads `recvᴛ.ExtensionDescriptor.Number()` rather than a `FieldDescriptor` member (CS1061).

<!-- source: src/tests/Behavioral/AliasEmbedMapPtrAtomicStore/main.cs:14-17 -->
```csharp
partial struct extensionTypeDescriptor {
    /*embed*/ public libꓸExtensionDescriptor ExtensionDescriptor;
    internal @string kind;
}
```

(Guarded by the `AliasEmbedMapPtrAtomicStore` behavioral test: a struct embedding a library's alias of an interface that embeds another, adapted by pointer to a wider interface and read back through the narrower one, and the same embed two struct levels down, through value embeds and through a pointer embed (cel-go's `mutableList{ *baseList }`); output-compared vs Go.)

**Promoted forwarders through a Δ-renamed embedded interface use the markerless FIELD name.** The converter names an embedded field after the **Go embed name**, so a struct value-embedding an interface whose C# TYPE was collision-renamed (see [Type-vs-Method Name Collisions](shadowing.md#type-vs-method-name-collisions)) declares the field under the markerless name — the marker lives on the type only. Since 2026-11-11 a type is renamed only by a remaining package-level rename (a type named `any`, `rune`, `nint`, `nuint`, `closed` or `union`); the slog example below dates from the type-vs-method rename, when the field read `public log.slog_package.ΔHandler Handler;`. testing/slogtest's `type wrapper struct { slog.Handler; mod func(*slog.Record) }` (slog has both a `Handler` type and a `Logger.Handler()` method, so the type was `ΔHandler`; it is `Handler` now) would have broken in BOTH generated wrapper forms if the `ImplementGenerator` derived the promoted-forwarder field name from the interface TYPE's simple name: the value partial struct would emit bare `ΔHandler.Enabled(…)` (CS0103 cross-package, CS0120 same-package where the bare name binds the nested interface type), and the pointer adapter `m_box.Value.ΔHandler.Enabled(…)` (CS1061). The field name is the `Δ`-stripped simple name (`GetSimpleName(…, dropCollisionPrefix: true)`, the same derivation `StructTypeTemplate` already used for embedded-field accessors) in all three places: the value template's promoted arm, the pointer arm's promoted fallback, and the pointer arm's semantic embedded-interface-field detection (which compares field name to type name and otherwise never matches `Handler` vs `ΔHandler`):

<!-- illustration: not converter output -->
```csharp
// value partial struct — promoted members forward through the field:
public bool Enabled(nint level) => Handler.Enabled(level);
// pointer adapter — through the box value's field:
bool global::go.main_package.ΔHandler.Enabled(nint level) => m_box.Value.Handler.Enabled(level);
```

An overridden member is untouched (it forwards to the struct's own method, `this.Handle(…)` / `m_box.Value.Handle(…)`), and a non-renamed interface's simple name has no marker to strip, so every other promotion emits byte-identical code. (Guarded by `ShadowedInterfaceEmbed` — a `Handler` interface Δ-renamed by a `Logger.Handler()` method collision, value-embedded in a `wrapper` struct that overrides one of its three methods, cast to the interface by BOTH value and pointer, promoted and overridden members runtime-verified vs Go.)<!-- cleared testing/slogtest's 6 errors at the time -->

**A converter-emitted promoted forwarder is one of its struct's methods: it takes the METHOD's spelling and the form of the methods Go declares on the struct.** When a struct satisfies an interface only through its pointer, the converter writes a forwarder for each method the embedded interface field still promotes into the VALUE method set (`// Go method set entry for the promoted 'Connector.Driver()'`). The forwarder's name and the member it calls come from the method spelling (`getSanitizedFunctionName`), which is how the interface declares the member and how every call site reads it. When the struct has a method holder, the promoted method takes the `⁔` form like the struct's other methods ([Type-vs-Method Name Collisions](shadowing.md#type-vs-method-name-collisions)): its body is `Driver⁔`, in the package class beside the struct, and its Go-named forwarder stands in the struct's holder in `package_info.cs`, where go2cs-gen writes the pointer-receiver overloads too. The body's suffix keeps it apart from the type `Driver` in the package class, and the Go-named method is a member of another class, so a type and a method of one name keep both names:

<!-- source: src/tests/Behavioral/PromotedForwarderTypeNameCollision/main.cs.target:34-36 -->
```csharp
// Go method set entry for the promoted 'Connector.Driver()' - provided ONLY by the embedded
// interface field in *counting's method set; see the pointer-only satisfaction record.
internal static Driver Driver⁔(/*this*/ counting recvᴛ) => recvᴛ.Connector.Driver();
```

<!-- source: src/tests/Behavioral/PromotedForwarderTypeNameCollision/package_info.cs:131-134 -->
```csharp
partial class mainᴛcounting {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Driver Driver(this counting recvᴛ) => main_package.Driver⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Name(this ref counting c) => main_package.Name⁔(ref c);
}
```

<!-- source: src/tests/Behavioral/PromotedForwarderTypeNameCollision/main.cs.target:57 -->
```csharp
internal static driver.Driver Driver⁔(/*this*/ fcounting recvᴛ) => recvᴛ.Connector.Driver();
```

Each earlier placement failed. When a type and a method of one name renamed the TYPE (`ΔDriver`), a forwarder named after the type was `ΔDriver(…) => recvᴛ.Connector.ΔDriver()`: CS0102 beside the nested type in the same package, and CS1929 against a foreign interface's `Driver()` (modernc.org/sqlite's tests, through `database/sql/driver.Connector`). Once the method-holder rule kept the type's name, a forwarder still written in the package class stood beside the type `Driver` there: CS0102 in `main.cs` and in go2cs-gen's two overloads.<!-- 2026-11-23 .5 docs pass (P1), UX-7: process term moved out of visible text: "(batch 311)". --> A function-local struct keeps its forwarders beside it, in the package class: Go declares no method on a local type, so it has no holder. (Guarded by `PromotedForwarderTypeNameCollision` — `Driver` is a type and a `Connector` method, `*counting` overrides `Name`, and the promoted `Driver` is reached through the interface, directly, as a method value and through reflect's method sets, all compared with Go; its second arm is the TS probe's `t3` repro, `fcounting` embedding the foreign `driver.Connector` and overriding `Connect` through its pointer — and by the converter test `TestPromotedForwarderTakesTheSuffixFormInItsStructsHolder`, which pins the suffix form a holder's method takes: the body `Driver⁔(/*this*/ counting recvᴛ)` in the package class and the Go-named forwarder in the holder, in package_info.cs.)

**A GENERIC struct's promoted forwarders are generic methods, and its pointer-only record names the open definition.** ants' `goWorkerWithFuncGeneric[T]` embeds the `worker` interface and declares only some of its methods, so `*goWorkerWithFuncGeneric[T]` satisfies `worker` only through its pointer, with the rest promoted from the field. The forwarders take the struct's own type parameters and the instantiated struct, as the methods it declares do, and the pointer-only record names the struct by its open definition, the form the interface-conversion path records an open generic target in:

<!-- source: src/tests/Behavioral/GenericIfaceEmbedForwarder/workerlib/workerlib.cs:19-21 -->
```csharp
// Go method set entry for the promoted 'worker.input()' - provided ONLY by the embedded
// interface field in *gw's method set; see the pointer-only satisfaction record.
internal static void input⁔<T>(/*this*/ gw<T> recvᴛ, any x) => recvᴛ.worker.input(x);
```

<!-- source: src/tests/Behavioral/GenericIfaceEmbedForwarder/workerlib/package_info.cs:42 -->
```csharp
[assembly: GoImplement(typeof(gw<>), typeof(worker), Pointer = true)]
```

Before, both named the bare `gw`, which is no type at all: the record and each forwarder failed with CS0305, and go2cs-gen's pointer-receiver overloads of the forwarders failed with CS0246 on the undeclared `T`.

A generic struct that satisfies the interface by VALUE, every method promoted from the field (`type gv[T any] struct { worker; v T }`), takes the same open form for its promotion record, with `Promoted = true` on the `typeof` attribute:

<!-- source: src/tests/Behavioral/GenericIfaceEmbedForwarder/package_info.cs:40 -->
```csharp
[assembly: GoImplement(typeof(gv<>), typeof(worker), Promoted = true)]
```

go2cs-gen then writes the one implementing partial every instantiation shares, forwarding through the field, and the promoted methods' extension twins (the method-set entries) as generic methods that declare the struct's type parameters and repeat its constraints, so `gc[T fmt.Stringer]`'s twins carry `where T : global::go.fmt_package.Stringer`. Every closed record of the type reads the definition's promotion, whichever the generator meets first.

The struct is asked whether it implements the interface at its own type parameters (`gx[T]` instantiated with `T`): go/types does not answer the question over a bare generic definition, and read `*gx` as not implementing `src[T]` where `*gx[T]` declares `next()` and promotes `reset()`, which left that shape with no forwarder at all. An embedded interface over the struct's OWN type parameters (`type gx[T any] struct { src[T] }`) has no open record that can name it, since `typeof(src<T>)` would leave `T` unbound, so neither form is written. Each interface conversion records the instantiation it meets (`GoImplement<gx<nint>, src<nint>>(Pointer = true)`), and the forwarders are written in both satisfying forms: for a pointer-only pair as above, and, when the VALUE satisfies the interface (`Wrapper[T]{ Getter[T] }`), as value-receiver forwarders, which are what go2cs-gen re-opens the closed records over (see [generic-constraints.md](generic-constraints.md)).

(Guarded by `GenericIfaceEmbedForwarder` — one and two type parameters in a program, where the forwarders stand beside the struct, and the same shape in its `workerlib` library, where they take the holder form; the promoted methods are called through the interface and on the struct pointer, a variadic one included; the value form stored by value and by pointer, with and without a constraint; all compared with Go. Also by the converter test `TestEmbeddedInterfaceOfGenericIsRecordedByDefinition`, which pins the open promotion record, the refused records of an interface over the struct's own type parameters and both of that shape's forwarders, and by the generator tests `AnOpenPromotedRecordGeneratesGenericTwins` and `AClosedRecordMetFirstStillCarriesTheDefinitionsPromotion`.)<!-- 2026-11-27, P6 F4: ants v2.12.1 worker_func_generic.go failed to build (CS0305 x5, CS0246 x2); it builds after this change. --><!-- 2026-11-29, P6 F4 P3 SHOULDs: the value form recorded the bare `gv` (CS0305 at line 41 of the project's package_info.cs), and its promoted twins named an unbound T (CS0246). An interface over the struct's own type parameters wrote `GoImplement(typeof(gx<>), typeof(src<T>), Pointer = true)`, a duplicate adapter beside the closed record (CS0102), or, for the reset-promoted shape, nothing. Both own-type-param shapes still red in go2cs-gen with CS0029 (the adapter `gxжsrc<T> : src<nint>`), the class of the generic pointer-receiver adapter finding. -->

**A FOREIGN struct's adapter forwards a PROMOTED interface method through the box value, not a phantom static.** When the pointer adapter is generated in an assembly OTHER than the struct's — the struct's package class lives in a different namespace segment, so its extension methods are invisible to extension-method lookup — the `ImplementGenerator` forwards each interface member through a package-class STATIC call (`xcoff_package.ReadAt(m_box, …)`). But this only works for a method the struct **declares directly** (whose `RecvGenerator` ж/ref static exists). A **promoted** interface method — debug/buildinfo's `*xcoff.Section` → `io.ReaderAt`, where `Section` embeds the `io.ReaderAt` interface so `ReadAt` is promoted, not declared — has no such static, so the forward targets a nonexistent overload (CS1501, "no overload takes 3 arguments"). The static forward is gated on a real box/ref-bound static existing; when absent, the adapter forwards through the box VALUE — `m_box.Value.ReadAt(…)` — invoking the struct's own PUBLIC promoted method (the same promotion `File.ReadAt` etc. rely on). A directly-declared method keeps the static forward. (Validated by the `core/debug/buildinfo` build — its `*os.File → io.ReaderAt` [direct `ReadAt`, static] and `*xcoff.Section → io.ReaderAt` [promoted, box-value] adapters — plus the full behavioral suite + tar/math-big/net corpus; a single-assembly behavioral guard cannot host it — the shape needs a struct embedding a THIRD package's interface, cast cross-assembly, so no behavioral test guards it.)<!-- GUARD OWED -->

**Pointer-sourced interface values use a generated ADAPTER, not the value-boxing partial struct.**<!-- 2026-07-03 --> A Go interface value created from a pointer — `var s Iface = &t`, `New(new(lockedSource))`, `Rand{src: &runtimeSource{}}` — holds the **pointer**: every call through the interface mutates the original object, `s.(*T)` recovers that same pointer, and interface equality is pointer identity. Dereferencing the box into the C# interface (`~box`) would box a **copy** — an aliasing divergence — and could not serve **direct-ж** receiver methods at all (a method that takes the address of a receiver field is emitted with the box AS its receiver, `this ж<T>`, which a struct's `this` can never bind — math/rand `lockedSource` CS1929). The converter records such casts as `[assembly: GoImplement<T, Iface>(Pointer = true)]`, and `ImplementGenerator` emits a sealed **adapter class** instead:

<!-- illustration: not converter output -->
```csharp
internal sealed class runtimeSourceжSource : go.math.rand_package.Source, IжAdapter
{
    private readonly ж<runtimeSource> m_box;
    public runtimeSourceжSource(ж<runtimeSource> box) => m_box = box ?? ж<runtimeSource>.NilBox;
    public object? Box => m_box;
    long go.math.rand_package.Source.Int63() => m_box.Int63();  // direct-ж / ж-twin binds the box
    // Equals/GetHashCode delegate to box identity (Go pointer-interface equality)
}
```

Cast sites emit the adapter around the box (`Incrementer inc = new CounterжIncrementer(c);`, `src: new runtimeSourceжSource(Ꮡ(new runtimeSource()))`), covering call arguments, keyed composite-literal fields, and `var` declarations; a pointer-typed operand in these positions renders as the box (isPointer ident context), not the deref'd receiver ref-local. Member forwarding picks the receiver form per method: direct-ж and `this ref` extensions (whose `RecvGenerator` ж-twin exists) forward to `m_box.M(...)`; plain value-receiver methods forward to `m_box.Value.M(...)` (Go copies the value at the call). The golib type-assert machinery (`_<T>()`) unwraps `IжAdapter.Box` so `s.(*T)` yields the original `ж<T>`, and `AreEqual` unwraps both operands so interface-vs-interface and interface-vs-pointer comparisons are box identity (`ж<T>.Equals` is already identity-based); `iface == ptr`/`iface != ptr` comparisons emit `AreEqual(...)` with the pointer operand kept as the box (an `iface == ~p` deref form would compare a copy). Because each adapter is a distinct class, the interface-inheritance de-duplication (dropping `GoImplement<T, Source>` when `GoImplement<T, Source64>` exists and `Source64` embeds `Source`) exempts pointer-form pairs — a `Source`-targeted cast site references `runtimeSourceжSource` even though `runtimeSourceжSource64` also implements `Source`. VALUE-sourced casts (`var s Iface = t`) keep the partial-struct implementation — Go copies the value into the interface there, which is exactly C#'s struct-boxing semantic. A cross-package pointer cast references the foreign assembly's adapter or mints a local one (see *Cross-package pointer-to-interface conversions use the foreign adapter* below), and asserting an adapter-held interface to a *different* interface (`s.(Source64)` on a `Source`-created value) re-wraps its box through `AdapterRegistry` or the runtime shell (see *Every eligible interface carries runtime duck-typing shells* below). (Guarded by the `InterfaceCasting` extension — pointer-receiver `Counter` with a direct-ж member cast to an interface, mutations verified through BOTH the interface and the original pointer, assert-back recovering the same box, and `back == c` pointer equality, run-verified vs Go; and by `InterfaceImplementation`'s output comparison — `zoo[0] == f` interface-vs-pointer identity.)

The adapter of another package's type begins with the package's Go name, `array_Itemжcounter`, also where the file's alias for that package is another (`Δarray`, since `array` is a type of the runtime library). Guarded by `ReservedImportNames`; nats.go's `builtin.JsonEncoder` is the real case.


**Non-empty interface-to-interface conversions use a forwarding adapter.** A Go interface value may be assigned or passed to another non-empty interface when the source interface method set satisfies the target (`var local localLabel = foreign`, where `foreign` is `CrossPkgLib.Labeled`). C# has no structural conversion between unrelated interfaces, so the converter records the interface pair as `[assembly: GoImplement<CrossPkgLib_package.Labeled, localLabel>]` and emits the cast site as a generated adapter:

<!-- source: src/tests/Behavioral/InterfaceToInterfaceAdapter/InterfaceToInterfaceAdapter.cs:17-20 -->
```csharp
CrossPkgLib.Labeled foreign = new CrossPkgLib.Sensor(Name: "adapter", Temp: 21D);
localLabel local = CrossPkgLib_LabeledᴠlocalLabel.ᐧFrom(foreign);

fmt.Println(labelOf(CrossPkgLib_LabeledᴠlocalLabel.ᐧFrom(foreign)));
```

`ImplementGenerator` emits a sealed adapter implementing the target interface and `IInterfaceAdapter`, stores the source interface value, and forwards each target member to that value. The golib assertion/equality helpers unwrap `IInterfaceAdapter.Value` before type assertions, `Implements<TInterface>`, and `AreEqual`, so the wrapper behaves as an interface view over the original Go interface value rather than a new concrete payload. Guarded by `InterfaceToInterfaceAdapter`, which imports `CrossPkgLib.Labeled`, assigns it to a local compatible interface, passes it as a parameter, and output-compares the forwarded calls.

**A defined interface over a FOREIGN interface names the adapter of the interface it is defined over.** `type List lib.ListInterface` (apimachinery's `type List metav1.ListInterface`) is emitted as a type alias of the foreign interface, so go2cs-gen resolves the record `GoImplement<List, lib.Common>` to the foreign pair and names its adapter after the foreign source, package prefix included. The cast site names the same class:

<!-- source: src/tests/Behavioral/InterfaceAdapterDefinedForeignSource/main.cs.target:26 -->
```csharp
internal static lib.Common commonOf(List l) { return lib_ListInterfaceᴠCommon.ᐧFrom(l); }
```

The converter once named the adapter after the local type (`ListᴠCommon`), a class nothing generated (CS0103 at each cast site). Guarded by the `InterfaceAdapterDefinedForeignSource` behavioral test (the conversion, a nil `List`, a type switch over `List` and an accessor interface, and an assertion back to `List`, output-compared against `go run`).
<!-- 2026-12-13 (adapter-classes seat, cure A): k8s.io/apimachinery's meta package, CS0103 ListᴠCommon x3 at the seat base. -->

**A conversion site calls the adapter's `ᐧFrom`, never its constructor.** Two Go rules the constructor alone broke:

* **A nil interface converts to a nil interface.** `new SᴠT(null)` was a non-nil adapter around nothing, so after `var l Reader1 = r` with a nil `r`, `l == nil` read false at every site — a `var`, an assignment, an argument, a return, a struct field and a slice element alike. Only a C# null is nil: a nil `*T` held in the source is a non-nil interface in Go, its carrier is a non-null box, and it is adapted like any other value.
* **The dynamic value is unchanged by a conversion, so converting back must find it.** `io.Reader(l)` was emitted as the plain cast `((io.Reader)l)`, which threw `InvalidCastException` whenever `l`'s C# object was not itself an `io.Reader` — an adapter handed back, or a `*strings.Reader` whose `ж` adapter implements `io.Reader` but not `Reader1`. The explicit spelling now routes exactly as the assignment spelling does, and a pair C# inheritance covers (the source EMBEDS the target, asked of the Go type) keeps its plain cast.

`ᐧFrom` is generated on every interface-sourced adapter and calls golib's `builtin.AdaptInterface`: nil returns nil; otherwise the value's `IInterfaceAdapter` chain is walked LEVEL BY LEVEL, outermost first, and the first level that already is the target is returned as it is — so `io.Reader(Reader1(r))` hands back `r`'s own object instead of nesting a second adapter — and anything else is wrapped once. First-match rather than innermost matters where a level IS the target while the value under it is not: a func value's `FᴠHandler` value adapter is the `http.Handler`, its delegate is not. Only interface adapters are walked; a value adapter is a Go dynamic value in its own right, and a shell over a nil func (a null `Value`) ends the walk at the shell. The lambda is `static`, so the delegate is cached once per adapter type: a round trip allocates nothing and a wrap allocates the adapter object alone, the 24 bytes the constructor did. Only this INTERFACE-sourced arm moved — a nil func or map converted to an interface is a typed non-nil in Go, so the value adapters (`new HandlerFuncᴠHandler(f)`) keep their constructor. Guarded by `InterfaceAdapterNilRoundTrip` (nil at all six implicit sites and the explicit one, typed nil at all of them, the func control, both ways back, `==`, the type switch, assertions and `%T`, run-verified vs Go) and `InterfaceAdapterNetChain` (`http.HandlerFunc` → `http.Handler` → a local interface → `http.Handler`, the uncomparable-func panic Go raises on `==`, and `io.Copy` over a `net.Pipe` conn held as a local interface).

**An interface value of a generic interface converts through one generic adapter when every instantiation of the source satisfies the target.** The converter calls the conversion OPEN when the target is not generic or takes the source's type arguments in order, and the source instantiated at its own type parameters implements the target instantiated at them. It then writes one definition record over the source's type parameters, `[assembly: GoImplement(typeof(ifc_package.Getter<>), typeof(Nower<>))]` (or `typeof(Namer)` for a non-generic target), and `ImplementGenerator` emits one generic adapter class over them, whose clause carries the source's constraints and the target's, moved onto the source's type parameters (`Getter[T any]` to `Stringed[T Str]` gives `ifc_GetterᴠStringed<T> … where T : Str`); the cast site supplies the arguments, inside a generic function too (`ifc_GetterᴠNower<T>.ᐧFrom(b)`):

<!-- source: src/tests/Behavioral/ValueAdapterIfaceSourceGeneric/main.go:42-44 -->
```go
var i Nower[int] = b
var j Nower[string] = s
var k Nower[clock.ID] = d
```

<!-- source: src/tests/Behavioral/ValueAdapterIfaceSourceGeneric/main.cs.target:34-36 -->
```csharp
Nower<nint> i = ifc_GetterᴠNower<nint>.ᐧFrom(b);
Nower<@string> j = ifc_GetterᴠNower<@string>.ᐧFrom(s);
Nower<clock.ID> k = ifc_GetterᴠNower<clock.ID>.ᐧFrom(d);
```

A CLOSED conversion, one only the instantiation satisfies (`ifc.Getter[int]` to `interface{ Get() int }`), keeps one non-generic class per conversion, named without the source's argument list (`ifc_GetterᴠIntGetter`), as the value adapter of a closed generic interface is named; where two closed conversions between instantiations of the same two interfaces meet in one package, the second class takes a number (`ifc_GetterᴠListerᴛ2`; see [the adapters of one instantiation](generic-constraints.md#a-pair-only-its-own-type-arguments-satisfy-takes-an-adapter-of-its-own)). (Guarded by `ValueAdapterIfaceSourceGeneric`, red at its base with `CS1002`: a foreign and a local generic source, a generic and a non-generic target, the closed arm, a generic function, the assertion back to the source and a target that constrains its parameter where the source does not (red with `CS0314` before the target's constraints reached the clause), run-verified vs Go; by `TestGenericSourceAdapterOpenness`; and by GenTests' `GenericSourceInterfaceAdapterTests`, whose open arms compile and run the generic adapter, the constrained one with the target's constraint on it, and whose closed arm compiles two numbered classes.) <!-- P4 seat VALUE-ADAPTER-IFACE-SOURCE-CLOSED-GENERIC, 2026-12-11 (COORD 20261211T023400Z, GO 032235Z), on P1's
VALUE-ADAPTER-CLOSED-GENERIC. Before it the cast spelled the source with its list inside the name
(`ifc_Getter<nint>ᴠNower`, CS1002), or wrote no record inside a generic function (CS0266). Population at the base:
std 0 of 514 interface-sourced sites, behavioral 0 of 65; std aliases to generic interface instantiations 0. -->

**A pair that no class can name is converted at run time.** Inside a generic function neither side of a conversion may name a type parameter in an assembly attribute, and some pairs are not open: an interface that is not generic to one that is (`footer` to `Pair[K, V]`), the same parameters in another order (`Pair[K, V]` to `Pair[V, K]`), and an interface declared in the generic function itself. The site then calls golib's `GoInterfaceConversion.As<Pair<K, V>>(x)`, which keeps nil as nil and otherwise finds the value's own type and converts that, as a type assertion does. (Guarded by `GenericInterfaceConversion`, red at its base with `CS0246`.)

Two rules govern how concrete implementation records are emitted:

* **Only impl types declared in the *current* package are recorded.** `ImplementGenerator` realizes the attribute by emitting a `partial struct <Impl> : <Interface>` into the **current package's** namespace and class — so it can only add an interface to a type defined in the *same assembly*. A pairing whose impl type is *imported* from another package (e.g. `image/color/palette` building `[]color.Color{ color.RGBA{…} }`) is therefore **not** re-emitted in the consumer: that relationship is already established in the impl type's own package (`image/color` records `[assembly: GoImplement<ΔRGBA, Color>]`). Re-emitting it in a consumer would generate a broken cross-assembly partial (a fresh empty `palette_package.ΔRGBA` rather than the real `color_package.ΔRGBA`), so the converter skips any pairing whose impl type is not local.
* **Multi-segment interface references are root-qualified.** The `GoImplement` attributes are emitted before the file's `namespace` with only `using go;` in scope; that directive imports the *types* of namespace `go` (so a top-level `io_package.Writer` resolves unqualified) but **not** its nested namespaces. A multi-segment package class such as `container.heap_package.Interface` is therefore root-qualified to `go.container.heap_package.Interface` so it resolves; single-segment refs (`io_package`, `sort_package`) are left unchanged.

## Every eligible interface carries runtime duck-typing shells — the sole resolver of a structural assert

A compile-time `GoImplement` record can only approximate Go's structural satisfaction, and is incomplete **by construction**, so go2cs records no structural pair speculatively (the retired structural recorders are described in [Multi-Result Values and Comma-Ok Forms](multi-result-and-comma-ok.md)). A dynamic type may live in a package converted **after** the interface's own, and then no record can exist. `io/fs` is converted before `os`, so `fs/package_info.cs` records only `subFS→ReadDirFS` — `os.dirFS` is unreachable — and a record-only resolver would silently miss every `fsys.(ReadDirFS)` against an `os.DirFS(…)` value (`Glob` returning nothing, `WalkDir` seeing only the root): golib's structural probe (`StructurallyImplements`) answers the *question* correctly, but without a shell it has nothing to *construct*.<!-- history: the structural recorders retired 2026-07-25, once the shells existed; before the shells io/fs passed 16 of 18. -->

With no dynamic code generation available (Native AOT), a **per-interface compile-time artifact is the irreducible minimum**, and it must live in the **interface's own package class** — the only placement guaranteed loaded at every asserting site, and the only one that yields a single cross-assembly identity. `TypeGenerator` therefore emits, for every non-constraint, non-empty converted interface, generic or not, **two sibling shells**, discovered through a `[GoInterfaceShell]` stamp on the interface itself. No static method is added to the interface (a generic interface carries one static field, below) — that shape would be inherited by every embedding interface, which is both a large CS0108 hiding class and a method-set corruption (no Go type can implement a static helper), and it makes the shell NAMES non-contractual so the generator may disambiguate freely:

<!-- illustration: not converter output -->
```csharp
[global::go.GoInterfaceShell(typeof(ΔSpeaker<>), typeof(ΔSpeakerᴛObj), "Speak")]
public partial interface Speaker
{
}
```

**Tier 1 — `ΔI<ΔTTarget>`, delegate-bound, for a REFERENCE-typed dynamic value** (every `ж<X>` receiver box, i.e. every pointer-sourced Go interface value — the dominant case). Each interface method is a *pre-bound delegate*, so a forwarded call costs a delegate invocation, not a reflective one; that matters because a wrapper is obtained once and then called possibly millions of times (a duck-typed `io.Reader` inside `io.Copy`, a wrapped `sort.Interface`'s `Less`/`Swap`). It closes over the **element** type — the pointee — because that is what makes *both* receiver forms bindable, and the dispatch encodes Go's `*T` method-set rule directly:

<!-- illustration: not converter output -->
```csharp
internal sealed class ΔSpeaker<ΔTTarget> : Speaker, IInterfaceAdapter
{
    private delegate global::go.@string SpeakByPtr(ж<ΔTTarget> targetʗ);
    private delegate global::go.@string SpeakByVal(ΔTTarget targetʗ);

    private static readonly SpeakByPtr? s_SpeakByPtr;
    private static readonly SpeakByVal? s_SpeakByVal;

    public global::go.@string Speak()
    {
        if (m_targetᴛ_is_ptr && s_SpeakByPtr is not null)
            return s_SpeakByPtr(m_targetᴛ_ptr!);
        else
            return s_SpeakByVal!(m_targetᴛ_is_ptr ? m_targetᴛ_ptr!.Value : m_targetᴛ);
    }

    static ΔSpeaker()
    {
        global::go.AdapterBinder.ResolveReceiverMethods(typeof(ΔTTarget), "Speak", out byPtrᴛ, out byValᴛ);
        s_SpeakByPtr = byPtrᴛ is null ? null : byPtrᴛ.CreateStaticDelegate(typeof(SpeakByPtr)) as SpeakByPtr;
        s_SpeakByVal = byValᴛ is null ? null : byValᴛ.CreateStaticDelegate(typeof(SpeakByVal)) as SpeakByVal;
        …
        ᴛBoundByPtr = boundByPtrᴛ;      // read by the binder BEFORE the shell is handed out
        ᴛBoundByVal = boundByValᴛ;
    }
}
```

**Tier 2 — `ΔIᴛObj`, reflective, for a VALUE-typed dynamic value** (the forcing case: `os.dirFS` is `partial struct dirFS /*@string*/`, a value type held in an `fs.FS`). It holds the value as `object` and forwards through `MethodInvoker`s resolved once per (dynamic type, interface) pair, so it needs **no generic instantiation at all**. That is not a stylistic choice: under Native AOT `ilc` roots exactly the instantiations visible in source, and a `MakeGenericType` driven by a run-time `GetType()` over a value type is never one of them, so this is the tier that is unconditionally available. It is emitted only when every member survives the `object` round-trip (a Go variadic tail lowers to `params Span<T>`, a ref-struct that cannot be boxed):

**The forwarder dispatches on ARITY.**<!-- 2026-07-26 --> Building a fresh `object?[args.Length + 1]` on every forwarded call, purely to prepend the receiver, would allocate and zero 32 B per call even for a Go method with no parameters at all, which is the common case (`Len`, `Error`, `String`, `Less`). The bound members are static extension methods, so `MethodInvoker`'s `obj` is always `null` and the receiver occupies the first *argument* slot; the BCL's fixed-arity overloads take up to four arguments, so `GoShellBinding.Invoke` forwards Go arities **0–3** with no array and arity 4+ through the `Span` path. Measured on `PerfIfaceShell` (windows/amd64, .NET 9; one object-tier call per iteration, provisional): JIT **633.7 → 588.0 ms**, Native AOT **760.1 → 727.8 ms** — the AOT column matters more in principle, because the binder's belt degrades *both* shell tiers to this one there, so the cost is paid twice per iteration rather than once. The boxed *return* is not fixable this way: `MethodInvoker` returns `object?` and the shell unboxes, and removing that needs a non-reflective forwarder, which needs a generic instantiation — exactly what this tier exists to avoid. (Guarded by the `ShellForwardArity` behavioral test: one anonymous interface spanning arities 0–5 plus an int-returning and a mixed-parameter shape, every method folding its arguments into the printed result so a dropped, duplicated or reordered argument diverges from `go run` instead of passing silently. An instrumented run confirms all four fixed arms *and* the `Span` fallback are reached.)

<!-- illustration: not converter output -->
```csharp
internal sealed class ΔSpeakerᴛObj : Speaker, IInterfaceAdapter
{
    object? IInterfaceAdapter.Value => m_targetᴛ;

    public global::go.@string Speak() => (global::go.@string)m_bindingᴛ.Invoke(0, m_targetᴛ)!;
}
```

The tier choice branches on `Type.IsValueType`, and **either tier belts to the other** when construction fails — AOT rooting is source-shape sensitive, so "we never reach that instantiation" cannot be asserted, only constructed. (Honest limit: because tier 1 closes over the *pointee*, and a pointee is usually a struct, the pointer tier is AOT-**graceful** rather than AOT-guaranteed — an unavailable instantiation degrades to the object shell, not to a miss.)

**One binder owns the method-set discipline.** golib's `AdapterBinder` resolves every binding through `TypeExtensions.GetGoMethodSetCandidates(element, isPointer)` — the *same* receiver rule `StructurallyImplements` applies, factored out for exactly this reason. So a value-sourced shell binds only value-receiver methods and can never widen a Go method set: `PtrOnly{}` (whose `Speak` has a pointer receiver) MISSES, `&PtrOnly{}` matches, and a pointer source calling a value-receiver method dereferences the box **per call**, matching Go's copy-at-the-call. This also fixes a latent over-broad lookup: `GetExtensionMethod` collapses a closed `ж<X>` to the open `ж<>` definition (correct for single-dispatch precedence, wrong for a method-set query), so a name shared across types could bind the wrong receiver; the binder matches on element identity instead.

**A candidate's EMITTED name is not always its GO name — the method set must be read in Go names.**<!-- 2026-08-01 --> A Go method set is a Go-level fact reconstructed at run time from emitted C#, and the emitted name can carry the converter's collision-avoidance marker instead of the Go name. A `-tests` variant Δ-renames a test-file method declarator whose bare name would hijack a same-named dot-imported function at every unqualified call site — a rule in `performNameCollisionAnalysis`, and a real compile fix, since C# resolves the enclosing class's method group ahead of any `using static` import. `io`'s `multi_test.go` is exactly that shape: `func (c *writeStringChecker) WriteString(string)` against the dot-imported `io.WriteString`, so the method emits as `ΔWriteString` while `io.StringWriter`'s member keeps the bare `WriteString`. Comparing the two emitted names would answer MISS, build no shell, and send `MultiWriter`'s `w.(StringWriter)` to the `Write` leg — which returns the same `(n, err)`, so the divergence would be **silent**: only Go's own `TestMultiWriter_StringCheckCall`, which asserts that `WriteString` was *called*, can see it. `TypeExtensions.GoMethodNameMatches` projects a candidate's leading `ShadowVarMarker` away, the same way `GoReflect`'s type naming (`ΔHandle` → `Handle`) and struct-field projection already recover a Go name from an emitted one. It runs as a **second pass**, after an exact-name pass satisfies nothing, so a Δ-renamed candidate can never displace a plainly-named one; `AdapterBinder.ResolveReceiverMethods` applies the identical two-pass rule, because a binder that bound a method the probe would not have counted is precisely the disagreement `GetGoMethodSetCandidates` exists to prevent.<!-- measured at the time: io 47 -> 48 of 54 -->

**The COMPILE-TIME adapter reads the same rule — an interface member is IMPLEMENTED under the interface's name and FORWARDS under the emitted one.**<!-- 2026-08-19 --> The run-time half above keeps binder and probe in step; the third consumer, `go2cs-gen`'s `ImplementGenerator`, must not spell the interface member's Go name at BOTH positions. The two positions are not the same name. The member being implemented must always carry the interface's name (an explicit implementation of `Stringer.String` is spelled `String`, and renaming it would implement nothing), while the implementation it forwards TO carries whatever the converter emitted — and those part company at exactly the Δ-rename above. `flag_test.go`'s five `flag.Value` types each declare `String`/`Set` against the production `flag` package the test variant dot-imports, so all ten emit `ΔString`/`ΔSet`; forwarding `m_box.String()` binds nothing on the box, and C# reports the nearest candidate it can see — `bytes_package.String(ж<bytes_package.Buffer>)`, an unrelated extension (ten CS1929).<!-- the whole 24-verdict flag suite sat behind them at the time -->

The resolution is a LOOKUP, not a re-derivation: `ImplementGenerator` already builds `localImplNames`, every method the struct declares in either receiver form, so the emitted name is a fact in hand. `Common.ResolveForwardMemberName` matches the interface member against that set — exact name FIRST, the `ShadowVarMarker` projection only as a second pass — the identical two-pass shape `GoMethodNameMatches` runs at run time, so adapter, binder and probe agree by construction rather than by coincidence. Exact-first is load-bearing rather than stylistic: `Δ` is a Unicode letter and therefore a legal Go identifier character, so a genuinely `ΔX`-named Go method must never be displaced by a projection of `X`. The resolved name drives the forwarding RECEIVER as well as the call target, because `ForwardReceivers` is keyed by declared names too — `URLValue`'s value-receiver `ΔString(this URLValue)` needs `m_box.Value.ΔString()`, and a Go-name miss would fall through to the `m_box` default and strand the call at CS1929 even with the right target. `ForwardName` is null for every member the collision pass left alone, which is the whole production corpus: measured byte-identical across the behavioral corpus<!-- 627 behavioral packages at the time -->, and 0 errors on both solutions. Guard: `src/tests/GenTests/CollisionRenamedForwardTests.cs`.<!-- measured at the time: flag 0 (build-blocked) -> 23 of 24 -->

**`TryCreate` is FAIL-SOFT.** A shell that cannot be built answers `false` rather than escaping as an exception: a structural match the binder cannot realize must reproduce Go's `ok=false`, never a crash.<!-- history: the structural probe was once NAME-ONLY for an open-generic receiver method, so a Go `gbox[int]` whose `Get() T` returns an `int` matched `interface{ Get() string }`; fail-soft construction turned that false positive into a harmless miss. -->

**A generic type's method reaches every consumer CLOSED, and its signature is compared in full.**<!-- 2026-10-19 --> A Go method of a generic type emits as a generic extension method (`String<K, V>(this Pair<K, V> p)`), so the method-set scan finds its OPEN definition. `GetGoMethodSetCandidates` closes every open candidate before any consumer sees it, so the probe, the binder, `error<T>` and reflect all read one closed method, and a Go `gbox[int]` whose `Get() T` returns an `int` does not match `interface{ Get() string }`. (Closing over the receiver's FIRST type argument alone would be right for one type parameter and wrong for two.) The candidate closes by the first route that applies:<!-- history: before 2026-10-19 StructurallyImplements matched an open method by name only, AdapterBinder and error<T> could not bind it, and CreateStaticDelegate closed it over the receiver's first type argument. -->

1. **The type's generated method source.** `go2cs-gen` (`MethodSource.cs`) implements golib's `IGoMethodSource` on every generic value type with Go methods. Each arm returns the `Method` of a delegate created over the type's own parameters, so the C# compiler instantiates the closed method and Native AOT has code for exactly the instantiations the program uses. A pointer method emitted `this ref T` is named through RecvGenerator's `ж<T>` twin. The methods the type promotes from an embedded field are in it as well: the generator reads their forwarders from the type's own generated part, as it does for the method funcs below (`MethodSet.Forwarders`). A method promoted from an embedded *interface* is `ImplementGenerator`'s: it sits in a class of its own for each promoted interface, that class holds the table of its methods, and the struct implements golib's `IGoPromotedMethodSource`, which asks the class golib names. A generic func type is a C# delegate, which can implement nothing: `FuncMethodSourceGenerator` writes its source as a class beside it, `ᴛFnMethodSource<V>` for `type Fn[V any] func(V)`, and the escape registry of the package that converts an `Fn[int]` to an interface registers that instantiation with golib's `GoFuncMethodSources`.<!-- 2026-12-27, J448 -->
2. **Receiver unification, with dynamic code only.** A generic type without a source (a hand-written one, or a test fixture) closes by matching the receiver's type arguments position by position and calling `MakeGenericMethod`.
3. **Otherwise a Go panic naming the method and the type.** An open method is never handed to a consumer, and a CLR exception never escapes in its place. Reflect's `Method(i).Func` follows the same rule: a method whose func cannot be built panics naming the type and the method, prefixed `go2cs:` because Go never raises that panic. `NumMethod`, `Method(i)` and `MethodByName` never build one, as in Go: `Method(i).Func` carries the method unbound (`GoReflect.LazyMethodFunc`) and binds at its first use, which is where that panic belongs. Binding itself goes through the type's generated method set first (below).

**Reflect's method funcs and method values are compiled delegates.**<!-- 2026-10-19 --> Built at run time, by binding the method's `MethodInfo` into a `Func`/`Action` (or an `Expression`) instantiated over the receiver's type, they would have no native code under Native AOT for a value-type receiver, so no method func and no method value of a struct could be built. `go2cs-gen` (`MethodSet.cs`) implements golib's `IGoMethodSet` on every value type with exported Go methods. Its one slot, `ᴛMethod(method, pointer, bound, receiver)`, answers each method by its emitted name and by whether it is reached through `*T`: unbound, the delegate `Type.Method(i).Func` hands out (receiver first); bound, the method value `Value.Method(i)` and `MethodByName` return. A value method has an arm for `T` and one for `*T`, which copies the pointee (at the call for the unbound func, at the bind for a method value, as Go does); a pointer method has only the `*T` arm, called through RecvGenerator's `ж<T>` twin. Golib reaches the slot through the type's zero value or the receiver itself, never a registration table, and only from `BindMethodFunc` and `GoMethodValue`, which fall back to the run-time binding when there is no arm. A generic type's arms are written per closed instantiation through the same type-parameter mapping as the method source. A promoted method's arms call the forwarder the struct template writes for it, in the struct's own part or, for a method promoted across packages, in its sibling class. A variadic method's delegate is golib's `Funcꓸꓸꓸ`/`Actionꓸꓸꓸ` (through 8 fixed parameters) with a `variadic<T>` tail, and a delegate of 17 to 24 parameters is golib's `go.Func`/`go.Action`; a method func counts its receiver as a parameter. Unexported methods, and any method past those delegate families, have no arm and keep the run-time binding. With the arms, the `GenericMethodReflect` behavioral program prints all of Go's lines under Native AOT.<!-- 91 of 91 lines with the arms, 62 before (2026-10-19) --> The arms are not free: converted programs publish with `TrimMode=partial` and no converted assembly is trimmable, so ILC keeps every method of every type a program constructs, arms included, whether or not reflect asks for them. A program that uses only `fmt` grows by 3.2 MB (3.7%) under Native AOT on linux-x64.<!-- docs/phase4/probes/p1-reflect-method-arms/ --> (Guarded by GenTests' `GoMethodSetTests`, which compiles and executes the arms, and the `GenericMethodReflect` behavioral test.)

A generic extension method with a type parameter its receiver does not carry (golib's type-assertion forms `_<T>(this X)`) is not a Go method, since a Go method declares no type parameters of its own, and the candidate source skips it.

Generic named FUNC types are the residual: they emit as delegates and so have no generated part to carry a source. They close by route 2 under JIT and refuse by route 3 under Native AOT. No Go 1.26 standard library package and no behavioral test declares a method on one. (Guarded by the `GenericMethodReflect` behavioral test, GolibTests' `GenericMethodSourceTests` and GenTests' `GoMethodSourceTests`.)

**A GENERIC interface takes the same two shells, generic over its own type parameters.**<!-- 2026-11-30, BOARD item 2, seat claude/p2-generic-iface-assert. Until then TypeGenerator made a generic interface shell-INELIGIBLE ("no single runtime instantiation to bind against"), so with no recorded conversion every assertion to an instantiated generic interface read false, under the JIT as well. --> An assertion's target is always a closed instantiation (Go's `x.(Source[int])` is `_<Source<nint>>`), so there is exactly one instantiation to bind against. `TypeGenerator` emits `ΔSource<T, ΔTTarget> : Source<T>` and `ΔSourceᴛObj<T> : Source<T>`, each repeating the interface's `where` clauses, and stamps their open definitions, `[GoInterfaceShell(typeof(ΔSource<,>), typeof(ΔSourceᴛObj<>), "Next", "Name")]`. `AdapterBinder` closes the delegate shell over the instantiation's type arguments followed by the element. It does not close the object shell at run time: Go's `int` is `nint`, a value type, and Native AOT has no code for a `ΔSourceᴛObj<nint>` made by `MakeGenericType`. The interface itself carries a builder of its object shell over its own type parameters instead, its one static member:

<!-- illustration: not converter output -->
```csharp
public partial interface Source<T>
{
    public static readonly global::System.Func<object, global::go.GoShellBinding, object> ΔSourceᴛObjᴛNew =
        static (targetʗ, bindingᴛ) => new ΔSourceᴛObj<T>(targetʗ, bindingᴛ);
}
```

golib's `_<T>` keeps the public fields of `T` (`DynamicallyAccessedMembers`), so the program's own assertion makes ILC compile `Source<nint>`'s field, and with it the shell over `nint`. It is a field because golib reads an interface's public methods as its Go method set and reads none of its fields, so the field reaches no Go type's method set; and it is named for the object shell, whose name is the interface's own, so an embedding generic interface's field never hides it (CS0108). A generic interface with a variadic member gets no object shell, since its bound-delegate type would have to be closed over the interface's arguments, which the stamp cannot name; under Native AOT such an interface has the delegate shell alone.

Where a generic interface's shell cannot be built (under Native AOT, for an instantiation no `_<T>` names, which only reflection reaches) and the value's method set satisfies the interface, the binder panics naming both types: a false there would be a wrong answer with nothing to show for it. A value that does not satisfy the interface still answers false, in the comma-ok form and in a type switch, and a recorded conversion still wins, since the tier order is unchanged. Measured on a linux-x64 Native AOT publish of `GenericIfaceAssert` (ILC 10.0.14): with the shells closed by `MakeGenericType`, every case Go answers true read false; with the builder, the program's output matches `go run`. A full-trim publish (`TrimMode=full`) matches as well, so `_<T>`'s annotation keeps the field under the IL trimmer too. (Guarded by the `GenericIfaceAssert` behavioral test, with sub-package `srclib`: a type that declares the methods, one that promotes them from two embeds, one never converted, a pointer receiver and its value, a type from another package, a generic interface declared in another package, the `Source[float64]` and wrong-signature false controls, the comma-ok, one-result and type-switch forms; GenTests `AGenericInterfaceShellsOverItsOwnTypeParameters` and `ANonGenericInterfaceCarriesNoObjectShellBuilder`; and GolibTests `GenericInterfaceShellTests`, whose seam refuses the close as Native AOT does and holds the panic to a real match.)

**Tier order in `builtin.TryTypeAssert`: the shells fire only where every nominal tier answers MISS**: nominal `case T` → `IжAdapter`/`IValueAdapter` unwrap → the per-pair itab cache (below) → `AdapterRegistry` (compile-time adapters) → `Implements<T>` gate → **shell construction**. No assertion a nominal tier resolves can take the shell path. Construction costs on the order of a microsecond and `fmt` probes three interfaces per formatted value, so the (dynamic type, interface) decision is memoized, **including the negative**. It is deliberately **not** cleared on `AssemblyLoad` — Go fixes a type's method set at compile time, and the extension methods carrying it live in that type's own assembly, which is loaded by definition when we are holding an instance of it. (Extension-method *discovery* caches are still invalidated on load; only this decision cache is not.)

**Both memoized tiers share ONE per-interface itab cache.**<!-- 2026-07-26 --> Consulting the nominal `AdapterRegistry` (a `(Type, Type)` tuple hash) and then a separate per-interface shell memo, in sequence, on *every* assert would cost **three `GetType()` calls, two dictionary lookups and two `RuntimeType` property calls** before any work, and for a shell-resolved pair the first lookup can never hit. `builtin.Itab<TInterface>` makes one read:<!-- history: before 2026-07-26 the ladder consulted AdapterRegistry, then a per-interface shell memo, plus a dead target.GetType() for an interface target. --> a single entry per (dynamic type, interface), holding the resolver **whichever tier produced it** — a registered nominal adapter factory, a runtime shell factory, or `null` for a decided MISS — exactly as Go keeps one `*itab` per pair. `AdapterRegistry` is unchanged as the authoritative durable record; the itab is a projection formed by reading it back, never by forming a second decision. `IsInterface`/`IsValueType` are hoisted to per-closed-generic statics, and a **monomorphic slot** sits in front of the dictionary (an assert site is overwhelmingly single-typed, the locality assumption Go's per-site checks rely on), so the steady-state read is a static field load, an int compare and a reference compare. Tier precedence is unchanged — nominal still wins, shells still fire only where it answers MISS.

Two correctness points are load-bearing. **The entry is one immutable object**, never two static fields: a torn `(type, resolver)` pair would silently construct the *wrong* implementation. And one cache carries a hazard two separate dictionaries avoid by construction — a shell (or a decided miss) memoized *before* a lazily-loaded assembly's queued registrations register the nominal adapter for that same pair — so `AdapterRegistry.Register` bumps an **epoch** (only on a `TryAdd` that actually adds; the registry is first-wins, so a duplicate can invalidate nothing) and every itab entry carries the epoch it was decided under. An entry from an older epoch is simply never matched and is overwritten when its pair is next formed, which needs no clearing step that could race a concurrent fill. Registration is append-only and runs once per queued package, at the first registry miss after the package loads (see [Run-time registrations wait for the first lookup that misses](source-generators.md#run-time-registrations-wait-for-the-first-lookup-that-misses)), so the steady state never re-forms anything. Recording the miss as `null` rather than reading a factory back also makes a **miss stable**: a pair whose factory exists but throws its binding failure out of construction answers `false` on every assert, where publishing that factory would answer `false` once and re-throw on the next.

Measured on `PerfIfaceShell` (windows/amd64, .NET 9; 5M iterations, each two asserts plus two forwarded calls; provisional, taken on a contended machine): JIT **789.8 → 683.1 ms** for the unified cache alone, **→ 633.7 ms** with the monomorphic slot — 158.0 → 136.6 → 126.7 ns per iteration. Native AOT **976.5 → 866.2 → 760.1 ms**, a larger relative win because under AOT both shell tiers are reflective and dictionary work is a bigger share. (Guarded by the `ItabLateRegistration` behavioral test — shells decided first, a real module initializer registering real generated adapters afterwards, every pair re-formed, misses still misses, two interfaces over the same types kept separate — and by `tests/GolibTests/ItabEpochTests`, which pins what Go cannot express: tier precedence is deliberately *invisible* from Go, since a shell and an adapter forward to the same receiver methods, so the epoch's effect is only observable at the golib level, where a memoized MISS must start succeeding once an adapter is registered for it.)

Guarded by three behavioral projects, each pairing a `main` package with a sibling library so the interface's package genuinely cannot see the concrete types (the io/fs shape): **`NamedInterfacePointerMethodSet`** (the negative — a value of a pointer-receiver-only type must MISS — plus the positives, a wrong-signature miss and the fail-soft generic-receiver miss), **`NamedInterfaceLateAssert`** (a value-typed defined string satisfying a THREE-DEEP embedded interface chain cross-assembly, an unexported interface, and a partial implementer that must not satisfy the derived interface), and **`NamedInterfaceAdapterIdentity`** (`%T`, re-assert, type switch and interface equality through a shell). Counter-proven: with shell emission disabled, all nine `NamedInterfaceLateAssert` assertions revert to MISS.

**A CONCRETE-target miss reads no custom attribute.**<!-- fixed 2026-07-26; before the fix this miss was the whole of the PerfIface benchmark row: 158x Go on the JIT and 660x under AOT, a benchmark whose asserts miss on 4 of every 6 iterations --> Everything above tunes the INTERFACE-target tiers. The concrete-target tiers below them end in one that answers Go's rule that only dynamic (anonymous) struct types convert to each other, through `Type.IsDynamicType()`, whose answer is a `GetCustomAttribute<GoTypeAttribute>()` lookup that materializes a fresh attribute instance per uncached call. Measured against live golib on windows/amd64 (.NET 9), that call costs **785.92 ns and 368 bytes on the JIT, 3,826.27 ns and 2,017 bytes under Native AOT** (ILC parses the attribute blob out of the compiled image's metadata each time and has no equivalent of the JIT's attribute caching). Every `v, ok := x.(SomeStruct)` that does *not* match reaches that tier, so the ordinary named-struct assert, the most common assert in Go code, must not pay it. Two layers keep it off the path: `IsDynamicType` **memoizes per type** (deliberately *not* added to `ClearTypeCaches` — an assembly load cannot change a type's own attributes); and `AssertFacts<T>` carries **`IsDynamic`**, beside the `IsInterface`/`IsValueType` per-closed-generic facts already hoisted there, so a named-struct miss short-circuits before `GetType()` is even called. Reordering pure predicates in the `&&` chain preserves semantics exactly, and `AnonymousStructs` pins both directions — an anonymous struct asserted against an identically-shaped anonymous struct must HIT, and against a named struct with the same fields must MISS.

**One marker probe answers "is this a wrapper?" for both adapter tiers.** With the attribute lookup gone, what remained on the common path was **four failing interface type tests per type-switch-plus-assert iteration**: `builtin.type()` probes `IInterfaceAdapter` then `IжAdapter`, and `TryTypeAssert` probes the same two. That is not free, and the asymmetry is the runtime's, not the emission's — measured on windows/amd64 (.NET 9) on a boxed value implementing neither, **one failing interface test costs ~2.9 ns (JIT) where one failing sealed-CLASS test is below measurement noise**, because a failing interface `isinst` walks the type's interface map while a failing class test is a short parent-chain compare the JIT inlines. Both consumers ask the same question first — *is this object standing in for another value?* — and for an ordinary Go value the answer is no, so it is worth exactly one test. `IжAdapter`, `IInterfaceAdapter` and `IValueAdapter` share an empty base marker, **`IGoAdapter`**, and both call sites probe it once to gate their tiers. Generated adapters implement the base transitively, so no generated C# names it. Ordering is preserved where it is load-bearing: in `TryTypeAssert` the `IжAdapter` match leaves the `switch` but stays BELOW the `string` and `case T` arms (an adapter that is itself a `T` still resolves as that `T`), and the gate flag is re-read after each unwrap since what an adapter yields need not be one itself; in `builtin.type()` the `string` arm sits after the `IжAdapter` arm, which cannot change an answer because `string` is sealed and implements neither marker.

Measured end-to-end on `PerfIface` on windows/amd64, .NET 9 (20M iterations of one slice-of-interface read, two interface dispatches, one concrete comma-ok assert and a three-case type switch). The per-stage A/B is a `--filter PerfIface` run: JIT **10,117.8 ms (158.24×) → 458.1 ms (7.20×)** for the attribute fix, **→ 379.7 ms (5.95×)** with the marker probe. The **published figure is the full-table quiet-machine run, median of 5: JIT 370.1 ms (5.86×) and Native AOT 262.3 ms (4.15×)**, against the pre-fix 10,117.8 ms (158.24×) and 42,228.2 ms (660.42×) — a 27× and 161× improvement respectively. Peak working set fell 41.3 → 23.1 MB (JIT) and 29.6 → 11.1 MB (AOT) as ~4.9 GB of per-assert attribute garbage stopped being allocated. A decomposition micro-benchmark against live golib (best-of-5, `DOTNET_TieredCompilation=0`) attributes the whole of it, per iteration of the emitted loop: slice element read 1.8 ns, two interface dispatches 3.9 ns, comma-ok assert **579.0 → 12.1 → 8.1 ns**, type switch **16.0 → 11.0 → 4.4 ns** — against a floor of 1.2 ns for a plain `s is Circle c` and 1.4 ns for a bare C# pattern ladder, both indistinguishable from the slice read alone. `IfaceShell` moved 44.58× → 44.13× → 40.58× across the same two changes — flat for the first (it is the oracle, and does not touch the miss tier) and improving on the second, since the shell tier enters through the same assert. **AOT beats the JIT on this row**, reversing the pre-fix order, because ILC's failing interface type tests are markedly cheaper (3.7 ns for two against 9.2 ns on the JIT).
<!-- Platform for the 2026-07-26 measurements in this section (arity dispatch, itab, attribute memo, marker probe, PerfIface): docs/phase4/DESIGN-iface-shell-caching.md §10-§11, measured with .NET SDK 9.0.316 and a win-x64 runtime target. -->

**ANONYMOUS (`dyn`) interfaces use the SAME shells.** An interface literal gets the same two shells, through the same `[GoInterfaceShell]` stamp, as a named interface, and carries no static members of its own. A separate per-literal renderer would carry three defects the shared shells do not:<!-- history: before 2026-07-25 TypeGenerator stamped two static ᴛAs<ᴛTTarget> conversion methods plus a ᴛAs(object) overload onto every /*dyn*/ interface, emitted a Δ<Iface><ᴛTTarget> wrapper beside it (with a full operator/nil block it never needed), and builtin.TryTypeAssert reached that wrapper by reflecting for the method by name and closing it with MakeGenericMethod; the three bullets below were that renderer's defects. -->

* **An unbelted `MakeGenericMethod` in the assert path.** `MakeGenericMethod` over a run-time type is dynamic code: under Native AOT it succeeds only for an instantiation `ilc` already rooted, and with no fallback tier an unavailable instantiation is an unrecoverable MISS, silently wrong rather than degraded. The shells' `IsValueType` branch answers the same case with a shell that needs *no* instantiation, and belts the other way when it does.
* **Static members on the interface.** A converted interface's statics are inherited by every interface that EMBEDS it, so `interface{ error; Temporary() bool }` would forward `ᴛAs` overloads into its own wrapper (CS0102 ×6) and demand a static helper from the dynamic value's Go method set. Attribute discovery removes the shape rather than the symptom.
* **A by-name extension lookup for binding.** `GetExtensionMethod` collapses a closed `ж<X>` to the open `ж<>` definition — right for single-dispatch precedence, wrong for a method-set query — so a method name shared across types could bind another type's receiver. `AdapterBinder` matches on element identity.

The empty literal is not declared: `interface{}` is `any` wherever it is written, a type argument included (`Set[interface{}]` is
`Set<any>`), since a declaration of its own would be another type. (Guarded by `EmptyInterfaceTypeArgument`, values vs Go.)

An interface literal is a `partial interface … /*dyn*/`, resolved structurally at run time and fail-soft. `TypeGenerator` does not read the `dyn` key; its only reader is the runtime's `Type.IsDynamicType`, used for Go's anonymous-struct-to-anonymous-struct conversion, which reads the type's `GoType` attribute, carried by its generated part, directly. Guarded by the existing dyn corpus (`AnonymousInterfaces`, `DynIfaceParamNameCollision`, `DynamicInterfaceKeywordMethod`, `AnonIfaceMethodSetWidening`, `AnonIfaceThroughPointerAdapter`, `AnonInterfaceCrossFile`, `AnonInterfaceSignatureAssert`, `DerivedInterfaceStructuralProbe`, `StructuralAssertFailSoftMiss`), which is the dyn contract, plus the `PerfIfaceShell` performance benchmark, which executes both tiers under a Native AOT publish.

**golib's hand-written `error` interface uses the same mechanism.** `error` is the one hand-written interface on this route (`fmt.Stringer` and `io.Reader` are converted like any other interface and carry generated shells). It is stamped `[GoInterfaceShell(typeof(error<>), typeof(errorObjectShell), "Error")]`: its `error<T>` carrier class **is** the delegate-bound generic shell, and its constructor takes `(T)` rather than `(in T)`, because `AdapterBinder` locates a shell's constructor by exact parameter type and an `in` parameter is `T&` in metadata. `errorObjectShell` is the object shell, hand-written in the generated object shell's form: it holds the value as `object`, forwards `Error` through the `GoShellBinding`, and keeps `error<T>`'s `%v`/`%T` overload (`ToString(format, provider)`), answered from the held value. So a value-typed error binds the object shell first, as every converted interface's does, and a pointer box whose `error<T>` Native AOT did not compile ahead of time degrades to it rather than to a miss. Because a hand-written shell has no `ᴛBoundByPtr`/`ᴛBoundByVal` flags, the binder treats those as optional and forces the type initializer explicitly (`RuntimeHelpers.RunClassConstructor`), so an unbindable pair is still decided — and memoized — at factory-build time rather than rediscovered per construction.<!-- history: when shells landed, golib's `error` and the baseline-stub `fmt.Stringer` and `io.Reader` exposed plain `As<T>` helpers found by a reflective probe; all three were stamped `[GoInterfaceShell(typeof(<I><>), null, "<M>")]`. The stub baseline retired 2026-08-01, commit 2e8066da6 (docs/RoadmapHistory.md). Until 2026-11-21 `error` declared no object shell (`null`), on the reasoning that a reflective tier would have to reproduce the `%v`/`%T` contract; under Native AOT `new(runtime.PanicNilError)` asserted to `error` then answered false, the generic close being unavailable (seat claude/p2-aot-structural-hit, guarded by GolibTests ErrorObjectShellTests, behavioral ErrorMethodPanicFormat and the os-matrix aot-smoke consumer's STRUCTURAL-ASSERT line). -->

## Cross-package pointer-to-interface conversions use the foreign adapter
A pointer-sourced cast to an interface implemented by a FOREIGN type references the foreign assembly's PUBLIC adapter class - os's `err = &PathError{...}` emits `new fs.PathErrorжerror(Ꮡ(new PathError(...)))`, io/fs having generated the adapter from its own `GoImplement<PathError, error>(Pointer = true)` record. The record's existence is read from the imported package's package_info (`parseExportedPointerImplementLines`, the same imported-records pattern as GoTypeAlias). The existence key is the **shared canonical spelling** both sides compose through `implementRecordKey` — `<declaring package>|<C# simple type>|<pkg>_package.<Iface>` — exactly as the value-implement records do; keeping the package CLASS on the interface side is what stops image's `Paletted→image.Image` record from satisfying a `Paletted→draw.Image` cast and referencing the adapter that implements the WRONG interface (CS1503). The reference goes through the file-local package ALIAS (`fs.PathErrorжerror`)<!-- user-ruled style --> via getAliasQualifiedTypeName, which also registers the using — except when that yields a whole-TYPE alias for a collision-renamed foreign type (`imageꓸRGBA`), which is an identifier and not a path, so the base is rebuilt as the package qualifier plus the type's EMITTED simple name (`image.ΔRGBAжImage`). Guarded by `CrossPkgUser` (`rep = mtr` -> `new CrossPkgLib.MeterжReporter(mtr)`; `&CrossPkgLib.Alarm{}` -> error; and the same-simple-name LOCAL `Labeled` — `var localLb Labeled = sp2` takes the LOCAL `CrossPkgLib_SensorжLabeled`, never the lib's exported `SensorжLabeled`).

An **EXPLICIT pointer-to-interface conversion** — Go's `image.Image(dst)` with `dst *image.RGBA` (image/draw) — is the same interface cast in conversion clothing and routes through the same machinery: `isTypeConversion` probes the ORIGINAL pointer type against an interface target (the value type alone does not implement it, so an elem-only probe would misread the conversion as a constructor call, `new image.Image(dst)`, CS0144), and the emission re-renders the argument in its BOX form and CASTS the adapter to the interface — `((image.Image)new image.ΔRGBAжImage(Ꮡdst))` — because the adapter implements its members explicitly, and a chained member access on the conversion result (`CrossPkgLib.Labeled(sp).Label()`) cannot bind on the adapter class itself (CS1929). (Guarded by `CrossPkgUser`'s `CrossPkgLib.Labeled(sp2).Label()` / `LabeledOf(sp2)` pair, output-compared vs Go.)

## A pointer adapter names a GENERIC interface through the interface's own class
`ImplementGenerator` takes the name of the interface an adapter implements from the interface symbol's display string. For a closed generic interface that is the fully qualified name, outer type and type arguments both. A bare `Name<args>` without the containing class (what `GetFullTypeName`'s generic arm writes) would resolve only when the adapter's host class (the first class of the record's file) also declares the interface, and two arrangements host it elsewhere:<!-- the bare GetFullTypeName spelling was used until 2026-10-16 -->
- a record in one package for a generic interface declared in another;
- an external test's record on a production pointer type, which anchors to the production class under the recompile model. crypto/mlkem at Go 1.26 is the measured instance: production `*DecapsulationKey768` against mlkem_test's `decapsulationKey[E encapsulationKey]`.

With the bare name both fail with CS0246 on the base list and one CS0540 per member. The adapter's class NAME is unaffected: it is composed from the simple interface name with the type arguments stripped. Only the generated file's hint name carries the full spelling. For a non-generic interface the two spellings are identical.

<!-- generated: ImplementGenerator output for src/tests/Behavioral/GenericInterfaceCrossPackage, line 26; Generated/ is untracked, read 2026-10-16 -->
<!-- illustration: not converter output -->
```csharp
internal sealed class decKeyжDecapKey : global::go.GenericInterfaceCrossPackage.keylike_package.DecapKey<global::go.GenericInterfaceCrossPackage.keylike_package.EncapKey>, IжAdapter
```
Guarded by the `GenericInterfaceCrossPackage` behavioral test (the interface and generic helper in sub-package `keylike`, the pointer implementers in `main`, output-compared against Go) and by GenTests `CrossClassGenericInterfaceAdapterTests`, which keeps two controls: a generic interface declared in the host class, and a non-generic interface from the other class.

## `%T` (and type-name rendering generally) unwraps generated adapters and pointer boxes

Go's `%T` prints the interface value's **dynamic Go type** — `*strings.byteReplacer`, never an implementation artifact. The managed model interposes artifacts a name renderer must see through (strings' `TestPickAlgorithm`, which `%T`s each replacer algorithm, printed `strings.byteReplacerжreplacer`):

* a **pointer-sourced ж adapter** (`byteReplacerжreplacer : IжAdapter`) stands in for the `*T` it wraps → renders `*strings.byteReplacer`;
* a **value-sourced foreign ᴠ adapter** (`typelib_Markᴠstamper`) wraps a struct copy → renders the struct type, `typelib.Mark`;
* an **interface-to-interface adapter** (`IInterfaceAdapter`) forwards to its wrapped value's dynamic type;
* a **raw receiver box** `ж<T>` (a pointer held in an `any` with no adapter in its history) renders `*main.loud`;
* a **converted named type** package-qualifies from its `<pkg>_package` declaring class: `go.main_package+soft` → `main.soft`.

The unwrap lives at the shared choke points, so every formatting path agrees: `GoReflect.GoTypeName` (which `reflect.Type.String()` serves the converted `fmt`'s `%T` from, through golib's reflection bridge) has a `TryAdapterWrappedType` arm, and golib's `builtin.GetGoTypeName` (the type names in golib's runtime panic texts, such as an interface-conversion panic) unwraps `IжAdapter.Box`/`IValueAdapter.Value`/`IInterfaceAdapter.Value` at the value level and routes ж/adapter/named types through `GoReflect.GoTypeName`. Adapter detection is structural, never name-parsed for the wrapped type: `IжAdapter` (or `IValueAdapter` for a value adapter) identifies the adapter, and the wrapped type is read from the adapter's single one-parameter constructor (`ж<T>` → pointer-sourced; the struct type → value-sourced). `reflect.Kind()`/`Elem()` of an adapter type still report the adapter class<!-- a reflection-bridge follow-up owned with R5's DeepEqual work -->, but `%T`/`String()` — the only surface the corpus exercises — are Go-exact. (Guarded by `FormatTypeAdapters` — a two-project behavioral test whose `typelib` sub-package supplies the foreign value implementer, output-comparing `%T` over the ж adapter, the local value implementer, the raw box, a plain named struct, the ᴠ adapter, and a nil interface vs `go run`; without the unwrap it prints `main_package+loudжgreeter` / ``ж`1[[go.main_package+loud, …]]`` / `main_package+typelib_Markᴠstamper`.)

The **VALUE mirror of the explicit conversion** — `crypto.SignerOpts(sigHash)` with `sigHash crypto.Hash` (crypto/tls, CS0030 ×4) — routes a **FOREIGN named non-interface VALUE source** through the same `convertToInterfaceType` machinery. When the defining assembly does not implement the pair, the emission keeps the outer interface cast around a local value adapter — `((crypto.SignerOpts)new crypto_HashᴠSignerOpts(sigHash))` — plus a local value-form `GoImplement<crypto_package.Hash, crypto_package.SignerOpts>` record. A plain cast cannot bind here: a foreign value type implements its interfaces via **extension methods** (never structurally), and the converting assembly cannot `partial` a foreign type — the same reason the implicit both-foreign value arm exists (`syscall.Signal`→`os.Signal`). When the defining assembly already implements the pair (its package_info carries the value-form record), `convertToInterfaceType` falls through and the emission stays the plain cast spelling. crypto/tls takes this arm: `crypto` records `GoImplement<Hash, SignerOpts>` itself ([A package records the pairs it SATISFIES](package-conversion.md#a-package-records-the-pairs-it-satisfies-not-only-the-ones-it-witnesses)), so each tls site emits `((crypto.SignerOpts)sigHash)`. The route covers LOCAL value sources too (next paragraph). The outer cast is load-bearing exactly as in the pointer arm — and additionally because `var signOpts = …` must type as the INTERFACE: each tls site reassigns `signOpts` to a different adapter two lines later (CS0029 hazard if the var typed as the adapter class). (Guarded by the `CrossPkgLib`/`CrossPkgUser` extension — `Verdict` implements `Scored` via a value receiver with no witnessing cast in the lib, `CrossPkgLib.Scored(CrossPkgLib.Verdict(4))` converts explicitly in the user package and the same var is then reassigned a local `*tallies` implementation, output-compared vs Go. The lib records the pair it satisfies, so this guard emits the plain-cast arm, `((CrossPkgLib.Scored)((CrossPkgLib.Verdict)4))`; no behavioral golden emits the adapter-with-outer-cast shape.)<!-- whole-stdlib reconvert diff at the change: exactly the four crypto/tls sites plus its package_info record -->

The **LOCAL named VALUE source** of the same explicit conversion — `crypto.Signer(private)` with `type PrivateKey []byte` (crypto/ed25519, CS0030 ×2; those sites are in its internal test, which now converts the production `PrivateKey` as a foreign type, so they emit the value adapter `new ed25519_test_package.ed25519_PrivateKeyᴠSigner(@private)`, ed25519_test.cs:254) and `pinUnexpMeth(EmbedWithUnexpMeth{})` (internal/reflectlite) — routes through `convertToInterfaceType` as well.<!-- 2026-08-18 --> A local type can be `partial`'d to declare the interface, which is exactly why the route matters: the partial is go2cs-gen's, minted from an `[assembly: GoImplement<T, Iface>]` record, and a plain cast records **nothing** — so the cast had nothing to bind to whenever no other site recorded the pair. “No other site” is precisely the two shapes the speculative recorder (`recordSamePackageImplements`) declines: an interface declared in ANOTHER assembly (it pairs two locals only) and an UNEXPORTED local interface (its exported gate — a record is a cross-assembly contract). Framed by SYNTAX the rule is: Go's `Iface(x)` and `var i Iface = x` are the same conversion, and the emission must not depend on which spelling the source used — the assignment form has always routed through `convertToInterfaceType`. For a local non-func value source the route is **record-only** (the expression text is unchanged)<!-- a seeded whole-stdlib reconvert after the change: 1,668 emitted / 0 real differences / 0 new -->; a local named FUNC source is the one emission that moves, correctly, onto its generated `ᴠ` value adapter (a C# delegate cannot be a partial struct). An INTERFACE source still takes the plain cast — that position belongs to the `recordableInterface` class and is measured broken in call syntax on its own terms (`valued(d)` with `d` an interface throws `InvalidCastException` where assignment syntax builds the adapter), a separate known issue.<!-- recorded on the phase-4 BOARD as its own arc --> (Guarded by `LocalValueIfaceCallConversion` — slice-underlying and struct locals cast call-syntax to `fmt.Stringer`, the reflectlite shape verbatim at package scope, a no-churn local-exported-interface control, `meter`/`gauge` against one interface, identity/assert/map-key semantics output-compared vs Go — and by the converter-level `TestLocalValueIfaceCallConversion`, which pins the records that must appear, the emissions that must not move, and the interface-source position left untouched.)

**No exported adapter — the LOCAL adapter for a foreign pair.** When the defining package never
converts the pair itself (os never casts `*File` to `io.Reader`, so no record exists to
reference), the converting package records `GoImplement<os_package.File, io_package.Reader>(Pointer
= true)` **locally** and the generator emits a **local adapter class** for the foreign struct
(`internal sealed class os_FileжReader`; the `m_box` field is fully qualified). The class name is
**package-qualified** (`{pkg}_{Struct}ж{Iface}`): two same-named foreign structs adapting to one
interface otherwise compose a single colliding class — math/big records both `bytes.Reader` and
`strings.Reader` against `io.ByteScanner` (CS0102/CS0111/CS8646 ×8). The local VALUE adapters for
foreign structs qualify the same way (`syscall_ΔSignalᴠΔSignal`); a LOCAL delegate's value adapter
stays bare (`funcValueᴠValue`). `{pkg}` is the Go name as it stands in the package's class: for
`github.com/nats-io/nats.go/encoders/builtin` it is `builtin_JsonEncoderжEncoder`, though a bare use of that
package reads `Δbuiltin` (row `AdapterOfReservedNamePackage`). Forwarding decisions come from **metadata** — the compiled foreign
assembly exposes every converter and sibling-generator form as real symbols, so an extension on
`ж<T>` binds the box (`m_box.Read(p)`) and everything else binds the deref'd value
(`m_box.Value.M()`, ref extensions bind through the ref-returning `Value`). No deref-COPY fallback
is involved, so aliasing is faithful: fmt's `Fscan(os.Stdin, …)` emits
`Fscan(new os_FileжReader(os.Stdin), …)` (CS1503 ×3, the last fmt family). Guarded by
behavioral tests whose casts take a foreign pointer to an interface its declaring package never
records: `TypeAssertionSource` (`new strings_ReaderжReader(…)`) and `AliasStructToInterface`
(`new sync_MapжmapInterface(…)`) among them. `CrossPkgUser`'s `*Probe → Sampler` cast references the
library's own `CrossPkgLib.ProbeжSampler`, because the library records the pointer pairs it satisfies
([The POINTER method set records the same way](package-conversion.md#the-pointer-method-set-records-the-same-way-for-a-different-contract)).

## A generic delegate takes one value adapter over its definition
A GENERIC named func type with a method is a C# generic delegate, and its conversion to an interface goes through a
value adapter like any delegate's. go2cs-gen writes **one adapter class generic over the delegate's open
definition**, and each conversion site instantiates it at the conversion's own type arguments. go.uber.org/zap is
the shape: `anyFieldC[T]` behind `interface{ Any(string, any) Field }`, converted at many type arguments.

<!-- source: src/tests/Behavioral/GenericDelegateAdapter/main.cs.target:51-63 -->
```csharp
        c = new anyFieldCᴠAny_c<fnlib.Marshaler>(new anyFieldC<fnlib.Marshaler>(Object));
…
        c = new anyFieldCᴠAny_c<bool>(new anyFieldC<bool>(Bool));
…
        c = new anyFieldCᴠAny_c<slice<@string>>(new anyFieldC<slice<@string>>(Strings));
```

The class is `anyFieldCᴠAny_c<T>`, wrapping `anyFieldC<T>`, and it repeats the delegate's own constraints, or its
wrapped field is CS0314. Each type argument is rendered as C# names it at the site, so a qualified or nested argument
keeps its form. A class per closed instantiation composed the same bare name for each one (CS0102), and the
instantiated spelling once landed inside the identifier itself (`anyFieldC<bool>ᴠAny_c`, CS1526).

- A LOCAL delegate folds every closed record of the pair into the one class, as a generic struct's value partial
  does. A conversion inside a generic function records the definition, `GoImplement(typeof(anyFieldC<>), …)`, and
  instantiates the class at the function's own type parameter.
- A generic interface keeps its argument list out of the class name, since the class carries the delegate's type
  parameters. When the interface takes the delegate's own type parameters, in order (`valueFunc[T](fn)` returned as
  `Value[T]` inside a generic function), both sides are recorded by definition,
  `GoImplement(typeof(valueFunc<>), typeof(Value<>))`, and go2cs-gen builds `valueFuncᴠValue<T> : Value<T>` by
  constructing the interface over the delegate's parameters position by position:
  <!-- source: src/tests/Behavioral/GenericDelegateGenericIface/main.cs.target:15-17 -->
  ```csharp
  public static Value<T> Func<T>(Func<T> fn) {
      return new valueFuncᴠValue<T>((fn is {} fnᴛ1 ? new valueFunc<T>(fnᴛ1) : null));
  }
  ```
  Swapped parameters are recorded too, with the position each interface argument takes (`swapFunc[K, E]` as
  `Pair[E, K]` records `InterfaceArguments = new[] { 1, 0 }` and builds `swapFuncᴠPair<K, E> : Pair<E, K>`; see
  [the definition record](generic-constraints.md#a-conversion-at-a-generic-types-own-type-parameters-is-recorded-by-the-types-definition)).
  An argument that is not one of the delegate's parameters (`listFunc[T]` returned as `Value[[]T]`) gets no
  definition record.
- A FOREIGN delegate takes the generic class only from the converter's definition record,
  `GoImplement(typeof(go.GenericDelegateAdapter.fnlib_package.Handler<>), typeof(handler))`, written when every
  method the interface requires is declared without the type parameters (the rule the pointer arm's open foreign
  generic uses). The class is package-qualified like every foreign adapter, `new fnlib_Handlerᴠhandler<nint>(…)`.
- A pair whose interface names the type parameter keeps a class for its one instantiation: a local one is a closed
  carrier (`new counterᴠmain_next(…)`, recorded `Closed = true`), a foreign one keeps its closed record
  (`new fnlib_Getterᴠmain_get(…)`). Where a package converts two such instantiations to one interface, the second
  class's name takes a number (see
  [one adapter for one instantiation](generic-constraints.md#a-pair-only-its-own-type-arguments-satisfy-takes-an-adapter-of-its-own)).

Guarded by `GenericDelegateAdapter`, output-compared against Go: the zap shape with an unqualified, a qualified and a
composite type argument, a named interface, two constrained delegates, a conversion inside a generic function, a
type assertion back to the delegate, a foreign delegate at two type arguments, and both closed shapes. GenTests'
`GenericDelegateAdapterTests` reads the generated classes.
`GenericDelegateGenericIface` guards the generic-interface form, output-compared: the kube-openapi shape, a renamed
parameter, two parameters in order, a closed conversion of the same pair and a type assertion back to the delegate.

## A cross-package interface's unexported sealing marker is stubbed
Go seals an interface to its defining package with an **unexported marker method** — `ast.Expr`'s
`exprNode()`, `ast.Stmt`'s `stmtNode()`, `ast.Decl`'s `declNode()`, `text/template/parse.Node`'s
`tree()`/`writeTo()`. The method's C# implementation is an **internal** extension in the interface's
own assembly (`internal static void exprNode(this ref IndexExpr _)`), so an adapter generated where
the interface is CONSUMED — `go/internal/typeparams` casting go/ast's `*IndexExpr` to `ast.Expr`, or
`text/template` casting `*parse.RangeNode` to `parse.Node` — cannot see it: forwarding
`m_box.Value.exprNode()` is CS1061. The C# interface member itself is public (unexported Go methods
render without a modifier), so it is still *required* — dropping it is CS0535, and an *internal*
interface member cannot be implemented cross-assembly at all. Because Go never lets a sealing marker
be called from outside its package, the adapter satisfies the member with a **no-op / `default!`
stub** instead of forwarding:
<!-- illustration: not converter output -->
```csharp
void global::go.go.ast_package.Expr.exprNode() { }                       // void marker
global::go.…parse_package.Tree global::go.…parse_package.Node.tree() => default!;   // non-void marker
```
The `ImplementGenerator` flags a method as an inaccessible marker when its Go name is unexported
(`GetScope == "internal"`), its declaring assembly differs from the one the adapter is generated
into, **and the struct declares no method of that name in the current compilation**
(`MethodInfo.IsInaccessibleMarker`); a SAME-assembly impl keeps forwarding (the internal extension is
accessible there). Both the pointer (`AdapterImplTemplate`) and value (`ValueAdapterImplTemplate`)
adapters emit the stub, which `go/internal/typeparams`, `text/template` and `go/doc` need. (Guarded by
`CrossPkgLib`/`CrossPkgUser`: the sealed `Emitter` interface with an unexported `emitNode()`, a
`*Leaf` implementing it, cast to `Emitter` in the consumer assembly — CS1061 without the stub.)

That third clause exists for the white-box test model (`internal/profile`).<!-- 2026-08-09 -->
The assembly comparison is a *proxy* for "there is nothing to forward to", and it answers wrongly for
the one shape where a single Go package spans two C# assemblies: an **INTERNAL (white-box) test
package**. `internal/profile`'s `proto_test.go` is `package profile` — it declares `packedInts` and
its `encode`/`decoder` methods for the production package's own unexported `message` interface. Same
Go package, different C# assembly, and genuinely reachable, because the test model mints an
`InternalsVisibleTo` grant for exactly this. Stubbing there is worse than a compile error: the
adapter COMPILES and *silently does nothing*, so `marshal(source)` would return an empty buffer and
`unmarshal` decode nothing, with no diagnostic at any layer. Requiring the absence of a local
implementation — the struct's own value/ref extensions plus its direct-`ж` primaries — leaves every
genuine marker stubbed unchanged, because a FOREIGN struct never declares the sealing method (Go
forbids implementing another package's unexported method at all, so a `[GoImplement]` record naming
an unexported interface method can only come from a struct in that same Go package). The guard is
`internal/profile`'s own converted test suite: the shape needs a white-box test package, which the behavioral
corpus has no way to express.

The white-box model needs a SECOND extension of the same clause (crypto/tls).<!-- 2026-08-19 --> `internal/profile`'s
shape declares the STRUCT in the test compilation, so the
local-implementation evidence — gathered from the struct's own declaration syntax — was findable
there. crypto/tls's `TestMarshalUnmarshal` is the mirror shape: the struct is a PRODUCTION type
(`*SessionState`, metadata-only in the test compilation) and only its METHODS are test-declared
(handshake_messages_test.go's `marshal`/`unmarshal`, the sole source of its `handshakeMessage`
satisfaction — Go lets a package's test files add methods to its production types). With no local
declaration syntax the evidence set would be EMPTY, both members would classify as markers, and the
identical silent stub would answer `marshal` with an empty buffer and a nil error ("failed to
unmarshal", with no diagnostic). The evidence therefore also covers the friend bridge's
extensions by receiver simple name, in BOTH receiver forms — direct-`ж`, and `ref` (which
forwards through its RecvGenerator `ж`-twin, the same routing `IsRefRecv` applies to a local
declaration). Genuine markers still stub: a foreign struct with no bridge has no such extensions
anywhere in the compilation. (Guarded by `GenTests.WhiteboxBridgeAdapterTests`, which runs the real
generator over a two-assembly model of the shape, and the ref-scan rows in
`GenTests.FriendBridgeBoxReceiverTests` — the behavioral corpus still cannot express a white-box
test package.)

The receiver simple name only PRE-FILTERS that scan. It is read without type arguments, so a generic
struct's `this ж<Cache<K, V>>` passes, and a receiver spelled through a using alias of another name
(`using Chain = …poolChain;` with `this ж<Chain>`) passes when that alias is in scope there: the
method's file declares it, or any file declares it as a global using, which is how the converter
writes a Go alias (`type LineReader = lineReader` in internal/runtime/cgroup's export_test.go).
Each candidate's receiver is then bound in the compilation, and the method counts only when the
bound type is the struct itself or, for a generic struct, an instantiation of its definition (its
`ж` type argument for the direct form). A struct with no local declaration can still share its
simple name with an unrelated LOCAL struct, and that struct's methods are not the foreign one's. client-go's tools/events declares its own
`EventSinkImpl` and passes typed/core/v1's `&typedv1core.EventSinkImpl{…}` as a `record.EventSink`:
read by name alone, the local `Create`/`Update`/`Patch` counted as bridge methods of the foreign
struct, the foreign arm skipped its host-static forwarding for them, and the adapter forwarded
`m_box.Create(@event)`, which C# bound to the LOCAL extension (CS1501 x3, the one root left in
P2's client-go pass 6). The friend bridge itself is unaffected: its receiver, however its file
spells it, binds to the production symbol. (Guarded by behavioral row `ForeignAdapterSameNameStruct`,
where main declares a `SinkImpl` whose `Create`, `Update` and `Self` take other parameters beside
impl's `*SinkImpl` converted to `api.Sink`, and by the same-name rows in
`GenTests.FriendBridgeBoxReceiverTests`, which bind declared receiver types.) A GENERIC foreign struct
beside a same-named local generic struct of the same arity is kept apart one step earlier: the
generator's lookup of the struct's declaration, given the package-qualified name a symbol displays
(`go.impl_package.Box<int>`), now matches only a declaration in that package, so it misses main's
`Box<T>` and sends the foreign struct to the foreign arm as a non-generic one already goes; an
unqualified or alias-qualified spelling, the converter's own, keeps the name and arity match.
(Guarded by the same row's generic pair, impl's `Box[T]` with `Create`, `Update` and `Self` beside
main's `Box[T]` whose same-named methods take other parameters, and by the generic, alias and
qualified-lookup tests in `GenTests.FriendBridgeBoxReceiverTests`.)<!-- 2026-12-17, follow-up seat
claude/p2-generic-same-name-adapter (COORD 20261217T152621Z: SF1, NIT 2 and NOTE 3 of the A-review):
FindStructDeclaration's base-name + arity fallback in GeneratorExecutionContextExtensions.cs ignored
the package (the reviewer's probe FB1 emitted BoxжSink<T> over main's ж<Box<T>>); the prefilter's
GetSimpleName kept type arguments, so a generic receiver never reached IsReceiverTypeOf; an aliased
receiver of another name never passed the prefilter. Row red at 78629cbad4: CS0246 x2, CS1501,
CS1929. Fold (COORD 20261217T191147Z): the alias check read only the method's own file, though the
converter writes an alias as a global using in its declaring file; and a verbatim generic name
(`@event<int>`) kept its @ against a symbol Name that has none. std census of in-package _test.go
methods whose receiver is an alias: 2, both in internal/runtime/cgroup, beside their alias. -->
<!-- 2026-12-17, seat
claude/p2-foreign-adapter-same-name: GetBoxReceiverMethodNamesBySimpleName and
GetRefReceiverMethodNamesBySimpleName took a simple name until this seat; their doc comment said a
same-simple-named local type "cannot be the one found", which this shape refutes. Measured at the
P2 pass-6 merge 0e7b4fdab3: client-go 644 of 645 compiled, tools/events the 645th. -->


### …so the DECLARING package must own the adapter, and its speculative record carves out for it

The stub above rests on one sentence — *"Go never lets a sealing marker be called from outside its
package"* — which is true and is not the whole rule. The marker cannot be called from outside; it is
called **inside**, on a value the consumer boxed, which is the entire reason a sealing interface has
unexported members in the first place. `(*parse.Tree).ErrorContext(n Node)` opens with
`tree := n.tree()`; `html/template` boxes an `&n.BranchNode` into that `Node`. Nothing in
html/template can call `tree()` — and nothing has to, because `parse` does it for them. A stubbed
`tree()` answers `default!` there, `ErrorContext` then substitutes its own receiver, and at
html/template's `(*parse.Tree)(nil).ErrorContext(e.Node)` call site that receiver is also nil, so
`~tree` nil-dereferences. html/template's `TestErrors` is where that surfaces, three packages from the
missing record.<!-- 2026-08-20 -->

So the stub is a **last resort, not a design**, and it must be unreachable for any pair that can be
realized properly. It can always be realized in ONE assembly: Go scopes an interface with an
unexported method to its declaring package, so every type that will ever implement it is declared
there, and the declaring assembly's own adapter forwards the marker natively (its extension is
`internal`, and that is the assembly it is internal to). A consumer then references the exported
`pkg.TжIface` through the existing foreign-adapter-exists arm and mints nothing. That is what
[`recordSamePackageImplements`](package-conversion.md#a-package-records-the-pairs-it-satisfies-not-only-the-ones-it-witnesses) already
does for the pairs a package satisfies but never witnesses, and the carve-out below keeps it from
withholding this one.

The gate that would withhold it is `generatorCanForwardPointerMethodSet`, which demands every interface method
resolve DIRECTLY on the type (no promotion at all), on the stated reasoning that *"withholding a
speculative record is always safe, because the consumer keeps the local adapter it had before"*. That
sentence is true of an all-exported interface and **false of a sealed one**, where the local adapter
is not a fallback but an adapter that cannot work. `*parse.BranchNode` is exactly the shape: it
implements `Node`, but `Type()` and `Position()` are promoted from its embedded `NodeType`/`Pos`, so
the strict gate refuses — and `parse` never casts a `*BranchNode` itself (it casts the
`If`/`Range`/`With` wrappers), so nothing demands the record either.

The carve-out is therefore keyed on the interface, not on the type: **when the interface carries an
unexported method, the pointer record falls back to the VALUE form's depth-2 bound instead of being
withheld.** It stays bounded — a promotion deeper than one embed hop is still refused — and the shape the strict gate
was written for (a speculative record whose promoted member
resolves through the wrong embedded POINTER hop, `StructPointerPromotionWithInterface`'s
`MyCustomError`) is an all-exported interface that never reaches the arm. Corpus footprint at
`text/template/parse`: one line, `[assembly: GoImplement<BranchNode, Node>(Pointer = true)]`.

What remains stubbed is what should be: a pair the declaring package genuinely cannot realize
(promotion deeper than one hop, a generic, an unexported target) would still mint a consumer-local
adapter whose marker is a stub, silently. **A census of the standard library finds no such
pair**: no `ImplementGenerator` adapter a whole-stdlib reconvert generated carried a `=> default!` or
empty-body member.<!-- measured at the time: 0 of 1,307 generated adapters --> The shape stays reachable — it is what to
suspect when a
sealed interface's member answers a plausible zero — but it has no instance today.

Guarded by `CrossPkgLib`/`CrossPkgUser`, extended for this: `Emitter` gains a VALUE-returning sealed
member `nodeTag() string` and the lib gains `DescribeEmitter(e Emitter)`, the `ErrorContext` shape —
a declaring-package reader of the sealed member, on a value the consumer boxed. `*Leaf` (whole method
set declared directly, so its record was never withheld) is the control and reads `leaf/lf` either
way; `*Branch` (Emit promoted through its `EmitBase` embed) reads `branch/brn`, and **`branch/`** with
the carve-out neutered.

## A dynamic interface's runtime conversion class re-escapes a keyword method name
An anonymous or type-asserted interface is lifted to a `/*dyn*/` partial interface (see
[Anonymous interfaces used as an adapter target](#anonymous-interfaces-used-as-an-adapter-target-are-lifted-package-wide)),
and `go2cs-gen` emits its **runtime duck-typing shell** beside it (`InterfaceShellEmitter`; see
*Every eligible interface carries runtime duck-typing shells* above) — `ΔI<ΔTTarget> : I`, which binds
each interface method to the target's receiver methods at run time (the fallback for a duck-typed
assertion no compile-time adapter resolves). When such a dynamic interface **embeds** an
interface carrying an unexported *sealing* method whose name is a C# reserved keyword — internal/testenv's
`interface{ testing.TB; Deadline() (time.Time, bool) }`, where `testing.TB` has `private()` — that name
must be `@`-escaped in the generated class. The converter already escapes it in the interface itself
(`void @private();`), but the sealing method reaches the shell through the base-interface walk
(`interfaceSymbol.AllInterfaces`), and a symbol name read from Roslyn (`IMethodSymbol.Name`) arrives
**UNescaped** — unlike a syntax `Identifier.Text`. Emitting it raw yields `void private()`; that
syntax error corrupts the class body, and because the class is nested
inside the `public static partial class …_package` container the parse recovery ejects every subsequent
operator into the *static* container — **CS0715** ("static classes cannot contain user-defined operators")
×25 plus a **CS0246** cascade (~54): 84 errors from one keyword method. (The nesting itself is legal — a
non-static class nested in a static class holds instance members and operators fine, as every non-keyword
dynamic interface proves; only the broken body triggers the eject.)

The shell re-escapes the name only where it is emitted as its own identifier token — the method
declaration (`MethodInfo.GetSignature`). The static constructor hands the binder the BARE name as a
string literal, not through `nameof(...)`, because reflection's `Name` is the bare form. The
compound delegate/field names (`{Name}ByPtr`, `s_{Name}ByPtr`) stay on the raw name: a keyword + suffix
is never itself a keyword, and `@` cannot appear mid-token. `EscapeCsKeyword` is a no-op for every
non-keyword method, so all other dynamic-interface output is byte-identical. Emitted form:
<!-- illustration: not converter output — condensed from InterfaceShellEmitter's generic shell; the
retired conversion class it replaced (InterfaceTypeTemplate, before 2026-07-25) bound through
`targetType.GetExtensionMethod(nameof(@private))` and re-escaped the name inside `nameof` too. -->
```csharp
internal sealed class ΔcommandContext_type<ΔTTarget> : commandContext_type, IInterfaceAdapter
{
    private delegate void privateByPtr(ж<ΔTTarget> targetʗ);              // compound name — raw
    public void @private() { … }                                         // declaration — escaped
    // static constructor:
    global::go.AdapterBinder.ResolveReceiverMethods(typeof(ΔTTarget), "private", out byPtrᴛ, out byValᴛ);   // bare
}
```
internal/testenv has this shape.<!-- its only errors were this one method's cascade at the time --> Guarded by the
`DynamicInterfaceKeywordMethod` behavioral test — a named `TB` interface with a `private()` sealing
method, embedded in a type-assertion's anonymous interface so the lifted `/*dyn*/` target's
shell must implement the escaped `@private()`; it does not compile without the escape.

Where go2cs-gen looks such a method up by name, it asks with the bare one: the members of an embedded interface come from
symbols, the methods of a record from syntax. A `sealed()` promoted from an embedded interface was looked up as `@sealed`,
not found, and called on the struct's own box (CS1929). Same row, promoted.go.<!-- J147, 2026-12-24 -->

The same question decides whether a pointer adapter can forward another package's unexported method at all. It can where Go
selects the method from an embedded interface, whose C# field is public, at whatever depth below the other package's structs
it lies (`struct{ *lib.HoldsPointer }` over `HoldsPointer struct{ *Holds }` over `Holds struct{ Gate }`). Asked with the escaped
name, or below the first level, the answer was no, and the adapter gave the zero value. Same row, behind.go.<!-- P3's finding,
2026-12-24; the depth was wrong for every name, not only a keyword -->

## A keyword-named type's interface adapters escape declarations and compose class names unescaped
A Go **type** whose name is a C# reserved keyword (`type fixed struct{…}`, `type lock interface{…}`) is
`@`-escaped by the converter everywhere it stands as its own identifier token (`partial struct
@fixed`, `ж<@fixed>`, `@lock l = f`). Two other name paths must handle such types too:

1. **`ImplementGenerator`'s emitted type positions.** A LOCAL struct's name reaches the generator as a
   bare Roslyn SYMBOL name — UNescaped, unlike display strings (`ToDisplayString()` uses
   `CSharpErrorMessageFormat`, which escapes, so `go.main_package.@lock` arrives correct). Emitting the
   raw name would produce `partial struct fixed : sizer` — which the C# parser reads as a *fixed-size-buffer*
   declaration, ejecting mangled members into the static `…_package` container (**CS0708**
   `'main_package.'` "cannot declare instance members in a static class" plus a CS1642/CS1663/CS7092
   buffer cascade) — and the same raw name inside the pointer adapter's `ж<fixed>`. The generator
   applies `EscapeCsKeyword` at those emission sites (`InterfaceImplTemplate.StructName`, the pointer
   adapter's wrapped `StructName`, and the value-embed hop's class qualifier); it is a no-op for every
   non-keyword name.

2. **Adapter class-name composition, BOTH sides.** `@` is only legal at the START of a C# identifier
   token, so a keyword part cannot carry its marker into a composed adapter name: `new @fixedж@lock(Ꮡf)`
   would lex as TWO tokens (`@fixedж` + `@lock` — CS1526). Both composers build from UNESCAPED simple
   names — the converter's `adapterTypeRef`/`valueAdapterTypeRef` via
   `stripSanitizationMarkers` (which also clears a pre-qualified `os_@fixed`-style interior marker), and
   the generator's `AdapterName` compositions via `GetUnsanitizedIdentifier` — producing
   `fixedжlock`/`fixedᴠlock`. The composed name always contains the `ж`/`ᴠ` infix or a package prefix,
   so it is never itself a keyword and needs no marker (the same rule the keyword-method compound names
   above rely on: a keyword + suffix is never a keyword).

Emitted form (from the `KeywordNamedTypes` goldens and its generated adapters):
At a cast site the converter composes the adapter's name, with no marker:

<!-- source: src/tests/Behavioral/KeywordNamedTypes/main.cs.target:122-128 -->
```csharp
sizer p = new fixedжsizer(Ꮡf);
…
@lock lp = new fixedжlock(Ꮡf);
```

The generated value form escapes the declaration, and the adapter escapes each reference to the type:

<!-- illustration: not converter output -->
```csharp
partial struct @fixed : global::go.main_package.@lock   // generator value-form — escaped declaration

internal sealed class fixedжlock : global::go.main_package.@lock, IжAdapter
{
    private readonly ж<@fixed> m_box;                   // escaped type reference
```
`TypeGenerator` and `RecvGenerator` need nothing — they read syntax `Identifier.Text`, which
keeps the `@fixed` spelling. Guarded by the `KeywordNamedTypes` behavioral test: struct `fixed` value-
and pointer-implementing `sizer` plus a keyword-named interface `lock`, with a pointer-receiver `grow`
exercising the RecvGenerator ж-twin on the keyword-named receiver.

## An interface member's keyword-named PARAMETERS escape in every generated implementation

The same symbol-vs-syntax asymmetry reaches parameter NAMES. `sync.Map`'s

```go
func (m *Map) CompareAndSwap(key, old, new any) (swapped bool)
```

is emitted by the converter with the keyword escaped (`any @new`), but `ImplementGenerator` re-reads
the members off the interface SYMBOL when it realizes a `[GoImplement]` record, and
`IParameterSymbol.Name` — like `IMethodSymbol.Name` above — arrives with the escape stripped. Every
template renders that name straight into a declaration and a forwarding call, so an unescaped name
would emit `object new`, which does not lex as a parameter; Roslyn's recovery reports **CS0501** ("must declare a body
because it is not marked abstract, extern, or partial") on
the enclosing member — three of them in sync's converted test build, one per type implementing the
test's `mapInterface`.

The three symbol→`MethodInfo` projections (the interface-adapter path, the struct-adapter/explicit-impl
path, and `MethodInfo`'s own `IMethodSymbol` overload) share one tuple construction, the
`ToParameterInfos` extension, which applies the escape; it also carries the
`in`/`ref`/`out` prefix the two adapter paths need (an explicit implementation must reproduce the
ref-kind or it matches no member, CS0539). `EscapeCsKeyword` is a no-op for every non-keyword and for
an already-escaped name, so all other generated output is byte-identical:

<!-- illustration: not converter output -->
```csharp
bool global::go.sync_test_package.mapInterface.CompareAndSwap(object key, object old, object @new)
    => m_box.CompareAndSwap(key, old, @new);
```

Guarded by the `SymbolParameterInfoTests` GenTests cases (name escaping, ref-kind composition, and a
parse assertion on the rendered declaration + forwarding call — the failure is a *parse* failure, so
the string compare alone would not pin it) and by the `InterfaceKeywordParamNames` behavioral test,
which drives BOTH realization shapes — a pointer-receiver implementation (the `ж<T>` adapter) and a
value-receiver one — through an interface whose members declare `new`, `lock`, `base` and `event`
parameters, values vs Go.

## A keyword-named addressed global's heap-box field strips the escape after the Ꮡ prefix
An address-taken package-level var is backed by a heap-box FIELD plus a ref-returning property
(`writeAddressedGlobalDecl`). A keyword-named such global (`var null = json.RawMessage([]byte("null"))`,
net/rpc/jsonrpc) arrives keyword-escaped (`@null`), and composing the box as `Ꮡ` + `@null` places the
escape INTERIOR to the identifier token — `Ꮡ@null` lexes as two tokens (a whole-file syntax cascade).
The `Ꮡ` prefix already de-keywords the composed name (the keyword + affix rule the adapter compositions
above rely on), so the field declaration strips the escape — matching every `&null` use site, which
already composes `Ꮡnull` through `boxBaseName`. The var's own property keeps its escape (`@null`), and a
use site reads the box:
<!-- source: src/tests/Behavioral/HeapKeywordVar/main.cs.target:9-10, 40 -->
```csharp
internal static readonly ж<slice<byte>> Ꮡnull = new StaticBox<slice<byte>>(slice<byte>("null"u8));
internal static ref slice<byte> @null => ref ((StaticBox<slice<byte>>)Ꮡnull).ValueSlot;
…
    var p = Ꮡnull;
```
A pointer to a part of such a variable goes through the same box: `&params[1]` is `Ꮡparams.at<nint>(1)`, `&lock.n` is
`Ꮡlock.Ꮡn`. Guarded by `HeapKeywordVar` (a package-level `var null` written through its pointer and read back both
ways; `packagevars.go`: fields, elements and pointer methods of six such variables), alongside its existing
keyword-named LOCAL coverage.

**A box keeps the class in front of it.** A function that also declares a local of the variable's name spells the
variable with its class, `main_package.conf`, and its box `main_package.Ꮡconf`. `globalBoxName` writes both rules.
Guarded by `GlobalShadowedByLocal` (`boxes.go`).

## A foreign struct's promoted method forwards through its value embed
When the adapter's struct is FOREIGN (defined in another assembly) it binds forwarding from METADATA
(the boxBound / refBound scan above); a member neither on its box nor a ref-static falls to
`m_box.Value.M()`. But an interface member the foreign struct PROMOTES through a VALUE-embedded field
has no extension on the struct's OWN package class, so `m_box.Value.M()` is CS1929 — `text/template`
casting `*parse.RangeNode` to `parse.Node`, where `RangeNode` embeds `BranchNode` and the exported
`String` lives on `BranchNode`, not `RangeNode`. The generator discovers the foreign struct's
value embeds from metadata (`GetForeignValueEmbeds`: a member whose name equals its type's simple
name) and, for a still-unbound member the embed's package class declares as a public value/ref-receiver
extension (`GetForeignValueReceiverMethods`), forwards through the embed's package-class STATIC:
<!-- illustration: not converter output -->
```csharp
global::go.@string global::go.…parse_package.Stringer.String() =>
    global::go.…parse_package.String(ref m_box.Value.BranchNode);
```
The static form is required because the embed's namespace is not imported in the adapter file (only
`using go;`), so an instance-form `m_box.Value.BranchNode.String()` cannot resolve the extension —
exactly as the foreign struct's own extensions route through `staticClass`. The receiver argument
carries the extension's ref-kind (`ref`/`in`/value). Rerouting is gated to a genuinely promoted member
(the struct binds it neither directly nor via a box/ref hop), so a struct that declares the method
itself is unaffected.<!-- cleared text/template's last CS1929 at the time --> (Guarded by `CrossPkgLib`/`CrossPkgUser`:
`*Branch`, which promotes the exported `Emit` through its `EmitBase` value embed, cast to `Emitter` —
CS1929 without the reroute.)

## A promoted box-receiver method through an UNEXPORTED value embed is called cross-package via a public forwarder
An EXPORTED, pointer-receiver method that takes the address of a receiver field is emitted as a
**direct-ж (box-receiver) primary** `M(this ж<T> …)`. When such a method is *promoted* through an
**unexported** VALUE embed — `testing.T.Errorf`, promoted from the embedded `common` (`type T struct{
common; … }`), or go/types' `TypeName`/`Var`/`Func`, which embed `object` — an IN-PACKAGE caller
renders the descent through the embed's box-field accessor (see
[Promoted pointer methods descend multi-hop value-embed chains](struct-embedding.md#promoted-pointer-methods-descend-multi-hop-value-embed-chains)).
Go's `testing.T` is the archetype; go2cs's own `testing` package is
hand-written, so the samples below show the shape that a converted package of that form takes:
<!-- illustration: not converter output -->
```csharp
Ꮡt.of(testing.T.Ꮡcommon).Errorf("…"u8, …);   // in-package
```
`Ꮡcommon` is the `TypeGenerator`'s `FieldReferences` box accessor for the embed, and — matching the
embed's unexportedness — it is `internal`. So a caller in **another package/assembly** (crypto/internal/
cryptotest, testing/slogtest, x/net/nettest, go/internal/gcimporter) cannot see it: a cross-assembly
reference to an `internal` member reads as **CS0117** ("`testing_package.T` does not contain a definition
for `Ꮡcommon`"), not CS0122. Every path through the unexported embed (`common`, `Ꮡcommon`, its promoted
members) is `internal`, so no converter-only descent can reach it. The resolution is two-sided:

- **`go2cs-gen` (`StructTypeTemplate`)** — for a direct, non-generic **VALUE embed**, harvest
  the embed's box-receiver primaries (`GetBoxReceiverExtensionMethods`, collected for VALUE and
  POINTER embeds alike) and, for each **exported** one, emit a single box-only shim (`IsValueEmbedBoxRecv`) that
  performs the descent internally, where the `internal` accessor is reachable:
  <!-- illustration: not converter output -->
  ```csharp
  public static void Errorf(this ж<T> Ꮡtarget, @string format, params variadic<object> argsʗp)
      => Ꮡtarget.of(T.Ꮡcommon).Errorf(format, argsʗp);
  ```
  No `this ref T` overload (a box receiver cannot bind on a value). The shim scope is the shared
  `methodScope` — the STRUCT's exportedness, downgraded for a non-public return type — so it is `public`
  only for an exported method on an EXPORTED struct returning void/public (the genuinely reachable case),
  and `internal` on an UNEXPORTED enclosing struct (context's `afterFuncCtx`, reflect's
  `structTypeUncommon`), whose `ж<T>` receiver is itself internal — a `public` shim there is CS0051. It is
  gated to an exported promoted method (an unexported one is never reachable across packages, so it needs
  no shim; its in-package callers keep the inline descent). The value embed is discriminated by
  `!promotedStructType.Contains("<")` (a plain value embed's type name never carries `<`, whereas the
  pointer-box form `ж<…>` and generic embeds do) — a more robust test than the `@`-keyword-escaped
  `pointerEmbedTypeNames` membership, whose `ж<@file>`-shaped names mismatch and would mis-fire the shim
  onto os.File's `*file` POINTER embed (a stray `File.Ꮡfile.Value`, CS0119). The embed's own **exportedness is
  NOT part of that discrimination** — Go's promotion rule has no exportedness clause; see
  *A value embed promotes its pointer-receiver methods into the outer POINTER method set* below for why
  the narrower gate silently truncated a Go method set rather than merely skipping an unreachable shim.
- **the converter (`convSelectorExpr`)** — when the promoted-method descent is reached through an
  unexported embed of a FOREIGN package (single hop), it drops the inaccessible `.of(…)` view and calls
  the promoted method DIRECTLY on the receiver box, binding the public shim:
  <!-- illustration: not converter output -->
  ```csharp
  Ꮡt.Errorf("…"u8, …);   // cross-package (Ꮡt for a deref'd param, tΔ1 for a lambda box param)
  ```
  The box is recovered from the first-hop `&embed`-address the `&`-machinery already computes (the text
  before its last `.of(`), so it is correct for every receiver kind without re-deriving it.

**The same rule holds when the chain starts at a POINTER embed.** client-go's typed `events` embeds
`*gentype.ClientWithListAndApply[…]`, which embeds the unexported `alsoLister[T, L]` by value, and calls the
pointer-receiver `List` promoted from it. The pointer embed's value already is the box of its type, so for a
pointer-receiver method the converter calls the method on that field whenever any later hop is an unexported
embed of a foreign package, and the foreign package's own descent shim does the rest; an exported tail keeps the
`.of(…)` view:
<!-- source: src/tests/Behavioral/PromotedPointerEmbedUnexportedTail/main.cs.target:116-120, 136-143 -->
```csharp
    e.Client.Add((@string)"pod-a");
    e.Client.Add((@string)"node-b");
    e.Client.Add((@string)"pod-c");
    var evalᴛ1 = e.Client.Count();
    var evalᴛ2 = e.Client.List();
…
    var d = new deepHolder(Ꮡ(new lib.Deep()));
    d.Deep.Bump();
    d.Deep.Bump();
    fmt.Println(d.Deep.Bump());

    var o = new openHolder(Ꮡ(new lib.Open()));
    o.Open.of(lib.Open.ᏑTally).Plus(2);
    fmt.Println(o.Open.of(lib.Open.ᏑTally).Plus(3));
```
Before, each tail hop was spelled `.of(<Owner>.Ꮡ<field>)` (`e.Client.of(lib.Client<@string>.Ꮡlister).List()`),
which names the foreign assembly's `internal` field reference: CS0117 (and CS0122 for a hop through an
unexported type such as `lib.mid`).

A **value-receiver** method promoted the same way spells its path explicitly, and the path ends before the
first hop that is an unexported embed of a foreign package: that field is `internal` in C#, and the struct
holding it is declared in the field's own package, which forwards the method on it. The same holds through a
value embed, a third package and a local pointer embed. A method value copies the struct the path ends at,
which copies the embed the method is declared on, as Go's binding does:
<!-- source: src/tests/Behavioral/PromotedPointerEmbedUnexportedTail/main.cs.target:160-163 -->
```csharp
    var recvʗ2 = p.Plain.Value;
    var read = [GoWrapper("counter.Read-fm", "PromotedPointerEmbedUnexportedTail/lib")] () => recvʗ2.Read();
    p.Plain.Bump();
    fmt.Println(p.Plain.Value.Read(), vh.Plain.Read(), oh.Outer.Value.Inner.Read(), th.Third.Value.Shell.Peek(), lh.local.Value.Plain.Read(), read(), ((Func<plainHolder, nint>)((p0) => p0.Plain.Value.Read()))(p));
```
Before, the path named the hidden field (`p.Plain.Value.counter.Read()`, `var recvʗ1 = p.Plain.Value.counter;`):
CS0122.

Where a POINTER lies beyond that hop, a copy of the struct would share the value Go copies, so the path cannot
end there. When the next hop is an exported field that Go promotes onto that struct, the path names it from the
struct and skips the hidden hop (`ch.Total` through `Chain{ link }`, `link{ *Tally }`):
<!-- source: src/tests/Behavioral/PromotedPointerEmbedUnexportedTail/main.cs.target:170-171 -->
```csharp
    var recvʗ3 = ch.Chain.Value.Tally.Value;
    var cht = [GoWrapper("Tally.Total-fm", "PromotedPointerEmbedUnexportedTail/lib")] () => recvʗ3.Total();
```
Before, it was `ch.Chain.Value.link.Tally.Value`: CS0122. When the value the method is declared on lies past
the hidden embed itself (`pi.Read` through `PtrIn{ *counter }`), golib takes Go's copy:
[`builtin.boundEmbed`](struct-embedding.md#a-bound-method-below-an-embed-of-another-package-is-bound-on-the-struct-that-holds-it).
<!-- Seat AL2, 2026-12-16 (COORD 002741Z; ruling 011028Z: class B refuses by name for .5, since a census of std on
     three targets, std with tests, client-go and the target atlas found no site outside the row). The row was red at
     its base with CS0122 x4, at the row's three method values and its deferred call. -->
<!-- Seat AL fold, 2026-12-15 (P3 SF1, COORD 221733Z): crossPackageValuePromotion and pointerPromotedWalk end the
     walk at nameablePromotionPath's cut. The row was red at its base with CS0122 x7 and CS1929 x1. -->
<!-- Seat AL, 2026-12-15 (P2, COORD 150453Z): the census's "ptrtail" kind (P3 132359Z SHOULD 2), left
     unchanged by board pp. Census: the row 17 sites, std 0 on linux, windows and darwin, client-go v0.37.0 1
     (typed/core/v1 event_expansion.go `e.List`). The row was red at its base with CS0117 x17 and CS0122 x3. -->

(Guarded by `PromotedEmbedLib`/`PromotedEmbedUser`: `Counter` value-embeds an unexported `common` whose
exported `Add`/`Report` take `&c.sum` (box-receiver); the user package calls them on a `*Counter` local
and through a parameter, plus reads the exported `Label` field for contrast — output-compared vs Go.)

**Plain-return-type addendum — a PLAIN (non-box) promoted method returning a public builtin.** The
box-shim above covers a method emitted as a `ж<T>` primary (it takes `&receiver.field`). A method that
merely READS a field — `testing.common.Name()` (`func (c *common) Name() string { return c.name }`) — is
emitted as an ordinary `Name(this ref common)` extension, so the promotion machinery emits the usual
value + box forwarders `Name(this ref T)` / `Name(this ж<T>)` with body `target.common.Name()`. But their
scope would be downgraded by the RETURN type: `@string` (and `error`, `bool`, `nint`, … — every golib builtin)
is a PUBLIC C# type whose Go-lowercase name the name-based `GetScope` heuristic reads as unexported, so
the forwarder would be emitted `internal` and thus invisible cross-assembly. Cross-package the converter emits
the same bare `Ꮡt.Name()` (the foreign-unexported-value-embed arm fires for EVERY promoted
pointer-receiver method, not just box ones), which would then bind a same-named FOREIGN extension —
`x/net/nettest`'s `timeoutWrapper` reads `t.Name() == "…"`, and the only visible `Name` was
`flag.Name(ref flag.FlagSet)` (flag is imported by testing) → **CS1929**. `go2cs-gen` therefore keeps the
forwarder public when its return type is GENUINELY accessible: `go2cs-gen` captures the return type's ACTUAL C#
accessibility (`MethodInfo.ReturnTypeIsPublic`, computed by `IsEffectivelyPublicType` — the type and
every type argument / tuple element / array-or-pointer element is `public`, treating builtin special
types and use-site-bound type parameters as public) and, for the direct-unexported-value-embed case,
trusts it over the lowercase name (`directEmbedIsUnexportedValue && method.ReturnTypeIsPublic`):
<!-- illustration: not converter output -->
```csharp
public static @string Name(this ж<T> Ꮡtarget) { ref var target = ref Ꮡtarget.Value; return target.common.Name(); }
```
Every OTHER promotion keeps the conservative name heuristic (so no golden/compile churn), and an
UNEXPORTED enclosing struct still yields an internal forwarder (its `ж<T>` receiver is internal — a public
forwarder there is CS0051, and the rule only prevents a downgrade below the struct's own scope).<!-- greened
x/net/nettest with zero regressions; census 271 → 272/302 at the time --> (Guarded by
`PromotedValueEmbedLib`/
`PromotedValueEmbedUser`: `Widget` value-embeds an unexported `common` whose plain `Name() string` is read
in an expression cross-package, alongside an unrelated `Gadget.Name()` — the foreign same-named extension
— output-compared vs Go; CS1929 without the public forwarder.)

**Pointer-expression-receiver addendum.** The converter arm above recovers the box from the `.of(…)`
strip of the first-hop `&embed` address — which assumes the receiver has an addressable base (an
ident: a raw-box local, a deref'd param's `Ꮡx`). A pointer receiver **expression** — a type-assert or
call chain like go/internal/gcimporter's `pkg.Scope().Lookup(name).(*types.TypeName).Type()` — has no
such base: the `&`-machinery boxes a COPY (`Ꮡ(x.@object)`, no `.of(` anywhere), so the arm alone would
fall through to the spelled embed hop, `internal` cross-assembly (**CS1061**). A sub-arm recognizes a pointer-typed
receiver expression that renders as the raw box (pointer-typed and not
deref-aliased) and calls the promoted member straight on it — the box IS the receiver:
<!-- illustration: not converter output -->
```csharp
pkg.Scope().Lookup(name)._<ж<types.TypeName>>().Type();   // binds the public Type(this ж<TypeName>)
```
(Guarded by `PromotedValueEmbedExprRecv`: the promoted `Name()` called on a `map[string]any`
assert-chain receiver and on a constructor-call receiver, output-compared vs Go; CS1061 without the
fix.)

## A method promoted through another package's UNEXPORTED embedded interface binds the struct's own member

github.com/ugorji/go/codec declares `type Decoder struct{ decoderI }`, whose exported `Decode` comes from an unexported
embedded interface, and gin's msgpack binding calls `codec.NewDecoderString(s).Decode(obj)`. A call through an
embedded interface hops through the field (`x.decoderI.Decode(obj)`), but the field is unexported, so it is internal
to the declaring package's assembly and the hop does not bind from another package (CS0122). go2cs-gen already
implements the embedded interface on the struct, with a public member per method that forwards to the field, so
from another package the call names the struct's own member, which forwards to the same field:

<!-- source: src/tests/Behavioral/PromotedThroughHiddenEmbed/main.cs.target:10 -->
```csharp
    var err = (~codec.NewDecoderString(s)).Decode(obj); if (err != nil) {
```

The same holds in three other places that named the field:

- A method value, `decode := d.Decode`, binds over the struct value, whose copy carries the interface value Go saves when it
  makes the method value. Go panics there for a nil interface, so golib reads the field first:

<!-- source: src/tests/Behavioral/PromotedThroughHiddenEmbed/main.cs.target:31 -->
```csharp
    var decode = builtin.nonnilEmbed(d.Value, "decoderI").Decode;
```

- A value adapter, when the struct meets an interface of the calling package, forwards to `m_value.Decode(v)`.
  go2cs-gen asks the compilation whether the field is accessible rather than reading its Go name.
- Within the declaring package, the field is reachable and the hop is kept.

The hidden field need not be the interface itself. In `type Handle struct{ decHolder }` with
`type decHolder struct{ decoderI }`, the first hop is already internal, and every field past it is out of reach too.
go2cs-gen gives `Handle` a member for each method promoted through `decHolder`, so the emission stops at the FIRST
hidden field and names the method on the struct it stops at. A call and a method value both name `Handle`'s own member:

<!-- source: src/tests/Behavioral/PromotedThroughHiddenEmbed/main.cs.target:55 -->
```csharp
        var err = (~h).Decode(Ꮡy); if (err != nil) {
```

A call takes that form only when the interface's own field is hidden as well. An exported interface below a hidden
struct embed (`Wrapper{inner{shapes.Addrer}}`) is the struct's method-set entry, which binds on the pointer, and the
call keeps its emission.
<!-- G, 2026-12-15, the deeper path: P3's SF1 on the seat's cure read (probe P3G9), a method value that emitted
     `o.Value.inner.Decode` (CS0122) because the walk trimmed only its last field; the call form had the same gap,
     `h.Decode` on the box (CS1061). Red at 9681016df4 on the row's methodValuesTwoHops arm: CS0122 x2 and CS1061 x1.
     A std census with tests (windows, linux, darwin) finds 0 such selections. The first cut of the call arm took
     every deep path that STARTS hidden; behavioral CNR moved SameNameDeepGen and SameNameDeepInterfaceEmbed
     (`p.LocalAddr()` to `(~p).LocalAddr()`, both of which bind), so the arm was narrowed to an interface field
     hidden too, and both goldens are byte-identical to base again. -->
<!-- G, 2026-12-15, atlas class #9 (claude/g-atlas-hops), with P3's SF2 (the method value) on the shape read.
     Measured at base 79fc3d21bb (base converter and base go2cs-gen) on the row as committed; the red-arm counts are
     in the BOARD entry for the seat. gin's CS0029 at binding/msgpack.cs was a follow-on of its CS0122 (H's
     reading). -->
Guarded by: `PromotedThroughHiddenEmbed` (gin's two call shapes, a pointer variable, a value copy, a method value
on a value and on a pointer, a method value passed as an argument, and the struct as the calling package's
interface by pointer and by value; through `Handle{decHolder{decoderI}}`, a call, method values through a pointer and
over a value copy, and the struct as the calling package's interface; values vs Go).

The struct the walk stops at may be EXPORTED, embedded by a struct of the calling package:
`type Outer struct{ lib.Handle }` over lib's `Handle{holder}` and `holder{decoderI}`. `Outer` reaches `Handle`, so
every emission walks that far and names `Handle`'s own member: a call and a method value, on a value or through a
pointer, and a method expression.

<!-- source: src/tests/Behavioral/PromotedThroughExportedForeignEmbed/main.cs.target:264 -->
```csharp
    fmt.Println(o.Value.Handle.Decode(), ov.Handle.Decode(), o.Value.Handle.N(), ov.Handle.N());
```

Nor does `Outer`'s own implementation record name lib's `decoderI`: the converter records an embedded interface for
the struct only when the calling package can name it, so `Outer` meets lib's exported `Decoder` through its
`[GoImplement]` record for `Decoder`. go2cs-gen forwards both of `Outer`'s adapters to `Handle`'s member, and walks
embeds as the converter's call site does: into a struct of the calling package (`type Wrap struct{ Outer }`
forwards to `this.Outer.Handle.Decode()`), through each of several embeds (`struct{ lib.Handle; lib.Hidden }`
forwards `Decode` to `Handle` and `Name` to `Hidden`), through a pointer embed by its box
(`type W2 struct{ PtrOuter }` over `PtrOuter{*lib.Handle}` forwards to `this.PtrOuter.Handle.Value.Decode()`), and
never past the foreign struct.
The pointer form forwards to the same member on `m_box.Value`, skipping an interface field of the embed that this
assembly cannot reach. `type H struct{ lib.Hidden }` over `Hidden{namer}` is the same shape one level shallower.

`Handle`'s member sits at least one depth below `Handle`, behind fields the calling assembly cannot see, so the walk
looks one level past the foreign struct before it forwards. In `struct{ lib.Handle; L }` with `L struct{ X }`, X's
`Decode` is at depth 2 and `Handle`'s at 3, so Go calls X's, and the adapters do too. A method of the calling package
two or more levels below the foreign struct cannot be ranked against the hidden depth, and neither can a second
foreign struct's member, at the same level or further down. The converter knows Go's selection, and where the walk cannot
rank it writes the struct a forwarder of its own, marked with its depth (`unwrittenPromotions.go`); the record calls that
one, or a method the struct declares itself. A struct with neither, converted by an older go2cs, is refused with GO2CS0003
rather than guessed at
(see [Known issues](../KnownIssues.md#a-method-promoted-behind-another-packages-hidden-fields-beside-a-deeper-local-one-is-refused)).
The walk reads each embed by its resolved type, so a generic embed (`struct{ lib.Handle; Gn[int] }` with
`Gn[T] struct{ X }`) and an alias embed (`L6 struct{ XA }` with `XA = X`) rank the same way. A forward that assumes
the struct's only value embed holds the member does not apply when a generic embed sits beside it.
<!-- G, 2026-12-16, P3's SF1 close-check NOTE1, and the NOTE4 subagent read's FINDING 2 (`H{lib.Hidden}`). At the
     base converter the row's package_info names lib's hidden interfaces in three Promoted records, CS0122. The
     Wrap and Both arms are the NOTE1 review's SF-1 and SF-2: go2cs-gen took a single foreign value embed only,
     CS1061 and CS1929 in their adapters. Shallow and W2 are COORD's close-check of the fold (Nit A, Nit B): at the
     fold's first gen, Shallow's two adapters called Handle's Decode where Go calls X's (it built and printed the
     wrong value), and W2's two adapters failed CS1929. The refusal is COORD's ruling on the unranked case: a guess
     that built and ran wrong on a probe (a local X three embeds down beside a member five deep). GenTests
     ForeignHiddenDepthRankTests asserts it. The A3, A6 and A9 arms are COORD's close-check of fold 2: the walk read
     embeds by name and type text, skipped `Gn[int]` (generic) and `XA` (an alias, the field's type is X), and
     forwarded both adapters to Handle's member where Go calls X's (built, printed the wrong value). With the walk
     reading resolved types, A3 and A9 then failed CS1501 and CS1929: the single-value-embed forwards took the one
     embed the hop list names for the only one. NA guards those forwards' other side. -->
Guarded by: `PromotedThroughExportedForeignEmbed` (`Outer` by value and by pointer, a pointer embed, a
pointer-receiver method of the hidden struct, an exported interface below a hidden struct embed, `H{lib.Hidden}`
and its pointer embed, `Wrap{Outer}`, `struct{ lib.Handle; lib.Hidden }`, a calling-package method shallower than
the hidden one, `W2{PtrOuter}`, the same through a generic embed and an alias embed, a generic embed beside a
local struct over `Handle`, a foreign method beside a generic embed, and each struct as lib's exported interface by
value and by pointer; values vs Go), and GenTests `ForeignHiddenDepthRankTests` (the refusal, through a generic and an
alias embed too, two foreign members, the ranked cases, and a foreign member with no local rival).

## A value embed promotes its pointer-receiver methods into the outer POINTER method set
Go's rule has no exportedness clause: for `type S struct{ E; … }` embedding `E` **by value**, the method
set of `*S` contains every **pointer**-receiver method of `E`, because `&s.E` is addressable. (The method
set of a plain `S` does **not** — that half is the narrowing this subsection also has to preserve.)

The shim above is that promotion, and it is emitted for an EXPORTED embed as well as an unexported one.
Gating it on an **unexported** embed, the cross-package-reachability case it solves (`testing.T.Errorf`,
whose `Ꮡcommon` accessor is `internal`), would read as a scoping decision and look harmless: for an
EXPORTED embed the accessor is public, so the converter's own call sites descend inline and never need a
shim.

They are not the only reader. **golib reconstructs a Go method set at RUN TIME by scanning the EMITTED
extension methods** (`TypeExtensions.GetGoMethodSetCandidates`, shared by the `StructurallyImplements`
probe and `AdapterBinder`'s shell binder — see *Every eligible interface carries runtime duck-typing
shells*). So an un-emitted promotion is not a missing convenience, it is an **ABSENT Go method**: the type
stops satisfying interfaces Go says it satisfies, at every site the compile-time recorders cannot reach.

`debug/dwarf` is the reached case. Its `readType` asserts to an **anonymous** interface —

```go
typ.(interface{ Basic() *BasicType }).Basic()
```

— which the converter lifts to a package-local `partial interface readType_type /*dyn*/`. The
concrete types (`*IntType`, `*UintType`, `*CharType`, `*UcharType`, `*FloatType`, …) satisfy it **only**
through `func (b *BasicType) Basic() *BasicType` promoted from their exported `BasicType` value embed, and
the value is held as a *different* named interface (`Type`) at the assertion site — so no compile-time
witness can exist for the pair and the run-time tier is the only thing that can answer. Without the
promotion it answers MISS:

```
panic: interface conversion: interface {} is *dwarf.UintType, not dwarf.readType_type
```

The gate is the Go rule — any direct, non-generic VALUE embed promotes its box-receiver primaries —
and the shim keeps its `ж<S>`-only receiver, which is what preserves the narrowing half (a `Uint` VALUE
must still miss the same anonymous interface):

<!-- illustration: not converter output -->
```csharp
public static ж<BasicType> Basic(this ж<UintType> Ꮡtarget) => Ꮡtarget.of(UintType.ᏑBasicType).Basic();
```

The `of(…)` view is load-bearing rather than incidental: it **aliases** the embedded storage, so dwarf's
caller writing `t.Name`/`t.BitSize` through the returned `*BasicType` reaches the real field. A
copy-returning promotion would have compiled, run, and printed plausible zeros.

**Reachability addendum — the shim must also be reachable.** The collection gate makes the promotion
EXIST; it does not by itself make it bindable. The shim's scope is the shared
`methodScope`, whose return-type downgrade runs the name heuristic — and `GetSimpleName` reduces a type to
its last dotted segment, which for a Go MULTI-RETURN is `error)`. Lowercase. So the heuristic reads *every
tuple-returning* promoted method as unexported. `archive/zip` is the reached case: `Open`, promoted from
`ReadCloser`'s exported `Reader` embed, returns `(io.fs.File, error)`, and an `internal` shim cannot be
bound by the package's own test assembly, whose `ReadCloser`→`fs.FS` adapter needs it (**CS1929**). The
accurate test (`method.ReturnTypeIsPublic`, from `IsEffectivelyPublicType`, which walks tuple elements)
serves the plain-return case and also applies to `IsValueEmbedBoxRecv`, which is the *stronger* case for it — that shim
exists precisely to
be reachable across assemblies, since it performs a descent the caller cannot spell, so emitting it
`internal` defeats its own purpose. Every other promotion keeps the conservative heuristic.

Only the **collection** gate is wide. The return-type relaxation's OTHER arm
(`directEmbedIsUnexportedValue && method.ReturnTypeIsPublic`, in the plain-return addendum above) stays on
the narrow condition, because it answers a different question — a cross-package call the converter emits
as a bare `Ꮡt.M()` — which remains the unexported-embed case alone.

**Exported-method addendum — the method's NAME decides, whatever the embed's kind.**<!-- 2026-11-10, C34: the
packagejson shape of the TypeScript-Go readiness run (repro c34promotedbuiltinreturn at 4505b95021 on
claude/i7-ts-readiness-rerun); 10 of that package's 12 forwarders were internal, and its importer's eleven calls of
the promoted AsString() were CS1929. --> The paragraph above was wrong about who reaches a forwarder from another
package. A VALUE-receiver method promoted through an EXPORTED value embed is called bare there too
(`e.AsString()`, where `ExportsOrImports` embeds `JSONValue`), and that embed is neither of the two rescued kinds,
so its forwarder went `internal` for a return type spelled `@string`, `bool` or any tuple that ends in a lowercase
name. Go's rule is that an exported method of an exported struct is exported whatever it returns. So the forwarder of
an **exported** method now takes the accurate test on every embed kind, on its return type and on its parameters, and
the one demotion left is the one C# requires: a signature that names a type which is not public (CS0050, CS0051).
An unexported method's forwarder keeps the rules above.

The accurate test of this arm is `MethodInfo.ReturnTypeIsGoPublic` / `ParametersAreGoPublic`: `IsEffectivelyPublicType`
with one more reading. The converter states each type's accessibility in `package_info.cs`, and a converted type
reads as declared. A hand-written file may declare a Go type with the `GoType` attribute and no modifier; that type
reads private while a generator runs, so `ReturnTypeIsPublic` is false for `(ж<Node>, error)` in `Node`'s own
package. The Go-public flags read such a type as go2cs-gen's own part will declare it, by the rule the sibling
generators share (`Common.EffectiveScopeIsPublic`): a modifier written in source wins, and the Go export case of
the name answers for a declaration that carries none. A **generic** embed is the exception: its flags
describe the declaration's signature, whose type parameters read public, while the forwarder is written over the
embed's type arguments, which the template holds as text. There the rescue is taken only when each argument's name
reads exported, so a forwarder over `Base<hidden>` is not made public over `hidden`. (Guarded by GenTests
`PromotedForwarderScopeTests`, whose control was made to fail once without the generic guard, and by
`PromotedValueEmbedLib`/`PromotedValueEmbedUser`: the exported `Badge` embeds the exported `Meta` by value, and the
user package calls its promoted `Text() string`, `Ok() bool` and `Both() (string, bool)`, CS1929 at each before the
rule.)

**Third gate, same reasoning — the promoted METHOD's own exportedness.**<!-- 2026-08-29 --> A
`GetScope(…) == "public"` test on the **method name** would rest on the argument that "an
unexported method is never reachable across packages, so it needs no shim and its in-package callers keep
the inline descent". That is true of the **call sites** and false of the **method set** — the identical
distinction the embed-exportedness paragraph draws, one gate over. `net`'s vectored write is the reached
case, and it is a **silent behavioral divergence rather than any diagnostic**:

```go
type buffersWriter interface{ writeBuffers(*Buffers) (int64, error) }   // UNEXPORTED, package net

func (v *Buffers) WriteTo(w io.Writer) (int64, error) {
	if wv, ok := w.(buffersWriter); ok {      // the ONLY thing that ever asks
		return wv.writeBuffers(v)             // writev fast path
	}
	…                                          // per-chunk fallback
}
```

`*net.TCPConn` satisfies it **only** by promoting the unexported `writeBuffers` from its embedded
unexported `conn`, and `conn`'s methods are direct-ж primaries (`ok` compares the receiver against `nil`),
so the promotion is exactly the box shim this subsection emits. With the shim withheld, the emitted method
set has no `writeBuffers`, `StructurallyImplements` answers **False**, the assert MISSES, and the fallback
runs — the program is correct, just not vectored, which surfaces only as `TestBuffers_WriteTo`'s
`write calls = 0; want 1`. Measured on the built `net` assembly, without and with the shim:<!-- nine
verdicts, writev_test.go:91 at go1.24 -->

```
method-set entry : writeBuffers ABSENT from *TCPConn's Go method set   |  net_package.writeBuffers(this ж`1 …) [internal]
structural probe : False                                              |  True
type assert      : False -> <miss>                                    |  True -> ΔbuffersWriter`1
```

The shim for an unexported method is emitted **`internal`**, not at `methodScope`: that keeps an unexported
Go method off the assembly's public surface while leaving it inside the set the run-time probe reads, since
`GetGoMethodSetCandidates` resolves extension methods through `NonPublic` binding flags exactly as it does
the converter's own `internal static M(this ж<T> …)` primaries. Guarded by the `UnexportedIfaceDynamicAssert`
behavioral test, whose `conn` (method declared directly) and `ValueSink` (value method set) rows are the
controls that hold while the promoted `TCPConn` row diverges.

**No `GoImplement` record is involved, and none would have helped.** The pair is same-package and the
interface is unexported, so `recordSamePackageImplements`' exported-interface gate declines it by design —
correctly, since a record is a **cross-assembly** contract and no other assembly can name `buffersWriter`.
The resolution path for such a pair is the run-time tier alone: `TryTypeAssert` unwraps the `io.Writer`
adapter to the `ж<TCPConn>` box, misses the nominal `AdapterRegistry`, and binds `AdapterBinder`'s
generated `ΔbuffersWriter<>` delegate shell — which needs no record and no `AdapterRegistry` change, only a
complete method set. That is why the resolution belongs to promotion emission and not to record emission: the
record layer was never the variable.

## A named field whose name equals its interface type is NOT an embedded interface
`ImplementGenerator` forwards an interface member it cannot bind directly through an **embedded interface
field** (zip's `type nopCloser struct{ io.Writer }` → `m_box.Value.Writer.Write(…)`), and detects one by
NAME: the field's name equals its interface type's simple name, modulo the `Δ` collision marker (the
converter names the field after the Go embed, so a Δ-renamed interface TYPE keeps a markerless FIELD —
slogtest's `wrapper` embeds `slog.Handler` as `Handler`).

That test cannot, by itself, be right. Go emits an **ordinary named field** `Type Type` and an **embedded**
`Type` to the same C# field declaration, and only the first promotes nothing. `debug/dwarf` carries both
shapes in ONE struct:

```go
type PtrType struct {
	CommonType        // a real embed — promotes Common()
	Type       Type   // an ordinary field — promotes nothing
}
```

Forwarding by the name test alone would route `Common()` through the FIELD, returning the **referenced**
type's `CommonType` instead of the receiver's own — a silent wrong answer whenever `Type` is non-nil, and a
null dereference when it is not. Five dwarf structs carry that field (`QualType`, `ArrayType`, `PtrType`, `StructField`,
`TypedefType`).

Resolved by **precedence**, not by a new signal — none is available, since the two emissions are identical
by construction. Promotion through a marker-backed **depth-1** value embed (`public partial ref CommonType
CommonType { get; }` — a hard converter marker the name heuristic is not) resolves BEFORE the
interface-field arm:

<!-- illustration: not converter output -->
```csharp
ж<CommonType> Type.Common() => m_box.of(PtrType.ᏑCommonType).Common();    // not m_box.Value.Type.Common()
```

Legal Go guarantees the two can never both be correct at depth 1: promoting one member from two depth-1
embeds is an **ambiguity the Go compiler rejects**, so a struct where both arms answer is a struct whose
"interface embed" is really a plain field. Deeper embed levels stay BELOW the interface arm, matching Go's
shallower-embed-wins rule. Implemented by running the existing `.of(…)` descent in two passes (`maxDepth`
1, then 4) so the "what can bind at this hop" logic is not duplicated and cannot drift from itself.

(Both subsections guarded by `PromotedEmbedAnonIfaceWitness`, which pins the anonymous-interface assert
from a named-interface-held value, the two-concrete-type spread, the type-switch form, the ALIASING write
back through the promoted pointer, the VALUE-must-miss narrowing, and the `Ptr{CommonType; Node Node}`
shape checking the VALUE `Common()` returns rather than merely that nothing crashed.)<!-- debug/dwarf
30 → 40 of 40 at the time -->

## Cross-package value-to-interface conversions use the local VALUE adapter
A VALUE conversion of a FOREIGN named type to a LOCAL interface (os's `Signal` interface is
DOWNSTREAM of `syscall.Signal` — neither assembly can partial the other) records
`GoImplement<foreign, localIface>` locally; the `ImplementGenerator` detects the foreign struct
(different containing assembly, no local declaration) and emits a **value adapter class**
`{pkg}_{Struct}ᴠ{Iface}` (composed with `Symbols.ValueAdapterInfix`; package-qualified for a
FOREIGN struct — see the pointer-adapter collision note above) wrapping a **COPY** of the struct
— exactly as a Go interface holds a value — with value equality. The conversion site emits
`new syscall_ΔSignalᴠΔSignal(sig)`. The adapter's struct field is **fully qualified**
(`GetFullTypeName(true)`): a bare name would resolve to the LOCAL same-named type where os's
`ΔSignal` interface shadows syscall's `ΔSignal` struct.

Method forwarding uses the **container-qualified static form** —
`global::go.encoding.binary_package.Uint32(m_value, b)` rather than `m_value.Uint32(b)`:
converted Go methods are extension methods on the package class the struct nests in, and the
instance form only resolves when the generated file has a `using` for that namespace (`using go;`
covers root-namespace packages like io/os, but a sub-namespace package like `encoding/binary`
does not resolve — debug/plan9obj CS1061 ×6). The static form is exactly equivalent and needs no
using at all.

**BOTH-FOREIGN value pairs take the same route.** When the interface is foreign too
(debug/plan9obj passes `binary.BigEndian`, an `encoding/binary` value, as `binary.ByteOrder`),
the converter first consults the imported package_info records (`parseExportedValueImplementLines`,
plain or `Promoted` `GoImplement` forms): if the defining assembly already implements the pair,
the bare value converts implicitly and nothing is recorded. Otherwise the pair is recorded
locally and the conversion site wraps in the locally generated value adapter
(`new binary_bigEndianᴠByteOrder(binary.BigEndian)`) — the value sibling of the both-foreign pointer
adapter above. debug/plan9obj takes the first arm: `encoding/binary` records `GoImplement<bigEndian, ByteOrder>`
itself, so plan9obj passes the bare `binary.BigEndian`.

**A value adapter declares `IValueAdapter`, so the runtime sees the Go DYNAMIC TYPE through it.**
The adapter is a C# wrapper class, but Go's dynamic type of the interface value it carries is the
wrapped struct. golib settles that question at three places — `AreEqual` (Go `==`), `TryTypeAssert`
(`x.(T)` and every type-switch case guard), and `type()` (the type-switch operand) — and each one
unwraps the OTHER two adapter kinds through their marker (`IжAdapter.Box`, `IInterfaceAdapter.Value`),
and a value adapter with no marker would leave all three answering against the **wrapper class**:

```go
got := dst.At(0, 10)                 // image: color.Color carrying a color.NRGBA
got == color.NRGBA{…}                // Go true  -> unmarked: false (AreEqual: type mismatch, bails
                                     //            before the adapter's own Equals ever runs)
v, ok := got.(color.NRGBA)           // Go ok=true -> unmarked: ok=false
switch got.(type) { case color.NRGBA: … }   // Go matches -> unmarked: falls to default
```

The unmarked panic text shows the shape: `interface conversion: interface {} is
colorlike.NRGBA, not colorlike.NRGBA` — `%T` unwraps (through `TryAdapterWrappedType`) where the
unmarked assert would not. The third marker mirrors the other two exactly:

<!-- illustration: not converter output -->
```csharp
public interface IValueAdapter : IGoAdapter { object? Value { get; } }
```

`ImplementGenerator`'s `ValueAdapterImplTemplate` emits it on every `ᴠ` adapter —
**explicitly** implemented, so it can never collide with a forwarded Go method named `Value` (a
promoted adapter binds its members by bare name) — and the three sites unwrap it beside the pointer
kind through one shared `UnwrapAdapter` helper, still behind the single `IGoAdapter` probe that
keeps an ordinary Go value at one failing interface test. `GetGoTypeName`, `GoDynamicTypeOf` and the
reflect-bridge assignability check carry the same arm, and `GoReflect.TryAdapterWrappedType` uses the
exact marker test rather than a NAME probe for the `ᴠ` infix. One marker fixes equality, both assert forms, the type
switch and `%T` together — an
`Equals`-only fallback would have fixed equality alone and left the dynamic-type rule weaker.

Unwrapping in the assert's **interface** tier matters independently: the adapter class carries only
the ONE interface it was generated for, so probing it can never resolve the wrapped struct's other
interfaces — `image/gif`'s `m.ColorModel().(color.Palette)` and `c.(color.RGBA)` are exactly that
shape.

Only the CROSS-ASSEMBLY shape reproduces any of this: a same-package value conversion implements the
interface on the struct directly (the value-boxing partial-struct implementation), so there is no
wrapper; the wrapper appears where packages such as `image`/`image/draw` convert a foreign struct to a
foreign interface. (Guarded by the
`ValueAdapterDynamicType` behavioral test: a sibling `colorlike` package declares the interface and
two value-receiver implementers, `main` does the conversion, and the test exercises `==` both
operand orders, interface-vs-interface equality, both type-assert forms plus a miss, a type switch
over both implementers, `%T`, method dispatch and an interface-keyed map — output-compared vs
`go run`.)

## Under `-tests`, a white-box PRODUCTION type is FOREIGN to the generator — so the name carries the prefix
The two sides of an adapter name must compose it identically, and they answer *"is the source type
foreign?"* by different means: the generator tests the **containing assembly**, the converter tests the
**Go package**. Under the white-box reference model those two disagree about exactly one set of types —
the package under test's own. `go/packages` merges the production files into the INTERNAL test variant's
Go package, so `pkg == v.pkg` reads `net.Conn` as local; its C# lives in the *referenced* production
assembly, which the generator reads as foreign and therefore prefixes.

The value arm and the **interface**-sourced arm both carry that carve-out (`whiteboxProductionTarget`,
first written for `encoding/binary`). An arm without it names, at every cast site, a type that does not
exist (net's internal test files, CS0426):<!-- 26 CS0426 across seven of net's internal test files, 55%
of everything left after the r27 syntax cascade closed, before the interface arm took the carve-out -->

<!-- illustration: not converter output -->
```csharp
new net_test_package.ConnᴠReader(c)        // referenced (an arm without the carve-out, unprefixed)
internal sealed class net_ConnᴠReader : …   // generated (prefixed, in the SAME anchor class)
```

The anchor was never in doubt — the record lands in `package_test_info.cs` and the class is generated
into the test metadata class both sides name. Only the *simple name* can disagree. `isSameAssemblyPkg`
is deliberately left alone: it already answers correctly (both reference models clear
`testPackagePath`), and it remains the RECOMPILE fallback's answer, where production sources really do
compile into the test assembly. Re-converting every behavioral test reproduces its committed output byte for byte — the shape exists only under
`-tests`.

## An exported func type publicizes the unexported types in its signature
An EXPORTED named func type becomes a `public` C# delegate; an unexported type in its signature —
x/text/unicode/bidi's `type Option func(*options)`, where `options` is package-private — is then
less accessible than the delegate (CS0059, "inconsistent accessibility"). The type-accessibility
pass, which already publicizes the unexported types exposed by an exported struct field / package
var / method signature, also walks an exported named type whose underlying is a `*types.Signature`
and publicizes the unexported named types in its parameters and results:

```go
type options struct{ … }        // unexported
type Option func(*options)       // exported -> public delegate
```
<!-- illustration: not converter output -->
```csharp
public partial struct options { … }   // publicized to match the delegate
public delegate void Option(ж<options> _);
```

Only a package with an exported func type over an unexported type is affected. (Guarded by the `PublicizedFuncTypeParam`
behavioral test.)

**A func-TYPED exported field or var publicizes the unexported types in the func signature.** The
accessibility walk that publicizes an unexported type exposed by an exported field / package var
(`collectUnexportedNamedTypes`, CS0052) peels `pointer`/`slice`/`array`/`map`/`chan` wrappers to reach
the element type, and it does not stop at a `*types.Signature`: an unexported type reachable ONLY through
a func-typed field's signature would otherwise stay `internal`. Go 1.24's crypto/internal/hpke had the
shape, which the `FuncFieldUnexportedType` test mirrors:

```go
type hkdfKDF struct{ … }                          // unexported
var SupportedKDFs = map[uint16]func() *hkdfKDF{…}  // exported var -> public field
```

emits `public static map<uint16, Func<ж<hkdfKDF>>> SupportedKDFs`, whose type embeds `hkdfKDF` through
the func RESULT, so `partial struct hkdfKDF` at its default `internal` would be less accessible than
the public field (CS0052). `collectUnexportedNamedTypes` has a `*types.Signature` case that recurses
into the signature's PARAMS and RESULTS through the same named-only walk (which handles a nested func
result in turn), so `hkdfKDF` is publicized to `public partial struct hkdfKDF` (and its exported
methods go public via the receiver-access cascade). Both sides of the signature are covered — a func
PARAMETER exposes an unexported type just as a func RESULT does (`var Appliers = []func(*cfg)` →
`public static slice<Action<ж<cfg>>> Appliers`, publicizing `cfg`). This routes through the named-only
`collectUnexportedNamedTypes`, NOT the signature-context `collectSignatureTypes`: a lifted anonymous
struct/interface written in the func signature stays the CS0050/CS0051 signature domain, so only genuinely
func-reachable NAMED types publicize here. (Guarded by the `FuncFieldUnexportedType` behavioral test — a
public `map[uint16]func() *hkdfState` var whose func result exposes an unexported type, plus a
`[]func(*cfg)` var whose func parameter exposes another, output-compared vs Go; both fail CS0052 without
the publicize.)

**An exported field or var publicizes the unexported types in a generic instantiation's type arguments.** The same
walk descends into a named type's TYPE ARGUMENTS, whether the generic is this package's or another's: a field
`Pods lib.Box[*pod]` is the public `lib.Box<ж<pod>> Pods`, so `pod` must be public, and go2cs-gen's public field
accessor, field token and constructor over the field name it too (CS0050, CS0051, CS0053). An embed of an instantiation
is the same field (`type Outer struct{ lib.Box[*pod] }`, client-go's exported listers over a generic indexer of their
own resource type). The signature walk, `collectSignatureTypes`, already descended into type arguments, so an exported
func returning `lib.Box[item]` was served before. (Guarded by the `ExportedFieldTypeArgUnexported` behavioral test:
a direct field, a slice, a map value through this package's own generic, both arguments of it, an embed and a package
var, output-compared vs Go; red with CS0052 x11, CS0050 x5, CS0051 x5 and CS0053 x1 without the descent.)
<!-- Seat NOTE1, 2026-12-16 (COORD 002741Z order: W-L, then NOTE1). Census by go/types over std on windows, linux and
     darwin: 0 exported fields or vars whose type names an own-package unexported type inside a type argument; positive
     control the row, 6 of 6. -->

**A publicized wrapper reaches through an UNNAMED composite RHS to its element type.** A defined type whose generated wrapper is emitted `public` (exported, or unexported-but-publicized) exposes its written RHS through the wrapper's `Value`/ctor/indexer/operators, so an unexported RHS type must be publicized too. This holds not just for a NAMED RHS (`type EncoderBuffer encoder`) but for an UNNAMED composite RHS whose ELEMENT is an unexported named type: `type ringElement [256]fieldElement` exposes `fieldElement` through the array-wrapper's indexer/`Value`/`ToSpan`, so `fieldElement` must be publicized (crypto/internal/fips140/mlkem, which Go 1.24 named crypto/internal/mlkem768; CS0050/CS0051/CS0053/CS0054/CS0056/CS0057). `collectPublicizedWrapperRHS` therefore feeds the RHS unconditionally to the pointer/slice/array/map/chan-peeling walk (`collectUnexportedNamedTypes`) rather than gating on a named RHS. The walk has no `*types.Struct` case, so a struct RHS stays a no-op — an exported field of an unexported struct-field type is the CS0052 domain and is intentionally left internal. (Guarded by the `NamedArrayWrapper` extension — an exported `Grid [3]unit` over an unexported `unit`, output vs Go.)

**A package-level literal struct reached only as a VALUE publicizes its exported fields' types.** The
walks above read TYPES, so an anonymous struct built inside a package-level var initializer and held only
behind an interface is reachable through none of them — yaml.v3's decode_test.go:

```go
var unmarshalTests = []struct{ data string; value interface{} }{
	{"a: 1\nb: 2\nc: 3\n", &struct {
		A int
		C inlineB `yaml:",inline"`
	}{1, inlineB{2, inlineC{3}}}},
}
```

The struct lifts under the placeholder name `Δtype`, which is public (`generatedTypeScope`: an anonymous
lift carries no export status, and a lifted interface must stay public as a public interface's base,
CS0061), so its exported field `C` held the internal `inlineB` — CS0052, with CS0050/CS0051 on the
members go2cs-gen builds from it. `collectPackageLevelLiteralStructFieldTypes` walks every package-level
var initializer's composite literals before the type walks run, and publicizes the unexported named types
of each anonymous struct's EXPORTED fields: the rule `collectPublicizedLiftedType` already applies to a
publicized lift's fields, applied to the lifts that are public by name. Func-literal bodies are skipped
(their lifts are pinned `internal`), and an unexported field keeps an internal type. A type declared in
PRODUCTION code and reached this way only from a `_test.go` literal is not covered: the `-tests` variant
does not regenerate production output. (Guarded by `packageLevelLiteralLiftAccess_test.go`; an AST census
finds no such field in GOROOT production code, so the standard library does not move.)

## A test-file exported helper over an unexported PRODUCTION type is emitted `internal` (the MIRROR)
The publicization passes above run over a single `*types.Package` and raise a production type's
accessibility to match the exported production surface that exposes it. A `_test.go`-declared helper
is the **mirror** case and needs the *opposite* resolution. In the `-tests` pipeline the production
sources are converted first and independently (no test files), so an unexported production type is
already emitted `internal` on disk; the test files are converted afterward. Go's
`internal/strconv/export_test.go` declares an EXPORTED helper returning that internal production type:

```go
// export_test.go (package strconv, in internal/strconv) — exports access to internals for tests
func NewDecimal(i uint64) *decimal { … }   // decimal is package-private, emitted `internal`
```

Emitting `NewDecimal` `public` (its capitalized name) makes it a public method whose result is the
less-accessible internal `decimal` — CS0050. Publicizing `decimal` is **not** the fix here: production
was already emitted (and is not re-emitted in the test pass), so the map entry would be inert, and a
public API surface for a test-only helper is semantically wrong. In the recompile test model the test
assembly is self-contained (production + internal `package strconv` + external `package strconv_test`
files all compile into ONE assembly, with no cross-assembly consumer of a test symbol), so the correct
and sufficient resolution is to downgrade the helper to `internal`:

<!-- illustration: not converter output -->
```csharp
internal static ж<@decimal> NewDecimal(uint64 i) { … }   // public would be CS0050; internal ≤ any prod access
```

`visitFuncDecl` downgrades an exported free function (`Recv == nil`) declared in a `_test.go` file when
its signature references, in any param/result position (peeling pointer/slice/array/map/chan),
an unexported same-package named type **declared in a production file**
(`signatureReferencesUnexportedProductionType`). The production-file restriction is essential and is
what distinguishes this from `sort`'s `example_multi_test.go`, whose exported `OrderedBy(...) *multiSorter`
returns an unexported type declared **in a test file**: that type is publicized AND re-emitted `public`
within the same test pass (the framework above), so its referrer compiles as public and must **not**
be flipped. Only a production-declared unexported type stays `internal`-on-disk and forces the
downgrade. The rule fires solely inside `_test.go` conversion, so normal-path output is unaffected, and
`SetOptimize(bool) bool` in the same file stays `public` (it references no unexported type). No behavioral
guard is expressible — the `-tests` recompile model has no normal-path analogue — so the guard is the
`-tests` pipeline of the package that declares the helper.<!-- history: at go1.24 the helper was in
strconv/internal_test.go and the guard was the strconv pipeline (its internal_test.cs emits NewDecimal
`internal`); this let strconv's TestFp/TestAtof reach compilation, and sort re-validated 63/63. Go 1.26
moved the helper to internal/strconv/export_test.go. -->

**The same downgrade applies to a package-level VAR or CONST — the CS0052 half of the rule.** A
white-box test file's exported *value* faces the identical arithmetic on a *field* rather than a
method: `internal/cpu`'s `export_test.go` declares `var Options = options` over the production
`type option struct{…}`, and a `public` field of type `slice<option>` is **CS0052 — inconsistent
accessibility**, the field's type being less accessible than the field. `visitValueSpec` runs every
package-level var/const access through `testDeclaredValueAccess`, which applies exactly the
predicate the func rule uses (`typeReferencesUnexportedProductionNamed`, peeling
pointer/slice/array/map/chan) and downgrades to `internal` on a hit; the production-file restriction
and the self-contained-assembly reasoning carry over unchanged.

This half is reachable because the white-box **bridge class** carries an access modifier
([the unconditional bridge metadata unit](shadowing.md#test-suites-reference-the-production-project-instead-of-recompiling-it)):
the bridge is `public static partial`, which a record-less mixed suite needs (or an extension method in
an internal test file is CS1106), so a `public` field on it is public in effect. A bare
`partial class cpu_internal_test_package {` as the class's ONLY declaration would be `internal`, and its
`public` members internal *in effect*.<!-- internal/cpu's whole 8-verdict suite sat behind the one line
when the bridge became public -->
(Guarded by `TestExportedTestFileVarOverProductionTypeIsDowngraded`, with three negative controls:
an exported production element type, a test-file-declared element type — which the publicize pass
re-emits `public` in this same pass — and a production-declared exported var over the same
unexported type, which stays `public` because the gate is the declaring FILE, not the type.)

## A FUNCTION-LOCAL type is emitted `internal` — its Go name's case carries no export meaning
Both rules above read an access modifier out of an identifier's first rune, which is exactly what Go's
export convention licenses — **for a package-level identifier**. A type declared *inside a function
body* is a different animal: it is unreachable from outside that function by construction, so Go
draws no visibility distinction between `S8` and `embed2` there. Neither is exported; neither can be.

go2cs hoists such a type to package scope under a `<Func>_<name>` identifier (see the lift sections),
and that hoist is where the meaning gets invented. Go's `encoding/json` `decode_test.go` is the
witness — one function, two local types, one a field of the other:

```go
func TestUnmarshalEmbeddedUnexported(t *testing.T) {
	type embed2 struct{ Q int }
	type S8 struct {
		embed2
		R int
	}
	…
}
```

Asking `generatedTypeScope` for the **local** name in the white-box bridge arm would put the two
siblings on opposite sides:

<!-- illustration: not converter output -->
```csharp
internal partial struct TestUnmarshalEmbeddedUnexported_embed2 /*dyn*/ { … }
public   partial struct TestUnmarshalEmbeddedUnexported_S8 /*dyn*/ {
    public TestUnmarshalEmbeddedUnexported_embed2 embed2;   // CS0053 — less accessible than the property
}
```

and a lifted **anonymous** struct, which carries no modifier at all, would be scoped by go2cs-gen's own
rule from the **hoisted** name — inheriting the case of the enclosing function, so
`TestEncoderSetEscapeHTML_type` would come out `public` and its exported fields over the package-level
unexported `strMarshaler` would be CS0052.

`localTypeAccess` (`typeAccessibilityOperations.go`) resolves both by emitting a function-local type
`internal`, consumed at the three points that finalize a modifier — `visitTypeSpec`'s bridge arm, and
the lift defaults in `visitStructType` and `visitInterfaceType`. `internal` is faithful (no Go
consumer outside the function can name the type) and sufficient (every emitted C# consumer — the
hoisted siblings and the converted function body — compiles into the same test assembly). Writing it
**inline** is load-bearing: go2cs-gen reproduces a modifier the declaration already carries and falls
back to its name rule only for a bare declaration, so pinning it inline is what stops the generator
from re-deriving `public` and colliding (CS0262).<!-- this was the entire compile wall of encoding/json's
suite at the time: 76 errors across CS0050/CS0051/CS0052/CS0053, four codes, one cause -->

The rule is scoped to the bridge arm. On the production path the modifier is left empty and
`recordTypeAccessibility` pins `generatedTypeScope` of the **mangled** name, which gives every local
type of one function the same modifier — uniform, and therefore consistent, though for a reason
nobody chose. The same latent mixture is expressible there (a function-local struct with an exported
field of a package-level unexported type); no corpus package presents it, and flipping production
local types would move a public value adapter's operand out from under it, so it is recorded rather
than pre-emptively changed. Guarded by `TestFunctionLocalTypesShareOneAccessibility`, which pins all
three shapes — the uppercase local, the lowercase local, and the anonymous lift reaching a
package-level unexported production type — and fails without the rule.

## A struct's embedded interface publicizes the types its members name
Go promotes an embedded interface's methods onto the struct that embeds it, and go2cs-gen implements the
interface on that struct by writing each member as a **public** method of the struct. Every type those
members name must therefore be public, even when the interface itself is unexported:

<!-- source: src/tests/Behavioral/PromotedMethodSignatureAccess/main.go:12-30 -->
```go
type reader interface{ Len() int }
…
type handler interface {
	Handle(r reader) (reader, error)
}
…
type Conn struct {
	handler
	N int
}
```

<!-- source: src/tests/Behavioral/PromotedMethodSignatureAccess/main.cs.target:7-29 -->
```csharp
public partial interface reader {
    nint Len();
}
…
partial interface handler {
    (reader, error) Handle(reader r);
}
…
partial struct Conn {
    /*embed*/ internal handler handler;
    public nint N;
}
```

The embedded `handler` stays `internal`; `reader` is publicized, because the generated
`Conn.Handle(reader)` is a public method of the exported `Conn` and takes and returns it (an internal
`reader` there is CS0050 on the result and CS0051 on the parameter). The rule runs in the
type-accessibility pass's promoted-member walk (`collectPromotedMemberTypes`), which follows value and
pointer embeds of the package's own structs to any depth, so an interface embedded in an unexported
struct that an exported struct embeds counts too. Every member counts, exported or not, since the
generated method is public whatever the Go method's case (the same reason an interface member is public,
below). The members are those of the **instantiated** interface, so a generic embed such as
`getter[int]` publicizes the types of `Get() cell[int]`. The cascade fixpoint applies the same walk to an
unexported struct another rule publicizes.

An exported method promoted from an embedded **struct** is there for another package, so the types its
signature names are public too: go2cs-gen writes a public forwarder on the outer struct only where every one of them
is. An unexported method of such a struct publicizes nothing, and neither does an interface embedded only in an
unexported struct.

Guarded by: the `PromotedMethodSignatureAccess` behavioral test (direct, generic, two-deep and
unexported-member embeds, with embedded-struct controls, output-compared vs Go) and
`TestAPublicStructsEmbeddedInterfaceCarriesItsMembersSignatureTypes` in `publicizedFieldLifts_test.go`.

## A public signature publicizes the types inside its type arguments and func types
A public method's signature can name an unexported type without naming it directly: as the type argument
of a generic, or as a parameter or result of a func-typed parameter. Both make the C# signature name the
type, so both publicize it:

<!-- source: src/tests/Behavioral/PromotedMethodSignatureAccess/main.go:94-103 -->
```go
type Pair[T any] struct{ V T }

type mile struct{ d int }

func (Clock) Pair() Pair[mile] { return Pair[mile]{mile{6}} }

// 9. An exported method taking a func whose parameter is an unexported type.
type tick struct{ n int }

func (Clock) On(f func(tick)) { f(tick{7}) }
```

<!-- source: src/tests/Behavioral/PromotedMethodSignatureAccess/main.cs.target:126-136 -->
```csharp
public partial struct mile {
    internal nint d;
}

internal static Pair<mile> Pair⁔(/*this*/ Clock _) { return new Pair<mile>(new mile(6)); }

public partial struct tick {
    internal nint n;
}

internal static partial void On⁔(/*this*/ Clock _, Action<tick> f) { f(new tick(7)); }
```

The public forwarders `Pair(this Clock)` and `On(this Clock, Action<tick>)` in `package_info.cs` return
`Pair<mile>` and take `Action<tick>`. The signature walk (`collectSignatureTypes`) follows a generic's
type arguments, whether the generic is the package's own or another package's (`iter.Seq[item]`), and a
func type's parameters and results, to any depth.

Guarded by: the `PromotedMethodSignatureAccess` behavioral test and
`TestAPublicSignaturesTypeArgumentsAndFuncTypesArePublicized` in `publicizedFieldLifts_test.go`.

## A publicized unexported interface is emitted `public`
The accessibility pass records an unexported **interface** used in an exported surface exactly like a
struct or func type — Go's testing declares the shape (go2cs's own `testing` is hand-written): `type
testDeps interface { … }` reached through `func MainStart(deps
testDeps, …) *M` is interned into `packagePublicizedTypes`, and `visitTypeSpec` sets
`pendingTypeAccess = "public "`. On the EMISSION side, every top-level type-kind emitter consumes
`v.pendingTypeAccess` (struct, array, map, ident, the inline selector/star cases), `visitInterfaceType`
included: a bare `partial interface testDeps` would default to C# `internal`, less accessible than the
`public` member that references it (CS0051). `visitInterfaceType` reads-and-clears `pendingTypeAccess` at entry (so the
lifted/anonymous
interfaces it visits recursively see an empty value) and folds the modifier into the post-attribute slot,
emitting `public partial interface testDeps`. Non-publicized interfaces are unaffected.
(Guarded by the `PublicizedInterfaceParam` behavioral test — an exported function taking an unexported
interface whose method returns a built-in type, output-compared vs Go.) The **transitive** cascade also
walks a publicized interface's method signatures: the `collectMethodSignatureUnexportedTypes` fixpoint step
walks a type's `named.NumMethods()` (declared receiver methods), which is **0 for a defined interface**
— an interface's methods live on its underlying `*types.Interface` — so it also iterates
`iface.NumMethods()` for a publicized interface, so an unexported NAMED type in a public interface member's
parameter/result signature is publicized in turn (CS0051/CS0050).

**…and an interface member is public whether or not the GO method is exported.**<!-- 2026-08-08 --> That
walk runs each method through a gate that returns early on `!method.Exported()`. The gate is
right for a CONCRETE method — an unexported one emits `internal static … sockaddr(this
ж<SockaddrInet4> …)` and exposes nothing — and wrong for an interface member, which
`visitInterfaceType` emits with **no access modifier** and which C# therefore makes implicitly
**public**. Go's case convention simply does not survive into the emitted surface, so it is the
EMITTED C# accessibility, not the Go exportedness, that decides what must be lifted; the gate
takes an explicit flag, set only on the interface arm. syscall's `Sockaddr` is the archetype and the
idiom is deliberate Go: `sockaddr() (unsafe.Pointer, _Socklen, error)` is unexported precisely so
that only the package can implement the interface — a SEALED interface — yet the emitted member
returns the unexported `_Socklen` from a public interface (**CS0050** on every unix flavor; Windows
spells the same method with `int32`, which is why the corpus never saw it). `go/types` is the other
reached case, and a subtler one: its exported `Object` interface has `color() color` and
`setColor(color)`, and the type's `Δ` collision-rename alone would make `TypeGenerator`'s name-based
scope rule read the leading Greek capital as exported and emit it `public` by accident; it is publicized
on purpose. (Guarded by
`typeAccessibilityInterface_test.go`, whose negative controls fail if the gate is dropped outright
rather than narrowed — a concrete unexported method must still publicize nothing.)

A public callable's signature can also reference a **lifted anonymous** type, which the NAMED-only cascade
above cannot reach — Go testing's `testDeps.CoordinateFuzzing(… corpusEntry …)` / `RunFuzzWorker` / `ReadCorpus`,
where `type corpusEntry = struct{…}` is an ALIAS to an anonymous struct. The signature type is not a
`*types.Named` but a lift (`corpusEntryᴛ1`), a synthesized name over a raw `types.Type` with no
`*types.Object`, so `packagePublicizedTypes` (keyed by object) cannot hold it. A parallel set
`packagePublicizedLiftedTypes` (keyed by the alias-stripped anonymous `types.Type`) fills the gap: a
SIGNATURE-context walker `collectSignatureTypes` — used by the exported-func, exported named-func-type, and
method/interface-method signature paths — records any lifted anonymous struct/interface it reaches, and the
lift emission in `visitStructType` consults `isPublicizedLiftedType` and emits `public`. This is deliberately
**signature-scoped** and does *not* fold into the shared named-only `collectUnexportedNamedTypes`: an exported
**field/var** of an anonymous struct is the CS0052 domain (a public struct/var over an internal anon field
type is legal while its own enclosing type is internal), so only signature positions lift — keeping golden
churn to the one genuinely-affected shape. (Guarded by the `PublicizedInterfaceAnonAlias` behavioral test — an
unexported interface publicized through an exported function, whose method both takes and returns a
`type = struct{…}` alias, output-compared vs Go; it fails to compile with CS0050/CS0051 without the lift
publicize.)

The walker records lifted anonymous INTERFACES as well as structs, and the interface emitter consults the set
as the struct emitter does, or an exported func taking an anonymous interface would emit its lift `internal`
beside the `public` method (go-cmp's
`func Reporter(r interface{ PushStep(PathStep); Report(Result); PopStep() }) Option`, CS0051 in production).
`visitInterfaceType` consults `isPublicizedLiftedType` ahead of the function-local `internal` default:

<!-- source: src/tests/Behavioral/AnonInterfaceParamPublic/AnonInterfaceParamPublic.cs.target:14 -->
```csharp
public partial interface Report_r /*dyn*/ {
```

An unexported func's anonymous interface keeps `internal`. A census of the shape (a non-empty anonymous
interface reached by the walker) found no instance in the converted standard library or the behavioral
corpus when the change landed.<!-- read 0 in the converted standard library on three targets and 0 across 757 behavioral
modules --> (Guarded by `anonInterfaceParamPublic_test.go` and the `AnonInterfaceParamPublic` behavioral
test, which fails to compile with CS0051 on the pre-change converter.)

## Publicized unexported types make their exported methods public
An unexported Go type reachable through an exported surface (an exported var — `var BigEndian
bigEndian` — an exported field, or an exported function's signature) is emitted `public`
(`packagePublicizedTypes`, CS0052/CS0050). Its **exported methods** must then be public too —
Go callers hold such values through the exported var and call the methods cross-package, but the
receiver-based access rule alone rendered them `internal` (extension methods invisible outside
the assembly: `binary.BigEndian.Uint32(...)` CS1061). The receiver-access checks in
`visitFuncDecl` treat a publicized receiver as public, and `collectPublicizedTypes` **cascades**
through the publicized types' exported method signatures to a fixpoint (a newly public method's
unexported parameter/result types get publicized in turn, or the public method would be CS0050).
Unexported methods stay `internal` regardless.

## A defined type over a named interface IS that interface: its conversions are the identity, through any chain
A defined type over a named interface (`type breakoutError error`, `type source io.Reader`) is emitted as a
`global using` alias of the interface, so in C# the two are one type. A conversion between them, either way, is the
identity, with no adapter. A value converted to the defined type converts to the interface it names. A chain of
defined types, or a Go alias of one, names the interface at the end of the chain.

<!-- source: src/tests/Behavioral/DefinedInterfaceOverNamed/main.go:17, 20, 23, 25 -->
```go
type breakoutError error
…
type escapeError breakoutError
…
type aliasError = breakoutError
…
type source io.Reader
```

<!-- source: src/tests/Behavioral/DefinedInterfaceOverNamed/main.cs.target:1-4 -->
```csharp
global using breakoutError = go.error;
global using escapeError = go.error;
global using aliasError = go.error;
global using source = go.io_package.Reader;
```

The conversions read as Go's do: `var back error = be` is `error back = be;`, `var r source =
strings.NewReader("read me")` is `source r = new strings_ReaderжReader(strings.NewReader("read me"));`, built on
`io.Reader`'s adapter, and `var plain io.Reader = r` is `Δio.Reader plain = r;`. A real interface that embeds
`error` and adds a method is not one of these: it converts through the C# inheritance its declaration carries.
The same holds over a package's own interface, through a chain of any length and a Go alias in it: with
`type Shape interface{ Area() int }`, `type Solid Shape`, `type Brick Solid` and `type Block Brick`, `var bl Block =
&Sq{3}` is `Block bl = new SqжShape(Ꮡ(new Sq(3)));`, and a `case Block:` in a type switch is a case on `Shape`.

One C# type has an edge Go does not share. A generic instantiated at each (`Box[Solid]` and `Box[Shape]`) is one
C# type where Go has two, so an assertion between them that Go refuses can succeed. Reflection has the name of the defined type, from its
descriptor carrier, and so has a type over it, `[]Solid` or `*Solid`
([Empty interface](empty-interface.md#a-named-empty-interface-is-an-alias-to-object-whether-it-is-spelled-any-or-interface)).
(Guarded by the `DefinedInterfaceOverNamed` behavioral test, output-compared against `go run`.)
<!-- 2026-12-01, wall 7 (moby/go-archive's breakoutError). Three sites named the defined type by its Go name:
interfaceConversion recorded `GoImplement<breakoutError, error>` and wrapped the identity in `breakoutErrorᴠerror`,
which go2cs-gen never writes for an interface source (CS0246); the cast to `source` named
`strings_Readerжsource`; and visitTypeSpec aliased a chain to `go.main_package.breakoutError`, a nested type that
does not exist (CS0426 at main.cs(2,44) on the RED commit, (3,43) for the alias on RED2). interfaceAliasTarget
(interfaceConversion.go) follows the chain through usingAliasTargetType, the same reading the declaration and its
descriptor carrier make. P3's early read of 33bb2d8d2a: the two edges named above are read from the
emission's shape and not measured by a row (P3's NIT 2); the chain through a Go alias was read through on RED3
65d3080096 (NIT 1). -->

## Structural interface satisfaction emits C# interface inheritance
Go converts `fs.File` to `io.Reader` implicitly because the method set suffices; C# interfaces
are nominal. When a declared interface's method set **strictly contains** an EXPORTED method
interface from a **directly imported** package (checked with `types.Implements`), the converter
emits real C# inheritance at the declaration and **skips re-declaring the covered members**
(redeclaring would HIDE the base member — implementers would need both):

<!-- source: src/core/io/fs/fs.cs:98-102 -->
```csharp
partial interface File :
    io.ReadCloser
{
    (FileInfo, error) Stat();
}
```

Every downstream interface-to-interface conversion then becomes an implicit reference
conversion — identity-preserving (the dynamic value flows through type asserts, unlike an
adapter wrapper) and zero-cost (os's `CopyFS` passes an `fs.File` to `io.Copy`, CS1503).
Details: only the **minimal covering set** is listed (`ReadCloser` subsumes `Reader`/`Closer`);
the strict-subset guard rules out inheritance cycles (equal method sets never inherit);
candidates covered by a declared **embed** are skipped (the embed emission handles those);
bases reference the **file-local package alias** (`io.ReadCloser`)<!-- user-ruled style --> via
getAliasQualifiedTypeName, which also registers the using — needed because the declaring Go file may not
import the candidate's package (`fs.go` declares `File` without importing `io`); lifted/dyn
and constraint interfaces are excluded. **Multiple non-subsuming bases sharing a method**
(`CrossPkgLib.Sealed` and `.Rated` both carry `Label`): both are inherited, and the shared
member is **re-declared** — a member covered by exactly one listed base is inherited/skipped,
but one covered by two or more is re-declared, `new`, so it hides both inherited slots and member
lookup through the derived interface stays unambiguous (CS0121); the `new` states the hiding, which
C# otherwise reports as CS0108. Go needs only one method to
satisfy all; the C# implementers satisfy every slot with the same public method. Consequently the converter **never records an interface-to-interface
`GoImplement`** — the generator's impl types are structs, and an interface-typed record kills
its whole run. Bounds: candidates come from direct imports only — same-package
structural pairs, the universe `error`, and non-imported-package pairs would still surface as
compile errors and would need the adapter complement. Guarded by `CrossPkgUser` (`namedLabel :
CrossPkgLib_package.Labeled`, passed to `CrossPkgLib.Describe`).

## An interface converts to an interface it EMBEDS without an adapter, in any file or source order
A named interface's C# declaration lists every interface it embeds as a base (`io.ReadWriteCloser :
Reader, Writer, Closer`), so a value of it already IS each embedded interface, and anything they embed in
turn. The conversion is the identity. The converter decides this from the SOURCE type itself, walking its
declared embeds transitively, exactly as it does for an anonymous source. A source that only REPEATS the target's
methods without embedding it still takes the value adapter:

<!-- source: src/tests/Behavioral/InterfaceEmbedCoverageOrder/a_use.cs:7-15 -->
```csharp
internal static Δio.Reader foreignAsReader(Δio.ReadWriteCloser rwc) { return rwc; }

internal static Δio.Reader localAsReader(localRC rc) { return rc; }

internal static Δio.Reader deepAsReader(deepRC d) { return d; }

internal static Δio.Closer deepAsCloser(deepRC d) { return d; }

internal static Δio.Reader lookalikeAsReader(lookalike l) { return lookalikeᴠReader.ᐧFrom(l); }
```

The decision used to come from a table filled in as the package was visited. It learned a foreign interface's
embeds only once an earlier site converted something TO that interface, and a local interface's only once its
declaration had been visited. So the same code took a redundant `XᴠY` adapter and an interface-to-interface
`[GoImplement]` record, or neither, depending on file names and source order. Both forms ran correctly; the
redundant one also cost a generated adapter class and trimming warnings.<!-- history: found 2026-12-07 during the W1
anonymous-interface work and reproduced with two file orders and two source orders at 235de739d3; std production
sites that took the redundant adapter included net/rpc and net/textproto (io.ReadWriteCloser -> io.Reader/Writer),
compress/zlib (flate.Reader -> io.Reader), debug/elf (io.ReadSeeker -> io.Reader) and crypto/tls (net.Error -> error). -->
(Guarded by the `InterfaceEmbedCoverageOrder` behavioral test. Its use sites sit in `a_use.go`, visited before
`b_decl.go` declares the local interfaces and converts a value to `io.ReadWriteCloser`. It covers a foreign
embed, a local one, a two-level embed, both in-file orders (a
site before and after the local declaration, and before and after the first conversion TO `io.ReadCloser`)
and the lookalike control.)

## An interface redeclares a method two embedded interfaces declare
Go merges a method that two or more embedded interfaces declare into ONE method of the embedding
interface (identical signatures, Go 1.14). C# keeps each embed as a base interface with the method
declared only there, so a lookup of that method through the derived interface finds two members and
is ambiguous (CS0121). The interface therefore **redeclares each such method once, `new`**, which
hides every inherited member of that name; every implementer fills the redeclaration with the same
method that fills the inherited slots:

<!-- source: src/tests/Behavioral/EmbeddedInterfaceMergedMethod/main.cs:20-26 -->
```csharp
partial interface EmitHost :
    PrinterHost,
    SpecifierHost
{
    bool Blocked(@string @file);
    new @string Ref(Path p);
}
```

The rule is go/types' own (`writeMergedEmbeddedMethods`): a method of the interface's method set is
redeclared when the interface does not declare it itself and it reaches the interface through **two
or more distinct declaring interfaces** — `interfaceMethodDeclarers`, the predicate the call-site
cast below already used. One declaring interface reached by two embed paths (`shared interface {
left; right }`, both embedding `PrinterHost`) is not an overlap: C# finds the same member twice and
binds it, and nothing is redeclared. A method the interface declares itself is written once, where Go
declares it, and takes `new` when an emitted base (an embed or a structural base) also supplies it,
since that declaration hides the inherited ones (CS0108 without the modifier). The spelling is the merged method's as go/types holds it, which is the first
declarer's; a second declarer that spells a parameter through an alias or another parameter name
(`Ref(q PathAlias)`) is the same C# signature. An interface that embeds a merging interface AND
another declarer (`LabeledHost interface { EmitHost; Labeler }`) redeclares too, and so do lifted
function-local and anonymous interfaces. A constraint interface (a type set, not a method set) is
skipped. With `-comments`, one line naming the declarers as Go spells them precedes each
redeclaration (`// Name is declared by fs.FileInfo and fs.DirEntry`).

**Why the declaration, and not only the call.** The converter casts the calls IT writes to the
interface go/types resolved (`((PrinterHost)(h)).Ref(p)`, `overlappingInterfaceMethodOwner`), and it
keeps doing so: the cast is what lets a call compile against an interface that carries no
redeclaration — one declared in an already-published package, or a hand-owned one. But four sites
are not calls the converter writes: the **generated adapter** that forwards to a value of the
merging interface when that value is assigned to another interface (`new
EmitHostᴠMayBeEmittedHost(h)`, for an interface `EmitHost` that embeds two interfaces which both declare
`GetProjectReferenceFromSource`), a call on a **type parameter** the interface constrains, a
**method value**, and **hand-written C#**. All four bind the redeclaration.

**Compatibility.** The interface gains one member. Generated implementers pick it up when they are
rebuilt, and a hand-written C# type that implements the method implicitly already satisfies it; an
assembly compiled against the earlier shape that IMPLEMENTS such an interface must be rebuilt.

**Bounds.** Two shapes stay compile errors in the converted project.

A method that a declared embed and a **structural** base (the section above) both supply is not
redeclared, and a lookup of it through the interface stays CS0121, whether or not the interface
declares the method itself:

```go
type Reader interface {
	Read(p []byte) (int, error)
}

// X's method set contains io.ReadCloser's, so io.ReadCloser becomes a structural base of X,
// and Reader and io.ReadCloser both supply Read.
type X interface {
	Reader
	Close() error
	Extra() int
}
```

The structural bases are not among the declarers this rule counts, and a member that exactly one
structural base covers is inherited from that base instead of being declared, so writing `Read` in
`X` changes nothing.

An exported interface that embeds an **unexported** interface of its own package is CS0061 (the base
interface is less accessible than the interface that embeds it):

```go
type reader interface {
	Read(p []byte) (int, error)
}

type X interface {
	reader
	Extra() int
}
```

Guarded by the `EmbeddedInterfaceMergedMethod` behavioral test (the adapter, type-parameter,
method-value, nested, alias, function-local and anonymous arms, with the one-declarer diamond as the
control and the own declaration's `new`, output-compared vs Go) and by
`TestAnInterfaceRedeclaresAMethodTwoEmbeddedInterfacesDeclare` and `TestConvertedCodeWarnings` (the
own declaration over two embeds and over two structural bases, and a declaration no base supplies as the
control); the call-site cast by
`TestACallOnAMethodTwoEmbeddedInterfacesDeclareNamesTheResolvedInterface`.

## Embedded-pointer hop receivers split per method
An interface member satisfied by promotion through an embedded POINTER field forwards through
the hop, and the receiver form follows the target method's Go receiver. A **pointer-receiver** method binds the
box FIELD itself (`this.File.Read(p)`), whether the converter emitted it on `ж<X>` (the receiver escapes: os's
`File.Read`/`Write`) or as a `this ref` extension, whose ж twin `RecvGenerator` writes. A **value-receiver**
method binds the deref'd value (`this.File.Value.M()`). So a nil embedded pointer reaches a pointer-receiver
method, which fails only where it reads its receiver, as in Go, and a value-receiver method fails at the call. The
generator reads the `ж<X>` primaries from the compilation's syntax and the `this ref` methods from the hop type's
declared methods (`PointerReceiverMethodNames`); a ж twin itself is a sibling generator's output, which the scan
cannot see. Applied to both the value-form partial and the pointer adapter's hop arm. Guarded by
`StructPointerPromotionWithInterface` (`Describer` over `deviceHandle{*Device}`) and `PromotedNilEmbedded`.

## With SEVERAL embedded pointers the hop is chosen per member, not per struct
The hop forwarding above handles a struct with exactly ONE embedded pointer, and multi-embed
interface satisfaction is not rare: `net/rpc/jsonrpc`'s
`type pipe struct { *io.PipeReader; *io.PipeWriter }` (`all_test.go:310`) gets `Read` and
`Write` entirely by promotion from two different embeds. Without a per-member hop, every promoted
member would fall through to the templates' bare receiver — `m_box.Read(p)` / `this.Read(p)` — which
binds nothing on the struct, so C# overload resolution reaches the nearest same-named extension
anywhere in scope and reports **CS1929 naming a type the package never mentions**
(`io_package.Read(ref io_package.LimitedReader, slice<byte>)` from a jsonrpc test; likewise
`os_package.WriteString(ж<os_package.File>, …)`). That misdirection is the signature of this
defect — it reads as a missing reference and is not one.

The generator indexes the hop path **per member** (`GetMultiEmbedHopPaths`), routing each
still-unbound interface member to the UNIQUE embed declaring it — which is precisely Go's
depth-1 promotion rule. A name TWO embeds declare is dropped rather than guessed (Go promotes
neither, so only a method the struct declares itself can satisfy the member — `*pipe.Close`
over the `Close` both `*io.PipeReader` and `*io.PipeWriter` declare). Each embed's method set
is read from local **syntax** where its type is declared in this compilation and from
**metadata** where it is not — a referenced assembly exposes both the converter's direct-ж
primaries and the public `RecvGenerator` ж-twins as ordinary symbols, which is the whole
jsonrpc case. The receiver form keeps the per-method split of the section above: a pointer-receiver
method binds the embed's ж field itself (`m_box.Value.PipeReader.Read(p)`), a value-receiver one its
deref'd value (`m_box.Value.writer.Value.Name()`). Both emission paths are covered — the
pointer adapter and the value-form partial, since a pointer embed's method set is in the
STRUCT's method set too, so `var rw ReadWriter = p` (no `&`) records the pair as well. A member
neither resolution places is left unbound and keeps the bare fallback, i.e. a loud CS1929 naming
it, never a silent wrong receiver.

Note this is *not* the same machinery as the `TypeGenerator`'s promoted-method forwarders,
which mint `M(this ж<Outer> …)` on the struct itself: those bail out on an embed with no local
declaration (`GetStructDeclaration` returns null for a metadata-only type), which is why a
struct with two LOCAL pointer embeds compiles through them while jsonrpc's two FOREIGN ones need
the per-member hop.
Guarded by `MultiPointerEmbedPromotion` (local embeds in both receiver forms, foreign embeds
`*strings.Reader`/`*strings.Builder` resolved from metadata, an overridden `Close` both embeds
declare, and pointer- and value-sourced casts of each, with write-through observed via the
original embedded objects, vs Go).

## A forwarded multi-value call deconstructs when tuple elements need interface conversion
`return newRawConn(f)` forwards a `(*rawConn, error)` tuple into a `(syscall.RawConn, error)`
result list — C# tuple conversions do not consult user conversions element-wise (CS0266). The
converter deconstructs into temps and converts each element through the usual interface
machinery (which also records the `GoImplement` pairing):

<!-- source: src/tests/Behavioral/CrossPkgUser/main.cs:120-121 -->
```csharp
var (ᴛ1, ᴛ2) = makeRelay();
return (new relayжReporter(ᴛ1), ᴛ2);
```

Guarded by `CrossPkgUser` (`getReporter` forwarding `makeRelay`).

An element whose actual type is itself an interface converts exactly where a single value of it
would. An element whose interface already is the declared one in C# stays bare: the declared
interface is one of its embeds, which its declaration lists as a base. An interface declared in
another package cannot take a local interface that embeds it as a base, so its element takes the
generated interface adapter, in an assignment as in a forwarded return:

<!-- source: src/tests/Behavioral/InterfaceTupleElement/main.cs:24-25 -->
```csharp
var (ᴛ3, ᴛ4) = lib.Initial();
(s, err) = (lib_LongSealerᴠsealer.ᐧFrom(ᴛ3), ᴛ4);
```

<!-- 2026-12-15: quic-go v0.59.0's packet packer stores handshake.LongHeaderSealer results into its
     own sealer interface through `s, err = ...GetInitialSealer()` (CS0266 before). The tuple path
     asks interfaceElementTakesAdapter, which shares the conversion's decision and records nothing. -->
Guarded by `InterfaceTupleElement` (an assignment, `:=` onto a declared slot, a forwarded return, a
call argument, a closure-captured slot, a `var` list and a nil element, beside an identical pair and
an interface stored into its own embed, which stay bare, vs Go).

The same deconstruction converts a **func** element whose type renders as a different delegate
than the declared result: a defined func type and its unnamed signature, either way round. Two
delegate types have no implicit conversion, so the tuple cannot convert as a whole (CS0029);
the element takes the nil-safe delegate copy, as an assignment between the two types does
([A wrapped func value is nil-safe](struct-types.md#a-wrapped-func-value-is-nil-safe-and-a-same-delegate-value-is-not-wrapped)):

<!-- source: src/tests/Behavioral/NamedFuncTupleResult/main.cs.target:17-18 -->
```csharp
var (ᴛ1, ᴛ2) = named(parent);
return (ᴛ1, (ᴛ2 is {} fnᴛ1 ? new Action<error>(fnᴛ1) : null));
```

<!-- 2026-11-27, P6: found by the M:N real-module scout; x/sync v0.11.0's errgroup/go120.go returns
     context.WithCancelCause's (Context, CancelCauseFunc) as (context.Context, func(error)), which
     panjf2000/ants v2.12.1 requires in production. forwardedReturnNeedsConversion in visitReturnStmt.go. -->
Guarded by `NamedFuncTupleResult` (a local named func type, the standard library's
`context.CancelCauseFunc`, the unnamed-to-named direction, and a nil named func value that must
arrive nil, which the copy's nil test keeps and a bare delegate constructor would not, vs Go).

## A multi-value call spread into a call's parameters in an assignment hoists into temps
Go lets a MULTI-VALUE call fill the parameters of an enclosing call — `r := t.newRange(t.parseControl("range"))`,
where `parseControl` returns five values feeding `newRange`'s five parameters. C# has no splat, so the inner
call is deconstructed into markers and passed expanded (`rangeˢ` is the hoisted `"range"` literal):

<!-- source: src/core/text/template/parse/parse.cs:729-730 -->
```csharp
    var (ᴛ6, ᴛ7, ᴛ8, ᴛ9, ᴛ10) = Ꮡt.parseControl(rangeˢ);
    var r = Ꮡt.newRange(ᴛ6, ᴛ7, ᴛ8, ᴛ9, ᴛ10);
```

`convExprList` already performs this expansion, but only when the call's `deferredDecls` hoist target is
non-nil — passing the whole tuple as one argument is otherwise CS7036 (text/template/parse's `rangeControl`).
The return-form threads that target (visitReturnStmt); the assignment forms do too, on BOTH lowering
branches: the single-declare block and the mixed/escaping block (a pointer-result local that is heap-boxed is
not counted in `declaredCount`, so it takes the latter — the `newRange` case above). A **statement-level**
`f(g())` (a bare expression statement, not an assignment) carries no `deferredDecls` of its own, so the
expansion falls back to the enclosing `ExprStmt`'s `v.hoistedDecls` buffer — Go testing's
`registerCover2(deps.InitRuntimeCoverage())` (go2cs's own `testing` is hand-written), where `InitRuntimeCoverage`
returns three values:

<!-- illustration: not converter output -->
```csharp
var (ᴛ1, ᴛ2, ᴛ3) = deps.InitRuntimeCoverage();
registerCover2(ᴛ1, ᴛ2, ᴛ3);
```

The hoisted `var (…) = …;` lands in the statement's existing hoist buffer, emitted before the statement
(the per-file temp index is monotonic, so later temps renumber). Guarded by `TupleSpreadIntoCall` (a value result, an
escaping pointer
result, and a statement-level spread).

Each spread result converts to its parameter as a written argument would. The parameter types are read from the
call's own instantiated signature (a variadic tail gives its element type), so a `func(error)` result handed to a
parameter of the named func type `Stop` takes the same delegate conversion, in its temporary, after the inner
call has run. A func literal called at once takes the same path:

<!-- source: src/tests/Behavioral/FuncResultSpreadConversion/main.cs.target:68-71 -->
```csharp
    var (ᴛ12, ᴛ13) = two();
    func([GoFunc("main.func1")] (nint n, Stop s) => {
        fmt.Println("literal", n, s == nil);
    })(ᴛ12, (ᴛ13 is {} fnᴛ7 ? new Stop(fnᴛ7) : null));
```

Guarded by `FuncResultSpreadConversion` (a library func type, a named func type, a variadic tail, a nil result kept nil,
and the called literal).

An **interface** parameter takes the interface boundary the same way (`spreadResultForParam`). A pointer result
reaching `any`, or the `...any` of the fmt family, takes the typed-nil accessor, so a nil `*tn` stays a typed nil
(`%T` reads `*main.tn` and `== nil` is false, as in Go). A pointer result reaching `fmt.Stringer` takes its adapter:

<!-- source: src/tests/Behavioral/TupleSpreadIntoCall/TupleSpreadIntoCall.go:59-60 -->
```go
	fmt.Println("spread into interface", nTwo(twoNil()), fmt.Sprint(twoNil()))
	fmt.Println("spread into a Stringer", sTwo(twoNil()))
```

<!-- source: src/tests/Behavioral/TupleSpreadIntoCall/TupleSpreadIntoCall.cs.target:47-52 -->
```csharp
    var (ᴛ7, ᴛ8) = twoNil();
    var evalᴛ1 = nTwo(ᴛ7.OrTypedNil(), ᴛ8.OrTypedNil());
    var (ᴛ9, ᴛ10) = twoNil();
    fmt.Println("spread into interface", evalᴛ1, fmt.Sprint(ᴛ9.OrTypedNil(), ᴛ10.OrTypedNil()));
    var (ᴛ11, ᴛ12) = twoNil();
    fmt.Println("spread into a Stringer", sTwo(new tnжStringer(ᴛ11), new tnжStringer(ᴛ12)));
```

A temp has no expression to prove non-null, so each result takes the by-type form the forwarded multi-value return
uses. Inside a generic body, a type-parameter result takes `OrTypedNilOf` and an erased pointer-core result takes the
pointer's accessor. A `defer` or `go` thunk converts each component when it runs:

<!-- source: src/tests/Behavioral/TupleSpreadIntoCall/TupleSpreadIntoCall.cs.target:102 -->
```csharp
    defer(ᴛ1 => show(ᴛ1.Item1.OrTypedNil(), new tnжStringer(ᴛ1.Item2)), twoNil(), ref ᒐ);
```

<!-- history: before 2026-12-03 the spread passed its temps bare. A nil *T reached `any` as Go's nil interface, and a
*T reaching fmt.Stringer was CS1503. Guarded by TupleSpreadIntoCall's interface arms and
TestTupleSpreadIntoInterfaceConvertsEachResult. -->

A **PACKAGE-LEVEL var initializer** has no statement sink at all — `var debug = template.Must(
template.New("RPC debug").Parse(debugText))` (net/rpc debug.go; also internal/trace/traceviewer) passed the
whole `(ж<Template>, error)` tuple as `Must`'s one argument (CS7036). There the spill becomes a hidden
once-evaluated static tuple FIELD (`v.globalDeclHoist`, flushed by visitValueSpec before the var's own
field — C# static field initializers run in textual order, the same holder shape `visitPackageTupleVarSpec`
emits for `var a, b = f()`), and the arguments read its components:

<!-- source: src/tests/Behavioral/TupleSpreadIntoCall/TupleSpreadIntoCall.cs:33-34 -->
```csharp
internal static (nint, nint) tupleᴛ1ʗ = parts();
internal static nint g = combine(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);
```

Guarded by the `TupleSpreadIntoCall` extension (a package-level `var` spreading a two-value call into a
wrapping call, value read back in main).

## A range over a pointer-typed type conversion parenthesizes before the deref
Ranging over a pointer to an array implicitly dereferences it — the converter appends `.Value` to the
range expression. When the range expression is itself a pointer-typed TYPE CONVERSION it renders as a C#
cast (`(ж<array<byte>>)(uintptr)(p)`, crypto/internal/nistec's p256 init over
`(*[43*32*2*4][8]byte)(*p256PrecomputedPtr)`). A cast binds LOWER than member access, so a bare append
`(ж<…>)(p).Value` parses as `(ж<…>)((p).Value)` — the deref lands on the operand, not the cast result
(CS1579 "no GetEnumerator" on the box type, CS8130). `visitRangeStmt` therefore wraps the range expression in
parentheses — `((ж<…>)(p)).Value` — whenever the pointer-unwrap deref is active and `rangeStmt.X` is a
`*ast.CallExpr` whose `Fun` is a type expression (`info.Types[Fun].IsType()`, which catches the
unsafe.Pointer conversions `isTypeConversion` deliberately excludes). Only a pointer-producing conversion
in range position takes the parentheses. An `unsafe.Pointer` operand whose element holds no references does not
reach this route when it is ranged for its values: it ranges the view door's window,
`range(@unsafe.Pointer.View<nint>(p, 0, 3, 3))` (see the element doors in [pointers](pointers.md)). Guarded by
`RangePointerArrayConversion`, output-compared: its first loop is the window, and its second, over an element
that is itself an array (the nistec shape), is the parenthesized route.

## Adapter accessibility: symbol-OR-name on both sides
The adapter class scope cannot be derived from Go name casing alone (`error` is lowercase yet the golib interface is public METADATA - the name rule made io/fs's PathErrorжerror internal, CS0122 x40) nor from symbols alone (sibling generators' `public partial` modifiers are invisible to a single-pass generator - the symbol rule broke same-assembly interfaces like `CrossPkgLib.Reporter`). The ImplementGenerator takes symbol-OR-name on the struct AND the interface.

That rule now scopes only the POINTER-form adapters (`SжI`), which another assembly does name. The ᴠ tier, the interface-sourced adapter (`SourceᴠTarget`) and the value adapter (`pkg_StructᴠIface`), is `internal` whatever its sides: the converter names one only by its bare composed name inside the package that declares it, and golib reaches one only through `IInterfaceAdapter` / `IValueAdapter`. Guarded by GenTests `AdapterTierInternalTests`.<!-- 2026-12-11 (H, COORD ruling ADAPTER-TIER-INTERNAL): a metadata census of the nine published nugetgo modules and 208 standard-library assemblies read no adapter TypeRef into another assembly, against a control on golib's box type that read 381. Public, the tier was surface nobody could use that the binary-compatibility guard had to police: the named-interface embed coverage removed twelve and reddened the 1.26.12.1 pack (claude/h-t33-compat-suppress). -->

## GoImplement records de-duplicate at attribute emission
os converts dirEntry to fs.DirEntry both through its own alias (`type DirEntry = fs.DirEntry`) and through the io/fs name - two records for ONE interface would make the generator emit the explicit implementation twice (CS8646/CS0111). The de-duplication happens at ATTRIBUTE EMISSION with the ALIASED record winning (its simple name resolves via the package usings); normalizing the RECORD KEY instead is twice wrong - qualified attr names break generator name resolution and flip the alias-locality gate. Declaration-phase errors like these also SUPPRESS a package's method-body diagnostics (Roslyn phase gating), so a package's error count is not complete until its declaration errors are zero.

**The comparison must run on the EMITTED spelling, not the raw registry key.**<!-- 2026-08-08 --> The
covered set is built from `exportedTypeAliases`, whose values `visitTypeSpec` has already
canonicalized — it reverts a file-local import rename before recording the alias target — while the
registry key keeps whatever rendering the cast site produced. os aliases its `io` import to `Δio`
(io is shadowed once io/fs is in the reference closure), so on the **unix** flavors
`unixDirent`→`fs.DirEntry` registers as `DirEntry` *and* as `Δio.fs_package.DirEntry`, and **neither**
compares equal to the canonical `io.fs_package.DirEntry` the covered set holds. Compared raw, both records
would be emitted for the one pair and `unixDirentжDirEntry` composed twice (CS0102, CS0111 ×9, CS8646 ×4).

The duplicate would also produce a **third** adapter spelling, which looks like a separate defect and
is not: two records composing one adapter name is exactly what `adapterNameCollisionSet` exists to
detect, so it would see a FALSE collision, apply its collision-conditional rule and qualify the foreign
side of one cast site to `unixDirentжfs_DirEntry` — a name neither record produces (CS0246). With no
duplicate there is no collision, and all three call sites in `file_unix.cs` converge. The key is built
with `qualifyLocalTypeRef`, the same canonicalization the emission
applies, so the two sides are comparable by construction. Windows is unaffected, and that was
measured rather than argued: its `os` registers the renamed-canonical spelling ALONE, with no
alias-keyed record, so nothing is covered and the qualified record is still the only record.
(Guarded by `implementRecordAliasCanonicalization_test.go`, whose controls pin both the Windows shape
and a genuinely distinct second implementation that must NOT collapse.)

**The interface-inheritance PRUNE exempts pairs that generate their own adapter CLASS.** The same
attribute-emission stage also drops a "lower" GoImplement record when the SAME implementing type is
recorded against a derived interface that C#-inherits it (elf's errorReader against both io.ReadSeeker
and io.Reader — the two value-form partial-struct implementations would implement `Read` twice,
CS0111/CS8646). That prune is only valid for the value-boxing PARTIAL-STRUCT form (one type, one
interface list). A pair whose implementation is a DISTINCT generated adapter class must survive, since
each cast site references the adapter for the EXACT interface it targets — the ж<T> pointer form and
the value-form adapter classes (`<src>ᴠ<iface>`) are both exempt: an **interface-sourced** conversion
(net/http wraps `net.Conn` values as `io.Reader`/`io.Writer`; pruning both pairs under the also-recorded
`Conn→ReadWriteCloser` would leave every `net_ConnᴠWriter.ᐧFrom(…)` referencing a class the generator never
emits, CS0246 in net/http, net/rpc and httputil) and a **foreign-struct value** conversion
(`<pkg>_<T>ᴠ<iface>`) are marked at recording time (`adapterClassImplementations` in
`convertToInterfaceType`) and skipped by the prune. (Guarded by `IfaceToIfaceNarrow` — one source
interface converted to a full-surface embedded-interface target AND to its narrower bases at
argument, assignment, and return positions, dispatch output-compared vs Go.)

### A `global::` root escape is a THIRD spelling of one type, and the record sets dedupe on text

The de-duplication above compares rendered attribute lines, so every distinct spelling of one type is
a distinct record. The alias case is the one that section documents; the **root escape** is the same
defect reached by a different route, and it is invisible in a production conversion. `-tests` alone
mints `global::` — `testAliasShadowOperations` / `convSelectorExpr` escape to the root whenever a test
package's own class shadows the leading segment of a qualified reference — so one test package can
register the same (impl, interface) pair from an escaped site and a bare site and emit both records.
go2cs-gen resolves both to the SAME symbol and would mint the adapter twice: `net/http`'s
`http_HandlerFuncᴠΔHandler` would come out as both `-val.g.cs` and `-val.1.g.cs` (CS0102 + CS0111 ×5
+ CS8646 ×2).

`dedupeRootEscapedRecords` collapses lines that differ only by root escapes, as a shared pass over
**both** record sections — `GoImplement` and `GoImplicitConv` are built by the same
`qualifyLocalTypeRef` rendering over the same registries, so they carry the same exposure and a fix in
one alone would only wait for the other. It runs BEFORE `recordEmittedPointerAdapterPairs`, so the
adapter-naming authority sees the deduplicated set and cannot manufacture the false collision that the
alias case's third spelling came from.

The **escaped** spelling wins a collapse: it is shadow-proof by construction, which is why the
machinery minted it, and keeping the bare form could reintroduce the shadow the escape exists to
defeat. That is the opposite preference from the alias case — there the ALIASED (simple) form wins
because the qualified form breaks generator name resolution — and the two are consistent once stated
as one rule: **keep the spelling that resolves under the most conditions.** A root escape adds
resolution guarantees; a package qualifier removed one. Ties fall to the lexicographically smaller
line so the output stays deterministic. The pass is an exact identity on any record set without an
escape, which is what makes the whole production corpus provably unaffected. (Guarded by
`rootEscapedRecordDedupe_test.go`, whose four cases pin the collapse, the escape-count preference
independent of sort order, a negative control that distinct records all survive, and the
production-inertness identity.)

### The promoted-method twins class is named for the PACKAGE and the pair, not the pair alone

A struct that satisfies an interface member by **promotion** gets an
`internal static class <pkg>ᴛ<struct>ᴛ<iface>ᴛpromoted` of extension twins, because go2cs's runtime method set is built from
extension methods and a promoted method is the one kind of Go method that never became one. The class
sits at NAMESPACE scope — deliberately a sibling of the package class, so its twins cannot intercept a
bare-name call.

A name for the (struct, interface) pair alone would be unique per package class, and a namespace holds
several of them. Go's **internal**
(`package http`) and **external** (`package http_test`) test variants are distinct packages that may
each declare a type of the same name; they emit correctly into distinct classes
(`http_internal_test_package`, `http_test_package`) and share one namespace. `net/http` declares
`dumpConn` in both `requestwrite_test.go` and `transport_test.go`, each promoting `io.Reader` and
`io.Writer`, so unqualified `dumpConnᴛReaderᴛpromoted` and `dumpConnᴛWriterᴛpromoted` would each be
declared twice in `go.net` — CS0101 ×2. Nothing about the type model is wrong there; the owning package
in the name makes "two generated files can never collide" true
rather than merely intended.

Qualified **unconditionally**, which is the opposite of the collision-conditional rule the pointer
ADAPTER names follow, and the difference is blast radius rather than principle: an adapter name
appears at thousands of construction sites, whereas no source-level call ever binds a twin (the struct
MEMBER always wins) and the method-set registry discovers them by scanning every non-nested static
class, never by name. The rename is invisible everywhere except in its own declaration.

### A twin's Go package is the package of the interface it forwards to

An unexported interface method is satisfied only by a method of the interface's own package, so the
run-time probe reads each candidate's package (`UnexportedMethodPackageMatches`). The twins class carries
no Go package of its own: it is neither a package class nor marked as a method holder or a promoted-method
class. The probe therefore reads a twin's package from the interface it forwards to: the twin's receiver
struct implements the embedded interface, and the interface among the struct's that declares the method
(by name and signature) is nested in its package class. That is Go's answer: a promoted method keeps the
identity of the method it promotes, so a method of an interface embedded from another package belongs to
that package. The receiver's own package would be wrong for a cross-package forwarder
(`<pkg>ᴛ<Struct>ᴛxpkg`), whose struct implements no interface declaring the method, so such a forwarder
keeps the old answer.

```go
type worker interface{ name() string; run() string }
type namer  interface{ name() string }
type nv struct{ worker }

_, ok := any(nv{worker: impl{}}).(namer)   // true; it read false while the probe used the twins class
```

The direct assertion to `worker` never depended on this, since the C# struct implements `worker`. Every
assertion that needs the structural probe did: a second interface, an interface literal, a type switch,
and every assertion of a `*nv`. Guarded by the `EmbeddedIfaceSecondAssert` behavioral test, whose three
negative controls stay false: an interface with a method nothing declares, `interface{ Missing() }` on the
exported twin, and `wrap` (which embeds `ifacelib.Hidden`) asserted to main's own `localTagger{ tag() }`. The
last is the one that pins the rule: under a receiver-package rule `wrap`'s `tag` would be main's and that
assertion would hold.

### An interface embedded below a struct embed promotes its methods, as a Promoted pair or one forwarder each

Go promotes an embedded interface's methods through any number of struct embeds: for `outer{ wrap }` and
`outerp{ *wrap }`, where `wrap` embeds `ifacelib.Hidden`, `outer` has `tag()` and `Other()`. go2cs-gen promotes
an embedded struct's DECLARED methods, and `wrap` declares neither (its are twins of the depth-one interface
embed), so `outer` once got no forwarder at all: it asserted false to ifacelib's `tagger` and to
`interface{ Other() string }`, and a direct `outer{...}.Other()` was a C# build error (CS1929).

The converter now records the pair the depth-one embed already records,
`[assembly: GoImplement<outer, ifacelib.Hidden>(Promoted = true)]`, for each named, non-empty interface it finds
below the struct's own fields through embedded structs (value or pointer), when the struct's VALUE method set
selects every method of the interface through that embedded field. go2cs-gen then does exactly what it does at
depth one: the struct implements the interface through its promoted field accessor (`outer.Hidden` is
`ref wrap.Hidden`), and the twins class carries the method-set entries. The twin-package rule above names
ifacelib for `tag()`, so main's `localTagger` stays false.

The selection test is Go's promotion rule, read from go/types' selection path rather than restated. An interface
whose method a shallower embed or the struct itself provides is not recorded as a pair, since the conformance
member would forward that method to the interface field while Go calls the shallower one, and a C# member wins at
a direct call. Its remaining methods, the ones Go does select through the deep field, each get a converter
forwarder in the struct's method holder instead, the shape the pointer-only interface forwarder already has:
`mixedPair{ firstOwn; pairHolder }`, where `firstOwn` declares `First()` and `pairHolder` embeds `pair`, gets
`Second()` forwarding to `pairHolder.pair` and keeps its own `First()`. context's `afterFuncCtx` is the corpus case:
its `cancelCtx` supplies `Done`, `Err` and `Value`, so only `Deadline` comes from the `Context` below it.

The record and these forwarders name the interface as a member of the struct, so the field's name has to reach the field
from there. Where it does not, Go promotes the methods all the same, along the path: `Doc{ Reader }` over
`Reader{ io.Reader; N int }`, where the name `Reader` is the struct (miekg/dns's `Transfer{ *Conn }` over
`Conn{ net.Conn; … }`), or a name that a field, a method or a second embed of the struct hides. Each such method takes a
forwarder that calls it on the struct's own embed, which has the method by its own record or forwarder:

<!-- source: src/tests/Behavioral/EmbeddedIfaceSecondAssert/EmbeddedIfaceSecondAssert.cs.target:274 -->
```csharp
[global::go.GoPromoted(Depth = 2)] public static (nint, error) Read(this PointerDoc recvᴛ, slice<byte> p) => recvᴛ.Reader.Value.Read(p);
```

An unexported method of another package is no member of that embed: in C# only the interface has it. Its forwarder calls it
there, along every embed down to the interface. So `Doc{ Sealed }` over `Sealed{ lib.Sealed }` has lib's `seal`, and
`any(doc).(lib.Sealed)` holds. An unexported embed of lib's own on the way is passed by the interface's name, which go2cs-gen
puts on the struct above it. Where that name reaches something else, the method has no forwarder. Row
`SealedInterfaceThroughEmbed`, behind.go.

A forwarder in the holder belongs to the struct's package, so an unexported method of ANOTHER package carries
`[GoPromotedFrom(typeof(Iface))]`, `Iface` being the interface of that package that declares it (or the embedded one, where
the declaring one has no exported name), and golib's method-set probe takes the method's package from that interface:
`partial{ ownOther; wrap }` satisfies ifacelib's `tagger` through the `tag()` that `wrap`'s `Hidden` supplies, and
not main's `localTagger`. A method Go leaves ambiguous at its depth gets nothing, as Go leaves it out of the method
set.

Go tells such a method from one of the same name of your own package, and one struct can have both: `struct{ Outer; below }`
with a `func (below) span() string`, beside a wrapper of go.opentelemetry.io's `trace.Span`, whose interface embeds
`embedded.Span` with its `span()`. C# has room for one extension method of the name on the struct. It is your package's, the
only one that your code can call, and the converter records the way to the other (`GoForeignPromotion`). A field `span` of
your package keeps its name too. A type defined over such a struct has the entry as well, marked the same way.
Guarded by `SameNameWrapperHiddenMethod` (value and pointer wrappers, another package's wrappers, defined types, fields and
methods in the way, ties, and the same bare name in one's own package; compared with Go), the converter's
`TestDeepInterfaceHasHopsWhereItsFieldNameDoesNotReachIt`, and golib's `PromotedFromPackageTests`.

In a generic struct the record depends on the interface. One that does not name the struct's type parameters is recorded
against the struct's definition, `GoImplement(typeof(outer<>), typeof(Namer), Promoted = true)`. One that does
(`Getter[T]` below `outer[T]`) has no record, because an attribute cannot name `T`, so every method of it takes the
forwarder, as it does at depth one:

<!-- source: src/tests/Behavioral/GenericInterfaceBelowEmbeds/main.cs.target:61-67 -->
```csharp
// Go method set entry for the promoted 'Getter.Get()' - selected through an interface embedded
// below a struct embed of outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static T Get<T>(this outer<T> recvᴛ) => recvᴛ.Getter.Get();

// Go method set entry for the promoted 'Getter.Set()' - selected through an interface embedded
// below a struct embed of outer; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static void Set<T>(this outer<T> recvᴛ, T v) => recvᴛ.Getter.Set(v);
```

C# makes no method group of an extension on a value type (CS1113), so a method value of such a method,
`get := o.Get`, binds the interface it is promoted from, at any depth. That is also the value Go saves.
(Guarded by `GenericInterfaceBelowEmbeds`, output-compared vs Go.)<!-- 2026-12-22 (C3; found by Go's
test/typeparam/issue44688): the deep record read `GoImplement<outer, Getter<T>>` (CS0305, CS0246). -->

```go
type wrap struct{ ifacelib.Hidden }
type outer struct{ wrap }

ifacelib.Tagged(outer{...})              // true; it read false with no depth-two record
outer{...}.Other()                       // compiles; it was CS1929
_, ok := any(outer{...}).(localTagger)   // false in both, main's tag() is not ifacelib's
```

Guarded by the depth-two arms of `EmbeddedIfaceSecondAssert`: `outer`, `*outer` and `outerp` three ways each,
`partial` and `mixedPair` for the forwarder path, and the direct calls.

### A promoted interface method the struct shadows with a field is implemented explicitly

A struct that embeds an interface and declares a FIELD of the same name as one of its methods — otel's
`autoSpan{ trace.Span; span *int }` over the unexported `span()` — has both in C#, so the implicit conformance
member `public void span() => Span.span();` was CS0102. go2cs-gen now implements that one method EXPLICITLY
(`void global::go.emb_package.Span.span() => Span.span();`) when the struct declares a field, property or nested
type of that name, or promotes a field of that name from a struct embed at any depth, by value or through a pointer (TypeGenerator declares that
field's accessor on the struct, by Go's rule: unique at its shallowest depth), and forwards an explicit member that another interface's partial emits for it through the
embedded interface field rather than `this.span`, which binds the field. Go has the same split: `s.span` is the
field, and `Span(s).span()` the promoted method. Every other member keeps its implicit form.
(Guarded by `PromotedImplFieldShadow` — pointer and value receivers through the interface, an interface embedding
the promoting one whose record sorts first, a `span` field promoted from depth 1 (`promotedSpan`), from depth 2
(`deepSpan`), through a pointer embed (`ptrSpan`) and through mutual pointer embeds, where the walk must
terminate (`ringSpan`), and a control with no member of that name, which generates byte-identical — output-compared vs Go.)

### A method an embedded interface promotes is called on the interface, wherever the struct is the receiver

C# has a method that a struct promotes from an embedded interface on the struct's VALUE at most, so three forms that named it on the
struct or its box did not compile. Each now names the embedded field Go selects the method from:

- **The method value**, from a struct value as from a pointer. Go saves the interface value, and so does a method group over the field:

<!-- source: src/tests/Behavioral/PromotedInterfaceReceiver/main.cs.target:126-127 -->
```csharp
    var fromValue = d.Speaker.Speak;
    var fromPointer = (Ꮡd).Value.Speaker.Speak;
```

  Over the struct it was CS1113 where the struct declares a method of that interface itself, as `body struct{ io.ReadCloser }` with a
  `Close` of its own does. A nil interface panics where the method value is taken, as in Go, with two exceptions, both
  [known issues](../KnownIssues.md): a method value that the program never uses, and
  one that the walk cannot reach the interface for, the last form below.

  Where the walk stops before a field this package cannot name, at a type defined over another struct (`f := dh.Decode` with
  `type DH lib.Handle`, lib's `Handle{ holder }`, `holder{ decoderI }`), golib reads the field, from the struct that DH is defined over:

<!-- source: src/tests/Behavioral/DefinedTypeHiddenMethodValue/main.cs.target:116 -->
```csharp
        var f = builtin.nonnilEmbed((lib.Handle)(dh), "holder", "decoderI").Decode;
```

  Where the other package declares that type too (`f := s.LH.Decode` with lib's `type LH Handle`), the method is LH's method set
  entry, an extension, which makes no method group either. The receiver goes to a lambda that returns the forwarding one, so it is
  evaluated and copied once (both guarded by `DefinedTypeHiddenMethodValue`):

<!-- source: src/tests/Behavioral/DefinedTypeHiddenMethodValue/main.cs.target:161 -->
```csharp
        var f = ((Func<lib.LH, Func<@string>>)(recvᴛ => [GoWrapper("decoderI.Decode-fm", "DefinedTypeHiddenMethodValue/lib")] () => recvᴛ.Decode()))(s.LH);
```

- **A pointer to the struct as a type argument** (`say(w)` with `func say[T Speaker](t T)`, w a `*wrap`): the constraint proxy
  (`m_box.Value.Speaker.Speak(…)`) and the shape witness in `package_info.cs` (`self.Value.Speaker.Speak(x)`), both CS1929 over the box.
- **A pointer to a generic struct**: its method entry in the `ж<S<V>>` form takes the struct's own type parameters.

A defined type over such a struct (`type defined wrap`) has a method set entry of its own, which go2cs-gen promotes to a struct that embeds
it, in both receiver forms. The interface adapter does not write a second `ж<S>` form beside those, which made every call through a
pointer ambiguous (CS0121). (Guarded by `PromotedInterfaceReceiver`, output-compared vs Go.)

## Anonymous interfaces used as an adapter target are lifted package-wide

An inline anonymous interface used as a `GoImplement` target — internal/trace's `readBatch(r
interface{io.Reader; io.ByteReader})`, whose concrete `*bufio.Reader` argument is cast to the
inline interface — must resolve to a NAMED C# type on every side, or the raw Go structural
literal is emitted into the `package_info.cs` assembly attribute and into the adapter class
name (`bufio_ReaderжByteReader}` — the stray `}` breaks the C# parse and cascades ~75 syntax
errors across the file). `visitInterfaceType` already lifts the inline interface to a named
type (`readBatch_r`) in the visitor's per-file `liftedTypeMap`, but a cast at a DIFFERENT
file's call site (generation.go) has its own visitor and its own map, so from the file map alone
`convertToInterfaceType` would see only the raw `*types.Interface` and emit the literal.

The lift is therefore also recorded in the package-level `packageDynamicTypeNames` registry — for
FUNCTION-scoped lifts too, since a function-parameter anon interface hoists to file level and is
referenced cross-file — exactly as anonymous structs already register (`visitStructType`).
`convertToInterfaceType` resolves an anonymous `*types.Interface` through the same three steps
`dynamicStructTypeName` uses: this file's `liftedTypeMap`, then the shared registry, then a
deferred `«DYNTYPE:…»` marker resolved after the file-visit barrier. The marker survives the
adapter-name composition (`adapterTypeRef`/`valueAdapterTypeRef` skip the simple-name strip when
it is present — the marker resolves as one unit to the already-simple lifted name), and the
`GoImplement` attribute writer resolves or drops it (mirroring the implicit-conversion writer).
`registerDynamicTypeName` keeps the lexically smallest name for a signature so the winner is
well-defined even when several files lift the same shape. A site whose member is exported (so its
type must be public) reuses a registered lift only if that lift was DECLARED public
(`liftDeclaredPublic`, which reads the access modifier recorded when the lift was emitted, not a
guess from its name). An exported function's anonymous result and an exported field of the same
type therefore share one lift, in that file and in later files of the package (guarded by
`AnonLiftOnePerType`; the struct twin is in [struct-types.md](struct-types.md)). It also reuses one that no public member
of the package names (`noPublicMemberNames`, guarded by `AnonLiftPublicMember`).
<!-- Board (jj), 2026-11-20. Design premise corrected before the cut: file visits within a package are SEQUENTIAL, in
     sorted file order (conversionDriver.go, "Convert files SEQUENTIALLY"), not concurrent, so the design's part B
     (making the winner deterministic) had nothing to fix and was dropped; the cut is part A, the recorded declared
     accessibility. Residual: when a type's first lift is internal and a later exported site needs it public (and the
     publicize pre-pass did not make it public), the later site still mints its own public lift. Measured: -stdlib
     footprint 0 files on windows/amd64, linux/amd64, darwin/amd64 and linux/arm64; CNR moved AnonLiftOnePerType and
     InlineConstraintLift only. -->
Emitted form:
The declaring file, `batch.cs`:

<!-- source: src/core/internal/trace/batch.cs:49-53 -->
```csharp
internal partial interface readBatch_r /*dyn*/ :
    io.Reader,
    io.ByteReader
{
}
```

The cast site in another file, `generation.cs`:

<!-- source: src/core/internal/trace/generation.cs:167 -->
```csharp
(b, gen, var err) = readBatch(new bufio_ReaderжreadBatch_r(r));
```

And the record in `package_info.cs`:

<!-- source: src/core/internal/trace/package_info.cs:47 -->
```csharp
[assembly: GoImplement<bufio_package.Reader, readBatch_r>(Pointer = true)]
```
Guarded by
`AnonInterfaceCrossFile` (a two-file package: file A declares `describe(thing interface{ Sizer;
Namer })`, file B casts a concrete `*box` to it — the lifted name must flow into the attribute,
the adapter, and the signature).

## An anonymous interface written only as a conversion's target lifts, and the cast is parenthesized before a selector or assertion

An anonymous interface literal that appears in the package ONLY as the target of a conversion,
`interface{ String() string }(v)`, lifts to a named `/*dyn*/` interface at the conversion, as one
written at a declaration does. Without a lift the conversion had no C# type to cast to, and the
package stopped with an unresolved dynamic type. A literal some other site also writes (a `var`, a
parameter, a field) keeps that site's lift and name: a pre-pass over the package records which
literals occur only as conversion targets, and only those lift at the conversion.

A C# cast binds looser than member access, so `(T)(x).M()` would call `M` on `x` and cast the result.
When a lifted conversion is the base of a selector or a type assertion, the cast is wrapped in
parentheses; elsewhere it is not.

```go
fmt.Println(interface{ String() string }(v{1}).String())

s, ok := interface{ String() string }(v{2}).(fmt.Stringer)
fmt.Println(s, ok)

// A literal another site also writes keeps that site's lift.
c := interface{ Foo() int }(v{3})
var d interface{ Foo() int } = v{3}
```

<!-- source: src/tests/Behavioral/ConversionOnlyInterfaceLiteral/main.cs.target:20-46, 49 -->
```csharp
internal partial interface main_type /*dyn*/ {
    @string String();
}

internal partial interface main_d /*dyn*/ {
    nint Foo();
}

internal static partial void main() {
    fmt.Println(((main_type)(new v(1))).String());

    var (s, ok) = ((main_type)(new v(2)))._<fmt.Stringer>(ᐧ);
    fmt.Println(s, ok);

    var c = (main_d)(new v(3));
    main_d d = new v(3);
    fmt.Println(c.Foo(), d.Foo());

    switch (((main_type)(new pжmain_type(Ꮡ(new p(5))))).type()) {
    case v t: {
        fmt.Println("v", t.n);
        break;
    }
    case ж<p> t: {
        fmt.Println("*p", t.n);
        break;
    }}
…
}
```

A conversion whose literal has no other site and no name of its own takes the function's `_type`
name, as a lifted type assertion target does. A defined type declared over the same literal,
`type adder interface{ Sum() int }`, is no such site: it declares `adder` and lifts nothing. An empty literal, `interface{}(x)`, is `any` and never
lifts; a literal passed as a call argument was already lifted under the parameter's name. A literal
that names a type parameter, `interface{ Get() T }(b)` in a generic function, lifts to a generic interface of that
function, `gv_type<T>`; where the package asserts to an unnamed interface with the same methods, the conversion refuses the
literal by name (see [Known issues](../KnownIssues.md#an-anonymous-struct-or-interface-over-a-type-parameter-is-refused)).

Guarded by: `ConversionOnlyInterfaceLiteral` (a selector and a type assertion on a conversion-only
literal, and the shared-literal control, output-compared with Go), `AnonInterfaceConversion`
(unchanged: its declared literals keep their names), the converter test
`TestNamedMapAndConversionOnlyInterfaceLiteralsLift`, `UnnamedTypesInTypes` (the generic function's literal), and the
refusal pin `TestKnownIssueAssertedUnnamedTypesAreRefusedPinned`.
<!-- 2026-12-15, P6 item D (G's shape). Red at 6d105ec583: the guard project fails conversion with 1 unresolved dynamic
     type. A first cut that lifted at every conversion renamed AnonInterfaceConversion's main_d to main_type, which is
     why the conversion-only pre-scan exists. Census over std (with tests) and 58 atlas modules on three GOOS: the only
     sites are reflect/all_test.go:8695-8696, both call arguments lifted already, so the footprint is predicted 0.
     Correction 2026-12-16: the atlas population is 42 module roots, not 58 (the D seat post's figure; corrected on
     the mailbox the same day). The D fold leaves a literal naming a type parameter to the refusal (P3 SHOULD-FIX 2). -->

## Another package's anonymous interface that embeds named interfaces takes that package's lift, and inherits what it embeds
<!-- board (ii), 2026-11-20: goldmark's html.WithWriter returns interface{ renderer.Option; Option }, and a call
     passing that result on as a renderer.Option refused the conversion with "Unresolved dynamic struct type". -->

A package that returns, accepts or stores an anonymous interface lifts it and publishes the lift (a
`GoDynamicTypeLift` record plus a `public partial interface` line in its `package_info.cs`). An importer that
holds a value of that type names the producer's lift. An interface made only of embedded interfaces names no
package of its own, so the importer searches its direct imports' published lifts for one with the same type text;
the lexically smallest import path wins, as for a reused anonymous struct. An interface with explicit methods asks
the package that declares those methods first.

The lift declares every embedded interface as a C# base, so a value of the lift IS each interface it embeds.
Passing it where one of those is expected needs no adapter and records no `GoImplement`.

Go, in the producer:

<!-- source: src/tests/Behavioral/AnonIfaceEmbedCrossPackage/embedlib/lib.go:19-24 -->
```go
func With(n int) interface {
	Option
	Other
} {
	return &both{n}
}
```

The producer's lift:

<!-- source: src/tests/Behavioral/AnonIfaceEmbedCrossPackage/embedlib/lib.cs:21-25 -->
```csharp
public partial interface With_R0 /*dyn*/ :
    Option,
    Other
{
}
```

Go, in the importer:

<!-- source: src/tests/Behavioral/AnonIfaceEmbedCrossPackage/main.go:28-33 -->
```go
	fmt.Println(useOption(lib.With(3)))
	fmt.Println(useOther(lib.With(3)))
	fmt.Println(useOption(lib.WithMixed(4)))
	fmt.Println(lib.WithMixed(4).Extra())
	fmt.Println(lib.Take(mine{}))
	fmt.Println(lib.Take(lib.With(6)))
```

The importer's C#, where `lib.With(3)` passes straight into a `lib.Option` parameter and a local `mine` value
reaches `Take`'s `With_R0` parameter through the importer's usual value adapter:

<!-- source: src/tests/Behavioral/AnonIfaceEmbedCrossPackage/main.cs.target:27-32 -->
```csharp
    fmt.Println(useOption(lib.With(3)));
    fmt.Println(useOther(lib.With(3)));
    fmt.Println(useOption(lib.WithMixed(4)));
    fmt.Println(lib.WithMixed(4).Extra());
    fmt.Println(lib.Take(new mine()));
    fmt.Println(lib.Take(lib.With(6)));
```

The match is by printed signature, so it is made only where the signature names one Go type: every method,
embedded ones included, exported, and no type parameter anywhere in a method signature. `interface{ run() int }`
written in this package, with its own unexported `run`, is a different type from an import's interface of the
same spelling, and keeps this package's lift. A conversion that reaches such an interface before this package lifts
it (main converts `mkRun(9)` to a named interface, and `mkRun` is declared later in the file) records the
`GoImplement` pair under a marker, and the package-info writer resolves the marker on the implementation side as it
does on the interface side: `[assembly: GoImplement<useRun_r, runs>]`.

Limits: the search covers DIRECT imports only, so a value whose anonymous type comes from a package reached only
through another one still refuses by name. When two imports each lift the identical interface, the lexically
smallest import path wins, so a value from the other import's API does not convert; that two-lift class stays open
for interfaces. And a producer lifts one Go type once per site that spells it (a result and a struct field each get
their own lift), so two such lifts in one package do not convert to each other; that is board (jj).

Guarded by: `AnonIfaceEmbedCrossPackage` (nested library `embedlib`): an embedded-only result passed as each
interface it embeds, a mixed result and its explicit method, a local value into an embedded-only parameter, a
library result into it, an assignment to a named interface, and the importer's own `interface{ run() int }` beside a
library lift of the same spelling. The output equals `go run`.

## An anonymous interface lifted out of a GENERIC declaration binds its type parameters, and each instantiation's concrete lift derives it

Go 1.26's crypto/x509 declares `type constraints[T, V any] struct { permitted, excluded interface{
query(V) (T, bool) } }` and fills it from functions returning `interface{ query(string) (string, bool)
}`. The field's anonymous interface mentions `T` and `V`, so its lift is a GENERIC declaration of its
own, `constraints_permitted<T, V>`, and the struct names it constructed (lifted non-generic, both names
would be unbound, CS0246). As with a lift out of
a generic function, only the parameters the shape uses are bound and no constraint clause is emitted:
the enclosing declaration's clauses govern every use. Within that one declaration the same shape is
one type, so `excluded` reuses `permitted`'s lift; across declarations a lift that closes over type
parameters is never shared or registered by signature, since `T` means something else elsewhere.

In Go, `interface{ query(string) (string, bool) }` is ONE type whether it is a function's result or
`constraints[string, string].permitted`; in C# the function's result is a lifted dyn interface of its
own. So each concrete instantiation of the generic struct writes one partial part making that shape's
lift DERIVE the closed generic, an implicit reference conversion, and the derived lift's member is
declared `new` because it redeclares the inherited one (CS0108 otherwise). Both are deferred markers
resolved after the file-visit barrier, so the lift named may live in any file of the package; a shape
no lift claimed resolves to an empty line, and the marker on every other dyn member resolves to nothing.
Emitted form:

<!-- source: src/tests/Behavioral/GenericLiftedInterfaceField/GenericLiftedInterfaceField.cs.target:7-11, :16-17, :37-39 -->
```csharp
partial interface constraints_permitted<T, V> /*dyn*/ {
    (T, bool) query(V _);
}
partial interface newCounter_R0 : constraints_permitted<ж<counter>, nint> {}
partial interface newDNS_R0 : constraints_permitted<@string, @string> {}
    …
    internal constraints_permitted<T, V> permitted;
    internal constraints_permitted<T, V> excluded;
…
internal partial interface newDNS_R0 /*dyn*/ {
    new (@string, bool) query(@string _);
}
```

Every other value takes the route a declared generic interface's conversions take. A conversion reads the slot's
type where the type arguments are already substituted (`held[int]{src: c}` converts `c` to `interface{ Get() int }`),
so the converter finds the declaration by its method's position, reads the arguments from the method signatures, and
names the lift at them: `new intsжheld_src(Ꮡ(new ints(8)))` with its record `GoImplement<ints, held_src<nint>>`, and
inside generic code the open pair, `GoImplement(typeof(counter<>), typeof(held_src<>), Pointer = true)`:

<!-- source: src/tests/Behavioral/GenericInPlaceInterface/GenericInPlaceInterface.go:96 -->
```go
func (c *counter[T]) hold() held[T]  { return held[T]{src: c} }
```
<!-- source: src/tests/Behavioral/GenericInPlaceInterface/GenericInPlaceInterface.cs.target:105 -->
```csharp
internal static held<T> hold<T>(this ж<counter<T>> Ꮡc) { return new held<T>(src: new counterжheld_src<T>(Ꮡc)); }
```
The generic field's value read back into the closed shape (`var q interface{ Get() int } = h.src`), or passed to
another declaration's parameter, takes the interface-to-interface adapter (`held_srcᴠread_s<nint>.ᐧFrom(h.src)`).

Another package converts to the lift by the same route. The package that writes the interface records the lift's name
under the place of the interface's first method, `GoDynamicTypeLift(hex("generic interface at slots.go:5:17"), "Held_Src")`,
since the type parameter in the interface's Go text means something else in every declaration. The importer reads
the record and names the lift at its own arguments:

<!-- source: src/tests/Behavioral/GenericInPlaceInterfaceCrossPackage/main.go:39 -->
```go
	h := slots.Held[int]{Src: &ints{1}}
```
<!-- source: src/tests/Behavioral/GenericInPlaceInterfaceCrossPackage/main.cs.target:53 -->
```csharp
    var h = new slots.Held<nint>(Src: new intsжHeld_Src(Ꮡ(new ints(1))));
```
A package converted before these records existed has none, and a conversion to its lift stops with the
unresolved-type message. (Guarded by `GenericInPlaceInterface` and `GenericInPlaceInterfaceCrossPackage`,
output-compared to Go, and by `TestInPlaceInterfaceReadsItsArguments`.)<!-- 2026-12-21, P1 pair E item 5: the slot's instantiated type carried no
name, so each such conversion wrote the Go text and the run was refused; the read back into the closed shape was
CS0266 and stood here as not covered. -->
(Guarded by `GenericLiftedInterfaceField`: two instantiations, value and pointer receivers, a value
called through both its concrete interface and the generic field, and Go's structural assertion on the
field, output-compared to Go; and by `TestLiftedInterfaceFieldOfAGenericStructCarriesItsTypeParameters`.)

## An INITIALIZED var lifts its explicit anonymous declared type too — and a blank name lifts from the GO identifier

`visitValueSpec` lifts a var whose DECLARED type is an anonymous struct/interface literal on the
BODYLESS arm (`var x struct{…}`) and on the **initialized** arm alike. Unlifted, the raw Go text
would land in both the declaration type and the value adapter's class name — and its braces close the
C# member, making every following declaration in the file read as a namespace-level one:<!-- before
2026-08-09 only the bodyless arm lifted -->

```go
// crypto/ecdh's test half opens with the documented-interface witness idiom:
var _ interface{ Equal(x crypto.PublicKey) bool } = &ecdh.PublicKey{}
```
<!-- illustration: not converter output -->
```csharp
// unlifted — CS1519/CS1002 at the site, then CS0106 on every remaining member, CS1022 at EOF:
internal static interface{Equal(x crypto.PublicKey) bool} _ᴛ1ʗ =
    new ecdhꓸPublicKeyжinterface{Equal(x crypto.PublicKey) bool}(Ꮡ(new ecdhꓸPublicKey()));
// lifted:
partial interface _ᴛ1 /*dyn*/ { bool Equal(cryptoꓸPublicKey x); }
internal static _ᴛ1 _ᴛ1ʗ = new ecdh.ΔPublicKeyж_ᴛ1(Ꮡ(new ecdhꓸPublicKey()));
```

The initialized arm performs the bodyless arm's lift (both the struct and the interface
twin). Ordering is not a constraint: the adapter name is minted EARLIER in the same iteration by
`convertToInterfaceType`, but as a deferred `«DYNTYPE:…»` marker, so a lift registered afterwards
still resolves it at the file-visit barrier.

The lift is named from the **GO** identifier, not from `csIDName`. For an ordinary name the two
agree (`csIDName` is that name sanitized, and `getUniqueLiftedTypeName` re-sanitizes its
argument), but a BLANK `_` var's `csIDName` is a synthesized temp (`_ᴛ1ʗ`) that exists in no Go
scope — so `getUniqueLiftedTypeName`'s `typeExists` check cannot see it and hands the type the
field's own name back, giving one class a nested type and a field both called `_ᴛ1ʗ` (CS0102).
Passing `_` finds the blank var among the package's defs and bumps the type to `_ᴛ1`, distinct
by construction. (Guarded by the `AnonInterfaceVarWitness` behavioral test — two blank witnesses
over different anonymous interfaces, a NAMED anonymous-interface var that is then called through
its adapter, an anonymous-struct declared type, and a local interface value of the witness type,
output-compared vs Go; and by `crypto/ecdh`'s converted test suite, which is where the shape
occurs.)

## A collision-renamed type's pointer adapter composes on the package qualifier, never the whole-type alias

A COLLISION-RENAMED type resolves through a whole-type `global using` alias — `imageꓸRGBA` =
`go.image_package.ΔRGBA`, `ecdhꓸPublicKey` = `go.crypto.ecdh_package.ΔPublicKey` — which is a
single IDENTIFIER, not a qualified path. The adapter is a MEMBER of the declaring package's
class, so composing the adapter infix onto the alias names nothing: `imageꓸRGBAжImage`,
`ecdhꓸPublicKeyж_ᴛ1`, CS0246. The base is rebuilt as the file's package qualifier plus the
type's EMITTED simple name — what the declaring generator composed the class from — giving
`image.ΔRGBAжImage` / `ecdh.ΔPublicKeyж_ᴛ1`.

Both the FOREIGN-adapter arm and the SAME-ASSEMBLY arm (the `-tests` production-under-test package,
which compiles into the test assembly) need this rebuild, though it only bites a type that is BOTH
collision-renamed and adapted. crypto/ecdh shows both halves side by side: `PrivateKey` is not
renamed and renders `ecdh.PrivateKey`, while `PublicKey` is renamed and needs the rebuild.
Both arms share `wholeTypeAliasAdapterBase`, which returns any render that already carries a
qualifier untouched — so it is a no-op for every un-renamed type. (The same-assembly arm is a
`-tests`-only shape, so its guard is `crypto/ecdh`'s converted test suite rather than a behavioral
project; the foreign arm's twin is guarded by `CrossPkgUser`.)

## Every type-name render resolves a lifted anonymous struct cross-file

The registry/marker resolution above serves more than two dedicated call sites
(`dynamicStructTypeName`'s `ж.of(…)` address-of-field form and `convertToInterfaceType`): the
GENERAL type-name renderers — `getAliasQualifiedTypeName`/`getFullyQualifiedTypeName`, which every other emission
path reaches (heap-box declarations, casts, generic arguments…) — use it too. Falling through to raw
`t.String()` Go text on a `liftedTypeMap` miss would, for a range over a package-level anonymous-struct
slice declared in a SIBLING file with the loop variable escaping to a heap box, stringify the
element type into the box declaration: bytes' `compareTests` (`[]struct{a, b []byte; i int}`,
declared in compare_test.go, ranged from the earlier-sorted bytes_test.go) would emit
`ref var tt = ref heap(new struct{a <>byte; b <>byte; i int}(), …)` — CS1526 plus a parser cascade
across all of bytes.<!-- the ~170-error cascade was Phase-4 blocker B8 -->

Both renderers resolve a NON-EMPTY anonymous struct/interface through
`deferredDynamicTypeName` before the `t.String()` fall-through: the shared
`packageDynamicTypeNames` registry (the declaring file may already have been visited — file
visits run in deterministic sorted-file order), else the deferred `«DYNTYPE:…»` marker. The
empty `struct{}`/`interface{}` are excluded — their raw signatures intentionally map to
`EmptyStruct`/`any` downstream. The marker payload is the HEX-ENCODED signature rather than
the raw text: these general render paths flow through string transformation passes
(`convertToCSTypeName` rewrites every `[`/`]` to `<`/`>`, alias handling splits on `.`) that
would corrupt an embedded raw signature before the post-barrier resolution could match it back
to the registry; hex digits pass through every transform untouched, and the encoding is a pure
function of the signature so equal signatures still render the identical (comparable) string.
Emitted form:

The declaring file, `zvars.cs`, which is visited after the reference. `compareTests` is pure data, so it is
built on its first read inside a `[GoLazy]` holder (see
[A pure-data var is built on its first read](variable-initialization-order.md#a-pure-data-var-is-built-on-its-first-read-never-in-the-static-constructor)),
and `main.cs` reads it through the accessor go2cs-gen's `LazyHolderGenerator` writes:

<!-- source: src/tests/Behavioral/AnonStructCrossFile/zvars.cs.target:6-10 -->
```csharp
partial struct compareTestsᴛ1 /*dyn*/ {
    internal slice<byte> a, b;
    internal nint i;
}
[GoLazy] partial class lazyᴛcompareTests { internal static slice<compareTestsᴛ1> compareTests = [
```

The range and the heap box in `main.cs`:

<!-- source: src/tests/Behavioral/AnonStructCrossFile/main.cs.target:8-10, 14 -->
```csharp
foreach (var (_, vᴛ1) in range(compareTests)) {
    ref var tt = ref heap(new compareTestsᴛ1(), out var Ꮡtt);
    tt = vᴛ1;
…
}
```

Guarded by `AnonStructCrossFile` (`zvars.go` declares `compareTests` and sorts after `main.go`,
forcing the marker path; `avars.go` declares `sizeTests` and sorts before it, taking the direct
registry hit — main.go ranges over both with `&tt`/`&st` forcing the heap box, output-compared vs
Go).

## An assertion to an anonymous struct matches the identical type, whichever function wrote it

Go has one type for every `struct{ X, Y int }` in a program. The converter lifts it to a C# struct in each function that
spells it, so a value made in one function and asserted in another is, to C#, a different type. `builtin.TryTypeAssert`
answers it in its last tier: `GoReflect.AreIdenticalAnonymousStructs` compares the two lifts by Go's rule (the same
fields in the same order, each with the same name, type, tag and embedding, and one declaring package when a field is
unexported), and `CopyAnonymousStruct` copies the value into the asserted struct. The answer is cached for each pair of
types. A type declared inside a function is lifted with the same marker but is a defined type, identical only to itself.
`builtin.AreEqual` asks the same question when two interface values hold different C# types, and then compares them field
by field (`AnonymousStructsEqual`), so `==`, a switch case and the keys of a `map[any]V` or a `sync.Map` find the value the
other function wrote (`AnonStructEquality`).

A field that refers to another anonymous struct, such as `*struct{ Val int }`, has a C# type per function as well, so two
field types are compared through their type arguments, and two packages' lifts of one anonymous interface by their methods.
Copying such a field carries a nil across, and an array element by element, since both are values. It panics for a slice,
map, pointer, channel or func that is not nil, because a copy would no longer share what the original refers to
([Known issues](../KnownIssues.md#the-same-anonymous-struct-written-in-two-functions-compares-unequal-in-an-interface)).

A type-switch label takes the assertion's guard form for the same reason, since a C# type pattern matches one lift only:

<!-- source: src/tests/Behavioral/AnonStructAssertIdentity/main.cs.target:312-313 -->
```csharp
        case {} Δv when Δv._<main_type>(out var v): {
            fmt.Println("case X, Y", v.X, v.Y);
```

Between two packages `reflect` still sees two types, and so does an assertion to a pointer, slice or map of the struct
([Known issues](../KnownIssues.md#the-same-anonymous-struct-written-in-two-functions-compares-unequal-in-an-interface)).
(Guarded by `AnonStructAssertIdentity`, `AnonStructAssertFieldTypes` and GolibTests `AnonymousStructAssertTests`.)

## A lifted type name is unique across the PACKAGE, and the `-tests` variant inherits production's

Resolution (above) is one half; **naming** is the other. Every lifted type — an anonymous
struct/interface, or a function-local declaration hoisted out of its body — is emitted as a
**nested type of the single `<pkg>_package` partial class**, so its name has to be unique across
the whole package. A per-FILE uniquing set would be a scope narrower than the emission
target: two sibling files whose lifts reach for the same generated name would each believe the name
free and both declare it.

Both spellings a lift can start from are exposed to this. An anonymous type with no name of its
own falls back to the generic `type` (rendered `Δtype`, then `Δtypeᴛ1`, `Δtypeᴛ2`, … per
collision), and a function-local declaration is prefixed with the **method name only** — which
sibling files legitimately share, since Go allows one `probe` method per receiver type.
encoding/gob has both at once: production `type.cs` and the internal-variant `encoder_test.cs`
each lift a differently-shaped `struct{…}` to `Δtype`/`Δtypeᴛ1`, and with a per-file set the class
would carry two definitions of each — CS0579 on the doubled type attribute its generated part carries, plus
CS0111/CS0557 on every
member `go2cs-gen`'s `TypeGenerator` emits for the duplicate.<!-- 32 errors, the whole package blocked,
at the time --> Note the failure is **not** avoided when the two anonymous structs happen to be
structurally identical: the second `/*dyn*/` is still a duplicate attribute.

The claim set is therefore package-scoped (`packageLiftedTypeNames`, reset per package/variant),
with two deliberate exemptions:

- A `[module: GoManualConversion]` file **does not claim**. Its emission is redirected to a
  non-compiled `.cs.auto` review sibling, so a claim there would push a real file's type name to a
  higher ordinal for a declaration that never compiles. Those visitors keep the per-file set alone.
- The `-tests` **INTERNAL** variant is pre-seeded with the names the production conversion claimed
  (`productionLiftedTypeNames`). That variant emits its `_test.go` files into the production
  package class while the production `.cs` on disk are **not** regenerated, so those names are
  immutable and the test-side lift is the side that moves — the same production-pinned rule
  `testMethodRenames` applies to declarators and the production-pinned hoist seed applies to literal fields.<!-- the
  Tier-C hoist seed -->
  The seed is the production run's live claim set, captured in `convertTestVariants` before the
  first variant's `resetPackageState` (production conversion runs moments earlier in the same
  process). The **EXTERNAL** variant is not seeded: its `<pkg>_test_package` is a separate class
  and may reuse every production name freely.

<!-- illustration: not converter output -->
```csharp
// type.cs (production, pinned):        encoder_test.cs (internal variant, steps around):
partial struct Δtype /*dyn*/ {  partial struct Δtypeᴛ7 /*dyn*/ {
    internal nint r7;                       internal nint A;
}                                       }
```

Residual: two package-level anonymous structs that are structurally IDENTICAL but declared in
different files still lift to two distinct C# types (one Go type split in two) rather than
sharing one. That combination cannot compile either (it is the CS0579 case above); unifying them needs the second
declaration's *emission* suppressed, not just
its name reused.

Guarded by `AnonStructCrossFile`'s `bvars.go`/`yvars.go` (both manifestations, straddling
`main.go` so file order is exercised in both directions) and, for the `-tests` seed,
`TestTestVariantPinsProductionLiftedTypeNames`.

## Function-literal parameters share the body scope
Go declares parameters in the function block, so a body-level `fpath, err := ...` REUSES a literal's `err` parameter. The variable analysis gives literals ONE merged scope (params + body declarations) mirroring real function declarations; a separate param scope had made the `:=` a shadow declaration beside later reuses (CS0841/CS0128, os CopyFS's WalkDir literal). Guarded by `LambdaFunctions` (`probe`).

## System-colliding local type names are root-qualified in assembly attributes
A Go package can name one of its own exported types after a top-level C# `System` type — internal/profile's `ValueType`, go/ast's `Object`, bytes' `Buffer`. The `GoImplement`/`GoImplicitConv` assembly attributes generated in `package_info.cs` sit at **file scope**, before the `namespace` line, where both `using System;` (a csproj global using) and `using static go.<pkg>_package;` are active — so a bare `ValueType` is ambiguous between `System.ValueType` and the package type (CS0104). The emitter root-qualifies any bare, dotless type name matching a top-level type name of `System` at the package class. A type named like a namespace at the root of the framework, `System` or `Microsoft`, is qualified the same way: there the bare name is the namespace (CS0118), `TypeNamedSystem`.

The csproj template also imports `System.Numerics` as a global using, so the same ambiguity reaches that namespace's top-level types: go-redis v9's `Vector` and gogo/protobuf's `Complex` failed with CS0104. The set is therefore the WHOLE public top-level surface of both namespaces at net10.0 (230 `System` names, 44 `System.Numerics` names), not a sample: a curated `System` list had left out `HashCode` and `DayOfWeek`, which failed the same way. `SystemCollidingTypeNamesTests` (GenTests) re-derives the set from the framework the tests run on and from the templates' global usings, and fails on any difference, so a .NET hop that adds a type cannot leave it short (docs/DotNetMigration.md 5.4):

<!-- source: src/tests/Behavioral/SystemCollidingTypeName/package_info.cs:39-44 -->
```csharp
[assembly: GoImplement<go.main_package.Complex, message>(Pointer = true)]
[assembly: GoImplement<go.main_package.DayOfWeek, message>(Pointer = true)]
[assembly: GoImplement<go.main_package.HashCode, message>]
[assembly: GoImplement<go.main_package.ValueType, message>(Pointer = true)]
[assembly: GoImplement<go.main_package.ValueType, message>]
[assembly: GoImplement<go.main_package.Vector, message>]
```

Foreign types are always package-qualified already (dotted) and are left untouched; a name listed without arity can root a reference that would not have collided (ValueAndInterfaceEmbedUnion's `Converter` interface, beside the generic `System.Converter<TInput, TOutput>`), which is harmless. (Guarded by the `SystemCollidingTypeName` behavioral test.)

Only a name the package itself declares is rooted. The converter writes a Go func type as the framework delegate,
`Action` or `Func<…>`, so a generic type instantiated over one records the delegate bare, and rooting it at the
package class named a type that does not exist there (CS0426). The rooter consults the listed names the package
declares as package-scope types, with those of the package an external test package tests, so a delegate stays
bare beside a declared `Int32` that is rooted:

<!-- source: src/tests/Behavioral/GenericFuncTypeArgImplement/package_info.cs:40-44 -->
```csharp
[assembly: GoImplement<Box<Action>, Getter>]
[assembly: GoImplement<Box<Func<go.main_package.Int32, go.main_package.Int32>>, Getter>]
[assembly: GoImplement<Box<Func<nint, @string>>, Getter>]
[assembly: GoImplement<Box<Func<nint>>, Getter>]
[assembly: GoImplement<Box<go.main_package.Int32>, Getter>]
```

A type declared inside a function is lifted under a prefixed name (`main_Int32`), so it never reaches the set's
spelling.
<!-- G, 2026-12-16, P3's NOTE2 from the C2 #7 read. At the base converter the row's package_info roots every
     Action and Func, CS0426 x8. -->
Guarded by: `GenericFuncTypeArgImplement` (`Box` over a func type with no parameters, with parameters and results,
inside a slice and a map, over a declared `Int32` and a func of it, and a pointer-receiver `PBox`; values vs Go).

The csproj also carries a global `using System.Numerics;`, so the set holds that namespace's public non-generic types (`BigInteger`, `BitOperations`, `Complex`, `Matrix3x2`, `Matrix4x4`, `Plane`, `Quaternion`, `Vector`, `Vector2`, `Vector3`, `Vector4`); `Vector` also stands for the generic `Vector<T>`. gonum's `mat.Vector` and prometheus common/model's `Vector` are the real cases:

<!-- source: src/tests/Behavioral/SystemNumericsTypeNames/package_info.cs:39-41 -->
```csharp
[assembly: GoImplement<go.main_package.Complex, fmt_package.Stringer>]
[assembly: GoImplement<go.main_package.Quaternion, fmt_package.Stringer>(Pointer = true)]
[assembly: GoImplement<go.main_package.Vector, fmt_package.Stringer>]
```

The generic-only names (the generic-math interfaces such as `INumber<TSelf>`) are left out: only a Go generic type of the same name and arity could meet one. (Guarded by `TestSystemNumericsTypeNamesAreQualified` and the `SystemNumericsTypeNames` behavioral test.) <!-- 2026-12-15, atlas class #7 (P6, claude/p6-atlas-naming). -->

## A name both `-tests` variant classes declare is qualified with the FILE's anchor class
The same file-scope ambiguity has a second source under `-tests`. The test metadata carries a
`using static` for the package under test (`<pkg>_package`), for its internal test bridge
(`<pkg>_internal_test_package`) **and** for the external suite (`<pkg>_test_package`) — the last so an
attribute argument can name a type the external test files declare.<!-- B3 --> A Go package is free to declare the same
simple type name on both sides,
and encoding/gob does: `Point` and `Vector` are declared by `codec_test.go` (package `gob`) and
again by `example_encdec_test.go` / `example_interface_test.go` (package `gob_test`). A bare
reference then binds to neither (CS0104).

Such a name is emitted **class-qualified**, with the class the metadata FILE anchors to — its first
class, which is also what the `go2cs-gen` generators host output in:

In `package_info_internal_test.cs`, anchored at the internal test bridge class:

<!-- source: src/core/encoding/gob/package_info_internal_test.cs:25-26 -->
```csharp
[assembly: GoImplement<go.encoding.gob_internal_test_package.Point, Squarer>]
[assembly: GoImplement<go.encoding.gob_internal_test_package.Vector, Squarer>]
```

In `package_test_info.cs`, anchored at the external test class:

<!-- source: src/core/encoding/gob/package_test_info.cs:27 -->
```csharp
[assembly: GoImplement<go.encoding.gob_test_package.Point, Pythagoras>]
```

The anchor is a property of the file, **not** of the variant writing it: the external variant also
merges its production-anchored partition into `package_test_info.cs`, and a bare local reference
there still means the production class — the very invariant the record split<!-- B4/B5 --> relies on
(`isTestAnchoredImplementRecord`: "a BARE impl name is a type declared in the external test package
itself"). Making the reference explicit states that invariant instead of assuming it. Because the
qualification runs LAST in the name pipeline — after `stripLocalTypeQualifier` — both arrival forms
(bare from the declaring variant, class-qualified then stripped from the other) converge on ONE
canonical spelling, so the merge HashSet still dedupes them to a single record.

The name set is computed once per `-tests` conversion from the two loaded variants and is empty
otherwise, so nothing outside `-tests` changes.<!-- check-no-regression: byte-identical across the
behavioral corpus, 495 behavioral projects at the time --> Guarded by
`TestAmbiguousVariantTypeNamesAreClassQualified`.

## A struct-literal interface field takes a pointer element's adapter
A composite struct literal whose field is an INTERFACE type, initialized with a POINTER element whose pointer-receiver method set satisfies that interface, must record and route the same `*T`→interface adapter a call argument does — `&handlerWriter{l.Handler(), &logLoggerLevel, capturePC}` (log/slog SetDefault), where field `level` is `Leveler` and `*LevelVar` implements Leveler via a pointer-receiver `Level()`. The struct-field interface routing (`checkStructFields`) records/routes a NAMED VALUE element that satisfies the field (`DecodingError{InvalidIndexError(idx)}`); matching only a `*types.Named` element would let a POINTER element fall through, record no `GoImplement<LevelVar, Leveler>(Pointer = true)`, and pass the box `ᏑlogLoggerLevel` bare to the interface-typed constructor parameter (CS1503). The detection takes the concrete satisfying type from the element OR the pointee of a POINTER element (`types.Implements` tested on the element's own pointer method set, the non-interface guard tested on the pointee), so a pointer element records and routes exactly like the value case:
<!-- illustration: not converter output -->
```csharp
new handlerWriter(l.Handler(), new LevelVarжLeveler(ᏑlogLoggerLevel), capturePC)
// [assembly: GoImplement<LevelVar, Leveler>(Pointer = true)]  -- in package_info.cs
```
The record flows through the existing pointer-target arm of `convertToInterfaceType` (the `ж<T>`-wrapped name unwraps to `GoImplement<T, Iface>(Pointer = true)`, and the render wraps the box in the generated `TжIface` adapter), so a same-package local (`streamWriter`→`io.Closer` in net/http/fcgi) and a foreign pointee (`*ast.SelectorExpr`→`ast.Expr`, `*Basic`→`Type`, `*Func`→`Object` in go/types) route through their local or foreign adapters uniformly. Positional and keyed literals both resolve their field (a keyed element renders `d: new SettingжDescriber(Ꮡs)`); a value element is unchanged, and an element that is already an interface is the next section. (Guarded by the `PointerInterfaceStructField` behavioral test — a pointer-receiver-only implementer placed in an interface-typed struct field, positional via an addressed global and keyed via an addressed local, output-compared vs Go.)

## A struct-literal interface field takes an interface value of another type through its adapter
C# relates two interface types only when one derives from the other, which the converted code declares when the Go
interface embeds the other. So in `holder{dp}`, with `dp` a `Dep` and the field an `Obj` that `Dep` does not embed, the
element converts through the pair's adapter, as the keyed `holder{O: dp}`, a slice, array or map element, an
assignment, a send and a `return` do. The bare value was passed to a constructor that has no parameter for it (CS1503):

<!-- source: src/tests/Behavioral/LiteralInterfaceField/main.cs:117 -->
```csharp
var h = new holder(DepᴠObj.ᐧFrom(dp));
```
`recordStructFieldInterfaceCasts` routes the element whenever its type is an interface that is not the field's own type,
so the typed literal, the elided one (`[]holder{{dp}}`) and the elided pointer one (`[]*holder{{dp}}`) all convert.
`convertToInterfaceType` then decides: an interface that embeds the field's type is passed as it is, and an `any` field
takes any value as it is. A nil `dp` gives a nil field, because the site calls `ᐧFrom`. (Guarded by the
`LiteralInterfaceField` behavioral test, output-compared with Go.)

## The struct-field interface routing also fires on an ELIDED element composite
The routing above starts on the TYPED composite path (`checkStructFields`, reached from
`convCompositeLit`'s `*types.Named`/`*types.Struct` arms). An **elided** element composite — the inner
`{v0, v1, …}` of a `[]struct{…}{…}` / `map[K]struct{…}{…}` / `[N]struct{…}{…}`, which drops the repeated
struct type and resolves it by inference (`compositeLit.Type == nil`) — takes the separate target-typed
`new(…)` constructor branch, which emits its element values through `convExprList`. Without interface
recording and routing there, a struct field of interface type in such a literal would be passed bare: a
POINTER form would lose its `new TжIface(…)` adapter wrap, and a VALUE form whose concrete is used *only* in
the elided literal (never converted to the interface anywhere else) would never be `GoImplement`-recorded, so
no `partial struct T : Iface` would be generated for it. Both compile to **CS1503**. errors' `wrap_test` has
exactly this shape: `[]struct{ err error; … }{ {&poser{…}, …}, {errorUncomparable{}, …} }`, beside a
`multiErr{poser}` slice-element cast that takes a *different* path.

The interface-field record+route loop is a shared
`recordStructFieldInterfaceCasts(compositeLit, structType, callContext)`, called from **both** the
typed path and the elided path (against the inferred `*types.Struct`), so an elided struct composite routes
its interface fields identically:
<!-- illustration: not converter output -->
```csharp
new(new poserжerror(poser), err1, true)                      // *poser  → error  (Pointer = true)
new(new errorUncomparableжerror(Ꮡ(new errorUncomparable())), …)  // *errorUncomparable → error
new(new errorUncomparable(), …)                               // value form: partial struct : error boxes
// [assembly: GoImplement<poser, error>(Pointer = true)] + <errorUncomparable, error>[(Pointer = true)]
```
Both paths run the same logic (same keyed-vs-positional field resolution, same value/pointer method-set
satisfaction test), so the elided path inherits every guard the typed path carries (the gif keyed-field
bogus-record avoidance, the `types.Implements` pointee test). The pattern is overwhelmingly a test-code
shape, so ordinary production packages do not exercise it.<!-- an isolated A/B full-reconvert of a production
cross-section (fmt, errors, net/http, encoding/json, flag, go/types, os, time, text/template — 172 .cs)
showed zero production emission change when the elided path took the routing --> (Guarded by the
`ElidedStructInterfaceField` behavioral test — a pointer-receiver `*pointerErr`
and a value-receiver `valueErr`, each used *only* in an elided `[]struct{ err error; … }{…}`, output-compared
vs Go; without the routing the bare box / bare value fails CS1503 on both.)

**And on the elided POINTER element composite.**<!-- 2026-07-31 --> There are *three* composite paths, not
two: `[]*struct{…}{{…}, …}` — Go's shorthand where the `&` is implied — has its own arm in
`convCompositeLit`, reached before the elided-struct arm above and emitting `Ꮡ(new T(…))` rather than
the target-typed `new(…)`. That arm marks `any` field literals and also calls
`recordStructFieldInterfaceCasts`, or a concrete element in an interface slot would reach the
generated constructor bare. net `ip_test`'s `[]*struct{ in IP; str string; byt []byte; error }` — an
**embedded** `error` field — would hand a `ж<AddrError>` to the `error` parameter with no
`AddrErrorжerror` wrap (CS1503). The arm makes the same record+route call its two siblings do:

<!-- illustration: not converter output -->
```csharp
Ꮡ(new ipStringTestsᴛ1(new IP(…), "?0123456789abcdef"u8, default,
    new global::go.net_package.AddrErrorжerror(Ꮡ(new AddrError(Err: …, Addr: …)))))
```

Each of the three paths carries its own field-marking sequence
(`markStringFieldLits` / `markAnyFieldLits` / `recordStructFieldInterfaceCasts`), so a field-marking rule
has to reach all three — the same shape-versus-its-pointer-composition asymmetry as *An anonymous struct
lifts from ANY depth of its declared type*. Like its sibling, this is a test-code shape. (Guarded
by the `ElidedStructInterfaceField` extension — a `[]*struct{ want string; error }` whose interface
field is **embedded**, carrying both a pointer-receiver and a value-receiver implementer.)

## A pointer to an alias of another package's type takes the original type's adapter in an interface field
A fork of a standard library package declares the original's error types under its own names, as
aliases: `type ParseError = net.ParseError`. An alias is the same type, so `&ParseError{…}` in an
`error` slot converts exactly as `&net.ParseError{…}` does, through the original type's generated
adapter, in every slot a composite reaches: an element of a slice of anonymous structs written
positionally or by key, an element through a pointer, a named struct, a map value, a variable and a
call argument.

```go
type ParseError = net.ParseError

type named struct {
	in  string
	err error
}

elided := []struct {
	in  string
	err error
}{
	{"a", &ParseError{Type: "IP address", Text: "a"}},
	{"b", nil},
}
ptrs := []*struct{ err error }{{&ParseError{Type: "CIDR", Text: "d"}}}
typed := named{"e", &ParseError{Type: "MAC", Text: "e"}}
```

<!-- source: src/tests/Behavioral/AliasedForeignErrorField/main.cs.target:37-45 -->
```csharp
var elided = slice<main_elided>([
    new("a", new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "IP address", Text: "a")))),
    new("b", default)
]);
var keyed = slice<main_elided>([
    new(@in: "c", err: new fs.PathErrorжerror(Ꮡ(new PathError(Op: "open", Path: "c", Err: fs.ErrNotExist))))
]);
var ptrs = slice<ж<main_ptrs>>([Ꮡ(new main_ptrs(new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "CIDR", Text: "d")))))]);
var typed = new named("e", new Δnet.ParseErrorжerror(Ꮡ(new ParseError(Type: "MAC", Text: "e"))));
```

The adapter is the original package's, `Δnet.ParseErrorжerror`, so the value in the slot is the
original's error, and `errors.As(err, &pe)` with `var pe *net.ParseError` finds it. The positional
slots read the element's pointee through its alias to the named type it stands for; the keyed
slots, the map value, the variable and the call argument already did. The element itself is read
through its alias as well, so a value of an alias of a named type that is not a struct takes the
original's value adapter the same way: with `type IP = net.IP`, `IP{127, 0, 0, 1}` in a positional
`fmt.Stringer` field is `new net_IPᴠStringer(new IP(new byte[]{127, 0, 0, 1}.slice()))`.

Guarded by: `AliasedForeignErrorField` (each slot above with a `net` and an `io/fs` alias, and
`errors.As` by the original name, and a `net.IP` alias value in a `fmt.Stringer` field,
output-compared with Go), and the converter test `TestAliasedForeignErrorFieldTakesTheOriginalsAdapter`
(three pointer alias slots, the alias value, and the original name as the control).
<!-- 2026-12-16, P6 item B (COORD 171613Z: client-go stdlib-fork test classes). Both forks ALIAS the standard library
     error type, so the binding to it was right; the defect was the positional field-cast pass (convCompositeLit.go
     recordStructFieldInterfaceCasts) reading `&Alias{…}`'s pointee as a *types.Alias rather than the *types.Named,
     which recorded no GoImplement and passed the box bare (CS1503). Red at master 2fee9c02ae on linux:
     sigs.k8s.io/json's internal encoding/json tests CS1503 x7 (decode_test, `wantErr error` in a function-local table),
     a module probe of k8s.io/utils' forked net shape CS1503 x1, and this row's main program CS1503 x3. With the cure
     the real sigs.k8s.io/json module's two test packages validate (the internal one 639 tests) and the module probe's
     two packages validate. P3's review (2026-12-16, SHOULD-FIX 1) found the element read cures a second shape, a value
     of an alias of a named non-struct type in a positional interface field (master: CS1503), pinned by nothing; the
     row and the unit test now carry it, and planting `implSource := eltType` back reds only that want. -->

## A keyed element's interface target is the composite's own SLOT, never the LHS variable's type
A composite literal assigned to an **interface-typed** variable converts to that interface as a
WHOLE — `visitAssignStmt`'s `convertExprToInterfaceType` (and `visitValueSpec`'s
`convInterfaceDeclValue` for a declaration) wraps the finished literal in its adapter. If `convKeyValueExpr`
*also* consulted the LHS variable's type (`context.ident`) for each keyed element, the interface would be
applied a SECOND time, to values whose real slot is not an interface at all. On a map whose element type
is a POINTER that is silently destructive: the element renders correctly as `Ꮡ(new T(…))`, the spurious
`*T → Iface` conversion adds the deref prefix, and `convertToInterfaceType`'s
"`~` of an immediate `Ꮡ(…)`" collapse then hands back the bare struct — a `map[K]*T` slot holding a
VALUE (CS0029).

os's `TestCopyFS` is the reached case: `fsys` is an `fs.FS` and the test *reassigns* it

```go
fsys = fstest.MapFS{"william": {Data: []byte("Shakespeare\n")}}   // map[string]*MapFile
```

which, with the LHS type carried into the elements, would emit `["william"u8] = new fstest.MapFile(Data: …)`
instead of `Ꮡ(new fstest.MapFile(…))`. The same literal in a `var` declaration, as a call argument, or
assigned to its own concrete type never carries the LHS type down, which is the tell that the LHS is not
the right source of truth.

The element's target is the composite's own value slot (`valueSlotType`, already computed for the
`MapSource`/`StructSource` untyped-constant boxing just above), with the LHS ident kept only as the
FALLBACK for a composite that does not state its slot type here — the sparse-array shape it
exists for. A struct FIELD of interface type keeps its single conversion through
`structFieldIfaceType`. An interface-VALUED container (`map[K]Iface{k: v}`) still converts every element,
through the slot rather than the variable, so the two agree by construction. The shape needs a *named*
container of pointers reassigned to an interface variable. (Guarded by the
`ElidedPtrElemIfaceAssign` behavioral test: a `map[string]*Item` and a `[]*Item`, each declared into,
reassigned into, and passed into an interface, with a write through a stored element pointer proving the
map holds the same object; plus an interface-VALUED map as the live control for the preserved
conversion.)

## A GoImplicitConv record needs at least one LOCAL operand
`ImplicitConvGenerator` realizes a recorded conversion as a `partial struct <name>` inside THIS package's
class, so the record has to name a type this package declares. The generator already relocates the host
when exactly ONE side is foreign (its "foreign SOURCE via a local alias" / "foreign TARGET via a qualified
reference" arms), and the converter's aliased-numeric arm swaps target and argument for the same reason —
to anchor the record on the local operand. With NEITHER operand local the swap merely picks the other
foreign one and the generator has nothing to extend: it declares `partial struct <simple name>` locally, a
PHANTOM type of that name, and the operator body's `src.Value` does not exist (CS1061).

os reaches it from `os_windows_test.go`'s privilege helper, `syscall.CloseHandle(syscall.Handle(t))` over a
`syscall.Token` — both operands in `syscall`. Both the struct-conversion and the aliased-numeric arms of
`checkForImplicitConversion` require `conversionRecordHasLocalOperand`, stated once as the property
rather than per-arm. Declining costs nothing: the call site already emits the explicit
`((syscallꓸHandle)(uintptr)t)` cast chain, which needs no generated operator, and an operator between two
foreign types could not be hosted in either of their assemblies from here in any case. (Guarded by the
`ForeignPairNumericConv` behavioral test — a sibling library declaring two
named numerics and never converting between them, converted across in `main`, with the
foreign→local and local→foreign directions as the live controls for the records that are still needed.)

### ...and a STRUCT pair of two foreign types is served by a FUNCTION, which needs no host
The decline above rests on the explicit cast still compiling, which holds for a numeric pair and not for a struct
pair: `lib.Pitch(o)` with `o` an `other.Pitch` has no cast to fall back on, because a conversion operator must be
declared by one of its two types and both are closed assemblies (CS0030). The converter records that pair anyway,
outside `checkForImplicitConversion` (`foreignPairStructConversion`), and go2cs-gen answers a record whose BOTH
sides are referenced-assembly structs with one static function in this package's class instead of an operator,
named as Go names the target, package then type. The site calls it. No type is extended, so no phantom can be
minted; the numeric arms keep the rule above unchanged.

<!-- source: src/tests/Behavioral/ForeignPairStructConversion/main.go:60-61 -->
```go
lp := lib.Pitch(o)
op := other.Pitch(p)
```

<!-- source: src/tests/Behavioral/ForeignPairStructConversion/main.cs:42-43 -->
```csharp
var lp = libꓸPitch(o);
var op = otherꓸPitch(p);
```

and go2cs-gen writes, for the first:

<!-- illustration: go2cs-gen output, written into Generated/ at build time and not committed -->
```csharp
internal static lib.Pitch libꓸPitch(other.Pitch src) => new lib.Pitch(src.Hz);
```

The route is taken only where the function can be written and no operator already converts: both types are
declared with a struct type literal (a type written over another named type keeps its own operator), neither is
generic or this package's own, every field is exported (an unexported field is `internal` to its assembly), and no
field's type holds an unnamed struct type (each package lifts its own C# type for one). Any other pair keeps the
cast. Detail and limits: struct-types.md, *A struct conversion between two types of OTHER packages calls a
generated function*. (Guarded by the `ForeignPairStructConversion` behavioral test,
`TestAStructConversionBetweenTwoForeignTypesCallsItsFunction` in the converter and the
`ForeignPairStructConversionTests` generator tests.)

### ...but the POINTER-BOXING route needs none, and a whitebox-production operand still counts
The rule above is about HOSTING, so it stops where hosting does. A record of the form `T` → `ж<T>` —
the shared Go pointer-boxing route, which the converter does not record and go2cs-gen refuses (see *Such
records do not arise* below)<!-- when this rule was written it was the dominant GoImplicitConv record family
in the emitted package_info.cs files: 193 of the 268 GoImplicitConv records at the time --> — hosts nothing at all:
`ж<T>` is golib's generic box, no converted package declares it, and `ImplicitConvGenerator` looks the
target up by struct declaration and `continue`s when it finds none. No host is ever chosen, so no phantom
can be minted and no closed assembly can be mutated. `recordsRequireProductionMutation` states
exactly this when deciding whether a white-box test project can keep the reference model; the predicate is
written once (`pointerBoxConversionRecord`) and both readers share it.

That matters because of the second refinement. On the internal `-tests` variant go/packages merges the
production files into the test package, so a production type's `obj.Pkg()` IS the converted package while
its C# lives in the CLOSED referenced production assembly — which is why `typeDeclaredInConvertedPackage`
subtracts such a declaration (`whiteboxProductionObject`; internal/reflectlite's `flag(typ.Kind())` minted
a phantom `partial struct flag` in the test class, CS1061). Subtracting it for the pointer-boxing route as
well would be one notch too far: it would silently shrink a white-box package's `package_test_info.cs`
on regen, and nothing would catch it, since the behavioral regression check never runs `-tests`.<!-- history: crypto/rc4 lost its
Cipher → ж<Cipher> record and the `using testing = go.testing_package;` qualifier alias the same record
site registers; go/types lost three (Basic, Interface, Tuple) -->

`conversionRecordHasLocalOperand` therefore takes the record shape as an argument and readmits a
WHITEBOX-PRODUCTION operand — and only that — when the record is the pointer-boxing route. A
BOTH-FOREIGN pair stays declined exactly as the section above describes: `go/types`' test conversion also reaches
`types.Basic` → `ж<types.Basic>`
and `ast.FuncType` → `ж<ast.FuncType>`, and those must not start recording. (Guarded by
`TestWhiteboxArgumentOfItsParameterTypeRecordsNoBox` (below), whose both-foreign arm is the boundary,<!-- it
replaced TestWhiteboxProductionPointerBoxConvStillRecorded --> and
`TestPointerBoxConversionRecordShape` for the shared predicate; the numeric phantom keeps its own guard,
`TestWhiteboxProductionNumericConvNotRecorded`.)

**Such records do not arise.**<!-- superseded 2026-10-20 --> Each call argument is checked against its
own parameter, and an argument in a `*T` slot never owes `T` → `ж<T>`, because Go has no implicit
conversion from a value to a pointer. Such a record is not inert either: in a production build the
generator would strip the box, find `T`, and generate an operator that boxes a COPY (runtime's `runqput`
would store a copy of the caller's `g`), so go2cs-gen refuses it by name, `GO2CS0008`.
`TestWhiteboxArgumentOfItsParameterTypeRecordsNoBox` pins it: `check(t, New())` records nothing, and the
both-foreign arm stays.<!-- history: the pointer-boxing records came from a call-argument loop that
compared every argument with the FIRST parameter; generated operators boxed a copy. -->

---

[← Struct Type Embedding](struct-embedding.md) · [Index](README.md) · [Pointers →](pointers.md)
<!-- {% endraw %} -->
