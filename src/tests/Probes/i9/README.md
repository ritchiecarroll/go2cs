# The i9 lane's probe programs

Small Go programs that found faults in go2cs, or were written to look for one. Each prints what it sees; the answer is
right when the converted program prints what Go prints and exits with the same code. No generator of random programs is
here: this lane wrote its cases by hand.

- `hunt/`, 131 programs: the hunt of 2026-11-30, one Go rule each, named after it.
- `probes/`, 73 programs: written beside one piece of work each, listed below.

## Run them

```
bash run.sh <empty work folder>                                   # all, about 30 minutes on four cores
bash run.sh <empty work folder> hunt/H27Shifts probes/hp          # these two
GO2CS_REPO=<another checkout> bash run.sh <empty work folder>     # the same programs on another go2cs
```

It needs Go 1.26, the .NET SDK of this repository and bash. It builds the converter of this checkout, converts each
program with `-recurse` against `src/core`, builds in Release and compares standard output and exit code. A program with
a `cases.txt` runs once per line. The work folder keeps the C#, the build log and, under `differs/`, each difference.
Measured on Windows only.

The Go output of all of them was the same in three runs. `nilid` uses the reflect2 fork in `src/forks`; `c20-pinned`,
`gcup`, `jnull`, `likeptr-arms-upstream`, `look1224-app`, `nilword` and `pbreal` download modules, and `c20-pinned` is for
Windows only.

## What the programs cover

| Programs | Shape |
|:--|:--|
| `hunt/H01`-`H16`, `H67`-`H71`, `H75`-`H83`, `H94`-`H99` | copies of arrays and structs: assignment, range, maps, channels, interfaces, arguments, results, method values, `defer` |
| `hunt/H12`-`H18`, `H32`, `H33`, `H57`-`H60`, `H65`, `H66`, `H92`, `H93`, `HA*` | comparison, switches and map keys, with NaN and types that cannot be compared |
| `hunt/H19`-`H24`, `H89`, `H90` | nil values, run-time panics and their text, the exit code of a panic |
| `hunt/H25`-`H35`, `H61`-`H64`, `H84`-`H86`, `HF1`, `negimag` | integer, float, complex and constant arithmetic |
| `hunt/H36`-`H46`, `H72`-`H74`, `H87`, `H88`, `HC*` | strings, runes, escapes, slices sharing an array, `append` |
| `hunt/H47`-`H56`, `H91`, `HB*`, `HD*`, `HE0` | `fmt`, `strconv`, `math`, generic code |
| `hp`, `hq`, `mg` | array and struct values through generic functions, map reads and closures |
| `mk`, `smap` | `make` with bad lengths; `sync.Map` and generic `make` |
| `rc-ms-ex`, `rc-ms-p62`, `rc-n3`, `rc-n7` | which function's `recover` stops a panic, also after a goroutine has waited |
| `rc-n6`, `rc-ui2`, `rc-wk` | method sets through embedding, unexported names of two packages |
| `pd`, `pe` | Go names that are also .NET delegate members (`Invoke`, `Method`, `Target`), and names in a stack trace |
| `rt`, `chandir`, `rnamed`, `arraydims-probe*` | `reflect` on defined types, channel directions, array lengths |
| `reflect-pointer-values` | which address a `reflect.Value` reports; setting an `unsafe.Pointer` through `reflect` |
| `cs`, `csr`, `nilstore`, `suword`, `probes/usa` | a store through the address of a pointer variable, `*(*unsafe.Pointer)(unsafe.Pointer(&p)) = q` |
| `follow`, `nilword`, `gcword`, `likeptr-*`, `jnull`, `gcup`, `nilid`, `arraydims-probe8` to `10` | an interface read and written as two words, as reflect2 and json-iterator do |
| `gv*`, `k4p`, `ph`, `f2p`, `f3p`, `sl`, `slconv`, `wsframe`, `wsmask` | slices, strings and arrays seen as another type through `unsafe`; `slconv` is what Kubernetes' conversion-gen writes |
| `ph3`, `ph4` | equality of pointers to one place made in different ways |
| `rv`, `rv2`, `rv3`, `rv4`, `rv5` | a struct seen as another struct through `unsafe` |
| `pbbase`, `pbfield`, `pbreal`, `pslice` | protobuf's message and pointer code |
| `gccost`, `gcheld`, `gcpop`, `gcstd` | whether an address taken as a number still holds after a garbage collection |
| `c20-pinned` | one call into each of twenty library packages |
| `ilc-gdec`, `j98-ctl`, `j98-min`, `look1224-app` | programs to publish with Native AOT: 26 generic JSON decodes, an import of many packages, an empty `main`, one of everything |

## What differs from Go, measured on 2026-12-25

At 1e78772c53 against go1.26.12 on windows/amd64, JIT, one run each.

306 of 343 runs were the same as Go: 128 of 131 in `hunt/`, 178 of 212 in `probes/`. Everything that differs is below.

"Known issues" is [`docs/KnownIssues.md`](../../../../docs/KnownIssues.md).

| Program | What differs | Why |
|:--|:--|:--|
| `H00CapControl` | `cap` is 1, in Go 4 | the control: this one must differ. Known issues, `cap()` after appending |
| `H48FmtMapOrder` | a `map[any]` with keys of several types prints in another order | Go orders the types by the address of their descriptors and promises no order |
| `HB9GenericOrderedNaN`, `arraydims-probe4`, `arraydims-probe5` (`typefor`), `nilword` | an array length prints as `[?]`, or a read of it panics | the length of an array type argument is not carried. Known issues |
| `chandir` | a channel read back from a map or a slice has lost its direction | Known issues |
| `smap` | generic `make(S, n, -1)` does not panic | Known issues |
| `mk` | `makeslice: len out of range` where Go says `cap` | a slice that does not leave the function; which of the two Go names depends on its compiler |
| `rc-ms-ex` | a named method called by a deferred method value recovers | Known issues, a `recover` in a literal passed to a deferred literal |
| `pe` | a closure is `main.H.Clone.func1`, in Go `main.main.H.Clone.func6` | Go names it after the function it was inlined into |
| `gccost` | an interface's Type word is not the number `reflect` gives for that type; its cost lines | no Known issues entry. The cost lines differ by nature |
| `gcheld`, `gcpop` | an address taken as a number changes after a collection | .NET's collector moves memory. How many change differs from run to run |
| `gvc`, `gv`, `ph`, `f2p`, `f3p`, `k4p`, `slconv` | a panic that names the refused view | Known issues: a pointer to an array over the bytes of another value; a slice of pointers, or a map, read as one of another type |
| `rv`, `rv2`, `rv3`, `rv5`, `cs`, `follow`, `likeptr-probe`, `arraydims-probe8` | a panic that names the refused view | Known issues: a struct viewed as another struct; an interface's Type and Data words |
| `csr` | the conversion refuses nine of its packages | wanted: each holds one form of the pointer store that the converter refuses with GO2CS2021 |
| `nilid` | `likePtr` is false | the fork answers for .NET's data words. Known issues, and the fork's `FORK.md` |
| `reflect-pointer-values`, `cs` | `SetPointer(nil)`, `SetZero` and `Set(reflect.Zero(t))` on an `unsafe.Pointer` panic; `UnsafeAddr` and `Addr().Pointer()` give another number than `uintptr(unsafe.Pointer(&x))` | open, and older than this release: 1.26.11.1 does the same. Found while this folder was made |

No line that is right in 1.26.11.1 is wrong here, except `H00CapControl`'s, which is a chosen default: 1.26.11.1 kept Go's `cap`, and `-stack-append=on` still does. That was compared
for the programs in this table that 1.26.11.1 builds; it does not build `HB9GenericOrderedNaN`, `chandir`, `cs`, `csr`,
`gvc`, `nilid`, `nilword`, `pe`, `ph`, `rc-ms-ex` and `rv2`. There, `f2p` and `f3p` end in a memory fault that
the views refused here caused.
