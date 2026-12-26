# DATA: where a Native AOT publish of the README program spends its time and size, and what could be cut

Lane i9, 2026-12-26, for draft 121. Published 1.26.12.1 packages, win-x64, .NET SDK 10.0.405, ILC 10.0.16, 4 of 24
CPUs, one run per row. The program is the walkthrough's `fatih/color` one from
[`ConvertingAModule.md`](../ConvertingAModule.md). No go2cs code was changed.

## Answer

A default publish takes **346 s** and makes a **264 MB** executable. The .NET native compiler (ILC) is 90% of the time.
Time and size have one cause: ILC compiles 1.22 million methods for a program that needs very few of them. Two things
make that number, and both are ours:

1. **We tell it to keep almost everything**, so that golib can find methods and fields by reflection.
2. **Each Go type costs about 58 KB of golib code**, because `ж<T>` and its helpers are compiled again for each of
   1,608 types. golib is 73% of all method code (94.0 of 128.1 MB).

More CPUs would help little: outside one stretch of the compile phase, ILC works on one thread.

## Where the time goes

| Phase | Time | CPU time |
|---|---|---|
| C# compile, 5 projects | 24 s | |
| ILC: find what the program needs | 106 s | 148 s |
| ILC: build the method tables | 14 s | 17 s |
| ILC: compile the methods | 136 s | 353 s |
| ILC: write the object file (up to 12.9 GB of memory) | 55 s | 71 s |
| Link | 9 s | |

## Where the size goes

| Part | MB |
|---|---|
| Method code | 128.1 |
| Type data | 30.9 |
| GC and exception data of the methods | 18.3 |
| Table of methods callable by reflection | 19.7 |
| Metadata | 8.5 |
| Other tables | 39.8 |
| The rest | 18.3 |

By Go package, 28% of the code and type data is for types of the converted `runtime`, 12% for `golang.org/x/sys/windows`
and 6% for `net`. Go's own executable for this program is 3.0 MB.

## What could be cut

ILC alone took 308 to 320 s in five runs that gave the same 263.6 MB file. Rows are not additive.

| Cut | ILC time | Executable | Same output as Go? |
|---|---|---|---|
| Today's default | 311 s | 263.6 MB | yes |
| A. `go.*` packages trimmable (today: `TrimMode=full`) | 255 s | 207.0 MB | yes |
| B. A, and the package classes' methods not all kept | 217 s | 181.0 MB | yes, this program |
| C. B, and Go types not all kept | 177 s | 148.3 MB | does not start: a bound |
| D. B, and 28 golib method bodies emptied, as if shared by all types | 168 s | 123.2 MB | does not start: a bound |
| E. Every keep mark removed | 133 s | 113.6 MB | does not start: a bound |
| F. A, and no reflection data at all | 85 s | 73.5 MB | does not start: the floor |
| G. Async twins replaced by stubs, default trim | 311 s | 255.6 MB | yes |
| H. `OptimizationPreference=Size` | 307 s | 255.8 MB | yes |
| I. B and H | 216 s | 175.7 MB | yes, this program |
| J. A, and method body folding on | 1,408 s | 183.3 MB | yes |

- **A as a whole publish:** 291 s against 346 s.
- **B** drops the member annotation on golib's `GoExtensionHost`. A program that asks for a method by reflection or by a
  type assertion still needs a list of the methods to keep, so the real saving is smaller.
- **G** saves nothing in time. The stub list must name each twin's state machine too: stubbing only the twins' own
  methods saved 1.4 MB, not 7.9 MB.
- **No gain:** warnings off, a lower generic depth, a larger GC budget for ILC.
- **Small:** ILC searches a package class's properties for every method that `GoExtensionHost` keeps, 15 to 17 s.
  B cuts that to about 5 s.

## Against 1.26.11.1

The same program with those packages, folding turned off to match: 296 s and 220.1 MB. So this release added 50 s and
43 MB. `ж<T>` grew from 258,660 to 368,690 methods over nearly the same number of types (1,502 and 1,608).

## Proposed order

1. **A with B.** Mark the packages trimmable and keep only the methods that can be asked for. Largest cut that is shown
   to run. It needs the behavioral suite under a full trim first; I found no record of such a run
   ([`DECISION-twins-aot-size.md`](DECISION-twins-aot-size.md) lists it as never done on 2026-11-29).
2. **D.** Move the parts of `ж<T>` that do not depend on `T` into shared code. Bound on top of B: 49 s and 58 MB. It also
   helps every other program, but these are hot paths, so each move needs a speed check.
3. **C.** Keep a Go type's fields only when the program can reach the type, starting with the converted `runtime`. Bound on
   top of B: 41 s and 33 MB.
4. **G** alone is small, and A with B already removes most of it.

Not measured: Linux, macOS, other programs, and any effect of these cuts on running speed or start time.

<!-- How it was measured. Publish: `dotnet publish -c Release -r win-x64 -p:PublishAot=true` from an empty output folder,
     Target Performance Summary. ILC rows: the publish's own response file run again with ILC alone, one change per row,
     then linked with the publish's link arguments and run three times against `go build` 1.26.12's output. Phases: the
     main thread's stack sampled about twice a second. Sizes: ILC's mstat file. B to E and G: the keep marks removed or
     the bodies replaced (`throw null`) in COPIES of the published assemblies by a scratch tool; its control (copies
     written back unchanged) gave 207,003,136 bytes and 265 s against A's 207,011,328 and 255 s, so a rewritten arm can
     read up to about 10 s slow. A was read three times by ILC time: 255, 260, 257 s. The five default-size runs: 311
     (sampled), 320 (gen0 budget), 311 (warnings off), 311 and 308 (generic depth). A sixth, 347 s, was writing a 3.7 GB
     dependency graph and is left out.
     D's emptied bodies: publishView, viewOfSlow, tryFindView, findIn, nativeRootField, nativeFieldView, arrayView,
     publishArrayBacking, FromNumber, resolveInterior, pinnedArrayData, NilBoxOfChan, NilBoxOfKeyDims, UnaliasedRef and
     CgoPointerFieldSlot of the box, and GoMethodText's generic methods. Emptying also drops what they call.
     C, D and E stop at start. C's message is GoFieldMetadata's refusal of a struct with no field metadata
     (internal/syscall/windows FILE_MODE_INFORMATION). -->
