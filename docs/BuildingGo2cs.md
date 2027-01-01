# Building go2cs from source

This page is for developers who want to build the converter themselves, check its results, or work on
it: how to build it, how to run its tests, how to validate a converted package against `go test`, what
its error codes mean, and where things live in the repository.

## Build the converter

You need the Go release that the tool's page names under [Requirements](DotnetTool.md#requirements) and the .NET 10
SDK, version 10.0.400 or later, with your Go environment set up (`GOROOT`/`GOPATH`). The repository's
[`global.json`](https://github.com/ritchiecarroll/go2cs/blob/master/global.json) sets that floor, so an
earlier 10.0 SDK stops at the first `dotnet` command with "A compatible .NET SDK was not found". Converted projects target the framework named by
[`src/Directory.Build.props`](https://github.com/ritchiecarroll/go2cs/blob/master/src/Directory.Build.props).
The converter's module path is plain `go2cs`, so it cannot be installed by URL: install it from a clone.

`go install` puts the `go2cs` binary in
`GOBIN`, or `$(go env GOPATH)/bin` when `GOBIN` is not set. Go's installers do not always put that directory on your
`PATH` (a Go unpacked from an archive, or the Go the dotnet tool downloads, does not), so add it if `go2cs` is not
found:

```shell
git clone https://github.com/ritchiecarroll/go2cs.git
cd go2cs/src/go2cs
go install .
```

Go produces a self-contained native binary; to target another
platform, use Go's standard cross-compilation (`GOOS`/`GOARCH`). Rebuild after every pull, with the
same Go release you convert with.

`go2cs -version` prints which release the binary belongs to and which Go toolchain built it, one
`key=value` line per key ([Command-line options](CommandLine.md#options)). Paste it into a bug report.

## Run the converter's own tests

```shell
cd go2cs
dotnet tool restore
cd src/go2cs
go test -timeout 60m ./...
```

Some of the tests run .NET tools from the repository's tool manifest, which `dotnet tool restore` installs, and the
whole suite takes longer than `go test`'s default ten-minute deadline.

The per-feature Go-versus-C# tests live under `src/tests/Behavioral`: each one is transpiled, compiled
and compared against a committed expected output, and each runnable one is executed with its output
compared against Go's. Their scripts need PowerShell 7 (`pwsh`):

```shell
cd go2cs/src/tests/Behavioral
pwsh -NoProfile -File ./run-behavioral.ps1 --filter <Name>
pwsh -NoProfile -File ./check-no-regression.ps1
```

`run-behavioral.ps1` runs every test, or with `--filter` only those whose name matches;
`check-no-regression.ps1` re-transpiles every test and reports any generated file that changed.
[`CONTRIBUTING.md`](https://github.com/ritchiecarroll/go2cs/blob/master/CONTRIBUTING.md) says what a change owes
before you send it.

These focused checks run by hand when you change what they guard:

- `src/archived/scripts/check-warning-entries.sh` (archived: kept and still runnable, but no gate or CI job
  runs it): the per-file warning entries the converter writes match the compiler's warnings, in both directions.
- `src/tests/pack-paths-selftest.ps1`: the pack's path guard (`src/check-pack-paths.ps1`) names exactly
  the paths planted in fabricated packages.
- `src/tools/nugetgo/Test-NugetgoSelfDescription.ps1`: the module pack's self-description, on a
  fabricated conversion output.
- `src/tests/sign-release-binaries-selftest.ps1`: the release-signing step (`src/sign-release-binaries.ps1`),
  against a mock draft Release with a self-signed test certificate and a throwaway GPG key.

## Validate a converted test suite

Every validated package ships its **converted C# test sources** next to the production code under
[`src/core`](https://github.com/ritchiecarroll/go2cs/tree/master/src/core) (for example,
[`unicode/utf8/utf8_test.cs`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/unicode/utf8/utf8_test.cs)),
so you can read the exact C# that runs — and re-run the validation yourself. You need the Go
release under [Requirements](DotnetTool.md#requirements) (for the reference `go test` run), the
.NET 10 SDK 10.0.400 or later, and `go2cs` on your `PATH` (see [Build the converter](#build-the-converter)).

Run it from the root of your clone. The first argument is the package's Go source, and the second is
the package's home in the converted tree; the converter locates the runtime and the package's
standard-library dependencies from there, so no other flags or environment setup are needed. (A go2cs
root staged where `GO2CSPATH` points, or at `~/go2cs`, takes precedence; to validate against the clone
instead, add `-go2cspath` with the absolute path of the clone's `src` folder.) The ten
minutes are the deadline for running the tests and comparing them with `go test`; building the test host
has its own, longer allowance, because the first build compiles the converted runtime and the package's
standard-library dependencies.

PowerShell, on Windows:

```powershell
go2cs -tests -test-action all -test-timeout 10m "$(go env GOROOT)\src\unicode\utf8" src/core/unicode/utf8
```

bash, on Linux and macOS:

```bash
go2cs -tests -test-action all -test-timeout 10m "$(go env GOROOT)/src/unicode/utf8" src/core/unicode/utf8
```

Expected final line, in outline (its counts depend on the Go release and the platform; the package's
[proof page](validation/current/unicode.utf8.md) has the figures from its last validation run):

```text
Validated <n> tests against go test (<s> skipped identically on both sides, <d> disclosed-divergent (deferred), <u> disclosed-unsupported declarations excluded).
```
<!-- The linux/amd64 run in the next comment printed: Validated 14 tests against go test (0 skipped identically
     on both sides, 1 disclosed-divergent (deferred), 49 disclosed-unsupported declarations excluded). -->
<!-- Run cold on linux/amd64 (4 vCPU, .NET SDK 10.0.112, empty NuGet and Go build caches) at ac1454281f by C2,
     2026-10-26, the bash form above: this line, rc 0, in 347 s. The 49 are go1.26.10's unicode/utf8 Benchmark,
     Example and Fuzz declarations: 16 in example_test.go and 33 in utf8_test.go. -->

The command converts the `_test.go` files to C#, generates a test host, builds it against the converted
standard library, runs it in an isolated process, captures a clean `go test -json -count=1` baseline, and
compares terminal results by full Go test name — reporting `validated` only when every test agrees on both
sides and every unsupported declaration (benchmarks, examples) is accounted for. It regenerates the local
converted `.cs` in place and rewrites the package's proof page under `docs/validation/current/`; the Go
source copies and run manifests it stages are git-ignored. The same command validates every other package in
[Validated Test Packages](ValidatedTestPackages.md) — substitute its GOROOT source path and its `src/core/<pkg>`
path in the two arguments.

The test host is published in the Release configuration and run with the CLR's tiered JIT off
(`DOTNET_TieredCompilation=0`), so every method is compiled once at full optimization and a verdict
cannot depend on when the runtime promotes a method; `-test-tiered` turns tiering back on, and
`-test-config Debug` publishes a Debug host (a program you ship keeps tiering on: [Tuning converted code](Tuning.md#net-runtime-settings)). ReadyToRun is opt-in — set `PublishReadyToRun=true` in the
environment to publish a precompiled host (`crypto/tls`'s host is always published ReadyToRun, for its start-up
cost) — because it buys a slower steady state on heavy suites, a
larger host and a longer first publish, and because precompiled code does not keep the JIT's stack
frames, so a test that asserts on frames can answer differently.

A few packages carry a **disclosed divergence**: a Go test asserting something the converted runtime does
not satisfy — an allocation count Go meets through compiler escape analysis, or a collectibility check Go
answers from per-safepoint liveness maps. Some of these a managed runtime provably cannot satisfy; others
— marked `deferred`, such as `unicode/utf8`'s own zero-allocation `TestRuneCountNonASCIIAllocation` — it
can, and each of those is pinned against the named plan that will retire it. Rather than skip those
tests, each affected package pins the divergence in a hand-owned, committed
[`go2cs_test_disclosures.json`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/bytes/go2cs_test_disclosures.json)
that the differential oracle matches by *exact failure signature* — any other failure is still a hard
mismatch — and reports as **disclosed-divergent** in the summary. Packages without a manifest compare
strictly.

<a id="diagnostics"></a>

The `GO2CS` codes a conversion or a build reports are listed in [Diagnostic codes](DiagnosticCodes.md).

## Project layout

| Path | Contents |
|:--|:--|
| `src/go2cs/` | The converter (written in Go, using `go/ast` + `go/types`). |
| `src/core/` | The converted Go standard library — every package, with `unsafe` and `testing` hand-written rather than converted. Everything (tests, tour, NuGet) builds against this one tree. |
| `src/core/golib/` | The C# runtime library (`slice`, `map`, `channel`, `@string`, built-ins, type aliases). |
| `src/core/go2cs/` | Shared `Symbols` project — the canonical marker glyphs used by the runtime and the generators. |
| `src/gen/go2cs-gen/` | Roslyn source generators (interface implementation, receiver overloads, struct embedding). |
| `src/tour/` | [Tour of go2cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/tour/README.md) — the Tour of Go beside a live Go-to-C# workspace. |
| `src/tests/Behavioral/` | Per-feature Go↔C# equivalence tests (transpile, compile, run-and-compare). |
| `src/tests/Performance/` | Go vs transpiled C# runtime benchmarks (JIT and Native AOT) — see the [performance comparison](Performance.md) for current numbers. |

To build the whole converted standard library in Visual Studio, open the
[Go Standard Library Solution](https://github.com/ritchiecarroll/go2cs/blob/master/src/go2cs-stdlib.slnx).
Neither solution names a startup project, because the `.slnx` format has no place for one: Visual Studio picks a
class library (`go.arrays` today), and keeps your choice per user in `.vs/`. In `src/go2cs.slnx`, right-click a
program, such as `BehavioralRunner` or any behavioral test, and choose **Set as Startup Project**. The standard
library solution holds only libraries, so it has nothing to start.

The standard library builds with its [async twins](AsyncTwins.md) by default, as the `go.*` packages ship it. For a
faster local loop on code that does not touch the twins, build it plain with `-p:GoStdlibTwins=false` on the
command line, for example `dotnet build src/go2cs-stdlib.slnx -p:GoStdlibTwins=false`. A plain build is for your own
loop only: what the tests validate and the packages carry is the twinned build.

The standard library, golib and the source generators build without a warning. Add `-p:GoWarningsAsErrors=true` to make
a new one fail the build at its line, as the hosted builds do. The functions that block a scheduler thread where their
func value parks (`GO2CS0014`, `GO2CS0015`, `GO2CS0020`) are a stated limit of the [async twins](AsyncTwins.md), so the
library's own build does not print them; `-p:GoTwinNotices=true` does.

In VS Code, open the repository root: the committed `.vscode/settings.json` selects `src/go2cs.slnx` as
the C# Dev Kit's solution (opening `src/` selects it too), and **Terminal > Run Build Task** builds it. The Go
extension's language server leaves out the behavioral tests, the converted standard library, the archived examples
and `docs/`, whose small Go modules would otherwise fill its views; open one of those folders on its own to work in it.
The Go extension's Test Explorer is turned off at the root, because it lists every `go.mod` it finds and has no
setting to leave any out; run the converter's tests with `go test` in `src/go2cs`, or with the **run test** link
above each test function, or open `src/go2cs` on its own to get the Test Explorer back.

## Contributing

Contributors: start with [`CONTRIBUTING.md`](https://github.com/ritchiecarroll/go2cs/blob/master/CONTRIBUTING.md),
then see [`Architecture.md`](Architecture.md), [`ConversionStrategies.md`](ConversionStrategies.md) and
[`Roadmap.md`](Roadmap.md) for details.

The most useful help right now is running go2cs on your own Go code. When the C# fails to build, or
behaves differently from Go, a small program that reproduces it makes the best
[issue](https://github.com/ritchiecarroll/go2cs/issues/new/choose). [Known Issues](KnownIssues.md) and
[Limitations](Limitations.md) list what is already known. For anything sizable, start a
[Discussion](https://github.com/ritchiecarroll/go2cs/discussions) first so we can agree on an approach.

go2cs is a personal project, worked on in spare time. Issues, ideas and pull requests are welcome and are read,
but replies are best-effort and can take a while.
