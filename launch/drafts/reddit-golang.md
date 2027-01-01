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

[go2cs](https://go2cs.net) ([source](https://github.com/ritchiecarroll/go2cs)) takes Go source code and converts it to C# that still reads like the Go it came from and behaves the same.

If you only develop in Go and never have a need for .NET, go2cs provides you nothing that Go doesn't already do better. This tool is for the place where Go and .NET meet.

You can try it out in the go2cs playground: https://play.go2cs.net

I started this nights-and-weekends project in 2018 with the belief that Go's simplicity could be brought to .NET. The converter took two tries. I wasn't as familiar with Go when I started this project, so my first converter attempt was in C# using ANTLR grammar. This got surprisingly far, but grammar only knows what Go looks like, and a faithful conversion needs to know what the code means. So in January of 2025 I started over and started writing the converter in Go using `go/ast` and `go/types`. Turns out nobody understands Go quite like Go does. Writing the converter in Go made all the difference, but the scale of this effort can't be overstated. Hundreds of Go standard library packages had to be converted, along with their tests. Today [all 239 packages that can be tested this way](https://go2cs.net/ValidatedTestPackages.html) match `go test` in C#: about 80,000 test results, compared one by one on Windows, Linux and macOS, with the few hundred exceptions listed by name and reason. On top of that, more than 1,800 small Go programs check the language itself, construct by construct. In June 2026 I started using [Claude to assist on the project](https://go2cs.net/AIAssistance.html), which changed the pace of development -- but, even with Claude, this was no weekend project. It took directing multiple agents running 24x7 another half year before things took shape and really started working well.

C# has to emulate much of Go's runtime and core library, so you should expect converted code to [usually run slower than Go](https://go2cs.net/Performance.html). Matching Go's startup speed and memory utilization is not the current goal of go2cs. Behavioral parity with keeping code readable for a Go developer comes first -- you can let me know if the readability part succeeded. Wondering how Go constructs map to C#? See [conversion strategies](https://go2cs.net/ConversionStrategies.html).

Today, the whole Go standard library is converted, runs Go’s own tests in C#, and is [on NuGet](https://www.nuget.org/packages?q=go2cs%20ritchiecarroll), along with [a growing set of Go modules](https://nugetgo.net) like cobra, zap and testify.

Some bigger things converted so far, without any manual modification to the generated C#:

* [Microsoft's TypeScript compiler](https://github.com/ritchiecarroll/typescript-go-cs), from its native Go port, tested against its own outputs
* [Kubernetes' client-go](https://github.com/ritchiecarroll/client-go-cs), from the Go code itself, not generated from OpenAPI
* SQLite, twice: [the pure-Go one](https://github.com/ritchiecarroll/sqlite-cs) and [the cgo driver](https://github.com/ritchiecarroll/go-sqlite3-cs)

[Hugo, Caddy and etcd](https://go2cs.net/news/release-1-26-12-1.html#converting-and-testing-modules) run too.

A few things that might surprise a Go developer:

* Go's own parser and type checker run as C#. Give them a broken program and you get Go's error message, down to the column.
* Deadlock a program and C# tells you so: `fatal error: all goroutines are asleep - deadlock!`
* Maps and plain recursive calls often run faster than in Go. "Busy Map" and "Recursive Fibonacci" in the playground show it.
* One of those two SQLites went from C to Go to C#, and needs no C compiler.

[Not everything converts yet](https://go2cs.net/Limitations.html), so if you try it on something of yours, I’d love to [hear about anything that breaks](https://github.com/ritchiecarroll/go2cs/issues):

    dotnet tool install -g go2cs

### Notes on your draft (COORD, January 1)

**Your two `EDIT:` marks** are filled with proposals. The facts are checked; please put them in your own voice.

1. **The scale.** 239 packages and about 80,000 results are on [the validated packages page](https://go2cs.net/ValidatedTestPackages.html)
   (80,174 on Windows, 80,322 on Linux, 76,544 on macOS; 364 to 373 exceptions). "Thousands of behavioral tests" is not quite right: there are
   1,875 folders of them today, so the text says "more than 1,800".
2. **The surprises.** I ran the first two on the live playground today, and Go and C# printed the same message. For the third, both examples
   are in the playground's list. More to choose from, all measured:
   - `golang.org/x/crypto`: 1,031 of its 1,032 tests match. `protobuf`: 5,382 of 5,386. `klauspost/compress`: 501,461 results, none wrong.
   - Hugo wrote each file of a small test site byte for byte as the Go version does.
   - The twelve examples of Go's own playground run unchanged.

**Small things I corrected:** "like the Go it came from"; "and really started"; "can't be overstated" ("can't be underestimated" says the
opposite); "In June 2026" in place of "June of this year", since the post goes out in January; and the code block, because old Reddit shows the
three backticks as text.

**For you to decide:**

1. **"To assist on the project."** The history is public, and nine in ten commits name Claude. A reader who looks there first will say that
   "assist" hides it. Half a sentence takes the sting out, such as "and under my direction it has written most of the new code since". Your own
   page says the same.
2. **`client-go`** has run only against its fake client so far. Somebody will ask, so "(so far against its fake client)" is safer.
3. **The install line** needs the .NET 10 SDK, which a Go developer may not have. One clause would do. They do not need it for the playground.
4. **Your ending** asks for what breaks, which is good. The older draft's question, "which corner of the language would you bet it gets wrong?",
   may bring more answers. Both fit.
5. **Left out against the older draft:** the `WaitGroup` example, and that a goroutine is a thread by default. The second is the first thing a
   Go developer will ask in the comments, so have the link to [Limitations](https://go2cs.net/Limitations.html) at hand.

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
