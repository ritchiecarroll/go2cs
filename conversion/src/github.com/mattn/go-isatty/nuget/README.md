# nugetgo.github.com.mattn.go-isatty

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/mattn/go-isatty](https://github.com/mattn/go-isatty/tree/v0.0.24) v0.0.24, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Yasuhiro Matsumoto or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-2_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/go-isatty-cs/blob/nuget-0.0.24/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.0.24-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go-isatty-cs/tree/nuget-0.0.24)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.0.24-00ADD8?logo=go)](https://pkg.go.dev/github.com/mattn/go-isatty@v0.0.24) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/mattn/go-isatty](https://github.com/mattn/go-isatty/tree/v0.0.24) source to C# in [ritchiecarroll/go-isatty-cs](https://github.com/ritchiecarroll/go-isatty-cs/tree/nuget-0.0.24); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/go-isatty-cs/blob/nuget-0.0.24/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About mattn/go-isatty

[mattn/go-isatty](https://github.com/mattn/go-isatty) says whether a file descriptor is a terminal, so that a program writes colors to a person and plain text to a file. Most Go loggers and color packages use it.

## Install

```
dotnet add package nugetgo.github.com.mattn.go-isatty
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using isatty = go.github.com.mattn.go_isatty.isatty_package;

// 1 is the standard output, on Linux and macOS. On Windows pass the handle that GetStdHandle gives.
Console.WriteLine(isatty.IsTerminal(1) ? "a terminal" : "a file or a pipe");
```

It prints this when its output goes to a file or a pipe:

```text
a file or a pipe
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- The module asks for an older `golang.org/x/sys` than v0.51.0. This package was made and tested with that version. A Go program that you convert with go2cs takes the package once it asks for it too; before that, go2cs converts the module from its source and says so.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v0.0.24 https://github.com/mattn/go-isatty
cd go-isatty
go2cs -recurse=nuget . ../go-isatty-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of Yasuhiro Matsumoto and the contributors: [github.com/mattn/go-isatty](https://github.com/mattn/go-isatty). Thank you.
