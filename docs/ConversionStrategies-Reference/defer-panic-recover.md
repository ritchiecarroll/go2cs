# Defer / Panic / Recover

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#defer--panic--recover)

## A function that defers or recovers emits its body INLINE, inside a frame

A Go function is a stack frame: it registers `defer` records in its own frame and runs them on the
way out, whatever the way out is. The converted C# says the same thing with statements — the body is
emitted **inline** in the method, wrapped in `try`/`catch`/`finally`, beside a `GoFrame` local that
holds this call's defer list and nothing else:

<!-- source: src/tests/Behavioral/DeferSimple/DeferSimple.cs:7-11 -->
```csharp
internal static void main() { GoFrame ᒐ = default; try {
    fmt.Println("Open file");
    defer(() => fmt.Println("Close file"), ref ᒐ);
    fmt.Println("Write data to file");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
```

Each part does one of the three things Go's runtime does for free:

- the **`catch`** parks a panic — an explicit `panic()` or a .NET exception that maps to a Go runtime
  panic — where `recover()` can read it. The filter is the single adoption point that also snapshots
  the panic's origin, so a non-panic exception (and `GoexitException`, deliberately) fails it and
  propagates unchanged;
- the **`finally`** drains the deferred calls, which is Go's guarantee that they run on *every* exit
  path — normal return, panic, `runtime.Goexit`, or a mapped runtime fault. They run **after** the
  panic has been parked, which is exactly what lets a deferred call recover the panic raised by the
  body it was registered in;
- the **frame** is the defer list. It is a struct local (GO2CS0016 refuses a copy), so it lives in the method's own stack frame,
  the JIT can enregister its four inline slots, and the machinery allocates **nothing**.

`GoFrame.Run()` is the whole of the ordering contract: LIFO drain, the `HandledPanic` save/restore
that keeps a traceback honest for the length of the deferred sequence, the re-panic origin
inheritance behind Go's `defer func(){ panic(recover()) }()` idiom, and the final re-throw of a panic
no deferred call recovered.

Guards: `DeferSimple`, `DeferCallOrder`, `DeferClosure`, `PanicRecover`, `GoexitDefers`,
`DeferFrameScopes`, and golib's `GoFrameTests` (which A/B every scenario against the machinery this
replaced).

## Why the body is not a lambda

The obvious alternative models the same three things as an *object* that owns the body — a
`func((defer, recover) => …)` execution context supplying a catch, a finally and a `Stack<Action>`.
Owning the body forces the body to be a delegate; a delegate forces a display class for everything
the body touches; and a display class forces a generic ladder for everything a delegate *cannot*
capture (a `ref` local, a `Span`). The frame form needs none of it, and avoids two things beyond the
machinery:

- **a capture-semantics divergence class, by construction.** A body-owning lambda closes over
  variables the Go original never closed over; an inline body closes over nothing at all, and only
  the deferred closures capture — exactly as Go's deferred closures do.
- **the ref-parameter ladder.** A variadic deferring function would have to thread its `params Span`
  through the wrapper, because a lambda cannot capture one. An inline body has no parameters to
  thread, so it simply uses the one it has (`GenericVariadicFunc`, `VariadicPointerParam`).

Counted with `GC.GetAllocatedBytesForCurrentThread` in a Release build, the frame allocates
**nothing** with no defers and **nothing** with one or two whose targets are cached static method groups;
for the two-capturing-defer shape of `internal/poll.FD.Write` the only allocation is the
display class and delegate of each defer that genuinely closes over something. The body-owning
alternative allocates in all three shapes. These are allocations the emitted C# makes, so they do not
depend on the operating system.
<!-- The full as-built record of the frame's design lives in
     [`phase4/DESIGN-closure-emission.md`](../phase4/DESIGN-closure-emission.md) (internal record, unlinked 2026-10-26, OQ-1). -->
<!-- measured at the design (platform not recorded): frame 0 B / 0 B / 192 B; body-owning alternative 160 B / 248 B / 440 B. -->

## The named-result form: results outside the try, exits through a label

`func f() (r int) { defer func(){ r++ }(); return 1 }` returns **2** in Go: the deferred call runs
after the result parameter is assigned and before the caller sees it. A C# `finally` cannot change a
value the `return` has already evaluated, so the results are declared **before** the `try` and read
back **after** the `finally`, and every exit inside the `try` leaves through a `goto` — which runs the
`finally` exactly as a `return` would, without freezing a result the deferred calls may still change:

<!-- source: src/tests/Behavioral/NamedReturnDefer/main.cs:42-51 -->
```csharp
internal static (nint @out, @string label) compute(nint x) { nint @out = default; @string label = default; GoFrame ᒐ = default; try {
    defer([GoFunc("compute.func1")] () => {
        @out += 1000;
    }, ref ᒐ);
    if (x < 0) {
        (@out, label) = (-1, "neg");
        goto ᒐdone;
    }
    (@out, label) = (@double(x), fmt.Sprintf("v=%d"u8, x));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (@out, label); }
```

The label is emitted only when something jumps to it — a body that simply falls off the end of the
`try` reaches the return anyway. A heap-box-backed named result keeps the split it already had: the
box is declared outside the `try` and the value alias re-derived inside it, because the deferred
closures are still lambdas and a lambda cannot capture a `ref` local.

Guards: `NamedReturnDefer`, `NamedResultDeferCapture`, `DeferFrameScopes` (which exits from inside a
loop, a switch arm and an `if`).

## The catch arm returns Go's zero results

For a value-returning function whose results are unnamed, the catch arm ends with `return default;`.
A panic a deferred call **recovered** leaves the function returning the zero results, which is Go's
rule; one **no** deferred call recovered never reaches that return at all, because `Run()` re-throws
it from the `finally` and a throw from a `finally` overrides a pending return. It is also what keeps
the method's endpoint unreachable, so nothing is needed after the `try` statement.

## `recover()` is a static call, not a parameter

`recover()` resolves to `builtin.recover()`, which reads a thread-local slot: the panic the deferred
sequence now running on the thread is handling, which `GoFrame.Run` sets from the panic the emitted
`catch` parked (`GoFrame.Capture`). That it resolves **statically** is not an
optimization — it is the load-bearing fact of the whole design: a deferred closure can therefore
recover without holding any handle on the frame that registered it, which is what allows the frame to
be a `ref struct` in the first place.

One consequence: `recover` is a Go *predeclared identifier*, not a keyword, so a package may declare
its own — `text/template/parse` has `func (t *Tree) recover(errp *error)`. Inside that package's
class the extension method wins over the `using static go.builtin` import, so such a package emits
its built-in calls qualified as `builtin.recover()`, exactly like every other shadowed built-in, and the
[direct-call forms](#only-the-function-the-defer-calls-directly-recovers) the same way
(`builtin.recover(calledByDefer)`).

## `defer` registration: the arity ladder, and no bang

Go evaluates a deferred call's ARGUMENTS at the `defer` statement and runs the call later, so every
argument is captured at registration, except a constant, which renders inside the thunk's call
([below](#a-gos-or-defers-constant-argument-renders-inside-the-thunks-call)). `defer` is an arity ladder of generic rungs (`Action` and a
result-discarding `Func` twin per arity, 1 through 16, plus a nullary rung) whose last required
parameter is `ref GoFrame` — the frame to register into (an optional `recovers` flag follows it; see
[below](#only-the-function-the-defer-calls-directly-recovers)):

<!-- illustration: not converter output -->
```csharp
defer(Ꮡfd.writeUnlock, ref ᒐ);                      //  Go: defer fd.writeUnlock()
defer(ᴛ1 => fmt.Println(ᴛ1), err, ref ᒐ);           //  Go: defer fmt.Println(err)
defer(() => fmt.Println("Close file"), ref ᒐ);      //  Go: defer fmt.Println("Close file")
```

The rungs are generic rather than `params object[]` so a value argument is captured without boxing on
a path that runs on function exit throughout the corpus.

The registration reads as plain `defer` because nothing else in scope claims that name: `defer` is a
Go **keyword**, so no Go identifier can ever be spelled that way, and no C# keyword collides. Its
siblings carry a `ǃ` (U+01C3, a legal C# identifier character where `!` is not) for reasons of their
own: `goǃ` cannot be `go`, which is the root namespace every converted file sits in, and `makeǃ`
cannot be `make`, which is a predeclared Go identifier a package may shadow.

## A `go`'s or `defer`'s constant argument renders inside the thunk's call

Go evaluates the arguments of a `go` or `defer` statement when the statement runs, and calls later. A
constant has the same value whenever it is evaluated, so it needs no capture: it renders inside the thunk's
call, and the statement reads as Go wrote it. Only the arguments that are not constants are passed to `goǃ`
or `defer` beside the thunk, numbered `ᴛ1`, `ᴛ2`, … in order:

<!-- source: src/tests/Behavioral/GoDeferConstArgs/main.go:99-109 -->
```go
	n := 3
	go pair("square:", n*n)
	n = 100
	fmt.Println(<-results)

	b := &box{name: "b"}
	go b.say("hello")
	fmt.Println(<-results)

	f := report
	go f("via func value")
```
<!-- source: src/tests/Behavioral/GoDeferConstArgs/main.cs.target:114-126 -->
```csharp
    nint n = 3;
    goǃ(ᴛ1 => pair("square:", ᴛ1), n * n);
    n = 100;
    fmt.Println(ᐸꟷ(results));

    var b = Ꮡ(new box(name: "b"));
    var bʗ1 = b;
    goǃ(bʗ1.say, (@string)"hello");
    fmt.Println(ᐸꟷ(results));

    var f = report;
    var fʗ1 = f;
    goǃ(fʗ1, (@string)"via func value");
```

`go pair("square:", n*n)` passes only `n * n`, which is computed while `n` is 3, so the goroutine prints 9.
`go worker(5)` becomes `goǃ(() => worker(5))`: a package-level function with a constant argument takes the
thunk form, so the constant can stay in its call. Every constant `go/types` reports qualifies: strings,
numbers, runes, booleans and typed constants such as `Red`. Inside the thunk the constant is an ordinary
argument, so `report(7)` reads `report((nint)7)` for an `any` parameter, as a direct call does, and the
callee's type switch sees a Go `int`.

A method moves its constants only when the statement already takes the thunk form, and only without a
[receiver snapshot](#a-deferred-or-spawned-call-evaluates-an-element-or-field-receiver-at-the-statement).
A method-group launch (`b.say`), a func value (`f`), a func-literal callee and a builtin keep their form,
and a string constant there renders `(@string)"…"` at the site, so the launcher's type parameter is Go's
`string` (see [Strings](strings.md)). `defer` follows the same rule, and argument order holds, side
effects included:

<!-- source: src/tests/Behavioral/GoDeferConstArgs/main.go:114-121 -->
```go
	x := 1
	defer showPair("x was", x)
	defer show("done")
	defer show(Red)
	defer show('d')
	defer trio(next(), "mid", next())
	x = 2
	seq = 100
```
<!-- source: src/tests/Behavioral/GoDeferConstArgs/main.cs.target:131-138 -->
```csharp
    nint x = 1;
    defer(ᴛ1 => showPair("x was", ᴛ1), x, ref ᒐ);
    defer(() => show("done"), ref ᒐ);
    defer(() => show(Red), ref ᒐ);
    defer(() => show((rune)'d'), ref ᒐ);
    defer((ᴛ1, ᴛ2) => trio(ᴛ1, "mid", ᴛ2), next(), next(), ref ᒐ);
    x = 2;
    seq = 100;
```

`defer trio(next(), "mid", next())` calls `next()` twice at the `defer` statement, in order, and prints
`1 mid 2`. The standard library keeps the eager form and its hoisted literals (`literalsHoistedFor`). The
decision is `goDeferInlineForm` in `goDeferConstArgs.go`; `GoDeferConstArgs` is the behavioral guard, and
`TestGoDeferConstantArgumentsRenderInsideTheThunk` the converter test.

## A deferred RECEIVER-FIELD call with no arguments is lowered INTO the frame's `finally`

A deferred call on a field of the receiver — `defer c.mu.Unlock()` — costs a ж-box per call under the
registration form above, because the registration has to hold the receiver and holding `c.mu` means
boxing it (`Ꮡc.of(counter.Ꮡmu)`, a `FieldRefBox<T>`). The call already runs on every exit path, and a
C# `finally` already runs on every exit path, so where the two provably coincide the call is emitted
directly into the frame's `finally` and nothing is allocated at all. For this method:

<!-- source: src/tests/Behavioral/DeferFinallyLowering/main.go:36-42 -->
```go
func (x *box) two() {
	x.a.touch()
	x.b.touch()
	defer x.a.done()
	defer x.b.done()
	fmt.Println("body two")
}
```

converts to:

<!-- source: src/tests/Behavioral/DeferFinallyLowering/main.cs.target:24-32 -->
```csharp
internal static void two(this ж<box> Ꮡx) { GoFrame ᒐ = default; bool ᒐd1 = false; bool ᒐd2 = false; try {
    ref var x = ref Ꮡx.DerefOrNull();

    x.a.touch();
    x.b.touch();
    /* defer x.a.done() */ ᒐd1 = true;
    /* defer x.b.done() */ ᒐd2 = true;
    fmt.Println("body two");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd2) Ꮡx.DerefOrNull().b.done(); if (ᒐd1) Ꮡx.DerefOrNull().a.done(); ᒐ.Run(); } }
```

Three properties of Go's `defer` are what the shape has to preserve, and each one is a gate rather
than an argument:

- **Go binds the receiver at REGISTRATION; a `finally` binds it at unwind.** So the receiver name must
  not be reassigned or addressed anywhere in the body. `defer c.mu.Unlock(); c = other` unlocks the
  ORIGINAL `c`'s mutex in Go and would unlock the NEW one here — no compile error, no panic, just the
  wrong object. Arguments are excluded for the same reason: capturing one is the box again. And what the
  call takes must be an address that cannot change, which
  [the next section](#only-a-receiver-whose-address-is-fixed-is-lowered) sets out.
- **A defer that was never REACHED never runs.** Each site carries a `bool` set at the defer's own
  source position, so the `finally` calls only what the body actually reached. The flag is emitted even
  for a defer that is the body's first statement, because the function preamble sits inside the `try`.
- **Go's defers are LIFO**, which for unconditional top-level defers is reverse source order — the
  order the `finally` emits them in, ahead of `ᒐ.Run()`, since `Run()` re-throws an unrecovered panic
  and would otherwise leave them unexecuted.

The receiver is re-rooted on its box (`Ꮡx.DerefOrNull()`) rather than on the entry deref alias `x`,
which is declared inside the `try` and is not in scope in the `finally`. That allocates nothing: the box
is the method's own receiver parameter.

A fourth gate has no counterpart in the emission and exists purely because the measurement found it:
**some UNCONDITIONAL statement ahead of the defer must already dereference the same prefix.** Go
evaluates `c.mu` AT the defer, so a nil `c` panics there and registers nothing; a lowered `finally`
evaluates it at exit, so the body would run to completion first and the panic would surface late with
the body's effects already committed. The dominant `c.mu.Lock(); defer c.mu.Unlock()` idiom satisfies
it trivially — but a few sites in the standard library have no earlier dereference at all,
and a few more have one only inside an `if`, a loop or a func literal, which witnesses nothing
because that branch may not have run. Both are refused. The conditional half is the sharper of the two:
the first form of this gate scanned preceding statements without asking whether they execute, and
accepted every one of them.
<!-- census at the time, over Go 1.23.12's standard library: three sites with no earlier dereference, four with one
     only inside a branch. -->

Everything else keeps the registration form, including any function that mixes a qualifying defer with
a non-qualifying one: the lowering is all-or-nothing per function, because interleaving a lowered LIFO
order with a registered one is not expressible.

**Two widenings, each a gate that was stricter than correctness required.** The first cut admitted
only defers that were direct children of the body, and only calls on a receiver *field*. Both were
sizing proxies carried into the emission unexamined, and together they refused the very function the
capability exists to reach — `internal/poll`'s `FD.Write`, whose `defer fd.writeUnlock()` is a method on
the receiver itself and whose `defer fd.l.Unlock()` sits inside `if fd.isFile`, each failing a
different gate so that all-or-nothing rejected the pair.

- A **conditional** defer — nested in an `if`, a `switch` or a block, but not a loop and not a function
  literal — lowers behind the same flag, set at its own source position. The LIFO argument never
  needed the defers to be unconditional, only control to flow *forward*: with no loops and no backward
  jumps (`goto`/labels, measured at zero sites) the CFG is a DAG that visits structured statements in
  source order, so registration order is source order restricted to the reached defers, and the flag
  makes an unreached one a no-op. The prefix gate then asks about the defer's **own** scope, walking
  out through enclosing blocks and counting an `if`/`switch` INIT and CONDITION — which always execute
  when the statement is reached — while refusing their bodies; `if err := fd.writeLock(); err != nil`
  is the dominant Go spelling of exactly the dereference the gate looks for.
- A method on the **receiver itself** (`defer fd.writeUnlock()`) lowers too. Its registration allocates
  a delegate rather than a `FieldRefBox` — the receiver's box is the method's own parameter — so the
  saving is smaller, but refusing the shape is what disqualified every function pairing one with a
  field defer. One sub-class the census cannot see is an emission property: a *promoted* method on an
  embedded field (`onceError` embedding `sync.Mutex`, `defer a.Unlock()`) is reached through
  `Ꮡa.of(onceError.ᏑMutex)`, so lowering moves that box into the `finally` rather than removing it and
  saves only the delegate. Correct, and measured as a minority of the lowered calls on the windows
  corpus; removing the box there needs an aliasing field pointer, a different capability.

Most such sites in the standard library qualify, including conditional and receiver-method ones.
The census runs the converter's own `provablyBefore` verbatim, so the two predicates cannot drift.
Guarded by `tests/Behavioral/DeferFinallyLowering`, whose refusal rows are asserted by the golden (a
refusal is invisible in stdout), whose `rebound` row fails loudly if the receiver-stability gate is
removed, and whose `writeShape` row — `FD.Write`'s exact shape — prints a spurious `done b` for the
untaken branch if the reached-flag is removed.
<!-- census at the time, over Go 1.23.12's standard library:
     332 sites, 225 qualifying (10 conditional, 60 receiver-method); promoted-method lowerings were ten of sixty-five
     lowered calls on the windows corpus. -->

## Only a receiver whose address is fixed is lowered

The `finally` reads the receiver when the function returns, and Go reads it at the `defer`. The two agree only when the
method takes the receiver's ADDRESS and nothing can move it: the method has a pointer receiver, and the path from the
enclosing method's own receiver to the operand goes through struct fields and value embeds alone. `defer c.mu.Unlock()`
with `mu sync.Mutex` is that shape. Every other deferred call is registered, which reads the receiver at the statement:

- **A pointer field, or a method promoted through an embedded pointer.** In `defer s.p.Close(); s.p = other`, Go closes
  the first connection.
- **A value method.** Go copies the receiver at the `defer`, so `s.v.id = "new"` after `defer s.v.Show()` is not shown.
  The same holds for a value method on the receiver itself, and for a field of a named map or slice type.
- **A func field.** `defer s.fn()` calls the func the field held.
- **An interface field, or a field of a type parameter's type.**

<!-- source: src/tests/Behavioral/DeferBindsReceiver/main.cs:67 -->
```csharp
    defer(Ꮡs.Value.p.Close, ref ᒐ);
```
<!-- source: src/tests/Behavioral/DeferBindsReceiver/main.cs:83 -->
```csharp
    defer(ᴛ0 => ᴛ0.Show(), Ꮡs.Value.v, ref ᒐ);
```

A call on a type parameter's field goes through its witness, a static member, so the thunk takes the receiver as its
first argument. `ΔReceiver` is the copy Go makes there, which matters where the type argument holds an array
([Generic Constraints](generic-constraints.md)):

<!-- source: src/tests/Behavioral/DeferBindsReceiver/main.cs:256 -->
```csharp
    defer(ᴛ0 => TΔcloser.Close(ᴛ0), Ꮡb.Value.c.ΔReceiver(), ref ᒐ);
```

The receiver is compared as an object, not by name: `var s = other; defer s.Close()` in a block is a call on the local,
which the `finally` cannot see. (Guarded by the `DeferBindsReceiver` behavioral test, output-compared with Go.)<!-- At
the change, over the Go 1.26.12 standard library: 337 receiver and receiver-field sites on linux, 336 on windows, 333 on
darwin; 23 of them on every target have a receiver that is not fixed, and 11 of those had been lowered, none of
them with a wrong result. -->

## A VARIADIC deferred/spawned func literal is cast to its golib family delegate

A deferred func LITERAL is normally handed to the arity rung directly — `defer((nint cnt) => { … },
count, ref ᒐ)` — because a non-variadic literal emits explicitly-typed parameters that convert to
`Action<T1, …>`, from which the rung's type arguments infer. A **variadic** literal emits
`params ꓸꓸꓸ@string dirsʗp` and converts to *nothing*: it is neither an `Action<…>` (so `defer<T1, T2>`
cannot infer — **CS0411**) nor a method group (so the nullary rung's `Action` slot rejects it), and it
cannot even be invoked where it stands (**CS0149**). C# 13 does give it a natural type, but that is a
compiler-synthesized `<>f__AnonymousDelegate<N>`, unrelated to anything golib declares.

golib already has the right type — the `Actionꓸꓸꓸ`/`Funcꓸꓸꓸ` family whose tail is a
`params variadic<TArg>` — and `iifeDelegateType` already renders it from a signature, because the
immediately-invoked-literal path needs the same thing. So a variadic literal callee is CAST to its
family delegate and then invoked, exactly the `((<delegate>)(<lambda>))(<args>)` shape a non-variadic
IIFE already uses, and the registration takes the temp-parameter form so there is something to invoke. For
`defer func(dirs ...string) { for _, dir := range dirs { os.RemoveAll(dir) } }(dir1, dir2)`:

<!-- source: src/core/html/template/examplefiles_test.cs:109-114 -->
```csharp
defer((ᴛ1, ᴛ2) => ((Actionꓸꓸꓸ<@string>)([GoFunc("ExampleTemplate_parsefiles.func1")] (params ꓸꓸꓸstring dirsʗp) => {
    var dirs = dirsʗp.sslice();
    foreach (var (_, dir) in range(dirs)) {
        os.RemoveAll(dir);
    }
}))(ᴛ1, ᴛ2), dir1, dir2, ref ᒐ);
```

Go's defer-TIME argument evaluation is untouched: `dir1`/`dir2` are still the eager arguments the rung
snapshots, and `ᴛ1`/`ᴛ2` are what the thunk receives back at unwind. A **result**-returning literal
takes the `Funcꓸꓸꓸ` half and the rung discards the result, as every value-returning deferred callee
does. The **nullary** form additionally suppresses the method-group trim: `defer f()` normally emits
the callee alone (`defer(Ꮡfd.writeUnlock, ref ᒐ)`), but trimming `((Actionꓸꓸꓸ<nint>)(<literal>))()`
back to the cast delegate hands the `Action` rung a family delegate (**CS1503**), so the invocation is
kept and wrapped — `defer(() => ((Actionꓸꓸꓸ<nint>)(<literal>))(), ref ᒐ)`. `go` takes all of the same
arms for the same reasons.

**Reach.** The shape is `html/template`'s `examplefiles_test.go:90`, which was that package's last
build failure. The same cast
also closes the immediately-invoked variadic literal (`func(parts ...int) int { … }(1, 2, 3)`), which
`convCallExpr`'s IIFE interception had explicitly excluded on the stale reasoning that "delegate type
would need a params array" — `iifeDelegateType` has rendered the family form for a variadic signature
all along. <!-- measured on the Go 1.23 tree: that build wall stood in front of 243 verdicts;
     GOROOT/src/html/template/examplefiles_test.go:90 holds the shape at go1.26.10 too. -->
(Guarded by `DeferLambdaParam`, extended from its one non-variadic row to cover the
variadic literal at every arity around the shape: no fixed parameter with one argument, a fixed
parameter ahead of the tail, none at all, a result-returning literal, and the immediately-invoked
form — plus the defer-time snapshot itself, whose arguments are reassigned after the `defer` and must
not change what the thunk prints. Counter-proven failing-first by neutering each half separately: the
temp-parameter force alone gives CS0411 ×4, the delegate cast alone gives CS0149/CS1503 ×6.)

A deferred or spawned call that **spreads** its last argument (`defer f(nums...)`) is a different shape, with its own section: [the slice is the eager argument and the thunk spreads it](#a-spread-argument-to-a-deferred-or-spawned-call-is-passed-as-the-slice-and-spread-in-the-thunk).
<!-- history: this paragraph listed the spread as an adjacent wall the cast did not close (`nums.ꓸꓸꓸ` as the type argument of
     `defer<T>`, CS9244, independent of the func literal); closed 2026-12-01 by the section linked above. -->

An empty variadic call is NOT such a wall: `f()` on `func f(parts ...int)` answers `parts == nil` as `true`, as in
Go, because the empty pack's `.slice()` copies no elements and keeps Go's nil for a zero-argument call.
<!-- src/core/golib/variadicPack.cs:118-119#b93221: a literal pack's .slice() is `pack.Elements.slice()`, the Span copy below. -->
<!-- src/core/golib/slice.cs:2325 `if (IsNilSpan(source))`. history: this was listed here as a second wall (an
     empty slice where Go passes nil); golib's Span-to-slice copy has since kept nil-ness,
     slice.cs:2295 `NIL-NESS CROSSES THIS BOUNDARY`. -->

## A SPREAD argument to a deferred or spawned call is passed as the slice and spread in the thunk

`defer f(xs...)` and `go f(xs...)` pass the slice to the variadic parameter itself, evaluated at the statement. In C# a
variadic parameter is `params variadic<T>`, and `xs.ꓸꓸꓸ` builds that pack from a slice. The pack is a `ref struct`, so
it cannot be a type argument of golib's `defer<T1, …>` or `goǃ<T1, …>`. The statement therefore passes the SLICE as the
eager argument and the thunk spreads its own parameter when the call runs:

```go
ss := []string{"a", "b"}
defer show("defer spread:", ss...)
defer show("defer nil spread:", nil...)

// The slice is the one evaluated at the defer: a later element write shows, a reassignment does not.
tt := []string{"x", "y"}
defer show("defer element write shows:", tt...)
tt[0] = "X"
tt = append(tt, "z")
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:90-97 -->
```csharp
var ss = slice<@string>(["a", "b"]);
defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer spread:", ss, ref ᒐ);
defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer nil spread:", slice<@string>(default), ref ᒐ);

var tt = slice<@string>(["x", "y"]);
defer((ᴛ1, ᴛ2) => show(ᴛ1, ᴛ2.ꓸꓸꓸ), (@string)"defer element write shows:", tt, ref ᒐ);
tt[0] = "X";
tt = append(tt, (@string)"z");
```

This is Go's evaluation exactly: the slice header is read at the statement, so a later reassignment of `tt` is not
seen, while the callee receives that slice itself (a spread pack carries the caller's slice, see
[slices and arrays](slices-and-arrays.md)), so an element write made before the call runs is seen. A nil spread passes
the nil slice, and the callee's parameter is nil. The thunk always takes the parameter form, never a method group,
because a method group would bind the pack. `go` takes the same form, a func literal callee keeps
[its family-delegate cast](#a-variadic-deferredspawned-func-literal-is-cast-to-its-golib-family-delegate) and spreads
inside it, and a method, a generic function and a func value take it too:

```go
go sum(c, "a", xs...)
…
defer a.add(ints...)
…
defer func(xs ...int) {
	fmt.Println("defer literal spread:", xs)
}(ints...)
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:58 -->
```csharp
goǃ((ᴛ1, ᴛ2, ᴛ3) => sum(ᴛ1, ᴛ2, ᴛ3.ꓸꓸꓸ), c, (@string)"a", xs);
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:104 -->
```csharp
defer(ᴛ1 => aʗ1.add(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:117-120 -->
```csharp
defer(ᴛ1 => ((Actionꓸꓸꓸ<nint>)([GoFunc("deferred.func1")] (params ꓸꓸꓸnint xsʗp) => {
    var xs = xsʗp.slice();
    fmt.Println("defer literal spread:", xs);
}))(ᴛ1.ꓸꓸꓸ), ints, ref ᒐ);
```

Go evaluates the receiver of a method call and a callee that is itself a call at the statement, together with the
arguments. A receiver that is not a plain name (an index, a map read, a call) and a callee call therefore take the
`ᴛ0` slot: the statement evaluates them as the first eager argument, and the thunk calls through its own `ᴛ0`. A
later write to the element or map entry is not seen, and `mk("defer")` or `getf("defer spread")` runs at the `defer`,
not when the deferred call runs:

```go
defer h.as[0].add(xs...)
h.as[0] = acc{"as2"}
defer h.m["k"].add(xs...)
h.m["k"] = acc{"m2"}
defer h.ps[0].addp(xs...)
h.ps[0] = &acc{name: "ps2"}
defer mk("defer").add(xs...)
defer getf("defer spread")("defer callee call spread:", ss...)
defer getf("defer")("defer callee call:", "a", "b", "c")
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:159-170 -->
```csharp
var hʗ1 = h;
defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), hʗ1.@as[0], xs, ref ᒐ);
h.@as[0] = new acc("as2");
var hʗ2 = h;
defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), hʗ2.m["k"], xs, ref ᒐ);
h.m["k"] = new acc("m2");
var hʗ3 = h;
defer((ᴛ0, ᴛ1) => ᴛ0.addp(ᴛ1.ꓸꓸꓸ), hʗ3.ps[0], xs, ref ᒐ);
h.ps[0] = Ꮡ(new acc(name: "ps2"));
defer((ᴛ0, ᴛ1) => ᴛ0.add(ᴛ1.ꓸꓸꓸ), mk("defer"), xs, ref ᒐ);
defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), getf("defer spread"), (@string)"defer callee call spread:", ss, ref ᒐ);
defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0(ᴛ1, ᴛ2, ᴛ3, ᴛ4), getf("defer"), (@string)"defer callee call:", (@string)"a", (@string)"b", (@string)"c", ref ᒐ);
```

The last line shows the callee rule needs no spread: a callee that is a call takes the slot whenever the call has
arguments. `go` takes the same form, so the spawned goroutine reports the element and map entry as they were at the statement, and `mk("go")` and
`getw("go spread")` print before the line that follows the `go`:

```go
go as[0].report(c, xs...)
as[0] = acc{"as2"}
…
go mk("go").report(c, xs...)
fmt.Println("after go call receiver")
…
go getw("go spread")(c, ss...)
fmt.Println("after go callee call")
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:179-181 -->
```csharp
var asʗ1 = @as;
goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), asʗ1[0], c, xs);
@as[0] = new acc("as2");
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:190-191 -->
```csharp
goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2.ꓸꓸꓸ), mk("go"), c, xs);
fmt.Println("after go call receiver");
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:194-195 -->
```csharp
goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), getw("go spread"), c, ss);
fmt.Println("after go callee call");
```

The same holds for any callee that is a function VALUE rather than a declared function or a method: a field, an
element of a slice or map, a dereference, a type assertion, a package-level variable, or a field of a call's result.
Go reads the value at the statement, so a later assignment to the field, element or variable does not change which
function the deferred call or the goroutine runs. The value takes the `ᴛ0` slot, with or without a spread:

```go
h := &fns{f: shown("field before")}
defer h.f("x", ss...)
h.f = shown("field after")
defer h.f("x", "a", "b", "c")
h.f = shown("field last")
fs := []func(string, ...string){shown("element before")}
defer fs[0]("x", ss...)
fs[0] = shown("element after")
…
defer pkgf("x", ss...)
pkgf = shown("package var after")
defer geth("defer").f("x", ss...)
defer getv("defer")()
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:228-238 -->
```csharp
var h = Ꮡ(new fns(f: shown("field before")));
var hʗ1 = h;
defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), hʗ1.f, (@string)"x", ss, ref ᒐ);
h.f = shown("field after");
var hʗ2 = h;
defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0(ᴛ1, ᴛ2, ᴛ3, ᴛ4), hʗ2.f, (@string)"x", (@string)"a", (@string)"b", (@string)"c", ref ᒐ);
h.f = shown("field last");
var fs = slice<Actionꓸꓸꓸ<@string, @string>>([shown("element before")]);
var fsʗ1 = fs;
defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), fsʗ1[0], (@string)"x", ss, ref ᒐ);
fs[0] = shown("element after");
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:248-251 -->
```csharp
defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), pkgf, (@string)"x", ss, ref ᒐ);
pkgf = shown("package var after");
defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), geth("defer").f, (@string)"x", ss, ref ᒐ);
defer(ᴛ0 => ᴛ0(), getv("defer"), ref ᒐ);
```

With no arguments, the slot is taken only where the call keeps its lambda: a callee that returns results, has a named
func type or a variadic signature (see the next section). `getv("defer")` returns a variadic func, so `defer
getv("defer")()` becomes `defer(ᴛ0 => ᴛ0(), getv("defer"), ref ᒐ)` and `getv` runs at the `defer`. A zero-argument
callee with none of those properties is passed as a method group, `defer(h.done, ref ᒐ)`, and C# reads the delegate
when it converts the group, which is also at the statement. A local variable that the statement copies (`hʗ1`) needs
no slot; one it does not copy takes it: a parameter, a named result, a local that a func literal reads or writes, and
an outer local deferred inside a literal, a boxed one passing its box's value (`Ꮡw.ValueSlot`), up to the sixteen
arguments the widest form carries. `go` takes the same form:

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:262-264 -->
```csharp
var hʗ1 = h;
goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), hʗ1.w, c, ss);
h.w = [GoFunc("goCallees.func2")] (channel<@string> cΔ2, params ꓸꓸꓸstring ssΔ2ʗp) => {
```

Guarded by: `GoDeferSpread` (go and defer; a plain, a generic and a func literal callee, a value and a pointer method,
a func value and `fmt.Println`; a nil, an empty and a literal slice; the element write and the reassignment after the
statement; an index, map and call receiver and a callee call, each written or observed after the statement; a
field, element, map entry, dereference, package var and call-result field callee, each reassigned after the statement,
and a zero-argument call callee), output-compared with Go.
<!-- 2026-12-01 (P4, COORD 223055Z seat 2): at master 4e3850f0b8 the statement passed `xs.ꓸꓸꓸ` as the eager argument and
     every such site failed CS9244 (GoDeferSpread: x12, plus CS1503 x1 on the go func literal). The form is set in
     convExprList (the spread suffix goes on the thunk parameter) and visitDeferStmt/visitGoStmt (an Ellipsis call
     takes the parameter form). Corpus footprint at the time: see the BOARD entry of the same date. -->
<!-- 2026-12-01 (P4, P3 024330Z on 41fe2e2b78, COORD 024951Z): at 41fe2e2b78 an index, map or call receiver of a spread
     call was read when the thunk ran (the receiver split looked for the arguments without the `.ꓸꓸꓸ` suffix, missed,
     and left the receiver in the body), and a callee that is a call ran inside the thunk at every arity. Built on C2's
     thunkCallArgs (claude/c2-defer-spread-receiver 9b3f558d84): it now appends the suffix to the last argument of an
     Ellipsis call, and calleeIsCall sends a call callee to the same ᴛ0 slot as spreadCallee, multi-value spreads left
     to C2's arm. Red at the base emission: GoDeferSpread built and printed 15 of its 32 lines out of place or
     wrong. -->
<!-- 2026-12-01 (P4, P3 035729Z on 549c7c9c47, COORD 041945Z): at 549c7c9c47 a callee that was a field, an element, a
     map entry, a dereference, a package var or a field of a call's result was read inside the thunk, and a
     zero-argument call callee (`defer getv()()`) ran when the frame unwound. calleeIsCall became calleeIsLateValue
     over lateFuncValue, shared with spreadLateOperand, and the arity-0 rung takes the slot where it keeps its lambda.
     Red at the base emission (da9c7f5c7c0): eight defer and three go lines of GoDeferSpread read the late value or ran
     the callee late. Corpus: a typed census of every go and defer statement in the standard library (in-package tests
     included, three GOOS) found one site the predicate names, `defer poll.CloseFunc(s)` in net, which is already a method group; net converts
     byte-identically with the base and the fixed converter. -->

## A ZERO-ARG deferred/spawned call of a NAMED variadic callee keeps the lambda — the group carries `params`

The named-callee sibling of the literal cast above (`defer Reset()` on `func Reset(sig ...os.Signal)`, from
os/signal's tests). <!-- found blocking os/signal's test-host compile, 2026-08-27: the same variadic-binding family as
the C#14 params-flip fix. --> The zero-argument arm of `visitDeferStmt`/`visitGoStmt` trims `f()` back
to the method group `f` so golib's arity-0 `defer`/`goǃ` take it as an `Action` — valid only when the
callee's C# arity is genuinely zero. A variadic callee's C# form **always** carries the `params`
parameter, so its method group converts to no `Action` (defer) and no `WaitCallback` (go) —
**CS1503** at both statements, measured as the failing-first red of the guard below. The with-args
forms were never exposed: `getFunctionParamCount` answers `-1` for a variadic signature, which
already forces the temp-parameter ladder.

The guard is signature-level (`types.Signature.Variadic()`) in both statements' zero-arg arms, and it
covers the pointer-receiver **box method group** too — a variadic method's box overload carries the
same `params` parameter (`defer c.bump()` on `func (c *counter) bump(deltas ...int)`). The emission
keeps the invocation and wraps it: `defer(() => Reset(), ref ᒐ)`. Wrapping a zero-operand call
disturbs no defer-time evaluation — there are no operands to evaluate. Emission-inert corpus-wide by
construction: an existing zero-arg variadic defer/go site would have been a compile error, and the
corpus compiles. Guarded by `DeferVariadicCallee` (both statements, both arities, plain func and
pointer-receiver method, output-compared vs `go run`).

**A constant or a comparison for a parameter of a defined type.** The method group takes the defined type alone, so an
argument that is no value of it yet is cast at the statement: with `type flag bool`, `defer h.set(false)` is
`defer(h.set, (flag)(false), ref ᒐ)`, and so are a comparison and `!`, `&&` and `||` over these. With `const prefix = "x"`
and a parameter of a defined string type, `defer h.name(prefix)` is `defer(h.name, (name)(prefix), ref ᒐ)`, and an operation
over constants takes the cast too, `(level)(depth + 1)`. Without the cast it is CS0123. A thunk's call converts, and takes none. Guarded by `DeferNamedBool`.

A parameter of Go's own types needs it as well where C# gives an expression another type: `5 << 1` is C#'s 32-bit `int`, so
`defer s.push(5 << 1)` is `defer(sʗ1.push, (nint)(5 << 1), ref ᒐ)`; joined literals are a C# `string`, `(@string)("a" + "b")`; and an
expression over a named constant is golib's untyped wrapper, `(float64)(scaleBy * 2)`. An `int32`, a floating or a rune
expression of literals has its C# type already. Guarded by `DeferNamedBool` (`basic.go`, output compared with Go) and
`TestDeferredMethodTakesAConstantExpression`.
<!-- 2026-12-24, C4 (claude/c4-day-defer-constant): CS0123 with 1.26.11.1 too, for a deferred and a spawned call. A package-level function
     takes the constant inside its thunk (goDeferInlineForm). None of the 16,130 defer and go statements of the library and its tests has one. -->

The built-ins `print` and `println` are the same case with no signature to ask: go/types records them without a
variadic one, and golib declares both with a `params` array. `callFunIsUniversePrint` recognizes them, so
`defer println()` is `defer(() => println(), ref ᒐ)`. A function of the program's own named `println` takes the plain
form. Guarded by `DeferPrintNoArguments`.

## `defer f(g())` spreads a MULTI-VALUE call: the tuple is the eager argument, the thunk expands it

Go lets a call whose arguments come entirely from one multi-value call omit the intermediate
variables — `f(g())` passes `g`'s results as `f`'s parameters, and the language permits it *only*
when that call is the sole argument. Under `defer`/`go` the two halves of the semantics split:
`g()` is evaluated **at the statement**, on the current goroutine, and `f` runs later (at unwind,
or on the new goroutine) with the results `g` produced back then.

The eager half was already right — argument capture happens in exactly one place, the argument-list
renderer, which hands the eager expression to the registration and substitutes a temp parameter
into the thunk body. What was missing is the expansion: `len(Call.Args)` is **1** for this shape,
so one `ᴛ1` marker went to a callee wanting N parameters.

<!-- illustration: not converter output -->
```csharp
defer(ᴛ1 => show(ᴛ1), two(), ref ᒐ);   // BEFORE — two() is (int, string), show takes both: CS7036
```

C# has no splat, and it needs none: the tuple `g()` returns is a perfectly good single eager
argument. The arity-1 rung captures it at exactly Go's moment and exactly once, and the thunk
spreads its components when the call actually runs:

```go
func two() (int, string)              //  Go:
defer show(two())                     //      two() runs at the defer; show runs at unwind
```

<!-- source: src/tests/Behavioral/DeferMultiValueSpread/DeferMultiValueSpread.cs.target:65 -->
```csharp
defer(ᴛ1 => show(ᴛ1.Item1, ᴛ1.Item2), two(), ref ᒐ);
```

`Item1…ItemN` are `System.ValueTuple`'s own fields, so NAMED Go results (`(n int, s string)`, which
emit a named C# tuple) address identically — the element names are compiler aliases, never a
replacement. Hoisting the results into statement-time locals instead would also be correct, but it
buys nothing and costs a name: the thunk's parameters are already `ᴛ1…ᴛN`, so the hoisted temps
would collide with them in the enclosing scope (CS0136).

Each component converts to its parameter as a plain call's spread does
([A multi-value call spread into a call's parameters](interfaces.md#a-multi-value-call-spread-into-a-calls-parameters-in-an-assignment-hoists-into-temps)):
the parameter types come from the callee's own signature, and a `func(error)` result that lands in a parameter of
the named func type `stopper` takes the delegate conversion inside the thunk, on the component it reads, when the
call runs:

<!-- source: src/tests/Behavioral/GoDeferSpread/main.go:304-326 -->
```go
type stopper func(error)
…
func useStop(n int, s stopper) {
…
func twoStop() (int, func(error)) { return 4, func(error) { fmt.Println("stop called") } }
…
	defer useStop(twoStop())
```

<!-- source: src/tests/Behavioral/GoDeferSpread/main.cs.target:413 -->
```csharp
        defer(ᴛ1 => useStop(ᴛ1.Item1, (ᴛ1.Item2 is {} fnᴛ1 ? new stopper(fnᴛ1) : null)), twoStop(), ref ᒐ);
```

A method callee and the `go` form render the same component, and a nil func result stays nil. Guarded by
`GoDeferSpread` (`spreadConversions`).
<!-- 2026-12-01 (P4, P3 080736Z FOUND 1): the thunk passed the bare `ᴛ1.Item2` (CS1503 on all four statements of
     spreadConversions, CS1061 on the two go forms, at 64100e8018f). The converter: spreadThunkComponent, used by
     convExprList's multi-value spread arm and visitDeferStmt's thunkCallArgs, which visitGoStmt shares. -->

**Three pieces, each independently red-proven.** The component-wise substitution
(`convExprList`) is the fix proper. The **temp-parameter force** in `visitDeferStmt`/`visitGoStmt`
matters only for a FUNC-LITERAL callee — an ordinary callee already takes that form from the
existing arity test (one argument against N>1 declared parameters), but a literal reaches neither
that test nor the variadic one (CS0411 without it). And a non-variadic **func-literal callee** is
the one defer/go shape rendered as an INVOCATION rather than handed to the rung as a delegate, so
it additionally needs the immediately-invoked-literal delegate cast that `convCallExpr`'s intercept declines for
every other defer/go callee (CS0149 without it):

<!-- illustration: not converter output -->
```csharp
defer(ᴛ1 => ((Action<nint, @string>)((nint n, @string s) => { … }))(ᴛ1.Item1, ᴛ1.Item2), two(), ref ᒐ);
```

**Reach.** No production source used it when this was measured — the idiom is a TEST one, which is where it was
found: Go's own save-and-restore hook `defer reflect.SetArgRegs(reflect.SetArgRegs(a, b, c))`
(three results into three parameters, the callee returning values so the thunk binds the
result-discarding `Func` rung) appears four times in reflect's tests, `abi_test.go` ×3 and `all_test.go` ×1.
<!-- At the fix those four sites were four of the reflect test host's errors, and a converted-test emission diff over
     that host moved exactly those four lines and nothing else. -->
(Guarded by `DeferMultiValueSpread`: arity 2 and 3, the
capture-not-re-read case, LIFO ordering, a pointer-receiver method callee, a per-iteration loop, a
func-literal callee, a variadic callee, and the result-returning save/restore shape — plus two
CONTROLS that must keep their existing emission, plain matching-arity arguments and a
SINGLE-value call as the sole argument, both of which stay bare method groups. `go` mirrors every
arm and is covered by two of its own.)

## `defer panic(v)` captures its value at the defer, and the sequence survives it

`panic` is the one built-in emitted as a `throw` **statement** rather than as a call, and that made it
the one built-in the deferred-argument machinery could not see. Argument capture happens in exactly one
place — the argument-list renderer substitutes a temp parameter (`ᴛN`) into the thunk body and hands the
eager expression to the registration — and the `panic` arm returns `throw panic(<expr>)` before reaching
it. So the thunk inlined the ORIGINAL expression and the registration's argument slot was left empty:

<!-- illustration: not converter output -->
```csharp
defer(ᴛ1 => throw panic(errΔ2), , ref ᒐ);   // CS0839: Argument missing
```

The arm now performs the substitution itself, so the value is evaluated at the `defer` and thrown from
the thunk's parameter:

```go
err := fmt.Errorf("first")
defer panic(err)
err = fmt.Errorf("second")     // Go recovers "first" — arguments evaluate at the defer
```

<!-- source: src/tests/Behavioral/DeferPanicArg/main.cs.target:27 -->
```csharp
defer([GoFunc("reassignedAfterDefer.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), err, ref ᒐ);
```

The thunk carries Go's own name for it. Go elides the `deferwrap` wrapper of an ordinary deferred call, but here the
wrapper is the function that panics, so a stack lists it as `<function>.deferwrapN`. `N` counts the `go` and `defer`
statements of the enclosing function that Go wraps, in source order: every call except a function value or a function
with no parameters and no results (a method call, a built-in and an instance of a generic function are wrapped). A
statement that Go drops before it counts is not counted: a branch a constant condition rules out, and what follows a
`return` or a `panic` (`inspectLive`, funcLitGoNames.go; guarded by `DeferredPanicStack`).

A `nil` argument takes `any` (`(any)(default)`), since `default` alone gives the registration no type to infer (guarded by
`DeferPanicArg`).

Capturing the expression in the thunk body instead — dropping the parameter — also compiles, and is
**wrong** for exactly the shape above: it would report whatever the variable held when the frame
unwound. The same rule reaches `go panic(v)`; `visitGoStmt` now forces the temp-param form for a
built-in callee just as `visitDeferStmt` does, which also repairs `go close(ch)` (a built-in's method
group is generic with `in` parameters and never converted to `Action<T>` — CS1503).

Compiling was only half of it. A deferred `panic` is also the smallest case of a panic raised **by** a
deferred call, and `GoFrame.Run` treated that as the end of the sequence: the panic escaped the loop
and the frame's remaining deferred calls never ran, so the `recover()` thunk registered *before* the
`panic` thunk never saw it. Go continues the sequence — the new panic joins the one unwinding and
becomes what a later `recover()` answers — so `Run` now parks the raised panic where `recover()` reads
it and keeps going, re-raising it at the end only if nothing recovered it. The catch filter is `IsPanic`,
matching the emitted frame's own catch, so a runtime fault in a deferred call is recoverable exactly as
one in the body is; `GoexitException` deliberately fails that filter and still unwinds.

Guarded by `DeferPanicArg`, which output-compares six shapes against `go run`: a plain value, an error
variable reassigned after the defer, a computed expression, a pointer value round-tripping the `any`
boundary and answering a type assertion, a deferred panic replacing one already in flight, and two
deferred panics in one frame (Go keeps the LAST one to run, i.e. the FIRST registered).

## The re-raise of an unrecovered panic belongs to the frame that CAUGHT it, not to the thread

`GoFrame.Run` ends by re-raising a panic no deferred call recovered. The panic itself is parked in a
thread slot (`GoThreadState.CapturedPanic`, reached as `GoFuncRoot.CapturedPanicValue`), so the obvious tail — *if the
slot is non-empty, throw it* — reads correctly and is wrong, because the slot is the THREAD's and
`Run` is a FRAME's. It stays non-empty for the whole of the panicking frame's deferred sequence, and
every ordinary function that sequence calls runs its own `Run` from its own `finally`. Each of those
callees caught nothing; each of them found a panic parked; each of them threw it. The caller's
deferred cleanup was therefore abandoned at whatever statement happened to follow the first callee
that had a `defer` of its own — with no diagnostic, because a panic escaping a deferred sequence is
exactly what is supposed to happen next.

Go has no such rule. A panic resumes unwinding when the frame that is panicking has finished its
deferred calls; a function *called* during that sequence returns normally, runs its own defers, and
resumes the caller.

So the claim is made explicit rather than inferred. The emitted `catch` body already calls
`ᒐ.Capture()`, which hands the frame's panic to `GoFrame.Capture`, and a catch body and its `finally`
are adjacent — nothing runs between them — so `Capture` ARMS a claim that the next `Run` on the
thread CLAIMS, and that next `Run` is always the same frame's. A frame that caught nothing claims null and leaves the in-flight panic alone. The
emission is unchanged: this is entirely inside golib.

<!-- illustration: adapted, owed a real excerpt -->
```csharp
public void Run()
{
    GoThreadState state = GoThreadState.Current;
    PanicException? owned = GoFuncRoot.ClaimPanic(state);   // null unless MY catch just captured
    …                                                       // deferred calls, LIFO
    if (owned is { Recovered: false })
        throw owned;
    …                                                       // a foreign exception's own rethrow
}
```

Two cases keep the rule from becoming a swallow. A panic raised by **this** frame's own deferred call
becomes owned even though nothing was claimed on entry (`owned = raised` in the sequence's catch), so
`defer func(){ panic(v) }()` still escapes a frame that was never panicking; and a callee that panics
while an outer panic is unwinding still replaces it, which is Go's own behaviour.

Measured on `database/sql`'s `TestConnRaw`. `Conn.Raw`'s deferred cleanup calls `release` →
`closemuRUnlockCondReleaseConn` → `Conn.close`, and `close` reaches `c.dc = nil` only after
`dc.releaseConn` → `db.putConn` → `dc.Close` → `finalClose` → `withLock` — a two-line helper holding
one `defer` and panicking nothing, whose `Run` threw the callback's panic on the way out. The
connection was left open, and the test's five-second `waitCondition` poll (which sizes itself from
`t.Deadline()`) burned the package's ENTIRE deadline, which read as a
hang rather than as the assertion failure it was. With the rule in place its suite finishes in seconds.
<!-- measured at the fix (platform not recorded): 3,418 s against Go's 0.005 s before, about three seconds after;
     the package validated at 137 of 139. -->

Guarded twice, both neuter-verified. `PanicDeferCalleeFrame` output-compares the shape against
`go run` — the reduced acquire/cleanup/release chain, three deferring callees stacked below one
deferred call, and the two negatives. `GolibTests.GoFrameTests` pins it at the frame:
`AFrameCalledFromADeferredCallDoesNotReRaiseTheOuterPanic`,
`AFrameWithNoDefersCalledDuringAPanicDoesNotReRaiseItEither` (the `m_count == 0` path, which skips
the sequence entirely and reaches the tail directly),
`APanicRaisedByADeferredCallStillEscapesAFrameThatCaughtNothing` and
`APanicRaisedInsideADeferredCleanupReplacesTheOneUnwinding`.

**The adjacent shared-slot case is closed too.** The tail re-raises the OWNED panic unless that panic
itself was recovered (`owned is { Recovered: false }`), rather than reading the thread's captured-panic
slot, which a nested panic overwrites and a nested `recover()` clears (runtime's `TestIssue43920` and
`TestIssue43921`). And what a `recover()` may stop is the panic of the deferred sequence running on the
thread: `GoFrame.Run` sets a per-thread `RecoverablePanic` to the panic it is handling (null for a
normal-return sequence) and restores the outer value on exit, so a `recover()` in the defers of a
deferred function's own normal return answers nil, as Go's does (runtime's `TestRecoverMatching`).

## Only the function the defer calls DIRECTLY recovers

Go's `recover()` stops a panic only when it is called directly by the deferred function. Called from a helper
that the deferred function calls, it returns nil and the panic goes on. Whether a function IS the deferred
function depends on how it was called, not where it was written: `defer catchError(&err)` recovers, while
`defer func() { catchError(&err) }()` reads nil in `catchError` and the panic continues. So the decision is made at
run time, and the converter marks its two ends:

<!-- source: src/tests/Behavioral/RecoverInHelper/RecoverInHelper.cs.target:52-56 -->
```csharp
internal static void catchError(ж<error> Ꮡerr) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var err = ref Ꮡerr.DerefOrNull();

    var e = recover(calledByDefer); if (e != nil) {
```

<!-- source: src/tests/Behavioral/RecoverInHelper/RecoverInHelper.cs.target:64 -->
```csharp
    defer(catchError, Ꮡerr, ref ᒐ, recovers: true);
```

- A named function whose body calls `recover()` takes golib's mark as its first line, and its recover calls pass
  what it took. `recover(false)` returns nil and leaves the panic running.
- A defer whose callee may be such a function registers with `recovers: true`. golib then sets the mark on the
  thread just before the call (`GoFrame.Recovering`) and clears it after. A converter thunk between the
  registration and the function (`ᴛ1 => catchError(ref ᴛ1.DerefOrNull())`) is transparent, because the
  function's own first line is where the mark is taken. A frame with such a defer is never
  [lowered into its `finally`](#a-deferred-receiver-field-call-with-no-arguments-is-lowered-into-the-frames-finally),
  where nothing would set the mark.
- The deferred literal itself (`defer func() { … recover() … }()`) is direct by construction and keeps
  `recover()`.
- A literal that is NOT the deferred literal (it reaches a defer through a func value) calls `recoverChecked()`.
  That compares the literal with the deferred call golib is running, and reads the stack for its own name and its
  caller's, only while a panic is waiting to be recovered. The caller alone does not say: in `defer func() { f() }()` the
  call of `f` ends the deferred literal, so optimized code leaves no frame for it (`RecoverThroughFuncValue`).
- golib knows which function a defer names. A call with arguments is kept as the function beside its arguments, not as a
  closure that calls it. A func value of a defined type or with a result goes to golib itself; where C# needs a thunk, it
  is `ᴛ0 => ᴛ0()`, which calls its first argument, so that argument is the deferred function. A func made by
  `reflect.MakeFunc` stands for the function it was made from (`RecoverDeferredFunction`).
- An EXPORTED function that calls `recover()` takes no mark, because another package can defer it and does not know that
  it recovers. It asks golib where it recovers, `recover(GoFrame.IsDeferredCall())`, which compares its name with the
  function that was deferred, and only while a panic is waiting. Package `main` exports nothing, so its functions take the
  mark.
- The other way round, a package defers functions that it knows by their type alone, `defer f()` over a `func()` that it
  was handed, and sets no mark. There a function that recovers compares its name with the deferred one too
  (`RecoverAcrossPackages`).
- Many calls are deferred inside a closure, `() => lib.CatchAll("a", "b")`, and a method value, `f := t.clean`, is one,
  `() => t.clean()`. golib reads the closure's own code to learn which function it calls. A build that keeps no
  such code (Native AOT) reads the stack instead. A method that `reflect` hands out is a function made at run time that
  has the method's name.
- A method that is used as a value in its own package, does not recover, and calls a function that does, takes the mark as its first line,
  `GoFrame.TakeDeferredCall();`, so that nothing it calls finds it, in a Native AOT program too. A function with the
  name of a recovering one (`A.handle` and `B.handle`) does the same, because golib compares names.
- `defer recover()` counts as a call by the function that writes it. It stops the panic that function was deferred by,
  and never a panic of the function's own, which is what the common `defer recover()` at the top of a function meets.
  golib's `deferredRecover`, called at the defer, takes the panic the function may recover, by the function's own form:
  `defer(builtin.deferredRecover(), ref ᒐ)` in the deferred literal, `deferredRecover(calledByDefer)` in a named
  function, `deferredRecoverChecked()` in a literal reached through a func value. A literal called where it is written
  is never the deferred one, so there it reads `recover(calledByDefer: false)` (`DeferRecoverInDeferred`).

**Stated limits.**
- **A function of the same name.** A deferred method `Close` that does not recover, and calls another type's exported `Close` that does,
  cannot be told from it: that one recovers, where Go's returns nil
  ([Known issues](../KnownIssues.md#a-recover-in-a-literal-passed-to-a-deferred-literal-can-stop-the-panic)).
- **Native AOT without a closure's code.** Optimized code leaves no stack frame for a function whose last act is a call. When a
  function behind a closure only calls one that recovers, the stack does not show it, and the panic is recovered.
- **Dynamic callees are matched by signature.** A defer whose callee is a func value, a func-typed field or an
  interface method is marked only when its signature matches a recovering function of the package (for an
  interface method, a recovering method of the same name). A method that a struct promotes from an embedded interface
  is an interface method too. A matched callee that does not itself recover leaves
  the mark for the first recovering function it calls, which reads it only while a panic is waiting.
<!-- The shared-slot case above is closed: GoFrame.cs and GoFuncRoot.cs cite runtime's TestIssue43920, TestIssue43921 and TestRecoverMatching. The direct-call rule was NOT closed then: builtin.cs at 2b51b02d50 said `Known divergence, accepted: a recover() in a HELPER`. An earlier comment here implied both were resolved. Probe 2026-10-22, Go 1.26.10 on linux/amd64: `func helper() any { return recover() }` called from `defer func() { … helper() … }()` in a panicking function, under an outer deferred recover, printed `outer: boom` in Go (the helper read nil).
     CLOSED 2026-10-22 by the recover-in-helper seat (COORD ruling, Option B): the "One divergence is accepted" paragraph that stood here is replaced by the section above. Guard: src/tests/Behavioral/RecoverInHelper, Go-compared, arms 1-7 (helper reads nil; direct; defer f(&err) and the gob ref-lowered thunk; method value with and without args; defer recover(); a named recoverer called normally from the deferred literal; a func value). Red at hop tip 2b51b02d50 on arms 1, 5 and 6; green under Release, Release TC0 and Debug. Plants, each restored byte-identical: no mark (arm 3 onward panics), TakeDeferredCall always true (arms 1 and 6), recover(bool) ignoring its argument (arms 1, 5 and 6). -->

## A nested defer scope gets a frame of its own

A `ref struct` cannot be captured by a lambda, and it does not need to be: a function literal that
defers carries its own frame inside the lambda (or local function) it emits as.

Every frame reads under the **same name**, at every nesting depth. A C# lambda or local function may
declare a local spelled like one in the enclosing method — the pre-C# 8 CS0136 rule does not fire —
and the inner declaration precedes every inner use, so an inner `GoFrame ᒐ = default;` simply shadows
the outer one. The one name that *cannot* repeat is the named-result exit **label**: labels do not
shadow (CS0158, *"the label shadows another label by the same name in a contained scope"*), so
`ᒐdone` alone carries a nesting-depth suffix. Both facts were settled by compiling the shapes rather
than reasoning about them.

That is also what makes a **deferred literal that defers on its own account** expressible.
`defer func(){ defer cleanup(); … }()` scopes the inner `defer` to the literal in Go; the literal is
a deferred-call target, so it gets no *recover* scope of its own (its `recover()` recovers the
enclosing function — the whole point of the idiom), but it does get a frame for its own defers, and
the inner registration lands there rather than in the enclosing function's. Guarded by
`DeferFrameScopes`.

## An unrecovered panic crashes the process Go-style: report on stderr, exit code 2
`throw panic(x)` unwinds until some enclosing frame's deferred sequence recovers it. When nothing
does — including in a **goroutine**, since `goǃ` runs the body at the root of a goroutine thread (golib
reuses idle ones) with no frame around it, and a frame's exception filter only adopts panic-convertible
exceptions — the exception reaches golib's `AppDomain.UnhandledException` backstop (registered in
`builtin.InitializeGoLib`). The backstop matches Go: it writes the report to **stderr** and terminates
with **exit code 2**. The report is the one Go prints (golib's `CrashReport`):
- the panic chain, as Go's `printpanics` writes it: every panic still linked beneath the one that escaped, oldest
  first, each later one on a tab-indented line, with ` [recovered]` on a panic a `recover()` stopped and
  ` [recovered, repanicked]` where a recovered value was panicked again. Each line reads `panic: <value>`; a
  runtime-error exception is first mapped through `RuntimeErrorPanic.TryAsPanic`, so an integer divide by zero
  reports Go's `panic: runtime error: …` form;
- a blank line, the `goroutine N [running]:` header, and the traceback with Go's frame names and Go source
  positions. A frame the JIT inlined away is put back for an explicit `panic`
  ([how](../ConversionStrategies.md#a-partial-method-with-a-body-keeps-its-own-frame)). In a few shapes the
  traceback is shorter than Go's
  ([Limitations](../Limitations.md#what-converts-but-doesnt-behave-exactly-like-go));
- in a C# program that calls converted Go, the frames of the program's own C# as well, in stack order among Go's:
  `Namespace.Type.Method(...)`, the form Go gives a frame whose arguments it cannot show, and beneath it the C#
  file and line where the symbols have them, with no ` +0x` offset. Frames of .NET, of golib and of generated
  code stay out, so a converted Go program's report is unchanged. Only this report prints them: `runtime.Callers`,
  `runtime.Stack` and the fatal-error report show Go's frames alone. Under Native AOT a C# frame has its name and
  no line.
<!-- C# frames: src/core/runtime/managed_impl.cs `private static string? hostFrameName(System.Reflection.MethodBase method) =>`
     and `prefix.AddRange(collectGoFrames(frames, panic, host: true));` (J564, 2026-12-28, P3). Which frames: the
     outermost type is in no namespace go2cs writes into (`go`, `go2cs`), is not .NET's (`System`, `Microsoft`,
     `Internal`, by namespace or by assembly), is not a top-level type the C# compiler made, and is not written by
     go2cs-gen. Guards: GolibTests HostFramesInACrashTests; src/tests/CSharpConsumer checks 14 (a child process
     that panics three calls deep, in a callback from strings.Map, and in a goroutine); behavioral row
     CrashFramesAllGo (a program of Go alone: the frames are Go's and no more, under GOTRACEBACK single, none
     and all). history: the report of an
     index out of range in a C# method three calls deep was the panic line and `goroutine 1 [running]:` with no
     frame beneath, in 1.26.12.2 or earlier. -->
<!-- src/core/golib/runtime/CrashReport.cs:204 `oldest first, each after the first on a TAB, with <c> [recovered]</c>`;
     :285 `text.Append(repanicked[i] ? " [recovered, repanicked]" : " [recovered]");`. The traceback renderer is the
     converted runtime's (src/core/runtime/managed_impl.cs:235 `CrashReport.TracebackRenderer = crashTraceback;`).
     Guards: GolibTests CrashReportTests and CrashReportChainTests. Design record: docs/phase4/DESIGN-crash-report.md.
     history: the backstop once printed to stdout and called Environment.Exit(0), which polluted compared output and
     signaled false success to every caller; later it printed the first line alone, without the traceback. -->

The behavioral output-comparison harness validates this
differentially: the Go binary is the oracle, so exit codes must **match** (not be zero), stdout must
match, and the **first stderr line** must match — the remainder of Go's panic stderr is a
machine-specific goroutine stack trace, so only the first line is compared. (Guarded by the
`GoroutinePanicExitCode` behavioral test — a goroutine panics unrecovered while `main` blocks on a
channel receive; both binaries must exit 2 with `panic: goroutine boom` as the first stderr line and a
clean stdout.)

**A `main` that returns while a goroutine is panicking still gets the report.** `defer wg.Done(); panic(v)`
wakes `wg.Wait()` from inside the panicking goroutine's deferred calls, so `main` returns while that
goroutine has not reported yet. Go's `runtime.main` does not exit then. It waits while any goroutine runs a
panic's deferred calls (`runningPanicDefers`), and once a report has begun (`panicking`) it waits for the
report, so the program exits 2 with it (runtime/proc.go, issues 3934 and 20018).

A converted `main` is the CLR entry point and goroutines run on background threads, so left alone the runtime would
shut down under the panicking goroutine: exit 0 with an empty stderr. golib's `MainExit` runs Go's tail from
`AppDomain.ProcessExit`, which the CLR raises when `Main` returns:
- **The count.** A goroutine counts from the moment a panic starts running its deferred calls
  (`GoFrame.Capture`). It stops counting when its frame returns with no panic in flight (a recovery), when
  the goroutine ends, or when its fatal report begins.
- **The wait.** `main`'s return waits while the count is non-zero and a counted goroutine can still run. That is
  the question Go's 1000 yields answer: a goroutine that can run gets its turns, and a blocked one gets none.
  A goroutine parked, or inside a system call, releases `main` once the same block has lasted 1 ms. One that can
  run holds `main` until it has used 20 ms of its own CPU since the wait began, so a goroutine waiting behind
  other threads for a CPU is waited for. Its rethrow to its root takes a few milliseconds of that.
  <!-- src/core/golib/runtime/MainExit.cs:51 `take 1.2 to 1.8 ms from <c>GoFrame.Capture</c>`; the budget
       :95 `internal static readonly TimeSpan PanicDefersCpuBudget = TimeSpan.FromMilliseconds(20);`; the block
       :98 `internal static readonly TimeSpan BlockedConfirm = TimeSpan.FromMilliseconds(1);`; the guard
       :104 `internal static TimeSpan HangGuard { get; set; } = TimeSpan.FromSeconds(10);`; and the wall-clock
       fallback where the CPU cannot be read
       :90 `internal static readonly TimeSpan PanicDefersWait = TimeSpan.FromMilliseconds(20);`
       (docs/phase4/DESIGN-main-return-wait.md). -->
  A goroutine blocked in a slow recovering call, or in a deferred call, is not waited for, and neither does Go
  wait for one. One divergence from Go remains: a goroutine that can run but is given no CPU at all for 10 s stops
  being waited for. If a report has begun, `main` waits for the report and exits with its status.
- **Which report** (Go's `paniclk`): the first fatal start owns it. When `main` panics while a goroutine's crash
  is already under way, `main`'s backstop waits for the goroutine's report, which then ends the process, so the
  first line is the goroutine's, as in Go. Once the owner has reported, the waiting thread parks for good and never
  prints a second report; only an owner that never reports (60 s) lets it print its own.
- **An exit taken on purpose** (`os.Exit`, a fatal error, the backstop) goes through `MainExit.Exit` and owns its
  status, as Go's `exit` never consults the count.

(Guarded by the `GoroutinePanicAfterDeferredDone` behavioral test, which must exit 2 with Go's report, and by
`GoroutineRecoveringWhenMainReturns`, which prints nothing after `main` returns. GolibTests `MainExitPanicDefersTests`
pins the count and the wait's decision, sample by sample, and `ThreadCpuTimeTests` the CPU readings it rests on.)

## A panic VALUE renders through Go's `preprintpanics` rule — an `error` prints its message, not its address

The report above is only as useful as the value in it, and rendering that value is a rule of its own.
Go's runtime does not print the panic value directly: `preprintpanics` (runtime/panic.go) SUBSTITUTES
first — an `error` panic value becomes its `Error()`, a `Stringer` its `String()` — and only then is
the result printed. `PanicException` rendered `state?.ToString()`, so a converted `panic(err)` whose
value is a pointer-held error printed its ADDRESS:

```
panic: 0x211163e3340          // was
panic: open final.txt: code 13 // Go, and now
```

That is not a cosmetic divergence: a traceback exists to carry exactly the information the address
destroys. <!-- it cost a diagnostic round-trip on text/template's goodFunc rejection, whose message had to be
recovered by instrumenting the callee. --> The rule lives in `PanicException.PanicText` and both readers of a panic
value go through it (as `PanicException.Message`) — the unhandled-exception backstop above, and `debug.Stack`'s panic
line in `runtime/managed_impl.cs`.

**The `Stringer` arm is not redundant with `ToString()`.** A Go named type's generated `ToString()`
forwards to its UNDERLYING value (go2cs-gen's `InheritedTypeTemplate`), so `panic(2 * time.Second)`
would print `2000000000` where Go prints `2s`. The method is found the way golib's `error<T>` finds
`Error` — through the extension-method registry, which is where a converted Go method lives — and
the receiver shape is re-checked before the call, since the registry's precedence comparer can hand
back a `ж<T>`-declared method for a value receiver.

**Computed on first READ, not at construction**, because that is when Go computes it: `preprintpanics`
runs only once a panic has gone unrecovered and is about to print. A RECOVERED panic — `fmt`'s
catchPanic, `text/template`'s errRecover, every `defer func(){ recover() }()` in the corpus — must
therefore never call a user `Error()`/`String()` at all, which an eager render would do on every
panic in the corpus. `recover()` still hands back the value itself: the substitution is a PRINTING
rule, not a value rewrite. Go throws a fatal `"panic while printing panic value"` when the
substitution itself panics; reproducing the FATALITY from a `Message` getter would be worse than the
divergence it reports, so the text is returned instead. (Guarded by the `PanicValueRendering`
behavioral test — an unrecovered `panic(err)` whose first stderr line is compared against `go run`,
over a stdout half proving the recovered path is unchanged — plus `PanicValueTextTests` for the arms
one process cannot reach: Stringer, the failure text, and the laziness rule.)

## An IMPLICIT divide-by-zero panics with the runtime's OWN value, so it satisfies `runtime.Error`

Go's compiler lowers an integer division to a zero check plus `runtime.panicdivide()`, which panics
with `runtime.divideError` — a value whose dynamic type is the unexported `runtime.errorString`, and
which therefore satisfies the `runtime.Error` interface. go2cs instead lets the CLR raise
`DivideByZeroException` and maps it to a Go panic at the recover boundary
(`RuntimeErrorPanic.TryAsPanic`), so the panic carried only the message TEXT. That is invisible to
code which merely prints the recovered value, but it fails a type assertion — math/bits'
`TestDiv32PanicZero` asserts exactly that:

```go
} else if e, ok := err.(runtime.Error); !ok || e.Error() != divZeroError {
```

`Div32` divides without an explicit zero guard (unlike `Div`/`Div64`, which `panic(divideError)`
themselves), so its panic came from the hardware trap: `ok` was false, `e` was nil, and the test's
`e.Error()` then NRE'd.

golib sits UNDER the converted `runtime` package and so cannot name `divideError`, so the dependency
is **inverted**: golib exposes `RuntimeErrorPanic.IntegerDivideByZeroValue` and the runtime package
registers its own canonical value through a `[ModuleInitializer]` in the hand-owned
`runtime/panicvalues_impl.cs` bridge. An implicit (trapped) divide-by-zero then carries the *same*
value an explicit `panicdivide()` would — which is precisely Go's own invariant — and
`err.(runtime.Error)` resolves through the generated `errorString`→`Error` adapter.

A program that imports nothing, or only packages that do not reach `runtime` (`math`, `math/bits`,
`unicode`, `unicode/utf8`, `cmp`, `unsafe`), never loads that package, and nothing registers a value.
golib then raises one of its own (`runtime/RuntimeFallbackErrors.cs`): `errorString`, `plainError`,
`boundsError`, `TypeAssertionError` or `PanicNilError`, each an `error` with Go's text and a
`RuntimeError` method. So `recover().(error)`, `case error:` and an interface of the program's own with
`RuntimeError()` answer as in Go. The last two are pointers in Go and values here, so `%T` would print
them without the star, which a program that imports `fmt` never sees, since `fmt` loads `runtime`.

(The `DivideByZeroPanic` behavioral test prints the recovered value, which reads the same on either
path; the `runtime.Error`-typed path is guarded by math/bits' own Go test suite, `TestDiv32PanicZero`,
run through the converted test pipeline. The values of a program that never loads `runtime` are guarded by
`RecoverWithoutRuntime`, which imports nothing.)
<!-- history: 2026-12-22 (C3, claude/c3-conformance-4). Before, such a program recovered the text as a string, so
     `err, ok := recover().(error)` answered false. Found by Go's test/interface/embed3.go. -->

## `make([]T, len[, cap])` out-of-range panics are RECOVERABLE, with Go's messages

Go's `makeslice` panics recoverably for a negative or over-allocatable length/capacity — the
recovered value's text is `runtime error: makeslice: len out of range` (or `cap`; probed vs
`go run` — the recovered value is a `runtime.errorString`). golib's make path (the
`slice<T>(nint length, nint capacity, nint low)` constructor) raised
`ArgumentOutOfRangeException`/`OverflowException` for the same inputs — .NET exceptions
`recover()` cannot catch, so a deferred recover never ran and the process died. The constructor
validates first and throws `RuntimeErrorPanic.MakeSliceLenOutOfRange()` /
`MakeSliceCapOutOfRange()` (recoverable `PanicException`s carrying Go's message text), using
`Array.MaxLength` as .NET's `maxAlloc` equivalent. A capacity below the length, negative ones included,
panics `cap out of range` too. A written capacity binds to the two-argument `slice<T>(nint length, nint capacity)`,
because `-1` is the three-argument constructor's mark for "none given".<!-- 2026-12-21, i9
claude/i9-syncmap-go-equality: any smaller capacity was taken, `make([]int, 5, 3)` giving cap 3 and
`make([]int, 5, 0)` cap 5. --> The same validation class applies to the
hand-owned `internal/bytealg.MakeNoZero` (`bytealg_impl.cs`) — Go's runtime implementation of it
panics `len out of range` before allocating, and strings/bytes `TestRepeatCatchesOverflow`
recovers that panic and matches on `"out of range"` (`strings.Repeat` of a
near-`maxInt` product reaches `MakeNoZero` after passing Repeat's own overflow pre-checks).
Like the established golib runtime-panic convention, the panic STATE is the message string, not
an `error` value — a recovering type switch takes Go's `case error:` arm only in Go; both sides
converge on the same `err.Error()` text through the `fmt.Errorf("%s", v)` default arm. (Guarded
by the `MakeSlicePanicRange` behavioral test — in-range, negative, huge-length, huge-capacity and
capacity-below-length `make` under `recover()`, messages compared vs Go.)

## A panicked C# `string` boxes as Go `string` at golib's boxing boundary
Go's `panic` takes an `any`, so the panicked value's **dynamic type** is observable on the recover
side — `if p != "x"`, `err.(string)`, and `case string:` all test it. Two converted spellings hand
golib a bare C# `System.String` rather than a Go `@string`: a **string literal** (`panic("x")` — the
emission deliberately suppresses the `u8` suffix there, so the argument stays a C# literal) and a
**computed** C# `string` from hand-written C# code. Boxed as
`System.String`, such a value would match nothing on the recover side, which compares against `@string`:
sync's `testOncePanicX` reported the self-contradictory `want panic x, got x`.
<!-- history: the computed case was first met from a stub fmt.Sprintf returning C# string, since replaced by the
     converted fmt; three sync tests failed on it. -->

`builtin.panic(object)` — the single boxing boundary for the builtin — normalizes `string` to
`@string`. Choosing that layer over an emission-site `(@string)` cast is deliberate: the cast would
fix only the literal spelling, while the boundary covers literal, computed, and hand-owned callers
alike. It is a narrow normalization, not a coercion — a NAMED string type keeps its own identity
(a `/*@string*/` wrapper is not a C# `string`), and non-string values are untouched. `PanicException` applies
the same rule to a panic golib raises itself with a C# string, so its text answers `r.(string)` too. (Guarded by `PanicRecover`, extended with a
recover-side type switch over a literal, a computed, a variable, a named-string-type, an int, and a
no-panic case, output-compared vs Go.)

## A NIL-POINTER dereference is a RECOVERABLE panic, with Go's message
The same class as the `makeslice` arm above, for the most common Go runtime panic of all. Go's nil
dereference is recoverable and real code depends on it — sync's `TestNilPool` calls `Get`/`Put` on a
`var p *Pool` and asserts that `recover()` catches the panic. The converted equivalent (reading
`Ꮡp.Value` through a nil `ж<T>`, or any nil reference deref in emitted code) raises .NET's
`NullReferenceException`, which `recover()` could not see: the panic escaped past every deferred
recover and surfaced as an unrecoverable host error. `RuntimeErrorPanic.TryAsPanic` — the single
predicate every emitted frame's exception filter (`GoFrame.IsPanic`) and the process-level unhandled
handler share — maps it to `RuntimeErrorPanic.NilPointerDereference()`, whose text is Go's
verbatim `runtime error: invalid memory address or nil pointer dereference`.

This is faithful rather than lenient: Go recovers a genuine nil-deref bug exactly the same way, and
an *unrecovered* one still prints Go's message on stderr and exits 2 (the unrecovered-panic arm
above). (Guarded by the `NilPointerPanic` behavioral test — a nil pointer-receiver method call, a
nil struct-pointer field read, and a nil map/slice-of-pointer element deref, each under `recover()`
with the recovered text compared vs Go, plus an unrecovered control.)

## What .NET cannot do is a panic that names it
Converted code can ask .NET for something it cannot do, where Go has nothing to refuse: a Native AOT program
holds no compiled code for a type `reflect` makes at run time, or an operation does not exist on the system. .NET
raises a `NotSupportedException` (or its `PlatformNotSupportedException`). A Go program recovers from what it calls: an
HTTP server's handler, a plugin, a test. So the adoption point, `RuntimeErrorPanic.TryAsPanic`, makes it a panic whose
value is a string, not a `runtime.Error`: Go raises none there. The text gives the reason, then .NET's own sentence:

- `go2cs: this Native AOT program holds no compiled code for the types this operation needs: ...`, when dynamic code is
  unsupported and the exception came from .NET's reflection;
- `go2cs: .NET does not support this operation on this system: ...`;
- `go2cs: .NET does not support this operation: ...`.

Unrecovered, it ends the program as a panic does, with that text and exit code 2. A failure inside a C# static
initializer arrives as a `TypeInitializationException`, again on every later use of the type, and the refusal or Go panic
inside it is what `recover()` sees. The exception is a converted package's own class: Go initializes a package before
`main`, where no `recover` of the program is waiting, so either one there still ends the program, reported by name.

golib's own refusals are `PanicException`s by name. An `InvalidOperationException` or a `NotImplementedException` means that
go2cs itself is broken (a missing registration, a function with no body), and stays outside `recover()`. A test host still
contains a refusal on a goroutine as that test's failure.
<!-- src/core/golib/runtime/RuntimeErrorPanic.cs, TryAsPanic, HostRefusal and HostRefusalText; the containment:
     src/core/golib/runtime/Goroutine.cs, CanContain. Guards: behavioral row RecoverHostRefusal (equal to go run on the JIT
     and Native AOT linux-x64), GolibTests HostRefusalPanicTests, GoroutineRootPanicTests and BackstopCrashOutputTests. -->

## Named-delegate and builtin callees keep the lambda form
A zero-argument deferred/goroutine'd call whose callee is a **named func type** (`defer cancel()`
with `cancel context.CancelFunc`, net dial) cannot take the bare trimmed method-group form —
the named type is a DISTINCT C# delegate with no conversion to the `Action` golib expects
(CS1503) — so the invocation stays wrapped: `defer(() => cancelʗ1(), ref ᒐ)` / `goǃ(() => f())`.
A **builtin** deferred WITH arguments (`defer close(returned)`) is generic with `in` parameters,
so its method group neither infers nor converts to `Action<T>`; the temp-param lambda keeps
`defer`'s eager-argument evaluation: `defer(ᴛ1 => builtin.close(ᴛ1), returned, ref ᒐ);` (net
`dial.cs`). (Guarded by `DeferCallOrder`'s stopFn + close(drained) shapes, output-compared vs Go.)

## An argument of a defined type is cast to the parameter's unnamed type
Go assigns a value of a defined pointer, slice, map, channel or array type to the unnamed type under it, and the reverse.
A direct C# call converts it implicitly, but `goǃ(f, x)` and `defer(f, x, ref ᒐ)` infer their type arguments from `x`
alone, and `Action<PS>` does not take the method group `f(ж<dch>)` (CS0123). The argument is cast, so `go split(U)` with
`type PS *dch` and `func split(in *dch)` is `goǃ(split, (ж<dch>)(U))`. (Guarded by `GoTestProgramShapes`; found by Go's
`test/chan/powser1.go`.)

## A value-returning goroutine callee is wrapped in a discarding lambda
Go's `go f(…)` discards `f`'s result. Every `goǃ` runtime overload takes a **void** `Action<…>`
delegate, so a value-returning callee passed as a bare method group binds no overload (CS0407 "no
overload matches the delegate" — x/net/nettest `conntest.go`'s `go chunkedCopy(c2, c2)`, where
`chunkedCopy(io.Writer, io.Reader) error` returns `error`). `visitGoStmt` resolves the callee
signature and, when it returns a value, keeps the invocation inside a lambda so the result is
discarded — an expression-bodied lambda over a value-returning call converts to `Action` (the same
form the variadic path, e.g. `go fmt.Println(…)`, already emits):

<!-- illustration: not converter output -->
```csharp
go chunkedCopy(c2, c2)          -> goǃ((ᴛ1, ᴛ2) => chunkedCopy(ᴛ1, ᴛ2), c2, c2);   // param callee
go q.conn.HandshakeContext(ctx) -> goǃ((ᴛ0, ᴛ1) => ᴛ0.HandshakeContext(ᴛ1), Ꮡq.Value.conn, ctx); // selector method
go c.Close()                    -> goǃ(() => c.Close());                             // nullary callee
```

This parallels the **defer** case. Both `defer` and `goǃ` carry sixteen `Func<…, TResult>` twins (arities 1 through 16)
alongside their `Action` rungs, so a value-returning method group *with arguments* binds either
directly; neither has a nullary `Func<TResult>` rung, so a nullary value-returning callee takes the
`() => call()` discard on both sides (see *Deferred calls whose callee returns a value* below). The
converter's remaining discarding wraps cover the shapes a method group cannot express here — a
value-returning callee reached through a selector or parameter, and the CS1113
value-receiver-extension case below, whose reason is delegate *creation* rather than the callee's
result. Func-literal callees and `void`-returning method groups are untouched (`goǃ(() => { … })`,
`goǃ(emit, out)`).

The runtime's `Func` twins are what make one shape expressible at all: a func-literal callee that
*returns a value*. `go func(ln Listener) (retErr error) { … }(ln)` (net `sendfile_test`) emits its
literal with an explicit `error` return type, because a named result set by a `defer` needs one, and
no `Action<Listener>` overload accepts it (CS8934). Wrapping it in the converter would mean
suppressing the literal's own return type and rewriting its trailing `return retErr;` — rewriting a
correct emission to fit a runtime gap. The `Func` siblings fix that shape, and every other one, at
the seam where Go's rule actually lives: `go f(…)` discards results, for **any** `f`. A void lambda
or method group cannot bind `Func<TResult>` at all, so no existing call site is affected. (Guarded by
the `GoStmtValueReturn` behavioral test — value-returning nullary, single-, multi-param, multi-result
and func-literal goroutine callees, output-compared vs Go.)

A **VALUE-receiver method callee** forces the same lambda forms even when void and
arity-matching: every Go named type emits a C# struct and the method an extension on it, and C#
forbids constructing a delegate from an extension method over a **value-type receiver** (CS1113 —
net/http/httputil's `go spc.copyToBackend(errc)`, `switchProtocolCopier`). So
`goǃ(spcʗ1.copyToBackend, errc)` becomes `goǃ(ᴛ1 => spcʗ1.copyToBackend(ᴛ1), errc)` and a nullary
`go vs.ping()` keeps its invocation (`goǃ(() => vsʗ1.ping())`). The receiver snapshot (`spcʗ1`)
still evaluates at go-statement time. A value receiver that is not a plain identifier (`go v[i].ping()`)
is passed as the thunk's `ᴛ0` instead (see
[the element and field receiver section](#a-deferred-or-spawned-call-evaluates-an-element-or-field-receiver-at-the-statement)). An INTERFACE-receiver method group is excluded (a genuine C#
instance method binds delegates fine), and pointer receivers keep the box-group machinery
(`pointerReceiverBoxMethodGroup` — `ж<T>` is a class, so its group is delegate-legal). (Guarded by
`GoStmtReceiverLambda`'s `valueSender` arms — value-receiver argument and nullary go-statements
with blocking-receive completion proof, output-compared vs Go.)

## A func-literal ARGUMENT of a deferred call hoists its captures before the call
When a deferred call's **callee** is itself a func literal (`defer func() { … }()`), that literal's
lambda-capture snapshots (`var sʗ1 = s;`) are threaded to a builder emitted *before* the `defer(…)`
call. But when the deferred callee is an ordinary call whose **argument** is a capturing func literal —
x/net/nettest `conntest.go`'s `defer once.Do(func() { stop() })` — the argument literal's snapshot
declarations were dumped inline into the deferred call's argument list, an invalid statement
mid-expression (`defer(Ꮡonce.Do,` `var stopʗ1 = stop;` `() => …)` → CS1001/CS1002/CS1003/CS1026).
The hoist sink (`lambdaContext.deferredDecls`) is provided **unconditionally** in `visitDeferStmt`,
not only for the func-literal-callee case, so `convFuncLit` (reached via convCallExpr → convExprList →
the argument's `LambdaContext`) routes any argument literal's captures to it, and they are emitted before
the call — the guard's `defer run(func(){ pf.x = 77 })` shape:

<!-- source: src/tests/Behavioral/FuncLitArgCapture/main.cs:67-70 -->
```csharp
var pfʗ1 = pf;
defer(run, [GoFunc("deferArgCapture.func1")] () => {
    pfʗ1.x = 77;
}, ref ᒐ);
```

The empty builder is inert for a deferred call with no capturing func-literal argument (zero golden
churn — the behavioral corpus is byte-identical), and a deferred call whose own arguments are plain
captures keeps its existing pre-call `generateCaptureDeclarations()` emission. (Guarded by the
`FuncLitArgCapture` extension case 14 — a func literal passed as the argument of a deferred `run(…)`
call capturing a local pointer, whose deferred write lands through the shared pointer box, output-compared
vs Go.)

## A func-literal ARGUMENT of a go or defer call is typed for golib's inference
golib's `defer` and `goǃ` are generic: their type parameters are inferred from the arguments, not
from the callee's parameter types. A func literal renders as a lambda, and a lambda gives C# nothing
to infer from in two cases. When the parameter is a NAMED func type, the lambda's natural
`Func<…>`/`Action<…>` type is never the delegate that type declares. When the literal has results and
an arm renders `default` (a `nil` error), the lambda has no natural type at all. client-go's
`go wait.PollImmediateUntil(d, func() (bool, error) {…; return false, nil }, stopCh)` hits the
first case: CS1660, CS1593, CS1503.

A named func-type parameter casts the literal to its delegate, the way Go's assignment converts it,
spelled through the importer's alias for another package's type and with the type arguments for a
generic one. An unnamed parameter needs no cast, because `Func<…>` already is its delegate, so the
literal instead states its declared result type, as Go's literal does (`func() (bool, error)`). Each
element of a variadic tail binds the element type:

```go
go poll(1, func() (bool, error) { return true, nil }, done)          // c ConditionFunc
go pollPlain(func() (bool, error) { return false, nil }, done)      // c func() (bool, error)
go lib.Poll("lib go", func() (bool, error) { return true, nil }, done)
go lib.ReportPlain(func() lib.Status { return 5 }, done)           // f func() Status
go runCheck(func(i int) bool { return i%2 == 0 }, done)            // c Check[int]
```
<!-- source: src/tests/Behavioral/GoDeferFuncLitDelegateArg/main.cs:65, 69, 88, 102, 106 -->
```csharp
goǃ((ᴛ1, ᴛ2) => poll(1, ᴛ1, ᴛ2), (ConditionFunc)([GoFunc("main.func1")] () => (true, default)), done);
…
goǃ(pollPlain, [GoFunc("main.func2")] (bool, error) () => (false, default), done);
…
goǃ((ᴛ1, ᴛ2) => lib.Poll("lib go", ᴛ1, ᴛ2), (lib.ConditionFunc)([GoFunc("main.func6")] () => (true, default)), done);
…
goǃ(lib.ReportPlain, [GoFunc("main.func9")] lib.Status () => 5, done);
…
goǃ(runCheck, (Check<nint>)([GoFunc("main.func10")] (nint i) => i % 2 == 0), done);
```

The stated result type is the same remedy `convFuncLit` already applies where a generic Go callee
infers a type argument from a literal (`sync.OnceValue`); here golib's `defer`/`goǃ` are the generic
callee. It is written only for go and defer arguments: the same literal at a plain call is
target-typed by the parameter and keeps its present emission. An unnamed parameter with no results
needs neither form, since a block-bodied `Action` lambda always has a natural type. (Guarded by
`GoDeferFuncLitDelegateArg`: named, unnamed, foreign, generic, method-value, variadic and deferred
sites plus the plain-call control, proven failing-first at master. `DeferGoMethodValueArgs` gained the
stated result on its one existing unnamed site, `defer run(func() int {…})` → `nint () => {…}`.)

## An untyped `nil` argument of a go or defer call is cast to its parameter's type
The same inference reads every eager argument, and an untyped `nil` gives it little. Converted, `nil` is golib's
`nil` (a `NilType`) where its target is a pointer, and the typeless `default` everywhere else: a slice, a map, an
interface, a func or a channel. A method group needs a cast for either: `NilType` would infer the type parameter as
`NilType`, which no method group matches (CS0123, `os/exec_windows`' deferred `DuplicateHandle(…, nil, …)`). The
lambda form, which a callee with results or a value receiver takes, cast nothing, on the reading that `NilType`
binds through its own conversions. That holds for a pointer slot, where the lambda's parameter is inferred as
`NilType` and converts at the call inside it. A `default` has no type to infer from, so C# reports that the type
arguments cannot be inferred (CS0411), or CS1503 once a later argument fixes them. x/crypto ssh's mux test spawns
`go a.SendRequest("hello", false, nil)`, whose last parameter is `[]byte`.

So every untyped `nil` that converts to anything but a pointer is cast to its parameter's type, in both forms. A
pointer slot keeps golib's visible `nil`. `unsafe.Pointer` is not a Go pointer type (`*T`), so it takes the cast as
well, which is harmless: its C# type converts from `NilType` like the others.

One pointer slot takes the cast too: a parameter that the callee takes by `ref` (`store[T any](p *T, x T)`), since the
lambda reads the argument through `DerefOrNull()`, a method of the box that `NilType` does not have:
`defer(ᴛ1 => store<nint>(ref ᴛ1.DerefOrNull(), 1), (ж<nint>)(nil), ref ᒐ)`. (Guarded by `GenericNilArguments`.)

```go
go a.send("hello", nil)          // send(name string, payload []byte) (bool, error)
go b.slots(nil, nil, nil, nil)   // value receiver: map, error, func, chan
go raw(nil, nil)                 // raw(p unsafe.Pointer, m MyMap) int, with type MyMap map[string]int
go ptr(nil, 1)                   // ptr(p *int, tag int) error
```
<!-- source: src/tests/Behavioral/GoDeferNilLambdaArg/main.cs.target:62, 67, 75, 79 -->
```csharp
goǃ(ᴛ1 => aʗ1.send("hello", ᴛ1), (slice<byte>)(default));
…
goǃ((ᴛ1, ᴛ2, ᴛ3, ᴛ4) => bʗ1.slots(ᴛ1, ᴛ2, ᴛ3, ᴛ4), (map<@string, nint>)(default), (error)(default), (Func<nint>)(default), (channel<nint>)(default));
…
goǃ((ᴛ1, ᴛ2) => raw(ᴛ1, ᴛ2), (@unsafe.Pointer)(nil), (MyMap)(default));
…
goǃ(ᴛ1 => ptr(ᴛ1, 1), nil);
```
<!-- G, 2026-12-15: the CS1929 test-side family's converter seat (claude/g-go-nil-lambda). Red at 2fee9c02ae on the
     row: CS1503 x1, CS0411 x2, CS1593 x1 (the last a follow-on of the unbound overload). The x/crypto ssh test
     project's one CS1929 (mux_test, SendRequest) sat on this launch and was gone with the fix, the project
     building with 0 errors. A corpus census at master found no lambda-form launch with an eager nil outside a
     pointer slot. -->
(Guarded by `GoDeferNilLambdaArg`: go and defer, a pointer method with results, a value-receiver method and a
function with results, nil for a slice, map, error, func, chan, unsafe.Pointer and a named map type, the pointer-slot
control and the method-group control, output-compared vs Go.)

## A PARENTHESIZED func-literal callee is the bare literal
`go (func() { … })()` (gopkg.in/check.v1's `forkCall`) and `defer (func() { … })()` name the same callee
as their unparenthesized forms, and emit the same C#. Three places used to test the callee for a func
literal without looking through the parentheses: `visitGoStmt`/`visitDeferStmt` prepared the statement's
captures as for an ordinary callee, the capture analysis did not treat the literal's body as a closure
body, and `convCallExpr` rendered the callee through `convParenExpr`, which drops the hoist sink. The
literal's capture copies were then written inside the call (`goǃ((` `var doneʗ2 = doneʗ1;` `() => …`,
CS1002/CS1003/CS1026/CS1513, with `doneʗ1` never declared). All three unwrap the parentheses, so
the copy is a statement before the call and the deferred literal reads its variables by reference:

<!-- source: src/tests/Behavioral/ParenFuncLitGoDefer/ParenFuncLitGoDefer.cs.target:16-23 -->
```csharp
    var doneʗ1 = done;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*runner).fork.func1")] () => { GoFrame ᒐ = default; try {
        var doneʗ2 = doneʗ1;
        defer([GoFunc("(*runner).fork.func1.1")] () => {
            doneʗ2.ᐸꟷ(true);
        }, ref ᒐ);
        dispatch(c);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
```

(Guarded by `parenFuncLitGoDeferCallee_test.go` and the `ParenFuncLitGoDefer` behavioral test, which
runs the `forkCall` shape and a deferred literal that observes a later reassignment, output-compared vs
Go.)

## A PARENTHESIZED method callee is the plain call
`(o.Read)()`, `go (p.Report)(c)` and `defer (r.Move)(100)` are the same calls as `o.Read()`, `go p.Report(c)` and
`defer r.Move(100)`: the parentheses select nothing and bind nothing. go2cs rewrites each such call to its plain
form once, before any analysis reads the package (`normalizeParenMethodCalls`, parenMethodCalls.go), so the go and
defer lowerings, the receiver-address analysis and the call emission all see one form. A parenthesized func VALUE
is rewritten the same way: a func-typed field, `(f.fn)()`, a qualified function, `(fmt.Println)(x)`, and a local
func, `(twice)(4)`. So are an instantiated generic, `(gen[int])(9)`, and an index, `(fs[0])()`. A conversion,
`(T)(x)`, `(time.Duration)(5)` or `(box[int])(b)`, keeps its parentheses: its code is the same as `T(x)`'s, and
the source text echoed beside a folded constant keeps Go's spelling, `/* unsafe.Sizeof((any)(nil)) */` (runtime's
mfinal.go). A parenthesized type expression such as `(*T)(x)` keeps them too. (A
conversion to a func type literal that is called at once, `(func(int) int)(double)(8)`, is grouped so that the call
applies to it; see [Zero values](nil-and-zero-values.md#a-nil-converted-to-a-func-type-literal-is-that-delegates-typed-nil).)

Read as written, the selector reached the converter as a method VALUE: `(() => oʗ1.Read())()`, which C# cannot
call (CS0149), and which past another package's unexported embed names a field C# keeps internal (CS0122).
Unwrapping it only where the call is emitted was not enough, because the other passes still read the
parenthesized form: `go (p.Send)(c)` lost its bound lambda (CS1503), `defer (r.Move)(100)` lost the receiver's
box (CS1503, CS1620, CS1615), and `(sb.WriteString)("built")` on a local nothing else addresses left the local
unboxed (CS1929). A func value kept its parentheses in C#, which reads a parenthesized dotted name before `(` as
a cast: `(f.fn)()` was CS1525, `(f.add)(2)` CS0118, and `(strings.ToUpper)("q")` CS0426. An instantiated
generic reached C# as `(gen<nint>)<nint>(9)`, CS0119, and `(two[string, int])("k", 1)` was CS1002 and CS1525.
Each now emits as its plain twin:

<!-- source: src/tests/Behavioral/PromotedPointerEmbedUnexportedTail/main.cs.target:109, 189, 194 -->
```csharp
    defer(Ꮡr.Move, (nint)100, ref ᒐ);
…
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Report(ᴛ1), (~ppʗ1), sent.AsSendOnly());
…
    Ꮡsb.WriteString("built");
```

(Guarded by `parenMethodCalls_test.go`, which converts each parenthesized go, defer and plain call beside its
plain twin and requires the same emission, and by the `PromotedPointerEmbedUnexportedTail` behavioral test, whose
parenthesized calls go through a pointer, a pointer embed past another package's unexported embed, a value, a
deferred pointer-receiver method on a local, a local `strings.Builder`, func-typed fields one and two hops deep,
a qualified function, a local func and a deferred func-typed field, output compared with Go. The unit test's
`parenGeneric` twin holds one- and two-argument instantiations, an index callee, deferred and spawned, and three
conversions; `parenBuiltin` holds sixteen builtins, `(panic)(err)` deferred and terminating, `(recover)()`,
`(len)(s)` and `(unsafe.Sizeof)(err)` among them; `ifaceSize` pins the echoed `(any)(nil)`.)

## Defer/go EAGER arguments follow the enclosing closure's capture renames
Go evaluates a deferred (or spawned) call's function value and arguments **at statement time, in the
enclosing scope**. The defer/go emission enters its own lambda-conversion state (its callee snapshots
need a fresh remap set), but that fresh state previously hid the ENCLOSING lambda's capture renames
while the eager arguments rendered: inside an IIFE that snapshot-captured a heap-boxed outer local
(`var baseʗ1 = @base;`), the argument of `defer func(t Tally) { … }(base)` emitted the raw ref-local
`@base` — uncapturable in the IIFE's C# lambda (CS8175) — with the snapshot left declared but unused;
where the raw name IS capturable (a reference-typed local — net/http `transport.go`'s
`defer close(didReadResponse)` inside a `go func() { … }` lambda), it silently bypassed the snapshot
every other read in that body uses. `visitDeferStmt`/`visitGoStmt` enter through a **seeded**
variant (`enterDeferGoLambdaConversion`) that copies the enclosing lambda's renames into the fresh
state, so the arguments render exactly like any other expression in the enclosing body:

<!-- source: src/tests/Behavioral/DeferArgEnclosingCapture/main.cs:32-37 -->
```csharp
var baseʗ1 = @base;
func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
    defer([GoFunc("main.func1.1")] (Tally t) => {
        report("deferred:", t, 4);
    }, baseʗ1, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
```

`prepareStmtCaptures` still OVERRIDES the statement's own captured-callee entries afterward (their
defer-time snapshots), and a function-level defer/go — no enclosing lambda — is untouched (the seed
set is empty). <!-- Whole-stdlib footprint at landing: net/http transport.cs alone, where the deferred
close argument became the goroutine lambda's didReadResponseʗ1 (semantically neutral there: both
names alias one channel object; the fix matters for ref-local-boxed value locals). --> (Guarded by the
`DeferArgEnclosingCapture` behavioral test — a heap-boxed struct local passed eagerly to a deferred
func literal, a deferred NAMED callee, and a go-statement literal, each inside an IIFE, with the
mutations landing on the deferred copies and the source read back untouched, output-compared vs Go.)

## A call that a defer/go statement makes at once writes to the variable itself
Go makes two kinds of calls while it runs the `defer` or `go` statement: the calls in its arguments, `defer show(bump(&x.n, 7))`,
and the calls that produce the function to run later, `defer pick(&x.n)()` and `defer s.lock()()`. C# makes them at the statement
too, outside every lambda, so a variable that has no box is passed by `ref`, as in any other statement:

<!-- source: src/tests/Behavioral/DeferGoAddressedOperand/main.cs.target:164, 191, 204, 339 -->
```csharp
    defer(show, bump(ref x.n, 7), ref ᒐ);
…
    defer(show, bump(ref b[at(1)], 7), ref ᒐ);
…
    defer(show, bump(ref builtin.nonnil(ref p).n, 7), ref ᒐ);
…
    defer(pick(ref x.n), ref ᒐ);
```

- **An argument.** The arguments are converted as if they stood in a lambda, where a `ref` to a local of the function is not
  allowed, so an address there goes through the variable's box. That form is kept for a variable that has a box. Escape analysis
  gives none to a local or a parameter whose address goes only to `ref` parameters, and the address was then taken of a copy,
  `Ꮡ(x).Ꮡn`, so the write was lost without a word. For an array element and for a field of a `ref` pointer parameter it named a
  box that does not exist (CS0103).
- **The function to run later.** A statement copies the variables that its callee reads (`var xʗ1 = x;`), because some forms read
  them when the function runs. Not copied is a variable that a call made at the statement gets the address of: `&x.n`, a slice of
  an array variable, `x.k[:]`, or the receiver of a pointer method, `x.next()`. That call wrote to the copy. The call can stand
  in the callee, `defer pick(&x.n)()`, or in an argument beside a callee that reads the variable at the statement too,
  `defer see(x.n)(bump(&x.n, 5))` and `defer x.funcs[1](bump(&x.n, 5))`. The receiver of the deferred call itself, `x` of
  `defer x.close()`, keeps the rules of the sections below.

(Guarded by the `DeferGoAddressedOperand` behavioral test, output compared with Go: each kind of place as an argument, in the
callee and in both, for a local, a parameter, a named result, a loop variable and a variable shared with a closure, under
`defer` and `go`, and `defer s.lock()()` with a mutex in the struct.)

## A func-literal ARGUMENT inside an `if`/`for` condition hoists its captures before the statement
The same capture-snapshot hazard occurs when a capturing func literal is passed as a call argument
**inside a condition**. `go/types` is dense with this shape — `underIs(t, func(u Type) bool { … })`,
`typeSet().is(func(t *term) bool { … })` — and the literal's snapshot declarations (`var suʗ1 = su;`)
are statements, invalid inside the condition expression. `visitExprStmt` / `visitAssignStmt` already
route such decls to a pre-statement hoist buffer (`v.hoistedDecls`), but `visitIfStmt` and
`visitForStmt` converted the condition with `convExpr(cond, nil)` and no hoist target, so the decls
were dumped inline into the condition (`if (tpar.underIs(` `var suʗ1 = su;` `(ΔType u) => { … }))` →
CS1003/CS1026/CS1002/CS1022/CS1513). Both statement emitters
convert the condition into a hoist buffer and write any collected decls on their own lines **before**
the `if`/`for`, mirroring `visitExprStmt`:

<!-- source: src/tests/Behavioral/FuncLitCaptureInCondition/main.cs.target:63-66 -->
```csharp
    var lookupʗ1 = lookup;
    if (anyMatch(vals, [GoFunc("main.func1")] (nint u) => lookupʗ1[u])) {
        fmt.Println("if:", true);
    }
```

The condition is converted **after** an `if`/`for` init clause (preserving capture-counter ordering),
and the `if`-with-init sub-block hoists between the init and the `if`. The traditional `for` reuses the
existing `ForVarInitMarker` slot — the hoisted condition decls are emitted at the same pre-`for` position
as the for-init heap allocations. The hoist buffer is empty for a condition with no capturing func-literal
argument, so the behavioral corpus is byte-identical.
<!-- At landing: the stdlib deltas were go/types files (under.cs, builtins.cs, expr.cs, index.cs, instantiate.cs) and
     a crypto/tls slices.ContainsFunc call; go/types had ~63 CS100x/CS1026 from this one construct. Clearing that
     syntax-error layer surfaced deeper semantic defects in go/types then (a map[token.Token]func() mis-lowered to a
     malformed explicit-interface IDictionary/ICollection implementation, named-slice wrappers not satisfying
     IArray.Source, token resolution). --> (Guarded by `FuncLitCaptureInCondition` — a func literal
capturing an enclosing map, passed as an argument inside a plain `if` condition, an `if` condition with
an init clause, a traditional `for` condition, and a while-style `for` condition, all output-compared vs
Go.)

## A func-literal ARGUMENT inside a return expression hoists its captures before the `return`

The third statement position with the same hazard: a capturing func literal passed as a call argument
**inside a return expression** — net/http's `findHandler` returns
`HandlerFunc(func(w ResponseWriter, r *Request) { … allowedMethods … }), "", nil, nil`, and traceviewer's
`MainHandler` returns `http.HandlerFunc(func(){ … views … })`. A **direct** func-literal result threads
`lambdaContext.deferredDecls` (the go/defer/return channel in `convFuncLit`), but a literal nested as a
call **argument** falls back to the pre-statement hoist sink, which `visitReturnStmt` never provided —
the snapshot declaration was dumped inline inside the return expression (10 syntax errors in `server.cs`,
a 4-error cascade in traceviewer). `visitReturnStmt` provides the same hoist buffer as
`visitExprStmt`/`visitIfStmt`/`visitForStmt` and splices it before the `return` through its existing
`DeferredDeclsMarker` slot (ahead of any deferred tuple-deconstruction temps):

<!-- source: src/tests/Behavioral/ReturnTupleFuncLitArg/main.cs.target:15-18 -->
```csharp
    var allowedʗ1 = allowed;
    return (new handler([GoFunc("makeHandlers.func1")] (@string msg) => {
        fmt.Println(allowedʗ1[0] + ":" + msg, len(allowedʗ1));
    }), "label", default);
```

The buffer is empty for a return with no capturing-literal argument, so the behavioral corpus is
byte-identical. (Guarded by `ReturnTupleFuncLitArg` — a slice-capturing literal as a call argument inside
a three-result return tuple, and a map-capturing one inside a single-result return, output-compared vs
Go.)

## A func literal inside a RANGE expression hoists its captures before the loop

The fourth statement position, and the one the table-driven test idiom lands on constantly:

```go
for _, test := range []struct {
    desc string
    f    func()
}{
    {desc: "WithCancel(bg)", f: func() { c, cancel := WithCancel(bg); cancel(); <-c.Done() }},
    …
} {
```

The literal's snapshot declaration (`var bgʗ1 = bg;`) is a **statement**, and the composite-literal
element position it would be written into is pure expression context. `visitRangeStmt` converted the
range expression with `convExpr(rangeStmt.X, nil)` — no hoist target — so the decl was dumped inline
after the `f:` argument name, and the whole file died in a syntax cascade (`context`'s `x_test.cs`:
CS1003/CS1026/CS1002/CS1513/CS0106 ×195, from `TestAllocs` and `TestCause` alone).

`visitRangeStmt` converts the range expression into a hoist buffer and **splices** the collected
decls in at the statement's own start — it records that offset before conversion and inserts there
afterwards (`spliceOutput`, the positional twin of `replaceMarker`), because the `foreach` header is
emitted much further down through a dozen different arms:

<!-- source: src/core/context/x_test.cs:381-382, 386, 389, 416-425, 436 -->
```csharp
    var bg = Background();
            var bgʗ1 = bg;
            …
            var bgʗ3 = bg;
    …
    foreach (var (_, test) in range(new TestAllocs_type[]{
        …
        new(
            desc: "WithCancel(bg)",
            f: [GoFunc("TestAllocs.func4")] () => {
                var (c, cancel) = WithCancel(bgʗ3);
                cancel();
                ᐸꟷ(c.Done());
            },
            limit: 5D,
            gccgoLimit: 8D
        ),
    …
    }.slice())) {
```
<!-- excerpt of src/core/context/x_test.cs (TestAllocs); the hoisted snapshots keep the splice's own indentation. -->

The buffer is empty for a range expression with no capturing func literal, so the behavioral corpus is
byte-identical. (Guarded by `RangeExprFuncLitCapture` — slice- and map-capturing literals as struct
fields of a ranged composite literal, plus a bare `[]func(string)` element list, output-compared vs Go;
its A/B reproduces the cascade exactly.)

**The class, stated once:** `visitExprStmt`, `visitAssignStmt`, `visitIfStmt`, `visitForStmt`,
`visitReturnStmt`, `visitValueSpec`, `visitRangeStmt`, `visitSendStmt` and the `select` comm-clause
operands each provide the pre-statement sink (the send and `select` sinks are described in
[Shadowing](shadowing.md#the-capture-snapshot-is-a-statement-so-every-position-that-can-hold-a-func-literal-owes-it-a-hoist-target)).
The statement kind that still does not — a `switch` tag — has no
demonstrated corpus site, and would repeat this failure exactly. It is deliberately not widened
speculatively: the tell that one has been reached is a syntax cascade whose first error sits on the line
after a `<name>:` argument label.
## The enclosing statement's hoist buffer does NOT extend into a literal's BODY

Those four positions all work the same way: the enclosing statement opens a hoist buffer, and a
capturing func literal inside it writes its snapshot declarations there. The buffer is a valid position
for **that literal's own** captures — they name bindings from the enclosing scope, which exists before
the statement. It is not a valid position for anything the literal's **body** hoists: a statement inside
the body opens its own buffer, and a nested literal whose captures name a binding declared *inside* this
body would be declared outside it.

`time`'s `BenchmarkStaggeredTickerLatency` nests three levels of `b.Run(…, func(b *testing.B){…})`. The
middle literal `make`s a `stats` slice; the innermost `go func(…)` captures it. The snapshots landed in
the OUTER literal's `b.Run(…)` statement buffer — two blocks above the declaration:

<!-- illustration: not converter output -->
```csharp
for (nint tickersPerP = 1; …; tickersPerP++) {
    nint tickerCount = gmp * tickersPerP;
    var statsʗ1 = stats;                      // CS0103 — `stats` is declared below, inside bΔ2
    bΔ1.Run(…, (ж<Δtesting.B> bΔ2) => {
        var stats = new slice<…>(tickerCount);
```

`convFuncLit` detaches `v.hoistedDecls` for the duration of the body walk and restores it after, so
a nested hoist can only reach a position inside the body. The literal's own captures are unaffected —
they are flushed before the body is converted, while the enclosing buffer is still installed. (Guarded
by `FuncLitArgCapture` case 15.)

Handling Go `defer` / `panic` / `recover` is what the FRAME above is for: the body is emitted inline in `try`/`catch`/`finally` beside a [`GoFrame`](https://github.com/ritchiecarroll/go2cs/blob/master/src/core/golib/GoFrame.cs) local that holds this call's defer list. `panic` is the global [`panic`](https://golang.org/pkg/builtin/#panic) built-in and `recover` the global [`recover`](https://golang.org/pkg/builtin/#recover) (both a `using static go.builtin`). A function that neither directly nor indirectly (through a deferred lambda) uses `defer`/`recover` gets no frame at all -- the scope is per function, so a `main` that merely calls `f()` is emitted as a plain method body.

* **Named results + defer.** See *The named-result form* above: the results are declared before the `try` and read back after the `finally`, and every exit inside leaves through a `goto`.
* **IIFEs.** An immediately-invoked function literal that itself uses defer/recover carries its own frame inside its own lambda, invoked through golib's `func` (`func(() => { GoFrame ... })()`), so its defers are its own -- while its `recover()`, being a static call, still reads the thread's panic state rather than any handle on a frame.
* **A `return` emits against ITS OWN function's results, not the enclosing function's.** A bare `return` in a function with named results emits `return (n, ok);` (the named results). A *nested function literal* must be converted against its **own** signature -- otherwise a bare `return` inside a **void** closure would inherit the enclosing function's named results and emit `return (n, ok);` into a `void` lambda (CS8030, "anonymous function converted to a void-returning delegate cannot return a value"). Runtime `mprof.goroutineProfileWithLabelsSync` (named `(n, ok)`) passes `forEachGRace(func(gp1 *g) { ...; return; ... })` -- the void closure's bare returns must stay `return;`. The return signature is tracked separately from `currentFuncSignature` (which stays the *enclosing* function's, so the receiver/parameter detection still resolves a **captured** pointer parameter -- an outer parameter -- correctly): `convFuncLit` sets a dedicated return-signature to the literal's own signature with save/restore, and `visitReturnStmt` emits results against it. (Guarded by the `ClosureBareReturnNamedResults` behavioral test -- a void closure with bare returns nested in a named-results function, output verified vs Go.) <!-- the fix cleared runtime's 4 CS8030. -->
* **Return-type INFERENCE is not a concern.** An inline body returns against the METHOD's own declared result type, so no inference runs over the return statements and the two shapes that would defeat one cannot arise: every return carrying an untyped `default` (Go `nil` -- syscall's `getProcessEntry`), and returns of two unrelated concrete types sharing only the declared interface (go/parser's `parseTypeName` returning `&ast.SelectorExpr{...}` beside a plain `*ast.Ident`). Both are pinned as guards: `DeferTypelessReturns` (unnamed results, a defer, and every return carrying nil) and `DeferInterfaceReturn` (a defer/recover func returning `Shape` via `Circle` vs `Square`, plus a heterogeneous `(Shape, bool)` tuple return).

## A BLANK result mixed with a named one still needs the named-return-defer handling

Go permits mixing the blank identifier and real names in one result list — `func parse(s string, flags Flags) (_ *Regexp, err error)` (regexp/syntax) — and deferred code can still mutate `err`. The detection required **every** result to be named and non-blank, so the first `_` rejected the whole signature and the function fell back to the unnamed-result form, whose catch arm returns Go's zero results. On a recovered panic that arm returned `default`: the deferred handler assigned `err`, the catch arm discarded it, and the function reported **(nil, nil)** — a *successful* parse of an expression that must fail. Every "expression too large" / "nesting depth exceeded" input (`a{100000}`, `strings.Repeat("(", 1000)+…`) came back as a valid parse, and the caller's `dump(re)` on the nil pointer then panicked.

A blank result is a real result **slot** — only a `return` statement can write it, the body cannot name it — so it needs a declaration alongside the named ones. C#'s `_` is the **discard**: declaring it would capture every later `_ = expr` in scope, and two blank results would collide outright, so `namedResultName` mints a generated slot name (interned per result object, so the declaration, each return's assignment and the post-defer read all agree):

<!-- source: src/core/regexp/syntax/parse.cs:930-931, 942-943, 950, 957, 1180 -->
```csharp
internal static (ж<Regexp>, error err) parse(@string s, Flags flags) { ж<Regexp> _ᴛ1 = default; error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("parse.func1")] () => {
…
        case var ᴛ when AreEqual(ᴛ, ErrLarge): { // too big
            err = new Errorжerror(Ꮡ(new Error(Code: ErrLarge, Expr: s)));
…
    }, ref ᒐ);
…
        (_ᴛ1, err) = (literalRegexp(s, flags), default); goto ᒐdone;
…
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (_ᴛ1, err); }
```

`_ᴛ1` is the blank slot and `err` the named one. The deferred `recover` writes `err`, and the read after
`ᒐdone` returns both slots once the deferred calls have run.

A result list that is entirely **unnamed** (`func f() (int, error)`) or entirely blank keeps the plain form: there is nothing deferred code could mutate, and Go likewise returns the zero results after a recover. Go forbids mixing named and unnamed results, so seeing one truly unnamed result settles the whole signature. (Guarded by the `NamedReturnDefer` extension — a `(_ *box, err error)` function whose recover sets `err`; the pre-fix converter compiles it and returns `(nil, nil)`.)

A named result that **owns array storage** — an array, or a struct holding one (`valueAssignMethod`) — is assigned **in place** by an explicit `return`, as an `=` to it is: in Go the result IS its storage, so a slice, an element pointer or a window taken from it before the `return` still names it when a deferred call writes through it afterwards. The swap `a = v` left every one of those on the old storage and the deferred write missed the result (Go `7 2`, converted `1 2`). A single result emits `a.Assign(v)` / `h.AssignFrom(v)` with no clone; in a tuple each such operand becomes a temporary in the deconstruction and its copy follows the statement, as in `internal/trace`'s `Reader.ReadEvent` (Go `return Event{}, io.EOF`):

<!-- source: src/core/internal/trace/reader.cs:95 -->
```csharp
        (var eᴛ1, err) = (new Event(), io.EOF); e.AssignFrom(eᴛ1); goto ᒐdone;
```

A function literal's escaping named array result takes `heap(new array<T>(N), out var Ꮡa)`, never `heap<array<T>>(out …)`, which boxes `default(array<T>)` with no storage. (Guarded by `ArrayViewWholeAssign`'s 14 `ret` lines, output-compared vs Go; DESIGN-array-pointer-doors.md §22.)

## Function-literal named results

A func **literal** with named results declares them at the top of its emitted block, zero-initialized — Go's semantics for `next = func() (v1 V, ok1 bool) { …; return }` (the `iter.Pull` shape): a bare `return` yields the named results as currently assigned, so the lambda emits `() => { V v1 = default; bool ok1 = default; …; return (v1, ok1); }`. Without the declarations the emitted tuple would reference undeclared names (CS0103, met in the `iter` package). Two interactions: a named-results literal whose *first* statement is a bare `return` must NOT collapse to an expression-bodied lambda (the names exist only as block declarations), and the `namedReturnDefer` path (named results that deferred code mutates) keeps its own arrangement — declarations *before* the `try`, returned after the `finally`. Declarations reuse the shadow-aware naming, so a literal result shadowing an outer local renames consistently in both the declaration and the return (`nΔ1`). (Guarded by the `FuncLitArgCapture` extension — bare returns with assigned and zero named results, plus the first-statement-bare-return shape, values vs Go.)

Because a named result lives in the literal's OWN scope, a reference to it in the body is the result, never an outer-scope capture — so named results are excluded from the lambda-capture set (`convFuncLit`) exactly as parameters are. text/template's `readFileFS` returns `func(file string) (name string, b []byte, err error)`, whose closure captures the enclosing `fsys` AND writes `b` via the captured tuple call `b, err = fs.ReadFile(fsys, file)`. Because the closure genuinely captures `fsys`, the capture analysis ran and mis-flagged `b` too — hoisting `var bʗ1 = b;` into the enclosing function, where `b` does not exist (CS0103), and renaming the body's `b` to the captured `bʗ1`. Filtering the named-result names out of the capture set (alongside the parameter names) leaves `b` a plain in-block declaration. (Guarded by `CrossPkgUser`'s `makeScanner` — a captured closure returning named results, one written via a tuple call whose RHS uses the capture, output-compared vs Go; crypto/x509 and html/template shared the same latent shape.)

## Deferred calls whose callee returns a value take the lambda form
The no-arg defer arm passes a bare method group (`defer(k.Close, ref ᒐ)`) only when the callee returns VOID -- an error-returning method (`defer k.Close()`, registry `Key.Close`) is a `Func<error>` method group that cannot bind the golib `defer(Action, ref GoFrame)` (CS1503). The lambda form discards the result, exactly Go's deferred-call semantics:
<!-- source: src/tests/Behavioral/DeferTypelessReturns/DeferTypelessReturns.cs:114 -->
```csharp
defer(() => hʗ1.close(), ref ᒐ);
```
An INTERFACE method is the exception: it binds as a method group whatever it returns ([below](#a-nil-interface-receiver-panics-at-the-defer-or-go-statement)). Guarded by `DeferTypelessReturns`.

A func **literal** with results states its result type, whether its returns would give C# one or not (`return nil` alone gives none, CS8917). A deferred one without arguments binds golib's generic `deferᶠ`, which drops the result; a started one is called inside a thunk, since `go` drops what its call returns:
<!-- source: src/tests/Behavioral/DeferTypelessReturns/DeferTypelessReturns.cs:74 -->
```csharp
    deferᶠ([GoFunc("literals.func4")] any () => {
```
<!-- source: src/tests/Behavioral/DeferTypelessReturns/DeferTypelessReturns.cs:56 -->
```csharp
    goǃ(() => func([GoFunc("literals.func1")] error () => {
```
A literal with arguments keeps `defer(…, args, ref ᒐ)` and `goǃ(…, args)`, with the result type stated. (Guarded by `DeferTypelessReturns`' `literals`; graphql-go's `printer.Print` defers `func() interface{}` around a `recover`.)

## Deferred pointer-receiver nullary calls bind the box method group
`defer conf.releaseSema()` with `conf *resolverConfig` (net nss.go / dnsclient_unix.go) trimmed to the deref-alias method group `Ꮡconf.Value.releaseSema` — a struct VALUE against the `this ref` extension, which cannot create a delegate (CS1113). The emission binds the BOX method group instead:
<!-- illustration: not converter output -->
```csharp
defer(Ꮡs.release, ref ᒐ);                 // DeferCallOrder's acquireAndWork: defer s.release()
```
(net's own `defer conf.releaseSema()` sites take the receiver-call lowering into the `finally`, described above, when its gates pass.) The `ж<T>` overload is class-typed and delegate-legal, and the method-group conversion captures the receiver when the delegate is created — exactly Go's binding time. Mirrored in the go-statement arm. Gated to methods declared DIRECTLY on the pointee — a method PROMOTED through a VALUE embed (net interface.go's `defer zc.Unlock()`, declared on the embedded `sync.RWMutex`) has no extension on the outer box (CS1061) and keeps the lambda emission — and to void results (a `Func<>` group binds neither `defer(Action)` nor `go(Action)`). (Guarded by `DeferCallOrder`'s `acquireAndWork`, output-compared.)

A pointer method PROMOTED through an embedded POINTER binds that pointer's box. `defer o.Move(7)` and `go o.Later(c)`
with `type outer struct{ *point }` and `Move` on `*point` evaluate the method value's receiver, the embedded pointer, at
the statement, and the delegate binds the `ж<point>` overload there:
<!-- source: src/tests/Behavioral/PromotedPointerEmbedDeferGo/main.cs.target:121-122 -->
```csharp
var oʗ1 = o;
defer(oʗ1.point.Move, (nint)7, ref ᒐ);
```
Each embed on the way is walked by name (`dʗ1.outer.point.Later` for `d.Later` two embeds down), through a pointer to
the outer struct too (`op.Value.point.Move`), to another package's exported embed (`cʗ1.Counter.Add`), under the
name C# gives an embed named as its own type (`wʗ1.Counter.Value.ΔCounter.Add`), and past another package's unexported
embed where Go promotes the next, exported, embed through it (`cʗ1.Chain.Value.Tally.Plus` over `type Chain
struct{ link }`, `type link struct{ *Tally }`). Before, the call bound the outer value, which has no box overload:
CS1503, CS1620 and CS1615 for an argument call, CS1113 at arity zero. Through a pointer to a defined type over the
outer struct, `defer a.Move(7)` with `type alt outer`, it built but read `a.point` when the deferred call ran, so a
write to the embed after the defer moved the new point: it printed `5 107` where Go prints `12 100`. A later write to
the embedded field now does not move the deferred call, as in Go. A method WITH a result has no group a nullary
`defer` or a `go` statement takes, so its thunk is handed the embedded pointer as `ᴛ0`, evaluated at the statement:
`defer(ᴛ0 => ᴛ0.Show(), op.Value.point, ref ᒐ)` for `defer op.Show()` with `op *outer`, and the same through an element
(`osʗ1[0].point`) or a second pointer embed (`tʗ1.outer.Value.point`). Before, `() => Ꮡop.Value.Show()` read the embed
when the call ran: `op.point = other` after the defer showed the new point where Go shows the original, and a nil
`op` faulted at the function's exit instead of at the statement. A method on a VALUE embed reached through the pointer
(`type ptrThenValue struct{ *midv }`, `type midv struct{ point }`) keeps the field-reference emission,
`vʗ1.midv.of(midv.Ꮡpoint).Move`, and with a result its thunk takes that address as `ᴛ0` at the statement,
`defer(ᴛ0 => ᴛ0.Show(), Ꮡop.Value.midv.of(midv.Ꮡpoint), ref ᒐ)`; before, `op.midv = other` after the defer moved it.

These are one rule: Go evaluates the method value, and so its FINAL receiver, at the `defer`, `go` or method-value
expression, through every pointer on the selector path. A value embed below the LAST pointer lies at a fixed place in
that pointer's pointee, and Go takes its address there and then, so the converted call binds the box of that embed. Past a
second pointer embed the call's own walk did not reach the value (it
called the outer struct's forwarder, which read every pointer when the deferred call ran), so the box is handed over
explicitly: `defer(ᴛ0 => ᴛ0.Show(), tʗ1.ptrThenValue.Value.midv.of(midv.Ꮡpoint), ref ᒐ)` for `defer t.Show()` over
`type twoPtrValue struct{ *ptrThenValue }`, and the void form with an argument binds that box's group,
`defer(tʗ1.ptrThenValue.Value.midv.of(midv.Ꮡpoint).Report, (nint)77, ref ᒐ)`, which was CS1503. A method value binds the same box at
the binding: `var recvʗ1 = op.point;` and then `var f = () => recvʗ1.Get();` for `f := op.Get`, and
`var recvʗ1 = o.point;` with `var f = recvʗ1.Get;` on a VALUE receiver variable `o`, where `Ꮡ(o).Get` read `o.point`
at each call. A receiver variable the function re-points is read at the statement too: a parameter, receiver or named
result assigned, addressed or assigned by a range clause anywhere in the function, a named result of a function with a
`return` that has operands (which assigns it before the deferred calls run), or a package variable, so
`defer p.Show(); p = other` is
`defer(ᴛ0 => ᴛ0.Show(), Ꮡp, ref ᒐ)`, where the thunk read `Ꮡp` when it ran. A local needs nothing: the capture copy
already holds the value it had at the statement. Past another package's unexported VALUE embed the walk names the
exported pointer Go promotes through it, `phʗ1.Panel.Value.Frame.Say` for `defer ph.Say()` over
`type Panel struct{ rim }`, `type rim struct{ *Frame }`, `type Frame struct{ Spot }`, and an unexported value embed
below the last pointer is the forwarder's to walk, `var recvʗ1 = p.Plain;` for `bump := p.Bump` over
`type Plain struct{ counter }`.

Taking the embed's address is what panics where the pointer is nil: `f := o.m` over `type outer struct{ part }`, with `o` a
nil `*outer`, is `var recvʗ1 = o.of(outer.Ꮡpart);` and then `var f = () => recvʗ1.m();`, and `use(o.m)` is
`use(o.of(outer.Ꮡpart).m)`. The box of `o` itself would bind, and fail when the func is called. Where the function shows that
the pointer is not nil (`pointerCanBeNil`) the shorter `o.m` stays, and below another package's unexported embed, as above,
the func value of a nil pointer still panics at the call. (Guarded by the `PromotedNilEmbedded` behavioral test, binds.go.)

Where the walk to the last pointer would name another package's unexported embed, which C# keeps `internal`, it stops at the struct that
holds the embed, and a copy of that struct is bound: `defer h.Inc()` or `f := h.Inc` over
`type h struct{ *lib.PtrIn }`, `type PtrIn struct{ *counter }`, and `defer x.Add()` over `type Row struct{ *cell }`,
`type cell struct{ Tally }` with `Add` on `*Tally`
([how](struct-embedding.md#a-bound-method-below-an-embed-of-another-package-is-bound-on-the-struct-that-holds-it)).
(Guarded by the `PromotedPointerEmbedDeferGo` behavioral test: value, pointer, two-deep, mixed, foreign, renamed,
defined-type and promoted-past-unexported outers, a value embed after the pointer, methods with results through a
pointer, an element and two pointer embeds, a value embed below two pointers, the void form with an argument, a nil
embed and a nil outer, deferred and spawned, method values through a pointer, of a value variable and below a pointer,
a re-pointed parameter, and a path past another package's unexported value embed, output-compared vs Go; the emitted
forms by `TestAPromotedPointerMethodIsBoundToItsEmbeddedPointer`; the paths past an unexported pointer by
`BoundPastHiddenEmbed`.)

The same box-method-group emission also covers a **value receiver** whose type is exactly the pointer-receiver's pointee — `defer b.deck.reset()` (runtime/pprof; also database/sql, log/slog), where `deck pcDeck` is a value FIELD reached through a nested selector and `reset` has a `*pcDeck` receiver, so Go auto-takes `&b.deck`. The original arm required the receiver be an already-pointer *ident*; the value case renders `&receiver` through the shared address machinery (the same `&ast.UnaryExpr{AND}` → `convUnaryExpr` synthesis used elsewhere) — a boxed base gives the aliasing field-ref `Ꮡb.of(profileBuilder.Ꮡdeck)`, an escaping value local gives its box `Ꮡx`, a plain value gives the `Ꮡ(value)` copy — then binds the method: `defer(Ꮡb.of(builder.Ꮡc).reset, ref ᒐ)` for `defer b.c.reset()`, the `ж<T>` overload captured at defer time and mutating the real field. (pprof's own `defer b.deck.reset()` passes the gates of the [receiver-call lowering](#a-deferred-receiver-field-call-with-no-arguments-is-lowered-into-the-frames-finally) and is emitted into the frame's `finally` instead.) <!-- src/tests/Behavioral/DeferValueFieldPtrReceiver/main.cs.target:21 `defer(Ꮡb.Ꮡc.reset, ref ᒐ);`; src/core/runtime/pprof/proto.cs:680 `finally { if (ᒐd1) Ꮡb.DerefOrNull().deck.reset(); ᒐ.Run(); }` --> Gated the same way (void result, a NAMED value type whose RecvGenerator box overload exists, matching the pointee exactly so a promoted/embedded method is excluded). (Guarded by the `DeferValueFieldPtrReceiver` behavioral test — a pointer receiver deferring `b.c.reset()` on a value field, and a pointer local deferring the same in a closure, with the reset observed through the same box after return, output-compared vs Go.)

## A deferred VALUE-receiver method passes its receiver as the thunk's first eager argument

A value-receiver method emits as a C# extension over a value type, which no delegate can be created from (CS1113),
so `defer s.curPtrs.Pop(px, py)` (go-cmp's `compare.go`, in production) cannot hand golib's `defer` the method
group `Ꮡs.Value.curPtrs.Pop`. A plain lambda over the call would compile but read the receiver at UNWIND, where Go
copies a method value's receiver at the DEFER statement: after `s.cur = …` the deferred call must still see the old
value. The receiver therefore becomes the thunk's first eager argument, `ᴛ0`, copied when the registration runs:

<!-- illustration: not converter output -->
```csharp
defer((ᴛ0, ᴛ1) => ᴛ0.Pop(ᴛ1), Ꮡs.Value.cur, k, ref ᒐ);   // defer s.cur.Pop(k)
defer(ᴛ0 => ᴛ0.Done(), Ꮡs.Value.cur, ref ᒐ);              // defer s.cur.Done()
defer(ᴛ0 => ᴛ0.Done(), Ꮡp.Value, ref ᒐ);                  // defer p.Done(), p *path: Go copies *p
```

The receiver text is split off the rendered call itself (`<receiver>.<method>(ᴛ1, …)` under the temp-parameter
form), so it is exactly the expression the call would have evaluated. It applies where the method group was the
form (a void nullary callee, or a non-variadic callee at arity N with no other reason to take the lambda) and also
where the LAMBDA was already the form — a RESULT-returning nullary callee (`defer s.cur.Close()`) or a variadic one
— over a FIELD or DEREFERENCED receiver. Those had read the receiver at unwind and compiled, silently wrong (`close
replaced` where Go prints `close orig`); they now take `defer(ᴛ0 => ᴛ0.Close(), Ꮡs.Value.cur, ref ᒐ)`. An
IDENTIFIER receiver keeps the capture hoist that already copies it at the defer (`var kʗ1 = k; defer(() =>
kʗ1.Close(), ref ᒐ)`), which covered every lambda-form site measured in the standard library and the behavioral
corpus. An interface receiver keeps its method group, and a pointer receiver keeps the box group above;
under the lambda form, an interface or pointer receiver that is not a plain identifier takes `ᴛ0` too (next
section).
The census before the change found no site in the converted standard library (production on three targets, tests on two)
or in the behavioral modules, because every site failed to compile. (Guarded by
`deferValueReceiverSnapshot_test.go` and the `DeferValueReceiverSnapshot` behavioral test: a field of a pointer, a
field of a value, a nullary call, a local and a dereferenced pointer, each reassigned after the defer, output-compared
vs Go; CS1113 on the pre-change converter. The lambda-form half is guarded by `deferLambdaReceiverCopy_test.go` and
the `DeferLambdaReceiverCopy` behavioral test, which COMPILES on the pre-change converter and fails its output
comparison: `log replaced`, `close replaced` and `close replaced` against Go's `orig`, `orig` and `pointee`.)
<!-- census at the change: 24 lambda-form sites with an identifier receiver; 757 behavioral modules. -->

## A deferred or spawned call evaluates an element or field receiver at the statement

Go evaluates the receiver of `defer c[i].Close()` and `go c[i].Close()` when the statement runs. The method-group
form binds it there. The LAMBDA form, which a result-returning or variadic callee takes, read a receiver that is
not a plain identifier when the thunk ran: `defer(() => cʗ1[i].Close(), ref ᒐ)` indexed the array copy at unwind,
and an array copy shares its elements (`array<T>` is a struct over a shared backing array), so a `c[i] = other`
after the defer closed the new element. The same held for a slice or map element, a field (`res.Body`), a
dereference and a call result. Such a receiver is the thunk's first eager argument, `ᴛ0`, in `defer` and `goǃ`
alike:

<!-- illustration: not converter output -->
```csharp
defer(ᴛ0 => ᴛ0.Close(), Ꮡs.Value.cur, ref ᒐ);          // defer s.cur.Close(), cur a struct
defer(ᴛ0 => ᴛ0.Close(), Ꮡv.at<conn>(0), ref ᒐ);        // defer v[0].Close(), v a [N]conn, Close on *conn
defer(Ꮡv.at<conn>(0).Reset, ref ᒐ);                    // defer v[0].Reset(), Reset on *conn, no result
```

A pointer method on an addressable VALUE (`v[0].Close()` with `v` a `[N]conn`) is bound by ADDRESS in Go, so the
deferred call does see a later write to `v[0]`; the snapshot is that address, `Ꮡv.at<conn>(0)`, not the element's
value. Every form of such a call evaluates the address at the statement, so a heap-boxed variable at the root of
the receiver takes no capture copy: with one, the box method group named the copy's box, which does not exist
(`Ꮡvʗ2.at<conn>(0).Reset`, CS0103). That holds when a func literal later in the function is what boxes the
variable, after the statement: `defer v[0].shut3(1, 2, 3)` becomes `defer(Ꮡ(Ꮡv.ValueSlot, 0).shut3, …)`. Any other
root keeps its copy, through which the address reaches the same storage.
A receiver that takes a copy, a pointer variable (`defer p.shut0()`) or a value Go evaluates (`defer h.c.val0()`,
`go g.shutGo(done)`), is read through that copy even when a func literal later in the function boxes the variable:
`defer(pʗ1.shut0, ref ᒐ)`, `goǃ(gʗ1.shutGo, done)`. The copy holds the value Go evaluates at the statement, and it
has no box; before, the call named one (`Ꮡpʗ1.ValueSlot.shut0`, CS0103).
A pointer method PROMOTED to a value through an embedded field, and another package's variable (whose address
binds a copy, a documented limitation), keep their earlier emission.

An INTERFACE receiver reads its element or field at the statement as a method group does
([next section](#a-nil-interface-receiver-panics-at-the-defer-or-go-statement)). An IDENTIFIER receiver keeps the capture copy above, unless its value holds an array: that copy
shares the backing, so `defer s.Report()` and `go s.Send(ch)` take the snapshot with its clone
(`defer(ᴛ0 => ᴛ0.Report(), sʗ1.ΔClone(), ref ᒐ)`), and a method promoted through a pointer clones the dereferenced
struct (`(~pvʗ1).ΔClone()`; `ArrayCopyAliasSites`, its `deferGoReceivers` row). (Guarded by the `GoDeferSpread`
behavioral test's `boxedCallees`, a slice receiver a later literal writes, and `lateReceivers`, seven receivers whose
variable a later literal replaces, and by the `DeferLoopCapture` behavioral test's arms 3, 4 and 5: an
interface, pointer and value element reassigned after a `defer` or `go` on it, and a pointer method on a value
element, output-compared with Go.)<!-- Before the change arms 3 and 5 printed the new element and arm 4 did not compile. -->

## A deferred or spawned call of more than sixteen values hands them over as one tuple

`defer` and `goǃ` take at most sixteen values beside the function, as many parameters as a C# `Action` has. A statement
that has more to evaluate, its receiver or function value included, passes ONE tuple, and the thunk calls with the
tuple's items. C# evaluates a tuple's items in order, so the receiver and the arguments are read at the statement, in
Go's order:

<!-- source: src/tests/Behavioral/DeferGoManyArguments/main.go:169, 171 -->
```go
defer b.t.P("field", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
…
defer b.f(x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
```

<!-- illustration: not converter output -->
```csharp
defer(ᴛ1 => ᴛ1.Item1.P(ᴛ1.Item2, …, ᴛ1.Item19), (bʗ4.t, (@string)"field", x, 1, …, 16), ref ᒐ);
defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, …, ᴛ1.Item18), (bʗ6.f, x, 1, …, 16), ref ᒐ);
```

A func literal is the tuple's first item too. Where the constants, which stay in the thunk's call, leave no more than
sixteen values, the statement keeps the ordinary form: `defer(ᴛ1 => F17(ᴛ1, 1, 2, …), x, ref ᒐ)`. (Guarded by the
`DeferGoManyArguments` behavioral test: every receiver, function value and argument changes after its statement.)

## A nil interface receiver panics at the defer or go statement

Go looks up the method of `defer c.Close()` in the interface when the statement runs. When `c` is nil the statement
panics, and nothing after it runs; `go c.Close()` panics in the goroutine that spawns. C# makes the same check when it
binds a method group to an interface value, so an interface method is passed as one. A method that returns a result
takes golib's `deferᶠ`, which discards it (ᶠ marks a func value). The method group reads the receiver once, at the
statement, so the call needs no copy of `c`:

<!-- source: src/tests/Behavioral/DeferNilInterface/main.cs:113 -->
```csharp
deferᶠ(c.Close, ref ᒐ);
```
<!-- source: src/tests/Behavioral/DeferNilInterface/main.cs:141 -->
```csharp
deferᶠ(m["a"].Close, ref ᒐ);
```

`deferᶠ` is a name of its own, not an overload of `defer` for `Func<TResult>`. The compiler binds a lambda's body once
for each overload it could convert to, so with two of them every nested `defer(() => { … })` would double the work.
<!-- Measured 2026-12-22 with csc on nested goǃ closures: at 8 levels the overload brings CS9236 ("requires binding the
lambda expression at least 100 times") and at 10 levels 2.2 s against 0.76 s. -->

A call that needs a lambda (a variadic method, an argument C# has to convert, or a `go` statement whose method returns
a result) passes the interface as the lambda's first argument, through golib's `builtin.nonnil`, which panics when it is
nil:

<!-- source: src/tests/Behavioral/DeferNilInterface/main.cs:228 -->
```csharp
defer((ᴛ0, ᴛ1) => ᴛ0.Sum(ᴛ1.ꓸꓸꓸ), builtin.nonnil(cʗ4), xs, ref ᒐ);
```

A method promoted from an interface through two or more embeds is bound over that interface, walked from the receiver,
because the member the struct itself has reads the interface only when it runs. A deferred call on an interface field of
the receiver is not lowered into the `finally`, which would read the field at exit.

A method value of a nil interface panics in Go where it is taken, called or not. C# makes the same check when it creates the
delegate, but drops a delegate nothing uses, and the check with it. So the receiver takes `builtin.nonnil` as well where the
value is discarded, `_ = c.Close`, or goes to a local variable that no statement after it surely reads
(`droppedMethodValues`): `var f = builtin.nonnil(c).Close;`. A method value promoted from an embedded interface binds over that
interface, `var f = s.Reader.Read;`, since the member the struct itself has reads it only when it runs. Where the interface
lies below a field that another package does not export, golib reads it: `builtin.nonnilEmbed(h, "hidden").Decode`. (Guarded by
the `NilInterfaceMethodValue` behavioral test.)

Three differences remain. Go evaluates the arguments of `defer c.Put(f())` before it finds `c` nil, so `f` runs; here the
receiver is checked first, and `f` does not. And a method promoted through an unexported embed of another package binds
the struct's own member, which panics when the call runs, as does a method of a type parameter whose type argument is an
interface. (Guarded by the `DeferNilInterface` behavioral test,
output-compared with Go.)<!-- Before the change every nullary result-returning row, every lambda row and every `go`
row of that test ran on past the statement. Standard library at the change: 30 sites in 19 files, the same on
linux, windows and darwin. -->

## A deferred pointer-receiver method on an escaping value local captures by-box, not by-copy
The emission above binds the box (`Ꮡstate.free`) for a `defer state.free()` on a value local — but the CAPTURE analysis must cooperate. `defer`/`go`/closure bodies are lambda-conversion scopes: a variable used inside them that escapes to the heap is normally snapshot-copied into a `var stateʗ1 = state;` declaration so the C# closure captures a value, not an uncapturable ref-local. For an escaping value local used **only** as the receiver of a pointer-receiver method call (`state` a `handleState` value, `free` a `*handleState` method — log/slog handler.go's `defer state.free()`), that snapshot is doubly wrong: the address-taking is *implicit* (Go auto-takes `&state`), so the emission still binds the box — but of the *snapshot name* `Ꮡstateʗ1`, which is a plain value with no `Ꮡ` companion:
<!-- illustration: adapted, owed a real excerpt -->
```csharp
ref var state = ref heap<handleState>(h.ch.newHandleState(buf, true, " "u8), out var Ꮡstate);
var stateʗ1 = state;         // snapshot copy — WRONG
defer(Ꮡstateʗ1.free, ref ᒐ);        // Ꮡstateʗ1 never declared → CS0103
```
The capture analysis recognizes this implicit address-of (a value receiver of a pointer-receiver method, matching the pointee exactly and NAMED — the same guard the emission uses) as a reason to treat the local as a **box-ref var**, exactly like an explicit `&state`: it skips the snapshot, and the emission binds the original heap box:
<!-- illustration: adapted, owed a real excerpt -->
```csharp
ref var state = ref heap<handleState>(h.ch.newHandleState(buf, true, " "u8), out var Ꮡstate);
defer(Ꮡstate.free, ref ᒐ);          // binds the live variable's box
```
This is not merely a compile fix — a value snapshot is taken at defer time, so it would miss any mutation the body makes to `state` before the deferred call runs; binding `Ꮡstate` matches Go's semantics of deferring against the *live* variable. Gated to an escaping local (since 2026-12-01 a `defer` or `go` call is itself a reason to escape, below) used as a value receiver whose type is exactly the method's pointer-receiver pointee (an already-pointer receiver's box group is the pointer variable itself, whose snapshot name IS declared, so it is excluded). The same generalization silently corrects the closure form (`func(){ x.mutate() }` on an escaping value local previously mutated a lost copy — go/types conversions.go/typeset.go) and removes now-dead `var xʗ1 = x;` snapshots wherever the box was already used. (Guarded by the `DeferHeapLocalPtrMethod` behavioral test — a value local deferring a pointer-receiver method, mutated after the defer, with the deferred method observing the final value, output-compared vs Go.)


A `defer` or `go` statement's own call is that implicit address-of too, whatever kind of variable it addresses: Go
evaluates `&s` at the statement, so `defer s.Bump(3)` on a value **parameter**, **named result**, **value
receiver** or **basic-typed local** heap-boxes the variable exactly as the method value `s.Bump` does
(`pointerMethodValueAddressTaken`), and the deferred call binds the box. Before, such a variable had no box: the
call bound a copy (`var sʗ1 = s; defer(Ꮡ(sʗ1).Bump, …)`), so the method's writes were lost, and an array element's
address (`defer v.arr[0].Add(3)`) named a box that was never declared (CS0103).
<!-- source: src/tests/Behavioral/DeferPointerReceiver/main.cs.target:28-33 -->
```csharp
ref var s = ref heap(sʗp, out var Ꮡs);

defer([GoFunc("param.func1")] () => {
    fmt.Println("param end", Ꮡs.Value.n);
}, ref ᒐ);
defer(Ꮡs.Bump, (nint)3, ref ᒐ);
```
(Guarded by the `DeferPointerReceiver` behavioral test: a parameter, a named result, a basic local, a value receiver
and an array element of each, deferred and spawned, output-compared vs Go.)

The same box-ref treatment covers a **promoted** pointer-receiver method reached through **value embeds** — `lazyCert.Do(…)` on `var lazyCert struct { sync.Once; v *Certificate }` (crypto/x509 `AppendCertsFromPEM`): Go takes `&lazyCert.Once`, an address into the variable's own storage, so the closure must share the original variable. The detection resolves the call through `info.Selections` and walks the selection's embedded-field index path — only **value** embeds along the path root the address at the variable (a **pointer** embed re-roots it at that pointer's target, where the snapshot, which copies the pointer, stays sound). Emission then renders the promoted call through the box's field projection and field uses through the box read; the snapshot form had referenced a never-declared snapshot box (`ᏑlazyCertʗ1`, CS0103) *and* divorced the closure's writes from the original:
<!-- source: src/core/crypto/x509/cert_pool.cs:261-266 -->
```csharp
ᏑlazyCert.of(AppendCertsFromPEM_lazyCert.ᏑOnce).Do([GoFunc("(*CertPool).AppendCertsFromPEM.func1.1")] () => {
    // This can't fail, as the same bytes already parsed above.
    (ᏑlazyCert.Value.v, _) = ParseCertificate(ᏑcertBytes.ValueSlot);
    ᏑcertBytes.ValueSlot = default;
});
return (ᏑlazyCert.Value.v, default);
```
A variable marked box-ref is also never snapshot-copied by a **nested** literal — the box is a plain reference local that closures at any nesting depth capture directly, so the per-layer `var lazyCertʗ2 = lazyCertʗ1;` chains disappear with it. (Guarded by the `ClosureEmbeddedPromotedPtrMethod` behavioral test — an anonymous-struct local with a value embed whose pointer-receiver method is called from sibling and nested closures interleaved with field writes, cumulative counts observed vs Go.)

The same box-ref treatment covers a pointer-receiver method on a **value-struct FIELD projection** of the escaping local — `defer pr.fake.setLines()` (go/internal/gcimporter ureader.go), where `pr` is an escaping `pkgReader` value local and `setLines` a `*fakeFileSet` method on the value field `pr.fake`: Go takes `&pr.fake`, an address INTO `pr`'s own storage, and the emission renders it through the box's field view — but the snapshot path renamed the base first, referencing a never-declared snapshot box:
<!-- illustration: not converter output -->
```csharp
var prʗ1 = pr;                                 // snapshot copy — WRONG
defer(Ꮡprʗ1.of(pkgReader.Ꮡfake).setLines, ref ᒐ);    // Ꮡprʗ1 never declared → CS0103
```
The capture analysis matches the single field-projection receiver (a FIELD selected on the var's own value-struct storage — the same `&m.field` form `lambdaBoxRefAddressForm` emits — whose type is exactly the method's pointer-receiver pointee and NAMED) as the same implicit address-of, marks the local box-ref, and the defer binds the live box's field view:
<!-- source: src/core/go/internal/gcimporter/ureader.cs:69 -->
```csharp
defer(Ꮡpr.Ꮡfake.setLines, ref ᒐ);
```
As with the direct case this is a write-visibility fix, not merely a compile fix: gcimporter registers the defer *before* importing (which populates `pr.fake.files`), so a snapshot would flush an empty file set. The same generalization corrects deferred **closures** that read such a variable — go/parser's `defer func(){ …; err = p.errors.Err() }()` snapshot-copied `p` at defer time, so the closure read the parser state from *before* parsing (errors always empty); box-ref renders those reads `Ꮡp.Value.errors…` against the live variable. The receiver may sit at any depth of the variable's own storage: a chain of value fields and array elements, with any parentheses (`s.st.hits.Add(1)`, `s.slots[1].hits.Add(1)`, `(s.st).hits.Add(1)`), or a method promoted through the field's own value embeds (`a.c.Lock()`, `c` embedding `sync.Mutex`); the box renders the chain (`Ꮡs.Ꮡst.Ꮡhits.Add(1)`, `Ꮡa.Ꮡc.of(lockedMap.ᏑMutex).Lock()`). Before, such a closure took a snapshot and worked on a copy: the counter or the lock was a different one (CS0103 where the call needs the box, a silent copy where it binds the `ref` overload). The same holds for a method value taken in the closure (`f := h.in.inc`), a closure inside a closure, a parameter, a named result, a generic struct and a range variable. A pointer field hop keeps the snapshot, which copies the pointer and so shares its target. A field promoted through a POINTER embed (`r.e`, with `r` embedding `*gmidE`) is behind that pointer too, so a deferred call through it takes no copy and reads the variable at the statement: `defer (*r.e.get()).inc()` becomes `defer(Ꮡr.of(gtop.Ꮡe).get().nilcheck().inc, ref ᒐ);`. A parenthesized step on a pointer receiver (`(p).c.inc()`, `g := (p).c.inc`) reads as the step without parentheses. (Guarded by the `ClosureDeepReceiver` behavioral test, every shape output-compared vs Go, and by the `DeferHeapFieldPtrMethod` behavioral test — a heap-boxed value local deferring a pointer-receiver method on its value field, with lines appended after the defer observed by the deferred flush, output-compared vs Go.)

---

[← Delegates to Value Receiver Instances](value-receiver-delegates.md) · [Index](README.md) · [Expression Switch Statements →](expression-switch.md)
