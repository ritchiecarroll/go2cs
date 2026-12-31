# multierr-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-112_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/multierr-cs/blob/nuget-1.10.0.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.10.0.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/multierr-cs/tree/nuget-1.10.0.2)
[![Go module](https://img.shields.io/badge/Go_module-@v1.10.0-00ADD8?logo=go)](https://pkg.go.dev/go.uber.org/multierr@v1.10.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

[go.uber.org/multierr](https://github.com/uber-go/multierr), a Go package that joins several errors into one,
converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.go.uber.org.multierr](https://www.nuget.org/packages/nugetgo.go.uber.org.multierr).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by Uber
Technologies, Inc. or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# code has `AggregateException`.

## Install

```
dotnet add package nugetgo.go.uber.org.multierr
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using errors = go.errors_package;
using multierr = go.go.uber.org.multierr_package;

error err = default!;
err = multierr.Append(err, errors.New("the file is missing"));
err = multierr.Append(err, default!);
err = multierr.Append(err, errors.New("the disk is full"));

Console.WriteLine(err.Error());
Console.WriteLine(multierr.Errors(err).Length);
```

It prints (run on linux-x64 on 2026-12-31, with this package):

```text
the file is missing; the disk is full
2
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it
prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known
issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-31,
with go2cs 1.26.12.3: **112 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `go.uber.org/multierr` v1.10.0 |
| Checksum | `h1:S0h4aNzvfcFsC3dRF1jLoaov7oRaKqRGC/pUEJ2yvPQ=` |
| NuGet package | 1.10.0.2, from the tag [nuget-1.10.0.2](https://github.com/ritchiecarroll/multierr-cs/tree/nuget-1.10.0.2) |
| go2cs | 1.26.12.3 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.10.0.N`, where N counts up from 1. The package holds
one assembly. Its builds are equal on every platform, so it carries one set.

## Differences and limits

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
git clone --branch v1.10.0 https://github.com/uber-go/multierr
cd multierr
go2cs -recurse=nuget . ../multierr-converted
```

The C# project is then under `src/go.uber.org/multierr` in the output folder, and `dotnet build` builds it. It can
differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `multierr/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `multierr/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `multierr/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE.txt` | the upstream license, verbatim (MIT) |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `multierr/Directory.Build.targets` imports the
nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd multierr
dotnet build go.uber.org.multierr.csproj -c Release -p:GoStdLibVersion=1.26.12.3
```

This needs the .NET 10 SDK alone. The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.3`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `8286790499`, against the `go.*` packages
of release 1.26.12.3. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared
at the same commit: `go.uber.org/multierr` 112 matched, 0 disclosed. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE.txt](LICENSE.txt) is the
upstream license, verbatim (MIT).

The library is the work of Uber Technologies, Inc. and the contributors:
[go.uber.org/multierr](https://github.com/uber-go/multierr). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `go.uber.org/multierr`. If you
maintain go.uber.org/multierr and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
