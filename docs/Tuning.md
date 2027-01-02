# Tuning converted code

Converted Go runs on .NET, and .NET gives you choices: how the program is compiled and deployed, how the runtime
compiles it while it runs, and a few converter options that change what it costs. This page says which choices matter,
what each one trades, and which to leave alone. Every claim names the platform it was measured on. The tables on
this page are readings from one release and one machine each, so read them for their shape, not their exact figures.
For the numbers, see the [performance comparison](Performance.md), which names the release and machine it was
measured on.

Only the environment variables and build properties named on this page are supported. Others that you find in the
generated files or in golib may change or go away in any release.

**In short:** keep the .NET defaults, apart from the ones go2cs changes for you: a Native AOT publish does not fold
identical method bodies ([below](#native-aot-method-body-folding)) and does not collect garbage concurrently
([below](#native-aot-concurrent-gc)). Publish with ReadyToRun or Native AOT when start
time matters, and prefer the JIT over Native AOT when tight loops dominate. Do not turn tiered compilation or dynamic
PGO off for speed: on `win-x64`, the default runtime ran a pointer-heavy benchmark in roughly 40% less time than with
either one off.

**Start-up or steady state: the one setting to know.** A converted program optimizes its hot code from its first
moment. That keeps a service fast, and it costs a short-lived tool part of its start: on one CPU, about a quarter of a
small program's run. Short-lived tools, CLIs and containers with one or two CPUs: set `GoCallCountingDelayMs` to
`runtime`. Long-running services, servers and benchmarks: keep the default. The measurements and how to set it:
[start-up or steady state](#start-up-or-steady-state-the-call-counting-delay).

## Choosing a deployment

A converted program can run three ways. All three run the same converted code; they differ in when it is compiled.

| Deployment | How you get it | Compiled |
|:--|:--|:--|
| **JIT** | `dotnet run`, `dotnet build`, or a framework-dependent `dotnet publish` | as each method first runs, then recompiled hotter as it keeps running |
| **ReadyToRun** | `dotnet publish -c Release` of a converted program, which turns it on | golib and the standard library ahead of time, then the JIT can still recompile hot methods; the program's own code as it runs |
| **Native AOT** | `dotnet publish -r <rid> -p:PublishAot=true` | entirely ahead of time, to a native executable with no JIT |

In a folder that `go2cs -recurse` wrote, run that command in the program's own folder or name the program's project
file: the converted libraries are compiled into the program and are not published on their own.

<!-- Source: P1's AOT reproduction and its seat, 2026-11-16, a linux-x64 cloud box (4 cores, SDK 10.0.403, ILCompiler
     10.0.14). Before the seat the table's command failed on both -recurse routes: a local conversion stopped with
     NETSDK1207 on the netstandard2.0 analyzer projects the global property reached through their analyzer references
     (src/gen/go2cs-gen/go2cs-gen.csproj for a strings/fmt hello, and also
     src/gen/go2cs-arrays-gen/go2cs-arrays-gen.csproj for colordemo; the i9 read both on win-x64); a -recurse=nuget
     folder's .slnx was taken and each converted library was published as its own .so (P3 run A, 2026-11-15,
     reproduced). The seat: both analyzer projects keep PublishAot false (TreatAsLocalProperty; repoguard's
     TestAnalyzerProjectsKeepPublishAotOff), and the -recurse root's Directory.Build.targets sets IsPublishable false on
     a Library. After it the table's command published the hello and colordemo and ran them, and the nuget folder
     published no library. The README walkthrough's colordemo (fatih/color v1.18.0) published at master 0c1d295ea8 in
     1545 s with 0 'will always throw' lines and ran; at go.* 1.26.10.3 it fails in ILC at the object string table
     (StringTableBuilder.CreateIndex, 6,188 'will always throw' lines), the generic expansion batch 308 removed. -->
<!-- 2026-12-04 (COORD): the in-folder route broke again on .NET SDK 10.0.404 with ILCompiler 10.0.15 (the release-day
     linux-x64 walkthrough publish, hosted run 47293573564): the solution publish built each IsPublishable=false
     library WITHOUT the runtime identifier while -p:PublishAot=true still reached it, so no ILCompiler pack resolved
     and ImportRuntimeIlcPackageTarget (BeforeTargets="Publish", which runs even when Publish is skipped) stopped on an
     empty ResolvedILCompilerPack -- the program itself was still published. Reproduced on win-x64 with a plain exe +
     library .slnx and no go2cs; naming the program's project file was unaffected. The fix: the -recurse root's
     Directory.Build.targets sets PublishAot false for a Library, with TreatAsLocalProperty="PublishAot" on its Project
     element (without the attribute the command line wins and the error returns, measured both ways).
     moduleConverter.go; TestRecurseGoFileFreeContainerDirsKeepDistinctProjectNames guards both halves.
     2026-12-04 (G, independent read): reproduces on SDK 10.0.400 with ILCompiler 10.0.11 as well, and the fix publishes
     a native program with rc 0 and no library in the output there; only -recurse=nuget writes the .slnx that the
     in-folder command takes. -->

A Native AOT publish also needs the platform's native toolchain: on Linux, `clang` and `zlib1g-dev` (Debian and
Ubuntu: `sudo apt install clang zlib1g-dev`; Fedora: `clang zlib-devel`); on Windows, the MSVC C++ build tools; on
macOS, the Xcode command line tools. If the publish stops on Windows with `'vswhere.exe' is not recognized`, which any C#
project can meet with a recent Visual Studio, add `C:\Program Files (x86)\Microsoft Visual Studio\Installer` to `PATH` and
run it again.
<!-- 2026-12-23 (COORD), win-x64, Visual Studio 18, .NET SDK 11.0.101 and ILCompiler 10.0.16 (also SDK 10.0.400 with 10.0.11): a
     plain `Console.WriteLine` project, no go2cs in it, stops with MSB3073, exit code 123, without that folder on PATH and
     publishes with it. -->
A publish that fails leaves its output folder as it was. A program from an
earlier publish into the same folder, such as the small launcher a Release publish writes, is still there and still
runs. Read the publish's own result, its `error` lines and its exit status, before you run what is in the folder.

<!-- Prerequisites: Performance.md's Native AOT prerequisite table ("Running it"), the benchmark runner's
     requirements, which name the same toolchains. The stale launcher: P3's new-user docs run part 2, 2026-11-15
     (linux-x64, go.* 1.26.10.3): after the failed AOT publish the publish folder still held the colordemo launcher
     from the earlier Release publish (78 KB, dated before the AOT run); it ran and printed the right line. -->

Which wins depends on what the program spends its time on. The `win-x64` comparisons below come from the
performance comparison's current table, measured on one Windows machine (an AMD Ryzen 5 PRO 6650U) against the
`go.*` 1.26.12.1 packages; a bullet that uses another source names it.

- **Start time.** On `win-x64`, a Native AOT program started in about a third of the time the same program took
  under the JIT, though still slower than Go, and a ReadyToRun publish started in about three quarters of the JIT's
  time. On `linux-x64`, ReadyToRun cut a converted program's median start time by about a third against the JIT.
- **Tight loops.** On `win-x64`, slice-indexing and floating-point loops ran as fast under Native AOT as under the JIT. On a
  pointer-heavy loop, Native AOT took about a quarter longer than the JIT, and on recursive function calls nearly twice as
  long. Native AOT has no dynamic profile-guided optimization or on-stack replacement to tune a hot loop as it runs.
- **Loops over iterators.** From go2cs 1.26.12.4, a `foreach` over a converted iterator runs at about half the speed of
  1.26.12.3's form under Native AOT: 4.2 against 2.1 ns a value on `linux-x64`, and 26 against 13 in loops of three
  values. Where such a loop is hot, prefer the JIT, under which a long loop over an iterator ran at about the old speed.
- **Strings.** On `win-x64`, a loop that builds and converts strings took about 4 times as long under Native AOT as under
  the JIT, and one that matches string literals about twice as long.
- **Maps.** On `win-x64`, converted map code ran faster than Go under the JIT, ReadyToRun and Native AOT, and fastest
  under the JIT and ReadyToRun.
- **Interfaces.** On `win-x64`, calling interface methods and asserting to concrete types took about as long under Native
  AOT as under the JIT. The one interface path with no compile-time answer, asserting a value to an interface it satisfies
  only structurally, took about 1.3 to 1.4 times as long under Native AOT as under the JIT.
- **Memory.** On `win-x64`, a Native AOT program's peak working set was higher than the JIT's on every benchmark, by 8
  to 19 MB on most of them, and a ReadyToRun publish's was lower than the JIT's.
- **Build cost.** A Native AOT publish compiles every converted package the program references, so it is slow and the
  executable is large. [Known issues](KnownIssues.md#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large)
  has the measured cost and its platform.

<!-- Sources from 2026-12-26. The win-x64 bullets: Performance.md's current table (go.* 1.26.12.1,
     docs/phase4/DATA-12612-perf.md sections 2 and 3). Startup JIT 588.1, ReadyToRun 437.9 (0.74), AOT 203.8 ms (0.35; Go
     25.0); Sieve JIT 138.3 vs AOT 130.0 (0.94), MatMul 216.3 vs 211.8 (0.98), RefLower 499.9 vs 635.5 (1.27), Fib 96.6 vs
     179.4 (1.86); String 271.3 vs 1,055.6 (3.89), StringMatch 660.5 vs 1,296.9 (1.96); Map Go 646.1, JIT 243.9, ReadyToRun
     240.1, AOT 282.3; IfaceCall 383.0 vs 347.7 (0.91), Iface 387.4 vs 422.8 (1.09), IfaceShell 549.7 vs 734.3 (1.34),
     IfaceShellChurn 875.2 vs 1,248.3 (1.43); peak working set: section 3's memory table. -->
<!-- The bullets' values before that, from 2026-11-09. The start-time, tight-loop, map and interface bullets: Performance.md's current table
     (G-LAPTOP, AMD Ryzen 5 PRO 6650U, Windows 10.0.26300, win-x64, SDK 10.0.400 / runtime 10.0.11, go.* 1.26.10.2,
     2026-11-04/05). Startup JIT 506.4, ReadyToRun 371.4 (0.73), AOT 158.8 ms (0.31; Go 26.1); Sieve JIT 134.0 vs AOT
     295.0 (2.20), MatMul 217.0 vs 726.8 (3.35), RefLower 510.2 vs 644.5 (1.26); Map Go 661.7, JIT 251.0, ReadyToRun
     252.0, AOT 285.6; IfaceCall 336.2 vs 559.6 (1.66), Iface 375.3 vs 572.8 (1.53), IfaceShell 602.7 vs 1,177.5
     (1.95). The comment below is the earlier derivation; it still sources the memory bullet, the linux-x64 figure
     and the deployment table's commands. -->
<!-- Sources. The win-x64 rows: Performance.md's .NET 10 table (AMD Ryzen 5 PRO 6650U, Windows 10.0.26200, .NET SDK
     10.0.400, 2026-08-25): Startup JIT 279.4 ms vs AOT 36.7 ms (Go 22.9); Sieve JIT 126.1 vs AOT 242.4, MatMul 216.3 vs
     594.9, RefLower 643.8 vs 1,852.3; Map Go 631.2, JIT 422.3, AOT 248.8; IfaceCall 398.1 vs 439.2, Iface 557.4 vs
     476.8, IfaceShell 757.0 vs 1,255.2; peak working set lower under AOT on all fourteen rows; "ILC lacks the JIT's
     dynamic PGO/OSR loop optimizations" (Reading the results, Sieve/MatMul). The linux-x64 ReadyToRun figure:
     ConsumingGoFromCSharp.md, "Startup is faster from dotnet publish" (PerfStartup at a5aa6a23f7, median 488 ms JIT,
     329 ms ReadyToRun, -33%). The deployment table's commands: the converter's Exe template
     sets <PublishReadyToRun>true</PublishReadyToRun> (src/go2cs/csproj-template.xml), applied only by dotnet publish. -->

**A single-file publish compiles ReadyToRun one assembly at a time.** For a self-contained single-file ReadyToRun
publish, the .NET SDK's default is one composite image of the program and the framework. A converted program's project
also compresses the bundle, so every start decompresses that image first. The project therefore sets
`<PublishReadyToRunComposite>false</PublishReadyToRunComposite>` unless you set it yourself, as the publish profiles
go2cs writes already do. Start-up wall time of a `dotnet publish -p:PublishSingleFile=true` on `win-x64`:

| ReadyToRun | Bundle | Start-up | Also |
|---|---|---|---|
| composite | compressed | 3,480 ms | a 571 MB executable; a string-matching loop ran 27% slower |
| one assembly at a time | compressed | 470 ms | |
| composite | uncompressed | 320 ms | a 1.70 GB executable, and about 700 s to publish |

To build the composite image anyway, pass `-p:PublishReadyToRunComposite=true`. On `linux-x64` the composite image can
also run the ReadyToRun compiler out of memory
([Known issues](KnownIssues.md#a-single-file-publish-with-composite-readytorun-runs-out-of-memory)).

<!-- Sources. G's measurement, win-x64, a converted program published with a profile-less `dotnet publish
     -p:PublishSingleFile=true` (docs/phase4/DATA-hop126-perf §11.8). The SDK default: Microsoft.NET.CrossGen.targets
     sets PublishReadyToRunComposite to true for a single-file ReadyToRun publish and forces it to false unless the
     publish is self-contained, which `dotnet publish` makes a single-file publish. The template's line:
     src/go2cs/csproj-template.xml, guarded by TestTemplateTurnsTheCompositeReadyToRunImageOffUnlessAsked and
     TestPlainSingleFilePublishEvaluatesReadyToRunPerAssembly (src/go2cs/singleFileComposite_test.go). -->

**Your own code is compiled as it runs.** A ReadyToRun publish of a converted program precompiles golib and the
standard library, which is where start time is won. It leaves the program's own assemblies, every project built from
your module, to the JIT. ReadyToRun compiles each assembly on its own: precompiled code cannot inline a call into
another assembly, and a loop that runs only once never leaves its precompiled form. On `win-x64` (an AMD Ryzen 5 PRO
6650U), against a publish that precompiled everything:

- a published loop calling `strconv.FormatBool` ran in about an eighth of the time;
- a string-matching benchmark's hot phase took about two thirds of the time;
- start time stayed within run-to-run variation, and the published folder came out a few tens of KB smaller.

To precompile your own code as well, set `<GoReadyToRunUserCode>true</GoReadyToRunUserCode>`. That is rarely
worth it. Across the [performance suite](Performance.md), on the same machine, precompiling the program's own code
makes 11 of the 17 programs measured slower than the default ReadyToRun publish and none faster. FieldView, Fib, RefLower,
Sort, Startup and TlsHandshake stay within measurement noise. Medians in ms; the ratio is precompiled-user-code
against the default:

| Benchmark | default ReadyToRun | `GoReadyToRunUserCode` | ratio |
|:--|--:|--:|--:|
| StringView | 21.8 | 605.2 | 27.792 |
| IfaceCall | 339.6 | 1458.1 | 4.294 |
| String | 653.5 | 1995.5 | 3.054 |
| MatMul | 213.8 | 589.4 | 2.757 |
| Sieve | 139.5 | 265.2 | 1.901 |
| Iface | 376.1 | 660.4 | 1.756 |
| StringMatch | 804.7 | 1215.2 | 1.510 |
| Channel | 79.9 | 117.1 | 1.466 |
| IfaceShell | 574.6 | 728.4 | 1.268 |
| IfaceShellChurn | 1071.7 | 1188.1 | 1.109 |
| Map | 248.9 | 268.9 | 1.080 |

<!-- Source: docs/phase4/DATA-hop126-perf.md section 10.x (G-LAPTOP, win-x64, SDK 10.0.400 / runtime 10.0.11,
     window 1): R2Ru against the template's R2R over the 17 programs, moved rows only, numbers as the record gives
     them. Floor per program = the larger of the two arms' IQRs and window 1's 2.8% JIT null (no per-arm A/A in
     this window), stated as such in the record. Raw: docs/phase4/DATA-hop126-perf/w1-r2ru-rest.tsv and w1-r2ru-review.tsv, the
     reader sweep/r2ruread.sh and its verdict sweep/r2ru-verdict.tsv (it reproduces the verdict byte for byte). -->

<!-- Source: docs/phase4/DESIGN-jit-inlining-tiering-publish.md section 9 (seat #53, G-LAPTOP, .NET 10.0.11, 15
     interleaved rounds, A/A band per program): r2rmod main loop 10.205 -> 1.190 ns/call (0.119), its library
     package's loop 5.421 -> 0.848 (0.156); PerfStringMatch hot phase 1,142 -> 725 ms (0.643); PerfStartup and
     PerfTlsHandshake wall inside the band (-0.0%, +0.3%); sizes -18 KB, -23 KB, -29 KB. -->

<a id="start-time-of-a-small-tool"></a>

**A small command-line tool takes half a second to a second to start, where Go takes a few milliseconds.** That is what
you notice first in a tool that runs for a moment, or that a script or a shell prompt calls often. Publish such a tool before you
use it. On `linux-x64`, medians of eleven runs:

| Program | Go | `dotnet build` | `dotnet publish -r linux-x64` | the same with `-p:PublishAot=true` |
|:--|--:|--:|--:|--:|
| 30 lines, with `fmt` and `strings` | 1 ms | 0.56 s | 0.42 s, 99 MB | 0.22 s, 201 MB |
| `gron -h` | 3 ms | 1.1 s | 0.78 s, 190 MB | 0.47 s, 453 MB |
| `direnv version` | 3 ms | 1.3 s | 0.88 s, 199 MB | 0.58 s, 523 MB |

A plain .NET program that prints one line starts in 0.02 s on the same machine, so the time is go2cs's, not .NET's. A
[Native AOT](#choosing-a-deployment) publish starts fastest, and its compiler needs time and memory: 5.5 minutes and 7.5 GB for
the program of 30 lines on 4 cores, and 14 minutes and at least 13.2 GB for gron. In a container with a memory limit it can stop with
[`Insufficient memory`](KnownIssues.md#in-a-container-a-native-aot-publish-can-end-with-insufficient-memory) before that; the entry has the way round.

<!-- Source: C5, 2026-12-28 (COORD's order), linux-x64, 4 cores, 16 GB, .NET 10.0.16, go1.26.12, packages and tool 1.26.12.2 from
     nuget.org. Ms, median of 11 with min and max: the first page's example, Go 1 (1-4), Debug build 558 (550-594), publish 415
     (397-485), Native AOT 218 (212-302), its compiler 331 s and a peak of 7,322,108 KB (VmHWM, a second run); gron 0.7.1 -h, Go 3, 1116 (1082-1141), 784
     (765-798), Native AOT 473 (463-503), its compiler 852 s and a peak of 12,849,920 KB with DOTNET_GCHeapHardLimit raised; direnv 2.38.2 version, Go 3, 1272
     (1228-1448), 879 (840-922), Native AOT 584 (560-767), its compiler 1,042 s and 14,484,612 KB, the same way. `dotnet hello` 23 (23-25). Sizes
     without .pdb and .dbg files. GoReadyToRunUserCode did not shorten direnv's start (1,065 against 895 ms, nine runs, on a busy
     machine). -->

<a id="start-time-with-hundreds-of-packages"></a>

**A tool with hundreds of dependencies takes seconds to start.** Every package a program imports sets itself up before
`main` runs, and a converted program pays far more for that than Go does. The converted dependencies count as your own
code here, so the default publish leaves them to the JIT too. For a large tool that runs briefly, `GoReadyToRunUserCode`
takes about a quarter off the start. The restic backup program, about 600 packages, running `restic version` on
`win-x64` (AMD Ryzen 7 PRO 6850U), medians of five runs:

| restic | Start | Published folder |
|:--|--:|--:|
| Go | 0.2 s | |
| converted, the default publish | 13.9 s | 593 MB |
| converted, `GoReadyToRunUserCode=true` | 10.4 s | 721 MB |

What the switch costs restic in a long run, Native AOT, and other systems were not measured. A shorter start is being worked
on for a later release.

**For a command that starts, does one thing and ends, set the call-counting delay too.** `GoCallCountingDelayMs=runtime`
([below](#start-up-or-steady-state-the-call-counting-delay)) keeps the optimizing compiler from working while the program
still starts, and the two add up:

```shell
dotnet publish -c Release -r linux-x64 --self-contained true -p:GoReadyToRunUserCode=true -p:GoCallCountingDelayMs=runtime
```

A gRPC program of about 310 packages that starts a server, calls it once and ends, on `linux-x64` with 4 cores, medians of ten
runs:

| The gRPC program | Whole run | Processor time |
|:--|--:|--:|
| Go | 0.01 s | 0.01 s |
| converted, the default publish | 4.0 s | 5.2 s |
| with `GoReadyToRunUserCode=true` | 3.5 s | 4.6 s |
| with `GoCallCountingDelayMs=runtime` | 3.0 s | 2.8 s |
| with both | 2.5 s | 2.4 s |

Leave both alone for a service that runs for days, and for a program whose time goes into a hot loop that it enters once.
`GoReadyToRunUserCode` can leave that loop in its slower precompiled form, as the ratios of the benchmarks further up show, and
the delay makes the program reach its full speed later.

<!-- Source: P1, 2026-12-28 (COORD 20261228T090052Z), linux-x64, 4 cores, 16 GB, .NET 10.0.16, go1.26.12, runtime 1.26.12.2, two
     self-contained publishes with 313 converted assemblies each (268 and 284 MB), five arms in turn, ten rounds, at a raised
     priority on a machine with other work. Wall s, median (min-max), processor s: default 4.00 (2.88-5.70), 5.19;
     GoReadyToRunUserCode 3.52 (3.22-4.90), 4.56; delay 3.02 (2.74-3.17), 2.84; both 2.53 (2.42-2.96), 2.38. The delay's arms
     are the same publishes with DOTNET_TC_CallCountingDelayMs. On the quiet machine before: 3.64, 2.83, 2.90 and 2.33 s; a Release build
     under the JIT 4.43, with the delay 3.65.
     What does NOT shorten it, measured on the same program: crossgen2 --opt-cross-module:* (5,000 instead of 13,000 methods
     compiled at the start, no time won, images 356 instead of 218 MB); --inputbubble over all assemblies (2.03 against 2.18 s);
     --non-local-generics-module; the garbage collector's gen0 size, and its concurrent mode off; W^X off. In golib: field
     pointers found without type parameters, 2 % (2.47 to 2.41 s), about 5 % estimated for all of golib's generic boxes. A
     class loads in 18 us with 42 virtual methods or with none, in 46 us with 14 more interfaces. -->

<!-- Source: R, 2026-12-25 (COORD 20261225T105904Z; the cures are J257 and J297, January). restic 0.20.0 without its Azure client
     and with the workaround of J299 in two files, 603 packages converted, packages 1.26.12.1-ci.51720193366, runtime 10.0.16,
     two self-contained publishes run in turn, five times each: 14104 13889 13864 13905 13911 ms and 10778 10303 10250 10449
     10380 ms. Go: 214 and 196 ms. A Debug build under the JIT: 17162 and 16804 ms. A sampled profile of the second publish
     puts 9.5 of 10.5 s before main, spread over the packages, the largest single one seen is 0.4 s. -->

<a id="native-aot-method-body-folding"></a>

**Folding identical method bodies takes most of a Native AOT build's time, so go2cs turns it off.** After it
compiles a program, the Native AOT compiler looks for methods whose machine code came out identical and keeps one copy
of each. The .NET SDK does this by default in an optimized build, and the pass runs on a single core. On the go2cs
programs measured, this one pass took three quarters or more of the compiler's time. Turning it off makes the build
several times faster. The program runs the same; it is larger, and its symbol table is larger.

| Program (`win-x64`) | Compiler time, SDK default | Compiler time, folding off | Executable | Compiler memory | Symbol names |
|:--|--:|--:|--:|--:|--:|
| PerfStartup | 6 min 29 s | 1 min 27 s | 87.6 → 101.0 MB (+15%) | +13% | 115.7 → 131.8 MB (+14%) |
| TypeScript `parsedemo` | 32 min 20 s | 7 min 6 s | 252.3 → 280.1 MB (+11%) | +13% | 616.2 → 657.3 MB (+7%) |

**A program that references the `go.*` packages publishes with folding off.** go2cs sets
`IlcFoldIdenticalMethodBodies=false` for a Native AOT publish (`PublishAot=true`) when the project has not set it,
so the publish is several times faster and the executable larger; on the Performance suite's PerfString the
executable grew 12%, and the program ran in the same time. A value the project sets always wins.

Turn folding back on where the executable's size matters more than build time, and for a very large program: the
symbol names grow with folding off, and the native symbol table has a 2 GiB ceiling, so a program already close to it
can stop fitting. Folding only removes symbols, so a program that builds with folding off also builds with it on. A program
past the ceiling fails late in the publish, on Linux with `System.OutOfMemoryException: Insufficient memory to
continue the execution of the program.` and this line in the stack:
`at ILCompiler.ObjectWriter.StringTableBuilder.CreateIndex(String)`. The message names memory, but the limit is the
string table's size, not the machine's RAM.
<!-- The stack: P3's new-user docs run part 2, 2026-11-15, linux-x64 (4 cores, 15 GB, 11 GB free at the failure),
     SDK 10.0.404, ILCompiler 10.0.15, the README walkthrough's colordemo on go.* 1.26.10.3, with folding on and
     with folding off; reproduced by P1 2026-11-16 (ILCompiler 10.0.14), StringTableBuilder.CreateIndex in both
     runs. Windows and macOS write other object formats and were not read. With the 1.26.11.1 tree the same
     program's string table is 250 MiB (P1, colordemo.o .strtab 262,013,197 bytes). -->

The setting is a project property, `IlcFoldIdenticalMethodBodies`. To turn folding back on, set it to `true` in one
of three places:

| Where | How |
|:--|:--|
| The program's project file | `<IlcFoldIdenticalMethodBodies>true</IlcFoldIdenticalMethodBodies>` in a `<PropertyGroup>` |
| One publish, on the command line | `dotnet publish -r <rid> -p:PublishAot=true -p:IlcFoldIdenticalMethodBodies=true` |
| Every project under a folder | the same property in a `<PropertyGroup>` of a `Directory.Build.props` there |

With no value set, a Native AOT publish of a program that references the `go.*` packages uses `false`: golib's
`go.lib.targets` sets it for a program that references the packages from NuGet, and the output root of a
`go2cs -recurse` conversion sets it for one that references them as local projects. `true` folds the most methods
(the compiler's `all` mode) and gives the smallest executable.

One setting overrides yours: `StackTraceSupport=false` makes the .NET SDK fold every method, even when
`IlcFoldIdenticalMethodBodies` is `false`. Leave stack traces on to keep folding off.
<!-- 2026-11-28 (i9 seat claude/i9-aot-fold-default; owner decision relayed by COORD 2026-11-28T19:22:29Z): the default
     moved to false in golib's buildTransitive/go.lib.aot.targets, imported by go.lib.targets and by the -recurse
     output root's Directory.Build.targets. The StackTraceSupport rule is Microsoft.NETCore.Native.targets (ILCompiler
     10.0.15) lines 227-229: "all" when IlcFoldIdenticalMethodBodies is true OR StackTraceSupport is false, tested
     before the "generic" and "none" arms. PerfString's +12% is 129.4 -> 144.7 MB at master 4a56f17a3a, win-x64; its
     run time did not move (docs/phase4/DATA-aot-lane.md sections 2 and 6 on claude/i9-aot-lane). -->
<!-- Before 2026-11-28 this read: "go2cs's project templates do not set it, so a converted program builds with the
     SDK's default." -->


<!-- Source: the i9's measurement, 2026-11-15 (win-x64, Native AOT publish of PerfStartup with verbose ILC logging,
     one change between the arms: -p:IlcFoldIdenticalMethodBodies=false, which turns the compiler's
     --methodbodyfolding from generic to none). ILC wall 6 m 29 s -> 1 m 27 s; the object writer 15.69 s with folding
     off; ILC peak private 3.84 -> 4.35 GB (+13%); symbols 1,617,603 -> 2,111,528 (+30.5%); string-table names
     115.7 -> 131.8 MB (+13.9%); object file 304.3 -> 365.0 MB (+20.0%); image 87.6 -> 101.0 MB (101,044,736 B,
     +15.3%); output identical (checksum 42 on both, and native Go prints the same). The folding pass runs lazily and
     single-threaded on the object writer's first deduplication call and logs nothing while it runs: 73% of ILC's
     time at PerfStartup (4.7 of 6.5 min) and 83% at the TypeScript parsedemo (26 m 50 s of 32 m 20 s). The
     TypeScript row: the i9, 2026-11-15 (win-x64, parsedemo of the converted TypeScript compiler, the same one change):
     ILC 32 m 20 s -> 7 m 06 s (4.6x); image 252.3 -> 280.1 MB (+11%); ILC memory 15.69 -> 17.66 GB (+13%); symbol
     names 616.2 -> 657.3 MB (+7%); same output (the demo, and 17,422 of 17,422 corpus files). Owner ruling 2026-11-15:
     keep the SDK default in the templates and document the opt-out here. -->

<a id="what-a-trimmed-publish-removes"></a>

**A trimmed publish removes unused code from .NET and from the `go.*` packages, and nothing from your own code.** A
converted program publishes trimmed by default (`TrimMode=partial`), as ReadyToRun or as Native AOT. From go2cs
1.26.12.3 that includes golib and the `go.*` packages; up to then they were kept whole. Your program, the modules
it uses and every other .NET library are still kept whole, so a library that works by reflection, such as Newtonsoft.Json
or Dapper, finds the members it looks for. On `win-x64` the README walkthrough's program is 12% smaller as a
ReadyToRun publish than with 1.26.12.2, and 18% smaller as Native AOT.

| You want | How |
|:--|:--|
| The `go.*` packages whole, as before | `<GoTrimPackages>false</GoTrimPackages>` in the program's project file, or `-p:GoTrimPackages=false` on one publish |
| Everything trimmed, your code included | `<TrimMode>full</TrimMode>` |

- **When to keep the packages whole.** If a trimmed program fails or prints less than `dotnet run` does, and .NET code in
  it looks up a `go.*` type or member by its name at run time, try `GoTrimPackages=false`.
- **`full` is your own choice, and it can go wrong with no error.** It also removes members of your own C# classes that
  only a library reaches by reflection: Newtonsoft.Json then writes `{}` for a class with values in it. On the README
  walkthrough's program it saved about 1% more.
- **Native AOT has limits of its own for such libraries, in any .NET program.** Dapper writes code at run time and fails
  there. Newtonsoft.Json reads lists, arrays and dictionaries into your classes, but not a `HashSet<T>`,
  `ObservableCollection<T>`, `SortedDictionary<K, V>` or `Queue<T>`. Keeping the `go.*` packages whole does not change this.
- **Delete the program's `obj` folder when you change one of these on the command line.** The .NET SDK does not trim
  again when only a property changed, so a second ReadyToRun publish can silently be the first one again.
<!-- 2026-12-27 (i9 seat claude/i9-trimmable-packages). The mark: src/core/Directory.Build.props; the switch: golib's
     buildTransitive/go.lib.trim.targets. Sizes, win-x64, SDK 10.0.405, bytes without .pdb: ReadyToRun 106,831,081 ->
     95,343,612, Native AOT 271,438,848 -> 215,661,568, on master c0e9d4a44d with this change alone. The text has the
     whole release against the published 1.26.12.2 (i9, 2026-12-30, the packages of run 52684241447 at dbeaf0d05e, else as
     above): ReadyToRun 109,124,688 -> 96,001,655, Native AOT 271,313,408 -> 223,221,248. full against partial was read
     before the merge of this change, 94,545,636 to 95,159,292 and 207,012,864 to 209,231,872. The libraries: seen in
     docs/phase4/DATA-trim-modes.md and held by src/tests/TrimLibraries. The obj folder: Microsoft.NET.ILLink.targets
     (10.0.16) runs _RunILLink by Inputs/Outputs, which hold files and no property; three publishes of one program with
     partial, partial + GoTrimPackages=false and full gave the same 93,809,432 bytes. The collections: Native AOT,
     linux-x64 and win-x64, 13 shapes read by Newtonsoft.Json 13.0.3; the four fail in a plain .NET program and with the
     packages whole. List<T> fails in a plain .NET program for linux-x64 only; golib's GoTypeRegistry keeps its constructor. Native AOT writes its settings to a
     response file that is an input, so it does run again. -->

<a id="native-aot-debug-symbols"></a>

**A Native AOT publish writes no native debug symbols unless the project asks for them.** With native debug symbols
on, the Native AOT compiler writes debug information for every method it compiles. The linker then writes a native
symbol file beside the executable: a `.pdb` on Windows, a `.dbg` on Linux. For a program that references the `go.*`
packages that file is hundreds of megabytes, and writing it costs compile time and memory. The executable and how it
runs do not change. So go2cs sets `NativeDebugSymbols=false` for a Native AOT publish (`PublishAot=true`) unless the
project or the command line set it to `true`. On the Performance suite's PerfString the compiler took 8% less time
and 17% less memory, and no 616 MB `.pdb` was written. Managed `.pdb` files, a build and `dotnet run` are unaffected.

Turn the symbols back on to debug a crash in the native executable, for example to read its stack in a debugger or
a crash dump:

| Where | How |
|:--|:--|
| The program's project file | `<NativeDebugSymbols>true</NativeDebugSymbols>` in a `<PropertyGroup>` |
| One publish, on the command line | `dotnet publish -r <rid> -p:PublishAot=true -p:NativeDebugSymbols=true` |
| Every project under a folder | the same property in a `<PropertyGroup>` of a `Directory.Build.props` there |

On macOS the .NET SDK writes a `.dSYM` folder beside the executable whatever this setting says. Without native debug
symbols that folder holds far less.
<!-- 2026-11-29 (i9 seat claude/i9-aot-nopdb-default; owner ruling relayed by COORD 2026-11-29T20:41:28Z): the default
     is golib's buildTransitive/go.lib.aot.targets, imported by go.lib.targets and by the -recurse output root's
     Directory.Build.targets, the same two importers as the fold default. It is a target rather than a property
     because the ILCompiler package's Microsoft.NETCore.Native.targets (10.0.15, line 25) sets NativeDebugSymbols to
     true whenever DebugType is set, after any earlier property; only a command-line value survives that line, and a
     project-file false alone is turned back to true. The macOS rule is the same file's LinkNative target: dsymutil
     runs whenever StripSymbols is true. PerfString's readings: win-x64, ILCompiler 10.0.15, fold off, partial trim,
     master 4a56f17a3a; ILC 139 -> 128 s, peak memory 8.3 -> 6.9 GB, executable 144.7 MB both
     (docs/phase4/DATA-aot-lane.md section 3 on claude/i9-aot-lane). -->

<a id="native-aot-compiler-memory"></a>

**In a Linux container with a memory limit, the Native AOT compiler may use more of the memory.** .NET gives a program
in such a container at most three quarters of the limit for its heap, and the compiler is a .NET program, so a publish could end with
`Insufficient memory` while memory was free. From go2cs 1.26.12.3, a Native AOT publish there gives
the compiler all of the limit but 1.7 GB, at most 90 percent, and lets it compact its heap. The build says so in one line. Nothing
changes outside a container, on Windows and macOS, or where the limit is below about 7 GB. The program that comes out is the same.

Values of your own win, each for itself: `DOTNET_GCHeapHardLimit` or `DOTNET_GCHeapHardLimitPercent`, and
`DOTNET_GCConserveMemory`, in the environment of the publish. To turn the setting off:

| Where | How |
|:--|:--|
| The program's project file | `<GoNativeCompilerMemory>false</GoNativeCompilerMemory>` in a `<PropertyGroup>` |
| One publish, on the command line | `dotnet publish -r <rid> -p:PublishAot=true -p:GoNativeCompilerMemory=false` |
<!-- 2026-12-28 (i9 seat claude/i9-ilc-container, on the trim; COORD's order): _GoNativeCompilerMemoryInContainer in golib's
     buildTransitive/go.lib.aot.targets; TestNativeCompilerMemoryReachesTheCompiler (src/go2cs, on Linux). Measured on linux-x64, 4 cores, a
     cgroup v2 scope with its own cgroup namespace and no swap, a clean `dotnet publish` of a tree of local references, output as
     Go's where it published; GB = 1e9 bytes, the compiler's peak and that of all processes together (anon + kernel).
     ILCompiler 10.0.15, the go.* packages trimmed. The walkthrough's program of 30 lines in 8 GiB: without the setting 164 s, 6.05 and 6.70 GB; with it
     (80 percent) 174 s, 5.74 and 6.36 GB. gron: in 16 GiB with it (90 percent) 465 s, 10.83 and 12.29 GB; in 12 GiB without it exit 1 after
     420 s at 9.42 GB, with it (86 percent) 470 s, 10.63 and 11.93 GB; in 8 GiB with it (80 percent) "Insufficient memory", exit 1, at 6.90 and
     8.20 GB, nothing killed. dotnet, MSBuild and the compiler server took up to 1.39 GB beside ILC: with 1.2 GB kept back instead of 1.7,
     the kernel killed a process of gron's publish in 8 GiB. -->

## .NET runtime settings

Under the JIT and ReadyToRun, .NET compiles code in tiers. A method first gets a quick compile; one that keeps running
is recompiled with full optimization, guided by a profile the runtime collected while it ran (dynamic PGO). Native
AOT has no tiers and no dynamic PGO.

**Leave tiered compilation and dynamic PGO on.** On `win-x64`, a converted benchmark that takes field addresses in a
hot loop took roughly 40% less time with the defaults than with tiered compilation off, and about as much less than
with dynamic PGO off. Turning tiering off compiles every method once at full optimization, but without the profile
that the tiers collect, and the profile is worth more. A program can also stop at its start then, when a package's `init`
starts a goroutine and waits for it, as prometheus's does
([Known issues](KnownIssues.md#package-initialization-outside-the-standard-library)).

<!-- Source: the parity seat #32 amendment's FieldView-jit arms (BOARD, 2026-10-30): win-x64 (G-LAPTOP), 15
     interleaved rounds per arm, inner time medians: default tiering 2,015 ms (D) / 2,109 ms (T);
     DOTNET_TieredCompilation=0 3,546 / 3,525; DOTNET_TieredPGO=0 3,541 / 3,533. The default takes about 43% less time
     than either setting. -->

Across the [performance suite](Performance.md), on `win-x64` (an AMD Ryzen 5 PRO 6650U), turning
dynamic PGO off with `DOTNET_TieredPGO=0` makes 13 of the 17 programs measured slower under the JIT and none faster; Startup,
Fib, Sieve and Channel stay within measurement noise. Turning it off is not recommended. Medians in ms, in-program
time; the ratio is PGO off against the default:

| Benchmark | default | `DOTNET_TieredPGO=0` | ratio |
|:--|--:|--:|--:|
| String | 339.0 | 1465.3 | 4.322 |
| IfaceCall | 358.3 | 807.0 | 2.252 |
| MatMul | 213.2 | 393.7 | 1.847 |
| FieldView | 1723.7 | 2917.6 | 1.693 |
| TlsHandshake | 1071.6 | 1513.4 | 1.412 |
| Iface | 374.7 | 528.0 | 1.409 |
| StringView | 20.9 | 29.4 | 1.405 |
| StringMatch | 791.2 | 1057.9 | 1.337 |
| IfaceShellChurn | 1076.8 | 1432.7 | 1.331 |
| RefLower | 511.3 | 645.7 | 1.263 |
| IfaceShell | 600.4 | 738.2 | 1.230 |
| Sort | 255.1 | 305.5 | 1.197 |
| Map | 253.6 | 264.6 | 1.044 |

<!-- Source: docs/phase4/DATA-hop126-perf.md section 10, the tuning sweep (G-LAPTOP, win-x64, AMD Ryzen 5 PRO 6650U,
     SDK 10.0.400 / runtime 10.0.11; 11 interleaved rounds per program, every arm twice as its own A/A; a cell moves
     only beyond the larger of its two arms' A/A gaps and IQRs). The table "TieredPGO=0 under JIT (JG/JP)": the moved
     rows only, numbers as the record gives them, each the mean of its arm's two A/A medians (variant = JIT plain under DOTNET_TieredPGO=0, baseline = JIT plain
     with the defaults). Only the JIT was swept with PGO off. Raw: docs/phase4/DATA-hop126-perf/sweep/sweep-verdict.tsv
     (rows JG/JP), samples sww-arms-1.tsv and sww-arms-2.tsv. -->

The settings, if you need them, each in three equivalent forms: a property in the project file, an environment variable for one
run, or a value in `runtimeconfig.json`.

| Setting | Property in the project file | Environment variable |
|:--|:--|:--|
| Tiered compilation | `TieredCompilation`: `false` | `DOTNET_TieredCompilation=0` |
| Dynamic PGO | `TieredPGO`: `false` | `DOTNET_TieredPGO=0` |
| Quick JIT for loops | `TieredCompilationQuickJitForLoops`: `false` | `DOTNET_TC_QuickJitForLoops=0` |
| Call-counting delay | `GoCallCountingDelayMs`: `0` | `DOTNET_TC_CallCountingDelayMs=0` |
| Server garbage collection | `ServerGarbageCollection`: `true` | `DOTNET_gcServer=1` |
| Dynamic adaptation (DATAS) | `GarbageCollectionAdaptationMode`: `0` | `DOTNET_GCDynamicAdaptationMode=0` |
| Concurrent garbage collection | `ConcurrentGarbageCollection`: `false` | `DOTNET_gcConcurrent=0` |

A property goes into a `<PropertyGroup>`, as `<TieredCompilation>false</TieredCompilation>`. `GoCallCountingDelayMs` is one of
converted programs only.

| Setting | Value in `runtimeconfig.json` |
|:--|:--|
| Tiered compilation | `"System.Runtime.TieredCompilation": false` |
| Dynamic PGO | `"System.Runtime.TieredPGO": false` |
| Quick JIT for loops | `"System.Runtime.TieredCompilation.QuickJitForLoops": false` |
| Call-counting delay | `"System.Runtime.TieredCompilation.CallCountingDelayMs": 0` |
| Server garbage collection | `"System.GC.Server": true` |
| Dynamic adaptation (DATAS) | `"System.GC.DynamicAdaptationMode": 0` |
| Concurrent garbage collection | `"System.GC.Concurrent": false` |

Microsoft documents every runtime compilation setting in
[Runtime configuration options for compilation](https://learn.microsoft.com/dotnet/core/runtime-config/compilation). The garbage collector's settings are in
[Runtime configuration options for garbage collection](https://learn.microsoft.com/dotnet/core/runtime-config/garbage-collector).

**Server garbage collection is an option for an allocation-heavy, long-running program.** Server GC keeps one heap
and one collector thread per core, and collects in parallel. DATAS, which .NET turns on by default with server GC,
shrinks the heap count to fit the live data; turning it off keeps a heap on every core. On `linux-x64`, on a 4-vCPU
cloud VM, the converted TypeScript type checker takes about a third less time over a slice of its compiler tests with
both settings above, and its peak memory is about 15% higher. The cost is memory. It grows with the core count,
because each core has its own heap, so measure on the machine you deploy to. The settings take effect only in an
executable: in a library, the host application's own settings decide. A converted project keeps .NET's default,
workstation GC, because most programs are small or short-lived and do not repay the memory.

<!-- Source: P4 perf scout, branch claude/p4-ts-perf-scout 895e08794d, docs/phase4/SCOUT-ts-perf.md section 4 and
     docs/phase4/data/ts-perf/experiments.tsv + runtime-knobs.tsv. linux-x64, 4 vCPU Xeon 2.1 GHz, 15 GB, .NET SDK
     10.0.400, JIT Release; converted TypeScript at go2cs master 651c4ad147, checkdemo over the first 25 units of
     units-101.txt, 1 warm-up + median of 3, same output hash on every run. Base (workstation concurrent GC) 35.83 s
     wall, 1,252 MB peak RSS; DOTNET_gcServer=1 + DOTNET_GCDynamicAdaptationMode=0: 24.37 s (-32%), 1,447 MB (+15.6%);
     server GC with DATAS on: 25.3 s (-29%). Owner ruling 2026-11-13: an option in this guide, on in the TypeScript
     project as a tuned change, not the converted-project default. Spellings checked against the Microsoft page
     linked above (Workstation vs. server; Dynamic adaptation to application sizes). -->

<a id="native-aot-concurrent-gc"></a>

### Concurrent garbage collection

**A Native AOT publish turns concurrent garbage collection off unless the project asks for it.** .NET collects
garbage concurrently by default: a background thread marks the oldest generation while the program keeps running,
and the youngest generation is kept small so each pause stays short. A converted Go program allocates heavily, so it
collects far more often under that default than it needs to. With concurrent collection off, the youngest generation
grows to suit the program and collections are fewer. go2cs therefore compiles a Native AOT publish
(`PublishAot=true`) with concurrent collection off unless the project or the command line set
`ConcurrentGarbageCollection`. Under the JIT and ReadyToRun a converted program keeps the .NET default, even when its
project file carries `<PublishAot>true</PublishAot>`: `dotnet build` and `dotnet run` are not affected.

On `win-x64`, with four CPUs, four Native AOT readings against the .NET default:

| Program | Run time | Peak memory |
|:--|--:|--:|
| TypeScript `checkdemo`, type-checking its corpus | about a third less | about 15 to 23 percent more |
| TypeScript `checkdemo`, start-up | about a fifth less | slightly less |
| Performance suite's PerfString | the same | about a seventh less |
| Performance suite's PerfFuncConv | about 7% more | about 70% more |

Some allocation-heavy programs run slower with concurrent collection off; set `ConcurrentGarbageCollection=true` to
opt out. Where the default helps, neither half alone gives the whole gain: the larger youngest generation and the
foreground collection of the oldest each gave about half of it.

**What it costs: longer pauses.** With concurrent collection on, most of the work on the oldest generation happens
while the program runs, so its pauses stay short. With it off, every collection of the oldest generation stops the
program until it finishes, and the pause grows with the live heap. In the TypeScript checker's run, the longest pause
about doubled, from about 60 to 70 ms to about 130 to 145 ms, and a typical collection of the oldest generation went
from a pause of under a millisecond to one of about 50 ms. The program was paused for less time in total, about 4 s
of each run against 11 s, because it collected far less often. A batch program, a build tool or a compiler does not
notice longer pauses; a program that must answer quickly can. Go's own collector runs concurrently with
short pauses, so a converted server (`net/http`), an interactive tool or anything else that relied on Go's short
pauses should turn concurrent collection back on, and so should a program where peak memory matters more than run
time:

| Where | How |
|:--|:--|
| The program's project file | `<ConcurrentGarbageCollection>true</ConcurrentGarbageCollection>` in a `<PropertyGroup>` |
| One publish, on the command line | `dotnet publish -r <rid> -p:PublishAot=true -p:ConcurrentGarbageCollection=true` |
| Every project under a folder | the same property in a `<PropertyGroup>` of a `Directory.Build.props` there |
| One run of a published program | the environment variable `DOTNET_gcConcurrent=1` |

The setting is compiled into the executable, and the environment variable overrides it for one run. A
`RuntimeHostConfigurationOption` item named `System.GC.Concurrent` is a choice too. Native AOT ignores
`runtimeconfig.template.json` (the SDK warns when a publish has one), so a template does not opt out: use the
`ConcurrentGarbageCollection` property. A build, `dotnet run` and a publish without Native AOT are unaffected, even
with `PublishAot` set in the project file.

**Under the JIT, turning it off is an option, not the default.** Run under the JIT on `win-x64` with four CPUs, the same
TypeScript checker took about 30% less time with concurrent collection off, and its peak memory grew by more than
half. A program that can afford the memory can turn it off: `<ConcurrentGarbageCollection>false</ConcurrentGarbageCollection>`
in its project file, or `DOTNET_gcConcurrent=0` for one run. An earlier reading of the same checker on `linux-x64`
found only 7% less time. That reading differed in operating system, processor, the size of the workload and the
go2cs version, so measure your own program on the machine it will run on.
<!-- JIT arm, 2026-12-15 (the i9, PRED d07f93bf9, score 8cdd75d7f, accepted by COORD the same day): checkdemo JIT, S arm
     bins 02eb4f1749, 101 units, 4 of 24 CPUs (affinity 0xF), GOMAXPROCS=4, D C C D, 10 runs after 1 warm-up, output equal
     to native Go: check 34.506 -> 23.829 s (-30.9%), cpu 44.52 -> 34.43 s (-22.7%), peak working set 677.9 -> 1,102.0 MB
     (+62.6%); startup 2.642 -> 2.547 s (-3.6%), +3.9 MB. COORD's bar for a JIT default was a clear win with modest
     memory, and +62.6% failed it. The earlier reading: docs/phase4/SCOUT-ts-perf.md section 4 (P4, linux-x64 4 vCPU Xeon,
     JIT, master 651c4ad147, the first 25 units, 1 warm-up + median of 3): 35.8 -> 33.2 s (-7%), no peak memory recorded
     for that arm. -->

go2cs did not choose concurrent collection before this: it is .NET's own default, and a converted program inherited
it because its project file set nothing.
<!-- 2026-12-15 (i9 seat claude/i9-aot-gc-default; owner ruling relayed by COORD 2026-12-15, quoting the owner:
     "a great idea, perhaps a good default"; COORD's addendum the same day asked for the history and the use case for keeping
     it). The default is golib's buildTransitive/go.lib.aot.targets, imported by go.lib.targets, by the -recurse output
     root's Directory.Build.targets and by the Performance suite's, the same importers as the fold and symbol defaults;
     the default is a System.GC.Concurrent RuntimeHostConfigurationOption item added by a target that runs only before
     the ILC response file is written (--runtimeknob in the .ilc.rsp), and PerformanceRunner's AotDefaultsRefusals
     reads that knob back. It was first the ConcurrentGarbageCollection property (7f7c43007c); P3 read the seat and
     found (SF1) that the SDK writes that property into runtimeconfig.json in every build, so a project with PublishAot
     in its file ran `dotnet build` and `dotnet run` under the JIT with concurrent collection off. Arms on a scratch
     PublishAot project, one project folder each, SDK 10.0.405, ILC 10.0.16: the property's build wrote
     "System.GC.Concurrent": false and ran ConcurrentGC=False; the target's build wrote no key and ran True; its
     publish read the knob false and ran False; -p:ConcurrentGarbageCollection=true and a direct item each read true
     and ran True. That fold (7a60cb66c6) also stepped aside for a runtimeconfig.template.json naming the key; P3's
     NOTE1 found the reverse of what such a template wrote, and COORD reversed its ruling the same day: at 7a60cb66c6 a
     template writing false read no knob and ran ConcurrentGC=True; with the template arm removed it reads false and
     runs False, and a template writing true reads false too (the SDK's unsupported-template warning printed in each).
     test-package-symbols.ps1's AOT arm judges the knob with a template writing false beside the consumer, the
     opt-out and the JIT build's runtimeconfig.json. History: `git log -S` over src/go2cs,
     src/core/golib, src/tests/Performance and this page at 2fee9c02ae finds no commit that set ConcurrentGarbageCollection,
     gcConcurrent or System.GC.Concurrent for a converted program; the one hit, 1e3f492cdb, lists ConcurrentGarbageCollection
     among the knob names the perf runner refuses in the environment. Readings: win-x64, 4 of 24 CPUs (affinity 0xF),
     GOMAXPROCS=4, workstation GC, Native AOT of checkdemo at the GBV S arm (02eb4f1749) and of PerfString,
     DOTNET_gcConcurrent=0 against the default in D C C D rounds, output equal to native Go in every run. checkdemo check:
     29.98 -> 19.60 s (-34.6%), peak working set 575.1 -> 659.3 MB (+14.6%; +23.4% in the first series). Startup:
     0.572 -> 0.469 s (-17.9%; -20.7% in the first series), 302.9 -> 288.5 MB. PerfString: +0.1% time, -14.4% peak
     memory. The split on check: GCgen0size=128 MB alone (concurrent on) -20.5%, 60% of the saving; concurrent
     collection off with the 18 MB budget kept (DOTNET_GCgen0MaxBudget=0x1200000) -19.0%, 55%; the two overlap by about
     1.5 s of the 10.4 s saved. Record: the i9's AOT-gc-record-2026-12-15, posted to COORD (mailbox 18967a46c). Pauses (PRED 67aa2647a,
     score d78279180): one Native AOT publish of the same checkdemo with this file's line, the knob read back from the
     .ilc.rsp, and a probe polling GC.GetGCMemoryInfo every 20 ms for each GC's pause durations, D C C D over 12 processes
     per arm. Default (DOTNET_gcConcurrent=1; the probe read ConcurrentGC=True in 12 of 12, so the variable overrides the
     knob): gen2 longest pause max 62.7 ms, p99 37.6, p50 0.7 (1,801 background, 187 blocking); any GC max 70.0 ms; total
     pause 11.1 s per run. Concurrent off (no variable): gen2 max 133.3 ms, p99 126.7, p50 51.7, all blocking; any GC max
     143.7 ms; total pause 4.1 s. Gen2 coverage 311 of 371 off and 1,988 of 2,008 on (a constant 5 and 1-2 missed per
     process); totals count every GC. Confirm run from that publish, no variable: check 19.513 s, startup 0.479 s.
     PerfChannel and PerfFuncConv (PRED 251bcb05c, abgc.py, the same AOT exe of each from the seat tree 7f7c43007c, D C C D,
     1 warm-up + 11 runs, median of the program's own elapsed_ns, peak working set after exit): Channel 91.1 / 108.8 ms on,
     82.7 / 81.5 ms off (-17.8%), 96.9-102.2 MB on, 80.5-80.9 MB off; FuncConv 429.0 / 424.8 ms on, 457.2 / 460.0 ms off
     (+7.4%), 129.1 MB on, 221.1-221.2 MB off. Found when the seat-tree perf suite read FuncConv +12.9% and Channel +23.9%
     against PRED-perf37; Channel's miss was its own spread (77.5-125.2 ms on), not the default, so Channel stays out of
     the table (COORD ruling 2026-12-15). Earlier JIT reading:
     docs/phase4/SCOUT-ts-perf.md section 4 (P4, linux-x64 4 vCPU, JIT, master 651c4ad147), gcConcurrent=0 at -7% on
     checkdemo. Side note: GC.RegisterForFullGCNotification needs background GC off; golib's MemStats recorder does not
     use it (manual-conversions.md), and this default changes nothing there. -->

### Start-up or steady state: the call-counting delay

**Choose it by how long your program runs.** Measured on `win-x64` (an AMD Ryzen 5 PRO 6650U, 6 cores and 12
threads): start times published as the converted project publishes by default, the TLS loop under the JIT build.

| Your program | Set `GoCallCountingDelayMs` to | What that buys |
|:--|:--|:--|
| A short-lived tool or CLI, or anything in a container with one or two CPUs | `runtime` (or `10`) | it starts 30 to 50 ms sooner on 12 CPUs, and 100 to 170 ms sooner on one CPU: a quarter of a small program's run |
| A long-running service or server, and any benchmark | `0`, the default | its hot code stays fast: with a delay of 10 ms, a loop of TLS handshakes runs 41% slower on 12 CPUs and 1.9 times slower on one |

**What the delay does.** .NET first compiles a method quickly, then recompiles the methods that keep running with full
optimization. It starts counting a method's calls only after a quiet spell with no new method compiled: 100 ms by
default. A converted program sets that spell to 0, so it counts from its first moment and its hot code is optimized
as soon as it is hot. The price is paid in the program's start: the optimizing compiler runs while the program is
still starting, and on a machine with one CPU it competes with the program for that CPU. The delay applies wherever
code is JIT-compiled: under `dotnet run` and `dotnet build`, and in a ReadyToRun publish, whose methods are still
recompiled as they get hot. Native AOT has no tiers, so it does not apply there.

**The default is 0** because a converted program that does real work runs for longer than its start, and there the
delay costs more than it saves. Changing it trades one for the other. Medians on the same machine, start-up as
process wall time and the TLS loop as in-program time:

| Reading | CPUs | delay 0 (default) | delay 10 | delay 100 (.NET's own) |
|:--|:--:|--:|--:|--:|
| A one-line program starts (published) | 12 | 346 ms | 316 ms | 313 ms |
| A one-line program starts (published) | 1 | 426 ms | 326 ms | 323 ms |
| A JSON, regexp, URL and template program starts (published) | 12 | 554 ms | 506 ms | 506 ms |
| A JSON, regexp, URL and template program starts (published) | 1 | 678 ms | 510 ms | 510 ms |
| 64 TLS handshakes (JIT build) | 12 | 1,217 ms | 1,713 ms | |
| 64 TLS handshakes (JIT build) | 1 | 2,388 ms | 4,541 ms | |

A delay of 10, 20 or 100 ms starts a program about equally fast, so the choice is between 0 and a delay, not between
delays. The suite-wide cost of .NET's 100 ms follows below.

**How to set it**, in any of three forms:

- in the converted project file, `<GoCallCountingDelayMs>runtime</GoCallCountingDelayMs>`, or for one build or
  publish, `dotnet publish -c Release -p:GoCallCountingDelayMs=runtime`. `runtime` keeps .NET's own default; a number
  is a delay in milliseconds; empty means 0. The property applies to an executable project;
- in the program's `runtimeconfig.json`, `"System.Runtime.TieredCompilation.CallCountingDelayMs": 100`;
- for one run, the environment variable `DOTNET_TC_CallCountingDelayMs=100`, which overrides the other two.

A C# application that references converted packages keeps .NET's default unless it sets the `runtimeconfig.json` value
itself.

**Check it on your machine.** Pin a published program to one CPU (`taskset -c 0` on Linux, `start /affinity 1 /wait`
on Windows) and time a few runs with `DOTNET_TC_CallCountingDelayMs=0`, then with `100`.

<!-- The property and its values: src/go2cs/csproj-template.xml, the GoCallCountingDelayMs PropertyGroup line (empty ->
     0) and the RuntimeHostConfigurationOption ItemGroup, conditioned on OutputType != Library and the value != runtime;
     the template's comment: "Another value is a delay in milliseconds; `runtime` keeps .NET's own default." -->

<!-- Source: docs/phase4/DATA-call-counting-delay.md (G-LAPTOP: AMD Ryzen 5 PRO 6650U, 6 cores / 12 threads,
     win-x64, .NET 10.0.11; master a6cefba6ee; one perf window 2026-11-14 04:13-04:41 UTC; seat #53's interleaved
     driver, 15 rounds after a discarded warm-up, an A/A twin of the base arm; the delay set per run with
     DOTNET_TC_CallCountingDelayMs; one CPU by pinning the driver, whose programs inherit the mask). Tables 3.2 and
     3.3: PerfStartup published 346.2 / 315.9 / 313.4 ms on 12 CPUs and 426.2 / 325.9 / 323.4 on one (delay 0 / 10 /
     100); PerfMidStart published 554.1 / 505.6 / 506.0 and 678.4 / 509.7 / 510.3; PerfTlsHandshake JIT workload
     1,216.8 -> 1,712.6 ms on 12 CPUs (+41%) and 2,388.3 -> 4,540.6 on one (x1.90). The guide's ranges: published
     start-up gains 30 (PerfStartup) and 49 (PerfMidStart) ms on 12 CPUs, 100 and 169 on one; 100/426 = 23% and
     169/678 = 25% ("a quarter"). Override order: seat #53 (docs/phase4/DESIGN-jit-inlining-tiering-publish.md
     section 9) measured the env var beating runtimeconfig.json in both directions. -->

**Before and after, across the performance suite.** On `win-x64` (an AMD Ryzen 5 PRO 6650U), the
[performance suite's](Performance.md) programs ran with the template's delay of 0 and with .NET's own 100 ms. These
programs run for about 0.1 to 2.5 s, so the delay decides how much of each run executes before the optimized code
arrives. In a long-running service the delay is only a start-up transient, so the table overstates what the setting
costs once a service is warm. With the delay at 100, 13 of the 17 programs measured are slower under the JIT and 11 under
ReadyToRun; Startup is faster under both. Medians in ms, in-program time except Startup's process wall time; the
ratio is delay 100 against delay 0:

| Benchmark | JIT, delay 0 | JIT, delay 100 | ratio | ReadyToRun, delay 0 | ReadyToRun, delay 100 | ratio |
|:--|--:|--:|--:|--:|--:|--:|
| Startup | 502.0 | 483.5 | 0.963 | 371.5 | 345.5 | 0.930 |
| Fib | 97.6 | 213.4 | 2.186 | 101.4 | 213.2 | 2.102 |
| String | 339.0 | 734.3 | 2.166 | | | within noise |
| TlsHandshake | 1071.6 | 2053.3 | 1.916 | 1078.2 | 1688.7 | 1.566 |
| Map | 253.6 | 470.9 | 1.857 | 248.7 | 466.1 | 1.874 |
| Sort | 255.1 | 434.8 | 1.704 | 255.0 | 437.6 | 1.716 |
| Channel | 80.7 | 126.1 | 1.563 | | | within noise |
| Iface | 374.7 | 558.8 | 1.491 | 380.9 | 616.7 | 1.619 |
| RefLower | 511.3 | 752.4 | 1.472 | 536.8 | 761.2 | 1.418 |
| IfaceShellChurn | 1076.8 | 1574.1 | 1.462 | 1090.9 | 1269.0 | 1.163 |
| StringMatch | 791.2 | 1125.8 | 1.423 | 838.8 | 1096.0 | 1.307 |
| IfaceCall | 358.3 | 435.8 | 1.216 | 349.0 | 506.5 | 1.451 |
| IfaceShell | 600.4 | 723.0 | 1.204 | 575.0 | 770.4 | 1.340 |
| FieldView | 1723.7 | 1959.8 | 1.137 | 1936.5 | 2089.3 | 1.079 |

MatMul, Sieve and StringView stay within measurement noise on both. Native AOT has no tiers, so the delay does not
apply to it.

<!-- Source: docs/phase4/DATA-hop126-perf.md section 10, the tuning sweep (G-LAPTOP, win-x64, AMD Ryzen 5 PRO 6650U,
     SDK 10.0.400 / runtime 10.0.11; 11 interleaved rounds per program, every arm twice as its own A/A; a cell moves
     only beyond the larger of its two arms' A/A gaps and IQRs). The tables "Delay 100 under JIT (JD/JP)" and "Delay
     100 under ReadyToRun (RD/RP)": the moved rows only, numbers as the record gives them, each the mean of its arm's two A/A medians (variant = delay 100,
     baseline = the template's 0). The D arms are copies of the plain JIT and R2R folders with only runtimeconfig.json's
     CallCountingDelayMs changed from 0 to 100. The headline and the start-up-transient framing: the same section
     ("Fib 213.4 against 213.0, String 734.3 against 735.1, Map 470.9 against 473.3, Sort 434.8 against 450.0"). Raw:
     docs/phase4/DATA-hop126-perf/sweep/sweep-verdict.tsv (rows JD/JP and RD/RP), samples sww-arms-1.tsv and
     sww-arms-2.tsv. -->


**One setting to change on one runtime.** Quick JIT for loops is what lets the JIT replace a running loop with an
optimized one. Ubuntu's packaged .NET 10, rather than Microsoft's build, can fail in that path on Linux;
[Known issues](KnownIssues.md#ubuntus-packaged-net-10-can-end-a-converted-program-early) describes the fault
and when it applies. Turning quick JIT for loops off avoids it. On
`linux-x64`, under Canonical's .NET 10 build, that cost a converted program roughly a sixth more start time, and its
loop speed stayed within measurement noise.

<!-- Source: KnownIssues.md, the on-stack-replacement entry: Canonical's .NET 10.0.12 on 4-core Linux, PerfStartup wall
     median 561 ms default vs 653 ms with QuickJitForLoops off (+16%); PerfSieve 238 vs 249 ms, inside the spread. -->

**Two places in go2cs turn tiering off on purpose, and neither is advice.**

- **Converted test hosts.** A `-tests` host runs with tiered compilation off by default, so every method is compiled
  once at full optimization and a test verdict cannot depend on when the runtime promotes a method.
  [`-test-tiered`](CommandLine.md) turns it back on. That trades speed for determinism, which a test needs and a
  program does not; a production program should not copy it.
- **The performance runner's diagnostic arms.** The [performance suite](Performance.md) can add a run with tiered
  compilation off, and measurements of individual changes also read runs with dynamic PGO off. They separate a cost
  the tiers recover from a cost the code always pays. They are measurement axes, not settings to deploy: a change
  that reads smaller with tiering off is still faster with the defaults.

<!-- The test host: BuildingGo2cs.md ("run with the CLR's tiered JIT off (DOTNET_TieredCompilation=0)") and
     CommandLine.md's -test-tiered row. The runner: src/tests/Performance/PerformanceRunner, `--tc0` ("Add the
     diagnostic TC0 arm (the JIT binary, DOTNET_TieredCompilation=0)"; ReleaseRun.cs: "diagnostic arms ... recorded,
     never in the published table"). -->

## Pointers into an array of arrays

A pointer to an element of an array of arrays in a struct, `&t.m[i][j]`, is an object of its own in a converted program, and it
knows the row as well. A program that keeps such pointers in large numbers pays for them in every full collection: with 200,000
and with 1,000,000 kept `*int32`, one took 20 to 35 percent longer than with go2cs 1.26.12.3. Keep the indexes and use them
where the value is needed:

```go
type at struct{ i, j int32 } // in place of a *int32

sum += t.m[p.i][p.j]
```

Kept pointers to a row, to a field and to the struct itself took the same time as before.

Two other uses of such an element take longer than with go2cs 1.26.12.3. A map whose key is an `unsafe.Pointer` made anew for each
lookup, `m[unsafe.Pointer(&t[g].m[i][j])]`, took 1.9 times as long, and a walk over the whole array with `unsafe.Add` 1.5 to 1.6
times. A key of the indexes, and a walk with the indexes, are faster than both releases' pointers by far:

```go
type place struct{ g, i, j int32 } // in place of an unsafe.Pointer as the key

count += m[place{g, i, j}] // 9 ns, where the unsafe.Pointer took 486

for k := range 12 { // 44 ns, where unsafe.Add took 14,416
	sum += t[g].m[k/4][k%4]
}
```

An `unsafe.Pointer` that is made once and kept is a quicker key than before, and a `*int32` as the key takes the same time.

<!-- Measured by P3, 2027-01-02, linux-x64, Release, the join 92edf4d352 beside the published 1.26.12.3: 200,000 kept pointers 1.35 and 1.20 in
     two rounds, 1,000,000 1.21 and 1.20; 224 bytes for each pointer against 152, the 72 being the pointer to the row, which says where in the
     struct the element is. COORD 20270102T050815Z: it stays, with this line.
     The map key and the walk: P3 20270102T070045Z on the cure e216cff092 (210/391 ns, 7,644/11,626), and P1 the same day with a [3][4]int32 in a
     slice of structs, least of three runs, 1.26.12.3 / the cure: key anew 258/486, key kept 74/50, *int32 key 155/152, key of indexes 9/9,
     unsafe.Add walk of twelve 9,080/14,416, index walk 44/44. -->

## A build of a large module fills the disk

A module with many dependencies becomes one project for each Go package. By default .NET copies every assembly that a
project needs into that project's own output folder, so the space grows much faster than the number of packages: each
library is there once for every project that uses it. The build then stops with "No space left on device" on Linux, or
with a build error about the disk or about the build's own logger, and the converted code is not at fault.

Hard links end the copying. Each output folder still shows every file, and the disk holds each file once. A program over
the core of the caddy web server is 137 Go packages besides the standard library. With `-recurse`, which builds the
standard library from its projects too, its output folders took 13 GB with copies and 0.4 GB with hard links, on Linux.

<!-- Source: 2026-12-24, linux-x64, 4 vCPU cloud VM, .NET SDK 10.0.405, go2cs coord/t39-day 2321e1c467 plus a5c5c59c5a,
     github.com/caddyserver/caddy/v2 v2.11.9, dotnet build -c Release from empty output folders. du -m, a linked file
     counted once: copies 6,762 MB in the tree's .artifacts/bin + 6,305 MB in the bin folders below core and gen; links
     213 + 142 MB. 11,174 .dll files in .artifacts/bin in both arms. Build times are not compared: another job ran beside
     them. The same module's HTTP server, 736 packages, did not fit in 7 GB of free disk with copies and built with links. -->

Put these three lines in a file named `Directory.Build.rsp` in the output root, beside the `Directory.Build.props` that
go2cs writes there:

```
-p:CreateHardLinksForCopyFilesToOutputDirectoryIfPossible=true
-p:CreateHardLinksForCopyLocalIfPossible=true
-p:CreateHardLinksForCopyAdditionalFilesIfPossible=true
```

`dotnet build` finds the file from any project below it and reads it as part of its command line. For one build, give the
same three on the command line. Delete the old output folders first, since a build does not replace the copies that are
already up to date.

What to know:

- **Do not put them in `Directory.Build.props`.** A later conversion writes that file again and your lines are gone. It
  also does not reach the projects of the standard library, which lie outside the output root.
- **The folders must be on one volume.** A hard link cannot cross volumes. Where a link cannot be made, MSBuild copies the
  file and the build goes on, so the output is right and the space is not saved. Windows also limits how many links one
  file can have (1,024 on NTFS), and MSBuild copies past that.
- **A linked file is one file.** A tool that rewrites an assembly in place in one output folder changes it in all of them.
  A changed source file is no problem: the next build renews what depends on it.
- **A published program does not need this.** `dotnet publish` writes one folder. Leave
  `CreateHardLinksForPublishFilesIfPossible` off, so that folder stands alone.

Measured and tried on Linux only: the file, a changed source, and an output folder on another volume. On Windows, it has
not been tried.

## Converter and runtime options

Most converter options change how the emitted C# reads, or which code is converted. They do not change what the
program costs to run. These do.

### String literals

By default a converted program keeps a string literal where Go has it: `F("hello")`. golib converts each literal from
C#'s UTF-16 to Go's UTF-8 once and caches the result, so each later evaluation is a lookup that allocates nothing. Two
forms cost more than the lookup at each run, a literal boxed in an `any` and a raw string that spans lines; the
[table below](#what-a-literal-costs-at-each-run) gives their cost. A string constant is one field, as Go declares it.

`-hoist-literals` is the optimization option. It gives each literal whose words make a meaningful name a named field,
`F(helloˢ)`, and it reads every such field, and every string or other struct-typed constant, through a small accessor
under the same name; every other literal (`"%v"`, `", "`) keeps the plain cached form, so no literal is copied on each
evaluation. The JIT and Native AOT both inline that accessor into the code that reads it; they would not inline a
function that reads the field directly. The standard library is converted this way already, so code that calls into it
gets the benefit without the flag. A constant block shows the difference:

```go
const (
	Version = "1.0"
	Name    = "server"
)
```

<!-- illustration: the shape src/go2cs/staticReadAccessor_test.go asserts for a package-level string const -->
```csharp
// without the flag
public static readonly @string Version = "1.0"u8;
public static readonly @string Name = "server"u8;

// with -hoist-literals
public static ref readonly @string Version => ref Versionᵇ;
private static readonly @string Versionᵇ = "1.0"u8;
public static ref readonly @string Name => ref Nameᵇ;
private static readonly @string Nameᵇ = "server"u8;
```

Every use still reads `Version` and `Name`, so the Go function bodies are unchanged.

**When it helps:** a small function that returns or passes a literal or a constant, called from a tight loop.

- On `win-x64` (an Intel Core i9-13900K), the standard library's `FormatBool`, which returns one of two literals,
  took 0.66 ns per call through the accessor under the JIT, against 1.41 ns when it read the field directly and
  1.07 ns with a plain literal. Under Native AOT it took 0.75 to 1.02 ns through the accessor, against 1.13 to
  1.29 ns reading the field.
- On the same machine, a loop calling a small standard-library function that returns a literal
  took roughly twice as long with plain literals under the JIT, once the JIT had optimized the function, and roughly
  1.7 to 1.8 times as long under Native AOT. A smaller such function took up to a quarter longer under Native AOT.
- On `win-x64` (an AMD Ryzen 5 PRO 6650U):
  - a literal returned from a small function called in a hot loop took roughly 1.7 to 1.8 times as long plain,
    under both the JIT and Native AOT;
  - a literal argument inside the loop took roughly 1.6 times as long under the JIT, and a sixth longer under Native
    AOT;
  - a local assigned from a literal took between a tenth and a seventh longer.
- In whole programs, a literal-heavy string-matching benchmark runs faster hoisted under Native AOT on both machines
  measured on `win-x64`: about 9% faster on an AMD Ryzen 5 PRO 6650U and about 5% on an Intel Core i9-13900K. On
  the Ryzen it runs about a quarter faster hoisted under the JIT. Parsing URL queries took about the same time
  either way.

The second and third bullets, and the URL-query reading, were measured against the direct field read; the accessor
reads faster than that field.

**Before and after, across the performance suite.** Of the 17 [performance suite](Performance.md) programs measured, only
StringMatch moves beyond measurement noise with `-hoist-literals`. The other 16 stay within noise under both the JIT
and ReadyToRun, including TlsHandshake and StringView, which also get hoisted fields. Native AOT was timed for
StringMatch only. Medians in ms, in-program time; the ratio is hoisted against plain:

| Machine (`win-x64`) | Deployment | plain | `-hoist-literals` | ratio |
|:--|:--|--:|--:|--:|
| AMD Ryzen 5 PRO 6650U | JIT | 791.2 | 594.7 | 0.752 |
| AMD Ryzen 5 PRO 6650U | ReadyToRun | 838.8 | 566.8 | 0.676 |
| AMD Ryzen 5 PRO 6650U | Native AOT | 1288.5 | 1171.8 | 0.909 |
| Intel i9-13900K | Native AOT | 582.1 | 550.0 | 0.945 |

<!-- Source: the JIT and ReadyToRun rows: docs/phase4/DATA-hop126-perf.md section 10, the tuning sweep (G-LAPTOP,
     win-x64, AMD Ryzen 5 PRO 6650U, SDK 10.0.400 / runtime 10.0.11; all 17 programs converted twice by the 1.26.10.2
     converter 7871e564, plain and -hoist-literals, against go.* 1.26.10.2; 11 interleaved rounds, every arm twice as
     its own A/A; a cell moves only beyond the larger of its two arms' A/A gaps and IQRs). The tables "Hoist under JIT
     (JH/JP)" and "Hoist under ReadyToRun (RH/RP)": StringMatch moved (floors 10.5% and 9.5%), every other row within.
     Hoisting creates fields in StringMatch (7), TlsHandshake (3) and StringView (1) only. Raw:
     docs/phase4/DATA-hop126-perf/sweep/sweep-verdict.tsv (rows JH/JP and RH/RP), samples sww-arms-1.tsv and
     sww-arms-2.tsv. The Native AOT rows: section 9.4, the cross-box pair (the same four PerfStringMatch images on both
     boxes, PROTOCOL v3, arm = mean of its A and AA medians): P and H on G (v2 run) 1288.5 / 1171.8, H/P 0.909, floor
     1.2%; on the i9 (run3) 582.1 / 550.0, H/P 0.945, floor 1.8%. Raw: docs/phase4/DATA-hop126-perf/xbox/. -->

#### What a literal costs at each run

Two forms of literal allocate at each run without the flag, and allocate nothing with it:

- **A literal stored in an `any`**, such as `sink = "hello"`, a `return` or an element of a composite literal. It converts to
  `(@string)"hello"`, and C# boxes the string each time. An argument of an ordinary call, `fmt.Println("hello")`, does not:
  both forms pass one value boxed once.
- **A raw string that spans lines**, such as a usage text or a template. It converts to `"""…"""u8.Raw()`, which copies the
  text and takes the carriage returns of a Windows checkout out of it.

Measured on `win-x64` (an AMD Ryzen 7 PRO 6850U) under the JIT, for one run of a small function:

| What runs | without the flag | allocated | with `-hoist-literals` | allocated |
|:--|--:|--:|--:|--:|
| a literal stored in an `any` | 26 ns | 32 B | 10 ns | 0 B |
| a raw string of 1 KB read | 380 ns | 1,048 B | 10 ns | 0 B |
| a raw string of 20 KB read | 6.3 µs | 20,503 B | 11 ns | 0 B |
| a template of 1 KB parsed by `text/template` | 9.6 µs | 8,695 B | 8.9 µs | 7,632 B |

A program that prints its usage text once will not show the difference. A program that writes the same large text on every
request will, and there `-hoist-literals` is the answer. So is a package-level variable in the Go source, such as
`var usage = …`: it is made once in either mode.

<!-- Source: J626, lane R, 2027-01-01, a benchmark of six small functions (sink = literal; text = raw string; io.WriteString
     to io.Discard; template.New("t").Parse), converted twice by the J626 converter, plain and -hoist-literals, Release,
     framework-dependent, default tiering, CRLF on disk as a checkout has it. Best of 9 samples in a process, 3 interleaved
     processes an arm; the table is the median process. Plain / hoisted ns: any 26.4 / 9.8; 1 KB 379.4 / 10.3; 20 KB
     6337.7 / 10.5; printing to io.Discard reads the same as the plain read (1 KB 392.6, 20 KB 6358.5); parse 9571.5 /
     8851.6. RawStringLiteral.Raw copies the run between two carriage returns whole since this change; copying a byte at a
     time, it took 1.9 µs for 1 KB and 36 µs for 20 KB. -->

**When it does not:** a literal evaluated rarely costs one lookup either way. On `win-x64` (an AMD Ryzen 5 PRO
6650U), a literal passed as an `any` argument, `fmt.Println("x")`, measured the same both ways. Measure your own hot path.

**What it costs:** one more declaration line per literal and per constant. The literal's field is declared above the
function that first uses it, and each constant becomes an accessor plus a private field. Go function bodies are
unchanged. [Plain literals](ConversionStrategies-Reference/strings.md#a-literal-in-a-string-slot-is-a-plain-c-literal)
describes both forms.

<!-- The accessor: docs/phase4/DESIGN-jit-inlining-tiering-publish.md section 1 and its s.2.1 AOT row (seat #53).
     i9-13900K, win-x64, tree aaec1d4ca8, framework-dependent: FormatBool HR2 (the accessor) 0.66 ns, plain 1.07,
     hoisted ldsfld 1.41, Go 0.73-1.02 on the JIT; Native AOT HR2 0.75 / 1.02 against H 1.13 / 1.29 (two passes), HR2/H
     0.66 / 0.79, below the +-9% A/A band. The ldsfld refusal: "ldsfld of value class", FailAlways.
     Sources: docs/phase4/DESIGN-literal-hoisting-survival.md section 9 (seat #52, 2026-10-30).
     i9-13900K, win-x64, .NET 10.0.14, 15 interleaved rounds x 2 passes, A/A band. Test 3, a user loop of 10M calls
     (master aaec1d4ca8): Hash.String plain/hoisted 2.029 and 2.023 on the steady JIT, 1.686 and 1.782 on AOT;
     FormatBool 1.121 and 1.250 on AOT, and 0.86 on the steady JIT (plain inlined, hoisted not; cause unexplained).
     The JIT axis: "steady JIT" = DOTNET_TC_CallCountingDelayMs=0. Under default tiering both arms stayed at Tier0
     (about 28 ns) and read equal; the i9 is investigating why the callees never left Tier0.
     Test 1, PerfStringMatch (893d48976f): plain/hybrid 1.13 on the JIT, 1.004 to 1.007 on AOT. Test 2, net/url
     ParseQuery: flat on the JIT; AOT plain/hybrid 1.02, which the i9 reads as layout.
     Ryzen 5 PRO 6650U (G-LAPTOP), win-x64, .NET 10.0.11, LiteralSiteBench, 15 interleaved rounds, per-round medians:
     return C2 1.707 (JIT) and 1.772 (AOT); argument C1 1.637 and 1.169; local C5 1.148 and 1.112; any slot C6 1.008
     and 1.003, inside the A/A band. Data: docs/phase4/data/seat52-literal-classes.
     2026-11-05, the whole-program bullet re-measured at the 1.26.10.2 shipping commit (converter 7871e564), the SAME
     four PerfStringMatch Native AOT images timed on both boxes under one protocol (G's cross-box PROTOCOL v3, A/A per
     arm, 21 rounds; the i9's runs 1-2 recorded invalid, run 3 valid): hoisted/plain 0.909 (G-LAPTOP, floor 1.2%) and
     0.945 (i9, floor 1.8%). On G alone, the same pair under the default JIT read 0.752 and under TC0 0.794
     (docs/phase4/DATA-hop126-perf.md section 8.4.4; the cross-box pair is section 9.4). The 10-30 Test 1 reading (AOT 1.004) was its
     own images (893d48976f) and does not reproduce on the i9 with these. The owner kept plain as the default for user
     programs (2026-11-05, "Keep plain"); -hoist-literals stays the opt-in. -->

### Goroutine stacks

By default, each goroutine other than `main` runs on its own thread, and the thread reserves a fixed stack, because a .NET stack
cannot grow the way a Go stack does. The reserve is 256 MiB, or 16 MiB for a goroutine the converter proves cannot
recurse ([how](ConversionStrategies.md#goroutines)). `main` runs on a thread that reserves 1 GiB, Go's own limit,
and the settings below do not change it (under the M:N scheduler they can; see below). It is address space, not memory, but it is what a thread start pays for:
on `win-x64`, parking 100,000 goroutines at once took roughly five times as long with the 256 MiB reserve as with
16 MiB. On `linux-x64`, at 10,000 goroutines, the reserve made no measurable difference, and a kernel limit on
memory mappings, not the reserve, stopped thread creation at around 16,000.

`GO2CS_GOROUTINE_STACK` sets the 256 MiB reserve and `GO2CS_GOROUTINE_BOUNDED_STACK` the 16 MiB one, as a byte
count with an optional `KiB`, `MiB` or `GiB` suffix; `0` takes .NET's default thread stack. Lower the first only
for a program that starts many goroutines at once and never recurses deeply in one: recursion past the reserve ends
the process with no panic and no deferred calls ([Limitations](Limitations.md)).

Under the experimental M:N scheduler ([Known issues](KnownIssues.md#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them)),
goroutines built with twins, and `main`, run on carrier threads instead: one per `GOMAXPROCS`, plus one beside each step
that runs long and one for each carrier blocked in a call, so from a little over `GOMAXPROCS` to about twice it. Any
carrier may run `main`, so each reserves 1 GiB, or the goroutine reserve when that is larger. A set
`GO2CS_GOROUTINE_STACK` sizes the carriers instead, lower or higher, never below 1 MiB, and then bounds `main`'s
recursion too. Set it on a host that charges each thread's full reserve to a commit limit, such as linux with
`vm.overcommit_memory=2`.
<!-- Source: src/core/golib/runtime/GoScheduler.cs, DefaultCarrierStackSize and CarrierStackSizeFor (M:N row 4, P3 and
     COORD 2026-11-24). The carrier count: MnMixedStorm (MN_STORM_N=1000) on R-LAPTOP, 16 Ps, the scheduler's READING
     peak-carriers=17-32 over nine runs at the row 4 tip 2d2c52a70f. -->

<!-- Source: BOARD, R's 1.26.10.2 seat #3 row (2026-10-27), ParkStorm, Release, one run at a time. win-x64 (R-LAPTOP,
     16 hardware threads), N=100,000, time to park / private MB: 256 MiB 361 s / 5,900; 16 MiB 70 s / 5,650 (1 MiB
     67 s, 4 MiB 66 s, 64 MiB 86 s). linux-x64 (WSL Ubuntu 22.04, 10 cores): N=10,000 parks in 5.7 s (default) /
     6.4 s (16 MiB); N=20,000 stops at about 16,200 threads at both reserves (vm.max_map_count 65,530). The variables
     and their syntax: src/core/golib/runtime/Goroutine.cs, ResolveStackReserve and BoundedReserve. -->

### Checking writes through string data

`GO2CS_CHECK_STRING_WRITES=1` turns on a diagnostic for converted code that writes through `unsafe.StringData`'s
pointer into a string literal or a one-byte string. Go faults on that write; by default go2cs lets it change every
string sharing those bytes ([Limitations](Limitations.md)). With the check on, the write lands in a private copy and
the program panics by name at the next read through the pointer or the next `unsafe.StringData` over that string.

The switch is read once, at start-up. Off, the default, it costs nothing: no literal is recorded and
`unsafe.StringData` makes no lookup. On, each string literal is recorded the first time the program uses it, and
each `unsafe.StringData` looks its string up. On `linux-x64`, a program using 50,000 distinct literals read these
medians over seven runs:

| | Off (the default) | On |
|:--|--:|--:|
| First use of the 50,000 literals | 32 ms | 43 ms |
| Gen-2 garbage collection pause | 3.4 ms | 6.0 ms |
| Gen-0 garbage collection pause | 0.65 ms | 1.9 ms |
| `unsafe.StringData` of a literal | 19 ns | 38 ns |
| `unsafe.StringData` of a heap string | 20 ns | 26 ns |

Turn it on to debug, not in production.

<!-- Source: P5's D5 seat, 2026-11-24 (owner ruling via COORD 20261124T133212Z: an opt-in diagnostic, zero work when
     off). Bench: 50,000 distinct C# literals converted through StringLiteralCache, then 30 forced blocking gen-2
     collections and 20 M small allocations; 20 M StringData calls each on a heap string and on one literal; Release,
     linux box, seven interleaved runs per arm. Medians [min-max], master golib b2c9435159 / the seat with the switch
     off / on: first use 34.1 [25.8-39.8] / 31.8 [26.0-34.2] / 42.6 [34.3-47.4] ms; gen-2 pause 3.50 [2.76-3.66] /
     3.44 [2.69-3.77] / 6.04 [5.02-6.45] ms; gen-0 pause 708 [643-746] / 646 [555-740] / 1,929 [1,804-2,646] us;
     StringData literal 18.5 [16.0-21.4] / 18.6 [15.4-20.1] / 38.3 [33.7-41.5] ns; heap 20.0 [18.2-22.6] / 19.9
     [16.2-20.7] / 26.3 [23.5-31.5] ns. The switch: src/core/golib/ReadOnlyStringBacking.cs, Enabled. -->

### Deadlock detection

A converted program reports Go's `all goroutines are asleep - deadlock!` when every goroutine is blocked on a
channel, a `select`, a `sync.WaitGroup`, a `sync.Cond` or a `sync.RWMutex` and nothing else can wake one
([Limitations](Limitations.md)). It is on by default. `GO2CS_DEADLOCK=0` turns it off, and a deadlock then hangs.

`GO2CS_DEADLOCK_GRACE_MS` sets how long every goroutine must stay blocked, with nothing waking, before the report:
1000 milliseconds by default. A smaller value reports sooner. A larger one gives more room to a thread your own C#
code starts, which golib cannot see until its first send ([Limitations](Limitations.md)).

Detection costs nothing measurable. A background thread wakes every 100 ms and reads one counter, and looks at the
goroutines only after nothing has woken one for the whole grace period. Every wake of a blocked goroutine and every
`go` statement add one to that counter. On `win-x64`, a channel round trip between two goroutines took 0.89-0.98 µs
without the detector, 0.88-1.04 µs with it, and 0.87-0.99 µs with `GO2CS_DEADLOCK=0`.

<!-- Source: G's deadlock seat, 2026-12-01 (owner D4: on by default, GO2CS_DEADLOCK=0 the switch). Bench: two
     goroutines ping-pong 200,000 values over unbuffered channels, then 20,000 `go wg.Done()`; Release JIT, the last
     three of five repetitions in each of three interleaved runs per arm, on G-LAPTOP (Windows 11, otherwise idle).
     Round trip / go+exit, per run min-max: master golib (g-cga tree, golib = 4e3850f0b8) 887-983 / 633-704 ns;
     detection on 881-1039 / 565-745 ns; GO2CS_DEADLOCK=0 870-990 / 617-747 ns. The variables:
     src/core/golib/runtime/Goroutine.Deadlock.cs:161
     `if (!DeadlockDetectionEnabled(Environment.GetEnvironmentVariable("GO2CS_DEADLOCK"), GoScheduler.Enabled, goProgram))`
     and :134 `private const int MonitorTickMilliseconds = 100;`. -->

### Options that do not change run-time cost

| Option | Why it is not a tuning option |
|:--|:--|
| `-var`, `-uco`, `-indent`, `-comments`, `-provenance`, `-license`, `-tree`, `-trimpath` | Change how the emitted C# reads or what metadata it carries; the program does the same work. |
| `-goroot`, `-gopath`, `-go2cspath`, `-stdlib`, `-recurse`, `-csproj`, `-tags`, `-platforms`, `-cgo` | Choose which Go code is converted and for which platforms, not how it runs. |
| `-debug`, `-convert-timeout`, `-allow-stale-converter`, `-platform-census`, `-platform-stage`, `-ref-census`, `-version`, `-nuget-map`, `-nuget-map-*`, `-module-*`, `-probe-cache`, `-warn` | Govern the conversion itself, or run an analysis that emits no C#. |
| `-stack-append` | Makes `cap()` after an `append` read as Go's, where Go gives a slice that does not escape a stack buffer. The buffer is a heap array in the converted program, so the program's speed and allocations do not change ([Known issues](KnownIssues.md#by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go)). |
| `-inline-arrays` | Chooses which structs hold their arrays inline, so a struct read from native memory has Go's layout. It is about correctness over native memory, and its run-time cost is not measured. |
| `-dual-recv`, `-dual-recv-params` | Experimental, for converter development, and off by default: eligible pointer-receiver methods also emit a form that takes the receiver by reference. Their output is not validated, and their run-time cost is not measured. |
| `-tests`, `-test-*` | Converted test hosts only; `-test-tiered` is covered [above](#net-runtime-settings). |
| `GOGC`, `GOMEMLIMIT` | Read and reported, but .NET's collector does not follow them ([Limitations](Limitations.md)). |
| `GO2CS_GC_PAUSE_HISTORY=0` | Changes what `runtime` reports about garbage collection, not how the program runs. |
| golib's `FieldViewCache.Disabled` | A switch for one test, which checks that `&s.f` stays one pointer as it does in Go. Setting it breaks that. |
