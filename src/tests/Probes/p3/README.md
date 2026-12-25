# P3's case programs and generators

Lane P3 read other lanes' changes to the converter, the runtime library and the generator from 16 to 25 December
2026. For each read it wrote small Go programs around the changed shape, ran them under Go, converted them with the
converter before and after the change, and compared what each converted program printed with what Go printed. These
are those programs: **904 programs, 124,000 lines of Go**. They are not rows. No expected output is stored and no
gate builds them: Go beside you is the reference. Based on `1e78772c53`; not merged as it stands (January, J250).

| Folder | What it holds |
|---|---|
| `cases/d1224/` | 286 programs of 24 December, written for the reads of that day's seats. |
| `cases/<set>/` | 618 programs of 16 to 23 December in 73 folders, one per read, named as the folder was on the lane's box. |
| `gen/` | The scripts that wrote some of the programs (table below). |
| `tools/run-probe.sh` | Runs one program under Go, converts it, builds it, runs it three times and compares. |
| `tools/mkconv.sh` | Builds a converter from any commit, so that two converters can be put side by side. |
| `INDEX.tsv` | One line per program: packages, lines, whether Go builds it on Linux, the two readings below, its first comment. |

A program is a folder with `go.mod`, its `.go` files and, where it has several packages, `order.txt`: the package
folders in the order they are converted, dependencies first. 891 build with Go 1.26.12 on Linux as they stand; the 13
of `cases/hioprobe` are Windows programs (`GOOS=windows` builds them). A few folders hold a small Go tool that counts
a shape in a source tree, not a case (`cases/c4/scan`, `cases/tools`). Left out: copies of rows that are in
`src/tests/Behavioral`, programs that differ from another only in their name, and whatever was not Go source (captured
output, build output).

## Shapes

262 programs say in their first comment what they exercise, and `INDEX.tsv` carries it. The larger groups of
`d1224`: an unnamed struct or interface made in one function or package and asserted in another, with and without
type parameters (P3O, P3T, P45, P57); another package's unexported interface method reached through embeds, pointers
and wrappers, beside names of main's own (P47, P50, P51, P52, P55); struct conversions through chains of defined
types and generic types with methods across packages (P31, P3A); func literals, `defer` and `go` with captured
variables and spread calls (P34, P35, P37, P43); the order of calls and reads in one statement (P42, P3S); names
that meet C# keywords, golib's names or a package's name (P32, P41, P48, P54, P3L, P3Q, P3R, P3V); pointers and
type-parameter values in parentheses (P53); conversions between strings, byte and rune slices under a type
parameter (P37, P38); swaps and named results over arrays in generic code (P59); `reflect` and `unsafe` over
structs with arrays (P3G, P3Z). The earlier sets are not described here set by set, since for most of them that
would be a guess. Examples: `pf` promoted fields through embeds across packages, `ae` and `ar` constants and
literals appended to defined slices, `g5` two packages of one name, `nrprobe` named results read after the return.

## Running one, and comparing with Go

    GO2CS_TREE=<go2cs checkout, core built> GO2CS_BIN=<converter> tools/run-probe.sh d1224/P60A x

prints `P60Ax go=0 conv=ok build rc=0 [] run1=0/DIFF run2=0/DIFF run3=0/DIFF`. `same` means the run printed Go's
output byte for byte. The copy it converts stays in the checkout's `src/tests/Behavioral` as an untracked folder.
For the packages instead of a local core, convert with `-recurse=nuget` into a folder of its own and build with
`-p:GoStdLibVersion=<version>`. Two converters side by side, with one core, is how a read told a seat's lines from
its base's: `mkconv.sh base <sha>`, `mkconv.sh seat <sha>`, then the program once with each under two suffixes.

## Generators

| Script | Writes | As used |
|---|---|---|
| `spgen.py <seed> <statements> <c or r>` | Statements whose operands are calls that note their order; `r` adds reads of a variable the calls change. | Seeds 11, 12 (`c`) and 13, 14, 15 (`r`), 100 statements: `d1224/P3SA` to `P3SE` (the first three then through gofmt). |
| `appendexpr/gen.go <out.go>` | 400 constant expressions, each checked with go/types, appended to a defined `[]float64`. | Seed 20261223, in the source: `ar/P3RD`. |
| `genea.py`, `geneb.py`, `genec.py`, `genec2.py` | Three or four packages whose types are named like standard-library packages. | Names `unicode,container,encoding,text,sync,math,os,io,path,hash,log,runtime,crypto,net,internal,image`, also with a `t` before each; packages `store depot cache` and `keeper bin holder`: `d1224/P3EA` to `P3EJ`. |
| `genra.py <name> <out> <pkg[=alias],...>` | Packages named like C# keywords and golib's names. | `plain,event=ev,object,lock,fixed,in,ref,internal,builtin,slice,array,channel,token=tokens,sstring`: `d1224/P3RA`. `plain,object,lock,fixed,in,ref,internal,params,base,checked`: `P3RB`. |
| `genla.py <name> <out> [exclude]` | One unit per func-literal form. | `d1224/P3LA`, `P3LB`. |
| `lkgen.py <r or c>`, `vbgen.py` | Variables and fields named like C#'s reserved (`r`) and contextual (`c`) keywords. | `d1224/P3LC`, `P3LK`, `P3VB`. |
| `genqb.sh <name>` | A package reached by a nearer namespace of the same name. | `d1224/P3QBs`, `P3QBb`. |
| `mkarr.sh <root> <a> <b> <c>` | Another package's named arrays, with two controls. | `d1224/P3BA`, `P3BB`, `P3BC`. |
| `cut.py`, `splitu.py` | Helpers: cut functions out of a program; list the units that moved between two emissions. | |

The generated programs are kept as well, since they are small. Run again on 25 December, `spgen.py` and `genra.py`
wrote theirs byte for byte; the others were not run again.

## What is known to differ

On the packages `1.26.12.1-ci.51654369160` (converter of `2321e1c467`, Linux x64, Release, three runs, Go 1.26.12
beside), 255 programs of `d1224` were run on 24 December: 161 printed Go's, 31 built and printed something else, 63
did not build. None of the 94 was right with the released 1.26.11.1. `INDEX.tsv` has the reading for the 248 that
are kept here. The 63 were not run again; most are the failures a seat of the day cured, seen at its base. The 31 were run
again with the converter of the sealed commit `1e78772c53` (in a tree at `f75997bf8b`, whose golib and generator are
the same): 12 print Go's now, 19 still differ. Those 19, with the Known issues entry that covers each (`docs/KnownIssues.md` at the sealed commit):

| Program | What differs | Entry |
|---|---|---|
| P45D, P45E, P45F | A pointer to an unnamed struct over a type parameter, made in one generic function and asserted in another, reads false where the struct holds another unnamed struct or interface. Silent. | "An unnamed struct behind a pointer that another package's function makes is another type" |
| P45A, P45C | The same, and in a library package without a constraint of basic types. Line 1 also: a value written out, a nil `*struct{ X int }`, asked in a generic function. Silent. | The same entry. **None** for line 1's direction: the entry says only the generic value asked with the type written out. |
| P3OD | Line 1: `&struct{ X int }{1}` asked in a generic function as `a.(*struct{ X T })` reads false. Silent. | **None** for this direction (the same entry, the other way round). |
| P3OE | A pointer to an unnamed struct that another package's function makes, asserted in main. Silent. | The same entry. |
| P3TB, P3TG | A slice of an unnamed struct from another package's function, asserted in main. Silent. | The same entry, and "The same anonymous struct written in two packages is two types to `reflect`, and behind a pointer, slice, map, channel or func" |
| P3TL, P3TM | `[]interface{ mover }` and `[]interface{ M(any) }` are two types. Silent. | "An unnamed interface that embeds another, and one that writes its methods out, are two types" |
| P3SC, P3SE | One generated statement of 100 each: a variable read beside calls in a `range` expression, and in a `case` of a `switch`. Silent. | "In a few statement forms, a variable read beside a call can see its value from before the call" |
| P3GC | `%T` prints `[?]int` for an array under a type parameter inside an unnamed struct. Silent. | "Reflection refuses the length of an unnamed array type built without a value" |
| P3GC, P60A | `%T` of an unnamed struct that embeds a generic type prints the field's name: `struct { box main.box[int] }`. Silent. | **None**: "Two unnamed structs that embed local aliases of one name are one type" says it for an alias only. P60A is not one of the 19: it was written afterwards for this shape and for P3OD's. |
| P46J | `%T` names the interface where a type argument is a type defined over one: `table[interface {},interface {}]`. Silent. | "Reflection names the interface, not a defined type over it" |
| P50H | An assertion to another package's interface over a third package's interface with an unexported method reads false, for a wrapper that embeds the interface beside a method of main's with that name. Silent. | "Another package's unexported interface method, met through an embedded struct, is refused" lists such an assertion; its shape is an embedded struct, not an embedded interface. |
| P38B | `string(s)` under a type parameter whose union holds a slice of a defined rune type stops: `ConvertToRunes: ... is neither a string nor a slice of runes`. Loud. | **None.** |
| P3ZC, P3ZE | `fmt` of a struct whose address the program casts through `unsafe.Pointer` stops: `reflect: field offs.C is a Go array held inline`. Loud. | **None** for the general shape; the panic text is in "On Linux, reading a socket address through golang.org/x/sys panics". |

The two silent shapes with no entry went to COORD on 25 December 00:29Z with a clause for each. The earlier sets
were not run at the sealed commit. Each was read at the commit of the seat it was written for, and what differed
there is in that read's verdict.
