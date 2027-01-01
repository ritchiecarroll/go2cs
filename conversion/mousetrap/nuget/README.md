# nugetgo.github.com.inconshreveable.mousetrap

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap/tree/v1.1.0) v1.1.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Alan Shreve or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-no_Go_tests,_behavior_on_5_RIDs-blue?logo=go)](https://github.com/ritchiecarroll/mousetrap-cs/blob/nuget-1.1.0.6/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.1.0.6-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/mousetrap-cs/tree/nuget-1.1.0.6)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.1.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/inconshreveable/mousetrap@v1.1.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap/tree/v1.1.0) source to C# in [ritchiecarroll/mousetrap-cs](https://github.com/ritchiecarroll/mousetrap-cs/tree/nuget-1.1.0.6); licensed under Apache-2.0 — see [LICENSE](https://github.com/ritchiecarroll/mousetrap-cs/blob/nuget-1.1.0.6/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About inconshreveable/mousetrap

[inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap) answers one question for a command-line program on Windows: was it started by double-clicking it in File Explorer rather than from a console? A tool can use the answer to show instructions and wait, instead of printing its help into a window that closes before anyone reads it. On every other operating system the answer is always no.

## Install

```
dotnet add package nugetgo.github.com.inconshreveable.mousetrap
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using mousetrap = go.github.com.inconshreveable.mousetrap_package;

if (mousetrap.StartedByExplorer())
{
    Console.WriteLine("This is a command-line program. Start it from a terminal.");
    Console.ReadKey();
    return;
}
Console.WriteLine("Started from a terminal.");
```

It prints:

```text
Started from a terminal.
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

The module has no Go tests. Instead, one sample program was run with go run and, converted, with dotnet, on Windows, and on Linux and macOS with both processor architectures. The output was the same, byte for byte, on all five. The Tests badge above leads to the report.

## Differences and limits

- On every other system than Windows the answer is always `false`, as in Go.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.1.0 https://github.com/inconshreveable/mousetrap
cd mousetrap
go2cs -recurse=nuget . ../mousetrap-converted
```

## License and thanks

The conversion carries the license of the module, Apache-2.0. The library is the work of Alan Shreve and the contributors: [github.com/inconshreveable/mousetrap](https://github.com/inconshreveable/mousetrap). Thank you.
