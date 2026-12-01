# Hunt programs: golib semantics (G, wave 2, 2026-11-30)

Each file is a standalone Go program, kept as regression cover for the values Go's runtime and standard library
produce. Each was converted with go2cs at master `4e3850f0b8` (converter, golib and `src/core`), built Release
against that tree, and compared with `go run` (go1.26.11, windows/amd64): standard output and exit code, and, for
`panic-kinds.go`, standard error up to the goroutine trace.

Run one program in Go with `go run <file>` from this folder (each file is its own `package main`). To compare it,
copy the file alone into an empty module, convert that folder with go2cs, and build and run the converted project.

| Program | What it checks | Result at 4e3850f0b8 |
|---|---|---|
| `fmt-errors-unsafe.go` | fmt: a Formatter under every flag, GoStringer, Stringer, bad verbs, `%[n]`, `%*`; `%w` chains, `errors.Is/As/Join/Unwrap`; strings.Builder's copy panic; sync.Pool; `unsafe.String/Slice/StringData/Sizeof` | all 39 lines match |
| `reflect-json-template.go` | reflect over embedded, tagged and unexported fields and method sets; encoding/json marshal, unmarshal and its error texts; text/template over embedded fields, methods and interfaces, and its error texts | all lines match |
| `reflect-deep.go` | reflect: `Type.String` of generic, func, chan and anonymous struct types; New, MakeSlice, MakeMap, MakeFunc, Convert, Implements; the unexported and unaddressable panic texts | all lines match |
| `panic-kinds.go <kind>` | the text and exit code of an unrecovered panic for each value kind, runtime errors, os.Exit, Goexit, runtime.Stack and debug.PrintStack, and (`concmap`) concurrent map writes | 25 of 30 kinds match; struct, pointer, slice and map print their value, not Go's `(T) 0x...` (cured on claude/g-golib-value-fidelity); `deadlock` hangs (Limitations); `concmap` prints .NET's exception (cured on claude/g-map-race-text) |
| `recover-runtime-errors.go [baderr\|nilptrerr\|wrapped]` | a recovered value of every runtime error: its type, `runtime.Error`, its text; `PanicNilError`; `errors.As` through a recovered value; with an argument, a panic whose `Error()` panics | all stdout lines match; `baderr` and `nilptrerr` print `panic: panic while printing panic value` where Go 1.26 prints `fatal error: panic while printing panic value: <inner>` (exit 2 both) |
| `sync-texts.go [unlock\|runlock\|wunlock\|closenil]` | sync and sync/atomic panic texts (negative WaitGroup, Once, atomic.Value), TryLock, Cond, sync.Map's whole API, OnceFunc/OnceValue(s); with an argument, the unlock fatals and closing a nil channel | all match |
| `map-range-blank-fields.go` | a map changed during its own range (delete, insert, clear), NaN keys under range, delete and clear, `==` ignoring blank fields, min/max with NaN and signed zero | all match |
| `channels-timers-context.go` | closed and nil channels, select default, Go 1.23 timer channels (unbuffered, no stale value after Stop or Reset), Ticker.Reset, context cancel, causes, deadlines and AfterFunc | all match except `runtime.NumGoroutine` returning to its base, which is timing-dependent in Go too |
| `defer-recover.go [replace\|repanic\|deferpanic]` | recover only in a directly deferred call, named results set by a deferred recover, defer order and argument evaluation, a panic replacing another, Goexit running defers; with an argument, the crash heads | all match, `[recovered, repanicked]` included |

`panic-kinds.go` takes the kind as its argument: string, int, named, float, namedfloat, bool, complex, uint8, rune,
struct, ptr, slice, map, error, errT, stringer, fmterr, nil, repanic, nested, goroutine, index, nilmap, divzero,
assert, closed, deadlock, exit3, goexit, stack, anon, iface, func, namedfn, unsafeptr, nilptr, nilmapv, concmap. The
last eight after `stack` were added while curing; their Go text is `(T) 0x...`, or `0x0` for a nil pointer or map.
