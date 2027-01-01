# sync-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-27_matched_%2F_1_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/sync-cs/blob/nuget-0.19.0.7/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.19.0.7-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/sync-cs/tree/nuget-0.19.0.7)
[![Go module](https://img.shields.io/badge/Go_module-@v0.19.0-00ADD8?logo=go)](https://pkg.go.dev/golang.org/x/sync@v0.19.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

[golang.org/x/sync](https://github.com/golang/sync), the Go project's module of additional tools for goroutines that
work together, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.golang.org.x.sync](https://www.nuget.org/packages/nugetgo.golang.org.x.sync).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by The Go
Authors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# code has `Task.WhenAll` and `SemaphoreSlim`.

## Install

```
dotnet add package nugetgo.golang.org.x.sync
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.golang.org.x.sync;
using static go.builtin;
using errgroup = go.golang.org.x.sync.errgroup_package;
using errors = go.errors_package;

var group = Ꮡ(new errgroup.Group());
foreach (var name in new[] { "first", "second", "third" })
    group.Go(() => name == "second" ? errors.New($"{name} failed") : default!);

var err = group.Wait();
Console.WriteLine(err == null ? "all done" : err.Error());
```

It prints (run on linux-x64 on 2026-12-31, with this package):

```text
second failed
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it
prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known
issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-31,
with go2cs 1.26.12.3: **27 matched, 1 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `golang.org/x/sync` v0.19.0 |
| Checksum | `h1:vV+1eWNmZ5geRlYjzm2adRgW2/mcpevXNg50YZtPCE4=` |
| NuGet package | 0.19.0.7, from the tag [nuget-0.19.0.7](https://github.com/ritchiecarroll/sync-cs/tree/nuget-0.19.0.7) |
| go2cs | 1.26.12.3 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `0.19.0.N`, where N counts up from 1. The package holds
4 assemblies, one for each package of the module: `golang.org.x.sync.errgroup`, `golang.org.x.sync.semaphore`,
`golang.org.x.sync.singleflight`, `golang.org.x.sync.syncmap`. Its builds are equal on every platform, so it carries
one set.

## Differences and limits

- One test of `semaphore`, `TestWeightedAcquire`, differs: it allows 10 ms for a call, and the first call takes longer
  in .NET, because .NET compiles the code then.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods
  of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go
  string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The
  speed of this package has not been measured.
- It is compiled against the `go.*` packages of go2cs 1.26.12.3. A later release can need a rebuild of this package.
- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it
  before any use in production.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

You need the .NET 10 SDK and git. The tool brings the Go it works with.

```
dotnet tool install -g go2cs --version 1.26.12.3
git clone --branch v0.19.0 https://github.com/golang/sync
cd sync
go2cs -recurse=nuget . ../sync-converted
```

The C# projects are then under `src/golang.org/x/sync` in the output folder, one in the folder of each Go package, and
`dotnet build` builds each. It can differ from this repository in small things, such as the first lines of each file,
which name the version of the module.

## What is here

| Path | What it is |
|:--|:--|
| `sync/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `sync/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `sync/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (BSD-3-Clause) |
| `VALIDATION.md`, `errgroup.md`, `semaphore.md`, `singleflight.md`, `syncmap.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `sync/Directory.Build.targets` imports the
nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd sync
dotnet build errgroup/golang.org.x.sync.errgroup.csproj -c Release -p:GoStdLibVersion=1.26.12.3
dotnet build semaphore/golang.org.x.sync.semaphore.csproj -c Release -p:GoStdLibVersion=1.26.12.3
dotnet build singleflight/golang.org.x.sync.singleflight.csproj -c Release -p:GoStdLibVersion=1.26.12.3
dotnet build syncmap/golang.org.x.sync.syncmap.csproj -c Release -p:GoStdLibVersion=1.26.12.3
```

This needs the .NET 10 SDK alone. The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.3`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `8286790499`, against the `go.*` packages
of release 1.26.12.3. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared
at the same commit: `golang.org/x/sync/errgroup` 5 matched, 0 disclosed; `golang.org/x/sync/semaphore` 7 matched, 1
disclosed; `golang.org/x/sync/singleflight` 12 matched, 0 disclosed; `golang.org/x/sync/syncmap` 3 matched, 0
disclosed. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (BSD-3-Clause).

The library is the work of The Go Authors: [golang.org/x/sync](https://github.com/golang/sync). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `golang.org/x/sync`. If you
maintain golang.org/x/sync and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
