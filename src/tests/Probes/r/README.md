# Lane R: generator and case programs

Everything here is compared with Go: a program runs with Go, is converted, built and run, and the two outputs are compared.
No expected output is stored. Not merged as it stands; the January runner (J250) is to take it in.

## How to run

`run.sh` takes program folders and prints one line for each: SAME, DIFFERS, CRASH, NOBUILD, REFUSED or GO FAILS. Its head
names the variables: a work folder, the converter, and the version of the `go.*` packages, which must be of the converter's
own commit (a converter with an older generator beside it fails where neither has a fault).

- the cases: `bash run.sh cases/*/*`
- the public modules: `bash run.sh programs/*` (each downloads its modules; apiserver takes 10 to 20 minutes)
- the random programs: `bash random/seeds.sh $PROBE_WORK/random`, then `bash run.sh $PROBE_WORK/random/p*`

## What is here

| Folder | Shapes | Size |
|--|--|--|
| `random/main.go` | embedding: three packages of 27 structs that embed each other by value, by pointer, through interfaces, aliases, defined and generic types, and a main that reaches the promoted method in every way go/types allows: call, method value, method expression, assertion, conversion, a nil embed | seeds 101 to 160, 401 to 460, 501 to 560 and 601 to 660; `random/seeds.sh` gives each seed the arguments it was run with, and writes the 240 programs of that time byte for byte |
| `cases/promotion` | the hand-written embeddings: which of two methods Go promotes by depth, ties, an unexported method of another package, a pointer embed that is nil, two packages of the same name, generic aggregates (OpenTelemetry's), grpc's connection | 28 programs |
| `cases/hunt` | one small program for each fault met on the way to a whole hugo, antlr, cel-go, atlas, ent and apiserver | 64 programs |
| `cases/stdlib` | `c1`: what the library itself keeps in fields and interfaces; `m1`, `m4`: recvmsg and recvfrom with the address in the connection's first field (Linux only: Go does not build them elsewhere); `m3`: the two socket options golang.org/x/net pulls by linkname (Unix); `RD*`: `unsafe` views of a pointer's own storage | 9 programs |
| `programs` | real modules, each a few calls whose output is fixed: urfave/cli v3 (`ucli`), the MCP Go SDK (`mcp`), k8s.io/apiserver's admission and CEL environment (`api`), ent (`ent2`, and `entgen`, a schema for ent's generator), atlas, cel-go, antlr4-go | 8 programs |
| `conformance` | `prep.py` lists `$GOROOT/test/fixedbugs/issue*.go` that a plain `go run` runs, `conf.py` takes them through Go, converter, build and run | 458 programs of Go 1.26.12, none of them stored here |

`programs/entgen` needs its generated code first: `go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema` in the folder.

In `cases/hunt` the letters are families:

| Cases | Subject |
|--|--|
| `a1`-`a7` | a defined array of pointers to a generic struct: `clear`, an element set and tested through a pointer (wazero) |
| `b1`-`b7`, `k1`-`k4` | a package that shares its name with one of the library and defines `FuncMap` over a map (hugo's templates) |
| `c1` | a func type and an alias that name each other |
| `d1`, `d2` | a constraint that holds `any` in a union |
| `e1`-`e5`, `h1`-`h3` | variadic `Println(v ...any)` through an interface of another package, held in fields, embeds and generic structs |
| `f1`, `f2`, `ls`, `lse`, `lh`, `fp` | a value of an unnamed struct type as an interface, its variable in a later file or another package |
| `al`, `p1`-`p5` | an alias of another package's interface, and a type that is its own or another's type argument (cel-go, antlr) |
| `g1` | what `runtime.Version` and `debug.ReadBuildInfo` say of the Go release |
| `m1`, `m2`, `p6`, `p7` | an interface that embeds two, given and asserted; a store type in a package of that name |
| `w1`-`w8`, `x1`-`x7` | a type argument whose constraint has methods, over types of another package; `x7`: a named struct for a field of an unnamed one |
| `par`-`par3`, `prow` | a pointer variable in parentheses: `x := (p)` copied what p points at |

## Hugo, whole

Not stored here; it needs about 40 GB of disk and an hour.

1. Take gohugoio/hugo's source at the version to test and build it with Go: `go build -o hugo-go .` with `CGO_ENABLED=0`.
2. Convert the module folder as `run.sh` does, then build `src/github.com/gohugoio/hugo/github.com.gohugoio.hugo.slnx` with
   the two `CreateHardLinks...` properties that docs/Tuning.md names.
3. Run both over two copies of one small site and compare the two `public` folders with `diff -r`.
4. Its own unit tests: `go2cs -tests -recurse -test-action all -go2cspath <src of a tree> <module folder> <output>`. It
   takes the whole module only; to run a part, delete the other packages' `_test.go` files in a copy.

## What is known to differ, and why

- Random programs, last run on 23 December at 35cdde844d with a library built from the tree: of 240, 192 the same, 48 not
  converted or not built, none with a wrong answer. Refused by name: a method value through an unexported pointer embed of
  another package (GO2CS2026), an unexported method reached only through another package's embed (GO2CS2016). Not built:
  mostly CS1929, a promoted method of a generic struct over one of another package.
- `cases/promotion/g4`: a defined type over a struct with two embeds, one of them empty, does not build (CS8160; in
  1.26.11.1 CS1061).
- `cases/hunt/fp`: the address of another package's variable of an unnamed struct type as an interface does not build
  (CS0029), as in 1.26.11.1.
- `cases/promotion/p901` prints an address.
- `programs/mcp`: refused at four places (GO2CS2013): a type parameter whose constraint is generic over another one.

The run of all of them at the release commit follows here.
