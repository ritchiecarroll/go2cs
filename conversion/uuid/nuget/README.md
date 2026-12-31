# nugetgo.github.com.google.uuid

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/google/uuid](https://github.com/google/uuid/tree/v1.6.0) v1.6.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Google Inc. or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-54_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/uuid-cs/blob/nuget-1.6.0.7/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.6.0.7-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/uuid-cs/tree/nuget-1.6.0.7)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.6.0-00ADD8?logo=go)](https://pkg.go.dev/github.com/google/uuid@v1.6.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/google/uuid](https://github.com/google/uuid/tree/v1.6.0) source to C# in [ritchiecarroll/uuid-cs](https://github.com/ritchiecarroll/uuid-cs/tree/nuget-1.6.0.7); licensed under BSD-3-Clause — see [LICENSE](https://github.com/ritchiecarroll/uuid-cs/blob/nuget-1.6.0.7/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About google/uuid

[google/uuid](https://github.com/google/uuid) is Google's Go package for creating, parsing and formatting universally unique identifiers. It makes random version 4 UUIDs, time-ordered version 6 and version 7 UUIDs, name-based UUIDs hashed with MD5 or SHA-1, and the older time-based and DCE Security forms, and it reads the usual text forms back. A UUID is a 16-byte array, so two values compare with == and one can serve as a map key.

## Install

```
dotnet add package nugetgo.github.com.google.uuid
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using uuid = go.github.com.google.uuid_package;

// The name of a web site always gives the same identifier.
var site = uuid.NewSHA1(uuid.NameSpaceDNS, "example.com"u8.ToArray());
Console.WriteLine(site);

// Go returns the error beside the value; C# gets a tuple.
var (id, err) = uuid.Parse("not-a-uuid");
Console.WriteLine(err != null ? $"error: {err.Error()}" : $"{id}");
```

It prints:

```text
cfbff0d1-9375-5685-968c-48ce8b15ae17
error: invalid UUID length: 10
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

The disclosed test, `TestVersion6`, depends on the clock: it passes in some runs and fails in others.

## Differences and limits

- `TestVersion6` fails in some runs. In uuid v1.6.0 two version 6 identifiers made right after each other can read as if time ran backwards, in Go as well; in C# it happens more often. Use version 7 when the order matters.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.6.0 https://github.com/google/uuid
cd uuid
go2cs -recurse=nuget . ../uuid-converted
```

## License and thanks

The conversion carries the license of the module, BSD-3-Clause. The library is the work of Google Inc. and the contributors: [github.com/google/uuid](https://github.com/google/uuid). Thank you.
