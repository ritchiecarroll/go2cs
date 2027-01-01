# nugetgo.github.com.gorilla.websocket

[//]: # (nugetgo:generated:begin)

> unofficial go2cs C# conversion of [github.com/gorilla/websocket](https://github.com/gorilla/websocket/tree/v1.5.3) v1.5.3, built on the Go 1.26.12 standard library; not affiliated with or endorsed by The Gorilla WebSocket Authors or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

[![converted by go2cs](https://cdn.jsdelivr.net/gh/ritchiecarroll/go2cs@master/docs/images/go2cs-badge.svg)](https://go2cs.net) [![Tests](https://img.shields.io/badge/Tests-60_matched_%2F_0_disclosed-brightgreen?logo=go)](https://github.com/ritchiecarroll/gorilla-websocket-cs/blob/nuget-1.5.3.1/VALIDATION.md) [![C# Source](https://img.shields.io/badge/C%23_Source-@1.5.3.1-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/gorilla-websocket-cs/tree/nuget-1.5.3.1)\
[![Go module](https://img.shields.io/badge/Go_module-@v1.5.3-00ADD8?logo=go)](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.3) [![go2cs](https://img.shields.io/badge/go2cs-@1.26.12.3-512BD4?logo=dotnet)](https://github.com/ritchiecarroll/go2cs/tree/nuget-1.26.12.3)

Converted from [github.com/gorilla/websocket](https://github.com/gorilla/websocket/tree/v1.5.3) source to C# in [ritchiecarroll/gorilla-websocket-cs](https://github.com/ritchiecarroll/gorilla-websocket-cs/tree/nuget-1.5.3.1); licensed under BSD-2-Clause — see [LICENSE](https://github.com/ritchiecarroll/gorilla-websocket-cs/blob/nuget-1.5.3.1/LICENSE).

This package is compiled against the go2cs standard-library packages at release 1.26.12.3: use it with that release of them. A later release that changes a package's public shape needs this package's rebuild for that release.

Artwork licensed under Creative Commons Attribution 3.0; see [artwork attribution](https://github.com/ritchiecarroll/go2cs/blob/master/docs/images/README).

[//]: # (nugetgo:generated:end)

## About gorilla/websocket

[gorilla/websocket](https://github.com/gorilla/websocket) is a WebSocket client and server on Go's net/http, for converted Go code that uses it. New C# code has System.Net.WebSockets.

2 of the 60 matched tests fail in Go in the same way, with Go 1.26 on the host that ran them, so they show nothing: both dial through a proxy.

## Install

```
dotnet add package nugetgo.github.com.gorilla.websocket
```

The package needs .NET 10. It brings the parts of the Go standard library it uses.

## Example

A C# program that calls the package:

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

It prints:

```text
hello
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.

## If something does not work

Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.

## What was tested

Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives.

2 of the 60 matched tests fail in Go in the same way, with Go 1.26 on the host that ran them, so they show nothing: both dial through a proxy.

## Differences and limits

- The example programs of the module are in this repository and not in the NuGet package.
- The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `ж<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.
- It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.

[Limitations](https://go2cs.net/Limitations.html) has the differences in general.

## Convert it yourself

With the .NET 10 SDK and git (the tool brings the Go it works with):

```
dotnet tool install -g go2cs
git clone --branch v1.5.3 https://github.com/gorilla/websocket
cd websocket
go2cs -recurse=nuget . ../websocket-converted
```

## License and thanks

The conversion carries the license of the module, BSD-2-Clause. The library is the work of The Gorilla WebSocket Authors: [github.com/gorilla/websocket](https://github.com/gorilla/websocket). Thank you.
