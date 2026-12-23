# Every program of Go's `test` folder that Go runs, converted by go2cs

Read at commit `35cdde844dee03b190b8c9b451d9f56f24a76d23` with go1.26.12, its own test sources, on linux/amd64: 1,168 programs.

These are the programs that start with `// run` or `// rundir`, in every folder of `test`, `fixedbugs` among them. The
[record one folder up](../README.md) holds 408 of them, read with another script at its own commit. Here standard output, the
exit status and standard error up to the first goroutine are compared. Go's sources are not kept here.

[reading.txt](reading.txt) has one line per program. A program that matches is only there. To read again:

```bash
python3 src/tests/GoTestPrograms/every-program/run.py -tests <go sources>/test -converter <go2cs> -repo . -work <scratch folder> -results <results file>
```

A second start carries on where the first one stopped; the whole set takes about five hours on 4 cores. Then:

```bash
python3 src/tests/GoTestPrograms/every-program/run.py -reading <results file> > src/tests/GoTestPrograms/every-program/reading.txt
```

```bash
python3 src/tests/GoTestPrograms/every-program/record.py src/tests/GoTestPrograms/every-program/reading.txt <commit> > src/tests/GoTestPrograms/every-program/README.md
```

| State | Programs |
|---|---|
| matches | 1,049 |
| known: a difference in go2cs | 32 |
| only the text of a message differs | 2 |
| out of scope: tests Go's own compiler, linker or runtime | 34 |
| not run | 51 |

## Known: a difference in go2cs

| Program | How | Why |
|---|---|---|
| `convert5` | **silent** | [Known issues](../../../../docs/KnownIssues.md#a-float-that-does-not-fit-the-integer-type-converts-to-another-value-than-in-go) |
| `fixedbugs/issue22881` | **silent** | [Known issues](../../../../docs/KnownIssues.md#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go) |
| `typeparam/nested` | **silent** | [Known issues](../../../../docs/KnownIssues.md#a-local-pointer-or-generic-type-in-a-generic-function-is-one-type) |
| `convert4` | does not build | A defined slice type converted to a defined pointer to an array, `PInt4(s)` (CS0030, CS1061). |
| `fixedbugs/issue11326b` | ends with another status | A constant with an exponent of millions, `1e6464569`, stops the program when it starts (`FormatException`). |
| `fixedbugs/issue23017` | ends with another status | [Known issues](../../../../docs/KnownIssues.md#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go) |
| `fixedbugs/issue29264` | does not build | A slice type nested 100 levels deep: the build does not end in 20 minutes. |
| `fixedbugs/issue29312` | does not build | Slice types nested up to 253 levels deep: the build does not end in 20 minutes. |
| `fixedbugs/issue43835` | ends with another status | [Known issues](../../../../docs/KnownIssues.md#a-multiple-assignment-that-panics-can-leave-other-values-than-in-go) |
| `fixedbugs/issue50190` | ends with another status | [Known issues](../../../../docs/KnownIssues.md#two-unnamed-structs-that-embed-local-aliases-of-one-name-are-one-type) |
| `fixedbugs/issue56990` | does not build | Calls `testing.Main`, which our `testing` does not have (CS0117). |
| `fixedbugs/issue72063` | refused by the converter | GO2CS2025: a recursive generic func type. |
| `fixedbugs/issue79874` | ends with another status | [Known issues](../../../../docs/KnownIssues.md#slice-element-ceiling) |
| `typeparam/absdiff2` | does not build | [Known issues](../../../../docs/KnownIssues.md#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build) |
| `typeparam/absdiffimp2` | does not build | [Known issues](../../../../docs/KnownIssues.md#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build) |
| `typeparam/cons` | does not build | A generic struct converted to a generic interface at arguments built from its own, `mapNil[a, b]` as `Function[Nil[a], any]` (CS1503). |
| `typeparam/eface` | does not build | A generic interface returned as an interface written in place with the same methods, and back: two C# types (CS0266). |
| `typeparam/index2` | does not build | Indexing a type parameter whose type set mixes a slice and an array (CS0021). |
| `typeparam/issue47925b` | refused by the converter | GO2CS2013: a pointer as the type argument of a constraint generic in it, `f[T I[T]]`, where no method names the parameter, is refused. |
| `typeparam/issue47925c` | refused by the converter | As typeparam/issue47925b. |
| `typeparam/issue47925d` | refused by the converter | As typeparam/issue47925b. |
| `typeparam/issue48137` | refused by the converter | [Known issues](../../../../docs/KnownIssues.md#func-type-parameter-refused) |
| `typeparam/issue48306` | does not build | [Known issues](../../../../docs/KnownIssues.md#a-few-values-returned-as-a-generic-interface-in-a-generic-function-do-not-build) |
| `typeparam/issue49295` | does not build | A slice converted to a type parameter that is a pointer to an array (CS0030). |
| `typeparam/issue49659b` | does not build | As typeparam/index2 (CS0021). |
| `typeparam/issue50833` | does not build | `{f: 1}` as an element of a slice of a defined pointer type, or of a type parameter over a pointer (CS0144, CS0304). |
| `typeparam/issue51236` | does not build | A constraint that lists one unnamed slice type without `~`, `interface{ []byte }` (CS0527). |
| `typeparam/issue51303` | does not build | A generic slice type met with a constraint that has both `~[]E` and a method naming `E` (CS0315). |
| `typeparam/issue54225` | does not build | A generic struct as the type argument of an anonymous constraint with an unexported method (CS0315). |
| `typeparam/mdempsky/13` | does not build | An interface with more methods, or a pointer to a struct that embeds the interface, as the type argument of `F[T Mer]` (CS0311). |
| `typeparam/mdempsky/16` | refused by the converter | A type assertion on nil as an interface written in place that names a local type, in a generic function. The converter stops and names it. |
| `typeparam/mdempsky/17` | does not build | `for _, v = range s` that stores an element of a type parameter in an interface variable (CS0266). |

## Only the text of a message differs

| Program | How | Why |
|---|---|---|
| `fixedbugs/issue29190` | ends with another status | The text of the panic when `append` grows a slice of an empty struct past MaxInt. |
| `fixedbugs/issue30116u` | prints other text | The text of a slice panic for an unsigned index above MaxInt64: `[:-1]` for `[:18446744073709551615]`. |

## Out of scope: tests Go's own compiler, linker or runtime

| Program | How | Why |
|---|---|---|
| `devirtualization_nil_panics` | ends with another status | Checks the line of a nil dereference. Optimized code gives the line of the function's first statement. |
| `finprofiled` | ends with another status | Reads Go's heap profile of tiny objects. |
| `fixedbugs/issue15277` | prints other text on standard error | Measures the heap after each allocation. |
| `fixedbugs/issue15281` | prints other text on standard error | As fixedbugs/issue15277. |
| `fixedbugs/issue17381` | ends with another status | Reads a function's address out of an interface by pointer arithmetic, which is refused by name. |
| `fixedbugs/issue18149` | ends with another status | A `//line` directive that names another file. |
| `fixedbugs/issue22662` | ends with another status | As fixedbugs/issue18149. |
| `fixedbugs/issue24491a` | ends with another status | A pointer kept as a `uintptr` through `//go:uintptrescapes`. |
| `fixedbugs/issue24491b` | ends with another status | Waits for a finalizer to run at a chosen moment. |
| `fixedbugs/issue27518b` | ends with another status | As fixedbugs/issue24491b. |
| `fixedbugs/issue29504` | ends with another status | `//line` directives inside one expression. |
| `fixedbugs/issue29919` | ends with another status | Asks for the runtime's own frames in the stack of a package variable's initializer. |
| `fixedbugs/issue32477` | ends with another status | As fixedbugs/issue24491b. |
| `fixedbugs/issue34123` | ends with another status | The line of a panic in optimized code. |
| `fixedbugs/issue42401` | does not build | `//go:linkname` to a variable, by the module name `test` (CS0234). |
| `fixedbugs/issue45045` | ends with another status | Waits for a finalizer; here every goroutine then sleeps, and the program ends with Go's deadlock message. |
| `fixedbugs/issue4618` | ends with another status | Counts the allocations of Go's compiler. |
| `fixedbugs/issue4667` | ends with another status | As fixedbugs/issue4618. |
| `fixedbugs/issue46725` | ends with another status | As fixedbugs/issue24491b. |
| `fixedbugs/issue5493` | ends with another status | As fixedbugs/issue24491b. |
| `fixedbugs/issue57823` | ends with another status | As fixedbugs/issue24491b. |
| `fixedbugs/issue8606b` | ends with another status | Compares strings that point at unmapped memory, to check that Go's compiler compares lengths first. |
| `heapsampling` | ends with another status | Reads Go's heap profile sampling. |
| `inline_caller` | ends with another status | Counts the frames of functions Go's compiler inlines. |
| `mallocfin` | prints other text on standard error | Prints the order in which Go's collector runs finalizers. |
| `nilptr` | ends with another status | Asks that a 256 MB variable sit in the first 256 MB of memory. |
| `noinit` | ends with another status | Reads the init tasks Go's linker writes, through `//go:linkname`. |
| `recover4` | ends with another status | Unmaps a page and turns the memory fault into a panic (`debug.SetPanicOnFault`); .NET ends the process. |
| `slicecap` | ends with another status | Compares the words of string headers after slicing, read through `unsafe`. |
| `stackobj` | ends with another status | Asks at which collection Go's collector frees an object on the stack. |
| `stackobj3` | ends with another status | As stackobj. |
| `typeparam/chans` | ends with another status | Waits for a finalizer to run at a chosen moment; Go's own collector decides that. |
| `typeparam/chansimp` | ends with another status | As typeparam/chans. |
| `unsafebuiltins` | ends with another status | Asks `unsafe.Slice` and `unsafe.String` to panic at a made-up address, the last byte of memory. |

## Not run

| Program | Why |
|---|---|
| `cmp` | Its module name meets the standard package `cmp` here. |
| `cmplxdivide` | Go's test runner builds it with a second file, `cmplxdivide1.go`. |
| `const7` | Starts the go command. |
| `fixedbugs/bug369` | Starts the go command. |
| `fixedbugs/bug513` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/bug514` | Needs cgo (`runtime/cgo` or `import "C"`), which the reading leaves out. |
| `fixedbugs/issue10607` | Starts the go command. |
| `fixedbugs/issue11053` | Go does not build it as one program. |
| `fixedbugs/issue11771` | Starts the go command. |
| `fixedbugs/issue13268` | Starts the go command. |
| `fixedbugs/issue14636` | Starts the go command. |
| `fixedbugs/issue16037_run` | Starts the go command. |
| `fixedbugs/issue19467` | Asks for its module to be named `test`; Go's own run fails here in the same way. |
| `fixedbugs/issue19658` | Starts the go command. |
| `fixedbugs/issue20780b` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue21317` | Starts the go command. |
| `fixedbugs/issue21576` | Starts the go command. |
| `fixedbugs/issue22083` | Asks for Go's text of a stack; Go's own run fails here in the same way, with another trace. |
| `fixedbugs/issue22660` | Starts the go command. |
| `fixedbugs/issue22662b` | Starts the go command. |
| `fixedbugs/issue24187` | Go does not build it as one program. |
| `fixedbugs/issue26411` | Starts the go command. |
| `fixedbugs/issue29329` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue33275_run` | Starts the go command. |
| `fixedbugs/issue33555` | Starts the go command. |
| `fixedbugs/issue34968` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue36437` | Starts the go command. |
| `fixedbugs/issue36516` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue36705` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue38093` | Go does not build it as one program. |
| `fixedbugs/issue40954` | As fixedbugs/bug514. |
| `fixedbugs/issue42032` | As fixedbugs/bug514. |
| `fixedbugs/issue42076` | As fixedbugs/bug514. |
| `fixedbugs/issue46903` | As fixedbugs/bug514. |
| `fixedbugs/issue47227` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue47928` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue51733` | As fixedbugs/bug514. |
| `fixedbugs/issue52127` | Starts the go command. |
| `fixedbugs/issue54542` | Starts the go command. |
| `fixedbugs/issue5856` | Prints its own file name, which differs here. |
| `fixedbugs/issue73483` | Needs cgo, the race detector or an experiment. |
| `fixedbugs/issue9355` | Starts the go command. |
| `fixedbugs/issue9608` | Go does not build it as one program. |
| `fixedbugs/issue9862_run` | Starts the go command. |
| `linkmain_run` | Runs Go's linker. |
| `linkobj` | Runs Go's linker. |
| `linkx_run` | Runs Go's linker. |
| `nilptr_aix` | AIX only. |
| `nosplit` | Starts the go command. |
| `typeparam/issue48185a` | A build test of two packages with no program file. |
| `typeparam/mdempsky/15` | Needs cgo, the race detector or an experiment. |
