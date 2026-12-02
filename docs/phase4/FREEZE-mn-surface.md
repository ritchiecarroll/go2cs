# M:N prototype, stage A5: the freeze sheet

> **Amended 2026-11-22 (release polish, CQ-1; COORD C1/20261122T141803Z).** This sheet is the authority for the
> `[mn-frozen]` section of `src/core/golib/PublicSurface.golib.txt`, which `GolibTests` `PublicSurfaceTests` guards.
> It moved here from `src/tools/mnspike2/TwinRefs/FREEZE-SHEET.md`, which now holds only a pointer; the reader it
> names, TwinRefs, stays in that directory. The M:N scheduler it describes has since landed as experimental and
> opt-in (`GoTwins=true` to build, `GO2CS_MN=1` to run; inert otherwise); the dated text below is unchanged.

Prototype record. Nothing from this branch lands on master as it is. Read 2026-11-12 on Windows x64 (SDK 10.0.400,
runtime 10.0.11, go1.26.10) at branch claude/g-mn-proto-a5, which is A4's accepted tip plus this directory.

The sheet says which members of golib's task type a twin-built assembly is bound to. It is READ from built
assemblies with the reader in this directory, not listed by hand. Everything outside the sheet can change in a
golib that callers are not rebuilt against, and the swap below ran that.

## How it was read

- The reader (TwinRefs, System.Reflection.Metadata) prints every member reference of an assembly whose owner is a
  type of the golib assembly, with the generic instantiation read down to its definition.
- 22 builds of 10 programs were read: 4 plain builds, 10 with twins, 8 with interface twins (hidden and default,
  each alone and with every interface member twinned).
- Controls. Every plain build names 0 members of the six types and more than 0 other golib members. In every
  build the reader's rows add up to the assembly's member reference table.
- The six public types, all in namespace go.golib: GoTask, GoTask of T, GoTaskAwaiter, GoTaskAwaiter of T,
  GoTaskBuilder, GoTaskBuilder of T.

## The sheet: 23 members

21 are named by a caller's IL (bound at run time). 2 more are named by no IL and are still required: the
compiler refuses any builder without them (CS0656), so they are bound at compile time.

| Type | Member | Bound | Builds naming it (of 18 with twins) |
|---|---|---|---|
| GoTask | GetAwaiter() | run time | 18 |
| GoTask of T | GetAwaiter() | run time | 18 |
| GoTask of T | constructor (T) | run time | 4 (interface twins only) |
| GoTaskAwaiter | IsCompleted (get) | run time | 18 |
| GoTaskAwaiter | GetResult() | run time | 18 |
| GoTaskAwaiter of T | IsCompleted (get) | run time | 18 |
| GoTaskAwaiter of T | GetResult() | run time | 18 |
| GoTaskBuilder | Create() | run time | 18 |
| GoTaskBuilder | Start(ref machine) | run time | 18 |
| GoTaskBuilder | SetStateMachine(machine) | run time | 18 |
| GoTaskBuilder | SetResult() | run time | 18 |
| GoTaskBuilder | SetException(exception) | run time | 18 |
| GoTaskBuilder | Task (get) | run time | 18 |
| GoTaskBuilder | AwaitUnsafeOnCompleted(ref awaiter, ref machine) | run time | 18 |
| GoTaskBuilder | AwaitOnCompleted(ref awaiter, ref machine) | compile time | 0 |
| GoTaskBuilder of T | Create() | run time | 15 |
| GoTaskBuilder of T | Start(ref machine) | run time | 15 |
| GoTaskBuilder of T | SetStateMachine(machine) | run time | 15 |
| GoTaskBuilder of T | SetResult(T) | run time | 15 |
| GoTaskBuilder of T | SetException(exception) | run time | 15 |
| GoTaskBuilder of T | Task (get) | run time | 15 |
| GoTaskBuilder of T | AwaitUnsafeOnCompleted(ref awaiter, ref machine) | run time | 15 |
| GoTaskBuilder of T | AwaitOnCompleted(ref awaiter, ref machine) | compile time | 0 |

- The sheet is closed. The widest program names 20. The 21st is the constructor of GoTask of T, the one member of
  our own, named only by generated interface twins. A program with no result-returning twin names 13: it has no
  use for the generic builder. No program names a member the others cannot explain.
- Type-level facts bound with the members. The six type names and their namespace: a renamed awaiter fails to
  load by name (the red below). That the six are structs: a caller's signatures spell them as value types (NOT
  MEASURED by a swap). The builder attribute on the two task types, read by the compiler. The awaiters implement
  the completion interfaces, and an explicit implementation is enough (measured: the swap below).

## What is not frozen

The public surface of the six types is 27 members. 4 of them can leave it: OnCompleted and UnsafeOnCompleted on
each awaiter. No IL names them, and golib compiles with them as explicit interface implementations.

The swap replaced ONLY golib.dll under a caller that was not rebuilt (the widest program, with twins). The caller
and the runtime package were read as the same bytes in every arm, and the sync package in the two publish arms.

| Arm | golib | Result |
|---|---|---|
| B0, the control | as built | exit 0, Go's 11 lines, parks 1489, migrated goroutines 69, hand-offs 6 |
| B1 | a field added ahead of the others in all six structs, the box types renamed, the 4 members above made explicit, a marker in the reading line | exit 0, Go's 11 lines, the marker, parks 1489, migrated goroutines 69, hand-offs 6 |
| R1, red | B1, and the awaiter of GoTask of T renamed | exit 2, 0 lines: the awaiter type could not be loaded, named, at the entry twin |
| R2, red | B1, and the core type renamed | exit 2, 9 lines: the core type could not be loaded, named, at the first stack walk |
| P0, the control under the plain publish | as published | exit 0, Go's 11 lines, parks 1489, migrated goroutines 69, hand-offs 6 |
| PB1, B1 under the plain publish | only golib.dll replaced by B1's published one | exit 0, Go's 11 lines, the marker, parks 1489, migrated goroutines 69, hand-offs 6 |

So the layout of the six structs, the box types and the core's internals other than the seam are free under the
JIT and under the plain publish (ReadyToRun an assembly, framework trimmed, self-contained). The first form of B1
also removed AwaitOnCompleted from the builders and golib did not compile: that is how the two compile-time rows
were found. After every arm the tree read clean, and golib rebuilt from it is the same bytes as before the swap.

## The seams the sheet does not show

- golib and the runtime package. The runtime package names exactly three members of the task machinery that are
  not public: the scheduler's resumed twin, and the core's parent and machine snapshot. R2 proves they are bound.
  The runtime package and golib therefore ship together, or the three join the frozen set.
- Hand-written twins. The sync and time packages hold twins written by hand (Lock twice, Sleep), and generated
  code calls them by name. They name 7 members of the non-generic builder, all on the sheet, and a public park
  kit that is new with M:N: GoParkSlot (constructor, GetAwaiter, Wake), GoParkAwaiter (IsCompleted, GetResult)
  and Goroutine.ParkTwin. No generated twin of a user program names the park kit.
- The twin-only surface of golib beyond the six types is 7 members over all programs: the entry twin, the go
  statement's two launches, the select twin, the receive twin, the channel's send twin, and the value slot of the
  heap box. The value slot exists on master. The other six are new, and they are what the twin-set rule freezes.

## Costs (ns an operation; JIT beside Native AOT)

| Reading | JIT | Native AOT |
|---|---|---|
| non-parking twin call, scheduler on | 4.0 to 4.9 with the profile taken; 9.1 to 9.3 not taken | 7.75 to 8.21 |
| the same call, scheduler off | 1.87 to 2.24 | 2.10 to 2.33 |
| one park step | 625 to 711 | 764 to 805: THIN, 95 under the 900 line |
| mutex, scheduler on | 27.5 to 30.6 | 40.8 to 42.4 |
| mutex, scheduler off | 198 to 212 (one process 290 to 313) | 330.6 to 333.6 |
| defer, scheduler on | 31.5 to 33.0 (one repetition 41.7) | 43.7 to 45.7 |
| defer, scheduler off | 24.1 to 25.3 | 33.0 to 36.3 |

Size under Native AOT: twins add 185,856 bytes to the widest program (0.09%), and the storm reads 0.13% larger.
One JIT process read 17.2 ns for the non-parking call in stage A2 and has not been explained: OPEN.

## Landing requirements

- The twin origin and the await map are looked up by reflection in the prototype. At landing they are a generated
  table, not reflection. That is a landing requirement, not a prototype change.
- A go statement the generator does not rewrite to a twin launch gets a diagnostic naming the site and the
  reason. Whether it is a warning or an error at landing is decided here, at the freeze: OPEN.
- The 4 members that can leave the public surface leave it, or stay by a decision written here: OPEN.
- Carried from earlier stages: the plain-lane count of the mixed storm before any landing; the monitor thread's
  starter context; the lone 17.2 ns reading.

## Limits

- Native AOT has no swap: the image is one file. Said, not measured.
- Windows x64 only. One program was swapped; the sheet was read on ten.
- Six of the ten programs were built with twins only, so the twin-only surface was read on the other four.
- One hand-twin program was not read: it does not build with generated twins and its assembly bears another
  program's name.
- What a later stage adds to the sheet (function values, the pin, a closure built as a twin) is not in it.

## Rulings at the freeze (dated block, 2026-11-13 18:32 CST)

Settled. COORD accepted A5 with four rulings on this sheet (2026-11-12), and the owner ruled the fallback's severity
(2026-11-13). Later stages cite them; this block does not rewrite the sections above.

- **The four awaiter members leave the public surface.** OnCompleted and UnsafeOnCompleted on each awaiter become
  explicit interface implementations, as swap B1 ran them. The frozen surface is the 23 members of the sheet, the
  two compile-time rows marked as they are, plus the twin-only 7 named under "The seams the sheet does not show".
  This settles the third OPEN under "Landing requirements".
- **The three non-public golib/runtime seams ship together and are not frozen**: the scheduler's resumed twin and
  the core's parent and machine snapshot. golib and the runtime package are released as one.
- **The park kit is marked [go-tier2]**: GoParkSlot, GoParkAwaiter and Goroutine.ParkTwin are public for the
  converted standard library's hand-written twins and are not frozen for users.
- **The fallback is a WARNING by default, and an opt-in makes it an ERROR** (the owner, 2026-11-13). A function or
  a go statement the generator cannot make async keeps its plain path and gets a diagnostic naming the site and the
  reason. This settles the second OPEN under "Landing requirements". The opt-in proposed here is the build's own:
  the diagnostic has a go2cs-gen code of its own, so `WarningsAsErrors` (or an .editorconfig severity) turns it into
  an error, with no new property to learn. Its code is minted with the fallback's implementation.

## 7b: the rulings folded in, and the sheet read again for L-min (dated block, 2026-11-20)

The owner ruled L-min for .5 (2026-11-20): the frozen surface ships, the scheduler is off by default, and twins are
opt-in per project. This block applies the four rulings above in code where they were still text, and reads the
sheet again at branch claude/g-mn-proto-b1 (ccf018ef09 and this change: N2's box twin, N3's func values, the pin
design). The sections above stand as read on 2026-11-12; where this block and they differ, this block holds.

### The rulings, applied

- **The four awaiter members are explicit.** `OnCompleted` and `UnsafeOnCompleted` on GoTaskAwaiter and
  GoTaskAwaiter of T are explicit interface implementations now (GoTask.cs, one private `Schedule` each, so neither
  boxes), as swap B1 ran them. The builder reaches them through its interface constraint, and no caller's IL named
  them. golib's own definitions, read with `--defs`, now show exactly the sheet's 23 public members on the six types.
- **The golib/runtime seams and the fallback's severity** need no code here: the seams already ship as a pair, and
  the fallback diagnostic is minted with the fallback's implementation (unchanged).
- **The park kit is tier 2 and not frozen** (GoParkSlot, GoParkAwaiter, Goroutine.ParkTwin). One spelling to keep
  straight: the ruling's "[go-tier2]" means tier 2 and not frozen. The `[go-tier2]` SECTION of PublicSurface.golib.txt
  lists something else, the tier-2 types in namespace `go`. The park kit lives in go.golib and is tier 2 by its
  EditorBrowsable mark, so it takes no line there. Recorded so nobody adds one.

### The re-read (predictions written first: the kit's prediction.md)

- 22 builds were attempted, 20 built. MnStormTwin fails as it did at A5: it is the hand-twin program the limits
  name. MnLaterArg is a Go-only fixture with no project. The 20 are 12 programs: 12 builds with twins, 2 with every
  interface member hidden-twinned, and 6 plain.
- Controls: every build's rows add up to its member reference table, and the 6 plain builds name 0 members of the
  six types and more than 0 other golib members.
- The six types: the union over the twin builds is the sheet's 21 IL-named rows, exactly. No build names an
  awaiter's `OnCompleted` or `UnsafeOnCompleted`, and no new member appears. The constructor of GoTask of T is still
  named by interface twins only.
- Behaviour: under the scheduler (`GO2CS_MN=1`), each twin build prints exactly its plain build's output. That held
  for MnAotGeneric (1,490 parks; A5's control read 1,489), MnBoxAlias, MnFuncPair and MnIfaceTwin. MnMixedStorm
  outran a 120 s limit in both arms and decides nothing. GolibTests' M:N subset (Twin, GoTask, Scheduler, Park, Mn):
  65 passed, 1 skipped.

### The twin-only surface, frozen by definition

A5 counted 7 twin-only members from what its programs named. A program read shows only the overloads somebody used,
and the frozen set has to hold every overload a future caller can bind. So the frozen twin-only set is read from
golib's own public definitions, and the program read confirms it:

| Member | Named by a build here | Under L-min |
|---|---|---|
| builtin `RunMainꞏtwin` | yes | frozen |
| builtin `goǃtwin`, arities 0 to 16 (17 overloads; stage (c)'s arity cure) | arities 0 to 2 here, 0 to 4 at A5 | frozen, as a family |
| builtin `selectꞏtwin` | yes | frozen |
| builtin `ᐸꟷꞏtwin`, receive (2 overloads) | 1 | frozen, both |
| channel of T `ᐸꟷꞏtwin`, send | yes | frozen |
| GoFuncPair: `Twin`, `Plain`, `Underlying`, its constructor (N3) | the constructor and `Twin` (MnFuncPair) | ASKED: N3 ruled it [go-tier2], but generated twins in a USER assembly bind it, so it is frozen in fact |
| channel of T `Sendꞏtwin`, `Receiveꞏtwin` (2) | none | tier 2, not frozen: golib's own builtin twins and hand-written twins call them; no generated IL does |
| Goroutine `StartTwin`, `RunMainTwin` | none | tier 2, not frozen: builtin's twin entry points call them |
| ж of T `ValueSlot`; builtin `Ꮡ` over a slice or an array; string from System.String | yes | on master already, and in PublicSurface.golib.txt's `[tier1-members]` |

### Owed at landing (item 13): a guard for the frozen tier-2 members

Nothing guards the signatures this sheet freezes. PublicSurfaceTests checks the `[tier1-members]` of the tier-1
types, and every member above is hidden: the builtin twin entry points are in the `[builtin]` NAME list only, and
the six task types and GoFuncPair are tier 2. Proposed: a `[mn-frozen]` section in PublicSurface.golib.txt with
one signature line per frozen member: the 23 of the six types, the twin-only rows marked frozen above, and
GoFuncPair if ruled so. It is written by the same GO2CS_PUBLIC_SURFACE_MEMBERS path and read red by the line, as
`[tier1-members]` is. By that file's own header it needs a COORD ruling.

Kit: C:\go2cs\scratch\mn2\proto\b1sheet (builds, reader output, tally, prediction.md; G-LAPTOP).

## 7b, after P3's read and COORD's rulings (dated block, 2026-11-20)

P3 CLEARED 7b at 9c5bb33a7f, and COORD ruled on its two asks and two more items. The owner then moved M:N from .5
to .6 (2026-11-20); every ".5" in the block above reads ".6", and the work continues without pause.

### What is frozen: the test

- **Frozen** = named by generated IL OUTSIDE golib, and required to hold across a break floor (a twin-built
  assembly is not rebuilt against a newer golib in the same Go minor).
- **Tier 2** = named only by golib itself or by hand-written twins. Tier-2 members still may not change within a
  Go minor once they have shipped: the break floor binds them too, and the freeze only adds the promise across
  minors for the frozen set.
- **GoFuncPair is FROZEN, as a family** (COORD): its constructor, `Plain`, `Twin`, `Underlying` and its shape. The
  table above read it as ASKED; the answer is frozen. N3's design carries the same correction as a dated note.

### The guard: PublicSurface.golib.txt `[mn-frozen]`, built

- 56 lines, written by GolibTests with GO2CS_PUBLIC_SURFACE_MN_FROZEN=<path> and read red by the line, as
  `[tier1-members]` is. 49 are member signatures: every public or protected member of the six task types and of
  GoFuncPair, hidden or not, and the named twin entry points with each name's whole overload family
  (`goǃtwin`'s 17 arities). The other 7 are SHAPE lines (P3's should-fix), one per frozen type: its kind, its public
  interfaces, a base other than object, and its async method builder.
- PublicSurfaceTests' negative control gains one removed and one invented `[mn-frozen]` line, and requires exactly
  those two violations.
- Made to fail before it was trusted, then restored byte-identical (sha-256 prefixes 2771d278e0e7eba4 for
  PublicSurface.golib.txt, b07420a85b585646 for GoTask.cs, before and after):
  1. one baseline line dropped (`GoTaskBuilder :: SetResult()`): the guard failed, naming that member;
  2. `ICriticalNotifyCompletion` removed from GoTaskAwaiter in golib: the guard failed, naming the awaiter's shape
     line, the old one as removed and the new one as new.
- Green after: the surface tests and GolibTests' M:N subset, 67 passed, 1 skipped.

### The hand-written stdlib twins do not ship public (COORD's ruling)

- sync's `Mutex.Lockꞏtwin` and time's `Sleepꞏtwin` are `internal` now, in every build. My call, over excluding them
  from the packed assembly: one source and no build variant, and no generator change is needed. Roslyn imports
  only the public and protected members of a referenced assembly, so no other assembly's generator sees them.
  Measured: the 20 builds again, all green; each twin build still prints its plain build's output under the
  scheduler (MnAotGeneric 1,490 parks, MnBoxAlias 48, MnFuncPair 2,148). MnStormTwin, the spike's hand-twin tool,
  called both by name and now fails CS0117/CS1061 on them, besides its old CS1555: that is the proof they are not
  visible.
- **The cost, to be stated with every .6 thread figure:** an opted-in program holds its carrier on a contended
  `sync.Mutex.Lock` and on `time.Sleep`, as it does on any plain call. Under L-min the stdlib ships without twins,
  so this is one case of the L-min reading (DESIGN-mn-twin-set.md 11.3): a stdlib call stays plain when opted in.
- **Owed before any release builds sync with twins:** Lockꞏtwin's receiver becomes canonical (`this ж<Mutex>`). It
  is not done now. The generator's own-shape rule (TwinGenerator.BoxTwin.cs, IsBoxTwinTarget) keys on a
  hand-written `this ref T` twin. A sync built with twins also gets the generator's box forwarder
  `Lockꞏtwin(this ж<Mutex>)`, which a hand-written one of that shape would collide with (CS0111). The change and
  that rule move together, in the stdlib-twins arm.

Kit: C:\go2cs\scratch\mn2\proto\b1sheet (sheet-7b holds the first read; the second build ran over it; G-LAPTOP).

## Landing requirement met: the generated origin table (dated block, 2026-11-21, H, M:N item 7d)

The first landing requirement above (the twin origin and the await map as a generated table, not reflection) is the
[GoTwinOf] stamp. The design, the readings and what is owed are in docs/phase4/DATA-mn-origin-table.md, on branch
claude/h-mn-origin-table. Its ctor is frozen in PublicSurface.golib.txt [mn-frozen]. The Native AOT reading of A4's
program is owed before landing.

### Amendment (dated block, 2026-11-22, G): the hand-written stdlib twins ship public from .5

Superseding the 7b block above for these two members (COORD's freeze ruling, docs/phase4/inbox/G/20261122T114603Z-COORD.md;
row 7 pieces 2+3, docs/phase4/DESIGN-mn-stdlib-twins.md section 6): go.sync's `Lockꞏtwin` is now
`public static GoTask Lockꞏtwin(this ж<Mutex> Ꮡm)` and PARKS (the canonical receiver this sheet listed as owed), and
go.time's `Sleepꞏtwin` is public. Both are frozen surface of go.sync and go.time, guarded by GolibTests'
StdlibTwinSurfaceTests. The L-min cost stated above no longer applies to these two calls; it still applies to every other
plain stdlib call. Still owed with piece 5: a twin-built sync must skip the generator's box forwarder beside this twin.

### Amendment (dated block, 2026-11-27, P4): sync's Wait twin ships public from .5

The owner's ruling, relayed by COORD (docs/phase4/inbox/P4/20261127T194634Z-COORD.md): "Yes, build in .5". go.sync's
`public static GoTask Waitꞏtwin(this ж<WaitGroup> Ꮡwg)` is frozen surface of go.sync, as `Lockꞏtwin` is, guarded by
GolibTests' StdlibTwinSurfaceTests (`SyncsWaitTwinTakesTheWaitGroupBox`, and the public-twin list in
`NoOtherPublicTwinShipsInSyncOrTime`). A Wait with a non-zero count parks instead of holding its carrier. Unlike
`Lockꞏtwin` it is NOT weak: a call to `wg.Wait()` makes its caller a twin. Design and readings:
docs/phase4/DESIGN-mn-waitgroup-twin.md. The L-min cost stated above no longer applies to `WaitGroup.Wait` either.

### Amendment (dated block, 2026-11-29, G): row 17 ships sync's and time's generated twins too

Row 17 flips the standard library's build default to twins (src/core/Directory.Build.props, `GoStdlibTwins`), so
from .5 go.sync and go.time ship go2cs-gen's own twins beside the three hand-written ones: 67 public twin members in
the two assemblies at the row 17 tip, read off the built assemblies by the GolibTests row named below. The hand-written
list is unchanged and still pinned; the row that pins it is now `NoOtherHandWrittenTwinShipsInSyncOrTime` (it was
`NoOtherPublicTwinShipsInSyncOrTime`, cited above), and it leaves out each twin that carries `[GoTwinOf]`,
`[GoParkForwarder]` or `[GeneratedCode]`. A generated twin is named by generated IL in a twinned user assembly, so it
is frozen in the sense this sheet defines. It is held by the binary-compatibility guard against the last published
package (docs/phase4/DESIGN-binary-compat-guard.md), not by a list here; the 1.26.11.1 packages carry none, so .5 is its
first baseline.
