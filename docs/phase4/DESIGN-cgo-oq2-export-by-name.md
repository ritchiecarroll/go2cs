# cgo OQ-2: C calls an `//export` by its name

Status: **DESIGN, for P3's read; G confirmed §6. Ruled for .6** (COORD 2026-11-29T04:12:49Z: go-sqlite3's default
build has no by-name call, §9). §4.5's `-z defs` half ships alone for .5 (branch `claude/h-cgo-zdefs`). Owner H. Branch `claude/h-cgo-oq2-design`, on cgo Phase 5's tip
61e25054c8 (P3 CLEAR, waiting for train 20). Assigned by COORD 2026-11-29T03:54:53Z with the owner's approval. It is
the next cgo increment after Phase 5 ([DESIGN-cgo-phase5-same-thread.md](DESIGN-cgo-phase5-same-thread.md) §8, OQ-2).

Every claim about Go is read at the corpus pin, go1.26.11. Every claim about go2cs is read at 61e25054c8. Nothing in
this note was run: the claims are read from source, and §8 lists the predictions the red step measures.

## 1. The shape

Phase 5 takes an export's ADDRESS from Go: `(*[0]byte)(C.f)` hands C the thunk `fᴍexport`. OQ-2 is the other way in.
The package's own C calls the export by its C name:

```c
/* own.c, or a static function in a preamble */
extern int unlock_notify_wait(sqlite3 *db);      /* or #include "_cgo_export.h" */
int _sqlite3_step_blocking(sqlite3_stmt *stmt) { ... rv = unlock_notify_wait(db); ... }
```

Under go, cmd/cgo writes a C definition of each export into `_cgo_export.c`, and cmd/go links it with every other C
object of the package:
- `writeExports` (cmd/cgo out.go:951) writes `int f(int v) { ... crosscall2(_cgoexp<prefix>_f, &_cgo_a, <size>,
  _cgo_ctxt); return _cgo_a.r0; }` (out.go:1112). It packs the arguments into a frame struct, calls the Go wrapper
  through `crosscall2`, and reads the results back out of the same frame.
- The prototype goes into `_cgo_export.h`, after the preambles of the files that hold exports (cmd/cgo main.go:608).
- cmd/go compiles `_cgo_export.c` with the package's C (exec.go:2984) and puts the object directory on `-I`
  (exec.go:2979), so a C file can `#include "_cgo_export.h"`.

The Go side of that frame is the wrapper go2cs already reads, `_cgoexp<prefix>_f(a *struct{p0 ...; r0 ...})` in
cmd/cgo's types file. Phase 5's E1 builds the thunk from it.

## 2. Where it is today (read, not measured)

The side build (Phase 4/4b) compiles a package's preambles and its own `.c` files into one library. It never compiles
`_cgo_export.c`, so the name `f` has no definition in it:

| Target | What happens today (predicted, §8) |
|---|---|
| any, with `#include "_cgo_export.h"` | the compile fails: the header does not exist. The side build refuses with the compiler's text |
| windows (an `extern` declaration, no header) | the link fails on the undefined `f`: refused with the linker's text |
| darwin (the same) | ld refuses undefined symbols by default: refused with the linker's text |
| linux (the same) | `-shared` admits the undefined `f`. The library links, the conversion succeeds, and the process dies with "symbol lookup error" at the first call that reaches `f` |

The linux row is a silent gap: it converts and then dies. §4.5 closes it, whether or not the rest lands.

## 3. The design: compile cmd/cgo's own `_cgo_export.c`, and supply its four runtime names

go2cs writes no C spelling of any export's types. It compiles the C that cmd/cgo writes, unchanged, and supplies the
four names that C expects from Go's runtime:

1. **cmd/cgo's outputs.** For a package with at least one `//export` and a side build, the route runs cmd/cgo itself:
   `go tool cgo -objdir <tmp> -importpath <path> -- -I <tmp> <CgoCPPFLAGS> <CgoCFLAGS> <CgoFiles>`. This is the
   command cmd/go runs (exec.go:3061). It runs with the listing the route already checks against cmd/go's allowlist
   (cgoSideList and cgoFlagsAllowed, P3's MUST on 4b: one listing, checked and compiled with), in the load's
   environment and CC. It yields `_cgo_export.h` and `_cgo_export.c`.
2. **The header on the include path.** Every side-build compile, both preamble units and own sources, gains
   `-I <tmp>`, as cmd/go adds it. A file that includes `_cgo_export.h` now compiles. A file that does not include it
   compiles to the same object as before, so the compile is unchanged.
3. **`_cgo_export.c`, compiled and linked as cmd/go links it**, with `-fvisibility=hidden` (§4.4).
4. **The runtime shim**, one generated unit, `go2cs_cgo_exports.side.c`, with hidden visibility. It defines:
   - `crosscall2(fn, a, n, ctxt)`, which calls `fn(a)`;
   - `_cgo_wait_runtime_init_done` (returns 0), `_cgo_release_context` (a no-op), `_cgo_topofstack` (returns 0).
     These are cmd/cgo's own `_cgo_main.c` stubs (out.go:64-67): the runtime work they stand for is the
     goroutine's, and the thunk does it (§5).
   - for each export `f`, `void _cgoexp<prefix>_f(void *a)`, which calls through slot `i` of an exported, writable
     table, `go2cs_cgo_exports`. It tests the slot first: an empty slot prints "cgo export f called before go2cs
     bound it" to stderr and aborts (§4.6).

   The names `_cgoexp<prefix>_f` are read from `_cgo_export.c`'s object, as its undefined references. The table is
   indexed by export, never by the hash, so cmd/cgo's prefix needs to match nothing.
5. **The frame thunk** `fᴍframe(nint a)`, `[UnmanagedCallersOnly(CallConvCdecl)]`, beside Phase 5's `fᴍexport`:
   - it reads p0..pN out of the frame at the Go struct's offsets (types.Sizes for the target);
   - it runs the same body as `fᴍexport`;
   - it writes r0 back into the frame.

   cmd/cgo packs the C struct with explicit padding so that it agrees with the Go struct (out.go, the `argField`
   comment). That agreement is what the thunk reads, so the frame layout is cmd/cgo's contract and not go2cs's.
   The common body is lifted out of `fᴍexport` into a private static method. C# forbids a managed call to an
   `[UnmanagedCallersOnly]` method, and calling back through its own function pointer would add a needless GC
   transition.
6. **The slot write.** The pseudo-package writes `&fᴍframe` into `go2cs_cgo_exports[i]` when it first reads the side
   library's tables, before any C call into that library can run. That same read is the one that resolves
   `ᴍside<n>`. C reaches `f` by name from inside such a call (§4.1), after the write. The one way in before it is C
   that runs at load: a constructor, or DllMain, calling an export while the library is being loaded. Go waits for
   its runtime there (`_cgo_wait_runtime_init_done`), and the shim stubs that wait to 0, so the empty slot is caught
   by name instead (§4.6, COORD's NIT on G's confirmation, 2026-11-29T04:14:48Z).

What falls out of it for free:
- **C taking `&f`** gets the C wrapper too, which works the same way.
- **Go calling its own export through C** (`C.f` with a prototype in a preamble): the side build's classifier finds
  `f` defined globally by another object (`_cgo_export.c`) and side-builds it (cgoSideClassify's third arm). Today
  that name is refused as unbound.

## 4. Refusals, by name

1. **A C caller on a thread no goroutine entered C from:** it ends the program by name at run time, as Phase 5
   does. The frame thunk runs `GoCgoCallback.Enter` first.
2. **A by-name reference to an export outside the slice** (a method, more than one result, a parameter that is not
   C, or a result that is not a scalar): refused at conversion, naming the C object and the export. The object read
   gains an undefined-reference flag (cgoObjectSymbols today reports definitions only), and no frame thunk is
   emitted for such an export. This is Phase 5's lazy refusal, moved from the use of `C.f` in Go to the C reference.
   An out-of-slice export nothing names in C still converts as a plain Go function.
3. **cmd/cgo fails on our run:** refused with its output, as a side-build compile failure is today (cgoSideFailure).
4. **A `_cgoexp` reference in `_cgo_export.o` that matches no export the converter read, or one the converter read
   that is not referenced:** cmd/cgo's output changed shape. The package is refused by name, as Phase 5 refuses a
   wrapper with no `//go:cgo_export_dynamic` line.
5. **An undefined symbol at the side link:** linux links with `-Wl,-z,defs`, so all three targets refuse it with the
   linker's text, and the conversion fails instead of the process. The visible case is C calling ANOTHER package's
   export by name. Go links every package's C into one binary, while go2cs builds one side library per package, so
   that reference stays refused. This half is independent of OQ-2 and closes §2's linux row by itself. It ships
   first, alone, for .5 (COORD's ruling 2), with a red arm that converts and dies at run time on linux today.
6. **An export called before go2cs bound it** (C that runs at load, §3.6): the shim's slot test prints
   "cgo export f called before go2cs bound it" and aborts. A run-time end by name, as the foreign-thread case.

Hidden visibility (§3.3, §3.4) keeps each package's export definitions and shim private to its library on ELF and
Mach-O. Windows exports only what is marked `dllexport`, which is the table and nothing else. So no other library
can bind to `f`, and §4.5's refusal is the only answer to a cross-package reference.

## 5. Threads and the panic (unchanged from Phase 5)

The frame thunk's body is `fᴍexport`'s, step for step:
- `GoCgoCallback.Enter` (the same-thread check, and the short-circuit after a recorded panic);
- the runtime crossing, `syscallCallbackEnter`/`Exit`, with `CrossingFailed` on a throw;
- the Go call, with `GoCgoCallback.Panicked` on a panic.

OQ-1 option (ii) holds as ruled: a panic is recorded, C gets the zero value, and `GoNativeCall.Exit` rethrows last.
For a by-name call, "C gets the zero value" is the frame's r0, which cmd/cgo's wrapper zeroes before the call (its
`_cgo_zero` static), so no write is needed on the panic path.

Same-thread only. A by-name call from a thread a C library made is OQ-3, which is out by ruling.

## 6. M:N (G's read)

Nothing new reaches the scheduler. A by-name entry is the same crossing as a pointer entry: the C wrapper's
`crosscall2` calls the shim, the shim calls `fᴍframe`, and `fᴍframe` runs Phase 5's sequence. §9's rulings (a)-(d)
apply unchanged. **G confirmed: no new M:N ruling** (COORD 2026-11-29T04:14:48Z). One M:N arm, F2 (§7), is the REAL
unlock_notify shape, two exports on two goroutines:
- goroutine A calls C, and that C calls the export `wait` BY NAME, which parks on a channel inside the callback;
- goroutine B calls C, and that C calls the export `notify` back, which sends on A's channel from inside its
  callback, while B holds the only P (GOMAXPROCS=1).

It runs against go, under GO2CS_MN=1, and its reading must end with `blocked=0 p-free=1` and show `handoffs>=1`
(the harness's `mnHandoff`, as Phase 5's r1).

## 7. Red first, gates, size

**Red:** `TestCgoPhase5ByName...` arms, added to the Phase 5 harness (`cgoPhase5_test.go`), each against `go run`:

| Arm | Shape |
|---|---|
| N1 | an own `.c` calls an export through an `extern` declaration |
| N2 | an own `.c` includes `_cgo_export.h` and calls an export |
| N3 | a static function in a preamble calls an export by name (go-sqlite3's vtable shape) |
| N4 | C takes `&f` itself and calls it through a pointer |
| N5 | Go calls its own export through C (`C.f`) |
| N6 | a panic in an export called by name, recovered by the Go caller (OQ-1 parity), and unrecovered (exit code and panic line, as Phase 5's `panicLine`) |
| N7 | nesting: Go -> C -> f by name -> C -> f by name |
| F2 | the M:N arm (§6): A parks in `wait` called by name, B sends from `notify`'s callback holding the only P; gated on `handoffs>=1` and `blocked=0 p-free=1` |
| N8 | an export called from a C constructor at load: ends by name, "cgo export f called before go2cs bound it" (§4.6). What go does there (its wrapper waits for a runtime that has not started) is read first and recorded; the row asserts go2cs's text and exit code |
| R1 | refused: an out-of-slice export named in C. The refusal names the object and the export (offline row) |
| R2 | refused: an export of another package named in C. The side link refuses on all three targets (linux through `-z defs`) |

**Offline rows:** the shim text (golden); the frame thunk's emission (golden, with a three-parameter export whose
padding is not zero); the undefined-reference reader on all three object formats; the shape-change refusal (§4.4).
Each row carries a control that turns it red.

**Gates (as Phase 5):** unfiltered go test (repoguard included); GolibTests R/D if golib moves (no golib change is
planned); converter-cgo ×3; cgo-e2e ×4 with the new arms; the M:N arm named; CNR. The prediction for CNR is zero
drift: no behavioral package has an export.

**Size: about 2.5 days of H.**
- 1.5 days for the converter:
  - the cmd/cgo run;
  - the shim and the slot write;
  - the frame thunk, with the body lifted out;
  - the undefined-reference reader;
  - `-z defs`;
  - the refusals.
- 0.5 day for the hosted rounds on four flavours.
- 0.5 day of fold margin.

It fits .5 only if it is seated about three working days before the freeze. Otherwise it is .6. COORD has the
freeze date.

## 8. Predictions the red step measures

1. §2's four rows, each read on its own target before any cure.
2. `go tool cgo` run by the route writes `_cgo_export.c` that compiles under zig on all three targets with the
   listing's flags and nothing else.
3. The `_cgoexp` names in our run's `_cgo_export.o` are exactly one per export.
4. A package with exports and no by-name reference converts byte-identically, before and after.

## 9. What this does and does not buy go-sqlite3

COORD's assignment names go-sqlite3. Read at v1.14.53 (the census module cache):
- **Its default build has no by-name call.** Its nine default-build exports (callback.go:35-85) are all handed to
  SQLite as addresses, which Phase 5 covers. The showcase gate needs the cross-file gap, not OQ-2.
- **`sqlite_unlock_notify`** (a build tag): sqlite3_opt_unlock_notify.c calls `unlock_notify_wait(db *C.sqlite3)`
  by name (lines 14, 31, 56, 81). Its parameter is a pointer to a C struct, which is inside the slice. OQ-2 reaches
  it.
- **`sqlite_vtable`** (a build tag): twelve exports, called by name from static functions in the preamble
  (sqlite3_opt_vtable.go, cXInit at line 43 calls goMInit). `goMInit` takes `argv **C.char` and `pzErr **C.char`: a
  pointer to a C pointer, which Phase 5's parameter slice refuses (cgoExportParamOf). OQ-2 reaches it only with that
  widening, which is a separate row: small, and sized when it is taken.

