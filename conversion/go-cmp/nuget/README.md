# nugetgo.github.com.google.go-cmp

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/google/go-cmp](https://github.com/google/go-cmp/tree/v0.7.0) v0.7.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Go Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-698_matched_%2F_2_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/go-cmp-cs/blob/nuget-0.7.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.7.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go-cmp-cs/tree/nuget-0.7.0)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.7.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/google/go-cmp@v0.7.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/google/go-cmp](https://github.com/google/go-cmp/tree/v0.7.0) source to C# in [ritchiecarroll/go-cmp-cs](https://github.com/ritchiecarroll/go-cmp-cs/tree/nuget-0.7.0); licensed under BSD-3-Clause — see [LICENSE](https://github.com/ritchiecarroll/go-cmp-cs/blob/nuget-0.7.0/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About google/go-cmp

[google/go-cmp](https://github.com/google/go-cmp) compares two values in a test and shows where they differ. Options say what counts as equal: numbers within a tolerance, slices in any order, fields to leave out. With it, converted Go tests keep their form.

## Install

```
dotnet add package nugetgo.github.com.google.go-cmp
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using cmp = go.github.com.google.go_cmp.cmp_package;
using cmpopts = go.github.com.google.go_cmp.cmp.cmpopts_package;

var measured = new map<@string, double> { ["Oslo"] = 14.0, ["Paris"] = 21.04 };
var expected = new map<@string, double> { ["Paris"] = 21.0, ["Oslo"] = 14.0 };

Console.WriteLine(cmp.Equal(measured, expected));

// Equal within 0.05.
Console.WriteLine(cmp.Equal(measured, expected, cmpopts.EquateApprox(0, 0.05)));
```

It prints:

```text
False
True
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

The 2 disclosed tests are that one and the test that holds it.

## Differences and limits

- Where the keys of a map are pointers, `cmp.Diff` can show them in another order than Go: an object in .NET has no address that stays. One test compares such a text, and it is disclosed.
- A build of the C# source in the conversion repository warns once, `CS8794`, in report_reflect.cs. It is a test of a number that is always true. The program is the same with it, and the NuGet package gives no warning.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v0.7.0 https://github.com/google/go-cmp
cd go-cmp
go2cs -recurse=nuget . ../go-cmp-converted
```

## License and thanks

The conversion carries the license of the module, BSD-3-Clause. The library is the work of The Go Authors: [github.com/google/go-cmp](https://github.com/google/go-cmp). Thank you.
