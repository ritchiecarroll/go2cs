# gorilla-websocket-cs

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-60_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/gorilla-websocket-cs/blob/nuget-1.5.3/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.5.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/gorilla-websocket-cs/tree/nuget-1.5.3)
[![Go module](https://img.shields.io/badge/Go_module-@v1.5.3-00ADD8?logo=go)](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.1)

[github.com/gorilla/websocket](https://github.com/gorilla/websocket), a WebSocket client and server for Go, converted
to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as
[nugetgo.github.com.gorilla.websocket](https://www.nuget.org/packages/nugetgo.github.com.gorilla.websocket).

This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by The Gorilla
WebSocket Authors or the Go project. Go programs should use the original.

It is for Go code that was converted to C# and uses this module. New C# code has `System.Net.WebSockets`.

## Install

```
dotnet add package nugetgo.github.com.gorilla.websocket
```

The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.github.com.gorilla;
using static go.builtin;
using http = go.net.http_package;
using websocket = go.github.com.gorilla.websocket_package;

// The server: it sends back every message it gets.
var upgrader = new websocket.Upgrader();
http.HandleFunc("/echo", (w, r) =>
{
    var (conn, err) = upgrader.Upgrade(w, r, default!);
    if (err != null) return;
    while (true)
    {
        var (kind, message, failure) = conn.ReadMessage();
        if (failure != null) break;
        conn.WriteMessage(kind, message);
    }
    conn.Value.Close();
});
_ = Task.Run(() => http.ListenAndServe("127.0.0.1:8080", default!));
await Task.Delay(500);

// The client.
var (client, _, dialError) = websocket.DefaultDialer.Dial("ws://127.0.0.1:8080/echo", default!);
if (dialError != null) throw new Exception(dialError.Error());

client.WriteMessage(websocket.TextMessage, (slice<byte>)(@string)"hello");
var (_, answer, _) = client.ReadMessage();
Console.WriteLine((@string)answer);
client.Value.Close();
```

It prints (run on Linux on 2026-12-27, with the source in this repository):

```text
hello
```

## What was tested

Go's own tests of the module, converted to C# and compared test by test with `go test` on linux/amd64 on 2026-12-26,
with go2cs 1.26.12.1: **60 matched, 0 disclosed**. A disclosed test is one that differs from Go for a known reason,
which its proof page gives.

2 of the 60 matched tests fail in Go in the same way, with Go 1.26 on the host that ran them, so they show nothing:
both dial through a proxy.

[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go's
runnable examples are not run. The tests have not been compared on Windows or macOS.

## Versions

| | |
|:--|:--|
| Go module | `github.com/gorilla/websocket` v1.5.3 |
| Checksum | `h1:saDtZ6Pbx/0u+bgYQ3q96pZgCzfhKXGPqt7kZ72aNNg=` |
| NuGet package | 1.5.3, from the tag [nuget-1.5.3](https://github.com/ritchiecarroll/gorilla-websocket-cs/tree/nuget-1.5.3) |
| go2cs | 1.26.12.1 |
| Go standard library | Go 1.26.12 |

A rebuild of the same Go version adds a fourth, revision part: `1.5.3.N`, where N counts up from 1. The package holds
one assembly. Its builds are equal on every platform, so it carries one set.

## Differences and limits

- The example programs of the module are in this repository and not in the NuGet package.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods
  of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go
  string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The
  speed of this package has not been measured.
- It is compiled against the `go.*` packages of go2cs 1.26.12.1. A later release can need a rebuild of this package.
- The Go standard library in it is that of Go 1.26.12, without the security fixes that Go released later. Review it
  before any use in production.

[Consuming converted Go from C#](https://go2cs.net/ConsumingGoFromCSharp.html) shows how each part of Go looks in C#,
and [Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

You need Go 1.26 and the .NET 10 SDK.

```
dotnet tool install -g go2cs --version 1.26.12.1
git clone --branch v1.5.3 https://github.com/gorilla/websocket
cd websocket
go2cs -recurse=nuget . ../websocket-converted
```

The C# project is then under `src/github.com/gorilla/websocket` in the output folder, and `dotnet build` builds it. It
can differ from this repository in small things, such as the first lines of each file, which name the version of the
module.

## What is here

| Path | What it is |
|:--|:--|
| `websocket/` | C# generated by go2cs from the Go source, with one project for each Go package. Do not edit it: change the Go module and convert again. |
| `websocket/Directory.Build.targets` | written by the nugetgo pack: the assembly's copyright names the upstream holder |
| `websocket/nuget/README.md` | the package's README on nuget.org: the nugetgo pack rewrites its generated block, and the rest is written by hand |
| `Directory.Build.props`, `Directory.Build.targets` | the build settings go2cs generated; `GoStdLibVersion` is set here |
| `LICENSE` | the upstream license, verbatim (BSD 2-Clause) |
| `VALIDATION.md`, `index.md` | the validation summary the NuGet package ships, and its proof page(s), byte for byte as packed |

The module sits one directory below the root build files on purpose: `websocket/Directory.Build.targets` imports the
nearest `Directory.Build.targets` above its own directory, which is the root one.

### Build this source

```
cd websocket
dotnet build github.com.gorilla.websocket.csproj -c Release -p:GoStdLibVersion=1.26.12.1
```

The restore takes the `go.*` packages from nuget.org. `-p:GoStdLibVersion=1.26.12.1` pins the go2cs standard-library
release the package was built against; without it the build takes the newest `1.26.*`.

### How it was made

Converted with `go2cs -recurse=nuget -platforms linux/amd64` at go2cs commit `6c5c6260a9`: the go.* 1.26.12.1
release record with commits to documents and to the pack's tools on top, whose runtime and source generators it
carries unchanged. Built and packed with the .NET SDK 10.0.405. The module's Go tests were converted and compared at
the same commit: `github.com/gorilla/websocket` 60 matched, 0 disclosed. 2 of the matched tests fail in Go as well,
so they show nothing. The package ships that report as `VALIDATION.md`.

## License and thanks

The conversion is a derivative of the upstream source and carries its license. [LICENSE](LICENSE) is the upstream
license, verbatim (BSD 2-Clause).

The library is the work of The Gorilla WebSocket Authors:
[github.com/gorilla/websocket](https://github.com/gorilla/websocket). Thank you.

## For the module's maintainers

This conversion is published by the go2cs project, not by the maintainers of `github.com/gorilla/websocket`. If you
maintain github.com/gorilla/websocket and would like to own it, open an issue here and we will gladly transfer this
repository, and the NuGet package ID with it, to you.
