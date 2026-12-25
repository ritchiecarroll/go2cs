# Programs that found faults: COORD's part

What random and hand-written programs found while 1.26.12.1 was made has its rows in `src/tests/Behavioral` and its unit tests. This
folder keeps what did the finding, so that a later change, and the next Go release above all, can be run against new programs too.

It is raw material on a branch, not a part of the build. The January task (J250) gives it one runner, together with Go's own test programs.

## Generators

Each script writes one Go program (a folder with `go.mod` and `main.go`, some with packages below it) from a seed. The program prints what it
did, line by line, and stops nothing: a panic is caught and printed. The test is that the converted program prints what `go run` prints.

| Script | What its programs do |
|:--|:--|
| `gen_amatrix.py` | calls: variadic and plain, through every kind of callee and argument, with stores through the parameter seen (or not) by the caller |
| `gen_bmatrix.py` | arrays and structs that hold arrays cross every place where Go copies; after each step what every place holds |
| `gen_cmatrix.py` | constraints x bodies x type arguments. Go's own compiler drops what is not legal. |
| `gen_cmatrixb.py` | constraints x bodies x type arguments. Go's own compiler drops what is not legal. |
| `gen_constret.py` | func literals whose arms are constant expressions, over every number type, in several places. usage: gen_constret.py DIR SEED |
| `gen_cpmatrix.py` | random functions that copy, assign, swap, box and hand on values that hold arrays: generic over any, generic over ~[2]int, and with concrete types. Every function returns all its variables, and its caller prints them beside  |
| `gen_cqmatrix.py` | random functions that copy, assign, swap, box and hand on values that hold arrays: generic over any, generic over ~[2]int, and with concrete types. Every function returns all its variables, and its caller prints them beside  |
| `gen_dmatrix.py` | random nests of defer, panic, recover, return, Goexit, named results, loops and calls; a trace of every step |
| `gen_ematrix.py` | `type D lib.B`, B's method promoted through 0..2 embeds and a last one that is a GENERIC or a plain type, every package/exported/pointer mix |
| `gen_ematrix2.py` | as gen_ematrix, 0..3 embeds, and EVERY hop generic or not; pointers at random |
| `gen_fmatrix.py` | writes a Go program that stores a func value of every written form through every kind of store, in both directions between a defined func type and its unnamed signature. Each case is one function c<ctx>_<fam>_<kind>. |
| `gen_gmatrix.py` | the stores of gen_fmatrix.py for the other types Go assigns to implicitly. PART: err (errors, Stringers), any (any), con (containers, pointers, structs), num (strings, numbers, bools) |
| `gen_gsmatrix.py` | the shared-storage operations of gen_smatrix inside generic functions over [S ~[]E, M ~map[int]E, E any] |
| `gen_hmatrix.py` | generic types and functions under constraints with methods that embed or only contain one another; functions build and hand on each other's types; main checks identity (assertion, switch, typed variable, map, func value) |
| `gen_imatrix.py` | own packages named like the library's (and like C#'s words), imported beside them in every form |
| `gen_imatrixb.py` | own packages named like the library's (and like C#'s words), imported beside them in every form |
| `gen_jmatrix.py` | random types and values through json (both ways, indent, tags), gob, fmt's verbs and reflect.DeepEqual |
| `gen_kmatrix.py` | constant declarations (iota, implied repetition, typed, untyped, defined types, big, float, rune, string, complex, bool, local, shadowed) and their uses: any, typed variables, arithmetic with variables, shifts, array sizes, i |
| `gen_lmatrix.py` | loops x clause forms x bodies: per-iteration variables, captures, addresses, jumps. GOVERSION 1.26 or 1.21. |
| `gen_mmatrix.py` | random operations on maps of many key and value types; what they hold after each step |
| `gen_nmatrix.py` | every awkward name in every position; one package per position, one function per name. SKIPFILE: lines "position name" left out |
| `gen_o2matrix.py` | as gen_omatrix, but with ONLY the parentheses Go needs (precedence is tested); arithmetic of every width over variables, fields, elements, map values and pointers: binary and compound operators, shifts, unary, ++, conversions |
| `gen_omatrix.py` | arithmetic of every width over variables, fields, elements, map values and pointers: binary and compound operators, shifts, unary, ++, conversions, constants mixed in, comparisons, min/max; panics of division and shift caught |
| `gen_pmatrix.py` | random paths into nested values, written to in every form; what changed in the root and in a copy taken before |
| `gen_rmatrix.py` | range over functions: nested, labelled, with break/continue/goto/return/defer/panic/recover out of the body, iterators that defer, recurse, panic, or go on after false; iter.Pull |
| `gen_smatrix.py` | random operations on slices, arrays and maps that share storage; after each step what every one of them holds |
| `gen_tmatrix.py` | a Go program that declares every type constructor over every kind of inner type, as an alias and as a defined type, half of the inner declarations after their use, and uses each in a variable, a function and %T. |
| `gen_umatrix.py` | random string, []byte and []rune operations over valid and broken UTF-8, plain and defined types, generic and not |
| `gen_vmatrix.py` | package variables that depend on each other across files and packages; the trace is the order of initialization |
| `gen_wmatrix.py` | random control flow: goto, labels, fallthrough, switch in every form, select with default, if chains with init, shadowed names, closures, returns from the depth |
| `gen_xmatrix.py` | nested calls with a trace, in every statement position. Only what Go specifies: the order of calls, receives and && \|\|; no variable that a call of the same statement changes |
| `gen_ymatrix.py` | random defined types of every constructor with random method sets (value, pointer, promoted, generic), and what an interface holding one says: assertion, type switch, call, ==, map key, %T %v %+v, reflect |

`soak.py` has the table `FAM` with the arguments used for each family, and runs new seeds without end: Go twice (a program whose two runs
differ is thrown away), then the converted program. Its paths are the variables `$WORK` and `$GOROOT`, to be set before it runs.

**Seeds that were run at the last commit of 1.26.12.1** (converter of ac85c374a9, Windows x64): 9601 for every family, Debug; 9602 for cp, cq,
cr, cs and 9603 for ct to cw, b, d, h, k, o, oo, p, r, j, x, y, Release.

## Known to differ, and why

| Family | What differs |
|:--|:--|
| m (`gen_mmatrix.py`) | the order in which `fmt` prints the keys of a map whose keys have different types: Go orders them by the address of the type |
| r (`gen_rmatrix.py`) | `for arr[i] = range f`, where `f` goes on after the body returned false: Go stores the value before it panics (J244) |
| y (`gen_ymatrix.py`) | which of Go's two texts a call through a nil pointer to a value method prints: Go's depends on inlining (J201) |
| j (`gen_jmatrix.py`) | gob's first type number, and `[?]` for the length of a nested array type's name |
| o, oo | which of two panics in one statement comes first, where Go's specification leaves it open |

## Hand-written programs

`programs/NAME`: one shape each, most of them the smallest program that showed a fault, and the libraries' programs of 24 December. Some do not
build with the converter by design: their fault is a known one. A folder says nothing about its state; run it and compare.
