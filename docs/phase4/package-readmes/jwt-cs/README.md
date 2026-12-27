# jwt-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-189_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/jwt-cs/blob/nuget-5.3.1.5/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@5.3.1.5-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/jwt-cs/tree/nuget-5.3.1.5)
[![Go module](https://img.shields.io/badge/Go_module-@v5.3.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/golang-jwt/jwt/v5@v5.3.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt), a Go library that signs, reads and checks JSON Web
Tokens, converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.golang-jwt.jwt.v5](https://www.nuget.org/packages/nugetgo.github.com.golang-jwt.jwt.v5).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by the
golang-jwt maintainers or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module, and C# code can call it too.

## Install

```
dotnet add package nugetgo.github.com.golang-jwt.jwt.v5
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.github.com.golang_jwt.jwt.v5;
using jwt = go.github.com.golang_jwt.jwt.v5.jwt_package;

var secret = "a secret of the server"u8.ToArray().slice();
var claims = new jwt.MapClaims(1) { ["sub"] = (@string)"ann" };
var (text, err) = jwt.NewWithClaims(new jwt.SigningMethodHMACжSigningMethod(jwt.SigningMethodHS256), claims).Value.SignedString(secret);
if (err != null) throw new Exception(err.Error());

var (token, failure) = jwt.Parse(text, _ => (secret, default!), jwt.WithValidMethods(new @string[] { "HS256" }.slice()));
Console.WriteLine(failure == null ? $"valid: {token.Value.Valid}" : failure.Error());

(_, failure) = jwt.Parse(text, _ => ("another secret"u8.ToArray().slice(), default!));
Console.WriteLine(failure.Error());
```

It prints (run on Linux on 2026-12-27, with the package 5.3.1.5 from nuget.org):

```text
valid: True
token signature is invalid: signature is invalid
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-26,
with go2cs 1.26.12.1: **189 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/golang-jwt/jwt/v5` v5.3.1 |
| Checksum | `h1:kYf81DTWFe7t+1VvL7eS+jKFVWaUnK9cB1qbwn63YCY=` |
| NuGet package | 5.3.1.5, from the tag [nuget-5.3.1.5](https://github.com/ritchiecarroll/jwt-cs/tree/nuget-5.3.1.5) |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `5.3.1.N`, where N counts up from 1. The package holds
two assemblies: the module's root package and `request`.

## Differences and limits

- A signing method is passed in a wrapper, as in the example: `new
  jwt.SigningMethodHMACжSigningMethod(jwt.SigningMethodHS256)`.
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
git clone --branch v5.3.1 https://github.com/golang-jwt/jwt
cd jwt
go2cs -recurse=nuget . ../jwt-converted
```

The C# project is then under `src/github.com/golang-jwt/jwt/v5` in the output folder, and `dotnet build` builds it. It
can differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `jwt/*.cs`, `jwt/github.com.golang-jwt.jwt.v5.csproj` | the module's root package: C# generated by go2cs from the Go source. Do not edit it: change the Go module and convert again. |
| `jwt/request/` | the `request` package, the package's second assembly |
| `jwt/test/` | the module's `test` package: jwt's own test fixtures, converted but not packed |
| `jwt/cmd/jwt/` | the module's `jwt` command, converted but not packed |
| `jwt/Directory.Build.targets` | written by the nugetgo pack: the assemblies' copyright names the upstream holders |
| `jwt/nuget/README.md` | the package's README on nuget.org: the nugetgo pack rewrites its generated block, and the rest is written by hand |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (MIT) |
| `VALIDATION.md`, `index.md`, `request.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `jwt/Directory.Build.targets` imports the
nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd jwt
dotnet build github.com.golang-jwt.jwt.v5.csproj -c Release -p:GoStdLibVersion=1.26.12.1
dotnet build request/github.com.golang-jwt.jwt.v5.request.csproj -c Release -p:GoStdLibVersion=1.26.12.1
```

The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.1` pins the go2cs standard-library
release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `a2444c05ce`: the go.* 1.26.12.1 release
record with two tools commits on top (the binary-compatibility guard's break-floor rule and the go2cs badge's image
address), whose runtime and source generators it carries unchanged. Built and packed with the .NET SDK 10.0.403. The
module's Go tests were converted and compared at the same commit: 189 matched, 0 disclosed, across the root package
(186) and `request` (3). The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (MIT).

The library is the work of the golang-jwt maintainers and the contributors:
[github.com/golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/golang-jwt/jwt/v5`. If you
maintain golang-jwt and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
