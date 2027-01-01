# nugetgo.github.com.rs.cors

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/rs/cors](https://github.com/rs/cors/tree/v1.11.1) v1.11.1, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Olivier Poitrey or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-174_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/cors-cs/blob/nuget-1.11.1.2/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.11.1.2-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/cors-cs/tree/nuget-1.11.1.2)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.11.1-00ADD8?logo=go)](https://pkg.go.dev/github.com/rs/cors@v1.11.1) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/rs/cors](https://github.com/rs/cors/tree/v1.11.1) source to C# in [ritchiecarroll/cors-cs](https://github.com/ritchiecarroll/cors-cs/tree/nuget-1.11.1.2); licensed under MIT — see [LICENSE](https://github.com/ritchiecarroll/cors-cs/blob/nuget-1.11.1.2/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About rs/cors

[rs/cors](https://github.com/rs/cors) answers cross-origin requests for a net/http service: it handles the preflight request and sets the headers that let a browser on another site use the service.

## Install

```
dotnet add package nugetgo.github.com.rs.cors
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

```csharp
using go;
using go.github.com.rs;
using cors = go.github.com.rs.cors_package;
using fmt = go.fmt_package;
using http = go.net.http_package;

http.HandleFunc("/", (w, r) => fmt.Fprintln(w, "hello"));
var pages = new http.ServeMuxжHandler(http.DefaultServeMux);
var policy = cors.New(new cors.Options(AllowedOrigins: new @string[] { "https://example.com" }.slice()));

var err = http.ListenAndServe("127.0.0.1:8080", policy.Handler(pages));
Console.WriteLine(err.Error());
```

Ask it from another terminal:

```
curl -i -H "Origin: https://example.com" http://127.0.0.1:8080/
```

It answers:

```text
HTTP/1.1 200 OK
Access-Control-Allow-Origin: https://example.com
Vary: Origin
...

hello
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
git clone --branch v1.11.1 https://github.com/rs/cors
cd cors
go2cs -recurse=nuget . ../cors-converted
```

## License and thanks

The conversion carries the license of the module, MIT. The library is the work of Olivier Poitrey and the contributors: [github.com/rs/cors](https://github.com/rs/cors). Thank you.
