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
