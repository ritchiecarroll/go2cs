# P2's probe programs

Small Go programs that each hold one or more shapes a converted program got wrong once, or that were written while such a
fault was being looked for. Every program prints what it sees. A run converts it, builds it against published packages and
compares its output and exit code with Go's.

They are not registered in the solution and no suite runs them yet. A shape whose cure is in the tree has a behavioral row as
well; these programs are wider, since they were written to look for the next fault beside it.

## Running

    GO2CS=<the converter> VERSION=1.26.12.1 ./run.sh                 # everything below cases/
    GO2CS=<the converter> VERSION=1.26.12.1 ./run.sh embeds/d1       # one module
    ./gen.sh                                                         # write the generated programs to cases/generated/

`run.sh` prints one line for each program: `EQUAL`, `DIFF`, `NOBUILD` or `REFUSED`, or `KNOWN` before one of the last three where
[known.tsv](known.tsv) says why, or `FIXED` where that list is out of date. Its exit code counts what the list does not
explain. `FEED` names a folder of packages that are not on nuget.org yet, and `OUT` a folder to keep: a second run over the
same `OUT` does not convert again. The head of the script has the rest.

To ask whether something is a regression, run the same modules with the converter and the version of the last release.
Needed: Go of the release go2cs is on (1.26 now), first on PATH and with `GOTOOLCHAIN=local`, the .NET 10 SDK, Python 3,
and the network for `libraries`. With a newer Go on PATH and `GOTOOLCHAIN=go1.26.12`, the converter chooses files by the newer
Go's build tags, and `earlier/f45` does not build. On four cores everything takes about 45 minutes and
8 GB of disk, 5 GB of them for `libraries`, whose `mvall` and `mvmod` import much of Kubernetes. On 2026-12-25 it printed
346 lines of `EQUAL` and 87 of `KNOWN`, of 433 programs (379 kept here, 54 generated).

## What is here

| Folder | Modules | Programs | Shapes |
|--|--|--|--|
| `cases/embeds` | 43 | 45 | Members promoted through embeds, by value and by pointer, over one to three packages: a field and a method of one name at different depths, types defined over structs that embed, embedded aliases, generic structs, and interfaces with unexported methods that another package embeds, hides or widens |
| `cases/pointer-through-value` | 17 | 82 | A pointer given to a type parameter whose constraint is an interface, handed on to a second generic function, asserted, compared, put in a slice, a map or a func; `errors.As`; the method set of a pointer where only the value was converted |
| `cases/keyword-names` | 15 | 111 | Unexported and exported methods with a C# keyword as their name (`lock`, `event`, `is`, `params`), promoted, generic, in an interface of another package, through two pointers |
| `cases/testing-tb` | 5 | 11 | Structs that embed `testing.TB`, `*testing.T` or `*testing.B`, and assertions to `testing.TB` |
| `cases/generic-slices` | 3 | 7 | Indexes of every integer type, slicing and literals over `S ~[]E` |
| `cases/library-shapes` | 22 | 23 | The smallest form of what helm, sqlc, flock, squirrel, cel-go, traefik and others did not build with |
| `cases/libraries` | 10 | 15 | A few calls into real modules: miekg/dns, protobuf, client-go, the AWS endpoints, antlr4, and the test libraries testify, quicktest, gotest.tools, ginkgo and rapid. |
| `cases/earlier` | 85 | 85 | October to December 17: array lengths in reflect, copies of arrays, deferred and spawned method values, select with converted targets, type parameters in tuples, generic interfaces, method sets across packages |
| `cases/new` | 2 | 2 | After December 25: deferred promoted methods and what each saves at the statement, aliases, and the direction of a channel inside other types |

`gen/` has the generators. Each program they write is a function of its seed, so none of them is kept here.

| Generator | Seeds | Size | Shapes |
|--|--|--|--|
| `field-names.py` | 101 to 107, 201 to 207 | 30 types in each of three packages, 330 to 510 lines of output | Structs that embed one another and types defined over them, with five names for all fields and methods |
| `sealed-names.py` | 101 to 125, 131 to 134 | 14 structs | Structs over another package's interfaces with unexported methods, where struct, embed and interface share names |
| `closure-grid` | none: it is complete | 17,519 cells in 11 programs | A variable of each kind and type, captured by each kind of closure, changed by each operation before or after |

`commands/` compares two whole programs, helm v3 and kubectl, without a cluster. Build `helm.sh/helm/v3/cmd/helm` with Go and
with go2cs, and the same for a `main` that runs `k8s.io/kubectl/pkg/cmd`'s default command. Then, for each:

    python3 commands/compare.py helm.txt <Go's helm> <the C# helm.dll>

helm and kubectl are 1,170 packages (`go2cs -recurse=nuget`, about an hour and 9 GB of memory, then a build of 20 minutes). The
modules want github.com/google/uuid v1.6.0; convert it with `-nuget-map off` when no published package of it fits the version
of go2cs. On 2026-12-25 27 of 30 and 40 of 45 commands were equal, and the rest differed in these ways, none of them a
fault: a time or a process number in a log line, and the program's own name or path in `env` and `completion`.

miekg/dns is read with its own tests: `go2cs -tests -test-action all -recurse -go2cspath <src> <miekg/dns> <out>`. 413 pass and
one, TestParseBadNAPTR, does not: it reads the text of a goroutine's stack.

## What is known to differ

[known.tsv](known.tsv) has a line for each program that is not equal, measured with the packages of commit 1e78772c53. Each
of them differs from Go in 1.26.11.1 too, or does not build there. In short:

- A pointer as a type argument: go2cs gives the C# generic a wrapper, which is a different type to an assertion and does not
  carry every method set (CS0311, CS1929, or an assertion that reads false).
- A type assertion on `&v` for an interface that only the pointer has is false where the program converts only `v`.
- reflect answers `?` for the length of an array type that no value has shown it.
- A promoted method that Go reaches through what another package keeps unexported is refused by name (GO2CS2016, GO2CS2026,
  GO2CS0003), and in a few forms still ends as a C# compiler error.
