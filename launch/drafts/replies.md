# Draft: the reply bank

> For the owner's review and voice. Brought up to date on December 29, 2026, for Reddit after go.* 1.26.12.3. One short answer for each
> objection that can be expected. Each grants what is true, says one thing, and links the page with the detail. The five hardest are in
> [`questions.md`](questions.md). **Acknowledge and link; never argue.**
>
> **These are facts to answer from, not texts to paste.** Say them in your own words: r/golang is said to ban comments that an AI wrote, and
> readers everywhere notice. Never put the same text twice in one thread. An entry marked **Owner only** is the owner's alone.
>
> The day before a post, every link and every figure is checked against the live site.

## Why not just use Go?

*Matches:* why would anyone, just use Go, what is the point, rewrite it in C#.

If you can, do. Go is the better home for Go code, and go2cs gives a Go developer nothing Go does not
already do better. It is for the place where the two meet: a .NET application that needs a library that
exists only in Go, without a sidecar process or a native dependency. If that is not you, it is fair to
shrug. https://go2cs.net/FAQ.html#why-convert-go-to-c

## Why not cgo, or a native library?

*Matches:* cgo, c-shared, P/Invoke, native library, FFI, sidecar, gRPC.

You can, and if you need Go's own speed that is the better choice. The cost is a native binary for every
platform, a C toolchain, two runtimes and two garbage collectors in one process, and marshalling at the
boundary. Converted code is plain managed code: one runtime, `dotnet build`, and you can step into it in
the debugger. It is slower. That is the trade.
https://go2cs.net/FAQ.html#why-not-call-go-through-a-native-library-instead

## Why not compile Go to WebAssembly and host that?

*Matches:* wasm, WebAssembly, wazero, wasmtime.

That works, and it keeps Go's own runtime. What you get is a sandboxed module you call across a boundary.
What go2cs gives is C# types and methods you call directly and can debug. Different tools for different
jobs.

## Isn't it slow?

*Matches:* performance, slow, benchmark, overhead, memory, startup.

Slower than Go, yes: usually a small multiple, worse for string-heavy code, about even or better for
maps. It also starts slower and uses more memory, because every converted package it references comes
along. I publish the numbers, including the bad rows, and say which machine produced them:
https://go2cs.net/Performance.html
*(If asked about a specific row: grant it, and say whether it is on the Roadmap's performance list.
Quote no number that is not on the page on the day.)*

## Does it work with Native AOT? Is AOT faster?

*Matches:* Native AOT, AOT, trimming, ILC, single binary, startup time.

It works, and I would rather be precise about what it costs. A Native AOT publish starts several times
faster than the JIT, but it still runs every converted package's initialization, so it does not start as
fast as Go. Once running it is often slower than the JIT on tight loops, because the JIT's dynamic
optimizations are not there. The publish itself is slow and the executable is large, because the
converted packages it references are compiled in full. Printing and reflection behave as they do under
the JIT; that took real work, and the size went up for it on purpose. On Apple silicon the publish is not
measured yet.
https://go2cs.net/KnownIssues.html#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large

## How do you know it behaves like Go? How are the tests validated?

*Matches:* tests, validated, correctness, how do you know, proof, test suite, disclosed.

Each standard-library package's own `_test.go` suite is converted to C#, built against the converted
library, run, and compared with `go test -json` from the same Go release, test by test. A package counts
only when every test either matches Go's verdict or is disclosed by name, with its exact failure and the
reason (an allocation count Go's escape analysis beats, a test that reads Go's
runtime internals). The counts are per platform, and one command reproduces any row on your own machine.
https://go2cs.net/ValidatedTestPackages.html
What it does not prove is written down too:
https://go2cs.net/Limitations.html#what-validated-means-and-what-it-doesnt

## Which Go version? Why not Go 1.27?

*Matches:* Go 1.26, Go 1.27, out of date, behind, version, cadence, keep up.

It converts with Go 1.26.12. Go 1.27 is the next large step. The plan is to follow every Go release, one at a time, with every package
tested again at each move, and to take Go's patch releases as they come, the security ones first.
https://go2cs.net/Roadmap.html#go-releases

## Will it keep up? Isn't this a huge maintenance burden?

*Matches:* maintenance, burden, abandoned, bus factor, sustainable, how do you keep up.

It is real work, and I do not pretend otherwise. Each Go release is a planned migration with the same
steps every time: convert at the new release, review the hand-written parts against what changed
upstream, then re-run every package's tests until each one matches Go again. That process is written
down and repeatable, which is what makes it possible for one person. The converted code itself is
ordinary C# that you own, so a conversion you have keeps working whatever happens to the project.

## One maintainer. What happens if you stop?

*Matches:* one person, single maintainer, solo, what if you stop.

A fair worry. Everything is open, the converted code is ordinary C# that you own, and the validation is
reproducible without me. Replies are best-effort because it is one person.

## "It's AGPL? I can't use that." / "What license is the output?"

*Matches:* AGPL, GPL, license, copyleft, can I use it at work, output license.

The AGPL covers the converter only, and it has a written exception for its output: code go2cs generates
stays under the license of the Go it came from. The runtime library and the source generators are MIT,
and the converted standard library is BSD like Go's. Running the converter in your build creates no
obligation. https://github.com/ritchiecarroll/go2cs/blob/master/LICENSING.md

## "Wasn't this MIT before?" / "Why the CLA?" / "Is there a commercial license?"

*Matches:* relicense, used to be MIT, license change, CLA, contributor agreement, commercial license.

**Owner only.** Answer only if asked, in one or two sentences, and do not expand on it. The facts:

- Releases before September 2026 were MIT, and stay MIT for anyone who has them.
- Since then the converter alone is AGPL-3.0-only with the output exception; the runtime, the generators
  and everything they emit are MIT, and the converted standard library is BSD.
- A commercial license for the converter is available from the copyright holder, and the relicensing
  grant in CONTRIBUTING.md (converter contributions only) is what keeps that possible. Contributions to
  the MIT and BSD parts need only a sign-off.

Link LICENSING.md and CONTRIBUTING.md section 2; do not argue the choice.

## "The generated code is ugly." / "What is `ж`?"

*Matches:* ugly, unreadable, glyphs, ж, ᴷ, Unicode identifiers, weird names, naming conventions.

It is shaped like the Go on purpose, so a Go reader can follow it, and a few Go ideas with no C# spelling
got their own letters: `ж<T>` is a pointer, and `xᴷ` is the buffer that lets a slice grow the way Go's
does. I know they are strange at first sight. With Go 1.26 the rest reads closer to Go than before:
string literals where you wrote them, Go's comments and blank lines, shifts and casts as Go spells them.
The table is here: https://go2cs.net/ConversionStrategies.html#reading-converted-code-names-and-glyphs

## "Was this written by AI?"

*Matches:* AI, LLM, Claude, Copilot, vibe coded, generated by AI, co-authored.

**Owner only.** The owner's own answer is a page now: https://go2cs.net/AIAssistance.html. Its short form: seven years by hand, then agents
wrote most of the new code under my direction, and none of it is taken on trust. What decides is Go's own tests, run in C# and compared
with Go, one by one. Anyone can repeat it.

## "Goroutines as threads? That defeats the point of Go."

*Matches:* goroutines, threads, scheduler, M:N, million goroutines, async, runtime async, .NET 11.

For a server with a hundred thousand goroutines, yes: by default each one is an operating-system thread, and a few thousand is where it stops
being practical. For a library that uses a handful, it behaves the same. There is an experimental option, async twins, that runs goroutines
that wait on a small pool of threads, as Go does. You turn it on yourself, and it has limits of its own.
https://go2cs.net/AsyncTwins.html

## "Is it production-ready?"

*Matches:* production, stable, ready, enterprise, would you use it.

I would not make that claim for you. What I can say is what is measured: which packages pass Go's own
tests, on which platforms, and what is disclosed as different. Read the limits, and try it on your code
before you decide. https://go2cs.net/Limitations.html

## "Does it handle generics / reflection / unsafe / my favorite feature?"

*Matches:* generics, reflection, reflect, unsafe, iterators, range over func, embedding, select.

Generics, closures, embedding, iterators, `defer`/`panic`/`recover`, channels, `select` and `reflect`:
yes. `unsafe` mostly, with limits. cgo: partly, see the
next answer. The list of what does not make the trip is short and specific:
https://go2cs.net/Limitations.html#what-wont-make-the-trip

## "Does it do cgo?"

*Matches:* cgo, import "C", C library, C.CString, C.free, shared library, P/Invoke from Go.

In part, with the option `-cgo`. Calls of C functions convert, those of a shared library and those of the package's own C files, and so do the
helpers such as `C.CString`, and C that calls back into Go through a function pointer. mattn's go-sqlite3 converts this way. What it cannot
do is refused by name, not left to fail later.
https://go2cs.net/Limitations.html#cgo

## "Does TypeScript really convert?" / "Byte-identical? Prove it."

*Matches:* TypeScript, typescript-go, tsgo, byte-identical, compiler, tsc.

Yes, and the repository says exactly what was measured. TypeScript's own Go compiler (typescript-go) converts to
C#: it parses all 17,422 files of its parser tests, and its type-check and emit output matches the native Go build byte for
byte on all 7,404 of its single-file compiler tests. It was measured on Linux, and the repository says how. What it does not claim:
that every TypeScript feature or option was exercised beyond those test files, or that it is as fast as the native
build. https://github.com/ritchiecarroll/typescript-go-cs

## "SQLite already exists for .NET."

*Matches:* sqlite, sqlite-cs, modernc, Microsoft.Data.Sqlite, why another.

It does, and you should use Microsoft.Data.Sqlite. These two are proofs, not products. One is SQLite's C code translated to Go and then to C#,
which is about the hardest use of `unsafe` there is. The other calls the C library through a Go driver. Both are run against their own tests.
https://github.com/ritchiecarroll/sqlite-cs · https://github.com/ritchiecarroll/go-sqlite3-cs

## "Does it work on macOS?" / "On Windows on Arm?"

*Matches:* macOS, Mac, Apple silicon, M1, M2, Darwin, ARM64, Snapdragon.

macOS yes, Intel and Apple silicon: Go's own tests of the standard library run there too, and the table has a count for each system.
https://go2cs.net/ValidatedTestPackages.html
*(Windows on Arm: say "tested" only if the release notes of 1.26.12.3 say so on the day.)*

## "How do I install it?"

*Matches:* install, download, go install, dotnet tool, brew, winget.

`dotnet tool install -g go2cs`. You need the .NET 10 SDK; you do not need Go: on its first conversion the tool
downloads the Go release go2cs converts with and checks it against hashes built into go2cs. Building from source
with `go install` also works. https://go2cs.net/#installing-the-converter

## "I hit a bug."

*Matches:* bug, crash, error, doesn't compile, failed, exception.

Thank you. Could you open an issue with the output of `go2cs -version`, your OS, the error, and the
smallest Go that shows it? The form asks for exactly that: https://github.com/ritchiecarroll/go2cs/issues/new/choose
*(Then: the issues agent labels it; reply in the thread with the issue link.)*

## "Can it go the other way, C# to Go?"

*Matches:* C# to Go, reverse, other direction.

No. C# would need so many restrictions that it would not be practical.
https://go2cs.net/FAQ.html#can-it-convert-c-to-go

## Always the owner's, never drafted as a reply

The watchers flag these for the owner and draft nothing beyond a one-line summary:

- a security report, or anything that reads like one (point the person to the private reporting route:
  https://github.com/ritchiecarroll/go2cs/security/policy, and say no more in public);
- legal claims, trademark or license accusations, takedown language;
- anything about the owner personally, or his work outside the project;
- hostility, harassment, or a pile-on;
- a question the reply bank does not cover and the docs do not answer plainly.
