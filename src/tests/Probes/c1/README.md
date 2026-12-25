# Lane C1: generators and case programs

Everything here is compared with Go: the module runs with `go run`, is converted with `-recurse=nuget`, built and run, and
the two outputs are compared line by line, beside the same with an older release. No expected output is stored. Not merged as
it stands; the January runner (J250) is to take it in.

## How to run

Set the variables that `env.sh` names (a work directory, two converters and the versions of their packages), then:

- a case program: `bash run.sh "new old" programs/arrays/st1`
- one seed: `python3 random/drv.py gen.py 501 14`; many: `bash random/loop.sh 1 10`
- a matrix: `bash matrix/run.sh t3 "gen3.py mp,ch" "new old"`

`REGRESSED` in the output of `drv.py`, and the lines `matrix/reg.py NAME` prints, are what the older release has right and the
newer one has wrong. Pointers and paths are masked before a comparison.

## What is here

| Folder | Shapes | Size |
|--|--|--|
| `random/gen.py` | values and conversions: arrays, slices, maps, pointers, structs, funcs, channels, generics, two packages; printed by fmt and by `reflect` | seeds 1 to 600 were used, 12 to 16 units each, about 15 lines a unit |
| `random/ms.py` | method sets, embedding, interfaces, func types and what `reflect` says of them | seeds 1 to 108, 8 to 10 units, about 55 lines a unit |
| `random/nn.py` | defined types over defined types, one to three deep, as elements, keys and fields; fmt, `reflect`, JSON, conversions, assertions | seeds 1 to 208, 10 to 12 units, about 50 lines a unit |
| `random/fs.py` | func types with arrays and one-way channels, and containers of them, in every place `reflect` meets one | written on 24 December, only its Go side has been run |
| `matrix/gen1.py` | one method name on two receivers x what it declares x how it is used | `m1` = `gg,gn,func`, `m2` = `nn,arity,embg`, `m3` = `embn,embp,emb2,defd` |
| `matrix/gen2.py` | what shares a name (types, parameters, fields, packages, letter case) x what it declares x its use | `n1` = `loc2,locpkg,loc3,locrec,tptype,tpfield,tpmeth,tppkg,fldtype,fldpkg,fldmeth,case,casefld,casem,case2,pkg3,pkgty,gentwo,locgen,shadow,closure,ifacem` |
| `matrix/gen3.py` | container x element x how the type is declared x how the value is reached x every built-in form | `t1` = `sl`, `t2` = `ar`, `t3` = `mp,ch`, `t4` = `st,nm,pt,pa,ps` |
| `calls/` | `defer` and `go` with 15 to 20 arguments for every kind of callee; a func type in every place of a method set | print or write one program |
| `programs/` | the hand-written cases, below | 143 programs |

The first seeds of a generator were run on earlier texts of it, so a seed names the same program only with the text here.

| `programs/` | Subject |
|--|--|
| `arrays` | array lengths in types: named over named, zero length, containers, conversions between them |
| `channels` | one-way channels in `reflect` (`cdr`, `cf`: the matrices), and in generic code |
| `functypes` | func types with arrays and channels in `reflect`: identity, StructOf, FuncOf, MakeFunc, containers keyed by type |
| `methods` | methods found and called through `reflect`, net/rpc's among them; generic receivers |
| `generics` | generic methods, embedding, type parameters over slices, pinned receivers, nil |
| `conversions` | conversions between defined types across packages, unnamed structs, grouping, order of initialisation |
| `modules` | programs over a public module: go.uber.org/dig and fx, OpenTelemetry, bubbletea, mvdan.cc/sh, AWS IMDS |

## What is known to differ, and why

All 143 programs at the release commit 1e78772c53, linux x64, 25 December: 87 print what Go prints (`functypes/mfn` has one line whose place is free). The others:

| Why | Programs |
|--|--|
| A func type loses lengths and directions (J176, J154, J207) | `dcl fch ft functypes functypes2 hashfn2 jg1 ki reg rfi rfi2 rg2 rg3 rg4 rg5 rg6 rg7 sof vm`, `cht jl mvchan`, `gp4 grk grp`, `jk jv jw jx jy jz`, `dg dg3` |
| `reflect` accepts a one-way channel where Go stops, or a channel's direction is not carried | `cdr cf mfr jr1 nz` |
| An array length is not carried through a type parameter | `h0 jj ju st3` |
| An empty array of arrays has no length (J252; the cure on `claude/c1-jan-empty-array-length` needs `claude/p5-empty-level-stamp` with it: alone it stops every VALUE of `type D [0][2]int`, which `zd` shows) | `zl zlen z2` |
| A nil value of a defined variadic func type cannot be taken out of an interface: `any(m).(M)` stops with an InvalidCastException | `jb variadicnil` |
| `reflect` cannot slice an array of a type over a named array | `ji` |
| Bytes seen through `*(*[]byte)(unsafe.Pointer(&runes))` | `runes` |
| Does not build: type arguments that C# cannot infer from a defined channel or slice | `jf jd` |
| Does not build: conversions of type parameters and of unnamed structs between packages | `fa8 anonpk nl3 pm` |
| Assembly without Go text in a module (`cpuid`) | `okm` |

Every program that 1.26.11.1 has more lines right in is in the first two rows or `zlen`; COORD ruled on them on 24 and 25 December.

Open cases for January, old in 1.26.11.1 too unless said otherwise:

- A func type loses the array lengths and the channel directions of its signature in `reflect` (`functypes`; J176, J154,
  J207). The signature must belong to the interface value, the slot or the type, not to the delegate: a literal that
  captures nothing is one object for `mk[[2]int]()` and `mk[[3]int]()`. A value made from such a parameter stops with "the
  length of [?]int is not known"; 1.26.11.1 answered some of these.
- `reflect.TypeFor[[][2]E]()` with a named array `E` prints `[][?]main.E` (`arrays/st3`).
- `reflect` accepts a one-way channel where Go stops (`channels/cdr`, `channels/cf`); Known issues names it.
- A variadic method of a value type as a func variable, `var f func(byte, ...any) int = v.M`, does not build (CS1113).
- Random units that build in neither state are listed by `drv.py` with their first error.

Not here because the repository has them as tests: `ReflectNamedArrayIdentity`, `ReflectDefinedContainerDims`,
`GenericReceiversSameMethod`, `ReflectStructOf`, `TypeParamSliceElementAddress`.
