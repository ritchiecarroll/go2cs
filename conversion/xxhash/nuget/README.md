# nugetgo.github.com.cespare.xxhash.v2

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/cespare/xxhash/v2](https://github.com/cespare/xxhash/tree/v2.3.0) v2.3.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Caleb Spare or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-153_matched_%2F_6_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/xxhash-cs/blob/nuget-2.3.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@2.3.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/xxhash-cs/tree/nuget-2.3.0)\
[![Go module](https://img.shields.io/badge/Go_module-@v2.3.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/cespare/xxhash/v2@v2.3.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/cespare/xxhash/v2](https://github.com/cespare/xxhash/tree/v2.3.0) source to C# in [ritchiecarroll/xxhash-cs](https://github.com/ritchiecarroll/xxhash-cs/tree/nuget-2.3.0); licensed under MIT — see [LICENSE.txt](https://github.com/ritchiecarroll/xxhash-cs/blob/nuget-2.3.0/LICENSE.txt).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About cespare/xxhash

[cespare/xxhash](https://github.com/cespare/xxhash) computes the 64-bit hash XXH64 of bytes or text, at once or in parts. It is for tables and checks, not for secrets.

## Install

```
dotnet add package nugetgo.github.com.cespare.xxhash.v2
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using xxhash = go.github.com.cespare.xxhash.v2.xxhash_package;

Console.WriteLine($"{xxhash.Sum64String("hello, world"):x16}");

// The same text in two parts gives the same number.
var digest = xxhash.New();
digest.WriteString("hello, ");
digest.WriteString("world");
Console.WriteLine($"{digest.Value.Sum64():x16}");
```

It prints:

```text
b33a384e6d1b1242
b33a384e6d1b1242
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

The 6 disclosed tests are those 4 and the two tests that hold them.

## Differences and limits

- The package has the portable Go form, converted to C#, and not the assembly that Go uses on amd64 and arm64. The numbers are the same.
- 4 tests count the objects that a function allocates, and the number is higher in C#. Each hash they make is Go's.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v2.3.0 https://github.com/cespare/xxhash
cd xxhash
go2cs -recurse=nuget . ../xxhash-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of Caleb Spare and the contributors: [github.com/cespare/xxhash](https://github.com/cespare/xxhash). Thank you.
