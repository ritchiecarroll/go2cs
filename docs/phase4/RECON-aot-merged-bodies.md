# RECON: what merged method bodies do to the identity of a Go function

Lane i9, 2026-12-27, for COORD. **By reading only: nothing was built or run.** Sources: `dotnet/runtime` at tag `v10.0.16`
(the ILCompiler version our publishes use) and golib at `363e78fe0e`.

## Answer

`IlcFoldIdenticalMethodBodies=true` keeps the identity of a func **value**, and loses the identity of a **stack frame**.

| Go code asks for | With `true` |
|---|---|
| `reflect.ValueOf(f).Pointer()`, and `runtime.FuncForPC` of it | right |
| Two func values of two functions with the same code | still different, as in Go |
| `runtime.Caller`, `runtime.Callers`, `CallersFrames` | can name another function, with its file and line |
| The names in a traceback and in a panic | the same |
| A call-site number (`pc`) used as a key | two call sites can give one number |
| `recover` in a deferred function literal | can recover where Go does not; losing a recover is possible as well |

So the switch is not only a matter of size. [Tuning](../Tuning.md#native-aot-method-body-folding) tells people to set it to
`true` where size matters more than build time, and says nothing about names.

**There is a middle setting.** `IlcFoldIdenticalMethodBodies=generic` merges only instances of one generic function. Go
prints those with one name (`main.F[...]`), so by this reading nothing in the table goes wrong. It is the SDK's own default,
which go2cs turned off for the publish time.

## Which functions are merged

Two bodies become one when their machine code, the targets of their calls, their exception tables and their GC data are all
equal (`ObjectDataInterner.cs`). It repeats until nothing changes, so two callers of two merged functions can merge as well.
With `true` that covers every method in the program: Go code, golib and .NET. In Go code it takes small functions: getters
of fields at the same offset, wrappers that call the same function with the same arguments, literals that only call a func
value. Go's own linker does not do this to ordinary functions.

## Why a func value stays right

- A function whose address is taken gets an address of its own: when its body is merged away, the compiler writes a jump to
  the shared body (`AddressTakenMethodNode.cs`). Delegates and the table that `Delegate.Method` reads both use that address.
- The run time does not follow that jump: `RhGetCodeTarget` follows only unboxing stubs.
- golib numbers a func value by `Delegate.Method` (`delegateMethodToken` in reflect, `GoSyntheticPC.Of`, `GoFuncCookie.Of`),
  never by its address.

## Why a frame does not

- A frame knows the address it runs at, which is in the shared body. .NET looks up the start of that body.
- `StackFrame.GetMethod()` finds the one function that kept the body. If that one has no reflection data, it finds none, and
  golib's frame walk passes over the frame. Then a `skip` count is off by one, for every frame below it too.
- `DiagnosticMethodInfo` reads another table, in which all merged functions have the same address. A binary search picks one
  of them, so the two lookups can name two different functions for one frame.
- golib makes its call-site number from that method and the offset in the code, so the two functions share it.

## `recover`

`GoFrame.IsTheDeferredCall` compares names. For a deferred literal whose body was merged away, `DiagnosticMethodInfo.Create`
of the delegate finds nothing, because that table holds only the shared address. The code then decides by the caller alone,
and recovers more often than Go. That was chosen on purpose: "a panic recovered too often is the old behavior, a lost
recover is not". The other direction is open too: it asks whether the calling frame is golib's, and a small golib method
that was merged with a converted one can answer no. I found no program that does either.

## What it would save and cost

- COORD and G: 155.9 MB beside 180.1 MB on `PerfStringMatch`, and not slower.
- [The publish-cost record](DATA-aot-publish-cost-1-26-12-1.md), row J, the README program with the packages trimmed: 207.0 to
  183.3 MB, and the compiler's time from 255 s to 1,408 s.
- `generic` beside `false`, from Tuning: 87.6 and 101.0 MB with 389 and 87 s of compiler time (PerfStartup), 252.3 and
  280.1 MB with 1,940 and 426 s (`parsedemo`). It was not measured beside `true` on one program.

## Proposed

1. Do not make `true` a default, and do not recommend it without a warning. In Tuning, name `generic` first for a smaller
   file, and say that with `true` the names in stack traces and the results of `runtime.Caller` can be wrong.
2. Measure `generic` beside `true` on one program, with the packages trimmed: size, compiler time and frames.
3. One Go program that shows each row of the table, published with `false`, `generic` and `true`: two getters that panic on
   a nil pointer, two equal wrappers that call `runtime.Caller`, two func values compared, and a deferred literal that only
   calls a function which recovers. It has to go wrong with `true`, or this reading is wrong.
