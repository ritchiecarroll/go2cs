# edwards25519-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-79_matched_%2F_2_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/edwards25519-cs/blob/nuget-1.2.0.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.2.0.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/edwards25519-cs/tree/nuget-1.2.0.2)
[![Go module](https://img.shields.io/badge/Go_module-@v1.2.0-00ADD8?logo=go)](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

[filippo.io/edwards25519](https://github.com/FiloSottile/edwards25519), the arithmetic of the curve under Ed25519, in
Go, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.filippo.io.edwards25519](https://www.nuget.org/packages/nugetgo.filippo.io.edwards25519).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by The Go
Authors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module, and C# code can call it too.

## Install

```
dotnet add package nugetgo.filippo.io.edwards25519
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go.filippo.io;
using edwards25519 = go.filippo.io.edwards25519_package;

// The base point added to itself, and to that sum the base point again, in the two possible orders.
var b = edwards25519.NewGeneratorPoint();
var left = edwards25519.NewIdentityPoint().Add(edwards25519.NewIdentityPoint().Add(b, b), b);
var right = edwards25519.NewIdentityPoint().Add(b, edwards25519.NewIdentityPoint().Add(b, b));

Console.WriteLine(left.Equal(right) == 1);
Console.WriteLine(Convert.ToHexString(b.Bytes().ToArray()));
```

It prints (run on linux-x64 on 2026-12-31, with this package):

```text
True
5866666666666666666666666666666666666666666666666666666666666666
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it
prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known
issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-31,
with go2cs 1.26.12.3: **79 matched, 2 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `filippo.io/edwards25519` v1.2.0 |
| Checksum | `h1:crnVqOiS4jqYleHd9vaKZ+HKtHfllngJIiOpNpoJsjo=` |
| NuGet package | 1.2.0.2, from the tag [nuget-1.2.0.2](https://github.com/ritchiecarroll/edwards25519-cs/tree/nuget-1.2.0.2) |
| go2cs | 1.26.12.3 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.2.0.N`, where N counts up from 1. The package holds
2 assemblies, one for each package of the module: `filippo.io.edwards25519`, `filippo.io.edwards25519.field`. Its
builds are equal on every platform, so it carries one set.

## Differences and limits

- The Go original is written to run in constant time. The C# has not been measured for that: do not use it where the
  time an operation takes could show a secret.
- Two tests differ: they ask for no memory allocation at all, and the C# allocates. The results of the calculations
  are equal.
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
git clone --branch v1.2.0 https://github.com/FiloSottile/edwards25519
cd edwards25519
go2cs -recurse=nuget . ../edwards25519-converted
```

The C# project is then under `src/filippo.io/edwards25519` in the output folder, and `dotnet build` builds it. It can
differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `edwards25519/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `edwards25519/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `edwards25519/nuget/README.md` | the package's page on nuget.org, as packed |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (BSD-3-Clause) |
| `VALIDATION.md`, `field.md`, `index.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `edwards25519/Directory.Build.targets` imports
the nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd edwards25519
dotnet build filippo.io.edwards25519.csproj -c Release -p:GoStdLibVersion=1.26.12.3
```

This needs the .NET 10 SDK alone. The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.3`
pins the go2cs standard-library release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `8286790499`, against the `go.*` packages
of release 1.26.12.3. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared
at the same commit: `filippo.io/edwards25519` 63 matched, 2 disclosed; `filippo.io/edwards25519/field` 16 matched, 0
disclosed. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (BSD-3-Clause).

The library is the work of The Go Authors: [filippo.io/edwards25519](https://github.com/FiloSottile/edwards25519).
Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `filippo.io/edwards25519`. If you
maintain filippo.io/edwards25519 and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
