# Go feature support

Most of Go converts and behaves as it does in Go: slices, maps, pointers, closures, `defer`, interfaces,
generics, goroutines, channels and `select`, reflection, and the whole standard library, which is
validated against Go's own tests. The tables below go feature by feature. Each note links to how the
feature maps to C#, to a working example from the behavioral test suite, or, for a feature with limits,
to the page that describes them.

| Symbol | Meaning |
|---|---|
| <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Supported: converts and behaves as in Go. |
| <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Supported with limits: the note says which. |
| <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | Not supported yet. |

An *example* link opens a behavioral test: a Go program, its converted C#, and the output both must
print. [Limitations](Limitations.md) and [Known issues](KnownIssues.md) have the detail behind every
entry that is supported with limits or not supported yet.

<!-- 2026-11-23 .5 docs pass (P1), UX-17, at master 97cca467a2: the final accuracy pass the note below asked for.
     1.26.11.1 shipped both rows as written, so they no longer describe an assumed state. Re-read at 97cca467a2:
     linux/arm64 ships and is validated, and its throwing members are still those KnownIssues.md lists (no change
     since nuget-1.26.11.1 touches internal/cpu, vendor/golang.org/x/sys/cpu or the runtime's arm64 stubs beyond
     regenerations); windows/arm64 still builds with GO2CS3004 and runs the Windows build
     (src/core/golib/buildTransitive/go.lib.targets, GoRefuseUnshippedRid); darwin/arm64 still uses the amd64
     build of the standard library (KnownIssues.md, "On Apple silicon"). No row text changed.
     Superseded note, kept: Assumed release state: the linux/arm64 and windows/arm64 rows describe the state planned for the
     next release and get a final accuracy pass before it ships. Grounding: linux/arm64,
     docs/phase4/DESIGN-linux-arm64-flavour.md; windows/arm64, docs/KnownIssues.md (GO2CS3004). Internal records stay
     unlinked from published pages.
     2026-11-29 (visitor docs fixes): the two cgo rows now describe master and say where 1.26.11.1 differs. Master
     adds own C compiled into a side library (Phases 4 and 4b), C globals of scalar or struct type, callbacks through
     a function pointer (Phase 5) and a void * into Go memory holding no Go pointers (seat 1b); the release has none of
     them (docs/phase4/DESIGN-cgo-phase3-marshaling.md 20.1, 20.8 and 21.9; nuget-1.26.11.1 Limitations.md "What
     converts"). On release day the "On the master branch" and "In go2cs 1.26.11.1" clauses flip to present tense.
     Superseded note, kept: The two cgo rows are NOT assumed: 2026-11-14 (H, the release-notes audit's item for H), they describe the release
     tip, where cgo Phase 2 and Phase 3 increment 3.1 have landed (43ac9e33fa, batch 305). Grounding:
     docs/Limitations.md's cgo items; docs/phase4/DESIGN-cgo-phase2-pinvoke.md section 11.22 (the G1 gate, hosted on
     linux/amd64, darwin/amd64, darwin/arm64, windows/amd64); docs/phase4/DESIGN-cgo-phase3-marshaling.md section 16 and
     the hosted cgo-e2e legs 43638330006, 43638338397 and 43638346986 (the same four targets, 50 of 50 arms). -->

<div class="feature-matrix" markdown="1">

## Types and values

| Feature | Status | Notes |
|---|---|---|
| Booleans, integers, floating point | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `int` and `uint` are platform-width; integer overflow wraps and division by zero panics, as in Go. [How](ConversionStrategies.md#integer-types-and-arithmetic) · [example](../src/tests/Behavioral/DivideByZeroPanic/) |
| Complex numbers | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `complex64`, `complex128`, `real`, `imag`; `math/cmplx` passes Go's tests. [Example](../src/tests/Behavioral/ComplexFormat/) |
| Strings and runes | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | UTF-8 bytes, as in Go: indexing reads bytes, `range` decodes runes. [How](ConversionStrategies.md#strings-string-and-sstring) · [example](../src/tests/Behavioral/StringByteSemantics/) |
| Constants, untyped constants, `iota` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Exact constant arithmetic, and Go's literal spelling kept in the output. [How](ConversionStrategies.md#constant-values) · [example](../src/tests/Behavioral/IotaEnum/) |
| Arrays | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Value semantics: assigning or passing an array copies it. [How](ConversionStrategies.md#slices-and-arrays) · [example](../src/tests/Behavioral/ArrayPassByValue/) |
| Slices | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Shared backing arrays, `append` growth, three-index slices, nil versus empty. At most about 2.1 billion elements ([Known issues](KnownIssues.md#slice-element-ceiling)). [How](ConversionStrategies.md#slices-and-arrays) · [example](../src/tests/Behavioral/SliceAliasing/) |
| Maps | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Nil-map reads, comma-ok, `delete`, `clear`, randomized iteration order. [How](ConversionStrategies.md#maps) · [example](../src/tests/Behavioral/NilMapOperations/) |
| Structs | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Value types, `==` comparison, anonymous structs, and tags that `reflect` reads. [How](ConversionStrategies.md#struct-types) · [example](../src/tests/Behavioral/AnonymousStructs/) |
| Pointers | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `&x`, `new`, pointers to fields, elements and pointers; a local whose address escapes moves to the heap. [How](ConversionStrategies.md#pointers) · [example](../src/tests/Behavioral/PointerToPointer/) |
| `nil` and zero values | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Every type's zero value, and a typed nil pointer inside an interface. [How](ConversionStrategies.md#nil-and-zero-values) · [example](../src/tests/Behavioral/TypedNilInterface/) |
| Defined (named) types | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Conversions and constant contexts as in Go. [How](ConversionStrategies.md#named-numeric-types-and-constant-contexts) · [example](../src/tests/Behavioral/NamedNumericConversion/) |
| Type aliases | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Including exported aliases used from another package. [How](ConversionStrategies.md#type-aliasing) |
| Shifts | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Go's rules, including the panic on a negative count. One rare form, an untyped-constant left shift typed by a named integer, wraps an oversized count ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). [Example](../src/tests/Behavioral/GoShiftSemantics/) |
| The address of another package's variable | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | The variable itself. For one that the other package pulls with a two-argument `//go:linkname` it points at a copy ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). |

## Functions and control flow

| Feature | Status | Notes |
|---|---|---|
| Multiple results and comma-ok forms | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Results become C# tuples, evaluated in Go's order. [How](ConversionStrategies.md#multi-result-values-and-comma-ok-forms) · [example](../src/tests/Behavioral/MultiValueReturnOrder/) |
| Named results | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Including results that a deferred closure reads and changes. [Example](../src/tests/Behavioral/NamedReturnDefer/) |
| Function values and closures | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Closures share captured variables, as in Go. [How](ConversionStrategies.md#function-values-and-closures) · [example](../src/tests/Behavioral/VariableCapture/) |
| Method values and method expressions | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `f := v.M` and `T.M`. [Example](../src/tests/Behavioral/MethodSelector/) · [example](../src/tests/Behavioral/MethodExpression/) |
| `defer` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Last in, first out, with arguments evaluated at the `defer` statement. [How](ConversionStrategies.md#defer--panic--recover) · [example](../src/tests/Behavioral/DeferCallOrder/) |
| `init` functions and package initialization order | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Go's dependency order, across files. [How](ConversionStrategies.md#package-level-variable-initialization-order) · [example](../src/tests/Behavioral/MultiFileInitOrder/) |
| `if`, `for`, `switch`, `fallthrough` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [How](ConversionStrategies.md#expression-switch-statements) · [example](../src/tests/Behavioral/SwitchFallthroughDefault/) |
| `for` loop variables per iteration | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Each iteration gets its own variable, as in Go. [Example](../src/tests/Behavioral/ForLoopPerIterationVars/) |
| `range` over slices, arrays, strings, maps, channels and integers | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [How](ConversionStrategies.md#loops-range-and-labels) · [example](../src/tests/Behavioral/RangeStatements/) · [integers](../src/tests/Behavioral/RangeOverIntegerTypes/) |
| `range` over functions, and `iter` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Range-over-func loops and `iter.Pull`; package `iter` passes Go's tests. [How](ConversionStrategies.md#loops-range-and-labels) · [example](../src/tests/Behavioral/IterPullRendezvous/) |
| Labels, labeled `break`/`continue`, `goto` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [How](ConversionStrategies-Reference/labels-and-loop-variables.md) · [example](../src/tests/Behavioral/LabeledEmptyStmt/) |
| Built-in functions | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `append`, `copy`, `len`, `cap`, `make`, `new`, `delete`, `close`, `clear`, `min`, `max` and the rest. [How](ConversionStrategies.md#built-in-functions) · [example](../src/tests/Behavioral/MinMaxBuiltin/) |
| Variadic functions | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `f(s...)` passes the caller's slice itself, as Go does: the function's writes, appends within capacity and kept references reach `s`. [Example](../src/tests/Behavioral/VariadicSpreadShares/) |
| `panic` and `recover` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Go panics and run-time errors (nil dereference, index out of range, divide by zero) recover as in Go. Other .NET exceptions run the deferred calls but `recover()` returns nil ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). [Example](../src/tests/Behavioral/PanicRecover/) |

## Methods and interfaces

| Feature | Status | Notes |
|---|---|---|
| Methods on any defined type | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Receiver methods become C# extension methods. [How](ConversionStrategies.md#functions-and-methods) · [example](../src/tests/Behavioral/ReceiverPointerValue/) |
| Pointer and value receivers | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Go's automatic `&` and `*` at the call site. [How](ConversionStrategies.md#implicit-pointer-dereferencing) · [example](../src/tests/Behavioral/ValueReceiverPointerMethodCall/) |
| Methods on a nil receiver | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [Example](../src/tests/Behavioral/NilReceiverMethods/) |
| Interfaces, satisfied structurally | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | No `implements` needed: source generators build the C# glue. One shape is refused by name: another package's unexported interface method met only through an interface in a field that package does not export (`GO2CS2016`, [known issue](KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)). [How](ConversionStrategies.md#interfaces) · [example](../src/tests/Behavioral/InterfaceImplementation/) |
| Embedded and anonymous interfaces | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [Example](../src/tests/Behavioral/InterfaceInheritance/) · [anonymous](../src/tests/Behavioral/AnonymousInterfaces/) |
| Empty interface (`any`) | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Including `any` as a map key. [How](ConversionStrategies.md#empty-interface-any) · [example](../src/tests/Behavioral/AnyKeyMap/) |
| Interface comparison | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `==` on interface values compares dynamic type and value. [Example](../src/tests/Behavioral/InterfaceEqualityTyped/) |
| Struct embedding and promotion | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Promoted fields and methods, through pointers, across several levels and packages. A promoted unexported method of another package that satisfies that package's interface is refused where it comes from an interface in a field that package does not export (`GO2CS2016`, [known issue](KnownIssues.md#another-packages-unexported-interface-method-met-through-an-embedded-struct-is-refused)). [How](ConversionStrategies.md#struct-type-embedding) · [example](../src/tests/Behavioral/StructPromotion/) |
| Type assertions | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Both the panicking form and comma-ok. [Example](../src/tests/Behavioral/TypeAssert/) |
| Type switches | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [How](ConversionStrategies.md#type-switch-statements) · [example](../src/tests/Behavioral/TypeSwitch/) |

## Generics

| Feature | Status | Notes |
|---|---|---|
| Generic functions | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [How](ConversionStrategies.md#generics) · [example](../src/tests/Behavioral/GenericFuncDecl/) |
| Generic types and their methods | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [Example](../src/tests/Behavioral/GenericTypeDecl/) |
| Constraints and type sets | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Unions, `~T`, `comparable`, and constraints with methods. [How](ConversionStrategies-Reference/generic-constraints.md) · [example](../src/tests/Behavioral/Constraints/) |
| Type inference | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [Example](../src/tests/Behavioral/TypeInference/) |
| Generic type aliases | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Converted, except an alias whose target is an anonymous struct or interface ([Limitations](Limitations.md#what-wont-make-the-trip)). [Example](../src/tests/Behavioral/GenericTypeAlias/) |
| A pointer element under a self-referential constraint whose methods return a collection of the element and a type constrained the same way | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | `Walk[*Node]` under `Walk[N Tree[N]]` with `Children() []N` and `Forest() *Forest[N]` (`Forest[N Tree[N]]`) is refused with `GO2CS2002`; without `Forest` it converts, and the same code over a value element converts ([Limitations](Limitations.md#what-wont-make-the-trip)). Two related pointer-element shapes are refused as `GO2CS2005` and `GO2CS2006` ([diagnostic codes](DiagnosticCodes.md)). |
| A generic function whose method-set constraint needs a shape witness the converter cannot place yet | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | A func type handed to another package's generic function that takes a witness is refused with `GO2CS2013`, naming each site; other values and pointers from another package convert ([Limitations](Limitations.md#what-wont-make-the-trip)). |
| A pointer type parameter beside methods (`func F[T any, PT interface{ *T; M() }]`) | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Converted: `PT` becomes the pointer itself, and its methods are called through a shape witness, whether the constraint is written inline or named. The few uses that are refused are named at the site with `GO2CS2013` or `GO2CS2005` ([Known issues](KnownIssues.md#three-uses-of-the-pointer-method-constraint-idiom-are-refused)). [How](ConversionStrategies-Reference/generic-constraints.md#the-pointer-method-idiom-t-any-pt-interface-t-m--erases-pt-and-calls-its-methods-through-a-shape-witness) |

## Concurrency

| Feature | Status | Notes |
|---|---|---|
| Channels, buffered and unbuffered | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [How](ConversionStrategies.md#channels-and-select) · [example](../src/tests/Behavioral/ChannelRendezvous/) · [buffered](../src/tests/Behavioral/ChannelCapLen/) |
| `close`, and closed channels | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Receive from a closed channel, panic on send, and blocked goroutines woken. [Example](../src/tests/Behavioral/ChannelReceiveFromClosed/) · [send](../src/tests/Behavioral/ChannelSendToClosed/) |
| Nil channels | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Block forever, and drop out of a `select`. [Example](../src/tests/Behavioral/NilChannelInSelect/) |
| `select` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | With `default`, and a random choice among ready cases. [Example](../src/tests/Behavioral/SelectStatement/) · [fairness](../src/tests/Behavioral/SelectRandomFairness/) |
| `sync`, `sync/atomic` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Built on .NET primitives; both packages pass Go's tests. [Example](../src/tests/Behavioral/AtomicValues/) |
| `context`, timers and tickers | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `context` passes Go's tests. [Example](../src/tests/Behavioral/SyncTimerChannel/) |
| `runtime.Gosched`, `Goexit`, `LockOSThread` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | [Example](../src/tests/Behavioral/GoexitDefers/) |
| `testing/synctest` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Passes Go's tests ([roster](ValidatedTestPackages.md)). |
| Goroutines | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Go's semantics, on real threads by default. Each live goroutine then holds an operating-system thread, so thousands at once are fine and hundreds of thousands are not; macOS and Linux each cap the count lower ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go), [Known issues](KnownIssues.md)). [How](ConversionStrategies.md#goroutines) · [example](../src/tests/Behavioral/GoCallVariations/) · [async twins](AsyncTwins.md) |
| Goroutine stacks | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Stacks do not grow: each goroutine reserves a large fixed stack, and recursion past it ends the process ([Tuning](Tuning.md#goroutine-stacks)). |
| `runtime.GOMAXPROCS` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Read and set; with the default threads it does not limit parallelism: `GOMAXPROCS(1)` does not run goroutines one at a time ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). With async twins and `GO2CS_MN=1` it sets how many goroutines run at once, as in Go ([Async twins](AsyncTwins.md)). |
| Deadlock detection | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Go's `all goroutines are asleep` report appears when every goroutine waits on a channel, a `select`, a `WaitGroup`, a `Cond` or an `RWMutex` and no timer is pending. Only nil-channel and `select {}` waits print their frames; a deadlock through a `sync.Mutex`, or in a cgo program, hangs. `GO2CS_DEADLOCK=0` turns it off ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). |
| The race detector (`-race`) | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | Validation runs without it ([Limitations](Limitations.md#what-validated-means-and-what-it-doesnt)); converted code has no race detector. |

## Memory and runtime

| Feature | Status | Notes |
|---|---|---|
| `unsafe.Sizeof`, `Alignof`, `Offsetof` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Fold to Go's numbers. [Example](../src/tests/Behavioral/UnsafeOperations/) |
| `reflect` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `encoding/json` and `text/template` pass Go's tests on it; `StructOf`, `MakeFunc` and the rest. [How](ConversionStrategies.md#reflection-reflect) · [example](../src/tests/Behavioral/ReflectStructOf/) |
| `runtime.Caller`, `Callers`, `FuncForPC` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Go file and line, read from the program's debug symbols. Optimized code can report an earlier line of the calling function: [known issue](KnownIssues.md#in-optimized-code-runtimecaller-can-report-an-earlier-line-of-the-calling-function). [Example](../src/tests/Behavioral/RuntimeCallerFrames/) · [FuncForPC](../src/tests/Behavioral/FuncForPCName/) |
| Garbage collection | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | .NET's collector. `GOGC` and `GOMEMLIMIT` are read and reported, but the collector does not follow them ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). |
| Finalizers, `runtime.AddCleanup`, `weak` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Run on .NET object lifetime: an object may not be collectable until the function that dropped it returns. [Example](../src/tests/Behavioral/SetFinalizerBridge/) |
| `unsafe.Pointer` and `uintptr` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Work over plain data. A pointer to anything .NET's collector tracks (a string, slice, map, interface or pointer inside) gets a stand-in number, so tricks such as a hand-built slice header do not convert. [How](ConversionStrategies.md#unsafepointer-and-uintptr) · [example](../src/tests/Behavioral/UnsafePointerReinterpret/) |
| `unsafe.Slice`, `unsafe.String` and friends | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Work, and a slice of one number type laid over another's storage shares it, as in Go. A write through `unsafe.StringData`'s pointer into a string literal reaches every equal string ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). [Example](../src/tests/Behavioral/UnsafeSliceDataAliasing/) |
| `reflect` under Native AOT | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | A type built at run time (`StructOf`) needs the JIT, and a few shapes no compiled code names are refused by name, as a panic `recover` can catch ([FAQ](FAQ.md#does-it-work-with-native-aot)). [Example](../src/tests/Behavioral/AotReflectGaps/) |
| Panic output and exit status | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Go's panic lines and exit status 2. The traceback is sometimes shorter than Go's ([Limitations](Limitations.md#what-converts-but-doesnt-behave-exactly-like-go)). [Example](../src/tests/Behavioral/GoroutinePanicExitCode/) |
| Goroutine dumps (`runtime.Stack` for all goroutines) | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Lists every goroutine and what it waits on, with frames for the calling goroutine only. |
| Profiling | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Heap and allocation profiles and `runtime/trace` annotations work; a CPU profile has no samples, so profile with .NET's tools. [Example](../src/tests/Behavioral/MemProfileAllocFrames/) · [trace](../src/tests/Behavioral/TraceUserAnnotations/) |
| `debug.ReadBuildInfo` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | The module, its dependencies and the main build settings; no compiler, build-mode or `vcs.*` settings. [Example](../src/tests/Behavioral/BuildInfoSettings/) |

## Packages, build and tests

| Feature | Status | Notes |
|---|---|---|
| Packages and imports | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Each package becomes a namespace and its own assembly. [How](ConversionStrategies.md#package-conversion) · [example](../src/tests/Behavioral/CrossPkgUser/) |
| `internal` packages | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Converted like any package; the standard library's are. |
| Modules and third-party dependencies | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `-recurse=nuget` converts a module and everything it imports ([walkthrough](ConvertingAModule.md)). Some dependencies need a build tag ([Limitations](Limitations.md#third-party-modules-where-they-trip-today)). |
| Build tags, `GOOS`, `GOARCH` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Files are selected as Go selects them; one conversion targets one operating system. [Example](../src/tests/Behavioral/FileNameBuildConstraints/) |
| `//go:embed` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | `string`, `[]byte` and `embed.FS`. [Example](../src/tests/Behavioral/EmbedDirectiveForms/) |
| The Go language version | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Code must build with the Go release go2cs tracks ([Requirements](DotnetTool.md#requirements)); a newer one is refused by name. |
| Go's standard library | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Converted in full and validated against Go's own tests, package by package ([roster](ValidatedTestPackages.md)). |
| `Test` functions, through `-tests` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | Converts a package's tests, runs them, and compares each verdict with `go test` ([how](BuildingGo2cs.md#validate-a-converted-test-suite)). |
| `//go:linkname` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | A link to a function or variable with a C# body forwards to it; any other converts to a stub that fails when called. [How](ConversionStrategies.md#functions-without-a-go-body) · [example](../src/tests/Behavioral/LinknameVarPull/) |
| Native AOT, trimming, ReadyToRun | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | All work. A Native AOT publish is slow and large ([FAQ](FAQ.md#does-it-work-with-native-aot)). |
| Examples, benchmarks and fuzz targets | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | Not run yet ([Roadmap](Roadmap.md#phase-4d-examples-fuzz-seed-corpora-and-benchmarks)). |

## Platforms

| Target | Status | Notes |
|---|---|---|
| `windows/amd64` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | The standard library is validated here. |
| `linux/amd64` | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | glibc, validated here. Ubuntu's own .NET package has a [known issue](KnownIssues.md#ubuntus-packaged-net-10-can-end-a-converted-program-early). |
| `darwin/amd64`, `darwin/arm64` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Packages ship for both chips, and the standard library is validated on both ([roster](ValidatedTestPackages.md)). On Apple silicon the packages carry the `arm64` build of the standard library, a few of whose members throw when called ([Known issues](KnownIssues.md#on-linux-arm64-15-standard-library-members-throw-when-called)); through 1.26.11.1 it was the `amd64` build ([Known issues](KnownIssues.md#on-apple-silicon-runtimegoarch-reports-amd64)). |
| `linux/arm64` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | glibc, validated here. A few standard-library members throw when called ([Known issues](KnownIssues.md#on-linux-arm64-15-standard-library-members-throw-when-called)). [Platforms](Roadmap.md#platforms) |
| `windows/arm64` | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Runs with the `windows/amd64` build of the packages. Go's own tests are read there for 238 of 239 packages; `runtime` is open ([roster](ValidatedTestPackages.md)). cgo works with the release after 1.26.12.2. Native AOT is for [small programs](KnownIssues.md#on-arm64-a-native-aot-program-with-more-than-128-mb-of-code-does-not-link-or-stops-at-its-start). [Platforms](Roadmap.md#platforms) |
| Other targets (`wasm`, the BSDs, 32-bit) | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | [Platforms](Roadmap.md#platforms) |

## Interop

| Feature | Status | Notes |
|---|---|---|
| Calling converted Go from C# | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | A converted package is an ordinary .NET library ([Consuming converted Go](ConsumingGoFromCSharp.md)). [Example](../src/tests/CSharpConsumer/) |
| System calls | <img src="assets/img/status-supported.svg" width="18" height="18" alt="Supported" title="Supported"> | The `syscall` package on Windows, Linux and macOS, including `syscall.NewCallback` on Windows. [Example](../src/tests/Behavioral/LinuxSpawnBasics/) · [callback](../src/tests/Behavioral/WindowsNewCallback/) |
| cgo: calling C functions | <img src="assets/img/status-limits.svg" width="18" height="18" alt="Supported with limits" title="Supported with limits"> | Under `go2cs -cgo`, a package that calls C library functions converts and compiles, and loads its C library at run time. C types, typedefs and constants arrive through a `C` pseudo-package. Structs pass by value or by pointer. `C.CString`, `C.GoString`, `C.GoBytes`, `C.malloc`, `C.free`, a `void *` into C memory, and `defer C.f(…)` convert. Since 1.26.12.1, a `void *` into Go memory that holds no Go pointers converts too; C a package defines itself, in its preamble or its own C files, is compiled into a side library beside the bindings; C variables of a scalar or struct type are read and written in place; and C can call an `//export` back through a function pointer Go handed it ([Limitations](Limitations.md#cgo)). Measured on linux/amd64, darwin/amd64, darwin/arm64 and windows/amd64 ([Roadmap](Roadmap.md#cgo)). |
| Calling .NET from Go source | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | The road runs one way: Go source cannot name a .NET API ([Limitations](Limitations.md#reading-and-debugging-the-output)). |
| cgo: unions, C++ and other languages, foreign-thread callbacks | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | Unions, flexible array members, a C variable of an array, pointer or union type, a package's own C++, Objective-C or Fortran files, an `//export` C calls by name or on a thread the C library made, and a pointer into Go memory that holds Go pointers. Each is refused by name ([Limitations](Limitations.md#cgo), [Roadmap](Roadmap.md#cgo)). In go2cs 1.26.11.1, C a package defines itself, C variables, callbacks into Go and a `void *` into Go memory are refused too. |
| Hand-written assembly (`.s` files) | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | Not translated: such a function converts to a stub that fails when called. Many libraries have a pure-Go build tag ([Limitations](Limitations.md#what-wont-make-the-trip)). The standard library uses Go's portable code and hand-written C# instead ([how](ConversionStrategies.md#the-standard-library-reproduces-go--tags-purego)). |
| `plugin` | <img src="assets/img/status-not-yet.svg" width="18" height="18" alt="Not supported yet" title="Not supported yet"> | `plugin.Open` returns `plugin: not implemented`, as in a Go build without cgo. |

</div>
