# nugetgo.github.com.hashicorp.golang-lru.v2

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/hashicorp/golang-lru/v2](https://github.com/hashicorp/golang-lru/tree/v2.0.7) v2.0.7, built on the Go 1.26.12 standard library; not affiliated with or endorsed by HashiCorp, Inc. or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-37_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/golang-lru-cs/blob/nuget-2.0.7/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@2.0.7-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/golang-lru-cs/tree/nuget-2.0.7)\
[![Go module](https://img.shields.io/badge/Go_module-@v2.0.7-00ADD8?logo=go)](https://pkg.go.dev/github.com/hashicorp/golang-lru/v2@v2.0.7) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/hashicorp/golang-lru/v2](https://github.com/hashicorp/golang-lru/tree/v2.0.7) source to C# in [ritchiecarroll/golang-lru-cs](https://github.com/ritchiecarroll/golang-lru-cs/tree/nuget-2.0.7); licensed under MPL-2.0 — see [LICENSE](https://github.com/ritchiecarroll/golang-lru-cs/blob/nuget-2.0.7/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About hashicorp/golang-lru

[hashicorp/golang-lru](https://github.com/hashicorp/golang-lru) is a cache for a fixed number of entries that drops the one not used for the longest time. Several goroutines can use it at once. `expirable` also drops entries by their age, and the 2Q form keeps what is used often.

## Install

```
dotnet add package nugetgo.github.com.hashicorp.golang-lru.v2
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using lru = go.github.com.hashicorp.golang_lru.v2.lru_package;

// Room for two entries: the one that was not used for the longest time goes first.
var (cache, err) = lru.New<@string, nint>(2);
if (err != null) throw new Exception(err.Error());

cache.Add("Dune", 1965);
cache.Add("Emma", 1815);
cache.Get("Dune");
cache.Add("Solaris", 1961);

Console.WriteLine($"Dune: {cache.Contains("Dune")}, Emma: {cache.Contains("Emma")}, Solaris: {cache.Contains("Solaris")}");
```

It prints:

```text
Dune: True, Emma: False, Solaris: True
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- A build of the C# source in the conversion repository warns twice, `CS8714`, in the code that go2cs generates. It is about the nullability of a type parameter. The program is the same with it, and the NuGet package gives no warning.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v2.0.7 https://github.com/hashicorp/golang-lru
cd golang-lru
go2cs -recurse=nuget . ../golang-lru-converted
```

## License and thanks

The conversion carries the license of the module, MPL-2.0. The C# files stay under the Mozilla Public License 2.0, as the Go files are, and their source is in the conversion repository. A program that uses the package keeps its own license. The library is the work of HashiCorp, Inc. and the contributors: [github.com/hashicorp/golang-lru](https://github.com/hashicorp/golang-lru). Thank you.
