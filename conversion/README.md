# gojq-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-164_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/gojq-cs/blob/nuget-0.12.19.4/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.12.19.4-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/gojq-cs/tree/nuget-0.12.19.4)
[![Go module](https://img.shields.io/badge/Go_module-@v0.12.19-00ADD8?logo=go)](https://pkg.go.dev/github.com/itchyny/gojq@v0.12.19) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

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

It prints (run on linux-x64 on 2027-01-01, with this package):

```text
Dune
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it
prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known
issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2027-01-01,
with go2cs 1.26.12.3: **164 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/itchyny/gojq` v0.12.19 |
| Checksum | `h1:ttXA0XCLEMoaLOz5lSeFOZ6u6Q3QxmG46vfgI4O0DEs=` |
| NuGet package | 0.12.19.4, from the tag [nuget-0.12.19.4](https://github.com/ritchiecarroll/gojq-cs/tree/nuget-0.12.19.4) |
| go2cs | 1.26.12.3 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `0.12.19.N`, where N counts up from 1. The package
holds one assembly. Its builds are equal on every platform, so it carries one set. It depends on
`nugetgo.github.com.itchyny.timefmt-go` 0.1.8.4.

## Differences and limits

- The package holds the library. The command `gojq` is in this repository and not in the NuGet package.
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
| `src/github.com/itchyny/gojq/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `windows/`, `linux/`, `darwin/` in a package's folder | the C# files that differ by system. A name such as `linux-arm64/` has the files of one processor. The project compiles the common files and those of the system it is built for |
| `src/github.com/itchyny/gojq/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `src/github.com/itchyny/gojq/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (MIT) |
| `pkg/github.com/itchyny/timefmt-go/` | the conversion of a dependency, which the module's projects reference. The package depends on `nugetgo.github.com.itchyny.timefmt-go` instead; it is here so that this repository builds as it is |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The tree is the converter's own: the module's projects reach the ones under `pkg/` by relative paths, so `src/` and
`pkg/` keep the paths the conversion gave them.

### Build this source

```
cd src/github.com/itchyny/gojq
dotnet build github.com.itchyny.gojq.csproj -c Release -p:GoStdLibVersion=1.26.12.3
```

This needs the .NET 10 SDK alone. The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.3`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

The build takes the files of the system it runs on. For another system, add for example `-p:GoTargetOS=linux
-p:GoTargetArch=arm64`. The systems are `windows`, `linux` and `darwin`, which is macOS; the processors are `amd64`
and `arm64`, and `windows` has `amd64` alone.

### How it was made

Converted with `go2cs -recurse=nuget`, once for each target (`windows/amd64`, `linux/amd64`, `darwin/amd64`,
`linux/arm64`, `darwin/arm64`), and joined into one tree, at go2cs commit `1621b1e4e0`, against the `go.*` packages of
release 1.26.12.3. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared at
the same commit: `github.com/itchyny/gojq` 164 matched, 0 disclosed. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (MIT).

The library is the work of itchyny and the contributors: [github.com/itchyny/gojq](https://github.com/itchyny/gojq).
Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/itchyny/gojq`. If you
maintain github.com/itchyny/gojq and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
