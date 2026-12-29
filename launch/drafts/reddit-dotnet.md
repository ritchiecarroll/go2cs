# Draft: r/dotnet

> For the owner's review and voice. Read the subreddit's rules on that day: whether a project of one's own may be posted, on which day, and
> with which flair. Post it as text, not as a bare link. Nothing here is true "by itself": C5 runs the commands and opens the links with
> the published 1.26.12.3 the day before.

## Title

Preferred:

    I convert Go programs to C#. Kubernetes' Go client, Microsoft's Go-based TypeScript compiler and SQLite now run as managed .NET

Shorter:

    go2cs: use Go libraries from .NET by converting them to C#

## Text

There is a lot of good Go code that I wanted to use from .NET. The usual ways are a second process, or a native library with P/Invoke. I
tried a third one: convert the Go source to C#. The result is ordinary managed code. You reference it, read it and step through it.

I started go2cs in 2018 as a nights-and-weekends project, and wrote it by hand for seven years. This year I let Claude write most of the
new code, under my direction. So please don't trust me or the AI: what counts is that Go's own tests are converted too, run in .NET, and
compared with Go, test by test. The whole Go standard library is checked that way.

This is C# I wrote by hand, calling Kubernetes' Go client, converted:

```csharp
var client = fake.NewClientset();
var pods = client.CoreV1().Pods("default");

(var list, err) = pods.List(ctx, new metav1.ListOptions(LabelSelector: "app=shop"));
```

A Go function with several results returns a tuple, and a Go error is a value. Goroutines, channels, `select` and `defer` keep working.

**What runs today, each compared with Go:**

- [Kubernetes' client-go](https://github.com/ritchiecarroll/client-go-cs) (tried with its fake client, not with a real cluster yet)
- [Microsoft's TypeScript compiler](https://github.com/ritchiecarroll/typescript-go-cs), from its native Go port
- SQLite, twice: [without any C](https://github.com/ritchiecarroll/sqlite-cs), and [over the C library](https://github.com/ritchiecarroll/go-sqlite3-cs)
- the Caddy web server, Hugo and etcd
- [a set of Go modules as NuGet packages](https://nugetgo.net), such as cobra, zap and testify

These are proofs of what converts. For Kubernetes, SQLite or TypeScript in production, use the official packages.

**What it costs:**

- It is usually slower than Go, often two to three times, and it needs more memory.
- It starts slowly: about half a second for a small program. Published programs are large.
- By default, each goroutine is a thread. Thousands are fine, a hundred thousand are not.
- The C# has the shape of Go, with a few unusual names such as `ж<T>` for a pointer.
- Not every module converts. Assembly and parts of cgo do not.

To try it on a Go program of yours, you need the .NET 10 SDK, and no Go:

```
dotnet tool install -g go2cs
go2cs -recurse=nuget . csharp
```

[A ten-minute start](https://go2cs.net) · [the source](https://github.com/ritchiecarroll/go2cs) · [the limits](https://go2cs.net/Limitations.html)

Which Go library would you like to have in .NET? And if you try one: what breaks?

## Notes, not part of the post

- **Why Kubernetes and not `uuid`:** .NET has `Guid`, and the first comment would say so. client-go is a library whose Go version is the
  original.
- **`fzf` and `gron`** are likely first tries. Look at Known issues for both on the day.
- **Where each statement comes from:** the [first page](https://go2cs.net), the four repositories' READMEs, the
  [performance page](https://go2cs.net/Performance.html), [Did AI write this?](https://go2cs.net/AIAssistance.html). The sentence on AI is
  shortened from the owner's own page. The four repositories name go2cs 1.26.12.1 as the version they were read with.
- **First comment to add oneself,** if the thread is slow: the example of
  [What the C# shows that Go does for you](https://go2cs.net/Features.html#what-the-c-shows-that-go-does-for-you).
