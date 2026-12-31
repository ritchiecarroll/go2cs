# pflag-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-177_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/pflag-cs/blob/nuget-1.0.9.7/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.0.9.7-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/pflag-cs/tree/nuget-1.0.9.7)
[![Go module](https://img.shields.io/badge/Go_module-@v1.0.9-00ADD8?logo=go)](https://pkg.go.dev/github.com/spf13/pflag@v1.0.9) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

[github.com/spf13/pflag](https://github.com/spf13/pflag), command-line flags for Go in the POSIX and GNU style,
converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.spf13.pflag](https://www.nuget.org/packages/nugetgo.github.com.spf13.pflag).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by the pflag
maintainers or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module, and C# code can call it too.

## Install

```
dotnet add package nugetgo.github.com.spf13.pflag
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.github.com.spf13;
using pflag = go.github.com.spf13.pflag_package;

var flags = pflag.NewFlagSet("copy", pflag.ContinueOnError);
var count = flags.IntP("count", "n", 1, "how many copies");
var force = flags.BoolP("force", "f", false, "overwrite existing files");

var err = flags.Parse(new @string[] { "-n", "3", "--force", "notes.txt" }.slice());
Console.WriteLine(err == null ? $"{count.Value} copies, force {force.Value}, of {flags.Value.Args()[0]}" : err.Error());
```

It prints (run on linux-x64 on 2026-12-31, with this package):

```text
3 copies, force True, of notes.txt
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it
prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known
issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-31,
with go2cs 1.26.12.3: **177 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/spf13/pflag` v1.0.9 |
| Checksum | `h1:9exaQaMOCwffKiiiYk6/BndUBv+iRViNW+4lEMi0PvY=` |
| NuGet package | 1.0.9.7, from the tag [nuget-1.0.9.7](https://github.com/ritchiecarroll/pflag-cs/tree/nuget-1.0.9.7) |
| go2cs | 1.26.12.3 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.0.9.N`, where N counts up from 1. The package holds
one assembly. Its builds differ by platform, so `lib/net10.0/` carries the Windows one and
`runtimes/<rid>/lib/net10.0/` carries each runtime's (linux-arm64, linux-x64, osx-arm64, osx-x64, win-x64).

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
git clone --branch v1.0.9 https://github.com/spf13/pflag
cd pflag
go2cs -recurse=nuget . ../pflag-converted
```

The C# project is then under `src/github.com/spf13/pflag` in the output folder, and `dotnet build` builds it. It can
differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `pflag/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `pflag/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `pflag/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (BSD-3-Clause) |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `pflag/Directory.Build.targets` imports the
nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd pflag
dotnet build github.com.spf13.pflag.csproj -c Release -p:GoStdLibVersion=1.26.12.3
```

This needs the .NET 10 SDK alone. The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.3`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `8286790499`, against the `go.*` packages
of release 1.26.12.3. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared
at the same commit: `github.com/spf13/pflag` 177 matched, 0 disclosed. The package ships that report as
`VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (BSD-3-Clause).

The library is the work of the pflag maintainers and the contributors:
[github.com/spf13/pflag](https://github.com/spf13/pflag). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/spf13/pflag`. If you
maintain github.com/spf13/pflag and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
