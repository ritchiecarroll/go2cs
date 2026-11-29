# DESIGN: what keeps every type of every imported package reachable under Native AOT

> **STATUS: OPEN (G), 2026-11-28. A design note; no cut. The seat is post-.5 (P3 reads it after .5 seats).**
> Owner-approved ask via COORD 2026-11-28. Every source line here is read at master `ca3af91e62` (train 19). The
> measurements are i9's (`claude/i9-aot-lane`, `docs/phase4/DATA-aot-lane.md`), not repeated here.
>
> **Scope, as amended by COORD the same day.** The ask began as "the Go type registry's cost". i9's finding 6
> (below) measured the registry as ONE root of the per-type fan-out, not the dominant one, so this note is about
> every root that keeps the types of an imported package reachable. Section 3 (the options) is **HELD** until i9's
> second scan-graph trace names the next root. Section 4 (the owner's JIT question) and section 5 (the measurement
> plan) stand on their own and can proceed now.

## 1. The finding, and the correction

**i9 finding 3 (PerfString, fold off, full trim).** ILC compiles 516,365 methods; golib's are 407,290 of them, and
`ж<T>` alone is 175,431 over 5,568 distinct `T`. A full trim removes 22% of the methods and almost none of the
per-type fan-out (5,630 to 5,568 `T`). The shortest scan-graph chain to `ж<go.runtime.mheap>` runs through the
trimming registry: `runtime_package.ᴛRegisterGoTypes()` carries `[DynamicDependency(StructMembers, typeof(mheap))]`,
`StructMembers` makes the type's instance properties (the explicit `IGoTypeOpsSource.TypeOps`) and constructors
reflection-invocable, which makes ILC treat the boxed type as constructed; a constructed type keeps its `ToString`
override, and `MethodSetKeep` hangs a `[DynamicDependency]` per Go method on that override, which keeps every method,
its `ж<T>` twin and the golib generics over `T`.

**i9 finding 6 (the A/B), relayed by COORD.** Moving each struct's registry dependency from the module initializer
onto its own `ToString` override, so it is kept only when the type is constructed for some other reason: methods
516,365 to 511,107 (-1.0%), `ж<T>` 5,568 to 5,515 distinct `T`. `AotReflectGaps`' output equals native Go in all four
arms. So "used type" for the registry alone is CORRECT on that probe and buys about 1%. Other roots keep nearly every
type reachable anyway.

## 2. The candidate roots (read from source, NOT ranked)

Every item below names `T` for every Go type (or for a large class of them) from code that runs, or is kept,
regardless of whether the program uses `T`. Ranking waits for i9's trace of the experiment build; this list is what
that trace should be read against, so a chain that ends somewhere else is a new finding.

| # | Root | Where it is emitted | What it names | Kept because |
|--:|:--|:--|:--|:--|
| R1 | Trimming registry | `TypeGenerator.EmitGoTypeRegistrations` (TypeGenerator.cs:697) | `StructMembers`/`WrapperMembers`/`InterfaceMembers` of every generated-for type | empty `[ModuleInitializer]`, always kept. **Measured: ~1%** |
| R2 | Method-set keep | `MethodSetKeep.OnToString` (MethodSetKeep.cs:47), attached at TypeGenerator.cs:644 | every Go method of the type, by name, which keeps the `ж<T>` twin too | the `ToString` override, kept whenever the type is constructed by ANY root |
| R3 | Go zero factories | `EmitGoZeroFactories` (TypeGenerator.cs:731), `DeferredRegistration` | `GoZeroFactory<T>.Create = () => new T()` per needy struct | the deferred delegate keeps the method and every instantiation it names |
| R4 | Escaping containers' operations | `EscapeRegistryGenerator.cs:408` | container ops per escaping `T` (seat #34) | deferred registration, same rule |
| R5 | Pointer adapters | `ImplementGenerator.cs:1706` | adapter types per pair | deferred registration, same rule |
| R6 | Native array openers | `NativeArrayOpenerGenerator.cs:221` | opener per array shape | deferred registration, same rule |
| R7 | Reflect method sets | `MethodSet.cs` (value types' exported methods as compiled delegates), `MethodSource.cs` (generic value types) | a delegate per exported method | whatever roots the generated holder |
| R8 | Param-dims keep | `MemberRecordGenerator.cs:520` | methods a `[GoParamDims]` record names | empty `[ModuleInitializer]` |
| R9 | golib's own registry | `GoTypeRegistry.RegisterGolibTypes` (GoTypeRegistry.cs:116) | `WrapperMembers` of `ж<>`, `slice<>`, `map<,>`, ... (open definitions) | empty `[ModuleInitializer]` |
| R10 | Converted package state | package-level vars and Go `init` (`[GoInit]` is a module initializer) | whatever the package's own initialization touches | Go semantics: native Go pays this too |

Two notes for reading the trace:

- **R2 is an amplifier, not a root.** It adds nothing for a type that is never constructed (measured 2026-10-12:
  "boxed kept, unboxed not"). But once ANY root constructs `T`, R2 keeps all of `T`'s methods and their `ж<T>` twins.
  So the per-type fan-out is (number of constructed `T`) times (R2's methods per `T`). Finding 6 says the first factor
  hardly moved, which points the next trace at what constructs `T` (R3 to R7, and golib generics that box `T`), not at R2.
- **R10 is the floor.** Go's own linker keeps what a package's initialization reaches. A root under R10 is not
  removable without changing behavior; its share should be named so the rest is priced against the right base.

## 3. Options (HELD until the next root is named)

Held by COORD 2026-11-28 until i9's second trace. Recorded so the option set does not have to be rediscovered:

- **O1, used-type registry (R1 onto `ToString`).** Measured by i9: correct on AotReflectGaps, about 1%. Viable as a
  hygiene change; not the lever.
- **O2, exported-only method keep (R2).** Already measured and gated in PLAN-golib-full-trim section 9 (+1.81 MB against
  +5.13 MB on the full-trim consumer), eligible once a corpus census shows no unexported-method assertion lacks a
  nominal adapter. It shrinks the second factor above.
- **O3, deferred registrations name `T` only where the program can reach them.** Applies to R3 to R6 if the trace
  shows them constructing `T`. Its failure mode is the same as the registry's: a lookup that misses under AOT.
- **O4, generated code in place of reflection.** The long route: golib reads generated field and constructor records
  rather than reflecting, and the trimming question goes away for converted types. Hand-owned packages and assemblies
  built before it still need the reflective path.

Each option will get its failure mode and correctness gate here once the ranking exists. The correctness gate for any
of them is at least: AotReflectGaps equal to native; the Stringer, genprobe and c32 full-trim probes (PLAN-golib-full-trim
section 9); PerfString's hash; and GolibTests' and GenTests' registry guards.

## 4. The owner's question: an opt-in that saves JIT startup and keeps AOT

> Owner, verbatim: "have G consider option to opt-in to save registration costs on JIT startup time, but still have
> it available for AOT? May not be possible, but consider it"

**Separate the two costs.**

1. **The `[DynamicDependency]` metadata.** These are custom attributes. The trimmer and ILC read them at publish time.
   The JIT runtime never reads them unless code asks for that method's attributes, and nothing does. At run time they
   are bytes in each package assembly's metadata, memory-mapped and touched lazily. **Cost under JIT: about zero.**
   Their real cost is ILC's (the reachability of sections 1 and 2) and some assembly size.
2. **The registration work at load.** The registry initializers do no work: `ᴛRegisterGoTypes` (R1),
   `ᴛKeepParamDimsMethods` (R8) and `RegisterGolibTypes` (R9) are all EMPTY method bodies ("nothing executes",
   TypeGenerator.cs:690 and GoTypeRegistry.cs:23). Each costs one JIT of an empty method and one call when its
   package assembly is first touched. The registries with real work, R3 to R6, were already made lazy by
   `DeferredRegistration`: at load, each queues one delegate on golib's queue and runs it only on the first lookup miss.
   **So the work the owner wants skipped under JIT has already been taken out of the startup path.** What remains per
   package is a handful of tiny initializers.

**Can a build-mode switch do it anyway?** Plainly: **not usefully, and not by a consumer property alone.**

- **The stdlib packages are compiled once.** The attributes and initializers are compiled into each go.lib package
  `.dll` on nuget.org. A property in the consumer's targets (`PublishAot`, `PublishTrimmed`) changes how the consumer's
  own project compiles, not what is inside a package it references. A "registration only under AOT" switch would need
  two builds of every package, and that would remove one empty method per package.
- **A feature switch can reach inside a prebuilt package at ILC time.** Code that calls a dependency-carrying method
  only under a `[FeatureSwitchDefinition]` property (set through `RuntimeHostConfigurationOption`) is removed when ILC
  or ILLink substitutes the constant, and the dependencies go with it. That is the right tool for the AOT side if an
  option in section 3 wants a consumer-chosen mode, for example a full "keep every imported type" fallback next to a
  used-type default. Under JIT it saves nothing, because nothing in that path was costing anything. Whether ILC drops a
  removed branch's `[DynamicDependency]` is an assumption and needs a probe before any design relies on it.
- **Lazy registration on first lookup is already the shape** for every registry whose only reader is a lookup
  (`DeferredRegistration`, R3 to R6). R1, R8 and R9 have no run-time reader at all; they exist only for the trimmer.

**Answer to the owner:** registration does not show up as a JIT startup cost that an opt-in could remove, because
the trimming registry costs nothing at run time and the registries that do work already run lazily. JIT startup
time is spent elsewhere (module loads, converted `init` work, tiering). Section 5 measures that so the claim is a
number, not an argument. If the measurement contradicts this (the generated initializers adding up to a measurable
share of startup), the feature-switch shape above is the design to revisit.

## 5. Measurement plan

### 5.1 JIT startup: what the generated initializers cost (can start now)

- **Prediction (written before the run).** The generated initializers (R1, R8, R9, the `ᴛDefer*` queues of R3 to
  R6) together cost under 1% of startup wall time on each program below, and below the A/A spread of the suite's
  PerfStartup row (2026-11-28 battery, JIT: 515.0 and 508.7 ms, A/A -1.2%).
- **Programs.** The suite's `PerfStartup` (fmt only; 515 ms JIT startup on G-LAPTOP), `checkdemo` from
  typescript-go-cs (many imported packages), and a synthetic `main` importing 100 or more stdlib packages, so the
  per-package term is visible if it exists.
- **Instrument 1, attribution without a rebuild.** An EventPipe trace (`dotnet-trace`, runtime provider, JIT and
  Loader keywords) of a direct launch. From MethodJittingStarted and MethodLoadVerbose: count and summed JIT time of
  methods named `ᴛRegisterGoTypes`, `ᴛKeepParamDimsMethods`, `ᴛDefer*` and `RegisterGolibTypes`; the number of
  module loads and their timeline before `main`; and, for scale, the same sums over converted `init`s.
- **Instrument 2, the wall A/B (only if instrument 1 says the share exceeds 1%).** A converter-dev build with a
  generator switch that omits R1 and R8, with the stdlib built from source so every package carries the change.
  20 alternating cold launches per arm, median and spread, with an A/A pair of the unchanged arm as the noise control.
  JIT only: no trim, so correctness is unaffected.
- **Box rule.** A quiet box, nothing else building, and launch-equivalent to PerformanceRunner (i9 section 1 shows
  the launch moves times).

**AMENDED 2026-11-29 (G): instrument 1 measured, and section 4 corrected.** The trace is EventPipe JIT + Loader
at verbose, three traced runs and five untraced per program. The programs are PerfStartup JIT at `ab72932491`
(untraced about 555 ms) and checkdemo-min (typescript-go-cs `6ba3f6b` on the 1.26.11.1 packs, 165 assemblies, 103
go.*; untraced about 3,650 ms). That is the 100+-package program. Tracing inflates the runs, so every traced figure
is an upper bound. Stable within about 10% across runs:

| Traced, JIT including nested work | PerfStartup | checkdemo-min |
|:--|--:|--:|
| R1, R8, R9 registry initializers | 51, 1.5 ms | 138, 3.4-4.1 ms |
| `ᴛDefer*` queue calls | 58, 4.5 ms | 205, 16.7-17.2 ms |
| Drained registrations (`ᴛRegisterAdapter`, `ᴛRegisterAdapters`, `ᴛRegisterGoZeroFactories`), run included | none | 675, 207-220 ms |

Against the prediction file (written first):
- (1) is missed on PerfStartup as written (about 1.1% on the upper bound) and met on checkdemo (0.56%);
- (2) is missed on both: the per-method cost was right, but the per-type queue calls were not counted;
- (3) is not scoreable, because a traced JIT interval includes the static constructors the JIT runs.

**The correction to section 4.** `GoDeferredRegistrations.Run` drains every registration of every loaded assembly
on a registry's first miss. "Taken out of the startup path" therefore holds only for a program that never misses.
checkdemo misses once and compiles and runs 675 registration methods across its closure. Estimated at the run's
1.6x inflation, that is about 130-140 ms, roughly 3.5-4% of its wall: an estimate, not a measurement. Instrument
2 is retargeted at that drain: queues keyed by the queuing assembly, a miss draining the owner's queue first,
measured by an untraced A/B. It was proposed to COORD the same day.

### 5.2 AOT: what each root costs (i9, in progress)

i9's used-type A/B is the AOT side: methods compiled, distinct `T` per golib generic, ILC wall and memory, executable
size, and AotReflectGaps' hash, per arm. Its next step, the scan-graph trace of the experiment build, ranks the roots
in section 2. Once it lands:

- add one arm per candidate root that the trace names (O2 and O3 at least), each one axis from the used-type build;
- name R10's share, the floor no option removes;
- run the correctness gate of section 3 on every arm, and quote no size or time for an arm whose output differs from
  native Go.

## 6. What this note does not claim

- No ranking of R2 to R10: that is the trace's job.
- No ILC behavior assumed without a probe: the feature-switch dependency removal (section 4), and whether a
  reflected field of a constructed struct constructs the field's own type.
- No JIT startup number: section 5.1 measures it.
