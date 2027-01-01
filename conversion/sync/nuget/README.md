# nugetgo.golang.org.x.sync

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync@v0.19.0) v0.19.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Go Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-27_matched_%2F_1_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/sync-cs/blob/nuget-0.19.0.7/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.19.0.7-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/sync-cs/tree/nuget-0.19.0.7)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.19.0-00ADD8?logo=go)](https://pkg.go.dev/golang.org/x/sync@v0.19.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync@v0.19.0) source to C# in [ritchiecarroll/sync-cs](https://github.com/ritchiecarroll/sync-cs/tree/nuget-0.19.0.7); licensed under BSD-3-Clause — see [LICENSE](https://github.com/ritchiecarroll/sync-cs/blob/nuget-0.19.0.7/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About golang.org/x/sync

[golang.org/x/sync](https://github.com/golang/sync) is a module from the Go project with concurrency tools beyond the standard library's sync package. errgroup runs a group of goroutines and returns the first error any of them reports, optionally limiting how many run at once; semaphore is a weighted semaphore; singleflight lets concurrent callers asking for the same key share the result of one call; and syncmap is the concurrent map that became the standard library's sync.Map.

## Install

```
dotnet add package nugetgo.golang.org.x.sync
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using go.golang.org.x.sync;
using static go.builtin;
using errgroup = go.golang.org.x.sync.errgroup_package;
using errors = go.errors_package;

var group = Ꮡ(new errgroup.Group());
foreach (var name in new[] { "first", "second", "third" })
    group.Go(() => name == "second" ? errors.New($"{name} failed") : default!);

var err = group.Wait();
Console.WriteLine(err == null ? "all done" : err.Error());
```

It prints:

```text
second failed
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- One test of `semaphore`, `TestWeightedAcquire`, differs: it allows 10 ms for a call, and the first call takes longer in .NET, because .NET compiles the code then.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v0.19.0 https://github.com/golang/sync
cd sync
go2cs -recurse=nuget . ../sync-converted
```

## License and thanks

The conversion carries the license of the module, BSD-3-Clause. The library is the work of The Go Authors: [golang.org/x/sync](https://github.com/golang/sync). Thank you.
