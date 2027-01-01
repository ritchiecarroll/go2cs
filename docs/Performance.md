# Go vs transpiled C# — runtime performance comparison

> **Measured on:** the results below were measured on a laptop with an AMD Ryzen 5 PRO 6650U running
> Windows 11. The C# columns are Windows x64 (`win-x64`): each program is converted by go2cs from
> Go 1.26.12 and references the published `go.*` 1.26.12.1 packages from nuget.org, and it runs on
> .NET 10 (SDK 10.0.400, runtime 10.0.11). The Go column is the same programs built by Go 1.26.12 for
> `windows/amd64`. The `win-x64` Native AOT images were compiled on a second machine (SDK 10.0.400,
> ILC 10.0.11) and timed on the laptop. The tables under History were measured on the same
> `win-x64` machine, and each names its own toolchain.

<!-- Source: docs/phase4/DATA-12612-perf.md sections 1 (host, toolchain, legs) and 2 (the table). -->

A small, targeted benchmark suite answering the question people ask first: **how fast is transpiled
C# compared to the original Go?** — startup time and run time, under the normal JIT runtime, a
**ReadyToRun** publish (what `dotnet publish` of a converted program gives you), and **Native AOT**
(self-contained, the closest deployment analog to a Go binary).

Each benchmark is a tiny Go program (same shape as the
[behavioral tests](https://github.com/ritchiecarroll/go2cs/tree/master/src/tests/Behavioral)),
chosen to exercise one Go construct with a real C# cost model — slices, strings, maps, channels,
interface dispatch — plus raw compute loops where the two runtimes should be close. This is not an
exhaustive benchmark game; it gives the common expected range of differences. The short version:
transpiled C# is **usually slower than Go, but not universally** — maps run faster than Go in every
C# column, and so do recursive function calls (Fib) under the JIT and ReadyToRun, while the rest
ranges from about 2× on tight compute under the JIT to the duck-typed interface asserts and the boxed
field addresses, the honest outliers at the other end.

To choose a deployment and runtime settings for your own program, see
[Tuning converted code](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md): it explains which knobs
exist, what each trades, and why the suite's diagnostic runs with tiering off are not advice. The suite itself
is not tuned: each program is converted with go2cs's default settings and built from the project file the converter
writes, the way a user would. The [fairness notes](#methodology--fairness-notes) say exactly what that covers.

## The benchmarks

| Benchmark | What it exercises |
|---|---|
| **Startup** | Empty workload: pure process start + runtime init + one `fmt` round-trip. Wall time. |
| **Fib** | Recursive Fibonacci (`fib(34)` ×5): function-call and integer-op overhead. |
| **Sieve** | Sieve of Eratosthenes to 10M ×3: slice allocation, indexing, tight loops (`slice<T>` bounds/header emulation). |
| **MatMul** | 256×256 `float64` matrix multiply ×4: floating-point throughput, nested slice-of-slice access. |
| **String** | 10M iterations of byte-slice append → `string` conversion, indexing, concatenation (`@string` emulation). |
| **StringView** | 20M iterations of keyword checks `string(buf) == "null"/"true"/"false"` over a fixed buffer — the idiom the converter's stack-string (`sstring`) emission optimizes: a zero-copy view compared against a `u8` literal span, no per-comparison allocation. |
| **StringMatch** | 20M iterations of literal-string hot paths: switch-on-string dispatch, `strings.HasPrefix` with a literal prefix, literal returns, literal map-key counters — the shapes where a naive conversion would allocate a fresh `@string` per evaluation while Go allocates nothing (string literals live in RODATA). Instrument for the literal-comparison optimizations (span operators, `u8` casts, hoisted literals). |
| **Map** | 2M inserts + 2M comma-ok lookups + 1M deletes on `map[int]int` (`map<K,V>` emulation). |
| **Sort** | `sort.Ints` on 2M deterministic pseudo-random ints (`sort.Interface` dispatch through the runtime's reflection-bound `Interface<T>`). |
| **Channel** | 1M ints producer→consumer through a buffered channel with one goroutine (`channel<T>` + goroutine scheduling emulation). |
| **IfaceCall** | 50M iterations of pure interface method dispatch — interface values of statically-known types built once, called in a megamorphic hot loop; no asserts, no switches. The row that answers "what does calling an interface method cost?" |
| **Iface** | 20M iterations of the **common** interface cases: method dispatch, concrete comma-ok assertions, and a type switch over a closed set — all resolved by the compile-time (nominal) machinery: generated adapters and cast-shaped asserts. What ordinary Go interface code costs. |
| **IfaceShell** | 5M iterations × 2 duck-typed interface asserts + forwarded calls — one on a value-typed dynamic value (the reflective **object shell**), one on a pointer-sourced one (the delegate-bound **generic shell**). The one path with no compile-time answer, and the only shared mechanism whose Native AOT behavior is otherwise unexercised. |
| **IfaceShellChurn** | 1M iterations of the same duck-typed asserts as IfaceShell, but every assert sees a NEW dynamic value (a fresh struct, a fresh pointer, and `errors.Is` over a fresh `*fs.PathError`). IfaceShell is the case a shell cache wins on; this is the case it can only lose on, so the pair bounds what a cache costs. `run-shell-churn-bound.ps1` holds that cost to 1.15x time and 1.25x peak working set against the same row built with the cache compiled out. |
| **RefLower** | A pointer-heavy hot loop: pointer parameters passed on to pointer parameters, address-taken locals and field addresses — the shapes the converter's ref-lowering turns from heap boxes into native C# `ref`s. |
| **FieldView** | Field addresses that stay boxed: methods on `*element` taking `*element` operands and returning the receiver (crypto/internal/fiat's P-256 shape), every operand an `&p.f` and its own call site, over a pointer and over `&pts[i]`. Measures the field-view cache (golib `ж.Views.cs`) matching each site to its field's one view, on a pointer's box and on fresh element boxes. |
| **FuncConv** | A func value converted to a defined func type once per tree node, the way a binder walks a syntax tree with its stored visitor (`n.forEachChild(Visitor(b.bindFunc))`): 400 walks of an 87,381-node tree. Go's conversion is free; the converted C# makes a delegate of the defined type at every conversion (a copy of the function's delegate, `new Visitor(fnᴛ1)`), so this row prices that construction, under Native AOT above all. |
| **DeferPanic** | 5M calls with a deferred func literal that writes the named result, 5M with a deferred method value, and 200,000 panics that a deferred function recovers: what a converted `defer` costs per call. |
| **TlsHandshake** | 64 full TLS 1.3 handshakes over loopback, one fresh connection each, after one warm-up handshake; the certificate is parsed before the clock starts. Isolates the handshake latency that `net/http`'s h2 write-deadline tests bound only indirectly. |

Every benchmark prints a deterministic **checksum** (verified byte-identical across Go, C# JIT, and
C# AOT before anything is measured) plus its own workload time measured in-program via
`time.Now().UnixNano()` — so the headline numbers exclude process startup, which is reported
separately by the Startup row.

## Methodology / fairness notes

- **Nothing is tuned for these benchmarks.** Each program is converted with the converter's default settings and
  built from the project file the converter writes, with no setting added for any one benchmark. The Go column is a
  plain `go build`. The JIT column is a plain `Release` build of the converted project. The ReadyToRun column is the
  converted project's own publish, `dotnet publish -c Release -r win-x64`, whose self-contained, partial-trim,
  ReadyToRun shape the converter's project file sets. The Native AOT column adds only the standard Native AOT publish
  properties to that publish: `-p:PublishAot=true` with the same runtime identifier, on the project's own
  self-contained, partial-trim shape. No compiler, garbage-collector or tiering setting is added, and the runner sets
  no runtime environment variable for a timed run. None of the opt-in settings in
  [Tuning converted code](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md) is applied:
  `-hoist-literals` ([string literals](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#string-literals)),
  `GoReadyToRunUserCode` ([deployments](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#choosing-a-deployment)),
  or the tiered-compilation, dynamic PGO and quick-JIT-for-loops settings
  ([runtime settings](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#net-runtime-settings)). The
  diagnostic runs with tiering off never appear in the table. The shared build file adds two of golib's imports.
  `go.lib.twins.targets` is inert unless a twin switch (`GoTwins` or one of its siblings) is set, and the headline
  guard refuses every twin switch, so it changes no headline build. `go.lib.aot.targets` gives the Native AOT publish
  the defaults every converted program's publish gets, method body folding off and no native debug symbols, and the
  runner reads each publish's compiler response file back and refuses a program compiled without them.
- **The table is what a user gets.** Each program references the published `go.*` packages from nuget.org, as
  published, and is converted with that release's defaults: the program's own string literals stay plain, and calls
  are counted from the start (a call-counting delay of 0). The tables under History were converted with the defaults
  of their own releases, and each says how those differ.
- **Four variants of the identical program:** the Go binary (`go build`, default optimized), the
  transpiled C# built `Release` framework-dependent (JIT column), the same C# published by the converted
  project's own `dotnet publish` (ReadyToRun column), and the same C# published with `PublishAot=true`
  self-contained, partial trim (Native AOT column).
- **Median of 5 runs** (configurable; 11 for Startup, Sort, Channel, IfaceCall, Iface and RefLower, and for
  FieldView under Native AOT) after 1 discarded warmup, single-shot process executions — the
  way a Go CLI actually runs. The JIT and ReadyToRun columns deliberately include in-process tiered-JIT warmup inside
  the workload; long-running server workloads would look better for them than these numbers do.
- **Peak memory** is the process peak working set, polled while it runs. Both wall time and in-program
  workload time are captured; tables report workload time (Startup row: wall). The current table's peak
  memory comes from 5 further runs of the same binaries.
- Benchmarks avoid nondeterminism (no `math/rand`; inline xorshift/LCG generators), so outputs are
  byte-comparable, and print timing on a filtered `elapsed_ns:` line.
- **Published tables come from a single designated host per era** — the Environment line names the
  part — so the History section's cross-toolchain comparisons (e.g., .NET 9 → 10) are always
  same-machine. Ratios from different hardware are not comparable and are never mixed.
- **The AOT column's numbers are runtime numbers; producing them is expensive, and we say so.**
  Each Native AOT publish compiles the entire converted-stdlib closure whole-program. The
  full disclosure, the reasoning, and the compile-farm mitigation live in the suite README's
  ["What the AOT column costs to produce"](https://github.com/ritchiecarroll/go2cs/blob/master/src/tests/Performance/README.md#what-the-aot-column-costs-to-produce--the-honesty-footnote)
  section.

## Running it

```powershell
cd src/tests/Performance
./run-performance.ps1                    # full run: transpile, build (incl. AOT), verify, measure
./run-performance.ps1 --no-aot           # skip AOT publishes, faster while iterating
./run-performance.ps1 --filter Map       # one benchmark
./run-performance.ps1 --runs 10 --update-readme   # refresh the results block below
```

Requirements: the Go release go2cs converts (Go 1.26.12, the `<GoStdLibVersion>` in `src/version.props`), a .NET SDK matching the corpus target
framework (`net10.0`, named by `src/Directory.Build.props`), and — for the AOT column — a native
linker and toolchain, which differs by host:

| Host | Native AOT prerequisite |
|:--|:--|
| **Windows** | MSVC C++ build tools — Visual Studio 2022's "Desktop development with C++" workload, which supplies the `link.exe` ILC needs. The runner prepends the VS Installer directory to `PATH` so the SDK's `vswhere` probe finds it. |
| **Linux** | `clang` and `zlib1g-dev` (Debian/Ubuntu: `sudo apt install clang zlib1g-dev`; Fedora: `clang zlib-devel`). ILC shells out to `clang` for the native link step. |
| **macOS** | The Xcode command line tools (`xcode-select --install`), which supply `clang` and `ld`. |

Deliberately **not** scripted: `run-performance.ps1` does not install any of these. A benchmark
harness that silently mutates the machine's toolchain is not a harness anyone should trust with a
performance claim. `--no-aot` drops the whole column and needs none of them.
<!-- Rationale: [PLAN-linux-operation.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/PLAN-linux-operation.md)
     (an internal record; its visible link was removed 2026-10-26 under owner ruling OQ-1 on visitor pages). -->

The environment line of the results block reads the CPU name from the registry on Windows and from
`/proc/cpuinfo` on Linux, so a published table always names the part that produced it.

The runner (`PerformanceRunner`), a dependency-free console app structured like the behavioral suite's
`BehavioralRunner`, runs **Transpile → Build → Verify → Measure**. Verify requires all three binaries
to produce identical (timing-filtered) stdout before anything is timed, so the table can never
silently report a benchmark that computes something different in C#.

## Results

The table below has all 19 programs of the suite, measured against the published `go.*` 1.26.12.1 packages. The same
programs measured in the same session against `go.*` 1.26.11.1 are
[under History](#go-126111-measured-in-the-same-session), and [what changed since 1.26.11.1](#what-changed-since-126111)
compares the two.

<!-- PERF-RESULTS:BEGIN -->

**Environment:** AMD Ryzen 5 PRO 6650U with Radeon Graphics · Microsoft Windows 10.0.26300 · go1.26.12 · .NET SDK 10.0.400, runtime 10.0.11 · `go.*` 1.26.12.1 · 2026-12-26

**Columns**, one RID and shape each:

- **Go:** `windows/amd64`, default `GOAMD64`, built by Go 1.26.12.
- **C# (JIT):** `win-x64`, framework-dependent `Release` build with its apphost, on .NET runtime 10.0.11.
- **C# (ReadyToRun):** `win-x64`, the converted project's own `dotnet publish -c Release -r win-x64`: self-contained,
  partial trim, with golib and the `go.*` packages compiled ReadyToRun and the program's own code left IL-only, so the
  JIT compiles it as it runs.
- **C# (Native AOT):** `win-x64`, the same publish with `-p:PublishAot=true`: self-contained, partial trim, the
  default instruction set. Compiled on a second machine (.NET SDK 10.0.400, ILC 10.0.11) and timed on the laptop once
  its SHA-256 matched.

Median of 5 runs (11 for Startup, Sort, Channel, IfaceCall, Iface and RefLower, and for FieldView under Native AOT),
1 discarded warmup. Workload time is measured in-program and excludes process startup; the Startup row is pure
process wall time. Ratios are relative to Go: the JIT and ReadyToRun ratios to the Go column, timed in the same
window, and the Native AOT ratio to the same Go binaries timed again in the Native AOT window.

**Execution time** (milliseconds -- lower is better):

| Benchmark | Go | C# (JIT) | C# (ReadyToRun) | C# (Native AOT) |
|---|---:|---:|---:|---:|
| Startup | 25.0 | 588.1 (23.51×) | 437.9 (17.51×) | 203.8 (8.48×) |
| Fib | 114.4 | 96.6 (0.84×) | 100.8 (0.88×) | 179.4 (1.55×) |
| Sieve | 61.3 | 138.3 (2.25×) | 129.3 (2.11×) | 130.0 (2.53×) |
| MatMul | 115.5 | 216.3 (1.87×) | 219.9 (1.90×) | 211.8 (1.77×) |
| String | 103.5 | 271.3 (2.62×) | 269.5 (2.60×) | 1,055.6 (10.23×) |
| StringView | 9.4 | 22.3 (2.36×) | 22.3 (2.36×) | 19.4 (1.96×) |
| StringMatch | 168.2 | 660.5 (3.93×) | 764.7 (4.55×) | 1,296.9 (7.60×) |
| Map | 646.1 | 243.9 (0.38×) | 240.1 (0.37×) | 282.3 (0.43×) |
| Sort | 135.0 | 254.8 (1.89×) | 254.5 (1.89×) | 279.1 (2.06×) |
| Channel | 40.1 | 89.4 (2.23×) | 107.9 (2.69×) | 115.4 (2.73×) |
| IfaceCall | 184.2 | 383.0 (2.08×) | 395.5 (2.15×) | 347.7 (1.92×) |
| Iface | 83.6 | 387.4 (4.63×) | 383.6 (4.59×) | 422.8 (4.99×) |
| IfaceShell | 22.7 | 549.7 (24.20×) | 544.7 (23.98×) | 734.3 (33.08×) |
| IfaceShellChurn | 36.9 | 875.2 (23.74×) | 940.2 (25.51×) | 1,248.3 (34.82×) |
| DeferPanic | 69.0 | 780.3 (11.32×) | 791.4 (11.48×) | 575.5 (8.22×) |
| FieldView | 40.6 | 1,074.4 (26.46×) | 1,039.8 (25.60×) | 1,114.9 (26.33×) |
| FuncConv | 81.1 | 563.9 (6.95×) | 566.4 (6.98×) | 939.1 (11.40×) |
| RefLower | 240.5 | 499.9 (2.08×) | 526.4 (2.19×) | 635.5 (2.62×) |
| TlsHandshake | 189.4 | 1,636.0 (8.64×) | 1,673.1 (8.84×) | 2,309.0 (12.34×) |

**Peak memory** (working set, MB -- lower is better). Median of 5 further runs of the same binaries:

| Benchmark | Go | C# (JIT) | C# (ReadyToRun) | C# (Native AOT) |
|---|---:|---:|---:|---:|
| Startup | 2.6 | 64.1 | 51.4 | 81.5 |
| Fib | 5.6 | 64.3 | 51.5 | 82.1 |
| Sieve | 35.3 | 83.8 | 71.6 | 92.3 |
| MatMul | 10.3 | 70.5 | 58.0 | 88.3 |
| String | 5.5 | 72.9 | 61.1 | 90.8 |
| StringView | 5.5 | 64.2 | 51.5 | 83.1 |
| StringMatch | 5.5 | 64.5 | 56.4 | 83.7 |
| Map | 101.6 | 181.0 | 168.8 | 193.9 |
| Sort | 21.7 | 80.1 | 71.5 | 97.8 |
| Channel | 5.6 | 69.3 | 60.6 | 87.6 |
| IfaceCall | 5.6 | 64.6 | 52.3 | 83.4 |
| Iface | 5.6 | 64.6 | 52.6 | 83.5 |
| IfaceShell | 5.6 | 76.4 | 67.0 | 92.7 |
| IfaceShellChurn | 11.6 | 77.1 | 67.3 | 95.5 |
| DeferPanic | 5.5 | 77.6 | 70.0 | 90.9 |
| FieldView | 5.5 | 73.7 | 64.3 | 91.1 |
| FuncConv | 10.2 | 83.6 | 71.0 | 224.8 |
| RefLower | 5.5 | 64.4 | 55.7 | 83.3 |
| TlsHandshake | 13.7 | 121.9 | 119.4 | 212.0 |

**Notes on this table:**

- **The package version floats.** A converted project asks for the newest matching release (`GoStdLibVersion`
  `1.26.*`), so this table's builds resolved `go.*` 1.26.12.1, the newest on the day. To reproduce it after a later
  1.26 release publishes, pin the version on every build and publish: `-p:GoStdLibVersion=1.26.12.1`.
- **The ReadyToRun column's shape.** A converted program publishes its own code IL-only and golib and the packages
  ReadyToRun.
- **Calls are counted from the start.** The converted project sets a call-counting delay of 0
  (`GoCallCountingDelayMs`), so under the JIT and ReadyToRun the runtime starts optimizing hot methods at once. That
  buys a faster steady state at the cost of a slightly longer ReadyToRun start, measured at about 30 ms on this
  machine. `<GoCallCountingDelayMs>runtime</GoCallCountingDelayMs>` restores .NET's own default
  ([Tuning converted code](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#net-runtime-settings)).
  Native AOT has no tiers, so the setting does not reach it.
- **TlsHandshake does more work than it did.** Go 1.26.12's TLS client makes a second key, a P-384 one, for the first
  message of every connection, so Go's own time in this row is 50% higher than with Go 1.26.11, and the converted
  program does the same extra work.
- **Sieve's Go time jumps** between about 51 and 70 ms from one stretch of runs to the next, for the same binary, so compare
  the times in that row rather than the ratios.

<!-- Sources, docs/phase4/DATA-12612-perf.md: the table, section 2 (ratios are the runner's own, which divide the
     unrounded medians). TlsHandshake: section 4 (go1.26.11 125.3, go1.26.12 188.4, go1.26.12 with
     GODEBUG=tlsdemote256ecc=0 125.7 ms); the second key: go1.26.12 crypto/tls/handshake_client.go, clientKeyShares
     (p384Fallback). The ReadyToRun start cost of the delay: docs/Tuning.md's source comment (seat #53, PerfStartup
     312.6 -> 342.3 ms, ReadyToRun publish, default against GoCallCountingDelayMs=runtime). -->

<!-- PERF-RESULTS:END -->

### What changed since 1.26.11.1

**Three rows are slower.** TlsHandshake takes 37% to 53% longer than at 1.26.11.1, and most of that is Go's own change. Startup
takes 13% to 29% longer. Channel takes 7% longer under the JIT and 15% under ReadyToRun. StringMatch also reads 10% slower, under
Native AOT only, but that is chance in the two builds and not the release. **Three rows are much faster in every column:** FuncConv,
FieldView and String.

Both releases were measured on the same machine with the same programs, their runs alternating: the JIT and ReadyToRun in one
session, Native AOT in another. The rows below moved by more than 5% and by more than their own spread in at least one
column; each figure is 1.26.12.1's time against 1.26.11.1's.

| Benchmark | C# (JIT) | C# (ReadyToRun) | C# (Native AOT) | |
|---|---:|---:|---:|---|
| TlsHandshake | +49% | +53% | +37% | slower; Go itself +50% |
| Startup | +14% | +13% | +29% | slower |
| StringMatch | −6% | −1% | +10% | chance in the two builds, not the release |
| Channel | +7% | +15% | 0% * | slower, but not under Native AOT |
| FuncConv | −95% | −95% | −99.8% | faster: about 20 times, 480 under Native AOT |
| FieldView | −44% | −49% | −56% | faster |
| String | −24% | −84% | −19% | faster |
| Iface | +2% | +2% | −14% | faster under Native AOT |
| IfaceShellChurn | −13% | −8% | −9% | faster |
| IfaceShell | +4% | +3% | −7% | a little slower, but faster under Native AOT |

\* Smaller than the difference between two builds. Native AOT images of one and the same source differed by up to 1.5% in
time, measured on two programs published twice for each release. Fib, MatMul, StringView and RefLower also changed by less
than that under Native AOT, so they show no change.

- **TlsHandshake:** Go 1.26.12's TLS client makes a second key for every connection, and Go's own time rose by half. With
  that change switched off (`GODEBUG=tlsdemote256ecc=0`), the converted program is still 6% slower than at 1.26.11.1 under the
  JIT and 7% slower under ReadyToRun, and that part is go2cs's own. Under Native AOT less than 1% is left, which is smaller than
  the difference between two builds.
- **Startup** is slower by about 73 ms under the JIT, 50 ms under ReadyToRun and 47 ms under Native AOT.
- **StringMatch** under Native AOT goes from 1,176 to 1,298 ms. The figure stands as measured, but it does not say that the release
  is slower: both programs run the same instructions in the loop that lost the time. A string literal is looked up in a table by its
  address each time it is used, and a literal whose place is taken needs a longer search, so where a build puts its literals moves
  this row, in either release. Other builds of the program took 1,080 to 1,220 ms with 1.26.11.1 and 1,170 to 1,340 ms with
  1.26.12.1. A program converted with [`-hoist-literals`](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#string-literals) avoids the lookup for the literals it names. Under the JIT the 6% gain
  is within the row's own spread.
- **Native AOT programs are larger:** an executable grew from 138 to 187 MB (TlsHandshake from 231 to 321 MB), and most
  programs hold about 10 MB more memory at their peak. Part of the size is
  [method-body folding](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#native-aot-method-body-folding),
  which a publish now leaves out: that made the programs measured there 11% to 15% larger, and these grew by 35%. In return,
  publishing one takes about a third of the time it did.
- **Channel** varies much from run to run, so its JIT and ReadyToRun figures come from a longer comparison of 41 runs of each
  build.
- **FuncConv** needed more than seven minutes for one run as a Native AOT program at 1.26.11.1, and needs less than a second now.
- **String** under the JIT jumps between two speeds from run to run: measured again, 3 of 11 runs took about three times
  as long as the others, and 1.26.11.1's runs were at the slow speed that time. So the 24% above is only a rough figure;
  ReadyToRun and Native AOT are steady.
- **IfaceShellChurn**, measured again with 11 runs, takes 10% less time under the JIT and 7% less under ReadyToRun.
- **IfaceShell** reads 6% and 5% slower under the JIT and ReadyToRun in the table's session. The figures above are from a second
  measurement with 11 runs of each build: small, but real.
- **IfaceCall** reads 6% slower under the JIT in this session, and no slower when measured again with 11 runs.
- The other rows moved by less than 5%, or by less than their own spread.

<!-- Sources, docs/phase4/DATA-12612-perf.md: section 2 (both legs) for the JIT and ReadyToRun, but Channel and IfaceShell are
     section 4's. Channel, 41 runs: JIT 81.6 -> 87.7, +7.5% [+3.9, +12.1]; ReadyToRun 92.6 -> 106.4, +14.8% [+6.5, +28.6].
     IfaceShell, 11 runs: +4.4% / +3.3%. Startup 515.0 -> 588.1 and 387.6 -> 437.9. TlsHandshake with the old order: 1,095.0 ->
     1,164.7 (+6.4%) and 1,097.3 -> 1,178.2 (+7.4%). Not listed: IfaceCall +6.4% under the JIT in the table's window, -3.8%
     [holds 0] when measured again with 11 runs; StringMatch -5.7% under the JIT, inside its own spread.
     Native AOT: section 6, window 3b, both releases' images in turn. TlsHandshake 1,666.1 -> 2,282.8; 11 runs again after it,
     1,684.0 -> 2,290.1 (+36.0%), and 1,696.5 with the old order (+0.7% [+0.2, +1.3]). Startup 161.4 -> 208.2. Channel -0.4%.
     Two builds of one source: Iface +1.5% and 0.0%, RefLower +0.5% and -0.2%. The current table's Native AOT column is
     window 3's, so its Startup (203.8) is not window 3b's 208.2. Publish times: aot-manifest.tsv. StringMatch's cause and its
     other builds: section 7 (J446). -->

### The first TLS handshake, and the fortieth

The TlsHandshake row starts its clock after one handshake. This table has that first one too: a server and a client in one
process, TLS 1.3 over loopback, an RSA key of 2048 bits, 40 handshakes one after the other. Times are in milliseconds, the median
of 20 runs of the program.

| Handshake | Go | Go, `purego` | C# (JIT), before | C# (JIT), now |
|---|---:|---:|---:|---:|
| first | 8.0 | 9.8 | 1,172 | 1,128 |
| second | 3.2 | 4.3 | 90 | 67 |
| fortieth | 3.3 | 4.5 | 41 | 27 |

- **Now** is a build on the way to 1.26.12.3 in which the innermost loop of RSA works on the numbers in place. **Before** is the same
  build without that change. 1.26.12.3 is the first release with it.
- **`purego`** is Go without its assembly code, which is the source go2cs converts.
- The first handshake is slow for another reason, and is [a known issue](KnownIssues.md#the-first-tls-handshake-in-a-process-is-slow).

<!-- 2026-12-28 (R, issue 168): windows/amd64, .NET 10, the four programs in turn on an otherwise idle laptop, 20 rounds.
     Lowest and highest of the 20: Go 6.3-11.4, 3.2-4.4, 2.4-4.5; purego 6.9-11.5, 3.8-6.0, 3.3-6.8; before (6d9c271e45)
     1118.5-1215.2, 79.5-100.6, 35.4-43.5; now (d493805ac2) 1058.9-1193.9, 55.2-73.3, 20.7-29.7. Median of handshakes 31 to 40
     of all runs: 3.2, 4.5, 39.3, 26.8. The program is PerfTlsHandshake with a clock around each handshake. -->

### Reading the results

- **Startup:** Go wins cold process start decisively. The JIT pays runtime load plus
  assembly-loading and Go package initialization for the full converted-stdlib closure the binary
  references. ReadyToRun precompiles golib and the packages and starts in about three quarters of
  the JIT's time. **Native AOT removes the JIT-on-the-fly cost and starts about three times faster
  than the JIT**, but still runs the same package initializers, so a gap to Go remains. For CLI-shaped
  programs AOT is the deployment story on time. Under the JIT and ReadyToRun, one setting moves the Startup row:
  the table runs with the converter's call-counting delay of 0, which suits long-running work; a short-lived tool
  starts sooner with a delay, by a quarter of its run on one CPU. See
  [start-up or steady state](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#start-up-or-steady-state-the-call-counting-delay).
- **ReadyToRun against the JIT:** past start-up, the ReadyToRun column runs within about a tenth of
  the JIT on most rows, because the program's own code is compiled by the JIT in both. StringMatch and Channel are the
  exceptions, at about 1.2 times the JIT's time.
- **Native AOT against the JIT:** past start-up, Native AOT is faster than the JIT or within a tenth of it on 8 of the 18
  rows. It is far behind on String, and takes about twice the JIT's time on StringMatch and Fib. The other seven take
  between 1.2 and 1.7 times the JIT's time.
- **Memory:** every C# column sits far above Go, because each carries the .NET runtime and the converted standard
  library. Native AOT's peak is the highest of the four on every row, by 8 to 19 MB over the JIT on most of them and
  by much more on FuncConv and TlsHandshake; ReadyToRun's is the lowest of the C# columns. That is the reverse of the Go 1.23.1 table under History, where Native AOT stayed
  below the JIT on every row.
- **Function calls / integers (Fib):** the closest compute workload: faster than Go under the JIT
  and ReadyToRun, and about 1.6× Go under Native AOT.
- **Slices & floats (Sieve, MatMul):** the gap is `slice<T>` header emulation and bounds checks the
  JIT can't always elide, compounded on nested `[][]float64` access. **Native AOT keeps pace with the
  JIT on both rows.**
- **String:** the price of materialization — every `[]byte`→`string` round-trip is an allocation +
  copy through the `@string` emulation, versus Go's `append` chain inlining to a few instructions. This
  benchmark's conversions are all **ineligible** for the stack-string optimization (its `s` is a
  concat operand and its buffer is mutated), so they stay `@string` — see StringView for the eligible case. Native AOT
  is at its weakest here against the JIT, at 3.9 times its time.
- **StringView:** the same `[]byte`→`string` cost, but for the subset the converter proves
  non-escaping and read/compare-only, where it emits a zero-copy stack string (`sstring`) instead of
  `@string` (see the [strings reference](https://github.com/ritchiecarroll/go2cs/blob/master/docs/ConversionStrategies-Reference/strings.md#a-non-escaping-stringbyte-local-emits-the-stack-string-sstring)).
  The converter hoists one `sstring` view per call rather than re-materializing it per comparison,
  since the JIT won't lift a `ref struct` view out of a loop on its own. **Runs at about 2.4× Go under the JIT and
  ReadyToRun, and 2.0× under Native AOT.**
  <!-- Design detail: [DESIGN-string-literal-allocation.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/DESIGN-string-literal-allocation.md)
       (an internal record; visible link removed 2026-10-26, OQ-1). -->
- **StringMatch:** literal-heavy hot paths — switch-on-string dispatch, `strings.HasPrefix` against
  a literal prefix, literal returns, literal map-key counters. The instrument for the same
  literal-comparison optimizations StringView exercises (span operators, `u8` casts, hoisted
  literals). A program that spends its time this way can convert with `-hoist-literals`
  ([string literals](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#string-literals)).
  <!-- Design detail: [DESIGN-string-literal-allocation.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/DESIGN-string-literal-allocation.md)
       (an internal record; visible link removed 2026-10-26, OQ-1). -->
- **Map:** transpiled C# is *faster than Go* in every C# column — `map<K,V>` rides .NET's
  heavily-optimized `Dictionary`, and the JIT and ReadyToRun builds win by the widest margin on this
  insert/lookup/delete churn.
- **Sort:** the runtime's `sort.Interface` shim (`Interface<T>`) binds `Len`/`Less`/`Swap` via
  reflection-created delegates — cached, but a delegate hop per comparison.
- **Channel:** `channel<T>` + goroutine emulation over managed threading vs Go's runtime scheduler —
  real unbuffered rendezvous, single-fire select, operand-once hoisting. About 2× to 3× Go on
  this producer→consumer churn: the rendezvous rides managed synchronization primitives where Go's
  scheduler hands off directly. Notably machine-sensitive — measure on your own hardware before drawing conclusions.
  Every column runs each goroutine on its own OS thread, go2cs's default; the opt-in M:N scheduler
  ([Async twins](https://github.com/ritchiecarroll/go2cs/blob/master/docs/AsyncTwins.md)) is not measured here.
  <!-- Pre-2026-10-26 wording: "a cost the cooperative-scheduler arc
       ([DESIGN-cooperative-scheduler.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/DESIGN-cooperative-scheduler.md))
       owns" (an internal record; visible link removed under OQ-1). -->
- **IfaceCall:** pure interface method dispatch — no asserts, no shell construction, just calling
  through an interface value built once, in a megamorphic hot loop. The floor for what *calling*
  through an interface costs, distinct from *obtaining* one (the two rows below).
- **Iface — the everyday interface story:** dispatch through statically-known interface values, a
  comma-ok assertion, and a type switch over a closed set, all resolved by generated adapters and
  ordinary casts — the compile-time (nominal) machinery, with no runtime shell construction.
  <!-- Mechanism notes: [DESIGN-iface-shell-caching.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/DESIGN-iface-shell-caching.md)
       (an internal record; visible link removed 2026-10-26, OQ-1). -->
- **IfaceShell — the one operation C# has no native answer for:** satisfying an interface
  **structurally at run time**. Go resolves this with a cached itab lookup — two machine words, a
  nanosecond hash probe. C# has no two-word interface value, so go2cs constructs a wrapper ("shell")
  that forwards to the concrete value on every assertion; the ratio is the price of that
  construction plus, on the value-typed tier, a reflective forwarded call. An assertion the
  converter can resolve at compile time (the Iface row above) skips this path via a generated
  adapter instead. Native AOT is slower than the JIT here, by about a third: its generic shell tier can degrade to
  the reflective object shell, and AOT's reflective invokers can't emit IL stubs.
  <!-- Optimization directions: [DESIGN-iface-shell-caching.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/DESIGN-iface-shell-caching.md)
       (an internal record; visible link removed 2026-10-26, OQ-1). -->
- **RefLower:** the ж-bound hot path — pointer parameters feeding pointer parameters, address-taken
  locals, field addresses — after the converter's ref-lowering replaced its heap boxes with native `ref`. Native AOT
  takes about 1.3 times the JIT's time here.
  <!-- Pre-2026-10-26 wording: "after the ref-lowering arc ... before that arc ... a priced open question for the
       arc's next phase ([DESIGN-zh-box-reduction.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/DESIGN-zh-box-reduction.md))"
       (an internal record; visible link removed under OQ-1). -->
- **IfaceShellChurn:** the same duck-typed asserts as IfaceShell, but every assert sees a new
  dynamic value, so no shell is reused. It runs at about 24× Go under the JIT, 26× under ReadyToRun and
  34.8× under Native AOT.
- **DeferPanic:** a converted `defer` makes a delegate and runs the function's body inside a `try` block, and a recovered
  panic is a .NET exception. The row runs at about 11× Go under the JIT and ReadyToRun, and 8.2× under Native AOT.
- **FieldView:** field addresses that stay boxed, each `&p.f` operand matched to its field's one
  view. With IfaceShell and IfaceShellChurn, one of the three highest ratios in the table: about 26× Go under the JIT and
  ReadyToRun, and 26.3× under Native AOT.
- **FuncConv:** a function value converted to a defined func type once per tree node. Go does it for free; the converted C#
  makes a delegate each time. About 7× Go under the JIT and ReadyToRun, and 11.4× under Native AOT.
- **TlsHandshake:** 64 full TLS 1.3 handshakes over loopback, at about 9× Go under the JIT and
  ReadyToRun. Native AOT takes about 1.4 times the JIT's time here.

<!-- The ratios in Reading the results are read from the table above (docs/phase4/DATA-12612-perf.md section 2): Startup
     ReadyToRun/JIT 437.9/588.1 = 0.74; ReadyToRun within a tenth of the JIT on 16 of the 18 workload rows, the two outside
     it being StringMatch 764.7/660.5 = 1.16 and Channel 107.9/89.4 = 1.21 (1.21 again over 41 runs, 106.4/87.7). -->

### What the AOT column costs to produce — the honesty footnote

The table above shows what a Native AOT binary does at **run time**. It does not show what that
binary costs to **build**, and the cost is large enough that omitting it would mislead:

- **Build time.** Each benchmark is its own self-contained publish, and ILC compiles the **entire
  converted-stdlib closure** (~three hundred packages) into it, largely single-threaded. For the current table,
  each publish took about 5 to 6.5 minutes on the second machine that compiled the images (Windows, `win-x64`
  target), and TlsHandshake's took about 12 minutes. With 1.26.11.1 the same machine took 17 to 23 minutes for each, and 57
  for TlsHandshake.
  A program that references fewer packages publishes faster: a
  31-package consumer publishes in under four minutes on a hosted Linux runner
  ([Known issues](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large)).
  One pass, ILC folding identical method bodies, which the .NET SDK does by default, used to take most of that time.
  Since 1.26.12.1 a converted program's publish turns it off, for an executable that is larger;
  [Tuning converted code](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#native-aot-method-body-folding) says how
  to choose.
  <!-- Measured figures and the run series: [DATA-hopN-perf.md](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/DATA-hopN-perf.md)
       (an internal record; visible link removed 2026-10-26, OQ-1). -->
- **Build memory.** For the 1.26.10.2 table, whose publishes still folded, the compiler peaked at **12.4 to 13.5 GB
  working set** per publish, and at 24 GB for TlsHandshake; concurrent publishes need that much *each*.
  The compiler's memory was not measured for the current table. Its images are 187 to 189 MB self-contained (321 MB for
  TlsHandshake), sized by the closure rather than the benchmark. The peak memory
  table shows what the same binaries use when they **run**.
  <!-- The current table's publish times and sizes: docs/phase4/DATA-12612-perf/aot-manifest.tsv (308 to 391 s, TlsHandshake
       729; 186,764,288 to 188,882,432 bytes, TlsHandshake 320,532,992; at 1.26.11.1 1,028 to 1,374 s, TlsHandshake 3,425). -->
  <!-- The 1.26.10.2 figures: docs/phase4/DATA-hop126-perf/aot-manifest-i9-1262.tsv, the 17 go1.26.10.2 lines (the template-default
       drop): wall_s 541-572 (TlsHandshake 1,534), peak_ws_gb (ilc.exe) 12.40-13.48 (TlsHandshake 23.97), size
       181,559,296-183,959,552 bytes (TlsHandshake 323,766,784). Build host -m:4, affinity 0xF, serial. -->
- **Why it is this way.** ILC is a **whole-program** compiler: reachability, the generic
  instantiation closure, cross-assembly inlining and tree-shaking are all computed per-application
  from that application's roots. Nothing is reusable between applications and there is no
  incremental mode — which is also precisely what pays for the AOT column's wins (the dead-code-free
  images and the runtime working-set reductions the memory row shows). The compile cost and the
  lean output are two ends of one design choice, so quoting the wins without the costs would be
  quoting half the trade.
- **Contrast, and a future direction.** Go's toolchain compiles packages **separately into
  reusable, cached per-package objects** and links quickly, so its equivalent of this table's
  whole column rebuilds in seconds — the model a future ILC-side improvement would want (a
  persistent compilation cache, or per-assembly pre-optimized inputs; ReadyToRun is today's
  cacheable cousin, at materially weaker optimization). Until something like that exists, the
  working mitigation here is a **compile farm**: publishes parallelized across a high-memory
  machine, binaries adopted onto the measuring host only after measurement-identity is proven —
  hashes cannot certify AOT builds, which are size-deterministic but not byte-deterministic
  (fresh module IDs each rebuild).

## History

Prior tables live here so cross-release and cross-toolchain comparisons stay honest: same
benchmarks, same methodology, same host. Each table names its toolchain and says what else differed
from the current one.

### `go.*` 1.26.11.1, measured in the same session

The same 19 programs, each converted by the go2cs release that shipped `go.*` 1.26.11.1 and referencing those packages
from nuget.org, timed in the same session and on the same `win-x64` machine as the current table, the two releases
alternating run by run. Go is Go 1.26.11. Milliseconds, median, with the current table's run counts. The Native AOT column was
timed the next day, its runs alternating with 1.26.12.1's images.

| Benchmark | Go | C# (JIT) | C# (ReadyToRun) | C# (Native AOT) |
|---|---:|---:|---:|---:|
| Startup | 25.5 | 515.0 | 387.6 | 161.4 |
| Fib | 115.2 | 97.3 | 100.5 | 176.9 |
| Sieve | 61.2 | 135.5 | 130.0 | 131.9 |
| MatMul | 113.7 | 213.1 | 213.3 | 213.9 |
| String | 103.4 | 358.4 | 1,679.1 | 1,311.4 |
| StringView | 9.4 | 22.5 | 21.9 | 19.5 |
| StringMatch | 170.2 | 700.3 | 775.2 | 1,175.8 |
| Map | 646.0 | 244.9 | 240.5 | 283.2 |
| Sort | 139.8 | 255.5 | 254.8 | 273.0 |
| Channel | 40.0 | 83.9 | 103.8 | 113.7 |
| IfaceCall | 181.8 | 360.1 | 397.9 | 360.0 |
| Iface | 82.8 | 379.0 | 375.9 | 487.0 |
| IfaceShell | 21.8 | 518.2 | 517.7 | 818.0 |
| IfaceShellChurn | 36.8 | 1,001.4 | 1,026.3 | 1,405.2 |
| DeferPanic | 65.3 | 764.0 | 759.5 | 562.5 |
| FieldView | 41.4 | 1,910.8 | 2,044.6 | 2,508.4 |
| FuncConv | 79.6 | 11,113.8 | 11,115.1 | 443,713.1 |
| RefLower | 239.7 | 503.0 | 526.8 | 637.4 |
| TlsHandshake | 126.2 | 1,098.5 | 1,095.1 | 1,666.1 |

This release ships the same converter defaults as the current one: plain string literals, a call-counting delay of 0, and
the ReadyToRun shape that leaves the program's own code IL-only. Two Native AOT builds of one source differ by up to 1.5% in
time, so a smaller difference from the current table is not a change.

<!-- Source: docs/phase4/DATA-12612-perf.md section 2, the go1.26.11.1 leg; Native AOT, section 6.
     The ReadyToRun shape: the runner's own per-leg
     line in w1-runner-report.txt. -->

### `go.*` 1.26.10.2 — 2026-11-04/05

The page's previous table: 17 programs (DeferPanic and FuncConv joined the suite after it), converted from Go 1.26.10. Its
Native AOT column predates the Native AOT work that shipped in 1.26.10.3 and later, and its images were published before
go2cs turned method body folding off by default.

**Environment:** AMD Ryzen 5 PRO 6650U with Radeon Graphics · Microsoft Windows 10.0.26300 · go1.26.10 · .NET SDK 10.0.400, runtime 10.0.11 · `go.*` 1.26.10.2 · 2026-11-04/05

**Columns**, one RID and shape each:

- **Go:** `windows/amd64`, default `GOAMD64`, built by Go 1.26.10.
- **C# (JIT):** `win-x64`, framework-dependent `Release` build with its apphost, on .NET runtime 10.0.11.
- **C# (ReadyToRun):** `win-x64`, the converted project's own `dotnet publish -c Release -r win-x64`: self-contained,
  partial trim, with golib and the `go.*` packages compiled ReadyToRun and the program's own code left IL-only, so the
  JIT compiles it as it runs.
- **C# (Native AOT):** `win-x64`, the same publish with `-p:PublishAot=true`: self-contained, partial trim, the
  default instruction set. Compiled on a second machine (.NET SDK 10.0.403, ILC 10.0.14) and timed on the laptop once
  its SHA-256, size and converted-source hash matched.

Median of 5 runs (11 for Startup, Sort, Channel, IfaceCall, Iface and RefLower, and for FieldView under Native AOT),
1 discarded warmup. Workload time is measured in-program and excludes process startup; the Startup row is pure
process wall time. Ratios are relative to Go: the JIT and ReadyToRun ratios to the Go column, timed in the same
window, and the Native AOT ratio to the same Go binaries timed again in the Native AOT window.

**Execution time** (milliseconds -- lower is better):

| Benchmark | Go | C# (JIT) | C# (ReadyToRun) | C# (Native AOT) |
|---|---:|---:|---:|---:|
| Startup | 26.1 | 506.4 (19.40×) | 371.4 (14.23×) | 158.8 (6.40×) |
| Fib | 115.1 | 96.9 (0.84×) | 101.3 (0.88×) | 177.5 (1.52×) |
| Sieve | 62.8 | 134.0 (2.13×) | 135.7 (2.16×) | 295.0 (5.13×) |
| MatMul | 123.0 | 217.0 (1.76×) | 215.7 (1.75×) | 726.8 (6.17×) |
| String | 103.8 | 340.1 (3.28×) | 655.7 (6.32×) | 1,396.5 (13.24×) |
| StringView | 9.6 | 21.9 (2.28×) | 21.7 (2.26×) | 19.2 (1.85×) |
| StringMatch | 174.7 | 776.2 (4.44×) | 789.2 (4.52×) | 1,274.4 (7.33×) |
| Map | 661.7 | 251.0 (0.38×) | 252.0 (0.38×) | 285.6 (0.44×) |
| Sort | 140.1 | 252.5 (1.80×) | 252.4 (1.80×) | 543.6 (4.00×) |
| Channel | 39.8 | 78.5 (1.97×) | 83.7 (2.10×) | 103.6 (2.58×) |
| IfaceCall | 184.4 | 336.2 (1.82×) | 345.2 (1.87×) | 559.6 (3.12×) |
| Iface | 90.4 | 375.3 (4.15×) | 376.6 (4.17×) | 572.8 (6.80×) |
| IfaceShell | 22.3 | 602.7 (27.03×) | 581.9 (26.09×) | 1,177.5 (52.75×) |
| IfaceShellChurn | 36.9 | 1,083.4 (29.36×) | 1,073.1 (29.08×) | 1,712.0 (46.93×) |
| FieldView | 41.7 | 1,725.3 (41.37×) | 1,911.4 (45.84×) | 2,347.1 (57.76×) |
| RefLower | 240.6 | 510.2 (2.12×) | 536.3 (2.23×) | 644.5 (2.69×) |
| TlsHandshake | 128.2 | 1,057.9 (8.25×) | 1,078.7 (8.41×) | 2,534.2 (20.41×) |

**Notes on this table:**

- **The package version floats.** A converted project asks for the newest matching release (`GoStdLibVersion`
  `1.26.*`), so this table's builds resolved `go.*` 1.26.10.2, the newest on the day. To reproduce it after a later
  1.26 release publishes, pin the version on every build and publish: `-p:GoStdLibVersion=1.26.10.2`.
- **The ReadyToRun column's shape.** A converted program publishes its own code IL-only and golib and the packages
  ReadyToRun.
- **Calls are counted from the start.** The converted project sets a call-counting delay of 0
  (`GoCallCountingDelayMs`), so under the JIT and ReadyToRun the runtime starts optimizing hot methods at once. That
  buys a faster steady state at the cost of a slightly longer ReadyToRun start, measured at about 30 ms on this
  machine. `<GoCallCountingDelayMs>runtime</GoCallCountingDelayMs>` restores .NET's own default
  ([Tuning converted code](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#net-runtime-settings)).
  Native AOT has no tiers, so the setting does not reach it.
- **StringMatch and IfaceShellChurn under Native AOT.** Under Native AOT, StringMatch pays a per-use conversion of
  its string literals, and IfaceShellChurn pays its interface-shell cache on every miss. A program that hits
  StringMatch's case can convert with `-hoist-literals`
  ([string literals](https://github.com/ritchiecarroll/go2cs/blob/master/docs/Tuning.md#string-literals)).

<!-- Sources, all docs/phase4/DATA-hop126-perf.md: the table, section 3 (ratios as that section states them, which
     divide the rounded medians; the runner's own report, DATA-hop126-perf/w1-runner-report.txt, divides unrounded
     ones, e.g. Startup JIT 19.44x). Environment: w1-runner-report.txt's Environment line, section 1's toolchain
     (SDK 10.0.400, runtime 10.0.11; AOT on SDK 10.0.403, ILC 10.0.14). Windows: section 2 (window 1 2026-11-04,
     window 2 2026-11-05). Run counts: section 2's notes. The float and the pin: section 1's notes. The R2R shape:
     section 1 ("ReadyToRun shape per leg"). TlsHandshake: section 1 (AOT images) and section 6 item 7. The two
     full-optimization rows: section 4 (Native AOT regressions IfaceShellChurn and StringMatch, +11.7% and +10.4%;
     JIT and R2R improve) and section 6 item 4. The ReadyToRun start cost of the delay: docs/Tuning.md's source
     comment (seat #53, PerfStartup 312.6 -> 342.3 ms, ReadyToRun publish, default against
     GoCallCountingDelayMs=runtime). -->

### `go.*` 1.24.13.7, measured in the same session

The same 17 programs, each converted by the go2cs release that shipped `go.*` 1.24.13.7 and
referencing those packages from nuget.org, timed in the same session and on the same `win-x64`
machine as the 1.26.10.2 table above, the two releases alternating run by run. Milliseconds, median, with
that table's run counts; compare each cell with that table's C# column of the same
name.

| Benchmark | C# (JIT) | C# (ReadyToRun) | C# (Native AOT, folding off) |
|---|---:|---:|---:|
| Startup | 607.8 | 333.6 | 580.6 |
| Fib | 181.8 | 179.6 | 178.9 |
| Sieve | 135.2 | 343.4 | 320.6 |
| MatMul | 214.3 | 634.5 | 732.1 |
| String | 732.8 | 1,621.8 | 1,394.2 |
| StringView | 18.9 | 645.6 | 24.1 |
| StringMatch | 896.0 | 1,469.5 | 1,154.8 |
| Map | 455.7 | 659.5 | 307.0 |
| Sort | 429.1 | 361.7 | 542.6 |
| Channel | 108.7 | 162.9 | 116.9 |
| IfaceCall | 388.2 | 1,510.7 | 520.1 |
| Iface | 533.8 | 844.8 | 564.3 |
| IfaceShell | 936.3 | 991.6 | 1,505.0 |
| IfaceShellChurn | 1,531.0 | 1,229.9 | 1,533.3 |
| FieldView | 9,449.3 | 6,341.7 | 6,055.6 |
| RefLower | 636.8 | 660.0 | 1,875.5 |
| TlsHandshake | 2,405.6 | 1,680.2 | n/a (LNK1183) |

How this table differs from the 1.26.10.2 table:

- **Converter defaults.** That release hoisted the string literals in a program's own code into named
  fields, and left .NET's own call-counting delay in place.
- **The ReadyToRun shape.** That release's publish compiled the program's own code ReadyToRun too, not
  only golib and the packages.
- **The Native AOT column is published with folding off.** With the 1.24.13.7 packages, a Native AOT
  publish needs `IlcFoldIdenticalMethodBodies=false` to finish at all
  ([Known issues](https://github.com/ritchiecarroll/go2cs/blob/master/docs/KnownIssues.md#with-the-go-124137-packages-or-earlier-a-native-aot-publish-can-take-hours-or-not-finish)).
  The 1.26.10.2 table's Native AOT column was published by the suite before its publish took golib's defaults
  (2026-12-13), so it keeps the .NET SDK's folding; a converted program's publish turns folding off.
- **TlsHandshake has no Native AOT cell.** Even with folding off, that program's publish fails at link
  (`LNK1183`): the compiler's object file passes the COFF format's 4 GiB limit.

<!-- Source: docs/phase4/DATA-hop126-perf.md section 3, the three 1.24.13.7 columns and the folding-off note beneath
     the table; section 1 (the legs; the ReadyToRun shape per leg; TlsHandshake's refusal, LNK1183, a 6.59 GB COFF
     object past 4 GiB). The converter defaults read at that release's record b0ef977fda: src/go2cs/csproj-template.xml
     carries no GoCallCountingDelayMs, and src/go2cs/hoistedLiteralOperations.go hoists with no opt-in flag (main.go
     has no -hoist-literals). The 1.24.13.7 leg's Go column (go1.24.13) is in w1-runner-report.txt for window 1;
     section 3 does not carry it, so the page does not either. -->

### Native AOT build cost before golib's generic-cycle fix

Before golib's generic-cycle fix of 2026-10-14, a Native AOT publish of one benchmark for `win-x64` took hours. On
2026-08-24, with Go 1.23.1 and .NET 10, one publish took 11,862 s (about 3.3 hours) on the machine that timed the
tables, about ten times the 894 to 953 s the .NET 9 compiler took on the same input. The compiler's peak working set
read 14.9 GB on that machine, and 17.7 GB and 22.2 GB on the second, Windows machine on 2026-08-25 and 2026-10-13.

<!-- Source: docs/phase4/DATA-hopN-perf.md, "RESOLVED 2026-08-24, branch two" riders table: first completed 10-ILC
     publish 11,862 s wall on the perf-canon host against the 9-era 894-953 s; peak working set 14.9 GB; the i9 farm
     probe's 17.662 GB (2026-08-25); the i9's PerfIfaceShell publish at 22.2 GB working set (2026-10-13). Moved here
     2026-11-09 from the honesty footnote's Build time and Build memory bullets, which now carry the current table's
     figures. -->

### Go 1.23.1, .NET 10 (SDK 10.0.400) — 2026-08-25

**Environment:** AMD Ryzen 5 PRO 6650U with Radeon Graphics · Microsoft Windows 10.0.26200 · go1.23.1 · .NET SDK 10.0.400 · 2026-08-25

C# builds: JIT = framework-dependent `Release`; Native AOT = `-p:PublishAot=true` self-contained, partial trim. Median of 5 runs (1 discarded warmup). Workload time is measured in-program and excludes process startup; the Startup row is pure process wall time. Ratios are relative to Go.

**Execution time** (milliseconds -- lower is better):

| Benchmark | Go | C# (JIT) | C# (Native AOT) |
|---|---:|---:|---:|
| Startup | 22.9 | 279.4 (12.20×) | 36.7 (1.60×) |
| Fib | 120.4 | 163.7 (1.36×) | 178.0 (1.48×) |
| Sieve | 68.5 | 126.1 (1.84×) | 242.4 (3.54×) |
| MatMul | 107.3 | 216.3 (2.02×) | 594.9 (5.55×) |
| String | 103.6 | 701.7 (6.78×) | 1,272.5 (12.29×) |
| StringView | 19.3 | 19.5 (1.01×) | 22.0 (1.14×) |
| StringMatch | 199.2 | 935.7 (4.70×) | 1,156.7 (5.81×) |
| Map | 631.2 | 422.3 (0.67×) | 248.8 (0.39×) |
| Sort | 141.3 | 405.9 (2.87×) | 473.5 (3.35×) |
| Channel | 39.4 | 92.2 (2.34×) | 113.3 (2.87×) |
| IfaceCall | 182.2 | 398.1 (2.19×) | 439.2 (2.41×) |
| Iface | 94.8 | 557.4 (5.88×) | 476.8 (5.03×) |
| IfaceShell | 21.7 | 757.0 (34.88×) | 1,255.2 (57.84×) |
| RefLower | 234.4 | 643.8 (2.75×) | 1,852.3 (7.90×) |

**Peak memory** (working set, MB -- lower is better):

| Benchmark | Go | C# (JIT) | C# (Native AOT) |
|---|---:|---:|---:|
| Startup | 4.3 | 47.4 | 12.5 |
| Fib | 5.7 | 48.5 | 14.1 |
| Sieve | 26.4 | 67.3 | 33.8 |
| MatMul | 11.0 | 54.4 | 20.4 |
| String | 5.7 | 57.2 | 23.0 |
| StringView | 5.7 | 48.7 | 14.1 |
| StringMatch | 5.7 | 57.2 | 22.9 |
| Map | 158.8 | 164.2 | 130.4 |
| Sort | 21.9 | 64.7 | 29.4 |
| Channel | 5.7 | 53.4 | 19.3 |
| IfaceCall | 5.7 | 48.0 | 14.1 |
| Iface | 5.7 | 48.4 | 14.4 |
| IfaceShell | 5.7 | 68.4 | 35.7 |
| RefLower | 5.8 | 48.3 | 15.3 |

How this table differs from the current one:

- **Fourteen programs.** TlsHandshake, IfaceShellChurn and FieldView joined the suite after it was
  measured, and it has no ReadyToRun column.
- **A project reference, not the packages.** It was built against the standard library in this
  repository, by project reference. The current table references the published `go.*` packages from
  nuget.org.
- **Hoisted literals.** Its converter hoisted the string literals in the program's own code into named
  fields, the default then; the program's own literals now stay plain unless you pass `-hoist-literals`.
- **.NET's own call-counting delay.** It predates the converter's call-counting setting, so its JIT
  column ran with .NET's default delay.

#### Compile provenance of the Go 1.23.1 table

The Native AOT column above is **mixed-provenance**, deliberately and under a measured licence. A
single Native AOT publish of this corpus costs ~3.3 h on the measurement host, so the fourteen-cell
AOT ladder was completed by publishing eight of the binaries on a second, higher-memory machine and
adopting them here, each SHA-256-verified on receipt:

| provenance | rows |
|:--|:--|
| **canon** — published on the measurement host itself | Startup, Fib, Sieve, MatMul, String, RefLower |
| **farm-adopted** — published on the second machine, hash-verified, then measured here | StringView, StringMatch, Map, Sort, Channel, IfaceCall, Iface, IfaceShell |

Every row, whatever its provenance, was **measured on the canon host only**, and every adopted
binary passed the suite's own Verify phase (output-identical to Go) before it was timed. The
adoption is licensed by a direct A/B rather than by assumption: one benchmark published on both
machines measured **0.25 %** apart, against a **1.19 %** empirical null established by two
known-equivalent binaries from the same host — that is, the cross-machine difference is smaller
than the host's own run-to-run spread. The raw data, including all four binary hashes, is kept with the
project's measurement records.
<!-- Raw data: [`docs/phase4/evidence-aot-farm-ab-session.md`](https://github.com/ritchiecarroll/go2cs/blob/master/docs/phase4/evidence-aot-farm-ab-session.md)
     (an internal record; visible link removed 2026-10-26, OQ-1). -->

### .NET 9 (SDK 9.0.316) — 2026-08-24

**Environment:** AMD Ryzen 5 PRO 6650U with Radeon Graphics · Microsoft Windows 10.0.26200 · go1.23.1 · .NET SDK 9.0.316 · 2026-08-24

**Execution time** (milliseconds -- lower is better):

| Benchmark | Go | C# (JIT) | C# (Native AOT) |
|---|---:|---:|---:|
| Startup | 25.8 | 245.3 (9.52×) | 79.2 (3.07×) |
| Fib | 119.8 | 180.3 (1.51×) | 175.3 (1.46×) |
| Sieve | 71.7 | 128.3 (1.79×) | 265.4 (3.70×) |
| MatMul | 105.6 | 209.3 (1.98×) | 598.5 (5.67×) |
| String | 104.6 | 1,208.3 (11.56×) | 1,600.3 (15.31×) |
| StringView | 19.5 | 21.7 (1.12×) | 18.9 (0.97×) |
| StringMatch | 198.6 | 992.8 (5.00×) | 1,279.8 (6.44×) |
| Map | 630.5 | 546.4 (0.87×) | 230.7 (0.37×) |
| Sort | 135.0 | 461.4 (3.42×) | 497.8 (3.69×) |
| Channel | 46.6 | 96.0 (2.06×) | 130.9 (2.81×) |
| IfaceCall | 181.8 | 395.8 (2.18×) | 427.2 (2.35×) |
| Iface | 96.5 | 538.7 (5.58×) | 462.7 (4.80×) |
| IfaceShell | 21.3 | 871.9 (40.90×) | 1,319.0 (61.87×) |
| RefLower | 239.1 | 624.7 (2.61×) | 1,890.7 (7.91×) |

**Peak memory** (working set, MB -- lower is better):

| Benchmark | Go | C# (JIT) | C# (Native AOT) |
|---|---:|---:|---:|
| Startup | 2.5 | 46.1 | 76.9 |
| Fib | 5.3 | 46.1 | 75.8 |
| Sieve | 25.9 | 65.6 | 96.6 |
| MatMul | 10.6 | 53.4 | 83.4 |
| String | 5.2 | 55.8 | 85.7 |
| StringView | 5.3 | 46.8 | 77.1 |
| StringMatch | 5.3 | 56.1 | 87.0 |
| Map | 157.9 | 165.8 | 187.1 |
| Sort | 21.4 | 62.4 | 92.2 |
| Channel | 5.3 | 52.0 | 84.3 |
| IfaceCall | 5.3 | 46.3 | 77.4 |
| Iface | 5.3 | 46.6 | 77.4 |
| IfaceShell | 5.3 | 66.6 | 96.3 |
| RefLower | 5.3 | 46.9 | 77.1 |

**What the move to .NET 10 changed.** Two results dominate, and they are why this table is kept:

- **The Native AOT working-set penalty inverted, and did so universally.** Under .NET 9, AOT's peak
  working set was *higher than the JIT's on all fourteen rows* (Startup 76.9 MB vs 46.1). Under
  .NET 10 it is *lower on all fourteen* (Startup 12.5 vs 47.4; Fib 14.1 vs 48.5; IfaceShell 35.7
  vs 68.4). The self-contained floor that made Native AOT the memory-expensive choice is gone.
  Both C# variants still sit well above Go, which holds 4–6 MB on most rows.
- **AOT startup more than halved** — 79.2 ms to 36.7 ms, 3.07× to 1.60× Go — while **JIT startup
  regressed ~14 %** (245.3 to 279.4 ms). The two variants moving in opposite directions on the same
  benchmark is what identifies that regression as runtime-load-side rather than
  converted-closure-side: the closure is identical in both.

Elsewhere the move is mostly favourable and often within the noise band. The largest single JIT gain
is String (11.56× to 6.78× Go), with StringMatch (5.00× to 4.70×) and IfaceShell (40.90× to 34.88×)
following it down; the AOT column's time cells are broadly flat outside Startup.

## Performance-floor exploration

A floor exploration on `win-x64` in August 2026 compared stock-SDK trim profiles with bflat and found that the
Native AOT image-size floor is set by which assemblies the trim roots whole, not by the toolchain.
<!-- Concluded 2026-08-16. The exploration and its results section:
     [`docs/PLAN-bflat-perf-exploration.md`](https://github.com/ritchiecarroll/go2cs/blob/master/docs/PLAN-bflat-perf-exploration.md)
     (an internal record; visible link removed 2026-10-26, OQ-1). -->
[`run-performance-floor.ps1`](https://github.com/ritchiecarroll/go2cs/blob/master/src/tests/Performance/run-performance-floor.ps1)
is its measurement harness and is not part of the canonical suite above.

<!-- AUTO-COPIED from src/tests/Performance/README.md by run-performance.ps1 -- edit that file, not this one. -->
