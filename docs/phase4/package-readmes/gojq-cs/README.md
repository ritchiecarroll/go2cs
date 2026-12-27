# gojq-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-164_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/gojq-cs/blob/nuget-0.12.19.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.12.19.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/gojq-cs/tree/nuget-0.12.19.2)
[![Go module](https://img.shields.io/badge/Go_module-@v0.12.19-00ADD8?logo=go)](https://pkg.go.dev/github.com/itchyny/gojq@v0.12.19) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[github.com/itchyny/gojq](https://github.com/itchyny/gojq), the jq query language as a Go library, converted to C# by
[go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.itchyny.gojq](https://www.nuget.org/packages/nugetgo.github.com.itchyny.gojq).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by itchyny or
the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module, and C# code can call it too.

## Install

```
dotnet add package nugetgo.github.com.itchyny.gojq
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.github.com.itchyny;
using gojq = go.github.com.itchyny.gojq_package;

var (query, err) = gojq.Parse(".books[] | select(.pages > 500) | .title");
if (err != null) throw new Exception(err.Error());

var (input, _) = gojq.Parse("""{"books": [{"title": "Dune", "pages": 612}, {"title": "Emma", "pages": 474}]}""");
var (books, _) = input.Run(default!).Next();
var results = query.Run(books);
while (true)
{
    var (value, ok) = results.Next();
    if (!ok) break;
    Console.WriteLine(value is error failure ? $"error: {failure.Error()}" : value);
}
```

It prints (run on Linux on 2026-12-27, with the package 0.12.19.2 from nuget.org):

```text
Dune
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-26,
with go2cs 1.26.12.1: **164 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/itchyny/gojq` v0.12.19 |
| Checksum | `h1:ttXA0XCLEMoaLOz5lSeFOZ6u6Q3QxmG46vfgI4O0DEs=` |
| NuGet package | 0.12.19.2, from the tag [nuget-0.12.19.2](https://github.com/ritchiecarroll/gojq-cs/tree/nuget-0.12.19.2) |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `0.12.19.N`, where N counts up from 1. The package
holds one assembly, the module's root package (the jq library). It depends on `nugetgo.github.com.itchyny.timefmt-go`.

## Differences and limits

- The package holds the library. The command `gojq` is in this repository and not in the NuGet package.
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
git clone --branch v0.12.19 https://github.com/itchyny/gojq
cd gojq
go2cs -recurse=nuget . ../gojq-converted
```

The C# project is then under `src/github.com/itchyny/gojq` in the output folder, and `dotnet build` builds it. It can
differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `src/github.com/itchyny/gojq/*.cs`, `src/github.com/itchyny/gojq/github.com.itchyny.gojq.csproj` | the module's root package, the jq library, converted for linux/amd64: C# generated by go2cs from the Go source. Do not edit it: change the Go module and convert again. |
| `src/github.com/itchyny/gojq/cli/`, `src/github.com/itchyny/gojq/cmd/gojq/` | the module's command-line packages, converted and validated but not packed (owner ruling, 2026-11-07: the package carries the library). Their imports (go-yaml, go-isatty, x/sys, go-runewidth) are not nugetgo packages, and their conversions are not here, so they do not build from this repository |
| `src/github.com/itchyny/gojq/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `src/github.com/itchyny/gojq/nuget/README.md` | the package's README on nuget.org: the nugetgo pack rewrites its generated block, and the rest is written by hand |
| `pkg/github.com/itchyny/timefmt-go/` | timefmt-go's conversion, which the gojq project references. The package depends on `nugetgo.github.com.itchyny.timefmt-go` instead; it is here so this repository builds as-is |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (MIT) |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page, byte for byte as packed |

The tree is the converter's own: the gojq project reaches timefmt-go's as `../../../../pkg/github.com/itchyny/timefmt-go/`,
so `src/` and `pkg/` keep the paths the conversion gave them.

### Build this source

```
cd src/github.com/itchyny/gojq
dotnet build github.com.itchyny.gojq.csproj -c Release -p:GoStdLibVersion=1.26.12.1
```

The restore takes the `go.*` packages from nuget.org and builds timefmt-go from `pkg/`. `-p:GoStdLibVersion=1.26.12.1`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `a2444c05ce`: the go.* 1.26.12.1 release
record with two tools commits on top (the binary-compatibility guard's break-floor rule and the go2cs badge's image
address), whose runtime and source generators it carries unchanged. Built and packed with the .NET SDK 10.0.403. The
module's Go tests were converted and compared at the same commit, the whole module in one run: the root package and
`cli`. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (MIT).

The library is the work of itchyny and the contributors: [github.com/itchyny/gojq](https://github.com/itchyny/gojq).
Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/itchyny/gojq`. If you
maintain github.com/itchyny/gojq and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
