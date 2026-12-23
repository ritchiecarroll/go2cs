# go2cs fork of github.com/modern-go/reflect2 v1.0.2: no linkname into the Go runtime

This directory is `github.com/modern-go/reflect2` at v1.0.2 with every `//go:linkname` into package `reflect` or the
runtime removed, except two whose callers a converted program never reaches.

**go2cs 1.26.12.1 does not need it.** That release converts reflect2 v1.0.2 as published, and json-iterator v1.1.12 over
it, with no `replace` line. The fork stays as a record of the calls and header stores that took.

It was written so that a module that depends on reflect2, json-iterator above all, could be converted by go2cs and run
while a linknamed declaration such as `reflect.mapassign` had no body in a converted program and its first call stopped
the program. The fork writes those callers over package `reflect` instead, with the same observable behavior under Go (see
[The proof](#the-proof) and [Known differences](#known-differences)).

Use it from a Go module with a `replace`:

```
replace github.com/modern-go/reflect2 => <path to this directory>
```

The module path, the package name and the whole exported API are unchanged. go2cs does not substitute the fork on its
own: a module reaches it only through its own `replace`.

## Linkname inventory (v1.0.2: 13 directives in 5 files)

| # | File | Local name | Target | Build tag | Fork |
|:--|:--|:--|:--|:--|:--|
| 1 | go_above_118.go | mapiterinit | reflect.mapiterinit | go1.18 | Removed. `UnsafeIterate` is over `reflect.MapIter` (unsafe_map.go). |
| 2 | go_below_118.go | mapiterinit | reflect.mapiterinit | !go1.18 | Removed with the file, which no supported Go release selects. |
| 3 | go_above_19.go | resolveTypeOff | reflect.resolveTypeOff | go1.9 | Kept. Its only caller is `loadGoTypes` (row 5). |
| 4 | go_above_19.go | makemap | reflect.makemap | go1.9 | Removed. `UnsafeMakeMap` uses `reflect.MakeMapWithSize`. |
| 5 | type_map.go | typelinks2 | reflect.typelinks | !gccgo | Kept. Under go2cs it answers no types, so `TypeByName` finds nothing there. Under Go it is the original. `loadGoTypes` writes the header whole (below). |
| 6 | unsafe_link.go | unsafe_New | reflect.unsafe_New | | Rewritten as a Go function over `reflect.New`. |
| 7 | unsafe_link.go | typedmemmove | reflect.typedmemmove | | Rewritten as a Go function over `reflect.Value.Set`. |
| 8 | unsafe_link.go | unsafe_NewArray | reflect.unsafe_NewArray | | Removed. `UnsafeMakeSlice` uses `reflect.MakeSlice`. |
| 9 | unsafe_link.go | typedslicecopy | reflect.typedslicecopy | | Removed. `UnsafeGrow` uses `reflect.Copy`. |
| 10 | unsafe_link.go | mapassign | reflect.mapassign | | Removed. `UnsafeSetIndex` uses `reflect.Value.SetMapIndex`. |
| 11 | unsafe_link.go | mapaccess | reflect.mapaccess | | Removed. `UnsafeGetIndex` uses `reflect.Value.MapIndex`. |
| 12 | unsafe_link.go | mapiternext | reflect.mapiternext | | Removed. `UnsafeMapIterator.UnsafeNext` uses `reflect.MapIter.Next`. |
| 13 | unsafe_link.go | ifaceE2I | reflect.ifaceE2I | | Removed. v1.0.2 declares it and never calls it. |

The nine empty `.s` files are kept: they let Go accept the two bodyless declarations that remain (rows 3 and 5).

## Interface values

The fork reads an interface value's two machine words, its type word and its data word, as the original does, through
`(*eface)(unsafe.Pointer(&i))` (unsafe_eface.go). Under Go that is the runtime's own header. A converted program is
served the same view by go2cs:

- The type word is the dynamic type's descriptor, the one `reflect.TypeOf` hands out, so two values of one dynamic type
  answer the same word. A map from type word to `reflect.Type`, filled as the fork takes words, names a word back.
- The data word is the pointer itself for a pointer type or `unsafe.Pointer`, as in Go. Under go2cs it points to a fresh
  copy of the value for every other type. Two reads of one map, chan or func still answer equal words, as in Go; two
  reads of any other value answer two words. The word of a nil map, chan, func or one-pointer value is nil in both.
  Because a caller reads through the word under go2cs, `unpackEFace` gives a variable holding that nil instead, and so
  does `PtrOf`. `IsNil` tests the word itself, as the original does.
- `LikePtr`, which tells a caller whether the data word is the value itself, follows the words the program is given: the
  original's answer under Go, true only for pointer types under go2cs. See [Known differences](#known-differences).

The header is always written whole. go2cs releases before 1.26.12.1 do not commit a store to one word of it.

## What changed, and nothing else

| File | Change |
|:--|:--|
| `unsafe_eface.go` | The interface model above: `rtypeOf`, `typeOfRType`, `typeOfEFace`, `likePtr`, `dataIsNil`, `unpackEFace`, `packEFace`. `addrOf` and `valueAt` turn an addressable `reflect.Value` into a pointer and back, through `reflect.NewAt`. |
| `reflect2.go` | Type caches, `PtrOf`, `RTypeOf` and `IsNil` use the model above. |
| `unsafe_type.go`, `unsafe_field.go`, `unsafe_map.go`, `unsafe_slice.go` | Type words come from `rtypeOf`. The type-mismatch panic names both types through `typeOfRType`, with the original's text. |
| `unsafe_link.go` | Eight directives and the `hiter` struct are gone. `unsafe_New` and `typedmemmove` are Go functions over package `reflect`. |
| `go_above_118.go`, `go_above_19.go` | `mapiterinit` and `makemap` are gone. `go_below_118.go` is removed. |
| `type_map.go` | `loadGoTypes` writes the interface header whole, where the original stores its data word alone. Under Go the two are the same write. go2cs releases before 1.26.12.1 do not commit a store to one word of a reinterpreted interface, so the original's form would lose it there; `typelinks2` lists no types under go2cs, so the loop does not run today. |
| `unsafe_map.go` | Make, set, get and iterate go through `reflect.MakeMapWithSize`, `SetMapIndex`, `MapIndex` and `MapRange`. `IsNil` and `UnsafeIndirect` read the map variable. `LikePtr` follows the data words. |
| `unsafe_slice.go` | Make, set, get, append, grow, length, capacity and set-nil go through package `reflect`. Three methods keep the original's tolerance of a nil receiver, which json-iterator's base64 codec relies on, for its `[]byte` slices. |
| `unsafe_array.go` | Element get and set go through `reflect.Value.Index`. An index past the array's end answers a fresh element nothing reads back: json-iterator asks for element 0 of a `[0]T` before it reads anything, and the original answers an address outside the array there with no check. `likePtr` follows the data words. |
| `unsafe_struct.go` | `likePtr` follows the data words. |
| `unsafe_ptr.go` | `UnsafeIsNil` reads the pointer variable. `UnsafeIndirect` reads one pointer word for a pointer type, as the original does, because json-iterator passes it the address of its own `unsafe.Pointer` parameter; for a chan or func it reads the variable. `LikePtr` follows the data words. |
| `unsafe_iface.go` | `UnsafeIndirect` and `UnsafeIsNil` of a non-empty interface read the variable through package `reflect`. |

Each changed file carries a notice saying so. The algorithm of every other method is untouched.

## The proof

`identity/check.sh` runs one program twice under real Go, once against the original v1.0.2 (`identity/original`) and
once against this fork (`identity/fork`, which replaces the module with `../..`), and compares the two outputs byte for
byte. The program goes through `reflect2.ConfigUnsafe`, the configuration json-iterator uses, and prints one line per
result; nothing it prints depends on an address or on map iteration order. It reaches every rewritten entry point:

- maps: `MakeMap`, `UnsafeMakeMap`, `SetIndex`, `UnsafeSetIndex`, `GetIndex`, `TryGetIndex`, `UnsafeGetIndex` (hit
  and miss), `Iterate`, `UnsafeIterate` over a nil map, `IsNil`, and a key of the wrong type;
- slices: `MakeSlice`, `UnsafeMakeSlice`, `SetIndex`, `GetIndex`, `Append` across the capacity boundary, `Grow` up and
  down, `UnsafeGrow`, `LengthOf`, `Cap`, `SetNil`, `IsNil`, and a `[][2]byte` grown element by element;
- arrays: `SetIndex`, `GetIndex`, `UnsafeSetIndex`, `UnsafeGetIndex`, and `UnsafeGetIndex(0)` of a `[0]int`;
- structs: every field's name, type, package path and index, `Get` of each kind, `Set`, `UnsafeSet`, `UnsafeGet`,
  `FieldByIndex` into an embedded struct, and a value of the wrong type;
- pointers, chans and funcs: `Indirect`, `IsNil`, `UnsafeIsNil`, and `UnsafeIndirect` over the address of an
  `unsafe.Pointer` variable, the shape json-iterator uses;
- interfaces: empty and non-empty `Indirect` and `IsNil`, an interface holding a nil pointer, `New`, `UnsafeNew`,
  `PackEFace`, `Set`, `IsNil`, `PtrTo`, `RTypeOf` equality;
- `TypeByName`, `Implements`, `AssignableTo`, the type-mismatch panic texts, and `Kind`, `LikePtr` and `IsNullable` of
  every type above plus a func, structs of one and two pointers, `[1]int`, `[2]*int`, `int`, `string`, `*string` and a
  second map.

Measured on windows/amd64:

- 2026-12-20, Go 1.26.12: both outputs are 124 lines and byte-identical, `LikePtr` included. `check.sh` prints IDENTICAL
  and exits 0. The last 14 lines added are 13 of `IsNil` and one of `PtrOf` of an `unsafe.Pointer`: until that day the fork's
  `IsNil` answered false for a nil `[1]*int` and a nil `struct { P *int }`, where the original's answers true.
- Negative controls: `UnsafeGetIndex` of an array answering element `index+1` made two lines differ, naming
  `GetIndex(2)` and `UnsafeGetIndex(1)` (2026-12-07); `loadGoTypes` writing the old data word back made the three
  `TypeByName` lines that find a type answer "not found" (2026-12-18). Each was restored byte for byte.
- json-iterator v1.1.12's whole test suite under Go, against the original and against the fork: 1287 tests each, the
  same verdict for every test. Subtest names that print a pointer address are compared with the address masked.
- `go vet` reports the same single warning on the fork as on the original (`NoEscape`, reflect2.go, unchanged).
- 2026-12-20, converted by go2cs (`-recurse`, Release): the fork's identity program runs to its end and prints 124
  lines, 115 of them as Go does. The nine others are under [Known differences](#known-differences).

## Known differences

Under Go there is none the identity program can see. Converted by go2cs, nine of its lines differ:

- `TypeByName` finds no type, where Go finds `main.outer`, `main.inner` and `reflect.Value`: a .NET process has no table
  of the program's types for `typelinks2` to list.
- `LikePtr` answers false for every non-pointer type that Go stores directly in an interface's data word:

| Type | Under Go | Converted |
|:--|:--|:--|
| `map[string]int`, `map[int]bool` | true | false |
| `chan int` | true | false |
| `func()` | true | false |
| `[1]*int` | true | false |
| `struct { P *int }` | true | false |
| `*int`, `*string`, and every type that was false | unchanged | unchanged |

False is the correct answer there: the data word go2cs serves points to a copy, and a caller that reads `LikePtr` as
true treats the word as the value itself. Measured converted with json-iterator v1.1.12, which reads `LikePtr` once to
decide whether to wrap an encoder: `Marshal` of a `map[string]int`, a `map[int]bool`, a `[1]*int` and a
`struct { P *int }` each gives Go's output over the fork, and each panics with the answer forced to true.

`PtrOf` of a nil map, chan, func or one-pointer value answers that variable, so `PtrOf((func())(nil)) == nil` is true under Go and false
converted. The identity program does not print it. A caller reads through the answer, as json-iterator does, because
`LikePtr` is false; use `IsNil` to ask whether the value is nil.

## Cost

Map, slice, array and field access go through package `reflect` instead of raw memory, so the fork
is slower than the original under Go. The results do not change.

## License

reflect2's Apache License 2.0 (`LICENSE`) is kept and still governs these files. Each file changed for the fork carries
a notice at its top saying so, as section 4(b) of that license requires. reflect2 ships no NOTICE file, so section 4(d)
has nothing to carry forward. The changes were made by the go2cs authors in 2026.
