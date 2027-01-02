# Limitations

<a id="limitations-where-the-seams-are"></a>This page is for anyone who converts Go code with go2cs. It lists what does not
convert, what behaves differently from Go, and what costs more than in Go. For specific bugs and the ways around them, see [Known issues](KnownIssues.md).

<!-- 2026-12-28 (C5; the owner's word by COORD: plainer for this kind of page, simple and to the point): the title, the opening, the
     short version and the sentences in a chatty tone. No fact went or changed; a heading that changed keeps its old anchor. -->
<!-- Tightened 2026-11-15 (P4, owner request relayed by COORD: "a more concise read", with the cgo items grouped). The
     cgo items of the old "What won't make the trip" and "What converts, but doesn't behave exactly like Go" sections
     moved, with their provenance comments, to the new "cgo" section; the rest was shortened, merged or moved, and
     nothing still true and user-facing was dropped. Figures that no standing process re-measures are stated in words;
     each comment keeps the measured numbers. The pre-tightening text is this file at master 091935257c. -->

This page describes go2cs 1.26.12.3, the current release. Where an earlier release differs, it says so.
<!-- 2026-12-04 (G), the .5 release day pass (claude/g-dot5-release-docs on master b84fd81611, COORD dispatch
     20261204T074925Z item 4): every "on the master branch" that describes what 1.26.11.2 ships is restated for that
     release, in the present tense; each "In go2cs 1.26.11.1" contrast is kept. -->
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2 (owner rule of 2026-11-22: the current state, in present tense).
     Every bullet was read against master 97cca467a2 and the 1.26.11.1 tag (nuget-1.26.11.1, ec3e170e4b). No entry
     here affects only releases before 1.26.11.1, so nothing moved to an older-versions section. Changes:
     - this paragraph;
     - the func-word bullet: master only (TC-13, train 5, claude/h-tc13-funcword, merge 3d7d5e6ec0); 1.26.11.1 loses
       the store; "until cgo callbacks bind functions to code addresses" restated (UX-8);
     - the unsafe header views bullet: "The general fix is planned" restated (UX-8);
     - testify: objx's suite validates on master (train 6, merge bb6267d0e4; no objx row at the tag);
     - cgo, "What converts": reading C memory through a C struct's pointer field and through **C.T, master only
       (trains 4 and 6: claude/h-cgo-sb2a, merge 1f2a9afdfc; claude/h-cgo-1c, merge 5f2f2d0aa3);
     - cgo, "One target": -recurse -cgo, cross-target CC, the per-RID pack and the load-time target check are master
       only (train 3: claude/c2-cgo-nuget-pack, merges 8de0f7ece2 and 640d45c9eb; claude/c2-cgo-pack-2b, merge
       ef9be9bd32; train 4: claude/c2-cgo-a6, merge c9143ae615; train 5: claude/c2-cgo-gopointer, merge 54b02b555d);
       "still to come" and "is planned, and is what will change this" restated (UX-8);
     - cgo, "Where it differs from Go": the "five places" count (UX-13) checked against the list and laid out as five
       cases in two groups. -->

## The short version

* **Converts well:** pure Go that builds with the Go release go2cs tracks and `CGO_ENABLED=0`, uses mostly the standard library, and
  runs on Windows, Linux or macOS.
* **Needs more work:** code with many third-party modules, `unsafe`, assembly, cgo, or tests that use testify.
* **Does not convert:** the parts of cgo that go2cs does not bind yet, code for a newer Go, a few forms of generics, and hand-written
  assembly, which becomes a method that throws ([the list](#what-does-not-convert)).

What to know before you start:

* **Your code must build with the Go release go2cs tracks**, the one in
  [Requirements](DotnetTool.md#requirements), which the go2cs dotnet tool downloads for you.
* **cgo converts only through `-cgo`**: calls of C functions a shared library defines, calls of the package's own
  C, C globals, and callbacks C makes into Go through a function pointer, each within limits ([cgo](#cgo)). In go2cs
  1.26.11.1, only calls of C functions a shared library defines.
* **Assembly, `//go:linkname` and deep `unsafe` tricks compile clean, then fail at run time.** Many
  libraries ship a pure-Go fallback behind a build tag. A plain `-recurse` applies the common ones (`safe`, `purego`,
  `noasm`) for you; an explicit `-tags` replaces them, so restate them beside your own.
* **By default, each live goroutine holds an operating-system thread.** Thousands alive at once are fine; Go's
  million is not possible. A program built and run with [async twins](AsyncTwins.md) parks goroutines that wait in twinned code
  instead (experimental). <!-- (b)-dependent -->
* **Converted code is usually slower than Go**, starts slower and uses more memory.
* **One conversion targets one operating system.**
* **Most failures give an error. A few differences give none**: see the last bullet under
  [what behaves differently](#what-converts-but-behaves-differently-from-go).

<a id="what-wont-make-the-trip"></a>

## What does not convert

* **The parts of cgo go2cs does not bind yet**, such as unions, a package's own C++, Objective-C or Fortran files, and
  a callback on a thread C made. In go2cs 1.26.11.1, that is everything beyond calls of shared-library C functions:
  see [cgo](#cgo).
* **A self-referential constraint over a pointer, when one method shares the element's storage and another names a type
  constrained the same way.** `Walk[*Node]` under `Walk[N Tree[N]]` with `Children() []N` and `Forest() *Forest[N]`,
  where `Forest[N Tree[N]]`, stops the run with `error GO2CS2002`, naming the site and the method. Without `Forest`,
  it converts. Two related shapes over a pointer element are refused the same way, as
  `GO2CS2005` and `GO2CS2006` ([diagnostic codes](DiagnosticCodes.md)). Under this constraint a pointer element reaches the generic code through a proxy object, and
  a `[]N`, `map[K]N`, `chan N` or `*N` the proxy passed along would be a copy, not Go's shared value.
  The same function over a value element converts, and so does a constraint whose methods pass only
  `N`, funcs and arrays ([how](ConversionStrategies-Reference/generic-constraints.md#what-a-proxy-forwards-and-the-instantiations-go2cs-refuses)).
  No Go 1.26 standard-library package reaches it.
  <!-- The refusal exits non-zero (docs/DiagnosticCodes.md, GO2CS2002), and the converted standard library is
       a complete -stdlib conversion of Go 1.26.10, so no package in it reaches the refusal. -->
* **Go newer than the library tracks.** A newer `go` line in your `go.mod`, or any dependency's, gets
  `package requires newer Go version` or a refusal naming both releases. Set `GOTOOLCHAIN=local` and pin
  older versions until `go build ./...` passes, as the
  [module walkthrough](ConvertingAModule.md#step-by-step) does.
* **Hand-written assembly.** A function whose body lives in a `.s` file usually becomes a stub. The
  conversion names each one (`warning GO2CS2012`, [diagnostic codes](DiagnosticCodes.md)), the
  project builds clean, and the first call throws a `NotImplementedException` saying
  `no implementation reached this compilation`. A module you convert with `-recurse` gets the pure-Go
  version instead where it ships one that gives the same answers
  ([Assembly in a module](ConvertingAModule.md#assembly-in-a-module)); otherwise write the body
  in C#. `//go:linkname` into the runtime gets the same stub, outside a short list the converter knows.
* **A few generics forms.** `type Cell[T any] = struct{ Row, Col T }`, a generic alias of an anonymous
  struct or interface, gets a warning, and every use is a C# compile error. Name the struct instead. A generic
  function whose method-set constraint go2cs meets through a shape witness stops the run with `error GO2CS2013` at a
  site the witness cannot reach yet, mostly under a constraint with an unexported method. Each site is named.
* **An identifier spelled like a name go2cs generates.** A package that declares a name with a letter go2cs writes into
  generated names (`Ꮡ`, `ᴛ`, `ж` and others), or a `Δ` name equal to one go2cs generates in that package, stops the run
  with `error GO2CS2015`, naming the identifier. Rename it.
* **Another package's unexported interface method, met through an embedded struct.** Converting `type U struct{ lib.T }`
  to `lib.I`, where `I` declares an unexported `m()`, stops the run with `error GO2CS2016` when `T` itself has `m` only
  through an interface in a field `lib` does not export, and implements that interface by pointer alone ([known issue](KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)).
* **Code that doesn't type-check for the target** still converts, with the literal text `invalid type`
  where a type is missing (`error GO2CS1003`), and the C# build stops there.

<a id="what-converts-but-doesnt-behave-exactly-like-go"></a>

## What converts, but behaves differently from Go

* **Where Go leaves the order open, go2cs can read a value at a different moment than `go run` does.** Go orders a
  statement's calls, but not a plain read of a variable against them. With `l` a local struct and `set` a closure that
  changes it, `fmt.Println(l, set())` has two answers in Go itself: `go run` prints `l` as it was before the call,
  because Go's compiler inlined the closure, and `go run -gcflags=-l`, which turns inlining off, prints the changed `l`.
  The converted program prints the changed one, with no message. go2cs 1.26.11.1 printed the other. Both are valid Go.
  * It takes a local variable, or a parameter of a small function that Go inlines, which a closure changes by name. The
    same statement calls the closure, or passes it to a small function that does. The value becomes an `any` there: a small struct or a field of one, a `bool`, a one-byte integer, a complex number, a pointer or a map.
    `return l, set()`, `[]any{l, set()}` and `append(xs, l, set())` do the same. So do a comparison of two structs
    (`eq, n = l == other, set()`) and a map index with a struct key (`m[l] + set()`).
  * An `int`, a `float64`, a string and a slice are read after the call in both of Go's builds and in go2cs. So is a
    package variable, a value reached through a pointer, and a variable that a pointer method changes.

  Copy the value into a variable first, `c := l`, and then `fmt.Println(c, set())` prints the same everywhere. A few
  statement forms where Go has one answer and go2cs another are in [Known issues](KnownIssues.md#operand-order-limits).
  <!-- 2026-12-23 (C4, and the account A reviewer's generator): 17 forms on linux/amd64 at go1.26.12, `go run` beside
       `go run -gcflags=-l` and `-gcflags='-N -l'`, the converter of 1.26.12.1 and the published 1.26.11.1. The converter
       equals Go without inlining on each. The reviewer's 5,505 units: 54 differ between Go's two builds, and the converter
       is off `go run` on the same 54 and off Go without inlining on none. The inlined parameter and the passed closure are
       from C4's generator, claude/c4-struct-into-interface-order, unmerged. Left as it is: a rule that follows gc's inliner
       would change with its budget (COORD, 2026-12-23). `m[key{s.g, "a"}] + s.poke()`, named here before, prints Go's one
       answer now. docs/DESIGN-operand-order.md, "What is never moved", carries the rule. -->
* **With 1.26.12.3 or earlier, `reflect` cannot take the address of an array of arrays that is held inline.** When a
  package reads native memory as a struct, through `(*T)(unsafe.Pointer(p))`, go2cs lays that struct out as Go does and
  holds its array fields inside it. `fmt`, `encoding/binary` and `reflect` read and write such a struct as in Go, but for
  one shape: a field that is an array of arrays (`Grid [2][3]int32`), reached through a pointer to the struct.
  `reflect.ValueOf(&s).Elem().Field(i).Index(0)` and `fmt.Println(&s)` panic there with a message that ends in `its elements
  are arrays held there too`. Pass the struct by value instead, `fmt.Println(s)`.
  <!-- docs/phase4/DESIGN-array-value-storage.md, 7.7 and its block of 2026-12-26. Until 1.26.12.1 every reflective use of
       such a struct panicked ("reflection does not read or address it"), and a slice of an array held inline panicked
       when the struct around it held a reference too; both are cured with issue 100. Guards: GolibTests
       InlineArrayReflectionTests and InlineSliceStorageTests, row InlineArrayWholeUses (reflected, nested). -->
* **By default, goroutines are operating-system threads** ([why](ConversionStrategies.md#goroutines)). A goroutine
  holds its thread for as long as it lives; when it ends, the thread runs the next `go` statement, so starting
  goroutines one after another is cheap and holding many alive at once is not. On Windows x64, ten thousand parked
  goroutines cost several times Go's memory and seconds to start, a hundred thousand take minutes, and a million do
  not finish starting. With threads, `runtime.GOMAXPROCS(1)` does not make anything run one at a time. Bound your fan-out with a
  worker pool, and remember that a `net/http` server spends one on every open connection. On macOS the kernel caps
  the threads one process may run (`kern.num_taskthreads`, a few thousand on the hosted macOS 15 machines measured),
  and the `go` statement past it ends the program
  ([Known issues](KnownIssues.md#on-macos-a-go-statement-past-the-systems-thread-limit-ends-the-program)).
  [Async twins](AsyncTwins.md), experimental and opt-in, run goroutines that wait in twinned code on a small pool of
  threads. <!-- (b)-dependent -->
  <!-- Measured by C1 on 2026-11-08 (run 42497561630, claude/c1-darwin-threadcap a85e0cf11, the GolibTests probe
       DarwinGoroutineThreadCapProbe), on GitHub-hosted macOS runners, both shipped mac RIDs:
       - osx-arm64, macOS 15.8.2: kern.num_taskthreads 2048; the first go statement to fail found 2,027 live parked
         goroutines;
       - osx-x64, macOS 15.7.9: kern.num_taskthreads 3072; the first failure at 3,051.
       Each is the cap less about 21 runtime and host threads, exact to the thread. The go statement itself throws
       System.OutOfMemoryException, synchronously, from the thread start at src/core/golib/runtime/Goroutine.cs:1481
       (`GoroutineThreadPool.Run(() => Run(body, goroutine, bubble), stack);`); a smaller stack reserve does not raise
       the cap. Found when internal/synctest's TestWaitGroupManyBubbles (about 10,100 live goroutines) died on both mac
       runners at the 1.26.10.3 re-bank. A developer Mac's cap may differ. -->
  <!-- [Sizing M:N scheduling](DESIGN-mn-scheduler-sizing.md) has the measurements and what removing
       the limit would take (internal record, unlinked 2026-10-26, OQ-1). -->
  <!-- Thread reuse: src/core/golib/runtime/Goroutine.cs:1481 `GoroutineThreadPool.Run(() => Run(body, goroutine, bubble), stack);`.
       The figures are lane R's ParkStorm reading in docs/DESIGN-mn-scheduler-sizing.md §1 (Windows x64, 16 hardware
       threads, 31 GB RAM, Go 1.26.10, Release, today's 256 MiB stack reserve): 10,000 parked at 622 MB and 4.4 s against
       Go's 99 MB and 0.07 s; 100,000 at 5,904 MB and 302 s; 1,000,000 never parked within 600 s. -->
* **Some deadlocks hang.** A converted program prints Go's `all goroutines are asleep - deadlock!`, a header for each
  goroutine, and exits 2 when every goroutine, `main` included, waits on a channel, a `select`, a `sync.WaitGroup`, a
  `sync.Cond` or a `sync.RWMutex`, and no timer is pending. The report comes about a second after the last goroutine
  blocks, where Go's is immediate. It differs from Go's in these ways:
  * Only a goroutine waiting on a nil channel or an empty `select {}` prints its frames. Every other goroutine prints
    one function under its header, the one it started in, and the report ends with a line that says so.
  * A deadlock that involves a `sync.Mutex`, or a `sync.RWMutex` writer waiting behind another writer, hangs: golib
    cannot tell when a goroutine waiting for a mutex has been woken.
  * Detection is off under `GO2CS_DEADLOCK=0`, in a program that uses cgo, under the M:N scheduler (`GO2CS_MN=1`), in
    a converted test host, and in C# code that calls converted packages. A deadlock there hangs.
  * A thread your own C# code starts is not a goroutine. If such a thread sends on a channel or closes one, it should
    not be the only thing a program's goroutines are waiting for: before its first send, the program can be reported
    as deadlocked. After it, detection is off for the rest of the process.

  To find a deadlock that hangs, break in with a debugger. By default, each goroutine is a thread named `goroutine-N`.
  <!-- The waits checked: src/core/golib/runtime/Goroutine.Deadlock.cs:60 `internal static bool IsAsleepWait(WaitReason reason) =>`;
       where it runs: :144 `internal static bool DeadlockDetectionEnabled(string? setting, bool multiplexed, bool goProgram) =>`
       and src/core/golib/runtime/GoCgoLibraries.cs:65 `System.Threading.Volatile.Write(ref s_anyRegistered, true);`;
       the frames: src/core/runtime/managed_impl.cs:2160 `private static bool appendForeignFrames(StringBuilder trace, Goroutine goroutine)`. The forever
       rule, which also runs in a test host: src/core/golib/runtime/Goroutine.cs:1225
       `internal static bool IsForeverWait(WaitReason reason) =>`. Rows: Behavioral DeadlockAsleepShapes and
       DeadlockNearMisses, GolibTests AsleepDeadlockDecisionTests (G, 2026-12-01). -->
* **Stacks don't grow.** By default, `main` runs on a thread that reserves 1 GiB, which covers Go's 1 GB limit for it, and
  a goroutine's thread reserves 256 MB (`GO2CS_GOROUTINE_STACK` changes it), or 16 MB when the converter proves it
  cannot recurse ([how](ConversionStrategies.md#goroutines)). Recursion past a thread's reserve ends the process
  with .NET's `Stack overflow.`, with no panic and no deferred calls, where Go prints `fatal error: stack overflow`
  and exits 2. Your main package's `init` functions run on the startup thread's smaller stack, and so does `main`
  when an `init` called `runtime.LockOSThread`, as in Go. With the scheduler of [async twins](AsyncTwins.md) on, every pool thread
  reserves 1 GiB, or the goroutine reserve when that is larger, so `main`'s twin and every goroutine the scheduler runs
  keep at least `main`'s 1 GiB. A set `GO2CS_GOROUTINE_STACK` sizes the pool threads instead, lower or higher, never
  below 1 MiB, and then bounds `main`'s recursion too; goroutines on threads of their own keep 256 MB (16 MB bounded).
  <!-- 2026-11-24 (P4, row 18 sweep): the post-row-4 truth, R's M:N row 4 (claude/r-mn-row4-stack), train 11.
       Final rule at R's fold 2 37fede0ea6 (COORD 224341Z): GoScheduler.CarrierStackSizeFor = goroutineStackSet ?
       Math.Max(goroutineReserve, MinCarrierStackSize 1 MiB) : Math.Max(MainThread.StackReserve 1 GiB, goroutineReserve).
       Earlier reading: the carrier stack was Goroutine.StackReserve, never under 1 MiB. -->
  <!-- C46 (COORD ruling 2026-11-11, option A): src/core/golib/runtime/MainThread.cs `public const int StackReserve =
       1024 * 1024 * 1024;` and its LockOSThread rule; go2cs-gen MainEntryGenerator writes the entry point. The init
       residual: the main package's init is a module initializer of the entry assembly, which the CLR runs before
       Main on the startup thread (1 MiB on Windows, usually 8 MiB on linux and macOS). The overflow message is its own
       seat (BOARD). Guards: Behavioral MainDeepRecursion (2,000,000 levels in main; at the base it aborted after
       174,430 frames on linux), GolibTests MainThreadTests. -->
* **`recover()` catches Go panics, not every .NET exception.** Nil dereference, divide by zero and index
  out of range recover as in Go. When .NET itself cannot do what the program asks (its `NotSupportedException`: Native
  AOT has no code for a type made at run time, or the system lacks the operation), `recover()` returns a string that
  begins with `go2cs:` and says why. Any other .NET exception, `NotImplementedException` included, runs your deferred
  calls and keeps unwinding, and `recover()` returns nil. As in Go, `recover()` stops a panic only when the deferred
  function calls it directly, with two exceptions ([how](ConversionStrategies.md#defer--panic--recover)): an
  exported function that calls `recover()` stops the panic even when a deferred function calls it, and an
  unexported one that another package defers through a func value returns nil.
  <!-- docs/ConversionStrategies.md, the recover-in-helper paragraph below the catchError sample; the read:
       src/core/golib/builtin.cs:379 `public static object? recover(bool calledByDefer) => calledByDefer ? recover() : null;`. -->
* **`debug.SetPanicOnFault` has no effect.** A read of memory that is no longer there, such as a mapped file that was cut short,
  ends the program with .NET's `Fatal error. System.AccessViolationException`, and no `recover` runs. In Go, after
  `debug.SetPanicOnFault(true)`, it is a panic that `recover` catches. Read a file that can shrink with `ReadAt` instead of a mapping.
  `modernc.org/sqlite` v1.64.0 relies on it where the `-shm` file of an open database in WAL mode is truncated.
  <!-- 2027-01-01 (P2): a 5-byte file mapped with syscall.Mmap, read, truncated to 0 and read again, with the published 1.26.12.3
       beside go1.26.12, linux/amd64. modernc.org/sqlite v1.64.0's own tests: 358 pass, then TestSEHTruncatedShm ends the process
       (lib/seh.go). The setter keeps Go's get and set: src/core/runtime/debug/stubs_impl.cs. -->
* **A crash's traceback is sometimes shorter than Go's.** An unrecovered panic prints Go's panic lines, the
  whole chain included (`panic: message [recovered, repanicked]`), and exits with status 2, a goroutine's panic
  while `main` returns included. Below them, the frames match Go's for a panic in a function with one deferred
  call. When several functions on the stack each defer a call, only the function that panicked is shown, and a
  named deferred function that panics again shows the line it is declared on.
  <!-- Measured 2026-10-24 by C2 on linux-x64, .NET SDK 10.0.112, converter and corpus at f8fe15c97e (batch 36), seven
       one-file programs converted with -recurse and built with -p:GoTargetOS=linux, each compared with go run under
       Go 1.26.10. Identical frames and lines: a no-import `panic("message")`; a panic in work() with one deferred call,
       called from main (work, then main). A named deferred handler that recovers and panics again: the same three
       frames (handler, panic, main.main), with handler at its declaration line 3 where Go prints line 5, and `panic()`
       where Go prints its argument words. A deferred closure that does the same: converted main.main:8 alone; Go
       main.main.func1, panic, main.main. Three functions each deferring a call, panicking in the innermost: converted
       main.c alone; Go c, b, a, main. A goroutine panic, with main sleeping or waiting on a WaitGroup the goroutine's
       deferred Done releases: exit 2 and the report in both, converted `goroutine 1 [running]` with no `created by`
       line where Go prints `goroutine 18` and `created by main.main in goroutine 1`. The chain is rendered by
       src/core/golib/runtime/CrashReport.cs:269 `// printpanics, oldest first: a panic whose older neighbour it re-raised is not printed again.`
       and :285 `text.Append(repanicked[i] ? " [recovered, repanicked]" : " [recovered]");`. The closure frame stays
       until a post-hop converter change (COORD, 2026-10-24); the goroutine report on main's return is batch 35's. -->
* **`unsafe` works over plain numbers and stops at anything .NET's garbage collector tracks**
  ([the rules](ConversionStrategies.md#unsafepointer-and-uintptr)). A pointer to anything holding a
  string, slice, map, interface, pointer or fixed-size array gets a stand-in number, not an address, so
  arithmetic on it, or a read of it as another type, panics by name unless go2cs knows the trick. It knows the
  common ones: the `*(*string)(unsafe.Pointer(&b))` pun, a string or slice read
  [through its header](ConversionStrategies-Reference/pointers.md) or out of one the program built, a func
  variable read as a func whose parameters take the same registers, and a map's hash function read out of its type.
* **A func variable takes a pointer word stored into it only when the word is another func value's word.**
  `*(*unsafe.Pointer)(unsafe.Pointer(&f)) = p` copies the func when `p` was read the same way from another func,
  and nil is the nil func. A hand-built `funcval` whose word is a code address panics by name: go2cs does not bind a
  function to a code address
  ([func words](ConversionStrategies-Reference/pointers.md#a-func-value-carried-as-a-number--one-word-per-static-function-through-gofunccookie)).
  A callback from C into Go needs no such binding: C calls an `//export` through its native entry point, never
  through a Go func value.
  This is go2cs 1.26.12.1. In go2cs 1.26.11.1 such a store is lost with no message: the func variable keeps the
  value it had, so a func that was nil stays nil and a call through it panics.
  <!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: the store landed in train 5 (TC-13, claude/h-tc13-funcword,
       merge 3d7d5e6ec0; commit 9cec06ef4c: the earlier emission wrote p into a fresh box nothing reads, so f stayed
       nil and the next call was a nil func call, measured by Behavioral FuncWordShapes). "until cgo callbacks bind
       functions to code addresses" (UX-8) is restated as the present state: //export is refused by name (the cgo
       section below), and 9cec06ef4c places binding a PC with cgo callbacks. -->

* **A func value's word does not keep a closure alive.** Held as an `unsafe.Pointer` or a `uintptr`, the word of a
  closure names it only while something else holds the closure. Once nothing does and a collection runs, storing the
  word back into a func variable, or calling through it, panics by name ("names no live func"). In Go, the
  `unsafe.Pointer` keeps the closure alive. A top-level function's word is good for the life of the process.
  <!-- 2026-12-01 (P5, the pin census): retired "One array view can end the process" (Go's
       `(*[N]E)(unsafe.Pointer(&x.f))[:]` over an array field read as another element type, from a promoted field
       `&w.f`, a slice element's field `&s[i].f` or a call result's field `&g().f`). Measured at master 4e3850f0b8 on
       linux/amd64: the 11-15 probe (docs/phase4/data/array-pointer-doors/reinterpret-box-1115/probe-open/) emits
       Pointer.View<byte> for all three roots and prints Go's six lines at Debug and at Release, one arm per process,
       rc 0 each, no access violation. Cured by P5's D4 seat (claude/p5-d4-open-slice, tip 26c2938653, BOARD row of
       2026-11-16 "the open slice of an unnamed array takes the array pointer"): the open slice of an unnamed array
       takes the view door, as a named one does. Held by src/tests/Behavioral/RetiredLimitationShapes, whose three
       array-view arms write through the view and read the field back against go run; made red once by neutering
       Pointer.View to return a copy (all three arms then differ from Go). The bullet's own record, as it stood:
       2026-11-15, P5, the box-kind seat. The fix (the open slice routed through the array view door) is ruled
       for .5 (COORD 13:44Z): BOARD row of 2026-11-15, "the open slice of a pointer conversion over an array field
       of another element type ends the process". This bullet is the disclosure for .4, ruled in the same line: an
       access violation that ends the process is the worst failure class. Measured on linux/amd64, Release, one
       arm per process, each arm under a recover, predictions written first
       (docs/phase4/data/array-pointer-doors/reinterpret-box-1115/probe-open/): the three roots named end the
       process with System.AccessViolationException in slice<byte>'s constructor and the recover does not run;
       the three workaround forms print Go's lines. Census: 0 sites in the standard library on four targets and 0
       in the demo closures. DESIGN-array-pointer-doors.md 19.7. -->
* **The address of a variable that another package pulls with `//go:linkname` is the address of a copy.** `&otherpkg.V` is
  the variable itself, as in Go, and so are `f := otherpkg.V.Reset`, `flag.BoolVar(&otherpkg.Debug, ...)` and
  `&otherpkg.S.Field`. The exception is a `V` that `otherpkg` declares with a two-argument `//go:linkname`: its storage is a
  third package's, and `otherpkg` only forwards to it, so a write through its address never reaches it. Reading it and
  assigning to it work. Take the address in the package that has the storage, or have it export an accessor. Up to 1.26.12.1
  the address of a variable whose type is a pointer or an interface was that of a copy too
  ([Known issues](KnownIssues.md#writes-through-the-address-of-another-packages-pointer-or-interface-variable-are-lost)).
  <!-- The fix of 1.26.10.2 (docs/phase4/DESIGN-crosspkg-exported-box.md, ACCEPTED; owner's option (b) of 2026-10-25,
       COORD's OQ-1 ruling value kind only). The owner boxes an exported value-kind var:
       src/go2cs/globalAddressOperations.go:365 (`func markExportedBoxOnlyGlobals(pkg *types.Package, files []*ast.File, into map[types.Object]bool) {`),
       skipping a pointer, an interface, `package main`, and a linkname forward or registered external-storage var:
       :481 (`func linknameForwardVars(pkg *types.Package, files []*ast.File) map[string]bool {`) and
       :516 (`var externalStorageVars = map[string]string{`). An importer runs the same predicate over the owner's
       syntax, :553 (`func importedGlobalIsBoxed(varObj *types.Var) bool {`), and roots a field or element address on
       the owner's box, :611 (`func (v *Visitor) rootsAtImportedBoxedGlobal(expr ast.Expr) bool {`).
       Behavioral guard: src/tests/Behavioral/CrossPackageExportedVarAddress (every shape above, against Go's output).
       Since 1.26.12.2 (C3, issue 69) a pointer or an interface, and a registered external-storage var, is
       reached by a reference instead, :414 (`func (v *Visitor) foreignVariableAddress(expr ast.Expr) string {`).
       Before 1.26.10.2 every non-pointer exported var bound a copy unless its own package addressed it (diagnosed by
       lane R on windows/amd64 and linux/amd64 at 9b0269c2e8, 2026-10-25). -->
* **Garbage collection is .NET's.** An object your function just stopped using may not be collectible
  until the function returns, so "drop the reference, call `runtime.GC()`, expect the finalizer" can
  wait forever. `GOGC` and `GOMEMLIMIT` are read and reported, by `debug.SetGCPercent` for example, but
  .NET's collector does not follow them.
  <!-- src/core/runtime/managed_impl.cs:1828 `internal static void gcinitController() => ᏑgcController.init(readGOGC(), readGOMEMLIMIT());`;
       nothing in src/core/runtime or src/core/golib sets a GCSettings value or a GC heap limit from them. -->
* **Runtime introspection is thinner than Go's.** A dump of all goroutines lists each one and what it waits on,
  with all frames for the calling goroutine and one, the function it started in, for each other. `pprof.StartCPUProfile` gives a profile with no samples (profile with
  .NET's tools). `debug.ReadBuildInfo()` reports the module, its dependencies, `GOOS`, `GOARCH`, `CGO_ENABLED` and
  `DefaultGODEBUG`, but no `-compiler`, `-buildmode`, `GOAMD64` or `vcs.*` settings and no replacements, and nothing
  for a program converted outside a module ([how](ConversionStrategies.md#package-conversion)). On Windows,
  `time.LoadLocation("Europe/Berlin")` fails until you import `time/tzdata`, or set `ZONEINFO` or `GOROOT`
  ([why](KnownIssues.md#on-windows-timeloadlocation-finds-no-time-zone-unless-the-program-brings-the-zone-data)).
  <!-- Goroutine dump: docs/ConversionStrategies-Reference/manual-conversions.md, "runtime.Stack(all: true) enumerates
       every goroutine" (what another goroutine prints). CPU samples need the opt-in companion
       src/core/go2cs.CpuProfiler, which only generated test projects set and which is not packaged
       (src/core/go2cs.CpuProfiler/go2cs.CpuProfiler.csproj:31 `<IsPackable>false</IsPackable>`). Build info:
       docs/ConversionStrategies.md, "A main package's project also carries the program's build info"; the missing => lines
       are a BOARD row of 2026-10-22 (H); a test host lists a main package's dep lines and none for any other package,
       as Go's test binary does. -->
* **A few quiet ones**, each rare, where converted code gives a different answer and says nothing:
  * `cap()` after appending to a slice that does not escape can differ from Go's when `-stack-append` is off, as it
    is by default for a plain or `-recurse` conversion
    ([known issue](KnownIssues.md#by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go)).
  * In a few statement forms, a variable read beside a call sees its value from before the call, where Go's compiler
    reads it after ([known issue](KnownIssues.md#operand-order-limits)). Both orders are allowed by the Go
    specification.
  * A main package converted on its own, without `-recurse`, does not carry its module's default `GODEBUG`
    settings, which Go derives from the `go` line. A `go 1.22` module's program then runs with today's
    defaults: its timers use Go 1.23's unbuffered channels, for example, so `cap(t.C)` reads 0, and a `Stop` after
    the timer fired reports `true` where Go reports `false` and leaves the value in the channel. Convert with
    `-recurse`, or set `GODEBUG` in the environment, which is honored.
    <!-- 2026-11-30 (P4, pre-freeze M:N hunt item 2; COORD 223055Z: a Limitations line, not a fix). The stamp is
         written only under -recurse for a main package (src/go2cs/conversionDriver.go, the M6 scope ruling beside
         packageDefaultGODEBUG). A go 1.21 probe printed Go's `cap 1`, `Stop false` and the stale value under -recurse
         and with GODEBUG=asynctimerchan=1 in the environment, and `cap 0`, `Stop true`, no value in a plain
         conversion, both scheduler arms. -->
  <!-- 2026-12-01 (P4): retired "A variadic function that keeps, returns or captures its `...T` parameter, or
       `append`s or `copy`s into it, works on a private copy". The variadic<T> pack hands a spread the caller's slice
       itself (src/core/golib/variadicPack.cs:118-119#b93221); src/tests/Behavioral/VariadicSpreadShares checks 21
       shapes against Go and fails on 20 of them with that line made to copy. -->
<!--  * Copying a struct by value shares any fixed-size array inside an embedded struct.
     RETIRED 2026-11-30 (P2, S1 seat): cured by bf4926798c (W-embed-array), guarded by
     src/tests/Behavioral/EmbeddedArrayCopy; the bullet outlived its cure. -->
  <!-- 2026-12-01 (P5, the pin census): retired "Copying a struct by value shares any fixed-size array inside an
       embedded struct". Cured 2026-11-17 (bf4926798c, the W-embed-array seat: the struct is stamped to clone its
       embed and every copy site clones it); re-measured at master 4e3850f0b8 on linux/amd64, the copy's write does
       not reach the source. Held by src/tests/Behavioral/EmbeddedArrayCopy, ten copy routes against go run. -->
  <!-- 2026-12-01 (P5, the pin census): retired "A slice of one number type laid over another's storage
       (`unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), n)`) is a copy: writes through it never reach `b`". Measured
       at master 4e3850f0b8 on linux/amd64: the write through the uint64 view reaches b[0] and b[8], and a write to
       b[15] is read back through the view, as in Go (ConversionStrategies-Reference/manual-conversions.md, "unsafe.Slice
       over MANAGED element storage ALIASES it"). No single cure commit was found: that aliasing rule is in the
       reference since at least 2026-11-10, so the bullet may have been stale before this census rather than cured
       inside it. Held by src/tests/Behavioral/RetiredLimitationShapes, its unsafe.Slice arm against go run; made red
       once by neutering unsafe.Slice to return a copy (the arm then prints 0 0 2 where Go prints 1 2 9). -->
  * A write through `unsafe.StringData`'s pointer into a string literal or a one-byte string faults in Go, because
    those bytes are read-only. In go2cs those bytes are shared by every equal string, so the write changes every
    later evaluation of that literal, in every package, or every one-byte string of that byte. Set
    `GO2CS_CHECK_STRING_WRITES=1` ([Tuning](Tuning.md#checking-writes-through-string-data)) to have it caught by
    name: `unsafe.StringData` then gives the pointer a private copy of the bytes, so the write reaches no other
    string, and the program panics at the next read through that pointer (`*p`, or a pointer `unsafe.Add` made from
    it) or at the next `unsafe.StringData` over the same string. A write through a view that reads the bytes
    directly, a slice from `unsafe.Slice(p, n)` or a `(*[N]byte)(unsafe.Pointer(p))` array pointer, also lands in
    the copy, and is reported only if a later access goes through one of those two checks. The `Data` of a
    `reflect.StringHeader` laid over such a string names the same copy. With the check on, three cases are still
    not covered, and none of them panics:
    - A literal hoisted into a `static readonly` field (`"..."u8`), which the standard library does throughout and
      a package converted with `-hoist-literals` does too. A write through `unsafe.StringData` changes that literal
      wherever it is used: after a write through the pointer to `err.(*strconv.NumError).Func` from
      `strconv.ParseBool("x")`, every later such error names the changed function.
    - A literal written in place as `"..."u8` (format strings and other string arguments in converted code). It
      becomes a new array at each evaluation, so a write through `unsafe.StringData` is private to that one value.
    - A string `unsafe.String` builds from `unsafe.StringData`'s pointer. It shares the private copy, so it reads
      any byte later written there, and `unsafe.StringData` over it hands out a pointer with no check.

    A heap string (one built at run time) behaves as in Go: the write changes it and every string sharing its bytes.
  <!-- 2026-11-24 (P5, D5). COORD ruled option A 20261124T103731Z (a private copy and a next-access panic, always on,
       cut f4318664d4 + cf7e3b212b); the owner then ruled it an OPT-IN DIAGNOSTIC, off by default (COORD
       20261124T133212Z: "no need for normal runtime work where Go already protects converted code"), after the 50,000-
       literal bench read the always-on registry at about twice master's gen-2 pause and three times its gen-0 pause.
       golib ReadOnlyStringBacking.Enabled reads GO2CS_CHECK_STRING_WRITES once at start-up; off, no literal is
       registered and StringData makes no lookup. Guarded by GolibTests ReadOnlyStringDataTests: the switch-off row pins
       this default (the write reaches the equal literal), and the switch-on rows run in a child host (red at master
       b2c9435159 on the literal, one-byte and unsafe.Slice arms; the next-access check neutered fails the three panic
       arms by name). Behavioral StringDataIdentity compares identity, heap and near-miss arms against go run with the
       switch off. The header's Data goes through the same door (ж.StringHeaderBox.cs (H) and the pointer shape),
       guarded by GolibTests StringHeaderNumberTests W4. The uncovered cases, counted by P3 at cf7e3b212b
       (COORD/20261124T130505Z-P3.md): (a) 10,799 hoisted `xˢᵇ = "..."u8` declarations in 1,284 files under src/core,
       test files included, plus any user package converted with -hoist-literals (hoistedLiteralOperations.go); P3's
       scenario is strconv/number.cs `parseBoolˢᵇ`. (b) A non-hoisted "..."u8 operand converts through implicit
       operator @string(ReadOnlySpan<byte>) into a fresh array per evaluation. (c) unsafe.String over the shadow (P3
       NIT 4). Registering hoisted field backings is dropped from .5; if ever wanted it is diagnostic-only, an OPEN
       BOARD row (2026-11-24). -->
  * A pointer's number kept in a `uintptr` and turned back into a pointer in a later statement
    (`n := uintptr(unsafe.Pointer(p))`, then `(*T)(unsafe.Pointer(n))`) can name memory that has since moved, and
    the number does not keep the value alive. Go calls this invalid too, but it often works there. **It is silent**: a
    write goes to whatever is there now. Rounding in steps is the common case, `x := uintptr(unsafe.Pointer(&buf[0]))`,
    `x = (x + 63) &^ 63`, `at := unsafe.Pointer(x)`, and so is a helper that takes and returns a `uintptr`; `go vet`
    reports both. Do the arithmetic and the conversion in one expression,
    `unsafe.Pointer((uintptr(unsafe.Pointer(&buf[0])) + 63) &^ 63)`, or use `unsafe.Add`.
  * A pointer that went through a number **without arithmetic** can name memory that has since moved, if you keep it across a
    garbage collection. Two forms do it: a helper that ends in `x := uintptr(p); return unsafe.Pointer(x ^ 0)`, usually
    called `noescape`, and `unsafe.Pointer(uintptr(unsafe.Pointer(p)))`, also as one expression. It happens when `p` points
    at an element of a slice or an array of plain numbers, or at a field of such an element that is a struct of numbers. In
    1.26.12.1 and earlier it also happens for a plain field of a struct that holds a pointer or a string.
    **It is silent**, and right as long as no collection runs in between, which is how such a helper is mostly used. A write
    through it lands in the other memory too, and many such writes can end the program with an internal CLR error at a later
    collection. A field of a struct that holds numbers alone is not affected. Go does
    not move the value, so there it always works. To keep the pointer, keep the one the helper was given,
    `unsafe.Pointer(&s[1])`. For a slice element, converting the result at once, `(*int)(noescape(unsafe.Pointer(&s[1])))`, is
    enough too.
  * Two pointers taken at different times to one live slice element or string (`&s[0]`, `unsafe.SliceData(s)`,
    `unsafe.StringData(str)`) can have different `uintptr` numbers when a garbage collection ran between them. Go never
    moves the heap, so there they are equal. A pointer you keep does not change its number.
  <!-- 2026-12-24 (P5, COORD 20261224T060708Z): the item on a number without arithmetic. 200 pointers of each form, kept, two collections, then read:
       at 464c3f097c and in 1.26.11.1 the helper and the one expression are wrong 198 to 200 times for an []int element and for
       an int field beside a string and a pointer, typed at once or not for the field; 0 for a variable, a field of a struct of
       numbers, an array field, the element converted to *int at once, `&v[1]` and `&v.w` themselves, and at 464c3f097c
       unsafe.Add. Go: 0.
       2026-12-27 (P6, issue 72): the field beside a string or a pointer has a number that is its place in the variable; the
       same probe reads 0 wrong of 200 for it, in a variable and in an element of a slice, by the helper and in one expression. -->
  <!-- docs/phase4/DESIGN-interior-pointer-root.md (P5, 2026-11-14): the first item is its section 4.2 and the
       review's SHOULD of that date; the last is shape 9 of its section 1.1, measured false at master 314e1d8b60
       and at H's 83fbf28560, disclosed by COORD's ruling 2 (section 10.9) until increment I5 lands. Read again
       on 2026-11-14 at master c2919b8b16 with the named-array floor, before this landed: for a local and for a
       heap value Go prints `true`, the conversion `false`, and both read the field's value.
       2026-12-19, claude/i9-type-word (COORD ruling): the item on two pointers taken at different times. Measured at e1e1c70955 and at that branch: of
       34 kinds of pointer read twice across five runtime.GC() calls, Go changed none; &s[0] and &s[3] of an []int,
       SliceData and StringData changed, and an unsafe.Pointer held from the first read did not.
       2026-12-22, claude/g-array-pointer-identity: the item on a field pointer made by arithmetic (shape 9) is retired;
       it compares equal now (golib DerivedPlaces.cs), pinned by InteriorPointerRootTests. -->
  <!-- 2026-11-15 (P4, docs audit before 1.26.11.1): the bullet "A type switch's `case int:` also catches an
       `int32` or `rune`..." was removed: fixed in 1.26.10.2 (NEWS.md, November 2026 entry; converter
       visitTypeSwitchStmt.go, "an int32 (or rune) must NOT take the int arm"; Behavioral TypeSwitchIntWidthCases). -->
  <!-- 2026-12-02 (R, claude/r-named-shift; COORD 20261202T061653Z): retired "A left shift of an untyped constant that
       takes a named integer type from its context, such as `m & (1 << uint(32-1-i))` with `m` an `fs.FileMode`, wraps
       its count at the type's width: a count of the width or more gives the wrapped result where Go gives 0, and a
       negative count does not panic." Cured on master: the shift takes the underlying basic's guard and converts to the
       named type. The bullet was published at nuget-1.26.11.1, so it moved to KnownIssues.md, "With go2cs 1.26.11.1 or
       earlier, an untyped constant shifted into a named integer type wraps its count", with its workaround. Held by
       src/tests/Behavioral/NamedContextUntypedShift and TestUntypedShiftInANamedContextTakesTheGuard.
       Its earlier provenance: BOARD-next-validation-candidates.md, the 2026-10-25 row "an untyped-constant LEFT shift
       with a NAMED result still masks its count" (H): the converter re-typed the constant through the named type's
       underlying basic, so `(FileMode)((uint32)1 << (int)((nuint)(32 - 1 - i)))` used C#'s native shift, which masks
       the count (n & 31). Every corpus count was below the width by construction, so no banked suite read a wrong value;
       listed on 2026-10-26 (R's docs follow-up) until the fix landed. -->
  * On Arm64, and on x64 built with `GOAMD64=v3`, Go may compute `x*y + z` as one fused multiply-add, rounded once,
    which the Go specification allows. Converted code multiplies and adds as two steps, rounded twice, on every
    platform. So a float result can differ by the rounding of the product, and an add that cancels can make that the
    whole result. Converted code equals the default x64 Go build: for
    `func mulAdd(x, y, z float64) float64 { return x*y + z }`, `mulAdd(0.1, 10, -1)` is `0` in converted code and from
    the default x64 build, and `5.551115123125783e-17` when Go fuses it. Write `math.FMA(x, y, z)` where the fused
    result matters: it is fused on every platform, in Go and in converted code.
    In `math`, `Exp`, `Exp2`, `Log` and `Hypot` have Go's bits on Arm64. The other functions there that Go's compiler
    fuses, such as `Sin`, `Cos`, `Tan`, `Pow`, `Cbrt`, `Erf`, `Gamma` and `Log2`, can differ in the last digit.
  <!-- J548 (H, 2026-12-28): `GOARCH=arm64 go build -gcflags=-S -a math` with go1.26.12 holds fused operations in 37
       functions of math, exp, expmulti, log and hypot among them; windows/arm64 and linux/arm64 alike. Before the cure,
       counted on x64 against a transcription of Go's arm64 code: Hypot 4345 of 100,000 random pairs differ, Log 191,
       Exp 49, Exp2 46, by 1 unit in the last place at most, Hypot 2. Row MathFusedBits. -->
  <!-- 2026-12-01 (P6, COORD 20261130T235840Z, from P3's FOUND B in inbox/COORD 20261130T232837Z-P3.md; the GOAMD64=v3
       arm, the size and the rewrap are P3's read 20261201T001144Z, folded per COORD 20261201T002830Z).
       MEASURED on linux/amd64 with go1.26.11, mulAdd marked //go:noinline:
       - `GOARCH=arm64 go build -gcflags=-S` holds `FMADDD F0, F2, F1, F0`;
       - `GOAMD64=v3 go build -gcflags=-S` holds `VFMADD231SD`, and that binary prints 5.551115123125783e-17;
       - the default x64 build prints 0;
       - the conversion (master 4e3850f0b8), built and run on linux/amd64, prints 0;
       - math.FMA(0.1, 10, -1) prints 5.551115123125783e-17 from the default x64 build, from the v3 build and from
         the conversion.
       READ, not measured: the Arm64 Go binary's output and the converted program on Arm64 (no Arm64 host ran them;
       RyuJIT does not contract a separate multiply and add into one instruction). Go's runtime complex128div has
       the same shape at `real(m) + ratio*imag(m)`. -->
  * In a cgo package, a pointer into Go memory rebuilt from a number can reach C unchecked in three narrow
    cases ([cgo](#cgo)).
* **A system call that passes a pointer needs a statement before it.** go2cs keeps the memory a pointer argument
  names alive across the call with a temporary declared in the statement before the call. A package-level
  initializer has none, so a call there that passes a pointer (`var n = first(syscall.SyscallN(p.Addr(),
  uintptr(unsafe.Pointer(&b))))`, or `var r, _, _ = syscall.Syscall(...)`) stops the conversion with an error that
  names the call; make the call from a function, `init` included, as Go programs usually do. Inside a function, a
  case label and any other position with no statement before it stop the same way; assign the call's results first
  with `:=` or `=`. A call of a function marked `//go:uintptrescapes`, as Windows' `proc.Call` is, converts in any
  position. A `var`
  declaration of several names inside a function converts. The temporary reads the pointer where Go reads it, at
  the argument: in the statement before the call when the call is the first thing its statement evaluates, and at
  the argument itself anywhere else (after `&&` or `||`, after an earlier operand, in a `for` condition that does
  not move into the loop body), so an operand that changes the pointer before the call is seen and a loop condition
  reads it every iteration. Inside the call's own argument list the order is the specification's to leave open: at
  the argument, an earlier argument that changes the pointer (`first(syscall.SyscallN(p.Addr(), set(&b),
  uintptr(unsafe.Pointer(b))))` after an operand) runs before the pointer is read, where gc 1.26.12 reads the pointer
  first; assign the pointer before the call when the order matters.
* **On Windows x64, a Native AOT program built with Control Flow Guard cannot call an address Control Flow Guard does
  not list.** This is about a program published with `<ControlFlowGuard>Guard</ControlFlowGuard>`, which is not the
  default. Such a program checks its own indirect calls, and `syscall`'s call trampoline checks the function it is given
  the same way: an address that Windows leaves off its list of valid call targets ends the process with `0xc0000409`
  and no go2cs message, where Go calls it. An address computed by offset inside a system DLL is one, and so are a few
  exported functions of `kernel32.dll`, `kernelbase.dll` and `ntdll.dll`: `GetProcAddress`, `RaiseException`,
  `SetThreadContext`, `SwitchToFiber` and others of that kind. So `syscall.GetProcAddress` ends such a program: look
  functions up with `LazyProc` (or the one of `golang.org/x/sys/windows`) instead. Every other program makes no such check, as Go
  makes none: one run with .NET's JIT, one published ReadyToRun or as a single file, and a Native AOT program with the
  default settings. The trampoline has one more check with the same exit code,
  in every program: its argument block must lie on the calling thread's live stack, which every `Proc.Call` and
  `SyscallN` meets.
  <!-- docs/phase4/DESIGN-syscall-windows-amd64-trampoline.md section 6, revision 6 (2026-12-23). From 2026-11-28 to
       then the trampoline checked its target under the JIT too (P3's re-read of revision 3, SHOULD 3), and
       syscall.GetProcAddress ended every JIT process; no release carried it. -->
* **Under Native AOT on Windows, `syscall.NewCallback` refuses a func whose type no call site names**: one that reaches
  it only as an `any` value (one stored in an interface before the call, as the runtime's own callback tests do),
  one whose func type names a type parameter, and, from hand-written C#, a variadic or optional-parameter method,
  one with a `ref` parameter or more than 16 parameters, or one with a pointer, ref-like or file-local type in its
  signature. The call panics with "no native code for callback type". Pass the func itself, of its own func type.
<!-- docs/phase4/DESIGN-newcallback-native-aot.md: go2cs-gen registers each func type from the call site, which
     closes the callback binder where Native AOT can see it; a type no call site shows (or one a module initializer
     cannot name) has no closed binder, and the JIT's reflective path is not available under Native AOT. Measured by
     TestSyscallNewCallbackNativeAot's "through any" line (2026-11-28). -->
* **Under Native AOT on Windows, a panic in a callback cannot be recovered by the code that made the call.** When Windows
  calls a func from `syscall.NewCallback` and that func panics, a deferred `recover` in the Go caller does not get the
  panic: the program prints it and ends with exit code 2. Go, and go2cs without Native AOT, recover it. Call `recover` in
  a `defer` inside the callback itself; that works.
  <!-- J497, 2026-12-27 (i9), win-x64, Native AOT, go1.26.12 beside it: a callback of EnumTimeFormatsEx, converter and
       packages 1.26.12.1 from nuget.org. Behavioral row WindowsNewCallback, line callback-panic-unwinds, shows it at
       1.26.12.2 (master c0e9d4a44d) too. The suite runs the row under the JIT, where it is right. The cause was not
       looked for in the code. -->
* **On Windows, `syscall.NewCallback` takes a func of 0 to 16 arguments.** Go takes any number whose argument frame fits
  64 words. A func of 17 or more panics with "N-argument callbacks are not implemented in this port"; under Native
  AOT it panics with "no native code for callback type" instead, since a func of that many arguments has no type a
  call site can name.
<!-- src/core/syscall/windows/syscall_windows_callback_impl.cs: one binder per arity, generic over a Func, and a Func
     names at most 16 arguments; Go's limit is callbackMaxFrame (runtime/syscall_windows.go). COORD 201012Z ruled
     0-16 bound and 17-64 a refusal by name. Measured by TestSyscallNewCallbackNativeAot's arity lines (0 to
     17, each folding its words in order) and by the runtime's TestStdcallAndCDeclCallbacks (2026-11-28). -->
* **On Windows, a `syscall.NewCallback` func cannot take or return a pointer to an array, a struct that holds a pointer, a
  map, a channel or a func.** Go takes each. `NewCallback` panics with "go2cs cannot
  pass a parameter of type ...". Declare the parameter as `uintptr` and convert it with `unsafe.Pointer` inside. `*T`, a
  type declared over one and `unsafe.Pointer` work.
<!-- src/core/syscall/windows/syscall_windows_callback_impl.cs, goCallbackCheckPointer: a Go pointer is made from the word;
     the length of an array pointee is not in the type, and the other types have no conversion from a word. GolibTests
     CallbackPointerRefusalTests; run beside Go with six kinds (2026-12-27, J416). -->
* **On Windows, a program's own I/O completion port works through a stand-in for each `OVERLAPPED`.** A program that
  calls `CreateIoCompletionPort`, `ReadDirectoryChangesW`, `ReadFile` or `WSARecv` itself with an `OVERLAPPED` of its own
  and gets it back from `GetQueuedCompletionStatus`, as fsnotify and go-winio do, can't hand the kernel the Go value's
  own address, because .NET moves it. go2cs gives each such `OVERLAPPED` a 32-byte block of native memory, passes that
  block's address to the kernel, copies the result back, and turns the dequeued address back into the Go pointer, so
  `(*watch)(unsafe.Pointer(ov))` finds the struct around it. The stand-in has these edges:
  * A packet still queued when its Go value is collected keeps its 32-byte block until the packet is dequeued. That
    dequeue returns a nil `*Overlapped`, where Go returns the address of memory the program no longer holds. A
    program that drops a watch with a cancelled read still queued and never dequeues again keeps 32 bytes per packet.
    A request that returns success with its status not yet written counts as queued, so its block is kept the same way.
    So does a request that returns success while an earlier one on the same `OVERLAPPED` is still in flight, even
    when its handle skips the port on success: both requests' buffers are then held, and the `OVERLAPPED` is refused
    on another handle, until a packet or a completed `GetOverlappedResult` releases it.
  * The struct around an `OVERLAPPED` is found only when the `OVERLAPPED` is its first field. Stepping back from a
    later field with `unsafe.Add` is refused by name.
  * A completion routine is refused by name: `ReadFileEx`, `ReadDirectoryChangesW` with a non-zero routine, a non-nil
    `croutine` to `golang.org/x/sys/windows`'s `WSASend`, `WSARecv`, `WSASendTo` or `WSARecvFrom`, or to `syscall`'s
    `WSASendTo`. `syscall`'s `WSASend`, `WSARecv`, `WSARecvFrom` and `WSASendto` (the `Sockaddr` form) are
    hand-written to reach the system's poller, and do not refuse one.
  * The handle is the call's first argument, whatever its Go type is called, evaluated once. A call go2cs routes this
    way whose first argument is missing or a pointer stops the conversion with an error that names the call. A
    handle held in a variable is read again after the arguments before the `OVERLAPPED`, and after the call for
    `CloseHandle`, `CreateIoCompletionPort` and `SetFileCompletionNotificationModes`, so an argument whose own call
    changes that variable leaves the door with the new value.
  * Such a call whose results feed a condition (`if first(syscall.SyscallN(...)) != 0`, a `switch` tag, a `for`
    condition) is converted, and the door's bookkeeping runs before the condition is tested. A `for` condition
    whose loop has a post statement (`i++`) and whose call passes a pointer, as every call with an `OVERLAPPED`
    does, stops the conversion with an error that names the post statement. One after `&&` or `||`, or in a
    `case` label, may not run at all, so if it needs bookkeeping after it, or its handle is a call, it stops the
    conversion with an error that names the call. So does one with an `OVERLAPPED` in a `case` label, in a
    package-level initializer, or in another position with no statement before it to hold the `OVERLAPPED` in, in the
    index of an element the statement writes (`a[first(syscall.SyscallN(...))]++`), or after an operand its statement
    evaluates first (`r := nextFd() + first(syscall.SyscallN(...))`), where the `OVERLAPPED` is read at the argument
    and the door would read it before. Assign its results first with `:=` or `=`, as Go programs usually do.
  * A `CloseHandle`, `CreateIoCompletionPort` or `SetFileCompletionNotificationModes` call that is itself deferred
    or started with `go` stops the conversion with an error that names the call, since the bookkeeping after it
    would run before the call. So does any call go2cs routes this way in a package-level initializer, whose
    bookkeeping has no statement to follow, unless its results are passed straight to another call
    (`var n = first(syscall.SyscallN(...))`) in an initializer go2cs moves into an init method, as it does one
    that reads a variable declared in another file, and it passes no pointer (one that passes a pointer stops, as
    every system call in a package-level initializer that passes one does): the bookkeeping then runs between the
    two calls. Call it from a function, as Go programs usually do. One that is an argument of a deferred call runs
    at the `defer` statement, and is converted.
  * While an operation is in flight, reading `ov.Internal` or `ov.InternalHigh` sees the value from before the call.
    The kernel's status reaches the Go value when the call returns, when the packet is dequeued, or when
    `GetOverlappedResult` reports the operation complete.
  * The door keeps alive and still only the buffers passed to the call directly. A buffer named inside another
    struct, such as a `WSABuf`'s `Buf`, is held still for the call alone, so keep it in a variable, as Go programs do.
  * An `OVERLAPPED` in flight on one handle is refused on another, and one that `net` or `os` uses through their own
    poller is refused to a program's port, both by name. One that has finished moves freely.
  * Whether a request that succeeds at once also queues a packet depends on what go2cs saw of the handle:
    `CreateIoCompletionPort`, `SetFileCompletionNotificationModes` and `CloseHandle` called through `syscall` or
    `golang.org/x/sys/windows`. A handle associated another way, or closed another way and its value reused, can
    keep a packet's block too long or free it too early. A freed block is not returned to the allocator until 64 more
    have been freed, so a packet that arrives for it in that time dequeues as a nil `*Overlapped`, never as another
    operation's. Those 64 blocks hold 2 KB. A packet that arrives later still may find its address reused.
  * `syscall.ReadFile` and `syscall.WriteFile` with a program's own `OVERLAPPED` still pass the Go value's own address.
<!-- Seat 1 of the user-owned IOCP handoff, branch claude/h-iocp-handoff (H), COORD's GO of 2026-12-16 after P3's three
     design reads. golib: src/core/golib/GoOverlapped.cs; converter: src/go2cs/overlappedDoor.go; hand-owned lookups
     in syscall's and internal/syscall/windows's zsyscall_windows_wsa_impl.cs. The rows WindowsIocpContainerOf,
     WindowsIocpAsyncBufferLifetime, WindowsIocpRearmUnderCancel (with its Remove arm) and WindowsIocpTwoOverlappeds
     measure the round trip; GolibTests' GoOverlappedTests measure each cell of the count and each refusal.
     P3's close-check of 3bb37ce813 added the queued success (ReadDirectoryChangesW returns nonzero with STATUS_PENDING
     in Internal: measured on Windows, error 0 and status 0x103, 3 of 3), the quarantine of freed blocks, the handle by
     position, the croutine *byte routine, and dropping a record whose block a finalizer freed or parked.
     The 32 bytes are the block of Internal, InternalHigh, Offset, OffsetHigh and hEvent on a 64-bit host. The last
     edge is seat 2's: those two arms are hand-owned for the poller and reach the door only through it. -->

## cgo

**What converts.** Without `-cgo`, a package whose build selects a file with `import "C"` stops the run with
`error GO2CS2001`, which names the file. With `-cgo`, on a machine with a C compiler (`go env CC`), a package
converts when every C use it makes is one go2cs binds. In go2cs 1.26.11.1, that is a call of a C function a shared
library defines, passing integers, floating-point numbers and pointers, structs of integers and pointers by value,
one struct or one scalar by pointer, or a `void *` that is nil or points at C memory. `C.CString`, `C.CBytes`,
`C.GoString`, `C.GoStringN`, `C.GoBytes`, `C.malloc`, `C.free` and `defer C.f(…)` convert, with the package's C
types and constants. A program that uses the converted package needs only the C library.

Since 1.26.12.1, a package also converts when it calls C that its preamble or its own C or assembly files define
(go2cs compiles those into a side library beside the bindings), or passes a `void *` that points into Go memory holding
no Go pointers (held still for the call). It reads and writes a C variable of a scalar or struct type in place, and C
can call back into an `//export` through a function pointer Go handed it. A struct with a `void *` member converts by
pointer, the member nil or C memory, and a C pointer typedef (`typedef const char *T`) converts as a result and as a
parameter.

Since 1.26.12.1, Go code that walks C memory converts too: it reads and writes a pointer field of a C struct
that lives in C memory (`l.next`), and loads and stores through a `**C.T` (`*p`, as a walk down a C list such as
`addrinfo`'s `ai_next` does). A pointer field reached through a nested struct value, an array of pointers, a field
whose type is a C pointer typedef, and a union are still refused by name, and so is storing a pointer into Go memory
into C memory. In go2cs 1.26.11.1, reading a pointer field of a C struct in C memory fails with a panic.

Since 1.26.12.1, a slice of C memory whose element is a C struct with a pointer field (from `unsafe.Slice`, or
`(*[N]C.T)(p)[:]`) converts as in Go: an element's fields are read and written through the index, a pointer field
included, an element read by value is a copy decoded out of C memory, and a slice of an array member is a window on
the C bytes. Storing a whole element by value (`s[i] = v`, or a range statement that assigns `s[i]`), storing into an
element of an array member (`s[i].a[j] = x`), and `copy` into, `clear` of or an `append` within the capacity of such
a slice are refused by name. Through a pointer to an element (`p := &s[i]`) the fields and the whole element read as
through the index, but an element of an array member (`p.a[j]`) is refused by name: read it as `s[i].a[j]`.
Handing such a pointer to a function that reads through it (`f(p)` with a `*C.T` parameter) and reading a field
through a written dereference (`(*p).f`) are refused by name: read the element as `*p` or the field as `p.f` where
the pointer is.
A slice of an array member of a nested struct (`s[i].in.a[:]`) is refused by name.
<!-- Door B's reference elements (P5, claude/p5-doorb-code; docs/phase4/DESIGN-array-pointer-doors.md 23.8), master
     once that seat lands. Arms against go run in src/go2cs/testdata/cgo/p3/main.go: slicecolsview, slicerecview,
     slicerecarrayread, slicerecarrayaddr, slicerecmember, slicecolrangego, slicecolsbyvalue, slicecolkept,
     slicecolkeptvalue and slicereckeptvalue as Go; slicerecarray, slicecolwhole, slicecolswap, slicecolrange,
     slicecolcopy, slicecolclear, slicecolappend and slicereckeptarray refused by name (P3 CHANGES 172554Z).
     Train 21 follow-up (P3 185725Z, SHOULD-FIX 1 and NIT 2): slicenodekeptvalue and slicerecmembergo as Go,
     slicerecnested refused by name; P3 120948Z finding 1: slicenodeptrarg and slicenodederef refused by name. -->

Since 1.26.12.1, a number made from a Go pointer (`unsafe.Pointer(uintptr(unsafe.Pointer(&x)) + off)`, in one
expression or through a variable) is handed to C as a `void *` when it points into Go memory that holds no Go pointers,
and that memory is held still for the call. A number one past the end of that memory, the end of a begin/end pair, is
not held still, so C may only compare it, never read or write through it. A 64-bit integer argument that is go2cs's
stand-in for the address of a Go value holding Go pointers is refused by name.

Since 1.26.12.1, C may keep a Go pointer past the call when a `runtime.Pinner` pins the memory, as cgo requires:
the pin holds the value and every array inside it still until `Unpin`. A pinned value whose Go layout is not its C
layout (a struct holding an array, for instance) is refused by name. Two cases are not covered:
- A pointer C keeps without a Pinner is invalid Go, though it usually works under Go, whose heap does not move. Here
  the memory can move at the next collection, and nothing reports it.
- Pinning an element of an array does not pin the struct that holds the array (Go's pin does). Pin the whole value.
<!-- cgo S6, docs/phase4/DESIGN-cgo-phase3-marshaling.md 21, 21.7 and 21.9: GoPinTable and GoCgoArgs.TryPinnerHeld. -->
<!-- cgo S4, docs/phase4/DESIGN-cgo-phase3-marshaling.md 20.8 and 20.10: GoCgoArgs.PinNumber and GoCgoArgs.Word; the end
     cursor's sentence is P3's, on confirming the past-the-end deviation (COORD inbox H 20261125T222108Z). -->
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: cgo increment 3.2 seat 1a (train 4, claude/h-cgo-sb2a, merge
     1f2a9afdfc; docs/phase4/DESIGN-cgo-phase3-marshaling.md section 18.9: [GoCgoStruct], the GET/SET accessor at the
     field's Go offset, and the four shapes left out by name) and seat 1c (train 6, claude/h-cgo-1c, merge 5f2f2d0aa3;
     section 18.11: the **C.T load and store over C memory). Arms: s6nextnil, s6nextdirect and s6name back to plain
     rows (commit 01ecb22bb9), s6next by 1c, s6store as Go and s6storego refused by name. Before them the hosted
     os-matrix cgo legs (run 44883224786) read golib's "cannot read native memory as ...: its CLR layout is not its Go
     layout" refusal for all four rows on five targets (commit e6210fa543), and section 18.1 read s6next as a nil
     dereference panic on 2026-11-15; which of the two 1.26.11.1 prints is not measured, so the text says "a panic".
     1.26.11.1 has neither seat. Go memory
     handed to C without a copy (seat 1b, the pinned class) has not landed, so the refusals below stand.
     2026-11-30 (P6, visitor docs fixes, COORD 033050Z ruling 3 on H's audit item (d), COORD inbox
     20261129T202436Z-H.md): seat 1b landed in train 11 (cb868cba55, GoCgoArgs.PinVoidPointer and the Pinned scalar
     door), so a void * into Go memory holding no Go pointers crosses in place; the void * bullet below names only
     what is still refused. -->

**One target.** A `-cgo` conversion is for one operating system and architecture: the machine's own, or another one
named with `-platforms` when `CC` names that target's C compiler (for example `zig cc -target <triple>`). The converted
package refuses its C bindings on any other: when the package loads, before any of its code runs. A single-package
conversion builds against a go2cs clone (`dotnet build -p:go2csPath=<go2cs>/src/`). Under `-recurse -cgo` a module's
cgo packages convert with the module, and under `-recurse=nuget -cgo` they reference the `go.*` packages. A module
with a cgo package packs for publishing as a package for each of `win-x64`, `linux-x64`, `osx-x64`, `linux-arm64`
and `osx-arm64`, each with its own C binding. Such a package is
published only against a `go.lib` that carries the load-time target check, which the go.* 1.26.11.1 packages do not.
The standard library itself is converted with `CGO_ENABLED=0`, and a module converted with `-recurse -cgo` uses it as
it is. So a package that imports `net` or `os/user` gets their builds without cgo, the ones Go itself uses with
`CGO_ENABLED=0`: `net` resolves host names with Go's own resolver, not the C library's, and `os/user` reads the user
database files directly. go2cs does not convert the `net` resolver with cgo yet ([Roadmap](Roadmap.md#cgo)). A
package that imports `runtime/cgo` or `plugin` is refused by name: without cgo they are not working builds.

That is go2cs 1.26.12.1. go2cs 1.26.11.1 converts one cgo package at a time, for the machine's own operating system
and architecture only: there `-cgo` does not combine with `-recurse`, a cgo package cannot be packed, and the target
check runs at the package's first C call rather than when it loads.
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2. "Packing a cgo package against the go.* packages for every
     platform is still to come" and "Converting the net resolver with cgo is planned, and is what will change this"
     (UX-8) are restated in the present tense. Sources:
     - -recurse -cgo and -recurse=nuget -cgo: train 3, claude/c2-cgo-nuget-pack INC 1 (merge 8de0f7ece2; commits
       4531a7a37e and 32c6b517e5); route refusals skip their package: claude/c2-cgo-route-skip (merge f74b4d7385).
     - Another target with CC naming its compiler: INC 2a (commit 07378119f9; R3 steps aside without a CC, 78e369a4a9,
       merge 640d45c9eb).
     - The per-RID pack: claude/c2-cgo-pack-2b (merge ef9be9bd32): win-x64, linux-x64, osx-x64 and linux-arm64, osx-arm64
       left out by name (docs/NugetgoPublish.md, "Cgo"; an internal runbook, so not linked). osx-arm64 joined in the cgo
       arm (2026-11-28, claude/p5-cgo-osx-arm64).
     - The load-time target check (A6): train 4, claude/c2-cgo-a6 (merge c9143ae615, commit 77e91b3c0c):
       GoCgoLibraries.Register refuses in the cgo package's module initializer; before it, Resolve refused at the
       first C call. nugetgo-pack -Cgo refuses a restored go.lib without it ("the published 1.26.11.1 is refused by
       name"), and src/_nugetpush.ps1 pushes a -Cgo pack only with the "a6:" record. Master's golib carries it, so the
       next go.lib release carries it; no version is named here because none is set.
     - The local-closure rehearsal and the module-cache release with no go.mod: train 5, claude/c2-cgo-gopointer
       (merge 54b02b555d), not user-facing beyond the above.
     - At nuget-1.26.11.1, main.go's -cgo help read "Not combinable with -stdlib, -tests or -recurse" and converted for
       the host only (this section's text at the tag: "One package, one machine").
     - The net resolver: no merge in trains 1 to 7 converts it. -->

<!-- src/go2cs/internal/clihelp/options.go, the -cgo entry's history comment ("Not combinable with -stdlib or -tests. With -recurse, every non-standard-library package of the module loads cgo-on and each cgo package converts this way"); src/go2cs/csproj-template.xml:151 (`<ProjectReference Include="$(go2csPath)gen/go2cs-gen/go2cs-gen.csproj"`) and src/go2cs/csproj-template.xml:203 (`<ProjectReference Include="$(go2csPath)core/golib/golib.csproj" />`). COORD's ruling O2, 2026-11-14 (cgo 3.1's release-path seat). -->

**What is refused, by name.** Each of these is not supported yet; [the Roadmap](Roadmap.md#cgo) says what is planned.
- a pointer into Go memory handed to C as a `void *`, or to `C.GoBytes`, `C.GoString` or `C.GoStringN`, when that
  memory holds Go pointers (cgo's own rule) or go2cs cannot hold its storage still; the message names the call. Inside
  a method with a pointer receiver, `unsafe.Pointer(p)` of a pointer of the receiver's own type is refused when the
  package is converted: move the call into a function that takes the pointer as a parameter;
- a `#define` that is not a constant. A function or variable the preamble defines, or a C or assembly file of the
  package's own defines, is compiled into a side library beside the bindings, except in a package
  that names `#cgo pkg-config`. A name a C++, Objective-C, Fortran or `.syso` file of the package's own could define
  is refused by name, and so is a name two of the package's files define as a global symbol, which C's link and Go's
  both reject. A name the package's own C calls that nothing in the package defines and no library it links exports
  (another package's C, or a Go `//export` called by its C name) is refused by name when the side library is linked,
  on every target: Go links all of a program's C together, and go2cs links each package's C alone. So is a name in a
  library the package does not name in `#cgo LDFLAGS` (a preamble calling `sin` with no `-lm`), which go's link
  refuses too. A file of the
  package's own that nothing the package's Go uses needs is left out of the conversion,
  and named (`warning GO2CS2017`): a constructor in it runs under go and not here;
- an `//export` C calls on a thread no goroutine called C from (a thread the C library made), which ends the program
  by name; an export C calls by its name rather than through a function pointer Go handed it; and an export that is
  a method, returns more than one result or a result that is not a C scalar, or takes a parameter that is not a C
  scalar, a `void *`, a pointer to a C type, or a pointer to a pointer to a C struct (C's array of struct pointers,
  read through its address, an array view over it as go-sqlite3 reads `argv`, or a direct `*argv`). A pointer to a
  pointer to a C scalar, `char **argv` among them, is refused. An export C calls back through a pointer, on the thread
  of the Go call into C, runs as Go runs it. A panic in it reaches the Go code that called C, as it does under go, and
  `recover()` there stops it; but C gets the result's zero value and runs on to the end of its call, where under go
  the C frames between are abandoned. A further callback during that C call returns zero without running Go code, and
  the panic arrives only when the C call returns: a C call that never returns (a loop that keeps calling back) never
  delivers it, where go ends the program or unwinds at the panic;
  <!-- cgo Phase 5, claude/h-cgo-p5-same-thread (DESIGN-cgo-phase5-same-thread.md; the owner's OQ-1 ruling, option (ii);
       DESIGN-native-call-seam §14). Measured against go run by TestCgoPhase5* on cgo-e2e: linux 46190918867 at
       5d709013f4, six arms. -->
- a C variable whose type is not a C scalar or struct (an array, a pointer, a function pointer or a union);
  `C.x` of a scalar or struct type reads and writes the variable in place, as Go does, once a library the
  package links exports it;
- a C function used as a value, unless it is an `//export` (its address is then the export's native entry point), and
  `go C.f(…)` with a pointer cmd/cgo checks;
- a C function Go's own cgo build does not import by its C name: one a header renames (macOS on x64 makes
  `fstat` the symbol `fstat$INODE64`), or one the C compiler inlines. go2cs cannot tell the two apart, so it
  refuses both rather than bind a function C would not call:
  `error GO2CS2001: C.abs: cmd/cgo's own binary does not import a symbol named abs, ...`. Which
  functions those are depends on the compiler and the C library: `abs` and `labs` everywhere, and with glibc
  also `atoi`, `atol`, `toupper`, `tolower` and `fabs`.
  <!-- abs and labs refused on Linux, macOS and Windows; the glibc set measured on Linux x64 with gcc 15 and with
       clang 22. [plan](PLAN-cgo-interop.md) (internal record, unlinked 2026-10-26, OQ-1);
       docs/phase4/DESIGN-cgo-phase2-pinvoke.md §11.20 -->

**Where it differs from Go.** For a pointer to one whole Go struct or scalar, in a variable or a struct field, go2cs
hands C a copy of the value it points at, and copies it back after the call. A pointer to a scalar element of a Go
array or slice, a typed scalar view over Go storage, and memory pinned with `runtime.Pinner` cross in place instead,
held still for the call (an element of a Go array of C structs is copied with its whole array, as below). So cgo's
pointer check differs from Go's in five cases, all where a program breaks or bends cgo's pointer rules. In two, Go
panics and go2cs proceeds:
- a pointer held in a variable, when the object it points into also holds a Go pointer;
- a pointer held in a variable, when the object it points into lives in package-level memory.

Go checks a pointer held in a variable against the whole object it points into. go2cs proceeds in both cases, since C
only sees the copy (or, for a scalar element of a Go array, the array's own memory, which holds no Go pointer). This
variable check is the one most cgo calls in the Go toolchain's own cgo packages take.

In three, Go proceeds and go2cs refuses the call when it is made:
- a struct member that points at memory pinned with `runtime.Pinner`;
- any pointer under `GODEBUG=cgocheck=0`;
- a struct passed by value whose pointer member points into Go memory that holds no pointer.
<!-- 2026-11-23 .5 docs pass (P1), UX-13, at master 97cca467a2: the passage said "five places" over two bullets of
     2 and 3 cases, so the count was right and the list hid it. The five are DESIGN-cgo-phase2-pinvoke.md §11.16's
     amendment of 2026-11-11 (fixture functions PackageLevel, Sibling, Pinned and ByValue, plus cgocheck=0, an
     environment setting with no fixture). Re-read at 97cca467a2: src/go2cs/testdata/cgo/phase2 is unchanged since
     nuget-1.26.11.1; golib's GoCgoArgs.PointerMember still refuses every managed pointer member with cmd/cgo's
     "argument of cgo function has Go pointer to unpinned Go pointer" (covering Pinned and ByValue), and no switch
     reads cgocheck. Go memory handed to C without a copy (cgo 3.2 seat 1b) has not landed in trains 1 to 7, so
     none of the five changed, and the count is the same in 1.26.11.1.
     2026-11-30 (P6, COORD 033050Z ruling 3): seat 1b landed in train 11. Re-read in golib/runtime/GoCgoArgs.cs:
     StructPointer still mirrors a StandardBox or FieldRefBox; ScalarPointer pins an ElemRefBox or a typed view
     (RequireCrossable refuses storage whose element type holds references, as Go does) and a Pinner-held pointer
     (TryPinnerHeld); PointerMember still refuses every managed pointer member and reads no pin, and nothing reads
     GODEBUG cgocheck. So the five still stand; only the opening sentence narrowed, to the whole-value doors. -->

<!-- docs/phase4/DESIGN-cgo-phase2-pinvoke.md §11.16 and §11.20 (COORD's M1 ruling, 2026-11-11); the census is
     TestCgoCheckClosureFormsAcrossGorootsCgoPackages, hosted run 42973745743: address 31, variable 50, index 22,
     slice 0, defer 9, go 0 over GOROOT's 29 cgo packages (50 of the 81 checked calls that pass no element of a
     slice or an array take the variable check). -->

**A Go struct viewed as a C struct crosses as an image, and C's writes land when the call returns.** A struct
pointer that views a Go struct of another type which holds an array (net's
`(*C.struct_sockaddr)(unsafe.Pointer(&sa))`, `sa` a `syscall.RawSockaddrInet4`) has no storage go2cs can hand C, so
go2cs hands C an image of the whole Go struct, at Go's own offsets, and decodes it back after the call. It decodes
only when C changed the image, so C's write lands in the Go struct when the call returns, not while C runs:
- a goroutine that reads the struct during a blocking call sees the old value;
- if C and a goroutine both write it during the call, C's write wins at the return;
- a `bool` C writes as a byte other than 0 or 1 reads back as `true`.

Three views of one Go value in one call share one image, as Go's one memory does. One Go value handed to C both as
such a view and through another pointer of the same call is refused by name, and so is a view of a Go struct that
holds a Go pointer.
<!-- cgo Phase 3, increment 3.4, the struct image door: docs/phase4/DESIGN-cgo-phase3-marshaling.md 19.7 and 19.9
     (P3's B4 to B8, COORD inbox H 20261125T034229Z); GolibTests GoCgoImagesTests; e2e arms imgaddinto, imgmixed. -->

**A known memory-safety gap: a pointer rebuilt from a number, in three narrow cases.** A number made from a Go
pointer (`u := uintptr(unsafe.Pointer(p))`, then `unsafe.Pointer(u + n)`, or Go's one-expression form) and handed to
C as a `void *` crosses, since 1.26.12.1, as that Go memory, held still for the call, while go2cs can tell which
Go value it came from. In go2cs 1.26.11.1 such a number is refused by name. In both, three cases cross as C memory
instead, because go2cs is no longer holding the memory, or never was. In each, the call goes ahead, and the memory
may move while C uses it:
- a number kept after nothing uses `p` any more. go2cs stops holding the memory still, and the number reads
  as C memory. Go's own rules already forbid keeping a pointer as a `uintptr` like this;
- a number taken inside a method with a pointer receiver, from a pointer of the receiver's own type. go2cs
  makes that number without holding the memory still. Passing such a pointer to C directly is refused when
  the package is converted; taking it through a `uintptr` first is not caught;
- Go memory held still before the program's first cgo package was loaded, which can be missing from
  go2cs's record of what it holds.
<!-- docs/phase4/DESIGN-cgo-phase3-marshaling.md §16.9 (stop line S3.1-E, COORD's ruling C, 2026-11-12); the arm is
     GolibTests' APointerOverManagedStorageCrossesAVoidPointerOnlyAsTheFourDisclosedNumbers. 2026-11-14 (H, the
     release-notes audit): the one-expression form is emitted as unsafe.Add on master (src/go2cs/pointerArithmetic.go;
     TestPointerArithmeticFormEmitsUnsafeAdd, whose controls "held" and "reversed" stay numbers), and unsafe.Add's
     result keeps its box, so the door refuses it (the goadd arms, hosted cgo-e2e on linux-x64, win-x64, osx-arm64
     and osx-x64). The interior arm is GolibTests' ANumberBuiltByArithmeticOverAGoPointerCrossesAsDisclosed.
     2026-11-30 (P6, COORD 033050Z ruling 3): since seat 1b (train 11) unsafe.Add's result crosses as pinned Go memory
     (H's audit item (d), the goadd arms); the text above says so. -->
<!-- 2026-11-15 (H): narrowed by the pin-extent seat to the three cases docs/phase4/DESIGN-cgo-pin-extents.md
     section 4 leaves open: rows 7 (a released pin), 8 (a number minted with no pin) and 11 (an early pin; its routes
     are in section 11.2). The two arms named above were rewritten by that seat to assert the refusal:
     APointerOverManagedStorageNeverCrossesAVoidPointer and
     ANumberBuiltByArithmeticOverAGoPointerIsRefusedForEveryKindOfPin. Row 7 is AReleasedPinLeavesNoStaleRefusal;
     row 11 is asserted as disclosed in PinExtentsChildTests; row 8 is the receiver-type FromRef arm of
     DESIGN-cgo-phase3-marshaling.md section 16.9, whose direct form the cgo route refuses at conversion. Moved into
     the cgo section at the batch-308 merge, where P4 gave cgo a section of its own. -->

**A Go pointer in a `void *` member of one struct is refused with Go's text for the call's form.** For `C.f(&x)` Go
names the member's kind, "Go pointer to unpinned Go unsafe pointer"; through a variable holding the struct's address
(`p := &x; C.f(p)`) Go checks the whole object and says "Go pointer to unpinned Go pointer". go2cs says the same in
each, from the call form the conversion passes the wrapper.
<!-- P3's NIT 4 on the go-sqlite3 slice (2026-11-28): runtime cgocall.go:765 and :775 against :858-859. Closed on
     door 1 (DESIGN-cgo-struct-array-element.md section 4): the fold passes GoCgoWindow.Variable for the variable
     form, and the mirror door's copy-in checks under its Single, GoCgoCheck.Whole. -->

**A Go array of C pointers costs its whole length on every call.** `C.f(&argv[0])` lets C read or fill every
pointer in the array, as in Go. go2cs holds such an array as Go pointers rather than as machine words, so for the
call it copies every element of the array into a word array, hands C that, and copies every word C changed back
afterwards. The copy covers the whole array behind the slice, not only the part C uses: `argv[2:]` of a long array
copies the long array, on every call. A word C writes that points into the Go memory the call handed it, the array
itself included (`argv[0] = &argv[2]`), is refused by name, where Go would keep it. An array of C pointers that
lives in C memory crosses by its own address, with no copy.
<!-- cgo Phase 3, .5 cgo item 2 (docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.12.3, H's verdict (A), the word
     mirror): GoCgoWordMirror in golib, emitted for the out-parameter door and the void door. Rows: GolibTests
     CgoArgvTests and the cgo-e2e argv arms. -->

**A Go array or slice of C structs costs its whole length on every call.** `C.f(&cols[0])` lets C read or write
every struct in the array, before the one it is handed included, as in Go. go2cs holds such structs in a layout C
cannot read, so for the call it copies every element of the backing array into an array of C structs, hands C the
element's copy, and after the call copies back each element whose bytes C changed. So a goroutine's write to an
element C did not touch survives the call. The copy covers the whole backing array, from its first element, whatever
part C uses. Where go2cs differs from Go:
- C's writes land in the Go array when the call returns, not while C runs;
- two pointers into one Go array in one call (`swap(&a[i], &a[j])`), or one such pointer beside another pointer to
  the same array, are refused by name, where Go hands C the one array;
- a pointer C returns, or writes into a struct, that points inside an element (not at an element's start), or one
  past the array's end, is refused by name, and so is a pointer member C sets to another element;
- for an element before the slice Go checks (`&s[0]` where `s` is `cols[1:]`), or past its capacity (`cols[0:2:2]`), a
  Go pointer in a pointer member crosses as NULL, and a NULL C stores there is not seen; Go checks nothing there either;
- a C function used as a value (`defer C.f(&s[0])`, `go C.f(…)`, `f := C.f`) is checked as the address form, from the
  first element of the backing array, where Go checks the slice the call names;
- for `p := &x.cols[0]; C.f(p)`, Go checks the whole object that holds the array, and for a package-level variable
  holding Go pointers it panics; go2cs checks the array itself.
An element of an array in C memory crosses by its own address, with no copy.
<!-- Door 1: docs/phase4/DESIGN-cgo-struct-array-element.md (P3's F1-F4 and delta d1-d6; COORD's rulings 2026-11-28).
     GoCgoElements and GoCgoWindow in golib, GoCgoStructPointer.Elements; rows: GolibTests GoCgoElementsTests,
     GoCgoElementsSchedulerTests (default and GO2CS_MN), CgoStructWrapperTests.AnElementOfAGoArrayCrossesAsTheWholeArray,
     and the cgo-e2e slicecols* arms. -->

**Platforms.** A converted cgo program was built and run against the Go build of the same program on
linux/amd64, darwin/amd64, darwin/arm64 and windows/amd64, and printed what Go printed apart from the
differences above.
<!-- cgo Phase 2's G1 gate (docs/phase4/DESIGN-cgo-phase2-pinvoke.md section 11.22: hosted legs on linux/amd64,
     darwin/amd64, darwin/arm64 and windows/amd64) and Phase 3 increment 3.1 (43ac9e33fa, batch 305;
     DESIGN-cgo-phase3-marshaling.md section 16; hosted cgo-e2e legs 43638330006 linux-x64, 43638338397 win-x64,
     43638346986 osx-arm64 and osx-x64). -->

<a id="what-works-but-costs-you-something"></a>

## What works, but costs more than in Go

* **Speed.** In the [performance comparison](Performance.md), measured on `win-x64`, most compute lands
  within a small multiple of Go's time, string-heavy work takes several times longer, maps run at parity or
  better, and asking at run time whether a value satisfies an interface (`v.(fmt.Stringer)`) is the slowest
  thing converted code does. [Tuning converted code](Tuning.md) says which deployment and runtime settings to
  choose. Measure your own hot path, in Release.
* **Startup, memory and shipping.** A converted program loads .NET and one DLL per converted Go package it uses,
  and the JIT compiles each method the first time it runs; package-level tables are built when first read. What you ship is
  a .NET app, not one small static binary as with Go: `dotnet build` output needs the .NET 10 runtime, or rolls forward to a newer one when
  no .NET 10 runtime is installed, and
  `dotnet publish -r <runtime>` gives a self-contained folder compiled ahead of time with ReadyToRun, which starts
  noticeably faster (on linux-x64). `dotnet run` and `dotnet build` never get ReadyToRun
  ([how](ConsumingGoFromCSharp.md#rough-edges)).
  <!-- ReadyToRun: src/go2cs/csproj-template.xml:58 `<PublishReadyToRun>true</PublishReadyToRun>`; the startup figure is
       P1's PerfStartup reading cited in docs/ConsumingGoFromCSharp.md (linux-x64, median 488 ms JIT, 329 ms ReadyToRun,
       about a third less). Lazy tables: docs/ConversionStrategies.md, the [GoLazy] holder paragraphs (a package var
       whose initializer depends on nothing that changes is built on its first read). -->
* **Trimming.** A converted project carries the `partial` trim mode, and a C# project you write gets the same
  default from the packages. A trimmed publish runs, and its output matches the untrimmed build's. It warns
  (on linux-x64): one IL2104 for each `go.*` package with trim warnings, a handful for a program that uses `fmt`, and
  `-p:TrimmerSingleWarn=false` lists the warnings behind them, most of them golib's, `runtime`'s and `reflect`'s use
  of reflection. A project built from the converted source lists them all. A Native AOT publish adds two more codes: one IL3053
  for each package with AOT analysis warnings (today `runtime`, `internal.abi` and `reflect`), and one IL3000, where
  `runtime` reads `Assembly.Location` to open a symbol file; the path is empty in a native image, and `runtime` falls
  back to reading the file another way.
  <!-- IL3053 and IL3000: P3's cold first-user pass on the published 1.26.11.1 packages (linux-x64, .NET SDK 10.0.404,
       mailbox 2026-11-19 23:12Z): the colordemo's `dotnet publish -r linux-x64 -p:PublishAot=true` warned 12 times,
       8 IL2104 (the eight packages named below), 3 IL3053 (runtime, internal.abi, reflect) and 1 IL3000
       (runtime/managed_impl.cs, Assembly.Location in openPortablePdb). The codes were named only in
       PLAN-golib-full-trim.md before. First post-.4 docs batch, COORD 2026-11-20 07:19Z. -->
  <!-- Trim warnings: P1's reconciliation, linux-x64, go1.26.10, .NET SDK 10.0.112, at a8821c781a
       (claude/p1-trim-recon ddf7c054d7, docs/phase4/DATA-trim-recon-p1-2026-10-24.md §2-§4). A fmt program converted
       with -recurse=nuget against a local feed of the closure's packages: rc 0 and 8 IL2104, one each for errors,
       internal.reflectlite, internal.sync, golib, reflect, runtime, time and unsafe; with -p:TrimmerSingleWarn=false,
       110 (golib 41, runtime 40, reflect 14, time 6, unsafe 5, three others). The same program built with project
       references logs the 110 directly, which is C2's reading of the same day. In every arm the trimmed stderr equals
       the untrimmed build's. -->
* **Single-file and Native AOT.** A single-file publish needs ReadyToRun compiled per assembly
  ([Known issues](KnownIssues.md#a-single-file-publish-with-composite-readytorun-runs-out-of-memory)). Native AOT
  starts much faster, but it holds more memory, and once running it is slower than the JIT on most rows of the
  comparison (`win-x64`), and a publish compiles every converted package your program references in full
  ([Known issues](KnownIssues.md#a-native-aot-publish-of-a-program-that-references-the-packages-is-slow-and-large)
  has the measurements).
* **Allocation.** Converted code allocates where Go's compiler doesn't, so expect more garbage and
  failing `testing.AllocsPerRun` assertions.
* **Crypto, most hashing and `math/big` run Go's portable code**, the way Go builds with `-tags purego`:
  correct, validated, and slower than Go's assembly. The difference shows in a TLS handshake.

<a id="third-party-modules-where-they-trip-today"></a>

## Problems with third-party modules

The [validated modules](ValidatedModules.md) page lists the modules validated so far.

* **A dependency's assembly converts to methods that throw when called, unless the module has the same in Go and go2cs may use it.**
  A plain `-recurse` (your module plus its dependencies) applies `safe`, `purego` and `noasm` for
  you, so a fast path behind `!purego` or `!noasm` is replaced by the library's pure-Go fallback
  ([Build tags for a module](ConvertingAModule.md#build-tags-for-a-module)). Where a file is
  gated on the architecture alone, go2cs takes the Go files the module ships for other processors, for a
  list of modules that ran beside Go and for those you name with `-module-portable`
  ([Assembly in a module](ConvertingAModule.md#assembly-in-a-module)). Every other package keeps the stubs,
  and the conversion names each one (`warning GO2CS2012`). The portable code is slower than the assembly.
  Where the same package already holds the answer in Go under another name, go2cs
  forwards the stub to it: zeebo/xxh3's `accumNEON` and `accumBlockNEON`, which its arm64 build calls for
  every input over 240 bytes, are forwarded to its own `accumScalar` and `accumBlockScalar`, so plain xxh3
  builds and hashes as Go does on arm64 too ([below](#unsafe-header-views)). An explicit `-tags` replaces every
  default, so include `safe,purego,noasm` with yours, and under `-tests` include `math_big_pure_go` too.
  <!-- The sibling rows: src/go2cs/asmForwardBodies.go, guarded by TestAsmSiblingForwardEmission and
       TestAsmSiblingForwardIsRefusedBySite. The earlier text here said hashing works because the converted
       klauspost/cpuid never reports AVX2/SSE2 under noasm; that held for the amd64 vector stubs and missed both
       the header views (every architecture) and arm64, where accum_stubs_arm64.go sets hasNEON = true as a
       constant. -->
  <!-- 2026-11-30 (i9): until claude/i9-asm-forward-ref (4af8a7203b) the forward did not compile on arm64, CS1620
       x2, because ref lowering takes accumScalar's and accumBlockScalar's non-escaping pointer as `ref array<u64>`
       while the bodyless stub keeps its box; the forward now passes `ref (acc).DerefOrNull()` there. Readings beside
       the xxh3 bullet below. -->
* **A test suite that imports testify depends on the `safe` tag.** Its bundled go-spew does pointer
  arithmetic into `reflect.Value` at load, which the runtime library refuses by design, and go-spew's
  `safe` tag selects its fallback. Drop the tag, with `-module-safe-tag=false` or an explicit `-tags` that
  leaves it out, and the converted test program dies at startup. With the tag on, testify works: on the master
  branch, github.com/stretchr/objx's suite, which uses testify, validates
  ([validated modules](ValidatedModules.md)).
  <!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: objx v0.5.2 and v0.5.3 rows in docs/ValidatedModules.md,
       landed in train 6 (merge bb6267d0e4); docs/ValidatedModules.md at nuget-1.26.11.1 has no objx row. -->

* **A hung test is stopped, where `go test` waits.** A converted test still running 15 minutes after it
  started is reported as a failure and marked abandoned, and the run moves on to the next test
  (`-test-deadline` changes the limit, [Command line](CommandLine.md)). Its goroutines keep running, so
  every later result says it ran after the abandoned test.
  <!-- docs/CommandLine.md, the -test-deadline row (default 15m; 0 turns it off). A converted test's argv has the
       shape go test gives a test binary:
       src/core/testing/TestOptions.cs:255-257 `keeps argv exactly the shape…gives a…test binary`. pflag's suite
       reads identical to its published proof at 9dcf0bafe1 (docs/phase4/DATA-p2-nugetgo-trial-2026-10-24.md §3). -->
* **Converter bugs that surface as C# compile errors**, usually in corners of the type system. In your
  own code, reshape the Go. In a dependency, point a `replace` at a patched copy, or fix the generated
  `.cs` and mark the file `[module: go.GoManualConversion]` so the next conversion leaves it alone. New
  ones still turn up: please [report them](#when-something-does-not-work).
* <a id="unsafe-header-views"></a>**github.com/zeebo/xxh3 converts as is, including the two things that used to stop
  it: its `unsafe` header views and, on arm64, its NEON assembly.** The views of a string's or a slice's bytes run as
  Go's do: a string or a `[]byte` read through its header,
  `*(*struct{ p unsafe.Pointer; n uint })(unsafe.Pointer(&s))`, then bytes read or written at
  `unsafe.Pointer(uintptr(p) + i)` or through `(*[8]byte)(p)`. It computes the same hashes as Go on windows/amd64,
  linux/amd64, linux/arm64 and macOS on Intel and Apple silicon, with no `replace`. The
  repository's copy of xxh3 at `src/forks/github.com/zeebo/xxh3@v1.1.0`, which has no `unsafe` views, is no longer
  needed for it.
  <!-- 2026-11-30 (i9, COORD 20261130T091434Z and 100159Z): TestXxh3LongInputsHashAsGoDoes on the union of
       claude/i9-asm-forward-ref 4af8a7203b and this branch (a17e2053fc, not for merge), os-matrix cgo-e2e: PASS on
       linux-arm64 and linux-x64 (run 46394410319), win-x64 (46394420521), osx-arm64 and osx-x64 (46396121903), each
       "go printed 6 lines; the converted program printed 6 lines". This bullet is true only with that seat landed
       beside it. The fork stays in the repository for .5 because ritchiecarroll/typescript-go-cs's published
       conversion consumes it (COORD 084023Z); nothing else needs it. Before this the bullet read "does not build on
       arm64 yet" and pointed arm64 users at the fork. -->
  <!-- The comment below holds the readings the earlier "does not build on arm64" bullet was written from. -->

  <!-- 2026-11-30 (i9 seat claude/i9-xxh3-closeout, COORD 20261130T081413Z and 084023Z): TestXxh3LongInputsHashAsGoDoes
       (src/go2cs/asmForwardBodies_test.go, plain zeebo/xxh3 v1.1.0 with no replace) at master 4e3850f0b8 plus the
       test, os-matrix cgo-e2e at d08a3c2694: PASS on linux-x64 (run 46383135944), win-x64 (46383140015) and osx-x64
       (46383132007; that job's only red was an artifact upload), each "go printed 6 lines; the converted program
       printed 6 lines"; the same PASS on the i9 (win-x64). FAIL on linux-arm64 and osx-arm64: CS1620 x2 at
       accum_stubs_arm64.cs:13 and :17, the forwarders pass the pointer box `acc` where accumScalar and
       accumBlockScalar take `ref array<u64>`. The header-view cure is train 10's C45 (3063d7e7cc). The fork stays for
       .5: typescript-go-cs's published conversion consumes it (COORD 084023Z), and arm64 needs it until the forward
       compiles. BOARD 2026-11-30, i9. -->
  <!-- Before 2026-11-30 this bullet read "`unsafe` views of a string's or a slice's bytes are not supported yet",
       said they stop with a named runtime panic, and that go2cs had no general fix for them; the cure had landed in
       train 10 and the bullet was not updated. -->

  <!-- 2026-11-23 .5 docs pass (P1), UX-8: was "The general fix is planned." No header-view change landed in trains 1
       to 7 (no matching merge in `git log --first-parent nuget-1.26.11.1..97cca467a2`), so the bullet states the
       present state. -->

  <!-- C45 (COORD rulings 2026-11-11): option D for 1.26.10.4, the fork src/forks/github.com/zeebo/xxh3@v1.1.0 with
       its FORK.md and identity/check.sh (16,632 results byte-identical to the original under real Go); option A, the
       general fix, is a post-1.26.10.4 train, docs/phase4/DESIGN-unsafe-header-views.md on branch
       claude/c1-c45-header-views. The panics: "cannot read native memory as <header type>: its CLR layout is not its
       Go layout", "unsafe pointer arithmetic on a managed pointer with no address", and "cannot view native memory as
       array<Byte>: the address has no managed element storage behind it" (Behavioral UnsafeHeaderViewFamily, parked
       on that branch). -->
* **A store through a `[]byte` read as a string panics, or is lost.** `*(*string)(unsafe.Pointer(&b)) = s`, and the
  same store through a two-word string header (`*(*struct{ p unsafe.Pointer; n uint })(unsafe.Pointer(&b)) = h`),
  replaces the slice's data pointer and length in Go and keeps its capacity. The views go2cs reads these through are
  read-only. When the conversion is written in the assignment itself, as above, the converted statement panics with
  `go2cs: store through a read-only view`; in a `for` statement's init or post clause, the converter stops on the file
  and names it (`GO2CS2008`). When the string view is held in a variable first
  (`p := (*string)(unsafe.Pointer(&b)); *p = s`), or passed to a function that stores through it, the store goes into
  the view, which panics by name on the next access through `p`. If there is none, the store is lost with no word:
  `len(b)` still reads the old length. A store through a header view held the same way panics by name at the store.
  <!-- C45, P3's read 2026-11-24 (finding 2): the store used to land in a temporary view box and be lost silently. The
       converter's readOnlySliceViewStore emits the panic; Behavioral UnsafeHeaderViewRefusals; matching Go's store is
       the BOARD row of 2026-11-24 "a store through a slice read as a string or string header" (OPEN, post-.5).
       P3's delta read of e87b097396 (COORD 20261124T063422Z): the variable form is not refused at the statement
       (readOnlySliceViewStore needs the conversion under the star) and the view's own check runs on its next access
       (golib ж.SliceStringViewBox.cs); the for-clause form stops the file, since a throw cannot stand in a C# for
       header. UnsafeHeaderViewRefusals has both variable arms; the "last access" arm prints the wrong 3 on purpose. -->
* **Some stores through a slice or string header are lost.** Go code can view a slice as its header,
  `h := (*reflect.SliceHeader)(unsafe.Pointer(&b))`, and change the slice by storing into the header. Stores to a
  field (`h.Len = n`), through the address of the length or the capacity (`p := &h.Len; *p = n`), and of the whole header
  (`*h = other`) change `b`, as in Go. A store through the address of `Data` (`p := &h.Data; *p = d`), and a few rarer forms,
  do not reach `b`.
  [Known issues](KnownIssues.md#some-stores-through-a-slice-or-string-header-are-lost) lists them, says which ones the
  conversion warns about (`GO2CS2029`), and gives the way around: `unsafe.Slice` and `unsafe.String`.
  <!-- P6, the whole-header-store seat (T39), COORD 20261221T211023Z: SliceHeaderBox and StringHeaderBox, limit L1. A
       ref to a field cannot be intercepted; HeaderStoreCommits holds the field and whole stores against go run. -->
* **A slice stored through a pointer to a header the program built does not change the header.** A slice or a string read
  out of such a header, `*(*[]byte)(unsafe.Pointer(&h))`, is the one Go reads. After `p := (*[]byte)(unsafe.Pointer(&h))`
  the pointer follows `h`, but `*p = append(*p, x)` leaves `h.Len` as it was. The conversion warns at such a store, and where
  `p` is passed on, returned or kept (`GO2CS2029`). Assign the slice to a variable and view that variable's header instead. A header whose capacity runs past the
  array its `Data` points into panics by name when it is read, where Go builds the slice.
  <!-- P6, 2026-12-22, claude/p6-header-read-back: golib's HeaderValueBox; the rows are HeaderReadBack and HeaderValueTests. -->
* **One bad dependency blocks everything above it.** A package that fails to convert, or that the
  converter refuses, is reported and skipped: the rest of the module still converts, and every project
  that imports it fails to build. The run ends with exit 1, and its summary names each such package
  and, for a refused one, each converted package that imports it. `-recurse=module`
  [converts only your packages](ConvertingAModule.md#optional-convert-the-module-only-and-deal-with-its-dependencies-later).

<a id="what-validated-means-and-what-it-doesnt"></a>

## What "validated" means

A package's own Go `Test` functions were converted, run, and compared with `go test` verdict for
verdict, by full test name. That leaves some things out:

* **Tests only.** Examples, benchmarks and fuzz targets never run, and there is no race detector. A program that calls
  `testing.Main`, runs the result of `testing.MainStart`, gives `testing.RunExamples` a list, or gives
  `testing.RunBenchmarks` one with `-test.bench` set, panics with a text that says so.
  <!-- src/go2cs/testConversion.go:4629 `entry.Kind, entry.Status, entry.Reason = "fuzz", "unsupported", "fuzz execution is deferred to Phase 4D"`;
       Example- and Benchmark-only test files are left out of the compile set, :897
       `// Phase-4D file exclusion (option-a ruling): drop Example/Benchmark-only test files from the`. -->
* **Matched is not passed.** A test that skips on both sides counts as a match and measures nothing.
* **Disclosed differences are real differences.** Where a Go test asserts something a managed runtime
  can't satisfy, or doesn't yet, its exact failure is pinned and listed on the package's proof page,
  linked from [Validated Test Packages](ValidatedTestPackages.md)
  ([Disclosures](ValidatedTestPackages.md#disclosures) explains the kinds). Read the list for each
  package that your program depends on.
* **The first pass runs untiered.** `go2cs -tests` runs the converted tests with .NET's tiered compilation off,
  so each method is fully compiled the first time it runs. A test that times a few tens of milliseconds across
  code it has not called before can fail where Go passes. Pass `-test-tiered` to run such a test as a .NET
  program normally runs.
  <!-- 2026-11-30, P6 for COORD 081431Z: go-cache's TestCacheTimes (a 70 ms expiry checked after 55 ms of waits)
       failed 10 of 10 harness runs and passed 3 of 3 with -test-tiered; the published host by hand passed 10 of 10
       tiered and failed 10 of 10 under DOTNET_TieredCompilation=0, and its second pass in one process passed. The
       untiered first pass spent about 60 ms compiling (Set 11-14 ms, the first 25 ms wait 38-41 ms, the first Get
       28-30 ms). The timers were on time after the first pass. BOARD 2026-11-30, P6, has the table. The default
       comes from testHostRunEnv (src/go2cs/testConversion.go) and -test-config Release. -->
* **Nothing about your dependencies.** `go2cs -tests -recurse` tests the packages of the module you
  point it at, never its dependencies, so run it on each dependency you lean on.

## Platforms and toolchain

* **Go's security fixes arrive with go2cs releases.** The converted standard library is a conversion of
  the Go release in [Requirements](DotnetTool.md#requirements). A fix Go issues later reaches you when go2cs
  converts and publishes that patch. A project converted with `-recurse=nuget` takes it on its next
  restore, because its `GoStdLibVersion` is the Go minor with a float, such as `1.26.*`
  ([Roadmap](Roadmap.md#go-releases)). One that references a module's own `nugetgo` package takes it when you convert it again.
  <!-- The float: src/go2cs/toolchainResolution.go:525 `return strings.TrimPrefix(minor, "go") + ".*"`; the release
       lines: docs/PLAN-version-lines.md (master carries the current Go line with patch hops). -->
* **One Go release, built for .NET 10.** Convert with the Go release in
  [Requirements](DotnetTool.md#requirements), which the go2cs dotnet tool downloads for you; building the
  converter from a clone needs Go 1.26.12 or later (the release `src/go2cs/go.mod` names). `go2cs -version`
  should show that one release throughout. Rebuild after
  every pull. Each [GitHub release](https://github.com/ritchiecarroll/go2cs/releases) carries the converter
  prebuilt for six platforms, with Authenticode-signed Windows executables and a GPG-signed `SHA256SUMS`
  (`SHA256SUMS.asc`, by the key that signs the release tag). Converted projects and the `go.*` packages target
  `net10.0`; on a machine with no .NET 10 runtime a converted program runs on a newer one, which the packages are not
  validated on ([FAQ](FAQ.md)).
  <!-- .github/workflows/release-binaries.yml: a nuget-N.N.N.N tag builds the converter for six platforms and drafts a
       GitHub Release with the archives, SHA256SUMS and the attestation bundle. src/sign-release-binaries.ps1 (the
       release machine) signs the Windows executables and SHA256SUMS on the draft; .github/workflows/attest-release.yml
       attests the archives as the draft then holds them. Signing began with the 1.26.10.2 release. -->
* **Where it runs.** The standard library is validated on Windows, x64 and Arm64, on Linux, x64 and Arm64 (glibc, on
  Microsoft's build of .NET: Ubuntu's own package has an entry in [Known issues](KnownIssues.md)), and on macOS,
  Intel and Apple silicon. The [roster](ValidatedTestPackages.md) shows each package's counts on each platform; the
  Windows-only packages have no Linux or macOS reading. The packages ship `win-x64`, `linux-x64`, `linux-arm64`, `osx-x64` and `osx-arm64`.
* **Windows on Arm64 uses the Windows build of the packages.** The go2cs tool runs there natively, and a converted program
  runs with the `win-x64` build of the packages on Arm64 .NET. Go's own tests were read there against Go for Arm64: 238 of 239
  packages, and [`runtime`](ValidatedTestPackages.md) is still open. Code that Go picks by processor when it is converted is the `amd64`
  choice. cgo works there since 1.26.12.3. A build for any other platform is refused
  ([Known issues](KnownIssues.md#platforms-the-packages-do-not-ship)).
* **A call back from C needs some stack.** Go runs a callback on a stack of its own; a converted program runs it on the C
  thread's. When C calls back with almost none of the thread's stack left, the program ends with a stack overflow.
  <!-- 2026-12-28 (J541): runtime's TestBigStackCallbackSyscall, a 16 MB C thread filled 64 KB at a time, ends the test program on windows-11-arm
       (run 52392446013). On x64 a C# program of the same shape ran its callback with 32 KB left and overflowed with 28. -->
  <!-- 2026-12-28 (COORD, on the owner's question). Windows 11 on Arm64 (GitHub's windows-11-arm), the published tool and packages of
       1.26.12.2, .NET 10.0.405: a program of 18 lines over goroutines, files, exec, HTTP, JSON, gzip, SHA-256, math/big, regexp, unsafe sizes
       and a kernel32 call prints what go1.26.12 windows/arm64 prints, runtime.GOARCH included, from a build and from a self-contained publish
       for win-arm64 (runs 52302937607, 52307377356). Its Native AOT publish ends in LNK2013, BRANCH26 fixup overflow, whole and with
       TrimMode=full. golib's tests at the release: 4,371 pass; the 19 that fail call a C library that the test build has for x64 only
       (run 52299534276). Go's own library tests: runs 52319825975, 52328262106, 52346032632, 52356328991, 52367702884, 52377513548 and
       52392446013, by package in the roster. cgo and the package checks: run 52338784901, at 38d7d2b81e. -->
* **Native AOT on Arm64 is for small programs.** On Linux and Windows, .NET 10 cannot make a native executable with more than 128 MB of
  code, and one that uses `net/http`, `crypto` and `regexp` has more
  ([Known issues](KnownIssues.md#on-arm64-a-native-aot-program-with-more-than-128-mb-of-code-does-not-link-or-stops-at-its-start)). A self-contained publish without Native AOT has no such limit.
  <!-- linux-arm64: the roster's Linux line (236 of 236 banked at linux-arm64, S7 waves, DATA-la64-s7-bank-plan.md). -->
* **One conversion, one operating system.** Go picks build-tagged files at conversion time, so convert
  once per OS (`-platforms linux/amd64`), into separate output folders.

## Reading and debugging the output

* **You debug the C#.** Breakpoints, stepping and compiler errors are on the generated `.cs`. A Go
  panic's own traceback does name the Go file and line, read from the program's `.pdb` files: a publish
  with `-p:DebugType=none` keeps the frames and loses every file and line.
  <!-- P1's reconciliation, linux-x64 (claude/p1-trim-recon ddf7c054d7, docs/phase4/DATA-trim-recon-p1-2026-10-24.md §5
       finding 2): "With -p:DebugType=none the traceback keeps its frames but loses every file:line line." -->
* **Some letters in the C# are not on a usual keyboard.** `ж<T>`, `Ꮡx`, `goǃ(...)`, `ᐸꟷ(ch)`: several look like
  punctuation and are letters, so an ASCII search does not find them. See the
  [glyph table](ConversionStrategies.md#reading-converted-code-names-and-glyphs).
* **Don't hand-edit converted files, the `.csproj` included.** The next conversion rewrites them, so pass
  build settings with `-p:`. For code, fix the Go, keep your own C# in a separate file, or mark a whole
  file `[module: go.GoManualConversion]` ([how](ConversionStrategies.md#manually-converted-declarations))
  and merge later Go changes yourself. A renamed Go file leaves its old `.cs` behind, still compiled.
* **Start with `go2cs -recurse=nuget <module> <out>`**, the one form whose output restores and builds
  with nothing staged. Go comments are dropped unless you pass `-comments`.
* **C# can call converted Go** ([rough edges](ConsumingGoFromCSharp.md#rough-edges)), but Go source cannot call .NET.

<a id="what-you-might-expect-to-break-and-doesnt"></a>

## What works, although it looks difficult

The language itself (generics, closures, struct embedding, range-over-func, typed nil pointers in
interfaces, randomized map order), `defer`/`panic`/`recover`, channels and `select`, `reflect`
(`encoding/json` and `text/template` pass their own suites on it, on Windows, Linux and macOS), and `net/http` with HTTP/2 and
`crypto/tls` over real sockets.

<a id="when-you-hit-a-seam"></a>

## When something does not work

1. **Start from a clean Go build**: `GOTOOLCHAIN=local`, then `go build ./...` for the same OS and tags.
2. **Read the conversion's warnings and its summary line**, not the exit code.
3. **A clean build that throws `NotImplementedException`** wants a pure-Go build tag. **A C# compile
   error in converted code** is most likely a converter bug.
4. **A behavior difference in the standard library?** Check the package's disclosures on
   [Validated Test Packages](ValidatedTestPackages.md).
5. **Check [Known issues](KnownIssues.md)**, then
   [open an issue](https://github.com/ritchiecarroll/go2cs/issues) with the output of `go2cs -version`,
   your OS, the error text, and the smallest Go that reproduces it.

A limit that is not on this page is worth an issue too.
