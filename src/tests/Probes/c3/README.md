# Probe programs of lane C3

Programs that looked for places where converted C# silently behaves differently from Go, and the scripts that generate more
of them. They are no behavioral rows: nothing here has a stored conversion, and `run.py` compares with Go on the spot. A
fault that was cured has its row in `src/tests/Behavioral`.

## Run

`run.py` converts, builds and runs each program with the scheduler off and on (`GO2CS_MN=1`), and compares the output, the
error output and the exit code with those of `go build` on the same box.

```
cd src/go2cs && go build -o go2cs-probe . && cd ../..
python3 src/tests/Probes/c3/run.py --converter src/go2cs/go2cs-probe --tree . \
    --known src/tests/Probes/c3/known.txt src/tests/Probes/c3/programs/*
```

With `--packages <version>` in place of `--tree` it takes the library from NuGet, so a published release can be run beside a
commit. With `--known` it prints only what differs from `known.txt`. The programs need about 20 minutes on four cores.

## Generated programs

`OUT` names the folder they are written to. The same call writes the same program.

| Script | What it writes | Run on 2026-12-24 |
|---|---|---|
| `copymx.py` | Copies in generic code over `[E any]`: 14 sources of a value x 7 ways to bind it x every way to change the source x 6 uses, and the copy changed with the source read | 6,660 cases |
| `copymf.py` | The same with fresh inputs for each case, in the forms that 1.26.11.1 builds too | 5,880 cases |
| `copymy.py` | Copies through channels, closures, `defer`, loops, maps, methods, embedded and nested structs, goroutines | 6,528 cases |
| `copymp.py` | `[P ~[2]int]`, a type parameter that is an array: one statement that reads and writes, named results, recovered panics | 826 cases |
| `gafuzz.py <seed> <name> [functions]` | Random generic functions over arrays, 12 for each program, each with four type arguments | seeds 1 to 440 |
| `memgen.py <seed> <folder>` | Random programs over value copies, addresses and shared storage, without generics; the state is printed after every step | seeds 1 to 260 |
| `pafuzz.py <seed> <name>` | Random nests of `defer`, `recover` and `panic`; the last panic is uncaught, so its trace is compared too | seeds 1 to 80 |
| `dgone.py <from> <to>` | `defer x.M()` and `go x.M()` with x changed after the statement (J353, J356): 28 kinds of type, 17 of place. `HIDDEN=1 USES=1`: the hidden embeds, some of which the converter refuses | 1 to 200, hidden 1 to 60 |
| `gvfuzz.py <from> <to>` | Generic bodies that store values of `T` through pointers, elements, fields and locals (issue 74); the caller holds slices from before the call and writes through them | 1 to 180 |
| `fsone.py <from> <to>` | An ordinary field named as its STRUCT type, with fields named as the methods that an embed beside it promotes (J311): calls, method values and expressions, by value and pointer, through another package. `REF` set: Go's output too | 1 to 320 |
| `fnbuild.py <generator> <from> <to>` | An ordinary field named as its type beside embedded types, most of them pointers and some nil; each method says who answers. `fnone.py`: one struct for each program; `fngen.py`: most of them generic; `fnfuzz.py`: eight structs with every kind of call | `fnone.py` 1 to 300, `fngen.py` 1001 to 1160, `fnfuzz.py` 1 to 120 |
| `ovl.py <first> <programs> <layouts>` | Random structs laid over a byte slice (issues 222 and 226): arrays, arrays of arrays, defined types, nested and embedded; reads, stores, copies, methods, maps. A few programs of a hundred do not build with Go | 5000 to 5530 on 2026-12-28 |
| `ovm.py <first> <programs> <layouts>` | The same structs as variables and elements, seen as bytes, with pointers moved to a field | 100 to 280 |
| `places.py <first> <count> [layouts]` | The places in a random struct: their numbers, `==` and map entries of pointers made in seven ways, stores through one and loads through the other; see below | 1 to 12 |
| `reflarm.py <first> <count> [layouts]` | The library through a POINTER to a random struct: `%v`, binary, json, xml, gob, DeepEqual, and reflection's stores and addresses. Line by line, as `places.py` | 1 to 14 on 2026-12-28, 11,089 checks |
| `initgen.py <first> <count> [hidden]` | Package variables over three files and two packages, whose initializers say when they run (issue 105). `hidden`: methods behind an interface read variables too, which Go's order does not track; programs `inithid`, `initpat`, `initmap` are that case by hand | 1 to 16, 100 to 139, hidden 200 to 239 on 2027-01-01 |
| `initlate.py <first> <count>` | Package variables of 50 kinds among initializers that run code, read through an interface before and after they are set, in two packages (issue 105). Each read is a line of its own; `initlatecmp.py` compares two versions read by read. Programs `latebuffer`, `latetable`, `latestruct`, `latenamed`, `lateaddress` | 1 to 20, 1000 to 1069: 4,729 reads |
| `copygen.py <first> <count> [checks] [all]` | A value that is an array, or has one at some depth (44 types), through one to three of 240 hands: interfaces, channels, maps, closures, `defer`, `go`, generic code, `reflect`, `slices`, `maps`, `iter`, another package. Every holder is printed after each change of the source, the result and the copies. `all` adds the four hands that differ in 1.26.12.3; programs `arrmakefunc`, `arrifacelit`, `arrsnapshot`, `arrsheet`, `unstcurry`, `unstassert` | 477 programs, 11,448 checks on 2027-01-01 |
| `strgen.py <first> <count> [checks]` | A string made from a byte slice whose memory is written while the string is in use (J685): 23 origins of the bytes, 70 ways to make the string, 60 ways to write, 19 uses, and 41 checks where all stand in one statement or a loop | 1 to 45, 200 to 239 on 2027-01-02 |
| `strview.py <first> <count> [checks] [labels] [nocap]` | The strings that go2cs can keep as a view of the bytes, used only in the ways that allow it, among random control flow in which the bytes are written through other names (J685, J677). `labels`: a case label writes the bytes of the tag, program `viewlabel`. `nocap`: what 1.26.12.3 can build. A check that Go refuses is left out | 1000 to 1059, 5000 to 5069, 7000 to 7064, 8000 to 8059 |
| `seqgen.py <first> <count> [checks] [local] [pull] [bytes]` | Random iterators (`iter.Seq`, `iter.Seq2`) and random loops over them (J627). The iterator says what it does when `yield` gave false, in its defers and at its end; the loops break, return, panic, defer and keep the variable; the same iterator is called directly and through `slices.Collect`, `iter.Pull` and adapters. Every third program has its iterators in another package. `local`: the iterator is a literal in the function that ranges over it. `pull`: functions that J627 writes with `yield return`, ranged over as a call, the library's own among them; programs `seqnil`, `seqspeed`, `seqsheet`. `bytes`, with `pull`: they hold strings made from bytes that they and the loops write; 9029 does not end in Go either. `seqcmp.py` compares two versions with Go check by check | 1000 to 1059, 2000 to 2059, `local` 3000 to 3049, `pull` 4000 to 4039, 5000 to 5059, 6000 to 6059, 8000 to 8069, `pull bytes` 9000 to 9039: 11,970 checks |
| `embi.py` | Every interface of Go's library embedded in a struct, by value, through a pointer, one struct further up and under a defined type | 182 interfaces |
| `embs.py` | Every other type of the library with methods, by value and by pointer, with the number of its methods | 652 types |

`embi.py` and `embs.py` read their types from `LIST`, which `generators/listtypes` writes:

```
export OUT=probes
(cd generators/listtypes && go run . -interfaces) > interfaces.txt && LIST=interfaces.txt python3 generators/embi.py
(cd generators/listtypes && go run .) > types.txt && LIST=types.txt python3 generators/embs.py
for seed in $(seq 1 160); do python3 generators/gafuzz.py $seed ga$seed; done
python3 run.py --converter ... --tree ... $OUT/*
```

**Two versions line by line.** Each check of `places.py` is a line of its own, `key = answer`, and `placescmp.py` counts them: right, wrong with nothing
said, panic, and what moved from the one version to the other.

```
export OUT=probes
python3 generators/places.py 1 12
python3 run.py --converter old/go2cs --tree old --save saved/old $OUT/pl*
python3 run.py --converter new/go2cs --tree new --save saved/new $OUT/pl*
python3 generators/placescmp.py saved/new/go saved/old/cs saved/new/cs -v
```

Seeds 1 to 12 are 71,000 checks and take about five minutes for a version. Some checks convert a pointer to a number and collect before they
use it, so an object may move between: one or two lines differ between two runs of one version.

A generated function that stops prints `stopped`, so one stop does not hide the cases after it. Compare those by line.

**What differs there at 1e78772c53, and why.** `copymx`, `copymf`, `copymy` and `copymp` differ only in lines that say `stopped`
(236, 184, 22 and 104): the zero of a generic struct over an unnamed array has no length, and the program panics by name (Known
issues). `embs1`, `embs5` and `embs10` do not build: a type of `runtime/cgo` as an embed, the `testing` types by value, and
`*ast.LabeledStmt` (a regression against 1.26.11.1, and the one of its kind). `embs7` and `embs11` differ in one number each of
`reflect.Type.NumMethod`. `gafuzz.py` leaves out one form, a value and a part of it as targets of one assignment
(`s, s.A = t, 9`), which loses the store to the part, in 1.26.11.1 too: program `ovl`. Without it every seed is Go's.

One program of five of `memgen.py` differs, always for one reason: it calls `swap[T any]` or a generic `Set` on an array of which an
element's address was taken before (Known issues, "A generic function that stores an array leaves an earlier slice of it on the old
values"). With the two written out as plain statements, 40 of 40 such programs were Go's.

Every program of `pafuzz.py` is `ERRTEXT` in `run.py`: the output is Go's, and the trace of the uncaught panic has no argument values
and ends at the first function that has a `defer` where another one further up has one too, as in 1.26.11.1 (Known issues).

## Hand-written programs

`programs` holds 365 modules, most of a single file, written for one question each, in December 2026 and January 2027. The names say little.

`twins` holds programs about M:N twins. They print the count of threads on standard error, so they are not part of `run.py`: build them with
`GoTwinsFor` naming their projects, run them with `GO2CS_MN=1`, and compare the count with that of an older release. `tools/twcmp` compares
the twins of two builds without running them. `seqgen.py` with the mode `park` (and `pull`) writes iterator functions that wait.
`twins/tw7` has 82 ways of waiting, each in a library package and from 1,000 goroutines: name them on the command line, one to a run.
What they ask about:

- arrays: copies, addresses of elements and fields, slices of arrays, arrays in structs, maps, channels and interfaces;
- generics: constraints, type sets, shape witnesses, zero values, conversions, local types in generic functions;
- the order in which operands, calls and targets are evaluated; `defer`, `recover` and named results;
- `reflect`, `unsafe`, `%T` and `%v`; method values and expressions; embedding and promoted methods; line numbers in stacks;
- small programs over modules: antlr, ariga atlas, ent, ginkgo, samber/lo, httprc, x/tools.

`jan-*` are the rows of commits that were taken out of the release on 2026-12-24 (a struct type as a type parameter's core type,
and the length a constraint names). They are for January, with `reada`, `readb`, `lenzero` and `wide12`.

`known.txt` lists the programs that differ from Go at 1e78772c53, with the first difference. Most are described in
`docs/KnownIssues.md`. A program that is listed and becomes `SAME` is good news: take its line out.

Not here: Go's own test programs, which this lane ran as well (`test/` and `test/typeparam` of the Go repository), and programs
whose output changes from run to run.
