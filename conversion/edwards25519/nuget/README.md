# nugetgo.filippo.io.edwards25519

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) v1.2.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Go Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-79_matched_%2F_2_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/edwards25519-cs/blob/nuget-1.2.0.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.2.0.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/edwards25519-cs/tree/nuget-1.2.0.2)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.2.0-00ADD8?logo=go)](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) source to C# in [ritchiecarroll/edwards25519-cs](https://github.com/ritchiecarroll/edwards25519-cs/tree/nuget-1.2.0.2); licensed under BSD-3-Clause — see [LICENSE](https://github.com/ritchiecarroll/edwards25519-cs/blob/nuget-1.2.0.2/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About filippo.io/edwards25519

[filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519) is the arithmetic of the curve under Ed25519: points, scalars and, in its package field, the field elements. It is for a protocol that needs more than signing and verifying, which crypto/ed25519 does. The Go original is written to run in constant time; the C# has not been measured for that, so do not rely on it where a secret must not show in the time an operation takes.

2 of the module's 81 tests are disclosed: they ask for no memory allocation at all, and the C# allocates where Go does not. The results of the calculations are equal.

## Install

```
dotnet add package nugetgo.filippo.io.edwards25519
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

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

It prints:

```text
True
5866666666666666666666666666666666666666666666666666666666666666
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- The Go original is written to run in constant time. The C# has not been measured for that: do not use it where the time an operation takes could show a secret.
- Two tests differ: they ask for no memory allocation at all, and the C# allocates. The results of the calculations are equal.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.2.0 https://github.com/FiloSottile/edwards25519
cd edwards25519
go2cs -recurse=nuget . ../edwards25519-converted
```

## License and thanks

The conversion carries the license of the module, BSD-3-Clause. The library is the work of The Go Authors: [filippo.io/edwards25519](https://github.com/FiloSottile/edwards25519). Thank you.
