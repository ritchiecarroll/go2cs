![go2cs](images/go2cs-small.png)

# go2cs — Go to C# Converter

**go2cs converts Go source code into C# that reads like the Go it came from and behaves the same.** It is for a .NET program that
needs a Go library, or a whole Go program, inside its own process. Goroutines, channels, `select`, `defer`, slices, maps and
interfaces keep Go's behavior. The converted Go standard library passes [Go's own tests](ValidatedTestPackages.md), package by
package, on Windows, Linux and macOS.
<!-- Parity, read at the roster for 1.26.11.1 (2026-11-15, seat 1 of the user-facing docs audit): every row carries a Windows
     reading; every row but the two Windows-only ones (internal/syscall/windows and its registry child) carries a linux-arm64
     reading and a darwin reading, each chip shown where Intel and Apple silicon differ. -->

**The price:** converted code is usually [slower than Go](FAQ.md#is-converted-code-slower-than-go), starts more slowly and uses more
memory. By default each goroutine is an operating-system thread, which is fine for thousands of them. For a hundred thousand that
wait, there are [async twins](AsyncTwins.md): an experimental option that runs goroutines on a small pool of threads, as Go does.
Functions written in assembly and parts of cgo do not convert, and some modules do not build yet: see
[Limitations](Limitations.md) and [Known issues](KnownIssues.md).

[![golib NuGet package](https://img.shields.io/nuget/dt/go.lib?label=go.lib%20NuGet%20package)](https://www.nuget.org/packages/go.lib) [![go2cs dotnet tool](https://img.shields.io/nuget/dt/go2cs?label=go2cs%20dotnet%20tool)](https://www.nuget.org/packages/go2cs)

## What runs with it

Each of these is Go code, converted with no change to the C#, and compared with Go:

* **Whole programs:** [hugo, the Caddy web server and etcd](news/release-1-26-12-1.md#converting-and-testing-modules).
  (etcd: with [a smaller database limit](KnownIssues.md#mapping-over-2-gb).)
* **Microsoft's TypeScript compiler:** [it type-checks TypeScript's own test files](https://github.com/ritchiecarroll/typescript-go-cs).
* **SQLite, twice:** [from C to Go to C#](https://github.com/ritchiecarroll/sqlite-cs), and
  [the C library through a Go driver](https://github.com/ritchiecarroll/go-sqlite3-cs).
* **Kubernetes' client library:** [called from handwritten C#](https://github.com/ritchiecarroll/client-go-cs).
* **Go modules as NuGet packages:** [cobra, zap, uuid and more](https://nugetgo.net), ready to use.

## Try it in ten minutes

<a id="requirements"></a><a id="installing-the-converter"></a>You need the [.NET 10 SDK](https://dotnet.microsoft.com/download) and
no Go: the converter downloads the Go it works with. Install it ([help](DotnetTool.md) if your
shell does not find it afterwards, or on a minimal Linux):

```shell
dotnet tool install -g go2cs
```

Make a folder with two files. `go.mod`:

```
module example.com/words

go 1.26
```

`main.go`:

```go
package main

import (
	"fmt"
	"strings"
	"sync"
)

func main() {
	words := []string{"goroutines", "channels", "defer"}
	stars := make([]string, len(words))

	var wg sync.WaitGroup
	for i, word := range words {
		wg.Go(func() { stars[i] = strings.Repeat("*", len(word)) })
	}
	wg.Wait()

	for i, word := range words {
		fmt.Printf("%-10s has %2d letters: %s\n", word, len(word), stars[i])
	}
}
```

In that folder, convert it, and run the C#:

```shell
go2cs -recurse=nuget . csharp
cd csharp/src/example.com/words
dotnet run
```

It counts the letters of each word, one goroutine for each, and prints the same as with Go:

```
goroutines has 10 letters: **********
channels   has  8 letters: ********
defer      has  5 letters: *****
```
<!-- 2026-12-27 (C5): run as written on linux-x64 from an empty home, with no Go installed and the public 1.26.12.1: 30 seconds, of which
     the first conversion with its download of Go took 7 and the first build with its restore 20.
     2026-12-28 (COORD, the owner's wish): the output line says what it counts; run with Go 1.26.12 and with the public 1.26.12.2 on
     win-x64, the same three lines. -->

<a id="converting-a-real-world-module"></a>**Your own program next:** [Converting a real-world Go module](ConvertingAModule.md), with its
dependencies.

## How the C# looks

This is `main.cs`, as go2cs wrote it from the file above:

<!-- source (not checked): the program above converted by go2cs 1.26.12.2, csharp/src/example.com/words/main.cs, the whole file (COORD, 2026-12-28) -->
```csharp
namespace go.example.com;

using fmt = fmt_package;
using strings = strings_package;
using sync = sync_package;

partial class main_package {

internal static void main() {
    var words = slice<@string>(["goroutines", "channels", "defer"]);
    var stars = new slice<@string>(len(words));

    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    foreach (var (i, word) in range(words)) {
        var starsʗ1 = stars;
        Ꮡwg.Go([GoFunc("main.func1")] () => {
            starsʗ1[i] = strings.Repeat("*", len(word));
        });
    }
    Ꮡwg.Wait();

    foreach (var (i, word) in range(words)) {
        fmt.Printf("%-10s has %2d letters: %s\n"u8, word, len(word), stars[i]);
    }
}

} // end main_package
```

Why `heap` and `Ꮡwg`? [What the C# shows that Go does for you](Features.md#what-the-c-shows-that-go-does-for-you).

More of it: [files of the Go standard library beside their Go](Features.md#real-standard-library-conversions-side-by-side).

## 📰 NEWS

<!-- The date and the anchor are those of the NEWS.md entry. This block quotes no roster figure (check-roster-format 2e). -->
**December 28, 2026, NuGet 1.26.12.2:** a small release that repairs three faults of 1.26.12.1, and more programs that ran and gave
another answer than Go. [What is new, and how to upgrade](NEWS.md#december-28-2026--a-small-release-repairs-three-faults-of-126121-and-more-wrong-results-that-gave-no-error).

**➡ All announcements can be found in the [go2cs News Archive](NEWS.md).**

## Where to go from here

* See Go and its C# side by side, live, and change the Go: the [Tour of go2cs](https://github.com/ritchiecarroll/go2cs/blob/master/src/tour/README.md)
* <a id="usage"></a>Every option of the converter: [Command line](CommandLine.md)
* Call converted Go from C#: [Consuming converted Go](ConsumingGoFromCSharp.md)
* How Go maps to C#: [Conversion Strategies](ConversionStrategies.md), and [which Go features are supported](GoFeatureSupport.md)
* Make it faster, or smaller: [Tuning](Tuning.md)
* Packages: [the standard library](https://www.nuget.org/packages?q=go2cs%20ritchiecarroll) and [Go modules](https://nugetgo.net), with [their tests](ValidatedModules.md), and [how the most used modules do](PopularModules.md)
* <a id="status"></a>Where the project stands: the [Roadmap](Roadmap.md)
* <a id="try-it-yourself--validate-a-converted-test-suite"></a>Check it yourself: [run Go's own tests in C#](BuildingGo2cs.md#validate-a-converted-test-suite)
* Work on go2cs: [Building it from source](BuildingGo2cs.md)

## Frequently asked questions

* **Why convert Go to C#?** [To use Go code inside .NET](FAQ.md#why-convert-go-to-c).
* **Is it slower than Go?** [Usually, and sometimes not](FAQ.md#is-converted-code-slower-than-go).
* **Does it behave like Go?** [Measured against Go's own tests](FAQ.md#does-converted-code-really-behave-like-go).
* **Did AI write this?** [Not the foundation, but AI closed the gap](FAQ.md#did-ai-write-this).
* **What does not convert?** [Parts of cgo, assembly, newer Go](FAQ.md#what-does-not-convert).
* **What does the C# look like?** [Like the Go](FAQ.md#what-does-the-generated-c-look-like). [See examples](Features.md#real-standard-library-conversions-side-by-side).
* **How do I call it from C#?** [Like any other library](FAQ.md#how-do-i-call-a-converted-go-package-from-c).
* **Why not a native library?** [You can; here is the trade](FAQ.md#why-not-call-go-through-a-native-library-instead).
* **Third-party dependencies?** [Yes, not all convert cleanly yet](FAQ.md#can-it-convert-a-module-with-third-party-dependencies).
* **Does it work with Native AOT?** [Yes, at a cost in time and size](FAQ.md#does-it-work-with-native-aot).
* **What license covers the output?** [Not the converter's](FAQ.md#what-license-covers-the-code-go2cs-generates).

[More questions](FAQ.md): versions, platforms, dependencies, C# to Go.

## Contributing

The most useful help is running go2cs on your own Go code.

* **Something does not build, or differs from Go?** [Open an issue](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program.
* **A question, or an idea?** [Start a discussion](https://github.com/ritchiecarroll/go2cs/discussions).
* **Working on go2cs itself?** [Here is how](BuildingGo2cs.md#contributing).

## License

**The C# that go2cs writes is not under the converter's license.** Your rights in it are those of the Go code it came from and of the
libraries it uses. The converter is **AGPL-3.0-only** with an
[exception for its output](https://github.com/ritchiecarroll/go2cs/blob/master/src/go2cs/LICENSE-EXCEPTION), and running it brings no
obligation. The runtime library and the source generators are **MIT**, the converted standard library **BSD-3-Clause**.
[LICENSING.md](https://github.com/ritchiecarroll/go2cs/blob/master/LICENSING.md) is the full text, and says how to get a commercial
license.
