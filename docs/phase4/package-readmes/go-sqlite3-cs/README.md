# go-sqlite3-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-110_of_110_match-brightgreen?logo=go)](TESTS.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@master-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go-sqlite3-cs)
[![Go module](https://img.shields.io/badge/Go_module-@v1.14.53-00ADD8?logo=go)](https://pkg.go.dev/github.com/mattn/go-sqlite3@v1.14.53) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[github.com/mattn/go-sqlite3](https://pkg.go.dev/github.com/mattn/go-sqlite3), the cgo SQLite driver for Go's
`database/sql`, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs), and run against its own tests.

> [!IMPORTANT]
> **This is a work in progress, and a proof of what go2cs can do, i.e., produce operational .NET code transpiled from
> Go source, here a Go package that calls C through cgo. The code in this repository is _not_ intended to replace any
> existing SQLite libraries for .NET.** To use SQLite in .NET, use the official
> [Microsoft.Data.Sqlite](https://learn.microsoft.com/dotnet/standard/data/sqlite/) or another maintained package. This
> repository is not affiliated with or endorsed by the SQLite project or by the authors of github.com/mattn/go-sqlite3.

Its sibling, [sqlite-cs](https://github.com/ritchiecarroll/sqlite-cs), converts modernc.org/sqlite, a pure-Go SQLite
(C transpiled to Go). go-sqlite3 is the other way to reach SQLite from Go: it calls SQLite's own C code through cgo.
The two repositories share the in-memory demo and the design of the performance workload, so their results compare
directly.

## Install

There is no NuGet package yet. One is planned, after go2cs 1.26.12.1, once the package converts, builds and matches
its tests on every target it ships for. The converted C# is in this repository, and needs the .NET 10 SDK:

```
git clone https://github.com/ritchiecarroll/go-sqlite3-cs
cd go-sqlite3-cs
```

## Example

The demo, [demo/main.go](demo/main.go), opens an in-memory database through `database/sql`, creates a table, inserts
three rows and queries them. Its converted form for linux/amd64 builds and runs so:

```
dotnet build csharp/linux-amd64/demo/src/sqlite3cs/demo/sqlite3cs.demo.csproj -c Release
dotnet csharp/linux-amd64/demo/.artifacts/bin/<...>/Release/net10.0/demo.dll
```

It prints (run on linux/amd64 on 2026-12-27; the build took 7 seconds on 4 cores):

```text
sqlite 3.54.1
2 beta 2.25
1 alpha 1.5
3 gamma -3
```

## What was tested

The status below is measured, and it changes as the work moves. It is stated as it is today, failures included.

| Stage | linux/amd64 | windows/amd64 | darwin |
|---|---|---|---|
| Conversion to C# (`go2cs -cgo`) | **completes** | **completes** | **completes** (arm64 and amd64) |
| C# build | **builds**, 0 errors, no stand-ins | **builds**, 0 errors, no stand-ins | **builds**, 0 errors, no stand-ins |
| The demo and the 100,000-row workload, converted | output **byte-identical** to native Go | the workload's output **equals** native Go | not measured |
| [go-sqlite3's own tests, converted](TESTS.md) | **match native** `go test`: 110 of 110 | **match native** `go test`: 110 of 110 | **match native** `go test`: 101 of 101, on arm64 and amd64 |

The linux/amd64 readings were measured on 2026-12-26 with go2cs 1.26.12.1, Go 1.26.12, the .NET 10 SDK and
github.com/mattn/go-sqlite3 v1.14.53. The windows/amd64 readings were measured at go2cs commit `6ff6fd60b1` and the
darwin readings on an earlier go2cs commit, both before the release.

go-sqlite3 is a cgo package: its Go code calls SQLite's C code. go2cs converts the Go side to C#, and compiles the
package's own C (the SQLite amalgamation it bundles and its C helpers) into a native library that the converted code
calls through P/Invoke. Building that library needs a C compiler on the machine that converts. The SQLite code that runs
is therefore SQLite's own, compiled from the source go-sqlite3 ships.

## Versions

| | |
|:--|:--|
| Go module | `github.com/mattn/go-sqlite3` v1.14.53, with SQLite 3.54.1 |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

## Differences and limits

Performance parity is not a _current_ goal of go2cs, nor of this proof (see the
[FAQ](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). go2cs brings Go code to .NET with behavioral
parity first, while keeping the converted code close to the Go it came from; performance passes come later. Expect
the converted go-sqlite3 code to run slower in .NET than the native Go build. Measured times, and where the time goes,
are in [PERFORMANCE.md](PERFORMANCE.md).

- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later.
- The converted code calls a native library, compiled from C for one system and one processor. Converting for another
  needs a C compiler there.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## What is converted

| Module | Version | Role |
|---|---|---|
| github.com/mattn/go-sqlite3 | v1.14.53 | the driver: Go code converted to C#; SQLite 3.54.1 and the driver's C helpers compiled from its own C source |

The Go standard library is not converted here: go2cs ships it already converted.

## Convert it yourself

Requirements: Go 1.26.12, the .NET 10 SDK, a C compiler (`go env CC`), and the go2cs tool 1.26.12.1 (`dotnet tool
install -g go2cs`). Earlier go2cs releases do not convert this package.

The demo opens an in-memory database through `database/sql`, creates a table, inserts three rows and queries them. It
runs the same statements as sqlite-cs's demo. It is not part of github.com/mattn/go-sqlite3.

```
# the native oracle
cd demo
go run .
```

To convert it with its module, run go2cs from inside the demo's folder. `<demo>` is this repository's `demo/` folder
and `<out>` is an empty output folder. Always give `<out>`: without it, go2cs writes beside its input.

```
cd <demo>
go2cs -cgo -recurse=nuget <demo> <out>
```

`demo/perf/` is the performance workload, its own Go module: one database file, 100,000 rows inserted in one
transaction, an index, one aggregate over every row and 10,000 lookups through the index. It prints three result lines,
and each phase's time to stderr. Convert, build and compare it the same way, with `demo/perf/` as `<demo>`.

The converted C# for linux/amd64 is published in [csharp/](csharp/), one tree per demo, with the native library
compiled from go-sqlite3's C sources; [csharp/PROVENANCE.md](csharp/PROVENANCE.md) records how it was made. Build and
run a tree without converting it yourself:

```
dotnet build csharp/linux-amd64/demo/src/sqlite3cs/demo/sqlite3cs.demo.csproj -c Release
```

Every file's SHA-256 is in [csharp/MANIFEST.sha256](csharp/MANIFEST.sha256); check it from the repository root with
`sha256sum -c csharp/MANIFEST.sha256`.

## Provenance

- **Converted:** with `go2cs -cgo -recurse=nuget`, go2cs 1.26.12.1.
- **Built:** against go.* `1.26.12.1` with the .NET 10 SDK and gcc.
- **Compared:** against go1.26.12 building the same Go sources, unmodified.

## License and thanks

- The converted code derives from github.com/mattn/go-sqlite3 (MIT) and SQLite itself (public domain), whose notices
  are kept verbatim in [LICENSES/](LICENSES/); [NOTICE.md](NOTICE.md) says which notice covers which code.
- This repository's own files (the demos, scripts and documentation) are under the MIT License in [LICENSE](LICENSE).
- go2cs, the converter, is licensed separately; see its repository.

SQLite is the work of the SQLite developers; the driver is the work of the authors of
[github.com/mattn/go-sqlite3](https://github.com/mattn/go-sqlite3). Thank you.
