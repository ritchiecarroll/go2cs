# Draft: r/golang

> For the owner's pass. The owner read the rules on December 29 and decided: a post of its own, led by the eight years, with the help from AI
> said plainly further in. Many sentences are the owner's already, from [Background](https://go2cs.net/Background.html) and
> [Did AI write this?](https://go2cs.net/AIAssistance.html). **The final text should be his own wording throughout:** the rule is said to
> cover the post itself, and there the case is clear, not gray.

## Title

Preferred:

    go2cs: my 8-year side project converts Go to C#, and Go's own test suites are the judge

User Thought:

    After 8 years of work, converting Go code to C# is now possible

Others:

    After 8 years of nights and weekends: Go converted to C#, checked by Go's own tests
    What it takes to run Go's own test suites on .NET

## Text

### User Draft

[go2cs](https://go2cs.net) takes Go source code and converts it to C# that still reads like the Go it came from and behaves the same.

If you only develop in Go and never have a need for .NET, go2cs provides you nothing that Go doesn't already do better. This tool is for the place where Go and .NET meet.

You can try it out in the go2cs playground: https://play.go2cs.net

I started this nights-and-weekends project in 2018 with the belief that Go's simplicity could be brought to .NET. The converter took two tries. I wasn't as familiar with Go when I started this project, so my first converter attempt was in C# using ANTLR grammar. This got surprisingly far, but grammar only knows what Go looks like, and a faithful conversion needs to know what the code means. So in January of 2025 I started over and started writing the converter in Go using `go/ast` and `go/types`. Turns out nobody understands Go quite like Go does. Writing the converter in Go made all the difference, but the scale of this effort can't be overstated. Hundreds of Go standard library packages had to be converted, along with their tests.

Today, all [239 standard library packages that can be tested](https://go2cs.net/ValidatedTestPackages.html) match `go test` in C#: about 80,000 test results, compared one by one on Windows, Linux and macOS minus a few hundred exceptions that are listed by name and reason. There are also more than 1,800 small Go programs, behavioral tests, that check the language itself, construct by construct. In June 2026 I started using [Claude to assist on the project](https://go2cs.net/AIAssistance.html), which changed the pace of development -- but, even with Claude now writing most of the code, this was no weekend project. It took directing multiple agents running 24x7 another half year before things took shape and really started working well.

C# has to emulate much of Go's runtime and core library, so you should expect converted code to [usually run slower than Go](https://go2cs.net/Performance.html). Matching Go's startup speed and memory utilization is not the current goal of go2cs. Behavioral parity while keeping code readable for a Go developer comes first -- you can let me know if the readability part succeeded. Wondering how Go constructs map to C#? See [conversion strategies](https://go2cs.net/ConversionStrategies.html).

The entire Go standard library is [on NuGet](https://www.nuget.org/packages?q=go2cs%20ritchiecarroll), along with [a growing set of Go modules](https://nugetgo.net) like cobra, zap and testify.

Some bigger Go projects converted so far, without any manual modification to the generated C#:

* [Microsoft's TypeScript compiler](https://github.com/ritchiecarroll/typescript-go-cs), from its native Go port, tested against its own outputs
* [Kubernetes' client-go](https://github.com/ritchiecarroll/client-go-cs), from the Go code itself, not generated from OpenAPI
* SQLite, twice: [the pure-Go one](https://github.com/ritchiecarroll/sqlite-cs) and [the cgo driver](https://github.com/ritchiecarroll/go-sqlite3-cs)

Hugo, Caddy and etcd run too.

A few things that might surprise a Go developer:

* Go's own parser and type checker run as C#. Give them a broken program and you get Go's error message, down to the column.
* Deadlock a program on its channels and C# tells you so: `fatal error: all goroutines are asleep - deadlock!`
* Maps and plain recursive calls often run faster than in Go. "Busy Map" and "Recursive Fibonacci" in the go2cs playground show it.
* One of those two SQLites went from C to Go to C#, and needs no C compiler.
* Much of cgo comes along too: calls into C libraries, C code in the package's own files, structs, and callbacks from C into Go. That's how the go-sqlite3 driver above runs SQLite's own C code. Not there yet are unions, C++ files, and callbacks on a thread that C started.

[Not everything converts yet](https://go2cs.net/Limitations.html), so if you try it on something of yours, I’d love to [hear about anything that breaks](https://github.com/ritchiecarroll/go2cs/issues):

    dotnet tool install -g go2cs

Thanks!
Ritchie

---

### Notes on your draft, pass 2 (COORD, January 1)

**Your `EDIT:` mark** has a proposal, in short words; the whole list is under [cgo](https://go2cs.net/Limitations.html#cgo). If somebody asks:
it needs the `-cgo` switch and a C compiler at conversion. 110 of go-sqlite3's 110 tests match.

**One correction of a line that came from me:** "Deadlock a program" is too wide. A deadlock on channels, a `select` or a `WaitGroup` is
reported as in Go. One on a `sync.Mutex` hangs in C#, and the playground stops it after ten seconds (tried on January 1). Somebody would try just
that, so the line says "on its channels" now.

**Worth doing before the post:**

1. **`client-go`** has run only against its fake client. Three words keep you safe: "(so far with its fake client)".
2. **The install line** needs the .NET 10 SDK. Most Go developers do not have it. "With the .NET 10 SDK installed:" before it is enough.
3. **A comma:** "on Windows, Linux and macOS, minus a few hundred exceptions".
4. **"Thanks!" and "Ritchie"** land on one line on Reddit, unless an empty line stands between them.

**The title:** yours says what it does, but not why it can be trusted. This keeps your opening and adds that:

    After 8 years of nights and weekends, my project converts Go to C# you can read, checked by Go's own tests

**Questions to have an answer for:** "A goroutine is a thread?" Yes, by default; an experimental option runs waiting ones on a few threads
([Async twins](https://go2cs.net/AsyncTwins.html)). "Why would I want this?" Your second paragraph answers it. "Is it AI slop?" Any package in
the table can be checked with one command.

### Original
I started this in May 2018, on nights and weekends: a converter that turns Go source into C# that still reads like the Go it came from, and
behaves the same. I work in C#, and Go kept showing up. The easiest way for me to learn something new is to wire it into code I already have.

The quickest way to see it, with nothing to install: https://play.go2cs.net. Write some Go, read the C# it becomes, and run both side by side.

It took two tries. The first converter read Go through an ANTLR grammar. It got surprisingly far, but a grammar only knows what Go code looks
like, and a faithful conversion needs to know what it means. So in January 2025 I did what every developer dreads and started over, in Go this
time, on `go/ast` and `go/types`. Turns out nobody understands Go quite like Go does.

I'm not here to talk anyone out of Go. This is for the .NET application that needs a library that exists only in Go.

**The part I'd like your eyes on is how it is checked.** Compiling proves little. So for each package of the standard library, its own
`_test.go` files are converted too, run on .NET, and compared with `go test`, test by test. Where the two differ, the test is listed by name
with the reason: https://go2cs.net/ValidatedTestPackages.html

**It also taught me what Go quietly does for us.** You write:

```go
var wg sync.WaitGroup
// …
wg.Wait()
```

and the C# has to say it out loud: `wg` moves to the heap, and `Wait` is called on its address.

```csharp
ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
// …
Ꮡwg.Wait();
```

Then there is `defer`, which takes its arguments at once but can still change a named result. There are slices that share an array until
an `append` says otherwise, and interfaces that a type satisfies without ever saying so.

**On AI, since you will see it in the commits:** for the first seven years I wrote every line by hand. Since June I have worked with Claude,
and under my direction it has written most of the new code. That is what brought this from an experiment to a tool in half a year. I decide
what it should be, how the C# should read, and when something is done. Whether it is right, Go's tests decide, whoever wrote it. The whole
story, with the existential crisis: https://go2cs.net/AIAssistance.html

**Where it is today:** Hugo, Caddy and etcd run as C#. So do Microsoft's TypeScript compiler, which is written in Go, Kubernetes' client-go
(so far against its fake client), and SQLite.

**Where it isn't:** it is usually slower than Go, starts slowly and wants more memory. A goroutine is an OS thread by default; an
experimental option runs waiting ones on a small pool. Assembly does not convert, and cgo only in part. And it has been wrong without
saying so: the last releases fixed such cases, and I'm sure there are more. https://go2cs.net/Limitations.html

So here is my question to people who know Go better than I do: **which corner of the language would you bet it gets wrong?** I'd love to try it.

https://github.com/ritchiecarroll/go2cs

## To look at together

1. **"Most of the new code"** in the paragraph on AI. It is the strongest sentence against us, and the most important one to keep. The history
   is public: about 900 commits in the seven years by hand, more than 21,000 since June, and nine in ten of those name Claude. If we say it, it is
   honest; if a reader finds it, it is the only thing the thread talks about.
2. **Its place.** After the two tries, the tests and the example, so that the work is seen first. Not lower: a reader who meets it at the very
   end feels led there.
3. **"With the existential crisis"** is a small joke on your own page. Keep it only if you like it.
4. **"I'd love to try it"** is a promise. Somebody will name a corner; the lanes can answer such a program within the hour.
5. **The playground link** is the third thing a reader meets. The page takes one file and the standard library only. It runs
   1.26.12.3 since January 1. On the day of the post you double its daily limit with one command. The recorded examples always run.
6. **What is left out on purpose:** stars, counts of commits, NuGet, the license, and any word like "revolutionary".

## If it is removed, or goes badly

- Removed: no second post. A short, friendly message to the moderators, asking whether the weekly thread is the right place.
- "AI slop": one answer, no more. "Fair to be sceptical. Pick any package in the table and run its tests yourself; one command does it."
- "Why would anyone want this?": "If you can use Go, do. This is for the place where the two meet."
