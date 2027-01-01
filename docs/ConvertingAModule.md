# Converting a real-world Go module

The `-recurse` option converts a **whole downloaded application together with every third-party dependency
package** in its transitive import closure — in dependency order (least-dependencies-first) — while
**referencing** (not reconverting) the pre-converted standard library. The result is a tree of C# projects you
can open and build. With `-recurse=nuget` the standard library, the `golib` runtime and the `go2cs-gen`
analyzer come from [nuget.org](https://www.nuget.org/packages?q=go2cs%20ritchiecarroll), so nothing has to
be staged on the machine beforehand. (Prefer the standard library as local C# source? See
[building against a local standard library](#optional-build-against-a-local-standard-library) below.)

Wondering which real-world Go packages make good conversions? The
**[go2cs Target Atlas](https://go2cs.net/TargetAtlas.html)** ranks the most-depended-on Go modules and
grades how hard each one is to convert.

## Step by step

Here is the full round-trip for a small CLI that uses [`github.com/fatih/color`](https://github.com/fatih/color),
which itself pulls in `github.com/mattn/go-colorable`, `github.com/mattn/go-isatty`, and `golang.org/x/sys` —
a genuine dependency graph:

> **NOTE:** _the commands below run verbatim in both PowerShell and a POSIX shell (bash/zsh), on Windows and
> on Linux. Where the two genuinely differ, both forms are shown and the block is labelled with its shell._

> **NOTE — no Go installed?** _The walkthrough runs `go` to make and check the program it converts. With only
> the [go2cs dotnet tool](DotnetTool.md) installed, put the Go it converts with first on `PATH` (the first
> `go2cs toolchain env` downloads it):_
>
> ```powershell
> $env:PATH = (Split-Path (go2cs toolchain env | Select-String '^GO=').Line.Substring(3)) + [IO.Path]::PathSeparator + $env:PATH   # PowerShell
> ```
>
> ```bash
> export PATH="$(dirname "$(go2cs toolchain env | sed -n 's/^GO=//p')"):$PATH"   # bash / zsh
> ```

**1 — Go: get the app and confirm it builds as Go.**

```shell
mkdir colordemo
cd colordemo
go mod init example.com/colordemo
go mod edit "-go=1.26"
```

`go mod init` can write the version of the Go you have installed into `go.mod`, and go2cs refuses a module whose `go`
line names a newer Go than the one it converts with. The last command sets that line to Go 1.26; without the
quotes, PowerShell splits its argument at the dot. <!-- H, 2026-12-26, go2cs 1.26.12.1: unquoted, PowerShell 7.6.7 and 5.1 pass `-go=1` and `.26`, and go refuses it. -->
<!-- C5, 2026-12-21, linux-x64, Go 1.27.5: `go mod init` wrote `go 1.27.5` and the conversion was refused; with
     `go mod edit -go=1.26` (bash) steps 1-4 passed (5 of 5 packages, build 0 warnings, run output as expected). -->

Create `main.go` with this content (`go mod tidy` needs a real source file — with none present it
reports `warning: "all" matched no packages`):

```go
package main

import "github.com/fatih/color"

func main() {
	color.New(color.FgGreen, color.Bold).Println("hello from fatih/color")
}
```

To create the file from the command line, paste one of these. Each writes the program above, with
spaces for its tab, because a shell can take a pasted tab for a request to complete a word:

```powershell
@'
package main

import "github.com/fatih/color"

func main() {
    color.New(color.FgGreen, color.Bold).Println("hello from fatih/color")
}
'@ | Set-Content -Encoding utf8 main.go   # PowerShell
```

```bash
cat > main.go <<'EOF'   # bash / zsh
package main

import "github.com/fatih/color"

func main() {
    color.New(color.FgGreen, color.Bold).Println("hello from fatih/color")
}
EOF
```

> **NOTE — a Go source file must be UTF-8.** In Windows PowerShell 5.1, `>` and `Out-File` write UTF-16,
> and an editor that opens such a file usually keeps that encoding. Go then stops with
> `unexpected NUL in input`. If you made `main.go` with `echo ... > main.go` and pasted the code in
> afterwards, this is why. The PowerShell block above writes UTF-8, and this line re-saves a file that is
> already UTF-16:
>
> ```powershell
> $t = Get-Content main.go -Raw; [IO.File]::WriteAllText("$PWD\main.go", $t, (New-Object Text.UTF8Encoding $false))
> ```

Next, pin the app's dependencies to releases that go2cs's Go version can read, and confirm it builds as Go.

> **NOTE:** _go2cs's type-checker reads only modules whose `go` directive (and their dependencies') is no newer than the Go release go2cs is built with (see [Requirements](DotnetTool.md#requirements)). A dependency release that needs a newer Go fails step 2 with_ `package requires newer Go version`_. Pinning `fatih/color` as shown keeps the walkthrough on the dependency releases it was measured with._
>
> _The `GOTOOLCHAIN=local` below is what makes that error appear at all. Left unset, Go **silently downloads and re-execs** whichever newer toolchain a `go`/`toolchain` directive asks for, so the build succeeds against a standard library go2cs has no published packages for. go2cs detects the switch and says so, but pinning the toolchain keeps the whole round-trip on one Go release, which is what you want._

First pin the toolchain, so Go uses the release you have instead of fetching the newer one a dependency asks
for. This is the one command whose syntax is shell-specific:

```powershell
$env:GOTOOLCHAIN = 'local'   # PowerShell
```

```bash
export GOTOOLCHAIN=local     # bash / zsh
```

The setting lasts for this shell and applies to every Go build you run in it. With a Go older than a module asks
for, `go build` there stops with `go.mod requires go >= …` instead of downloading that release (building go2cs
itself from source needs Go 1.26.12), so clear it when you are done: `Remove-Item Env:GOTOOLCHAIN` or
`unset GOTOOLCHAIN`.
<!-- 2026-12-03 (H), .5 visitor pass (b), windows: with GOTOOLCHAIN=local kept and go1.26.10 on PATH, the README's
     source build (`go install .` in src/go2cs) stopped with "go: go.mod requires go >= 1.26.11 (running go 1.26.10;
     GOTOOLCHAIN=local)"; with it unset, Go fetched go1.26.11 and the install passed (COORD ruling F5). -->

Then, in either shell:

```shell
go get github.com/fatih/color@v1.18.0   # the release this walkthrough is measured with
go mod tidy                             # download color + its dependencies
go build ./...                          # baseline: confirm it compiles as Go first
```

**2 — go2cs: recurse-convert the app.** `go2cs` is the converter you put on your `PATH` when you
[installed it](DotnetTool.md), so it runs from anywhere. Point it at the **app** directory, and give it an output root
to write the generated C# into:

```shell
cd path/to/colordemo
go2cs -recurse=nuget . csharp
```

`go2cs` discovers the imports and converts each package, least-dependencies-first
(`x/sys` → `go-isatty` → `go-colorable` → `color` → the app), into a parallel tree under `csharp/`,
leaving your original Go source untouched. The converted app lands under `csharp/src/<import-path>`, and
every third-party library under `csharp/pkg/<import-path>`. The standard library is referenced as
`go.<pkg>` packages, and the generated `csharp/Directory.Build.props` supplies the version they resolve —
so the projects restore and build with no further configuration. A per-project `.slnx` sits next to every
generated `.csproj`, each with that project plus its converted dependencies. By default a `-recurse=nuget` run
also asks the [nugetgo.net](https://nugetgo.net) registry whether a third-party module has a published
conversion, and references one that does as that NuGet package instead of converting it (see
[Mapping modules to NuGet packages](#mapping-modules-to-nuget-packages); `-nuget-map off` opts out).
Where Go's own semantics draw a C# warning in one file (a local whose every use folded to a constant, a
package variable nothing writes), an `.editorconfig` beside that `.csproj` turns it off for that file only
([Conversion Strategies](ConversionStrategies.md#package-conversion)).

A `Package license is unspecified` warning (go2cs 1.26.12.2 and earlier) matters only if you publish that converted module as
a NuGet package. Later releases warn when you make the package, with `dotnet pack`.

On Linux, converting `golang.org/x/sys/unix` prints a run of `warning GO2CS2009` lines and one `unsafe.Sizeof`
warning; on Windows, `golang.org/x/sys/windows` prints a run of `warning GO2CS2009` lines and three `unsafe.Sizeof`
warnings. They are expected: the program still builds and runs as Go's does
([diagnostic codes](DiagnosticCodes.md)).
<!-- 2026-12-03 (H), .5 visitor pass (b), windows, go2cs 1.26.11.2 RC (199442ba5b), golang.org/x/sys v0.25.0: twelve
     GO2CS2009 lines and three unsafe.Sizeof warnings (security_windows.go x2, types_windows.go); the converted app
     built with 0 warnings and printed what `go run` prints (COORD ruling F3). -->

_Code converted from `main.go` looks like the following in `main.cs`:_
<!-- source (not checked): the walkthrough's colordemo converted by go2cs, csharp/src/example.com/colordemo/main.cs,
     the whole file (R and P6, 2026-11-29; a -recurse conversion and a single-package one emit it byte for byte) -->
```c#
namespace go.example.com;

using color = github.com.fatih.color_package;
using github.com.fatih;

partial class main_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object helloFromFatihColorˢ = (@string)"hello from fatih/color"u8;

internal static void main() {
    color.New(color.FgGreen, color.Bold).Println(helloFromFatihColorˢ);
}

} // end main_package
```

`Println` takes `...interface{}`, so the string goes to an `any` parameter: go2cs boxes it once, in a static field,
rather than at every call. A call whose parameter is a `string` uses the literal directly.

> **NOTE — platforms:** _all four steps run on **Windows** (`windows/amd64`), **Linux** (`linux/amd64` and
> `linux/arm64`) and **macOS** (Intel and Apple silicon); the release check runs this walkthrough on every
> platform the packages ship for. The conversion records the platform it targets, and the go2cs packages
> compile and run against that platform's flavor: `win-x64` for a Windows conversion, `linux-x64` or
> `linux-arm64` for a Linux one, `osx-x64` or `osx-arm64` for a macOS one. Use a go2cs converter and `go.*`
> packages of the same release (`go2cs -version` names it). The output matches `go run`, including
> `fatih/color`'s colors in an interactive terminal. The standard library is validated on each of these
> platforms ([roster](ValidatedTestPackages.md)). Other platforms and architectures are tracked in the
> Roadmap's [Platforms section](Roadmap.md#platforms)._
<!-- 2026-11-15 (user-facing docs audit, seat 1): linux/arm64 and macOS added; release-smoke arm D (the walkthrough)
     gates on every shipped RID, linux-arm64 included since its leg joined the shipped-RID list (os-matrix.yml, the
     release-smoke target list). -->

**3 — C#: build the generated solution.** The app's per-project `.slnx` builds the app and its whole
converted dependency tree, restoring the go2cs packages on the way; opening it in Visual Studio makes the
app the startup project (F5 runs it):

```shell
cd csharp/src/example.com/colordemo
dotnet build example.com.colordemo.slnx -c Debug
```

**4 — C#: run the converted app.** From the same folder:
```shell
dotnet run -c Debug
```

> **NOTE — only a newer .NET installed?** _The converted program targets .NET 10, and it runs on a newer .NET when
> no .NET 10 runtime is installed (Visual Studio 2026 brings the .NET 11 SDK alone), and on .NET 10 when it is. Built
> against go.lib 1.26.11.1 or earlier, it instead stops at launch on such a machine: "You must install or update .NET
> to run this application". Install the .NET 10 runtime, or set `DOTNET_ROLL_FORWARD=Major` before `dotnet run`._
<!-- 2026-12-04 (G), the .5 release day pass (COORD's checklist, P6's ConvertingAModule items): the current behavior
     first, go.lib 1.26.11.2's roll-forward (train 1, merge 69feb33d6b), and the older release's note after it. -->
<!-- 2026-11-25 (P1): measured on linux-x64 with an isolated .NET 11.0.100 SDK as the only .NET: a converted program
     built 0/0 and exited 150 at launch; with RollForward=Major it ran and printed what `go run` prints. The default
     is go.lib's buildTransitive/go.lib.rollforward.targets (c6a1b0761e, split out 2026-11-25), not yet published.
     docs/phase4/DATA-net11-sdk-usability.md. -->

The build output lands under `csharp/.artifacts/bin/`, each project in a folder of its own (`<hash>/Debug/net10.0/`),
where a native launcher is built beside the
assembly — `colordemo.exe` on Windows, `./colordemo` on Linux — and runs the same program.

To ship the app, `dotnet publish -c Release -r <runtime>` produces a self-contained, ReadyToRun-compiled
program ([Tuning converted code](Tuning.md#choosing-a-deployment) compares it with the JIT and Native AOT). A converted project trims in partial mode: unused code is removed from the .NET framework
and, from go2cs 1.26.12.3, from golib and the `go.*` packages. The converted module and the app itself are
kept whole ([what a trimmed publish removes](Tuning.md#what-a-trimmed-publish-removes)). A project may set its own
`TrimMode`. The publish prints IL2104 trim warnings, and the program still runs
([Limitations](Limitations.md#what-works-but-costs-you-something) says what they mean). If you add C# code of your own that
uses `System.Text.Json`, it needs [one property](ConsumingGoFromCSharp.md#good-to-know) in the project.

Where the target machine has the .NET 10 runtime, add `--self-contained false` and the publish leaves the runtime out; such a
publish is not trimmed. With go2cs 1.26.12.1 or earlier that stops with NETSDK1102: add
`-p:PublishTrimmed=false` as well, and for a single file `-p:EnableCompressionInSingleFile=false`.
<!-- 2026-12-27 (P1): golib's go.lib.aot.targets turns both off for such a publish, _GoFrameworkDependentPublishUntrimmed. -->

_Expected output:_

![colorapp-output](images/colorapp-output.png)

> **NOTE:** this `fatih/color` example **compiles clean** — app plus all four dependency projects — **and runs**
> (measured on linux-x64). The standard library it references is validated package by package against Go's own tests; see [Validated Test Packages](ValidatedTestPackages.md).

<!-- measured 2026-11-09 on linux-x64 with the go2cs dotnet tool 1.26.10.3, steps 1-4 end to end (bash forms):
     5 projects, build 0 warnings 0 errors, prints "hello from fatih/color" (user-facing docs audit). -->

## Convert again after a change

Change the Go program, run the same command again, and the C# in the output folder is brought up to date. The file
`go2cs.outputs.lock` at the top of that folder says what go2cs wrote there. Commit it to git together with the C#; the build output in
`.artifacts` stays out, by the `.gitignore` that go2cs puts there. With the record go2cs sees what a person changed in between, and keeps it:

- **A converted file that you changed by hand** is not lost: the new conversion takes its place, and your text is kept beside it as
  `main.cs.edited`. The end of the run names it.
- **A package or project that you added** (`dotnet add package`, `dotnet add reference`) stays.
- **The C# of a Go file that you deleted or renamed** is set aside as `main.cs.old`, so that no build takes it.
- **C# files of your own** in the same folder stay as they are.

<!-- 2026-12-28 (C5; COORD's order): src/go2cs/outputsLock.go, staleOutputs.go; TestFileChangedByHandIsKept, TestCSharpOfARemovedGoFileIsSetAside,
     TestSecondConversionWritesTheSameBytes, TestAddedReferenceStaysInItsProject, TestOutputHasAGitIgnore. The first release after 1.26.12.2. An output with no such file is written over as before. -->

## Use a converted library from C#

A library has no program to run. To use one, reference its converted project from a C# project. This makes a console
project beside `csharp` that references the `fatih/color` converted above:

```shell
cd path/to/colordemo
dotnet new console -o usecolor
cd usecolor
dotnet add reference ../csharp/pkg/github.com/fatih/color/github.com.fatih.color.csproj
```

Replace the content of `Program.cs` with this, and run it with `dotnet run`:

<!-- illustration: a console project the reader writes, not a file in the repository -->
```csharp
using go.github.com.fatih;                          // the methods of github.com/fatih/color
using color = go.github.com.fatih.color_package;    // its functions, types and constants

color.New(color.FgGreen, color.Bold).Println("hello from C#");
```

When the module you convert is itself a library, its projects are under `csharp/src/<import-path>`.
[Imports](ConsumingGoFromCSharp.md#imports) says how a package's C# name follows from its import path, and the rest of
that page how to pass strings, slices, errors and pointers.
<!-- C5, 2026-12-21, linux-x64: run as written; build 0 warnings, prints "hello from C#". -->

## Build tags for a module

go2cs converts a module, and validates it against its own tests, as Go builds it with the build tags `safe`,
`purego` and `noasm`. The run prints them at its start:

```text
Applying build tags: safe,purego,noasm (default; pass -tags to override)
```

Each tag selects a fallback a library ships for something converted code cannot do:

- `safe`: some libraries reach into Go's runtime internals with unsafe pointer arithmetic and ship a fallback
  for builds tagged `safe`. The visible difference is small: testify's assertion messages, for example, do
  not print the unexported fields of a struct.
- `purego` and `noasm`: some libraries ship hand-written assembly for a fast path and a pure-Go version for
  builds tagged `purego` or `noasm`. Assembly converts only to methods that throw when called, so without the
  tags a program can fail as soon as it starts. github.com/klauspost/cpuid/v2, for example, runs its assembly
  CPU detection when the package loads; with `noasm` it uses its pure-Go version, which reports no CPU
  features, and libraries built on it, such as github.com/zeebo/xxh3, take their portable code paths.

When a module is validated, Go's own `go test` run uses the same tags and the same files, so both sides are compared on
the same code (with `-tests` the tags are `purego,math_big_pure_go,safe,noasm`, the standard library's two first). An
explicit `-tags` replaces the default tags entirely. To convert the files a plain `go build` selects instead, pass
`-module-safe-tag=false`.

The modules on nuget.org were converted with the default tags. Where your `-tags` select other files of such a module, `-recurse=nuget` converts
it from its source instead of taking the package, and a warning says so.

## Assembly in a module

Some packages have assembly that no build tag turns off: a file `sum_amd64.s`, and beside it a `sum_generic.go` that Go
takes only on processors without such a file. go2cs does not convert assembly. Each function written in it converts to a stub
that throws when called, and the conversion names it ([`GO2CS2012`](DiagnosticCodes.md)).

For the packages in this table, go2cs takes the other files instead: the ones that Go chooses for a processor the module has
no assembly for. A converted program that uses the package printed what the Go program prints with its assembly, or the
package's own tests gave what they give in Go.

| Module | Packages | Versions that were run |
|---|---|---|
| `github.com/RoaringBitmap/roaring/v2` | its first | v2.37.0 |
| `github.com/aead/chacha20` | `chacha` | v0.0.0-20180709150244-8b13a72661da |
| `github.com/aead/siphash` | its first | v1.0.1 |
| `github.com/cloudflare/bn256` | its first | v0.0.0-20260909220639-22942e3c14a0 |
| `github.com/cockroachdb/crlib` | `crbytes` | v0.0.0-20261124235842-79757bfad8dc |
| `github.com/dchest/siphash` | its first | v1.2.3 |
| `github.com/dgraph-io/ristretto/v2` | `z/simd` | v2.4.2 |
| `github.com/junegunn/fzf` | `src/algo` | v0.77.0 |
| `github.com/kilic/bls12-381` | its first | v0.1.0 |
| `github.com/klauspost/crc32` | its first | v1.3.0 |
| `github.com/minio/blake2b-simd` | its first | v0.0.0-20160723061019-3f5f724cb5b1 |
| `github.com/nspcc-dev/tzhash` | `gf127`, `tz` | v1.8.4 |
| `github.com/petermattis/goid` | its first | v0.0.0-20261227110605-a29de45ea577 |
| `github.com/phuslu/goid` | its first | v1.0.2 |
| `github.com/prysmaticlabs/gohashtree` | its first | v0.0.5-beta |
| `github.com/tetratelabs/wazero` | its first, `internal/engine/wazevo/backend/isa/amd64` | v1.8.0 |
| `github.com/tmthrgd/go-byte-test` | its first | v0.0.0-20190904060354-2794345b9929 |
| `github.com/tmthrgd/go-hex` | its first | v0.0.0-20190904060850-447a3041c3bc |
| `github.com/tmthrgd/go-memset` | its first | v0.0.0-20190904060434-6fb7a21f88f1 |
| `github.com/tmthrgd/go-popcount` | its first | v0.0.0-20190904054823-afb1ace8b04f |
| `github.com/zeebo/blake3` | `internal/alg/compress/compress_avx512`, `internal/alg/compress/compress_sse41`, `internal/alg/hash/hash_avx2`, `internal/alg/hash/hash_avx512` | v0.3.0 |
| `lukechampine.com/blake3` | `guts` | v1.5.3 |

The log names each such package and its files:

```text
github.com/petermattis/goid: its assembly does not convert; go2cs uses the module's portable Go files (goid_slow.go)
```

The table's version is the one that was compared with Go. Another version of the module takes its portable files too, and the
log then names the version that was compared.

So the program runs the module's own Go code, which is slower than its assembly. `runtime.GOARCH` stays the real one. A
package that chooses by processor whether that assembly runs, as wazero does between its compiler and its interpreter, is
converted from the other files too. With `-tests`, Go's `go test` runs the same files, and the module's `MODULE.md` lists these
packages, with each exported name the other files do not have.

### Another module's portable files

For a package that is not in the table, the end of the conversion says that such files exist. To convert from them, name the
module or the package, several with commas:

```shell
go2cs -recurse "-module-portable=example.com/sum" path/to/program out_root
```

`-module-portable=all` takes them for every package that has them. This is not the default because no rule can tell from a
module's code that its portable files give the results of its assembly: a function there can compile, run and give a wrong
answer, where the stub stops the program and names itself.

So compare first. Convert the module's own tests [with `-tests`](#validate-a-converted-modules-tests) and
`-module-portable=all`, and run Go's own `go test` as well, which uses the assembly. If both pass, the package can come into the
table: [open an issue](https://github.com/ritchiecarroll/go2cs/issues) with the module, its version and the two results.

### When go2cs keeps the target's files

Another version of a module in the table can differ from the one that was run. So go2cs also checks the files, and keeps the
target's in these cases, with the reason in the log:

- something that uses the package would not compile;
- a file for the other processor holds numbers of that machine: system calls or a page size;
- a constant or a type has another value or size there, and it is exported or the rest of the package reads it. For example, a
  `BlockSize` that is 16 in the other files and 64 in the target's;
- a function would only return a constant there, such as a cycle counter that answers 0. It would run and be wrong with no
  message. A function that answers `false`, for "not supported", is fine.

A package also keeps them where a function would have no Go body in the other files either.

For a package that `-module-portable` names, the second, third and fourth case are warnings, and the package converts from its
portable files. `-module-portable=none` turns the table off. `-module-safe-tag=false` does the same, and the packages that
`-module-portable` names still take their portable files.

## Validate a converted module's tests

The walkthrough above shows that a converted program runs. To check that a module behaves as it does in Go,
convert its own `_test.go` suites as well, run them in C#, and compare every verdict with `go test`:

```shell
go2cs -tests -recurse -test-action all -go2cspath path/to/go2cs/src path/to/module out_root
```

- **Plain `-recurse` only.** `-tests` refuses `-recurse=nuget` and `-recurse=module`.
- **It needs a go2cs clone of the converter's own release.** The generated projects reference the converted standard
  library on disk, so `-go2cspath` names the `src` folder of a go2cs clone, as an absolute path (or set `GO2CSPATH`).
  A clone of another release is refused. `go2cs -version` prints the release, and its tag is `nuget-` and that
  version: `git clone --branch nuget-1.26.12.3 https://github.com/ritchiecarroll/go2cs.git`.
- **The first run takes several minutes**, because it builds the part of the standard library the module uses.
- **The output root sits outside the module's own source tree.**
- **The Go release must match.** A module that needs a newer Go than the converted standard library is refused,
  as it is for a conversion.
- **The result is a verdict per test**, matched or not, and proof pages written beside the conversion. A test whose
  failure is a known, disclosed difference is read from a disclosure manifest
  ([`-module-disclosures`](CommandLine.md#options)).

The modules that pass are listed, with their proof pages, in [Validated Modules](ValidatedModules.md). To check one
package of the converted standard library from a clone instead, see
[Validate a converted test suite](BuildingGo2cs.md#validate-a-converted-test-suite).

## Optional: convert the module only, and deal with its dependencies later

A dependency closure is not always convertible today — a large third-party SDK can hit a converter defect,
or pull in a package go2cs cannot yet handle — and under `-recurse=nuget` that blocks the packages you
actually came for. Adding `module` narrows the **scope** to the input module's own packages, and `nuget`
keeps the NuGet references the walkthrough uses:

```shell
cd path/to/colordemo
go2cs "-recurse=module,nuget" . csharp
```

Every package under the module's own `go.mod` converts, in dependency order, exactly as it would under
`-recurse=nuget`; every third-party package is *referenced* — into `csharp/pkg/<import-path>`, the same place
the full run would have converted it — but never converted, so nothing about it can fail the run. The
converter prints the closure it found when it starts, and the referenced-but-unconverted list when it finishes:

```text
Closure: <n> packages discovered — converting <a> app, referencing <t> third-party + <s> stdlib (<k> skipped)
...
Third-party packages referenced but NOT converted (-recurse=module): <t>
  github.com/fatih/color
  github.com/mattn/go-colorable
  github.com/mattn/go-isatty
  golang.org/x/sys/...
```

The counts depend on the module and on the platform you convert for. The `x/sys` package listed is the one for
your operating system (`golang.org/x/sys/windows` on Windows, `golang.org/x/sys/unix` elsewhere).

Those references are unresolved until something is written at those paths, so the generated solution does
**not** build yet — the mode's deliberate trade. Re-running the conversion **without** `module`, as
`-recurse=nuget` (once the dependencies convert), writes them at exactly those paths and resolves the references; the app's own
converted `.cs` and `.csproj` come out byte-identical either way, so nothing you have done to them is lost.

## Optional: build against a local standard library

Some work wants the standard library on disk as C# source instead — to step into it in the debugger, or to
change it and rebuild. `deploy-core.ps1` is a PowerShell script in the go2cs repo's **`src/`** folder (it is
*not* on your `PATH`), so run it from there, from a PowerShell prompt — `powershell` or `pwsh` on Windows,
`pwsh` on Linux and macOS. It stages the standard library, runtime and analyzer at `<gopath>/src/go2cs` —
the "deploy root" a converted project resolves through `$(go2csPath)`, where `<gopath>` is the directory
`go env GOPATH` prints:

```powershell
cd path/to/go2cs/src
./deploy-core.ps1
```

On Linux and macOS, `dotnet tool install -g PowerShell --version "7.6.*"` installs `pwsh`. The first run of the script
takes several minutes.
<!-- C5, 2026-12-21, linux-x64, .NET 10 SDK: without `--version` the install failed; with it, `pwsh` ran the script. -->

If Windows PowerShell reports that running scripts is disabled, start it with the execution policy bypassed for that
one run: `powershell -ExecutionPolicy Bypass -File ./deploy-core.ps1`.

Staging is **per-machine**, not per-app; redo it when you pull a new go2cs version. Then convert with plain
`-recurse`, pointing at the deploy root:

```shell
cd path/to/colordemo
go2cs -recurse . -go2cspath <gopath>/src/go2cs
```

The converted app lands under `<gopath>/src/go2cs/src/<import-path>` and its converted third-party
dependencies under `<gopath>/src/go2cs/pkg/<import-path>`, with the standard library referenced at
`<gopath>/src/go2cs/core/`. No solution is generated for this kind of conversion: build or publish the
**project**, in its folder or by naming its `.csproj`, and do not build it through a solution, because the core
projects a solution does not list build Debug (see [Known issues](KnownIssues.md#with-go2cs-126102-or-earlier-a-program-converted-with-local-standard-library-references-runs-its-standard-library-built-debug)).
In Visual Studio, open the `.csproj`. Build and run it from the project's folder:

```shell
cd <gopath>/src/go2cs/src/example.com/colordemo
dotnet build -c Debug
dotnet run -c Debug
```

`deploy-core.ps1` records the platform of the machine that ran it in the deploy root's `Directory.Build.props`,
and the standard library builds that flavor, so on that machine no flag is needed; to build for another platform, add
`-p:GoTargetOS` and `-p:GoTargetArch`. A clone of go2cs used as the root builds the machine's own flavor in the same way.
A deploy root staged by an earlier `deploy-core.ps1` records no platform: on
Linux and macOS add `-p:GoTargetOS=linux` (or `darwin`) to `dotnet build` and `dotnet run`, and on Linux Arm64 also
`-p:GoTargetArch=arm64`, or redeploy. Without them a local standard library builds its Windows flavor, and that
program stops at start-up with a warning that says so. The program rolls forward to a newer .NET when .NET 10 is
missing, as the go.lib package does; a conversion by go2cs 1.26.11.1 or earlier needs the .NET 10 runtime (or
`DOTNET_ROLL_FORWARD=Major`) on a machine with only a newer .NET. The converted C# is the same either way — only the reference style in the
generated projects differs.
<!-- 2026-11-25 (P1, COORD 231547Z): before this, a local-refs hello program converted and built on linux-x64
     compiled the windows runtime flavor and died at start on kernel32.dll; on a linux-arm64 runner the layout check
     refused windows/arm64 (release-smoke 45695710215, arm T-twins-core). With the recorded platform and the
     output root's import of go.lib.rollforward.targets it built with no flags on an SDK-11-only root and ran.
     2026-11-26 (P1, COORD 100853Z): converted inside a deploy-core root, the build failed CS2021 x10 on every SDK and
     OS: the conversion kept deploy-core's props, and its targets' generator-output path read two properties only the
     converter's own props defines, so every project shared "gen/". The targets now guard that block; the same run
     showed the deploy-root props records no platform, so this flow named it (gate: PackageTests/LocalRefsPlatform,
     arm IN-PLACE). COORD 110837Z ruled deploy-core records it instead; the arm now builds with no flags. -->

The output root does not have to be the deploy root: `go2cs -recurse -go2cspath <gopath>/src/go2cs . csharp`
keeps the generated tree in `csharp/` while still referencing the deploy root. The conversion records that
root as the `$(go2csPath)` default in the output root's generated `Directory.Build.props`, so the generated
projects build from anywhere with no extra configuration — override with a `go2csPath` environment variable
or a `-p:go2csPath` build global if the runtime root later moves. That props also records the platform the tree was
converted for (the host, unless `-platforms` names another); a conversion by go2cs 1.26.11.1 or earlier records none
and needs the flags above.

### <a id="less-disk-for-a-build"></a>What a library's output folder holds

The output folder of a converted library holds that library's assembly alone, and a program's holds everything it needs.
.NET's own default copies everything a library references beside it. A converted module has many packages, and each of them
reaches most of the standard library, so those copies filled gigabytes that no program reads. Three things follow:

- Something that takes a library from its output folder instead of referencing its project, as a `Reference` with a
  `HintPath` does, needs the assemblies that the library references beside it. Build that library with
  `-p:GoCopyReferencesToLibraryOutput=true`, which copies them there. A reference with `Private="true"` is copied without
  it, and a library with `EnableDynamicLoading=true`, .NET's property for a plugin, always gets the copies.
- A program with `DisableTransitiveProjectReferences=true` that references the library, and not what the library
  references, gets those assemblies where it lies below the converted output root. One elsewhere, which does not read
  go2cs's build files, builds and stops at its start with a `FileNotFoundException`: remove the property, or reference
  those projects too.
- go2cs 1.26.12.2 and earlier left the copies in every library's folder. A build does not renew them, and where one is out
  of date it warns and names the folder: delete it once, or the whole `.artifacts` folder, and build again.

With `-recurse=nuget` this holds from go2cs 1.26.12.3 on, for a tree that this go2cs or a later one converted and that takes
`go.*` packages of 1.26.12.3 or later. There the copies are the module's other packages and the symbol files of every
`go.*` package.
<!-- src/core/golib/buildTransitive/go.lib.output.targets. .NET's default filled 9 GB beside 175 MB for a build of most of the
     standard library (P1, 2026-12-26, linux-x64). In 1.26.12.2 the copies stayed the default, since k8s.io/api's test program
     did not start without them (P4, 2026-12-27, J475); the build brings what such a project leaves out now.
     Package references (J490): a NuGet build of Caddy, 736 packages, filled 13.8 GB of bin folders (C5, 2026-12-27); of a
     program with fatih/color, 13 to 16 MB for each of its four libraries, 0.4 to 3.6 MB with the rule (P1). -->

## Mapping modules to NuGet packages

With `-recurse=nuget`, go2cs asks the [nugetgo.net](https://nugetgo.net) registry whether someone has already
converted and published each third-party module. A mapped module is **referenced, not converted**: one
exact-pinned `PackageReference` per module. A mapping applies only when a published version describes itself (in
`go2cs/source-metadata.txt`) as that module, at exactly the version your build selects, and was built for this
go2cs release; the highest such revision wins. Anything else converts locally, and the end-of-run table says why.
A module supplied by a `replace` directive is never mapped.

A mapped package that itself requires a third-party module applies only when your build selects the version of that
module that the package was built against. For example, the package for `github.com/spf13/cobra` v1.10.2 was built
against `github.com/spf13/pflag` v1.0.9, which `go get github.com/spf13/cobra@v1.10.2` selects. If your `go.mod` selects
pflag v1.0.10, go2cs converts cobra from source instead, and a warning says why. The program works both ways.
`go list -m all` shows the versions your build selects.
<!-- 2026-12-27: run with go2cs 1.26.12.1 against nuget.org, a cobra program with each of the two versions of pflag: both build,
     and both print what Go prints. The rule is closeNuGetSubstitutions in src/go2cs/nugetSubstitution.go. -->

**A tree with a mapped package stays on its release.** The package was built for one go2cs release, and it does not restore
beside the `go.*` packages of a later one. So the generated `Directory.Build.props` names the converter's own release exactly,
and the program keeps building when a later release comes out. To take the later release, convert again with it. A tree
without a mapped package takes the newest `go.*` release of its Go minor, as described under
[how to use the packages](ConsumingGoFromCSharp.md#a-five-minute-start). A program that go2cs 1.26.12.1 converted takes the newest in
both cases: convert it again, or build it with `-p:GoStdLibVersion=1.26.12.1`.

The choices are pinned, with each package's SHA-512, in `go2cs.nuget.lock` in the output root. A later run reuses
the pin offline, warns if a source now disagrees, and refuses a package whose bytes no longer match.

- `-nuget-map <source>` adds your own mapping source: a local file or an `https://` URL in the registry's format.
  It is repeatable, and the first source that names a module answers for it. nugetgo.net answers every module your
  sources do not name, so a short override file is enough.
- `-nuget-map off` turns mapping off and makes no request.
- `-nuget-map-only`, `-nuget-map-exclude`, `-nuget-map-refresh`, `-nuget-map-canonical-only` and `-nuget-map-feed` are listed under
  [Command-line options](CommandLine.md#options). Every `-nuget-map*` flag needs `-recurse=nuget`.

## Publishing your conversion: the package page

When you convert a module and publish it as a NuGet package, its nuget.org page is the file
`nuget/README.md` in the converted module's directory (the conversion repository's root when the module sits
there). The first pack writes it, and from then on it is yours: change the title, rewrite the description under it, add usage sections. Commit it with the
conversion.

The pack still owns one block in it, between the lines `[//]: # (nugetgo:generated:begin)` and
`[//]: # (nugetgo:generated:end)`. That block states the facts: where the C# came from and a link back to the Go
source, the security caveat, the converted-by badge, the test badge, the versions, and the license. Every pack rewrites the block from what it
measured, says so, and leaves everything outside it alone. Keep both marker lines, each on its own line with a blank
line before and after, and put no link above the block. The pack refuses the file, by name, otherwise.

`nuget/icon.png` beside it replaces the go2cs icon (PNG, at most 1 MB).

To mark a repository or a README as converted by go2cs, use the badge ![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg). Put it under the title, linked to go2cs.net:

```markdown
[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net)
```

The badge is one file, the repository's `docs/images/go2cs-badge.svg`, served by cdn.jsdelivr.net from `master`, so every page that uses it shows the current one. nuget.org shows README images only from the hosts it allows, and go2cs.net is not one of them.

If the module's license asks that modified files say they were changed (Apache-2.0 does, in section 4(b)), convert
with `-provenance`. Each converted file then carries a notice after its upstream copyright lines: the Go file and
module it came from, and that go2cs modified it by converting it to C#. The pack turns the option on for its own
conversions when `-LicenseSpdx` names Apache-2.0, and refuses a conversion whose files lack the notice.
<!-- The publishing runbook, [`NugetgoPublish.md`](NugetgoPublish.md#customizing-the-package-page), has the
     same rules in its "Customizing the package page" section (internal record, unlinked 2026-10-26, OQ-1). -->
