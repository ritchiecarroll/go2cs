# nugetgo.github.com.pkg.errors

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/pkg/errors](https://github.com/pkg/errors/tree/v0.9.1) v0.9.1, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Dave Cheney or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-44_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/pkg-errors-cs/blob/nuget-0.9.1.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.9.1.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/pkg-errors-cs/tree/nuget-0.9.1.2)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.9.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/pkg/errors@v0.9.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/pkg/errors](https://github.com/pkg/errors/tree/v0.9.1) source to C# in [ritchiecarroll/pkg-errors-cs](https://github.com/ritchiecarroll/pkg-errors-cs/tree/nuget-0.9.1.2); licensed under BSD-2-Clause — see [LICENSE](https://github.com/ritchiecarroll/pkg-errors-cs/blob/nuget-0.9.1.2/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About pkg/errors

[pkg/errors](https://github.com/pkg/errors) makes errors that keep their cause and the stack trace of the place they were made. Many older Go modules still return them. Go has had errors.Is, errors.As and wrapping with %w of its own since Go 1.13, and this package works with them.

13 of the 44 matched tests fail in Go in the same way, so they show nothing: twelve look for the module in a folder of its own name, and one for a function name that Go 1.26 writes in another form.

## Install

```
dotnet add package nugetgo.github.com.pkg.errors
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using errors = go.github.com.pkg.errors_package;

var cause = errors.New("no such file");
var err = errors.Wrap(cause, "reading the settings");

Console.WriteLine(err.Error());
Console.WriteLine(ReferenceEquals(errors.Cause(err), cause));
```

It prints:

```text
reading the settings: no such file
True
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- 13 of the 44 tests fail in Go in the same way, so they show nothing: twelve look for the module in a folder of its own name, and one looks for a function name that Go 1.26 writes in another form.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v0.9.1 https://github.com/pkg/errors
cd errors
go mod init github.com/pkg/errors
go2cs -recurse=nuget . ../errors-converted
```

## License and thanks

The conversion carries the license of the module, BSD-2-Clause. The library is the work of Dave Cheney and the contributors: [github.com/pkg/errors](https://github.com/pkg/errors). Thank you.
