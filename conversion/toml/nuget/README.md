# nugetgo.github.com.BurntSushi.toml

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/BurntSushi/toml](https://github.com/BurntSushi/toml/tree/v1.6.0) v1.6.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by TOML authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-1174_matched_%2F_1_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/toml-cs/blob/nuget-1.6.0.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.6.0.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/toml-cs/tree/nuget-1.6.0.2)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.6.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/BurntSushi/toml@v1.6.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/BurntSushi/toml](https://github.com/BurntSushi/toml/tree/v1.6.0) source to C# in [ritchiecarroll/toml-cs](https://github.com/ritchiecarroll/toml-cs/tree/nuget-1.6.0.2); licensed under MIT — see [COPYING](https://github.com/ritchiecarroll/toml-cs/blob/nuget-1.6.0.2/COPYING).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About BurntSushi/toml

[BurntSushi/toml](https://github.com/BurntSushi/toml) reads TOML into structs and maps and writes it back, and its errors name the line and the place in the file.

The module's command-line tools are not in this package.

1 of the 1,175 tests is disclosed for its name alone: Go names it after a type that C# reflection names differently. It passes in both.

## Install

```
dotnet add package nugetgo.github.com.BurntSushi.toml
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using static go.builtin;
using toml = go.github.com.BurntSushi.toml_package;

var settings = Ꮡ(new map<@string, object>());
var err = toml.Unmarshal((slice<byte>)(@string)"""
    title = "Books"
    [server]
    port = 8080
    """, settings);
if (err != null) throw new Exception(err.Error());

var server = (map<@string, object>)settings.Value["server"];
Console.WriteLine($"{settings.Value["title"]} on port {server["port"]}");
```

It prints:

```text
Books on port 8080
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- One test differs in its name alone: Go names it after a type that reflection in C# names differently. It passes in both.
- The module's command-line tools are in this repository and not in the NuGet package.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.6.0 https://github.com/BurntSushi/toml
cd toml
go2cs -recurse=nuget . ../toml-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of TOML authors and the contributors: [github.com/BurntSushi/toml](https://github.com/BurntSushi/toml). Thank you.
