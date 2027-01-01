# nugetgo.github.com.itchyny.gojq

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/itchyny/gojq](https://github.com/itchyny/gojq/tree/v0.12.19) v0.12.19, built on the Go 1.26.12 standard library; not affiliated with or endorsed by itchyny or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-164_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/gojq-cs/blob/nuget-0.12.19.4/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@0.12.19.4-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/gojq-cs/tree/nuget-0.12.19.4)\
[![Go module](https://img.shields.io/badge/Go_module-@v0.12.19-00ADD8?logo=go)](https://pkg.go.dev/github.com/itchyny/gojq@v0.12.19) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/itchyny/gojq](https://github.com/itchyny/gojq/tree/v0.12.19) source to C# in [ritchiecarroll/gojq-cs](https://github.com/ritchiecarroll/gojq-cs/tree/nuget-0.12.19.4); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/gojq-cs/blob/nuget-0.12.19.4/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About itchyny/gojq

[itchyny/gojq](https://github.com/itchyny/gojq) is an implementation of the jq query language in pure Go, usable as a library: `Parse` reads a jq query, `Compile` turns it into code, and `Run` applies it to a JSON value and yields each result through an iterator. This package carries the library only; the module's command-line front end (`cli` and `cmd/gojq`) is not part of it.

## Install

```
dotnet add package nugetgo.github.com.itchyny.gojq
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using go.github.com.itchyny;
using gojq = go.github.com.itchyny.gojq_package;

var (query, err) = gojq.Parse(".books[] | select(.pages > 500) | .title");
if (err != null) throw new Exception(err.Error());

var (input, _) = gojq.Parse("""{"books": [{"title": "Dune", "pages": 612}, {"title": "Emma", "pages": 474}]}""");
var (books, _) = input.Run(default!).Next();
var results = query.Run(books);
while (true)
{
    var (value, ok) = results.Next();
    if (!ok) break;
    Console.WriteLine(value is error failure ? $"error: {failure.Error()}" : value);
}
```

It prints:

```text
Dune
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- The package holds the library. The command `gojq` is in this repository and not in the NuGet package.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v0.12.19 https://github.com/itchyny/gojq
cd gojq
go2cs -recurse=nuget . ../gojq-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of itchyny and the contributors: [github.com/itchyny/gojq](https://github.com/itchyny/gojq). Thank you.
