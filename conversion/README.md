# mousetrap-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-no_Go_tests,_behavior_on_5_RIDs-blue?logo=go)](https://github.com/ritchiecarroll/mousetrap-cs/blob/nuget-1.1.0.6/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.1.0.6-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/mousetrap-cs/tree/nuget-1.1.0.6)
[![Go module](https://img.shields.io/badge/Go_module-@v1.1.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/inconshreveable/mousetrap@v1.1.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

[github.com/inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap), a Go package that tells whether
a Windows program was started from File Explorer, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs)
and published on NuGet as
[nugetgo.github.com.inconshreveable.mousetrap](https://www.nuget.org/packages/nugetgo.github.com.inconshreveable.mousetrap).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by Alan Shreve
or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module, and C# code can call it too.

## Install

```
dotnet add package nugetgo.github.com.inconshreveable.mousetrap
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using mousetrap = go.github.com.inconshreveable.mousetrap_package;

if (mousetrap.StartedByExplorer())
{
    Console.WriteLine("This is a command-line program. Start it from a terminal.");
    Console.ReadKey();
    return;
}
Console.WriteLine("Started from a terminal.");
```

It prints (run on linux-x64 on 2026-12-31, with this package):

```text
Started from a terminal.
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it
prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known
issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

The module has no Go tests. Instead, one sample program was run with `go run` and, converted, with `dotnet`, on
Windows, and on Linux and macOS with both processor architectures (x64 and arm64), with go2cs 1.26.12.3. The output
was the same, byte for byte, on all five. [VALIDATION.md](VALIDATION.md) has the runs.

## Versions

| | |
|:--|:--|
| Go module | `github.com/inconshreveable/mousetrap` v1.1.0 |
| Checksum | `h1:wN+x4NVGpMsO7ErUn/mUI3vEoE6Jt13X2s0bqwp9tc8=` |
| NuGet package | 1.1.0.6, from the tag [nuget-1.1.0.6](https://github.com/ritchiecarroll/mousetrap-cs/tree/nuget-1.1.0.6) |
| go2cs | 1.26.12.3 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.1.0.N`, where N counts up from 1. The package holds
one assembly. Its builds differ by platform, so `lib/net10.0/` carries the Windows one and
`runtimes/<rid>/lib/net10.0/` carries each runtime's (linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64).

## Differences and limits

- On every other system than Windows the answer is always `false`, as in Go.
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
git clone --branch v1.1.0 https://github.com/inconshreveable/mousetrap
cd mousetrap
go2cs -recurse=nuget . ../mousetrap-converted
```

The C# project is then under `src/github.com/inconshreveable/mousetrap` in the output folder, and `dotnet build`
builds it. It can differ from this repository in small things, such as the first lines of each file, which name the
version of the module.

## What is here

| Path | What it is |
|:--|:--|
| `mousetrap/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `windows/`, `linux/`, `darwin/` in a package's folder | the C# files that differ by system. A name such as `linux-arm64/` has the files of one processor. The project compiles the common files and those of the system it is built for |
| `mousetrap/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `mousetrap/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (Apache-2.0) |
| `VALIDATION.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `mousetrap/Directory.Build.targets` imports the
nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd mousetrap
dotnet build github.com.inconshreveable.mousetrap.csproj -c Release -p:GoStdLibVersion=1.26.12.3
```

This needs the .NET 10 SDK alone. The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.3`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

The build takes the files of the system it runs on. For another system, add for example `-p:GoTargetOS=linux
-p:GoTargetArch=arm64`. The systems are `windows`, `linux` and `darwin`, which is macOS; the processors are `amd64`
and `arm64`, and `windows` has `amd64` alone.

### How it was made

Converted with `go2cs -recurse=nuget`, once for each target (`windows/amd64`, `linux/amd64`, `darwin/amd64`,
`linux/arm64`, `darwin/arm64`), and joined into one tree, at go2cs commit `8286790499`, against the `go.*` packages of
release 1.26.12.3. Built and packed with the .NET SDK 10.0.405. The package ships the runs of the sample program as
`VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (Apache-2.0).

The library is the work of Alan Shreve and the contributors:
[github.com/inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/inconshreveable/mousetrap`. If you
maintain github.com/inconshreveable/mousetrap and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
