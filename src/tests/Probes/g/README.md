# Probe programs of lane G

Programs that looked for places where converted C# behaves differently from Go: two generators that write grids of
small functions, and 320 hand-written programs. They are no behavioral rows: nothing here has a stored conversion, and
`run.py` compares with Go on the spot. A fault that was cured has its row in `src/tests/Behavioral`.

## Run

`run.py` builds and runs every program with Go, converts it, builds the converted code (Release), runs it, and compares
the output and success or failure. It needs Python 3 and the repository's Go and .NET on the `PATH`.

```
cd src/go2cs && go build -o go2cs-probe . && cd ../..
python3 src/tests/Probes/g/run.py --converter src/go2cs/go2cs-probe --tree . --out OUT
```

`OUT` is an empty folder outside the repository. Names after the options select a group (`pointers`) or a case
(`pointers/findA-pR`). It prints only what differs from `known.tsv`; `OUT/results.tsv` has every case.

## The grids

Each cell is one function that prints one line with its number; `cells.tsv` beside each program gives a cell's axes.
There is no random choice and no seed: the same call writes the same bytes.

| Generator | Axes | Cells |
|---|---|---|
| `grids/address-chains/gen.go` | 9 roots (local, parameter, receivers, result, package variable, boxed, `range`, `for`) x chains of 2 to 4 steps (field, pointer field, embedded, embedded pointer, array, slice, map, call result, parentheses) x 8 operations (`&x` and a write, pointer method, promoted, method value, `+=`, `++`, `defer`, `&x` kept) x 4 leaves | 9,906 in 6 programs |
| `grids/closures/gen.go` | 11 kinds of variable x 12 types x 8 captors (closure, `go`, `defer`, nested, returned, range-over-func, method value, deferred method) x the operation x 7 points in time | 17,519 in 11 programs |

```
go run src/tests/Probes/g/grids/address-chains/gen.go GRID
go run src/tests/Probes/g/grids/closures/gen.go -perfile 100000 GRID
python3 src/tests/Probes/g/run.py --converter ... --tree . --out OUT --cases GRID
```

At 1e78772c53 on windows/amd64, 27,405 of the 27,425 cells print Go's line. The other 20 are one shape and do not compile
(CS0103), in 1.26.11.1 too: `&r[1].f.e` with `r` a local array and `e` behind an embedded pointer, the cells that
`cases/addresses/ach-k8-embedded-pointer-under-element` stands for. One such cell keeps its whole program from building:
write their numbers to a file and pass it to `address-chains/gen.go` as `-exclude FILE`.

## The hand-written programs

| Group | Programs | What they ask |
|---|---|---|
| `addresses` | 32 | Does `&x`, or a pointer method, through fields, embedded pointers, elements and parentheses reach the variable and not a copy? |
| `c-shapes` | 20 | What C translated to Go does (modernc.org/sqlite and libc): aliases of anonymous structs, type puns, functions held as numbers |
| `closures` | 16 | One program for each root cause that the closure grid found |
| `embedding-and-names` | 51 | Which promoted method is called at which depth, across packages; two declarations that want one C# name |
| `generics` | 21 | Arrays in generic bodies, constraints that name themselves, defined types over instances |
| `panics-and-order` | 21 | `panic`, `recover`, `Goexit`, exit codes, and which operand Go reads before a call |
| `pointers` | 60 | `unsafe.Pointer`, `uintptr`, atomics on pointer fields, pointer identity, memory the collector moves |
| `reflect` | 42 | Which types a slot takes (`Convert`, `Set`, `MapOf`), method tables, nil functions, names of types; with `fmt` and `encoding` |
| `shape-types` | 57 | Func and map types in the shape declarations of a generic type's constraint (row 543): over own, renamed, aliased, generic, unnamed, standard-library and dot-imported types, and packages whose names look alike. `x-` names have the interface, the generic struct and the program in three packages |

A name begins with the hunt it comes from, so that the board and the records can be searched for it.

## What is known to differ

At 1e78772c53 on windows/amd64, 213 of the first 263 programs are as in Go. `known.tsv` gives the reason for each of the other 50:
14 are refused by the converter, 5 do not compile, and 31 differ. In 12 of those some line is wrong without a
message; all are unusual pointer or type shapes. None of the 50 is a step back from 1.26.11.1: two were as in Go there, a
`cap` that Go leaves open and a struct that .NET cannot load.

The 57 `shape-types` programs came later. At e7577748f5, 51 are as in Go; `known.tsv` lists the other 6. With the converter of 90b6bccf64,
the commit before row 543, 31 were: the 20 between did not compile.

`pointers/findA-pY` depends on when the collector runs, and is as in Go on some runs.

## What needs more than this folder

client-go's and apimachinery's own tests, 1,220 rows on linux/amd64. In a checkout of the module:

```
go2cs -recurse -tests -test-action convert -platforms linux/amd64 -go2cspath TREE/src MODULE OUT
go2cs -tests -test-action compare -platforms linux/amd64 -go2cspath TREE/src MODULE/PACKAGE OUT/src/IMPORTPATH
```

The first call takes about 40 minutes for client-go (875 rows in 7 packages: `dynamic`, `dynamic/fake`,
`dynamic/dynamicinformer`, `kubernetes/fake`, `rest`, `tools/cache`, `util/workqueue`; 30 more in `features` and
`features/testing`) and a minute for apimachinery (345 rows in 4: `pkg/conversion`, `pkg/conversion/queryparams`, `pkg/runtime`,
`pkg/runtime/serializer/json`); the second runs one package and compares it with `go test`. `ulimit -c 0` first: tests that
end a process otherwise fill the disk with dumps. Seven rows are known: `TestRequestLogging` with its four cases (rest),
`TestReconnectBrokenTCP` (rest) and `TestAddTwoFireEarly` (util/workqueue). HTTP/2 time-outs in rest depend on the load:
run those alone again before believing them.
