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

`panic-kinds.go` takes the kind as its argument: string, int, named, float, namedfloat, bool, complex, uint8, rune,
struct, ptr, slice, map, error, errT, stringer, fmterr, nil, repanic, nested, goroutine, index, nilmap, divzero,
assert, closed, deadlock, exit3, goexit, stack, anon, iface, func, namedfn, unsafeptr, nilptr, nilmapv, concmap. The
last eight after `stack` were added while curing; their Go text is `(T) 0x...`, or `0x0` for a nil pointer or map.
