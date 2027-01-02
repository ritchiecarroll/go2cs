# Source Generators

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#source-generators)
Several Go semantics cannot be written directly in C#, so the converter emits compact, attributed partial declarations and lets a set of Roslyn source generators (`src/gen/go2cs-gen/`, referenced as an analyzer by every converted project) synthesize the rest at compile time. This keeps the visible converted code close to the Go original. The principal generators and attributes:

* **`TypeGenerator`** — driven by a converted type declaration: a `partial` struct, class or interface declared in a package class, with its definition, when it has one, in the comment after its name. Emits the body of a converted type: a struct's members and equality, a named numeric/slice/array/map/channel type's wrapper and operators (see [Named Numeric Types and Constant Contexts](named-numeric-types.md#named-numeric-types-and-constant-contexts) and [Slices and Arrays](slices-and-arrays.md#slices-and-arrays)), and struct-embedding field/method promotion. For a value type it also writes generated parts that re-open
  the type at its own type parameters (`partial struct Pair<K, V> : …`) for golib's reflection: golib's
  `IGoMethodSource` on a generic value type with Go methods, each method closed over the type's own
  parameters by compiled code (`MethodSource.cs`; `ImplementGenerator` adds `IGoPromotedMethodSource` for those an embedded interface promotes), and `IGoMethodSet` on a value type with exported Go methods,
  the compiled method funcs and method values reflect hands out (`MethodSet.cs`). On a non-generic type's
  generated `ToString` it writes a `[DynamicDependency]` per Go method (`MethodSetKeep.cs`), so a fully
  trimmed publish keeps the methods golib's method-set scan reads. See
  [Interfaces](interfaces.md#every-eligible-interface-carries-runtime-duck-typing-shells--the-sole-resolver-of-a-structural-assert).
* **`ImplementGenerator`** — wires up Go's duck-typed [interfaces](interfaces.md#interfaces): finds the concrete types that satisfy each `partial interface` and emits the implementation glue and implicit conversions.
* **`RecvGenerator`** — emits pointer-receiver overloads for methods whose receiver is `this ref T`, so each is also callable through the pointer/box form. A **variadic** method keeps its `params` in the generated overload: cryptobyte's `func (b *Builder) add(bytes ...byte)` emits the value form `add(this ref Builder b, params variadic<byte> bytesʗp)` (`params Span<byte>` before the `variadic<T>` pack), and a `ж<Builder>` overload with a bare `variadic<byte>` could not bind a call passing individual elements through a box (`c.add(0xff)`, `c` a `ж<Builder>` closure parameter), which would fall back to the ref-receiver value method — CS1929. `GetMethodInfo` preserves the `params` modifier (the Go variadic is always the last, non-receiver parameter, so it never lands on the `this ж<T>` receiver). Guarded by `VariadicBoxReceiver` (a `*sink` with `add(bytes ...byte)` called on a box — via a closure and directly — with zero, one, several, and spread arguments, values vs Go). It also gives each Go **value** method `M(this T v, …)` of a converted package a box twin, `M(this ж<T> Ꮡv, …)`, that copies the pointee and calls `M` on the copy, so a call through a pointer reads `p.M()` as Go writes it; a hand-owned package, a receiver type another assembly declares, and a method whose twin is already declared get none ([the call](implicit-dereferencing.md#implicit-pointer-dereferencing); guarded by GenTests' `ValueReceiverBoxTwinTests`).
* **`ImplicitConvGenerator`** — emits the implicit conversion operators that let a [named type](type-aliasing.md#type-definitions) and its underlying types be used interchangeably.
* **`StrGenerator`** — driven by an `sstring` parameter. For an [sstring twin](strings.md#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind), emits the `@string` overload that forwards to the `sstring` member under `[OverloadResolutionPriority(-1)]`, and for a package-level function the canonical value delegate `<Name>ᶠ`. Types are rendered fully qualified from the symbols, because the converted file's `using` aliases are not in scope in a generated file.
* **`PartialStubGenerator`** — emits a throwing `partial` implementation for any bodyless `partial` method that has no other implementing part (e.g. assembly/cgo functions with no convertible body), while leaving real hand-written companion implementations untouched. A *classic* partial (no accessibility keyword, a `void` return, no `out` parameter) is left to the compiler, which erases an unimplemented one together with its calls: that is the shape a hand-written hook uses when only some targets implement it, and the converter never emits it.
* **`LiteralInterceptorGenerator`** — boxes a bare C# string literal the converter passes to an `any` slot as the Go string it is. For each such call it emits a file-local [interceptor](strings.md#a-literal-in-an-any-slot-is-a-plain-c-literal-too-and-go2cs-gen-boxes-it-as-a-go-string) that writes a cached, pre-boxed `@string` into the slot and calls the original method; a call it cannot intercept is `GO2CS0005`, and an overload that captured the literal is `GO2CS0006`. It runs on the same input compilation as the other generators, so it cannot see their output: it resolves a call whose other arguments use generated members from its one-member method group, and the converter writes the cast `(@string)"…"` (in hoist mode, a pre-boxed field) where the receiver or the bound overload is itself generated.
* **`NoInliningPartialGenerator`** — the other direction: for a `partial` method that HAS a body and no declaring part, emits the declaring part carrying `[MethodImpl(MethodImplOptions.NoInlining)]`. This is how the converter's no-inline mark reaches a declared method; see [The no-inline mark rides a generated declaring part](#the-no-inline-mark-rides-a-generated-declaring-part).
* **`MemberRecordGenerator`** — reads the comments converted code writes for a Go fact about a member (an
  embedded field, a struct tag, an array length; see
  [Marker comments](#marker-comments-what-converted-code-carries-instead-of-an-attribute)) and writes each as a
  `[GoMemberRecord]` on a generated partial of the member's type, which golib's reflection bridge reads back.
* **`ChanDirSigGenerator`** — for every method whose signature carries a directional channel, writes a
  `[GoSigChanDir]` on a generated partial of the method's type, so `reflect` recovers the direction the C#
  signature drops. A pointer-receiver method gets a second entry keyed on `ж<T>`, the receiver of the overload
  `RecvGenerator` adds. A `MemberRecordGenerator` record of a method's array lengths names both forms as well.

  A record names its method by the C# parameter types, and an attribute argument cannot name a type parameter, so the
  receiver of `func (t *two[V]) next(c chan<- V)` is only `typeof(ж<>)` there. Go allows a second generic type of the
  package a pointer method of the same name, whose key is then the same. In that case alone the record also states what
  the box holds, and golib matches it too (`GoReflect.SignatureMatches`):

  <!-- illustration: not converter output -->
  ```csharp
  [GoSigChanDir("next", new Type?[] { typeof(ж<>), typeof(channel<>) }, …, Receiver = typeof(main_package.two<>))]
  ```

  So `reflect.Type.Method(i).Type` has each method's own channel directions and array lengths. Guard:
  `GenericReceiversSameMethod`.
* **`ConstraintProxyGenerator`** — publishes the generic constraint proxy (`жLesser<E>`) of every
  self-referential constraint interface a package declares (`where T : Lesser<T>`), driven by the constraint
  clauses alone; see [Generic Constraints](generic-constraints.md#a-self-referential-generic-method-set-constraint-uses-a-box-wrapping-proxy-as-the-type-argument).
* **`FieldAccessGenerator`** — for every struct type a `[GoFieldAccess(…)]` record lists (a package's
  `package_info.cs` holds one assembly record per type), emits a `ref` field property on `ж<T>`, so a field
  reached through a pointer reads and writes as Go spells it, `p.f`, at its Go offset over native memory, and
  beside it a `ж<F>` address property, so `&p.f` reads `p.Ꮡf`, over the field's one accessor token `T.Ꮡf‿` that
  the type generator emits on the struct; see
  [Implicit Pointer Dereferencing](implicit-dereferencing.md#implicit-pointer-dereferencing) and
  [Pointers](pointers.md#a-field-reached-through-a-pointer-reinterpreted-from-unsafepointer-reads-at-its-go-offset--the-field-property).
* **`EscapeRegistryGenerator`** — registers, per package class, golib's operations for every closed container the
  compilation converts to an interface or reaches from a value it converts, so `reflect` reaches a container's
  operations through a registry rather than through code on the generic container. Beside each it names the
  types a library builds from it with `reflect.SliceOf`, `ArrayOf` and `MapOf`: from `[]T` or `[N]T` the array and the
  slice, from `map[K]V` the types `[]K`, `[]V` and `map[K]struct{}`; only Native AOT runs that part. The same walk registers the
  variadic func signatures that can reach `reflect`, whose `Call` and `MakeFunc` trampolines golib keeps
  ([Manually-Converted Declarations](manual-conversions.md#variadic-call-and-makefunc-under-native-aot)).
* **`FuncMethodSourceGenerator`** — writes the `IGoMethodSource` of a generic func type with Go methods as a class beside
  its delegate, which can carry no table itself. `EscapeRegistryGenerator` registers it for each instantiation that a
  package converts to an interface ([Interfaces](interfaces.md#every-eligible-interface-carries-runtime-duck-typing-shells--the-sole-resolver-of-a-structural-assert)).
* **`NativeArrayOpenerGenerator`** — registers golib's native array openers for exactly the element types the
  compilation spells where code reaches a native array by an element type it holds only at run time: a foreign
  `*[N]*E` and the window over a native struct's `[N]X` field. An element nothing registered is a Go panic that
  names it, under the JIT as under Native AOT.
* **`LazyHolderGenerator`** — completes a Go package var that is built on its first read. The converter writes
  the var's declaration inside a holder class named for it,
  `[GoLazy] partial class lazyᴛX { internal static T X = …; }`;
  the generator gives the package class the var's `ref` accessor under its Go name
  (`internal static ref T X => ref lazyᴛX.X;`), or the box's accessor (`ᏑX`) for a var whose address is taken,
  so every use site reads as it does for an eager var. A holder that does not hold exactly one such field is
  `GO2CS0009`. See
  [A pure-data var is built on its first read](variable-initialization-order.md#a-pure-data-var-is-built-on-its-first-read-never-in-the-static-constructor).
* **`RuntimeInitHookGenerator`** — for a converted EXECUTABLE that references the converted `runtime` package,
  writes one module initializer that installs golib's `CrashReport.RuntimeInitializer`. A crash report that
  finds no traceback renderer runs it to initialize `runtime`, so a program that imports nothing still prints
  Go's `goroutine 1 [running]:` traceback, and a program that never crashes never loads `runtime` for it
  under the JIT.
* **`MainEntryGenerator`** — for a converted EXECUTABLE whose `main_package` declares Go's `main`, writes the C#
  entry point `Main() => MainThread.Run(main)`, which runs `main` as the main goroutine on a thread reserving Go's
  1 GB of stack. Nothing is written when the program already declares an entry point, as the converted-test host
  does; see [`main` keeps its name, and the entry point is generated](package-conversion.md#main-keeps-its-name-and-the-entry-point-is-generated).

`TypeGenerator`, `ImplementGenerator`, `EscapeRegistryGenerator` and `NativeArrayOpenerGenerator` also fill golib
registries that code finds at run time, and none of them fills its registry at startup; see
[Run-time registrations wait for the first lookup that misses](#run-time-registrations-wait-for-the-first-lookup-that-misses).
The same assembly ships five analyzers, which report and generate nothing: `StringLiteralBindingAnalyzer`
([`GO2CS0004`](../DiagnosticCodes.md)), `StackAppendBufferAnalyzer` ([`GO2CS0007`](../DiagnosticCodes.md)),
`RefusalDowngradedAnalyzer` ([`GO2CS0011`](../DiagnosticCodes.md)), `MethodLimitAnalyzer`
([`GO2CS0012`](../DiagnosticCodes.md)) and `MethodHolderNameAnalyzer` ([`GO2CS0013`](../DiagnosticCodes.md)).
<!-- The list is every class under src/gen/go2cs-gen declared `[Generator]`: nineteen at C46 (2026-11-11), whose MainEntryGenerator is one;
     BoundedGoroutineInterceptorGenerator and ExtensionHostListGenerator are not yet listed above. Sixteen at 3e3f18925a (fourteen
     at b335356d6; grep for `^\[Generator`); the analyzers are the classes declared
     `[DiagnosticAnalyzer(LanguageNames.CSharp)]`: five at the merge of batch 286 into the method-holder cut
     (2026-11-12), MethodHolderNameAnalyzer the newest; the page said two while MethodLimitAnalyzer and
     RefusalDowngradedAnalyzer already stood beside them. -->

What the generators read is, for the most part, the code itself: where a type is declared, a receiver's `ref`, a parameter's type, and a few short comments written in Go's own spelling. [Marker comments: what converted code carries instead of an attribute](#marker-comments-what-converted-code-carries-instead-of-an-attribute) lists each of them and the attributes that remain. The records a package keeps out of view are classified in [Extended attributes: what stays on the declaration and what moves](#extended-attributes-what-stays-on-the-declaration-and-what-moves).

**A defined type over a NAMED type passes the underlying's name to the wrapper template, never as a
kind.** `type MyBool bool` and `type winlibcall libcall` reach `InheritedTypeTemplate` with the
underlying's name as its `TypeClass`, and that name is read (the `bool` arm prints Go's lowercase
`true`). The template's KIND arms key on six values the kind arms set themselves — `Array`, `Slice`,
`Map`, `Channel`, `Pointer`, `Numeric` — so a user type spelled exactly one of them took that kind's
template: mapstructure's tests declare `type MapCopy Map` over a struct named `Map`, which generated
`IDictionary` members over a struct. `NamedUnderlyingTypeClass` re-keys only those six names, so such
a wrapper generates exactly as one over any other name. (Guarded by GenTests'
`KindNamedUnderlyingTests`, which compares each of the six with a wrapper over `Plain`.)

**A generator's view of ACCESSIBILITY is provisional — its own output is what supplies the access modifier.**<!-- 2026-07-25 --> The converter emits a Go type as a bare `partial interface X` (or `partial struct X`) nested in the package class and leaves the access modifier to `TypeGenerator`, which derives it from the Go export convention (`GetScope` — `public` for an exported name, `internal` otherwise; an explicit modifier on the converter's part wins). A C# nested type with no modifier is **private**, so without another part carrying a modifier the declaration is private — accessible from inside its own package class and *inaccessible from any other class in the assembly*. A generator cannot see its own output, so a semantic query that crosses package classes sees the provisional accessibility, not the real one.

The shape is a test package and its production package compiled into ONE assembly as two classes (the recompile test-project model), as with io's external test package: `io_test.closer : io.Closer` and `io_test.testMultiWriter_sink : io.Writer` would bind their base to an `IErrorTypeSymbol` (`CandidateReason.Inaccessible`, candidate `go.io_package.Closer/Interface/Private`) with **zero members**, so every method the base contributes would silently vanish from the generated interface shell and adapters — while the FINAL compilation, which does have the generated `public partial interface Closer`, still demands them (`CS0535` across `Δcloser<T>`, `ΔcloserᴛObj`, `PipeReaderжcloser`, `PipeWriterжcloser`, `ΔtestMultiWriter_sink<T>` and `bytes_BufferжtestMultiWriter_sink`). The same `io.Closer` resolves normally as a base of `io.ReadCloser` *inside* `io_package`, and `fmt.Stringer` resolves normally from a referenced assembly (already `public` in metadata), which makes the failure look spelling-related. It is not: writing the base `global::go.io_package.Closer` fails identically.<!-- io's external test package was the first corpus shape to hit it (2026-07-25): four distinct CS0535, six sites. -->

`Common.GetAllBaseInterfaces` replaces the raw `AllInterfaces` walk in `InterfaceDeclarationSyntaxExtensions.GetInterfaceMethods` and in both of `ImplementGenerator`'s method-collection paths. It recovers an `Inaccessible` base from the error symbol's `CandidateSymbols` when the candidate is an interface declared in **this compilation's assembly**, and folds in that recovered base's own transitive bases (`AllInterfaces` cannot traverse through an error symbol). The recovery is sound rather than a bypass: the generator is about to declare that very type `public` or `internal`, both reachable from anywhere in the assembly. A genuinely inaccessible *foreign* type keeps its error symbol.

The deeper remedy — the converter stating the access modifier in source itself, so the pre-generation source stops understating it — removes the whole class of provisional-accessibility blind spots. Writing that modifier onto the *inline* converted type declaration would coarsen the Go-shaped declaration the converter works to keep readable, so the converter writes it in `package_info.cs` instead (next section). (No behavioral guard is possible for this row: one behavioral project is one Go package is one C# assembly, so two package classes never share an assembly there. The reproducer is the `-tests` pipeline on `io`.)<!-- gated at the time by the full behavioral suite, the full corpus build, and the bytes/strings/encoding/binary/strconv pipeline canaries at their banked counts -->

## `package_info.cs`'s `TypeAccessibility` section pins each type's accessibility IN SOURCE

The blind spot above is closed at the root without touching a converted `.cs`:<!-- 2026-07-25 --> `package_info.cs` carries a **`TypeAccessibility`** section, emitted **inside the package class body** (its entries are type declarations, and the types they name are nested in that class), carrying one condensed single-line partial declaration per converter-emitted converted type:

<!-- source: src/core/io/package_info.cs:108-166 (an excerpt of the section) -->
```csharp
[GoPackage("io")]
public static partial class io_package
{
    …
    // <TypeAccessibility>
    internal partial struct discard {}
    …
    internal partial struct nopCloser {}
    …
    public partial interface Closer {}
    …
    public partial interface Reader {}
    …
    public partial struct LimitedReader {}
    …
    [GoBoxViews] public partial struct PipeReader {}
    …
    // </TypeAccessibility>
…
}
```

C# lets a partial type carry its access modifier on any **one** of its parts, so the inline `partial interface Closer` stays bare and Go-shaped while this part fixes the accessibility — and it is fixed in **source**, so a generator's semantic query across package classes sees `public`/`internal` instead of the provisional `private`. The section carries its own explanatory prose in the style of the file's other sections; a package info file written before the section existed has the prose and markers inserted on the next conversion (`ensureTypeAccessibilitySection`), so no migration step is needed. A stub may also carry `[GoBoxViews]` in front of its declaration, as `PipeReader` does here: the converter stamps an own type that the package's compiled code takes field views of, an address `&p.f` or a box-form view. Reading or writing a field through a pointer is not a view. That type's boxes are then slotted for views from their first mint, and the stamp rides the existing line, so no position moves.

Details that make it a pure relocation of the modifier rather than a change of it:

* **The rule is `TypeGenerator`'s, mirrored exactly.** `recordTypeAccessibility` uses the explicit modifier the converter emitted inline (the publicization pre-pass's `public`) when there is one, and otherwise `generatedTypeScope`, a Go-side mirror of `Common.GetScope`. Deliberately **not** `getAccess`: `GetScope` reads the C# identifier verbatim, so a `Δ` collision-rename (a Greek capital) reads as exported where `getAccess` strips the prefix first. Mirroring the generator is what keeps the corpus's effective accessibility byte-for-byte unchanged and avoids `CS0262` between the two parts.
* **Generic types repeat the type-parameter list, never the constraints** (`internal partial struct entry<K, V> {}`) — a partial declaration may leave constraints to another part. An arity-0 *constraint* interface repeats the CRTP `<ΔT>` marker list the inline declaration carries.
* **Every partial-emitting kind is covered:** struct (defined struct, map, channel, slice/array, defined-over-selector), class (named pointer types), interface. A named **func** type is emitted as a C# `delegate`, which is not partial and already carries its own modifier, so it has no entry.
* **Hand-owned files are deliberately excluded.** A file whose destination `.cs` carries `[module: go.GoManualConversion]` has its converter output redirected to the non-compiled `.cs.auto` sibling, so the declarations that actually compile are the author's — their kind, name and modifier are the author's to choose, and a generated entry could contradict them (`CS0261`/`CS0262`) or conjure a phantom empty type. Across the corpus that leaves a handful of marked files that declare converted types (mostly `runtime/runtime2.cs`), and among them the interface `sync.Locker` in the hand-rewritten `sync/mutex.cs`. Such a declaration is why **`Common.GetAllBaseInterfaces`'s `Inaccessible` recovery is kept**: it is a narrow backstop for hand-owned declarations, not the primary mechanism. Writing the modifier explicitly on a hand-owned declaration removes the need for it there.
* **Test variants get the same treatment, split by owning class.** Under the recompile test model the production entries reach `package_test_info.cs` through the verbatim seed from `package_info.cs`, the internal variant's test-local types merge into that same (production-class) section, and the **external** variant's types — which live in `<pkg>_test_package` — go to `package_info_external_test.cs`, whose first and only class is the test class. `writeExternalVariantMetadata` clears the accessibility set before writing `package_test_info.cs` so a test-class type can never land in the production class, and the unit is written whenever the external variant declares types, not only when it records test-anchored `GoImplement`/`GoImplicitConv` attributes. Under ordinary reference the test class is the anchor; under white-box reference the external test class is preferred, with the internal bridge used when no external variant exists.
* **The generator still writes the modifier on its own part** — the section is a third part with the *same* modifier, which C# accepts. Removing it is not safe while the section deliberately does not cover hand-owned declarations: those parts would become `private`.
* **Generator-side consequence:** a converted type has two converter-written parts, so any lookup that resolves a type by **name** through the syntax trees can land on either. `Compilation.FindStructDeclaration` and `ImplicitConvGenerator.GetStructDeclaration` — both of which go on to read members or the definition comment — prefer the converter's own declaration (`Common.IsGoTypeDefinition`), falling back to first-match. Without that, syntax-tree order (i.e. compile-item order, where `package_info.cs` can sort ahead of the package sources)<!-- in roughly half the corpus at the time --> would silently decide.

Measured, with a positive control (the `-tests` pipeline on `io`, whose `CS0535` cluster is the reproducer): recovery **on** + section on → 0 `CS0535`; recovery **neutered** + section on → 0; recovery neutered + section **off** → the cluster returns.<!-- Gates at the change: the full behavioral suite across all four phases with every main .cs golden byte-identical (the churn was every package_info.cs, additions only); a seeded full reconvert (every .cs.auto written, no marked file clobbered) + overlay + full corpus build with 0 errors; converter go test and GenTests green; pipeline canaries at their banked counts. --><!-- At the change (2026-07-25): behavioral 490/490 (460 output-compared, 30 skipped); seeded 305-package reconvert, 14/14 .cs.auto; canaries errors 61, encoding/csv 71, io/fs 18, bytes 81 with 7 disclosed. -->

## Extended attributes: what stays on the declaration and what moves

The converted type declaration is the line a reader of converted code actually reads, so every *other* attribute stamped on it is machinery competing with the Go original for that reader's attention. `package_info.cs` already exists to hold per-type records out of view, and the `TypeAccessibility` section above holds the access modifier there. **A stamp can follow it whenever its consumer reads the attribute off the TYPE rather than off a particular declaration** — C# unions the attributes of every part of a partial type, so which part carries one is invisible to runtime reflection and to any generator that resolves the symbol.

That single criterion classifies the whole surface. Apart from the no-inline mark, which a declared method carries as the word `partial` ([below](#the-no-inline-mark-rides-a-generated-declaring-part)) and a func literal as `[MethodImpl(MethodImplOptions.NoInlining)]`, and the explicit layout of a struct with a zero-size field (`[StructLayout]`/`[FieldOffset]`), the converter stamps nothing from the BCL. The type's own definition, a receiver, a struct tag, an embedded field and an array length are not attributes at all ([Marker comments](#marker-comments-what-converted-code-carries-instead-of-an-attribute)), so the attributes a package records out of view are the ones below; [What stays an attribute, and why](#what-stays-an-attribute-and-why) lists the few still written inline:

| Stamp | Lands on | Consumer | Verdict |
|---|---|---|---|
| `[GoValueClone("f1", "f2")]` | struct | `TypeGenerator`, reading field names to emit `Clone()` | **Moved** |
| `[GoLocalName("Point")]` | struct (lifted function-local named type) | golib's reflection bridge, `GoReflect.TypeNaming` | **Moved** |
| `[GoMemberRecord("E", GoMemberFact.Descriptor, typeof(efaceᴅ))]` | struct, in `package_info.cs` | golib's reflection bridge | **Moved** — it was a `[GoDescriptorType]` on the field; the record names the field and its carrier, and the carrier is declared in the same section |
| `[GoInit]` | **method** | the **C# compiler** — it is a `using` alias for `ModuleInitializerAttribute` | **Must stay** — the compiler requires it on the method it initializes with |
| `[GoPackage]`, `[GoImplement<T,I>]`, `[GoImplicitConv<S,T>]`, `[GoTypeAlias]`, `[GoSStringTwin]` | package class / assembly | generators, runtime, and the converter's own next run | **Already there** — these are emitted into `package_info.cs` and never touched a mainline declaration |
| `[GoManualConversion]`, `[GoRequiresUnsafe]` | module | the converter | **Already off** — hand-written, module-scoped |
| `[GoInterfaceShell]`, `[GoTwinForwarder]`, `[GoReflectCompanion]` | interface / lambda / field | golib | **Not converter-emitted** — the first two written by the generators (`[GoTwinForwarder]` by `StrGenerator`, on a twin delegate's lambda), the last by hand |

So the movable set is `[GoValueClone]` and `[GoLocalName]`, and both are recorded in `package_info.cs`.
`[GoValueClone("intbuf")] partial struct fmt {` reads `partial struct fmt {`, with the record in `package_info.cs`
carrying the rest:

<!-- source: src/tests/Behavioral/NestedFixedArrays/package_info.cs:67-71 -->
```csharp
    // <TypeAccessibility>
    [GoValueClone("grid")] internal partial struct holder {}
    [GoValueClone("b")] internal partial struct inner {}
    internal partial struct row {}
    // </TypeAccessibility>
```

Mechanics worth knowing:

* **The attributes and the access modifier travel together, by construction.** `recordTypeAccessibility` takes the stamps as an argument and returns what the caller must still write inline — empty when the record absorbed them. So the one path that writes **no** record keeps the stamps on the declaration and cannot lose them: a hand-owned file (whose emission goes to the non-compiled `.cs.auto` review sibling). A `-tests` bridge unit, whose metadata anchor can be a different test class, writes them on attribute-only partials with no modifier in its own metadata unit, `package_info_internal_test.cs`, for example `[GoLocalName("Inner")] partial interface TestLocalEmbeddedInterface_Inner {}`. A hand-written conversion therefore still stamps `[GoValueClone]` inline, and it still works.
* **`TypeGenerator` reads the stamp across every partial declaration**, starting with the one its receiver matched and continuing through the symbol's other `DeclaringSyntaxReferences`. That is what makes both placements equivalent rather than one replacing the other. The match itself stays syntactic, as it is for every attribute this generator reads.
* **The section sorts on the DECLARATION, not the line.** `typeAccessibilityKey` strips the attribute prefix before comparing, so a stamped entry keeps the place its accessibility/kind/name earns instead of being pulled into a leading block by its `[`. Sorting the raw line is legal but scrambles a section whose whole value is being readable at a glance.
* **Not a semantic change anywhere.** The relocation moves *where the attribute is written*, exactly as the `TypeAccessibility` section moved where the modifier is written. Nothing observes a difference: the generated `Clone()` is identical, and `GoReflect`'s `%T` output is identical.


## Marker comments: what converted code carries instead of an attribute

Converted code carries very few attributes. Where C# needs a fact that Go's syntax states without a keyword,
the converter puts that fact in one of two places a Go reader already looks:

- **In the signature.** A pointer receiver is `this ref T`. A string-twin function takes an `sstring`. A Go type
  is a type declared in the package class. Nothing is added to say so twice.
- **In a short comment written the way Go writes it.** An embedded field, a struct tag, an array length and a
  defined type's underlying type each become a comment beside the declaration they describe.

At build time the go2cs source generators read the signature or the comment and write the attribute form into
a generated part of the same type. The runtime and reflection read that generated part. The converted file
stays the code a person reads; the attributes live where nobody has to.

| Go | Converted C# | What carries the fact |
|---|---|---|
| `func (b *Reader) Read(p []byte)` | `Read(this ref Reader b, slice<byte> p)` | the `ref` on the receiver |
| `type Scanner struct { … }` | `partial struct Scanner {` | its place in the package class |
| `type Duration int64` | `partial struct Duration /*num:int64*/;` | the comment after the name |
| `struct { io.Reader }` (an embedded interface) | `/*embed*/ public Reader Reader;` | the comment before the field |
| ``Method string `json:"method"` `` | ``public @string Method; /*`json:"method"`*/`` | the comment after the field |
| `func hash(b [32]byte)` | `hash(/*[32]*/ array<byte> b)` | the comment before the type |
| `func DecodeRuneInString(s string)` | `DecodeRuneInString(sstring s)` | the `sstring` parameter |
| `type AssignD <-chan bool` | `partial struct AssignD /*<-chan bool*/;` | the direction, in the comment after the name |
| `m map[[2]string][3]int` | `internal /*[3]*/ map</*[2]*/ array<@string>, array<nint>> m;` | a second comment, before the key type |
| a function under `//go:linkname` | `/*linkname*/ internal static partial void registerLoadFromEmbeddedTZData(…) {` | the comment before the declaration |

### What each one carries, and why a Go reader does not need it

**A pointer receiver is `this ref T`.** Go's `func (b *Reader)` becomes an extension method whose receiver is
passed by reference, and a value receiver `func (d Duration)` becomes `this Duration d`. In a library the
method's body is `Read⁔`, in the package class, with the receiver as its first parameter (`/*this*/ ref Reader b`),
and the extension method is its one-line forwarder in `package_info.cs`
([Functions and Methods](../ConversionStrategies.md#functions-and-methods)). The `ref` is the whole
fact: it is what lets the method change the caller's value, as Go's pointer receiver does. From the forwarder's
`this ref` the generator writes the overload that takes a pointer (`ж<Reader>`), and the runtime decides which
methods belong to `Reader` and which to `*Reader`. A Go reader sees a receiver and whether it is a pointer, which
is what the Go line showed.

<!-- source: src/core/bufio/bufio.cs:218 -->
```csharp
internal static (nint n, error err) Read⁔(/*this*/ ref Reader b, slice<byte> p) {
```
<!-- source: src/core/bufio/package_info.cs:132 -->
```csharp
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Read(this ref Reader b, slice<byte> p) => bufio_package.Read⁔(ref b, p);
```

**A Go type needs no mark.** Every struct and interface the converter declares inside a package class is a Go
type, so the declaration is just `partial struct Scanner {`. The generator completes it (its constructor,
equality, promoted members) and marks its own generated part, so reflection reports a defined Go type.

**A defined type states its underlying type after its name.** `type Duration int64` has no body in C#; the
generator builds one from the comment. `num:int64` says "a number over `int64`", and the other forms name a
slice, a map, a channel, a pointer or another named type the same way. If the comment is deleted the type loses
its arithmetic and conversions, and the build fails rather than running wrong.

<!-- source: src/core/time/time.cs:935 -->
```csharp
partial struct Duration /*num:int64*/;
```

**An embedded field says `/*embed*/`.** Go embeds a field by leaving out its name; C# needs the name, and a
Go field may share its type's name without being embedded, so the name alone cannot say it. The comment does,
on an embedded interface, an embedded predeclared type, and a pointer to one. Promotion of the embedded
type's methods, and `reflect`'s `Anonymous`, follow from it. An embedded struct value needs no comment: it is
a `partial ref` property (`public partial ref Inner Inner { get; }`).

<!-- source: src/go2cs/testdata/markercomments/main.cs:41-42 -->
```csharp
    /*embed*/ public Reader Reader;
    /*embed*/ internal nint @int;
```

**A struct tag keeps Go's spelling, at the end of the field's line.** The tag sits where Go puts it and reads
as Go wrote it, backquotes included. `encoding/json` and every other package that reads tags through `reflect`
receives the same string. A tag that a comment cannot hold as written uses Go's quoted spelling instead: one
that contains a backquote, a `*/`, or any character Go does not count as printable (a tab, or U+2028), or that
is not valid UTF-8. Inside the quoted spelling a `*/` is written `*\x2f`, so the tag cannot end the comment
early. A grouped declaration carries the tag once, as Go does.

<!-- source: src/go2cs/testdata/markercomments/main.cs:46-50 -->
```csharp
    public @string Plain; /*`json:"plain"`*/
    public nint Grouped, Pair; /*`json:"g"`*/
    …
    public @string Quoted; /*"a:\"`b`\""*/
```

**An array length is Go's own prefix, before the type.** C# has no fixed-length array type, so `[32]byte`
becomes `array<byte>` and the length would be lost. The comment `/*[32]*/` keeps it, written as Go's array
prefix, on a parameter, on a field, on a map's key type argument, and on a defined type whose inner lengths
its definition does not spell. Nested arrays list each length in order. A field whose slice, array or channel
holds such a map writes its key's lengths before that map's key type argument too
(`slice<map</*[2]*/ array<nint>, bool>> F;`), and the generator records them as the field's key dims.

<!-- source: src/go2cs/testdata/markercomments/main.cs:75-90 -->
```csharp
    internal /*[3]*/ ж<array<nint>> p;
…
internal static nint hash(/*[32]*/ array<byte> b) {
…
internal static void fill(nint n, ref array<int32> p, /*[4][8]*/ array<array<byte>> grid) { grid = grid.Clone(); }
```

**A defined map's key lengths are the same prefix, opened with `key`.** A declaration such as
`type MK map[[2]int]int` spells its own type only in the comment after its name, which cannot hold a second
comment, so the key's lengths go before the declaration as `/*key[2]*/`, ahead of the element's dims comment
when the element has lengths of its own. A defined slice, array or channel carries the same comment for the
key of the first map its element reaches (`type SM []map[[2]int]bool`). The generator writes `[GoMapKeyDims]`
on the type from it, where reflection reads the key's lengths back.

<!-- source: src/go2cs/testdata/markercomments/main.cs:67-69 -->
```csharp
/*key[2]*/ partial struct MK /*map[array<nint>, nint]*/;

/*key[2]*/ /*[3]*/ partial struct MKS /*map[array<nint>, array<nint>]*/;
```

**A string twin is the function that takes an `sstring`.** A few registered functions exist twice, so that a
string literal passed to one binds a view and is not copied (see
[An sstring twin](strings.md#an-sstring-twin-a-registered-function-gains-an-sstring-overload-that-calls-bind)).
The converter writes the Go body once, on the member whose parameter is an `sstring`, and the generator writes
the `@string` overload from it. No other converted function takes an `sstring` parameter, so the parameter
type is the mark.

<!-- source: src/core/unicode/utf8/utf8.cs:216 -->
```csharp
public static (rune r, nint size) DecodeRuneInString(sstring s) {
```

**A defined channel type keeps its direction in its definition comment.** Go's `type AssignD <-chan bool` is
a wrapper over golib's `channel<bool>`, which has no direction in its type. The comment after the name spells
the type as Go does, arrow included, and the generator records the direction from it.

<!-- source: src/tests/Behavioral/ReflectFuncChanDir/main.cs.target:25 -->
```csharp
partial struct AssignD /*<-chan bool*/;
```

**A linkname forwarder says `/*linkname*/`.** Where Go's `//go:linkname` makes one function another
package's, the converter writes a `partial` method whose body calls the target. The comment tells the
generator to write the method's declaring part with `[StackTraceHidden]`, so the forwarder does not appear
in a stack trace: in Go the two names are one function.

<!-- source: src/core/time/tzdata/tzdata.cs:31-33 -->
```csharp
/*linkname*/ internal static partial void registerLoadFromEmbeddedTZData(Func<@string, (@string, error)> _) {
    go.time_package.registerLoadFromEmbeddedTZData(_);
}
```

### What keeps a comment safe once the program depends on it

- **A Go comment is never taken for a marker.** When the converter carries one of Go's own comments into the
  C#, and that comment opens the way a marker does, it is written with a space after the `/*`. A Go
  `/*embed*/` arrives as `/* embed*/`, which no generator reads. A marker is also read in one position only,
  the one the converter writes it in.
- **A record that names a member the type does not have is refused by name.** The runtime checks each
  generated record against the type the first time it is read, and stops with the member's name instead of
  applying a fact to the wrong thing.
- **A comment no record can carry is a build error** (`GO2CS0003`; every `go2cs-gen` code is listed in
  [diagnostic codes](../DiagnosticCodes.md)), never a silent loss. So is a record whose
  key would match two methods of one type; the error names both.
- **The generators' tests are built from the converter's own output**, so a change in how the converter spells
  a marker fails a test instead of passing against a hand-written copy of the old spelling.

Converted files are regenerated from Go, not edited by hand, so a marker is normally written and read by
tools on both sides.

### What stays an attribute, and why

An attribute stays in converted code when the C# compiler or the .NET runtime reads it as an attribute from
that exact declaration, or when the declaration has no name a generated record could use.

<!-- attribute-shown: a converted func literal or local function keeps [GoArrayDims] on its parameters -->
| Still an attribute | Where | Why it cannot move |
|---|---|---|
| `[GoInit]` | a package's `init` functions | It is .NET's module-initializer attribute under a Go name. The C# compiler acts on it, and initializers run in declaration order, which is Go's package initialization order. |
| `[StructLayout]`, `[FieldOffset]` | a struct that describes native memory | The .NET runtime lays out memory from them. |
| `[MethodImpl(MethodImplOptions.NoInlining)]` | a func literal, a local function, an `init`, or a declaration with no body | The JIT reads it from the method itself. A declared method carries the same mark as the word `partial` (see [The no-inline mark rides a generated declaring part](#the-no-inline-mark-rides-a-generated-declaring-part)); a lambda or a local function cannot be partial, an `init` keeps its place in the file, and a declaration with no body is already the declaring part. |
| `[GoArrayDims(N)]` | an array parameter of a func literal or a local function | The compiler names those methods, so no record can refer to them. |
| `[GoWrapper]` | the lambda that wraps a method expression | The runtime reads it from the lambda's own method, which has no declaration to attach a record to. |

A package's bookkeeping attributes (`[GoPackage]`, `[GoImplement]`, `[GoImplicitConv]`, `[GoTypeAlias]` and
the rest) are in `package_info.cs`, not in the code a reader opens.

### Hand-written code

<!-- attribute-shown: hand-written code keeps the attributes -->
A hand-written file (a `*_impl.cs` companion, or a whole file marked as a manual conversion) keeps the
attributes: `[GoRecv]`, `[GoType]`, `[GoType("…")]`, `[GoEmbedded]`, `[GoTag]`, `[GoArrayDims]` and `[GoStr]`
all mean what they always have, and every generator and the runtime accept either spelling. Nobody writing C#
by hand has to adopt a comment.

Inside a converted package the signature rules read a hand-written file too: an unmarked `this ref` receiver
is a pointer receiver, and an `sstring` parameter makes a twin. The repository's guards require the attribute
on such a method, so a hand-written file always says what it means.

<!-- attribute-shown: a hand-owned package reads the attributes only -->
In a package written entirely by hand (`testing` and `unsafe`), marked `[assembly: GoHandOwnedPackage]`,
nothing is inferred from a signature or from where a type is declared: `[GoRecv]`, `[GoType]` and `[GoStr]`
are the only way to say those things there.

<!-- source: src/core/internal/poll/fd_mutex_impl.cs:162 -->
<!-- attribute-shown: a hand-written file keeps the attribute -->
<!-- source: src/core/internal/poll/fd_mutex_impl.cs:166 -->
```csharp
[GoRecv] internal static bool rwlock(this ref fdMutex mu, bool read) {
```

## The no-inline mark rides a generated declaring part

**Rule.**<!-- owner ruling 2026-10-06, docs/PLAN-marker-comment-parity.md section 10 --> A function whose frame
a Go stack walk counts must not be inlined by the JIT, or `runtime.Caller`, `runtime.Callers`,
`runtime.Stack` and the profiles name the wrong function. `computeNoInliningClosure`
(`src/go2cs/callerInliningAnalysis.go`) decides which functions those are: a direct `runtime.Caller` /
`runtime.Callers` user, a thin forwarder into one, a function inside a constant skip window, a caller
passing a constant to a skip that is its callee's own parameter (log's `Fatal*` and `Panic*` into
`output(calldepth)`), a hop into a skip-counted walker, a `//go:noinline` function, a goroutine creator, and a thin allocator in a package
that reads the heap profile. How each takes the mark:

| Shape | Emitted form | Why |
|---|---|---|
| Declared function or method with a body | `partial` where the `[MethodImpl(MethodImplOptions.NoInlining)] ` prefix stood: `internal static partial @string ptr(this ref counter c) {` | `NoInliningPartialGenerator` writes the declaring part with the attribute; C# merges the attributes of both parts into the one compiled method |
| A `/*linkname*/` forwarder | `/*linkname*/ internal static partial void f(…) {` | a `partial` with a body too, but the comment makes go2cs-gen write its declaring part with `[StackTraceHidden]` instead of `NoInlining` |
| Func literal (lambda) | `[MethodImpl(MethodImplOptions.NoInlining)] @string () => here()` | a lambda has no partial form |
| Local function (a literal only ever called) | `[MethodImpl(MethodImplOptions.NoInlining)] @string local() {` | a local function has no partial form |
| `init` | `[MethodImpl(MethodImplOptions.NoInlining)] [GoInit] internal static void initΔ2() {` | C# runs module initializers in declaration order, and a partial method's declaration is its DECLARING part, a generated file that sorts after every source file, so a `partial` init would run after the package's other inits.<!-- found by G's stacked record, ruled 2026-10-06 --> The generator refuses a hand-written partial init by name (GO2CS0003, an error) |
| Declaration with no Go body | `[MethodImpl(MethodImplOptions.NoInlining)] internal static partial … f(…);` | already the declaring part; its body is a `*_impl.cs` companion |
| The `runtime` package's own `init` functions | neither | they are emitted as never-called methods, `/* [GoInit] runtime bootstrap init - not run; .NET is the runtime */`, with no attribute in either rendering |
| Hand-owned files | the attribute, written by hand | not converter output |

The converter still registers `System.Runtime.CompilerServices` (or, in a file with a `using static`,
the `MethodImplAttribute`/`MethodImplOptions` aliases) for a carrier, so a file's using block reads the
same in both renderings and the change to a converted file is exactly the signature line.

**What the generator matches.** `NoInliningPartials.IsCarrier`: a `partial` method with a body whose symbol
has no declaring part (`IsPartialDefinition: false`, `PartialDefinitionPart: null`). A converted bodyless
declaration plus its `*_impl.cs` body always has a declaring part, so it never matches; neither does a
method without `partial`. A match that is a module initializer is refused by name (GO2CS0003) and gets no
declaring part, so the build stays red at that method.

**What it writes.** One `<file>.noinline.g.cs` per source file that holds carriers. The signature is
copied as text from the implementing part with its attributes, body and the space before the body
removed, so modifiers, return type (tuple element names included), type parameters, parameters (`this`,
`ref`, `params`, names) and constraints match exactly; a mismatched parameter name would be CS8826. The
file repeats the source file's `extern alias` and `using` directives, except `global using` (already in
scope everywhere; repeating an alias one is CS1537), then the namespace's own usings, then the namespace
and the containing type chain re-opened as `partial`. The attribute is written fully qualified, so it
binds whatever the file's usings are. When the compilation can see golib's public
`System.Security.DynamicSecurityMethodAttribute` (every converted project can), the same attribute list also
carries `global::System.Security.DynamicSecurityMethod`:
`[global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.NoInlining), global::System.Security.DynamicSecurityMethod]`.
For that attribute the C# compiler sets `RequireSecObject`, and the CLR then neither tail-calls into the method nor inlines a function that calls it, so
`runtime.Caller` sees the caller's frame as well as the method's own (`NoInliningPartials.CallerFrameMarkAvailable`,
`CallerFrameAttribute`). A default parameter value would have to move to the declaring part
(CS1066 on the implementing one); the converter writes none on a carrier.

**What stands between the caller and a marked method takes the marks on.** The CLR asks the method it sees called. A Go
method is called through its one-line forwarder in `package_info.cs`, so the converter writes a marked method's forwarder with both marks:

<!-- source: src/core/log/package_info.cs:126 -->
```csharp
[MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Println(this ж<Logger> Ꮡl, params ꓸꓸꓸany vʗp) => log_package.Println⁔(Ꮡl, vʗp);
```

Any other method's forwarder keeps `AggressiveInlining` and no second mark. go2cs-gen does the same for what it mints in front of a marked method: the `ж<T>`
overload, the forwarder of a method promoted from an embedded field, and the interceptor of a call with string literals. It knows the method by `NoInlining`, since
no Roslyn symbol shows the flag of the other mark. Without this, `log.Lshortfile` named the line that called the function that logs, once .NET
had optimized the program ([issue 232](https://github.com/ritchiecarroll/go2cs/issues/232)). Guards: `TestTheForwarderOfACallerReportingMethodIsMarked`; GenTests'
`…IsMarked` tests; GolibTests' `MarkedCalleeKeepsItsCallerFromBeingInlined`.

**A marked method is called at its body.** With the marks .NET merges none of these methods, so a call through an interface would be four real calls:
the adapter, the pointer overload, the forwarder and the body. What go2cs-gen writes in front of a marked method therefore calls the body itself
(`MarkedMethodBodies`): the `ж<T>` overload, the interface adapter of a pointer or a value, and a struct's own interface member. For gin's response writer,
whose methods call through an interface and are marked for that:

<!-- illustration: what go2cs-gen writes for gin's `responseWriter`, a package outside this tree -->
```csharp
(nint n, global::go.error err) global::go.io_package.Writer.Write(global::go.slice<byte> p) => gin_package.Write⁔(ref m_box.DerefOrNull(), p);
```

None of the methods left out is a Go frame, and the Go caller still calls a marked method, so no reported caller changes. A body is `internal`: another package's
method is called through its forwarder. Guards: GenTests `MarkedMethodBodyTests`; the behavioral row `CallerThroughEveryForm`, which asks for the caller through each kind of
receiver, interface and promotion, once and after the program is optimized.

**Readers of the mark.** `RecvGenerator` makes a pointer-receiver method's `ж<T>` overload no-inline when
the method is, and `StrGenerator` does the same for an `sstring` twin's `@string` forwarder
(`RecvGenerator.HasNoInliningMark`); both forwarders carry `DynamicSecurityMethod` beside the mark under the same
condition. Neither sees another generator's output, so both test the carrier
shape as well as the attribute.

**Failure mode.** If the generator does not run, every carrier is CS0759 (an implementing part with no
declaring part): a build failure, never a silently inlinable method. A NuGet package carries the merged
attribute in its compiled metadata.

**Guards.**
* GenTests `NoInliningPartialGeneratorTests` compiles the converter's rendering of each carrier shape
  (thin forwarder, `params`, named-tuple result, generic, `this ref` and `this` receivers, a pointer
  receiver on a generic type, `Main`) and reads `NoInlining` back from the emitted metadata; checks that
  a hand-written partial `init` is refused by name;
  checks the declaring part's text; checks that a lambda and a local function keep their own attribute and
  gain nothing, that a hand-owned declaration-plus-body pair gains nothing, that a carrier beside a
  `global using` alias compiles, and that the `ж<T>` overloads of `ptr` and `get<T>` are no-inline while
  an unmarked method's is not.
* GolibTests `TailCallFrameGuardTests` guards the `DynamicSecurityMethod` caller-frame mark.
* Behavioral `NoInlinePartial` runs with tiered compilation off (`runtimeconfig.template.json`), so the
  first call is optimized code, and compares its output with `go run`: every shape prints the frame
  `runtime.Caller` names. Built with a generator that writes the declaring part without the attribute,
  six of its lines (`plain`, `variadic`, `generic`, `ptr`, `val`, `get`) print `main.main` instead.
* Behavioral `InitOrderNoInline` puts inits in three files, one of them marked by `//go:noinline`, and
  compares the order they print with `go run`; with the marked init written `partial` it ran last.
* The converter's frame tests (`noinlineDirective_test.go`, `callerSkipWindowFrames_test.go` and the
  others) read the mark through `keepsOwnFrame` (a ` static partial ` declaration line that ends in a
  body), and `goCreatorFrame_test.go` reads a literal's attribute directly.

## In a module, a call through an interface or a function value keeps its frame

**Rule.**<!-- COORD ruling 2026-12-15 21:32Z on P4's class A seat (runtime.Caller through logr/klog); rule (a)+(b), gated
on a perf A/B --> Outside the standard library (`callerPathClosureApplies`: the package is not under `GOROOT/src`),
`computeNoInliningClosure` also marks more shapes, because a logging library reads `runtime.Caller` on the far
side of a call the converter cannot follow:

* **A dynamic-call forwarder**: a function, or a function literal, whose own body (not a nested literal) calls an interface
  method, as a method expression and through a struct that embeds the interface too, a function value, a field of function type or a call result
  (`makesDynamicCall`). logr's `Logger.Info` calls
  `LogSink.Info` this way; with the JIT inlining `Info` into its caller, klog's `runtime.Caller(depth)` named the
  caller's caller. Built-in calls, conversions and instantiations of a declared generic function are not dynamic. A function that calls
  a marked literal on the spot, or defers it, is marked as well: .NET reaches the literal through a delegate, whose own call has no mark.
  <!-- 2027-01-01, C1 (J637; COORD 20270101T101202Z). Before, a body with a loop, a switch, a select, a defer, a go statement or a func literal
  was left out, as one that the JIT does not inline. With its profile .NET 10.0.15 does: of 30,000 calls, 25,000 to 29,000 named another
  function. Price, medians of 22 runs: zap 1.28.0 3 to 8 percent faster, zerolog 1.35.1 level but its console writer 2.0 percent slower,
  client-go 0.37.3 level but resource.MustParse with String 233 to 239 ns, gin 1.13.0 level. Marked functions: client-go 1,323 to 2,585. -->
* **A caller of a cross-package skip carrier**: a function that calls an imported function which passes its own
  skip parameter to `runtime.Caller`/`runtime.Callers` (`skipCarriers`). zap's `Logger.check` calls
  `stacktrace.Capture(skip)`; the zap package has no `runtime.Caller` user of its own, so nothing
  in it was marked before. A function that hands its skip on to a carrier of its own package is a carrier too, and
  keeps its own frame: zap's `StackSkip` calls `stacktrace.Take(skip+1)`, which calls `Capture(skip+1, Full)`.
  <!-- 2026-12-22, P5: top-25 module tests, hosted run 51120409637. zap TestStackField read a stack that began at
  testing.tRunner: `Stack`, one line over `StackSkip`, was inlined into the test. -->
* **A cross-package thin forwarder**: a thin forwarder (a declared function or a function literal) whose one call is
  to a marked function of ANOTHER package. The imported package's marks come from the same analysis run over its
  syntax (`importedNoInliningSet`, cached per package). Without it, a literal calling a marked function in another
  package was erased by a JIT tail call even though the callee kept its own frame.

**Every function on a way to `runtime.Caller` keeps its frame.** Outside the standard library, each function of a package that leads, through calls within the
package, to one that calls `runtime.Caller` or `runtime.Callers` is marked, of any size, and so is a function literal on the way (the caller path closure in
`computeNoInliningClosure`). The skip does not matter: a constant, a parameter, a field, a sum such as `skip + 1`, or a loop that looks for a name. An `init`
function stays out: the runtime calls it.
<!-- 2027-01-01, C1 (J635). Before, only a constant, a package variable and a bare parameter counted, and only functions of at most three statements with no
loop or switch were marked. .NET with its profile inlines a function with a loop or a switch as well (10.0.15). In the zap 1.28.0 and zerolog 1.35.1
program 14 functions more are marked (196 before), in a gin v1.13.0 one 6 (1,065 before). -->

The standard library stays out of all four. There a constant skip, and one that a parameter carries, mark the functions they count and no other.

**A frame count carried by logr's `WithCallDepth`.**<!-- COORD ruling 2026-12-16 05:35Z, arm A4' of P4's class A seat;
the broader arm A4 (mark every caller of an imported marked function) was measured at +1,989 marks in the client-go
closure for 1 klog test and withdrawn --> A fourth shape, also outside the standard library only. logr's
`(Logger).WithCallDepth(x)` makes the sink report the frame `x` levels above the function that calls it, so that
function and the `x - 1` frames above it are counted, as `runtime.Caller(x)` counts them. The count reaches the sink
through a field the sink stores, so none of the arms above sees it. klog's `Verbose.InfoS` hands `infoS` a 0, and
`infoS` calls `logger.WithCallDepth(depth+2).Info(...)`: the `+2` counts `InfoS`'s own frame. `InfoS` is small, the
JIT inlined it into its caller, and the reported line moved one frame out. `callDepthAnalysis` handles it this way:

* A function that passes `p`, `p + k` or `p - k` of its own parameter `p` to such a count is a **carrier**. Its
  offset is the number of frames above it the count skips when `p` is 0. `WithCallDepth` itself is the carrier with
  offset 0. Carriers chain through same-package calls by a fixed point, and across packages through a per-package
  cache (`importedCallDepthCarriers`), so klogr's sink, which calls klog's `InfoSDepth`, is covered. A parameter the
  body reassigns, or the variadic one, carries nothing. An offset is capped at 16 (`callDepthOffsetCap`), so a chain
  that adds to the depth while it cycles still reaches a fixed point.
* A call to a carrier skips `lower bound of the argument + offset` frames above the callee. A constant counts as
  itself, a sum adds its sides, and anything else counts as 0, the least depth there can be. When that is at least 1,
  the caller keeps its frame, and so do its same-package callers within the rest of that depth
  (`callersWithinDepth`). The frame the sink reports is not marked, as for `runtime.Caller`. A method expression
  (`kloglike.Verbose.InfoSDepth(v, 1, msg)`) passes its receiver first, so its parameters are read from the second
  argument on.
* **What is not followed.** The count is taken where `WithCallDepth` is called. logr counts from the function that
  calls `Info` or `Error` on the returned logger, which is the same function in every carrier above. A logger kept
  in a field (`&Stored{l: logger.WithCallDepth(1)}`, used later by a method) or handed to another function
  (`emit(logger.WithCallDepth(2), msg)`) is not followed there, so the frames Go counts from that function are not
  kept, and an inlined frame can move the reported line. A depth held in a local (`d := 1;
  logger.WithCallDepth(d)`) counts as 0, with the same cost. In these shapes the reported line can be wrong with
  or without this arm, and need not be the same wrong line both ways. The fixture pins them as they are:
  `NewStored` and `Passed` marked, `Log`, `emit` and `Local` not (`callDepthWindow_test.go`).

**A counted frame reached through a function value or an interface.** A count can skip a function that no direct call
leads from. apimachinery's `utilruntime.HandleErrorWithLogger` calls `handleError`, which runs each function of the list
`ErrorHandlers`; `logError`, one of them, calls `WithCallDepth(3)` and so counts itself, `handleError` and
`HandleErrorWithLogger`. The last is small, the JIT inlined it, and the log line named the caller's caller. So, outside
the standard library, the search for the callers within a depth also follows two kinds of call (`withDynamicCallers`):

* a call through a function value leads to every function or method of the package that is used as a value of the same
  signature;
* a call through an interface method leads to every method of the package that implements it.

A func literal is a function here as well: a value of its signature, or the callee of the function that calls it in
place, and the caller of what its body calls. This serves the way to `runtime.Caller` and `runtime.Callers`, and
`WithCallDepth`. It can name a function the call never reaches; that function's callers then only keep a frame.

**This keys one named API**: `Logger.WithCallDepth` of the package `github.com/go-logr/logr`, by import path and
method name, in the way `callsTestingDecorator` keys `testing`'s decorators. logr is the logging interface the
Kubernetes client closure uses. A method of the same name in any other package selects nothing. Census over the
client-go closure (645 packages, 43,949 declarations): 2,425 marked declarations before, 2,468 with this shape. All
43 new marks are on logging and crash paths: klog's `Verbose` methods and wrappers, klogr's sink, apimachinery's
`HandleCrash` family, and client-go `rest.Request`'s `Do`, `DoRaw`, `Watch`, `Stream` and `transformResponse`. In
klog v2.140.0's converted tests, 217 tests that differed from `go test` now match, and none newly differ.

**The forwarder frame from go2cs-gen.** A value receiver that implements an interface is reached through a generated
forwarding member (`InterfaceImplTemplate`: the direct, promoted and static-hop forwards). Go has no such frame, so the
forwarder carries `[StackTraceHidden]` beside `DebuggerNonUserCode` (`Common.ForwarderAttributes`), the mark golib's
frame walk already skips. Without it a `runtime.Caller` inside `Info` named the forwarder's line.

**Guards.** Behavioral `CallerViaInterface` (with nested `sinklib` and `stacklib`) runs each case once and then 200
more times after a pause, so tier-1 code is measured, and compares every line with `go run`: value sink, pointer sink,
call depth, local value and pointer sinks, a function value, a cross-package `runtime.Callers` and one two calls down
(`sinklib.Stack`). At the base commit
the value-sink lines named the forwarder and the pointer-sink lines named the wrong frame. Converter unit tests
`dynamicCallerClosure_test.go` pin the selection (and the standard library's exclusion) for the dynamic-call and
skip-carrier shapes; GenTests `ValueEmbedBesideInterfaceFieldTests.ForwardingMembersAreHiddenFromTheFrameWalk` pins
the forwarder attribute. Behavioral `CallerViaCallDepth` (with nested `kloglike` and a stand-in `logr` module at its
real import path, wired by a `go.mod` replace) runs with TieredCompilation off and pins the call-depth window. At its
base commit the klogr-shaped `bridge` line named the wrong frame and the cycling `Ping`/`Pong` chain could not
resolve one; its `expr` arm, a method expression inside a branch, named the line one frame out before the receiver
was skipped. Converter unit tests `callDepthWindow_test.go` pin the selection, its exclusion from the standard
library, the import-path key, and the cap on a cycling chain. Their branch arms (each call inside an `if`, so no
thin-forwarder rule marks the function) pin the imported carrier, the constant's value, the depth reaching a caller,
the carrier chain, the func-literal boundary and the method-expression receiver. The row's `report`,
`dispatch`, `literal` and `locate` lines, and `TestRuntimeCallerWindowFollowsDynamicCalls`, pin the counts through a function value and through
an interface.

## Run-time registrations wait for the first lookup that misses

Some generated code must also be found at run time, through a lookup in a golib registry. Four generators fill one:

| Generator | Registers | Read by | Queue on `GoDeferredRegistrations` |
|---|---|---|---|
| `ImplementGenerator` | the pointer adapters a type assertion or type switch uses to wrap a box | `AdapterRegistry` | `Adapters` |
| `TypeGenerator` | the factories that build a struct's Go zero value | `GoZeroFactory<T>` | `ZeroFactories` |
| `EscapeRegistryGenerator` | the escaping containers' operations, the variadic trampolines, and the method sources of generic func types | `GoTypeOps`, `GoReflect`, `GoFuncMethodSources` | `EscapeRegistry` |
| `NativeArrayOpenerGenerator` | the native array openers | `NativeArrayOpeners` | `NativeArrayOpeners` |

None of them fills its registry while the program starts. For each registry it fills, a package class gets one
generated module initializer, code .NET runs when the assembly loads, and that initializer only queues the
package's registration method on golib's `GoDeferredRegistrations`. This is the shape `DeferredRegistration`
writes, here for the adapters:

<!-- illustration: not converter output -->
```csharp
[global::System.Runtime.CompilerServices.ModuleInitializer]
internal static void ᴛDeferAdapters() =>
    global::go.GoDeferredRegistrations.Adapters.Defer(ᴛRegisterAdapters);
```

When a lookup in a registry finds nothing, the registry runs the registrations queued so far that could answer
it, each once, and looks again. A registration names the types it registers in C#, so its assembly declares each
of them or references the assembly that does; a miss runs only the queued registrations of assemblies that can
name every converted type in its key (the value and the interface of an adapter lookup, the type of a zero value).
No other queued registration could answer it. golib's own registrations, and any whose assembly the runtime
cannot read, run on every miss. A program whose lookups never miss runs none of them, so under the JIT less code
is compiled at startup, and a program that misses compiles only what could answer its misses: typescript-go-cs's
checkdemo ran 32 registration methods at start-up where it once ran 675. An assembly loaded after a run queues
its own registrations, and the next miss they could answer runs them. A caller that finds another thread running
the queue waits for it.
Under Native AOT nothing is lost: the queued method is a delegate the module initializer creates, so it, and
every generic instantiation it names, is compiled ahead of time. Native AOT cannot read an assembly's references,
so there a miss runs every queued registration, as before the key rule; that code is already compiled, and the
cost the key rule removes is the JIT's.

The queues live on `GoDeferredRegistrations` rather than on their registries, so queueing does not run a
registry's static constructor (`GoTypeOps` registers the builtin types in its own). These module initializers
also take no part in Go's initialization order: they read nothing and queue a method that runs later, so where
they fall among a package's
[import hooks and `init` functions](package-conversion.md#an-import-forces-the-imported-packages-init-to-run)
changes nothing.

Guarded by GolibTests' `DeferredRegistrationTests`: the first miss of each registry (a native array, a constructed
zero, an adapter, a container's operations, a variadic family) runs its queued registration, and a registration
queued after a run is run by the next miss. `DeferredRegistrationKeyTests` guards the key rule: a queued
registration that cannot name a miss's key stays queued, a two-assembly adapter key runs the assembly that names
both, a foreign value's adapter registered by a third assembly runs, and a registration that can name the key is
run.
<!-- The queueing initializer: src/gen/go2cs-gen/DeferredRegistration.cs:22
     (`public static string Initializer(string registry, string name)`). Its callers:
     src/gen/go2cs-gen/ImplementGenerator.cs:2713 (`DeferredRegistration.Initializer("Adapters", "Adapters")`),
     src/gen/go2cs-gen/TypeGenerator.cs:986 (`DeferredRegistration.Initializer("ZeroFactories", "GoZeroFactories")`),
     src/gen/go2cs-gen/EscapeRegistryGenerator.cs:504 (`DeferredRegistration.Initializer("EscapeRegistry", "EscapingContainers")`),
     src/gen/go2cs-gen/NativeArrayOpenerGenerator.cs:221
     (`DeferredRegistration.Initializer("NativeArrayOpeners", "NativeArrayOpeners")`),
     src/gen/go2cs-gen/FieldAccessGenerator.cs:310 (`DeferredRegistration.Initializer("SliceHeaderViews", "SliceHeaderViews")`).
     The five queues: src/core/golib/GoDeferredRegistrations.cs:66 (`NativeArrayOpeners = new()`), :69
     (`ZeroFactories = new()`), :72 (`Adapters = new()`), :78 (`EscapeRegistry = new()`), :84
     (`SliceHeaderViews = new()`); Defer :135
     (`public void Defer(Action register)`); Run :159 (`internal bool Run()`); the keyed run :209
     (`internal bool RunFor(Type first, Type? second = null)`); Native AOT :52 (`Native AOT is unchanged`). Each
     consumer runs the registrations that can name its key on a miss, then looks again:
     src/core/golib/AdapterRegistry.cs:179 (`GoDeferredRegistrations.Adapters.RunFor(key.Item1, interfaceType)`),
     src/core/golib/builtin.cs:1849 (`GoDeferredRegistrations.ZeroFactories.RunFor(typeof(T))`),
     src/core/golib/GoTypeOps.cs:356 (`GoDeferredRegistrations.EscapeRegistry.RunFor(type)`),
     src/core/golib/GoReflect.VariadicRegistry.cs:51 (`GoDeferredRegistrations.EscapeRegistry.RunFor(familyType)`),
     src/core/golib/NativeArrayOpeners.cs:57 (`GoDeferredRegistrations.NativeArrayOpeners.RunFor(element)`), :67
     (`GoDeferredRegistrations.NativeArrayOpeners.RunFor(element)`),
     src/core/golib/ж.SliceHeaderBox.cs:538 (`GoDeferredRegistrations.SliceHeaderViews.RunFor(target)`). The key rule (G, 2026-11-29, instrument 2 of
     docs/phase4/DESIGN-type-registry-reach.md: checkdemo-min 3,712 -> 3,580 ms, A/A -0.5%, 20 rotated rounds) is
     in the comment of GoDeferredRegistrations.cs. Guard: src/tests/GolibTests/DeferredRegistrationTests.cs:212
     (`public void ARegistrationQueuedAfterARunIsRunByTheNextMiss()`). The startup measurement is in the comment of
     GoDeferredRegistrations.cs (PerfStartup, 2026-10-22, win-x64 JIT, median of 9 interleaved runs: 4,402 -> 3,188
     methods compiled at startup, 706 -> 627 ms wall); not re-measured by any guard. -->

<!-- Docs review 2026-10-22: point-in-time figures moved out of the prose (not re-measured by any guard).
     Provisional accessibility (2026-07-25): ~490 behavioral goldens; gated by 490/490 and the 302-package
     corpus build. TypeAccessibility hand-owned exclusion: 19 marked files across the 302-package corpus,
     12 declaring converted types (~48 declarations), exactly one interface (sync.Locker). -->

## A wrapper spells an element from another package class in full

A named slice, array, map, channel or pointer type gets its surface from a part the TypeGenerator writes, and that
part names the element as the converter's definition comment spells it: `public partial struct decimalSlice
/*[]Decimal*/;`. The generated part reaches the name through usings alone. When the element is a type of the
declaring package class, the name binds by nesting, which no using can tie, and the part keeps the comment's
spelling.

When the element is a type of ANOTHER package class, the declaring file reached it through a `using static`: an
internal test file's class (`<pkg>_internal_test_package`) reads its production class through
package_test_info.cs's `global using static <pkg>_package`, and a dot import adds one of its own. That using sits
at the same level as the converted project's `global using System;` and `global using System.Numerics;`, so a Go
type named like one of their types (`Decimal`, `Complex`, `Attribute`, `Stack`) would be ambiguous at every
mention. The generator looks each bare name up at the type's declaration and, when it resolves to a
type nested in another package class, spells that type in full: `global::go.convertedtestharness_package.Decimal`,
the type the bare name meant in the declaring file. Builtins (`@string`, `nint`) and aliases are nested in no
package class and keep their spelling, and so does the declaration's own type parameter (`Stack<T> /*[]T*/` over a
package that declares a type `T`): the lookup runs at the declaration's first token, where the type parameters are
not in scope yet, so they are skipped by name. A plain defined type (`partial struct myDecimal /*Decimal*/;`) and the
named base of a type defined over a named slice or map take the same spelling. The converter already writes a
production type named from a test class in full in a plain definition comment
(`/*global::go.index.suffixarray_package.Index*/`), so for converted code the plain arm's spelling is unchanged.
That full spelling is also what lets the generator resolve a production named slice, map or struct that an internal
test project reaches as an assembly: `partial struct myIndex /*global::go.dec_package.Index*/;` is slice-like, and a
wrapper over a production struct forwards its fields. A hand-written bare comment (`/*Index*/`) over such a type
takes the plain arm instead and is neither.

A generic name is looked up at the number of type arguments it is written with, at any depth, so one named like a
generic type of System.Collections.Generic or System.Numerics (`List[T]`, `Stack[T]`, `Queue[T]`, `Vector[T]`) is
spelled in full too: `[]List<nint>` is `global::go.dec_package.List<nint>`. golib's own (`slice<T>`, `map<K, V>`) are
nested in no package class and keep their spelling.

The rule keys on where a name binds, not on a list of System names, so a type a later .NET release adds to one of
those namespaces is covered without a change.

Guarded by: GenTests `TestClassSystemNameElementTests` (a slice, an array, a channel, a map and a pointer over
production types named `Decimal` and `Complex`, compiled in a test assembly that carries both global usings; plain
wrappers over `Decimal`, a named slice `Index` and a named map `Range`; the same three in the converter's full
spelling over the production assembly, used as a slice, a map and a struct; a generic `Stack<T>` and a generic plain
wrapper `myPair<T>` beside a production `T`; the controls keep a test-local element and `@string` bare), and the ConvertedTestHarness fixture's
`systemname_test.go` (`TestSystemNamedElement` and `TestSystemNamedPlainWrapper`, compared against `go test`).
<!-- P4 seat 5 (P4-GEN-SYSTEM-NAME-CLASH), 2026-12-08: shopspring/decimal v1.6.0's decimal_bench_test.go
     `type DecimalSlice []Decimal` was CS0104 x30 in its test project; the fixture's decimalSlice read the same 30
     at the base generator and the GenTests vehicle 190 across its five arms. Census at Go 1.26.11 (internal
     _test.go named composite types naming a production type bare): std 2 (internal/routebsd, BSD-only), 0 named
     like a type of System, System.Numerics, System.Collections, System.Collections.Generic or
     System.CodeDom.Compiler; module cache 36, 4 clashing (shopspring/decimal, goleak's []Stack, x/net html's
     []Attribute at two versions).
     Fold 2026-12-09 (G MUST, P3 SHOULD-FIX 1 and 2): the plain defined-type arm and the defined-over-defined named
     base named the type bare; hand-declared plain wrappers read 15 CS0104 at d1f47994175 (5 per wrapper: the value
     field, the constructor, Value, both conversions), and Stack<T> /*[]T*/ beside a production T respelled T
     (CS0019 in the probe). Widened census (plain `type X Y` too): std 1 plain clash, index/suffixarray's `type index
     Index`, which the converter already writes in full (suffixarray_test.cs) and which is banked 12/12; module
     cache 0 plain outside the toolchain copies.
     2026-12-09 (P4-GEN-METADATA-NAMED-COMPOSITE, G's note in the fold re-read): with production compiled to an image,
     the full spelling reads 0 errors for len and index over a named slice, len and index over a named map and a
     field read over a struct, and the parts implement ISlice<nint> / IMap<nint, nint>; the bare spelling reads
     CS0315 (len), CS0021 (index) and CS1061 (field). Census (internal _test.go `type X Y` over a production named
     slice, array, map, chan or pointer): std 3, every one written in full in the committed corpus
     (cookie_test.cs, testfs_test.cs, export_test.cs), module cache 0. P3's NIT on the fold: the type-parameter
     guard's plain-arm reach is pinned by the myPair<T> arm, which reads CS8151 x2 + CS0030 with the guard disabled. -->

## A type declared outside its package class is reported

`TypeGenerator` completes a type by reopening the class around it, `<name>_package`, in the declaration's namespace.
Converted code declares every type there. Hand-written C# can declare one directly in a namespace, in a class of another
name, or inside another type. What the generator wrote was then a second type of the same name in a package class of its
own, and the declared one kept only what the author wrote. For an interface that means no run-time shells, so
`v._<Failer>(ᐧ)` read false for a value that has every method, and nothing said so.

Such a declaration is reported now with `GO2CS0023`, at its name. The test is one condition on the syntax: the
declaration's parent is a class whose name ends in `_package`, and that class's parent is a namespace. For an interface it
is an error, and nothing is generated, by the rule the diagnostic registry states: the build would otherwise go green with
members missing at run time. It is one for a struct that declares fields and for anything outside a namespace too, which
never built. A struct without fields, and a type with a definition (`num:nint`, `[]nint`, `map[@string, nint]`), built and
ran there as a plain value, so for those it is a warning and the output stays as it was. `GoTypePlacementTests` holds each placement, and
[Declaring a Go interface in your own C#](../ConsumingGoFromCSharp.md#how-a-go-declaration-appears-in-c) shows the right one.
<!-- 2026-12-24 (C5, J62): found on the second walk of the C# page. Measured on linux/amd64 with a console project over
     errors and golib at 464c3f097c: directly in a namespace and in a class Types, false before and GO2CS0023 after; in no
     class and in my_package without a namespace, CS0400 before and GO2CS0023 after; in my_package in MyApp, true. Every
     [GoType] declaration in the repository's C# that the generator sees stands in the right place.
     The same day, the A reviewer's four shapes: a fieldless struct and number, slice and map types ran outside a package
     class in 1.26.11.1, so the error became a warning for them. Nine shapes in six places, 1.26.11.1 beside the seat's
     generator: every cell that built prints the same, now with the warning. -->

---

[← The `go.golib` support namespace](golib-namespace.md) · [Index](README.md) · [The standard-library conversion applies `-tags purego` →](purego.md)
