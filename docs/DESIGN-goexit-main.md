# `runtime.Goexit` from the main goroutine — a design

> **STATUS: IMPLEMENTED (C1, 2026-11-05; branch `claude/c1-goexit-main`), as ruled by COORD (D1: Q1 the hybrid
> marker, Q2 the entry point sized by a census and not built, Q3 Go's behaviour in the test host). See
> [As built](#as-built). PROPOSED by lane C2, 2026-10-25, on `claude/c2-design-goexit-main` from the 1.26 hop tip
> `9b0269c2e8`, as design only. It is ruled for the **first .2 seat**, not the hop. The
> mechanism changes the filter and the tail of golib's deferring frame, the hottest exception path the runtime has,
> and after the freeze that puts every roster row in its re-read set.
>
> This is option A of [the Goexit design record](phase4/DESIGN-goexit.md) §3. That record's option C, the shape
> golib ships today, refuses a Goexit from the main goroutine. It asks for the rulings listed in
> [Open questions](#open-questions).

## What Go does

`runtime.Goexit` ends the goroutine that calls it after running its deferred calls, and `recover()` in those calls
returns nil. Called from the main goroutine, it ends `main` without returning, and the program keeps running its other
goroutines. When none of them can run any more, the scheduler's dead-program check reports one of two fatal errors and
the process exits with status 2:

- **No user goroutine is left:**
  `fatal error: no goroutines (main called runtime.Goexit) - deadlock!`
- **Some are left, every one blocked, and no timer pending:**
  `fatal error: all goroutines are asleep - deadlock!`

Until then the program behaves normally. Another goroutine can call `os.Exit`, which ends the process with its own
status, or panic, which prints its report and exits 2.

A Goexit can reach `main` through a library. When a `seq` function passed to `iter.Pull` calls `runtime.Goexit`, the
next call to `next` propagates it into its caller, which can be `main`.

<!-- Go side read at go1.26.10: GOROOT/src/runtime/proc.go:6424-6426 (the grunning == 0 report) and :6468 (the
all-asleep report); GOROOT/src/iter/iter.go (next re-raises a seq's Goexit). Go's own tests of the shape:
GOROOT/src/runtime/crash_test.go TestGoexitDeadlock, TestGoexitCrash, TestGoexitInPanic,
TestRecoveredPanicAfterGoexit, TestRecoverBeforePanicAfterGoexit and TestRecoverBeforePanicAfterGoexit2. -->

## What go2cs does today

A Goexit on any goroutine other than main is fully supported: it throws golib's `GoexitException`, the deferring
frames run their deferred calls during the unwind, and the goroutine root swallows the exception. From the main
goroutine, `runtime.Goexit` throws `NotSupportedException` naming the Goexit design record, and the program exits 2
with that message instead of Go's.

<!-- src/core/runtime/managed_impl.cs:2122 (`if (!Goroutine.OnGoroutine)`), :2133 (`throw new GoexitException();`).
The goroutine root: src/core/golib/runtime/Goroutine.cs:669 (`public static bool OnGoroutine => t_current is { IsMain: false };`). -->

## Why the goroutine shape does not carry over

A converted program's `main` is the CLR entry point, and nothing catches an exception above it. When an exception
escapes the entry point, .NET runs the unhandled-exception handler and then ends the process **without running any
`finally` block** on the way out. A `GoexitException` thrown on the main thread would therefore skip every deferred call
in `main` and in the functions it is running, which Go runs first. Measured on linux/amd64 with .NET 10: a
`throw` inside nested `try`/`finally` blocks below `Main` printed the handler's line and none of the `finally` lines.

A Goexit from main therefore needs a frame that catches the exception above every deferred call it must run.

## The design

Every converted function that defers already has such a frame. Its emitted shape is a `try` whose `catch` is filtered
by `GoFrame.IsPanic` and whose `finally` ends in `ᒐ.Run()`, the call that runs the frame's deferred calls. A deferred
receiver-field call that the converter lowers into plain code sits in that same `finally`, so it is covered too.

<!-- src/tests/Behavioral/DeferFinallyLowering/main.cs.target:32 (`catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); }`,
`finally { if (ᒐd2) Ꮡx.DerefOrNull().b.done(); if (ᒐd1) Ꮡx.DerefOrNull().a.done(); ᒐ.Run(); }`). -->
<!-- 2026-11-30, the defer layout: when this was written the frame's catch read
`catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }` on its own line,
with the `finally` on the next. The frame now opens on the signature line and its whole tail is one line, cited
above. `ᒐ.Is` calls `GoFrame.IsPanic` and keeps the panic in the frame for `ᒐ.Capture()`, so the filter and the
design below are unchanged. -->

The design uses those frames as the chain of catch points:

1. **Goexit on main marks the main goroutine as exited** and throws a `GoexitException` that records it came from main.
2. **The innermost deferring frame catches it.** `GoFrame.IsPanic` accepts a main-goroutine `GoexitException` through a
   marker that `recover()` cannot observe, so the frame's `finally` runs its deferred calls and `recover()` in them
   returns nil, as it does for a goroutine's Goexit.
3. **`GoFrame.Run` throws a fresh main-goroutine `GoexitException` at its end.** An exception thrown from a `finally`
   replaces the `catch` block's `return`, so the function does not return to its caller. The next deferring frame out
   catches it in turn, and the chain repeats until the outermost one.
4. **The outermost throw reaches golib's main-thread backstop with every deferred call already run.** There the main
   thread parks. It waits on the live-goroutine registry, which signals when its count of user goroutines falls to
   zero, and then prints `fatal error: no goroutines (main called runtime.Goexit) - deadlock!` and exits 2.
5. **The dead-program check counts an exited main as blocked forever.** golib's forever-wait detector reports
   `all goroutines are asleep - deadlock!` when every remaining user goroutine sits in a wait nothing can end and no
   timer is pending; with main exited, the same rule applies to the goroutines that are left.

`os.Exit` and a panic on another goroutine keep their existing paths: both end the process from their own thread
while the main thread is parked.

<!-- The filter: src/core/golib/GoFrame.cs:1017 (`public static bool IsPanic(Exception ex, [NotNullWhen(true)] out PanicException? panic)`),
:1037 (`if (ex is not GoexitException)`). A Goexit raised INSIDE a deferred call is already caught there:
:420 (`catch (GoexitException goexit)`). The registry and the detector: src/core/golib/runtime/Goroutine.cs:1645
(`private static void Unregister(Goroutine goroutine)`), :1232 (`internal static bool AllGoroutinesForeverBlocked()`),
:1298 (`internal static bool IsProvableDeadlock(`). The backstop: src/core/golib/runtime/MainExit.cs:148
(`internal static void InstallBackstop(UnhandledExceptionEventHandler backstop) =>`). The deadlock text:
src/core/golib/runtime/FatalError.cs:16 (`return "all goroutines are asleep - deadlock!";`). -->

### What it leaves out

- **A plain C# `finally` with no deferring frame above it.** Hand-written golib or standard-library code on main's
  stack whose cleanup is a C# `finally`, and which has no converted deferring function above it, does not run that
  cleanup, because the exception still ends unhandled. Converted code is not affected: every Go `defer` sits in a
  deferring frame.
- **A deadlock on ordinary waits.** When the remaining goroutines block on ordinary channel or `sync` waits, Go reports
  "all goroutines are asleep" and golib keeps blocking. That is golib's existing rule for every program: only a wait
  nothing can end is provably dead in the managed runtime, where a timer, an I/O completion or a host thread can still
  wake a goroutine.

### The alternative

A generated entry point would catch above `main` itself, with no residual. go2cs-gen emits a class whose `Main`
calls the converted `main` inside a `try`, and the project's `StartupObject` names it. Converted code is unchanged, but
the csproj template gains the `StartupObject` line, so every program's project file moves. In the behavioral corpus
alone that is most of the projects, since most are programs. It also has to be squared with the test host, which
brings its own `Main`. This design does not recommend it for the size of the residual it removes.

<!-- Behavioral corpus at 9b0269c2e8: 854 of 937 tracked src/tests/Behavioral/*/*.csproj files are <OutputType>Exe. -->

## Owner and footprint

- **Owner: golib.** `GoFrame.cs` (the filter and the re-throw), `runtime/Goroutine.cs` (the exited-main state and the
  count signal), `runtime/MainExit.cs` and `runtime/CrashReport.cs` (the main-thread park), and `FatalError.cs` (the
  "no goroutines" text). Plus one hunk in the hand-owned `src/core/runtime/managed_impl.cs`, where the gate becomes the
  throw.
- **Converter and go2cs-gen:** no change.
- **Converted files:** none move. No standard-library code calls Goexit from the main goroutine; its callers
  (`iter.Pull`'s `next`, `os/user` on windows, `testing`) run on goroutines or on the test host's test goroutines.
- **Goldens:** one new behavioral project, `GoexitFromMain`. Nothing re-baselines.
- **Docs:** this note's as-built section; the Goexit design record (pointer to the as-built); the main conversion page's
  Defer / Panic / Recover section and the Reference manual-conversions page, both of which describe the gate.

## Risks

- **The hot exception path.** `GoFrame.IsPanic` runs for every exception that crosses a deferring frame, and
  `GoFrame.Run` runs at the end of every deferring call. The added work is one type test on the exception path and one
  flag test at `Run`'s end, with nothing on the normal return path. After the freeze, a change here puts every row in
  the re-read set, which is why it waits for the .2 seat.
- **A wrong catch.** If the filter accepted a goroutine's `GoexitException`, a goroutine's Goexit would stop at the
  first deferring frame and return to its caller. The marker must come only from the main goroutine, and the
  `GoexitDefers` guard must stay byte-identical.
- **Park and exit ordering.** The main thread parks inside the unhandled-exception handler while other threads may call
  `os.Exit` or report a panic. `MainExit` already serializes the fatal report and the process exit; the park must take
  part in that ordering rather than add a second exit path.

## Measurement plan

1. **Red first.** Each arm below fails at the tip on the gate's `NotSupportedException`.
2. **The arms,** in one behavioral project `GoexitFromMain`, each compared with `go run` on stdout, the first stderr
   line and the exit code:
   - (a) main defers run, `recover()` in them reads nil, a goroutine finishes its work, then the "no goroutines" fatal
     and exit 2;
   - (b) a goroutine calls `os.Exit(0)` after main's Goexit: exit 0;
   - (c) a goroutine panics after main's Goexit: its panic report, exit 2;
   - (d) the remaining goroutine sits in `select {}`: "all goroutines are asleep", exit 2;
   - (e) the Goexit is raised two deferring frames below `main`, so the re-throw chain runs;
   - (f) the Goexit reaches `main` through `iter.Pull`.
3. **Controls.** `GoexitDefers` (the goroutine shape) and `GoroutinePanicExitCode` stay byte-identical, and GolibTests
   pass in Debug and Release.
4. **Re-reads.** At the .2 seat, the rows the seat's train re-reads; the small rows that exercise Goexit (`sync`'s
   `TestOnceFuncGoexit`, `iter`'s pull tests, `testing`'s panic tests) are read first. The runtime row's own Goexit tests
   build their child programs with the real Go toolchain, so they do not reach this path.
5. **Cost.** The Performance suite's panic and defer cases, JIT and Native AOT, before and after.

## As built

Built as designed, with the rulings below; the rest of this note is the design as proposed.

- **Q1, the marker: the hybrid.** The thrown type stays `GoexitException`, now carrying `FromMain`.
  `GoFrame.IsPanic` answers a from-main one with an internal, non-recoverable `MainGoexitMarker`, which is never
  thrown, so the five sites that catch `PanicException` by type (golib `channel.cs` three times, the test host's
  `TestExecution.cs`, runtime `managed_impl.cs`) never see one. `GoFrame.Capture` parks nothing for the marker and
  sets the thread's `MainGoexitCaught`. The frame's `Run` claims that mark on entry, as it claims a panic, so a frame
  called from another frame's deferred sequence leaves it alone. Its deferred calls run with nothing recoverable, and
  it throws a fresh from-main Goexit from its `finally`. A recovered panic in a deferred call lets the Goexit go on
  (Go's `TestRecoveredPanicAfterGoexit`); an unrecovered one replaces it. `Run`'s own loop filter excludes
  `GoexitException`, so a from-main Goexit raised by a deferred call takes the existing Goexit path through it.
- **Departure from step 1:** main is marked exited at the PARK, once its deferred calls have all run, not when Goexit
  is called. While its deferred calls run, main is running, in Go as here.
- **The park** (`golib.MainGoexit.Park`) runs from `MainExit`'s backstop wrapper, BEFORE the wrapper claims a crash
  report: claiming one would make a goroutine that panics later wait behind a report main never writes. It waits for
  the other user goroutines, prints Go's line alone (Go prints no traceback: there is no goroutine left), and exits 2.
  A fatal report already begun on another goroutine wins.
- **Step 5** is an `IsProvableDeadlock` overload taking `mainExited`; the pinned two-argument decision table is
  unchanged.
- **Q3, the test host:** `RunTests` catches main's Goexit around `TestMain` on its own thread and parks there, so
  `Task.Wait` never wraps it in an `AggregateException`.
- **A thread with no goroutine identity** keeps a `NotSupportedException`, reworded: it has no goroutine to end.
- **Q2, the generated entry point: sized, NOT built.** The census COORD ordered, of hand-written `try`/`finally` that
  user code can reach below a main Goexit, found no live, observable case. A `finally` is skipped only above main's
  outermost DEFERRING frame, and every converted Go `defer` is one, so only hand-written C# that calls user code
  inside a `finally` with no converted deferring frame above it counts:
  - `sync.OnceFunc`/`OnceValue`/`OnceValues` (hand-owned `oncefunc.cs`): the `finally` clears `f`, which nothing can
    observe, and `Once.Do` above it is converted, so its deferring frame is a handler anyway. `recordUnwind` now reads
    a `null` value from the marker, the value it already held for a Goexit.
  - `sync.Mutex.Lock` (hand-owned `mutex.cs`): the `finally` wraps `gate.Wait()`, which runs no user code.
  - Park scopes: a parked thread cannot raise a Goexit, and an exited main is left out of the deadlock check.
  - `iter.Pull`'s `next` is converted; the Goexit is raised after the coroutine switch returns.
  The remaining hand-owned `finally` blocks are syscall and host plumbing that calls no user callback.

**Readings** (linux cloud box, Release, master `8aaa6cebc` as base):

- `GoexitFromMain`: every arm red at the base on the gate's `NotSupportedException`; after, all six arms match
  `go run` byte for byte. The behavioral runner passes it and `GoexitDefers` in all four phases, and
  `GoroutinePanicExitCode`.
- GolibTests: 2402 total, 0 failed, 47 skipped, `MainGoexitTests` (six methods) among them.
- Cost: the Performance suite has no panic or defer row, so the measurement was a one-axis A/B outside it. One Go
  program (20M calls of a function with one deferred closure; 200K panics recovered by the frame's own deferred call),
  converted once and built twice against the two golib builds, 9 alternating runs each, default tiering, 4 cores:

  | | defer ns/op, median (min..max) | panic+recover ns/op, median (min..max) |
  |:--|--:|--:|
  | base `8aaa6cebc` | 43.18 (40.99..47.99) | 3424.2 (3336.4..3866.3) |
  | this change | 43.72 (41.71..46.26) | 3465.8 (3301.1..3964.1) |

  Both deltas are inside the single-process spread, and the floors split in opposite directions (+0.72 ns, -35 ns):
  no cost is separable at this resolution. Go reads 5.47 and 248.5 on the same box. Native AOT was not measured.

### Amendment, 2026-11-09: step 4's re-reads

Read on windows/amd64 at master `0bbe3ab6e5`, which contains this change (`84ed9400b6`).
- Configuration: Release, tiered JIT off; go1.26.10, .NET SDK 10.0.403.
- Method: each row was read alone through `run-validated-sweep.ps1 -Filter <row> -Exact`, against its banked
  1.26.10.3 page. Each reading was predicted before the launch, and each matched its prediction.
- Hardware: no WHEA event across the three rows.

| row | banked: matched, disclosed | read | drift | the Goexit verdicts, Go / C# |
|:--|--:|:--|--:|:--|
| `sync` | 48, 9 | PASS at 48 | 0 | `TestOnceFuncGoexit` pass / pass |
| `iter` | 28, 0 | PASS at 28 | 0 | `TestPullGoexit` and `TestPull2Goexit`, each with `/next` and `/stop`: six, all pass / pass |
| `testing` | 82, 3 | PASS at 82 | 0 | `TestGoexitInCleanupAfterPanicHelper` pass / pass |

- `testing`'s `TestMorePanic` stays disclosed (host-identity) and reads pass / fail, as banked.
  - Its failing case is a `runtime.Goexit` in `t.Cleanup` after a panic.
  - That case's divergence is the test host's crash report, not this path.
- `testing`'s `TestCleanupCalledEvenAfterGoexit` stays unconverted: it needs unsupported testing internals.
- The runtime row was not re-read. Its own Goexit tests build their child programs with the real Go toolchain (step 4).
- **Step 5, the cost under Native AOT: not measured, by ruling** (COORD, 2026-11-09). Goexit from main is not a hot
  path. The JIT A/B above stands as the cost reading.

### Amendment, 2027-01-01: a pending timer keeps the program running (J674)

The park waited for the other user goroutines only, so a main that called `runtime.Goexit` with a `time.AfterFunc`
pending and no goroutine left died at once with "no goroutines (main called runtime.Goexit) - deadlock!", exit
status 2. Go runs the function: it does not reach its dead-program check while a timer heap holds a timer. A function
set by `time.AfterFunc`, a context's deadline among them, then ends the program with `os.Exit`, starts a goroutine or
sets the next timer, and only when the heaps are empty and no goroutine is left does Go report.

- **Which timers count.** Go holds a channel timer (`time.NewTimer`, `time.NewTicker`, `time.After`) in a heap only
  while a goroutine waits on its channel (`timer.needsAdd`: `!t.isChan || t.blocked > 0`). With no goroutine left
  nobody waits, so such a timer does not keep the program running, and a program that leaves one unread still gets
  the report at once. golib keeps every armed timer in its one heap, so `GoTimer` now takes whether it is a channel
  timer (a third constructor argument, which package time passes from its `IsChan`) and counts the armed channel
  timers apart. `GoTimer.AnyPendingBesideChannelTimers` is what is left: function timers, I/O deadlines, and every
  timer under `GODEBUG=asynctimerchan=1`, where package time hands the runtime no channel and Go holds the timer in
  a heap until it fires.
- **The park's condition** (`MainGoexit.NothingLeft`) is read at one instant: the goroutine count first and the timers
  after it, between two equal readings of the deadlock epoch, which every goroutine's registration moves inside its
  `go` statement. A callback that is running counts until it has returned, so the goroutine it starts is either
  counted or has moved the epoch.
- **The deadlock report is unchanged.** With goroutines left and all of them asleep, any armed timer still holds the
  report back (`GoTimer.AnyPending`), a channel timer nobody reads among them ("Some deadlocks hang" in
  [Limitations](Limitations.md)).
- **Not covered.** A finalizer that is queued when the last goroutine ends is not waited for. A program that imports
  `net` and is built with cgo gets no report from Go after main's Goexit and hangs (read with a listener open and
  nothing else: Go was still running after five seconds, and reported at once when built with `CGO_ENABLED=0`);
  here it gets the report. Windows and macOS were not run.

**Readings** (a 4-core cloud box, linux x64, Release, Go 1.26.12 beside, master `16ac030dfd` as base):

- `GoexitFromMainTimers` (13 arms, each a child process): Go gives the same output in 15 runs of 15 and under
  `GOMAXPROCS=1`. Published 1.26.12.3 differs on 9 arms in 8 runs of 8 (a to h and l: the report in place of the
  timer's work). With this change the behavioral runner passes it in all four phases, by default and with `--mn`, and
  the same program equals Go in 8 runs of 8, with server GC, with tiered compilation off, with `GO2CS_DEADLOCK=0`
  and as a Native AOT image (3 runs).
- An I/O deadline: `r.SetReadDeadline` 700 ms ahead on a pipe nobody reads, then main's Goexit. Go reports after
  0.71 s; this change after 1.24 to 1.27 s of process time (1.26.12.3: 0.57 to 0.65 s, the process start alone).
- `GoexitFromMain` and `GoexitDefers` pass as before, by default and with `--mn`. A program of 45 children (21 that
  wait on I/O, signals, sleeps and locks, 17 that are dead, 7 that exit, panic or call Goexit) reads as on 1.26.12.3
  but for the one child that had this fault.


## Open questions

Ruled by COORD on 2026-11-05; the rulings are recorded under [As built](#as-built).

1. **The marker's shape.** `IsPanic`'s `out` parameter is a `PanicException` that `recover()` reads. The marker can be a
   dedicated non-recoverable subclass, or the filter can return the exception through a second channel. The first keeps
   the emitted `catch` unchanged.
2. **The alternative's future.** If the residual of hand-written `finally` blocks ever matters, the generated entry point
   can follow as its own increment. Should the .2 seat size it alongside?
3. **The test host.** A test binary's `TestMain` runs on the main goroutine. This design covers it the same way, through
   the deferring frames above the Goexit; whether the test host should instead treat it as a failed run is a separate
   choice.

<!-- Provenance. Lane C2, 2026-10-25. The sizing this note expands: COORD inbox 2026-10-25T19:05:37Z, ruled the same
day: deferred to the first .2 seat, write the design now. The .NET measurement: a net10.0 console program with
`AppDomain.CurrentDomain.UnhandledException += (s, e) => { Console.WriteLine("handler " + …); Environment.Exit(2); };`
and `try { Inner(); } finally { Console.WriteLine("finally main"); }` around a throwing `Inner` that has its own
finally printed only "handler X" and exited 2, on linux/amd64, .NET SDK 10.0.112. -->
