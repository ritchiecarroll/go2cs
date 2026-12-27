# Type Aliasing

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#type-aliasing)
Go supports two kinds of [type aliasing](https://go101.org/article/type-system-overview.html#type-definition): a "type definition" and a "type alias declaration".

## Type Definitions
For a Go "type definition" the new type is a distinct type that shares an [underlying type](https://go101.org/article/type-system-overview.html#underlying-type) with its base. Because converted types are structs (no inheritance), the converter relies on the source generators (see [Source Generators](source-generators.md#source-generators)) to emit the bridging needed for these to be used interchangeably while remaining distinct: implicit conversion operators down to the underlying type (via `ImplicitConvGenerator` / `TypeGenerator`), and, where the base is a built-in like `slice`, the relevant interface (`ISlice<T>`, etc.) implementation. A named type also supports the extension methods (receiver functions) of its underlying types, which the generators surface as proxy/overload methods.

When a pointer conversion `(*Target)(srcPtr)` bridges two structurally-identical structs, the converter records an **indirect** (boxing) implicit conversion `Source → ж<Target>` and `ImplicitConvGenerator` emits `implicit operator ж<Target>(Source src) => Ꮡ(new Target(<members>))`. For a **self-boxing** conversion — `Source` and `Target` are the *same* struct (`mspan → ж<mspan>`), which arises from a self-referential struct's recursive sub-struct conversions — that member-by-member reconstruction is both unnecessary and wrong: a pointer field whose target ctor parameter is itself a `ж<…>` was deref'd (`src.f?.Value ?? default!`), and a value cannot bind a pointer parameter (CS1503). The generator detects self-boxing (the boxed element type equals the source) and emits `Ꮡ(src)` instead — boxing a copy of the whole struct directly, identical in effect for a pointer-free struct and correct for one with pointer fields. (Validated by the green baseline build, which regenerates every `.g.cs`, plus the `TypeConversion` behavioral test for the non-self-boxing form; runtime exercised self-boxing for `mspan`, `g`, `stackScanState`, `hmap`, etc.)

**A defined type over an alias declares what the alias's type literal declares.** `type DS SA`, where `SA = []fs.FileMode`, is the same Go type definition as `type DS []fs.FileMode`, so it converts the same way. For an alias declared in the package being converted, the converter follows the alias (and an alias of an alias) back to the literal in its declaration and converts the definition over that literal. A slice, array, map, channel, func, pointer, struct or interface each takes the declaration its literal spelling takes, with the alias's own text kept in the marker comment and a constant-named array length kept as a comment:

<!-- source: src/tests/Behavioral/DefinedTypeOverLiteralAlias/main.cs:38-43 -->
```csharp
partial struct DS /*[]global::go.io.fs_package.FileMode*/;
partial struct DAR /*[2]global::go.io.fs_package.FileMode*/;
partial struct DM /*map[@string, fs.FileMode]*/;
partial struct DCH /*chan fs.FileMode*/;
public delegate bool DF(fs.FileMode _);
partial struct DP /*ж<global::go.io.fs_package.FileMode>*/;
```

An alias declared in another package has no syntax in this conversion, so the definition is built from the alias's target type instead. A slice, array, map or channel target emits the same declaration as above, and a pointer target the same pointer class, which a defined type over any named pointer type declares from its target. An interface target becomes a `global using` to the interface, and the empty interface becomes `object`, as any defined type over a named interface does. For a func or struct target the converter writes the literal itself, as syntax with its type information, from the target type, and puts it in the alias's place before anything reads the declaration (`writeAliasTargetLiterals`), so `type DF lib.FA` converts as `type DF func(int) bool` does. A literal with a name that its package does not export cannot be written here and is refused with `GO2CS2023`; see [Known Issues](../KnownIssues.md#a-defined-type-over-another-packages-func-or-struct-alias-is-refused). Row `DefinedOverForeignLiteralAlias`. (Guarded by the `DefinedTypeOverLiteralAlias` behavioral test: a defined type over a same-package alias of each of the eight kinds, an alias of an alias and a constant-length array, each beside its literal twin, plus defined types over another package's slice, array, map, channel, pointer and interface aliases with methods on them, and a second file that binds `fs` to another package and declares defined types over the first file's pointer alias and an alias of an interface embedding `fs.DirEntry`; output-compared vs Go.)

**A parenthesized right-hand side declares what the unparenthesized one declares.** Go reads the parentheses in `type PX (lib.ID[int])` as grouping alone, so it is `type PX lib.ID[int]`, and go/types records one type for both spellings. Before anything reads a declaration, the converter removes those parentheses from every type declaration of the load, on the syntax (`normalizeParenTypeSpecsInLoad`, `parenTypeSpec.go`, beside the dereference-operand and range-over-func rewrites), so the declaration takes its unparenthesized twin's form whatever the base is: a named basic type, an instantiation, a struct, a slice, or a function-local type.

<!-- source: src/tests/Behavioral/GenericDefinedForeignShapes/main.cs.target:27-33 -->
```csharp
partial struct PID /*num:nint*/;

partial struct PG<T> /*num:nint*/;

partial struct PL /*num:nint*/;

internal partial struct main_PF /*num:float64*/;
```

Every declaration emitter dispatches on the right-hand side's syntax and none took a parenthesized one: the declaration was the base's type text alone, `(gdlib.ID<nint>)`, an expression at class scope (CS8124), and no wrapper was declared. (Guarded by `GenericDefinedForeignShapes`: `type PID (gdlib.ID[int])`, a generic `type PG[T any] (gdlib.ID[T])`, `type PL (int)` and a function-local `type PF (float64)`, output vs Go; with `parenTypeSpecBase_test.go` over named basic, doubly parenthesized, struct and slice bases.)
<!-- 2026-12-21, P5, claude/p5-paren-base-decl: NOTE 2 of COORD's 105107Z reading of the UID seat. -->

A type argument loses its parentheses in the same place, `box[(int)]` becoming `box[int]`. The converter renders a written type argument from its syntax, and C# gives the parentheses a meaning: `box<(Action)>` and `box<(nint)>` do not compile (CS8124, CS1525). The index of a value, `xs[(i)]`, keeps them. (Guarded by the function `parenthesizedTypeArguments` of the same row.)
<!-- 2026-12-27, P5, J418: `box[(func([3]int))]{}` and `f[(<-chan int)]()` did not build, in 1.26.11.1 neither. -->

## Type Alias Declarations
For a Go "type alias declaration" the alias matches C# aliasing implemented with the `using` keyword. Since the alias may be exported and referenced across files, the converter emits a **global** `using` (C# 10's [Global Using Directive](https://github.com/dotnet/csharplang/blob/main/proposals/csharp-10.0/GlobalUsingDirective.md)) into the package's generated aliases. For example:

```go
type P = *bool
type M = map[int]int
type table = map[string]int
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
global using P = go.ж<bool>;
global using M = go.map<nint, nint>;
global using table = go.map<go.@string, nint>;
```

**A `global using` RHS renders csproj-alias numerics as C# keywords.** C# resolves a using directive's target *without reference to other using directives* — aliases are invisible to one another — so the golib csproj-level aliases (`uint64`, `float64`, `any`, …) that resolve everywhere else in the compilation are CS0246 inside `global using X = …;`. The alias-declaration emission (only) rewrites those names to their using-safe keyword/BCL equivalents: fiat's `type p224UntypedFieldElement = [4]uint64` emits `global using p224UntypedFieldElement = go.array<ulong>;`. Body code keeps the Go-visual alias names; already-safe names (`byte`, `bool`, `nint`, `go.@string`) are untouched, and the rewrite deliberately skips dot-qualified names so a package type sharing a builtin name is left alone. (Guarded by the `AliasStructComposite` extension `words` — an alias to `[4]uint64` used as a parameter type, output-compared.)

**An alias to an unnamed array/slice resolves through `types.Unalias` at type-switched decision points.** An alias is a `*types.Alias` (Go 1.22+) — neither the AST's `ast.ArrayType` nor the resolved `*types.Array` — so an emission that type-switches on the syntax node or the unresolved type misses it. Three sites resolve through `types.Unalias`: (1) the **`range` operand dispatch** — `for _, e := range w` on an alias-typed array would otherwise match no arm, which emitted the *whole loop* as a C# comment, a silent behavioral hole, and now fails the conversion (`GO2CS2008`); unaliased, it emits the array-value range form, `foreach (var (_, e) in range(w.ΔRangeSnapshot()))` (a range over an array value iterates a copy, see [`range` over an ARRAY VALUE iterates a COPY](labels-and-loop-variables.md#range-over-an-array-value-iterates-a-copy--the-snapshot-is-the-range-expressions-clone)). (2) the **composite-literal dispatch** — `words{10, 20, 30, 40}` emits the same `array<T>` builtin the unnamed literal uses, `array<uint64>([10, 20, 30, 40])`; the alias name renders as an Ident (not an `ast.ArrayType`), so it cannot take the composite-initializer bracket rewrite, and keeping it produced a C# collection initializer on the alias (`new words{…}` — CS1061, `array<T>` has no `Add`). (3) **`var` declarations** — a local or package-level `var w words` allocates the fixed-size backing (`words z = new(4);` / `internal static words gw = new(4);`) instead of `default`/uninitialized, whose null backing array throws NRE on the first element write. An alias to a *named* type is unaffected: unaliasing lands on `*types.Named` and the existing wrapper-struct arms apply, with the alias name preserved. (Guarded by the `AliasStructComposite` extensions — alias-typed range loop, composite literal, and local + global `var` with element writes, values vs Go.)

**A same-package alias TARGET carries the package's FULL namespace, not just its class.** An exported alias whose target is *lifted* into the package class — `type CorpusEntry = struct{…}` lifts its anonymous struct to a nested `CorpusEntryᴛ1` (and the same for an alias to a same-package named type) — must qualify that target with the package's whole namespace. For a package in a **nested** namespace (`internal/fuzz` → namespace `go.@internal`, class `fuzz_package`; `net/http` → `go.net` / `http_package`) the lifted type lives at `go.@internal.fuzz_package.CorpusEntryᴛ1`. A qualifier built from the bare `<pkg>_package` class alone would drop the intervening namespace segment, so `global using CorpusEntry = go.fuzz_package.CorpusEntryᴛ1;` — and the matching `[assembly: GoTypeAlias("CorpusEntry", "go.fuzz_package.CorpusEntryᴛ1")]` that every consumer replays verbatim through its `<ImportedTypeAliases>` block — would name a namespace that does not exist → CS0234 at the using-alias line and at every use. <!-- internal/fuzz's CorpusEntry, ×60, when this was fixed. --> The qualifier is taken from the same `packageNamespace` that emits the `namespace …;` declaration (minus the root, plus the class), so the target and the declaration always agree: `go.@internal.fuzz_package.CorpusEntryᴛ1`. A **top-level** package's namespace is exactly the root (`go`), leaving no intervening segment, so its target stays `go.<pkg>_package.…` — the emission is byte-for-byte unchanged there. (Guarded by the `NestedAliasUser` behavioral test — a top-level `package main` that imports its own nested `inner` subpackage, whose C# namespace is `go.NestedAliasUser`; `inner` exports an anon-struct alias `Entry`, and both `inner`'s own `global using` and the consumer's imported `global using innerꓸEntry` resolve to `go.NestedAliasUser.inner_package.Entryᴛ1`, values vs Go.)

**The whole RHS is namespace-ROOTED, at every nesting depth — the alias resolves at COMPILATION scope.** The two paragraphs above each close one hole in this wall; this is the wall. C# resolves a using alias's target *as if the immediately containing compilation unit had no using directives*, which puts it **outside** the file's `namespace go;`, **outside** the emitted `<pkg>_package` class, and with none of the csproj-level golib aliases in effect. Every other rendering in the converter elides the root namespace from nested names, because every other rendering lands *inside* `namespace go` — where the elision is legal and is what makes the emitted C# read like Go. Rooting only the outermost name would leave each type ARGUMENT under it naming nothing: `type names = []string` would emit `global using names = go.slice<@string>;`, CS0246 on `@string`. The same holds for `slice`, `error`, `complex64` and `ж`; for a same-package `Header` (which is `go.main_package.Header` at that scope); for a cross-package `io_package.Reader` (`go.io_package.Reader`); and for the BCL `Func`/`Action` of a func-type alias, since `System` is not in scope there either. <!-- When this was fixed, nine aliases produced seventeen CS0246. -->

The alias emission therefore renders in a **rooted-nesting** mode, in which the target *and* everything it nests carry full qualification:

```go
type Header struct{ Name string }

type nested = map[string][]Header
type fn = func(string) int
type rdrs = []io.Reader
```
<!-- illustration: adapted, owed a real excerpt -->
```csharp
global using nested = go.map<go.@string, go.slice<go.main_package.Header>>;
global using fn = System.Func<go.@string, nint>;
global using rdrs = go.slice<go.io_package.Reader>;
```

Four qualifiers are in play and they are not interchangeable: golib types root to `go.`, the BCL delegates to `System.`, golib's variadic delegate FAMILY (`Actionꓸꓸꓸ`/`Funcꓸꓸꓸ`) back to `go.`, and a same-package name to `go.<ns>.<pkg>_package.` — the mechanism of the paragraph above, applied at every depth rather than to the target alone (so the target needs no separately computed prefix). The csproj-alias names are the exception that proves the rule: `uint64`, `float64`, `any` and friends are not members of `go` at all, so they are **substituted** with the keyword or BCL type they stand for rather than rooted — the first paragraph's rewrite, moved inward. An alias whose target is ITSELF an alias resolves through `types.Unalias` before rendering, since a C# using alias may not name another using alias.

This is a **user-code** defect rather than a corpus one, and the standard library shows it for the type-ARGUMENT arm: its package-level aliases with type arguments are fiat's `p224`/`p256`/`p384`/`p521` field-element aliases, each `[4]uint64`, which take a C# keyword as their argument, so that arm moves nothing there. An end-user package that aliases a slice, map, channel or func type — the ordinary `type Handlers = map[string]Handler` — needs the rooted mode on its first build, as does a `-recurse` module conversion over a third-party type.

The **substitution** arm is the one with corpus sites. A csproj-alias name reaching the alias RHS as the WHOLE target must be substituted, not rooted — `go.int32` is **CS0234**, which the compiler rejects with "the type or namespace name `int32` does not exist in the namespace `go`", since `int32` is a `<Using Alias=…>` for `System.Int32` and not a member of `go` at all. `getUsingAliasSafeTypeName` could not catch it because that sweep deliberately skips dot-qualified names, exactly so a package type sharing a builtin name is left alone. The sites were all cgo `_C_*` typedefs in **darwin-exclusive** files (`os/user/darwin/cgo_lookup_syscall.cs`, `net/darwin/cgo_unix_syscall.cs`), which a default build never compiles (the default `$(GoTargetOS)` is `windows`). `type _C_int = int32` emits `global using _C_int = int;`, and the neighbours that were already right are unmoved — `_C_char = byte` (a C# keyword) and `_C_size_t = go.uintptr` (`uintptr` IS a real golib struct, so rooting it is correct). (Guarded by the `PackageAliasRootedTypeArgs` behavioral test — twenty-five package-level aliases covering golib element types, keyword element types that must NOT be rooted, same-package named types at one and two levels of nesting, a lifted anonymous struct and interface, a cross-package interface, both directional channel forms, both delegate spellings, and an alias to an alias, output-compared vs Go. Also pinned by `TestRecurseChannelOfHyphenatedModulePath`, whose assertion holds the rooted cross-package form.)

**A map in the RHS is rendered structurally, its key and value each through the same renderer.** The array, slice and channel arms always recursed into their element; a map fell through to `t.String()`, which spells what the map nests as text. Three things went wrong there. A nested alias kept its own name, which is a `global using` of the package and no member of its class: golang.org/x/tools' `internal/imports` declares `type PackageName = string`, `type Symbol = string` and `type References = map[PackageName]map[Symbol]bool`, and the last emitted `go.map<go.<ns>.imports_package.PackageName, …>`, CS0426, in the line itself, in the `GoTypeAlias` record importers declare from, and in every generator file that copies the spelling. A foreign type kept its bare package name (`go.fmt.Stringer`, CS0234). And a foreign type whose package path has a slash lost the map altogether, because the last-segment strip cut everything before the path's last slash, map header included: `map[string]http.Header` emitted `go.http.Header`. Each side now takes the arms every other position takes: an alias resolves to its target at any depth, a same-package name carries its class, and a foreign one its package's class. A func type nested in a map, slice or pointer takes the same structural render, each parameter and result through that renderer, so `map[PackageName]func(PackageName) int` emits `go.map<go.@string, System.Func<go.@string, nint>>` and a variadic tail takes the `Funcꓸꓸꓸ` family, as a top-level func alias already did; through `t.String()` both kept the alias's member spelling (CS0426) and the variadic element became `go..<ns>.Symbol`.

<!-- source: src/tests/Behavioral/UsingAliasMapTarget/lib/lib.cs:3, 4, 10 -->
```csharp
global using References = go.map<go.@string, go.map<go.@string, bool>>;
global using Hdrs = go.map<go.@string, go.slice<go.UsingAliasMapTarget.lib_package.Header>>;
…
global using Headers = go.map<go.@string, go.net.http_package.Header>;
```

(Guarded by the `UsingAliasMapTarget` behavioral test: ten map aliases in a library, an alias nested in the key, the value, a slice, an array, a channel and a generic argument, three foreign values, a func type nested in a map and a variadic one in a slice, and a root that declares its own map alias over the library's aliases, output-compared vs Go.)

**An alias of another package's alias of an unnamed struct or interface names that package's lift.** The package that declares `type Messager = interface{ Message() string }` lifts the interface to a named C# one and publishes it (`GoTypeAlias`). An importer that declares `type Messager = mid.Messager` has no lift of its own and cannot name the importer-side alias in a `using`, so the published name is written, through however many packages of aliases lie between: cockroachdb/errors declares `type SafeMessager = redact.SafeMessager`, and redact the same over its `interfaces` package.

<!-- source: src/tests/Behavioral/ForeignAnonInterfaceAliasAlias/main.cs:1 -->
```csharp
global using Messager = go.ForeignAnonInterfaceAliasAlias.inner_package.Messagerᴛ1;
```

An alias of the empty interface is `object` wherever it is declared. (Guarded by the `ForeignAnonInterfaceAliasAlias` behavioral test, and for a struct by `ForeignAnonStructAliasAlias`.)

**Rooting is IDEMPOTENT: an already-`global::`-rooted target is not rooted again.** The rooted mode
above prefixes the root namespace onto every name it renders, and one caller hands it names that are
already rooted — a **white-box test conversion**, whose test-alias qualifiers build a reference to a
production declaration with an explicit `global::` (`global::go.net.netip_package.uint128`). Prefixed
a second time that becomes `go.global::go.net.netip_package.uint128`, which is **CS7000** "unexpected
use of an aliased name": `global::` is the root, so anything in front of it is by construction not a
name. `net/netip`'s `export_test.go` re-exports two unexported production types this way
(`type Uint128 = uint128`, `type AddrDetail = addrDetail`); rooted twice, both alias lines would fail
to parse, and the package's tests with them. The renderer returns a `global::`
target unchanged, stated at the renderer rather than at the one caller, because every future caller
wants the same answer. (Guarded by `mixedKeyedComposite_test.go`'s
`TestRootedUsingAliasKeepsGlobalQualifier`, which asserts the rooted *and* unrooted renders both
leave such a name alone.)

**Two imported packages that share a name keep their own aliases, and a reference names its own package's target.** `a/foo` and `b/foo` are both `package foo`, so an alias name both publish (`Alias`, or the rename a method-colliding type is published under, `Kind` for `ΔKind`) has no single `global using`: neither is declared, and each reference resolves through the package go/types says it belongs to. Where a reference can only be written with the file's import qualifier, it spells the TARGET's member, the collision rename included, in every position: a declaration, a func type's parameter and result, a struct field of func type, and a conversion. logrus' `hooks/slog` test imports `log/slog` and logrus' own `hooks/slog`, both `package slog`, whose `Level` types are both renamed `ΔLevel`, so a field `mapper func(logrus.Level) slog.Level` emits `Func<logrus.Level, slog.ΔLevel>`; spelling the Go name, `slog.Level`, names no type (CS0426). The same holds when only ONE of the two publishes the name and the other declares a type of its own under it, provided this package uses that type: grpc's `status` exports `type Status = internal/status.Status`, genproto's `status` declares a struct `Status`, and go-control-plane's discovery service imports both (`markAliasKeysOfUnpublishedTypes`). (Guarded by `TestSameNamedImportsKeepTheirOwnTypeAliases`, `TestTypeKeepsItsPackageBesideASameNamedAlias` and the `SameNameImportAlias` behavioral test.)

**An exported alias of a package named by a C# keyword is found under the escaped name.** `type A = struct{…}` in a package
`in` is published as `@inꓸA`, and a type position that Go names `in.A` looks it up as that. `@in.A` names nothing (CS0426).
Guarded by `KeywordPackageTypeAlias`.

**An alias name another package's file cannot use is spelled by what it stands for.** An unexported alias is declared in its own package's assembly only, so where a caller reads one as a result type the TARGET is written: golang/protobuf's `func MessageName(m Message) messageName`, over `type messageName = string`, gives `@string name = proto.MessageName(m);`; `proto.messageName` names nothing (CS0426). An exported alias keeps its `global using` name in a composite literal also when the import's qualifier is renamed in C#: a file that imports `plugin`, beside a sibling package whose namespace is `plugin`, binds `Δplugin`, and the literal is written through the alias's own name.

<!-- source: src/tests/Behavioral/ForeignAliasSpelling/forms/gen/gen.cs:14 -->
```csharp
r.File = append(r.File, Ꮡ(new plugin_goꓸResponse_File(Name: n + ".go"u8, Content: "package "u8 + n)));
```

Two imported packages can have one name, and publish one alias name with it. Where the targets differ, a reference is written as the target of its own package. Where they are the same, `type Return interface{}` in two packages `ersatz`, the one alias `ersatzꓸReturn` (`object`) serves both, in a type assertion as in a signature; a mock that mockgen writes imports such a pair as `ersatz` and `ersatz0`. Guarded by `SameNamedImportAlias`.

A method forwarder in `package_info.cs` binds an import qualifier as the file of the method binds it. gin's `Engine` has methods over `*template.Template` and `template.FuncMap` of html/template, whose `FuncMap` is an alias of text/template's: `template` stays html/template's, and the alias is spelled `templateꓸFuncMap`. A file that reaches a package only through such a target is supplied its `using` under the renamed name too when a C# keyword names the package: apimachinery's `managedfieldstest` writes `Δinternal.TypeConverter` and declares `using Δinternal = …`. (Guarded by the `ForeignAliasSpelling` behavioral test.)

**Another package's generic, nested as a type argument at a type that carries a package path, is rendered in full.** The renderer reads a type's Go string and re-enters on each argument once it has rewritten the outer list to `<`/`>`. It found an argument's own list by `[` only, so in `lib.Pair[int, lib.Box[*pod]]` the inner `Box`'s list was missed, the scan for its package path ran into the `pod` path inside it, and the path stayed as written: `go.WitnessForeignCarrierAlias/lib_package.Box<…>`, a syntax error (CS1003) in the line, and the same spelling in the `GoTypeAlias` record importers read. A list now opens at the first `[` or `<` that is not a channel arrow `<-`. The same miss reached a nested argument under a channel, a pointer to a slice, and a func result; a nested argument at a basic type, and every composite at the top, rendered right before and are unmoved.

<!-- source: src/tests/Behavioral/WitnessForeignCarrierAlias/main.cs:2 -->
```csharp
global using PodBoxes = go.WitnessForeignCarrierAlias.lib_package.Pair<nint, go.WitnessForeignCarrierAlias.lib_package.Box<go.ж<go.main_package.pod>>>;
```

An alias of another package's shape-witness carrier names the carrier's witness after its declared arguments, as every other spelling of the type does ([generic constraints](generic-constraints.md#a-conversion-at-a-generic-types-own-type-parameters-is-recorded-by-the-types-definition)). (Guarded by the `WitnessForeignCarrierAlias` behavioral test, red at the seat base, and by `TestRenderNestedForeignGenericArguments` in the converter: five rows that rendered the path unconverted, and six control rows.)

**An exported alias of the empty struct.** `type None = struct{}` publishes `GoTypeAlias("None", "go.EmptyStruct")`, golib's one
empty struct, and an importing package declares `global using libꓸNone = go.EmptyStruct;`. Until 2026-12-24 the importer passed
the target through the identifier sanitizer, which renames a Go type called `EmptyStruct`, and wrote `go.ΔEmptyStruct` (CS0234).
A target that golib itself declares is taken as it stands. (Guarded by the `ExportedEmptyStructAlias` behavioral test.)

## Generic Type Aliases

A Go 1.24 generic alias (`type A[T any] = Box[T]`) cannot be a C# `using` alias: a `using` directive cannot declare type parameters (`using A<T> = Box<T>;` is CS1002), and a closed alias cannot take type arguments at a use (CS0307). A Go alias *is* its target (identity, method set, assignability), so the converter renders the target wherever the alias is named:

```go
type P[K comparable, V any] = Pair[K, V]
type StrPair[V any] = Pair[string, V]
type IntMap[V any] = map[int]V

func swap[T comparable](p P[T, T]) P[T, T] { return P[T, T]{Key: p.Val, Val: p.Key} }
m := IntMap[string]{1: "one"}
```
<!-- source: src/tests/Behavioral/GenericTypeAlias/main.cs.target:15-20, 32 -->
```csharp
// type P[K comparable, V any] = Pair[K, V]
// type StrPair[V any] = Pair[string, V]
// type SP[V any] = StrPair[V]
// type IntMap[V any] = map[int]V

internal static Pair<T, T> swap<T>(Pair<T, T> p) { return new Pair<T, T>(Key: p.Val.ΔCopy(), Val: p.Key.ΔCopy()); }
…
var m = new map<nint, @string>{[1] = "one"};
```

- **Declaration.** The alias emits a one-line comment holding its Go text, and nothing else: no `global using` and no `GoTypeAlias` record. A record would reach every importer as a `global using` over an unbound `go.T`, breaking packages that never name the alias.
- **Uses.** `genericAliasTarget` (typeNameResolution.go) answers `types.Unalias(t)` for a `*types.Alias` with type arguments or type parameters. `getAliasQualifiedTypeName` and `getFullyQualifiedTypeName` call it first, and a composite literal whose type syntax names a generic alias renders the resolved target instead of the syntax. An alias of an alias resolves all the way (`SP[bool]` → `Pair<@string, bool>`), and a cross-package target takes the file's import alias (`ga.Box<nint>`).
- **A conversion** to an instance of the alias is a cast to the instance's own type: `Keyed[int](nil)` is `(map<nint, @string>)default` and `Num[string](i)` is `((int64)i)`. The type name itself resolves to the alias as it is declared, so `isTypeConversion` takes the instance from the type of the expression that is called, as it does for a generic defined type (`isUninstantiatedGeneric`). A literal converted to an alias of `[]rune`, generic or not, goes through `@string`, as `[]rune("héj")` does: `slice<rune>((@string)"héj"u8)`. (Guarded by `GenericAliasConversion`.)
- **An alias declared in a generic function** of a type built from the function's parameters (`type list = []T`, or `type alias = key` with `key` a type of the function) is its target at each use too, for its `global using` would name a `T` that is out of scope there. (Guarded by `GenericFuncLocalIdentity`.)
- **A generic type over the empty interface** (`type E[T any] interface{}`, `type A[K comparable, V any] any`) is written as `any` at each use, in its own package and in others, and its declaration is a comment. Without parameters such a type is a `global using` of `any`, which has no generic form either. (Guarded by `GenericEmptyInterface` and `TestAGenericTypeOverTheEmptyInterfaceIsAny`.) A generic type over an interface with methods is refused (`GO2CS2024`).
- **Plain aliases are untouched.** An alias without type parameters, including one over an instantiated generic (`type IntBox = Box[int]`), keeps its `global using`, its record and its name at every use.
- **Not supported:** a generic alias whose target is an anonymous struct or interface type (`type Cell[T any] = struct{ Row, Col T }`). The converter reports it with a conversion warning and does not yet convert it: the declaration emits only the comment, and a use does not compile. Its target is a different anonymous type per instantiation, and lifting it as a generic type of its own would make `Cell[int]` a different type from `struct{ Row, Col int }`.

Guarded by the `GenericTypeAlias` behavioral test (with `GenericTypeAliasLib` and `GenericTypeAliasBystander`, a consumer that never names an alias) and by `TestGenericTypeAliasRendersItsTarget` and `TestPlainTypeAliasKeepsItsName`.

**A func-type alias target is built from its signature.** `type DurFn = func(time.Duration) int` emits `global using DurFn = System.Func<go.time_package.Duration, nint>;`, and a variadic `type Var = func(...int) int` emits `global using Var = go.Funcꓸꓸꓸ<nint, nint>;`. `usingAliasDelegateType` renders each element in its rooted form and roots the delegate family at `System.` (or `go.` for the variadic family). Named results keep their names in the tuple (`(nint n, bool ok)`). An importer reads the record's `System.`-rooted target as it is, never qualifying it into the declaring package's class. (Guarded by the `AliasImport` behavioral test, with `AliasImportLib`.)

**An exported alias of an unexported type makes that type public.** Go lets any importer name the target through the alias: logrus declares `type MutexWrap = mutexWrap`, and testify declares `type CompareType = compareResult`. Every importer declares each exported alias of an import as a `global using` over the target, whether it uses the alias or not. An `internal` target would therefore fail in every importing assembly (CS0122). `collectPublicizedTypes` treats an exported alias like any other exported surface. It publicizes the unexported types the alias's target exposes, and the usual cascade then makes their exported methods public. An alias declared in a `_test.go` file is the exception, because only the package's own tests can see it, and they already have internal access. runtime's `export_test.go` (`type G = g`) is the standard library's case: widening `g` there would contradict production's `internal` declaration (CS0262). The standard library has no exported alias of this kind in production code. (Guarded by the `ExportedAliasUnexportedTarget` behavioral test, with one used and one unused alias across assemblies, and by `TestAnExportedAliasPublicizesItsUnexportedTarget`, `TestAnUnexportedAliasPublicizesNothing` and `TestATestFileAliasPublicizesNothing`.)

<!-- Docs review 2026-10-22: point-in-time figures moved out of the prose (not re-measured by any guard).
     Rooted aliases: the converted standard library declared exactly four package-level aliases with type
     arguments; six darwin _C_* sites carried the substitution defect. net/netip: all 266 verdicts. -->

---

[← Generic Constraints](generic-constraints.md) · [Index](README.md) · [Delegates to Value Receiver Instances →](value-receiver-delegates.md)
