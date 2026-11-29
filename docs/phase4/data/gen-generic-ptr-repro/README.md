# go2cs-gen: a generic POINTER-receiver type implementing a generic interface at a POINTER type argument

Lane R, 2026-11-28, found while building the NativeAOT suspect case `PerfAotGenericIface` (branch
`claude/r-aot-suspect-cases`, at master `ca3af91e62`). Reported to COORD and handed to P6. Not fixed here.

## The two forms

| file | shape | result |
|:--|:--|:--|
| [`PerfAotGenericIface-cs0029.go`](PerfAotGenericIface-cs0029.go) | `sliceSource[T]` with POINTER receivers implements `Source[T]`, instantiated at ONE type argument, `*Node` (`ringSource[T]` is the same type under a second name, at `int`) | **CS0029** in the generated adapter |
| [`PerfAotGenericIface-cs0102.go`](PerfAotGenericIface-cs0102.go) | the same `sliceSource[T]`, instantiated at TWO type arguments, `*Node` and `int` | **CS0102**: both adapters are named `sliceSourceжSource<T>` (and CS0029 as above) |

The converter's `GoImplement` records are correct in both forms. Each form's records are in its own
`package_info-lines-*.txt`, copied from the converted `package_info.cs`:

- [`package_info-lines-cs0029.txt`](package_info-lines-cs0029.txt):
  `GoImplement<sliceSource<ж<Node>>, Source<ж<Node>>>(Pointer = true)` and
  `GoImplement<ringSource<nint>, Source<nint>>(Pointer = true)`;
- [`package_info-lines-cs0102.txt`](package_info-lines-cs0102.txt):
  `GoImplement<sliceSource<nint>, Source<nint>>(Pointer = true)` and
  `GoImplement<sliceSource<ж<Node>>, Source<ж<Node>>>(Pointer = true)`.

## What the generator emits

- **CS0029.** The pointer adapter for the `*Node` instantiation is declared as `sliceSourceжSource<T> : Source<ж<Node>>`:
  the class keeps the type PARAMETER `T`, while the interface is closed at the type ARGUMENT. Its `Next` forwards to
  the receiver's `Next`, which returns `(T, bool)`, where `Source<ж<Node>>.Next` must return `(ж<Node>, bool)`.
- **CS0102.** A second instantiation of the same generic type mints a second adapter with the SAME name,
  `sliceSourceжSource<T>`, in the same scope.

## Controls (each built clean)

- The same pointer-receiver generic type at an `int` type argument alone: `ringSource[int]` in the CS0029 form, whose
  error is only the `*Node` adapter.
- VALUE receivers at a pointer type argument: `PerfAotGenericIface` as committed on `claude/r-aot-suspect-cases`
  (`func (s sliceSource[T]) Next()`, with the cursor behind a pointer field), which is how that case builds today.
- Plain (non-generic) pointer-receiver types implementing the generic interface at `*Node`: `kindCounter` and `posSum`
  in both forms.

## Reproduce

Replace `src/tests/Performance/PerfAotGenericIface/PerfAotGenericIface.go` on `claude/r-aot-suspect-cases` with
either form, then, from `src/tests/Performance`:

    ./run-performance.ps1 --phase transpile,build --no-aot --filter PerfAotGenericIface

The build reports the error code above in the generated adapter source.
