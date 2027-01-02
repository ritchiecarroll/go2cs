# Struct Type Embedding
<!-- {% raw %} — Jekyll/Liquid guard: this page contains Go composite-literal and template syntax ({{ … }}) that Liquid would otherwise parse; the HTML comment hides the tag on GitHub. -->

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#struct-type-embedding)

> **Every embed is a field the CONVERTER declares, in Go's order.** A
> value embed is `/*embed*/ public T T;` and a pointer embed `/*embed*/ public ж<T> T;` (`internal` for an
> unexported embed name), written where Go
> declares the embed; go2cs-gen reads the marked field as the embed, stores through it, and declares neither
> a `ʗT` backing field nor a `partial ref` accessor. The reason is LAYOUT: storage the
> generator declared would sit in a later partial part, which the CLR lays after every converter field,
> so an embed declared first would sit at the wrong offset for any struct read at Go's layout (runtime's lfstack node,
> `struct{ LFNode; data int }`); a zero-size blank before an embed (`struct{ _ sys.NotInHeap; listedValManual }`)
> takes the zero-size layout, which could not place generator-owned storage. Converted code reads the
> same at every use site (`s.T`, `ref s.T`, `Ꮡ(s).of(S.ᏑT)`). Some sections below explain a generator rule in
> terms of the generator-owned property form, which go2cs-gen still READS for hand-owned files that spell it;
> where one says "the `partial ref` property", read "the declared embed field".
> Shown by: src/tests/Behavioral/EmbedLayoutMatchesGo, GenTests DeclaredEmbedFieldTests and EmbeddedValueHopTests.

<!-- owner ruling (A), 2026-10-16: the converter declares every embed; before it, go2cs-gen declared the embed's
     storage (a `ʗT` field) and a `partial ref` accessor.
     src/go2cs/visitStructType.go:1279 `An embed that PROMOTES (a defined type, or a pointer to one) is a FIELD`. -->

Go structs use "[type embedding](https://go101.org/article/type-embedding.html)" instead of inheritance. Since converted structs are C# `struct`s (no inheritance), the `TypeGenerator` manages the equivalent: it adds a field for the embedded type and promotes the embedded type's fields and methods (selection shorthand). Both field and method promotion are **transitive through every embedding level**: when `top` embeds `mid` which embeds `inner`, `top` gets an accessor for `inner`'s field `n` (`top.n => ref mid.n`) and a forwarding receiver for `inner`'s method `describe` (`top.describe() => target.mid.describe()`), each resolving through `mid`'s own one-level promotion. The generator collects an embedded struct's members and methods recursively (following each field whose name equals its type's simple name — Go's embedding marker), with the closest declaration of a name winning, matching Go's promotion rules. **Pointer embeds promote too.** Go also embeds by pointer (`*traceBuf`), whose C# field type is `ж<traceBuf>`; its methods and fields are promoted exactly like a value embed (the embed field is dereferenced — `target.traceBuf.Value.method()` — which binds the pointer-receiver method via the `this ref` `ж<T>` overload). The embedding-marker comparison dereferences the field type first, because a pointer field's simple name carries a `.Value` suffix (`traceBuf.Value`) that would never match the bare embed field name. This matters most *transitively*: `traceExpWriter` embeds `traceWriter` (value) which embeds `*traceBuf` (pointer), and `traceBuf`'s `varint`/`byte` must promote all the way up — without the deref-aware marker the nested pointer embed is skipped and the upper struct silently loses the method (CS1929). (Guarded by the `NestedEmbeddingPromotion` behavioral test for value embeds and the `PointerEmbeddingPromotion` test for one-level and two-level-transitive pointer embeds; runtime relies on the field case for `stackWorkBuf` → `stackWorkBufHdr` → `workbufhdr.nobj` and the pointer case for the trace writers.) Because the promotion is performed at conversion time by the generator, methods added later in hand-written C# are not automatically promoted; keeping the source in Go and re-converting (or using explicit interfaces) is the maintainable path.

**Zero values of promoted-embed structs construct through a generated constructor — never `default`.** An embed
is a field the converter declares: `/*embed*/ public T T;` for a value embed, `/*embed*/ public ж<T> T;` for a
pointer embed (`internal` when the embed's name is unexported). The generated `new(nil)` constructor, and the
parameterless one, build each embedded field: a value
embed gets its own `new T(nil)`, and a pointer embed holds a nil `ж<T>` box (`new StandardBox<T>(nil)`), not a raw
null. `default` falls short in both cases. A value embed's `default` is a usable Go zero value unless its type itself
needs construction (a fixed-size array field, or a nested embed of one), whose `default` leaves a null backing. A
pointer embed's `default` is a null reference, which a dereference meets as an unrecoverable
`NullReferenceException` instead of Go's recoverable nil-pointer panic (see
[the nil pointer embed section](#a-nil-embedded-pointer-is-holdable-and-assignable--only-its-dereference-panics)).
So the **converter** renders every *uninitialized* declaration of such a struct through the NilType constructor
instead of `default`: `var s shadowed` emits `shadowed s = new(nil);`, an uninitialized package-level
`var g shadowed` emits `internal static shadowed g = new(nil);` (the addressed-global box wraps the same,
`new(new shadowed(nil))`), and a named result `(r shadowed)` declares `shadowed r = new(nil);`. The **generator**
builds the embeds in the *parameterless* constructor too, so the `new S()` zero values materialized by
`heap(new S(), out var Ꮡs)` (an address-taken local) and golib's `@new<T>()` (`p := new(shadowed)`, which
constructs through the zero-construction hook the generator writes on such a struct) are equally usable. The detection (`structHasPromotedEmbeds`,
`visitStructType.go`) mirrors the embedded-field emission: an embed counts unless it is a same-package interface, a
builtin non-named embed (`int`), or a pointer to a non-named type; a cross-package embed (selector type) always
counts. Residual gap: an instance materialized as `default(T)` *outside* a declaration (a missing-key map read, a
freshly `make`d slice's elements) runs no constructor, so a value embed whose type needs construction keeps its
null backing and a pointer embed holds a null reference rather than a nil box; golib cannot run a constructor
generically there. (Guarded by the `NamedTypeOverStruct` behavioral test — `var s shadowed` with explicit
`s.ctxt.fn` and promoted `s.fn` access, plus `new(shadowed)`, vs Go.)
<!-- The declared embed fields: src/tests/Behavioral/UnsafeOperations/UnsafeOperations.cs.target:40 `/*embed*/ public Padded Padded;`; src/tests/Behavioral/StructPointerPromotionWithInterface/StructPointerPromotionWithInterface.cs.target:20 `/*embed*/ public ж<MyError> MyError;`. The generator reads them: src/gen/go2cs-gen/Templates/StructType/StructTypeTemplate.cs:72 `private HashSet<string> DeclaredEmbedFields => m_declaredEmbedFields ??=`, and builds each in both zero-value constructors: :3631 `result.Append($"{EmbedStorage(memberName)} = new {PointerConstructedTypeName(typeName)}({NilArgument});\r\n");` (a pointer type maps to `new StandardBox<T>(nil)`, the nil box). The declaration: src/tests/Behavioral/NamedTypeOverStruct/NamedTypeOverStruct.cs.target:94 `shadowed z = new(nil);`. Detection: src/go2cs/visitStructType.go:1521 `func (v *Visitor) structHasPromotedEmbeds(t types.Type) bool {`. -->

**A C#-keyword-named embed composes generated names from the unescaped member name.** A Go struct named for a C# keyword (`type base struct{…}`) is emitted with the `@` escape (`@base`), and embedding it makes `@base` the member name. Standalone identifier positions keep the escape (the declared embed field `/*embed*/ internal @base @base;`, the constructor parameter, member accesses like `instance.@base.id`), but every *composed* generated name must strip it, because `@` is only valid leading an identifier: the `Ꮡ`-prefixed field-reference statics, the converter's `structFieldBoxName`, and the generator-owned backing field of the property form that hand-owned files may still spell (`ʗbase`; `ʗ@base` is CS1002). <!-- src/tests/Behavioral/NamedTypeOverStruct/NamedTypeOverStruct.cs.target:44 `/*embed*/ internal @base @base;` --> (Guarded by the `NamedTypeOverStruct` extension — a keyword-named embed with promoted field/method access, a keyword-keyed composite literal, and a write through `&p.id` promoted through the embed, all vs Go.)

**Cross-package embeds resolve through the semantic model.** The member-collection above resolves the embedded struct's *syntax* (`GetStructDeclaration`) — same-package or via `CompilationReference`s. In a real [MSBuild](../Glossary.md#msbuild) build, project references arrive as **metadata** references (never `CompilationReference`), so a cross-package embed — `type rtype struct { *abi.Type }` (runtime `type.go`) or a user package embedding a library struct — silently promoted **nothing**: the generated "Promoted Struct Field Accessors" section was empty and every `t.TFlag`/`t.Str`/`t.Kind_` was CS1061. The field collection therefore falls back to the **type's metadata symbol** (`GetTypeByMetadataName` on the normalized nested name, e.g. `go.internal.abi_package+Type`) and enumerates its public instance fields; the emitted accessors are unchanged in form — true refs through the embed (`public ref abi.TFlag TFlag => ref Type.Value.TFlag;` for a pointer embed), so writes through a promoted name reach the embedded target. Transitive promotion through a *metadata* type's own embeds is not chased (no corpus site needs it). **Promoted POINTER-RECEIVER method calls through a cross-package *pointer* embed are routed at the call site**: the generator emits no method forwarder for a metadata embed (method promotion is syntax-resolved), so `t.Uncommon()` on `Δrtype` (embeds `*abi.Type`, runtime `type.go`) would be CS1929; the converter emits the explicit hop through the embed field's box — `t.Type.Value.Kind()` (runtime `type.go`), where the deref'd `.Value` is a ref return, binding the `ref` extension addressably; a method the converter emits with a box receiver binds the held `ж<T>` directly (`t.Type.Uncommon()`, since `abi.Type.Uncommon` is `this ж<Type>`). A *same-package* pointer embed keeps its generated forwarder (no churn). A promoted **value-receiver** method call takes the same explicit hop: `p.Hot()` through a cross-package pointer embed emits `p.Sensor.Value.Hot()`, and through a cross-package value embed `r.Sensor.Hot()`; no behavioral test calls that promoted form. (Guarded by an extension of the `CrossPkgUser` behavioral test — a promoted pointer-receiver `Calibrate` through the cross-assembly pointer embed, write-through observed via the target.) (Guarded by the `CrossPkgUser` extension that covers pointer-embed and value-embed field promotion across the assembly boundary, write-through observed via the embedded target, vs Go.) <!-- the fix cleared runtime type.go's 4 CS1061, 68 → 64. -->

Two refinements complete the cross-package pointer-embed story <!-- 2026-07-03, internal/reflectlite's last 4 errors -->: **(a) the hop names the FIELD, which is struct-scoped** — an embed field named like a Δ-renamed package type (rtype's embedded `Type` vs reflectlite's `Type` interface, Δ-renamed `ΔType` by its type-vs-method collision) is *declared* unrenamed, so the hop emission must not apply the package-level rename (`t.ΔType.Value.Uncommon()` was CS1061); both hop arms route through `structFieldBoxName`, the same struct-scoped naming the box accessors use. **(b) A generated interface implementation forwards through the hop too**: when an interface member has NO direct struct method and is satisfied purely by Go promotion through a single embedded-pointer field (`GoImplement<rtype, ΔType>` — `Size`/`Kind` live on `*abi.Type`), the `InterfaceImplTemplate` emits `this.Type.Value.Size()` instead of the unbindable `this.Size()` (CS1929); the `IжAdapter` template forwards the same members `m_box.Value.Type.Value.M()`. Detection is syntax-level — the embed is the converter's `/*embed*/ public ж<X> F;` field (or the legacy `partial ref ж<X> F` property of a hand-owned file; `GetEmbeddedPointerHopNames`) — and was first gated to a SINGLE hop, on the reasoning that multi-embed interface satisfaction was rare. The corpus surfaced one (jsonrpc's `pipe`), and the gate is gone: several embeds route each member to the unique embed declaring it (see [*With SEVERAL embedded pointers the hop is chosen per member, not per struct*](interfaces.md#with-several-embedded-pointers-the-hop-is-chosen-per-member-not-per-struct)). (Guarded by the `CrossPkgUser` extension that covers a local Δ-renamed `Meter` interface colliding with the embed field name, satisfied purely by promotion through `*CrossPkgLib.Meter`, with all bump paths aliasing one shared object, vs Go.)

**A pointer-receiver method promoted through a VALUE embed is routed at the call site, not by a generator forwarder.** When `timeTimer` embeds `timer` *by value* and `timer` has a pointer-receiver method (`func (t *timer) modify(…)`), the generator emits **no** `modify` forwarder on `timeTimer` (a `target.timer.modify(…)` forwarder body would copy the value field, losing the write, and would not bind the `ж<timer>` overload) — so a promoted call `t.modify(…)` on a `*timeTimer` would leave the receiver as the whole `ж<timeTimer>` box, which the promoted method's ж/`this ref` overload cannot bind (CS1929). The converter instead routes the promoted call through the embedded field's box, exactly as the *explicit* `t.timer.modify(…)` already renders: `t.of(timeTimer.Ꮡtimer).modify(…)` for a pointer local, `Ꮡt.of(timeTimer.Ꮡtimer).modify(…)` for a deref'd pointer parameter (the `&receiver.field` &-machinery supplies the correct box per receiver form). Because it field-refs the real embedded storage — never a `Ꮡ(copy)` — the mutation writes through. This is detected via the method's `types.Selection.Index()` having a single embedded-field hop (`[embeddedField, method]`); it is gated to a **value** embed (a *pointer* embed already yields the box as its field value and is left to the generated forwarder — taking its address would double-box to `ж<ж<T>>`), and to a single hop (deeper chains fall through).

**The pointer-interface ADAPTER projects through VALUE embeds the same way — chained.** A `GoImplement<T, Iface>(Pointer = true)` whose interface members are satisfied only by promotion through value embed(s) — dwarf's `type UintType struct { BasicType }`, `type BasicType struct { CommonType }`, `func (c *CommonType) Common()` — cannot forward `m_box.M()` (nothing binds on `ж<UintType>`, CS1929 ×18). The `ImplementGenerator` resolves each unbound interface member by walking the single-value-embed chain (syntax marker: the `/*embed*/ public X X;` field, or the legacy `partial ref X X` property, whose name equals its type's simple name — `GetEmbeddedValueHopNames`; bounded to 4 hops), composing the box projection hop by hop via the TypeGenerator's static ref accessors: `m_box.of(UintType.ᏑBasicType).of(BasicType.ᏑCommonType).Common()`. At each level a direct-ж method binds on the projected box and anything else binds through its deref'd `.Value` (ref extensions bind on the ref-returning `Value`) — the same dichotomy as the pointer-embed hop. Mutations write through (the projection field-refs the real embedded storage in the receiver box). (Guarded by `StructPointerPromotionWithInterface`'s `counterKind → kindBase → meta` chain: `st.Stamp()` twice through the interface, `Hits()` reading the count mutated through the same boxes, vs Go.)

**A FOREIGN value embed's direct-ж method binds through METADATA.** When the embedded type lives in another assembly — database/sql's `driverConn` value-embeds `sync.Mutex`, cast `*driverConn → sync.Locker` — its direct-ж method (`Lock`/`Unlock`, emitted by the converter as `this ж<Mutex>` extensions) is visible only in the compiled sync assembly's METADATA, never this compilation's syntax trees. The syntax-based box scan (`GetBoxReceiverMethodNames`) therefore misses it and the chain-walk fell through to the unbindable `m_box.Lock()` (CS1929 ×2). The walk therefore also resolves the embed field's TYPE SYMBOL and probes its containing package class's static `this ж<T>` members via metadata (`GetForeignBoxReceiverMethodNames`, mirroring the foreignStruct arm's boxBound scan — a ж-extension binds cross-assembly when it is PUBLIC, since unexported `RecvGenerator` twins are internal, or when the declaring assembly grants this one access, as production grants its white-box test assembly; see [pointers.md](pointers.md#a-white-box-productionproduction-pointer-pair-is-already-implemented--do-not-record-it-again)); when found it forwards the box hop `m_box.of(driverConn.ᏑMutex).Lock()`, exactly the converter's own call-site form (`Ꮡdc.of(driverConn.ᏑMutex).Lock()`). The `.Lock()` resolves in the generated adapter because `sync_package` sits in the enclosing `go` namespace — the same reason the converter's own call sites bind without a `using static`. (No behavioral test covers this shape directly — it needs a foreign package's ж-method type value-embedded AND implementing that package's interface, the `sync.Mutex`+`sync.Locker` shape; it was verified by a minimal two-assembly reproduction of that exact shape.) <!-- GUARD OWED; the reproduction went 2×CS1929 → 0. -->

The **exception is the enclosing method's own `ref` receiver**: a non-direct-ж pointer-receiver method renders `this ref T recv` with **no box** (`Ꮡrecv` exists only for direct-ж), so the box descent referenced a nonexistent name (CS0103 — runtime `mgcscavenge.go`, `(*scavChunkData).alloc/free` calling the promoted `sc.setEmpty()`/`setNonEmpty()` from the embedded `scavChunkFlags`). No box is needed either: the embedded field of a `ref` receiver is *addressable*, so the promoted method's `ref` overload binds on the **explicit field call** — `sc.scavChunkFlags.setEmpty()` — with faithful write-through. (A *direct-ж* target on the bare receiver would have promoted the enclosing method via the capture-mode fixpoint, so this arm's target always has the `ref` overload.) The receiver name-match is guarded **rendered==raw**: an inner binding that shadows the receiver name is Δ-renamed by the shadow pass, declines the arm, and keeps the descent — the same hardening applied in `convUnaryExpr`'s `&recv.field` branch, where a pointer *local* shadowing the receiver name previously took the receiver arm and emitted `Ꮡ`+raw (a nonexistent box) instead of falling to the pointer-variable arm (`cΔ1.of(chunk.Ꮡflags)`). The fix also pre-cleared the same latent shape in `archive/zip` (`f.FileHeader.hasDataDescriptor()`), `go/internal/gcimporter`, `go/types`, and `image` (whole-stdlib reconvert diff: exactly those sites changed, nothing else). (Guarded by the `EmbeddedValuePointerMethod` behavioral test — value embed + mutating pointer-receiver methods called via a pointer local, a deref'd param, AND the enclosing `ref` receiver, plus a shadowing-pointer-local control, all with write-through verified against Go; runtime relies on it for `timeTimer`'s `modify`/`stop`/`reset` and `scavChunkData`'s `setEmpty`/`setNonEmpty`.)

**A POINTER embed's BOX-receiver primary promotes through the box hop, not the deref'd value.** The promoted-receiver harvest (`GetExtensionMethods` → `IsExtensionMethodForStruct`) matched only VALUE-receiver forms (`T`/`ref T`/…), so a **direct-ж** primary (`this ж<T>`, emitted when a method takes the address of a receiver field) on an embedded type had no promoted forwarder — an `Outer` embedding `*Inner`, whose `Add` is `this ж<Inner>`, would leave `o.Add(…)` CS1929. <!-- first met in Go 1.23's sha3: cshakeState embedded *state, whose Write was `this ж<state>`; Go 1.26's crypto/internal/fips140/sha3 SHAKE no longer embeds. --> Such a method IS promotable through a **pointer** embed: the converter renders the hop `target.<embed>` as a `ж<T>`, so the forwarder `target.<embed>.Write(…)` binds the box receiver directly (no box construction). The `TypeGenerator` collects those box primaries separately (`GetBoxReceiverExtensionMethods`, gated on a POINTER anywhere on the embed path, the same gate its cross-package arm uses — a value-only path's `target.<embed>` is a value that cannot bind a ж-receiver, which would need the box-hop form the sibling `GoImplement` adapter uses above) and marks each `MethodInfo.IsBoxRecv`, so the emission drops the `.Value` a value-receiver forwarder appends (`target.<embed>.M(…)` for a box primary vs `target.<embed>.Value.M(…)` for a value method). The pointer-receiver forwarder delegates to the value form unchanged, and the shared box means write-through reaches the real embedded storage. (Guarded by the `PointerEmbedBoxReceiver` behavioral test — `Outer` embedding `*Inner` whose `Add` takes `&n.total` (a box primary), the promoted `o.Add(…)` mutating through the shared box, output-compared vs Go.) Deeper than one level the forwarder binds the embed's OWN promoted forwarder, which exists because the same rule held one level down: go-winio's `win32MessageBytePipe` embeds `win32Pipe`, which embeds `*win32File`, and `Close(this win32MessageBytePipe t) => t.win32Pipe.Close()`. The gate was once the enclosing struct's DIRECT pointer embeds keyed by simple type name, which missed that two-level box primary (its generated `net.Conn` implementation was CS1929 ×3) and a keyword-escaped direct embed (`@file` never matched `file`, so `os.File` lacked a promoted `close`). (Guarded by the `TwoLevelPointerEmbedBoxPromotion` behavioral test — the go-winio chain through `PipeConn` and `net.Conn` implementations, an `@file` chain, and run-time method-set assertions, vs Go.)

**A promoted method follows Go's selector rule by DEPTH, whatever its receiver kind.** Go resolves `x.M` to the `M` at the shallowest embedding depth, and only when exactly one `M` sits there; a deeper `M` is shadowed, and a tie promotes nothing. The `TypeGenerator` reads that rule from two tables built in one walk (`PromotedStructReceivers`): per direct embed, and across all of them, the shallowest depth a name is reached at and how many declarations sit there. An embed forwards a name only when it holds the single shallowest declaration; the others are left as a comment that says why (`SHADOWED`, `AMBIGUOUS inside the embed itself`, `AMBIGUOUS across embeds`). Inside one embed the forwarder takes the signature and receiver kind of the CLOSEST declaration, not of the first one the depth-first walk meets. A box primary (`this ж<T>`) on a path of plain value embeds is counted and collected at every depth, and is promoted as a one-level descent shim, `M(this ж<Outer> Ꮡtarget) => Ꮡtarget.of(Outer.Ꮡ<embed>).M(…)`: it binds the primary when the direct embed declares it, else the embed's own shim, which the same rule gave it. <!-- 2026-11-10, TS readiness C29: 533 CS1929 in the TypeScript compiler's internal/ast. NodeDefault embeds Node and redeclares some of its methods, NodeBase embeds NodeDefault, and concrete nodes embed NodeBase beside sibling embeds (StatementBase = NodeBase + FlowNodeBase; TypeNodeBase = TypeSyntaxBase + NodeBase). Before: the cross-embed rule counted the EMBEDS reaching a name with the depth dropped (a name at depth 1 and depth 2 was promoted from neither), a name annihilated inside one embed was withheld from every embed, and a box primary below the direct embed was invisible, so the method it shadowed was promoted in its place by ref and the pointer adapter of a type whose chain passes a two-embed struct found no forwarder on the outer box. --> A GENERIC enclosing struct takes the shim too, generic over its own parameters as its other forwarders are, and names the accessor of its instantiation at them: `Store<T>(this ж<LastSuccess<T>> Ꮡtarget, Value<T> valʗp) => Ꮡtarget.of(LastSuccess<T>.ᏑAtomic).Store(valʗp)` (the `PointerAdapterClosedGeneric` row's generated forwarder, namespaces dropped). A generic value embed is a value hop like any other, so box primaries are collected through it, in a non-generic enclosing struct too: the row's `pinned` embeds a closed `Atomic[[]byte]` and takes the same shim, which gives `*pinned` the pointer methods Go's method set gives it (the method set of `*S` includes the promoted methods with receiver `*T`). <!-- 2026-12-13 (adapter-classes seat, cure B): this said "Three limits stand: a GENERIC enclosing struct takes no shim (the `T.Ꮡ<embed>` accessor is not generic), a generic value hop on the path ends box-primary collection there, and ...". k8s.io/kube-openapi's LastSuccess[T] embeds Atomic[T], whose Store takes the box; *LastSuccess[T] lacked Store (CS1929 in its adapter). Guarded by PointerAdapterClosedGeneric. --> A path that crosses a package follows the same rule: a box primary is promoted through value embeds at any depth, and where a name occurs more than once in the tree, the forwarder goes to the embed Go selects, read from the symbols (`GoSelectedEmbed`). So `two struct{ layered; plain }`, with `sync.RWMutex` three levels down under `layered` and `sync.Mutex` two down under `plain`, takes `Lock` from `plain`; and a same-package method that is deeper than another package's is not promoted in its place. A name whose depth this assembly cannot read is still not promoted. (Guarded by `XpkgPromotedMethodSet`, `levels.go`, and the `EmbedDepthMethodPromotion` behavioral test, seven sections against Go's output, and by `EmbedDepthMethodPromotionTests` in GenTests.)

**An interface adapter follows the same rule for the methods that take the pointer box.** The adapter of
`type over struct{ *near }`, with `type near struct{ *leaf; mid }` and `type mid struct{ leaf }`, reaches `near` through its
pointer and looks below it for methods that exist only on the box (`this ж<leaf>`). That search enters embeds held by
value, so it met the leaf inside `mid` and not the nearer `*leaf`. It now takes a method from an embed only when Go
selects the method through that embed (`GoSelectedEmbed`). The search compares Go's names, so a method named by a C# keyword
(`lock`) is looked for without the `@` that C# writes. Behavioral row: `EmbedAtTwoDepths`.

**A member promoted from a GENERIC embed is written in the enclosing struct's types, at every depth.** A generic embed's fields are read from its declaration, over its own type parameters, so the generator rewrites them to the instantiation's arguments before promoting them. Below the first level the rewrite composes: `type Named struct{ Pair[string, []int] }` with `Pair[K, V]{ Box[V]; Key K }` reaches Box's `Val`, declared `T Val`, through `Box[V]` and then `Pair[string, []int]`, so Named's accessor is `ref global::go.slice<nint> Val => ref Pair.Val`. A promoted METHOD takes the same composed rewrite on its return and parameter types: Box's `func (b Box[T]) Get() T` forwards on Named as `public static global::go.slice<nint> Get(this global::go.main_package.Named target) => target.Pair.Get();`. A generic enclosing struct (`Outer[E]{ Mid[E] }` with `Mid[E]{ Box[E] }`) composes the same way and ends at its own `E`. (Guarded by the `GenericLiftAndDeepEmbed` behavioral test, output-compared against `go run`.)<!-- 2026-12-01, P6 hunt C1: the walk mapped a depth-2 member through the depth-1 embed's map only, so it kept Box's `T` (CS0246 in Named's and Outer's generated accessors). The method walk (collectPromotedMethods) took the composition only after P3's early read of 805157db10: a method declared two levels down kept Box's `T` (CS0246 at go.main_package.Named.g.cs(115,43) on the RED3 commit). -->

**Same-Go-package promotion survives the `-tests` reference model's assembly seam.** The metadata
fallbacks above implement Go's CROSS-package rule — public members only — which was also their
accessibility filter. But the `-tests` reference model splits ONE Go package across two assemblies
(the test project references the production project instead of recompiling its sources), so a
white-box test struct embedding a production type by pointer — net's `resolvConfTest` over
`*resolverConfig` (`dnsclient_unix_test.go`) — is a *same-package* embed whose type is nonetheless
METADATA in the test compilation: Go promotes its unexported fields (`initOnce`, `dnsConfig`,
`lastChecked`) and methods (`init`, `tryAcquireSema`, `releaseSema`), the field scan's public-only
filter dropped every one, and the method harvest had no metadata path at all — promotion did not
happen and all eight of net's cgo-off Linux test-build errors were promoted selections on that one
type (CS0117/CS1061/CS1929). The membership rule is Go's own, projected through what the
compiler already knows: a metadata member promotes when it is **accessible to this compilation**
(`IsSymbolAccessibleWithin`, which folds in the `InternalsVisibleTo` friend grant the test model
mints) **and** either **public** (what Go promotes across packages) or a member of the **same Go
package** as the embedding struct — decided by comparing the `[GoPackage]` identities of the two
containing package classes, the identity that survives the assembly split (`net_package` and
`net_internal_test_package` both carry `[GoPackage("net")]`; the external-test class carries
`[GoPackage("net_test")]`, a genuinely different Go package that keeps public-only promotion exactly
as Go does, friend grant notwithstanding). Methods take a new metadata harvest
(`GetMetadataPromotedMethods`): a converted Go method is a static extension on the type's containing
package class, so that class's metadata carries full signatures; receivers split as the syntax side's
do (`this T`/`this ref T` value forms vs the direct-ж box primary), `IsExtensionMethod` keeps
package-level *functions* out, and the harvest is **same-Go-package only** — a genuine cross-package
embed still yields no forwarders and keeps the converter's explicit-hop call emission above, so
nothing changes corpus-wide. One name class is deliberately NOT minted: a promoted method whose name
a package-level **function** also carries (Go scopes them apart — `LookupHost` and
`(*Resolver).LookupHost` — but the emission folds both into one static package class). A forwarder
by that name lives in the *test* class, and C# member lookup finds class methods before `using
static` imports, so it would shadow every bare function call — net's `lookupCustomResolver` embeds
`*Resolver`, and unsuppressed `Lookup*` forwarders cost dozens of CS1501s on plain `LookupHost(host)`
calls.<!-- 54 CS1501s --> The bare function call has no other spelling the converter emits, while a promoted-method
call always has the explicit hop, so the function wins (residual, unmeasured: a Go promoted call of
such a colliding method through the embedding struct would need the converter's explicit hop). No record schema moved: there IS no promotion witness in any
`package_info` file — an embed's promotion has always been resolved at generation time (syntax
same-assembly, metadata otherwise), and the fix completes the metadata half for the one seam where
"same package" and "same assembly" part company. (Guarded by `GenTests/PromotedMetadataEmbedTests` —
the real `TypeGenerator` over the two-assembly friend shape, promoted internal fields and methods
asserted, the collision suppression asserted, plus the cross-package control pinning
public-fields-only and no method forwarders; verified end-to-end by net's linux-target
`net.tests.csproj` building clean, with the promotion errors and the shadowing class both
closed.)<!-- the 8 promotion errors and the 46-site shadowing class -->

**Two Go packages that share a NAME are still two packages.** The `[GoPackage]` identity the generator compares is
the package name AND its import path: the converter's verbatim `ImportPath` stamp where it wrote one, else the
package class's namespace, which spells the path wherever no stamp was needed (`GetGoPackageIdentity`). The name
alone is not an identity, because Go packages share names freely: `k8s.io/api/rbac/v1` and
`k8s.io/apimachinery/pkg/apis/meta/v1` are both `package v1`, and rbac's `Role` embeds meta's `ObjectMeta`. Read by
name alone, that embed looked same-package, so its promoted methods went to the same-package class `v1ᴛRoleᴛpkg`
without the `using` of meta's namespace. Each forwarder calls the promoted method in extension form, which C# finds
only through that using, so every one was CS1929 unless the embedding file happened to call a meta method itself.
With the identity, the embed is cross-package, and its forwarders go to the sibling class `v1ᴛRoleᴛxpkg`, which adds
the using. The `-tests` white-box class keeps its production package's name, namespace and stamp, so it stays the
same package. (Guarded by the `SameNamePackagePromotion` behavioral test, two sub-libraries both named `v1`, output
compared with Go, and by `GenTests/SameNamePackageIdentityTests`.)<!-- 2026-12-13, P2 T36 seat: 1925 CS1929 in the
client-go closure (P1's re-measure at b8d59ddcc1), 192 of them in k8s.io/api/rbac/v1; the row read 18 CS1929 at
88a8e5dd5c (Role 8, RoleList 4, Binding 6). -->

**A generic struct from another package promotes its methods at the embedded instantiation.** Go promotes the
methods of `lib.Indexer[*Pod]` into `type podLister struct{ lib.Indexer[*Pod] }` as it does a non-generic embed's,
and client-go's listers rest on it: every `podLister` satisfies `PodLister` through `ResourceIndexer[*v1.Pod]`'s
`List` and `Get` alone. Two things kept the struct from having them, so its interface implementation called
`this.List(prefix)` and failed to build (CS0411 where the method holder was in scope, CS1061 or CS1929 where it was
not). The generator's lookup of an embed by name unwrapped a pointer box wherever `ж<` appeared in the name, so
`Indexer<ж<Pod>>` was looked up as `Pod>` and no embed at a pointer type argument resolved, in the same package or
another; it now unwraps a box only at the head of the name. And the embed's methods live in its method holder over
the type's own parameters (`List<T>(this Indexer<T> r, @string prefix)`), while the sibling class's forwarders
refused any generic embed. The generator now binds each such method to the instantiation the struct embeds, read by
binding the embed's own spelling inside the struct's body, so the forwarder names the type arguments where the
declaration named `T`:

<!-- illustration: go2cs-gen output for the EmbeddedGenericPromotion row (generated files are not tracked) -->
```csharp
[global::go.GoPromoted] internal static (global::go.slice<global::go.ж<global::go.main_package.Pod>> ret, global::go.error err) List(this global::go.main_package.podLister target, global::go.@string prefix) => target.Indexer.List(prefix);
```

with its `ж<podLister>` twin beside it. A constrained type parameter binds the same way, with its shape argument
(`lib.Kinds[*Pod]` is `Kinds<ж<Pod>, ObjectΔshapeDyn<ж<Pod>>>`). The embed's FIELDS are promoted from the same
binding: the generator reads them off the constructed type, whose fields already name the type arguments, so
`type ptrIndexer struct{ *lib.Indexer[int] }` has `public ref global::go.@string Label => ref Indexer.Value.Label` (go2cs-gen output for the row) and `pi.Label`
reads through the pointer as in Go. (Before, the metadata lookup by the name `Indexer<nint>` found nothing, and the
struct promoted no field of a generic embed, value or pointer.) A generic ENCLOSING struct gets the same promoted
FIELDS (`type genPtr[T any] struct{ *lib.Indexer[T] }` reads and writes `gp.Label`) and the same METHODS. Its forwarders
declare its type parameters and their constraints again, so `type cache[K comparable, V any] struct{ sync.RWMutex; … }`
is a `sync.Locker` at run time, and a generic struct over `time.Time` prints and marshals as the time does:

<!-- illustration: go2cs-gen output for the EmbeddedGenericPromotion row (generated files are not tracked) -->
```csharp
internal static void Lock<K, V>(this ж<global::go.main_package.cache<K, V>> Ꮡtarget) => Ꮡtarget.of(global::go.main_package.cache<K, V>.ᏑRWMutex).Lock();
```

A method whose Go receiver is a pointer that another package declares, reached through value embeds alone, is forwarded
the same way at any depth: `type layered struct{ cache }` over `type cache struct{ sync.RWMutex }` has a `Lock` whose
body goes through `layered.Ꮡcache` to the forwarder of `cache`. (Guarded by `XpkgPromotedMethodSet`, `levels.go`, which
compares the value and pointer method sets of twenty such types with Go.)

A struct that reaches another package's type at two depths, `type direct struct{ lib.Box; in }` over
`type in struct{ lib.Box }`, gets one forwarder for each method, through the shallower embed, whichever is written first.
(Guarded by `EmbeddedGenericPromotion`, `repeated_embed.go`.)

(Guarded by
the `EmbeddedGenericPromotion` behavioral test: a pointer, a value and a constrained type argument from another
package, a same-package generic at a pointer type, generic enclosing structs at a value and at a pointer embed, one and
two levels down, and run-time method-set assertions, output compared with Go. Also by
GenTests `CrossPackagePromotedForwarderTests`.)<!-- 2026-12-15, P2 W-L seat: 674 CS0411 in 51
k8s.io/client-go/listers packages of the client-go closure (pass 5 at the T37 union 2fee9c02ae); the row read 6
errors at 2fee9c02ae. -->

## An embedded struct is an INLINE field, so a value copy copies it

Go gives an embedded field no special storage: it is a field like any other, and a struct value copy
copies it inline. The `TypeGenerator` originally held a promoted embed in a `private readonly ж<T>`
**box** — a heap allocation the constructors made and the `partial ref` accessor resolved through —
which gave the embed *reference* semantics that a plain C# struct assignment then shared:

```go
type inner struct{ v int }
type outer struct { inner; tag string }

a := outer{inner: inner{v: 1}, tag: "a"}
b := a          // Go: b.inner is a COPY
b.v = 2
// Go prints 1 2; the boxed emission printed 2 2 — and `tag`, an ordinary field, printed a b.
```

Every by-value transfer inherited it — assignment, `c := *p`, a value parameter, a returned value, an
element read out of a slice — so the copy and its source shared one embedded storage while the
enclosing struct's own fields copied correctly.

**What it cost.** This is the root of go/types' *type parameter judged not identical to itself* failures
(gcimporter's `TestImportTypeparamTests` mismatches, go/types' own failures, and the
`validType0` stack overflow at `TestFixedbugs/issue48951.go`).<!-- 108 TestImportTypeparamTests mismatches, 33 go/types failures --> `go/types.Var` embeds `object`, which
carries the field's `typ`, and substitution copies a `*Var` to retype it:

```go
func substVar(v *Var, typ Type) *Var {
	copy := *v            // C#: `copy = v` shared the ж<object> box
	copy.typ = typ        // …so this wrote the ORIGIN's typ
	copy.origin = v.Origin()
	return &copy
}
```

So instantiating `S[T]` for the first method of a generic type rewrote the ORIGIN's underlying
`struct{V T₁}` to `struct{V T₂}` in place. The second method then substituted `{T₁ → T₃}` over a
struct that no longer mentioned `T₁`, kept `T₂`, and `Identical(T₂, T₃)` correctly answered false —
`a.V` was judged not assignable to the method's own `T`. `Identical` was never the defect, and
neither were the instance caches (both were instrumented and behave exactly as Go's do).

**The emission.** The embed is an inline field. In the generator-owned property form (still read for
hand-owned files that spell it), the accessor is a `partial ref` property, made legal by
`[UnscopedRef]` — a struct member returning a ref to its own instance
state is CS8170 by default, because the receiver could be a temporary; the attribute states the
ref's lifetime is the receiver's, which is exactly the guarantee Go gives (the selection *is* the
enclosing value's storage) and moves the burden to the call site, where C#'s ref-safety rules then
reject precisely the cases Go also rejects. It is the same technique the `InheritedTypeTemplate`
already used to forward a defined-type-over-struct's fields.

<!-- illustration: not converter output -->
```csharp
public partial struct Var
{
    private @object ʗobject;                                       // was: private readonly ж<@object> Ꮡʗobject;

    [UnscopedRef] internal partial ref @object @object => ref ʗobject;
    [UnscopedRef] internal ref Type typ => ref @object.typ;        // promotion chains the same way

    internal static ref @object Ꮡobject(ref Var instance) => ref instance.@object;   // unchanged
}
```

A converted embed is the converter-declared field itself
(`/*embed*/ internal @object @object;`, [see the top of this page](#struct-type-embedding)), so the generator
declares neither the `ʗ` field nor the accessor; the inline value semantics are the same.

Everything downstream is unchanged in form: `&v.embed` still goes through the static `Ꮡ`-accessor
(`Ꮡv.of(Var.Ꮡobject)`), which builds a struct-field-reference box rooted at the *enclosing* box, so
pointer identity is still the enclosing allocation's; a POINTER embed's slot still holds a possibly
null `ж<T>` that reads and assigns without dereferencing; promoted methods, adapters and the
interface hops all still descend `<embed>` / `<embed>.Value`. One thing improves for free: a
`default(T)` reached where no constructor runs — a missing-key map read, a freshly `make`d element —
has no embed box to be null, so for a value embed the residual gap is limited to embedded types
that need construction in their own right (a fixed array at some depth).

**The one residue, named.** A fixed-size ARRAY reached only *through* an embed is still shared after
a copy: `array<T>` is a struct over a shared `T[]`, and the converter's clone walk
(`typeNeedsValueClone`) skips embedded fields when deciding whether a struct needs a
`[GoValueClone]` stamp. That is unchanged by this fix — it was shared before and is shared now, by a
different mechanism — and widening the walk is now *sound* (the generated
`copy.<member> = <member>.ΔClone()` lands in the copy's own inline storage rather than corrupting
the source), but it moves converter emission corpus-wide and belongs to a change that owns that
footprint.

Guarded by the **`EmbeddedStructValueCopy`** behavioral test: assignment, by-value parameter, a
two-level `c := *p`, a slice-element read, plus a pointer embed proving both halves of Go's rule —
reassigning the copy's embedded pointer leaves the source's alone, while the pointee stays shared
when it is not reassigned.

## A keyed literal that omits a VALUE embed builds the embed's zero

Go's keyed literal `embeds{N: 1}` leaves the embedded `inner` at its zero value. The converter writes it
`new embeds(N: 1)`, a named-argument call to the generated field-wise constructor, which takes the embed as an
optional parameter of type `T`. The omitted argument therefore arrives as `default(T)`, and for an embedded
type that needs construction in its own right that is not Go's zero: an `inner` holding `V [2]int` arrives with
an `array<nint>` that has no backing, so `len(embeds{N: 1}.V)` read 0 where Go reads 2, and a write through a
copy (`y := x; y.V[1] = 4`) panicked `index out of range [1] with length 0`. A plain struct-typed field was
already built from its zero; only the promoted embed took the argument as given.

The constructor now builds an all-zero embed argument as `new T(nil)`, the way the `NilType` constructor builds
every promoted value embed:

<!-- source (not checked): go2cs-gen build output for src/tests/Behavioral/KeyedLiteralOmittedEmbed's `embeds` -->
```csharp
internal embeds(global::go.main_package.inner inner = default!, nint N = default!)
{
    this.inner = global::go.golib.GoOmittedEmbed.IsDefaultValue(inner) ? new global::go.main_package.inner(nil) : inner;
    this.N = N;
}
```

`GoOmittedEmbed.IsDefaultValue`, a hidden golib member, asks whether every byte of the value is zero. An argument
the literal names keeps its value, because a constructed Go value of such a type is never all-zero bits (its array
has a backing), and an all-zero argument of a type that needs no construction is already Go's zero, so building
`new T(nil)` in its place changes nothing. The parameter stays `T`: making it `T?` would tell the two cases apart directly, but it
changes the public constructor's signature, which is a binary break for every assembly already built against it.
A POINTER embed is untouched (`ж<T>` stays nil, as Go's does), a generic embed (`gin[int]`, or `gin[T]` inside
`gouter[T]`), another package's struct and an embed of a named array type all take the same line; the
named-array embed read correctly before (its wrapper allocates its backing lazily) and still does.

Guarded by the **`KeyedLiteralOmittedEmbed`** behavioral test (an omitted embed one and two levels deep, another
package's struct, another package's outer type, an unexported embed read through its methods, a generic embed, a
generic outer type, a named-array embed, an unnamed struct, a nil pointer embed, a copy then a write, the value as a
slice element, a map value, through a pointer, a `var`, a named embed kept, and positional and plain-field controls)
and by `GenTests.OmittedEmbedConstructionTests`, which runs the generated constructor.

## The address of a FIELD of a slice or array element aliases the element

Go's `&s[i].f` is a pointer *into* the backing storage: a write through it changes `s[i]`. The
`&`-machinery builds such an address in two steps — the element's address, then a field reference on
it — and the first step has to be the **element-aliasing** form the index branch already renders for
`&s[i]` itself (`Ꮡ(s, i)` for a slice, `Ꮡarr.at<E>(i)` / `p.at<E>(i)` for an array or a
pointer-to-array). The arm's last-resort fallback instead renders `Ꮡ(<value>)`, a box over a **copy**
of the element, and a field ref rooted there aliases the copy: every write through the pointer is
dropped while every read still looks right, so the container simply never changes.

```go
p_A_Other := &p.Inst[pc].Out        // regexp/onepass.go, onePassCopy
*p_B_Alt = *p_A_Other               // patches the compiled program in place
```

<!-- illustration: not converter output -->
```csharp
var p_A_Other = Ꮡ((~p).Inst, pc).of(onePassInst.ᏑOut);          // aliases the element
// NOT: Ꮡ((~p).Inst[pc]).of(onePassInst.ᏑOut)                   // a box over a COPY — write lost
```

This is the same write-dropping class the slice, array and pointer-to-array index branches each call
out by name (`text/tabwriter`'s empty lines, `compress/flate` emitting literals only at levels 2–9,
`hash/crc32`'s all-zero slicing tables), reached through a **field of the element** rather than
through the element itself. The predicate is `exprIsIndexableElement`: slice, array, or
pointer-to-array only. A map is excluded because Go does not permit `&m[k]` at all, so an index over
one can never legitimately reach the `&`-machinery, and admitting it would mask a front-end error as
a plausible emission; a generic instantiation shares `*ast.IndexExpr`'s shape but types as a
signature or a named type and falls out without a special case. The recursion is ordered *before* the
heap-boxed branch, which already recursed identically for an `IndexExpr` base, so a boxed base
reaches the same emission either way and no existing site moves.

**Why it surfaced when it did.** The PROMOTED case was masked for as long as `go2cs-gen` held an
embed in a shared `ж<T>` box (see *An embedded struct is an INLINE field, so a value copy copies it*
above): the embed's reference semantics meant a copied element still pointed at the origin's embedded
storage, so `Ꮡ(elem).of(T.ᏑPromoted)` reached the real element **by accident**. Making the embed an
inline field was correct and removed that accident, which is what exposed this — `regexp`'s
`onePassCopy` stopped patching, and `TestCompileOnePass` reported `isOnePass=false` for
`^(?:(?:a+)*)$` and `^(?:(?:(?:a*)+))$`. That commit fixed the sibling arm (a promoted
pointer-receiver **call** descending a copy box); this is the address-of-**field** arm of the same
defect. An ordinary, non-embedded field of an element was never masked and was broken all along.

**The base the recursion newly exposed: a pointer RECEIVER over a named array.** `&t[i].field` where
`t` is `*semTable` (`type semTable [4]struct{…}`, runtime's `semtable.rootFor`) now reaches the
index arm's pointer-to-array branch, which renders `t.at<E>(i)` on the assumption that a
pointer-to-array base yields a `ж<[N]E>` box. A Go pointer receiver does not: it renders as
`this ref T recv`, which has no box companion, so `recv.at<E>(i)` names a member the value does not
have (CS1061). It needs none — a named fixed-array type is generated as `IArray<E>` over a shared
backing `E[]`, so the two-arg element-aliasing overload aliases on the wrapper itself. **But that
wrapper's backing is allocated LAZILY, and the two-arg overload takes its target BY VALUE, so on a
still-virgin wrapper the backing materialized on the call site's boxing temp and the receiver's own
storage was never written** — see *The element address of a VIRGIN named array must materialize
through the receiver* below, which is why the emission carries `.Value`:

<!-- source: src/tests/Behavioral/NamedArrayAnonElement/main.cs.target:18-20 -->
```csharp
internal static ж<semaRoot> rootFor(this ref semTable t, nint i) {
    return Ꮡ(t.Value, i).of(semTableᴛ1.Ꮡroot);
}
```

The element address was `Ꮡ(t.Value[i]).of(…)` before, which addressed a COPY.

That is exactly the treatment the receiver's array FIELD already gets in the same arm (see *Element
address of an ARRAY FIELD of the receiver* under Slices and Arrays), for the same reason. A
deref-aliased pointer PARAMETER and a box-valued LOCAL both DO have a box and keep `.at<E>(i)`.

The base has to be the receiver **identifier itself**, not merely rooted at it — the same
object-identity-versus-root-identifier rule the slice and array branches state, inverted.
`getIdentifier` walks a selector chain to its root, so `&p.chunks[l1][l2]` (runtime's
`pageAlloc.chunkOf`) and `&u.inlTree[uf.index]` (`symtabinl`) both report the receiver as their root
while their actual base is a pointer-to-array FIELD — a genuine `ж<[N]E>` rvalue that does have a box
and must keep `.at<E>(i)`. Routing those through the two-arg overload hands it a `ж<array<E>>` where
it wants an `IArray<E>`, which does not bind. Neither shape has a behavioral test, and the corpus is
what caught them: a `-stdlib` reconvert of the affected packages moved both files, and reverting them
is what the identifier restriction does.

Guarded by the **`SliceElementFieldAddress`** behavioral test — the deliberate mirror of
`SliceFieldElementAddress` (that one is `&(slice field)[i]`, this one is `&(slice[i]).field`) —
covering an ordinary field of a slice local and of an array local, a promoted field of a slice field
reached through a pointer, and `onePassCopy`'s own idioms: two pointers into one element swapped and
then written through, and a cross-element `*dst = *src`. The pointer-receiver-over-named-array
sub-case above is guarded by **`NamedArrayAnonElement`**'s Compile and golden phases, and — since
the lazy-backing gap below was closed — behaviorally by **`NamedArrayWrapper`**'s element-address
probe on a virgin wrapper. (`NamedArrayAnonElement`'s own `main` still deliberately never indexes
the array; that note said zero-valuing a named fixed-size array "does not yet materialize its
backing on the value itself", which is exactly the gap the next section closes.)

## The array-backing publish is atomic per box

`ж<T>.at<Telem>(i)` has to reach a go2cs-gen named fixed-size array wrapper's LAZY backing, and
`ж<T>` is deliberately **unconstrained** in `T`, so golib cannot call an interface member on
`ref Value` without boxing a copy. The sequence it used was box the wrapper, touch `Source` so the
backing materializes on that copy, copy the whole wrapper back over the real storage — correct
single-threaded (that copy-back is the fix for the same lost write<!-- 47ddd5a50 -->) and **lossy with two
threads**, because it is an unsynchronized read-modify-write of shared state. Two threads reaching a
still-lazy wrapper each allocated their own backing; the second copy-back discarded the first along
with every element already written into it, and the element pointers already handed out kept naming
the orphan. Because the wrapper is several words wide, the half-done copy-back could also be
*observed*, surfacing as a spurious `IndexOutOfRangeException` out of `at`'s bounds check rather
than as a lost write.

`crypto/internal/boring/bcache`'s concurrent section is the measured victim (on windows/amd64, .NET 10): entries
<!-- [`phase4/INVESTIGATION-element-aliasing.md`](../phase4/INVESTIGATION-element-aliasing.md) (internal record, unlinked 2026-10-26, OQ-1) -->
lost in a
large share of runs, and always among the first few of the section's 102,100 — the fingerprint of a bounded
start-up window rather than of a broken CAS or a GC interaction (both A/B-eliminated). <!-- as first written:
"entries lost in ~28% of runs, and always in the first ~15 of 102,100"; the investigation record's own batch
reads 72.2 % of runs and the first ~15 entries -->

The publish is now gated per **box**, which is the only durable unit available: the by-value copy
cannot be one, and constraining `T` is not on the table — the constrained-CALL route was removed
because it killed every Native AOT binary at type-init.<!-- d5c0c9c10 --> `m_publishedArrayBacking` serves two
jobs at once: `null` is the once-only gate (every thread serializes through `lock (this)`, which is
exactly the cold-start window the race lives in), and a *different* backing is the reassignment
detector, so no stale ready-flag can hand out a pointer into a private copy after `*p` is assigned a
fresh zero wrapper. The fast path is lock-free — one acquire read, one type test, one reference
compare.

**The store into the storage is a compare-and-swap of the wrapper's one holder.** <!-- history: 2026-11-15
(P5, option 2 of the BOARD row "a write at the ADDRESS of a named array that has not been used yet is lost").
Until then the store copied the whole wrapper back. Measured on linux/amd64, two threads released together,
200,000 fresh arrays an arm: 47,334 arrays lost a write at the element door against a direct first use, 78,243
with two element references of one element, 6,735 through reflect's pointer conversion; 0 in each with the
swap. --> The box's lock serializes the publishes of that one box. It does not cover the storage: the wrapper's
own getter fills the same storage with no lock (see [The named-array wrapper publishes its lazy backing
atomically](#the-named-array-wrapper-publishes-its-lazy-backing-atomically)), and a second box over the same
storage holds a lock of its own, as two element references of one element do. So the publish stores the copy's
holder into the storage only where the storage is still empty, and a publish that finds a holder there reads
the storage again and publishes that one. Both wrappers that reach the publish are exactly one reference
word, the named array and the array-view wrapper over one, and that is what makes one swap the whole store.
The two pin paths and reflect's pointer conversion between two names of one array type go through the same
publish.

Guarded by: `GolibTests`' `NamedArrayHolderPublishRaceTests`. Each racing arm runs beside a control (the copy-back
written out by hand), and reports Inconclusive on a host where the control loses no write. One arm reads the
shape of every named array go2cs-gen wrote in the converted `runtime`.

The publish path is also narrowed to the shapes that actually *are* lazy, which fixed a second,
separate defect the old unconditional probe carried. golib's own `array<T>`/`slice<T>` and every
named-slice wrapper hold their backing in a field, so there is nothing to publish — and
**`slice<T>.Source` is defined to return a DETACHED COPY**, so the old code allocated and threw away
a full copy of the backing on *every* element take through a `ж<slice<T>>`. The fix removes that
allocation from the hot path rather than adding a lock to it. <!-- measured (isolated processes, median of
three; platform not recorded): slice .at() 215.09 -> 29.00 ns/op, array 23.66 -> 21.84, named wrapper
28.51 -> 26.22 -->

> **A lazy-initialization fix is not finished until the publish is atomic.** The copy-back fix<!-- 47ddd5a50 -->
> correctly diagnosed "the allocation landed on the copy and the real storage stayed virgin" and
> added the copy-back. The single-threaded repair of a lost-write defect is exactly the shape that
> leaves a concurrency residue behind.

**Not closed by this**, because no golib-side gate can be: the generated `Value => m_value ??= …`
getter is itself a read-modify-write, so two threads first-touching the *same struct instance* by
ref still race (`ref semTable semtable => ref Ꮡsemtable.Value; semtable[i] = x`). Closing that needs
an atomic publish inside the generated getter (go2cs-gen). Measured unchanged at ~95% of trials on
windows/amd64 (ElemAliasProbe `arm7`) — closed separately, see *The named-array wrapper publishes its lazy backing
atomically* below.

## The element address of a VIRGIN named array must materialize through the receiver

The arm above hands `&t[i]` to golib's by-value `Ꮡ<T>(IArray<T> target, int index)`, which was
reasoned sound because "a named fixed-array type is generated as `IArray<E>` over a shared backing
`E[]`". That is true of golib's own `array<E>` — an eagerly-allocated readonly struct, where a copy
shares the storage — and **false of the go2cs-gen wrapper**, whose backing is allocated on first
touch (the getter as it stood before [the atomic
publish](#the-named-array-wrapper-publishes-its-lazy-backing-atomically) below):

<!-- illustration: not converter output -->
```csharp
private array<E>? m_value;
public  array<E>  Value => m_value ??= new array<E>(N);
```

The overload takes its target by value, so the CALL SITE boxes the wrapper and golib only ever sees
that private copy. Over a still-zero wrapper the `??=` therefore ran on the boxing temp, the
receiver's storage stayed virgin, and **every element pointer named a fresh throwaway array — every
write through it silently lost, single-threaded, no concurrency required.** `runtime`'s `rootFor` is
the only access path to `semtable`, so nothing ever materialized the shared table: each call handed
back a pointer into its own private 251-entry array of zero `semaRoot`s. (Latent only because
`sync`'s Mutex/RWMutex/WaitGroup are hand-owned on `SemaphoreSlim` and never reach
`runtime.semacquire`.)

The emission projects through the wrapper's own `Value` getter first:

<!-- illustration: not converter output -->
```csharp
Ꮡ(t.Value, i)      // was: Ꮡ(t, i)
```

`Value` is a **mutating struct member**, so invoking it on the `ref` receiver (or on a field of one)
runs the `??=` against the REAL storage, and the `array<E>` it returns shares that backing — so the
element box aliases the receiver. Both wrapper flavors carry it: a direct-array RHS
(`type Mont [4]uint64`) exposes `Value : array<E>`, and a named RHS (`type pallocBits pageBits`)
yields the view wrapper whose `Value` is that named type, itself an `IArray<E>` over the same
storage. An UNNAMED `[N]E` base renders as golib `array<E>`, has no `Value` member and needs none,
so the projection is gated on the base being a named type over an array
(`lazyArrayBackingProjection`, `convUnaryExpr.go`) and every other site is unchanged — a seeded
whole-corpus reconvert, diffed emission-against-emission, moves **exactly one file**:
`runtime/sema.cs`.

The `.at<E>(i)` route would also be correct (it publishes through the box — see golib's
`arrayView`/`publishArrayBacking`), but it is unavailable here for the same reason this arm exists
at all: a `ref` receiver has no `ж<>` box.

Guarded by **`NamedArrayWrapper`**'s `slots`/`slot` probe — a pointer-receiver method returning
`&s[i]` on a virgin wrapper, written through and read back. Verified as a real gate rather than a
green that cannot go red: at the previous emission it reports `stdout mismatch C# vs Go`.

**A different door, closed by its own increment.** Go's `(*pageBits)(b)` in `runtime/mpallocbits.go`
(`b *pallocBits`, two named types over one `[N]uint64`) converts through golib's `Reinterpret`:
`runtime/mpallocbits.cs` reads `Ꮡb.Reinterpret<pallocBits, pageBits>()`, which aliases the caller's
storage. The route it replaced, `Ꮡ((pageBits)(b))`, bound golib's standard-box `Ꮡ<T>(in T)` over the
generated by-value conversion operator (`implicit operator pageBits(pallocBits value) => value.view`),
which materialized on the operator's own parameter copy, so first-touch writes were lost (measured both
ways, ElemAliasProbe `arm8`). The converter's pointer-conversion route records the case
(`convCallExpr.go`, the named-array-over-named-array branch).<!-- 9028f55ef6 -->

## The named-array wrapper publishes its lazy backing atomically

The third door of the same family, and the one neither of the others can reach: the generated
wrapper's **own** `Value` getter, reached by a plain `ref` with no golib on the path at all —
`internal static ref semTable semtable => ref Ꮡsemtable.Value;` and then `semtable[i] = x`. A per-box
publish gate in `ж<T>.at()` never sees it (there is no `at()` call), and the receiver projection above
never sees it either (there is no `Ꮡ`). What it meets is `m_value ??= new array<E>(N)`, a
read-modify-write of shared mutable state: two threads that first-touch the same zero-valued wrapper
each allocate a backing and the second store **orphans the first**, together with every element
pointer already derived from it. Silent — no fault, no exception — and confined to a start-up window
measured in microseconds. Measured at **872 of 900** concurrent first-touch trials on windows/amd64,
.NET 10 (ElemAliasProbe `arm7`, 24 threads × 300 trials × 3 batches; 0 of 900 after the change).

The publish becomes an interlocked CAS. Every racing thread allocates, exactly one wins the slot, and
the losers discard their allocation *before* anything can derive an element address from it — which is
what makes it correct rather than merely narrower:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
private global::System.Runtime.CompilerServices.StrongBox<array<uint64>>? m_value;   // was: array<uint64>?

public array<uint64> Value
{
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining)]
    get => m_value is { } value ? value.Value : materializeValue();
}

[global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
private array<uint64> materializeValue()
{
    global::System.Runtime.CompilerServices.StrongBox<array<uint64>> created = new global::System.Runtime.CompilerServices.StrongBox<array<uint64>>(new array<uint64>(256));
    return (global::System.Threading.Interlocked.CompareExchange(ref m_value, created, null) ?? created).Value;
}
```

This is what the generator emits for `hash/crc64`'s `Table` (`[256]uint64`), copied from that
package's `Generated/go2cs-gen/go2cs.TypeGenerator/go.hash.crc64_package.Table.g.cs` after a stdlib
build. The getter holds only the warm path, a null test and a load, and is marked to inline; the first
touch, which allocates and publishes, is the out-of-line `materializeValue()`, so
that an element loop over a named array inlines its reads as it does over `array<E>`.
<!-- the warm/cold split landed 2026-10-22:
     src/gen/go2cs-gen/Templates/InheritedType/InheritedTypeTemplate.cs:517 `get => m_value is { } value ? value.Value`
--> The CAS publish
is unchanged by the split: `materializeValue()` publishes into the same `m_value` of the same wrapper.

**Why the slot had to change shape at all.** An interlocked publish needs ONE machine word. `array<E>`
is a 3-field readonly struct (backing plus the `Alias` window's low/length), so `array<E>?` is 24
bytes — it can neither be CAS'd nor even *read* without tearing while another thread writes it. The
narrower one-word alternative, holding the bare `E[]`, does not preserve the value: a
constructor-supplied array may be an alias **window** (`array<E>.Alias`, Go's `(*[N]E)(s)`) whose
`Source` is wider than the array, and flattening it to its backing would silently widen the named
array and shift its origin. The holder carries the whole `array<E>`, so nothing is lost. It is
`StrongBox<array<E>>` and not plain `object` because an `object` slot makes every warm read an
`unbox.any` — a type-check helper *call* in the hot loop; measured on windows/amd64 on the
element-address path over 64 cold tables, `1.97 → 4.13 ns/op` for `object` against `1.97 → 2.45` for the
typed holder.

The residual cost is one dependent load and the probe reports it honestly (`arm9`, both emissions in
one process, windows/amd64): the raw `Value` getter gets **faster** (`1.03 → 0.87 ns/op` — the wrapper struct shrank
from 24 bytes to 8, so every Go by-value array copy moved with it), the element path over ONE
long-lived table — what the corpus's named arrays actually are, and where the JIT hoists the
loop-invariant getter — sits between `−1%` and `+12%` run to run, and the pathological shape of 64
separate non-resident tables costs `+17…25%`.

**The consequence that had to be measured, not reasoned.** A Go fixed-size array is COMPARABLE and
legal as a map key. With no overrides a C# struct inherits `ValueType.Equals`/`GetHashCode`, and both
read the single `m_value` field — now a *reference*. So two distinct wrappers over equal content began
comparing unequal and hashing differently, missing each other in a map and in `reflect.DeepEqual`:
precisely the silent wrong answer this door exists to remove, traded for a different one. The `==`
operator hid it completely, because `EqualityExpression` binds the wrapper's own
`Equals(IArray<E>)` at COMPILE time and that was structural all along. The Array kind therefore emits
both overrides, delegating to `array<E>`'s element-wise pair so neither depends on the slot's shape
any more:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
public override bool Equals(object? obj) => obj is Table other && Value.Equals(other.Value);

public override int GetHashCode() => Value.GetHashCode();
```

One golib companion follows for the same reason: `GoReflect.TryUnwrapWrapperValue` reads `m_value` by
reflection to hand callers the wrapper's underlying value, so it unwraps the holder's extra level (no
converted or golib type is ever an `IStrongBox`).

Guarded by **`NamedArrayWrapper`**'s map-key probe — two separately built equal keys, a re-store
through the second, a third distinct key, and the same for the VIRGIN zero array whose backing neither
side has materialized. Verified as a real gate rather than a green that cannot go red: with the two
overrides suppressed and nothing else changed, it reports `stdout mismatch C# vs Go`.

**Still not closed, by construction:** a materialization that happens on a by-value COPY of the
wrapper publishes to the copy's field, so the `arm8` `Ꮡ((pageBits)(b))` door above is untouched. The
emission-vs-emission blast radius is nil — a generator change alters no committed `.cs`, and the
suite's Transpile and Target phases stay byte-identical across it.

## A promoted field whose name equals the enclosing type is Δ-renamed

Go lets an embedded struct carry a field whose name equals the type doing the embedding —
debug/gosym's `type Func struct{ *Sym }` where `type Sym struct{ Func *Func; … }`, so `Sym.Func`
promotes onto `Func`. The generator's promoted-field accessor would then emit a `Func` member
inside struct `Func`, which C# rejects (CS0542 — a member cannot share its enclosing type's name).
The `TypeGenerator` Δ-prefixes just that accessor's NAME when its simple name equals the
`NonGenericStructName` (the field ACCESS on the right keeps the original name), matching the
`ΔGoType`/`Δslice` collision-rename precedent:
<!-- illustration: not converter output -->
```csharp
public ref ж<Func> ΔFunc => ref Sym.Value.Func;   // was: `Func => …`, CS0542
```
The promoted field is read on the embedded struct directly (`sym.Func = fn`), never via the outer
value, so no converter reference to the renamed accessor needs coordinating; a package that *did*
read `outerFunc.Func` would surface CS1061 in the gate (none does). Cleared debug/gosym's lone
CS0542. Guarded by `PromotedFieldNameIsType` (a `Node` embedding a `*sym` whose `Node` field
collides — accessed through the explicit embedded path, values vs Go).

## An embedded field is named by GO, not by the C# rendering of its type

Go names an embedded field after the **unqualified type name** — the field of `struct{ *myInt }` is `myInt`, the field of `struct{ io.Writer }` is `Writer`. The converter used to derive that member name from the *rendered C# type*, stripping the package qualifier and any type arguments back to something that looked like the Go name. For every ordinary embed the two strings are identical, which is why the derivation served for years; they part company the moment the converter **renames the type**.

A function-local type is hoisted to package scope under a mangled name (`type myInt int` inside `TestAnonymousFields` becomes `TestAnonymousFields_myIntᴛ1`). Naming the member after *that* left the declaration — and go2cs-gen's generated constructor and promotion accessor, which are both read off it — spelling one thing while every use site kept spelling the Go field name:

```
encode_test.cs(604): CS1061 'TestAnonymousFields_Sᴛ4' does not contain a definition for 'myInt'
decode_test.cs(2532): CS1739 the best overload for 'TestUnmarshalEmbeddedUnexported_S3' does not have a parameter named 'embed1'
```

It also silently flipped the field's **exportedness**, because the derived name begins with the enclosing function's capital: `embed1`, unexported in Go, was emitted `public`. That is not cosmetic — `encoding/json` reads exportedness off the field, and `TestUnmarshalEmbeddedUnexported` asserts precisely that such a field is *not* settable.

The member name is therefore taken from the Go **object** the embed resolves to: a same-package embed resolves to the field itself (`*types.Var`, whose name IS the Go field name by definition), and a selector embed to the embedded type's own `TypeName`. Both are already unqualified and free of type arguments, so this replaces the stripping rather than adding to it; a `*types.PkgName` (an unresolved selector) is deliberately not claimed, since it would name the member after the package.

```go
type (
    myInt int
    MyInt int
    holder struct{ myInt; MyInt }
)
```
<!-- source: src/tests/Behavioral/LiftedLocalTypes/main.cs.target:46-50 -->
```csharp
internal partial struct embeddedLocalTypes_holder /*dyn*/ {
    /*embed*/ internal embeddedLocalTypes_myInt myInt;
    /*embed*/ public embeddedLocalTypes_MyInt MyInt;
…
}
```

**The generator follows.** `StructTypeTemplate`'s promoted-struct accessor derived its access modifier from the same rendered type name; C# requires both halves of a partial member to agree, so the corrected declaration met a generator that still said the opposite (`CS8799`). The accessor scopes by the **member** name, which is what every sibling accessor in that template already did. (Guarded by the `LiftedLocalTypes` behavioral test — value and pointer embeds of function-local named and struct types, positional and keyed construction, writes through an embedded field, and promotion through the embedded struct, all output-compared vs Go.)

A lifted function-local **non-struct** named type carries the same `[GoLocalName]` stamp as a lifted struct
(`[GoLocalName("myInt")] internal partial struct main_myInt {}` in `package_info.cs`), and the reflection
bridge's type naming reads that stamp for any type, so `%T` names it by its Go name. No behavioral test prints
`%T` of such a type; `LiftedLocalTypes` prints it only for a struct.
<!-- history: this paragraph said only lifted STRUCT types were stamped. Probe 2026-10-26, Go 1.26.10 on
     linux/amd64: `type myInt int` and `type names []string` declared inside main emit
     `[GoLocalName("myInt")]` / `[GoLocalName("names")]` (src/go2cs/visitTypeSpec.go localNameAttrFor);
     golib reads it in GoReflect.TypeNaming.cs goBareTypeName (`if (goLocalNameOf(t) is { } localName)`). -->


<a id="an-embedded-predeclared-type-is-a-plain-field-marked-embed-2026-09-05"></a>
## An embedded PREDECLARED type is a plain field marked `/*embed*/`

Go lets a struct embed a predeclared type — `struct{ int }`, `struct{ *int }` — and the embed has
nothing to promote: no methods, no fields, only a name (`int`) and the **Anonymous** bit
`reflect.StructField` reports for it (reflect's `TestFieldPkgPath` checks it). The converter emits such an
embed as a PLAIN field named after its type, which is the right managed shape (there is nothing to promote
from a type with no members), but on the managed side a field named `int` of type `nint` would be
indistinguishable from a field somebody *declared* as `int nint`.

The datum is written where it is lost, exactly as a `/*[N]*/` comment carries a parameter's array length: the two
`handled` branches of `visitStructType` that render an embedded predeclared type (and an embedded POINTER to one)
emit the field with the `/*embed*/` marker, which go2cs-gen records on the struct, and `GoReflect.GoFields` reads it
into `GoFieldInfo.Embedded`, so reflection answers `Anonymous == true` as Go does. Every other embed (a named type, a
pointer to one, an interface) carries the same marker, and go2cs-gen promotes members only through an embed whose
type has some:

```go
func test() struct { string; *int; P; M } {   // TypeConversionReturnType: P = *bool, M = map[int]int
```
<!-- source: src/tests/Behavioral/TypeConversionReturnType/TypeConversionReturnType.cs.target:10-15 -->
```csharp
internal partial struct test_R0 /*dyn*/ {
    /*embed*/ internal @string @string;
    /*embed*/ internal ж<nint> @int;
    /*embed*/ public P P;
    /*embed*/ public M M;
}
```

The marker's predicate is the converter's, not "predeclared": the two branches fire for an embed
written as an identifier whose object's type is not a `*types.Named` — a basic type, or an ALIAS of
a non-defined type (`P`, `M` above; an alias is not `Named` at those branches) — and for a `*T` embed
whose pointee is not `Named`. Go reports every one of them `Anonymous`, so the marker is right for the
whole set. Such embeds are rare: none in the production standard library, and a few dozen sites in a handful
of TEST packages (`reflect_test` most of them).
<!-- census when the marker landed (2026-09-05), keyed on exactly that predicate (positive control:
     TypeConversionReturnType reads 8 sites, four per textual occurrence of its struct): zero in production std
     (positive control: 269 embedded struct fields, not counted); 39 test sites: reflect_test 22,
     internal/reflectlite_test 7, text/template/parse 4, sync/atomic_test 3, math/big_test 2, runtime_test 1. The
     -stdlib two-seeded diff was empty on all three targets, the four banked rows' test sources took their attribute
     hunks with the cut, and CNR moved exactly one behavioral golden (TypeConversionReturnType). Before it, the
     reflection projection keyed embeddedness on the promotion shape and answered Anonymous == false, the other
     half of reflect's TestFieldPkgPath (red since increment E2 landed the first half). --> Guarded by
`ReflectFieldMetadata`'s root-4 rows: `struct{ int }` and `struct{ *int }` report Go's `Name`,
`Anonymous` and `PkgPath`, beside a plain field of a named-int type (must NOT read embedded) and an
embedded named int (Anonymous through the promotion shape already).

## An embedded FUNC type is a nil delegate whose methods promote

A defined func type converts to a C# delegate, and its methods are extension methods on that delegate. Go
lets a struct embed one, and promotes its methods like any embed's: mongo-driver's `decodeAdapter` embeds
`ValueDecoderFunc`, and go-redis's `Client` embeds `cmdable`, whose methods are the client's whole command
set, called through `*Client`.

```go
type cmdable func(cmd string) string

func (c cmdable) Ping() string { return c("ping") }

func (c cmdable) Get(key string) string { return c("get " + key) }

type Client struct {
	cmdable
	addr string
}
```
<!-- source: src/tests/Behavioral/EmbeddedFuncTypePromotion/main.cs.target:30-39 -->
```csharp
internal delegate @string cmdable(@string cmd);

internal static partial @string Ping(this cmdable c) { return c("ping"); }

internal static partial @string Get(this cmdable c, @string key) { return c("get "u8 + key); }

partial struct Client {
    /*embed*/ internal cmdable cmdable;
    internal @string addr;
}
```

The embed is a delegate field, and **its Go zero is a nil func, which is a delegate's own default**, so the
zero-value and field-wise constructors build nothing for it. They once built it as a struct embed's box is
built, `new cmdable(nil)`, which C# reads as a delegate creation with no method (CS0149). An omitted
argument stays null.

The methods promote through the forwarders every embed takes (the value form, and the pointer twin that
derefs and calls it), so `c.Ping()` on a `*Client` binds `Ping(this ж<Client>)`. A delegate has no struct
declaration to harvest methods from, so its methods are read from its package class's symbols, the harvest a
struct known only as compiled metadata takes. That one harvest serves a func type of the struct's own package
and one of another package, whose forwarders are minted into the struct's public sibling class like any
cross-package promotion. The uniqueness count that gates those forwarders reads the delegate's methods too;
uncounted, a name it provides never read as unique, and another package's func type added nothing to the
run-time method set that type assertions read. A pointer-receiver method on the func type promotes through the
box-field descent shim, as any value embed's does.

Where the struct has another embed with a method of the same name, a func type of another package is ranked as a
struct of another package is: the shallower method is promoted, and two equally deep promote neither.
<!-- Increment 2026-12-05 (G, C2's embedded-func-type-promotion class). Before it: CS0149 at every
     delegate-embed constructor, and CS1929 at every promoted call; C2's roots measured go-redis v8 at 2327
     CS1929 (`ж<Client>` has no `Ping`) + 27 CS0149, mongo-driver 10 CS1929 + 8 CS0149, gomega 3 CS0149,
     ginkgo/v2 3 CS0149. The behavioral row was red at the base with 11 CS0149 + 7 CS1929 and built clean after,
     output identical to Go; without the count change its cross-package assertion panicked on a nil t2. -->
Guarded by the `EmbeddedFuncTypePromotion` behavioral test (a local func type, go-redis's shape through a
pointer and a copy, another package's func type, a pointer-receiver method, the nil zero value and an omitted
embed, interface conversions and run-time assertions, output-compared against Go) and by
`EmbeddedFuncTypePromotionTests` (the TypeGenerator over a local and a metadata delegate embed, against the real
golib).

## An EMBEDDED field whose derived name equals the enclosing type is Δ-renamed

The sibling of the case above, one layer earlier: an **embedded** field's member name is the
*unqualified type name* (Go spec), so it can equal the enclosing struct's own name outright.
io's `io_test.go` declares exactly that — a `bytes.Buffer` embedded in a struct called `Buffer`:

```go
// A version of bytes.Buffer without ReadFrom and WriteTo
type Buffer struct {
	bytes.Buffer
	ReaderFrom // conflicts with and hides bytes.Buffer's ReaderFrom.
	WriterTo   // conflicts with and hides bytes.Buffer's WriterTo.
}
```

The NAMED-field path in `visitStructType` had renamed such a field since net's `type file struct{
file *os.File }` (`typeCollidingFieldName`, the `Δ`/`ΔΔ` rules described under
[Type-vs-Method Name Collisions](shadowing.md#type-vs-method-name-collisions)), and every ACCESS
site already emitted the renamed form — `fieldCollidesWithType` compares the selector against its
enclosing named type without caring whether the field is embedded, and `structFieldBoxName` runs the
same rename for the box accessor. Only the EMBEDDED-field DECLARATION path was out of step: it
emitted `getCoreSanitizedIdentifier(goTypeName)` raw, so the declaration and its accesses disagreed
and the struct itself was CS0542:

<!-- source: src/core/io/io_test.cs:24-28 -->
```csharp
partial struct Buffer {
    /*embed*/ public bytes_package.Buffer ΔBuffer;
    /*embed*/ public io_package.ReaderFrom ReaderFrom; // conflicts with and hides bytes.Buffer's ReaderFrom.
    /*embed*/ public io_package.WriterTo WriterTo;     // conflicts with and hides bytes.Buffer's WriterTo.
}
```
<!-- the unrenamed declaration, `Buffer`, inside struct `Buffer` is CS0542. -->

The rename is applied once, before the four embed emission forms (interface embed, the two plain-field
arms, and the promoting embed field), using the same raw compare the named-field path uses (escape
and `Δ` markers stripped on both sides), so the marker doubling for a keyword-family or already-Δ-
renamed enclosing type carries over unchanged. Promotion is unaffected — the `TypeGenerator` derives
the `Ꮡ` accessor and every promoted forwarder from the DECLARED member name, so `Ꮡ` + the renamed
member is what both the generator and the converter's call sites spell (`rb.of(Buffer.ᏑΔBuffer)`).
The collision is only expressible across packages (one package cannot declare two types with the same
name), so it is absent from the single-package behavioral corpus, and the behavioral regression check is
byte-identical apart from the new guard. <!-- [CNR](../Glossary.md#cnr) --> Cleared io's test-host CS0542. Guarded by
`EmbeddedTypeNameCollision` (a `main.Buffer` embedding `inner.Buffer`, exercising BOTH halves the
rename must keep consistent — the explicit field selector `b.Buffer.Data` incl. a write-through, and
the promoted fields plus value- and pointer-receiver methods reached through it — with a composite
literal keyed by the embedded field and a `new(T)` zero value, values vs Go).

### An embedded interface named like its struct is reached through the renamed field
The same rename applies when the embed is an INTERFACE of the struct's own simple name — the everyday
wrapper `type Conn struct{ net.Conn }` — and both readers of an interface embed spell the declared
`Δ` field. A promoted call hops through the field rather than binding a promoted forwarder (see
[Promoted methods through embedded INTERFACE fields](pointers.md#promoted-methods-through-embedded-interface-fields-route-per-member-to-the-declaring-field)),
so the hop names the field as declared:

```go
type Conn struct {
	shapes.Conn
	label string
}

pc := &Conn{Conn: shapes.NewPipe("p"), label: "ptr"}
fmt.Println(pc.Conn.RemoteAddr(), pc.LocalAddr(), pc.RemoteAddr())

w := Writer{Writer: &sb} // type Writer struct{ io.Writer }
n, err := w.Write([]byte("direct"))
```

<!-- source: src/tests/Behavioral/SameNameInterfaceEmbed/main.cs.target:16-19 -->
```csharp
partial struct Conn {
    /*embed*/ public SameNameInterfaceEmbed.shapes_package.Conn ΔConn;
    internal @string label;
}
```
<!-- source: src/tests/Behavioral/SameNameInterfaceEmbed/main.cs.target:80 -->
```csharp
    fmt.Println(pc.ΔConn.RemoteAddr(), (~pc).ΔConn.LocalAddr(), pc.RemoteAddr());
```
<!-- source: src/tests/Behavioral/SameNameInterfaceEmbed/main.cs.target:86 -->
```csharp
    var (n, err) = w.ΔWriter.Write(slice<byte>("direct"u8));
```

go2cs-gen's interface adapters for such a struct (the value partial, its method-set entries and the
`ж` pointer adapter) forward each promoted member through the same declared field —
`ΔConn.Read(…)`, `recvᴛ.ΔConn.Read(…)`, `m_box.Value.ΔConn.Read(…)` — where the forwarding field was
otherwise derived from the interface's simple name. Only the exact collision qualifies: the struct and
the interface share a simple name and the struct declares the `Δ` field with the interface's type. A
struct of any other name keeps the plain embed field.
<!-- Both readers spelled the bare name before: the converter's promoted-call hop (CS1061 at every
     promoted call through the embed) and the generator's forwarding field (CS0120 on the value
     partial, CS1061 on the method-set entries and the pointer adapter). The explicit selector
     `pc.Conn` already took the rename. Measured on golang.org/x/text's `type Encoding struct
     { encoding.Encoding }` (encoding/internal) before the cut. -->
Guarded by: `SameNameInterfaceEmbed` (net.Conn-, io.Writer- and context.Context-shaped wrappers cast to
their interfaces by value and by pointer, a promoted call through each, an override, and the
same-name STRUCT embeds `Builder` and `Reader` as controls; values vs Go) and GenTests'
`SameNameInterfaceEmbedTests` (the generated forwards and their compile, with a differently named
struct as the control).

### A method promoted under its struct's own name is implemented explicitly
The converse collision is a promoted METHOD named like the struct. go.opentelemetry.io/auto/sdk's unexported `span`
embeds `noop.Span`, which embeds `embedded.Span`, whose unexported method is `span()`: Go's otel packages keep other
packages from implementing their interfaces except by embedding. Go sees no conflict. go2cs-gen implements the
promoted interface on `span`, and an implicit member `span()` inside struct `span` is CS0542. So the struct's own name
is one go2cs-gen treats as taken, and the promoted member takes the explicit form `embedded.Span.span()`, which is all
interface dispatch needs. The method is unexported, so no other package calls it by name, and a call within the
package hops through the embedded field. The same applies at any depth: the sdk's `tracerProvider` gets
`tracerProvider()` through an own struct and then the noop struct.

Another package calls an EXPORTED method by its name, and an unexported embed gives it no field to hop through (`type Write struct{ writer }`,
`w.Write()`). C# has no such member either, so the struct gets a forwarder, an extension method in its method holder
(`unwrittenPromotions.go`, row `BoundPastHiddenEmbed`).
<!-- G, 2026-12-15, atlas class #8 (claude/g-atlas-hops). Measured at base 79fc3d21bb, base go2cs-gen: the row read
     CS0542 x3 (span, tracer, tracerProvider), the error the otel auto/sdk closure read. -->
Guarded by: `PromotedMethodNamedLikeStruct` (the three sdk structs, at depths one and two, reached through the trace
package's interfaces, with a span asserted back to its interface from `any`; values vs Go).

### A bound method below an embed of another package is bound on the struct that holds it
Go keeps the receiver of a method value, and of a deferred or `go` statement's call, as it is at that statement. The walk to it
names each embedded field. With `type h struct{ *lib.In }` and `type In struct{ *counter }` in `lib`, no C# of another assembly can name
`counter`, so the walk stops at the struct that holds that field, `lib.In`, and the method is called there, on `lib`'s own forwarder:

<!-- source: src/tests/Behavioral/BoundPastHiddenEmbed/counted/counted.go:29-35 -->
```go
	p := h{lib.NewIn(1)}
	read, add := p.Read, p.Add
	p.Inc()
	fmt.Println(read(), add(10), p.Read())
	inc, next := p.Inc, p.Next
	c := p.Read
	p.Swap(7)
```
<!-- source: src/tests/Behavioral/BoundPastHiddenEmbed/counted/counted.cs:35-44 -->
```csharp
    ref var p = ref heap<h>(new h(lib.NewIn(1)), out var Ꮡp);
    var recvʗ1 = builtin.boundEmbed(p.In.Value, "counter");
    var recvʗ2 = builtin.boundEmbed(p.In.Value, "counter");
    var read = [GoWrapper("counter.Read-fm", "BoundPastHiddenEmbed/counted/lib")] () => recvʗ1.Read();
    var add = [GoWrapper("counter.Add-fm", "BoundPastHiddenEmbed/counted/lib")] (nint p1) => recvʗ2.Add(p1);
    p.Inc();
    fmt.Println(read(), add(10), p.In.Value.Read());
    var recvʗ3 = Ꮡ(p.In.Value);
    var recvʗ4 = Ꮡ(p.In.Value);
    var inc = recvʗ3.Inc;
```

A **pointer** method (`Inc`) belongs to the pointer in `counter`, and a copy of the `lib.In` keeps that pointer, whatever `lib` stores in
the field afterwards. The copy is boxed, since a method group binds over a box. A **value** method (`Read`) belongs to a copy of what the
pointer points at, so golib's `boundEmbed` copies the struct and each value down the named embeds, and points the copies at each
other. It reads the fields by reflection, once for each binding; a plain call `p.Read()` has no such cost. Nothing in `lib` is
needed for it, so `lib` can come from an older conversion.

A method of an **interface** below such a field is bound over the struct's value too. golib reads the interface, and panics where Go does, at
the statement, for a nil one (`nonnilEmbed`); below a hidden pointer it copies the way as above.
(Guarded by `BoundPastHiddenEmbed`: every position an expression can stand in, one and two hidden pointers, arrays, generic embeds,
interfaces, nil at each level; output-compared vs Go.)
<!-- C4, 2026-12-28, claude/c4-fix-hidden-promotions (issue 148). These bindings were refused (GO2CS2026), and one through an interface
     below a hidden pointer read the later value, silently. hiddenPointerPath and boundHiddenEmbed (convSelectorExpr.go),
     lastPointerEmbedBox (visitDeferStmt.go), GoReflect.BindEmbed. -->

### Another package's unexported method is called on the embed that has it
A package can seal an interface with unexported methods, and another package then implements it by embedding a type that
has them. `google.golang.org/grpc` does this with `CallOption`, and every client library embeds `grpc.EmptyCallOption`:

```go
type retryOption struct {
	grpc.EmptyCallOption       // before(*callInfo) error, after(*callInfo, *csAttempt)
	tries int
}

opts := []grpc.CallOption{retryOption{tries: 3}}
```

grpc calls `before` on each option, and that is `EmptyCallOption`'s. In C# the method is `internal` to grpc's
assembly, so the code generated for `retryOption` can neither see it nor call it. The converter can, so it records the
method and the embedded fields that lead to it, once for the type:

<!-- illustration: the record a conversion of etcd's client writes (not in the tree) -->
```csharp
[assembly: GoForeignPromotion(typeof(retryOption), "after", "EmptyCallOption")]
[assembly: GoForeignPromotion(typeof(retryOption), "before", "EmptyCallOption")]
```

go2cs-gen implements the interface member by following those fields to the embedded value and calling the method
through .NET's `UnsafeAccessor`, which binds a method of another assembly by name and signature, under Native AOT too:

<!-- illustration: go2cs-gen output, shortened (generated files are not tracked) -->
```csharp
error CallOption.before(ж<callInfo> c) => promotedᴛ.before(this.EmptyCallOption, c);
```

.NET looks the method up when the call first runs. A library built from another conversion than the one this package
was built against may not have it, and the call then throws a `MissingMethodException` that names the Go method and
the assembly: the two packages have to come from matching conversions.

A pointer-receiver method is recorded with `PointerReceiver = true` and gets the field's own storage, never a copy, so
what it writes is in the embedded value afterwards. A path of several embeds is joined by dots
(`"Option.NamedOption"`). A type defined over a struct (`type renamed own`) has the struct's embeds and is recorded
the same way.

Go keeps lib's `before` and a `before` the type declares itself apart, since each belongs to its own package. The record says
which one the interface means, so both work: lib calls lib's, and the type's own package calls its own. A method with an
empty body and no such rival is not recorded when the type has a single embed, and its member is an empty stand-in, which
is what Go calls. That is the marker every generated gRPC server embeds (`mustEmbedUnimplementedGreeterServer()`). With
several embeds, or in a type defined over another struct, go2cs-gen cannot tell which embed the marker comes from, and it
is recorded.

**The method can come from an embedded interface.** `type own struct{ lib.Sealed }` has the `seal` of whatever value
`lib.Sealed` holds, and with `func (own) seal() string` it has main's `seal` as well. C# calls an interface's member by the
interface, so the record needs only the path, and go2cs-gen writes the call on the field:

<!-- illustration: go2cs-gen output, shortened (generated files are not tracked) -->
```csharp
@string lib_package.Sealed.seal() => ((lib_package.Sealed)this.Sealed).seal();
```

Such a method is recorded when a method of another package on the same type has its name, whichever package that is, when
the type is defined over the struct that embeds the interface, and when the type is another package's own. In any other type
the names alone say the same. Where the rival is this package's own method from another embed (`struct{ value; lib.Sealed }`
with `func (value) seal() string`), it is recorded too, and `this.value.seal()` is called. The struct's forwarder of that
name is this package's method, so lib's gets none.

A pair that needs a record for one method records each of its embedded interfaces' methods too, so that it is written whole:
`struct{ lib.M; lib.Sealed }` meets lib's interface over `mark` and `seal` with `M`'s `mark` and with the `seal` of the value
in `Sealed`.

The entry golib reads for an assertion that has no record (`seal(this own)`, in the class beside the implementation) has
the bare name too. It is written unless another method of that name can come from this package or from another package's
interface (`ForeignPromotions.NameHasRival`): golib calls a method by its name, so with both it could call the wrong one.
<!-- C4, 2026-12-22, claude/c4-unexported-name-identity (COORD). embeddedInterfaceMethodNeedsRecord. The bare name took the
     type's own method, so lib's a.seal() called main's, silently. Census (go/types): the standard library with its tests
     has no such type on linux/amd64, linux/arm64, windows/amd64, darwin/amd64 or darwin/arm64, so no record there. -->

A [constraint proxy](generic-constraints.md#a-pointer-under-a-generic-in-place-or-another-packages-constraint-takes-the-proxy-too)
has no stand-in, so it records every such method, an empty one too.

**A type of the other package's own** is recorded the same way, with no path. `lib.New(lib.WithName{"x"})`, where
`func New(options ...option)` takes an interface only lib can name, converts lib's value in the calling package, and lib has
no adapter for that pair: it writes one for its exported interfaces, and for the conversions in its own code. A function
type is the usual option, and its method is called on the function:

<!-- source: src/tests/Behavioral/SealedInterfaceForeignValue/package_info.cs:46-46 -->
```csharp
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceForeignValue.lib_package.OptionFunc), "apply")]
```

**A method that comes from a field the calling package cannot name** (`type Holder struct{ secret }` in lib) is called on
`Holder`. lib's assembly has a forwarder for each method `Holder` promotes, and the record says that this is the one:

<!-- source: src/tests/Behavioral/SealedInterfaceForeignValue/package_info.cs:56-56 -->
```csharp
[assembly: GoForeignPromotion(typeof(holder), "describe", "Holder", Forwarded = true)]
```

The same record serves a method of an interface below that field: `type Outer struct{ inner }` over `type inner struct{ I }`
in lib. There `Outer` implements lib's interface in C#, and that is what the adapter of `type T struct{ lib.Outer }` calls:
`((I)value.Outer).m()`, or `value.Outer.m()` where lib does not export the interface. A method `m` that `T` has of its own is
this package's, so Go calls it through this package's interfaces only. Row `SealedInterfaceThroughEmbed`, beside.go.

**A type assertion finds the type too.** `lib.IsSealed(w)`, where `func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }`,
is true in Go for `type W struct{ lib.V }`, though no conversion in either package says so. The run-time search for `W`'s
methods cannot find lib's `seal`, which is internal to lib's assembly. So the converter records the pair where `W` is
declared, by value and by pointer, for each exported interface of the package that declares the method, or of a package in
between that this one imports, directly or not, and for each interface of the package being converted:

<!-- illustration: the records a declaration of W writes (not in the tree) -->
```csharp
[assembly: GoForeignPromotion(typeof(W), "seal", "V")]
[assembly: GoImplement<W, lib_package.Sealed>(Pointer = true)]
[assembly: GoImplement<W, lib_package.Sealed>]
```

Where `W` has several embeds, the exported methods are reached as a call reaches them, by Go's depth. golib finds the
methods of a pointer to a generic struct among the struct's own, and lib's `seal` is none, so go2cs-gen registers that adapter
open (`AdapterRegistry.RegisterOpen`) and golib closes it over the type arguments of the pointer it meets. That holds for a
`seal` with an empty body as well, which has no `GoForeignPromotion` record and which the adapter answers with an empty method
of its own (behavioral row `SealedMarkerGenericPointer`).

A package in between is otel's `trace`, whose `Span` embeds `embedded.Span` with its `span()`. The record also decides where
`W` has a method `seal` of its own, which in Go is another method: C# would take that one for the interface's by its name,
and the adapter calls lib's (row `SealedInterfaceBesideOwnMethod`).

Such a record is written before any conversion asks for it, so it must not break a build: a pair whose adapter could not
call a method is left out, and the assertion reads false
([known issue](../KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
`reflect.Type.Implements` and `reflect.TypeAssert` ask for the same adapters as the assertion.
<!-- C4, 2026-12-22, claude/c4-sealed-through-embed (COORD; found by R's three-package generator). sealedThroughEmbed.go,
     from visitTypeSpec, so a function's own types are covered. Census (go/types, sealedPairsThroughEmbed): the standard
     library, 0 types on linux/amd64 (with its tests), linux/arm64, windows/amd64, darwin/amd64 and darwin/arm64;
     client-go, apimachinery and api 0; x/tools and staticcheck 0; grpc, otel and protobuf 9 types, 23 records; etcd
     2 types, 5 records.
     2026-12-27, claude/p1-own-method-hides-iface (P1, J415): the packages in between (importersOf). -->

**A struct that holds the interface itself in such a field** (`type T struct{ impl }` in lib) has each method of `impl` as a public C#
member, and the adapter calls that: `value.T.m()`. A type of this package that is defined over it, `type D lib.T`, converts to it first:
`((lib_package.T)value).m()`.

**A method whose signature names the type parameters of its generic type** (`func (b Box[X]) g() X` of `type Box[E any]`) is found by that
signature, not by the interface's, `g() int`. The record carries it over the parameters that `Box` declares, the result first:

<!-- illustration: the record of `type U struct{ lib.Box[int] }` (row SealedInterfaceHiddenField, generic) -->
```csharp
[assembly: GoForeignPromotion(typeof(U), "g", "Box", Signature = new[] { "E" })]
```

The accessor is then a generic method, `extern E g<E>(…, Box<E> recv)`, and C# infers `E` from the receiver. A type of this package that is
generic itself (`type GU[T any] struct{ lib.Box[T] }`) gets one adapter for all its instantiations, and go2cs-gen reads from the same
signature which of its parameters the interface takes. (Guarded by `SealedInterfaceHiddenField`.)
<!-- C4, 2026-12-28, claude/c4-fix-hidden-promotions (issue 148): holderImplements and openMethodSignature
     (foreignUnexportedPromotionRefusal.go), spellOpenSignatures (foreignPromotionRecord.go), ForeignPromotions.DefinedOver and Records. -->

Two shapes are refused with `GO2CS2016`
([known issue](../KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
<!-- P2, 2026-12-22, claude/p2-foreign-unexported-promotion (COORD 20261222T003228Z: cure the refusal that keeps etcd's
     client out). The accessor calls lib's method and not the embedded value seen as lib's interface: a type may meet the
     interface through two embeds, one method each, and lib need never convert its own type to it. UnsafeAccessorType
     names the class of the method because a static class is no parameter type. A generic type's method needs its type
     parameters on the accessor METHOD: on the class, .NET 10 throws MissingMethodException. The record does not name the
     interface, so every conversion of the type shares it. foreignPromotionRecord.go; go2cs-gen ForeignPromotions.cs. -->
Guarded by: `ForeignUnexportedPromotion` (value and pointer embeds, both receiver kinds, one and two levels, rivals, generic
types, another package's outer types, type arguments and a nil embed; compared with Go), `ForeignEmbedSealedMarker` (the
unrecorded marker), `GenericConstraintProxy` (constraint proxies), `SealedInterfaceForeignValue` (lib's own values, options, forwarders),
`SealedInterfaceThroughEmbed` (assertions, type switches and reflection with no conversion), `UnexportedNameIdentity` (a method
of the same name in two or three packages, through embedded interfaces), the converter's `TestSealedPairsThroughEmbed`,
`TestEmbeddedInterfaceMethodRecords` and `TestForeignPromotionRecords`, and GenTests' `ForeignPromotionTests`.

An assertion that the converter cannot foresee, to an interface that the other package does not export, to a literal, or of a struct with no name, has no
record. golib asks such a type when the program runs: where no method of the value fits an unexported one of the interface, it goes through the embedded
fields by Go's rule, the shallowest method of the package counts and has to be alone at its depth, and calls it on the field that it found
(`TypeExtensions.EmbeddedMethods.cs`). Only a miss pays for that, once per type and interface. (Guarded by `ForeignPromotionAtRunTime`, which asks for an
exported and an unexported method at the same places in 120 random embed trees: the first by the converter's forwarders, the second by golib.)

## Promoted pointer methods descend multi-hop value-embed chains
A pointer-receiver method promoted through two or more embedded VALUE structs descends hop by hop. Reached through a pointer, the first hop goes through the `&`-machinery (box-vs-parameter distinction), then one `.of(<Owner>.<field-box>)` view per additional hop -- the `ж<T>` field views compose onto the method's receiver box (reflect's `sliceType` embeds `abi.SliceType` embeds `abi.Type`, whose `Common()` extension binds `ж<abi.Type>` -- CS1929): `Ꮡp.of(rig.ᏑDevice).of(CrossPkgLib.Device.ᏑSensor).Calibrate(…)`. An addressable value (the enclosing `ref` receiver, or a local) takes the bare field path instead, which binds the `ref` overload directly -- `CrossPkgUser`'s local `rg`:
<!-- source: src/tests/Behavioral/CrossPkgUser/main.cs.target:197 -->
```csharp
rg.Device.Sensor.Calibrate(3D);
```
A chain broken by a pointer embed falls through unchanged. Guarded by `CrossPkgUser`.

## A promoted pointer method's embed view names a generic instance in C#
A pointer method promoted from an embedded struct, called on a generic instance that is reached through a
pointer field or held in a package variable, takes the embed's view inside the instance's box, and the
view names the instance by its C# spelling:

<!-- source: src/tests/Behavioral/PromotedMethodGenericElement/main.go:30 -->
```go
	r.p.f.Bump()
```
<!-- source: src/tests/Behavioral/PromotedMethodGenericElement/main.cs.target:37 -->
```csharp
    r.p.Ꮡf.of(G<nint>.ᏑBase).Bump();
```
A local, a value field and a slice element take the bare field path, `g.Base.Bump()`, as a non-generic
instance does ([the multi-hop rule](#promoted-pointer-methods-descend-multi-hop-value-embed-chains)).

**Why.** The view's owner type is written from the receiver expression's type, which spells a generic
instance in Go's syntax, `G[int]`; C# reads `G[int].ᏑBase` as an element access on a type and refuses it.
<!-- 2026-12-01, G's address-chain hunt root K6 (29 cells at master), COORD 203736Z. The std census over go1.26.11 on four targets found 5 promoted-on-generic call sites, all on a plain variable, none on this path. G's array-element arms also name an array box the local does not have at master (CS0103, a non-generic element too); P4's claude/p4-clause-method-write cures those by calling on the element. -->
(Guarded by the `PromotedMethodGenericElement` behavioral output test: G's witness through a pointer field,
a package variable, and as near misses a local, a value field, a slice element, the instance's own pointer
method, a value method and a field address.)

## An embed spelled through an alias is named after the alias
Go names an embedded field after its type as spelled, so an embed written through an alias takes the alias's
name, and the C# member keeps it:

<!-- source: src/tests/Behavioral/ForeignAliasPointerEmbed/main.go:22 -->
```go
type W struct{ *IB }
```
<!-- source: src/tests/Behavioral/ForeignAliasPointerEmbed/main.cs:25 -->
```csharp
    /*embed*/ public ж<IB> IB;
```
Here `IB` aliases `impl.Box[int]`, so the member's type resolves to `Box<nint>`, whose name is not the
member's. go2cs-gen still finds the embed, by reading the member's declared type as written, and the
interface forwarders it writes for a promoted method bind as they do for `struct{ *impl.Box[int] }`: a pointer
method on the embedded box, a value method from another package through that package's class.

An alias another package declares is spelled with that package's name, `midꓸIP` for `mid.IP`, and the member
is named after its last part, as Go names the field:

<!-- source: src/tests/Behavioral/ForeignAliasPointerEmbed/reexport.go:13 -->
```go
type WM struct{ *mid.IP }
```
<!-- source: src/tests/Behavioral/ForeignAliasPointerEmbed/reexport.cs:16 -->
```csharp
    /*embed*/ public ж<midꓸIP> IP;
```

**Why.** The generator matched an embed by its member name against its type's name, and took a value embed
for one from another package only when its spelled type had a package qualifier. An alias defeats both: the
names differ, and the spelling has no qualifier. The forwarders dereferenced the box first, or called the
other package's method from a namespace that cannot see it (CS1929).
<!-- 2026-12-21, the A-reviewer's N2 (12-18 read of P2's seat 5), COORD 190127Z. go2cs-gen
     StructDeclarationSyntaxExtensions.GetPointerEmbeds admits SpellsPointerTo; ImplementGenerator
     soleValueHopForeign reads the value embed's package class off its symbol. Std census at master: no pointer
     embed spelled through a renaming alias, and no value one with an Implement record. The imported alias is
     P3's F1 on 65df8bc1fe, 20261221T222150Z. -->
(Guarded by the `ForeignAliasPointerEmbed` behavioral output test, generic and non-generic foreign structs by
pointer and by value, aliases declared here, in another package and over one another, with the unaliased
spellings and a named field spelled like the embed as controls, and by `ForeignAliasPointerEmbedTests`.)

## A promotion forwarder's receiver never shares a name with the method's parameters
go2cs-gen writes a forwarder for every method promoted through an embedded field, and names its receiver `target` (its box form `Ꮡtarget`). A promoted method can have a parameter of that very name: testify's `suite.Suite` promotes `ErrorAs(err error, target any, ...)` from `assert.Assertions`. Sharing the name declares it twice (CS0100), and inside the forwarder it could bind the parameter where the receiver was meant. The receiver therefore takes the converter's `Δ` prefix whenever a parameter already uses the name:
<!-- illustration: not converter output -->
```csharp
internal static @string Pair(this ByValue Δtarget, @string target) => Δtarget.Base.Pair(target);
```
The rule covers forwarders for an embed in the same package and for an embed from another package alike. Guarded by the `PromotedTargetParam` behavioral test, whose output shows the receiver's state beside the parameter on every line.

## A struct's promotion forwarders live in a class of the struct's own
The forwarders go2cs-gen writes for the methods a struct promotes from an embedded struct of its own package are members of a static class of that struct's own, `<pkg>ᴛ<Struct>ᴛpkg`, beside the package class in the same namespace. They are extension methods, so a call `outer.Val()` binds as before wherever the namespace is in scope, which every converted file has. A struct that forwards nothing, because it declares every method its embeds would promote or because the names shadow or tie, gets no class: the notes of what was not promoted are written as comments after the package class. The class is marked `[GoPromotedHost(typeof(Struct))]`, and a generator that reads a referenced assembly finds a struct's forwarders by that attribute, never by the class's name:
<!-- illustration: go2cs-gen output for `type outer struct{ mid }` in package main, as the PromotedMethodFrames behavioral test's build writes it -->
```csharp
[global::go.GoPromotedHost(typeof(global::go.main_package.outer)), global::System.CodeDom.Compiler.GeneratedCode("go2cs-gen", "1.26.10"), global::System.Diagnostics.DebuggerNonUserCode]
internal static class mainᴛouterᴛpkg
{
    [global::go.GoPromoted(Depth = 1)] internal static global::go.@string Val(this global::go.main_package.outer target) => target.mid.Val();
}
```
Through 1.26.10.3 they were members of the package class. Two things follow from the move. A package class no longer grows with every struct that embeds a method-rich base: the .NET runtime loads at most 65,521 methods on a static class, and one converted package class held well over that many forwarders and threw `TypeLoadException` at its first use<!-- 107,835 forwarders, as measured when the limit was found; moved out of the text 2026-11-15 (seat 3b): an exact corpus figure. --> (`GO2CS0012` now fails the build for a type that would). And a forwarder is no longer a frame of the Go program: `runtime.Caller` inside a promoted method reads the caller, as Go does, where it read the forwarder's name before. A method expression that selects a promoted method (`outer.Val`, `(*outer).Ptr`) names the forwarder in the struct's class, `((Func<outer, @string>)(mainᴛouterᴛpkg.Val))`: it is the one function the struct's method table holds, as in Go, so `reflect` and `runtime.FuncForPC` read the expression and the table as the same func, named `main.outer.Val`. Where no forwarder takes the expression's receiver (a value method off the pointer type, or a pointer method off a value type that reaches it through a pointer embed), it is a lambda marked `[GoWrapper]`. A method an embedded INTERFACE promotes has no forwarder to name: it is the interface value's own method. The expression is then a lambda that walks the embed path to the interface field and calls the method there, as a call does: `S.Name` with `type S struct{ namer }` is `((Func<S, @string>)((p0) => p0.namer.Name()))`, and `(*S).Name` reads its receiver through the wrapper's nil fault first. The walk stops at the first unexported embed of another package and calls the member go2cs-gen gives the struct it stops at, as a call through that embed does. Guarded by the `PromotedInterfaceMethodExpr` behavioral test.<!-- atlas NOTE4 (P3, 2026-12-15): the bare group bound an unrelated extension of the same name (CS0123) and `(*S).Name` handed it the struct (CS1503); the row reads 20 errors at the base. --> Forwarders for an embed from another package have their own class, `<pkg>ᴛ<Struct>ᴛxpkg`, as before. Guarded by GenTests `PromotedHostClassTests` and the `PromotedMethodFrames` and `PromotedMethodExpr` behavioral tests.
<!-- the design and its measurements: docs/phase4/DESIGN-promoted-forwarder-placement.md -->

**A pointer method of a zero-size embed takes its receiver from the embed's accessor.** An empty struct embedded beside a
field with no pointer in it shares that field's bytes, so the zero-size layout declares it `readonly`, and a `this ref`
method cannot take it by reference (CS0192). The forwarder calls `T.ᏑE(ref target).M()`, where the accessor answers the
shared slot for the type: a zero-size value has no bytes to write. This holds for an embed of the struct's own package and,
in the sibling class, for one of another package, as in `cloud.google.com/go/storage`'s
`struct{ internaloption.EmbeddableAdapter; useJSON bool }`. The `ZeroSizeEmbedOfOtherPackage` row runs it beside Go.

**No constructor stores a zero-size field.** C#'s empty struct has a byte, which is the first byte of the field at the same offset. The constructor of the
exported fields, which a literal of another package calls, stored an unexported embed after them: `lib.Counter{N: 1}` over
`struct{ noCopy; N int }` had N = 0. The argument for such a field is evaluated and dropped, as in Go. Guarded by
`ZeroSizeEmbedOfOtherPackage`, literals.go.

## A pointer method promoted through a pointer is callable on a value that is not a variable
With `type one struct{ *node }`, `*node`'s methods are in `one`'s value set, so Go calls them on a call's result, a
map element, a type assertion, a received value or a literal. The forwarder go2cs-gen gives `one` takes it by `ref`,
which C# refuses for such a value, so the call is made on the embedded pointer:

```go
fmt.Println(m["a"].kind())
```

<!-- source: src/tests/Behavioral/PromotedPtrMethodOnTemporary/main.cs.target:50 -->
```csharp
fmt.Println(m["a"].node.kind());
```

A variable's call keeps the Go form, `o.kind()`. (Guarded by `PromotedPtrMethodOnTemporary`.)

## A promoted method that a test file declares is called through the embedded fields

A `_test.go` file may add a method to a type of the package: `func (c *baseClient) Pool() *pool` in go-redis's
`export_test.go`. In Go every struct that embeds `*baseClient` has it. In C# the member that passes a promoted call on is
generated with the struct, in the package's own assembly, and that assembly holds no test file. So a converted test names the
embedded fields: `c.Pool()` is `c.baseClient.Pool()`, and the method value `o.Add` through a value embed is
`o.ᏑbyValue.Add`. The pass runs on the syntax tree after the load (`testDeclaredPromotion.go`), only for a method that a test
file declares on a type of another file.

Two uses still do not build: the struct as an interface that has the method, `var a adder = lib.NewOther()`, and the method
expression `(*Other).Add`. (Guarded by `TestATestDeclaredPromotedMethodIsCalledThroughItsEmbeds` and
`TestATestDeclaredPromotedMethodBuildsAndRuns`.)

## A nil embedded pointer is holdable and assignable — only its dereference panics

Go permits an embedded pointer to *be* nil: constructing `&Setting{name: name}` with the embedded
`*setting` unset, comparing it (`s.setting == nil`), and assigning it after construction
(`s.setting = lookup(…)` — internal/godebug's `New` → `once.Do` population shape) are all legal;
only *dereferencing through* the nil embed panics. The generator's promoted-pointer machinery
(a `ж<ж<T>>` box behind a ref accessor) previously conflated the two: the accessor resolved the box
with `.Value`, which treats a null held value as a nil-pointer dereference — so the *first touch* of
an unpopulated embed (even the legal `== nil` comparison, or the assignment that would populate it)
panicked from the accessor. Two rules separate holding from dereferencing:

1. **Reading or assigning the embed never dereferences.** The pointer embed is a field the converter
   declares (`/*embed*/ internal ж<setting> setting;`), so `s.setting`, `s.setting == nil` and
   `s.setting = …` are plain field accesses on the held `ж<T>`. (While the generator owned the storage,
   the same rule was its `partial ref` accessor resolving the box through golib's nil-check-free
   `ValueSlot` instead of `.Value`.)
2. **The parameterized constructors box a nil pointer for an omitted POINTER embed** (`arg ?? new
   StandardBox<T>(nil)`), matching what the NilType/parameterless constructors emit. The held value
   is then a *nil box* rather than a raw null, so a genuine deref of the nil embed panics with Go's
   `runtime error: invalid memory address or nil pointer dereference` (recoverable) instead of
   surfacing an unrecoverable `NullReferenceException`, and a nil embed compares equal regardless of
   which constructor produced it (`ж.Equals`: nil == nil). Value embeds are untouched (their member
   type is a value type — never null).

<!-- illustration: the declaration is EmbeddedPointerNilAssign's golden; the constructor is composed from
     StructTypeTemplate's field-wise constructor arm (memberValue / PointerConstructedTypeName), not a committed file -->
```csharp
partial struct Setting {
    internal @string tag;
    /*embed*/ internal ж<setting> setting;
}

// generated field-wise ctor: an omitted pointer embed holds a nil BOX, not a raw null
internal Setting(@string tag = default!, ж<setting> setting = default!)
{
    this.tag = tag;
    this.setting = setting ?? new StandardBox<setting>(nil);
}
```

Go's nil-deref panic is preserved *downstream*, where the actual dereference happens. A promoted field and a
promoted value-receiver method descend `setting.Value.name`, and that `.Value`, on the held nil `ж<T>` itself,
routes through the strict panic path. A promoted pointer-receiver method gets the pointer as it is, nil or not,
because Go passes it and only the method's own use of its receiver panics: go2cs-gen's forwarder calls it on
`target.setting.DerefOrNull().bump()`, and a call through another package's embed is written on the field,
`t.Type.Uncommon()`. (Guarded by `PromotedNilEmbedded`.) (Guarded by
the `EmbeddedPointerNilAssign` behavioral test — compare-nil on a fresh instance, a recovered deref
panic through the nil embed, assignment of a nil pointer variable, post-construction population, and
aliasing through the populated embed, vs Go; each half discriminates independently — without (1) the
nil-variable assignment leg panics, without (2) the recover leg crashes with an unrecoverable NRE.)

## A field promoted through an embedded POINTER is rooted at the POINTED-TO allocation

A Go pointer's identity is the storage it names, and `f.pfd` for `type File struct{ *file }` is by
definition `f.file.pfd` — one address, whichever spelling reaches it. go2cs encodes a field reference
as **(containing allocation, field token)**, so that encoding is right only while the accessor stays
inside the allocation it was handed. A promotion that crosses a pointer does not: the generated
accessor deref'd on the right,

<!-- illustration: not converter output -->
```csharp
// was — reaches the right storage, but describes the WRONG allocation
internal static ref FD Ꮡpfd(ref File instance) => ref instance.@file.Value.pfd;
```

so `of()` rooted the resulting pointer at the outer `ж<File>` box. Reads and writes still landed in
the real `file.pfd` (the `ref` is correct), which is why nothing looked wrong; only the *identity*
was, and it was wrong in the one way that cannot be seen locally — `&f.pfd` taken through `*File` and
`&file.pfd` taken through `*file` stopped being the same pointer.

The accessor takes the hop **before** the reference is built, handing the inner type's own
accessor to the inner box:

<!-- illustration: not converter output -->
```csharp
// the pointer is rooted where Go roots it
internal static ж<FD> Ꮡpfd(ref File instance) => instance.@file.of(global::go.os_package.file.Ꮡpfd);
```

Call sites are untouched (`Ꮡf.of(File.Ꮡpfd)` still): golib gains a `FieldPtrFunc<T, TElem>` delegate
plus matching `of`/`at` overloads, and C# picks the overload by the accessor's return type. The form
composes for a multi-level embed (`fileWithoutReadFrom` → `*File` → `*file`) because the inner
accessor may itself be this shape. **Value embeds keep the plain `ref` form** where their promoted
fields live in the enclosing allocation, so the existing rooting is already right. A field that a value
embed itself reaches through a pointer does not: for `type Session struct{ *Conn }` and
`type Handler struct{ Session }`, `&h.n` is a field of `*h.Conn`. The value embed's own accessor already
answers the pointee's field, so the outer one forwards it, through any number of value embeds:

<!-- illustration: not converter output -->
```csharp
internal static ж<nint> Ꮡn(ref Handler instance) => global::go.main_package.Session.Ꮡn(ref instance.Session);
```

<!-- 2026-12-21, lane R (COORD 231603Z, C3's find on the train 39 tree): the plain form `ref instance.Session.n` ran the
     hop at each use, so `p := &h.n; h.Conn = &Conn{}; *p = 10` wrote the new Conn and `p == &old.n` was false. The first
     pointer on the path decides (GetPromotedStructMembers' crossesPointer); for a struct of another assembly, its
     accessor's metadata does (MetadataAccessorReturnsBox). -->
(Guarded by the `EmbeddedPointerFieldIdentity` behavioral test, which replaces the pointer after taking the address
through a pointer, a global, a local, a slice element, a map element, a deeper value embed, a defined type, a generic
embed and a second pointer, and by `CrossPackagePointerEmbedHop` across packages; the generator tests in
`PromotedFieldBelowValueEmbedTests` pin the accessors.)

A **cross-package** pointer embed takes the same form wherever the inner type DECLARES the accessor
in its metadata. Its declaration syntax is unavailable to the generator, and the member list comes
from metadata, which can surface public fields the inner declaration never had (the reflect bridge's
hand-added `abi.Type.sysType`/`arrayDims`, promoted into `runtime.rtype`); so the generator names the
inner `Ꮡ<member>` only where the inner type has a public static one, and a field without one keeps the
plain `ref` form (naming a missing accessor would be CS0117):

<!-- illustration: not converter output -->
```csharp
// type Outer struct{ *hoplib.EI }: the hop is taken once
public static ж<global::go.CrossPackagePointerEmbedHop.hoplib_package.Emb> ᏑIn(ref Outer instance) =>
    instance.EI.of(global::go.CrossPackagePointerEmbedHop.hoplib_package.EI.ᏑIn);
```

The plain form is not only a different identity. `of()` runs a `ref` accessor at each use of the
field reference, so `ref instance.EI.Value.In` follows a later replacement of the embedded pointer:
`p := &o.In.S; o.EI = &lib.EI{}; p.Inc()` incremented the NEW pointee's field, where Go increments the
one the address was taken through, and so did a method value `f := o.In.S.Inc` and a deferred
`defer mo["a"].In.S.Inc()`. <!-- 2026-12-02, P3 081238Z FOUND 1 (probe pj), COORD 085837Z: Go `1 0`,
the plain form `0 1`, in all three; the deferred form was a compile error at master and the A1/K5 fold
tip b7847f0bea routed it through the accessor. Std census over go1.26.11: three types embed a pointer
to another package's struct with exported fields, runtime.rtype and internal/reflectlite.rtype
(*abi.Type, 11 each) and text/template.Template (*parse.Tree, 4). -->
(Guarded by the `CrossPackagePointerEmbedHop` behavioral output test, an address, a method value and a
deferred call each taken before the embedded pointer is replaced; and by `PromotedMetadataEmbedTests`'
`CrossPackagePointerEmbedTakesItsHopOnceWhereTheInnerTypeDeclaresTheAccessor`, which pins the
re-rooted accessor and the plain form for a metadata field with no accessor.) A white-box `-tests`
conversion still takes the plain `ref` accessor for this shape, so there it reads `0 1` where Go reads
`1 0`. <!-- 2026-12-02, the account A review of c7c20458cb, NIT 2, relayed by COORD 140508Z; recorded
as the review measured it, not re-measured in this seat. -->

Two identity fixes in `golib` sit underneath it, both in `ж<T>`. A field reference's SOURCE is
compared by **pointer identity**, not object reference, because an `of()` chain mints a fresh
intermediate box on every access: `Ꮡo.of(Outer.Ꮡin).of(Inner.Ꮡv)` allocates a new `ж<Inner>` each time
it is evaluated, so `&o.in.v == &o.in.v` was **false at depth two** while correctly true at depth one.
`Equals`, `GetHashCode` and `PointerOrderToken` resolve the source through the chain, the way
`ReferentObject` already did for lifetime questions.

Both defects surfaced as one symptom, and it is worth recording because nothing about that symptom
points at pointer identity: `internal/poll`'s `FD.Close` hung forever on a file whose `Read` was still
in flight. `Close` parks on `runtime_Semacquire(&fd.csema)` until the reader's `readUnlock` →
`destroy` → `runtime_Semrelease(&fd.csema)` wakes it, and those semaphores are keyed by pointer
identity. The two spellings of `&fd.csema` — `os.close`'s, reached through `ж<file>`, and `os.read`'s,
reached through `ж<File>` — landed in **different buckets**, so the release never reached the acquire.
Everything else on the path was already faithful: `syscall.CancelIoEx` really did abort the blocking
`ReadFile`, and the read really did return Go's `file already closed`. Guarded by
`PipeCloseUnblocksRead` (a goroutine blocked on a pipe read, a closer, output-compared against
`go run`) and `EmbeddedPointerFieldIdentity` (depth-2 chain equality, `map[*T]V` keying, and both
spellings of a field promoted through an embedded pointer).

## A field promoted through an embedded DEFINED type is the defined type's own

A defined type over a struct has that struct's fields, so a struct embedding it promotes them, exactly
as if it embedded the struct:

```go
type Pair struct{ A, B int }
type Swapped Pair

type holder struct {
    Swapped
    Name string
}

h.A += 30
```

The converter emits the selection unchanged (`h.A += 30;`, and `Ꮡh.of(holder.ᏑA)` for `&h.A`). The
accessor comes from go2cs-gen's promoted-field walk, which reads an embed's DECLARED members. A defined
type declares none: it is `partial struct Swapped /*Pair*/;`, and its `A` and `B` are ref properties the
wrapper template generates (`ref nint A => ref m_value.A`). The walk therefore follows the definition
and collects `Pair`'s members in `Swapped`'s place, at the same depth, since in Go they are `Swapped`'s
own fields. The accessor it emits, `ref Swapped.A`, binds the wrapper's forwarder. A chain of
definitions (`type Again Swapped`) and a generic one (`type GBox[T any] Box[T]`, with the definition's
arguments rewritten as an embedded member's type is) follow the same way.

Counting the definition's members at the defined type's depth is also what keeps Go's ambiguity rule:
a struct embedding both `Pair` and `Swapped` has `A` twice at one depth and promotes it from neither.
Before the walk followed definitions it saw `Swapped` as memberless, so that struct promoted `Pair.A`
as unique (reflect's `S5`, which embeds `S6` and `type S7 S6`).

A defined type from ANOTHER package needed no change: the walk enumerates a metadata type's public ref
properties, which are the same forwarders. Guarded by `DefinedTypeEmbedFields` (value and pointer
embeds, a chain, generic definitions, a second level, the address of a promoted field, the ambiguity,
and the cross-package embeds as the control).

## A defined type over an EMBEDDING struct has the struct's promoted fields

The reverse direction: the DEFINED type is the outer one, and its underlying struct embeds.

```go
type T struct{ n int }
type U struct{ hits int }
type S struct {
    T
    *U
    own int
}
type D S

d.n++
d.hits += 10
pn, ph := &d.n, &d.hits
```

In Go `D` has all of `S`'s fields, the promoted ones included. The converter emits the selections
unchanged: `d.n++;`, `(Ꮡd.of(D.Ꮡn), Ꮡd.of(D.Ꮡhits))`, and `Ꮡd.of(D.ᏑT).set(3)` for a pointer method
promoted through the value embed `T`. Every name they bind is a member go2cs-gen puts on the wrapper.

- **The wrapper forwards the underlying's PROMOTED surface, not only its declared members.** A
  same-package wrapper used to read only `S`'s declaration, which names `T`, `U` and `own` and none of
  the promoted fields, because those are generated. So `d.n` and `d.hits` were CS1061, and `D.ᏑT` was
  CS0117.
- **The surface comes from `S`'s own template.** It records each promoted accessor and field-box
  reference as it emits it, and the wrapper forwards exactly that list through `m_value`:
  `ref nint n => ref m_value.n`, and `Ꮡn(ref D instance) => ref S.Ꮡn(ref instance.m_value)`. Go's
  depth, ambiguity and shadowing rules are therefore decided once.
- **A reference keeps the underlying's shape.** Through a pointer embed it is the box rooted in the
  pointed-to allocation (`ж<nint> Ꮡhits(ref D instance) => S.Ꮡhits(ref instance.m_value)`), for the
  reason in the section above.
- **The embeds themselves gain field-box references** (`ᏑT`, `ᏑU`), since Go can take their address.
- **A wrapper over a FOREIGN struct** already had the promoted accessors, which metadata carries. It
  now also forwards the field-box references, the `Ꮡ` statics, read from the underlying's metadata
  with their declared signatures.
- **A Go method the wrapper declares with a promoted field's name shadows the field** (depth 0
  against 1), so no accessor is forwarded for that name. Otherwise the wrapper would carry a member
  Go says the type does not have. The same holds for a struct that declares the method itself, and for
  a type that embeds either of them. The method is not a method of a type defined over them, whose
  field it is again (`type md MD`, `MD` with a method `Kind`: `md.Kind` is the field). So the `Ꮡ`
  static of the hidden field stays, and the next type's accessor goes through it:
  `ref @string Kind => ref MD.ᏑKind(ref m_value)`.
- **Another package's unexported field takes no part.** Its name is that package's own, so it neither
  hides a deeper field of the name nor ties one: in `struct{ mid; lib.Base }`, with an `id` below `mid`
  and another in `lib.Base`, `v.id` is `mid`'s.
- **A pointer's property names the embeds that can be named.** For `p` a `*T`, `T` over `lib.Top struct{ mid }`, `p.ID` is
  `p.Value.Top.ID`: `mid` is internal to `lib`'s assembly, and `Top` has the field as its own promoted member.
- **A field named like the defined type itself is forwarded under the converter's marked name.** For
  `type Tag S` where `S` embeds `T3 struct{ Tag int }`, Go reads `t.Tag`, but C# forbids a member
  named like its type (CS0542). The converter spells the read `t.ΔTag` and the address `Tag.ᏑΔTag`,
  and the wrapper declares exactly those: `ref nint ΔTag => ref m_value.Tag`. The marker doubles
  (`ΔΔunion`, `ΔΔfile`) when the type is itself renamed or a C# keyword, matching
  `typeCollidingFieldName`. The rule holds for a direct field too, and reflection's field-box table
  keys the field on its Go name. A Go method of that name still shadows the field.

Guarded by `DefinedTypeOverEmbed`, which covers both kinds of embed through a value receiver, a
pointer receiver, an addressable local and a pointer, the addresses of the promoted fields, and the
same arms over a struct in another package. GenTests `DefinedTypeOverEmbedTests` adds the shadowing
method and a generic wrapper. `ForeignDefinedEmbedNames` guards the hidden field and the unexported one,
in one package and across packages, through values, pointers and method values. `DefinedTypeOwnNamePromotedField` guards the own-name forward: same
package, a renamed type, a keyword type, another package's struct, a direct field, and a method named
like the type.

## A defined type over a struct takes the methods the struct PROMOTES

Go gives `type D S` none of `S`'s own methods but every method `S` promotes, since the embedded fields
belong to the struct type both share. The converter writes each one as a Go method set entry on `D`,
calling the method through the embed path Go's promotion walks:

<!-- source: src/tests/Behavioral/DefinedTypeEntryAliasedImport/types.cs.target:17-18 -->
```csharp
// Go method set entry for 'List.GetKind()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string GetKind(this List recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).TypeMeta.GetKind();
```

- **A generic defined type's entries are generic methods over its own type parameters.** With
  `type gdefined[T comparable] gbase[T]`, where `gbase` embeds `counter`:

  <!-- source: src/tests/Behavioral/ForeignGenericInstantiations/defined.cs.target:31-32 -->
  ```csharp
  // Go method set entry for 'gdefined.Add()', which gbase promotes from an embedded field; gdefined is defined over it.
  [global::go.GoPromoted(Depth = 1)] internal static nint Add<T>(this ref gdefined<T> recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<gdefined<T>, gbase<T>>(ref recvᴛ).counter.Add(n);
  ```

  The type parameters and their clauses are the ones the type itself is declared with. Without the entries a call
  still went through the embed, but a method value named nothing (CS1061), and the adapter of an interface the type
  satisfies bound no method (CS1929).
  Guarded by `ForeignGenericInstantiations` (defined.go): value, pointer and pointer-embed methods, a third package's
  methods, a chain of defined types, a constraint with a method, a type of another package, and method values,
  method expressions, defers and run-time assertions through them.

- **A type declared in a function body takes the entries too.** `type local base` in a function has only promoted methods,
  since Go lets none be declared on it. The type is lifted ahead of the function, and its entries stand beside it:
  <!-- source: src/tests/Behavioral/LocalDefinedPromotedMethods/main.cs.target:45-51 -->
  ```csharp
  internal partial struct values_local /*@base*/;

  // Go method set entry for 'local.Get()', which base promotes from an embedded field; local is defined over it.
  [global::go.GoPromoted(Depth = 1)] internal static nint Get(this values_local recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<values_local, @base>(ref recvᴛ).inner.Get();

  // Go method set entry for 'local.Set()', which base promotes from an embedded field; local is defined over it.
  [global::go.GoPromoted(Depth = 1)] internal static void Set(this ref values_local recvᴛ, nint v) => global::System.Runtime.CompilerServices.Unsafe.As<values_local, @base>(ref recvᴛ).inner.Set(v);
  ```
  A method value, a method expression, an interface over the type and a run-time assertion on its values all bind them. In
  a generic function they are generic over the function's parameters that the lifted type binds, and in a library they
  stand in the type's holder, as a package-level type's do. Guarded by `LocalDefinedPromotedMethods`, with a library
  package, output-compared against `go run`, and by `TestDefinedTypeMethodValueEntries`.

- **The entry brings the method's package namespace into scope.** `GetKind` is an extension method
  of the package that declares it, and a file can reach that package only through an aliased import
  (`using metav1 = …;`) that calls none of its methods. k8s.io/api core/v1's `type List metav1.List`
  is that file. Each entry therefore adds the `using` a cross-package method call adds
  (`using DefinedTypeEntryAliasedImport;` above), and the file's pre-pass knows the set before the
  body is visited. Before this, all of core/v1's 14 entries were CS1929.

- **The entry says how deep Go reaches the method.** It is an extension method on `D` like one `D`
  declares, so go2cs-gen read it as one, at `D`'s own depth wherever `D` is embedded. Go selects the
  shallowest method of a name, and the entry's is `Depth` embeds below `D` (`[GoPromoted(Depth = 1)]`
  above: `TypeMeta` is one embed down). Read one level too shallow, a struct that embeds `D` beside a
  type declaring the method called the entry where Go calls the other (`struct{ lib.Direct; D }`,
  silent), or tied with a method one level down and promoted neither (`struct{ Y; D }`, CS1929).
  go2cs-gen now ranks the entry at its depth, in the struct's forwarders and in the walk past another
  package's struct. The mark is golib's `GoPromoted`, the one its own forwarders carry, so a nil
  pointer reaching the entry faults as Go's promoted-method wrapper does.
- **A method another package's embed declares outranks a deeper one of this package.** go2cs-gen
  ranked this package's methods among themselves and minted another package's only when its name
  occurred once in the struct's tree, so in `struct{ glib.Box; mid }`, where `glib.Box` declares
  `Name` and `mid` reaches one a level further down, the adapters called `mid`'s. A method a direct
  embed of another package declares sits at depth 1 exactly, and it is now the one selected wherever
  nothing else of that name is as shallow.
- **Every promoted forwarder says how deep, and another package ranks it there.** A forwarder's mark
  carries the depth Go reaches its method below the struct (`[GoPromoted(Depth = 1)]` on `outer`'s
  `Val` above). A struct of another package that embeds `lib.Wrap`, which promotes `Decode` from
  `lib.Direct`, read Wrap's forwarder as a method Wrap declares, one level down; it now ranks it two
  levels down. So `struct{ lib.Wrap; M2 }`, whose `M2` reaches `X.Decode` three levels down, calls
  Wrap's as Go does, where it called X's. Where another package's embed ties with anything else at
  the shallowest depth (`struct{ lib.Wrap; M }`, `struct{ lib.Direct; X }`), or a field of the name is
  as shallow (`struct{ X; Decode int }`), Go promotes the name from no embed, and go2cs-gen writes no
  forwarder: the struct is no longer an interface Go says it is not.
- **The forwarder of an embedded interface's method says it too.** Where a struct takes only some of an embedded
  interface's methods (`type wrap struct{ Plain }` with a `Take` of its own, `type middle struct{ wrap }`), the converter
  writes a forwarder for each of the others on the struct, `Decode` on `middle`. It carried no mark, so go2cs-gen read it
  as one `middle` declares: `struct{ middle; V }`, with a `Decode` on `V`, promoted neither and did not build (CS1929),
  and one whose `Decode` ties with the interface's, two levels down, called the interface's where Go has none. The
  converter now writes the depth, `[GoPromoted(Depth = 2)]` there.
- **Another package's struct is ranked wherever it is embedded.** Only the struct's DIRECT embeds of another
  package were ranked, and one below a struct of this package was not. `struct{ lib.Far; WNear }`, with
  `WNear struct{ lib.Near }`, called Far's `Decode`, five levels down, where Go calls Near's, four down;
  `struct{ LX; WDirect }` called this package's `X.Decode`, three down, where Go calls the one lib.Direct
  declares, two down. Neither gave an error. go2cs-gen now walks every embed of this package's structs,
  value or pointer, and ranks each of another package's structs, and each embedded interface, at the depth
  Go reaches it. Two more methods were left out of the ranking, so that a deeper one took their name: one
  whose body takes the address of its receiver's field, which is forwarded by a box form alone (that form
  now carries the mark), and one that the other package itself promotes from a third package. A generic
  struct of this package has no cross-package forwarder, so a forwarder reaches past it
  (`target.GNear.Near.Decode()`). A method behind an interface that another package embeds in an unexported
  field has no mark. A conversion to the interface is still refused (GO2CS0003) where its depth could decide,
  and no other package's method is promoted over it.
- **A tie inside another package's struct hides the name.** `type Tie struct{ A; b }` in lib, with `Decode` on
  both, has no `Decode`, and neither has `struct{ lib.Tie; W }`, where W promotes one from as deep as the tie
  or deeper. The build of the second package cannot see b's method, since b is unexported, so go2cs-gen writes
  the tie on the struct (`[GoAmbiguousPromotion("Decode", 1)]`: the name, and how many embeds down it ties),
  and ranks it where another package embeds the struct. Two embedded interfaces tie the same way.
  An embedded interface ranks against an embedded struct too: `struct{ C; Decoder }`, with a `Decode` on `C`, has no
  `Decode`, and in `struct{ Mid; Decoder }`, with `C` inside `Mid`, the interface's is the one, for `reflect` as for a
  call. The struct's forwarder is left out, and a comment in the generated file says why.
  A type defined over a struct with a tie (`type Over Two`) is a wrapper around it, so there the converter writes the same mark,
  on the type's line in `package_info.cs`.
- **The pointer to another package's struct takes the embed that struct ranked.** `type T struct{ lib2.Inner;
  lib2.U }` in lib promotes U's `Decode`, one level down, over the one Inner has two down. A third package's
  adapter for `*lib.T` took the first value embed that has the method. It now takes an embed only where the
  method lies as deep through it as T's own forwarder says, and otherwise calls that forwarder.
- **A field at any depth ranks against a method.** A field hid a promoted method only at the struct's
  own level or one below. `struct{ U; in2 }`, where `U` reaches `T.Elem()` two levels down and `in2` a
  field `Elem` two levels down, promoted `T.Elem` where Go promotes neither, and reflect listed it.
  go2cs-gen now walks every field below each embed, of this package or another, at the depth Go
  reaches it. That includes an exported field behind another package's UNEXPORTED embed: in
  `struct{ lib.Hold; m1 }`, where `Hold` embeds lib's `hidden` and `hidden` holds `Elem int`, the field
  ties `m1`'s `Elem()` two levels down, so neither is promoted, though C# here cannot reach `hidden`.
  An unexported field of another package is that package's own name and hides nothing here. A struct
  built without member records can show a field only as an accessor, with no embed marked below it;
  where that field's unknown depth could decide the method, the struct is refused (GO2CS0003) rather
  than guessed.
- **An adapter goes through the embed Go selects.** An adapter of a struct with a POINTER embed
  forwarded every member the embed's type held through that pointer, at whatever depth it held it.
  `struct{ Y; *D }`, where `Y` declares `Decode` and `D`'s entry reaches one two levels down, called
  the entry's through `lib.Decoder`, silent. go2cs-gen now walks the struct's embeds by depth as Go
  does, and a member Go selects through another embed is left to the arm that serves that embed.

Guarded by `DefinedTypeEntryAliasedImport`: value and pointer methods through value embeds in the
aliased package, a pointer embed from a third package, interface satisfaction, and the run-time
method set read through reflect. `PromotedThroughExportedForeignEmbed` guards the depth: entries over
generic instantiations and their non-generic twins beside a foreign declaring embed (the Dir arms),
beside a local declaring embed (the Y arms), their method expressions, and `outer`, a foreign
declaring embed beside a deeper local one. GenTests `ForeignHiddenDepthRankTests` ranks an entry
against a foreign struct's hidden depth. `PromotedShallowestSelection` guards the selection through
pointer embeds, through another package's promoting embed, and the ties and fields, at any depth,
that promote nothing, each as a call, a conversion to the interface, a type assertion and reflect's
method list. `PromotedForeignDepth` guards the ranking of another package's structs below this package's:
value, pointer and box methods, generic and defined embeds, a method promoted across two packages, and
the names a tie of another package hides, and the pointer to a struct over a third package's embeds.
`PromotedForwarderDepth` guards the forwarders of embedded interfaces, one to four levels down: a rival above, as deep and
below, through value and pointer embeds, a defined and a generic struct, and another package's.

---

[← Struct Types](struct-types.md) · [Index](README.md) · [Interfaces →](interfaces.md)
<!-- {% endraw %} -->
