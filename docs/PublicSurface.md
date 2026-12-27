# What go2cs promises to C# code that uses it

A C# project that references a `go.*` or `nugetgo.*` package, or calls code go2cs converted, binds to names that go2cs
chose. This page says which of those names are a promise and which are not, and how a promised name may change.

There are three tiers. Every consumer-visible name is in one of them, or is a [contract member](#contract-members) of
a type, which goes with that type.

## Tier 1: frozen

These do not change. A change to any of them is a break, and takes the [deprecation path](#how-a-promised-name-changes).

- **The exported surface of a Go package that is not `internal` or `vendor`.** Every exported Go type, function,
  method, constant, variable and field keeps the C# name and shape go2cs gives it. When Go itself removes or
  renames one in a new Go release, the converted package follows Go; that is Go's own compatibility promise, not a
  go2cs change.
- **The type mapping.**
  - Go's numbers map by size, with `int` and `uint` as `nint` and `nuint` and `rune` as `int`
    ([Numbers](ConsumingGoFromCSharp.md#numbers)).
  - `string` is `go.@string`.
  - A function with several results returns a C# tuple.
  - A method with a pointer receiver takes `ref T` or `ж<T>`.
  - An exported package variable is a static field, or a `ref` property when Go code takes its address (`os.Args`).
    <!-- 2026-11-15 (P4, docs audit Q4): was "is a `ref` property"; only an address-taken variable is one
         (src/core/os/linux/proc.cs `ref slice<@string> Args`), while io.EOF and strconv.ErrSyntax are plain
         `public static` fields (src/core/io/io.cs:42#4fa719, src/core/strconv/number.cs:278#175db4). -->
  - Slices, maps, channels, arrays and pointers are golib's `slice<T>`, `map<K, V>`, `channel<T>`, `array<T>` and
    `ж<T>`.
- **golib's consumer API.** The types a C# program uses directly: `@string`, `slice<T>`, `map<K, V>`, `channel<T>`,
  `array<T>`, `ж<T>`, `error`, the numeric types such as `complex128` and `uintptr`, `builtin` and its functions
  (`len`, `make`, `append`, `nil`, `goǃ` and the rest), and the exceptions below. The full list is
  `src/core/golib/PublicSurface.golib.txt`; a type that is not on it is tier 2. With `using static go.builtin`
  outside namespace `go`, write `go.array<T>` and `go.slice<T>` to reach those types' static members
  (`go.array<T>.Alias`): the builtin functions `array<T>(…)` and `slice<T>(…)` are found first (CS0119).
- **The exceptions a consumer catches.** `PanicException` and `GoErrorException`, their names and their properties.
- **Package IDs and the version scheme.** A standard-library package is `go.<import path>` (`go.encoding.hex`), a
  converted module's package is `nugetgo.<package path>` (`nugetgo.github.com.google.uuid`), and a version is the Go
  release followed by a fourth number that counts go2cs's builds of it (`1.26.11.1`).
- **`go2cs/source-metadata.txt`**, the file in every package that names the Go release and the go2cs build it came
  from. Its format is frozen; tools read it.

## Tier 2: stable within a Go minor release

These are what converted code itself uses. They do not change between revisions of one Go minor release (1.26.x).
They may change when the [break floor](ConsumingGoFromCSharp.md#the-break-floor) moves, and only then. C# code should
not name them, and IntelliSense hides them: each carries `[EditorBrowsable(EditorBrowsableState.Never)]`.

- **Generated plumbing**: the interface adapters (`SжI`, `SᴠI`), the `{pkg}_package_asserts` classes, the promoted
  method hosts (`…ᴛpkg`, `…ᴛxpkg`, and `…ᴛpromoted` where it carries a promoted method's `ж<T>` form), the
  field-access token classes, constraint proxies, the canonical delegate fields (`Fᶠ`), and a named pointer type's
  `DerefOrNull`.<!-- 2026-12-06, claude/h-same-name-deep-gen: the `<pkg>ᴛ<struct>ᴛ<interface>ᴛpromoted` class turns public
  only when it holds the `ж<S>` form of a method an interface promotes from below a struct embed, and then carries
  [GeneratedCode, DebuggerNonUserCode, EditorBrowsable(Never)] as StructTypeTemplate's promoted host does; COORD's
  condition on accepting the same-class placement. -->
- **golib's emitted-code API**: the `Go…` attributes (`GoImplement`, `GoRecv`, `GoPromoted`, `GoType` and the rest),
  the adapter and type registries, `StandardBox<T>` and the other box classes, `GoFrame`, `sstring`, `UntypedInt`,
  and the runtime classes in namespace `go.golib`. Those that live in namespace `go` are listed in the baseline's
  `[go-tier2]` section. Adding one there is a reviewed decision, cited beside it; any other new golib name goes in
  `go.golib`.<!-- 2026-11-23 .5 docs pass (P1), UX-7: "needs a COORD ruling" reworded without the process term. -->
- **`GoFrame` is a plain struct, not a `ref struct`.** It holds the deferred calls of one call of a converted function.
  Through go.* 1.26.11.1 it was a `ref struct`, so the C# compiler refused to copy, store, box or capture it. Now the
  source generator go2cs-gen refuses those uses with error [`GO2CS0016`](DiagnosticCodes.md), which names the site: a
  frame may only be a local initialized to `default`, a `ref` parameter or argument, or the receiver of its own
  members. Hand-written C# that follows the converted `defer` pattern keeps the frame a local and passes it only by
  `ref`. The rule runs even where `RunAnalyzers` is `false`, and no severity setting, `NoWarn` or pragma turns it off.
  With `RunAnalyzers` set to `false`, one part is not checked: a use that binds only with code another source
  generator writes, such as a `defer(…, ref ᒐ)` whose lambda names a generated member. go2cs-gen's analyzer
  `GoFrameRuleAnalyzer` checks those uses, and analyzers do not run in such a build. F# and Visual Basic get no check.
  <!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: the GoFrame disclosure (CQ-6). The ref-struct drop is
       1b8cc2658c (with 95165eb212, partial struct), landed by the train 3 merge 1c9c6a224e (claude/g-mn-proto-b1
       1cfee4a63e); GO2CS0016 and the analyzer net landed by the train 3 merge da3273f975 (claude/h-mn-origin-table
       1fc98cd07c). The RunAnalyzers caveat is read from GoFrameRuleAnalyzer's remarks (src/gen/go2cs-gen), the
       GO2CS0016 row in DiagnosticCodes.md and PLAN-public-surface-stability.md ("The GoFrame rule is reported from the
       source generator", item 8, 2026-11-20). GoBreakFloor is still 1.26.11.1 at 97cca467a2. -->
- **`GoexitException`**: `runtime.Goexit` unwinds with it. Catching it is not supported.

A type in a generated host is plumbing, but its methods are not. The promoted methods a host carries are part of the
Go method set, so they stay visible in member completion; only the host's own name is hidden.

## Contract members

go2cs-gen also writes public members onto the Go types themselves. Those a C# caller binds to are contract members:
they stay visible and go with the tier of the type they belong to. They are:

- the value contract of a Go type: its constructors, its operators and conversions (`==` against `nil`, `implicit`
  from `nil`), `Equals`, `GetHashCode` and `ToString`;
- overloads of a name the Go declaration has: the `ж<T>` form of a method, and the `@string` form of a function that
  takes `sstring`;
- field accessors (`Ꮡfield`), a named pointer type's `Value`, `ValueSlot`, `IsNull` and `IsNilPointer` and its `of`
  and `at` views, and `ΔClone`, `Make`, `Wrap` and `Source`.

On a named slice, array, map or channel type, a Go method named `Make`, `Wrap` or `Source` takes that name, and the
wrapper's own member becomes an explicit interface implementation. `ΔClone` never meets a Go method: its `Δ` keeps
a Go method named `Clone` from colliding with it.
<!-- 2026-11-30, from G's answer (relayed by COORD 081937Z) to the visitor docs audit row on this list. Read at
     4e3850f0b8: the `ClaimableMembers` list in each wrapper template under
     src/gen/go2cs-gen/Templates/InheritedType/ (the slice, array, array view, map and channel templates). Wrap is
     on the slice wrapper only; Make on slice, array, map and channel; Source on slice, array and array view. -->

Any other generated public member is hidden. The list is checked: GenTests' `HiddenPlumbingTests` fails on a generated
public member that is neither hidden nor one of these.

## Tier 3: no promise

These can change in any release. Only the first item is marked in the packages.

- **Go `internal` and `vendor` packages.** They are public to .NET, as Go's import rule has no .NET equivalent, but
  Go changes them freely between releases. Do not reference them. Each one's assembly records the root Go allows to
  import it (`[assembly: GoInternalRoot]`), its package class is hidden from IntelliSense, and C# that names one of
  its types from outside that root gets warning [`GO2CS0022`](DiagnosticCodes.md). The warning may become an error
  at a release whose notes say so.
- **Glyph-named temporaries** in converted code, and everything a build writes under `obj/`.
- **Generated names for anonymous types.** A Go struct or interface type written without a name becomes a C# type
  whose name the converter makes up, such as `With_R0`. The first package that writes the type declares the C# type, and
  the packages that import it use that one. The type is public so that they can; its name is hidden from member
  completion, and it can change between releases. Name the declared Go type instead.
  <!-- COORD ruling 2026-11-20 (20261120T174811Z, on board (jj)): a generated lift name (Box_T, pair_T, With_R0) is not a
       stable public surface; it names an anonymous Go type the Go source never names. The (jj) cut removed
       InlineConstraintLift's Box_T and pair_T, which now reuse Show_T. -->
- **Tuple element names.** A Go result rename changes them. Use positional deconstruction when it matters.
- **Thread identity.** Which OS thread runs a goroutine, and whether code after a blocking call resumes on the same
  thread. `runtime.LockOSThread` is the way to pin a goroutine to its thread.
- **Platform-specific surface.** `syscall`, `runtime` and `os` differ per platform. A package's `lib/` folder holds
  the Windows build, and a C# project compiles against it.

## Diagnostic codes

- A `GO2CS` diagnostic code is never reused for a different diagnostic. A retired code stays retired
  ([Diagnostic codes](DiagnosticCodes.md)).
- A diagnostic's severity only tightens (a warning can become an error, never the reverse), and only at a release
  whose release notes say so.
- A converter flag's default does not change within a Go minor release.

## MSBuild properties

For a project that references `go.*` or `nugetgo.*` packages:

| Property | Default | What it does |
|:--|:--|:--|
| `GoConsumerUsings` | on | The global `using go;` and `using static go.builtin;`, and each directly referenced package's namespace. `false` turns them off. |
| `GoGlobalPackageAliases` | off | Also a global alias per referenced package, named for the Go package (`hex` for `go.encoding.hex_package`). |
| `GoAllowBelowBreakFloor` | off | Builds against a package below the break floor, or a project converted below it, with a warning instead of [`GO2CS3002`](DiagnosticCodes.md) or [`GO2CS3005`](DiagnosticCodes.md). |
| `GoBreakFloor` | the release's floor | The break floor itself. A `Directory.Build.targets` can lower it; the project file cannot. |
| `GoCompileRuntimeIdentifier` | the build's RID, else the host's | The platform whose build of a platform-split package the project compiles against. |
| `GoRidCompileAssets` | on | Compiles against that platform's build. `false` compiles against `lib/` (Windows). |
| `GoAllowReferenceFlavor` | off | As a global property only (`-p:`): runs the Windows build on a platform the packages do not ship, instead of `GO2CS3003`/`GO2CS3004`. The program does not warn at start-up that it was built for another platform. |
| `GoCopyPackageSymbols` | on | Copies the packages' `.pdb` files to the output, so a Go traceback prints file and line. |
| `GoKeepSymbolsLoose` | on | Keeps those `.pdb` files beside a single-file publish. |
| `GoInternalPackageWarning` | on | Warning [`GO2CS0022`](DiagnosticCodes.md) where C# names a type of a Go `internal` or `vendor` package. `false` turns it off. |

For a converted project that builds against a local standard library: `GoTargetOS` (`windows`, `linux` or `darwin`)
and `GoTargetArch` (`amd64` or `arm64`) pick the platform build of each package. Together they name one of the
targets the standard library is laid out for: `windows/amd64`, `linux/amd64`, `darwin/amd64`, `linux/arm64` or
`darwin/arm64`. `GoCopyReferencesToLibraryOutput` (on, .NET's default) copies everything a converted library
references into the library's output folder; `false` leaves the copies out
([ConvertingAModule.md](ConvertingAModule.md#less-disk-for-a-build)).

Other properties go.lib sets are internal and can change.

## How a promised name changes

A tier-1 or tier-2 name changes in one of two ways, and no other:

1. **When the old name can coexist with its replacement**, the old one stays for one release, marked `[Obsolete]`
   with the replacement named, and is removed in the next.
2. **When it cannot**, the change ships as a set:
   - the [break floor](ConsumingGoFromCSharp.md#the-break-floor) moves to the release that makes it, so a package
     built against the old surface stops the build by name instead of failing at run time;
   - the package's compatibility check records the change;
   - the release notes have an "Upgrading" section that says what changed and what to do;
   - every published `nugetgo.*` package is rebuilt against the new release.

Before each release, the previous release's C# consumer program (`src/tests/CSharpConsumer`) is built unchanged
against the new packages and must pass all its checks ([`release-smoke`](CIMatrix.md), arm H). That build fails when
a name the program uses is changed any other way; a name it does not use is not tested there. golib's own tier-1
types and members are held line by line by its baseline, `src/core/golib/PublicSurface.golib.txt`, whose test fails
on any change to them.

A release that breaks by design, the second way above, makes that build red on purpose. Its release smoke then builds
an updated consumer, named with the `consumer_ref` input, and must cite the break with `consumer_override`:
`floor=<the moved break floor>;news=<the release notes>`. The arm refuses the override unless the floor is the one the
tree declares and lies above the previous release, and the release notes hold an "Upgrading from <previous release>"
entry. Its verdict line then reads OVERRIDE, so the exception is visible in the release's record.

<!-- The contract adopted by the owner, 2026-11-11 (docs/PLAN-public-surface-stability.md, ruling block; OQ3 and the
     "freeze and document" items; seat C1). Sources: the type mapping, docs/ConversionStrategies.md; the MSBuild
     properties, src/core/golib/buildTransitive/go.lib.targets and go.lib.symbols.targets (GoTargetOS:
     docs/ConvertingAModule.md); the break floor and GO2CS3002/3003/3004, docs/ConsumingGoFromCSharp.md and
     docs/DiagnosticCodes.md; the code-reuse precedent, GO2CS2004; the package compatibility check,
     src/tools/pushnuget/GoApiCompat.psm1 and each package's CompatibilitySuppressions.xml. The golib baseline file
     and its test, the generated-plumbing marking and the interface rule below land in the same seat. -->

## Go interfaces you implement in C#

A C# class can implement a converted Go interface, as
[`io.Writer`](ConsumingGoFromCSharp.md) does in the consumer guide. go2cs never adds an abstract member to a
Go-named interface. Anything it adds is either implemented on the interface itself or lives on a separate interface,
so a class written against one release keeps compiling against the next.
