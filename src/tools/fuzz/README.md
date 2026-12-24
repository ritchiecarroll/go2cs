# Generators and probe programs of lane C1 (not for merging)

Kept for January's work on func types in `reflect` (J176, J154, J207). Each generator writes a Go module of independent
units whose output lines begin with `uN:`; the driver converts and builds it with two releases and compares both with Go.

- `gen.py`: values and conversions. `ms.py`: method sets, func types and what `reflect` says of them. `fs.py`: func types
  with arrays and one-way channels, and containers of them, in every place `reflect` meets one. It was written after the
  crash of declared funcs over containers and has not been run against a release yet.
- `drv.py GEN SEED UNITS`: compares line by line. `fz.py SEED UNITS`: compares unit by unit. The paths in both are those of
  the box they ran on.
- `programs/`: the hand-written probes. `reg` is the container that resolves by type (140 lines), `dg2` and `dg3` use
  go.uber.org/dig, `fxs` go.uber.org/fx, `cdr` and `cf` the channel matrices, `sof` StructOf, `fch` FuncOf and the type of
  each parameter against its argument, `dcl` declared funcs over containers, `ki` the limits Known issues names.

What stopped the cut in December: the signature was kept beside the delegate object. A literal that captures nothing is
one object for every instantiation that differs in an array's length only, `mk[[2]int]()` and `mk[[3]int]()`, so the
object cannot carry its type. The text belongs to the interface value, the slot or the type.

`nn.py` (24 December): defined types over defined types as elements, keys and fields, under fmt, `reflect` and JSON. It
found the lost array lengths of `type M2 M1`; `gen.py` found those of a type over a named array (`st2`, `st3`, `st4`).

Open finds, old in 1.26.11.1 too:
- `zl`: `[2]Z` with `type Z [0][2]rune` has no length.
- `reflect.TypeFor[[][2]E]()` with a named array `E` prints `[][?]main.E`.
- A variadic method of a value type as a func variable, `var f func(byte, ...any) int = v.M`, does not build (CS1113).
