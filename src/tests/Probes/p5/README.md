# P5's probe programs

Generators of random programs, and 158 programs written by hand to find faults or to compare a cure with Go. They are no behavioral rows:
no conversion is stored, and each is compared with Go on the spot. All readings are from linux/amd64, Release builds, December 2026. A fault
that was cured has its row in `src/tests/Behavioral`. The programs without other modules ran once more on 2026-12-25 with this commit's base.

## Run

    GO2CS=/path/to/go2cs GO2CS_SRC=/path/to/checkout/src OUT=/path/to/output bash run.sh cases/ei1 cases/w13

Without `GO2CS_SRC` the library comes from NuGet: set `GoStdLibVersion`, and `NUGET_CONFIG` for packages that are not published. Always
compare Release with Release. Compare a program that prints addresses with `python3 generators/rcmp.py go.out go2.out cs.out`: a token
that differs between two runs of Go is left out.

## Generated programs

The same call writes the same program. Make a folder with a go.mod (`module example.com/x`, `go 1.26`) first. SEED, N and DIR are the first three
arguments; `gen2.py` to `gen6.py` write main.go to the standard output instead.

| Script | What it writes | Seeds and sizes used |
|---|---|---|
| `ggen.py` | Random generic functions over `[T any]` that copy, change and pass arrays, structs, slices, maps and closures; each called with several type arguments | 1 to 4 with 60 functions, 5 and 6 with 100 |
| `ggen2.py` | The same with more statements (range over arrays, method values, defer) | 7 and 8 with 100 |
| `ggen3.py`, `ggen4.py` | The same with swaps and multiple assignments; `ggen4.py` keeps out the overlapping form of `cases/ov1` | 921, 922 and 923, 924, 60 functions each |
| `mono.py`, `mono3.py` | `ggen.py`'s and `ggen3.py`'s program with the type parameters written out. Three more arguments: the type, the line that declares `mm`, the first argument of each call | 11, 12, 13 with 150; 925, 926, 927 with 60; types `[2]int`, `St`, `[2]St` |
| `typgen/` (Go) | Random types that embed each other by value and by pointer, interfaces, promoted methods, method values. `go run . SEED N DIR [nogen]`; `nogen` leaves out generic types | 1 to 3 with 30, 4 to 6 with 60; 11 to 14 with 40 and `nogen` |
| `refl.py` | Random types and values through fmt's verbs, encoding/json and reflect | 1 with 40, 2 to 5 with 60 |
| `ctl.py` | Random control flow: loops, labels, goto, switch, defer, recover | 1 to 9 with 60 |
| `num.py` | Typed arithmetic, shifts and conversions over all integer and float widths | 1 to 4 with 50 |
| `gen2.py` | Constant expressions, checked against exact arithmetic (SEED only) | 11, 12, 13 |
| `gen3.py` | Typed integer expressions | 1 with 1200 |
| `gen4.py` | A mix of language features | 1 with 200 and 300 |
| `gen5.py` | Value copies, aliasing, order of evaluation, labels, range over functions, channels | 1 and 2 with 100 |
| `gen6.py` | Types and values through fmt, encoding/json, encoding/gob, encoding/xml and reflect | 1 with 60, 2 and 3 with 300 |
| `exo.py` | Random type shapes (arrays of any length, slices, maps, channels, funcs, structs, generic types) through reflect and fmt, one answer on a line, a panic is a line too | 11 to 18 with 14 |
| `exb.py` | Random types built by reflect (PointerTo, SliceOf, MapOf, ArrayOf, ChanOf, FuncOf, StructOf) beside the same types written out | 50 to 57 with 12 |
| `exk.py` | Random defined types that hold maps with array keys and channels with a direction, at any depth: PointerTo, New, SliceOf, ChanOf, MapOf and a registry keyed by reflect.Type | 1 to 16 with 12 |
| `exn.py` | Structs with an ordinary field named as a type, an alias or a type of another package, beside embedded types; the methods say who answered. `exn.py SEED DIR N`; `PLAIN=1` leaves out func types and generics | 20 seeds with 40 |
| `exd.py` | `reflect.DeepEqual` and `==` over random types with channels, each value made in twelve ways (var, literal, new, reflect, named result, map miss) | 1 to 12 with 14 |

`ggen.py` was extended after its seeds 1 to 4 had run, so these four now write other functions than they did then; the others are the ones that ran.
Helpers: `cmp.py GO CS` compares the `ggen` programs call by call and counts silent and loud differences apart; `unov.py DIR` splits the
overlapping assignments of a generated program into two statements; `errf.py` lists build errors by C# function; `mk3.py` made `ggen3.py`.

**What differs there at 1e78772c53, and why.**
- The zero value of a type argument that is an array without a name has no length, and the program panics by name (Known issues). Run the
  `ggen` programs with `GO2CS_SHORT_ARRAY_ZERO=1`; then they equal Go.
- `a, a.X = b, c` loses the store to the part (Known issues, the same in 1.26.11.1): seeds 921 and 922.
- A nested array type's name prints `[?]` for its length (documented): `refl.py`, `typgen`.
- `typgen` seeds find three compile errors that 1.26.11.1 has too; the small programs are `ei1`, `ei5`, `ei6`, `am1`, `am2`.
- `exo.py` and `exb.py`, at 90b6bccf64: `reflect.PointerTo`, `New`, `SliceOf` and `ChanOf` of a defined type that holds a map with an array key, or that is
  a channel with a direction, are not the type taken from a value (Known issues). The same comparisons miss for an
  array without a name as a type argument and for `reflect.ArrayOf` over an empty array of arrays.

## Hand-written programs

| Programs | What they ask about | Beside Go at 1e78772c53 |
|---|---|---|
| `aa` to `ag`, `al`, `al2`, `al3`, `alk`, `tsw`, `ems` | Aliases of unnamed structs and interfaces, here and in another package | equal |
| `alc`, `alc2` to `alc5` | An alias of an interface as a constraint | `alc2`, `alc5` equal; `alc`, `alc3` do not build (CS0311) and `alc4` is refused (GO2CS2005), nor in 1.26.11.1 |
| `ak`, `ak2`, `ak4`, `ba` | Constants as array and map keys, constants in expressions | equal |
| `ei1` to `ei6`, `am1` to `am3` | A struct that embeds an interface: through type parameters, as a method value, under a defined type, embedded again | `ei1` CS1929, `ei5`, `ei6` CS1113, `am1` to `am3` CS0121; 1.26.11.1 does not build them either |
| `ea1` | A struct that embeds a pointer to an alias of a generic type beside a pointer to another struct (J323) | 3 of 10 lines differ, the same in 1.26.11.1 |
| `ea2` | Two embedded types with one method, one of them a func type of another package (J324) | 1 of 4 lines differs; 1.26.11.1 does not build it |
| `nc1` | A nil channel with a direction, made in 17 ways, through `==`, interfaces, maps and `reflect.DeepEqual` (J326) | 3 of 17 lines differ at 094c687c2f |
| `nc2` to `nc5` | Nil channels with a direction, read by reflect out of slices, arrays, maps, pointees and func results (`nc2` to `nc4`), and passed through a type parameter (`nc5`) (J333) | at 33db79cf7c with J326 cured: 5 of 48, 13 of 21, 9 of 16 and 3 of 8 lines differ; 1.26.11.1 does not build `nc2`, and has 10, 2 and 0 |
| `tb1`, `tb2`, `tb3` | A struct that embeds `testing.TB`; `tb2` is a package test: `go2cs -tests -test-action all`, not `run.sh` | equal |
| `ia1` | A struct laid out inline in a package that imports go/ast | does not build (CS0246), nor in 1.26.11.1 |
| `az1`, `nz1`, `nz2`, `ov1` | Arrays inside generic structs; overlapping assignment | as above: the array without a name (`az1` prints `[]` for it, `nz1` and `nz2` panic by name), and `ov1` |
| `p5-*`, `guard1` | Defined types over generic types of another package, constraint checks | equal |
| `pnm`, `flt` | Names that are C#'s own, or Go's predeclared ones | `flt` does not build: `type float float64` beside `type double float64` |
| `x5`, `x7`, `ff-*` | Labels, defer and recover, words of memory | equal |
| `w3`, `w4`, `w13`, `w15`, `dy1`, `dy2` | Type identity in reflect, order of package variables, channels as map keys, a tour of the library | equal |
| `h?`, `u?`, `un*`, `w2`, `wa`, `wb`, `wh*`, `wm`, `wn`, `wp*`, `wq`, `wr`, `wt*`, `z1`, `z2`, `lw`, `prow` | Pointers seen as numbers, `unsafe.Pointer` arithmetic, words of interfaces, maps and slices | many differ: go2cs gives a Go variable no fixed address, and refuses most such reads and stores by name. `hg`, `hl`, `hn`, `hu`, `prow` and `wb` still have lines with a wrong answer: a number kept while the collector moves the variable, a step to the field beside it. They are here to show that a change makes neither list longer |
| the others | Programs over third-party modules, named in each go.mod | see below |

Programs over third-party modules that do not equal Go, all as in earlier readings: `w5` and `gj` (the converter refuses a package of
goccy/go-json), `peb` (pebble's arena skip list is refused), `bdg` (badger's too, when it runs), `uf`, `ug`, `uje`, `um`, `w6` (words of maps and interfaces read through
`unsafe`), `gp` (gorm over sqlite, where a file structure is read from native memory; `gp3` equals Go), `eth` (gnark-crypto's assembly, which go2cs does not convert), `luat` (prints times). `luat`
runs the test scripts of gopher-lua; `LUAT` names a folder with its `_glua-tests` as `g` and `_lua5.1-tests` as `l`. `mxa`, `mxb`, `mxc`, `tls`, `tls2`, `web`, `w1`, `w10`
and `w12` use ten or more modules each and take five to twelve minutes to build on four cores.
