# cobra-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-405_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/cobra-cs/blob/nuget-1.10.2.4/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.10.2.4-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/cobra-cs/tree/nuget-1.10.2.4)
[![Go module](https://img.shields.io/badge/Go_module-@v1.10.2-00ADD8?logo=go)](https://pkg.go.dev/github.com/spf13/cobra@v1.10.2) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[github.com/spf13/cobra](https://github.com/spf13/cobra), a Go library for command-line programs with commands, flags
and help, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.spf13.cobra](https://www.nuget.org/packages/nugetgo.github.com.spf13.cobra).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by The Cobra
Authors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module, and C# code can call it too.

## Install

```
dotnet add package nugetgo.github.com.spf13.cobra
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.github.com.spf13;
using static go.builtin;
using cobra = go.github.com.spf13.cobra_package;

var root = Ꮡ(new cobra.Command(Use: "greet NAME", Short: "Say hello to someone", Args: cobra.ExactArgs(1)));
var times = root.Value.Flags().IntP("times", "t", 1, "how often");
root.Value.Run = (_, names) => { for (nint i = 0; i < times.Value; i++) Console.WriteLine($"Hello, {names[0]}!"); };

root.Value.SetArgs(new @string[] { "Ann", "--times", "2" }.slice());
if (root.Execute() != null) Environment.Exit(1);
```

It prints (run on Linux on 2026-12-27, with the package 1.10.2.4 from nuget.org):

```text
Hello, Ann!
Hello, Ann!
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-26,
with go2cs 1.26.12.1: **405 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/spf13/cobra` v1.10.2 |
| Checksum | `h1:DMTTonx5m65Ic0GOoRY2c16WCbHxOOw6xxezuLaBpcU=` |
| NuGet package | 1.10.2.4, from the tag [nuget-1.10.2.4](https://github.com/ritchiecarroll/cobra-cs/tree/nuget-1.10.2.4) |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.10.2.N`, where N counts up from 1. The package holds
one assembly per operating system, the module's root package: its Windows build differs from the others, so
`lib/net10.0/` carries the Windows assembly and `runtimes/<rid>/lib/net10.0/` carries each runtime's. It depends on
`nugetgo.github.com.spf13.pflag` and `nugetgo.github.com.inconshreveable.mousetrap`.

## Differences and limits

- The module's package `doc`, which writes manual pages, is in this repository and not in the NuGet package.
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
git clone --branch v1.10.2 https://github.com/spf13/cobra
cd cobra
go2cs -recurse=nuget . ../cobra-converted
```

The C# project is then under `src/github.com/spf13/cobra` in the output folder, and `dotnet build` builds it. It can
differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `src/github.com/spf13/cobra/*.cs`, `src/github.com/spf13/cobra/github.com.spf13.cobra.csproj` | the module's root package, converted for linux/amd64: C# generated by go2cs from the Go source. Do not edit it: change the Go module and convert again. |
| `src/github.com/spf13/cobra/doc/` | the module's `doc` package, converted and validated but not packed: its imports, go-md2man and yaml.v3, are not nugetgo packages, and their conversions are not here, so it does not build from this repository |
| `src/github.com/spf13/cobra/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `src/github.com/spf13/cobra/nuget/README.md` | the package's README on nuget.org: the nugetgo pack rewrites its generated block, and the rest is written by hand |
| `pkg/github.com/spf13/pflag/` | pflag's conversion, which the cobra project references. The package depends on `nugetgo.github.com.spf13.pflag` instead; it is here so this repository builds as-is |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE.txt` | the upstream license, verbatim (Apache 2.0) |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page, byte for byte as packed |

The tree is the converter's own: the cobra project reaches pflag's as `../../../../pkg/github.com/spf13/pflag/`, so
`src/` and `pkg/` keep the paths the conversion gave them.

### Build this source

```
cd src/github.com/spf13/cobra
dotnet build github.com.spf13.cobra.csproj -c Release -p:GoStdLibVersion=1.26.12.1
```

The restore takes the `go.*` packages from nuget.org and builds pflag from `pkg/`. `-p:GoStdLibVersion=1.26.12.1`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `a2444c05ce`: the go.* 1.26.12.1 release
record with two tools commits on top (the binary-compatibility guard's break-floor rule and the go2cs badge's image
address), whose runtime and source generators it carries unchanged. Built and packed with the .NET SDK 10.0.403. The
module's Go tests were converted and compared at the same commit, run without root's file-permission override: 405
matched, 0 disclosed in the root package. `doc` matched 19 of 19 and is not in the package. The package ships that
report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE.txt](LICENSE.txt) is the
upstream license, verbatim (Apache 2.0). It names no copyright holder; the package names the one in the module's own
source headers, "Copyright 2013-2023 The Cobra Authors".

The library is the work of The Cobra Authors: [github.com/spf13/cobra](https://github.com/spf13/cobra). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/spf13/cobra`. If you
maintain github.com/spf13/cobra and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
