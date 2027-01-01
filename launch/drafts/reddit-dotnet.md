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

### Draft after your r/golang post (COORD, January 1, for your pass)

Title:

    After 8 years of nights and weekends: use Go libraries from C#, as C# you can read and debug

Ever needed a library in .NET and found that the good one is written in Go?

[go2cs](https://go2cs.net) takes Go source code and converts it to C# that still reads like the Go it came from and behaves the same. No second process and no native wrapper: you reference it like any other project, step through it in the debugger, and fix a bug in it on a Tuesday afternoon.

You can try it out in your browser, with nothing to install: https://play.go2cs.net. Pick an example or write some Go, read the C# it becomes, and run both side by side.

I've been programming in C# for many years, and Go kept showing up. So in 2018 I started this nights-and-weekends project with the belief that Go's simplicity could be brought to .NET. The converter took two tries. The first one was in C# and used an ANTLR grammar. This got surprisingly far, but a grammar only knows what Go looks like, and a faithful conversion needs to know what the code means. So in January of 2025 I started over, this time in Go, using the same packages Go's own tools use. Yes, the tool that turns Go into C# is written in Go.

Today the entire Go standard library is [on NuGet](https://www.nuget.org/packages?q=go2cs%20ritchiecarroll) as C#, and all [239 packages that can be tested](https://go2cs.net/ValidatedTestPackages.html) match Go's own tests: about 80,000 test results, compared one by one on Windows, Linux and macOS, minus a few hundred exceptions that are listed by name and reason. In June 2026 I started using [Claude to assist on the project](https://go2cs.net/AIAssistance.html), which changed the pace of development -- but, even with Claude now writing most of the code, this was no weekend project. It took directing multiple agents running 24x7 another half year before things took shape and really started working well.

**Call Go from C#.** In a new console project (.NET 10), `dotnet add package go.strings` and `dotnet add package go.fmt`, then:

    using fmt = go.fmt_package;
    using strings = go.strings_package;

    @string shout = strings.ToUpper("hello, gopher");
    fmt.Println(shout, len(shout));     // HELLO, GOPHER 13

**Convert a Go program.** You don't even need Go installed. In the folder of any Go module:

    dotnet tool install -g go2cs
    go2cs -recurse=nuget . csharp

Its last line tells you how to start your program. Then open the C# beside the Go. That's the fun part.

Some bigger Go projects converted so far, without any manual modification to the generated C#:

* [Microsoft's TypeScript compiler](https://github.com/ritchiecarroll/typescript-go-cs), the new one written in Go, now in C#. Yes, really.
* [Kubernetes' client-go](https://github.com/ritchiecarroll/client-go-cs), from the Go code itself, not generated from OpenAPI (so far with its fake client)
* SQLite, twice: [without any C](https://github.com/ritchiecarroll/sqlite-cs) and [over the C library](https://github.com/ritchiecarroll/go-sqlite3-cs)

Hugo, Caddy and etcd run too. For production use the official packages of all of these; mine are there to show what is possible. The [Go modules on NuGet](https://nugetgo.net), like cobra, gojq and testify, are there to be used.

A few things that might surprise a .NET developer:

* Goroutines, channels, `select` and `defer` work in C#, and you can use them from your own code.
* Publish with Native AOT, and a Go program becomes a single .NET executable.
* C# isn't always the slower one: maps and plain recursive calls often run faster than in Go. "Busy Map" and "Recursive Fibonacci" in the playground show it.
* An error is a return value, as in Go, and not an exception. So check it.

What to expect: converted code [usually runs slower than Go](https://go2cs.net/Performance.html), often two to three times, and takes about half a second to start. By default each goroutine is a thread, so thousands are fine and a hundred thousand are not. Matching Go's behavior and keeping the code readable come first.

So, which Go library have you always wanted in .NET? [Not everything converts yet](https://go2cs.net/Limitations.html), but please throw it at go2cs and [tell me what happens](https://github.com/ritchiecarroll/go2cs/issues). If it breaks, even better: I read every issue.

Thanks!

Ritchie

---

### Notes on this draft (COORD, January 1)

1. It follows your r/golang post, with your sentences wherever they fit. New for this audience are the opening, the two things to try, the
   surprises and the question at the end.
2. **Checked tonight with the published 1.26.12.3:** the C# sample runs in a fresh console project and prints that line.
3. **For you to decide:** the sentence on the official packages. It avoids the first comment ("why not Microsoft.Data.Sqlite?"), but costs a line.
4. `uuid` is left out on purpose: .NET has `Guid`.
5. Left out against the older draft: the Kubernetes code sample and the Tour of go2cs. Both are good answers in the comments.

### Original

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
