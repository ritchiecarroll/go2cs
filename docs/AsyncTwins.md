# Async twins: goroutines on a small pool of threads

By default, each goroutine in a converted program runs on its own operating-system thread, and a goroutine that waits,
on a channel, a lock or a timer, keeps its thread while it waits. That works up to a few thousand goroutines. Go runs
goroutines on a small pool of threads instead: one that waits gives its thread back, and another runs on it. **Async
twins** let a converted program work the same way, on a pool of threads that stays small however many goroutines wait.
A program with 100,000 goroutines waiting on a channel runs on fewer than 30 threads with them, and ends with an error
on Linux without them. They change how many threads a program uses, not what it prints.
<!-- 2026-12-23 (C5), dbcca8e098, linux-x64, vm.max_map_count 65530, n goroutines each receiving once from one channel: with
     the scheduler 5,000 / 20,000 / 100,000 end in 1 / 1 / 2 s with 22 / 22 / 27 threads; without it 5,000 runs and 20,000
     ends with "Out of memory.", exit 134. -->

**When to use them, and when not.** Try them when your program keeps thousands of goroutines waiting at the same time on
channels, timers or a `select`, and runs out of threads or memory. Leave them alone otherwise. A program with a few
hundred goroutines, or one that mostly computes, gains nothing. A network server gains little: a goroutine that waits
for a connection to send or receive keeps its thread. They are experimental, some common ways to wait
[still hold a thread](#waits-that-hold-a-thread), and a program that deadlocks hangs where it would otherwise stop with
Go's error ([Limits](#limits)).

Nothing changes unless you ask for it: a program gets twins only when it is built with them and started with the
scheduler switched on. Your Go source and the converted C# stay the same.

In short, for a converted program whose project file is `pool.csproj`:

```shell
dotnet build -c Release -p:GoTwinsFor=pool pool.csproj
GO2CS_MN=1 GO2CS_MN_READING=1 dotnet run -c Release --no-build --project pool.csproj
```

The program prints what it always prints, and a line that starts with `READING go-scheduler` when it exits.
[How to opt in](#how-to-opt-in) explains both commands and what the line tells you.

Only the environment variables and build properties named on this page are supported. Others that you find in the
generated files or in golib may change or go away in any release.
<!-- 2026-11-24 (P4, row 18; COORD 2026-11-21 15:45Z, the owner's request; G's fact sheet 16:07Z and its correction
     23:39Z, re-read at master cb6def82a2). Written against master cb6def82a2. Passages marked (b)-dependent describe
     the standard library as it ships twinned or not; COORD names the shipping form when .5's scope freezes, and each
     is one edit.
     2026-11-29 (G, row 17): the shipping form is TWINNED; the (b)-dependent passages are rewritten for it. -->


## What an async twin is

An async twin is a second copy of a function that can wait without holding a thread. The source generator in every
converted project writes it beside the function, with the same name followed by `ꞏtwin`. Where the function blocks
its thread, its twin **parks**: it returns to the scheduler, which runs another goroutine on the same thread, and the
goroutine resumes, on whichever thread is free, when what it waited for arrives.

The twin of a function returns a task, a `GoTask` (or a `GoTask<T>` for a result), and its body awaits the twins of
the functions it calls. So a goroutine started on a twin runs as a chain of twins, each awaiting the next, down to the
operation that actually waits: a channel send or receive, a `select`, a `time.Sleep` or a `sync.WaitGroup.Wait`. A
`sync.Mutex.Lock` that has to wait parks as well, but only inside a function that can also wait on one of those
([Which code gets twins](#which-code-gets-twins)).

A public function that can never wait still gets a twin, so every caller can await it the same way. That twin is a
**forwarder**: it calls the plain function and returns a task that has already completed.

You do not call twins, and you do not see them in your converted code. The generator writes them into the build, and
the converted program's entry point starts `main`'s twin when the program is built with twins.

## Which code gets twins

- **Your projects, when you build them with twins.** Every public member of the converted code gets a twin:
  functions, methods, promoted methods of embedded structs and interface members. Members that are not public get one
  where the analysis needs it.
- **The standard library.** Every converted package of the standard library is built with twins, so a
  standard-library call from a twinned program that waits on a channel, a `select` or a timer usually parks as your own
  code does. `sync.RWMutex` does not. A call that waits in the operating system, such as a file or network read, still
  keeps its thread (see [Waits that hold a thread](#waits-that-hold-a-thread)). The `go.*` packages carry their twins
  from 1.26.12.1; those published as 1.26.11.1 carry none ([Limits](#limits)).
  <!-- Row 17 (G, 2026-11-29; the owner's ruling of 2026-11-27, COORD's of 2026-11-29): GoStdlibTwins defaults to
       true in src/core/Directory.Build.props, so the build, and push-nuget.ps1's pack of it, twin every converted
       package but golib and the hand-owned ones (repoguard TestStdlibTwinsDefaultOn). The size this costs a Native
       AOT executable is P4's KnownIssues entry, native-aot-async-twins-size. -->
- **Three operations, written by hand.** `sync.Mutex.Lock`, `sync.WaitGroup.Wait` and `time.Sleep` have twins written
  by hand. A `time.Sleep` parks in any twinned function, and so does a `sync.WaitGroup.Wait` that has to wait. A
  `sync.Mutex.Lock` that has to wait parks only inside a function that can also wait on something else: a channel
  operation, a `select`, a `time.Sleep`, or a call that parks; or in a function literal that a `go` statement starts.
  Any other function whose only wait is `Lock` keeps its plain form, and a contended `Lock` there blocks its thread.
  Channel operations and `select` park in the runtime library itself.
  <!-- src/core/sync/mutex.cs, Lockꞏtwin: [GoParkWeak], "a call to Lock never makes its caller a twin"
       (P3's read, 2026-11-24). src/core/time/time_impl.cs, Sleepꞏtwin: no weak mark. src/core/sync/waitgroup.cs,
       Waitꞏtwin: "NOT WEAK: a Wait with a non-zero count always parks" (merge 6b75691b6a). -->
- **Hand-written bodies.** A function whose body is written by hand rather than converted gets a forwarder twin,
  unless its author wrote the twin too, as for `sync.Mutex.Lock`. A forwarder runs the plain body, so a wait inside it
  keeps the thread.
- **Generic code.** A generic function that waits gets a twin, for the calls in its own project. Methods of generic
  types and members of generic interfaces get none: a call to one of them is a plain call.
- **A function literal stored in a package-level variable** gets no twin, so a goroutine that runs it stays on a
  thread, whatever it waits on: `var units = []unit{ {run: func() { ... }} }`. Move its body to a named function and
  store the name. To see whether your goroutines park, run with `GO2CS_MN_READING=1`: a `parks=` count near zero in
  the line it prints at exit means that they do not.
  <!-- 2026-12-23 (C1): the concurrency reviewer's programs at 7cc3e2bd64, 70 and 21 units in such a table: parks=70 and
       20 to 21 (one per unit) and up to 947 threads; with the bodies in named functions, 138 to 152 and 1,243 to 1,246
       parks on 27 to 34 and 17 to 18 threads. Output equal to Go's in every run of both. -->
- **Variadic standard-library functions that can wait.** A twin calls another assembly's twin only when every
  parameter type matches, and the twin of a variadic member such as `fmt.Fprintf`, `fmt.Fprintln` or
  `text/template.HTMLEscaper` declares its last parameter differently. So a call to one from your twinned code is a
  plain call: if it waits, as `fmt.Fprintf` to a writer that blocks does, the goroutine keeps its thread until it
  returns. The result is the same.
  <!-- 2026-11-30 (P4): COORD inbox/P4 20261130T083406Z; G's row 17 census (COORD inbox 20261130T083326Z-G.md, item
       3) at 0f5284ac67: 27 of the standard library's 1743 forwarders park, all with a variadic tail (fmt 12,
       text/template 4, go/doc 2, internal/testenv 2, one each in seven more packages; sync and time 0). Each
       forwarder declares the tail as go.slice<T> where the plain member declares `params`, and HasTwinMember
       (TwinGenerator.cs) needs every parameter type to match, so no twin in another assembly binds one. G's probe (a
       goroutine parks, then calls fmt.Fprintln/Fprintf/Fprint) matches Go in default mode and with mn=1, and its
       twin's emission calls fmt.Fprintln plain. Whether a variadic member's twin ever binds across assemblies is not
       checked (G); BOARD row 2026-11-30, P4, OPEN, owner G. -->
<!-- docs/phase4/DESIGN-mn-twin-set.md section 3: R1 population (promoted-method forwarders, interface members), R3
     forwarders, R5 hand-owned members get the forwarder unless an author-written twin replaces it, R6 unexported,
     E1 generic exclusion. Frame naming: src/core/runtime/managed_impl.cs (goTwinOrigin, "A twin's frame is named, and
     started, as the function it was generated from"). -->


## Waits that hold a thread

These waits work, and the program prints the same, but each goroutine in one of them holds a thread, as it does without
twins. **The build does not warn about them.** Where one matters, the form on the right parks.

| Holds its thread | Write instead |
|---|---|
| A wait inside a deferred function, `defer func() { <-s }()` | the wait as a statement at the end of the function, where a panic need not reach it |
| `sync.RWMutex`, `Lock` and `RLock` | a `sync.Mutex`, where readers need not share it |
| `sync.Mutex.Lock` in a function that waits on nothing else | nothing, when the lock is held briefly |
| A method taken as a value, `f := x.run` and then `f(ch)` | `x.run(ch)`; through an interface it parks too |
| A method of a generic type | a function, generic or not |
| A `range` over, or a send on, a channel whose type is a type parameter, `[C ~chan E, E any]` | the parameter `chan E` |
| A network read, write or accept, and so an HTTP request | nothing yet. Go parks these |
| A file read, a cgo or system call | nothing: Go gives these a thread as well |

A worker pool in its usual form parks, and is a good first try:

```go
func worker(jobs <-chan int, out chan<- int, wg *sync.WaitGroup) {
    defer wg.Done()
    for j := range jobs {
        out <- j * j
    }
}
```

With 400 such workers, a program uses more than 400 threads without the scheduler and fewer than 30 with it (measured on
linux/amd64 with four processors).
<!-- 2026-12-23 (C5), a stranger's walk, linux-x64, GOMAXPROCS 4, 400 goroutines each, output equal to Go's in every run.
     parks / peak-os-threads at 906f4ea721: the pool with range, a sleep and a mutex 5,726 / 16, without the mutex 6,095 / 26
     (414 threads without the scheduler); range over a channel 2,400 / 22; send on a defined channel type 402 / 16; receive in
     a deferred literal 2 / 414; RWMutex.RLock and Lock 2 / 414; Mutex.Lock in a method 2 / 415, in a go literal 402 / 21; a
     method value 100 of 300 goroutines held; 300 open TCP connections 1 / 316; a generic type's method 2 / 413, a
     generic function 402 / 16, range over a type parameter's channel 12 / 413. None gives a GO2CS00xx warning. At
     dbcca8e098: 200 HTTP requests at once 1,502 / 434 (835 threads without the scheduler); a pool as Native AOT, 460
     threads without the scheduler, 12 to 18 with it. Until claude/c3-twin-range-channel (row 270) a range over a channel
     and a send on a defined channel type held their threads. -->

## How to opt in

Opting in takes two switches: one when you build, one when you run.

**The build.** Build the projects with twins. The properties that do this are read by go.lib's build files, so they
work for any converted program: one built against a go2cs repository clone, against a `deploy-core` root, or against
the `go.*` NuGet packages. From 1.26.12.1 the standard library under them is built with twins; the published
1.26.11.1 packages carry no twins at all, and their go.gen has no twin generator.
<!-- 2026-12-04 (G), the .5 release day pass (claude/g-dot5-release-docs, COORD dispatch 20261204T074925Z item 4):
     "on the master branch" flipped to 1.26.11.2, the release that ships it. -->
<!-- core/golib/buildTransitive/go.lib.twins.targets, imported by go.lib.targets (NuGet), by the Directory.Build.targets
     that `go2cs -recurse` writes (local references) and by the repository's src/Directory.Build.targets. Until
     2026-11-25 it lived only in the last, and a program converted outside the clone built without twins and said
     nothing (R, COORD 20261125T182108Z; measured in all three modes). release-smoke's arm T converts a goroutine
     program outside the repository in each mode and checks that GoTwinsFor adds twins and its absence adds none.
     The published go.gen 1.26.11.1 has no TwinGenerator (read from its analyzer, 2026-11-25). -->

Upgrading a program converted before this release: re-run the conversion, so the output root's
`Directory.Build.targets` imports go.lib's twin file. A NuGet consumer needs nothing more than the new packages.

- `GoTwinsFor` names the projects to build with twins: their project file names without `.csproj`, separated by `;`.
  Name every converted project of your program that should park, the executable included. To list the names, look for
  the `.csproj` files under your output folder: the package `two/lib` of a module becomes `two.lib.csproj`, so its
  name is `two.lib`. **A name that matches no project is ignored without a message.**
- Set `GoTwinsFor` in the environment, or on the `dotnet build` command line with each `;` written as `%3B` (MSBuild
  otherwise ends the property at the `;`). In the environment it reaches every later command. On the command line it
  counts for that command alone: a `dotnet run` or `dotnet publish` after it builds the program again, without twins,
  and says nothing. Give the property again, or use `dotnet run --no-build`.
- `GoTwins=true` in one project's own file also builds that project with twins, but go2cs writes the project file
  again on each conversion, and the property is lost then, with no error. Use `GoTwinsFor`.

Setting `GoTwins` on the command line is not the same thing: a command-line property reaches every project the build
references, standard-library packages included. Use `GoTwinsFor` on the command line instead.
<!-- src/go2cs/projectFileWriter.go (needToWriteFile): the converter rewrites the project file and carries over only
     the GoHandOwnReferences block (P3's read, 2026-11-24; read from the code, not run). GoTwinsFor compares
     $(MSBuildProjectName) in core/golib/buildTransitive/go.lib.twins.targets. -->

**The run.** Set the environment variable `GO2CS_MN=1` when you start the program. How many goroutines run at once
follows `GOMAXPROCS`, as in Go: the `GOMAXPROCS` environment variable at start, and `runtime.GOMAXPROCS(n)` while
the program runs.

Without `GO2CS_MN=1`, a program built with twins runs each goroutine on its own thread, as it would without them.

**How to tell it is on.** Run with `GO2CS_MN_READING=1` as well. The scheduler then writes one long line to standard
error when the program exits, starting `READING go-scheduler`. Two of its fields matter to you: `parks=` is how many
times a goroutine gave its thread back, and `peak-os-threads=` is the most threads the program ran at once. About a
dozen of those are .NET's own.

| You see | It means | What to do |
|---|---|---|
| Many parks, and few threads | It works | |
| No line | The scheduler never started | Set `GO2CS_MN` to exactly `1`; build again with the executable named in `GoTwinsFor`. A program that you stop, because it hangs, writes none either |
| `parks=` near zero, or about as many threads as goroutines | The goroutines wait where nothing parks | Name the libraries in `GoTwinsFor` too; then look for the [waits that hold a thread](#waits-that-hold-a-thread) |

The line is for reading, and its fields may change between releases.
<!-- src/core/golib/runtime/GoScheduler.cs: GO2CS_MN is read as exactly "1"; the line is registered in Start(), which
     runs at the first Ready; Reading() writes parks= and peak-os-threads=. -->

**An example with a library.** The module `two` has a program and the package `two/lib`, so its projects are
`two.csproj` and `two.lib.csproj`:

```shell
dotnet build -c Release -p:GoTwinsFor=two%3Btwo.lib two.csproj
GO2CS_MN=1 GO2CS_MN_READING=1 dotnet run -c Release --no-build --project two.csproj
```

In PowerShell, set the variables first: `$env:GO2CS_MN = '1'`, `$env:GO2CS_MN_READING = '1'`, then `dotnet run …`.

**With Native AOT.** Give `GoTwinsFor` to the publish, with the runtime identifier of your system, and start the
executable with the same variables:

```shell
dotnet publish -c Release -r linux-x64 -p:PublishAot=true -p:GoTwinsFor=pool pool.csproj
GO2CS_MN=1 GO2CS_MN_READING=1 bin/Release/net10.0/linux-x64/publish/pool
```

The publish takes minutes, and needs what [any Native AOT publish](FAQ.md#does-it-work-with-native-aot) needs. A
publish without `PublishAot` takes `GoTwinsFor` the same way.

## What you get, and what it costs

**What you get.** A program with many goroutines that spend most of their time waiting no longer needs a thread for
each of them. Goroutines that wait in twinned code park and give their thread back, so the program runs on a small pool
of threads, somewhat more than `GOMAXPROCS`, instead of one per waiting goroutine.

**What stays on a thread.** A goroutine still holds its thread while it is inside a plain call that waits: a call into
code built without twins, a hand-written body, a native or system call, a call the generator could not make awaitable,
or one of the [waits that hold a thread](#waits-that-hold-a-thread). The diagnostics below name some of these places,
not all. The scheduler adds a thread when all of its threads are held this way, so the program keeps running, but those
goroutines cost a thread each, as they do by default.

**Build cost.** A project built with twins compiles a twin for each public member, so its build takes a little longer
and its assembly grows by a little. A project built without twins is unchanged. The standard library's own twins are
in its assemblies whether or not a program opts in, and a Native AOT publish compiles them
([Known issues](KnownIssues.md)).
<!-- G's fact sheet (2026-11-21), Windows x64, MnHttpClosure (186 projects, 184 twinned): go.*.dll +0.51%, build wall
     1.016x; Native AOT +185,856 bytes on the widest program (+0.09%). Measured on Windows x64 only. -->

**Run cost.** A call through a twin that does not park costs a few nanoseconds more than the plain call, and a park
and resume costs under a microsecond (measured on Windows x64). Code that waits rarely and computes a lot gains
nothing from twins.
<!-- G's fact sheet: non-parking twin call 1.9-2.2 ns scheduler off, 4.0-9.3 ns on (JIT); one park step 625-711 ns
     (JIT), 764-805 ns (Native AOT); src/tools/mnspike2/TwinRefs/FREEZE-SHEET.md. -->

## Limits

- **Experimental.** The scheduler and the twins are new. The scheduler is off, and no twin runs, unless you opt in.
  Report anything that behaves differently with them than without them.
- **A deadlock hangs.** When every goroutine waits and nothing can wake one, a program without the scheduler ends as
  Go's does, with `all goroutines are asleep - deadlock!` and exit status 2. With `GO2CS_MN=1` it waits forever. To
  look for a deadlock, run the program without `GO2CS_MN`.
  <!-- 2026-12-23 (C5): measured at dbcca8e098, linux-x64, three goroutines and main on one channel. Limitations.md, "Some
       deadlocks hang", has the rule. -->
- **The published packages.** From 1.26.12.1 the standard library in the `go.*` packages is built and packed with
  its twins, as it is in a repository clone or a `deploy-core` root. The packages published as 1.26.11.1 carry no
  twins: their go.gen has no twin generator, so a project that references them builds without twins whatever it
  sets.
- **Stack depth.** With the scheduler on, a goroutine started on a twin runs on one of the pool's threads, and so
  does `main`, unless an `init` function locked it to its thread. Every pool thread reserves 1 GiB, `main`'s usual
  reserve, or the goroutine reserve when that is larger, so `main` and every goroutine the scheduler runs keep at
  least 1 GiB. A set `GO2CS_GOROUTINE_STACK` sizes the pool threads instead, lower or higher, never below 1 MiB, and
  then bounds `main`'s recursion too ([Tuning](Tuning.md#goroutine-stacks)); a goroutine on a thread of its own keeps
  256 MiB, or 16 MiB when the converter proves it cannot recurse
  ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). If the system refuses the size,
  the scheduler halves it until a thread starts, and says so once on standard error.
  <!-- Post-row-4 truth (R's M:N row 4, claude/r-mn-row4-stack c1639909fc, train 11 with this page; COORD 2026-11-24
       17:32Z; amended 2026-11-24 21:33Z for R's row 4 fold 1dd3dc9ced, COORD 213330Z: DefaultCarrierStackSize =
       Math.Max(MainThread.StackReserve 1 GiB, Goroutine.StackReserve), so a carrier never reserves less than main's
       1 GiB and GO2CS_GOROUTINE_STACK can only raise it; FINAL at R's fold 2 37fede0ea6, COORD 224341Z:
       CarrierStackSizeFor = a set GO2CS_GOROUTINE_STACK ? Math.Max(goroutineReserve, 1 MiB) : Math.Max(1 GiB,
       goroutineReserve), so a set variable governs carriers both ways). Earlier reading: GoScheduler s_carrierStackSize = Math.Max(Goroutine.StackReserve, MinCarrierStackSize = 1 MiB), halving
       on refusal with one named stderr line. Before it, carriers reserved a fixed 1 MiB (GoScheduler's
       CarrierStackSize at cb6def82a2). Goroutine.Multiplexed.cs RunMainTwin: goroutine 1 runs main's twin multiplexed, except when an init
       locked the main goroutine to the startup thread. -->
- **A map key sliced from a string literal.** `m["key"[:1]] = f()`, where `f` can wait, does not build with twins
  (`CS4007`): the key is kept as a span, which cannot be held across the wait. Put the key in a variable first,
  `k := "key"[:1]`, then `m[k] = f()`. Without `GoTwinsFor` it builds.
  <!-- 2026-12-23 (C3), linux-x64 at 8c51439fd4: `=` and `+=`, a constant and a variable bound, and a sum that holds such a slice
       do not build; a slice of a named string constant, a slice as an argument, and `m["ab"[1:]], ok = <-c` do. -->
- **`runtime.LockOSThread`.** A goroutine that locks its thread keeps that thread to itself until it unlocks it, as in
  Go; the thread leaves the shared pool while it is locked.
- **`debug.SetMaxThreads`.** A read from an `os.Pipe` that waits holds its thread, where Go parks the goroutine, and
  the thread counts toward the ceiling. A program that lowers the ceiling below the number of such reads ends with
  Go's `thread exhaustion`. Raise the ceiling, or leave the scheduler off.
  <!-- 2026-12-23 (C1): os's own TestPipeThreads at 7cc3e2bd64, linux/amd64: SetMaxThreads(50) and 100 goroutines
       blocked in pipe reads; with GO2CS_MN=1 "program exceeds 50-thread limit", exit status 2; without it, it passes. -->
- **After a blocking wait.** With the scheduler on, a goroutine that comes back from a wait that held its thread competes
  for a processor with goroutines that only call `runtime.Gosched`, and can wait tens of milliseconds for it, or a few
  tenths of a second on an overloaded machine.
  <!-- 2026-12-23 (C1), linux/amd64, 4 cores, a ring of 1 to 64 yielding goroutines: median 0.05 ms and at most 37 ms in
       800 returns; with four other test hosts beside it at most 0.34 s. runtime's TestSemaHandoff: 0.5 s with the
       scheduler off, 2.5 s on, 94 s on beside four other copies. For January. -->
- **Many goroutines that hold their threads at once.** With the scheduler on, threads added while goroutines waited in a
  way that holds the thread (a contended `sync.RWMutex`, a wait inside a package built without twins) go away only after
  100 ms without work. In a program that afterwards always has runnable goroutines, such as many that call
  `runtime.Gosched` in a loop, they stay and slow it down: about 5 times after 10 such waits at once, a hundred times
  and more after 50. The results stay right. Leave the scheduler off for such a program.
  <!-- 2026-12-23 (C1), linux/amd64, 4 cores, 1,000 goroutines in a ring of runtime.Gosched, one round: 0.11 s; after 10
       goroutines had waited at once on a held RWMutex 0.5 s, after 20 3.7 s, after 50 none in 60 s. sync/atomic's
       TestValueCompareAndSwapConcurrent: 1,640 s on, 167 s off. The cure is claude/c1-surplus-retire: with it, this entry goes. -->
- **A `go` statement before a loop that does not wait.** With the scheduler on, the new goroutine starts after about 2 ms
  when the one that started it runs on without waiting, even if processors are idle; Go starts it within microseconds.
  <!-- 2026-12-23 (C1), the same machine: the goroutine sits in its starter's run-next slot until the monitor moves it.
       runtime's TestSchedLocalQueueEmpty does this 100,000 times: 210 s with the scheduler on. For January. -->
- **Profiling.** With the block or mutex profile switched on, a `sync.Mutex.Lock` that has to wait takes the plain path
  and blocks its thread, so the profile records it exactly as it would without twins.
- **Expression order.** Go orders only the calls in an expression such as `fmt.Println(a, f())`, and its compiler
  reads `a` after `f()`. Converted code does the same, with twins and without. A few statement forms do not
  ([Known issues](KnownIssues.md#operand-order-limits)). In those, a program built with twins can print another value
  than the same program without them, when the call can wait: usually the one Go prints.
  <!-- 2026-12-23 (C5), linux-x64 at dbcca8e098: nine statements with a call that waits equal Go in both builds; of the listed
       forms, p.a, p.b = two(&p) equals Go with twins only, and a case expression differs in both. -->
- **Stack frames.** A frame inside a twin is named for the function the twin was generated from, so stack traces and
  `runtime.Caller` read as they do without twins.

## Diagnostics

These come only from a build with twins. Each has a row in [Diagnostic codes](DiagnosticCodes.md).

- `GO2CS0014` (warning): a function that calls through a func value cannot get a twin, so that call stays plain.
- `GO2CS0015` (warning): a `go` statement starts its goroutine plain, on a thread, though the goroutine could park.
- `GO2CS0017` (error): a public member of a package built with twins got no twin. Report it as a go2cs issue,
  with the message.
- `GO2CS0018` (error): a build property that changes what the twin generator writes was set in a build with twins.
  Remove it.
- `GO2CS0019` (warning): an entry that marks a call as not parking, in the `GoTwinsWeak` or `GoTwinsCut` property or
  in go2cs's own table for the standard library, does nothing in this build.
- `GO2CS0020` (warning): a call through a func value whose shape the generator cannot test. If the function stored
  there parks, the call holds its thread.
- `GO2CS0021` (error): a method that can park is in a type not declared `partial`, so it cannot get a twin.

With `WarningsAsErrors`, the warnings stop the build.

## Future

A future release may enable async twins by default. Until then they are opt-in, and a program that does not opt in
runs each goroutine on its own thread.

## Related

- [Known issues: goroutines on a shared pool of threads (M:N)](KnownIssues.md#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them)
- [Diagnostic codes](DiagnosticCodes.md)
- [Conversion strategies](ConversionStrategies.md), for how goroutines, channels and `select` convert
<!-- Design records (excluded from the published site): DESIGN-mn-scheduler-sizing.md, DESIGN-mn-scheduler.md,
     phase4/DESIGN-mn-twin-set.md, phase4/DESIGN-mn-nopark.md. -->
