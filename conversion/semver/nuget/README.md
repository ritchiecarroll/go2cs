# nugetgo.github.com.Masterminds.semver.v3

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/Masterminds/semver/v3](https://github.com/Masterminds/semver/tree/v3.5.0) v3.5.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Matt Butcher and Matt Farina or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-49_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/masterminds-semver-cs/blob/nuget-3.5.0/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@3.5.0-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/masterminds-semver-cs/tree/nuget-3.5.0)\
[![Go module](https://img.shields.io/badge/Go_module-@v3.5.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/Masterminds/semver/v3@v3.5.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/Masterminds/semver/v3](https://github.com/Masterminds/semver/tree/v3.5.0) source to C# in [ritchiecarroll/masterminds-semver-cs](https://github.com/ritchiecarroll/masterminds-semver-cs/tree/nuget-3.5.0); licensed under MIT — see [LICENSE.txt](https://github.com/ritchiecarroll/masterminds-semver-cs/blob/nuget-3.5.0/LICENSE.txt).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About Masterminds/semver

[Masterminds/semver](https://github.com/Masterminds/semver) reads versions such as `v1.10`, compares and sorts them, counts one up, and checks them against ranges such as `^1.4 || ~2.1`. Helm uses it.

## Install

```
dotnet add package nugetgo.github.com.Masterminds.semver.v3
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using semver = go.github.com.Masterminds.semver.v3.semver_package;

var (range, err) = semver.NewConstraint("^1.4 || ~2.1");
if (err != null) throw new Exception(err.Error());

foreach (var text in new[] { "1.3.9", "1.10.0", "2.1.7", "2.2.0" })
    Console.WriteLine($"{text}: {range.Value.Check(semver.MustParse(text))}");

Console.WriteLine(semver.MustParse("v1.10").IncMinor().String());
```

It prints:

```text
1.3.9: False
1.10.0: True
2.1.7: True
2.2.0: False
1.11.0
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
git clone --branch v3.5.0 https://github.com/Masterminds/semver
cd semver
go2cs -recurse=nuget . ../semver-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of Matt Butcher, Matt Farina and the contributors: [github.com/Masterminds/semver](https://github.com/Masterminds/semver). Thank you.
