# nugetgo.golang.org.x.sys

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys@v0.51.0) v0.51.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Go Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-184_matched_%2F_3_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/sys-cs/blob/nuget-0.51.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.51.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/sys-cs/tree/nuget-0.51.0)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.51.0-00ADD8?logo=go)](https://pkg.go.dev/golang.org/x/sys@v0.51.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys@v0.51.0) source to C# in [ritchiecarroll/sys-cs](https://github.com/ritchiecarroll/sys-cs/tree/nuget-0.51.0); licensed under BSD-3-Clause — see [LICENSE](https://github.com/ritchiecarroll/sys-cs/blob/nuget-0.51.0/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About x/sys

[golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) reaches what Go's standard library leaves out of the operating system: `unix` has the system calls of Linux and macOS, `windows` the Windows API with `windows/registry` and `windows/svc`, and `cpu` says what the processor can do. Most larger Go modules need it.

## Install

```
dotnet add package nugetgo.golang.org.x.sys
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using unix = go.golang.org.x.sys.unix_package;

// A pipe, on Linux or macOS. For Windows the module has golang.org/x/sys/windows.
var ends = new nint[2].slice();
var err = unix.Pipe(ends);
if (err != null) throw new Exception(err.Error());

unix.Write(ends[1], (slice<byte>)(@string)"hello");

var buffer = new byte[16].slice();
var (count, problem) = unix.Read(ends[0], buffer);
if (problem != null) throw new Exception(problem.Error());
Console.WriteLine($"{count} bytes: {(@string)buffer[..(int)count]}");
```

It prints:

```text
5 bytes: hello
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

The tests ran on Linux. Those of `windows` and the packages under it did not run: Go has no file of them there.

2 of the 3 disclosed tests count allocated objects. The third reads a local array through an unsafe pointer.

## Differences and limits

- `windows` and the packages under it have content on Windows alone, and `unix` on Linux and macOS. On the other systems the package is there and empty, so that `using` compiles; naming something of it does not.
- Two pointers to one field inside an array of a struct can be unequal, where they are equal in Go. Compare the values, or the indexes.
- A local array read as one number through an unsafe pointer, `*(*uint64)(unsafe.Pointer(&buffer))`, stops with a message. One test of the timer descriptors does so, and it is disclosed.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v0.51.0 https://github.com/golang/sys
cd sys
go2cs -recurse=nuget -inline-arrays=+golang.org/x/sys/... . ../sys-converted
```

## License and thanks

The conversion carries the license of the module, BSD-3-Clause. The library is the work of The Go Authors: [golang.org/x/sys](https://github.com/golang/sys). Thank you.
