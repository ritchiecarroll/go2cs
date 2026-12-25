# Reviewer probe programs

Go programs and program generators written by the A reviewer while reading the seats of release .5
(2026-12-22 to 2026-12-24). Each one asks a single question of the converter: does this Go shape, converted
to C#, print what Go prints? They are kept so that every later change can be run against them.

Text only: Go sources, `go.mod` files, generators (Go, perl, shell), their input files, and notes. No Go
output, no converter output and no build output is stored; `go run` makes Go's side again.

- 401 Go modules, 620 `.go` files, 37 perl and 8 shell scripts, about 6 MB.
- No module has a dependency outside the standard library; all of it builds with `GOPROXY=off`.
- `$GO2CS_TREE`, `$GO2CS_EXE` and `<dir>` stand for machine paths everywhere; no file holds one.

## Layout

| Path | What |
|---|---|
| `tools/run-one.sh` | one program against one go2cs tree: Go three times, convert, build, run three times, compare |
| undated folders (`arith-var-var`, `embed-depths`, ...) | the generators; each folder is one generator module |
| `min/` | 148 small hand-written programs, the smallest program for each finding |
| folders ending in a date | hand-written programs (and a few generated ones with their generator) for one read |
| `day-seats-2026-12-24/` | the largest of those: 127 modules for the seats of the last day |
| `day-seats-2026-12-25/` | five programs for the two reads of the night before the seal (rows 539, J252) |
| `README.txt` in a folder | that folder's notes: which program holds which shape, unit by unit |

The per-folder notes were written beside the measurements. Where they name a file of captured output
(`go1.txt`, `go-output.txt`, `cs-at-...txt`, `before-...txt`, `*-build.txt`), that file is not kept here;
the sentence around it still says what was found. Results in them are for the commit they name.

## How one program is run and compared with Go

Every program prints one line per unit, and the line begins with the unit's id or label. Most hand-written
ones run each unit under its own `recover`, so one stop does not end the others. The method is the same for all:

1. **Go's side.** `go run . > go1.txt`, three times. The three must be equal bytes; a program whose runs
   differ is not compared by line (see *Known to differ*).
2. **Convert** every package of the module in dependency order, the output directory as the second positional:
   `go list -deps -f '{{if not .Standard}}{{.Dir}}{{end}}' ./...` gives the order; in each directory
   `$GO2CS_EXE -go2cspath $GO2CS_TREE/src . .`
3. **Build** the main package's project: `dotnet build <name>.csproj -c Debug`.
4. **Run** it three times, stdout with `\r` removed; the three runs must be equal.
5. **Compare** by line: `diff -a go1.txt cs1.txt`. Use `-a` and `grep -a`: some outputs hold raw bytes.

`tools/run-one.sh <name> <module dir>` does steps 1 to 5 in a copy under
`$GO2CS_TREE/src/tests/Behavioral/now_<name>` and prints `lines go=N cs=N differing=N`.
One conversion and one build at a time on a tree.

With a **published tool** in place of a tree: `go2cs -recurse=nuget <module dir> <out dir>`, then
`dotnet build <project> -c Debug -p:GoStdLibVersion=<version>` on the project beside the `main.cs` it wrote.

Reading a result that is not clean:

- A unit whose C# does not build: generated programs take a skip file or `-skip=` list (each generator's
  head comment says how); leave the unit out, build again, and count it as *not building*.
- A program with units that end the process takes `WU=<n>` in its environment to run one unit alone.
- Three classes, never one number: **as Go**, **wrong without a message** (silent: the one that matters most),
  **loud** (does not convert, does not build, or stops with a name).
- Two arms on one program (before and after a change, or the last release and now):
  `day-seats-2026-12-24/generic-containers-over-arrays/lcmp.pl go.txt first.txt second.txt` classes every unit
  on both arms, `pdiff.pl go.txt cs.txt "NN"` shows the parts of one unit that differ, and `fparts.pl`,
  `tcmp.pl`, `cmpg.pl`, `cmpr2.pl`, `tab15.pl`, `tab19.pl` do the same for the larger tables beside them.
  The question that matters is *right on the first arm and wrong on the second*.

## The generators

Each prints or writes a Go program; `go run .` in the generator's folder, flags as shown. Sizes are units
of the program written with the arguments given.

| Folder | Shapes | Run | Units |
|---|---|---|---|
| `embed-depths` | random trees of embedded structs over three packages, five levels deep; every selector `go/types` accepts, by value and through a pointer | `go run . -seed=N -n=3 [-defs=8] [-plain=..] [-skip=..] -out=<dir>` | see *The six seeds* |
| `arith-var-var` | every sized and defined integer and float type: all binary operators at the limits, shifts at and past the width, op-assign on eleven kinds of place | `go run . [skip.txt] > main.go` | five-digit ids |
| `arith-var-const` | a typed variable with a constant in every context a result lands in | same | |
| `conversions` | all integer and float pairs, int to string, string / []byte / []rune with invalid UTF-8, defined types over each | same | |
| `constants` | constant expressions | `go run . prelude.go.txt exprs.txt > main.go` | |
| `constant-shift` | constant arithmetic around a shift of literals by a named untyped constant, 22 places | `go run . -seed 1 -n 1600 -out <dir> -module sh1` | 1,600 (`seed-1` is that program) |
| `copy-statements`, `copy-source-by-destination` | 32 places a value is read from x 38 places it is stored to x 5 value shapes | `go run . > main.go` | |
| `sharing-place-by-reference` | 26 addressable places x 30 ways of taking a reference x 5 value shapes | same | |
| `zero-values-and-receivers` | pairs of zero values that must be two values; value and pointer receivers | same | |
| `eval-order` | every operand a call that records its name | same | about 100 |
| `operand-order` | a place X and a call that changes X, in every operand position, 10 kinds of place, 9 types | `go run . [-from=N -to=M] > main.go` | 2,991 and a second table from id 3005 |
| `value-into-interface` | a place X put into an `any` beside a call that changes X, fifteen types | `go run . > main.go` | 5,505 |
| `append-values` | appends to defined, generic and unnamed slices with every kind of value | `go run . [-skip=52] > main.go` | 85 |
| `random-statements` | random statement programs: scoping, closures, defer / panic / recover, labelled jumps, goto, every range form, select, type switches | `go run . -seed=1 -count=300 [skip.txt] > main.go` | 300 programs a seed; seeds 1 to 3 |
| `methods-interfaces` | value and pointer receivers, embedding at two depths, interface values, method values and expressions | `go run . -seed N -count N -ops N [-skip=file]` | by flags |
| `methods-only` | method declarations on every kind of receiver | `go run . -lean -dense -touch -seed 41 -n 50 -out <dir>` | by flags |
| `declarations-only` | type declarations over three packages; nothing is used, the question is whether it builds | `go run . [-lean] -seed 2 -n 60 -module dg -out <dir>` | by flags; seeds 7, 8 and 22 found `declarations-red-2026-12-23` |
| `pointer-identity` | 5 value types x 10 places x every pair of ways to make a pointer to one spot | `go run . > main.go`, then append `fixed.go.txt` | |
| `generics` | operation templates crossed with 18 type arguments over a fixed generic library (`lib.go.txt`) | `FROM=0 go run . [skipfile] > main.go` | about 610; `FROM=36` about 170 |
| `generics-three-packages` | the same across three packages (`t/lib`, `t/mid`, main) | `go run . [skipfile...] > main.go` | `units-left-out.txt` lists the ids left out on 12-22 |
| `one-type-three-packages` | `lib.Named[time.Duration]` made in a library and in the program must be one type | fixed program | 14 |
| `reflect-libraries` | random types and values through json, xml, gob, text/template, fmt, reflect, sort, slices, maps | `go run . -seed N [skipfile...] > main.go` | by seed |
| `panic-flow` | 54 panic sources x 17 ways to recover x 9 stack shapes | `go run . > main.go` | 2,322 |
| `panic-state` | 112 statements a panic cuts short x 6 kinds of place | same | 672 |
| `flow-and-concurrency`, `-2` | hand-made goroutine programs whose output Go fixes, each unit under a watchdog | fixed programs; see `HOW-TO-RUN.txt` | 70 and 21 |
| `across-packages-2026-12-24/generator`, `conversion-sites-2026-12-24`, `defer-go-value-methods-2026-12-24` | perl: one call or one conversion site a unit, in one package and across three | `perl generate.pl <seed> <count>` | 1,170 and 698 at seed 1 |
| `day-seats-2026-12-24/generators`, `.../pointer-word-forms-generator`, `.../func-type-signatures-generator`, `.../reflect-channel-direction-*`, `.../constant-results-316-units` | generators for that day's tables | in `day-seats-2026-12-24/README.txt` | 92 to 92,341 |

A generator's output is kept beside it only where the program is itself the record of a read
(`constant-shift/seed-1`, `two-late-cures-2026-12-24/sg1`, the `day-seats` tables). After generating, take out
on Go's side the units Go rejects and the units whose output holds an address or changes between runs
(`generics/filter.sh.txt` is that loop).

### The six seeds

`embed-depths` with `-n=3` and seeds 1 to 6. The extra arguments of each seed are in
`embed-depths/unit-states-2026-12-23/edargs-<seed>.txt`:

| Seed | Arguments |
|---|---|
| 1 | `-seed=1 -n=3 -plain=a12,A9` |
| 2, 3, 4 | `-seed=N -n=3` |
| 5 | `-seed=5 -n=3 -defs=8` |
| 6 | `-seed=6 -n=3 -defs=8 -plain=A14,ad3,ad2,AD6,AD8,BD3,BD6,BD9,MD3,MD8,md11` |

About 1,000 to 1,400 units a seed, a pair (by value, through a pointer) for every selector. `edskip-<seed>-z6.txt`
lists the units that were left out on 2026-12-23 with the error code of each (`GO2CS2026`, `CS1929`); it is a
starting point, not a rule: build without it first, a later tree builds more. `min/pd1` to `pd8` and `min/pm1`
to `pm8` are the small programs reduced from what the seeds found.

## The hand-written programs

Every program's first comment says what it asks. By area:

| Where | Shapes | Size |
|---|---|---|
| `day-seats-2026-12-24/generic-containers-over-arrays` | containers people write over `[2]int`, named arrays, a uuid-like `[16]byte` and structs with arrays: LRU, ring, B-tree, skip list, heap, iterators, `slices.SortFunc`, `sync.Pool`, `atomic.Pointer`, caches with array keys, reset to zero, zero values nobody wrote | 7 programs, 11 to 29 units each; `for-1.26.11.1` holds four cut to what that release builds |
| `.../array-type-parameter-swaps-and-named-results-50-forms` | swaps, rotations and named results under `P ~[3]int` | 50 forms x 2 type arguments |
| `.../own-struct-type-beside-unnamed-12-units`, `.../type-over-foreign-struct-with-hidden-arrays-13-units`, `.../promoted-unexported-method`, `.../named-array-over-named` | the shapes of the last rows of the release | 12, 13, 62 + 10, 16 + 7 + 8 + 8 units |
| `.../pointer-*` | a pointer that went through a number: 22 ways, with and without a collection, one and eight goroutines | 12 to 356 units a program |
| `.../reflect-*`, `.../structof-*`, `.../func-type-*`, `.../method-lengths-*`, `.../one-field-struct-*` | reflect over declared interfaces, one-way channels, func types with arrays, `StructOf`, one-field structs | 10 lines to 92,341 units |
| `.../panic-*`, `.../goexit-*`, `.../range-func-*`, `.../callers-*`, `.../init-frames-*` | what a deferred call, `runtime.Callers` and `Goexit` see | 7 to 134 units |
| `.../keyword-type-names-92-units`, `.../package-named-type-*`, `.../foreign-array-*`, `.../empty-array-*`, `.../constant-results-*`, others | names, foreign array types, empty arrays, untyped constants at results | in that folder's notes |
| `min/` | generics (`gf`, `gk`, `gz`, `oz`, `mc`, `zg`), bare returns (`br`), unsafe and pointer words (`pw`, `rp`, `av`, `nr`, `tk`, `if`, `fx`, `ptr2d`), names and syntax (`sx`, `sh`, `nk`, `sc`), embedding (`pd`, `pm`, `xp`, `bf`, `rf`), maps and slices of arrays (`ns`, `ua`, `me`, `mm`), ways a program ends (`ex1`, `ex2`), parallel assignment (`sw1`) | 148 programs, 10 to 350 lines of output |
| `day-seats-2026-12-25/deep-panic-frames-20-units`, `.../deep-panic-cost-13-shapes-by-depth` | the frames a recovery handler reads after a panic passed deferring functions, and what the way up costs at two depths (arguments: a shape such as `t07`, then the depths; times go to stderr and are not compared) | 20 units; 13 shapes |
| `day-seats-2026-12-25/empty-array-of-arrays-*` | `[0][2]int` beside `[0][3]int`, `[2][0][2]int` beside `[2][0][3]int`: lengths, names, identity, map keys, assertions in `reflect` and in `any` | 36 units; 44 questions, one a line |
| other dated folders | one read each: embedding (`deep-field-reach`, `embed-iface-twice`, `embed-names`, `defined-over-hidden-promotion`, `declarations-red`), receivers (`func-type-receivers`, `generic-receivers-array-parameter`), constants (`constant-operand-types`, `identity-conversion`), generic witnesses (`generic-type-witness`), the rows of each night (`rows-350-to-358`, `union-rows-370-to-376`, `last-commit-rows-377-to-383`, `two-late-cures`, `seats-*`), golib (`p1-golib`, `word-through-a-bare-number`), `paren-tuple-store` | 1 to 10 modules each |

`for-published-tool-2026-12-23` and the `for-1.26.11.1` folders hold variants of programs changed only as far as
the last release needs to build them; they are the arm for *right in the last release and wrong now*.

## Known to differ, and why

State of 2026-12-24 at the frozen code of the release (`ac85c374a9`), Windows x64, Debug. A later tree may
cure any of these; a unit that is listed here and comes back as Go is good news, not a fault of the program.

**Go itself gives more than one answer** (do not gate these by line):

- `eval-order` units 4, 83, 99 (when a panic lands among calls) and 39 (`make(len, cap)` order).
- `value-into-interface`: the 54 units in `inline-dependent-ids.txt` answer differently with and without
  `-gcflags=-l`; judge them against both. `operand-order`: the map literal `{"x": X, "b": b()}` likewise, and
  unit 651 ends Go 1.26.12's own compiler: skip it.
- `conversions`: int to float and back at the type's maximum is out of range. `min/rp3`: its last line is not
  valid Go; compare the first 24.
- Map keys of several dynamic types printed by fmt (`type-keys-print-order`): compare two converters, not Go.
- `goexit-panic-recovered-further-out-28-units` unit 40 is a race between the crash and main's next line.
- Timing programs print nanoseconds that differ from run to run: `pointer-*-price*`, `func-value-prices`,
  `reflect-channel-direction-price`, `range-func-loop-timing`, `min/tk3`, `min/if3`, `min/pw6`, `min/pw7`, and
  the `*_TIME=1` modes. Build them in Release and read them by hand.
- `runtime-pulls-12-units` prints one hash on stderr that differs by process; `panic-stand-ins-no-imports`
  prints on stderr only.

**Programs that end the process**: `min/ex1` and `min/ex2` (the mode is the first argument; `exitp2.sh` runs
the modes), `panic-frames-134-units` units 126 to 134 and the goexit programs' units 40 to 42 (only with
`WU=<n>`), and `one-field-struct-table-79-values-96-types`, where 12 values end the process: run it one value
per process (`pervalue.sh`). Its Go output is 14 MB.

**Do not build in C#, known and loud**: `min/sx3`, `sx4`, `sh05`, `sh06`, `sh07`, `sh12`, `sh16`, `sh17`
(builtin names declared again), `nk05` (refused by name; `nk05b` is without the marker letters), `nk06`
(`nk06b` is without the one method), `pm1`, `pm5`, `pm7`, `fv1`, `rf1` (three refusal shapes), `pw11` (one line;
`pw11b` is without it), `one-type-three-packages` (three generic function values; closures in their place
run the rest), `append-values` unit 52, `defined-over-foreign-struct-does-not-build`,
`package-named-type-generic`, `foreign-array-type-unnamed-conversion`, the two in `promoted-unexported-method`
named so, and the keyword names `partial`, `value`, `not`, `float`.

**Documented in Known issues**:

- The zero value of a type parameter whose type argument is an unnamed array (`[2]int`) has no length in C#:
  methods of generic types stop by name, and conversion warns with `GO2CS2019` where non-generic code names such
  a type. In `generic-containers-over-arrays` this stops 3 to 7 units a program;
  `GO2CS_SHORT_ARRAY_ZERO=1` gives the last release's behaviour and lets those units be compared. The same stop
  is the one line of 100 in the 50 swap forms.
- `reset-to-zero-11-units`: 7 of 11 print `[]` for `[0 0]` after `o = optional[T]{}` in generic code, silently.
  This program is the gate for the January cure (J234).
- A walk from a first field's pointer and the numbers of field pointers (`min/tk1`, `tk4`); `//line`
  directives against `runtime.Caller` (`min/sx6`); the three channel directions as one `reflect.Type`
  (`distinct-types-one-reflect-type`, `type-number-8-units` lines 1 and 2); `[?]int` for an unnamed array in a
  panic's text; gob over a type on a named array (`named-array-over-named/json-gob-7-units`, 3 units).

- `day-seats-2026-12-25/empty-array-of-arrays-*`: an empty array of unnamed arrays carries no inner length. The
  two types are one type to `reflect`, to `any ==`, to an assertion and to a type switch (the first case listed
  wins), silently; inner lengths and sizes stop by name; names print `[0][?]int`. 30 of 36 and 15 of 44 lines
  differ after J252, which answers the outer length. The last release does not build the 36-unit program (its
  type switch); `empty-array-of-arrays-35-units-for-1.26.11.1` is that program without the switch and unit 36, for that arm.
- `day-seats-2026-12-25/deep-panic-cost-13-shapes-by-depth` shape `t07`, `runtime.Callers` from a deferred call at
  every level while a panic passes: right, and slow beyond the square (4,000 levels 14 s, Go 8 ms at 16,000).
  Do not run it at 16,000. `deep-panic-frames-20-units`: one line of 32, the name of an iterator closure, and
  the line number of `runtime.Callers` itself on every line.

**Old and small, in the folder notes**: a method value's extra frame and the line of a one-return closure
(`callers-control-no-panic-7-lines`), the receiver of a deferred call with more than 15 arguments
(`defer-go-value-methods`), ten switch units (`two-late-cures/sg1`), the stores `min/if1`, `if6`, `if7` and
`min/pw3` name, `min/sw1` at the last release.

**Not run on any converted tree** (Go's side only): `january-p2-stack`, `func-type-one-literal-two-instantiations-8-lines`,
`func-type-two-places-15-lines`.

**Need more than the plain run**: `flow-and-concurrency` (built with twins, run with `GO2CS_MN=1`; see its
`HOW-TO-RUN.txt`), `min/tk2` (40 seconds), `p1-golib-2026-12-23/pa2` (Windows only), the multi-package modules
(convert in dependency order), `embed-names-2026-12-23` (its four `gen-m*.sh <outdir>` write the modules).

## What a runner must keep

- `min/sx5/main.go` starts with a byte order mark and has CRLF line ends; that is the test. It needs
  `-text` in `.gitattributes`, or a checkout changes it.
- `day-seats-2026-12-24/callers-below-main-pkg-errors-7-lines/errors` is a copy of three source files of
  `github.com/pkg/errors` v0.9.1 with its LICENSE (BSD 2-clause). It is the only code here that the reviewer
  did not write.
- `gotype-placement-csharp` (hand-written C# files) and all captured outputs stayed behind on purpose.

## What was checked when this folder was made

Every module builds with Go 1.26.12 and `GOPROXY=off`. No file holds a machine path, a user name or an
address. The programs were not run again for this folder: each printed the same in three `go run` runs on the
day it was written.
