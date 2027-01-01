# nugetgo.github.com.spf13.cobra

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/spf13/cobra](https://github.com/spf13/cobra/tree/v1.10.2) v1.10.2, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Cobra Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-405_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/cobra-cs/blob/nuget-1.10.2.6/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.10.2.6-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/cobra-cs/tree/nuget-1.10.2.6)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.10.2-00ADD8?logo=go)](https://pkg.go.dev/github.com/spf13/cobra@v1.10.2) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/spf13/cobra](https://github.com/spf13/cobra/tree/v1.10.2) source to C# in [ritchiecarroll/cobra-cs](https://github.com/ritchiecarroll/cobra-cs/tree/nuget-1.10.2.6); licensed under Apache-2.0 — see [LICENSE.txt](https://github.com/ritchiecarroll/cobra-cs/blob/nuget-1.10.2.6/LICENSE.txt).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About spf13/cobra

[spf13/cobra](https://github.com/spf13/cobra) is a library for building command-line applications in Go. A program is a tree of commands, each with its own flags (parsed by pflag), arguments and help text, and Cobra writes the help and usage output, suggests a command when one is mistyped, and generates shell completion scripts for bash, zsh, fish and PowerShell.

## Install

```
dotnet add package nugetgo.github.com.spf13.cobra
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using go.github.com.spf13;
using static go.builtin;
using cobra = go.github.com.spf13.cobra_package;

var root = Ꮡ(new cobra.Command(Use: "greet NAME", Short: "Say hello to someone", Args: cobra.ExactArgs(1)));
var times = root.Value.Flags().IntP("times", "t", 1, "how often");
root.Value.Run = (_, names) => { for (nint i = 0; i < times.Value; i++) Console.WriteLine($"Hello, {names[0]}!"); };

root.Value.SetArgs(new @string[] { "Ann", "--times", "2" }.slice());
if (root.Execute() != null) Environment.Exit(1);
```

It prints:

```text
Hello, Ann!
Hello, Ann!
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- The module's package `doc`, which writes manual pages, is in this repository and not in the NuGet package.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.10.2 https://github.com/spf13/cobra
cd cobra
go2cs -recurse=nuget . ../cobra-converted
```

## License and thanks

The conversion carries the license of the module, Apache-2.0. The library is the work of The Cobra Authors: [github.com/spf13/cobra](https://github.com/spf13/cobra). Thank you.
