# nugetgo.go.uber.org.zap

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [go.uber.org/zap](https://pkg.go.dev/go.uber.org/zap@v1.28.0) v1.28.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Uber Technologies, Inc. or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-786_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/zap-cs/blob/nuget-1.28.0.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.28.0.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/zap-cs/tree/nuget-1.28.0.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.28.0-00ADD8?logo=go)](https://pkg.go.dev/go.uber.org/zap@v1.28.0) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.2)

Converted from [go.uber.org/zap](https://pkg.go.dev/go.uber.org/zap@v1.28.0) source to C# in [ritchiecarroll/zap-cs](https://github.com/ritchiecarroll/zap-cs/tree/nuget-1.28.0.1); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/zap-cs/blob/nuget-1.28.0.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.2: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About uber-go/zap

[go.uber.org/zap](https://pkg.go.dev/go.uber.org/zap) is a structured logger: it writes JSON lines with typed fields, and leaves out what is below its level at little cost. Converted Go services log through it. New C# code has Microsoft.Extensions.Logging.

## Install

```
dotnet add package nugetgo.go.uber.org.zap
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using go.go.uber.org;
using zap = go.go.uber.org.zap_package;

var log = zap.NewExample();
log.Info("order received", zap.String("customer", "Ann"), zap.Int("items", 3));
log.Value.Sync();
```

It prints:

```text
{"level":"info","msg":"order received","customer":"Ann","items":3}
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

## Differences and limits

- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#, and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With Go 1.26 and the .NET 10 SDK:

```
dotnet tool install -g go2cs
git clone --branch v1.28.0 https://github.com/uber-go/zap
cd zap
go2cs -recurse=nuget . ../zap-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of Uber Technologies, Inc. and the contributors: [go.uber.org/zap](https://github.com/uber-go/zap). Thank you.
