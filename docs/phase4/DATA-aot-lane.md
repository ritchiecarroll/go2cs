# DATA: Native AOT build time and run time (i9 lane)

> **A point-in-time record.** The i9's standing AOT lane, opened by COORD 2026-11-28T14:59:30Z (owner-approved):
> make a Native AOT publish of a converted program build in well under the 7.2 h R measured for the TypeScript
> `checkdemo`, and run near the JIT. Measurement first: nothing here lands on master. Every time below is the i9's,
> and by the i9's box rule it stays in this record and BOARD rows; a number meant for a public repo is measured
> again on another box (COORD 2026-11-28T15:03:42Z).

## 1. How every number here is taken

- **Tree.** go2cs master `4a56f17a3a` (train 18), used as `go2csPath`. The program is the Performance suite's
  committed `PerfString` (its `.cs` as committed, not reconverted), copied to a work folder with a
  `Directory.Build.props` that binds `go2csPath` to that tree, and the suite's own `Directory.Build.targets`
  (the `PerfAot` gate: `PublishAot`, partial trim, self-contained, `win-x64`).
- **Toolchain.** .NET SDK 10.0.404 (runtime 10.0.15), ILCompiler 10.0.15 from a package cache on the work drive,
  Go 1.26.11, MSVC `link.exe` 14.44 found through `vswhere`.
- **Box.** i9: 16 cores / 24 threads, 64 GB. Every process runs under a 4-core affinity mask (the box's launch
  wrapper); ILC runs at its default parallelism inside it.
- **One publish.** `dotnet publish <proj> -c Release -p:PerfAot=true -o <run>/publish <lever>`, from an `obj` and
  `bin` deleted before each run, so no run reuses another's ILC output. A wrapper samples, once a second, every
  `ilc.exe` whose path is under the lane's package cache: the ILC window (first to last second it is seen), its
  CPU time and its peak working set. The `.ilc.rsp` is kept from the baseline repeat onward.
- **Correctness gate.** Native Go's stdout, with the `elapsed_ns:` line removed, hashes (SHA-256, first 16 hex)
  to `25e3627d42d0fec6` (`checksum: 594566659`). Every AOT executable below printed the same hash with exit 0.
  No time is quoted for an executable that does not.
- **Run time is not measured in this section.** The executables ran under a PowerShell pipe, which is not the
  suite runner's launch (DATA-pgo-window-inline section 1 shows the launch moves PerfString's time).

## 2. Build-time levers on PerfString

| Arm | Folding (rsp) | Publish | ILC wall | ILC CPU | ILC peak WS | Executable |
|:--|:--|--:|--:|--:|--:|--:|
| baseline (SDK defaults, partial trim) | generic | 648 s | 592 s | 730 s | 7.6 GB | 129.4 MB |
| baseline, repeat | generic (read) | 604 s | 560 s | 697 s | 7.1 GB | 129.4 MB |
| `IlcFoldIdenticalMethodBodies=false` | none | 191 s | 139 s | 293 s | 8.3 GB | 144.7 MB |
| `TrimMode=full` | generic (read) | 527 s | 481 s | 595 s | 5.8 GB | 98.8 MB |
| fold off + `IlcGenerateMstatFile` + `IlcGenerateDgmlFile` | none | 222 s | 170 s | 331 s | 9.3 GB | 144.7 MB |
| fold off + `OptimizationPreference=Size` | none | 191 s | 139 s | 290 s | 8.4 GB | 126.7 MB |
| fold off + `OptimizationPreference=Speed` | none | 191 s | 140 s | 301 s | 8.5 GB | 149.4 MB |
| fold off + `TrimMode=full` | none | 160 s | 111 s | 236 s | 7.0 GB | 112.1 MB |
| fold off + `StackTraceSupport=false` | **all** (targets) | 537 s | 491 s | 631 s | 7.1 GB | 123.5 MB |
| fold off + `InvariantGlobalization=true` | none (read) | 271 s | 137 s | 289 s | 8.7 GB | 144.5 MB |
| fold off + `IlcInstructionSet=native` | none (read) | 273 s | 136 s | 288 s | 8.4 GB | 144.9 MB |

Readings:

1. **Folding is the lever.** ILC 560-592 s with `generic` against 139 s with `none`: 4.0-4.3x on ILC and 3.2-3.4x
   on the whole publish, for +12% executable and +9-17% ILC memory. With folding on, ILC keeps about 1.2 of its
   4 cores busy; with it off, about 2.1. The same shape as Tuning.md's rows (PerfStartup 4.5x, parsedemo 4.6x).
2. **A full trim is the second lever, and PerfString runs under it.** On top of fold-off it takes ILC from 139 s
   to 111 s (-20%), the executable from 144.7 to 112.1 MB (-23%), ILC memory -17%. With folding on, 560-592 s to
   481 s (-14 to -19%) and 98.8 MB. The output is unchanged in both arms. Whether a full trim is safe in general
   is PLAN-golib-full-trim's question, not answered here: PerfString uses fmt and time only.
3. **`OptimizationPreference` moves size, not build time**: Size -12% executable, Speed +3%, ILC within 1 s.
4. **`InvariantGlobalization` and `IlcInstructionSet=native` move nothing** in ILC time or size. (Both publishes
   took about 80 s longer outside ILC; not rooted, and the baseline repeat after them did not show it.)
5. **`StackTraceSupport=false` is not a one-axis arm.** The targets (Microsoft.NETCore.Native.targets:227) select
   `--methodbodyfolding:all` whenever it is false, over an explicit `IlcFoldIdenticalMethodBodies=false`. So that
   row reads folding `all` without stack-trace data: 491 s, between `none` and `generic`, and the smallest
   partial-trim executable (123.5 MB).
6. **The size and graph dumps cost 31 s and 1 GB** of ILC on their own.

### How the targets choose folding (ILCompiler 10.0.15)

`Microsoft.NETCore.Native.targets` lines 227-229: `all` when `IlcFoldIdenticalMethodBodies` is `true` or
`StackTraceSupport` is `false`; otherwise `generic` unless `IlcFoldIdenticalMethodBodies` is `false` or
`IlcMultiModule` is `true`; `none` when nothing was chosen or the build is not optimized. Line 272 passes it as
`--methodbodyfolding:<value>`.

## 3. What this predicts for checkdemo

R's 7.2 h publish (COORD 2026-11-28T15:45:58Z): `dotnet publish checkdemo.csproj -c Release -r win-x64
-p:PublishAot=true -p:GoTargetOS=windows -p:UseSharedCompilation=false -nodeReuse:false -p:TrimMode=full
-p:NativeDebugSymbols=false`, ILCompiler 10.0.11, with `IlcFoldIdenticalMethodBodies` set nowhere, so `generic`
by the rule above (derived, not read: its `.ilc.rsp` was purged). That is the same folding value as this
record's full-trim arm with folding on, so the PerfString ratio for full trim, fold on to fold off, 481 s to
111 s (4.3x on ILC), is the prediction to test there: about 1.7 h of ILC if checkdemo scales as PerfString does.
It is a prediction, not a measurement; checkdemo is announced before it is published.

### Two more arms (same method)

| Arm | Folding | Publish | ILC wall | ILC CPU | ILC peak WS | Executable |
|:--|:--|--:|--:|--:|--:|--:|
| fold off + `NativeDebugSymbols=false` | none | 174 s | 128 s | 269 s | 6.9 GB | 144.7 MB |
| fold off + `TrimMode=full` + mstat (repeat of the full-trim arm) | none | 161 s | 112 s | 238 s | 7.4 GB | 112.1 MB |

Without the native symbol file (616 MB of PDB per publish here) ILC takes 8% less time and 17% less memory; the
executable is the same size.

## 4. Where the work goes: the size breakdown

Read from ILC's `.mstat` with a small reader over `System.Reflection.Metadata` (the file is an ECMA assembly whose
`<Module>` methods list, as IL, `ldtoken` targets followed by sizes; its version reads 2.2). Fold off, so every method
body is counted, not folded.

| | Partial trim | Full trim |
|:--|--:|--:|
| Compiled methods | 666,295 | 516,365 |
| Method code | 71.2 MB | 56.9 MB |
| golib's methods | 517,202 (51.1 MB) | 407,290 (41.2 MB) |
| `ж<T>`: methods, distinct `T` | 207,253 over 5,630 | 175,431 over 5,568 |

The per-type golib generics after `ж<T>`, partial trim: `FieldRefBox<T>` 54,556 methods over 1,029 struct types,
`FieldRefFunc` 51,057 over 5,673 instantiations, `FieldPtrFunc` 30,920, `NativeBox` 28,974, `slice<T>` 20,915,
`StandardBox` 17,493, `array<T>` 15,533; and 31,549 compiler-generated `DynamicInvoke` stubs (3.4 MB). Grouped by the
package of `T`, `go.runtime`'s own types carry 76,080 of the `ж<T>` methods. PerfString itself uses fmt and time.

A full trim takes 22% of the methods away and leaves the per-type fan-out almost whole (5,630 to 5,568 distinct `T`).

## 5. Why a full trim cannot remove it

Read from ILC's scan graph (`IlcGenerateDgmlFile`, fold off, full trim: 4,933,649 nodes, 6,083,784 links), as the
shortest chain from a root to `ж<go.runtime.mheap>`:

1. startup, then PerfString's module constructor, then the runtime init hook, then `go.runtime`'s module constructor;
2. which calls `go.runtime_package.ᴛRegisterGoTypes()`, whose `[DynamicDependency]` list makes
   `mheap.IGoTypeOpsSource.get_TypeOps()` reflectable;
3. a reflection-invocable instance member makes ILC treat the boxed `mheap` as constructed;
4. a constructed type's `object.ToString()` override is kept, and its `[DynamicDependency]` list names every Go
   method of `mheap` (for example `runtimeᴛmheap.scavengeAll(ж<mheap>)`);
5. each of those is reflectable, which keeps `ж<mheap>` with its metadata, its fields and its methods, and through
   them `FieldRefBox`, `FieldRefFunc` and the rest over `mheap`.

Two generated keep-alives compose:

- **The trimming registry** (go2cs-gen `TypeGenerator.EmitGoTypeRegistrations`, PLAN-golib-full-trim stage 2): one
  module initializer per package class carrying `[DynamicDependency(GoTypeRegistry.StructMembers or WrapperMembers,
  typeof(T))]` for every Go type the generator generated for. `StructMembers` includes instance properties and
  `Interfaces`.
- **The method-set keep** (go2cs-gen `MethodSetKeep.OnToString`): a `[DynamicDependency]` per Go method on the type's
  generated `ToString` override. Its premise, "a type never boxed costs nothing", holds; the registry boxes every
  registered type.

So the registry that keeps a full trim correct also keeps every type of every imported package, with all of its
methods. Reachability is "the package is imported", not "the type is used". This is the generic-instantiation
blowup on PerfString. How much ILC time and size would go if registration followed use is not measured.

## 6. Run time on PerfString: the gap is dynamic PGO

Every time in this section is taken by a launcher that starts each executable as PerformanceRunner does (a .NET
`Process` with stdout redirected to a pipe the parent reads), arms alternated round-robin, 2 discarded warmups, median of
21 runs (11 for the knob arms), under the same 4-core mask. Each run's stdout (elapsed line removed) hashed to native Go's
`25e3627d42d0fec6`. The JIT build is PerfString's own project built Release (`CallCountingDelayMs` 0).

| Arm | Median | vs JIT |
|:--|--:|--:|
| native Go | 65.7 ms | |
| JIT | 198.7 ms | 1.00 |
| JIT, `DOTNET_TieredPGO=0` | 960.9 ms | 4.84 |
| JIT, `DOTNET_TieredCompilation=0` | 984 ms | 5.05 |
| AOT: folding generic or none, partial or full trim (four images) | 843-869 ms | 4.24-4.37 |

Native AOT runs as the JIT does without dynamic PGO, within 10%. The build levers of section 2 do not move run time.

**What does not close it.** With PGO on, turning off any one consumer changes nothing (1.01-1.02x):
`JitEnableGuardedDevirtualization`, `JitDelegateProfiling`, `JitVTableProfiling`, `JitProfileCasts`,
`JitInlinePolicyProfile`. With PGO off, nothing brings it back: `JitExtDefaultPolicyMaxIL` 0x100 and 0x200 (with
`JitExtDefaultPolicyMaxBB` 0x20), `JitSynthesizeCounts` 1, 2 and 3 (941-991 ms). On-stack replacement off with PGO on reads
1300 ms.

**What the profile buys** (`DOTNET_JitDisasm=run` on the release runtime): with PGO, `run`'s OSR body is "optimized using
Synthesized PGO", 4,924 bytes, 243 inlinees (90 with PGO data). Without, 1,196 bytes and 42 inlinees, and the loop calls
`slice<byte>.get_Item(Range)` (`buf[:0]`) and the private `slice<byte>.Append(ref, ReadOnlySpan<byte>, bool)` on every
iteration. `Append`'s body carries the zero-size, nil, native-backing and growth arms, so no static heuristic inlines it.

### Lever (a): an inline fast path in golib (measurement build, not landed)

In a detached worktree of master, `slice.cs` only: the public `Append(in slice<T>, params ReadOnlySpan<T>)` gains an
`AggressiveInlining` fast path for a managed backing, within capacity, with at least one element (one element stored
directly, more span-copied, the unchecked window constructor); every other case calls the existing private static body.
The `[Range]` getter and `Reslice` are marked `AggressiveInlining` (`Window` already splits its rare arms into the
static `WindowRare`).

| Arm | Master golib | Fast path | Change |
|:--|--:|--:|--:|
| JIT | 195.4 ms | 164.7 ms | -16% |
| JIT, `TieredPGO=0` | 963.2 ms | 822.5 ms | -15% |
| AOT (fold off) | 845.6 ms | 670.2 ms | -21% |

The JIT with PGO does not regress; it gains. Without a profile, the loop no longer calls `Append` or the reslice; what
it still does each iteration is the `string(buf)` allocation and copy. The rest of the gap (670 against 165 ms) is not
calls.

### Lever (b): static PGO

Tool: `dotnet-pgo` 10.0.15-servicing.26529.108 (Microsoft, MIT), from Microsoft's public `dotnet10-transport` feed on
`pkgs.dev.azure.com/dnceng`, built from the same commit as this box's runtime and ILCompiler 10.0.15 (`8e0f8ed231`);
package SHA-256 `d7e2ef94613f31b6e1739a7a9256341ba6aa5c60b59decac249b7e8c089c76a9`, installed as a tool in a local
folder on the work drive with a single-source package configuration. Installed on the owner's yes (COORD
2026-11-28T16:57:24Z, and again in the i9's own session).

A trace of the JIT build (`dotnet-trace`, providers `Microsoft-Windows-DotNETRuntime:0x1F000080018:5`, with
`TieredPGO=1`, `ReadyToRun=0`, `TieredPGO_InstrumentOnlyHotCode=0`) gives a `.mibc` with 2,436 instrumented methods,
`run` and the hot golib helpers among them. Passed to ILC as a `MibcFile` item (the `.ilc.rsp` carries `--mibc:`):

| Arm (fold off, master golib) | Median |
|:--|--:|
| AOT, no profile | 846-864 ms |
| AOT + the recorded profile | 895-898 ms |
| AOT + a profile recorded with OSR off (the whole loop instrumented) | 896 ms |
| AOT + `IlcPgoOptimize=true` | 866 ms (no-op: the runtime pack ships no profile, and no `--mibc` is passed) |

ILC reads the profile (`run` compiles "optimized using Synthesized PGO", 11 inlinees with PGO data) and still calls
`Append` and the reslice. On this program static PGO does not close the gap and costs about 5%.

## 7. The registry A/B: keying registration to a boxed type (finding 6)

Section 5's chain begins at the trimming registry. The experiment closes that one door and keeps everything else.

- **Arm.** A detached worktree of master `4a56f17a3a`, go2cs-gen `TypeGenerator.cs` only, nothing pushed. For a struct
  whose generated source has exactly one `ToString` override, its
  `[DynamicDependency(GoTypeRegistry.<members>, typeof(T))]` moves from the package's module initializer onto that
  override. Native AOT keeps an override only when `T` is constructed. Interfaces, pointer classes and structs with no
  such override stay in the module initializer. `MethodSetKeep` is unchanged.
- **Control.** The same programs built against master's generator.
- **Method.** As in section 1: fold off, ILCompiler 10.0.15, 4-core mask.

| Program, arm | ILC wall, control -> arm | Peak WS, control -> arm | Exe, control -> arm | stdout |
|:--|--:|--:|--:|:--|
| AotReflectGaps, partial trim | 140.2 -> 139.0 s | 8.6 -> 8.8 GB | 145.12 -> 145.13 MB | = native Go |
| AotReflectGaps, full trim | 111.5 -> 111.2 s | 6.7 -> 6.5 GB | 112.42 -> 111.33 MB | = native Go |
| PerfString, partial trim | 139 -> 138 s | | 144.73 -> 144.74 MB | = native Go |
| PerfString, full trim (mstat) | 112.3 -> 111.2 s | | 112.09 -> 111.00 MB | = native Go |

AotReflectGaps is the behavioral program written for golib's Native AOT reflect gaps. It covers:
- the type operations of a type no code names;
- `Method(i).Type`;
- an interface method's func type;
- a struct reached only through a nil pointer.

Its native stdout hash `cc59601073910b60` is matched by all four arms, so no reflect or fmt answer changed under either
trim.

PerfString, full trim, read from the mstat:
- compiled methods: 516,365 -> 511,107 (-1.0%);
- `ж<T>`: 5,568 -> 5,515 distinct `T`;
- golib: 407,290 -> 403,207 methods.

**Reading.** Section 5's chain is real but not exclusive. With the registry door closed, other roots still keep nearly
every type of every imported package. The candidates are not separated by measurement:
- the `ToString` keep of a type boxed for another reason;
- method-set and zero-factory registration;
- the generic golib helpers that name `T`.

The next measurement is the same scan-graph trace (section 5) on the arm's build, to name the next root, before any
design goes to the generator's owner.

## 8. OptimizationPreference at run time, and the box's GOMAXPROCS

**OptimizationPreference** (the owner asked for speed over size, 2026-11-28). PerfString AOT, fold off, timed by the
section 6 launcher: 2 warm-ups, median of 21 runs. Every run's stdout matched native Go.

| Arm | Median |
|:--|--:|
| no preference | 848 ms |
| `OptimizationPreference=Speed` | 858 ms |
| `OptimizationPreference=Size` | 870 ms |
| folding generic, no preference | 859 ms |

Neither preference moves run time on this program; the spread is under 3%. Section 2 already showed build time equal
across the three. `Speed` costs about 3% of executable size. On this evidence the setting is a no-op for PerfString's
run time, so the owner's speed preference costs only that 3% here. A program whose hot path is not slice and string
helpers could differ; none has been measured.

**GOMAXPROCS.** This box's environment script exports `GOMAXPROCS=4`, matching its 4-core affinity mask. Most
scripts in this record source it. A Go program with an explicit `GOMAXPROCS` turns off Go 1.25+'s automatic GOMAXPROCS
update. Measured with native `go test -run '^TestGOMAXPROCSUpdate$' runtime` (go1.26.11 windows/amd64, alone, under the
same mask):
- `GOMAXPROCS=4` exported: FAIL in 10.83 s (`waitForMaxProcsChange` gives up);
- `GOMAXPROCS` unset: PASS in 1.81 s.

So the train-19 runtime page's fail/fail on that test was the box's environment, not the mask. A re-sweep with the
variable unset read pass/pass (`claude/i9-t19-proof-pages`).

For this record: PerfString and PerfAotIter run one goroutine, and no time here is expected to depend on the setting.
That expectation is not measured. A re-measurement on another box should export `GOMAXPROCS=4` as this one did, or
state that it did not.

## 9. The landed slice fast path: size, publish time, and NoInlining on the private body (P3's nits 2 and 3)

Lever (a) landed in train 20 (`4431654999`, with its test row `d0fce3a651`). P3's review asked for two readings in this
record:
- nit 3: one AOT size and publish-time reading, before and after;
- nit 2: whether the private `Append` body wants `[MethodImpl(NoInlining)]`, as `WindowRare` has. P3's concern: with a
  trusted profile, the JIT may inline the private body beside the forced arm at a hot site.

**Method.** Three detached worktrees of master `f015f9e960` that differ in golib `slice.cs` only:
- *before*: `4431654999`'s three `slice.cs` hunks reverse-applied (22 lines out);
- *after*: master as is;
- *noinl*: master plus one `[MethodImpl(MethodImplOptions.NoInlining)]` on the private
  `Append(in slice<T>, ReadOnlySpan<T>, bool)`.

PerfString is master's committed program, not reconverted. Each arm gets a JIT Release build and a Native AOT publish,
with fold off read back as `--methodbodyfolding:none` from each `.ilc.rsp` and the publish wrapper of section 1. Run time
is taken by the section 6 launcher: 2 or 3 warm-ups, 21 or 41 runs, arms alternated, native Go built from the same
tree. Every run of every arm printed native Go's `25e3627d42d0fec6`.

| Arm | Publish wall | ILC window | ILC peak WS | Exe | AOT run (2 launches) |
|:--|--:|--:|--:|--:|--:|
| before | 186.9 s | 136.1 s | 8,497 MB | 145,835,520 B | 868.1, 871.0 ms |
| after | 185.0 s | 134.7 s | 8,481 MB | 146,142,720 B | 668.0, 675.9 ms |
| noinl | 184.6 s | 136.7 s | 8,531 MB | 146,142,720 B | 674.8, 676.8 ms |

**Nit 3, size and publish time.** The fast path, inlined at every append site of every assembly in the closure, adds
307,200 bytes, which is +0.21%. ILC time and memory do not move outside one run's noise. Run time under AOT: -23%
(868 to 668 ms), reproduced in a second launch (871 to 676 ms). That agrees with section 6's -21%, measured on
master `4a56f17a3a`.

**Nit 2, NoInlining on the private body: no effect, not added.**
- AOT: no run-time difference (668.0 against 674.8 ms, and 675.9 against 676.8 ms) and an executable of the same byte count
  (contents not compared).
- JIT: three launches, after against noinl: 173.3 / 163.0 ms (21 runs); 160.6 / 160.9 ms (41 runs); 161.8 / 161.0 ms
  (41 runs); and 165.8 / 165.6 ms (21 runs) under the first launch's exact environment.

With the fast-path arm forced inline, the JIT does not inline the private body at PerfString's hot site with or without
the attribute. The first launch's 10 ms gap did not reproduce. Nothing here argues for the attribute; it would be a
guard against a case this program does not show.

**Not resolved: the JIT *before* arm is unstable.** Its first launch read 193.2 ms (21 runs, 186.8-212.6), close to
section 6's 195 ms for master golib at `4a56f17a3a`. Four later launches, over the same binaries, read 319.6-322.7 ms,
each tight (313-360 ms apart from two single runs near 600 ms). These were:
- two of 41 runs, in two arm orders;
- two of 21 runs, one with `GOMAXPROCS=4` against unset;
- one under the first launch's exact environment.

What was ruled out:
- the binaries: no file was rewritten after the first launch;
- `GOMAXPROCS`: no effect on either arm;
- the box: idle, and the AOT arms reproduced to 1%.

This arm is the one whose hot calls depend on dynamic PGO inlining the private `Append` body (section 6). So a
timing-dependent tier-up is the likely reading, but it is not measured. The after and noinl arms stay at 160-166 ms
throughout. So the fast path's JIT gain on PerfString is somewhere between -16% and -50%, depending on which *before*
reading stands. This record quotes neither as the figure, and section 6's -16% (one launch, `4a56f17a3a`) carries the
same caveat.

## 10. The scan-graph trace with the registry door closed: what still constructs `ж<T>`

Section 7's next step: the same scan-graph dump as section 5, on the registry experiment's build.
- **Builds.** Control: section 5's own graph (master `4a56f17a3a`, PerfString, fold off, full trim, dgml on). Experiment:
  the same publish against section 7's generator change (registration on the `ToString` override).
- **Experiment publish.** 190.6 s, ILC 133 s, 7.5 GB, 110,996,992 bytes (section 7's full-trim arm, 111.00 MB).
  Its stdout hashes to native Go's `25e3627d42d0fec6`.
- **Graphs.** Control 4,933,649 nodes and 6,083,784 links; experiment 4,882,582 and 6,022,418.

**Counting.** A `ж<T>` type node that ILC marks *constructed* is counted once per distinct `T`. The count is taken from
the graph's own labels, not the mstat:
- the control holds 1,312 such `T`, and the experiment 1,301;
- every one of them is also a *with metadata* node, so in this build every `ж<T>` that carries metadata is constructed.

Section 4's 5,568 distinct `T` is a different count: the mstat's compiled `ж<T>` methods, over generic and
canonical forms. The two numbers are not comparable.

**Attribution.** For each constructed `ж<T>`, the tool takes the shortest chain back to a node with no incoming edge.
On that chain it finds the node nearest the type whose label does not name golib's assembly (`dgmlwhy origin`), and
buckets the types by it. Control of the tool: `ж<mheap>` alone lands where a hand-read `why` chain ends, in
`go.runtime`'s static constructor.

| Nearest site on the shortest keep chain | Control | Experiment |
|:--|--:|--:|
| `GoTypeRegistry.RegisterGolibTypes()`'s `[DynamicDependency]` list (golib's own registry) | 535 | 561 |
| `go.runtime`'s static constructor (a `StaticBox<T>` per package-level variable, e.g. `mheap_`) | 33 | 70 |
| `unsafe.Pointer.To<T>` / `FromPinnedBox<T>` reflectable methods | 18 | 28 |
| `fmt`'s `RegisterEscapingContainers` | 5 | 23 |
| everything else, no bucket over 21 | 721 | 619 |

`StaticBox<T>` is constructed for 122 distinct `T` in both graphs, and every one of them also has `ж<T>` constructed.

**Reading.** Closing the generator's per-package registration moves its types onto other chains rather than freeing
them, mostly onto golib's own registry list and the runtime's static constructor. So the per-type fan-out has at least
three keep roots:
- the generator registry (section 5);
- golib's own registry list;
- package-level variables boxed at static-constructor time (any program runs `go.runtime`'s).

A shortest chain is one keep path per type, not the only one. This table names where to try next. It does not show
that removing any one root frees a type. That design work is the trimmable go.* item, post-.5 by design
(COORD 2026-11-29T20:35:46Z).

Tool: `dgmlwhy`, a small reader over the scan dgml (`why`, `preds`, `find`, and `origin` added for this section, with
`re:` regex patterns). It lives in the lane's work folder, not in the repository.

## Amendment 2026-12-03: the measurement builds' diffs, saved

The detached worktrees that carried two of this record's measurement builds were never committed, so the record
depended on one box's working tree. Their diffs are now in `docs/phase4/data/aot-lane/`, as `git diff --full-index`
output against master `4a56f17a3a`. Each one applies cleanly to a clean checkout of that commit, and neither applies
reversed:
- `section-06a-slice-fastpath-measurement.patch`: section 6's lever (a), golib `slice.cs` only (the measurement form,
  not the landed `4431654999`);
- `section-07-registry-on-tostring.patch`: section 7's registry A/B arm, go2cs-gen `TypeGenerator.cs` only, also the
  experiment build of section 10.

## 11. The hot-helper survey: where AOT trails the JIT, and which gaps a golib fast path can close

Written 2026-12-03 from the lane's survey of 2026-11-29 (posted to COORD that day). Measurement only; no golib code was
seated from it. COORD ruled candidate A out of .5 (2026-11-29T23:45:37Z) and asked for this section.

**Method.**
- Tree: master `f015f9e960`, win-x64, the 4-core mask. Native Go, JIT and AOT are built from the same tree, AOT with
  folding off (read back).
- Timing: the section 6 launcher (stdout piped, arms alternated, 2 warm-ups), 11 runs for the gap table and 21 for
  the arm A/Bs.
- Every run of every arm printed native Go's stdout, with the `elapsed_ns:` line left out of the hash.
- 17 Performance-suite programs. PerfTlsHandshake is left out under the box's no-TLS rule.

**The AOT gap** (median ms), on the rows where AOT trails the JIT:

| Program | JIT | AOT | Gap |
|:--|--:|--:|--:|
| PerfString | 176 | 681 | +505 |
| PerfFieldView | 1,075 | 1,385 | +310 |
| PerfIfaceShellChurn | 638 | 823 | +185 |
| PerfStringMatch | 377 | 518 | +141 |
| PerfIfaceShell | 305 | 433 | +128 |
| PerfIface | 234 | 338 | +104 |
| PerfIfaceCall | 218 | 262 | +44 |
| PerfRefLower | 301 | 338 | +36 |
| PerfFib | 63 | 82 | +19 |

The rest are within 8% or AOT is faster: Map, Sort, Sieve, Channel, MatMul, StringView, DeferPanic, Startup.

**Disassembly.** Every `main_package` method, the JIT's final tier (dynamic PGO) against ILC's code, call targets
normalized (the JIT's indirection cell against AOT's direct call). For the eight rows after PerfString the table
lists the calls AOT makes that the JIT's final code does not.

| Candidate (golib unless said) | Where AOT calls it and the JIT does not | Measured AOT effect | Verdict |
|:--|:--|:--|:--|
| A. the comma-ok assertion entries `_<T>(object, ꟷ)` and `_<T>(object, out T)`: AOT runs the shared canonical body, so the `typeof(T)` tests in `AssertHit` do not fold | IfaceShell, IfaceShellChurn, Iface `run()` | Iface 335 -> 286 ms (-15%), Churn 801 -> 764 ms (-5%), Shell 417 -> 409 ms (-2%, noise); JIT unchanged on all three; executable slightly smaller | the one worth ruling (below) |
| M. map `TryGetValue`, the indexer getter, and `GoZero<T>` | StringMatch `run()` (`TryGetValue` x4, `GoZero` x4) | Map 106 -> 100 ms (-6%), StringMatch 520 -> 542 ms (+4%, worse) | no: a wash |
| PerfString's gap | section 6: the `string(buf)` allocation and copy | n/a | not a call, so no fast path |
| PerfFieldView's gap | `step()`: the field-view lookups (`get_ElementViews`, `viewOfSlow`, `nativeFieldView`) are called by both | n/a | not located by disassembly; needs a profile |
| interface dispatch (Iface, IfaceCall) | `Shape.Area` / `Perimeter` virtual under AOT; the JIT's guarded devirtualization from its profile | n/a | not golib: a profile or emission |
| RefLower (a conditional move), Fib | converted functions AOT does not inline; Fib shows no call difference | n/a | not golib: emission |

Each arm is one attribute set: `[MethodImpl(MethodImplOptions.AggressiveInlining)]` on the named members. Their diffs
against `f015f9e960` are `data/aot-lane/section-11-candidate-a-assert-entries-inline.patch` and
`data/aot-lane/section-11-candidate-m-map-gozero-inline.patch`. Each applies cleanly to a clean checkout of that
commit, and neither applies reversed.

**Candidate A's caveat.** The entries carry no `AggressiveInlining` on purpose. The comment beside `AssertHit` records
that inlining them made a micro-benchmark faster and TypeScript's `checkdemo` 12 s (17%) slower under the JIT (a split
measurement, 2026-11-21; ruled out at `29a075a00e`). The A/B above shows no JIT change on three Performance programs.
That does not refute a whole-program cost.

**Owed, post-.5 (COORD's ruling).** The whole-program arm: `checkdemo` under the JIT and under AOT, master against A.
It is the evidence the A decision waits on, and it is not measured here.

**Resolved, 2026-12-13: the whole-program arm.** Measured on the i9 lane after the owed arm was unblocked. Kept
beside the owed paragraph above, which stays as written.

- Tree: TypeScript `checkdemo`, converted at `c0e7e1b75b` (G's GO2CS2021 cure: `88a8e5dd5c` plus a converter-only fix,
  golib equal to master's). The conversion at `88a8e5dd5c` itself was refused by that false positive.
- Arms: M is `c0e7`; A is `c0e7` plus the two attributes of the candidate A patch above. Both were converted in fresh
  roots, and the 604 `.cs` are identical between them. A's `golib.dll` and executable differ from M's, so the variant
  built.
- Box: win-x64, the 4-core mask, `GOMAXPROCS=4`, go1.26.12. Health unchanged across every build and run.
- Timing: `bench_win.py` (the section 12 harness), 1 warm-up and 3 timed runs per bench, benches in ABBA order. Every
  output hashes equal to native Go's (check `3eb1134a0d5b`, startup `940d350f87fb`).

| Case | M | A | A against M | Note |
|:--|--:|--:|--:|:--|
| AOT `check` | 30.012 s | 29.812 s | -0.67% | both A runs beat both M runs; spreads M 0.13%, A 0.32% |
| AOT `startup` | 0.595 s | 0.570 s | -4.1% | M's spread 4.2% |
| JIT `check`, round 1 | 33.678 s | 34.342 s | +1.97% | M's spread 3.31% |
| JIT `check`, rounds 2 and 3 | 34.819 s | 34.551 s | -0.77% | M's spread 1.07%; per round -1.27% and -0.27% |
| AOT executable | 512,497,152 B | 512,638,464 B | +0.028% | ILC warnings identical |

*Amended 2026-12-14 (P3 read of the seat): the AOT `startup` row's -4.1% lies within M's own 4.2% spread. It is
within noise, not a gain; the row is kept as measured.*

The JIT repeat (rounds 2 and 3, M A A M each) was COORD's arm to resolve round 1, whose cost sat inside M's own spread.
Pooled over all 12 JIT benches, A reads +0.13% against M with M's spread 5.55%. That spread is drift between rounds
(round 1's M averaged 33.68 s, rounds 2 and 3's 34.82 s), and the ABBA order cancels it inside each round, so the
per-round reading is the valid one. **The JIT effect is zero within about 1% either way. The 2026-11-21 split
measurement (+17% under the JIT) is not reproduced.**

Predictions were written before each arm and scored as worded. For the whole-program arm, 6 of 8 were MET. Two were
MISSED: the round 1 JIT cost (+1.97%) fell just under the predicted 2 to 20%, and the executable grew by 0.028% where
it was predicted not to grow. For the JIT repeat, the falsifier of the predicted JIT cost (+0.5 to +2.5%) fired: A read
faster than M.

**Ruling (COORD, 2026-12-13): SEAT, for T36.** COORD's rule was met as written: JIT cost under 1%, M's spread under
1.5%, and the AOT direction held. Candidate A is cut as `claude/i9-candA-assert-inline` at `cdedf9e46e`: the two attributes on
`88a8e5dd5c`, plus the comment and four provenance re-cites they needed. The comment beside `AssertHit` now records which entries inline and why. Candidate M stays a wash.

**Reading.** No large, safe golib fast path remains after the slice one that landed (section 9). The two largest
gaps, String and FieldView, are not call-inlining misses. Interface dispatch is the JIT's profile, which is static
PGO's question (section 6, lever (b)), not golib's.

## 12. `checkdemo` with the landed defaults: the confirm arm, and its predictions scored as written

Measured 2026-12-03 (COORD's GO of that day). One Native AOT publish of TypeScript's `checkdemo` with the two landed
defaults (folding off, no native debug symbols), then run time against native Go and the JIT.

**Method.**
- Conversion: TypeScript at `ba29a56299`, converted `-recurse` by go2cs `199442ba5b` (139 of 143 packages; 4
  refused, as at the gate). The JIT build of that conversion failed at `199442ba5b` itself: CS8785, then CS0103, in
  every program package under a Go `internal/` directory. That is the InitImportsGenerator hint-name defect, fixed on
  `claude/i9-initimports-hint` (`2b33c89dcf`, go2cs-gen only, the converter unchanged). Every build below binds
  `go2csPath` to that seat tree, so the conversion stands and only the build moved.
- JIT: `dotnet build checkdemo.csproj -c Release -m:4`, rc 0, 0 errors.
- AOT: `dotnet publish checkdemo.csproj -c Release -r win-x64 -p:ArmAot=true -p:GoTargetOS=windows
  -p:UseSharedCompilation=false -nodeReuse:false -p:TrimMode=full -m:4 -p:IlcVerboseLogging=true`. `ArmAot` is a
  `PropertyGroup` in the converted root's `Directory.Build.targets` that sets `PublishAot=true` for `OutputType=Exe`
  only, placed BEFORE the `go.lib.aot.targets` import. This is equivalent to a project that sets `PublishAot` in its
  own csproj, and that is the case the defaults are written for (COORD-approved placement). A global
  `-p:PublishAot=true` would reach the netstandard2.0 analyzer project too (NETSDK1207). Evaluation was read before
  the publish: `checkdemo` resolves `PublishAot=true` and `IlcFoldIdenticalMethodBodies=false`, and `go2cs-gen`
  resolves `PublishAot=false`.
- Read back after the publish: the `.ilc.rsp` holds `--methodbodyfolding:none` and no `-g` line, and the publish has
  no native `checkdemo.pdb`. The wrapper's in-flight readback did not fire, because a `-recurse` root puts `obj`
  under `.artifacts\obj` and the wrapper searched only the project's own `obj`; its search now covers both. The
  defaults are proven by the file, not by the guard.
- Box: the 4-core mask, `GOMAXPROCS=4`, one heavy task at a time. Health (newest WHEA, newest crash event, boot) was
  unchanged across the publish and the runs.
- Run time: `bench_win.py`, the harness behind the 11-14 reading, with 1 warm-up and 3 timed runs per side, medians.
  `check` type-checks the 101-unit slice in one process; `startup` checks `good.ts`. Every run's stdout hashes equal
  to native Go's (check `3eb1134a0d5b`, startup `940d350f87fb`), with exit 0.

**The publish.**

| Publish | Before ILC | ILC wall | ILC CPU | ILC peak WS | ILC peak private | Executable |
|--:|--:|--:|--:|--:|--:|--:|
| 1,783 s (29.7 min) | 980 s | 742 s | 1,469 s | 25.29 GB | 25.85 GB | 481,022,976 bytes (481.0 MB) |

There are 196 managed `.pdb` files (38 MB) in the publish directory and no native symbol file. ILC is 42% of the
publish wall; the 980 s before it builds the converted closure under `-m:4`.

**Run time** (median wall / CPU, seconds):

| Case | Go | JIT | AOT | JIT / Go | AOT / Go | AOT / JIT |
|:--|--:|--:|--:|--:|--:|--:|
| `check` | 2.036 / 3.188 | 35.683 / 46.781 | 153.121 / 152.156 | 17.5x | 75.2x | **4.29x** |
| `startup` | 0.051 / 0.062 | 2.655 / 4.500 | 1.809 / 1.766 | 52.1x | 35.5x | 0.68x |

Spread of the three timed runs (max over min, wall): `check` Go 0.5%, JIT 5.1%, AOT 0.3%; `startup` Go 8.0% (50 to
54 ms), JIT 3.0%, AOT 0.9%.

**Predictions, as posted before the arm and scored as worded.** "MB" is decimal, as in DATA-ts-aot-b4.

| Prediction | Measured | Score |
|:--|:--|:--|
| ILC 9 to 20 min | 12.4 min | MET |
| ILC peak working set 22 to 34 GB | 25.29 GB | MET |
| executable 350 to 480 MB | 481.0 MB | MISSED, high, by 1.0 MB |
| whole publish under 60 min (point 25 to 40 min) | 29.7 min | MET, inside the point range |
| AOT / JIT run time 5.0 to 6.5x | 4.29x | MISSED, low |
| falsifier: ILC over 40 min or publish over 60 min | 12.4 min, 29.7 min | not tripped |
| falsifier: AOT / JIT under 4x | 4.29x | not tripped |
| output equal to native Go, or no time is quoted | equal on every run | held |

So fold-off carries to `checkdemo` at full trim on the current tree. The publish (29.7 min) meets the lane's under-1-h
build-time target on this box, against R's 7.2 h with folding `generic`.

**The 11-14 reading, recorded beside it (context, not a control).** On 2026-11-14 (20261114T223143Z) the same harness
read `checkdemo` AOT 55.8 s against JIT 57.5 s, about 1.0x. That tree was `651c4ad147` plus lever E v2, with partial
trim, folding on, and no affinity mask. The 5.0 to 6.5x prediction was anchored on R's laptop reading and ignored that
one. Between the two readings four things moved at once: the tree, the trim mode, folding, and the 4-core mask. So
this arm cannot say which of them took AOT from 55.8 s to 153.1 s while the JIT went from 57.5 s to 35.7 s. Section 2
found that folding moved no run time on PerfString.

**One unexplained shape, stated and not chased.** AOT's `check` CPU equals its wall (152.2 s over 153.1 s, ratio 0.99),
while the JIT's is 1.31x and native Go's 1.57x. Under AOT the run did almost no work off its main thread. That is
recorded, not explained.

**Where `PublishAot` is set matters.** `go.lib.aot.targets` reads `PublishAot` at import time for the fold default:
its `IlcFoldIdenticalMethodBodies` line is a property, so a `PublishAot` set after the import (for example, appended to
the end of `Directory.Build.targets`) skips that default. The no-symbols default is different. It is a target whose
condition reads `PublishAot` when the target runs, so by reading the file it still applies after a late
`PublishAot`. That half was read, not measured.

**Noted.** At the start of the runs one build process (`dotnet`) was alive on the box. It was not identified before
it exited, and the runs went ahead.

### Amendment 2026-12-04: a correction, and the mask is not the axis

**Correction to the 11-14 paragraph above.** The 11-14 image was built with `-p:TrimMode=full`, not partial trim (its
build line, COORD inbox 20261114T223108Z: `-p:ArmAot=true -p:TrimMode=full -p:NativeDebugSymbols=false`, affinity
0xF, SDK 10.0.403, ILCompiler 10.0.14). Its folding was the SDK default, `generic` (ILC took 2 h 22 m). So trim did
NOT move between the two readings. These did:
- the tree: `651c4ad147` plus lever E v2's golib, against `199442ba5b` plus the seat;
- folding: `generic` against `none`;
- ILCompiler: 10.0.14 against 10.0.15;
- the native Go of the comparison: 1.26.10 against 1.26.11.

The 11-14 post does not say whether its runs were masked. The paragraph's sentence naming four axes is superseded by
this list and the reading below.

**The mask, one axis (COORD's (a), 2026-12-03).** The kept 11-14 image was re-run, not rebuilt:
`keep-aot\checkdemo.exe`, sha256 `70417787592c…`, 576,976,384 bytes. It ran under the same 4-core mask and
`GOMAXPROCS=4`, through `bench_win.py` with 1 warm-up and 3 timed runs. Today's image ran next, in the same session,
as the control. Every output hashed equal to native Go's.

| Image | `check` wall / CPU | `startup` wall / CPU |
|:--|--:|--:|
| 11-14 (`70417787592c`), masked today | 54.93 s / 52.73 s | 0.871 s / 0.812 s |
| 11-14, as read on 11-14 | 55.80 s / 52.84 s | 0.866 s / 0.859 s |
| today (`8f918c6d3e02`), masked, same session | 153.45 s / 152.50 s | 1.797 s / 1.781 s |
| today, as read in phase C | 153.12 s / 152.16 s | 1.809 s / 1.766 s |

The three timed runs of each masked cell span under 1% (`check`) and under 6% (`startup`). Under the mask, the 11-14
image reads what it read on 11-14. **The mask does not explain the change.** AOT's `check` went from 55 s to 153 s, and
`startup` from 0.87 s to 1.80 s, inside the image: the tree, folding or ILCompiler.

The CPU-equals-wall shape is in the 11-14 image too (52.7 s over 54.9 s, 0.96), so it predates this tree and is not
what moved.

**Runtime configuration of the two builds** (read, for COORD's question on the CPU shape). Neither build sets a GC
mode: no `ServerGarbageCollector` or `ConcurrentGarbageCollection` setting in the JIT's `runtimeconfig.json` or among the
AOT `.ilc.rsp`'s `--runtimeknob` lines. Both run the workstation GC with its concurrent default. They differ here:
- the JIT runs tiered compilation (`TieredCompilation.CallCountingDelayMs=0`), so it has background compile work AOT
  does not have;
- the AOT image sets `ThreadPool.UseWindowsThreadPool=true`, `EventSource.IsSupported=false` and
  `IsDynamicCodeSupported=false`.

Nothing here explains the shape. It is recorded, and stays open.

### Amendment 2026-12-04: two more kept images, and folding is not the cost (COORD's (a2))

**The question.** Train 20 ships method-body folding OFF as the AOT default in .5. If folding off had cost `checkdemo`
the step from 55 s to 153 s, that would be a run-time price on the default. Two more kept images answer it. Neither was
rebuilt; each image's SHA-256 was asserted before it ran. Same harness as the mask arm: 4-core mask, `GOMAXPROCS=4`,
`bench_win.py`, 1 warm-up and 3 timed runs, every output hashed equal to native Go's (`check` `3eb1134a0d5b`, `startup`
`940d350f87fb`). The 11-14 image ran last as the in-session control.

| Image | SHA-256 | Tree | Folding | ILCompiler | `check` wall / CPU | `startup` wall |
|:--|:--|:--|:--|:--|--:|--:|
| `Galone-foldnone` | `9ab670dfa290` | `651c4ad147` + lever G alone | none | 10.0.14 | 54.91 s / 52.48 s | 0.834 s |
| `recut-b2214e00e4` | `a7824f8274eb` | master `b2214e00e4` (11-15) | none | 10.0.14 | 54.71 s / 53.78 s | 0.757 s |
| 11-14 (control) | `70417787592c` | `651c4ad147` + lever E v2 | generic | 10.0.14 | 55.17 s / 53.13 s | 0.884 s |
| today (mask arm, above) | `8f918c6d3e02` | `199442ba5b` + the seat | none | 10.0.15 | 153.45 s / 152.50 s | 1.797 s |

Provenance:
- The recut image's ILCompiler and folding were read from its build's `checkdemo.ilc.rsp`: the `ilcompiler` and
  `runtime.win-x64` package paths at 10.0.14, and `--methodbodyfolding:none`. Its bytes hash equal to that build's
  output.
- `Galone-foldnone`'s settings are as the B4 record states them; its `.ilc.rsp` was not kept.
- The three timed runs of each new cell span 0.9-1.5% (`check`) and 0.6-3.2% (`startup`). Newest WHEA, newest crash
  event and boot time were the same before and after every arm.

**Reading.**
- Folding off costs nothing measurable here. On the same tree family, fold none reads 54.9 s and fold generic 55.2 s.
  `Galone-foldnone` also swaps lever E v2 for lever G, so it is not a pure folding axis, but nothing moved. **The .5
  default is not implicated.**
- Master `b2214e00e4`, with fold none, reads 54.7 s. So the step to 153 s, and `startup`'s from 0.76 s to 1.80 s,
  arrived after `b2214e00e4`. Two candidates remain, and this arm cannot separate them:
  - the tree: 513 first-parent commits `b2214e00e4..199442ba5b` (an ancestor), with a golib and gen diff of 209
    files, +25,036/-1,491;
  - ILCompiler and the AOT runtime pack, 10.0.14 to 10.0.15.
- One more axis, recorded without a new run (COORD): over the same span the JIT's `check` went from 57.5 s (11-14) to
  35.7 s (section 12), while AOT's went from 55 s to 153 s. Whatever moved helped the JIT and hurt AOT. That points at
  code shape (generic virtual or interface dispatch, reflection or other dynamic paths) more than at a plain slowdown.
- The CPU-equals-wall shape is in all three old images too.

**Next (COORD's (c), ruled GO).** Today's conversion is republished with the runtime pack and ILCompiler pinned to
10.0.14, and the pin is confirmed from `.ilc.rsp` before any timing. Same harness, mask and hashes.
- About 55 s: the cause is upstream, at the servicing level.
- About 153 s: it is the tree. Then a serial bisect on first-parent merges, so that each step names a seat.

### Amendment 2026-12-04: ILCompiler 10.0.14 reads the same; the step is in the tree (COORD's (c))

**One axis: ILCompiler and the AOT runtime pack.** Today's conversion was republished exactly as in phase B, with one
addition: a targets file, loaded through `-p:CustomAfterMicrosoftCommonTargets`, pins three things to 10.0.14 on SDK
10.0.404: `KnownILCompilerPack`'s `ILCompilerPackVersion`, the NativeAOT runtime pack, and `RuntimeFrameworkVersion`.
The converted tree was not edited.
- An evaluation probe of `ProcessFrameworkReferences` resolved every pack to 10.0.14 with the pin and to 10.0.15
  without it.
- The publish guard read `.ilc.rsp` back before ILC timed anything. It found every ILCompiler and NativeAOT package path
  at 10.0.14, `--methodbodyfolding:none`, and no `-g` line.
- The guard's version readback was controlled both ways first: the 11-15 rsp reads 10.0.14 and today's reads 10.0.15.

The publish exited with rc 0 in 2,133 s, with an ILC window of 739 s and an ILC peak private of 26.56 GB. Its image is
481,022,976 bytes, the same size as the 10.0.15 image, with different bytes. The bench used the same harness, mask and
output hashes as (a) and (a2); today's image ran next as the control.

| Image | SHA-256 | ILCompiler | `check` wall / CPU | `startup` wall |
|:--|:--|:--|--:|--:|
| pinned | `abac7b91992b` | 10.0.14 | 153.30 s / 152.30 s | 1.781 s |
| today (control) | `8f918c6d3e02` | 10.0.15 | 153.31 s / 152.27 s | 1.808 s |

The three `check` runs of the pinned image span 152.7-153.9 s. Newest WHEA, newest crash event and boot time were
unchanged.

**Reading.** ILCompiler and the runtime pack do not explain the step. The 55 s to 153 s step in AOT `check`, and the
0.76 s to 1.80 s step in `startup`, are in the tree, inside `b2214e00e4..199442ba5b`. Over the same span the JIT's
`check` went from 57.5 s to 35.7 s. A serial bisect on first-parent merges follows (444 in the range), stopping at the
first bad merge.

### Amendment 2026-12-04: the step is one golib helper's reflection, and a golib-only cure reaches 30 s (COORD's profile-first ruling, then its probes)

**No bisect (COORD).** COORD replaced the bisect with a profile: symbols first, then a sampled `check` of each image.

**Symbols move nothing.** Both images were republished with native debug symbols:
- `sym-old` at `b2214e00e4`, ILCompiler 10.0.14, fold none;
- `sym-new` at today's tree, ILCompiler 10.0.15.

They were timed unsampled on the same harness as (a)-(c).

| Image | SHA-256 | `check` wall / CPU | `startup` wall |
|:--|:--|--:|--:|
| `sym-old` | `505cee5d1415` | 55.27 s / 53.44 s | 0.766 s |
| `sym-new` | `ea6bd545f9f4` | 153.42 s / 152.45 s | 1.822 s |

These match the kept images to within run-to-run spread.

**The profile.**
- The sampler is user-mode. It suspends the thread and walks the stack with the image's own unwind tables, every 2 ms, with the child on mask `0xF` and the sampler on `0xF0`.
- It runs a PDB-less copy of the same bytes and symbolizes offline against the publish directory. A first version that loaded the PDB during the walk perturbed the run from 1.8 s to 32 s, so that load was moved offline.
- Outputs were hashed against Go's in both sampled runs (`3eb1134a0d5b`).

| Image | Samples | CPU | Inclusive in `builtin.NilSafeDelegateConversion` |
|:--|--:|--:|--:|
| `sym-old` | 10,376 | 56.7 s | 0.0 s |
| `sym-new` | 38,991 | 154.8 s | 127.8 s |

- **Almost all of it goes through one call site:** the binder's `bindEachChild`, which converts its stored bind function to the defined func type `ast.Visitor` on every node.
- **Inside the helper,** `Delegate.CreateDelegate(typeof(TTarget), source.Target, source.Method)` resolves the target method's parameter types from reflection metadata on every call: 116.9 s inclusive. Metadata decoding alone is about 85 s exclusive. The old image has none of it. The JIT pays the same call cheaply, which is why it moved the other way.
- **Today's tree without the helper** is about 27 s of CPU, against 56.7 s for the old image.
- **One thread carries the work:** 451.6 G cycles, against 12 G for the GC thread. That is why CPU equals wall in every AOT `check` row.

**Where the helper entered.** Train 10's merge `d62a18c559` (commit `41d8ea67c9`) made every defined func type declare its own delegate. From then on the converter emits `builtin.NilSafeDelegateConversion<TTarget, TSource>(x)` at every conversion from a func value to a defined func type.

The converted standard library carries 68 such sites in 29 files, none on a per-element loop. The heaviest are `database/sql` with 13 and `net/http` with 11. `go/ast` pays once per `Inspect`.

**The probes (COORD), measurement only, nothing seated.**
- The golib probes swap one file in a scratch worktree at `2b33c89dcf` and publish today's conversion against it.
- The converter-shape probe hand-patches 47 sites (43 in TypeScript, 4 in module dependencies) in a scratch copy of today's conversion to `(x is {} ᴛ ? new TTarget(ᴛ) : null)`.
- Each publish is phase B's line. Each bench uses the same harness, mask `0xF`, `GOMAXPROCS=4`, 1 warm-up and 3 runs, with every output hashed against Go's. The 11-15 image was benched in session after each phase as the control.

| Arm | What changes | SHA-256 | `check` wall / CPU | `startup` | IL2026 / IL2111 |
|:--|:--|:--|--:|--:|--:|
| control `sym-old` (three runs) | none | `505cee5d1415` | 54.79 / 54.33 / 55.32 s | 0.746-0.762 s | not counted |
| `sym-new` | none | `ea6bd545f9f4` | 153.42 s | 1.822 s | 41 / 1 |
| p3a | golib: `Invoke` cached per `TSource`; the target is bound over the source delegate; `[DynamicallyAccessedMembers(PublicMethods)]` on `TSource` | `21d72d96cc08` | 30.30 / 29.27 s | 0.578 s | 155 / 115 |
| p3b (re-run) | p3a plus a `ConditionalWeakTable` memo per source instance | `9ef24d845a2d` | 29.81 / 28.69 s | 0.562 s | 155 / 115 (IL2091 +3) |
| p1 | the converter shape, 47 sites hand-patched | `4c84ef976b4b` | 30.05 / 28.91 s | 0.566 s | 41 / 1 |
| p3a' | golib: `Invoke` cached per **runtime** delegate type, no annotation on `TSource`, the trim suppression inside golib | `11fb45fc843d` | 30.32 / 29.39 s | 0.586 s | 41 / 1 |

- Every row's outputs matched Go's: `check` `3eb1134a0d5b`, `startup` `940d350f87fb`.
- Newest WHEA, newest crash event and boot time were unchanged across every phase.
- The scratch worktree read clean after each restore.

**A no-op caught.**
- The first p3b publish ran 30 s and produced an image byte-identical to p3a's, `21d72d96cc08`.
- Cause: `Copy-Item` keeps the source file's LastWriteTime. The swapped-in 3b file therefore looked older than the `golib.dll` built from 3a, and MSBuild skipped the compile.
- Its bench, 30.55 s, is a second run of p3a and is not a 3b result.
- The re-run sets the file's write time and publishes to a new directory. Before benching it checks two guards: `golib.dll` carries the variant's own type, and the image SHA differs from the previous arm's. The p3a' phase carries the same guards. The bad output is kept as evidence.

**p3a's annotation cost.**
- `DynamicallyAccessedMembers` on `TSource` spreads to every call site. ILC then keeps each source delegate type's public methods, including the inherited static `Delegate.CreateDelegate` overloads, and warns at each site. That is +114 IL2026 and +114 IL2111 on `checkdemo`.
- No behavior changes. It is warning noise in every user's AOT publish, which p3a' removes.

**p3a' safety under AOT: is `Invoke` guaranteed without the annotation?** Two independent checks agree.
- **Source, dotnet/runtime `release/10.0`.**
  - `src/coreclr/tools/aot/ILCompiler.Compiler/Compiler/UsageBasedMetadataManager.cs` L299-311: for every reflectable delegate type, ILC adds `ReflectedMethod(Invoke)`. The method is generated in full, body included ("Delegate invoke method is always reflectable"). The only exception is a reflection-blocked method.
  - `NoMetadataBlockingPolicy.cs`, the policy whenever reflection is enabled, blocks only types the compiler itself makes. Every delegate type defined in user or converted code is an Ecma type.
- **Empirical.**
  - The app is published with `PublishAot` and `TrimMode=full`. The helper lives in its own `IsAotCompatible` library.
  - Thirteen shapes go through the helper, each compared with the direct call:
    - closure, static lambda, instance method group, nil;
    - generic delegates over `int`, `string` and a struct;
    - a four-argument struct return;
    - a BCL `Func` source into a target type that only the helper creates;
    - a delegate type from another trimmable assembly;
    - `TSource` erased to `Delegate`, so only the runtime type knows `Invoke`;
    - a `ref` parameter;
    - a cache reuse.
  - Result: p3a' read ALL OK with no warnings. The seat helper, as control, also read ALL OK. The two native images differ, and each was built from a clean `obj`.
  - A first attempt failed to link in both arms because `vswhere.exe` was not on `PATH`. That is an environment fault, not a finding. It was re-run with phase B's environment.

**Two side notes.**
- The seat helper's `source.Method` depends on ILC making each delegate target reflectable, which ILC does only under narrower conditions. Under the seat helper, a multicast source also keeps only its last entry.
- On `main`, an open dotnet/runtime change would keep delegate `Invoke` reflectable only where dataflow sees a lookup on an unknown delegate type. p3a' probably still qualifies, but that is unverified. Re-run the safety app on any SDK that carries the change.

**Reading.**
- The 55 s to 153 s step in AOT `check`, and the 0.76 s to 1.80 s step in `startup`, are `NilSafeDelegateConversion`'s per-call reflection under Native AOT.
- A golib-only cure, p3a', takes `check` to 30.3 s. That is about 24 s faster than 11-15, within 1% of the converter-shape ceiling, and below the JIT's 35.7 s. It keeps `checkdemo`'s trim warnings exactly at the seat's 41 / 1.

**Ruled (COORD).**
- p3a' is the first `.6` seat. `.5` publishes without it, with a known-issue line.
- The seat carries a regression test that reads red at its base, a GolibTests unit test, and the gates COORD named. Those gates include a JIT spot-check of the extra indirect call.
