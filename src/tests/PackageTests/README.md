# Converted package-test fixtures

`ConvertedTestHarness` is the end-to-end fixture for the opt-in converted Go test path (`-tests`).
It covers same-package access to an unexported declaration, an external `package p_test` with both
the named and the DOT self-import form (`. "go2cs/convertedtestharness"` — the shape the
`unicode/utf8` first-proof package requires), typed discovery, `TestMain`, duplicate parallel
subtests, cleanup, `TempDir`, and a `testdata` fixture read from the isolated working directory. (Invalid
test names like `Testlower` cannot live in the fixture — `go test`'s default vet `tests` analyzer
refuses to build them — so non-registration is guarded by the converter's `TestIsGoTestName`.)

From the repository root, build the converter (`go build -o bin/go2cs.exe .` in `src/go2cs`) and run:

```text
go2cs -tests -test-action all -go2cspath <repository>/src <repository>/src/tests/PackageTests/ConvertedTestHarness
```

The command converts production and test sources, builds and runs the generated C# host in an
isolated process, captures a clean `go test -json -count=1` baseline, and compares terminal
results by full Go test name. Artifacts (converted `.cs`, the `.tests.csproj`, the manifest, and
the comparison/results files) are regenerated in place and are gitignored.

⚠ **A `validated` result also writes two files OUTSIDE this directory, and they must be restored.**
`publishesRosterArtifacts` (`src/go2cs/validationProofPages.go`) admits any unfiltered `validated`
comparison, and it does not ask whether the converted package is a corpus package — so a successful
run of this fixture writes `docs/validation/current/go2cs.convertedtestharness.md` and adds an index
row to `docs/validation/index.md` pointing at `src/core/go2cs/convertedtestharness`, a package that
does not exist. Neither file is gitignored. Restore both after a run
(`git checkout -- docs/validation/index.md` and delete the untracked page), and read an unfiltered
`git status --porcelain` rather than a filtered one. The structural remedy is the predicate the
validation-pack block already uses for the same population — `rewriteOfCorePackage`, an
output-location test no fixture satisfies — but changing that gate risks silently un-publishing a
real roster row's proof page, so it is a ruling for the roster owner rather than a fixture-side fix.

# `TwinTestHost`: the test host runs a test's twin under M:N

`TwinTestHost` is `ConvertedTestHarness`'s sibling for the M:N twin path (docs/phase4/DESIGN-mn-test-twin.md). It is
a separate module because its test host is built WITH TWINS (`GoTwinsFor` names the production and the test project)
and run with `GO2CS_MN=1`, which `ConvertedTestHarness` must never be. `test-twin-test-host.ps1` converts it with
`go2cs -tests`, builds the twinned host, runs it once per test and reads the scheduler's `READING` line
(`GO2CS_MN_READING=1`). With no twin path the scheduler never starts and prints no `READING` line, which the script
reports as zero parks.

```text
pwsh src/tests/PackageTests/TwinTestHost/test-twin-test-host.ps1 [-Go2cs <converter>]
```

Fourteen arms:
- A parking test runs as its twin (parks > 0), and stays plain with `GO2CS_MN` unset.
- A test with no twin runs plain.
- `t.Fatal` inside the twin fails the test, not the host. `t.Fatal` from a goroutine the test started is still refused.
- A `t.Parallel` test runs as its twin.
- At `GOMAXPROCS=1` a serial twin waiting behind a `t.Parallel` gate is sensed (`sensed >= 1`). With
  `GO2CS_MN_SENSE=0` the same reads `sensed=0`. The serial test is in `zserial_test.go` because it must sort after
  `twin_test.go`: tests run in file-name order.
- A panic, a `runtime.Goexit` and a `t.Skip` inside the twin each give the plain path's verdict, and each is run plain
  too, as its control.

Four of the tests fail on purpose, under `go test` too. `convert` and `build` publish no proof page, so a run leaves
only the gitignored artifacts. The script does not remove the C# emitted for a Go file that no longer exists: after
renaming or deleting a fixture file, `git clean -fdX` this directory first, or the stale `.cs` builds beside the new.

# `MainInitTestHost`: the test host of a package `main` initializes the program

`MainInitTestHost` is a package `main` outside the standard library with an `init` function, an imported package `lib`
with one of its own, and a test file whose `init` appends to what `main`'s set. Go initializes `lib`, then `main`, then
the test file, before the first test, so `TestMode` wants `ready+testlib-ready`. The converted test host references
the program's assembly and has its own `Main`, so the program's entry point never runs: the program's initialization
has to run from its module initializer there (`builtin.initProgram`). `test-main-init-test-host.ps1` converts `lib`
in place, converts the fixture with `go2cs -tests`, runs the host and reads `TestMode`'s verdict.

```text
pwsh src/tests/PackageTests/MainInitTestHost/test-main-init-test-host.ps1 [-Go2cs <converter>]
```

Red before the fix (2026-12-01): `main`'s `init` never ran and `TestMode` read `+testlib-ready`. `convert` and `run`
publish no proof page, so a run leaves only the gitignored artifacts.

# `ConsumerUsings`: the consumer usings gate

`ConsumerUsings` is the consumer fixture for the global usings go.lib's `buildTransitive/go.lib.targets`
gives every project that references a go.* or nugetgo.* package: `using go;` and
`using static go.builtin;`. Its `Program.cs` declares neither, so it compiles only if the package
supplies them. `test-consumer-usings.ps1` restores it from ONE feed into a fresh package cache and runs
two arms:

- a build and run with no usings in the source;
- a control that proves the arm can fail: with `-p:GoConsumerUsings=false` the build must fail with
  CS0246.

```text
pwsh src/tests/PackageTests/ConsumerUsings/test-consumer-usings.ps1 -Version <go.lib version> [-Source <feed dir or URL>]
```

Against a go.lib published before the usings existed, `-TargetsFile src/core/golib/buildTransitive/go.lib.targets`
imports the working-tree file explicitly. That is how the gate was read red-first, against the published
1.24.13.3: without the file the first arm FAILS with CS0246 and CS0103; with it, both arms PASS.

# `RollForward`: a program built against the packages runs on a newer major .NET

`RollForward` is the consumer fixture for go.lib's roll-forward default in `buildTransitive/go.lib.rollforward.targets`
(imported by `go.lib.targets`, and by the output root of a `go2cs -recurse` conversion in local-reference mode): an
executable that references the packages gets `RollForward=Major`, so on a machine with only a newer .NET (no 10.0
runtime) the program still starts, while a machine that has .NET 10 keeps running it on .NET 10.
`test-roll-forward.ps1` restores it from ONE feed into a fresh package cache and reads the `runtimeconfig.json` each
arm writes:

- GREEN: an executable gets `"rollForward": "Major"`;
- WINEXE: so does a Windows GUI executable;
- TEST PROJECT: so does a test project shaped like a converted test host (`IsTestProject`, `OutputType` Exe);
- USER WINS: a `RollForward` the project sets (LatestPatch, assigned in the project body from the fixture-only
  `FixtureRollForward`) is kept. A `-p:RollForward` would be a global property, which no imported file can override,
  so it could not test the clause;
- TEMPLATE: with a `runtimeconfig.template.json` that sets `rollForward`, the template's value is the only key written;
- LIBRARY: with `-p:OutputType=Library` the property stays unset;
- CONTROL: a project-set `Disable` is written as such, proving the arm can fail;
- LOCAL REFS: a program that references golib's PROJECT, under an output root whose `Directory.Build.targets` carries
  the converter's own import line, gets `Major` and runs; LOCAL REFS, NO IMPORT is the same program without the line,
  which writes no `rollForward` and, under `-DotnetRoot`, fails to start.

With `-DotnetRoot <root>`, a dotnet root with no 10.0 runtime, the GREEN build is also RUN there and must start on a
newer major, and the CONTROL build must fail to start with the missing-framework error. With `-TargetsFile`, a
PUBLISHED arm builds from the package as published, without the working-tree file, and a PUBLISH arm publishes
self-contained with and without it and expects the same warnings.

```text
pwsh src/tests/PackageTests/RollForward/test-roll-forward.ps1 -Version <go.lib version> [-Source <feed dir or URL>] [-TargetsFile <go.lib.targets>] [-DotnetRoot <dotnet root without 10.0>]
```

Read red-first against the published 1.26.11.1 with an isolated .NET 11.0.100 SDK as `-DotnetRoot`: the PUBLISHED
arm writes no `rollForward` and fails to start, and with the working-tree file every arm PASSES and GREEN runs on
runtime 11. Each clause of the property's condition was removed on a copy of the file, and each turned exactly its own
arm red: the empty-value clause USER WINS and CONTROL (the two project-set values), the template checks TEMPLATE (the
SDK then writes `rollForward` twice), `WinExe` WINEXE, and the `OutputType` clause LIBRARY.

# `LocalRefsPlatform`: a local-reference conversion builds its own platform, from a clean tree

`test-local-refs-platform.ps1` converts a small module with plain `go2cs -recurse` against a runtime root extracted
from git (tracked files only, so no `bin`/`obj` can hide a skipped restore) and runs these arms:

- DEFAULT: `dotnet build` and `dotnet run` with no flags build the program and print what `go run` prints. The output
  root's props default `GoTargetOS`/`GoTargetArch` to the platform the tree was converted for, and its targets hand the
  same two values to NuGet's restore walk, which ignores the `ProjectReference` metadata the build honors. It also
  checks the output root's `.artifacts/gen` holds one directory per converted project, so a misspelt guard on that
  redirection fails here (read red with the guard's token property misspelt);
- OVERRIDE: `-p:GoTargetArch=riscv64` beats the default and reaches the referenced runtime, whose layout check refuses
  `<host GOOS>/riscv64` by name;
- IN-PLACE: `deploy-core.ps1 -Target` stages the same root, and plain `go2cs -recurse -go2cspath <deploy root>`, with no
  output root, converts into the deploy root itself. The conversion keeps deploy-core's `Directory.Build.props` and
  writes only its targets, so the platform default is the one deploy-core recorded; `dotnet build` and `dotnet run`
  with no flags build the program and print what `go run` prints.

Six more arms are about what a library's build folder holds (golib's `go.lib.output.targets`):

- OUTPUT, read after the DEFAULT and the IN-PLACE build: the folder of each library, the fixture's `greet` package and those
  of the standard library, holds its own assembly and no copy of what it references;
- COPIES: with `-p:GoCopyReferencesToLibraryOutput=true` the copies are there, as .NET makes them;
- OLD COPIES: where such copies lie in a library's folder and one is out of date, the build warns, names the folder and
  deletes nothing;
- PUBLISH: `dotnet publish` of the library itself writes what it references too, and its build folder stays as it is;
- NOT PASSED ON: a program with `DisableTransitiveProjectReferences=true` that references a library alone gets what the
  library references, and runs;
- TWIN: a second fixture, `vendored`, brings its own `golang.org/x/net/dns/dnsmessage` (a local `replace`, so nothing is
  downloaded) beside `net`, which imports the standard library's copy of that package. The program and its `-tests` host run
  and pass: the host's project names both packages. They pass again with the standard library's package taken out of that
  project, which is how go2cs 1.26.12.2 and earlier write it.

```text
pwsh src/tests/PackageTests/LocalRefsPlatform/test-local-refs-platform.ps1 [-Converter <go2cs>] [-Repository <clone>]
```

Read red-first on linux-x64: with the restore half removed from the converter, DEFAULT stops on `NETSDK1004` for a
project the runtime references only on linux (release-smoke 45729437375 read the same on both linux legs), and
OVERRIDE still passes; with it, both arms PASS. IN-PLACE read red-first on linux-x64 with the converter at 582c50e1dd:
`CS2021` for `deploy/core/internal/godebugs/gen/`, because the targets' generator-output path read two properties only
the converter's own props defines; with the guard all three arms PASS. With no flags, IN-PLACE read red at
148d7a8f68, whose deploy-core recorded no platform (the linux build compiled the windows runtime); green once
deploy-core records it. TWIN read red on linux-x64 at b097a82c07: the copies were gone, and nothing else
brought the package that the project leaves out.

# `BreakFloor`: a package built below the go.* break floor fails the build

`BreakFloor` is the consumer fixture for go.lib's break floor: the `GoCheckBreakFloor` target in
`buildTransitive/go.lib.targets` fails the build, as `GO2CS3002`, for each package built below `$(GoBreakFloor)`,
the newest go.* release that changed members compiled code binds (`docs/phase4/DESIGN-go-break-floor.md`). The
fixture references go.fmt and one revision of hashset, whose `NewHashSet` loops over a slice, the member B3 changed
in go.* 1.26.10.3. `test-break-floor.ps1` restores it from ONE feed into a fresh package cache and runs five arms:

- BELOW: a hashset revision built below the floor must fail the build with `GO2CS3002` naming it, and leave `bin/`
  empty, because the floor stops the build before CoreCompile. Without the floor it restores and builds clean, then
  throws `MissingMethodException` at `NewHashSet`;
- AT: a hashset revision built on the floor release builds and runs;
- OPT-OUT: BELOW with `-p:GoAllowBelowBreakFloor=true` builds with `GO2CS3002` as a warning, and its run throws
  `MissingMethodException`, the risk the warning names;
- LIBRARY: an application references a library project that references the BELOW revision and opts out. The library
  builds with the warning; the application's own build fails with `GO2CS3002` naming hashset, which reached it
  through the ProjectReference, and leaves its `bin/` empty;
- MULTI-TFM: BELOW with `TargetFrameworks` net10.0 and net10.0-windows fails in both inner builds, `bin/` empty.

```text
pwsh src/tests/PackageTests/BreakFloor/test-break-floor.ps1 -Version 1.26.11.1 -BelowHashSet <revision 4> -AtHashSet <revision 6> [-Source <feed>] [-TargetsFile <go.lib.targets>]
```

`<revision 4>` and `<revision 6>` are hashset 1.0.0's fourth and sixth revisions as nuget.org spells them, built on
go.* 1.26.10.2 and 1.26.11.1. The published go.lib 1.26.11.1 has its floor at 1.26.11.1, and all five arms pass against
it. For a later release, `-Version` and `<revision 6>` become that release and the hashset revision built on its floor.
The gate was read red-first against the published go.lib 1.26.10.3, which has no floor: BELOW and OPT-OUT FAIL, AT
passes.

`-TargetsFile` takes the file from `buildTransitive/` of a packed go.lib. The tree's own copy does not work here: the
targets add `go2cs-consumer-analyzers.dll` from their own folder, and only the package holds it (CS0006).

The floor reaches the other fixtures that take `-TargetsFile` too (ConsumerUsings, PublishSymbols, RidCompileAsset).
Run with a packed go.lib's targets and a `-Version` below that file's floor, each fails with `GO2CS3002` naming every
go.* package of that release: pass a `-Version` at or above the floor.

# `InternalPackageWarning`: GO2CS0022 on a Go internal package

`InternalPackageWarning` is the consumer fixture for go.lib's consumer analyzer
(`src/gen/go2cs-consumer-analyzers`), which `buildTransitive/go.lib.targets` adds as an Analyzer item. A Go
`internal` or `vendor` package carries `[assembly: GoInternalRoot]`, and C# that names one of its types from outside
the package's root gets warning `GO2CS0022` (`docs/phase4/DESIGN-internal-package-marking.md`). The fixture references
go.unicode.utf8 (public) and go.internal.goversion (internal, root the standard library); `Internal.cs` names
goversion's package class twice. `test-internal-package-warning.ps1` restores it from ONE feed into a fresh package
cache, counts `GO2CS0022` in the compiler's SARIF log, and runs five arms:

- (A) WARN: exactly one `GO2CS0022`, a warning, at the first name in `Internal.cs`; the build and run succeed;
- (B) PUBLIC: without `Internal.cs` (`-p:NameInternal=false`) none;
- (C) ERROR: with `-p:WarningsAsErrors=GO2CS0022` the build fails with `GO2CS0022`;
- (D) WITH GEN: with go.gen also referenced (`-p:GoWithGen=true`) still exactly one, since go2cs-gen's copy acts only
  in a project that declares a Go package;
- (E) OPT-OUT: with `-p:GoInternalPackageWarning=false` none.

```text
pwsh src/tests/PackageTests/InternalPackageWarning/test-internal-package-warning.ps1 -Version <go.* version> [-GenVersion <go.gen version>] [-Source <feed>]
```

`release-smoke.ps1` runs it as arm I on every shipped RID: it gates against this tree's pack (a folder feed), and
against a published feed it is a measurement, since no release on nuget.org carries the analyzer yet.

The gate was read on 2026-11-12 against a local feed packed from the branch at version 1.26.10.4 (the break floor;
go.lib, go.gen, go.unicode.utf8 and go.internal.goversion): all five arms pass. Red first, two neuters, each restored
byte-identical: go.internal.goversion packed from its unmarked `package_info.cs`, and go.lib packed without the
Analyzer item. Each reads (A), (C) and (D) FAIL with no diagnostic, while (B) and (E) pass.

# `PackageUsings`: each package's own usings gate

`PackageUsings` is the consumer fixture for the `build/<PackageId>.props` each converted package carries,
written at pack time by golib's `buildTransitive/go.lib.pack.targets` from the package's `package_info.cs`. The
props adds the package's own namespace as a global using, so a Go method of `encoding/hex` (namespace
`go.encoding`) compiles without a hand-written `using go.encoding;`. `test-package-usings.ps1` packs
`src/core/encoding/hex` from this tree (`--no-build`, so build the stdlib in Debug first), reads the props out
of the nupkg, and builds the fixture against a published `go.encoding.hex` with that props imported explicitly:

- PACK: the nupkg carries `build/go.encoding.hex.props`, and it names `go.encoding` and, opt-in, the alias
  `hex = go.encoding.hex_package`;
- a build and run of `Program.cs`, which declares no `using go.encoding;`;
- a control that proves the arm can fail: without the props the build must fail with CS1929;
- with `GoGlobalPackageAliases=true` and `GLOBAL_ALIASES` defined (the file then declares no alias either), a
  build and run;
- the aliases are off by default: the same file without the property must fail with CS0246;
- why they are off by default: turned on for the file that declares `using hex = ...` itself, the build must
  fail with CS1537.

```text
pwsh src/tests/PackageTests/PackageUsings/test-package-usings.ps1 -Version <published go.encoding.hex version>
```

The gate was read red-first at the hop tip `5adb2dfb58`, before the targets existed: PACK FAILS (the packed
nupkg carries no props). The alias arms were read red against the namespace-only targets: PACK, ALIASES and
ALIAS CLASH FAIL.

# `RidCompileAsset`: the RID-selected compile asset gate

`RidCompileAsset` is the consumer fixture for go.lib's `buildTransitive/go.lib.targets`. A
multi-flavour `go.*` package (layout L3) ships its reference flavour (Windows) in `lib/<tfm>/` and
each platform's flavour under `runtimes/<rid>/lib/<tfm>/`. NuGet resolves the COMPILE asset from `lib/`
whatever the RID is, so before the targets file a Linux consumer compiled against the Windows surface.
The fixture touches a type only the current platform's `go.syscall` flavour defines (`Rlimit` on
Linux, `DLLError` on Windows, `Kevent_t` on macOS, where `osx-x64` and `osx-arm64` ship the same darwin
build). The flavour is chosen from the prefix of the SDK's PORTABLE RID (`win`, `linux`, `osx`), as `go.lib.targets`
reads it: an SDK that reports a distro RID as its own (`ubuntu.24.04-x64` for Ubuntu's packaged SDK) reports
`linux-x64` as its portable one. `test-rid-compile-asset.ps1` restores it from ONE feed into a fresh package cache and
runs fifteen arms:

- a RID-less build and run;
- the same with `-r <host rid>`;
- a framework-dependent `dotnet publish -r <host rid>`, whose PUBLISHED app is then run;
- a control that proves the arm can fail. On Linux and macOS, `-p:GoRidCompileAssets=false` must fail
  with CS0426. On Windows, the reference platform, the control is the no-op proof: the `runtimes/win-x64`
  twin is byte-identical to `lib/`. Windows on Arm64 runs that same build, so its control reads the same twin, and a
  further arm there builds without a RID and must not warn `GO2CS3004`.
- UNSHIPPED: a build for a RID no go.* package resolves (`-UnshippedRid`, `linux-arm64` by default) must fail with
  `GO2CS3003` naming that RID. The fixture touches the Windows surface there, so without the refusal the build
  succeeds, which is the defect the refusal closes. The gate refuses to read the arm if go.syscall ships that RID.
- UNSHIPPED with the swap off: the same, with `-p:GoRidCompileAssets=false`. The refusal is its own target.
- OPT-OUT: the same build with `-p:GoAllowReferenceFlavor=true` must build. It is compile-only and is not run.
- OPT-OUT in a project file: `GoAllowReferenceFlavor=true` in a `Directory.Build.props` must change nothing; the
  build still fails with `GO2CS3003`.
- ALPINE: `-r linux-musl-x64` must build against the linux surface. It resolves to `linux-x64` through the RID graph,
  as the host resolves it at run time.
- WIN-ARM64: `-r win-arm64` must build without warning `GO2CS3004`: the Windows build is that platform's.
- WIN-X86: `-r win-x86` must build, with warning `GO2CS3004` naming it.
- OTHER-PLATFORM: a program compiled for another shipped platform (`-p:GoCompileRuntimeIdentifier=osx-arm64` on Linux, which gives
  the build a Mac makes) must run and warn on standard error that files can be emptied. With
  `-p:GoAllowReferenceFlavor=true` as well, and built for its host, it must not warn.
- SPLIT-HOOK: a `nugetgo.*` package whose Windows build alone declares a package initializer, as cobra's does, is imported
  by a program that is built AND RUN. The build is clean either way; without the swap the program stops at start. The
  script makes the package itself, from two builds of `SplitHook/Package`.
- SPLIT-HOOK's control: with the swap off, the same program must build and then stop with `MissingMethodException`. On
  Windows both builds declare the initializer, so there it must run.

```text
pwsh src/tests/PackageTests/RidCompileAsset/test-rid-compile-asset.ps1 -Version <go.* version> [-Source <feed dir or URL>]
```

`-TargetsFile src/core/golib/buildTransitive/go.lib.targets` reads the working-tree file instead of the packaged
one. When the restored go.lib ships `buildTransitive/go.lib.targets`, the gate overwrites it in its private package
cache with the working-tree files and checks the copy by hash; an explicit import alone would be overridden by the
packaged file, which NuGet imports after the project. Against a package set that predates the file, the gate
imports the working-tree file explicitly. That is how the gate was read red-first, against the
published 1.24.13.1: on Linux both build arms FAIL with CS0426 and the control PASSES. With the file,
all four arms PASS on both platforms.

# `PublishSymbols`: the symbol files of a second single-file publish

`PublishSymbols` is the consumer fixture for go.lib's `buildTransitive/go.lib.symbols.targets`. A single-file
publish leaves each referenced assembly's `.pdb` loose beside the executable, but only the bundler names those
files as published, and a publish that finds its bundle up to date skips the bundler; the SDK's incremental
publish clean then deletes them. A frame in that assembly prints no file:line from then on. The go.* packages
ship no `.pdb`, so the fixture's frame lives in its OWN referenced library (`lib/`). `test-publish-symbols.ps1`
restores it from ONE feed into a fresh package cache and publishes it single-file and self-contained for the
host's RID into ONE folder, twice, with nothing changed between:

- a green arm: both publishes leave `PublishSymbolsLib.pdb` beside the host and the frame reads `Where.cs:<line>`;
- a control that proves the arm can fail: with `-p:GoKeepSymbolsLoose=false` the second publish loses the file
  and the frame reads `:0`.

```text
pwsh src/tests/PackageTests/PublishSymbols/test-publish-symbols.ps1 -Version <go.lib version> [-Source <feed dir or URL>] [-FallbackFolder <package folder for the runtime pack>]
```

Read red-first against a go.lib packed from master 40a1f839c5 (2026-10-05, win-x64): the green arm's second
publish kept only `PublishSymbols.pdb` and printed `:0`, and the control passed. The same happens with no go.lib
at all: it is the SDK's behaviour for any single-file app with a referenced library.

`test-publish-symbols-aot.ps1` is the Native AOT control: the target is meant to be inert under `PublishAot`, so the
fixture published with `PublishAot=true` and `PublishSingleFile=true`, once with the target on and once with
`-p:GoKeepSymbolsLoose=false`, must leave identical publish folders (and the AOT executable must run). It needs the
platform's native toolchain. Both scripts take `go.*` from `-Source` only and everything else from nuget.org, so a
self-contained publish can restore the SDK's runtime and ILCompiler packs against a pack rehearsal's local feed.

```text
pwsh src/tests/PackageTests/PublishSymbols/test-publish-symbols-aot.ps1 -Version <go.lib version> [-Source <feed dir or URL>] [-TargetsFile <go.lib.targets>]
```

# `PackageSymbols`: a consumer's std frames resolve to their Go file:line

`PackageSymbols` is the consumer fixture for the go.* packages' OWN symbol files. Its program prints the first
`go.sort` frame above a `sort.Slice` comparator as the converted runtime resolves it (`runtime.Caller`), which
reads the frame's file:line from `go.sort`'s `.pdb` beside the application: `slice.go:<n>` or `zsortfunc.go:<n>`
with the symbols, `none` without. `test-package-symbols.ps1` restores it into a fresh package cache, `go.*` from the
feed under test ONLY and everything else (the runtime and ILCompiler packs a publish needs) from nuget.org:

- RUN: `dotnet run` resolves the frame, and every dependency assembly in the build output has its `.pdb` beside it
  with the matching debug id, and so has every assembly under `runtimes/<this platform>/`, the ones that run of a
  platform-split package;
- PUBLISH: a single-file, self-contained publish for the host's RID, twice into one folder, resolves it both times;
- FDD: a framework-dependent publish that is not single-file resolves it, the `.pdb` matching as in RUN. It names the
  platform, so it holds one build of each package, and the frame of `os.Expand` must have the same line there and in
  RUN, through `runtime.CallersFrames` and in the text of a panic;
- OFF: with `-p:GoCopyPackageSymbols=false` the output is today's (`none`, no dependency `.pdb`): the off switch,
  and the proof the arms above can fail;
- AOT (`-Aot`, or `-AotOnly` for this arm alone; needs the ILCompiler packages and the native toolchain): a Native AOT
  publish of the consumer, which sets no trim mode, RUNS -- exit 0 and its frame line (the value printed, not judged);
  the publish wall time and its `.pdb` list are printed. Under go.lib's `TrimMode=partial` the publish compiles every
  referenced go.* assembly whole, so it is long: os-matrix's `aot-smoke` stage runs it alone.

```text
pwsh src/tests/PackageTests/PackageSymbols/test-package-symbols.ps1 -Version <go.* version> [-Source <feed dir or URL>] [-FallbackFolder <package folder for the runtime pack>] [-Aot | -AotOnly]
```

Read red-first (2026-10-06, win-x64) against a local pack in the published 1.24.13.4 shape (no `.pdb` in any
package): RUN, PUBLISH and FDD failed (`none`; 31 dependency assemblies, 0 with a `.pdb`), OFF passed.

# `release-smoke.ps1`: consume a feed the way a user does

`release-smoke.ps1 -Feed <dir> -Converter <go2cs> -WorkRoot <dir>` runs four arms against ONE local
feed (a `push-nuget.ps1 -VersionSuffix` rehearsal's merged output), each restoring into a fresh cache
with `go.*` mapped to the feed alone: (A) `RidCompileAsset` above; (B) a generated stdlib program
(file I/O, plus every `sort` form whose converted body once called itself: `IntSlice`, `Float64Slice` and
`StringSlice` `.Sort()` and the bare `sort.Sort(sort.StringSlice(v))`, plus a build-tag probe: for each default
tag, `safe`, `purego` and `noasm`, two files, one `//go:build <tag>` and one `//go:build !<tag>`, and a line saying
which compiled) converted with `go2cs -recurse=nuget`, built, run, and its stdout compared byte for byte with
`go run -tags safe,purego,noasm` (every arm's baseline carries those tags, because a `-recurse` conversion builds
with them by default; if the converter's default and the baseline ever disagree, arm B's `BuildTag =` line names
the tag); a crash that prints "Stack overflow" is named
as one in the verdict. That red reading is the tiered-JIT shape (the arm runs a Debug build with tiered
compilation on): under Release with `DOTNET_TieredCompilation=0` the same self-call loops forever instead, so a
TIMEOUT on this arm is the same defect in its other shape;
(C) `Behavioral/StatLayoutTruth`, the same way; (D) the README walkthrough (`fatih/color`), the same
way, gating only with `-GateWalkthrough` and MEASURED without it; the `release-smoke` stage passes it on every
leg; (E) `PublishSymbols` above, the guard and its AOT control against the same feed, MEASURED and never gating
until it has read green on two trains; (F) `PackageSymbols` above (its AOT arm excepted: that is the `aot-smoke` stage), the
packages' own symbol files, its frame lines carried into the verdict; it gates for a folder feed and for a published version above 1.26.12.1, and is MEASURED against a published version at or below it, whose platform-split packages have no symbol file beside the assembly that runs. (X), on Linux only, converts
`XSysCpuStart` and `XSysNoErrorCalls`, two programs over `golang.org/x/sys`, the same way: go2cs forwards that module's
assembly, whose text differs per architecture, so the arm64 leg is what runs the arm64 forms. (L) reads the `go.lib` arm B restored and requires `NOTICE` at its root, equal to `src/core/golib/NOTICE`; it gates for a folder feed and for a published version above 1.26.11.1, and is MEASURED against a published version at or below it. Each converting arm also requires that a library's output folder holds that library's assembly and symbols alone, where the feed's `go.lib` carries `go.lib.output.targets`. It exits 0 when the gating arms pass. The `release-smoke` stage of
`.github/workflows/os-matrix.yml` packs the feed on Windows and runs this on all four shipped RIDs.
`-Feed https://api.nuget.org/v3/index.json -Version <go.* version>` runs the same arms against a published
release instead (a URL feed requires `-Version`; nuget.org is then the one source); the stage's `published_version`
input does this on every leg, with no pack.

# `GolibAotProbe`: a golib change that must not move behavior

`GolibAotProbe` is a golib-only program that reaches the frame, panic, goroutine and `GoArrayZero` sites in the
shapes the converter emits, and prints to stdout only. Publish it once per golib (`-p:GolibProj=<that tree>\src\core\golib\golib.csproj`;
the default is this tree) and compare the two stdouts byte for byte. It was written for the quiet-build seat
(BOARD, 2026-10-26), whose A/B ran it on the JIT, as a `TrimMode=full` ILLink publish, and as a Native AOT publish:

```text
dotnet publish src/tests/PackageTests/GolibAotProbe -c Release -r win-x64 -o <out dir outside the tree>
<out dir>\GolibAotProbe.exe > probe.out
```

Seat #18 (1.26.10.2) added the syscall marshal's three shapes (scenarios 9 to 12), which must run under Native AOT:
`marshal` (a struct viewed as bytes and passed as a `uintptr`, net's shape before `WSAIoctl`), `roundtrip` (a
reference-bearing struct copied to a native buffer and decoded back) and `outword` (a pointer word the callee writes).
The probe runs every scenario by default, and `GolibAotProbe.exe <name>` runs one of those three alone, so each site
reads red or green by itself. At the seat's base each exits 2 with `... is missing native code`; at the fix all three
exit 0, and the whole run's stdout equals the JIT's. The probe now publishes with `TrimMode=partial`, as a converted
program does, since golib reads a Go struct's layout from its fields; `-p:TrimMode=full` still selects the full trim.
Build each arm from a copy of the probe in its own folder: a `BaseIntermediateOutputPath` passed on the command line
also lands on the golib project reference, the two restores then share one assets file, and the Native AOT publish
silently falls back to an IL one.
