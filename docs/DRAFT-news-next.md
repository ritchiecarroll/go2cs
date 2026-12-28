# DRAFT — the go.* release notes after 1.26.12.1

<!-- DRAFT for owner and COORD review, emptied 2026-12-22 when its bullets moved into docs/news/release-1-26-12-1.md.
     Nothing here is published. The next release's version number and date are set at release. Every bullet opens with
     a status mark: LANDED <sha> is on master; T<n> <branch> is a seat of train n and lands with the train. At release,
     drop the marks, move each bullet to the release's page under docs/news/, and give docs/NEWS.md a short lead and
     its highlights (GoCorpusMigration.md, the release ritual, item 1). Each bullet names its source in an HTML comment
     beside it, and says what was wrong, since which release, and what is right now. -->

- SEAT claude/c2-i97-library-default-is-the-host — **On Linux and macOS, a C# project of your own can reference a locally converted
  module with no platform named.** The build stopped with NETSDK1004, or built each standard-library project twice, unless
  you passed `-p:GoTargetOS` and `-p:GoTargetArch`. The local standard library now builds for the machine it is built on
  where nothing is named. If you build `src/core` of a go2cs clone on Linux or macOS and want its Windows flavor, which a
  plain build gave you until now, pass `-p:GoTargetOS=windows`. Convert your modules again with this release to have the
  new behavior. The `go.*` packages from nuget.org are not affected.
  <!-- Issue 140 (COORD 20261227T072503Z). src/core/GoHostTarget.props; moduleConverter.go recurseTargetPlatformLines. -->
- HOP coord/hop-1.26.12 — **The standard library moves to Go 1.26.12**, Go's December 2026 security release. The
  converted `mime`, `mime/multipart`, `net/http`, `net/http/httputil`, `crypto/tls`, `net`, `time` and `internal/poll`
  carry Go's fixes, and media-type parsing now lives in a new package, `internal/mediatype`, as it does in Go.
  <!-- Upstream delta go1.26.11..go1.26.12 (the hop's prediction, H3's population commit); H5's emission commit. -->
- HOP coord/hop-1.26.12 — **`crypto/tls` prefers P-384 among the classical key exchanges.** As in Go 1.26.12, a
  default `Config` now orders the classical curves P-384, P-521, X25519, P-256 (after the post-quantum hybrids);
  `GODEBUG=tlsdemote256ecc=0` restores X25519 and P-256 first.
  <!-- src/crypto/tls/defaults.go, go1.26.11 -> go1.26.12, defaultCurvePreferences and the tlsdemote256ecc setting;
       COORD's ruling on the hop fork's milestone: a user-visible behaviour change owes one line here. -->
- HOP coord/hop-1.26.12 — **`go2cs -cgo` follows Go 1.26.12's checks on `#cgo` linker flags.** `CGO_LDFLAGS_ALLOW` now
  also admits a linker input, search directory or `-Wl,--just-symbols` file it matches, and embedded LLVM bitcode
  sections in an object file are no longer refused, as in `go build`.
  <!-- src/go2cs/cgoFlagSecurity.go, the port of src/cmd/go/internal/work/security.go at go1.26.12 (b36498573c). -->
- SEAT claude/p2-generic-struct-foreign-methods — **Fixed: some structs did not have the methods of another package's
  type that they embed.** First, generic structs. With `type cache[K comparable, V any] struct { sync.RWMutex; … }`,
  `any(&c).(sync.Locker)` was false. A generic struct that embeds `time.Time` printed its fields and marshaled to JSON as
  an object, where Go uses the time's `String` and `MarshalJSON`. Second, structs two or more embeds above a type
  with pointer receivers: with `type layered struct { cache }` over `type cache struct { sync.RWMutex }`,
  `any(&l).(sync.Locker)` was false. In both cases the program ran with no message; calls written in the code
  (`c.Lock()`) were right. Third, a method name that occurs at two depths: the struct now has the shallower one, as in
  Go, where one of them comes from another package. Assigning such a struct to a `sync.Locker` variable could stop the
  build (CS0411, CS1929), and `struct { time.Time; in }` over `type in struct { time.Time }` did (CS0111).
  build (CS0411, CS1929), and so could two instantiations of another package's generic struct in one package.
  <!-- src/gen/go2cs-gen/Templates/StructType/StructTypeTemplate.cs EmitCrossPackage; behavioral test
       EmbeddedGenericPromotion (generic_struct.go, repeated_embed.go) and XpkgPromotedMethodSet (levels.go); GenTests
       CrossPackagePromotedForwarderTests. COORD 20261222T052906Z. -->
- SEAT claude/i9-pin-registry-scan — **Taking the address of one slice element many times no longer slows down as it
  goes.** Each `&b[0]` converted to `unsafe.Pointer` was checked against every earlier one at that address, so the
  k-th cost k, and gorilla/websocket's mask loop, which does this once per 8-byte word, slowed down as a message grew.
  Each one now costs the same, and the mask loop is much faster. Several threads doing this at one address at once
  could also lose track of an earlier pointer; they no longer can.
  <!-- golib ManagedPointerTokens KeepIn, Registrants.Compact and StoreKeeping; GolibTests
       ManagedPointerTokenRunningCountTests (PinningOneAddressCostsTheSameHoweverManyBoxesItHas,
       TwoBoxesTakingTurnsAtOneAddressKeepAShortList, CompactingTheListChangesNoReadersAnswer,
       APromotionKeepsTheOrderReadersAreOffered) and PinRegistryRaceTests. Measured by i9 on a probe of the mask
       loop's shape, win-x64, 4 of 24 CPUs, 2026-12-20: a 256 KiB message took 1.36-1.40 s before and 13.2-15.6 ms
       after, about 0.4 us per pin (57651 ns per pin with 20000 boxes pinned before). The root is G's profile of
       client-go's TestWebSocketClient_MultipleWriteChannels, whose package ran 235 s before and 46 s after on G's
       box. The race: 8 threads x 200 pins of one address lost 4219-4791 of 80000 live boxes at e1e1c70955 and
       26582-29844 at 0806a9835e, 0 with the fix; A found it not observable from Go programs. -->
- SEAT claude/p2-delegate-names — **Fixed: a Go type named `Action`, `Exception` or `Func` broke the C# beside it.** The
  converted code writes those .NET names itself, for a func type and for a function that defers, and C# found the Go
  type instead. In a package with such a type the .NET one is now written in full (`System.Action`); every other package
  is unchanged.
  <!-- src/go2cs/hiddenSystemNames.go; behavioral test SystemTypeNameShadows; go2cs-gen's `ICloneable` is rooted too. -->
- SEAT claude/p2-delegate-names — **Fixed: a method named `Invoke` on a func type was never called.** With
  `type Handler func(string)` and a method `Invoke`, `h.Invoke("a")` ran the func `h` itself, with no error. The methods
  `Clone`, `Method`, `Target` and any other named like a member of every C# delegate had the same problem or did not
  compile. They now run as in Go.
  <!-- src/go2cs/identifierNaming.go getMethodName; go2cs-gen Common.IsDelegateMemberName; behavioral test DelegateNames;
       GenTests SystemDelegateMemberNamesTests and DelegateMethodForwardTests. -->
- SEAT claude/p2-delegate-names-followups — **Fixed: two more names met C#'s.** An import given the name of a .NET type
  (`import Exception "errors"`) hid it as a Go type did, and the project did not build. And `runtime.Caller`,
  `runtime.FuncForPC` and a traceback printed go2cs's rename mark (`main.Handler.ΔInvoke`, `main.str.ΔToString`) where
  Go prints `main.Handler.Invoke`.
  <!-- src/go2cs/hiddenSystemNames.go; src/core/runtime/managed_impl.cs goFunctionName and goTypeName, golib GoSyntheticPC.GoNameOf; behavioral test DelegateNames (alias/, names.go). COORD
       20261222T032806Z, from i9's read of the delegate names seat. -->
- SEAT claude/p2-delegate-names-followups — **Fixed: a generic struct that embeds a generic func type did not build
  as a generic interface.** `struct{ Pipe[T] }`, with `type Pipe[T any] func(T) T`, converted to `runner[int]` stopped
  the C# build with CS1929. So did embedding a generic struct whose method names the type parameter its own way
  (`func (c cell[E]) Once(v E) E` on `type cell[T any]`).
  <!-- src/gen/go2cs-gen/ImplementGenerator.cs PromotesGoMethod, StructDeclarationSyntaxExtensions.cs
       ReceiverParameterNames; behavioral test EmbeddedFuncTypePromotion (generic.go);
       GenTests GenericPointerInterfaceReopenValidationTests. COORD 20261222T030904Z. -->
- SEAT claude/h-deterministic-prune — **Fixed: converting the same package twice could produce different interface
  records.** A value type that implements a chain of embedded interfaces (`WithTicker` embeds `Clock`, which embeds
  `PassiveClock`) sometimes kept a redundant `GoImplement` record for the innermost interface, depending on map order.
  The record set is now a function of the source alone.
  <!-- src/go2cs/packageInfoWriter.go, the interface-inheritance prune now intersects against the implementation sets as
       they stood before it. Rooted from P3's read of ADAPTER-NAME-ROOTS (3/30 and 5/30 fresh conversions); pinned by
       TestInterfaceInheritancePruneIsDeterministic, red at d9b1b9f4d5 in 3 of 3 readings (7, 3, 8 of 40). -->
- SEAT claude/g-o2-restack — **Fixed: `reflect` reported a map's array key or element without its length.**
  `Value.Type()` on a value read out of a map (`MapIndex`, `MapKeys`, `MapRange`) whose key or element is an array
  reported the array's length as missing: a `map[string][2]int` entry read `[]int` where Go reads `[2]int`.
  <!-- src/core/reflect/value_impl.cs, mapEntryDims: MapIndex and the MapIter binding now type an entry with the map
       descriptor's keyDims and arrayDims. Found by the O2 fold's StructLoadCycleFieldTwins row (hosted Output red at
       79f7e875bf, one line); pinned there by a non-twin control, mapdims(). COORD's wording, 2026-12-10. -->
- SEAT claude/g-cycle-generic-inst — **Fixed: a package using one generic struct at several types was refused with
  `GO2CS2021`.** A struct holding `Expected[Options]`, where `Options` holds `Expected[[]string]` and
  `Expected[bool]`, was taken for a struct that reaches itself, though no type does. Such a package converts again;
  a true cycle through a generic type of the package's own is still refused.
  <!-- src/go2cs/structLoadCycleRefusal.go, namedKey: the load simulation keys an instantiation by its type arguments,
       as .NET's loader does. Found by i9 on typescript-go's internal/packagejson (TypeScript conversion at master
       88a8e5dd5c); pinned by the UnrelatedInstantiationsLoad row and TestStructLoadCycleRefused. -->
- T33 claude/i9-t33-restack — **`reflect.Value.Convert` between pointer types follows Go's rule.** Converting a
  pointer to a pointer type Go refuses, such as `*int` to `*float64`, now panics with Go's `cannot be converted`, a nil
  pointer included, where it answered a pointer aliasing the same storage. `CanConvert` and `ConvertibleTo` already
  answered no; `Convert` now agrees with them, so `CanConvert` true again means `Convert` does not panic.
  <!-- T33 is the status mark for a bullet that lands with train 33 (this draft's LANDED/HOP marks have no train mark
       yet). I9-VALUECONVERT-PTR-OVERREACH, c89cb8d786 (VALUECONVERT 73c310a9ad);
       GolibTests ValueConvertPointerRuleTests. Merged into the restack at 9d55b08f16. -->
- T33 claude/i9-t33-restack — **`reflect.NewAt`, a pointer cast through `unsafe.Pointer`, and a named pointer type in
  an interface's header read memory as Go does.** `reflect.NewAt(T2, p)` over a variable of another type reads that
  variable as `T2` (a `float64` as `uint64`, a struct as a struct of the same fields), where it read a zero value and
  lost its writes; over a pointer to a struct's first field it reads the struct that field starts, and
  `(*Vec)(unsafe.Pointer(&p.A))` now aliases `p` instead of panicking. A pair with no one representation still panics,
  naming both types. A value of a named pointer type, `type P *T`, written to or read from an interface's two-word
  header by `unsafe` code is a pointer, as in Go: its data word is the address it holds, and its nil is nil.
  <!-- I9-NEWAT-CROSS 66a1b3caef (NewAtCrossPointee); NEWAT-FIRSTFIELD 14ed7825df (NewAtFirstField, f9f8f072eb);
       I9-CAST-OUTWARD-CONTAINER a465e253b9 (CAST-OUTWARD 053d6bc06f, CastOutwardContainerTests); P5 NAMEDPTR
       b00ff952a9 (InterfaceHeaderNamedPointer, 13 rows equal to Go 1.26.11; trial seat fa8654a509). The remaining
       divergences are disclosed in docs/KnownIssues.md. Restack tip fe8676ff09. -->
- T33 — **A constraint with a method and a type term compiles however its type parameter is bound.** Generic code
  constrained by an interface such as `interface{ ~int; String() string }` compiled only where the type was passed
  as an argument of the type parameter itself; now it also compiles where the type parameter is bound through a
  slice, array, map, pointer, channel or function, a struct field, an explicit type argument or a generic type, and
  where the constraint, or the type, is declared in another package.
  <!-- P1 seat TERMMETHOD-INDIRECT-BINDING (COORD 20261210T025129Z, ruled T33 20261210T084107Z), branch
       claude/p1-termmethod-indirect; row TermMethodIndirectBinding; docs/KnownIssues.md, the dated amendment under
       "A constraint with a method and a type term does not compile". -->
- T33 — **A deferred pointer method that returns values compiles.** `defer out.Write(b)` with `out *bytes.Buffer`, and
  a deferred call, with its arguments, of a pointer-receiver method with results on a pointer or an addressable
  value, failed the C# build (CS1503, CS1620, CS1615); it now binds the receiver at the defer statement and
  discards the results, as Go does.
  <!-- P1 seat KLOG-REFERENCES-CALL (COORD 20261210T153352Z, cut GO 20261210T161939Z), branch claude/p1-klog-defer;
       row DeferPointerMethodResults; atlas top-25 red in klog k8s_references.go:197. -->
- T33 claude/h-defined-over-embed — **A defined type over a struct that embeds another reads and addresses the promoted
  fields.** For `type D S`, where S embeds T, `d.n` and `&d.n` now compile as in Go, whether S is in the same package or
  another one. They used to fail with CS1061 or CS0117.
  <!-- go2cs-gen InheritedTypeTemplate + TypeGenerator, behavioral row DefinedTypeOverEmbed; COORD's ruling on P3's
       verdict of 2026-12-10: a user-visible fix that rides T33 owes one line here. -->
- T34 claude/h-doe-ownname-forward — **A field named like the defined type over its struct compiles.** For `type Tag S`,
  where S embeds a struct with a field `Tag`, `t.Tag` and `&t.Tag` now compile and run as in Go, in the same package or
  another. Before, the read failed with CS1061, and a type named like a C# keyword (`type file`) failed to build at all.
  The Known issue for this case is retired.
  <!-- go2cs-gen InheritedTypeTemplate.ForwardName + TypeGenerator.DeclaredGoMethodNames, behavioral row
       DefinedTypeOwnNamePromotedField; COORD's GEN-DOE-OWNNAME-FORWARD, 2026-12-10, T34 by default. -->
- T34 claude/p2-defined-alias-slice-array — **A defined type over an alias of a literal type is the type the literal
  declares.** For `type SA = []fs.FileMode; type DS SA`, `DS` now converts as `type DS []fs.FileMode` does, for a
  slice, array, map, chan, func, pointer, struct or interface, and for another package's slice, array, map, chan,
  pointer or interface alias. Before, most kinds failed to build (CS0234, CS0246, CS0426). Another package's func or
  struct alias is refused by name with the new error `GO2CS2023` (see Known issues).
  <!-- definedAliasTypeExpr.go + definedOverAliasTargetRefusal.go, behavioral row DefinedTypeOverLiteralAlias;
       COORD's DEFINED-ALIAS ruling 133807Z option 3; P3 NIT 3 of 205455Z. -->
- SEAT claude/p2-ugorji-walls — **Two shapes in gin's `github.com/ugorji/go/codec` compile.** A struct that embeds a
  struct and an interface, converted by value to an interface that needs methods from both, now calls each method on
  the embed that supplies it; it used to call them all on the struct embed (CS1929). And `for k, p := 0, path`, where
  `path` is a pointer parameter, now copies the pointer, as Go does; it used to fail with CS0029.
  <!-- go2cs-gen ImplementGenerator.InterfaceFieldRoutes + InterfaceImplTemplate, visitAssignStmt.go forInitTupleDecl;
       behavioral rows ValueAndInterfaceEmbedUnion and ForInitTupleCopiesPointerParam;
       COORD's GO of 034055Z (12-12). -->
- T35 claude/p5-slice-header-cure — **json-iterator's `Marshal` of a slice runs.** reflect2 reads a slice through
  `unsafe.Pointer` as its own slice header, at a struct field's offset or through an interface's data word; that read
  used to panic by name, and `Marshal` of a slice, or of a struct with a slice field, now runs as in Go.
  <!-- golib SliceHeaderBox, reached from unsafe.To's three entrances (SliceHeaderViews); GolibTests
       SliceHeaderViewTests and the AtlasNamedRefusals row's slice line, now served. COORD 20261212T164831Z, T35. -->
- T39 claude/p6-header-whole-store — **Fixed: a slice or string changed by storing its header through a pointer kept
  its old value, with no error.** `*(*sliceHeader)(ptr) = *(*sliceHeader)(val)`, and a store through a header pointer a
  function was passed or through `reflect.SliceHeader` or `reflect.StringHeader` (`h.Len = n`), now change the slice or
  string, as in Go. json-iterator's `Unmarshal` stores a `[]byte` field this way.
  A store through the address of a header field (`p := &h.Len; *p = n`) and a few rarer forms still do not
  ([Known issues](KnownIssues.md#some-stores-through-a-slice-or-string-header-are-lost)), and the conversion now warns where
  that address is taken (`GO2CS2029`).
  <!-- headerStore.go, golib HeaderStore.Copy and SliceHeaderBox's kept word, go2cs-gen IsHeaderShaped's number word;
       behavioral row HeaderStoreCommits. COORD 20261221T211023Z. -->
- T39 claude/p6-reflect2-as-published — **json-iterator runs on reflect2 as published.** `Unmarshal` into a slice ended
  the program at a stub, and `Marshal` of a struct with a `jsoniter.RawMessage` field panicked. Both now give Go's result,
  and so do reflect2's `New`, `MakeSlice` and `MakeMap`. Code of your own gains too: writing an interface's two words one
  at a time, `e.rtype = r; e.data = d`, now changes the interface, where the write was lost.
  `reflect.Copy(s[1:], s)` keeps every element, where it repeated the first, and `reflect.MakeMap` of a map whose values
  are arrays keeps the arrays' length in its type.
  <!-- reflect.GoLinknameUnsafeNewArray and GoLinknameTypedslicecopy; InterfaceHeaderBox.OnHeaderFieldStore and
       headerStore.go's field commits; the size-equal pun over references. Behavioral row ReflectSliceLinknamePull.
       COORD 20261221T231114Z. -->
- T39 claude/p6-header-read-back — **Fixed: a slice or string read out of a header the program built was empty, or not
  the program's data, with no error.** `h := reflect.StringHeader{Data: d, Len: n}` then
  `*(*string)(unsafe.Pointer(&h))`, and the same with `reflect.SliceHeader`, now answer what the header names. gin's
  `StringToBytes` and other programs convert between `string` and `[]byte` this way. A header of the program's own with an
  `unsafe.Pointer` or a string in it, which stopped with an error, works too, and so does `[3]uintptr{data, len, cap}`.
  So does a store to a header that is a field of a struct laid over another one,
  `(*outer)(unsafe.Pointer(&v)).h.Len = n`.
  <!-- golib HeaderValues (ж.HeaderValueBox.cs); behavioral row HeaderReadBack. COORD 20261222T061427Z.
       The field of a struct laid over another: headerStore.go; behavioral row HeaderStoreCommits. COORD 20261222T090154Z. -->
- T34 claude/p5-c45-interior-reach — **go-toml's `Unmarshal` runs, and json-iterator reads `int` and
  defined-integer fields.** `github.com/pelletier/go-toml/v2` steps between the nodes of its parse tree by pointer
  arithmetic, and json-iterator reads a field at a byte offset from an interface's data word; over a struct that
  holds a reference both used to panic by name, and both now run as in Go. reflect2's `UnsafeStructField.Set`
  reaches `reflect`'s own `typedmemmove` rather than a stub that ended the program.
  <!-- golib ж.ElementStorage, the interior pun and the interface words view; the linkname forward to
       reflect.GoLinknameTypedmemmove. Rows UnsafeInteriorReach, ReflectTypedmemmovePull and AtlasNamedRefusals.
       COORD's C45 seats of 2026-12-10 (owner yes on go-toml), T34. -->
- T33 claude/h-gen-atlas-klog-cbor — **A struct named like the struct it embeds satisfies an interface from another
  package.** For `type Buffer struct{ bytes.Buffer }` in one package, `var w io.Writer = &b` in another (k8s.io/klog's
  internal `buffer.Buffer`) now compiles and runs as in Go. Before, the adapter failed with CS1929. A promoted method with
  a pointer-box receiver (`String` through `fmt.Stringer`) still does not bind through a foreign value embed: F1b.
  <!-- go2cs-gen StructDeclarationSyntaxExtensions.GetForeignValueEmbeds, behavioral row ForeignSameNameValueEmbedIface;
       COORD's GEN-ATLAS-KLOG-CBOR, 2026-12-10, F1 of i9's atlas batch 6. -->
- T33 claude/h-gen-atlas-klog-cbor — **A struct type named `field` can be embedded.** For `type field struct{ name
  string }` embedded in another struct (fxamacker/cbor's `encodingField` and `decodingField`), the promoted
  `x.name` now compiles. Before, each promoted field failed with CS8145, because inside a C# 14 property accessor
  `field` is the contextual backing-field keyword.
  <!-- go2cs-gen StructTypeTemplate.AccessorHop, behavioral row EmbeddedStructNamedField; COORD's GEN-ATLAS-KLOG-CBOR,
       2026-12-10, F3 of i9's atlas batch 6. -->
- T33 claude/i9-func-sig-string — **`reflect` prints the lengths of a func type's array parameters and results.**
  `Type.String()` and `%T` of an unnamed func type printed each array parameter or result as `[]T`, so
  `func([2]int) [3]int` read `func([]int) []int`, though `In` and `Out` already answered the lengths. They now print
  Go's spelling, including a func-typed parameter's own signature and a type built by `reflect.FuncOf`. Five
  positions still carry no length, so `Len` refuses there and the spelling stays `[]T`: a method value's parameters
  and results, an array inside a slice, map or channel parameter or result, a variadic element, a map parameter's
  key, and a nil func value's parameters and results. KnownIssues now lists them beside the refusal.
  <!-- The mark: COORD's ruling of 2026-12-10 routed this to T33 if it is READY before assembly, else to T34; the mark
       follows the train it lands on. Source: row ReflectFuncTypeStringDims (red at master on 18 of 20 lines, matching
       go run once cured) and the cure in golib's goFuncTypeString with rtype.String's cargo. A position whose
       descriptor carries no length still prints []T; that spelling is queued item C beside the dims-less refusal in
       KnownIssues. Found by the i9 MAKEFUNC re-check's FuncOf probe. -->
- T34 — **A damaged escape-probe cache no longer removes stack-append buffers silently.** When a damaged entry in the
  probe cache makes `go build` replay no compiler output, go2cs builds the package again with `-a`, which repairs the
  entry, and prints a WARNING naming the cache; before, the conversion emitted no buffer for that package and said
  nothing.
  <!-- P4 seat PROBE-CACHE-SILENT-DROP (COORD 20261211T160413Z), branch claude/p4-probe-cache-silent-drop on master
       85f14bbaf4; red pin TestStackAppendHarvestRecoversADroppedReplay. Found by H's TESTS-CNR twin. -->
- SEAT claude/p1-reserved-shape-names — **`GO2CS2015` also refuses a type's generic and dynamic shape witness names.**
  Beside `TΔshape`, a Go name `TΔshapeOf` or `TΔshapeDyn` next to a type `T` of the same package is now refused by
  name, because go2cs generates the first and reserves the second. A program that declares either converted before
  and now stops with the error; the code and its severity are unchanged, only the set of names it covers widens.
  <!-- P1 seat RESERVED-NAME (COORD 20261212T115541Z, stage 1 of the shape-witness Dyn plan): markerGlyphRefusal.go,
       shapeWitnessReservedSuffixes; unit TestMarkerGlyphIdentifiersAreRefused. Tier: a widened refusal under an
       existing code (PublicSurface.md, Diagnostic codes). P3's NIT on the full read, 2026-12-12. -->
- SEAT claude/p1-shape-witness-dyn-cut — **Another package's generic over a method-set constraint now converts when
  instantiated with a pointer.** A package that instantiates another package's generic at a pointer, where that
  generic calls its type parameter's methods, stopped with `GO2CS2013` or `GO2CS2005`; client-go's typed clients and
  listers are the common case. It now converts: the call site names the declaring package's witness for that pointer,
  or a dynamic witness that finds each method at run time. Inside such a generic, a value of the type parameter
  converted to an interface now converts too, through its dynamic type. An exported generic of a library package may
  take one more C# type parameter than before, so a C# caller that spelled its instantiation by hand must add the
  witness. A generic that hands its type parameter on to another package's generic takes one more for each such
  package, so the value it builds has the C# type a direct instantiation names.
  <!-- P1 seat DYN-CUT (COORD 20261212T141442Z GO; ruling (b) 150054Z; EXTEND C1-C4 173441Z; SF1 option (a)
       220303Z), stages A and B plus the kept bodies: shapeWitness.go, interfaceConversion.go, golib
       GoShapeWitness.cs; rows WitnessDynCrossAssembly, WitnessDeclIntrinsic, WitnessKeptBody and WitnessCrossFamily; 11.8 census under (b): std
       internal/runtime/gc/internal/gen 4 declarations (binary break suppressed, internal package), client-go 19. -->


- SEAT claude/h-adapter-name-roots — **Fixed: a struct that embeds an interface and declares a field named like one
  of its methods now builds** (go.opentelemetry.io's auto span): go2cs-gen implements that method explicitly.
  <!-- Lane H, ADAPTER-NAME-ROOTS (COORD's GO of 2026-12-12; reconciled onto VACG's value-pair mechanism at T35,
       COORD 2026-12-13). Rows PromotedImplFieldShadow (the shadow fix) and ValueAdapterIfaceNameCollision +
       ValueAdapterIfaceNameCollisionLib (VACG's value-adapter naming over an aliased foreign module and a
       keyword-named package), output-compared vs Go. -->
- SEAT claude/h-root-package-class-path — **Fixed: a package at the root of a `go mod init` module, named unlike
  the module, could not be converted to an interface.** With `module myapp` and a root `package clock`, converting a
  `clock` value or pointer to an interface in another package of the module built with CS0246; it now builds.
  <!-- Lane H, ROOT-NAME RECORD (COORD's GO of 2026-12-12). Row RootPackageName, output-compared vs Go. -->

**Upgrading from an earlier release.**

- SEAT claude/i9-syncmap-go-equality — In C# that creates a slice with a capacity, `new slice<int>(5, 3)`, a capacity
  below the length now panics, zero and negative ones included, as Go's `make` does. Leave the capacity out to mean
  "the same as the length". Code compiled against an earlier release that passes exactly `-1` changes only when it is
  recompiled.
  <!-- golib slice.cs: a written capacity binds to a constructor of its own, hidden and tier 2 (COORD ruling,
       2026-12-22). Older binaries call the three-parameter constructor, which refuses every capacity below the length
       but -1, its default's value. -->

**Known issues.**

- T33 claude/i9-atlas-named-refusals-ki — **`TypeByName` of `github.com/modern-go/reflect2` finds no type**
  ([Known issues](KnownIssues.md#go-toml-json-iterator-and-reflect2-stop-with-a-named-refusal)).
  `github.com/json-iterator/go` runs on reflect2 as published.
  <!-- 2026-12-21, P6 (claude/p6-dot5-docs-accuracy): reworded from "stops with a named refusal on pointer fields and
       slices, and a map ends the program", which trains 34 to 39 cured. 54 cases on the T39 union; the entry has them. -->
  <!-- 2026-12-12, P5: narrowed by the T34 C45 line above. go-toml's Unmarshal, json-iterator's int and
       defined-integer fields and reflect2's UnsafeStructField.Set are cured, so the bullet names only what still
       stops (AtlasNamedRefusals at C45's tip: the pointer-field and sliceHeader lines still refuse). -->
  <!-- The mark: COORD's ruling ATLAS-NAMED-REFUSALS-KI of 2026-12-10, T33 if READY before assembly. Source: AOT reach
       batch 6 (master 85f14bbaf4), the three JIT-RED+AOT-RED cases, pinned by row AtlasNamedRefusals. The section
       heading is new in this draft; the release entry's own Known issues list is where it merges at release. -->

- T34 — **A long conversion run no longer keeps every package it has converted in memory.** Three caches inside the
  converter were never emptied between packages, so a `-stdlib` run, or any run converting many packages, held
  each package's type information until it exited. The converter's own test suite peaked at 5.3 GB and now peaks
  at 1.3 GB.
  <!-- claude/p1-leak-gotest-heap; docs/phase4/BOARD-next-validation-candidates.md, 2026-12-11 (P1). -->
- T34 — **A struct converted to a closed generic interface compiles.** `var a Nower[int] = clock.Real{}`, with
  `clock.Real` a struct of another package and `Nower` a generic interface, failed the C# build (CS1526, CS8124,
  CS1519); the value adapter is now one class implementing `Nower<nint>`, named as the pointer adapter is.
  <!-- P1 seat VALUE-ADAPTER-CLOSED-GENERIC (COORD 20261210T215809Z, cut GO 20261210T224606Z), branch
       claude/p1-value-adapter-closed-generic on P4's union; row ValueAdapterClosedGeneric. Found by P4's probes
       r7/r7b. -->
- T34 — **An interface value of a generic interface converts to another interface.** `var i Nower[int] = b`, with
  `b` an `ifc.Getter[int]`, failed the C# build (CS1002, or CS0708 and CS0246 in the adapter, and CS0266 inside a
  generic function); the adapter is now one generic class over the source's type parameters,
  `ifc_GetterᴠNower<nint>`, when every instantiation of the source satisfies the target, and it carries the
  target's constraints on those parameters.
  <!-- P4 seat VALUE-ADAPTER-IFACE-SOURCE-CLOSED-GENERIC (COORD 20261211T023400Z, GO 032235Z), branch
       claude/p4-iface-source-generic-adapter on P1's VACG tip; row ValueAdapterIfaceSourceGeneric. -->
- T34 claude/h-gen-foreign-value-embed-box-receiver — **A struct from another package satisfies an interface through a
  method of its embedded struct that keeps its receiver.** For `type Pod struct{ metav1.TypeMeta }`,
  `var o runtime.Object = &pod` outside Pod's package now compiles and runs as in Go (`GetObjectKind` returns its
  receiver; every k8s API type embeds TypeMeta). `type Buf struct{ bytes.Buffer }` as `fmt.Stringer` is the same shape.
  Before, the adapter failed with CS1929.
  <!-- go2cs-gen ImplementGenerator, the foreign-struct pointer adapter binds {pkg}ᴛ{S}ᴛxpkg.M(m_box), whose ж<S>
       overloads StructTypeTemplate mints for every promoted method of a marked embed; behavioral row
       ForeignValueEmbedBoxReceiver (its Pair line is the named-*X-beside-*E shape, compared with go run); GenTests ForeignValueEmbedBoxReceiverAdapterTests (the named-*X-beside-*E arm)
       and ForeignValueEmbedBoxReceiverMintTests (the minted forwarder); COORD's GEN-FOREIGN-VALUE-EMBED-BOX-RECEIVER
       (F1b), 2026-12-10, and P3's three NITs, ruled 2026-12-11. A two-level promotion through value embeds from other
       packages binds by the same rule, by reading; it is not pinned. A named *X field beside a real *E embed, both
       declaring M, now routes through the box forwarder too, but that shape was NOT broken before: at master the
       adapter's m_box.Value.M() fallback binds the value overload StructTypeTemplate mints, and the row's Pair line
       compiles there; the CS1061 seen in GenTests came from a fixture whose hand-written class has no value overload.
       The earlier draft's CS1061 claim (fb4683416c) is withdrawn. -->
- T36 claude/p2-same-name-package-identity — **A struct that embeds a struct from another package with the same name
  compiles.** k8s.io/api/rbac/v1 and k8s.io/apimachinery/pkg/apis/meta/v1 are both `package v1`, and every rbac type
  embeds `metav1.ObjectMeta`. The promoted methods (`GetName`, `GetSelfLink` and the rest) were generated as if both
  packages were one, and failed with CS1929 unless the file also called a meta method. They now compile and run as
  in Go.
  <!-- go2cs-gen StructTypeTemplate.GetGoPackageIdentity: the [GoPackage] name plus the ImportPath stamp or the package
       class namespace, at all five same-package tests. Behavioral row SameNamePackagePromotion (18 CS1929 at
       88a8e5dd5c);
       GenTests SameNamePackageIdentityTests. 1925 CS1929 of the client-go closure's 1971 (P1, b8d59ddcc1). -->
- T37 claude/p2-defined-generic-iface-alias — **A defined type over an instantiated generic interface converts.**
  `type RateLimiter TypedRateLimiter[any]`, as client-go's `workqueue` declares it, is now the interface it names, as
  `type Reader io.Reader` is, so values convert between the two both ways. Before, the package failed to build
  (CS0552). A generic defined type over a named interface (`type Gen[V any] Lookup[string, V]`) is refused by name
  with the new error `GO2CS2024` (see Known issues).
  <!-- visitTypeSpec.go interfaceAliasRHS + genericDefinedInterfaceRefusal.go, behavioral row
       DefinedTypeOverGenericInterface; COORD 122235Z; P3 SHOULD-FIX 1 of 153930Z. -->
- T37 claude/p2-go-funclit-blank-generic — **A func literal passed to a `go` or `defer` call compiles.**
  `go wait.PollImmediateUntil(d, func() (bool, error) {…}, stopCh)`, as client-go's certificate rotation writes it,
  failed to build when the parameter was a named func type (CS1660, CS1503), and so did a literal for an unnamed
  func type that returns `nil`. The literal is now cast to the named type, or states its declared result type.
  A blank discard of an instantiated generic func (`_ = isComparable[K]`) also builds now (it was CS8183).
  <!-- convCallExpr.go markDeferFuncLitArg + typeNameResolution.go discardTargetTypeName; behavioral rows
       GoDeferFuncLitDelegateArg and BlankGenericFuncDiscard; COORD 142734Z; P3 READ 163456Z. -->
- T37 claude/p2-go-funclit-typeparam-callee — **A type parameter constrained to a func type is refused by name.**
  `func poll[F ~func() (bool, error)](f F)` converted to a declaration that did not build; the conversion now stops
  with the new error `GO2CS2025`, naming the declaration and its type parameter (see Known issues).
  <!-- funcTypeParamRefusal.go, TestFuncTypeParamRefused; P3 SF1 on the funclit seat; COORD 000015Z option A. -->
- SEAT claude/p2-embedded-generic-promotion — **A struct that embeds another package's generic struct has its
  methods.** `type podLister struct{ listers.ResourceIndexer[*v1.Pod] }`, as every client-go lister declares it, now
  has `List` and `Get` and satisfies `PodLister` through them, as in Go. Before, the package failed to build
  (CS0411 in each lister's interface implementation). The embedded struct's fields are promoted too, through a value
  or a pointer embed (`e.Name` over `*gentype.Client[…]`, which was CS1061).
  <!-- go2cs-gen GetUnderlyingTypeName unwraps a box only at the head of a name (`Indexer<ж<Pod>>` read as `Pod>`);
       StructTypeTemplate.GetMetadataPromotedMethods binds a cross-package generic embed's methods to its
       instantiation (ResolveEmbedInstantiation, BindToInstantiation); EmitCrossPackage serves a generic embed of a
       non-generic struct. Behavioral row EmbeddedGenericPromotion; GenTests CrossPackagePromotedForwarderTests.
       674 CS0411 in 51 client-go listers packages (P2 pass 5, 2fee9c02ae). -->
- SEAT claude/p2-unexported-embed-ptr-recv — **A method promoted through another package's pointer embed and an
  unexported embed below it is called.** client-go's typed `events` embeds `*gentype.ClientWithListAndApply[…]`, whose
  unexported `alsoLister` holds `List`; `e.List(ctx, opts)` now builds and runs as in Go. Before, the package failed
  to build (CS0117 naming the embed's internal field reference). A value-receiver method promoted through such an
  embed, called or taken as a method value, builds too (it was CS0122).
  <!-- convSelectorExpr.go, the pointer-embed-then-value-tail arm (the census's ptrtail kind) calls the method on the
       pointer embed's box when a tail hop is a foreign unexported embed. Behavioral row
       PromotedPointerEmbedUnexportedTail; census std 0 on three targets, client-go 1 (typed/core/v1). -->
- SEAT claude/p2-method-value-past-pointer — **A method value bound past another package's unexported embed and a
  pointer builds, or stops by name.** Where the path reaches an exported field that Go promotes past the unexported
  embed (`ch.Total` through `Chain{ link }`, `link{ *Tally }`), the method value now builds and binds Go's copy; it
  was CS0122. Where the value lies past the unexported embed itself (`pi.Read` through `PtrIn{ *counter }`), a method
  value, a deferred call or a `go` statement's call now stops with the new error `GO2CS2026`, naming the binding (see
  Known issues); a plain call converts. A parenthesized method call, `(pi.Read)()`, `go (p.Send)(c)` or
  `defer (r.Move)(1)`, is now the plain call; the first was CS0149 and CS0122. So is a parenthesized func value,
  `(s.fn)()` or `(strings.ToUpper)("q")`, which was CS1525, CS0118 or CS0426.
  <!-- convSelectorExpr.go nameablePromotionPath (promotedThroughHop); methodValuePastPointerRefusal.go,
       TestMethodValuePastPointerSites; COORD 002741Z, ruling 011028Z. -->
- SEAT claude/p2-exported-field-type-args — **An exported field may name an unexported type as a type argument.**
  A field such as `Pods lib.Box[*pod]`, or an embed of `lib.Box[*pod]` as client-go's listers write it, failed to
  build when `pod` was unexported (CS0052, and CS0050, CS0051, CS0053 in the generated accessors). The type is now
  made public, as it already was when the field named it directly.
  <!-- typeAccessibilityOperations.go collectUnexportedNamedTypes TypeArgs; behavioral row
       ExportedFieldTypeArgUnexported; COORD 002741Z (NOTE1). -->
- T38 claude/p2-main-ancestor-naming — **A package below a command's directory builds.** A module may keep packages
  under a command, as client_golang keeps `examples/middleware/httpmiddleware` under the command
  `examples/middleware`. Such a package was named after the command's directory instead of its import path, so the
  command and any other importer failed to find it (CS0234). It is now named by its import path, like every other
  package of the module. Reconverting an earlier conversion writes the new project file beside the old one, which
  is named after the command's directory (`mw/sub/mw.sub.csproj`); delete the old one, or `dotnet build` with no
  project argument in that folder stops with MSB1011.
  <!-- importOperations.go getProjectName (a command's main.go above the package is a fallback, not a stop);
       TestProjectNameBelowACommandIsItsImportPath, behavioral row PackageBelowCommand; COORD 120004Z. P3 seat read
       92: with no go.mod, the nearest command names the package even past a folder with no Go files (SHOULD-FIX 1);
       the old project file left beside the new one (NOTE 3). -->
- SEAT claude/p2-promoted-pointer-defer — **A deferred or spawned pointer method promoted through an embedded
  pointer builds.** `defer o.Move(7)` and `go o.Later(c)`, with `outer` embedding `*point`, bind the embedded
  pointer's box at the statement, as Go evaluates it; they were CS1503, CS1620, CS1615 or CS1113. Through a
  pointer to a defined type over the outer struct the deferred call built but moved the point the embed held when
  it ran, printing `5 107` where Go prints `12 100`. A promoted method with a result, `defer op.Show()`, built
  everywhere but read the embed when the call ran, through a pointer outer, an element or a second pointer embed,
  and a nil outer faulted at exit rather than at the statement; it now binds the pointer at the statement as well.
  So does a method with a result on a value embed below a pointer embed, which read the pointer embed late.
  One rule now covers every such binding: a deferred or spawned call, or a method value, binds its final receiver
  at the statement through every pointer on the path, as Go evaluates it. Past two pointer embeds, in a method
  value through a pointer or on a value variable (`f := o.Get`), and on a parameter the function re-points
  (`defer p.Show(); p = other`, a range clause `for _, p = range ps`, or `return b` into a named result `r`),
  the converted code read a pointer when the call ran and moved the call; a void
  method with an argument past two pointers was CS1503.
  Past another package's unexported embed it builds where Go
  promotes an exported pointer embed through it, and is otherwise refused by name (GO2CS2026).
  A parenthesized instantiated generic, `(gen[int])(9)`, is now the plain call too; it was CS0119, or CS1002
  with two type arguments. A conversion to a func type literal called at once builds too, `(func(int) int)(f)(3)`.
  <!-- visitDeferStmt.go pointerPromotedBoxGroup; behavioral row PromotedPointerEmbedDeferGo; census std 0 on
       three targets. P3 NOTE 2 at 105805Z, COORD 111855Z. Fold 3 NITs 1-2 and NOTE 3 (P3 131932Z) ride here,
       COORD 132648Z: parenMethodCalls.go also takes an index callee; the type guard stays, pinned (it
       keeps runtime mfinal.cs.auto's echoed `unsafe.Sizeof((any)(nil))`). P3 170100Z SF1-SF2 fold: the walk
       takes nameablePromotionPath; methodValuePastPointerRefusal.go refuses the rest; four row arms added.
       Reviewer read of b65a06da5d (COORD 174302Z): the result-method shape takes the ᴛ0 snapshot through
       deferGoLateReceiver and deferGoPointerPromotedReceiver; nil arms; unit pin promotedPointerBoxGroup_test.go.
       Follow-up branch claude/p2-promoted-value-embed-defer (COORD 183434Z): pointerMethodBelowPointerEmbed.
       Uniform rule (COORD 191851Z, 195716Z): pointerMethodFinalBox binds the last pointer's box at every defer,
       go and method-value site; GO2CS2026 extends to a method value and to a value below an unexported pointer. -->
- SEAT claude/p6-init-order-scc — **Fixed: a package variable could be initialized before a variable it reads.**
  When a variable's initializer reached a variable of another file only through functions that call each other
  (`var W = q`, with `q` and `p` calling each other), or through a method of a generic type (`var B = box[int]{}.get()`),
  the conversion sometimes kept it a field initializer, which C# may run first. Whether it did depended on map order
  and on which initializer was read first. Such a variable is now always initialized in Go's order, in the package's
  init.
  <!-- initOrderReach.go computeFuncReach (one answer per call-graph component) and initOrderOperations.go collectRefs
       (callees keyed by Origin); pinned by TestInitOrderRelocationIgnoresVisitOrder. COORD 132621Z; the account-A
       reviewer's NIT 1 (CLEAR WITH NITS, COORD 192253Z): `var F = func() int { return even(2) }` moves outside std. -->
- SEAT claude/p2-select-recv-ptr-param — **Fixed: a `select` case that receives into a pointer parameter did not
  compile.** `case p = <-ch:` on a `*T` parameter, or on a pointer receiver the method repoints, now repoints the
  parameter as an assignment does, where the channel's element type is that same `*T`; before, the conversion
  failed with CS1503.
  <!-- src/go2cs/visitSelectStmt.go, selectRepointedPointerBinding; COORD 213016Z FOUND from the reviewer's read of
       the uniform-rule seat. Pinned by TestSelectReceiveRepointsADerefAliasedPointer and PointerParamWalk's
       select arms, both red at 2fee9c02ae. -->
- SEAT claude/p2-select-recv-convert — **Fixed: a `select` case that receives into a variable of another type
  did not compile.** Go lets `case x = <-ch:` assign to any variable the value is assignable to: an `error` from a
  `chan *MyErr`, an `any` from a `chan int`, a `*Node` from a channel of a defined pointer type, or a defined bool
  for the ok value. These cases failed with CS1503 and now convert the value as an assignment does.
  <!-- src/go2cs/visitSelectStmt.go, selectReceiveConverts; COORD 20261217T024713Z queue item. Pinned by
       TestSelectReceiveConvertsIntoAnAssignableTarget and the SelectRecvConvertedTarget row, both red at
       f4f50da5d0. -->
- SEAT claude/p2-generic-iface-any-literal — **Fixed: a string literal passed to a method of a generic interface
  did not build.** With `var l Limiter[any]`, a call like `l.When("x")` failed with `GO2CS0005`; the literal now
  reaches the method as a Go string, as it does for a method of a generic struct.
  <!-- hoistedLiteralOperations.go interceptableAnyArgAs; behavioral row GenericInterfaceAnyLiteral and the
       TestAnySlotsGoInterceptorsCannotReachKeepTheHoist pins; COORD FLEET 021515Z. -->
- T38 claude/i9-aot-gc-default — **A Native AOT publish turns concurrent garbage collection off by default.** A
  converted program published with `PublishAot=true` now collects garbage in the foreground with a larger youngest
  generation. The TypeScript checker ran its corpus in about a third less time, using about 15 to 23 percent more peak
  memory, and started about a fifth faster. Not every program gains: one Performance-suite program ran about 7% slower
  with about 70% more peak memory. The cost is longer pauses:
  the checker's longest pause about doubled, to about 140 ms. A server or an interactive program should set
  `ConcurrentGarbageCollection=true`, or `DOTNET_gcConcurrent=1` for one run, to have the .NET default back
  ([Tuning](Tuning.md#native-aot-concurrent-gc)). The JIT keeps the .NET default.
  <!-- golib buildTransitive/go.lib.aot.targets, pinned by TestRecurseLocalRefsImportTheAotFoldDefault; owner ruling
       relayed by COORD 2026-12-15; readings in Tuning.md's comment beside the section. -->
- SEAT claude/p5-generic-struct-conv — **A conversion between two struct types where one is generic builds.**
  `A[int](b)` with `type A[T any] struct{ V T }` and `type B[T any] struct{ V T }`, `A[T](b)` in a generic function, and
  the same with another package's struct failed to build (CS0030). They now convert as Go does.
  <!-- src/go2cs/genericStructConversion.go calls golib's structcast, which reads the storage as the other type. Row
       GenericStructConversions; GolibTests StructConversionTests; P3's neighbour 1 of SF1. -->
- SEAT claude/p5-generic-struct-conv — **Two types defined over `unsafe.Pointer` convert to each other.** `PQ(pp)` with
  `type PP unsafe.Pointer` and `type PQ unsafe.Pointer` failed to build (CS0246).
  <!-- isNamedUnsafePointerType: no conversion record, the wrappers' own operators carry it. Row
       NamedUnsafePointerConversion; P3's neighbour 2 of SF1. -->
- SEAT claude/p5-generic-defined-container — **A type defined over an instantiated generic slice, map or array
  builds.** With `type list[T any] []T`, `type ints list[int]` failed to build (CS0246), and over another package's
  `type Dict[K comparable, V any] map[K]V`, `type scores lib.Dict[string, int]` had no index or `len` (CS0021,
  CS0315). Each is now made, indexed, appended to and ranged as in Go.
  <!-- go2cs-gen TypeGenerator reads the base at the definition's arguments; row DefinedOverGenericContainer,
       GenericDefinedContainerWrapperTests. -->
- SEAT claude/p5-local-generic-type — **A generic type declared inside a function builds.** With
  `type LS[T any] []T` written in `main`, every use of `LS[int]` named a type nothing declared (CS0246). One
  that names a type parameter of a generic function around it still does not build.
  <!-- converter genericDeclarationName / liftedGenericName; row LocalGenericTypes, TestLocalGenericTypeNamesItsLift. -->
- SEAT claude/p5-assert-exact-types — **A type assertion tells arrays of different lengths apart, and related func
  types.** `v.([4]int)` succeeded for a `[3]int`, and `case func() any:` took a `func() error`. Each now answers as
  Go does, for a slice, pointer or map of such an array too, and a failed assertion to an array leaves a zero value
  of the length asked for. [Known issues](KnownIssues.md#some-assertions-to-a-type-that-holds-an-array-ignore-its-length)
  lists the forms that still ignore a length, such as an assertion to a type parameter in an exported generic function.
  <!-- golib's sized assertion overloads and _ᶠ; rows AssertExactType, GolibTests.SizedAssertionTests. -->
- SEAT claude/p5-generic-anon-struct-field — **A generic struct may hold an unnamed struct over its type parameters.**
  `type Cache[K comparable, V any] struct{ entries []struct{ k K; v V } }`, a common way to write a cache or a queue,
  converted and did not build (CS0246). It builds now, and so does a method that writes the same struct again.
  <!-- src/go2cs/genericStructLift.go; row GenericUnnamedStructFields, TestGenericStructUnnamedFieldLiftIsGeneric. -->
- SEAT claude/p5-gen-struct-lookup — **A large converted package compiles in a fraction of the time.** The source
  generator searched the whole package again for every struct it filled in. It now reads the package once. The converted
  `runtime` package compiled in about 10 minutes and takes about 2 on the same machine; the generated code is the same.
  <!-- src/gen/go2cs-gen/DeclarationIndex.cs, GenTests DeclarationIndexTests. Readings 2026-12-22, core/runtime, Release,
       linux, another conversion running beside both: csc over 9 min of CPU before, 1 min 43 s after. -->
- SEAT claude/p2-foreign-adapter-same-name — **A package that has its own struct named like another package's
  struct can pass the other one as an interface.** client-go's `tools/events` declares an `EventSinkImpl` and passes
  `&typedv1core.EventSinkImpl{…}` as a `record.EventSink`; the package failed to build (CS1501 x3), because the
  interface adapter called the local struct's same-named methods. It now builds and calls the other package's
  methods, as in Go. With the other T38 seats it was the last of client-go's 645 packages that did not compile.
  The follow-up seat claude/p2-generic-same-name-adapter does the same for a generic struct beside a same-named
  local generic struct (`impl.Box[T]` beside main's `Box[T]`), which failed to build in the adapter (CS1929,
  CS0246).
  <!-- go2cs-gen StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName /
       GetRefReceiverMethodNamesBySimpleName bind each candidate's receiver; behavioral row
       ForeignAdapterSameNameStruct; GenTests FriendBridgeBoxReceiverTests; COORD GO 121833Z. -->
- SEAT claude/p2-generic-functype-assign — **Inside a generic function, a func value converts to a defined
  generic func type.** With `type gf[T any] func() T`, `var f gf[T] = h` for a `func() T` value `h` did not build
  (CS0029), and neither did an assignment, a result, the conversion back, a `callee[T](h)` argument, a slice or
  array element (`[]gf[T]{h, h}`) or a func field (`sbox[T]{f: x}`, CS1503). Each now converts as it does outside a
  generic function. The inner `{h}` of a nested `[][]F` literal also converts now, in any function; it did not
  build (CS0029).
  <!-- delegateArgWrap.go funcSlotDelegateName, convCallExpr.go named delegate arguments and convCompositeLit.go
       element and field slots take typeParamsDeclaredByCurrentFunc; elidedElemContext gains the func element
       conversion; behavioral row GenericFuncTypeAssign; NOTE 2 of the select-convert review and its A-review. -->
- SEAT claude/p5-paren-base-decl — **A program that converts between a generic numeric defined type and another
  numeric defined type builds.** `A[int](b)` with `type A[T any] int` and `type B[T any] int`, `P(a)` with
  `type P int`, and the same between packages failed to build (CS0264, CS0556, CS0246). They now convert as Go does.
  <!-- applyImplicitConversionOf records no operator over a generic operand (isGenericNamedInstance): the site already
       hops through the underlying number. Row GenericDefinedForeignShapes, TestGenericNumericConversionRecordDeclined;
       wording from P3's read of 704739aa7a. -->
- SEAT claude/p5-paren-base-decl — **A type declared with its right-hand side in parentheses, such as
  `type T (struct{ X int })` or `type Port (int)`, builds.** The parentheses reached the C# (CS8124); Go reads them
  as grouping.
  <!-- src/go2cs/parenTypeSpec.go, removed from the syntax once at load. Row GenericDefinedForeignShapes,
       TestParenthesizedDefinedTypeBaseDeclares. -->
- SEAT claude/p2-elided-struct-func-field — **A struct element written without its type converts a func field's
  value.** In `[]pbox{…}` with `type pbox struct{ f nf }`, an element `{f: h}` or `{h}` for a `func() int` value `h`
  did not build (CS1503), nor did the same element of a `[]*pbox` or of a generic struct; the explicit `pbox{f: h}`
  already did. Each now converts as the explicit literal does.
  <!-- convCompositeLit.go recordStructFieldFuncWraps, called by the typed and both elided struct arms; behavioral
       row GenericFuncTypeAssign; the A close-check of the NOTE 2 fold. -->
- SEAT claude/p2-raw-literal-named-string — **A multi-line raw string beside a defined string type builds.** With
  `type Name string` and `n Name`, comparing `n` with a raw string that spans lines, or joining the two with `+` or
  `+=`, did not build (CS9342); neither did an interpreted string holding a raw byte, such as `n + "\xff"`. Both now
  convert, as single-line strings already did. This stopped the test suite of protobuf's `internal/impl` from
  building.
  <!-- convBinaryExpr.go castNamedUntypedStringConst casts a literal that renders as an @string,
       convBasicLit.go stringLiteralRendersAsGoString; behavioral row NamedStringConcat (rawliteral.go); COORD's
       order of 2026-12-21 18:30Z, item 4, from G's protobuf finding. -->
- SEAT claude/p2-alias-pointer-embed — **A struct from another package embedded through an alias promotes its
  methods to an interface.** With `type IB = impl.Box[int]`, `struct{ *IB }` assigned to an interface of Box's
  pointer methods did not build (CS1929), nor did `struct{ IP }` with `type IP = impl.Plain` for a value method.
  Both now build and call Box's and Plain's methods, as `struct{ *impl.Box[int] }` and `struct{ impl.Plain }` do.
  An alias from a third package, `struct{ *mid.IP }`, works the same way.
  <!-- go2cs-gen GetPointerEmbeds SpellsPointerTo and ImplementGenerator soleValueHopForeign; behavioral row
       ForeignAliasPointerEmbed; GenTests ForeignAliasPointerEmbedTests; the A-reviewer's N2, COORD 190127Z. -->
- SEAT claude/i9-unsafe-slice-alias — **`unsafe.Slice` over an element read as another type of the same size
  shares the array.** `unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), len(b))` over a `[]byte`, and the same through
  `unsafe.SliceData`, a struct read as another of one layout, `int64` read as `uint64` and an array's elements, made
  a copy: writes through the result did not reach `b`, and writes to `b` were not seen through it. Each now shares
  the array, as in Go. One shape that panicked by name now runs: a `[]Named` over a `[]string`, with
  `type Named struct{ S string }`. A pair whose elements hold references in different layouts, and `**int` over a
  `[]PT` with `type PT *int`, are still refused by name.
  <!-- golib ReinterpretWindow (ж.ElemRefBox.cs), reached from unsafe.Slice after ElementWindow; GolibTests
       UnsafeSliceReinterpretAliasTests, 9 cases, 7 red with the window neutered; PointerWordViewTests pins the PT
       refusal. COORD's ruling 2026-12-20 ("alias, not refuse") and its NEWS order: a refusal became an alias. -->
- SEAT claude/c2-external-only-witness — **An external test package's own generic function builds.** In a package whose
  only test files are `package chk_test`, a test function such as `func ExtCheck[T api.Object](list chk.ListFunc[T]) string`,
  constrained by another package's interface, could fail to build (CS0246).
  <!-- testConversion.go writeExternalVariantMetadata; TestShapeWitnessRecompiledExternalSuiteDeclaresItsFamilyInTheTestClass. -->
- SEAT claude/c2-generic-system-name-collision — **Fixed: a generic Go type named like a generic .NET type did not
  build.** `type Action[T any]`, `Func`, `Lazy`, `Predicate`, `Span`, `Tuple[A, B]` and the rest of `System` and
  `System.Numerics` failed with CS0104 when a value of the type was converted to an interface inside a generic
  function. A type that is not generic, or has another number of type parameters, already built.
  <!-- src/go2cs/packageInfoWriter.go openGenericTypeofRef: the unbound argument list goes to
       qualifySystemCollidingLocalTypeRefs with the name. Row SystemCollidingGenericName declares all 59 names, read
       from the net10.0 reference pack. COORD's order of 2026-12-20. -->
- SEAT claude/g-array-window-address — **Fixed: `unsafe.Pointer` of an array pointer into the middle of a slice named
  the slice's first element.** For `w := (*[2]int)(s[1:])`, reading or writing through `unsafe.Pointer(w)` or its
  `uintptr` reached `s[0]` where Go reaches `s[1]`, with no panic. A defined array type, a view of another element type
  and `unsafe.Add` from such a pointer were wrong the same way. `w[0]` and `w[1]` were always right.
  <!-- src/core/golib: IArray.WindowLow, PinnedBuffer.OfWindow and WindowPointer, and the readers of the pin; behavioral
       row ArrayWindowAddress and GolibTests ArrayWindowAddressTests. COORD's finding, 2026-12-21. -->
- SEAT claude/c2-var-spec-spread — **Fixed: a package variable set from a multi-line string literal could lose the
  indentation of the literal's lines.** When the literal was an argument of a call that passes several results to
  another call (`var help = join(split(prefix + "..."))`), and the initializer had to wait for another variable, the
  spaces and tabs at the start of each line were dropped, with no error. The text is now the same as in Go.
- SEAT claude/c2-var-spec-spread — **Fixed: `var a, b = f(g())` did not compile when `g` returns several values.** The
  call `f(g())` passes all of them to `f`, which already worked with `:=`, `=` and one name. The declaration of several
  names, at package level or in a function, failed with CS7036. In a function such a declaration now also copies a
  method value's receiver as Go does (`var get, ok = any(c.Get).(func() int)`), where a later change to `c` showed.
  <!-- src/go2cs/visitValueSpec.go (visitPackageTupleVarSpec, writeSpilledInitMethod, the in-function tuple branch);
       row SpreadCalleeOrder (vardecl.go, pkglevel.go), output-compared with Go. COORD's queue item CS7036. -->
- SEAT claude/i9-syncmap-go-equality — **Fixed: `sync.Map` missed an entry stored under a pointer when it was looked
  up through an interface.** After `conns.Store(c, v)` with `c` a pointer, `Load`, `LoadOrStore`, `Swap` and `Delete`
  through an interface holding `c` did not find it, so a registry cleaned up through its interface kept every entry.
  `sync.Map` now compares keys and values as Go's `==` does: an unhashable key panics, a NaN is never found again, and
  `CompareAndSwap` with an old value of another type answers false instead of panicking. A plain `map[any]T` no longer
  finds a NaN key either, when one boxed NaN is used twice. A lookup of an `int`, `string` or `float64` key in a
  `map[any]T` or a `sync.Map` is also two to five times faster.
  <!-- internal/sync/hashtriemap.cs takes golib's GoEqualityComparer.ForKeys and builtin.AreEqual; the identity leg of
       GoEqualityComparer.Equals is for pointers alone; ж<T>.Equals(object) answers for an adapter over the pointer.
       Row InterfaceAssertionMapKey, GolibTests SyncMapGoEqualityTests. Found by the hunter C4 at 691f8bb007. -->
- SEAT claude/i9-syncmap-go-equality — **Fixed: `make` with a capacity below the length did not panic.**
  `make([]int, n, c)` with `c` below `n` now panics with `makeslice: cap out of range`, as in Go. One case
  remains: a capacity of exactly `-1` in a generic function that makes its type parameter (Known issues).
  <!-- golib slice.cs, the constructors a written capacity binds to; go2cs-gen ISliceTypeTemplate for a named slice; row
       MakeSlicePanicRange. -->
- SEAT claude/c2-literal-interface-field — **An interface value of one type builds in a struct literal's field of
  another.** With `type holder struct{ O Obj }` and `dp` a `Dep`, another interface that has `Obj`'s methods without
  embedding it, `holder{dp}` did not build (CS1503). `holder{O: dp}` and `holder{Obj(dp)}` did, and all three now do.
  <!-- convCompositeLit.go recordStructFieldInterfaceCasts; behavioral row LiteralInterfaceField; the account-A reviewer's
       finding, COORD 2026-12-22. -->
- SEAT claude/g-unsafe-slice-array-pointer — **Fixed: a write through `unsafe.Slice` over an array or a
  variable's bytes was lost.** `unsafe.Slice((*byte)(unsafe.Pointer(&a)), len(a))` over a `[4]byte`, the bytes of a
  slice's elements, and the same over a `[2]uint32`, an
  `int` or a struct, returned a copy; it now shares the storage, as in Go. A length past the storage read unrelated
  memory and now panics by name, which also stops `unsafe.Slice(&m[0][0], 6)` over a `[3][2]int32`, a flattening Go
  allows ([Known issues](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md)).
  <!-- src/core/unsafe/unsafe.cs ArrayWindow and HeldSlice; behavioral row UnsafeSliceArrayPointer and GolibTests
       UnsafeSliceArrayPointerTests. Found by G beside the array-window address seat; the 2-D read by the account-A
       reviewer on i9's Note A; COORD, 2026-12-21. -->
- SEAT claude/c2-defer-nil-interface — **`defer s.conn.Close()` closes the connection the method had when it deferred.** In
  `defer s.conn.Close(); s.conn = other`, with `conn` an interface field of the method's receiver, Go closes the first
  connection; the converted code closed `other` and left the first open. The same held for a method promoted through two
  embedded fields.
  <!-- The defer was lowered into the method's finally, which read the field at exit (deferFinallyLowering.go,
       interfaceMethodValue). Behavioral row DeferNilInterface, arms "receiver's field" and "embedded twice". -->
- SEAT claude/c2-defer-nil-interface — **A deferred or spawned call on a nil interface panics where Go does.** With `c` nil,
  `defer c.Close()` and `go c.Close()` panic at the statement, so nothing after it runs. Before, a method that returns a
  result ran on and panicked when the function returned, and in a `go` statement the panic ended the program from the new
  goroutine. The C# reads closer to the Go as well: `deferᶠ(c.Close, ref ᒐ)`.
  <!-- Behavioral row DeferNilInterface; docs/ConversionStrategies-Reference/defer-panic-recover.md, "A nil interface
       receiver panics at the defer or go statement", which lists the three differences that remain. -->
- SEAT claude/g-array-pointer-identity — **Fixed: two pointers to one array could compare unequal.** `(*[4]int)(s)` was
  unequal to a second `(*[4]int)(s)`, `(*[4]int)(a[:])` to `&a`, and `unsafe.Pointer(&a)` to `unsafe.Pointer(&a[0])`, and
  a map keyed by one pointer missed the other, with no panic. So did a pointer made with `unsafe.Add` and the ordinary
  pointer to the same element. They are now equal and hash alike, as in Go. One pair of
  `unsafe.Pointer` values stays unequal, an array inside a struct and its own first element
  ([Known issues](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md)).
  <!-- src/core/golib/ж.ArrayIdentity.cs; behavioral row ArrayPointerIdentity and GolibTests ArrayPointerIdentityTests.
       COORD's finding and the owner's ruling, 2026-12-21. -->
- SEAT claude/c2-defer-binds-at-statement — **A deferred call uses the receiver the method had when it deferred.** Inside
  a method, `defer s.p.Close(); s.p = other`, with `p` a pointer field, closed `other`, and `defer s.v.Show(); s.v.id =
  "new"`, with a value method, showed `new`. Go closes the first and shows the old value. The same held for a func, map
  or slice field and for a method promoted through an embedded pointer, and `defer s.pv.Show()` with `pv` nil ran the
  rest of the body before it panicked.
  <!-- The call was lowered into the method's finally, which reads at exit. deferFinallyLowering.go fixedReceiverAddress;
       behavioral row DeferBindsReceiver; docs/ConversionStrategies-Reference/defer-panic-recover.md, "Only a receiver
       whose address is fixed is lowered". Found by P3 closing claude/c2-defer-nil-interface. -->
- SEAT claude/c2-defer-binds-at-statement — **A `Recover` promoted from an embedded interface recovers.** With
  `type wrap struct{ recoverer }`, `defer w.Recover()` left the panic running. A deferred call on a field whose type is
  a type parameter now compiles inside a method of that generic type (it was CS0103). And
  `deferᶠ(c.Close, ref ᒐ)` allocates 88 bytes where it took 152.
  <!-- recoverForms.go isInterfaceMethod; witnessReceiverSnapshot; golib GoFrame.DiscardingCall. -->
- SEAT claude/c2-chan-direction-followups — **Three more places keep a channel's direction.** With `ch` a `chan int`,
  an inner literal in a `[]*T` (`T` has a `<-chan int` field), a value of `type RC <-chan int` stored in a `[]<-chan int` or a field, and every argument after
  the first of `append(s, a, b)` or of a variadic call now read `<-chan int`, as in Go. They read `chan int`, with no
  error.
  <!-- P3's review of claude/c2-chan-direction-literals (F1, F2 and its variadic note); src/go2cs/chanDirectionCargo.go
       markChanDirNarrowSlots and chanDirNarrowedValue; behavioral row ChanDirectionLiterals (followups.go). -->
- SEAT claude/c2-shadow-literal-assign — **An assignment inside a new variable's own initializer reaches the outer
  variable.** With an outer `x`, `x := do(func() { x = 5 })` assigns the outer `x` in Go. The converted program assigned the
  new one, so the write was lost, or did not build, as for `if err := run(func() { err = inner() }); err != nil`. Also:
  `if s[i] = 5; …` and `if put(s); …`, in a block with its own `s`, used the outer one. The library had one such line, in
  the converted `runtime` scheduler.
  <!-- variableAnalysisOperations.go, reassignVar and visitInit; row ShadowInitializerAssign. Known issues,
       "With go2cs 1.26.11.1 or earlier, an assignment inside a new variable's initializer is lost". -->
- SEAT claude/c2-chan-direction-assert — **A type assertion tells `chan int`, `<-chan int` and `chan<- int` apart.** With
  `v` holding a `<-chan int`, `v.(chan int)` succeeded, so a program could send on a receive-only channel; now `ok` is
  false, or the assertion panics with Go's text. A `case chan int:` in a type switch, `==` between two interfaces and a
  `map[any]` key follow the direction as well. A nil directional channel that nothing was stored into
  has its own type too, and narrowing a `chan (<-chan int)` keeps the inner direction.
  <!-- golib _ᶜʰ (builtin.ChanAssertions.cs), channel.HasDirection(s) and GoEquals; behavioral row ChanDirectionAssert;
       GolibTests ChanAssertionTests; converter TestChanTypeAssertForms. -->
- SEAT claude/p2-foreign-unexported-promotion — **A type that implements another package's sealed interface by embedding
  converts.** etcd's client has one: `type retryOption struct{ grpc.EmptyCallOption; … }` meets grpc's `CallOption`
  through two unexported methods it promotes, and converting it stopped with `GO2CS2016`. It now converts, and grpc
  calls the embedded value's own methods, as in Go, also where the type declares a method of the same name. Two shapes
  are still refused by name
  ([Known issues](KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
  <!-- src/go2cs/foreignPromotionRecord.go, golib GoForeignPromotionAttribute, go2cs-gen ForeignPromotions.cs; behavioral
       row ForeignUnexportedPromotion. COORD 20261222T003228Z. -->
- SEAT claude/r-promoted-field-address — **Fixed: the address of a field reached through an embedded struct that
  itself embeds a pointer followed the pointer when it was replaced.** With `type Session struct{ *Conn }` and
  `type Handler struct{ Session }`, `p := &h.n` followed by `h.Conn = &Conn{}` made `p` write the new `Conn`, where Go
  keeps writing the one `p` was taken from, with no panic. A method bound or deferred on such a field, as in
  `defer h.counter.Add(1)`, went to the wrong value the same way. Embedding the pointer directly was always right.
  <!-- go2cs-gen StructTypeTemplate, GetPromotedStructMembers' crossesPointer; GenTests
       PromotedFieldBelowValueEmbedTests, behavioral rows EmbeddedPointerFieldIdentity (valuehop.go) and
       CrossPackagePointerEmbedHop. C3's find, COORD 20261221T231603Z. -->
- SEAT claude/r-promoted-field-address — **Fixed: `==` and map keys compared a struct's blank fields.** For
  `type T struct{ a int; _ int }`, `T{1, 7} == T{1, 8}` was false and the two were two map keys; both now read as in
  Go. The value a literal gives a blank field is evaluated and dropped, so printing `T{1, 7}` gives `{1 0}`.
  <!-- go2cs-gen StructTypeTemplate, ComparedMembers and GenerateConstructor; behavioral row GenericStructEquality
       (blank.go). C3's find, COORD 20261221T231603Z. -->
- SEAT claude/p1-generic-interface-witness, with claude/p1-witness-method-value — **A generic interface whose type
  parameter has a method constraint can be instantiated at a pointer.** `type Ciphertext[K Key] interface{ ... }` used
  as `Ciphertext[*privateKey]` did not build (CS0311). It now does, as a generic struct over the same constraint
  already did, and a method value taken through such a parameter (`f := k.Bytes`) converts too.
  <!-- shapeWitness.go shapeWitnessInTypeParams; rows WitnessGenericInterface, WitnessMethodValue; claude/p1-generic-constraint-forms holds both. -->
- SEAT claude/p1-local-generic-types — **Types declared inside a generic function have the name and identity Go gives
  them.** Two instantiations of the function now make two types, `%T` prints them as Go does, and such a type converts
  to an interface that is also declared in the function. A pointer receiver can be the key of a map whose key type is
  an interface.
  <!-- rows LocalTypeOpenForms, PointerReceiverMapKey and the generic function's local type rows; pair D. -->
- SEAT claude/p1-generic-constraint-forms — **More forms of generic constraint convert, and urfave/cli v2 builds.** An
  interface written in place over a type parameter (`struct{ s interface{ Get() T } }`) takes conversions, also across
  packages. A pointer type argument meets a constraint that is generic, written in place or declared in another
  package. A constraint that names its own parameter (`N Tree[N]`) accepts a `T` held in a field, a slice or a map, or
  taken or returned by a func parameter, and such a function can be used as a value. The zero value of a type parameter
  that is a pointer is a nil pointer with its type, so `var z T; return z` as an interface is not `nil`: go2cs refused it
  (`GO2CS2005`), or answered `nil` where the function takes a `[]T`.
  A function that writes a `[]T` of pointers and calls no method on `T`, such as one that reverses it, is no longer
  refused (`GO2CS2006`): it writes the caller's slice.
  Two conversions that each need an adapter of their own, such as urfave/cli's int and string slice flags, no longer
  share one class name (CS0102). A `[]E` is assigned to a type parameter over it (`S ~[]E`, CS0029), and a pointer is
  passed where a generic function infers its type argument through a generic interface (CS0411). A small urfave/cli v2
  program prints what it prints in Go; its own tests were not run.
  <!-- rows GenericInPlaceInterface, GenericInPlaceInterfaceCrossPackage, GenericConstraintProxy, WitnessConstraintForms, SelfConstraintValues,
       SelfConstraintStorage, SelfConstraintCrossPackage,
       ClosedAdapterInstantiations, SliceIntoTypeParameter, InferredInterfaceArgument; closedCarrier.go
       assignClosedAdapterOrdinals, coreTypeParamAssign.go. -->
- SEAT claude/p1-generic-home-pairs — **A generic type of another package can be a type argument under that package's
  interface.** `lib.Reduce[lib.Last[string]]("a", "b")` and `lib.Call(lib.Tag[int]{})` did not build in the importing
  project (CS0315). The declaring package now states these pairs for its importers. A value type that meets the interface
  at an argument built from its own parameters works as well, `dirty.Map[string, dirty.CloneableMap[string, int]]` where
  `CloneableMap[K, V]` has `Clone() CloneableMap[K, V]`.
  <!-- samePackageImplements.go recordSamePackageGenericImplements; row GenericHomePairs, TestGenericSamePackageImplements;
       shapeWitness.go shapeWitnessTakesHomeDynamic, row GenericValueHomeWitness (claude/p1-witness-home-instance). -->
- SEAT claude/g-defer-deref-param — **Fixed: `defer f(*p)` and `go f(*p)` with a pointer parameter `p` compile.** When a
  function only dereferences a pointer parameter, a deferred or `go` call that took `*p`, `**pp` or `(*p)[i]` as an
  operand named a variable the C# does not declare (CS0103). The operand now reads the value when the statement runs,
  as in Go.
  <!-- src/go2cs/convStarExpr.go, the parameter shortcut's lambda arm, which now has the ref-lowered guard convIdent's has;
       behavioral row DeferDerefParam. Found as A's NOTE 2 on the L1 follow-ups (a ***int parameter); G, 2026-12-21. -->
- SEAT claude/p3-constant-expressions — **A constant expression keeps Go's type and value where C# computed
  another.** A computed constant of a small integer type passed to an interface or a type parameter
  arrived as an `int32`: `any(uint8(3) + 1)`, `gen(uint16(1) + 1)`, `panic(bb + 1)` for a byte constant `bb`; and
  with `const nm Name = "nm"`, `gen(nm + "y")` arrived as a `string`. Each now has its Go type. An untyped constant
  that passes through a value past 64 bits printed the wrong number: `(1<<100)>>98` printed 0, and now prints 4.
  And five forms did not build: `var min int64 = -(1 << 63)`, `var h uint64 = 0xffffffff * 0xffffffff`,
  `var sum uint64 = 4000000000 + 4000000000` (CS0220), `var x uint32 = (1 << 64) >> 40` (CS0266) and `1.0 << 3`
  (CS0019). Three more, of the same kind. `-0x8000000000000000 >> 63`, the int64 minimum as the operand of a
  larger constant, did not build (CS0023). `min(u8c + 1, 9)` for a
  `uint8` constant `u8c` was an `int32` in an interface. And a constant right shift was taken at the wrong width:
  `300 >> 40` was 1 (Go: 0), `var s int8 = 0x4000000000000000 >> 60` was 0 (Go: 4), and
  `var hi int16 = 0x12345678 >> 16` did not build (CS0221). A constant is folded to a literal only where C# has no
  way to compute the step; elsewhere the Go expression stays, with a cast where the type was lost.
  <!-- narrowArithmeticOperations.go narrowConstantProducer / narrowConstantReachesTypeSlot; convBinaryExpr.go
       overflowingConstLiteral, constExprOperandExceeds, uintLiteralArithmeticOverflowsUint32,
       floatLiteralShiftOperand, concatYieldsNamedString, constShiftOperandOutsideType, constRshMaskedReceiver;
       convUnaryExpr.go. Unit tests constExprTypeAndValue_test.go; behavioral rows ConstExprTypeSlots,
       ConstExprTypeSlotKinds, ConstStepPastInt64, ConstExprCSharpRefuses, ConstSignLedOperand,
       ConstShiftAtOperandWidth. The first three and the int64 minimum found by C4 on the T39 tree, COORD
       223407Z and 231243Z 2026-12-21; the shift width by the seat's own probes. The cast of a negative left
       operand, `(nint)(-8) & 0xff`, is claude/c3-negative-operand-cast, row NegativeConstOperand;
       ConstSignLedOperand adds forms. -->
- SEAT claude/r-conformance-small — **Fixed: the error of a failed type assertion between two types of one name could
  not be read.** With a `type T` declared in two functions, `x.(T)` on the other one's value panicked as it should, but
  calling `Error()` on the recovered value panicked again. It now reads as in Go: `interface conversion: interface {} is
  main.T, not main.T (types from different scopes)`.
  <!-- runtime rtype.pkgpath, src/core/runtime/typestring_impl.cs; behavioral row ParenthesizedTypeAssertion
       (samename.go). Found by Go's test/fixedbugs/issue26094.go. -->
- SEAT claude/r-conformance-small — **Fixed: `unsafe.Offsetof` of a promoted field in a generic function.** For
  `type S[K any] struct{ A K; Embedded }`, `unsafe.Offsetof(d.B)` with `B` in `Embedded` gave the offset inside
  `Embedded`; it now counts from `d`, as in Go. Outside generic code the value was already right.
  <!-- convCallExpr.go unsafeFieldOperandPath and unsafe.cs Offsetof; behavioral row UnsafeOperations (offsetof.go).
       Found by Go's test/fixedbugs/issue53137.go. -->
- SEAT claude/g-rounded-pointer — **Fixed: writing through an aligned pointer could corrupt memory.** `buf := make([]byte,
  n+63); at := unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63)` is how a program finds a 64-byte boundary, and
  Go's `unsafe` rules name it. The result did not hold `buf`, so after a garbage collection moved it the program read and
  wrote other memory, with no panic, and could end in a .NET runtime error. `at` now keeps `buf` where it is, as in Go. So
  do `& ^mask` and a pointer rounded down, as in an atomic operation on the word a byte is in.
  <!-- src/go2cs/pointerArithmetic.go, golib unsafe.Number and unsafe.MoveTo; behavioral row RoundedPointer, GolibTests
       RoundedPointerTests. Found answering COORD's question on the identity seat, 2026-12-22; the same at cb4422509e. -->
- SEAT claude/g-outside-its-array — **Fixed: a pointer moved past an array could read and damage other memory.** With
  `type T struct { arr [4]int; n int }`, `(*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8))` is `&t.n` in Go. go2cs keeps the
  array apart from the struct, so the read gave a wrong value and the write went into another object, with no error. Both now
  panic by name, also from a slice, a string and an array variable, and in both directions
  ([Known issues](KnownIssues.md#a-pointer-moved-from-an-array-to-the-field-beside-it-cannot-be-read-or-written)). A walk
  over an array with `unsafe.Add` is 5 to 15 percent faster than before.
  <!-- golib NativeExtent, NativeBox; GolibTests OutsideItsArrayTests; behavioral row RoundedPointer (moves). -->
- SEAT claude/i9-map-comma-ok-copy — **Fixed: a write to `v` after `v, ok := m[k]` changed the map.** With `m` a
  `map[string][2]int`, `if v, ok := m[k]; ok { v[0] = 9 }` wrote into `m[k]`, with no error, and in a loop
  `for v, ok := m[k]; ok; v, ok = m[next]` the next read was stored over the first entry. It held for every value that is
  an array or a struct with an array field, and in generic code, such as a cache's `Get`. `v` is now a copy, as in Go. A
  map of anything else converts and runs as before.
  <!-- src/go2cs/arrayCloneOperations.go commaOkValueCopy, golib ArrayExtensions.ΔCopy over the pair; behavioral row
       MapCommaOkArrayCopy, converter TestACommaOkMapReadCopiesAnArrayValue, GolibTests MapCommaOkCopyTests. Found by i9
       reviewing claude/h-array-storage. COORD, 2026-12-22. -->
- SEAT claude/p3-masked-shift-width — **Fixed: `1 << (n & 63)` shifted in 32 bits.** A constant shifted by a count
  that a mask or a modulo bounds, in a place where Go gives the shift type `int`, was computed in C#'s 32-bit `int`:
  with `n := 40`, `x := 1 << (n & 63)` gave 256 where Go gives 1099511627776, 31 gave -2147483648 and 32 gave 1, with
  no error. `mask := 1<<(n&63) - 1`, `x |= 1 << (n & 63)`, an argument, a result and `any(1 << (n & 63))` (which held
  an int32) were wrong the same way. They now shift at `int`'s width. A typed left operand (`uint64(1) << …`), an
  `int64`, `uint` or `uintptr` context and a count with no mask were already right.
  <!-- src/go2cs/convBinaryExpr.go boundedShiftLeavesInt32; behavioral row ShiftBoundedCountWidth; unit test
       TestBoundedShiftOfUntypedConstantRunsAtIntWidth. Found by the account A reviewer's generated probe, COORD
       20261222T120902Z. Present at master too. -->
- SEAT claude/p2-value-constraint-proxy — **A func type, or another package's value type, satisfies a method
  constraint.** `func show[S fmt.Stringer](s S)` called with a `time.Duration`, or `func run[S Server](s S)` called with
  an `http.HandlerFunc`-style func type, stopped the C# build with CS0311 or CS0315. Both now build and answer as in Go,
  for a generic type as well (`set[time.Month]`), and for most calls of another package's generic function
  ([the ones that remain](KnownIssues.md#a-few-calls-that-give-another-packages-generic-a-value-type-do-not-build)).
  <!-- src/go2cs/shapeWitnessValuePair.go and foreignGenericValueCall.go; behavioral rows ValueTypeMethodConstraint and
       ForeignValueTypeConstraint. COORD 20261222T003228Z finding 1. -->
- SEAT claude/p2-param-handoff — **A generic hands its type parameter to another package's generic under a constraint
  spelled another way.** `func Text[S interface{ String() string }](s S) string { return lib.Describe(s) }`, where
  `lib.Describe` asks for `fmt.Stringer`, and the same with `PT interface{ *T; fmt.Stringer }`, stopped the C# build with
  CS0314 or CS0311. So did an argument of an interface type that has the constraint's methods under another name. All
  build and answer as in Go.
  <!-- src/go2cs/foreignGenericValueCall.go foreignValuePositionsIn; behavioral row ForeignValueTypeConstraint (lib/hand).
       COORD 20261223T013733Z. -->
- SEAT claude/p1-value-slice — **Another package's generic takes a value type where its body makes a slice, a map or a
  channel of it, and as a func value.** `func Names[S fmt.Stringer](x S)` with `ss := []S{x}` in its body, called from
  another package with a `time.Duration` or a func type, did not build (CS0315), and neither did
  `f := lib.Describe[time.Duration]` or a package variable that holds it. Both build and answer as in Go.
  <!-- src/go2cs/shapeWitness.go shapeWitnessMakesContainer, shapeWitnessValuePair.go, nonSelfConstraintProxyFuncValue.go
       funcValueForeignValue; behavioral row ForeignValueSlice. COORD 20261222T172813Z. -->
- SEAT claude/p2-xpkg-value-types — **More calls of another package's generic take a value type.** The generic function's
  body may now use its type parameter in a func literal, as a map key, as a type argument and in a slice that starts
  empty, and its constraint may hold `comparable` beside the method. `lib.Strings(time.Second)` and
  `lib.Count(time.Second)` stopped the C# build with CS0315 before. So did a body that reads the value through package
  `unsafe` (`unsafe.Sizeof(s)`), and one that hands it to a generic of a package the program does not import.
  A dot-imported `Alignof(x)` and `Offsetof(x.f)`, and `u.Alignof(t)` of a type parameter under a renamed import, build
  now too (CS1503 and CS7036 before).
  <!-- src/go2cs/foreignGenericValueCall.go; behavioral rows ForeignValueConstraintBody and ForeignValueTypeConstraint
       (lib/unsafe.go, lib/dot.go, lib/renamed.go, lib/mid). COORD 20261222T160347Z and 20261222T200308Z. -->
- SEAT claude/i9-aot-func-identity — **Fixed: under Native AOT, `reflect.ValueOf(f).Pointer()` answered a new number each
  time.** Two reads for one function were unequal, so a table of handlers keyed on the number never found its entry, and
  `fmt.Sprintf("%p", f)` changed from call to call. One function now has one number, as in Go. `runtime.FuncForPC` named
  the function either way, and a program run without Native AOT was always right.
  <!-- golib ManagedPointerTokens.MethodKey, read by reflect/value_impl.cs delegateMethodToken: Native AOT builds a new
       MethodInfo per read of Delegate.Method. Behavioral row FuncPointerIdentity. Found by i9's AOT pass over the train's
       new rows (ConstraintFuncValue). COORD, 2026-12-22. -->
- SEAT claude/p2-sealed-interface-value — **Functional options and other values passed to a library's own sealed
  interface reach the library.** `lib.New(lib.WithName{"x"})`, where `func New(options ...option)` takes an interface with
  an unexported method, compiled and ran, but lib's call of that method did nothing, or got a zero value, with no
  message. The same held for a function type, a generic type or a deeper embed passed to an exported interface. Each call
  now runs lib's method. A method that lib promotes from an unexported struct field, refused with `GO2CS2016` until now,
  is called too.
  <!-- src/go2cs/foreignUnexportedPromotionRefusal.go and foreignPromotionRecord.go, go2cs-gen ForeignPromotions.cs;
       behavioral row SealedInterfaceForeignValue. 20 of 27 conversions answered "" on a probe. COORD 20261222T030904Z. -->
- SEAT claude/c1-native-memory-fast-path — **A converted C library's loads and stores are faster than in the last
  release.** Code like `modernc.org/libc`'s reads and writes its own memory as `*(*int32)(unsafe.Pointer(p))` and
  `(*T)(unsafe.Pointer(p)).f`, and views it with `unsafe.Slice`. All three now skip the bookkeeping that only a pointer to
  a Go value needs, with and without Native AOT.
  <!-- golib ManagedPointerTokens.IsNeverRegistered (the span of registered addresses) and NativeBox.FieldRef (an accessor
       found to land at Go's offset is kept). GolibTests NativeMemoryFastPathTests. COORD, 2026-12-22. -->
- SEAT claude/c4-sealed-through-embed — **Fixed: a type assertion finds another package's interface through an embed.**
  For `type W struct{ lib.V }`, where `lib.V` has an unexported method that `lib.Sealed` asks for, `v.(lib.Sealed)` and
  `case lib.Sealed:` read false in every package where Go reads true, with no message, unless the package that declares
  `W` also converted one to `lib.Sealed`. `reflect.Type.Implements` read false for a pointer to such a type even then.
  Some assertions still read false
  ([known issue](KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
  <!-- src/go2cs/sealedThroughEmbed.go; golib GoImplements and TypeImplements ask AdapterRegistry. Behavioral row
       SealedInterfaceThroughEmbed. Found by R's three-package generator. COORD, 2026-12-22. -->
- SEAT claude/c4-unexported-name-identity — **Fixed: a type's own unexported method was called in place of another package's
  of the same name.** With `type T struct{ lib.A }`, where `lib.A` is an interface with an unexported `seal`, and
  `func (T) seal() string` in your package, `a.seal()` in `lib` called your method, where Go calls the method of the value in
  `lib.A`. Nothing reported it. The same happened to a `seal` from another embed, and a direct call `t.seal()` in your package
  could reach `lib`'s. An own `seal` with another signature did not build (CS0266), nor did one beside an own version of
  another of the interface's methods, a level further down (CS0111). Two conversions answered a zero value with no
  message, and are fixed too: one of `lib`'s interfaces converted to another in your package (`lib.CallOnly(a)`), and a pointer
  to another package's struct that embeds such an interface.
  <!-- embeddedInterfaceMethodNeedsRecord (foreignUnexportedPromotionRefusal.go); go2cs-gen ForeignPromotions.Find and
       StructTypeTemplate.UnexportedElsewhere. Behavioral row UnexportedNameIdentity. COORD, 2026-12-22. -->
- SEAT claude/c4-cross-embed-depth — **Fixed: a pointer in an interface called a method one embed too deep.** With
  `type T struct{ lib.M; lib.A }`, where `lib.A` is an interface and `type M struct{ A }` a struct of `lib`'s, `*T` converted
  to `lib.A` called the method of M's `A`, where Go calls the one of T's own `A`. Nothing reported it. The value `T` and direct
  calls were right.
  <!-- go2cs-gen ImplementGenerator.GoSelectedEmbed. Behavioral row CrossPackageInterfaceDepth. COORD, 2026-12-22. -->
- SEAT claude/p3-constants-followup — **Fixed: a `case` label that is a logical or comparison expression.** In a
  switch with a tag, `case a && b:` was compared as `(tag == a) && b`: with `a, b := true, false` and a false tag the
  case missed where Go takes it, and `case b || a:` was taken where Go skips it, with no error. `case x == y:` and
  `case name == "go":` did not compile. The label is now one operand of the comparison. A constant label C# does not
  accept as a constant (`case uint64(math.MaxUint64) - 1:`, `case ^int(0):`) no longer fails to compile.
  **Fixed: six constant forms that did not compile or lost their type.** `viaGen(-(-5))` gave a generic function an
  int32 where Go gives an int. `var t uint64 = 123456789.0 * 1000`, `var t float32 = ^0`,
  `var t Kind = (1 << 40) >> 38` with `type Kind uint8`, `const c = word * 5000000000` with `word` of a defined type
  over `uint` or `uintptr`, and `same(v, "a" + "b")` with a generic `same[T comparable]` did not compile.
  <!-- src/go2cs/visitSwitchStmt.go caseLabelAsEqualityOperand, compoundLabelHasNoCSharpConstant; convCallExpr.go
       genericInferenceArgCastType, isStringLiteralConcat; convBinaryExpr.go smallLiteralArithmeticOverflowsInt32,
       overflowingConstLiteral; untypedConstOperations.go; visitValueSpec.go definedUintConstNeedsULongLiteral.
       Rows SwitchLabelOperatorPrecedence, SwitchLabelComparison, SwitchLabelBeyondCSharpConstant,
       ConstSignOverSignTypeSlot, ConstFloatLiteralUnsignedOverflow, ConstComplementFloatContext,
       ConstDefinedNarrowWideStep, ConstDefinedUintBeyondUint32, GenericStringConstConcatArg. Found by the account A
       reviewer's generator, COORD 20261222T113650Z items 1 to 9. All present at the assembly tip f2016d7b96. -->
- SEAT claude/r-embedded-interface-tie — **Fixed: a struct that embeds a struct and an interface with the same method
  had the struct's.** With `type T struct{ C; Decoder }` and a `Decode` on `C`, Go promotes neither, since both are one
  level down, so `any(T{}).(Decoder)` is false; it was true, and `fmt` could print through a `String` that Go does not
  find. Where the interface is the shallower of the two, `reflect`'s `Method` called the struct's; it calls the
  interface's now. Calls written in the program were always right.
  <!-- go2cs-gen StructTypeTemplate, m_interfaceMethods; GenTests EmbeddedInterfaceTieTests, behavioral row
       PromotedForeignDepth (ifacetie.go). R's random programs, COORD 20261222T141050Z. -->
- SEAT claude/p5-foreign-alias-names, claude/p5-record-spelling — **More modules build in full: gin, golang/protobuf,
  apimachinery and grpc.** Their C# did not compile where a package names a type of another package through an alias,
  where a generic type of another package meets a generic interface, or where a struct embeds two interfaces of the same
  name, or has a field with its own name (`type C struct { A; C string }`) that an embedded struct has too; and where a
  defined type is a slice of maps that hold another package's type (`type list []map[string]json.RawMessage`). The converted
  tests of protobuf's `proto` and `internal/impl`, `golang.org/x/sys/unix`, `golang.org/x/net/ipv6` and apimachinery's
  `pkg/runtime` build too, and so does a `foo_test` package that declares a type under a name `foo` has.
  <!-- behavioral tests ForeignAliasSpelling, ForeignGenericClosedAdapterPairs, SameNameInterfaceEmbed, FieldNamedAsType,
       DefinedOverForeignNamedSlice; Go tests TestDefinedContainerOfAForeignTypedMapNamesTheMap,
       TestForeignClosedInstantiationsShareTheOpenAdapter, TestInlineArrayRecordsAreInOneTestFile,
       TestExternalVariantNonSelfProxyAnchorsAtTheTestClass, TestInlineArrayCopyConvertsANamedSliceOperand. Found by the hosted
       builds of the 25 most used modules, 2026-12-22. -->
- SEAT claude/p5-record-spelling — **Fixed: a helper that passes its `skip` on reported the wrong line in an optimized
  build.** `zap.Stack` calls `StackSkip`, which adds one and calls on down to `runtime.Callers`; the stack began one
  function too far out. Every function on such a chain now keeps its own frame.
  <!-- src/go2cs/callerInliningAnalysis.go; behavioral test CallerViaInterface, TestCrossPackageSkipCarrierSelectsZapShape in
       dynamicCallerClosure_test.go. zap v1.28.0 TestStackField. -->
- SEAT claude/c3-nil-slice-array-length — **Fixed: decoding JSON into a nil slice of arrays lost the arrays, with no
  error.** With `x := [][2]int(nil)`, `json.Unmarshal([]byte("[[1,2]]"), &x)` left `[[]]` where Go leaves `[[1 2]]`. The
  same held for a nil that came from a parameter, a function's result, a later `x = nil`, a slice element or a map, and
  for a struct field with the array under two containers, such as a GeoJSON polygon's `[][][2]float64`. All of them now
  decode as in Go. Where the array's length still cannot be known, as in generic code, decoding panics and names the type.
  <!-- src/go2cs/typedNilInterfaceBoxing.go pointerBoundaryAccessor, fieldDimsCargo.go fieldCargoDims, golib
       GoReflect.PointeeDims.cs, reflect value_impl.cs SetLen, MakeSlice and MakeMapWithSize; behavioral row
       NilSliceArrayLength. Found by the account A reviewer on 8e69c097d8; the nested shapes by this seat's probe. -->
- SEAT claude/p1-statement-known-issues — **A function literal in a `for` loop's condition or post uses the loop's
  variables, and `x++` reads its operand as `x += 1` does.** A loop over a struct whose condition or post holds a literal
  that uses the loop variable did not build (CS0841) or never ended. Over an `int`, a literal that the condition or the
  post saves read the variable's last value. `xs[store(o.Get)]++` saved a func value that saw
  later writes to `o`. All now follow Go.
  <!-- variableAnalysisOperations.go capturedInClause, visitForStmt.go forClausePerIterVars, visitIncDecStmt.go; rows
       ClauseFuncLiterals and IncDecIndexOrder; two Known issues moved to the fixed entries. The type switch guard's
       came with claude/c2-shadow-literal-assign. -->
- SEAT claude/p2-generic-defined-entries — **Fixed: a generic type defined over a struct did not satisfy the interfaces
  its embedded fields give it.** With `type locked[V any] cache[int, V]` over a struct that embeds `sync.Mutex`,
  `var l sync.Locker = &x` stopped the C# build with CS1929, and so did a method value, `f := x.Lock`, with CS1061. The
  type has those methods now, as a defined type that is not generic already had. Direct calls were right.
  <!-- definedTypePromotedForwarders.go; behavioral row ForeignGenericInstantiations, which also holds two instantiations
       of another package's generic struct as one interface (cured by the Ordinal of claude/p1-generic-constraint-forms
       and the forwarders of claude/p2-generic-struct-foreign-methods). P3's verdict 20261222T190720Z, 1 to 3. -->
- SEAT claude/p2-parenthesized-targets — **Fixed: a swap whose targets stand in parentheses lost a value.**
  `(*p), y = y, (*p)`, and a swap function with the body `(*a), (*b) = (*b), (*a)`, left the same value in both; they
  swap now. The same holds for a variable, a field, an element or a map entry in parentheses, and when the right side
  panics nothing is stored, as in Go. go2cs 1.26.11.1 had it, and the program built without a report.
  <!-- parenTargets.go; behavioral row ParenthesizedTargets, TestAParenthesizedTargetEmitsAsThePlainOne. Found by the
       account A reviewer, COORD 20261222T185751Z and 190646Z. Also in this seat, text only: Known issues says that a
       single assignment whose target panics does so before the call on its right. -->
- SEAT claude/p5-same-name-type-alias — **Two imported packages with one name each keep their own type.** When one package
  imported `google.golang.org/grpc/status` in one file and genproto's `status` in another, a field declared as genproto's
  `*status.Status` got grpc's type, and the code that read the field did not compile (CS0029). It now has its own type.
  <!-- src/go2cs/importOperations.go markAliasKeysOfUnpublishedTypes; TestTypeKeepsItsPackageBesideASameNamedAlias. Found
       in go-control-plane's discovery service, which grpc's xds client reads. -->
- SEAT claude/p5-socket-options — **Socket options of `golang.org/x/net` work on Linux and macOS.** `SetTTL`,
  `SetMulticastInterface`, `SetControlMessage` and the other options of its `ipv4` and `ipv6` packages stopped the
  program with a `NotImplementedException`. They now reach the operating system.
  <!-- src/go2cs/visitFuncDecl.go linknameForwardBridges, syscall.getsockopt and syscall.setsockopt; behavioral test
       SocketOptionLinknamePull. -->
- SEAT claude/p5-forwarded-call-result — **A function literal that forwards a call keeps its own result types.** A literal
  declared `func(…) (any, error)` whose body is `return open()`, where `open` returns another type first, did not compile
  when it was passed on (CS1503). `google.golang.org/grpc/health` has one.
  <!-- src/go2cs/convFuncLit.go forwardedTupleDiffers; behavioral test FuncLiteralDeclaredResultIface. -->
- SEAT claude/g-protobuf-words — **google.golang.org/protobuf reads and writes its messages.** Marshalling, sizing or merging a
  message with a repeated field or an optional enum panicked, and `reflect/protodesc` could not start. protobuf finds each
  field by its offset and reads the first word of a slice as a pointer, a `*Enum` field as `**int32`, and a `[]*Msg` field as
  a slice of pointers. These work now, and a store that cannot work is warned about at the conversion
  ([Known issues](KnownIssues.md#a-few-stores-through-a-pointer-field-read-as-another-pointer-type-are-lost)).
  <!-- golib PointerWordViews.cs, unsafe.cs OfWordValue; converter headerStore.go. Behavioral row PointerFieldWords; GolibTests
       PointerFieldWordTests; converter TestPointerWordStoresCommit. protobuf's own tests: P5's hosted run. -->
- SEAT claude/g-nil-map-word — **Fixed: a nil map or channel variable was not nil as an `unsafe.Pointer`.**
  `*(*unsafe.Pointer)(unsafe.Pointer(&m)) == nil` was false for a nil map `m`. The word is now nil for a nil map or channel,
  and otherwise the pointer that `reflect.Value.Pointer` answers, as in Go. Two more subtests of `reflect`'s own suite pass,
  so two of its disclosures are gone.
  <!-- converter convCallExpr.go reinterpretManagedEmission; unsafe.Pointer.OfWordValue. Behavioral rows UnsafePointerWordRead,
       AtlasNamedRefusals; reflect 451 + 15 on windows, linux-x64, linux-arm64, osx-x64 and osx-arm64. -->
- SEAT claude/h-defined-uintptr-pointer — **Fixed: a handle read as an `unsafe.Pointer` was its address, not its value.**
  `*(*unsafe.Pointer)(unsafe.Pointer(&h))` is wrong this way when `h` has a defined type over `uintptr`, as `windows.Handle`
  has. lazygit gives Windows its pseudoconsole like this, and git's own messages did not reach the screen.
  <!-- converter convCallExpr.go reinterpretManagedEmission. Behavioral row UnsafePointerWordRead, converter test
       TestUnsafePointerWordReadTakesTheStoredWord. lazygit v0.67.0's integration tests, 2026-12-23. -->
- SEAT claude/h-alias-adapter-once — **Fixed: an interface used by its own name and by another package's alias of it did
  not build.** With `type Tty = tty.Tty`, a pointer type converted to both names stopped the C# build with `CS0102`.
  <!-- go2cs-gen ImplementGenerator.cs emittedPointerPairs; GenTests AliasedInterfacePointerRecordTests. lazygit v0.67.0's gocui
       with tcell's Tty, 2026-12-23. -->
- SEAT claude/p5-newat-nil — **Fixed: `reflect.NewAt` of a nil pointer is a nil pointer.** It answered a pointer to a new
  zero value, so protobuf's `proto.Clone` of a nil message gave an empty one, and a file descriptor written back out
  carried `options:{}` where Go writes nothing.
  <!-- src/core/reflect/value_impl.cs NewAt; behavioral test ReflectNewAtField. protobuf v1.36.12's own protodesc TestNewFile,
       2026-12-22. -->
- SEAT claude/p5-newat-nil — **Fixed: a converted test's goroutine that logs after its test has ended no longer ends the
  whole run.** Go drops the record while other tests still run, and so it does for a subtest whose parent tests have all
  ended. Once every test has ended, the log is still an error, as in Go. gin's TestH2c logs what `http.Serve` returned once its
  listener is closed, and the 195 tests after it did not start.
  <!-- src/core/testing/TestRunner.cs RootIsLive, TestExecution.cs Log; GolibTests LogAfterCompleteTests. gin v1.12.0's own
       tests, 2026-12-22. -->
- SEAT claude/p5-linux-message-arguments — **Fixed: on Linux, a system call that takes a message header or a list of
  buffers panicked.** `unix.Sendmsg`, `unix.Readv` and `unix.Writev` from `golang.org/x/sys`, and `WriteTo` and
  `ReadBatch` on `golang.org/x/net`'s `ipv4.PacketConn` and `ipv6.PacketConn`, ended with "whose field Name holds a
  managed reference". An HTTP/3 server over `quic-go` ended the same way. The header now crosses with the buffers it
  names. The standard library's own network calls were never affected. `unix.Recvmsg` and `ReadFrom` now receive, and then
  panic on the sender's address
  ([Known issues](KnownIssues.md#on-linux-reading-a-socket-address-through-golang-org-x-sys-panics) has what to use).
  <!-- golib NativeStructMarshal: the linux keystone takes the deep form when an argument has a pointer field.
       GolibTests NativeStructMarshalTests, one arm on the real kernel. Found by the top 25 modules' own tests
       (gin's TestRunQUIC, x/net), 2026-12-22. -->
- SEAT claude/p5-module-test-init — **Fixed: in a module's converted tests, a package that a test file imports only for
  its side effects is initialized before the test file's variables, as in Go.** It was initialized after them. A test
  variable that needed what the package registers ended the test run before its first test, as in protobuf's `proto`
  package.
  <!-- src/go2cs/testConversion.go testHostImportInits; converter tests TestTestHostInitializesTheTestFilesImportsFirst
       and ...Runs. protobuf v1.36.12's own tests, 2026-12-22. -->
- SEAT claude/g-lazy-load-once — **Fixed: a field read by its offset could panic with a nil dereference under load.**
  Code that finds a struct's fields by offset, as protobuf does, could stop with "invalid memory address or nil pointer
  dereference" when another goroutine had just dropped another pointer to the same struct and the garbage collector ran. It
  showed when several goroutines marshalled one message.
  <!-- golib ManagedPointerTokens.IsTokenArithmetic, Resolve, CarriedAt. GolibTests TokenOwnerTests; behavioral row
       TokenOwnerUnderCollection. Found by P5's run of protobuf's TestParallelMarshalMixed. -->
- SEAT claude/p5-flat-record-writeback — **Fixed: on Linux and macOS, a system call could undo what another goroutine's
  call had written to the same slice.** With `rsas := make([]unix.RawSockaddrAny, 2)` and a receive into `&rsas[0]` that
  waits, the address that a second receive stored in `rsas[1]` went back to zero when the first one returned, with no
  error. Only the records that the call wrote are stored now.
  <!-- golib NativeStructMarshal.marshalCall: a run reaches the end of its backing, and all of it was written back.
       GolibTests NativeStructMarshalTests.ARecordAnotherGoroutineFillsDuringTheCallKeepsItsValue. R's program m4,
       COORD 20261222T211412Z. -->
- SEAT claude/c3-conformance-4 — **Fixed: a recovered run-time error was a string in a program that imports little.**
  When a program imports nothing, or only packages such as `math`, `math/bits`, `unicode` or `unicode/utf8`,
  `err, ok := recover().(error)` answered false for an index out of range, a nil dereference or any other run-time
  error, and `case string:` was taken where Go takes `case error:`. `recover()` after `panic(nil)` gave nil. Such a
  program now recovers an `error` with a `RuntimeError` method, as every Go program does. Programs that import `fmt`,
  `errors` or `os` were always right.
  **Fixed: storing many NaN keys in a map took time in n squared**, and **an unhashable map key is reported by its own
  type** (`hash of unhashable type main.T`), not by the part of it that has no hash.
  <!-- src/core/golib/runtime/RuntimeFallbackErrors.cs, RuntimeErrorPanic.cs, GoEqualityComparer.cs; behavioral row
       RecoverWithoutRuntime; GolibTests RuntimeErrorPanicValueTests, RuntimeErrorClassesTests, NilPanicHookTests,
       NestedUnhashableKeyTests. Go's test/recover2.go and maplinear.go match; interface/embed3.go also needs the
       promotion of an unexported method through an embed. -->
- SEAT claude/c3-conformance-4 — **More Go shapes convert.** A generic type over the empty interface
  (`type E[T any] interface{}`), which did not build, or was refused when written `type A[T any] any`; a type switch case
  on a struct over a type parameter (`case struct{ a, b T }:`); an alias, in a generic function, of a type that uses its
  parameters; methods named `_`; `append(s)` with no values on a defined slice type; a switch without a tag whose case is
  an interface; and `go f(p)` or `defer f(p)` where `p` is of a defined pointer, slice, map or channel type and the
  parameter is of the type under it.
  <!-- src/go2cs/typeNameResolution.go genericAliasTarget, convStructType.go, visitFuncDecl.go, visitSwitchStmt.go,
       convCallExpr.go; behavioral rows GenericEmptyInterface, GoTestProgramShapes. Found by Go's own test programs
       typeparam/issue50109b, issue47925b, typeswitch1, typeswitch2, blank, interface/fail, append, switch, chan/powser1
       and chan/powser2, all ten the same as Go now. -->
- SEAT claude/c3-iface-method-expr — **A method expression of a type written in place converts.**
  `interface{ m(string) }.m` was refused with "unresolved dynamic type", and `struct{ T }.m`, where the method comes from
  an embed, did not build (CS0123).
  <!-- src/go2cs/convSelectorExpr.go; behavioral row MethodExprInPlaceType. Go's test/method4.go, method7.go and
       typeparam/issue51521.go, all three the same as Go now. -->
- SEAT claude/c3-constant-operands — **Constants of different kinds in one expression build.** These did not: a constant past
  64 bits beside a smaller named one (`huge + one`), a mask past int64 in an `int64` slot, a shift by a complex constant
  (`x << (1 + 0i)`), a local constant named `iota`, `T(complex(re, im))` for a complex type parameter, and a deferred
  `println` of more than 16 constants.
  <!-- golib UntypedInt.cs; convBinaryExpr.go, untypedConstOperations.go, visitValueSpec.go, convCallExpr.go,
       goDeferConstArgs.go; behavioral row ConstantOperandKinds. Go's test/const.go, const8.go, intcvt.go, shift3.go,
       deferprint.go and typeparam/absdiff3.go, all six the same as Go now. -->
- SEAT claude/c3-bool-type-param — **Fixed: a value of a `~bool` type parameter compared with a constant gave the wrong
  answer.** With `type flag bool` and `func isTrue[T ~bool](v T) bool { return v == true }`, `isTrue(flag(true))` was false,
  and a `switch` over such a value took no case. The program built without a report. Conditions, `!`, `&&`, `||`,
  constants and conversions on such a parameter did not build; they convert now.
  <!-- src/go2cs/boolTypeParam.go; golib BoolToType, TypeToBool, IGoBoolWrapper; go2cs-gen InheritedTypeTemplate; behavioral
       row BoolTypeParam; the Known issues entry moved to Issues in older versions. Go's
       test/typeparam/issue54537.go is the same as Go now. -->
- SEAT claude/p1-order-and-address — **Fixed: a `:=` that reuses a variable could give a later expression its new
  value.** `x, y := next(), next()`, where `next` counts the reused `x` up, gave `2 2` for Go's `1 2`, and `x, a := 40, *p`
  with `p := &x` gave `a` the 40. The same holds for a pointer to a field of the variable, a slice of its array, `append`
  and `copy`, and inside a generic function. Such a statement now evaluates its whole right side before it stores
  ([Known issues](KnownIssues.md#with-go2cs-126111-or-earlier-a-define-that-reuses-a-variable-stores-too-early)).
  <!-- src/go2cs/assignStoreOrder.go; row AssignmentStoreOrder, TestAssignStoreOrderForms. C5's seats
       claude/c5-assign-deref-order and the one before it hold the first half. -->
- SEAT claude/p1-order-and-address — **Fixed: a store to a variable of a dot-imported package was lost.** `Count = 5`
  declared a new variable, and `p := &Count` pointed to a copy. Both reach the imported package's variable now, as
  `lib.Count` always did
  ([Known issues](KnownIssues.md#with-go2cs-126111-or-earlier-a-store-to-a-dot-imported-variable-is-lost)).
  <!-- src/go2cs/globalAddressOperations.go isBoxedVarOfOtherPackage and C5's claude/c5-dot-import-assign; row
       DotImportVariableAssign. -->
- SEAT claude/c3-embed-two — **Fixed: an interface call could reach the wrong one of two embedded values.** It needs a type
  embedded twice at different depths, once by pointer: `type near struct { *leaf; mid }` over `type mid struct { leaf }`,
  itself embedded as `*near`. A method of `leaf` that keeps its own pointer, called through an interface, then worked on
  the leaf inside `mid`, with no message. A call written on the struct was right. Also fixed: go2cs stopped on a file
  (GO2CS2008) in which a struct embeds another package's type and has a method with the name of that type's unexported
  method and fewer parameters.
  <!-- src/gen/go2cs-gen/ImplementGenerator.cs, src/go2cs/interfaceConversion.go. Behavioral rows EmbedAtTwoDepths,
       SealedRivalSignature. Found by Go's own ken/embed.go and interface/embed3. -->
- SEAT claude/r-tie-in-defined-type — **Fixed: a method Go says is ambiguous could be found and called through a type
  defined over a struct.** With `type Two struct{ A; B }`, both of which have `Decode`, and `type Over Two`, Go gives a
  struct that embeds `Over` beside another type with a `Decode` as deep no `Decode` at all. A type assertion on it was
  true, `reflect` counted the method, and a call ran the other type's. Embedding `Two` itself was already right.
  <!-- converter definedTypeTiedPromotions.go, go2cs-gen GoMethodHosts.RankedMethods and StructTypeTemplate; behavioral row
       PromotedForeignDepth (definedtie.go). R's random programs, COORD 20261222T195115Z. -->
- SEAT claude/r-field-of-defined-type — **Fixed: a method could be promoted over a field it ties with, where the field
  belongs to another package's type defined over a struct.** With `type Fields struct{ Decode int }` and
  `type Over Fields` in `lib`, Go gives `struct{ lib.Over; C }` no `Decode` method when `C` has one: the field is as
  deep. A type assertion on it was true and called C's. Two shapes that go2cs refused by name for the same reason convert.
  <!-- go2cs-gen StructTypeTemplate, DefinedOver; row PromotedForeignDepth (definedtie.go). R's random programs. -->
- SEAT claude/p5-test-host-init-threads — **Fixed: a module's converted tests no longer hang when a package's `init`
  function starts a goroutine of the package and waits for it.** The package initialized under a .NET lock that the
  goroutine needed, so the test run ended at its deadline with no results, as in nine packages of Prometheus's
  client library. A converted program was not affected.
  <!-- src/core/golib/builtin.PackageInit.cs initPackages; src/go2cs/testConversion.go writeTestHost,
       withProductionInit; converter test TestTestHostInitializesTheTestFilesImportsFirstRuns (packages waits and
       asks). github.com/prometheus/client_golang's own tests, 2026-12-22. -->
No changes yet.
- SEAT claude/r-sealed-two-depths — **A type assertion to another package's sealed interface finds more types.** With
  `lib.Sealed` declaring an unexported method, `v.(lib.Sealed)` read false for a struct that reaches the method twice, as
  `struct{ inner; lib.V }` does when `inner` embeds `lib.V` too, and for a pointer to a generic struct that embeds `lib.V`.
  **Also fixed: a struct kept its own unexported method only where it was the shallower.** With an unexported `seal` of
  your package below one embed and a `seal` that another package's type promotes below another, Go has both; the
  converted call did not compile, or failed with a `MissingMethodException`.
  <!-- converter sealedThroughEmbed.go; go2cs-gen ImplementGenerator (RegisterOpen) and StructTypeTemplate
       (ForeignMethodsBelow); rows SealedInterfaceThroughEmbed and UnexportedNameIdentity. R's proof run at 65e2f23e4c,
       programs p402 and p611. -->
- SEAT claude/r-paren-pointer — **Fixed: a pointer parameter in parentheses was taken as what it points at.** In
  `func f(p *T) { x := (p); x.n++ }`, `x` was a copy of the struct, and the write was lost with no error. `g((p))`,
  `return (p)` and `(p) == q` did not build (`CS1503`, `CS0029`, `CS0019`). hugo's `common/hugio` tests write `qt.New((t))`.
  <!-- converter parenPointerNames.go; row ParenthesizedPointer; TestAParenthesizedPointerNameEmitsAsThePlainOne. In
       1.26.11.1 too. -->
- SEAT claude/h-i116-promoted-method-source — **Fixed: under Native AOT, a type assertion could panic for a method that a
  generic struct promotes from an embedded field.** With `type cache[K comparable, V any] struct { sync.Mutex; … }`,
  `any(&c).(sync.Locker)` stopped with "cannot close method Lock"; a generic struct that embeds `time.Time` did so in
  `fmt.Println` and `json.Marshal`, and one that embeds an interface when another interface asked for its method. The JIT
  was right. 1.26.12.1 and earlier have it.
  <!-- go2cs-gen MethodSource (PromotedArms), MethodSet.Forwarders, ImplementGenerator.EmitPromotedMethodSources; golib
       IGoPromotedMethodSource; GenTests GoMethodSourceTests, GolibTests GenericMethodSourceTests; row
       EmbeddedGenericPromotion. Issue 159. -->
- SEAT claude/h-i66-header-over-bytes — **Fixed: on Windows, a program that watches files with fsnotify v1.5 to v1.9
  stopped at the first change.** It panicked with `slice header not committed`. fsnotify builds the file's name by
  storing the address of a byte into the header of a `[]uint16`, and go2cs refused a slice of one element type over an
  array of another. Such a slice now shares the array's memory, as in Go. fsnotify v1.10 already worked in 1.26.12.1.
  <!-- SEAT claude/h-i66-header-over-view adds the address of a field of a struct laid over the bytes, taken in a program that
       took no other of that buffer (PinnedRuns.RememberSource). golib SliceHeaderBox.OnHeaderStore; GolibTests HeaderWriteThroughTests, behavioral HeaderStoreCommits. With
       1.26.11.1 it stopped with another panic, and v1.10 too. Known issues: on-windows-fsnotify-v19-or-older-stops-at-its-first-event. -->
- SEAT claude/h-i118-aot-init-order — **Fixed: on Windows, a Native AOT program stopped at its start when an imported package
  made a callback while it initialized.** `syscall.NewCallback` panicked with "no native code for callback type" in an `init`
  function or a package variable's initializer; `modernc.org/libc` has one, so programs with `modernc.org/sqlite` were hit.
  On every platform, a Native AOT program now initializes its packages in Go's order before `main`, as on the JIT.
  1.26.12.1 and earlier have the defect; a program converted by 1.26.12.1 needs only the new packages.
  <!-- golib builtin.initLibrary, runProgramInit; row WindowsCallbackInInit; GolibTests InitProgramTests;
       TestSyscallNewCallbackNativeAot. Issue 161. -->
- SEAT claude/h-i117-generic-adapter-source — **Fixed: under Native AOT, an assertion to another package's interface with an
  unexported method could panic for a pointer to a generic struct.** With `type box[T any] struct { lib.V; value T }`,
  `any(&box[string]{}).(lib.Sealed)` stopped with "holds no compiled code for the types this operation needs". The JIT was
  right. 1.26.12.1 and earlier have it.
  <!-- golib IGoPointerAdapterSource, AdapterRegistry.TryCloseAdapter; go2cs-gen ImplementGenerator
       (EmitPointerAdapterSources); GenTests OpenMarkerAdapterTests, GolibTests OpenAdapterSourceTests; row
       SealedInterfaceThroughEmbed. Issue 160. -->
- SEAT claude/h-j416-callback-pointer — **Fixed: a Windows callback that takes a pointer got a wrong one.** A func given to
  `syscall.NewCallback` (or `windows.NewCallback`) with a `*T` or `unsafe.Pointer` parameter could read it as `nil`, and any
  other use of it ended the program. 1.26.12.1 and earlier have it. A parameter that cannot be made, such as a pointer to an
  array, is now refused by name.
  <!-- syscall_windows_callback_impl.cs GoCallbackPointer; go2cs-gen NewCallbackShapeGenerator; row WindowsNewCallback,
       GolibTests CallbackPointerRefusalTests, GenTests NewCallbackShapeGeneratorTests. J416. -->
- SEAT claude/h-i50-default-goroot — **`-trimpath=false` also records the Go installation, as an untrimmed `go build`
  does.** `runtime.GOROOT()` in such a program returned an empty string without a `GOROOT` variable, and on Windows
  `time.LoadLocation` found no zone. It now returns the installation the program was converted with, and the zone file is
  found there. The default is unchanged: it records no directory of your machine, as `go build -trimpath` does.
  <!-- src/go2cs/defaultGorootStamp.go, src/core/golib/GoDefaultGorootAttribute.cs, runtime/goenvs_impl.cs GoLinkTimeRoot;
       TestOnlyAnUntrimmedConversionRecordsItsGoroot. COORD 20261226T195620Z (issue 93, choice A). -->
- SEAT claude/h-j445-embed-field-box — **Fixed: under Native AOT, decoding JSON could panic for a type defined over a struct
  with an embedded struct.** The usual `UnmarshalJSON` that decodes into `type Alias Event` stopped with "a pointer to the
  field Meta of main.Alias needs an accessor generated at run time" where `Event` embeds `Meta`. The JIT was right.
  1.26.12.2 and earlier have it.
  <!-- go2cs-gen InheritedTypeTemplate (HasFieldReference), TypeGenerator's foreign arm; GenTests DefinedTypeOverEmbedTests;
       row AotDecodeStructValues, groups 18 and 19. Issue 195. -->
- SEAT claude/h-i119-escape-registry — **Fixed: under Native AOT, a decode in a generic function, `reflect.New` and
  json-iterator could panic for a slice, map or array of your own type.** `decode[page](s)` with `var v T` and
  `json.Unmarshal(data, &v)` inside stopped with "holds no compiled code for the types this operation needs". The JIT was
  right. 1.26.12.1 and earlier have it. Left open: a generic function of another package that writes the slice, map or array
  over its type parameter itself.
  <!-- P6's claude/p6-escape-registry-2 on master: go2cs-gen EscapeRegistryGenerator, GenericCalls, GeneratedSignatures;
       GenTests EscapeRegistryGeneratorTests. Part of issue 162. -->
- SEAT claude/i9-shared-box-code — **Native AOT programs hold less repeated code.** golib's generic classes held helpers that
  did not depend on their type, and Native AOT compiles a method of a generic class once for each type argument: about 1,600
  copies of each in a program of some size. Each is now in the program once, which takes 12.5 MB out of the README's first
  program on Windows. The other fixes of this release add 11 MB to it, so it stays at the size it has with 1.26.12.2: 270 MB,
  against 271 MB.
  <!-- golib PointerHelpers, FieldRefBox, InterfaceHeaderBox, SliceHelpers, MapHelpers and others, all in namespace go.golib;
       GolibTests GenericSharedCodeTests. win-x64, packages whole: 282,663,936 -> 270,136,320 bytes on C1's union 287be44dd1;
       master with claude/i9-trimmable-packages-merge 271,438,848. J510. -->
