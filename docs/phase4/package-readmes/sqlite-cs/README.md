# sqlite-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-4_of_4_packages_match,_1_disclosed-brightgreen?logo=go)](TESTS.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@master-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/sqlite-cs)
[![Go module](https://img.shields.io/badge/Go_module-@v1.62.0-00ADD8?logo=go)](https://pkg.go.dev/modernc.org/sqlite@v1.62.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), the pure-Go SQLite, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs), and run against its own tests.

> [!IMPORTANT]
> **This is a work in progress, and a proof of what go2cs can do, i.e., produce operational .NET code transpiled from
> Go source, here a C library (SQLite) that was machine-translated to Go, carrying C's memory model through unsafe. The
> code in this repository is _not_ intended to replace any existing SQLite libraries for .NET.** To use SQLite in .NET,
> use the official [Microsoft.Data.Sqlite](https://learn.microsoft.com/dotnet/standard/data/sqlite/) or another
> maintained package. This repository is not affiliated with or endorsed by the SQLite project or by the
> authors of modernc.org/sqlite.

Its sibling, [go-sqlite3-cs](https://github.com/ritchiecarroll/go-sqlite3-cs), converts github.com/mattn/go-sqlite3,
which calls SQLite's own C code through cgo. modernc.org/sqlite is the other way to reach SQLite from Go: SQLite's C
code transpiled to Go. So here SQLite itself runs as converted C#, and converting it needs no C compiler. The two
repositories share the in-memory demo and the design of the performance workload, so their results compare directly.

## Install

There is no NuGet package. The converted C# is in this repository, and needs the .NET 10 SDK:

```
git clone https://github.com/ritchiecarroll/sqlite-cs
cd sqlite-cs
```

## Example

The demo, [demo/main.go](demo/main.go), opens an in-memory database through `database/sql`, creates a table, inserts
three rows and queries them. Its converted form for linux/amd64 builds and runs so:

```
dotnet build csharp/linux-amd64/demo/src/sqlitecs/demo/sqlitecs.demo.csproj -c Release
dotnet csharp/linux-amd64/demo/.artifacts/bin/<...>/Release/net10.0/demo.dll
```

It prints (run on linux/amd64 on 2026-12-27; the build took 2 minutes on 4 cores):

```text
sqlite 3.54.1
2 beta 2.25
1 alpha 1.5
3 gamma -3
```

## What was tested

The status below is measured, and it changes as the work moves. It is stated as it is today, failures included.

| Stage | windows/amd64 | linux/amd64 |
|---|---|---|
| Native Go build and its own tests | **pass**: 432 tests pass, 4 skip, 0 fail (`go test -count=1 .`, Go 1.26.10, 701 s) | **pass**: 438 tests pass, 3 skip, 0 fail (`go test -count=1 .`, Go 1.26.11, 495 s) |
| Conversion to C# | **completes** (`go2cs -recurse=nuget`) | **completes** (`go2cs -recurse=nuget`) |
| C# build | **builds**, 0 errors, no stand-ins (go2cs 1.26.12.1) | **builds**, 0 errors, no stand-ins (go2cs 1.26.12.1) |
| The demo, converted | output **byte-identical** to native Go (measured with go2cs 1.26.11.1) | output **byte-identical** to native Go (go2cs 1.26.12.1) |
| The file-backed demo, converted | output **byte-identical** to native Go in both journal modes (measured with go2cs 1.26.11.1) | output **byte-identical** to native Go in both journal modes (go2cs 1.26.12.1) |
| [SQLite's own tests, converted](TESTS.md) | **match native** `go test` in all four test packages: 461 of 461 results (at go2cs commit `6ff6fd60b1`) | **match native** `go test` in all four test packages, one test disclosed (go2cs 1.26.12.1) |

The Linux builds and demo runs were measured on 2026-12-26 with go2cs 1.26.12.1, Go 1.26.12 and the .NET 10 SDK,
comparing the converted program's output with the native program's using `cmp`, with the standard library from the
`go.*` 1.26.12.1 packages. The Windows trees are built at go2cs 1.26.12.1 too; the Windows demo runs were last
measured on 2026-11-20 with go2cs 1.26.11.1.

In the file-backed demo's WAL pass on Linux (traced on 2026-11-15), the converted program opens, maps and locks
SQLite's shared-memory file (`-shm`) exactly as the native program does, call for call, as traced with `strace`:
SQLite's WAL index lives in a shared memory mapping in the converted program too.

A stand-in is a hand rewrite of the converted C#, made only to see past a wall that go2cs did not yet handle. Earlier
runs needed stand-ins; the conversion published here needs none, on Windows or on Linux.
[repros/](repros/README.md#walls-met-running-the-demo) lists every wall and where it stands.

The converted C# is published in this repository in [csharp/](csharp/), one tree per target and demo;
[csharp/PROVENANCE.md](csharp/PROVENANCE.md) records the converter, the command and the environment that produced it. Every file's SHA-256 is in
[csharp/MANIFEST.sha256](csharp/MANIFEST.sha256); check it from the repository root with
`sha256sum -c csharp/MANIFEST.sha256`.

## Versions

| | |
|:--|:--|
| Go module | `modernc.org/sqlite` v1.62.0, with SQLite 3.54.1 |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

## Differences and limits

Performance parity is not a _current_ goal of go2cs, nor of this proof (see the
[FAQ](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). go2cs brings Go code to .NET with behavioral
parity first, while keeping the converted code close to the Go it came from; performance passes come later. Expect
the converted SQLite code to run slower in .NET than the native Go build. Measured times, and where the time goes,
are in [PERFORMANCE.md](PERFORMANCE.md).

- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later.
- macOS has not been measured.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## What is converted

| Module | Version | Role |
|---|---|---|
| modernc.org/sqlite | v1.62.0 | the driver, and `lib`: SQLite 3.54.1 transpiled from C to Go by ccgo |
| modernc.org/libc | v1.80.1 | C's runtime for the transpiled code: memory, strings, I/O |
| modernc.org/memory | v1.12.1 | libc's allocator |
| modernc.org/mathutil | v1.7.1 | math helpers |
| modernc.org/fileutil | v1.4.0 | file helpers |
| golang.org/x/sys | v0.49.0 | system calls |
| github.com/dustin/go-humanize | v1.1.0 | formatting (tests) |
| github.com/mattn/go-isatty | v0.0.24 | terminal detection |
| github.com/ncruces/go-strftime | v1.1.0 | time formatting |
| github.com/remyoudompheng/bigfft | 2023-01-29 | big-number multiplication |

On windows/amd64 the closure is 23 packages and about 407,000 lines of Go (14 MB); `modernc.org/sqlite/lib` alone is
331,000 lines. The Go standard library is not converted here: go2cs ships it already converted. On linux/amd64 the
closure also holds `github.com/google/uuid`, which go2cs converts from source until a package built for 1.26.12.1
is published.

## What makes this conversion hard

The transpiled SQLite keeps C's memory model inside Go: pointers are `uintptr` numbers into libc's own heap, every field
access is a `*(*T)(unsafe.Pointer(p + offset))`, and function pointers are stored as numbers and turned back into
callable functions. The windows/amd64 closure has about 40,000 `unsafe.Pointer` sites. .NET's garbage collector moves
objects and has no "address of a function", so this is where a Go-to-C# conversion is tested hardest. Each failure
class found here is recorded and fixed in go2cs where it can be.

### How it got here

The first conversion, on windows/amd64, was refused. Correcting the converted C# by hand past each failure, through the
build and then start-up, found the classes recorded as rows S1-S23. Each is reduced to a small reproduction in
[repros/](repros/), and every one is now fixed on go2cs's master branch. The hardest were C function
pointers kept as numbers (S1), assembly bodies outside the standard library (S21), and structs holding fixed-size
arrays read through `unsafe.Pointer` (S22).

With those fixed, the demo was run, and each further failure became a wall, W1-W18 and L1. The go2cs 1.26.11.1 release
fixes them, except W18 on Windows, which needed the `-inline-arrays` option; go2cs 1.26.12.1 handles it by itself.
[repros/](repros/README.md#walls-met-running-the-demo) lists them.

## Convert it yourself

Requirements: Go 1.26.12, the .NET 10 SDK, and the go2cs tool 1.26.12.1 (`dotnet tool install -g go2cs`). No clone of
go2cs is needed.

The demo opens an in-memory database through `database/sql`, creates a table, inserts three rows and queries them. It
is not part of modernc.org/sqlite.

```
# the native oracle
cd demo
go run .
# expected:
#   sqlite 3.54.1
#   2 beta 2.25
#   1 alpha 1.5
#   3 gamma -3
```

To convert it with its whole module closure, run go2cs from inside the demo's folder. `<demo>` is this repository's
`demo/` folder and `<out>` is an empty output folder. Always give `<out>`: without it, go2cs writes beside its input.

```
cd <demo>
go2cs -recurse=nuget <demo> <out>
```

Build the converted demo. The standard library is restored from nuget.org. The generated `Directory.Build.props`
already selects the target the tree was converted for, so the same command builds on Windows and on Linux:

```
dotnet build <out>/src/sqlitecs/demo/sqlitecs.demo.csproj -c Release
```

Run the program the build writes under `<out>/.artifacts/bin/`, then compare its output with the native program's:

```
dotnet <out>/.artifacts/bin/<...>/Release/net10.0/<program>.dll > converted.txt
(cd <demo> && go run .) > native.txt
cmp converted.txt native.txt
```

`demo/file/` is a second demo, its own Go module, over a database file. In SQLite's default journal mode and then in
WAL mode, it creates a database file in a new temporary directory, adds a table, an index and three rows, and closes
it; it then reopens the file, checks its integrity, queries it and removes it. Natively it prints 16 lines. Convert,
build and compare it the same way, with `demo/file/` as `<demo>`; its project is under `<out>/src/sqlitecs/demo/file/`.

`demo/perf/` is the performance program, its own Go module. It is `demo/perf/` of go-sqlite3-cs with the driver
changed (the import and the name given to `sql.Open`), so both repositories measure the same work: it inserts 100,000
rows into a database file, indexes them and queries them. Stdout is three result lines, which must equal the native
program's; each phase's wall time goes to stderr. Convert, build and compare it the same way, with `demo/perf/` as
`<demo>`; its project is under `<out>/src/sqlitecs/demo/perf/`.

The trees in [csharp/](csharp/) are the output of this conversion, with the exact command and environment recorded in
[csharp/PROVENANCE.md](csharp/PROVENANCE.md), so a tree can also be built and run directly without converting it
yourself.

## Provenance

- **Converted:** with `go2cs -recurse=nuget`, go2cs 1.26.12.1, once per demo and target;
  [csharp/PROVENANCE.md](csharp/PROVENANCE.md) records the command and the environment.
- **Built:** against go.* `1.26.12.1` with the .NET 10 SDK.
- **Compared:** against go1.26.12 building the same Go sources, unmodified.

## License and thanks

- The converted code derives from modernc.org/sqlite (BSD-3-Clause), SQLite itself (public domain), sqlite-vec (MIT),
  modernc.org/libc and its third-party sources, and the other modules above. Their notices are kept verbatim in
  [LICENSES/](LICENSES/); [NOTICE.md](NOTICE.md) says which notice covers which code.
- This repository's own files (the demo, scripts and documentation) are under the MIT License in [LICENSE](LICENSE).
- go2cs, the converter, is licensed separately; see its repository.

SQLite is the work of the SQLite developers; its Go form is the work of the authors of modernc.org/sqlite. Thank you.
