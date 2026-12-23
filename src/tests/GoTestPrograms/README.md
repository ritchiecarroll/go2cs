# Go's own test programs, converted by go2cs

Read at commit `65e2f23e4c74f8222f998f86a29b64c3e6c97a4c` with go1.26.12 on linux/amd64.

Go's repository has a folder of test programs, `test`. These are the ones that Go's own test runner builds and runs as
plain programs. Each one is run with `go run`, converted, built, run again as .NET, and compared: what it prints on both
outputs and its exit status. Go's sources are not kept here. `run.sh` fetches them from Go's release.

- **matches**: the same output and the same status.
- **known**: a difference in go2cs, with its cause or its entry in Known issues. [roots.md](roots.md) groups these.
- **out of scope**: the program tests Go's own compiler, linker or runtime, not what the language promises.
- **not run**: `go run` alone does not run it, or needs more than its source.

To read again at another commit, in a clean checkout:

```bash
bash src/tests/GoTestPrograms/run.sh . /path/to/a/scratch/folder
```

The reading is `reading.txt` in the scratch folder, and the script names every program that reads worse than in `last-reading.txt`. Then update `causes.txt`, copy the reading over
`last-reading.txt`, and write this page again:

```bash
python3 src/tests/GoTestPrograms/record.py src/tests/GoTestPrograms/last-reading.txt <commit> > src/tests/GoTestPrograms/README.md
```

| State | Programs |
|---|---|
| matches | 365 |
| known | 19 |
| out of scope | 14 |
| not run | 10 |

| Program | State | Why |
|---|---|---|
| `235` | matches |  |
| `alias1` | matches |  |
| `align` | matches |  |
| `append` | matches |  |
| `args` | not run | Go's own run needs command-line arguments. |
| `armimm` | matches |  |
| `atomicload` | matches |  |
| `bigalg` | matches |  |
| `bigmap` | matches |  |
| `blank` | matches |  |
| `chan/doubleselect` | matches |  |
| `chan/fifo` | matches |  |
| `chan/goroutines` | matches |  |
| `chan/nonblock` | matches |  |
| `chan/powser1` | matches |  |
| `chan/powser2` | matches |  |
| `chan/select` | matches |  |
| `chan/select2` | matches |  |
| `chan/select3` | matches |  |
| `chan/select4` | matches |  |
| `chan/select6` | matches |  |
| `chan/select7` | matches |  |
| `chan/select8` | matches |  |
| `chan/sendstmt` | matches |  |
| `chan/sieve1` | matches |  |
| `chan/sieve2` | matches |  |
| `chan/zerosize` | matches |  |
| `chancap` | matches |  |
| `chanlinear` | matches |  |
| `char_lit` | matches |  |
| `clear` | matches |  |
| `closedchan` | matches |  |
| `closure` | matches |  |
| `closure1` | matches |  |
| `closure2` | matches |  |
| `closure4` | matches |  |
| `closure7` | matches |  |
| `cmp` | not run | Its module name meets the standard package `cmp` here. |
| `cmplxdivide` | not run | Go's test runner builds it with a second file, `cmplxdivide1.go`. |
| `complit` | matches |  |
| `compos` | matches |  |
| `const` | matches |  |
| `const3` | matches |  |
| `const4` | matches |  |
| `const7` | matches |  |
| `const8` | matches |  |
| `convT2X` | matches |  |
| `convert` | matches |  |
| `convert4` | known | does not build: A defined slice type converted to a defined pointer to an array, `PInt4(s)` (CS0030, CS1061). |
| `convert5` | not run | Needs a flag of Go's compiler. |
| `copy` | matches |  |
| `ddd` | matches |  |
| `decl` | matches |  |
| `defer` | matches |  |
| `deferfin` | matches |  |
| `defernil` | matches |  |
| `deferprint` | matches |  |
| `devirtualization_nil_panics` | out of scope | ends with status 2: Checks the line number in the panic text of Go's compiler when it devirtualizes a call. |
| `divide` | matches |  |
| `divmod` | matches |  |
| `env` | matches |  |
| `escape` | matches |  |
| `escape3` | matches |  |
| `finprofiled` | out of scope | ends with status 2: Reads Go's heap profile of tiny objects. |
| `float_lit` | matches |  |
| `float_lit2` | matches |  |
| `floatcmp` | matches |  |
| `for` | matches |  |
| `func` | matches |  |
| `func5` | matches |  |
| `func6` | matches |  |
| `func7` | matches |  |
| `func8` | matches |  |
| `gc` | matches |  |
| `gc1` | matches |  |
| `gc2` | matches |  |
| `gcgort` | matches |  |
| `gcstring` | matches |  |
| `goprint` | matches |  |
| `heapsampling` | out of scope | ends with status 2: Reads Go's heap profile sampling. |
| `helloworld` | matches |  |
| `if` | matches |  |
| `indirect` | matches |  |
| `init1` | matches |  |
| `initcomma` | matches |  |
| `initialize` | matches |  |
| `inline_caller` | out of scope | ends with status 2: Counts the frames of functions Go's compiler inlines. |
| `inline_callers` | matches |  |
| `inline_literal` | matches |  |
| `int_lit` | matches |  |
| `intcvt` | matches |  |
| `interface/bigdata` | matches |  |
| `interface/convert` | matches |  |
| `interface/convert1` | matches |  |
| `interface/convert2` | matches |  |
| `interface/embed` | matches |  |
| `interface/embed1` | matches |  |
| `interface/embed3` | matches |  |
| `interface/fail` | matches |  |
| `interface/fake` | matches |  |
| `interface/noeq` | matches |  |
| `interface/receiver` | matches |  |
| `interface/returntype` | matches |  |
| `interface/struct` | matches |  |
| `iota` | matches |  |
| `ken/array` | matches |  |
| `ken/chan` | matches |  |
| `ken/chan1` | matches |  |
| `ken/complit` | matches |  |
| `ken/convert` | matches |  |
| `ken/cplx0` | matches |  |
| `ken/cplx1` | matches |  |
| `ken/cplx2` | matches |  |
| `ken/cplx3` | matches |  |
| `ken/cplx4` | matches |  |
| `ken/cplx5` | matches |  |
| `ken/divconst` | matches |  |
| `ken/divmod` | matches |  |
| `ken/embed` | matches |  |
| `ken/for` | matches |  |
| `ken/interbasic` | matches |  |
| `ken/interfun` | matches |  |
| `ken/intervar` | matches |  |
| `ken/label` | matches |  |
| `ken/litfun` | matches |  |
| `ken/mfunc` | matches |  |
| `ken/modconst` | matches |  |
| `ken/ptrfun` | matches |  |
| `ken/ptrvar` | matches |  |
| `ken/range` | matches |  |
| `ken/rob1` | matches |  |
| `ken/rob2` | matches |  |
| `ken/robfor` | matches |  |
| `ken/robfunc` | matches |  |
| `ken/shift` | matches |  |
| `ken/simparray` | matches |  |
| `ken/simpbool` | matches |  |
| `ken/simpconv` | matches |  |
| `ken/simpfun` | matches |  |
| `ken/simpswitch` | matches |  |
| `ken/simpvar` | matches |  |
| `ken/slicearray` | matches |  |
| `ken/sliceslice` | matches |  |
| `ken/string` | matches |  |
| `ken/strvar` | matches |  |
| `linkmain_run` | not run | Runs Go's linker. |
| `linkobj` | not run | Runs Go's linker. |
| `linkx_run` | not run | Runs Go's linker. |
| `literal` | matches |  |
| `literal2` | matches |  |
| `makeslice` | matches |  |
| `mallocfin` | out of scope | prints other text: Prints the order in which Go's collector runs finalizers. |
| `map` | matches |  |
| `mapclear` | matches |  |
| `maplinear` | matches | Can end otherwise on another run: Times map inserts of NaN keys and fails above a ratio, so it can pass on one run and fail on the next. |
| `maymorestack` | not run | Needs a flag of Go's compiler. |
| `method` | matches |  |
| `method3` | matches |  |
| `method4` | matches |  |
| `method5` | matches |  |
| `method7` | matches |  |
| `named` | matches |  |
| `newexpr` | matches |  |
| `nil` | matches |  |
| `nilptr` | out of scope | ends with status 2: Asks that a 256 MB variable sit in the first 256 MB of memory. |
| `nilptr2` | matches |  |
| `nilptr_aix` | not run | AIX only. |
| `noinit` | out of scope | ends with status 2: Reads the init tasks Go's linker writes, through `//go:linkname`. |
| `nosplit` | matches |  |
| `peano` | matches |  |
| `print` | matches |  |
| `printbig` | matches |  |
| `range` | matches |  |
| `range3` | matches |  |
| `range4` | matches |  |
| `recover` | known | ends with status 2: [Known issues](../../../docs/KnownIssues.md#recover-returns-nil-in-a-method-deferred-through-reflect-types-method) |
| `recover1` | matches |  |
| `recover2` | matches |  |
| `recover3` | matches |  |
| `recover4` | out of scope | ends with status 134: Unmaps a page and turns the memory fault into a panic (`debug.SetPanicOnFault`); .NET ends the process. |
| `reflectmethod1` | matches |  |
| `reflectmethod2` | matches |  |
| `reflectmethod3` | matches |  |
| `reflectmethod4` | matches |  |
| `reflectmethod5` | matches |  |
| `reflectmethod6` | matches |  |
| `reflectmethod7` | matches |  |
| `rename` | matches |  |
| `reorder` | matches |  |
| `reorder2` | matches |  |
| `shift3` | matches |  |
| `sigchld` | matches |  |
| `simassign` | matches |  |
| `sizeof` | matches |  |
| `slicecap` | out of scope | ends with status 2: Compares the words of string headers after slicing, read through `unsafe`. |
| `stack` | matches |  |
| `stackobj` | out of scope | ends with status 2: Asks at which collection Go's collector frees an object on the stack. |
| `stackobj2` | matches |  |
| `stackobj3` | out of scope | ends with status 2: As stackobj. |
| `strcopy` | matches |  |
| `string_lit` | matches |  |
| `stringrange` | matches |  |
| `struct0` | matches |  |
| `switch` | matches |  |
| `tinyfin` | matches |  |
| `turing` | matches |  |
| `typeparam/absdiff` | matches |  |
| `typeparam/absdiff2` | known | does not build: [Known issues](../../../docs/KnownIssues.md#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build) |
| `typeparam/absdiff3` | matches |  |
| `typeparam/absdiffimp` | matches |  |
| `typeparam/absdiffimp2` | known | does not build: [Known issues](../../../docs/KnownIssues.md#a-struct-literal-or-conversion-of-a-type-parameter-does-not-build) |
| `typeparam/adder` | matches |  |
| `typeparam/aliasimp` | matches |  |
| `typeparam/append` | matches |  |
| `typeparam/boundmethod` | matches |  |
| `typeparam/chans` | out of scope | does not end: Waits for a finalizer to run at a chosen moment; Go's own collector decides that. |
| `typeparam/chansimp` | out of scope | does not end: As typeparam/chans. |
| `typeparam/combine` | matches |  |
| `typeparam/cons` | known | does not build: A generic struct converted to a generic interface at arguments built from its own, `mapNil[a, b]` as `Function[Nil[a], any]` (CS1503). |
| `typeparam/dedup` | matches |  |
| `typeparam/devirtualize1` | matches |  |
| `typeparam/devirtualize2` | matches |  |
| `typeparam/dictionaryCapture` | matches |  |
| `typeparam/dictionaryCapture-noinline` | matches |  |
| `typeparam/dottype` | matches |  |
| `typeparam/double` | matches |  |
| `typeparam/eface` | known | does not build: A generic interface returned as an interface written in place with the same methods, and back: two C# types (CS0266). |
| `typeparam/equal` | matches |  |
| `typeparam/fact` | matches |  |
| `typeparam/factimp` | matches |  |
| `typeparam/gencrawler` | matches |  |
| `typeparam/genembed` | matches |  |
| `typeparam/genembed2` | matches |  |
| `typeparam/geninline` | matches |  |
| `typeparam/graph` | matches |  |
| `typeparam/ifaceconv` | matches |  |
| `typeparam/index` | matches |  |
| `typeparam/index2` | known | does not build: Indexing a type parameter whose type set mixes a slice and an array (CS0021). |
| `typeparam/interfacearg` | matches |  |
| `typeparam/issue23536` | matches |  |
| `typeparam/issue376214` | matches |  |
| `typeparam/issue42758` | matches |  |
| `typeparam/issue44688` | matches |  |
| `typeparam/issue45722` | matches |  |
| `typeparam/issue45817` | matches |  |
| `typeparam/issue46472` | matches |  |
| `typeparam/issue46591` | matches |  |
| `typeparam/issue47258` | matches |  |
| `typeparam/issue47272` | matches |  |
| `typeparam/issue47514` | matches |  |
| `typeparam/issue47514b` | matches |  |
| `typeparam/issue47514c` | matches |  |
| `typeparam/issue47676` | matches |  |
| `typeparam/issue47684` | matches |  |
| `typeparam/issue47684b` | matches |  |
| `typeparam/issue47684c` | matches |  |
| `typeparam/issue47708` | matches |  |
| `typeparam/issue47713` | matches |  |
| `typeparam/issue47716` | matches |  |
| `typeparam/issue47723` | matches |  |
| `typeparam/issue47740` | matches |  |
| `typeparam/issue47740b` | matches |  |
| `typeparam/issue47775` | matches |  |
| `typeparam/issue47775b` | matches |  |
| `typeparam/issue47877` | matches |  |
| `typeparam/issue47892` | matches |  |
| `typeparam/issue47901` | matches |  |
| `typeparam/issue47925` | matches |  |
| `typeparam/issue47925b` | known | refused by the converter: GO2CS2013: a pointer as the type argument of a constraint generic in it, `f[T I[T]]`, where no method names the parameter, is refused. |
| `typeparam/issue47925c` | known | refused by the converter: As typeparam/issue47925b. |
| `typeparam/issue47925d` | known | refused by the converter: As typeparam/issue47925b. |
| `typeparam/issue48013` | matches |  |
| `typeparam/issue48016` | matches |  |
| `typeparam/issue48030` | matches |  |
| `typeparam/issue48042` | matches |  |
| `typeparam/issue48047` | matches |  |
| `typeparam/issue48049` | matches |  |
| `typeparam/issue48094` | matches |  |
| `typeparam/issue48137` | known | refused by the converter: [Known issues](../../../docs/KnownIssues.md#func-type-parameter-refused) |
| `typeparam/issue48185a` | not run | A build test of two packages with no program file. |
| `typeparam/issue48185b` | matches |  |
| `typeparam/issue48225` | matches |  |
| `typeparam/issue48253` | matches |  |
| `typeparam/issue48276a` | matches |  |
| `typeparam/issue48276b` | matches |  |
| `typeparam/issue48280` | matches |  |
| `typeparam/issue48306` | known | does not build: [Known issues](../../../docs/KnownIssues.md#a-few-values-returned-as-a-generic-interface-in-a-generic-function-do-not-build) |
| `typeparam/issue48317` | matches |  |
| `typeparam/issue48318` | matches |  |
| `typeparam/issue48337a` | matches |  |
| `typeparam/issue48337b` | matches |  |
| `typeparam/issue48344` | matches |  |
| `typeparam/issue48424` | matches |  |
| `typeparam/issue48453` | matches |  |
| `typeparam/issue48454` | matches |  |
| `typeparam/issue48462` | matches |  |
| `typeparam/issue48598` | matches |  |
| `typeparam/issue48602` | matches |  |
| `typeparam/issue48617` | matches |  |
| `typeparam/issue48645a` | matches |  |
| `typeparam/issue48645b` | matches |  |
| `typeparam/issue48716` | matches |  |
| `typeparam/issue48838` | matches |  |
| `typeparam/issue49027` | matches |  |
| `typeparam/issue49049` | matches |  |
| `typeparam/issue49241` | matches |  |
| `typeparam/issue49295` | known | does not build: A slice converted to a type parameter that is a pointer to an array (CS0030). |
| `typeparam/issue49309` | matches |  |
| `typeparam/issue49421` | matches |  |
| `typeparam/issue49497` | matches |  |
| `typeparam/issue49524` | matches |  |
| `typeparam/issue49547` | matches |  |
| `typeparam/issue49659b` | known | does not build: As typeparam/index2 (CS0021). |
| `typeparam/issue49667` | matches |  |
| `typeparam/issue50002` | matches |  |
| `typeparam/issue50109` | matches |  |
| `typeparam/issue50109b` | matches |  |
| `typeparam/issue50121` | matches |  |
| `typeparam/issue50121b` | matches |  |
| `typeparam/issue50193` | matches |  |
| `typeparam/issue50264` | matches |  |
| `typeparam/issue50417` | matches |  |
| `typeparam/issue50417b` | matches |  |
| `typeparam/issue50419` | matches |  |
| `typeparam/issue50481b` | matches |  |
| `typeparam/issue50481c` | matches |  |
| `typeparam/issue50598` | matches |  |
| `typeparam/issue50642` | matches |  |
| `typeparam/issue50690a` | matches |  |
| `typeparam/issue50690b` | matches |  |
| `typeparam/issue50690c` | matches |  |
| `typeparam/issue50833` | known | does not build: `{f: 1}` as an element of a slice of a defined pointer type, or of a type parameter over a pointer (CS0144, CS0304). |
| `typeparam/issue51219` | matches |  |
| `typeparam/issue51236` | known | does not build: A constraint that lists one unnamed slice type without `~`, `interface{ []byte }` (CS0527). |
| `typeparam/issue51250a` | matches |  |
| `typeparam/issue51303` | known | does not build: A generic slice type met with a constraint that has both `~[]E` and a method naming `E` (CS0315). |
| `typeparam/issue51367` | matches |  |
| `typeparam/issue51521` | matches |  |
| `typeparam/issue51522a` | matches |  |
| `typeparam/issue51522b` | matches |  |
| `typeparam/issue51700` | matches |  |
| `typeparam/issue52026` | matches |  |
| `typeparam/issue52228` | matches |  |
| `typeparam/issue53087` | matches |  |
| `typeparam/issue53419` | matches |  |
| `typeparam/issue53477` | matches |  |
| `typeparam/issue54135` | matches |  |
| `typeparam/issue54225` | known | does not build: A generic struct as the type argument of an anonymous constraint with an unexported method (CS0315). |
| `typeparam/issue54302` | matches |  |
| `typeparam/issue54456` | matches |  |
| `typeparam/issue54535` | matches |  |
| `typeparam/issue54537` | matches |  |
| `typeparam/issue58513` | matches |  |
| `typeparam/list` | matches |  |
| `typeparam/list2` | matches |  |
| `typeparam/listimp` | matches |  |
| `typeparam/listimp2` | matches |  |
| `typeparam/lockable` | matches |  |
| `typeparam/map` | matches |  |
| `typeparam/mapimp` | matches |  |
| `typeparam/maps` | matches |  |
| `typeparam/mapsimp` | matches |  |
| `typeparam/metrics` | matches |  |
| `typeparam/min` | matches |  |
| `typeparam/minimp` | matches |  |
| `typeparam/nested` | known | prints other text: [Known issues](../../../docs/KnownIssues.md#a-local-pointer-or-generic-type-in-a-generic-function-is-one-type) |
| `typeparam/ordered` | matches |  |
| `typeparam/orderedmap` | matches |  |
| `typeparam/orderedmapsimp` | matches |  |
| `typeparam/pair` | matches |  |
| `typeparam/pairimp` | matches |  |
| `typeparam/recoverimp` | matches |  |
| `typeparam/select` | matches |  |
| `typeparam/sets` | matches |  |
| `typeparam/setsimp` | matches |  |
| `typeparam/settable` | matches |  |
| `typeparam/shape1` | matches |  |
| `typeparam/sliceimp` | matches |  |
| `typeparam/slices` | matches |  |
| `typeparam/smallest` | matches |  |
| `typeparam/stringable` | matches |  |
| `typeparam/stringer` | matches |  |
| `typeparam/stringerimp` | matches |  |
| `typeparam/struct` | matches |  |
| `typeparam/structinit` | matches |  |
| `typeparam/subdict` | matches |  |
| `typeparam/sum` | matches |  |
| `typeparam/typeswitch1` | matches |  |
| `typeparam/typeswitch2` | matches |  |
| `typeparam/typeswitch3` | matches |  |
| `typeparam/typeswitch4` | matches |  |
| `typeparam/typeswitch5` | matches |  |
| `typeparam/typeswitch6` | matches |  |
| `typeparam/typeswitch7` | matches |  |
| `typeparam/valimp` | matches |  |
| `typeparam/value` | matches |  |
| `typeswitch` | matches |  |
| `typeswitch1` | matches |  |
| `uintptrescapes3` | matches |  |
| `unsafe_slice_data` | matches |  |
| `unsafe_string` | matches |  |
| `unsafe_string_data` | matches |  |
| `unsafebuiltins` | out of scope | ends with status 2: Asks `unsafe.Slice` and `unsafe.String` to panic at a made-up address, the last byte of memory. |
| `utf` | matches |  |
| `varinit` | matches |  |
| `winbatch` | matches |  |
| `zerodivide` | matches |  |
| `zerosize` | matches | Can end otherwise on another run: Asks that every zero-size allocation share one address; the Go specification leaves this open. |
