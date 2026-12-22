# go2cs 1.26.12.1: the full release notes

![go2cs](../images/go2cs-small.png)

> Full text of the December XX, 2026 announcement, condensed in the
> [go2cs News Archive](../NEWS.md#december-xx-2026--packages-initialize-in-gos-order-deadlocks-stop-as-in-go-and-code-that-reads-closer-to-go).

<!-- 2026-12-04 (G), the .5 release docs seat (claude/g-dot5-release-docs on master b84fd81611, COORD dispatch
     20261204T074925Z and its steers): this page carries the release's full text. Its sections from "What changed" to
     "Upgrading from an earlier release" are docs/DRAFT-news-next.md's held entry, moved here on the .4 precedent
     (the release-controls batch, 0da8ce11c4): each status mark dropped, every source comment kept, every relative link
     rebased for this directory. Every bullet the draft marked QUEUED had landed by b84fd81611: r-r7-chan-map-num
     (11f0a5dde1), i9-alias-keyword-escape (c7cba87148), p5-darwin-arm64-d6 (794356390d), p2-numeric-caster
     (067cccd25e), p2-new-zero (b297ccaa5e), g-template-accessor-compat (93ba8fd1a3), h-registry-key-compat
     (b84fd81611), c2-d-named-functype (as i9-d-union, d62a18c559), i9-asm-forward-ref (4b5dd225ec) and i9-xxh3-closeout
     (6c470216a4), p5-stackappend-optin (cfdaddaa02), p2-embed-iface-assert (71d314e93c), p2-embed-iface-depth2
     (f74324baa4), p4-cli-help (354da6fa52). The draft's header said GoBreakFloor was still 1.26.11.1 and wall E had
     not landed; both were overtaken (train 10, cb6def82a2; train 11, 58124df9a9), so wall E now leads Upgrading. The
     Δ-name cure's merge, a placeholder in the draft, is 528c057cfa (claude/p2-delta-go-name, train 11). The M:N
     bullet's "works only inside a go2cs repository clone" was overtaken by train 15's 22884b0d6e and is corrected. The
     section ordering follows the owner's 2026-11-26 rule: upgrade notes in their own section toward the bottom. The
     date is set on publish day, in this page's quote and link as in the entry. -->

---

## What changed

- **A generic under a method-set constraint that is not
  self-referential now converts within its own package.** On every converted platform, a generic function or type
  whose constraint lists methods, and whose signature puts the type parameter where go2cs's constraint proxy cannot
  carry it (a generic named type, or the type parameter in a result, a map, a channel or a pointer), takes a shape
  witness: the type parameter stays the Go type, and its method calls go through a witness type that
  `package_info.cs` declares. Before, go2cs refused these with `GO2CS2005`. A site the witness cannot place yet, such
  as a constraint or type argument from another package, is refused with `GO2CS2013`, which names the site. See
  [Diagnostic codes](../DiagnosticCodes.md).
  <!-- R shape-witness stage 1, READY 2026-11-19 11:53Z at 202d0ee3ad (inbox/COORD/20261119T115335Z-R.md), P3's
       review fixes at 529de5fc92, tip 5a4655646b (20261119T201550Z-R.md, run 8 20261119T224840Z-R.md). Stage 1 is
       same-package constraints only; %T and stack traces naming a carrier are stage 3. Design:
       docs/phase4/DESIGN-constraint-proxy-nonself.md section 12. Footprint in the standard library: one package, on
       all four targets. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 5cd4536a09 (claude/r-shape-witness-on-p5 68a7818821, the stage-1 seat
       rebased on the GODEBUG adapter). "a new error code" became GO2CS2013, registered at 97cca467a2. -->
- **The converter stops where it would have left a marker in
  its output.** Some names are known only after a package's records are final, so the converter writes a marker and
  rewrites it afterwards. When that pass cannot finish a file, go2cs now stops with error `GO2CS2014`, which names the
  file and line, where it warned and left a marker that does not compile. This applies on every converted platform.
  See [Diagnostic codes](../DiagnosticCodes.md).
  <!-- P5 godebug adapter seat, READY 2026-11-19 12:37Z at 95d7d7b04f (inbox/COORD/20261119T123751Z-P5.md),
       renumbered at cbc0aa3cc8 (20261119T185441Z-P5.md). The one corpus file it moves:
       internal/godebug/godebug.cs.auto, the same line on all four targets. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge f4f933aac7 (claude/p5-dot5-godebug-adapter cbc0aa3cc8). "a new error
       code" became GO2CS2014. Dropped as internal (a review copy, not shipped code): "A package written entirely by
       hand now has the markers in its review copies (`.cs.auto`) rewritten too." -->
- **Stack traces and `runtime.FuncForPC` name functions as Go does.** Every
  function literal now carries its Go name in a `[GoFunc]` attribute (`[GoFunc("main.func1")] () => …`, and
  `(*runner).fork.func1` for one inside a method), and a frame of a method body is named as Go names the method. A
  stack trace, a panic's trace and `runtime.FuncForPC` print those names, on every converted platform.
  <!-- 2026-11-23 (P1): train 6, merge 4029e7f3d4 (claude/c1-literal-names-t6 6d33e12c75): golib GoFuncAttribute
       832b50c1e8, the converter aaf504e10b ("every function literal carries GoFunc"), runtime e67d2eac5c ("a literal's
       frame is named from its GoFunc attribute first"), behavioral LiteralFrameNames be4a4eae9c (red first); the corpus
       regen 561f10a45b (560 files on four targets). Method frames: train 4, merge 027073dd1f (c1-glyph-methods), runtime
       82b890a1b1 ("a function literal in a method is named under the method's receiver, as Go names it") and
       GlyphLibraryFrameNames f4175e4135. Samples: ConversionStrategies.md (GetPrintLn.func1) and
       defer-panic-recover.md ((*runner).fork.func1). -->
- **An `unsafe.Pointer` read through `reflect` is still the same pointer.** `reflect.ValueOf(u).UnsafePointer() == u`,
  for `u` an `unsafe.Pointer`, was false. So was `unsafe.Pointer(uintptr(u)) == u` once `fmt` had printed `u` with
  `%p`, or `reflect`, `hash/maphash` or a printed map's keys had read it, and that rebuilt pointer missed its own entry
  in a map. All of them now answer as Go does.
  <!-- 2026-12-22, claude/c1-reflect-unsafe-pointer: reflectPointerToken (src/core/reflect/value_impl.cs) registered the
       Pointer object under its number where the registry needs what it points at. Held by the row
       InterfaceHeaderPointerFamily, "UnsafePointer of an unsafe.Pointer Value" and "unsafe.Pointer rebuilt after %p",
       both red without the fix. Published 1.26.11.1, run 2026-12-22: false on
       every route. -->
- **A type defined as `unsafe.Pointer` reflects as one.** For `type P unsafe.Pointer`, `reflect` says
  `Kind() == reflect.UnsafePointer`, where it said `reflect.Struct`, so `fmt` prints a `P` as the pointer and not in
  braces, and `IsNil`, `Pointer`, `UnsafePointer` and `ConvertibleTo` answer as Go does. `reflect.Value.SetPointer`,
  which panicked, stores the pointer, for a `P` and for an `unsafe.Pointer`.
  <!-- 2026-12-22, claude/c1-unsafe-pointer-kind: GoReflect.KindOf and ZeroValueOf (golib), reflectPointerToken and a
       hand-owned SetPointer (src/core/reflect/value_impl.cs). The row: NamedUnsafePointerReflect. -->
- **A pointer to an array converted to a pointer to another array type is the same pointer.** With `type arr [3]int` and
  `var b arr`, `(*[3]int)(&b)` reached `b`'s elements but was equal to no other pointer, `unsafe.Pointer` and `weak.Make`
  of it did not name `b`, and a nil `*arr` converted this way panicked. `(*arr)(&a)` for `a` a `[3]int`, and
  `*(*[3]int)(&h.s) = v` in a file that does not import `unsafe`, did not compile. All of them now do what Go does, and
  so does the same conversion made with `reflect.Value.Convert`.
  <!-- 2026-12-22, claude/c1-array-pointer-conversion-own: src/core/golib/ж.SharedArrayBox.cs, IGoArrayStorage.cs,
       src/go2cs/arrayPointerConversion.go. The rows: ArrayPointerConversion; GolibTests SharedArrayPointerTests. -->
- **`%p` prints the number `unsafe.Pointer(p)` carries.** `fmt`'s `%p`, `reflect.Value`'s
  `Pointer` and `UnsafePointer`, and the order `fmt` prints a map with pointer keys in, now read the same number as
  `unsafe.Pointer(p)`, so `fmt.Sprintf("%p", p) == fmt.Sprintf("%v", unsafe.Pointer(p))` holds as in Go. A pointer to
  storage that holds no references reports its pinned address, and the pin lasts as long as the pointer's box. A
  number read from `reflect.Value.UnsafeAddr` and turned back into a pointer, including through the field's
  underlying type, now names the field, where its first dereference panicked.
  <!-- 2026-11-23 (P1): train 6, merge a61eec7463 (claude/h-pfmt-identity 8426a92c29), COORD's %p ruling 2026-11-22,
       option A (1721a77ac4). The text: ConversionStrategies-Reference/pointers.md, the order-token paragraph and the
       convert-back paragraph (gojq's code tests); docs/phase4/DATA-pfmt-identity-2026-11-22.md. -->
- **`go2cs -cgo` combines with `-recurse`.** A module's cgo packages
  convert with the module; under `-recurse=nuget -cgo` they reference the `go.*` packages, for the machine's own
  operating system and architecture. A cgo package whose C use go2cs refuses is skipped by name and the rest of the
  module converts (a single-package `-cgo` run still stops). A `-cgo` conversion can also target another operating
  system or architecture with `-platforms` when `CC` names that target's C compiler (for example
  `zig cc -target <triple>`). Such a module uses the standard library converted without cgo, so `net` resolves host
  names with Go's own resolver and `os/user` reads the user database files; a package that imports `runtime/cgo` or
  `plugin` is refused by name. Packing a cgo package for every platform is still to come. See
  [Limitations](../Limitations.md#cgo).
  <!-- 2026-11-23 (P1): train 3, merges 8de0f7ece2 (claude/c2-cgo-nuget-pack ef5c439ee1: -cgo with -recurse 32c6b517e5;
       another target with CC 07378119f9 and 3fe912eafd; runtime/cgo and plugin 4e98cf5fab), f74b4d7385
       (claude/c2-cgo-route-skip 1207fc9db1: a route refusal skips its package, 2b4e84400e) and 640d45c9eb (re-seat
       78e369a4a9: no C compiler, no target check). The text: Limitations.md "One target", DotnetTool.md (the
       `-recurse=nuget -cgo` paragraph) and CommandLine.md's `-cgo` row. -->
- **More of C's memory reads as Go's under `-cgo`.** A pointer field of a C struct
  (`l.next`) is read and written at its Go offset in C memory, and `*pp` and `*pp = v`, where `pp` is a `**C.T`, load
  and store the C pointer itself.
  <!-- 2026-11-23 (P1): train 4, merge 1f2a9afdfc (claude/h-cgo-sb2a ad632f3c2b: [GoCgoStruct] afdfa55880, the golib
       read and write 8352e4c998, go2cs-gen's properties 0b223db1a0; three of the four cgo phase 3 layout pins
       retired); train 6, merge 5f2f2d0aa3 (claude/h-cgo-1c 487a168cb1: the **C.T load and store 68220bfa6f).
       docs/phase4/DESIGN-cgo-phase3-marshaling.md 18.9 and 18.11. -->
- **A pointer word stored through `*unsafe.Pointer` or into a func variable is
  kept.** `*p` and `*p = v`, where `p` is a `*unsafe.Pointer` that names a word of C memory or of Go memory rebuilt
  from a number, read and write that word. Storing a func value's word into a func variable through `unsafe.Pointer`
  now sets the func, where the write was lost. A word that is not a func value's word, or that names a closure
  nothing else holds, panics by name ([Limitations](../Limitations.md)).
  <!-- 2026-11-23 (P1): train 1, merge 90e20f2d49 (claude/h-cgo-32 c41bb9d3a1: the word doors df230c8d43; nil-holding
       managed slots a40cceb435 and d02c2dda3b); train 5, merge 3d7d5e6ec0 (claude/h-tc13-funcword 4dac8b5fc6: the
       func-word lost write, w4). The text: ConversionStrategies-Reference/pointers.md "The pointer WORD through a
       `*unsafe.Pointer`" and Limitations.md's two func-word bullets. -->
- **A write through `(*unsafe.Pointer)(unsafe.Pointer(&p))` reaches `p`.** Where `p` is a `*T`,
  `*(*unsafe.Pointer)(unsafe.Pointer(&p)) = w`, and `atomic.StorePointer`, `SwapPointer` and `CompareAndSwapPointer` on
  that address, now write `p` itself with any `unsafe.Pointer` value; most of these wrote a copy, and `p` kept its
  value with no error. The assignment also writes a `uintptr`, and a map or a channel from `nil` or another
  variable's word. A write into any other type through it stops the conversion with `GO2CS2027`, naming it
  ([Known issues](../KnownIssues.md#unsafe-pointer-slot-write)).
  <!-- 2026-12-22 (C1): claude/c1-unsafe-cast-store, composed with claude/g-unsafe-slot-write and its follow-ups. The
       text: ConversionStrategies-Reference/pointers.md "The pointer-word STORE". Rows UnsafePointerCastStore and
       UnsafePointerSlotWrite. -->
- **`GOMAXPROCS`
  follows Go's rule.** `runtime.NumCPU` is the number of CPUs the operating system lets the process run on, and the
  starting `GOMAXPROCS` is the `GOMAXPROCS` environment variable or Go's default for that count, on every converted
  platform; neither reads .NET's `DOTNET_PROCESSOR_COUNT`. `runtime.SetDefaultGOMAXPROCS` now works. On linux, the
  default is lowered to the cgroup's CPU limit, as in Go. While the setting is not custom, it follows a change of the
  process's CPU affinity or CPU limit at run time, as Go 1.25 and later do. A converted test suite's `-parallel`
  defaults to `GOMAXPROCS`.
  <!-- P2 GOMAXPROCS seat, re-gated at d017656199 (inbox/COORD/20261119T090538Z-P2.md and the READYs after it), and
       W-gmp-e, the automatic update, at 55efd75b6e (20261119T140946Z-P2.md, 20261119T152831Z-P2.md). The record:
       docs/ConversionStrategies-Reference/manual-conversions.md, the GOMAXPROCS and SetDefaultGOMAXPROCS rows
       (535af1736e, 68e89965ad, ca516221a1). Measured on linux/amd64; the affinity arm runs in GolibTests. Known cost,
       recorded and not emulated: the update tick runs while the program is idle, where Go parks it. -->
  <!-- 2026-11-23 (P1): landed by train 1, merges ebbb1c850f (claude/p2-set-default-gomaxprocs d017656199) and
       0f96e28773 (claude/p2-gomaxprocs-update 55efd75b6e). -->
- **`sync.RWMutex` is Go's own code.** On every converted
  platform, `sync.RWMutex` is now the converted `rwmutex.go`, Go's five fields over the semaphore golib already
  provides, where it was a hand-written class around a managed monitor. A copy of a `RWMutex` is a separate lock, as
  in Go, and `reflect` sees its fields. golib's semaphore now drops the state of a word nothing is waiting on, so a
  lock that once blocked no longer keeps its owner alive, and a waiter that asks to queue first (Go's `lifo`) is
  queued first.
  <!-- P2 RWMutex, re-READY 2026-11-19 19:07Z at 7df4159494 (inbox/COORD/20261119T190738Z-P2.md; P3's read
       20261119T195639Z-P3.md). The record: docs/ConversionStrategies-Reference/manual-conversions.md, "sync.RWMutex
       is Go's own code, and an empty semaphore bucket is retired" (dd2a8479cb); lifo 7df4159494. Rows re-read on
       linux: sync, internal/sync and runtime. golib's API only gained an overload (ApiCompat 0). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge bfdb234ea5 (claude/p2-rwmutex-go-layout 7df4159494). -->
- **`sync.Pool` and `atomic.CompareAndSwapPointer` behave as Go's.** A
  `sync.Pool` ages its caches at every garbage collection, as Go's runtime does.
  `atomic.CompareAndSwapPointer` compares the pointers' addresses: an old value that names the stored address through
  another `unsafe.Pointer` swaps, where it reported `true` and swapped nothing, and a nil address panics as in Go.
  <!-- 2026-11-23 (P1): train 2, merges cfab663076 (claude/p5-pool-cleanup-per-gc 4e855b3716: efa75d1c8c "age
       sync.Pool at every collection, as Go's clearpools does") and bf262dff62 (claude/c1-atomic-casp-address
       aad61a927c: 8c80148c92 and 23528457b0; GolibTests AtomicCompareAndSwapPointerAddressTests). -->
- **A blank import's comment says what happens to the package's
  `init`.** On every converted platform, Go's `import _ "image/png"` converts to the comment
  `// import _ "image/png" (init forced in ImportInitializers)`. The other two endings are `nothing to initialize`
  and, for a test file's blank import of the package under test, `compiled into this assembly; no hook`.
  <!-- P4 blank-import note, READY 2026-11-19 08:13Z at 7de4e2e267 (inbox/COORD/20261119T081355Z-P4.md); landing order
       after Tour item 4 and P1's main-holders (COORD). The text: docs/ConversionStrategies.md, the blank-import
       paragraph, and ConversionStrategies-Reference/package-conversion.md. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge c869fc13a7 (claude/p4-blank-import-note 7de4e2e267); the three
       endings read again at 97cca467a2 in visitImportSpec.go. -->
- **A defined func type is a delegate of its own.**
  On every converted platform, a Go func type declared with `type`, such as `context.CancelFunc` or
  `bufio.SplitFunc`, is now a C# delegate named for it, whether or not it has methods; one without methods was
  written as its underlying `Action` or `Func<…>` delegate wherever it was used. So `%T`, reflect's `Name()` and a
  type switch now tell `type F func(string) error` from `func(string) error`, as Go does. Thirty exported types of the
  standard library change this way, among them `context.CancelFunc` and `CancelCauseFunc`, `bufio.SplitFunc`,
  `io/fs.WalkDirFunc`, `path/filepath.WalkFunc`, `go/types.Qualifier` and `archive/zip`'s `Compressor` and
  `Decompressor`. Compiled C# code that passed or received `Action` or `Func<…>` there must be rebuilt; C# source
  that assigns a lambda to one of these types compiles unchanged, and source that assigns an `Action` or `Func<…>`
  value wraps it, as in `new CancelFunc(action)`. See
  [Every defined func type declares its own delegate](../ConversionStrategies-Reference/struct-types.md#every-defined-func-type-declares-its-own-delegate).
  <!-- C2's D seat, COORD rulings 2026-11-23 02:36Z (cure 1) and 05:38Z (the break floor moves at the .5 release,
       F = R; this line and the binary-compatibility suppressions are owed by the seat). The thirty types are the
       exported collapse markers of the corpus at 1079ca371f, the same on windows, linux and darwin. -->
- **Converting a module: two packages that spell one
  anonymous struct now agree on its layout by themselves.** When code such as ccgo's output declares the same
  anonymous struct in two packages (modernc.org/sqlite's `TLARGE_INTEGER` and modernc.org/libc's `largeInteger`),
  a `go2cs -recurse` run now seeds the declaring import so that both packages hold the struct's arrays the same way,
  and a value of it crosses between them by value. Before, this took `-inline-arrays=<import path>#<TypeName>` by
  hand, which still works; converting modernc.org/sqlite for Windows no longer needs it. This was measured on
  windows/amd64, linux/amd64, linux/arm64 and darwin/amd64. See [`-inline-arrays`](../CommandLine.md).
  <!-- C2 seat (3)+(A), the -recurse importer seed (W18 ruling C item 3, scope b), merged with master at 18960ca538
       (inbox/COORD/20261120T065353Z-C2.md); the dotnet legs were run by P2 (20261120T065907Z-P2.md onward). The rule:
       docs/ConversionStrategies-Reference/slices-and-arrays.md, "A struct read from native memory holds its arrays
       inline, and seeds make two packages agree" (f8ad290f77, ae7eaf1ee4). Check C2's final READY post before release:
       READY waited for the CNR leg when this draft was started. -->
  <!-- 2026-11-23 (P1): landed by train 2, merge 00b0dc37dd (claude/c2-recurse-importer-seed 752d4d63db). The sqlite
       sentence: KnownIssues.md "Converting modernc sqlite for Windows needs a seed for libc's `largeInteger`" (master
       seeds it; 1.26.11.1 needs the flag). -->
<!-- 2026-11-23 (P1): no bullet for train 2's merge ac764e5c5d (claude/i9-xxh3-neon-forward 18191cd31c, which forwards
     zeebo/xxh3's arm64 NEON stubs to accumScalar and accumBlockScalar and widens GO2CS2011): its commit message says
     the rows are inert today, because plain xxh3 v1.1.0 stops earlier at its unsafe header views and the fork the
     1.26.11.1 notes describe has no NEON stubs, so no user sees a change yet. -->
- **Converting a module: github.com/zeebo/xxh3 converts as is.** Plain xxh3 v1.1.0 now converts with
  `go2cs -recurse`, with no `replace`, and computes the same hashes as Go on windows/amd64, linux/amd64,
  linux/arm64 and macOS on Intel and Apple silicon. Its `unsafe` views of a string's or a slice's bytes convert, and
  on arm64 its NEON assembly is forwarded to the package's own Go functions. The `replace` that the 1.26.11.1 notes
  describe still works but is no longer needed. See [Limitations](../Limitations.md#unsafe-header-views).
  <!-- 2026-11-30 (i9). The header views: train 10's C45 (3063d7e7cc). The arm64 forward: the sibling rows of train 2
       (ac764e5c5d), which compile only with claude/i9-asm-forward-ref (4af8a7203b, ref at the forward, COORD
       20261130T100159Z). Readings: TestXxh3LongInputsHashAsGoDoes on the union a17e2053fc (not for merge), os-matrix
       cgo-e2e: PASS on linux-arm64 and linux-x64 (46394410319), win-x64 (46394420521), osx-arm64 and osx-x64
       (46396121903). The 1.26.11.1 notes' replace: NEWS.md, "github.com/zeebo/xxh3 converts through a copy go2cs
       carries". The fork stays in the repository for .5 for ritchiecarroll/typescript-go-cs (COORD 084023Z). -->
- **Faster reslicing, smaller Native AOT builds, faster start-up.**
  Reslicing inlines again: a string-building benchmark that ran markedly slower on 1.26.11.1 than on 1.26.10.2
  under the JIT and ReadyToRun is back at the 1.26.10.2 speed (measured on win-x64). golib's pointer boxes keep their
  per-type tables in one shared holder, so a Native AOT publish of the converted TypeScript parser demo on win-x64 has
  fewer symbol names and a smaller image, and the AOT compiler needs less memory. A program with many types builds
  its method sets at start-up faster, measured on linux-x64.
  <!-- 2026-12-04 (G), the .5 release docs seat: the draft's figures ("about twice as slow", "about 29% fewer symbol
       names and a 13% smaller image", "about 25% lower", "about 0.3 s less") moved into this comment, by the
       dispatch's rule of no exact figures in durable docs; the measurements are the comment below. -->
  <!-- 2026-11-23 (P1). Reslicing: train 1, merge b72a8a405c (claude/r-window-inline ad1c7acf24; golib slice.cs Window
       and WindowRare), docs/phase4/DATA-pgo-window-inline.md sections 4 and 5: PerfString JIT median 588/582 ms at the
       cut against the .2 record's 606/610 and master's bimodal 1156/677; ReadyToRun 1114/1104 against .2's 1171/1199
       and master's 2294/2346 (Windows 11 x64, .NET 10.0.11). Lever E: train 1, merge 61b23a9888 (claude/i9-lever-e
       43982146a0); the draft's earlier source comment, kept: "i9 lever E, READY 2026-11-18 04:54Z at 43982146a0
       (inbox/COORD/20261118T045402Z-i9.md). The readings: the BOARD row "lever E seat" in 43982146a0 (parsedemo at
       f36b6b0d48, win-x64: names -29.18%, image -12.64%, ILC peak -24.56%). JIT timing within noise; process
       allocation about 53 KB lower per run." Start-up: train 1, merge 2506d6d48f (claude/p5-b3-a1-keys ec60592f47,
       golib 0a59f08ab1), docs/phase4/DATA-startup-method-sets-a1.md: BigAst wall -297 ms paired median, 30/30 faster
       (cloud linux/amd64, 4 vCPU, JIT). -->
- **A converted program runs on a newer .NET when .NET 10 is missing.** A
  converted executable, Windows GUI program or test host that references the `go.*` packages rolls forward to the
  newest installed .NET when no .NET 10 runtime is present, and a go2cs clone builds with a newer .NET SDK. The
  packages are validated on .NET 10; set `RollForward` to `Disable` or `LatestMinor` in your project to require it.
  A `RollForward` the project sets, or a `runtimeconfig.template.json`, takes precedence.
  <!-- 2026-11-23 (P1): train 1, merge 69feb33d6b (claude/i9-rollforward-major 9b672cc964: Exe, WinExe and the test
       host; a project's own value and a runtimeconfig template win), and merge d0659896d7 (claude/i9-sdk11-latestmajor
       6e65454fec: global.json rollForward latestMajor, floor 10.0.400). The text: docs/README.md Requirements. -->
- **A conversion keeps its Go build cache apart from yours.** The `go build` runs that read
  the Go compiler's escape decisions for each converted package now use their own cache, `go2cs/probe-cache` under the
  user cache directory, or the directory named by `-probe-cache` or `GO2CS_PROBE_CACHE`, not your `GOCACHE`. The cache
  is reused across conversions and is safe to delete ([Known issues](../KnownIssues.md#a-conversion-keeps-a-go-build-cache-of-its-own)).
  <!-- 2026-11-23 (P1): train 1, merge dcfc9c99a1 (claude/p4-probe-cache 7f14c1bb4d; board hh, COORD 2026-11-20
       09:41Z). The text: CommandLine.md's `-probe-cache` row and the KnownIssues.md entry. -->
- **The stack-append buffer is emitted only where it
  is needed: `-stdlib` and `-tests`.** Go 1.25 and later give the first `append` to a slice that does not escape a
  32-byte buffer, which only `cap()` can observe. go2cs 1.26.11.1 reproduced it in every conversion, at the cost of a
  `go build -gcflags=-m` per package and target. The new option `-stack-append=on|off|auto` controls it; the default,
  `auto`, keeps it on for `-stdlib` and `-tests`, whose converted tests compare against Go's own, and turns it off for
  a plain or `-recurse` conversion, which then runs none of those builds and creates no probe cache. With it off,
  `cap()` after such an `append` can read lower than Go's; pass `-stack-append=on` to reproduce Go's
  ([Known issues](../KnownIssues.md#by-default-cap-after-appending-to-a-slice-that-does-not-escape-can-differ-from-go)).
  <!-- 2026-11-24 (P5, train 12): P3's review of 57f318f4b0, finding 3 (COORD 19:52Z). The owner's ruling: COORD
       2026-11-24 17:50Z, option 2 of P5's scout. The text: CommandLine.md's -stack-append entry and the KnownIssues
       entry. -->
- **An experimental M:N scheduler, off by default.** go2cs can run goroutines
  on a small pool of threads, as Go does, instead of one operating-system thread each. The technique is **async
  twins**: a second copy of each function that waits by giving its thread back to the scheduler. It is opt-in: a
  program gets it only when its projects are built with twins, through the `GoTwinsFor` property that go.lib's build
  files read, so it works for a program converted anywhere, and it runs with `GO2CS_MN=1`. The `go.*` packages are built with their twins; a program that does not opt in never
  calls them and runs each goroutine on its own thread, as before, but a Native AOT publish of it compiles them all
  the same ([Known issues](../KnownIssues.md)). The diagnostics `GO2CS0014`, `GO2CS0015`, `GO2CS0017`,
  `GO2CS0018`, `GO2CS0019`, `GO2CS0020` and `GO2CS0021` come only from a build with twins
  ([Async twins](../AsyncTwins.md), [Known issues](../KnownIssues.md#goroutines-on-a-shared-pool-of-threads-mn-are-experimental-and-off-unless-you-build-and-run-for-them)).
  <!-- 2026-11-24 (P4, row 18): "async twins" named and docs/AsyncTwins.md linked (COORD 2026-11-21 15:49Z, step 0).
       GO2CS0019 added: it landed with row 7's N1 (train 9, 66125bc06d; 2026-12-04 (G): the draft named the train's
       union fix b2c9435159) and is reported only in a build with twins
       (DiagnosticCodes.md row 0019 at cb6def82a2). -->
  <!-- 2026-12-04 (G): "which works only inside a go2cs repository clone" corrected: train 15, merge 22884b0d6e
       (claude/r-twin-optin 01c276263e), ships the opt-in in go.lib's buildTransitive go.lib.twins.targets; KnownIssues.md
       says so ("These properties are read by go.lib's build files, so they work for any converted program"). -->
  <!-- 2026-11-29 (G, row 17): the sentence on the packages, rewritten for the twinned form the owner ruled on
       2026-11-27 (GoStdlibTwins defaults to true, src/core/Directory.Build.props; repoguard TestStdlibTwinsDefaultOn).
       The size it costs is P4's KnownIssues entry native-aot-async-twins-size (HOLD-R17), seated in the same train:
       link that anchor once both are on master. -->
  <!-- 2026-11-23 (P1): the M:N rows, by first-parent merge: train 3 1c9c6a224e (claude/g-mn-proto-b1 1cfee4a63e, the
       scheduler, the twin generator, GO2CS0014/0015/0017/0018) and da3273f975 (claude/h-mn-origin-table 1fc98cd07c);
       train 4 467912f059 (g-mn-row6-parkstep), 817c346d85 (g-mn-gosched-park); train 5 13c748a241
       (g-mn-row7-lock-sleep), 2b46f750ce (c1-mn-polish: the "experimental" prefix and the KnownIssues section),
       f9ba32f48b (g-mn-fv-fields, GO2CS0020), f82c70ab45 (g-mn-convoy); train 6 46702b196c (g-mn-twins-p1, GO2CS0021)
       and f0f44ca4eb (g-mn-twins-p45, GoStdlibTwins default off); train 7 e280cae69d (g-mn-refblock, the Go-order
       note). The text: KnownIssues.md "Goroutines on a shared pool of threads (M:N) are experimental". GO2CS0016 is
       not listed here: it is the GoFrame rule, reported in every build (Upgrading, above). -->
- **Fixes.**
  - A type parameter whose type set is all pointers and approximate, such as `[T ~*int]`, compares with `nil`
    (`p == nil`, `p != nil`) and compiles; it read `p == default`, which C# refuses on a type parameter.
    <!-- 2026-12-15 (P1): claude/p1-typeparam-pointer-nil off 2fee9c02ae; behavioral TypeParamPointerCoreNil, CS8761 x6
         at its base. The exact pointer union already took GoReflect.IsNilGoValue. -->
  - A deferred call that writes through a slice, an element pointer or an
    `unsafe` view of a named array result, taken before `return v`, now changes the value the function returns, as in
    Go. A function literal's named array result that escapes in a function with a `defer` has its storage, where every
    index through it panicked.
    <!-- 2026-11-23 (P1): train 3, merges 4029f81426 (claude/p5-doorc-assign-limit d7df22c615: the escaping result's
         storage 901eb8fbf2, the for-clause tuple copy bb687e3e32; the return shape recorded as a known issue) and
         1dfb01cfdc (claude/p5-return-defer-inplace e12b25a4a6: the return assigns in place; the known issue removed).
         docs/phase4/DESIGN-array-pointer-doors.md 21 and 22: the return shape predates door C. -->
  - A type parameter whose type set is all pointers with one core type, such as `[T ~*node]` or `[T *node | NodePtr]`,
    converts to and from `*node`, to a named pointer type, and between two such parameters, and `*p` dereferences
    it; each was a compile error. An erased `[T *node]` converted to `*node` compiles too.
    <!-- 2026-12-16 (P1): claude/p1-core-pointer-conv off 2fee9c02ae; golib ICorePointer, go2cs-gen's named pointer
         template, behavioral TypeParamPointerCoreConv (CS0030 x10, CS1061 x5 at its base). -->
  - A pointer parameter that a function literal assigns is read through its new target after
    the assignment, where the function went on reading the old one, and it may hold nil and pass it on as in Go.
    `for _, n = range n.kids` into a pointer parameter converts and repoints it.
    <!-- 2026-11-23 (P1): train 2, merge d4f9ca9311 (claude/p1-f5-closure-rebind e9be5c1897: 65036cc094 "a silent wrong
         read, and an endless loop", e8c6ef082d (CS0029 before), 6cf0ee95c5 (DerefOrNull)); behavioral
         PointerParamClosureRepoint. -->
  - A method promoted through an unexported embedded struct of another package, at
    any depth, is called on the outer value, so it compiles (goldmark's `ast.Link`) and its writes are kept; a promoted
    call across another package's embedded struct takes one step.
    <!-- 2026-11-23 (P1): train 1, merge 224bbe2bf2 (claude/c1-promoted-unexported-embed e2a2e3a066: 1e98a50fb4,
         1855b4590a, 7dc112e959; board pp); train 2, merge fb8b8ec897 (claude/c2-1b-one-hop 402041735d, TS perf item
         1b). -->
  - A generic type whose pointer-method type parameter gets its pointer from importers converts:
    zap's `zap.ObjectValues` compiles. A `*T` stored as the parameter, and the parameter passed as
    the interface its constraint names, nil included, do as Go does, under Native AOT too.
    <!-- 2026-12-05 (G): claude/g-zap-ptcore-dynamic, COORD ruling (zap layer B, types only). Unit
         TestUnerasedPointerCoreValuesConvert; behavioral PointerCoreTypeDynamic, also published Native AOT. The text:
         ConversionStrategies-Reference/generic-constraints.md, "A generic type's pointer-core parameter that no
         witness carries is cast through `object`". -->
  - A generic function written for its importers, whose pointer-method type parameter converts to
    a non-empty interface (`inspector.All` in golang.org/x/tools), converts instead of being refused,
    and the interface holds the caller's pointer, nil included, under Native AOT too.
    <!-- 2026-12-06 (G): claude/g-unwitnessed-ptr-iface-conv, COORD's follow-up (2) to train 29's GO2CS2013
         unwitnessed refusal. Unit TestUnwitnessedPointerMethodConvertsToInterface; behavioral
         UnwitnessedPointerMethodNearMiss, also published Native AOT. The text:
         ConversionStrategies-Reference/generic-constraints.md, the pointer-method idiom section. -->
  - A field read through a pointer to a defined type over a struct, where the pointer comes from
    `unsafe.Pointer`, compiles and reads and writes the struct beneath: `(*d)(unsafe.Pointer(&s)).x` for `type d s`,
    through a chain of defined types, a generic one, or one over another package's struct.
    <!-- 2026-12-06 (G): claude/g-defined-ptr-field-access, COORD ruling (the protobuf scope's converter wall:
         impl's MessageStateOf reads ms.atomicMessageInfo through type messageState MessageState). Red at
         961eca583c, 14 sites, CS1061/CS1929; behavioral DefinedTypePointerFields. The text:
         ConversionStrategies-Reference/pointers.md, "A DEFINED type over a struct takes the properties of the
         struct beneath". -->
  - A func type declared inside a function compiles whatever it mentions: another local type or an unexported one, in an
    exported function, or itself, `type step func(int) step`. So do a func type whose unnamed parameter is a struct
    literal, and a conversion called on the spot, `(func(int) int)(f)(3)`. A conversion to an interface literal,
    `interface{ Sum() int }(x)`, compiles beside a type defined over the same literal.
    <!-- 2026-12-22 (C1): claude/c1-func-type-folds. CS0058, CS0059 and CS0246 before; Go source in the C#; CS0246 and
         CS0149; the literal reached the C# as Go source. Rows LocalFuncTypeDeclarations, FuncTypeNilConversion and
         ConversionOnlyInterfaceLiteral, output-compared with Go. The text:
         ConversionStrategies-Reference/struct-types.md and nil-and-zero-values.md. -->
  - An interface read as Go's two words through `unsafe`, `(*eface)(unsafe.Pointer(&i))`, gives the type word
    reflect hands out and the data word, and a header written back whole rebuilds the interface, as protobuf and
    reflect2 do. A pointer cast to a defined type over its first field, `(*messageState)(unsafe.Pointer(m))`, views
    that field, and casts back to the same pointer, whether `m` is a typed pointer or an `unsafe.Pointer` value
    (impl's MessageStateOf). [Known issues](../KnownIssues.md#an-interfaces-type-and-data-words-through-unsafe-have-four-limits)
    lists four limits.
    <!-- 2026-12-06 (G): claude/g-iface-header-box, COORD ruling (protobuf option 1, golib intrinsics, plus one
         converter arm for the whole store). Red at 00b3f3e93b: "cannot read native memory as main.eface", exit 2;
         behavioral InterfaceHeaderWords; GolibTests InterfaceHeaderBoxTests, FirstFieldDefinitionViewTests. The
         text: ConversionStrategies-Reference/pointers.md, the two sections after "Reinterpreting a pointer to a
         defined type with identical underlying". -->
    <!-- 2026-12-07 (G): claude/g-unsafe-to-first-field-view, COORD W10 ruling (protobuf's next runtime wall:
         ProtoReflect -> LoadMessageInfo -> atomic.LoadPointer(nil)). Red at f452b7c77e, exit 2 with a nil
         dereference; behavioral UnsafePointerToFirstFieldDefinition; GolibTests FirstFieldDefinitionViewTests. -->
  - `unsafe.Pointer(r)` of a pointer receiver keeps the receiver alive and names it for as long as the pointer lives,
    as Go's does, when it is stored in a struct, returned or handed to a call: protobuf's
    `pointer{p: unsafe.Pointer(ms)}` reads every field of the message through it after the method returns.
    <!-- 2026-12-07 (G): claude/g-unsafe-receiver-pinned-box, COORD W11 ruling (protobuf's wall past W10: reflect get
         read "" and Marshal panicked makeslice). Red at ea6a6e0a37, exit 2, "reflect: array index out of range";
         behavioral UnsafePointerReceiverOutlives; unit TestReceiverPointerEmitsItsBoxAtEveryUse; GolibTests
         ReflectOffsetResolutionTests. The text: ConversionStrategies-Reference/pointers.md, "A pointer receiver
         inside its own method"; DESIGN-interior-pointer-root.md 10.12's dated line. -->
  - A value of another package's anonymous interface that embeds named interfaces takes that
    package's type, and passes where each embedded interface is expected.
    <!-- 2026-11-23 (P1): train 1, merge 532d067c08 (claude/p4-anon-iface-embed 03db19b86a, 84442b47ed; board ii). The
         text: ConversionStrategies-Reference/interfaces.md, "Another package's anonymous interface that embeds named
         interfaces takes that package's lift". -->
  - A Go package named `extension`, a C# 14 contextual keyword, converts and is imported under
    its own name.
    <!-- 2026-11-23 (P1): train 1, merge c57acd45e0 (claude/p4-alias-keyword c97ceeaf61, 1ac5ba4b23; CS9306; board qq).
         The text: ConversionStrategies-Reference/shadowing.md. -->
  - Two methods or functions of another package that share a name and a parameter list, called with the same
    string literals in one file, each reach their own callee: logr's `Logger.Info` beside slog's, and
    `fmt.Println` beside `log.Println`. The file did not build (CS9144), which kept logr's examples from compiling.
    <!-- 2026-12-05 (G): COORD's Monday item 1, the target atlas's interceptor-signature-mismatch root (go-logr/logr
         examples/slog/main.go). go2cs-gen's LiteralInterceptorGenerator grouped call sites by the method's bare name,
         so the second callee's site was attached to the first callee's interceptor; it now keys on the method's
         documentation-comment id. GenTests SameNamedMethodsOfTwoReceiversGetTwoInterceptors (red at the base: one
         body for two receivers) and behavioral LiteralInterceptorSameNamedMethods (red at the base: CS9144). -->
  - A type defined over another package's named map is a map, as in Go: `type headers otherpkg.Header` is
    ranged, indexed, assigned, deleted from and passed to `len`, with comma-ok reads and `make`. None of those forms
    compiled.
    <!-- 2026-12-06 (G): COORD's order after the x/text (c1) seat, its named-map twin. go2cs-gen's TypeGenerator
         gave a defined type over a named map no map surface; it now follows a chain to its map[K]V in source, and
         reads K and V from the IMap<K, V> a base reached as metadata had declared by its own pass. A generic foreign
         base keeps the plain wrapper. In the emitted corpus: testing/fstest's and net/http's own tests (shuffledFS,
         headerOnlyResponseWriter) and DefinedOverNamedComposite. GenTests ADefinedTypeOverAForeignNamedMapIsAMap
         (red at the base) and behavioral DefinedOverForeignNamedMap. -->
  - A struct whose unexported methods come from an
    embedded interface asserts to another interface that asks for them, as in Go: `nv{worker}` to `namer{ name() }`,
    to an interface literal, through a type switch, and as `*nv` to either. The assertion read false.
    <!-- 2026-11-29 (P2): COORD 045859Z, from P6's finding (inbox/COORD/20261129T044407Z-P6.md). golib
         UnexportedMethodPackageMatches read a twin's package from the twins class, which has none; behavioral
         EmbeddedIfaceSecondAssert. The text: ConversionStrategies-Reference/interfaces.md, "A twin's Go package is
         the package of the interface it forwards to". -->
  - A method a struct gets from an interface
    embedded in one of its embedded structs is in the struct's method set, as in Go: `outer{wrap}`, where `wrap`
    embeds `ifacelib.Hidden`, asserts to ifacelib's `tagger` and to `interface{ Other() string }`, and a direct
    `outer{...}.Other()` compiles. The assertions read false and the call did not build. When the struct itself or
    a shallower embed supplies some of that interface's methods, the others are still promoted (context's
    `afterFuncCtx` gets `Deadline` from its `Context`).
    <!-- 2026-11-29 (P2): COORD 094601Z, from P3's review of the embed-iface seat (BOARD row 2026-11-29, P2). The
         converter records the Promoted GoImplement pair for an interface below a struct embed, or a forwarder
         per method when only some are promoted through it (GoPromotedFromAttribute for a foreign unexported
         one); behavioral EmbeddedIfaceSecondAssert depth-two arms. The text:
         ConversionStrategies-Reference/interfaces.md, "An interface embedded below a struct embed promotes its
         methods, as a Promoted pair or one forwarder each". -->
  - A struct that embeds a defined func type converts, and the func type's methods are
    its own, as in Go: go-redis's `Client` embeds `cmdable`, and `client.Ping()` through a `*Client` compiles. The embed
    is a nil func in the zero value, where its constructor did not build, and a func type of another package promotes
    its methods into the run-time method set that type assertions read.
    <!-- 2026-12-05 (G): claude/g-embedded-func-promote, COORD dispatch (C2's root list, item 2: go-redis v8,
         mongo-driver, gomega, ginkgo/v2). GenTests EmbeddedFuncTypePromotionTests; behavioral
         EmbeddedFuncTypePromotion. The text: ConversionStrategies-Reference/struct-embedding.md, "An embedded FUNC
         type is a nil delegate whose methods promote". -->
  - A type defined over another package's named slice is a slice, as in Go: x/text's
    `type entrySort colltab.ContractTrieSet` takes `len`, indexing, slicing, `range`, `make` and `append`, so its
    `sort.Interface` methods compile. They did not (CS0315, CS0021), which kept x/text's collate/build from building.
    <!-- 2026-12-05 (G): COORD's Monday item 2, the target atlas's (c1) root, as R read it (inbox/COORD/
         20261205T105158Z-R.md). go2cs-gen's TypeGenerator walked a defined-over-defined slice chain in source only, so
         a base reached as metadata kept the plain named-base wrapper; it now reads the element from the
         ISliceWrap<Self, E> the base's own pass declared. A generic foreign base keeps the plain wrapper. GenTests
         ADefinedTypeOverAForeignNamedSliceIsASlice (red at the base: 14 errors) and behavioral
         DefinedOverForeignNamedSlice. -->

## Converting and testing modules

- **Modules whose tests use testify convert and match Go.** github.com/stretchr/objx (v0.5.2
  and v0.5.3), whose tests use testify, go.yaml.in/yaml/v3 v3.0.5 and github.com/pmezard/go-difflib v1.0.0 are
  validated: each converted test suite matches Go's results (on linux/amd64), and objx's runs convert the testify
  packages its tests import, with testify's own dependencies. See [Validated modules](../ValidatedModules.md).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (claude/c2-stack-union 2de868d53e, carrying C2's stack 9a6c4e1019):
       the banks 519ffacf51 (go-difflib, 14 matched, vet disclosed), 00fe5194b8 (objx v0.5.2, 255 matched),
       67d79b0b1f (objx v0.5.3), 9a6c4e1019 (yaml v3 v3.0.5, 704 matched). The text: ValidatedModules.md. -->
- **A converted test assembly is compiled without optimization**, so a line that test code
  reads (`t.Logf`, testify's failure locations) matches Go, while the package under test stays optimized. Set
  `-p:GoTestOptimize=true` to build it optimized, for a benchmark run. Optimized code elsewhere can still report an
  earlier line ([Known issues](../KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function)).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4, carrying claude/c2-m2-test-switch d881e25220 (golib de46ae4938 "a
       converted test assembly is compiled without optimization"; docs de97f0e231 and dc6af56c5c). -->
- **`-tests` on a module.** A module-cache release is converted and tested from a
  copy, so a run leaves the module cache unchanged, and a release that ships no `go.mod` converts. `-tests -recurse`
  finds what a test file imports under the run's build tags. `-test-oracle-vet-off` runs Go's side without vet, for a
  package whose own `go test` fails at vet before any test runs, and states each vet finding; it is refused for a
  package vet passes. `-module-version` names the version of a module copy, and the run, its record and its proof
  page say the version is claimed. See [Command line](../CommandLine.md).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (C2's stack: 85efd7b257 "every module-cache release converts and
       tests from a copy", 601dc1d111 (cache byte-unchanged), 7a624b68af (go.mod-less release), a39148c5ae (the test
       closure with the run's tags), 3f94b4818a and f3fa1f7362 (-test-oracle-vet-off)); train 1, merge 1397c07b06
       (claude/c1-mint-module-evidence 292da5d1e8, -module-version). The text: CommandLine.md's rows. -->
- **A converted test project references what its extension-method
  calls need.** A test that calls a method which C# resolves among same-named extension methods needs every
  assembly those candidates' signatures name; a `-tests` project now references them, where a module's converted
  tests could fail to compile for a missing reference. modernc.org/sqlite's tests are the case: they now reach
  `math/big` and `database/sql/driver`. Standard-library test projects gain at most a reference or two (measured on
  windows/amd64, linux/amd64 and darwin/amd64).
  <!-- C1 CLASS A, re-READY 2026-11-20 07:37Z (inbox/COORD/20261120T073727Z-C1.md), claude/c1-test-refs-ext
       a750c69c8c; the census and the ruling: 20261117T145045Z-C1.md onward. The footprint: windows adds
       internal/reflectlite+iter and internal/syscall/windows/registry+io/fs, linux and darwin internal/reflectlite+iter
       (docs/phase4/data/test-refs-ext/footprint-1120/). The sqlite reading is linux/amd64 from the module probe;
       the full sqlite conversion with this seat is P5's rerun, not measured by C1. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 19fd193789 (claude/c1-test-refs-ext a750c69c8c). -->
- **A module's converted tests build in two more cases.** The tests of a `package main` now reach the
  program's unexported types: the test project took the program's full import path as its name, while the program
  is named after the path's last element, as `go build` names it, and grants access only to that name's test
  project. And a test of another package that reads an array that package holds inline
  (golang.org/x/sys/windows's `GUID.Data4`) now compiles: the test copies, compares and slices the array as the
  package holds it, and its project references the assembly that holds such arrays. An array literal compared with
  such an array, with `==`, with `!=` or as a case of a `switch` on it, compiles too; a comparison with
  any other array value still does not
  ([Known issues](../KnownIssues.md#a-non-literal-array-stored-into-another-packages-inline-array-does-not-compile)).
  No standard-library test project changes.
  <!-- 2026-12-15 (P1): claude/p1-xsys-test-classes off 2fee9c02ae. The atlas test arm's x/sys v0.47.0 classes:
       unix/internal/mkmerge CS0122 x1 (package_test_info.cs, main_package.codeSet) and windows CS0012 x5 (array8<>
       in go.arrays) + CS1061 x2 (GUID.ΔClone; behind them CS1503 x4 + CS0019 x1, the external variant reading no
       foreign inline record, and then CS0019 x1, `guid.Data4 == [8]byte{}`, a literal compared with an inline
       array). Guards: TestProgramTestAssemblyFollowsTheExecutableName (assemblyIdentity_test.go),
       TestTestProjectReferencesTheInlineArrayFamily, TestExternalTestCopiesAForeignInlineStructWhole and
       TestForeignInlineArrayComparesWithALiteral (moduleTestsDriver_test.go), each red at its base; the last one and the
       InlineArrayFields row also hold a switch on an inline array with literal cases (P3 SF1). -->
- **Test comparison: the Go side builds a module that reaches
  `math/big` through a linkname.** The `go test` run that a converted test suite is compared against now drops the
  `math_big_pure_go` tag everywhere except on `math/big`'s own row, so a module that pulls `math/big` by linkname
  links. A module's proof page now records the build tags of that Go run. Measured on windows/amd64, linux/amd64 and
  darwin/amd64: `math/big` is the only standard-library row whose files change.
  <!-- C1 CLASS D, merged with master at 2a7225ce67 (inbox/COORD/20261120T072952Z-C1.md, 20261120T073802Z-C1.md);
       the fix 366fca939d, the tags on proof pages 8d9104967f, the go list reading ae9a2a8e55
       (docs/phase4/data/oracle-tags-1120/). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 30a590a94f (claude/c1-oracle-tags 3443259102). -->
- **A module that imports golang.org/x/crypto or golang.org/x/net converts the same way every
  run.** The standard library carries its own copies of a few of those packages (`cryptobyte`,
  `chacha20poly1305`, `idna` among them) under the same import paths. A `-recurse` conversion could take the
  module's package for the standard library's copy in some runs and not others, and then its build failed with
  CS0234. A module's own package now always wins, so the converted tree is the same from run to run.
  <!-- 2026-12-06 (G): claude/g-vendored-x-race off 961eca583c. Root: captureImportDirs keyed importPackageDirs by the
       import path as written, first writer winning over a Go-map walk; std's crypto/x509, crypto/tls and net/http
       import the vendored copies by the module's spelling. Reconverting 10 times each at the base, a GOPATH-shaped
       reference appeared in 7 (x/crypto/ssh), 8 (labstack/echo v4.15.4) and 9 (quic-go) runs; with the fix 0 of 10
       each, and two echo conversions byte-identical (242 files). Guard: TestModuleTwinOfVendoredPathWinsEveryWalk
       (55-58 of 400 walks lost at the base). Atlas root "vendored-x-binding-in-module" (C2, Task 61). -->

## The go2cs tool

- **A `-recurse=nuget` conversion no longer reads an older local go2cs root.** Such a
  conversion reads standard-library names only from the metadata built into go2cs, and says once when it finds a local
  go2cs standard library that it does not read. With go2cs 1.26.11.1 and earlier, it read `~/go2cs` (or `GO2CSPATH`,
  or `-go2cspath`) ahead of that metadata and could emit names the published packages lack
  ([Known issues](../KnownIssues.md)).
  <!-- The entry: batch 319 (2d6cf69fd6, P4 a0d69468d4), measured on windows-amd64 and linux-x64. The fix is i9's .5
       seat, not cut when this draft was started (COORD 2026-11-20 08:02Z): replace this mark with its branch and tip
       when it is READY, and check the wording against its READY post. -->
  <!-- 2026-11-23 (P1): the mark was "[QUEUED i9, not cut yet]"; the fix landed by train 1, merge 6379495c3b
       (claude/i9-nuget-metadata-precedence 188e9db532; the converter 954b184a3d). Its wording read from KnownIssues.md
       "A `-recurse=nuget` conversion reads an older local go2cs root" (725bfc923c, "Fixed in the next go2cs
       release"). The first draft's text, replaced: "The known issue added after 1.26.11.1, where such a conversion
       read `~/go2cs` (or `GO2CSPATH`, or `-go2cspath`) ahead of the metadata embedded in go2cs and emitted names the
       published packages lack, is fixed, and its entry leaves [Known issues](../KnownIssues.md)." -->
- **Each published go2cs binary names its commit.** `go2cs -version` of a
  release archive reports the commit it was built from, unmodified; some 1.26.11.1 archives (linux-x64, osx-arm64)
  reported `vcs.modified=true`.
  <!-- 2026-11-23 (P1): batch 321, merge 01693f142c (claude/p4-release-vcs-clean 02bc5861f9: "the published 1.26.11.1
       linux-x64 and osx-arm64 archives" read modified=true; win-x64 false); batch 323, merge 47ce71a520
       (claude/p4-release-record-first 20c4b956e2: the tool packed from the clean record commit). -->
- **The "converted by go2cs" badge shows on nuget.org.** The badge a converted module's
  README carries is now served from cdn.jsdelivr.net, a host nuget.org shows images from
  ([Converting a module](../ConvertingAModule.md)).
  <!-- 2026-11-23 (P1): train 1, merge cfec06486f (claude/p2-nugetgo-tools-12611 ffaebde09e; readmeValidationBadge.go
       go2csBadge). -->
- **`go2cs -help` lists the ten options a first conversion
  needs.** `go2cs -help all` lists every option, sorted into common, advanced and experimental, and
  `go2cs -help <option>` explains one, for example `go2cs -help tests`. Help prints to standard output and exits 0. A
  mistyped option names the nearest ones (`there is no option -test-actoin. Did you mean -test-action?`) instead of
  printing every option. [Command line](../CommandLine.md) is written from the same table: its common options link to
  an option reference that explains every option.
  <!-- 2026-11-24 (P4): the owner's CLI-help item, train 12; rulings: -stdlib and -cgo are common, the reference
       covers all options sorted common, advanced, experimental. -->

- **A Native AOT publish in a `-recurse=nuget` program's folder no longer stops on its libraries.** With current
  .NET 10 SDKs, `dotnet publish -r <rid> -p:PublishAot=true` run in the program's folder, where `go2cs -recurse=nuget`
  writes a solution, built each converted library without the runtime identifier and then stopped on it
  (`The ResolvedILCompilerPack ItemGroup is required`), although the program itself was published. The output root's
  build file now keeps `PublishAot` off for a converted library, as it already kept the library from being published
  on its own ([Tuning](../Tuning.md#choosing-a-deployment)).
  <!-- 2026-12-04 (COORD): found by the release-day linux-x64 Native AOT publish of the README walkthrough (hosted
       run 47293573564, SDK 10.0.404, ILCompiler 10.0.15); reproduced on win-x64 with a plain exe + library solution
       and no go2cs. claude/coord-dot5-aot-lib-publish; train 26.
       2026-12-04 (G's read): it reproduces on SDK 10.0.400 with ILCompiler 10.0.11 too, so the visible text names no
       SDK release; and only -recurse=nuget writes the per-project .slnx (generatePerProjectSolutions), so a
       local-reference output's in-folder publish builds the .csproj and never met it. First text, replaced: "A Native
       AOT publish in a `-recurse` program's own folder no longer stops on its libraries. With .NET SDK 10.0.404, ...
       where `go2cs -recurse` writes a solution, ..." -->
- **`go2cs -stdlib` exits 1 when a package fails to convert.** A package that failed for a reason other than
  `-convert-timeout` was named in the log and listed in `failed_packages.txt`, but the run still exited 0. A failed
  package keeps what its output root already held, so a run into a root seeded from `src/core` read as no change for
  it, and a run over every `-platforms` target merged a target that had failed a package into the corpus, placing
  that package from the targets that converted it as though the failing target did not build it. Every other package
  still converts, and the run then exits 1; a run over every `-platforms` target refuses to merge a target that
  failed a package, and `-platform-census` writes its manifest and then exits 1
  ([Command line](../CommandLine.md#option-stdlib)). A converted file that cannot be written, on a full disk or over
  a read-only file, now fails its package in every kind of conversion; the error was only printed, and the package
  counted as converted. So does a project file, `package_init.cs`, `package_info.cs`, `.editorconfig` or earlier
  output file that the conversion cannot read back or write: `.editorconfig` was only a warning, and the others ended
  the whole run, before the list of failed packages.
  <!-- 2026-12-10 (R): the last sentence is STDLIB-WRITE-ERROR-FAILS-PACKAGE, claude/r-stdlib-write-error, COORD
       ruling 20261210T143754Z: conversionDriver.go only logged a failed writeOutputFile. Red at 62b6f66048 with
       TestUnwritableSourceFailsThePackage (a read-only output file holding other text). -->
  <!-- 2026-12-10 (R): the sentence after it is STDLIB-WRITE-ERROR-2, claude/r-stdlib-write-error-2, COORD ruling
       20261210T171139Z: writePackageInfoFile's read and write failures were log.Fatal (packageInfoWriter.go) and
       updateWarningEntries' failure a showWarning, on both the production and the -tests path. Red at 604a3c3066
       with TestUnwritablePackageMetadataFailsThePackage. -->
  <!-- 2026-12-11 (R): STDLIB-WRITE-ERROR-3, claude/r-stdlib-write-error-3, COORD ruling 20261211T093828Z on P3's
       SHOULD-FIX 1: "a converted file that cannot be written" also covers the project file (both conversion paths),
       package_init.cs and an output file the hand-own marker check cannot read, each log.Fatal until then. Red at
       e03ca79b7c with four rows of TestUnwritablePackageMetadataFailsThePackage. The package's first write (its
       directory and go2cs.ico, prepareProjectFiles) followed on P3's SHOULD-FIX 1 on 3ece0feaac; red there with a fifth
       row, "go2cs.ico a directory". -->
  <!-- 2026-12-10 (R): claude/r-stdlib-failed-exit, COORD ruling 20261210T115152Z. Found by P4: a two-seeded A/B read
       differ=0 on a full disk while 294 of 366 packages had emitted. Measured with a plain-error failure forced in a
       scratch seed (sync's hand-own no longer declaring a registered primary): the converter before the fix exited 0
       on the single-target run, on a two-target -platform-census and on a five-target emission, which merged; after
       it, all three exit 1, the census still writes its manifest, and the emission refuses before the merge. The
       merge placing a package that failed on SOME targets as not built there is read from convertedPackages
       (platformEmit.go), not measured: a package that failed on EVERY target merged as unchanged. -->
- **`go2cs -tests -recurse` names every package it could not convert.** A package without tests, or from another
  module, that failed to convert or lost a file to a converter defect was never named: a tested package importing it
  failed to build with an error that pointed elsewhere, and with no tested importer the run exited 0. A lost file was
  also reported against the first tested package, whether or not it was that package's. Now each such package is
  named with its reason, so is each tested package whose tests import one, which gets no test project, and the run
  exits 1 ([Command line](../CommandLine.md#option-recurse)). A lost `.cs.auto` review sibling also fails the run, but
  its package's tests still run, since every file that compiles was written.
  <!-- 2026-12-11 (R): R-RECURSE-TESTCLOSURE-FAILED-EXIT, claude/r-recurse-testclosure, COORD ruling
       20261210T215738Z on P6's measurement 20261210T213056Z (arms A1-A6 at master 85f14bbaf4). Red at e03ca79b7c
       with TestTestsRecurseNamesAPackageThatFailedInPhaseA and TestTestsRecurseAttributesAFileDroppedInPhaseA. -->
  <!-- 2026-12-11 (R): the review-sibling sentence is P3's NIT 3 on 5b8833ba40, ruled OUT of the skip by COORD
       20261211T111418Z; red at 5b8833ba40 with TestTestsRecurseAttributesAFileDroppedInPhaseA/hand-owned_file's_review_sibling. -->

## Known issues

- **Newly described: a struct that reaches itself through a generic type of its own package is refused.** Go
  allows a struct cycle through a slice or map, but .NET cannot load the C# such a cycle becomes as plain structs, and
  the converted package used to fail with a bare `TypeLoadException` before `main`. When the cycle closes through a
  field of a named, non-generic struct (protobuf's `internal/filedesc` descriptors, `k8s.io/kube-openapi`'s
  `spec.Schema`), go2cs now stores that field in a form .NET loads and the package converts. So does a cycle through a
  named slice or channel type (`type Node struct{ kids Nodes }` with `type Nodes []Node`), a field of a generic or
  anonymous struct, or a named array. When it closes through a generic type of the package's own (`B` holding a
  `Wrap[A]`), the conversion stops with error `GO2CS2021`, naming the cycle and the field that closes it
  ([Known issues](../KnownIssues.md#struct-load-cycle-refused)).
  <!-- 2026-12-06 (G): claude/g-clr-struct-cycle-diagnose (O1, the diagnostic) and claude/g-clr-struct-twin-fields
       (O2a, field twins), the W9 seats the owner ruled; 2026-12-07 claude/g-clr-named-wrapper-twin (O2b, named-wrapper
       twins, generic and anonymous owners, the named-array admit). -->

  <!-- 2026-12-18 (P5, the KnownIssues #43 docs seat, COORD dispatch 20261218T051105Z item 4b): a bullet "Newly
       described: under Native AOT, code that often converts a function to a Go-defined func type is markedly slower"
       is removed, because this release carries the fix (8af9691a5a, a nil-safe delegate copy with no reflection, on
       master since 12-04). The slow form is in 1.26.11.1 and earlier, and its Known issues entry moved under Issues in
       older versions (P3's VERDICT 20261218T070227Z). -->
- **Newly described: the standard library's async twins make a Native AOT executable larger.** The `go.*` packages
  carry their twins from this release, and a Native AOT publish compiles them whether or not the program opts in
  ([Known issues](../KnownIssues.md#native-aot-async-twins-size)).
  <!-- 2026-12-04 (G): train 22, merges 05bf73402a (claude/g-row17-stdlib-twins-flip) and 74eab69512
       (claude/p4-twin-aot-size-disclosure). -->
- **Fixed: under Native AOT, a type assertion to `error` that the method set
  decides answers as Go's does.** With the go.* 1.26.11.1 packages, a Native AOT executable could answer `ok == false`
  for `p.(error)` on a value whose method set has `Error() string`. golib's `error` now declares a run-time shell
  that holds any value, so Native AOT has code for it
  ([Known issues](../KnownIssues.md#under-native-aot-a-type-assertion-to-error-that-the-method-set-decides-can-answer-false)).
  <!-- 2026-11-23 (P1): train 3, merge a9ee17b1eb (claude/p2-aot-structural-hit 24fcc0026b: golib 05728981b3,
       KnownIssues 782e563b50 "reads fixed in the next release"), re-seated at 82110652f9 and 42d78181d4. Measured on
       linux-x64 (KnownIssues.md source comment). -->
- **Fixed: under Native AOT, decoding a map whose values are structs works as in Go.** With the go.* 1.26.11.1
  packages, a Native AOT executable that decoded JSON or gob into a map whose values or keys are structs, or named
  types over a number, string or slice, exited with code 2. Every converted struct, and every named type emitted as a
  C# struct, now carries its own operations for reflection, so Native AOT has the code `reflect.New` needs for it
  ([Known issues](../KnownIssues.md#with-the-go-126111-packages-or-earlier-under-native-aot-decoding-a-map-whose-values-are-structs-can-exit-2)).
  <!-- 2026-12-09 (P6): claude/p6-aot-typeops, COORD's .5 showstopper dispatch 20261209T124004Z. Measured on linux-x64
       with the behavioral row AotDecodeStructValues (KnownIssues.md source comment). -->
- **Newly described: in optimized code, `runtime.Caller` can report an earlier line of the
  calling function.** A program reports Go's lines in a `Debug` build, or at a large cost with the JIT settings the
  entry names; converted tests are not affected
  ([Known issues](../KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function)).
  <!-- 2026-11-23 (P1): train 6, merge bb6267d0e4 (dc6af56c5c), measured on linux-x64. -->

## Documentation

- A page answers [Did AI write this?](../AIAssistance.md), with an FAQ entry and
  a link from the README and the milestones table.
  <!-- The owner's text with COORD's review pass (a98c5175be); the links 42541a338c. -->
- [Known issues](../KnownIssues.md) reads the Native AOT cost again on the published packages
  (linux-x64), and says what to do when a `nugetgo` package built on 1.26.10.3 meets the 1.26.11.1 packages at
  restore (NU1107). [The go2cs tool](../DotnetTool.md) says that it downloads Go on first use. The FAQ says which
  parts of cgo convert.
  <!-- Batch 318, P4 2df5299bfa (COORD 2026-11-20 07:19Z). Its NEWS change edits the 1.26.11.1 entry itself and needs no
       bullet here. -->
<!-- 2026-11-23 (P1): dropped, as the draft said to once the fix shipped (it landed, 6379495c3b): "- [Known issues](../KnownIssues.md) names the stale local go2cs root that a `-recurse=nuget` conversion
     reads (see the known issue above; drop both bullets together if the fix ships). <!- - Batch 319, P4 a0d69468d4.
     - ->" The known-issue bullet itself stays, rewritten as the fix, under The go2cs tool. -->

## Upgrading from an earlier release

- **A Go variadic parameter is `go.variadic<T>`, and the break floor is 1.26.12.1.** A Go function's variadic
  parameter converts to golib's `variadic<T>` pack, where it was a `System.Span<T>`. A spread call `f(s...)` now hands
  the callee the caller's slice, as Go does, so the callee's writes to its elements are kept; they were lost when the
  parameter moved to the heap. Every package whose public methods take a variadic parameter changes its signatures,
  so an assembly built against an earlier release must be rebuilt, and the build stops one that is not with error
  `GO2CS3002`, which names the package. C# source that passes the values one by one, or a `Span<T>`, compiles
  unchanged.
  <!-- 2026-12-04 (G): wall E, train 11, merge 58124df9a9 (claude/p2-wall-e-spread-alias ddff8b8319: f7d4dd8a62
       "docs: variadic parameters are variadic<T> packs", "golib: the break floor moves to 1.26.11.2", "compat: wall
       E's suppression entries, 393 in 57 files"); the floor: train 10, merge cb6def82a2 (claude/coord-t10-floor
       a9e098be0c, GoBreakFloor 1.26.11.2 in src/core/golib/buildTransitive/go.lib.targets). The rule:
       docs/ConversionStrategies-Reference (the variadic sections). Not in the 2026-11-23 draft, whose header said
       wall E had not landed. -->
- **A major-version package keeps its version in its namespace.** A package whose import path ends in a major
  version, as `math/rand/v2` or `gopkg.in/yaml.v3` do, converts to its package class in a namespace that keeps the
  version: `math/rand/v2` is `rand_package` in `namespace go.math.rand.v2`, where it was `go.math.rand`. Two majors of
  one module declare the same package name, and a program may reference both (Kubernetes' client-go reaches two
  majors of a YAML library); without the version they were one fully qualified type in two assemblies, and the
  build failed with CS0433. C# source written by hand against `go.math.rand.v2` writes
  `go.math.rand.v2.rand_package`; the NuGet package keeps its id, `go.math.rand.v2`. One public signature outside the
  package moves with it: `crypto/ecdsa`'s generated adapter `rand_ChaCha8жReader`, whose constructor takes a pointer
  to `ChaCha8`, now takes it from `go.math.rand.v2`. The break floor, 1.26.12.1, already stops an assembly built
  against an earlier release.
  <!-- 2026-12-14 (P6): COORD ruling A (inbox/P6 20261214T122314Z), branch claude/p6-major-version-siblings, converter
       commit beec1e9f99; the guard row VersionedImportSiblings. The rule: docs/ConversionStrategies-Reference
       (struct-types.md, "Major-version import directories"; package-conversion.md, the sibling-namespace table).
       Published packages it moves: go.math.rand.v2 (CompatibilitySuppressions.xml beside it) and, among nugetgo's,
       golang-jwt/jwt/v5, whose rebuild joins the post-publish nugetgo wave. math/rand and math/rand/v2 never
       collided: their classes were math.rand_package and math.rand.rand_package. -->
- **`for range` over an iterator function is a direct call.** `for v := range seq` converts to a call of `seq` with
  the loop body as its `yield` function, as Go's compiler lowers it. One public signature changes: `net/http/httptest`'s
  `ResponseRecorder.Result` loses its `ref` form. Rebuild an assembly built against it.
  <!-- 2026-12-04 (G): train 21, merges fb2526882a (claude/p4-rangefunc-direct 7906bd9696: f9bf09ed63, 245df56588; the
       CP0002 suppressed) and 356c633636 (claude/p4-rangefunc-s3 76cd64318c). -->
- **The zero value of a type parameter whose type argument is an unnamed array panics by name.** In a generic type's
  method, or in a struct that holds the type parameter by value, `var z T` with `T` instantiated as `[4]int` built a
  length-0 array without a word; it now panics, and warning `GO2CS2019` names each instantiation site the compiler
  can see. See [Known issues](../KnownIssues.md#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array).
  <!-- 2026-12-04 (G): train 22, merge f22961960c (claude/p6-array-type-arg-zero b3c1c074f0); DiagnosticCodes.md row
       GO2CS2019 at b84fd81611; KnownIssues.md "The panic and the warning are new". -->
- **Warning `GO2CS0022` for C# that reaches into a Go `internal` package.** A converted Go `internal` or vendored
  package's assembly records the root that may use it, and hand-written C# outside that root that names one of its
  types gets the warning, where Go would refuse the import.
  <!-- 2026-12-04 (G): train 22, merge 9b71871b51 (claude/c1-oq1-internal-marking 4702a2db75); DiagnosticCodes.md row
       GO2CS0022 at b84fd81611. -->
- **golib's internal helpers are called as `builtin.<name>`.** Converted code calls golib's internal helpers through
  the `builtin` class, so a Go declaration of the same name (a package function `tmpstring`, a local `len`) cannot
  capture them; `m[tmpstring(b)]` called the program's own `tmpstring`. Converted output changes where it calls them.
  <!-- 2026-12-04 (G): train 12, merge 8d1c616466 (claude/p1-r2-golibcall c28714081e: 838d211907, the red row
       GolibIntrinsicShadow d773fbc266). -->
- **An exported generic under a named pointer-method constraint takes a witness type parameter.** A generic function
  whose type parameter is constrained by a named generic interface holding a pointer to another of its type parameters
  beside methods, as zap's `ObjectValues[T any, P ObjectMarshalerPtr[T]]` is, converts with a shape-witness type
  parameter in that parameter's place, whether or not its own package instantiates it:
  `ObjectValues<T, PΔObjectMarshalerPtr>`. A generic type under such a constraint drops the parameter, and takes the
  witness in its place where its methods call the parameter's methods. A program that instantiates one at a pointer
  now converts and passes the dynamic witness (`zap.ObjectMarshalerPtrΔshapeDyn<ж<T>, T>`), where the conversion
  stopped with `GO2CS2005`, and the package's tests are no longer refused with `GO2CS2013`. A generic interface under
  such a constraint drops the parameter and takes no witness, so a generic can hand it the witnessed parameter.
  C# source written by hand that calls such a generic adds the witness
  argument. No package of the converted standard library declares one.
  <!-- 2026-12-15 (P1): COORD GO 083802Z (inbox/P1), branch claude/p1-zap-pointer-method-tests; the guard row
       WitnessNamedPointerMethod and the shapeWitness_test.go tests (with P3's SF1 and NOTE1 folds). The std census
       of affected declarations, over go1.26.12 for windows, linux and darwin: 0. The rule:
       docs/ConversionStrategies-Reference (generic-constraints.md, the shape witness sections). -->
- **A generic that keeps or writes a `[]T` parameter shares the caller's slice.** A generic function whose type
  parameter is constrained by a named interface it needs, and whose body may write a `[]T` parameter or keep it, as
  zap's `Objects[T zapcore.ObjectMarshaler](key string, values []T)` keeps it in the field it returns, converts with a
  shape-witness type parameter, `Objects<T, TΔObjectMarshaler>`, and a call passes the caller's slice as it is. A
  later write the caller makes to the slice is then seen where Go sees it. Such a call with a slice of pointers
  stopped with `GO2CS2006`, since the slice was copied element by element to reach the constraint. A call with a
  value type of another package, as zap's `ExampleObjects` makes with a `[]addr`, takes a dynamic witness over that
  type, where it was refused with `GO2CS2013`. A generic whose body only reads the slice is unchanged. C# source
  written by hand that calls such a generic adds the witness argument. No package of the converted standard library
  declares one.
  <!-- 2026-12-15 (P1): COORD GO 131518Z (inbox/P1), branch claude/p1-zap-slice-widening; the guard row
       WitnessRetainedSlice and TestShapeWitnessSelection (Reversed) and TestShapeWitnessForeignInstantiations (the
       value arms). The std census of affected declarations, over go1.26.12 for windows, linux and darwin: 0. -->
- **An unnamed array literal now reads `array<nint>([1, 2, 3])`.**
  On every converted platform, a Go array literal of an unnamed array type converts to a call of golib's
  `array<T>(…)` over a C# collection expression, where it was `new nint[]{1, 2, 3}.array()`. C# source written by
  hand outside namespace `go` that has `using static go.builtin` and reaches a static member of golib's array or
  slice type, such as `array<T>.Alias`, now fails to compile with CS0119, because the builtin functions `array<T>(…)`
  and `slice<T>(…)` are found first. Write `go.array<T>.Alias` and `go.slice<T>` instead. See
  [Public surface](../PublicSurface.md).
  <!-- P1 Tour item 4, READY 2026-11-19 01:50Z (inbox/COORD/20261119T015056Z-P1.md), claude/p1-vp-array-literal
       c9c62bed56. The emitted form: 09efdde4df (converter + golib) and the regen 49a75818de, measured on windows/amd64,
       linux/amd64, darwin/amd64 and linux/arm64. The CS0119 break: docs/PublicSurface.md (63a8fd6037), accepted by
       COORD 2026-11-14 without the priced fix. Named, keyed, sparse and empty literals, and named array types, keep
       their earlier forms (convCompositeLit.go arrayLiteralTakesBuiltin). -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 07483fc78a (claude/p1-vp-array-literal cc3d1c1d26). -->
- **Package `main` keeps its methods in the package class.** On every
  converted platform, a method of a type declared in package `main` is now a member of `main_package`, beside the
  package's functions, as the Go file reads; it was a member of a separate holder class, `mainᴛ<Type>`. A type of
  `main` keeps its holder only where one of its methods has the name of something the package reads bare (a
  package-level name, a universe name such as `len`, an import's name, or a member of golib's `builtin` class),
  which the method would otherwise hide. Library packages keep their holders. C# source written by hand against a
  converted program that names `mainᴛ<Type>` names `main_package` instead.
  <!-- P1 main-holders, owner ruling 2026-11-18 (FLEET 11-19), READY at a2035f6656 2026-11-19 21:12Z
       (inbox/COORD/20261119T211252Z-P1.md; P3's read 20261119T212356Z-P3.md). The rule and the clash list:
       docs/ConversionStrategies.md, "Package main keeps its methods in the package class" (383eeb05c3, b9195efa78);
       the converter 4d22819305 and 3a5109de87; a type a test file adds a method to keeps its holder, a2035f6656. -->
  <!-- 2026-11-23 (P1): landed by train 1, merge 098b83f9a1 (claude/p1-main-holders ea04c09f95). Dropped the bullet's
       last sentence, "A converted file whose last method sits in a holder now closes it with a bare `}`.": since
       train 4's c1-glyph-methods (027073dd1f, converter 187c6f88d0) no converted file switches into a holder, so the
       sentence no longer describes the emission. -->
- **A library method's body is now a static method of the package class.** On every
  converted platform, the body of a Go method in a library package is written as Go wrote it, in the package class,
  named with a `⁔` after the Go name (`Add⁔`), its receiver the first parameter. The method with the Go name, in the
  receiver type's method holder (`timeᴛTime`), is a one-line forwarder to it that `package_info.cs` declares, so
  calls, interfaces and method sets read as before and a stack trace shows one frame, named as Go names the method
  (`time.Time.Month`). The forwarders keep the methods' names, access and signatures, so C# source that calls a Go
  method compiles unchanged; the `⁔` body is internal and is not for hand-written code to call. A type of `main` that
  keeps its holder (above) takes the same form.
  <!-- 2026-11-23 (P1): train 4, merge 027073dd1f (claude/c1-glyph-methods 94ec8ab494); the converter 187c6f88d0 ("a
       method with a holder takes the suffix form"), 149dab1f70 (promoted forwarders), the corpus regen 0bf1e9dabf.
       The text: docs/ConversionStrategies.md, "A library method's body stands in the package class, named
       `<Name>⁔`" and "A method named like a built-in does not hide it". -->
- **A Go method on a named slice or array type takes the
  generated wrapper member of the same name.** A Go method named `Slice`, `Append`, `ToSpan`, `GetEnumerator`,
  `Length`, `Source`, `Capacity`, `Low`, `High`, `Available`, `IsNil`, `Make` or `Wrap` on a named slice or array type
  (or on a type defined over a named array) now runs when Go code calls it; before, the wrapper's own member of that
  name could run instead, silently when the call fit its parameters. The wrapper member stays reachable through its
  golib interface, e.g. `((ISlice)s).Capacity`; an array's `Slice`, which no interface declares, becomes `ΔSlice`. A
  type named like one of those members now converts as well. C# source written by hand that called such a member on
  such a type calls it through the interface instead.
  <!-- R7 seat 1 (COORD 212140Z, the name-collision campaign; P3's read inbox/COORD/20261122T061749Z-P3.md, its wording).
       The rule: ISliceTypeTemplate / IArrayTypeTemplate / IArrayViewTypeTemplate ClaimableMembers, bf8153dbb8; the
       guard GenTests NamedSliceArrayClaimedMemberTests; behavioral NamedSliceMethodShadow b5c2b6b7a2. Census by the
       generator over src/core's 4126 generated slice/array/struct wrappers: the only claiming types are hash/fnv's
       sum128 and sum128a (Clone, claimed before this seat). sqlite-cs's modules and typescript-go, by the syntactic
       census: no slice or array type claims a listed name. -->
  <!-- 2026-11-23 (P1): landed by train 4, merge 0f93005fbd (claude/r-r7-slice-array 59c61e4734). The member list read
       again at 97cca467a2 from ISliceTypeTemplate.ClaimableMembers (it also lists Clone, claimed before this
       change). -->
- **The same holds for named channel, map, numeric,
  string and pointer types.** A Go method named `Capacity`, `Length`, `IsClosed`, `IsUnbuffered`, `Receive`,
  `Received`, `Receiving`, `Sending`, `Make` or `GetEnumerator` on a named channel; `Length`, `IsNil`, `Count`, `Make`
  or `GetEnumerator` on a named map; `CompareTo` on a named number; or `Length`, `CompareTo` or `GetEnumerator` on a
  named string now runs when Go code calls it, and the type still ranges, selects, sorts and measures as Go's does. A
  type named like one of its own wrapper's members converts as well, a named pointer type included: `type Value
  *[3]int`, `type of *point`. The member stays reachable through its golib interface where one declares it, e.g.
  `((IChannel)ch).Capacity`, and becomes `Δ<name>` otherwise (`ΔIsClosed`); a pointer type named `Value` reads its
  pointee through `Value‿`. With `-uco=false`, a channel whose type declares one of those methods is sent to and
  received from with the default mode's operators. Slicing a named pointer to an unnamed array (`type P *[3]int`,
  `p[1:]`) also converts now. C# source written by hand that called such a member on such a type calls it through
  the interface instead.
  <!-- R7 seat 2: GenTests NamedChanMapNumericClaimedMemberTests (red b6733d8a1a); behavioral NamedChanMapNumericShadow;
       go2cs TestNamedChanMethodModeSpelling; the fix 62f1816922. Census over std at go1.26.11 through go/types, four
       targets (windows, linux, darwin amd64; linux arm64), 966-968 packages each: the only claiming types are net/http
       Header, net/textproto MIMEHeader and net/url Values (Add, Set: claimed before this seat), no named pointer or
       channel carries a listed name, and no site slices a named pointer to an array. -->
- **A defined type over a struct with a field named `Value` converts.** `type Gt Eq`, where `Eq` has a field `Value`
  (gorm's `clause` package), declared `Value` twice. The wrapper forwards the field as `Value`, as Go selects it, and
  its own accessor for the underlying struct is now `Value‿`. C# source written by hand that read such a wrapper's
  underlying struct through `.Value` reads `.Value‿`, or converts it: `Eq e = gt;`.
  <!-- 2026-12-05 (G): claude/g-struct-wrapper-value-name, COORD dispatch (C2's root list, item 1: gorm "duplicate
       member"). GenTests StructWrapperValueFieldTests; behavioral StructWrapperValueField. A go/types census of std
       production files found no such type, so the corpus is unchanged. -->
- **golib's `GoFrame` is a plain struct, not a `ref struct`.** `GoFrame` holds
  the deferred calls of one call of a converted function. The C# compiler no longer refuses a copy, a store, boxing or
  a capture of it; the source generator does, with error `GO2CS0016`, which names the site. A frame may only be a
  local initialized to `default`, a `ref` parameter or argument, or the receiver of its own members. The rule also
  runs where `RunAnalyzers` is `false`, and cannot be turned off. With `RunAnalyzers` set to `false`, one part is not
  checked: a use that binds only with code another source generator writes, such as a `defer(…, ref ᒐ)` whose lambda
  names a generated member, because the analyzer that checks those uses does not run. F# and Visual Basic get no
  check. Hand-written C# that follows the converted `defer` pattern keeps the frame a local of its function and passes
  it only by `ref`. See [Public surface](../PublicSurface.md) and [Diagnostic codes](../DiagnosticCodes.md).
  <!-- 2026-11-23 (P1), CQ-6: the ref-struct drop 1b8cc2658c (with 95165eb212), landed by train 3, merge 1c9c6a224e
       (claude/g-mn-proto-b1 1cfee4a63e); GO2CS0016 (GoFrameRuleGenerator) and its analyzer net (GoFrameRuleAnalyzer)
       landed by train 3, merge da3273f975 (claude/h-mn-origin-table 1fc98cd07c). The caveat: GoFrameRuleAnalyzer's
       remarks ("A project that sets it keeps the generator's rule and loses only this net"), the GO2CS0016 row of
       DiagnosticCodes.md, PLAN-public-surface-stability.md (item 8, 2026-11-20). Disclosed in PublicSurface.md, tier 2,
       in the same pass. -->
- **A Go name spelled with a letter go2cs uses in generated
  names refuses its package.** A package that declares an identifier spelled with one of those letters (`Ꮡ`, `ᴛ`, `ж`
  and the others), or a `Δ` name equal to one go2cs generates in that package, stops with error `GO2CS2015`, which
  names each identifier: such a name could bind silently to a generated one. Every other `Δ` name converts, and a
  struct field, method or type whose name starts with `Δ` keeps its Go name in reflection, encoding and `fmt` output.
  Rename a refused identifier ([Diagnostic codes](../DiagnosticCodes.md)).
  <!-- 2026-11-24 (P2, .5 Δ cure seat claude/p2-delta-go-name): the cure retires the Δ-led field, method and type arm
       and its KnownIssues entry (#delta-led-field-method-type-refused); this entry's link pointed there. Text
       adjusted to the cured state; P4 owns this file and may reword. -->
  <!-- 2026-11-23 (P1): train 4, merge e25362aedc (claude/i9-marker-glyph-refusal b1105e20a5); the refusal a0806c5d38,
       the folds 577eb7138e, 7286bd1e0e, b1105e20a5; behavioral DeltaNameEdgeCases 1cea7c8bdb. The text: the GO2CS2015
       row of DiagnosticCodes.md and KnownIssues.md "A Go struct field, method or type whose name starts with `Δ`
       refuses its package". -->
- **One C# type for each anonymous Go type in a package.** A Go struct or interface type
  written without a name now becomes one C# type in each package, which every site that spells it uses, so some
  generated names a hand-written C# file could have named (`Box_T`, `pair_T`) are gone. Those names were never a promise:
  [Public surface](../PublicSurface.md) now lists them as names that can change in any release. Name the declared Go
  type instead.
  <!-- 2026-11-23 (P1): train 2, merge 27edc19447 (claude/p4-lift-dedup 29f9c49496); the converter bdaa9df223 ("one
       lift per anonymous type; a public site reuses a lift declared public"); COORD ruling 2026-11-20 on board (jj),
       cited in PublicSurface.md tier 3. -->
- **A Go type named `record` is spelled `Δrecord`.** At the start
  of a C# member, `record` begins a record declaration, so a Go type declared with that name now takes the `Δ` prefix,
  like other names C# reserves. In the converted standard library this renames `net/http/fcgi`'s `record` type, and its
  method holder `fcgiᴛrecord` becomes `fcgiᴛΔrecord`. C# source written by hand that names the old spelling names the new
  one. See [Shadowing](../ConversionStrategies-Reference/shadowing.md).
  <!-- 2026-11-25 (i9): owner ruling COORD 020915Z ("Δrecord, as ruled"); the seat claude/i9-alias-keyword-escape
       bf4cc3a23d; release-smoke's binary-compatibility guard read the holder's CP0001 on the train 12 union (417fd87146,
       run 45583774592), suppressed in src/core/net/http/fcgi/CompatibilitySuppressions.xml (COORD 2026-11-25T12:24:43Z). -->
- **On Apple silicon the packages carry the `arm64`
  standard library.** The `osx-arm64` assets of every package that differs by platform are now the `darwin/arm64`
  build, where they were the `darwin/amd64` build that `osx-x64` also carries. On an Apple-silicon Mac,
  `internal/goarch` reports `arm64` and Go's `_arm64.go` files are in the packages, as `runtime.GOARCH` already
  reported. Go declares 24 of `syscall`'s `darwin/amd64` constants for no other Mac, among them `F_MARKDEPENDENCY`,
  `SYS_PROFIL` and the `SIOC…` and `SO_RESTRICT…` sets, so they are gone from the `osx-arm64` asset, as they are from
  Go on that Mac. An assembly built for `osx-arm64` against an earlier package that reads one of them fails with
  `MissingMethodException`. Take every `go.*` package from this release or later; go2cs's build check stops a build
  that mixes them.
  <!-- P5 D6 (docs/phase4/DESIGN-darwin-arm64-flavour.md section 3), branch claude/p5-darwin-arm64-d6. The breaks: the D6
       census (2026-11-27, at 4a56f17a3a, the 20 packages with an arch folder built at both arches, os/net/time control at
       zero) read 33 in 5 packages, of which only syscall is reachable (internal/cpu 3, internal/runtime/gc/scan 4,
       internal/runtime/startlinetest and runtime/race/internal/amd64v1 one whole-type removal each); a second read against
       the published 1.26.11.1 osx-arm64 assets reads the same 33 and nothing else. P2's floor ruling
       (2026-11-27T20:49:08Z): suppress all 33, the floor is the release D6 ships in, and this line names osx-arm64
       consumers, the 24 constants and the go.* release. The "build check" is GoBreakFloor (go.lib.targets). On release day
       docs/KnownIssues.md "On Apple silicon, the standard library is the amd64 build" is rewritten with this entry: until
       then it describes the published packages. -->
- **A converted package built by an older
  go2cs needs a rebuild to convert into a named number through a type parameter.** golib now converts `T(x)`,
  `uint64(v)`, `float64(v)` and `float32(v)` into or out of a named numeric type argument (`type small uint8`) through
  members the go2cs analyzer gives that type, where it used reflection. A package built by an earlier go2cs has no such
  members, so the conversion throws `NotSupportedException` ("no numeric wrapper surface"); the release's break floor
  already refuses to build against such a package (GO2CS3002). Rebuild it with this release.
  <!-- 2026-11-28 (P2): the IL2091 numeric-caster seat (COORD rulings 065546Z and 122949Z, P3 read 122533Z SHOULD 2);
       the floor comment in src/core/golib/buildTransitive/go.lib.targets names it. -->
- **`@new<T>()` of a struct you wrote in C# holds
  its `default`.** golib builds Go's `new(T)` without reflection now, so a converted package trims cleanly. A converted
  struct is still constructed as before. A hand-written C# struct is not: its parameterless constructor and field
  initializers no longer run under `@new<T>()`. Box a constructed one with `Ꮡ(new MyStruct())`.
  <!-- 2026-11-29 (P2): the new<T> seat (COORD 151238Z item 2, option A; P3 read 004342Z NIT 3).
       docs/ConsumingGoFromCSharp.md, Pointers, says the same. -->
- **A package built against
  1.26.11.1 that takes the address of a `text/template.Template` field it reaches through the embedded `*parse.Tree`
  needs a rebuild.** `Template`'s promoted field accessors `ᏑName`, `ᏑParseName`, `ᏑRoot` and `ᏑMode` now return the
  field's pointer, `ж<T>`, taken once through the embedded `*parse.Tree`, where they returned a `ref`. In Go,
  `p := &t.Root` keeps pointing at the tree `t` held when the address was taken, even after `t.Parse` replaces that
  tree; the `ref` form followed the new tree. A package built against the earlier accessors fails with
  `MissingMethodException` when it takes such an address. Rebuild it with this release.
  <!-- 2026-12-03 (G): COORD's ruling of the .5 release blocker (H's pack at 199442ba5b, the binary-compat guard's
       CP0002 on the four). The change: go2cs-gen ba660e7292 (train 22, e3163c185d), a cross-package pointer embed
       takes its hop once where the inner type declares the accessor; behavioral CrossPackagePointerEmbedHop. The
       four entries: src/core/text/template/CompatibilitySuppressions.xml. text/template is in this release's
       rebuild wave already, through the variadic retype. Go probe, go1.26.11: after `p := &t.Root; t.Parse("two")`,
       t.Tree is a new tree, *p is the old tree's Root ("one") and t.Root is "two". -->
- **A type written over another package's named string or number wraps the
  basic type.** `type X pkg.N`, where `N` is a named string, integer, float or bool, converts to a wrapper of `N`'s basic
  type, as a type over a same-package name already did, so `string(x)`, `int64(x)`, arithmetic and fmt behave as Go's
  do. In the standard library this changes only the internal package `internal/syscall/windows/registry`: its `Key`
  wraps `uintptr`, not `syscall.Handle`, and loses its constructor, `Value` and implicit conversions over `Handle`. No
  Go code outside the standard library can import that package, so no action is needed. See
  [Named numeric types](../ConversionStrategies-Reference/named-numeric-types.md).
  <!-- 2026-12-03 (H): the cure 730008ab2e (claude/h-named-foreign-basic, train 22 merge 80f1bfb249, regen
       fb7cac1744); push-nuget's binary-compatibility guard read the eight CP0002 against 1.26.11.1 at 199442ba5b,
       suppressed in src/core/internal/syscall/windows/registry/CompatibilitySuppressions.xml (COORD 2026-12-03). -->

- **Interface adapters are no longer public, and twelve of them are gone.** Where a value meets an interface its C#
  type does not implement directly, go2cs generates an adapter type, `SourceᴠTarget`, from one interface to another or
  from a struct, function or other named type to an interface. Only the converted package itself names an adapter, so
  adapters are now internal. 1.26.11.1 published 57 of them as public types, in 27 packages.
  Twelve are gone altogether, because a converted interface now inherits the interfaces it embeds: a Go interface that
  embeds another (`io.ReadWriteCloser` embeds `io.Reader`, `io.Writer` and `io.Closer`) converts to a C# interface
  that inherits the embedded ones, so a value of the larger interface already is the smaller one and needs no adapter.
  They are `flate_ReaderᴠReader` in compress/zlib, `net_Errorᴠerror` in crypto/tls, `io_ReadSeekerᴠReader` in
  debug/elf, `io_WriteCloserᴠWriter` in net/http/httputil, `io_ReadCloserᴠReader` in net/http/pprof, and the
  `io_ReadWriteCloserᴠ…` adapters in net/rpc (`Reader`, `Writer`), net/rpc/jsonrpc (`Closer`, `Reader`, `Writer`) and
  net/textproto (`Reader`, `Writer`).
  The other 45 are still generated, as internal types. Among them are `net_ConnᴠReader` and its `Writer`,
  `ReadWriter` and `ReadWriteCloser` siblings across net, net/http, net/rpc, net/smtp and x/net/nettest;
  `http_ResponseWriterᴠWriter` and `http_HandlerFuncᴠHandler` across the net/http packages; `syscall_SignalᴠSignal` in
  os and os/signal; and `fs_FileᴠReader` in os, archive/tar, archive/zip and testing/fstest.
  Code compiled against 1.26.11.1 that names one of these 57 types fails when it reaches that type at run time
  (`TypeLoadException` for one that is gone). Rebuild it with this release; the nugetgo packages are rebuilt with it.
  <!-- 2026-12-11 (H): the change is IFACE-INHERIT-ORDER (claude/h-iface-inherit-order 4ae2ee6e5c, train 33 merge
       548446bdfa; std regen 72167b4d55). push-nuget's binary-compatibility guard read the twelve CP0001 against
       1.26.11.1 at the T33 union d1bc96ab80 (release-smoke 48738230905, aot-smoke 48738197904), suppressed in the
       CompatibilitySuppressions.xml of those eight packages (COORD 2026-12-11). -->
  <!-- 2026-12-11 (H): widened by ADAPTER-TIER-INTERNAL (claude/h-adapter-tier-internal; COORD ruling (c): one entry,
       the same rebuild sentence, wider scope). go2cs-gen's AdapterTierScope makes the interface-sourced and value
       adapters internal; the Sж pointer-form adapters and the constraint proxies keep their scope. The 57 / 27 / 45
       counts are the guard's CP0001 list from the pack at the cut bf38970531 (ci.hati1, baseline 1.26.11.1): 103
       entries, 57 distinct types, T33's twelve all inside; New-GoApiCompatAdapterSuppressions.ps1 wrote the same
       set. Re-read at the merged tip d09690e454 (pack ci.hati2): the guard listed 91 CP0001 failures, the
       generator wrote exactly those 91 (45 types, 25 files) and found T33's 12 already held, and the tree then
       carries 57 adapter types in 27 packages. The run-time exception for an INTERNAL adapter was not measured,
       so only the gone case is named. -->
- **A promoted method that Go hides behind a field is no longer generated.** Go selects the shallowest occurrence
  of a name, a field counting like a method, and promotes neither of two at one depth. go2cs-gen wrote a promoted
  method where a field of that name sits as shallow or shallower, so the type had a method Go says it does not have,
  and a type assertion to an interface succeeded where Go's fails. Those methods are gone. The measured case is
  `internal/abi`: `ArrayType`, `ChanType`, `MapType`, `PtrType` and `SliceType` lose the `Elem`, `Len` and `Key`
  that their embedded `Type` promoted past their own fields of those names. Converted Go never called them, since
  Go selects the field; hand-written C# built against 1.26.11.1 that called one fails when it is rebuilt, and must
  call through the embed instead (`x.Type.Elem()`).
  <!-- 2026-12-17 (G): SF1-NOTE1 fold 2 (claude/g-sf1-note1-defgen fe70820564) removed them; GDF2's aot-smoke
       binary-compat guard named the CP0002 removals against 1.26.11.1; fold 3 (e0ee0d1969) ranks fields at every
       depth and adds no removal; the suppression entries were generated over its pack-only rehearsal, 42 in
       src/core/internal/abi (seven on lib/ and on each runtimes/<rid>), and the guard re-read CLEAN with them.
       Fold 4 (the account-A reviewer's NIT 3 on fold 3): the caller's remedy is the embed, not a rebuild, and the
       Breaks table carries the row. -->
- **A named pointer type is a struct.** A Go defined pointer type, `type P *T`, converts to a C# struct over its
  `ж<T>` box, where it was a class. Its zero value is therefore `P`'s typed nil, never a C# `null`, and converted code
  tests it with `== nil`, as before. In the standard library the one public such type is `syscall.Pointer` on
  Windows, a class in 1.26.11.1 and a value type now, so a binary compiled against 1.26.11.1 that uses it must be
  rebuilt; C# written by hand that tests one against `null` writes `== nil` instead. One behavior moves with it, under Native AOT only: `reflect.New` of an
  `ArrayOf` type, `MakeSlice`, `MakeMap` and `MakeChan` exit with status 2 for a type built at run time over a named
  pointer element, where they ran before, because a struct element needs its own compiled instantiation
  ([Known issues](../KnownIssues.md#under-native-aot-reflect-new-makechan-and-makemap-can-exit-for-a-type-built-at-run-time)).
  <!-- Measured by the probe src/tests/GolibTests/testdata/aotprobe-definedptr, win-x64: at 918ef457b3 all twelve
       cases print go's line; at the seat 0b8b1f2541 cases 1-6 and 12 exit 2. -->
  <!-- 2026-12-16 (R): the seat claude/r-defined-ptr-struct (COORD 090759Z, option A). push-nuget's
       binary-compatibility guard compare of go.syscall's win-x64 asset against 1.26.11.1 read CP0007 and CP0009 on
       T:go.syscall_package.Pointer, now suppressed in src/core/syscall/CompatibilitySuppressions.xml. 2026-12-17 (R,
       COORD 104332Z): the hosted windows aot-smoke guard at ba5e205d4a read the same pair on lib/net10.0, which
       carries the windows flavour too, and the file now lists both assets; it compared all 362 packages and named
       only these, so nothing else in this seat breaks against 1.26.11.1. The census of
       exported defined pointer types over std (go/build, four targets) found syscall.Pointer (windows) and the
       hand-owned unsafe.Pointer, a class this seat does not change. If this seat ships after 1.26.12.1, this
       bullet moves to that release's entry and the break floor is re-read. -->
- **`atomic.LoadPointer` over a typed pointer variable returns `unsafe.Pointer`.** Go's
  `atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p)))`, with `p` a `*T`, converts to a call of
  `LoadPointer<T>(ж<ж<T>>)` on `p`'s own box. That method returned `ж<T>` in 1.26.11.1; it now returns
  `unsafe.Pointer`, Go's own result type, so the result passes to a `func(unsafe.Pointer)` as Go passes it. The
  parameter is unchanged. Rebuild an assembly built against 1.26.11.1 that calls it; C# written by hand that wants the
  typed pointer back writes `@unsafe.Pointer.To<T>(LoadPointer(addr))`, as converted code does for `(*T)(...)`.
  <!-- 2026-12-21 (C1): claude/c1-unsafe-cast-store, the change itself 2d77b7b727. push-nuget's binary-compatibility
       guard compared all 362 packages of that seat's aot-smoke pack against 1.26.11.1 and named this one CP0002,
       now suppressed in src/core/sync/atomic/CompatibilitySuppressions.xml (COORD 2026-12-21T13:08:30Z). -->

## Every change since 1.26.11.1, merge by merge

The announcement groups the changes by what a Go developer would notice. This section lists each one, under the
same groups, with the merge on the master branch that brought it. The sections above carry the full text of the
changes the announcement names.
<!-- 2026-12-04 (G), the .5 release docs seat (COORD dispatch 20261204T074925Z, the gap table 20261204T080124Z, ruled
     at once with steers): `git log --first-parent 97cca467a2..b84fd81611` (trains 8-24), the 204 merges that touch
     src/go2cs, golib, gen or src/core, each read through its own branch commits; the rows before 97cca467a2 are the
     sections above, whose source comments name their merges. A merge that cures a defect made and found inside this
     cycle has no row (the draft's rule). Held out as not visible at 1.26.11.2: 02e7c06790 (darwin's syscall
     window, an M:N scheduler signal), 3b6dbd24cc (the native seam's status rollback on a refusal path), 478865687f
     (the keyed deferred-registration drain, no user-level reading). -->

### Package initialization

| Merge | Change |
|---|---|
| 884cffe787 | A package outside the standard library initializes as Go does: package `main`'s entry point initializes every package of the program in Go's order before `main`, where 1.26.11.1 initialized a package when .NET first touched it. Init frames are named `main.init.0` and so on, as Go names them. |
| 9227361baa | A package variable whose initializer starts a goroutine, directly or by handing a function to another package or to a standard-library function that runs it on a goroutine, and waits for it, no longer hangs. |

### Deadlocks and Go's fatal errors

| Merge | Change |
|---|---|
| 343c922b00 | When every goroutine is blocked on a channel, `select`, `sync.WaitGroup`, `sync.Cond` or `sync.RWMutex`, the program prints `fatal error: all goroutines are asleep - deadlock!` with its goroutines and exits 2, where it hung. `GO2CS_DEADLOCK=0` turns the check off. |
| 7bc52c8373 | Concurrent map writes end with Go's `fatal error: concurrent map writes`; an unrecovered panic of a struct, pointer, slice, map, array or channel prints Go's `(T) 0x…`; a panic value whose `Error` or `String` panics prints Go's fatal error; array `==` follows Go (a NaN element is unequal; an uncomparable interface element panics); a map key holding an unhashable value panics with Go's message. |
| 0a7d4ed97e | A `sync.WaitGroup` reused before the previous `Wait` returned panics with Go's message, where it slept through. |

### Silent wrong results, now Go's

| Merge | Change |
|---|---|
| 6399fea4b1 | An array, or a struct holding one, is copied at every site Go copies it: a type assertion, a for-clause variable's per-iteration copy, an explicit interface conversion, a deferred or spawned receiver. Several shared storage. |
| 61df87eb64 | In generic code instantiated with an array, binding, storing, sending, ranging over or returning a `T` copies the array, where it shared the caller's. |
| b66bcf50cf | Slicing a value whose type parameter has an array core shares the array's storage, as Go does. |
| 1771cb83a8 | A keyed struct literal that leaves out an embedded struct holding an array builds the embed at Go's zero value. |
| 7f7bc336c3 | `unique.Make` over an unnamed array type argument gets a descriptor of the right size. |
| 8ae0d5d146 | The address of a field whose path crosses a pointer (`&r.e.f` through an embedded `*E`, `&m[k].f.g`, `&p.q.f`) is the real field's; writes through it, and pointer methods called through the chain, were lost on a copy. |
| e3163c185d | `&(*r).c` and the value-field chains of a named pointer type (`type PS *St`) address the real field, and a field promoted through an embedded pointer to another package's struct is addressed through that pointer once, as in Go. |
| 30b190a358 | An immediately invoked function literal given the enclosing function's pointer parameter or receiver receives the pointer; an interface parameter there held the struct value. |
| b584a43382 | A nil value of a named pointer type stored in an `any` is Go's typed nil. |
| a6947b36fe | A call whose results spread into interface parameters converts each result as a direct argument does: a nil `*T` spread into `any` is no longer Go's nil interface. |
| 39599814ac | In generic code with an erased pointer type parameter, a `P` value converted to an interface holds the pointer. |
| 6de84c454b | An untyped constant shifted by a variable count into a named integer type gives Go's result. |
| 006feaabc4 | A named untyped integer constant above `MaxInt64` computes arithmetic, bit operations and shifts on Go's value. |
| 85690ecb86 | A float constant expression evaluates to Go's exact value; an untyped complex constant prints as Go prints it; `complex128` division follows Go's algorithm. |
| 5413fa5be4 | A named untyped float constant converted to `float32` rounds once, as Go does; two imported packages with the same name, in different files of one package, bind the right package. |
| dd71b563dd | An untyped constant expression typed as a type parameter whose set holds floats, or ints and floats, is folded exactly, where C# integer arithmetic could overflow. |
| 51dfd72b8f | A file whose Go version is before go1.22 gets one loop variable per loop, as that Go did; in a go1.22 file a loop variable written after a closure captured it, in the same iteration, is the closure's too. |
| f91b32e4c7 | A captured for-clause loop variable that the body changes through a pointer method or a field is copied back. |
| 74782d1fa5, e806c6fa90 | A shadowed variable used as an assignment target in a `select` receive, a range assignment, a parenthesized target or through a slice expression binds the inner variable, where it bound the outer one. |
| 19bfc20cb9 | `var a, b T = pair()` assigns both results. |
| 9afa29f4c0, bb31450268, 5ae4731ec9 | A closure, deferred or spawned call of a pointer method deep in a captured struct, or on a parenthesized operand, works on the variable, not on a copy. |
| 5829e77d01, b8e4447714 | A `go` or `defer` whose callee is a variable, a field, an element, a map entry, a dereference or a call reads the function at the statement, as Go does. |
| 7bdefdd720 | `f(xs...)` hands the callee the caller's slice, so `cap` in the callee is Go's. |
| 4a56f17a3a | Another package's unexported interface method met through a struct embed is refused by name, `GO2CS2016`, where a call could reach the wrong method. |

### Go's order of evaluation

| Merge | Change |
|---|---|
| 6ac2b1d71f | Where a call in a statement can change a variable read to its left, the statement's calls run first and the plain operands are read after them, as Go's compiler does. |
| 10de31bba7 | A call whose results spread into another call runs in Go's order: calls written to its left first, inside `&&` and <code>&#124;&#124;</code> only when reached; it now converts in switch tags, type-switch guards and `go` and `defer` arguments. |
| 56dfefdb8b | A method value is evaluated in Go's order with the calls around it, and a deferred or spawned promoted method copies its receiver's arrays. |

### Generic code

| Merge | Change |
|---|---|
| bcc8d85081 | The pointer-method constraint idiom (`func F[T any, PT interface{ *T; M() }]`) converts and runs; four uses are refused by name. |
| dc23d64667 | Constraints built from named terms (<code>interface{ Integer &#124; Float }</code>) are read through those terms; numeric conversions into named numeric types compile; a constant takes the type of a parameter that admits complex types, and `GO2CS2018` refuses the one form of constraint where it would have compared false. |
| d736e32520, e278c8ca71 | A `~string` constraint, also beside a method, compiles and runs; `min` and `max` of three or more values compile. |
| a92536875c | A type parameter constrained to a channel type converts: send, receive, close, range, `len`, `cap`, `make` and nil comparison. |
| e24bf2bb49 | A union constraint holding `bool` compiles. |
| 3036fb7bb4 | A constraint mixing type terms and methods compiles. |
| fcd7945088 | A type-parameter value converted to an interface its constraint does not embed compiles and works. |
| dc8e5a33b1 | A type assertion to an instantiated generic interface answers by method set, also under Native AOT. |
| 4f1c748952 | `case T:` in a type switch matches by method set; `T.String` method expressions and float conversions of numeric type parameters compile. |
| f22961960c | The zero value of a type parameter whose type argument is an unnamed array panics by name where it built a length-0 array, and `GO2CS2019` warns at the instantiation site; named array results and `maps.Equal` over arrays work. |
| e9cad4647a, 2183bd9392, 0680af45b6, 354ce40c3f, c34bf7ae9f, 5635e9eb20 | A named constraint over another type parameter, a generic pointer type implementing a generic interface twice, a generic struct embedding an interface it satisfies, generic structs embedded two levels down, a slice bound of an integer type parameter, and a local reusing a type parameter's name compile. |

### Code that failed to compile

| Merge | Change |
|---|---|
| 500ee417d5, 56c2222534 | `&p` of a pointer parameter or receiver, `any(p)`, `interface{}(p)` and `PP(p)` compile; a pointer method on a named func type compiles. |
| 4129024a67 | The address of an array element reached through a slice element, a pointer or a boxed variable compiles. |
| f57d44637f | A method value taken in a function literal, with its receiver through a pointer, compiles. |
| 3c98da4150, 5f116351bf | Func-valued tuple results, and func results spread into parameters of another func type, compile. |
| 0b6295683d, b41f41814c, 027815b1d0 | A struct value-embedding another package's struct converted to an interface through a pointer, an interface promoted through an alias, and a defined type over a named interface compile. |
| 8ece076f79, 3cedb5e773 | A defined string type compared with an untyped string constant, and a named untyped constant given to a defined float type, compile. |
| beb10acc62 | A pointer type written through an alias is read as a pointer everywhere. |
| b0bd159e8f, 95d1f4b605 | `break L` out of a labeled `select`, and `f(nil...)`, compile. |
| 3f127a36b7, 8625f3cd13, 6d0ca4a2c7, 08438e2244, f3fd95b5fa | Type switches: a binding whose address is taken, a lone `case nil:` arm, array labels of different lengths, constant labels under an interface tag, and a method value beside a named func type convert as Go reads them. |
| f8b40575c3 | Converted code no longer raises C# warnings CS0649, CS8778 or CS0108. |

### Code that reads closer to Go

| Merge | Change |
|---|---|
| 29aa53015f | A function with `defer` opens its frame on the signature line, and each lowered `defer` carries the Go statement as a comment. |
| e35b87f835 | `var c, python, java bool` is one C# declaration. |
| fb2526882a, 356c633636 | `for v := range seq` over an iterator function is a direct call of the iterator with the loop body as its `yield`, as Go's compiler lowers it, where it ran the iterator on a second stack; a loop body that defers, parks, recovers or leaves by a non-local jump keeps the earlier form. |
| 8d1c616466 | golib's internal helpers are called as `builtin.<name>`, so a Go declaration with the same name (`tmpstring`, `len`) cannot capture the converter's own call. |

### cgo

| Merge | Change |
|---|---|
| 299d32d798 | C functions and variables a cgo preamble defines are compiled into a side-built library and called. A package's `#cgo` flags are held to the go command's allowed list, and on Windows the side library loads none of its dependents from the current directory. |
| ca3af91e62 | A package's own `.c` and `.s` files are compiled; warning `GO2CS2017` names the files the go command links and the conversion does not. |
| f72cb41c75 | On Windows, a bound C library's dependents are never loaded from the current directory or `PATH`. |
| 412d698677 | An `//export`ed Go function can be called back from C on the same thread. |
| ca855400f3 | `C.x` and `&C.x` read and write a C global variable in place. |
| ee5f90adc4, 6e69ce74ac | `-cgo` combines with `-tests` for one package; the new option `-cgo-removals-dry-run`; a Go struct viewed as a C struct crosses as an image. |
| cb868cba55, bddb992e0c, d229e5d09f, 1eb5b3e0cb, 15ae6a7535, 43bc309020 | More of C's memory crosses: a Go pointer as `void*`, `char**` out-parameters, values pinned with `runtime.Pinner`, arrays of C pointers, C structs holding pointer words, elements of Go slices of C structs, `void *` struct members. |
| f5862b0ac1, 92d334becb, 5c0f578b22 | github.com/mattn/go-sqlite3 converts and compiles, with an undefined C name refused at conversion on every target; `-tests` builds a cgo package's test host. |
| 9a48dbc8cb | A cgo package's NuGet pack includes `osx-arm64`. |

### Windows and Native AOT

| Merge | Change |
|---|---|
| 4385f03f0c | A windows/amd64 system call goes through Go's calling shape: a float result is returned, up to 42 arguments pass, Control Flow Guard checks the target, and a call block that is not on the thread's stack is refused. |
| 23be375b13, 9a55ccbd4f | `syscall.NewCallback` binds callbacks of 0 to 16 arguments, also under Native AOT. |
| 787d62cafa | A program that handles `SIGTERM` gets Windows' grace period on console close, logoff or shutdown, and the signal is delivered. |
| 3d7aa8fbf1 | A Native AOT publish turns identical-method folding off by default: it publishes several times faster, and the executable is larger. `IlcFoldIdenticalMethodBodies=true` restores it. |
| d093136bab | A Native AOT publish writes no native debug symbols by default; `NativeDebugSymbols=true` restores them. |
| eb88fc75e0 | An assertion to a func type trims cleanly under Native AOT. |
| a226d2683b | `append` and reslicing take an in-place fast path. |

### Goroutines on a pool of threads (M:N, experimental)

| Merge | Change |
|---|---|
| 22884b0d6e | The opt-in (`GoTwinsFor`) ships in go.lib's build files, so it works for a program converted anywhere. |
| 05bf73402a | The standard-library packages are built with their twins. |
| 30e537ff41 | The scheduler adds threads for a wait it cannot see, up to a ceiling set with `debug.SetMaxThreads` or `GO2CS_MN_MAXTHREADS`; hand-written C# that blocks in native code says so with `GoNativeCall`. |
| 639adf1cda | Each carrier thread reserves 1 GiB of stack, or what `GO2CS_GOROUTINE_STACK` says. |

### Platforms and the go2cs tool

| Merge | Change |
|---|---|
| 794356390d, 195544727e, 00e05ac55a | On Apple silicon the packages carry the `darwin/arm64` standard library, `-platforms darwin/arm64` is a conversion target, and the validated macOS rows were read again on that build. |
| 68d912305a, d1ae0957bc | A `-recurse` output root and a single-package conversion record their target platform, so they build the right standard library on Linux and macOS. |
| 04f29bcb20 | A standard library built for one operating system and run on another prints its warning before the fatal error. |
| 3eeac4987d, f36e08fd2f | A root staged by `deploy-core`, and `-recurse` run inside one, build. |
| 8e0b1bab73 | A go2cs built from source between releases reports a development version of the next release, and its `-recurse=nuget` refuses by name. |
| 1da6aaf25d | A conversion of a package with several files no longer crashes at random with a concurrent map write. |
| 3be8222d62 | A process that converts many packages no longer grows without bound. |
| 7d8af59808, 4126d7073c, 6fbae1bc37, f5ff7330a3 | A `-tests` host refuses `dotnet test` by name and builds by hand or in an IDE; a module's test host finds its module root; a host launched through a Windows short path starts; a run warns when Go's side cannot write its input directory. |
| a82699d6e7 | `GO2CS_CHECK_STRING_WRITES` is an opt-in check that panics when a program writes into a string's bytes. |
| 3063d7e7cc | `unsafe` views of a string's or a slice's bytes convert, and a conversion to an alias of `unsafe.Pointer` keeps its storage alive. |
| f1046a6dc7 | go.lib ships a NOTICE for the parts derived from Go. |

### Breaks

| Merge | Change |
|---|---|
| 58124df9a9, cb6def82a2 | A Go variadic parameter is `go.variadic<T>`, not `System.Span<T>`; `f(s...)` hands the callee the caller's slice, so its writes are kept. |
| *the 1.26.12.1 refresh* | The release ships as 1.26.12.1, built from Go 1.26.12, Go's December 2026 security release, so the break floor is 1.26.12.1. |
| d62a18c559 | A defined func type is a delegate of its own. |
| beec1e9f99 | A major-version package keeps its version in its namespace: `math/rand/v2` is `rand_package` in `go.math.rand.v2`. |
| fb2526882a | `net/http/httptest`'s `ResponseRecorder.Result` loses its `ref` form. |
| *C1's cast-store seat (claude/c1-unsafe-cast-store)* | `sync/atomic`'s `LoadPointer<T>(ж<ж<T>>)` returns `unsafe.Pointer`, where it returned `ж<T>`. |
| *SF1-NOTE1 (claude/g-sf1-note1-defgen)* | A promoted method Go hides behind a field of the same name is no longer generated: `internal/abi`'s `ArrayType`, `ChanType`, `MapType`, `PtrType` and `SliceType` lose `Elem`, `Len` and `Key`. Call through the embed (`x.Type.Elem()`). |
| 9b71871b51 | A converted Go `internal` or vendored package's assembly records its root, and warning `GO2CS0022` names hand-written C# that uses one of its types from outside it. |
| 11f0a5dde1, c7cba87148, 528c057cfa, 067cccd25e, b297ccaa5e, 93ba8fd1a3, b84fd81611 | The named-wrapper members, `Δrecord`, the `Δ` names, the numeric caster, `@new<T>()`, `text/template`'s accessors and the registry `Key`, each described in *Upgrading* above. |
