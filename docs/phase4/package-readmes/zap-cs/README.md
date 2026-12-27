# zap-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-786_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/zap-cs/blob/nuget-1.28.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.28.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/zap-cs/tree/nuget-1.28.0)
[![Go module](https://img.shields.io/badge/Go_module-@v1.28.0-00ADD8?logo=go)](https://pkg.go.dev/go.uber.org/zap@v1.28.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[go.uber.org/zap](https://github.com/uber-go/zap), a structured logger for Go, converted to C# by
[go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.go.uber.org.zap](https://www.nuget.org/packages/nugetgo.go.uber.org.zap).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by Uber
Technologies, Inc. or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# code has Microsoft.Extensions.Logging.

## Install

```
dotnet add package nugetgo.go.uber.org.zap
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.go.uber.org;
using zap = go.go.uber.org.zap_package;

var log = zap.NewExample();
log.Info("order received", zap.String("customer", "Ann"), zap.Int("items", 3));
log.Value.Sync();
```

It prints (run on Linux on 2026-12-27, with the package 1.28.0 from nuget.org):

```text
{"level":"info","msg":"order received","customer":"Ann","items":3}
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-27,
with go2cs 1.26.12.1: **786 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `go.uber.org/zap` v1.28.0 |
| Checksum | `h1:IZzaP1Fv73/T/pBMLk4VutPl36uNC+OSUh3JLG3FIjo=` |
| NuGet package | 1.28.0, from the tag [nuget-1.28.0](https://github.com/ritchiecarroll/zap-cs/tree/nuget-1.28.0) |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.28.0.N`, where N counts up from 1. The package holds
14 assemblies, one for each package of the module: `go.uber.org.zap.buffer`, `go.uber.org.zap`,
`go.uber.org.zap.internal.bufferpool`, `go.uber.org.zap.internal.color`, `go.uber.org.zap.internal`,
`go.uber.org.zap.internal.exit`, `go.uber.org.zap.internal.pool`, `go.uber.org.zap.internal.stacktrace`,
`go.uber.org.zap.internal.ztest`, `go.uber.org.zap.zapcore`, `go.uber.org.zap.zapgrpc`, `go.uber.org.zap.zapio`,
`go.uber.org.zap.zaptest`, `go.uber.org.zap.zaptest.observer`. Its builds differ by platform, so `lib/net10.0/`
carries the Windows one and `runtimes/<rid>/lib/net10.0/` carries each runtime's (linux-arm64, linux-x64, osx-arm64,
osx-x64, win-x64). It depends on `nugetgo.go.uber.org.multierr` 1.10.0.

## Differences and limits

- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods
  of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go
  string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The
  speed of this package has not been measured.
- It is compiled against the `go.*` packages of go2cs 1.26.12.1. A later release can need a rebuild of this package.
- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it
  before any use in production.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

You need Go 1.26 and the .NET 10 SDK.

```
dotnet tool install -g go2cs --version 1.26.12.1
git clone --branch v1.28.0 https://github.com/uber-go/zap
cd zap
go2cs -recurse=nuget . ../zap-converted
```

The C# project is then under `src/go.uber.org/zap` in the output folder, and `dotnet build` builds it. It can differ
from this repository in small things, such as the first lines of each file, which name the version of the module.

## What is here

| Path | What it is |
|:--|:--|
| `src/go.uber.org/zap/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `src/go.uber.org/zap/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `src/go.uber.org/zap/nuget/README.md` | the package's README on nuget.org: the nugetgo pack rewrites its generated block, and the rest is written by hand |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (MIT) |
| `pkg/go.uber.org/multierr/` | the conversion of a dependency, which the module's projects reference. The package depends on `nugetgo.go.uber.org.multierr` instead; it is here so that this repository builds as it is |
| `VALIDATION.md`, `buffer.md`, `index.md`, `internal/color.md`, `internal/exit.md`, `internal/pool.md`, `internal/stacktrace.md`, `internal/ztest.md`, `zapcore.md`, `zapgrpc.md`, `zapio.md`, `zaptest.md`, `zaptest/observer.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The tree is the converter's own: the module's projects reach the ones under `pkg/` by relative paths, so `src/` and
`pkg/` keep the paths the conversion gave them.

### Build this source

```
cd src/go.uber.org/zap/buffer
dotnet build go.uber.org.zap.buffer.csproj -c Release -p:GoStdLibVersion=1.26.12.1
```

The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.1` pins the go2cs standard-library
release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `04a117a618`: the go.* 1.26.12.1
release record with commits to documents and to the pack's tools on top, whose runtime and source generators it
carries unchanged. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared at
the same commit: `go.uber.org/zap` 369 matched, 0 disclosed; `go.uber.org/zap/buffer` 14 matched, 0 disclosed;
`go.uber.org/zap/internal/color` 1 matched, 0 disclosed; `go.uber.org/zap/internal/exit` 1 matched, 0 disclosed;
`go.uber.org/zap/internal/pool` 2 matched, 0 disclosed; `go.uber.org/zap/internal/stacktrace` 4 matched, 0
disclosed; `go.uber.org/zap/internal/ztest` 3 matched, 0 disclosed; `go.uber.org/zap/zapcore` 324 matched, 0
disclosed; `go.uber.org/zap/zapgrpc` 35 matched, 0 disclosed; `go.uber.org/zap/zapio` 12 matched, 0 disclosed;
`go.uber.org/zap/zaptest` 12 matched, 0 disclosed; `go.uber.org/zap/zaptest/observer` 9 matched, 0 disclosed. The
package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (MIT).

The library is the work of Uber Technologies, Inc. and the contributors:
[go.uber.org/zap](https://github.com/uber-go/zap). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `go.uber.org/zap`. If you
maintain go.uber.org/zap and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
