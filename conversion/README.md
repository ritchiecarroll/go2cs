# cobra-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-405_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/cobra-cs/blob/nuget-1.10.2.5/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.10.2.5-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/cobra-cs/tree/nuget-1.10.2.5)
[![Go module](https://img.shields.io/badge/Go_module-@v1.10.2-00ADD8?logo=go)](https://pkg.go.dev/github.com/spf13/cobra@v1.10.2) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.2)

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

It prints (run on linux-x64 on 2026-12-28, with a rehearsal build of this package):

```text
Hello, Ann!
Hello, Ann!
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-28,
with go2cs 1.26.12.2: **405 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/spf13/cobra` v1.10.2 |
| Checksum | `h1:DMTTonx5m65Ic0GOoRY2c16WCbHxOOw6xxezuLaBpcU=` |
| NuGet package | 1.10.2.5, from the tag [nuget-1.10.2.5](https://github.com/ritchiecarroll/cobra-cs/tree/nuget-1.10.2.5) |
| go2cs | 1.26.12.2 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.10.2.N`, where N counts up from 1. The package holds
one assembly. Its builds differ by platform, so `lib/net10.0/` carries the Windows one and
`runtimes/<rid>/lib/net10.0/` carries each runtime's (linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64). It depends
on `nugetgo.github.com.inconshreveable.mousetrap` 1.1.0.5 and `nugetgo.github.com.spf13.pflag` 1.0.9.6.

## Differences and limits

- The module's package `doc`, which writes manual pages, is in this repository and not in the NuGet package.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods
  of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go
  string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The
  speed of this package has not been measured.
- It is compiled against the `go.*` packages of go2cs 1.26.12.2. A later release can need a rebuild of this package.
- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it
  before any use in production.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

You need Go 1.26 and the .NET 10 SDK.

```
dotnet tool install -g go2cs --version 1.26.12.2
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
| `src/github.com/spf13/cobra/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `src/github.com/spf13/cobra/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `src/github.com/spf13/cobra/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE.txt` | the upstream license, verbatim (Apache-2.0) |
| `pkg/github.com/spf13/pflag/` | the conversion of a dependency, which the module's projects reference. The package depends on `nugetgo.github.com.spf13.pflag` instead; it is here so that this repository builds as it is |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The tree is the converter's own: the module's projects reach the ones under `pkg/` by relative paths, so `src/` and
`pkg/` keep the paths the conversion gave them.

### Build this source

```
cd src/github.com/spf13/cobra
dotnet build github.com.spf13.cobra.csproj -c Release -p:GoStdLibVersion=1.26.12.2
```

The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.2` pins the go2cs standard-library
release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `87b4f38f25`, against the `go.*` packages
of release 1.26.12.2. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared
at the same commit: `github.com/spf13/cobra` 405 matched, 0 disclosed. The package ships that report as
`VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE.txt](LICENSE.txt) is the
upstream license, verbatim (Apache-2.0).

The library is the work of The Cobra Authors: [github.com/spf13/cobra](https://github.com/spf13/cobra). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/spf13/cobra`. If you
maintain github.com/spf13/cobra and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
