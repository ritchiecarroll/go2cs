# nugetgo.golang.org.x.time

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [golang.org/x/time](https://pkg.go.dev/golang.org/x/time@v0.15.0) v0.15.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Go Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-32_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/time-cs/blob/nuget-0.15.0.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.15.0.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/time-cs/tree/nuget-0.15.0.2)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.15.0-00ADD8?logo=go)](https://pkg.go.dev/golang.org/x/time@v0.15.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [golang.org/x/time](https://pkg.go.dev/golang.org/x/time@v0.15.0) source to C# in [ritchiecarroll/time-cs](https://github.com/ritchiecarroll/time-cs/tree/nuget-0.15.0.2); licensed under BSD-3-Clause — see [LICENSE](https://github.com/ritchiecarroll/time-cs/blob/nuget-0.15.0.2/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About x/time

[golang.org/x/time](https://pkg.go.dev/golang.org/x/time) holds one package, rate: a limiter that says how many events a second may happen and how many at once. A caller asks whether an event is allowed now, waits until it is, or reserves a place.

## Install

```
dotnet add package nugetgo.golang.org.x.time
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go.golang.org.x.time;
using rate = go.golang.org.x.time.rate_package;

// One event each second, and up to three at once.
var limiter = rate.NewLimiter(1, 3);
for (var i = 1; i <= 5; i++)
    Console.WriteLine($"request {i}: {(limiter.Allow() ? "allowed" : "refused")}");
```

It prints:

```text
request 1: allowed
request 2: allowed
request 3: allowed
request 4: refused
request 5: refused
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v0.15.0 https://github.com/golang/time
cd time
go2cs -recurse=nuget . ../time-converted
```

## License and thanks

The conversion carries the license of the module, BSD-3-Clause. The library is the work of The Go Authors: [golang.org/x/time](https://github.com/golang/time). Thank you.
