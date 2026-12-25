# C4's probe programs

Programs that found faults in go2cs in December 2026, and the generators of random programs that found more. Each is run by Go and as
converted C#, and the two outputs are compared.

- `generators/`: 23 generators. `generate.sh BASE DIR` makes one set of 60 programs with seeds from BASE; the same BASE makes the same set.
- `programs/`: 907 programs written by hand, most of them the smallest form of one question. A name says nothing; `programs.txt`
  has each one's result, its size and the packages it uses.
- `run.py`: converts, builds in groups, runs and compares. Its head says how the results read.

## Run

`$REPO` is a checkout whose library is built, `$CONV` a converter built from it, and `$WORK` a scratch folder.

```bash
export go2csPath=$REPO/src/ GoTargetOS=linux GoTargetArch=amd64
```

```bash
./generate.sh 260000 $WORK/random
```

```bash
./run.py -converter $CONV -repo $REPO -work $WORK/w -results $WORK/random.jsonl $WORK/random
```

```bash
./run.py -converter $CONV -repo $REPO -work $WORK/w -results $WORK/programs.jsonl -group 24 programs
```

With `-packages VERSION`, and `-feed FOLDER` for packages that are not on nuget.org, the library comes from the packages. That is also how
an older release is put beside: its converter, and its version. On four cores the random set takes about 8 minutes, and the
programs about 70.

A generated program that Go refuses is left out by `generate.sh`. Compare `frames*` with Go built `-noinline`.

## What the generators press on

| Generator | Programs | Shapes |
|---|---|---|
| `ordgen` | `order*`, and `reads*` with a fourth argument | the order of nested calls that print themselves; with reads of variables beside calls that change them |
| `loopgen` | `loops*` | loops in generic functions, over iterators with `defer`, `select`, labels, per-round variables |
| `gengen`, `gengen2` | `generic*`, `generics*` | bodies of generic functions, called with arrays, structs and plain types |
| `copygen` | `copies*` | copies in generic code of arrays and of structs that hold them, and later writes to the source |
| `swapgen` | `swaps*` | assignments of two to four values in generic code, named results, variables that are not read again |
| `slicegen` | `slices*` | slices and arrays that share storage |
| `anygen`, `boxgen` | `anys*`, `boxes*` | constants and values converted to an interface at every place; boxed values beside calls |
| `fngen` | `funcs*` | function literals of every kind of result, appended, called, and printed with their types |
| `appgen`, `litappgen` | `appends*`, `litapps*` | `append` and literals of defined slice types, constants of every kind |
| `litgen` | `literals*` | composite literals, keyed and not, untyped constants |
| `bitgen`, `arithgen` | `bits*`, `arith*` | bit operations and shifts of mixed constants; integer and duration arithmetic full of conversions |
| `defgen` | `defers*` | `defer`, `go` and plain calls with constants for every parameter type, `fallthrough` |
| `recvgen` | `recv*` | receivers of deferred and plain calls that are calls themselves |
| `pangen` | `panics*` | panics, recovery, what is left afterwards |
| `crossgen` | `frames*` | the frames `runtime.Callers` sees in a deferred function after a panic |
| `windows` | not in a set | as `crossgen`, and at each place `runtime.Callers` with three other skips and small buffers, and `runtime.Caller`; compare with Go built `-noinline` |
| `setgen` | `sets*` | one method set spelled as several interfaces, in two packages |
| `namedfields` | not in a set | an ordinary field named as its type, `struct { Pos; Node Node }`, beside embeds that give the same method, one to three levels deep, generic or not; every method says who answered. `namedfields.py SEED CASES NAME`, and `plain` behind it for uses that 1.26.11.1 builds too. The small forms are `np1` to `np6` and `nq1` to `nq8` in `programs/` |
| `embgen`, `embedpathgen`, `embedpathgen2` | `embeds*`, `paths*`, `pathsb*` | embedded structs and interfaces of other packages, reached by two paths |

Set 260000 at `1e78772c53`: 60 programs, one left out by Go (`funcs260002`), 43 equal, 10 differ (two of them
`frames*`, equal with `-noinline`), 6 do not build. The packages of run 51687992725 give the same.

## What is known to differ, and why

- `reads*`, `boxes*`: a variable read beside a call that writes it. Known issues, `operand-order-limits`, and `docs/DESIGN-operand-order.md`.
- `funcs*`: `[?]` for an array's length in the name of a type argument.
- `swaps*`: an element stored in the same assignment as its whole variable, `x, x[1] = y, 5`. Wrong in 1.26.11.1 too.
- `bits*`: a constant that is a rune with a bit operation keeps the converter's own type; a constant past 32 bits masked into a small type
  does not build (CS0221).
- `frames*`: equal with `-noinline`. Without it Go names a function literal after the function it is inlined into.
- `paths*`, `pathsb*`, `embeds*`: a struct reached by two paths. `pathsb*` builds from `209f10ca70` on (row 541).
- **In `programs/`,** 641 are equal, 256 are not, and 10 have an output of their own at each run (`unstable`). A program that is not equal is
  there because it showed a fault: some are cured only in part, some are documented limits or refusals, some ask what the language leaves
  open (`cap` after `append`, addresses, finalizers). `programs.txt` has 1.26.11.1 beside each of them. A program that turns from `ok` to
  something else is what to look for.
