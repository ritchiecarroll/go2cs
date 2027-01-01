# Draft: r/dotnet

> For the owner's pass. Warmer and freer than the one for r/golang: these are the people who can use it today, so it invites them to play.
> C5 runs each command here with the published 1.26.12.3 the day before.

## Title

Preferred:

    All of Go's libraries, from C#: I built a converter that turns Go into .NET code you can read

Others:

    go2cs: bring Go code to .NET. Kubernetes' client, SQLite and the TypeScript compiler already run
    Ever wanted a Go library in your .NET app? Now you can convert it

## Text

Ever needed a library in .NET and found that the good one is written in Go?

The usual ways out are a second process, a native wrapper, or a rewrite that you keep in sync forever. I wanted a fourth: **convert it.** go2cs
turns Go source into C# that reads like the Go it came from and behaves the same. Goroutines, channels, `select` and `defer` included. No
native code, no second process: you reference it, step through it in the debugger, and fix a bug in it on a Tuesday afternoon.

**See it right now, in your browser:** https://play.go2cs.net. Pick an example or type your own Go, read the C# beside it, and run both.

This is C# that I wrote by hand, calling Kubernetes' own Go client:

```csharp
var client = fake.NewClientset();
var pods = client.CoreV1().Pods("default");

(var list, err) = pods.List(ctx, new metav1.ListOptions(LabelSelector: "app=shop"));
```

**What already runs, with no change to the generated C#:**

- Go's whole standard library, [on NuGet](https://www.nuget.org/packages?q=go2cs%20ritchiecarroll), checked with Go's own tests on Windows, Linux and macOS
- [Kubernetes' client-go](https://github.com/ritchiecarroll/client-go-cs) (so far against its fake client)
- [Microsoft's TypeScript compiler](https://github.com/ritchiecarroll/typescript-go-cs), the new one in Go, now in C#. Yes, really.
- SQLite, twice: [without any C](https://github.com/ritchiecarroll/sqlite-cs), and [over the C library](https://github.com/ritchiecarroll/go-sqlite3-cs)
- Hugo, the Caddy web server, and etcd
- [A growing set of Go modules as NuGet packages](https://nugetgo.net): cobra, zap, testify and more

## Play with it

**Two minutes: call Go from C#.** In a new console project:

```
dotnet add package go.strings
dotnet add package go.fmt
```

```csharp
using fmt = go.fmt_package;
using strings = go.strings_package;

@string shout = strings.ToUpper("hello, gopher");
fmt.Println(shout, len(shout));     // HELLO, GOPHER 13
```

**Ten minutes: convert a Go program.** You need the .NET 10 SDK, and no Go. In the folder of any Go module:

```
dotnet tool install -g go2cs
go2cs -recurse=nuget . csharp
```

Its last line tells you how to start your program. Then open the C# beside the Go. That's the fun part.

**A rainy afternoon:** the [Tour of go2cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/tour/README.md) puts the Tour of Go on one side of the
window and the C# on the other, live.

## What to expect

It is usually slower than Go, often two to three times, although maps and plain calls are faster. It starts slowly, about half a second, and
published programs are large. By default each goroutine is a thread, so thousands are fine and a hundred thousand are not. Assembly and parts of
cgo do not convert, and some modules do not build yet. It is all [written down](https://go2cs.net/Limitations.html). And for SQLite,
Kubernetes or TypeScript in production, use the official packages; mine are there to show what is possible.

I started this in 2018 as a nights-and-weekends project and wrote it by hand for seven years. Since June I have had help from Claude, which has
written most of the new code under my direction, and it went from an experiment to a tool. [How that went, and why you don't have to take it on
trust](https://go2cs.net/AIAssistance.html).

**So: which Go library have you always wanted in .NET?** Throw it at go2cs and tell me what happens. If it breaks, even better: I read
every issue, and most of them get fixed fast.

https://github.com/ritchiecarroll/go2cs · https://go2cs.net

## To look at together

1. **"All of Go's libraries" in the title** promises much. True for the standard library; not every module converts. The other two titles are
   safer.
2. **"Most of them get fixed fast"** is true of our own finds. With strangers' issues we have to keep it up, and the lanes will.
3. **`uuid` is left out on purpose:** .NET has `Guid`, and that would be the first comment.
4. **Headings** inside a Reddit post can look heavy. "Play with it" and "What to expect" may become bold lines.
5. **`fzf` and `gron`** are likely first tries. Read Known issues for both on the day.
6. **The playground** runs 1.26.12.3 since January 1. On the day of the first post you double its daily limit with one command. The recorded
   examples always run.
