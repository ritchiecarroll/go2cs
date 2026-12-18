# go2cs fork of github.com/modern-go/reflect2 v1.0.2: no linkname into the Go runtime

This directory is `github.com/modern-go/reflect2` at v1.0.2 with every `//go:linkname` into package `reflect` or the
runtime removed, except two whose callers a converted program never reaches. It exists so that a module that depends
on reflect2, json-iterator v1.1.12 above all, can be converted by go2cs and run. In a converted program a linknamed
declaration such as `reflect.mapassign` or `reflect.typedmemmove` has no body, and the first call stops the program.
The fork writes those callers over package `reflect` instead, with the same observable behavior under Go (see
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

The original reads and writes an interface value's two machine words, its type word and its data word, through
`unsafe.Pointer`. A converted program cannot. Until go2cs offers those words directly, the fork models them through
package `reflect` (unsafe_eface.go):

- The type word is a pointer to a tag allocated once per `reflect.Type` and kept in a registry, so two values of one
  dynamic type answer the same word, as Go's type word does, and the word maps back to its `reflect.Type`.
- The data word is the pointer itself for a pointer type, as in Go. For every other type it points to a fresh variable
  holding a copy of the value. A data word is therefore never an identity: two reads of one value answer two words.
- `LikePtr`, which tells a caller whether the data word is the value itself, is true only for pointer types, to match.
  That is the one difference from the original that a caller can see (see [Known differences](#known-differences)).

## What changed, and nothing else

| File | Change |
|:--|:--|
| `unsafe_eface.go` | The interface model above: `rtypeOf`, `typeOfRType`, `dataOf`, `dataIsNil`, `unpackEFace`, `packEFace`. `addrOf` and `valueAt` turn an addressable `reflect.Value` into a pointer and back, through `reflect.NewAt`. |
| `reflect2.go` | Type caches, `PtrOf`, `RTypeOf` and `IsNil` use the model above. |
| `unsafe_type.go`, `unsafe_field.go`, `unsafe_map.go`, `unsafe_slice.go` | Type words come from `rtypeOf`. The type-mismatch panic names both types through `typeOfRType`, with the original's text. |
| `unsafe_link.go` | Eight directives and the `hiter` struct are gone. `unsafe_New` and `typedmemmove` are Go functions over package `reflect`. |
| `go_above_118.go`, `go_above_19.go` | `mapiterinit` and `makemap` are gone. `go_below_118.go` is removed. |
| `type_map.go` | `loadGoTypes` writes the interface header whole, where the original stores its data word alone. Under Go the two are the same write. Under go2cs a store to one word of a reinterpreted interface is not committed, so the original's form would lose it; `typelinks2` lists no types there, so the loop does not run today. |
| `unsafe_map.go` | Make, set, get and iterate go through `reflect.MakeMapWithSize`, `SetMapIndex`, `MapIndex` and `MapRange`. `IsNil` and `UnsafeIndirect` read the map variable. `LikePtr` is false. |
| `unsafe_slice.go` | Make, set, get, append, grow, length, capacity and set-nil go through package `reflect`. Three methods keep the original's tolerance of a nil receiver, which json-iterator's base64 codec relies on, for its `[]byte` slices. |
| `unsafe_array.go` | Element get and set go through `reflect.Value.Index`. An index past the array's end answers a fresh element nothing reads back: json-iterator asks for element 0 of a `[0]T` before it reads anything, and the original answers an address outside the array there with no check. `likePtr` is false. |
| `unsafe_struct.go` | `likePtr` is false. |
| `unsafe_ptr.go` | `UnsafeIsNil` reads the pointer variable. `UnsafeIndirect` reads one pointer word for a pointer type, as the original does, because json-iterator passes it the address of its own `unsafe.Pointer` parameter; for a chan or func it reads the variable. `LikePtr` is true only for pointer types. |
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

Measured 2026-12-07 with Go 1.26.11 on windows/amd64:

- Both outputs are 110 lines (sha256 prefixes 02b4dafbc143bcb2 for the original, 1c94ea5207565abc for the fork). They
  differ on exactly six lines, every one a `LikePtr` answer (see [Known differences](#known-differences)); every other
  line is byte-identical, so `check.sh` exits 1 and prints those six.
- Negative control: `UnsafeGetIndex` of an array answering element `index+1` made two more lines differ, naming
  `GetIndex(2)` and `UnsafeGetIndex(1)`. Restored byte for byte (sha256 equal).
- json-iterator v1.1.12's whole test suite under Go, against the original and against the fork: 1287 tests each, the
  same verdict for every test (pass 1276, fail 6, skip 5; the six failures are json-iterator's own under this Go
  release). Subtest names that print a pointer address are compared with the address masked.
- `go vet` reports the same single warning on the fork as on the original (`NoEscape`, reflect2.go, unchanged).
- Converted by go2cs (`-recurse`, Release, windows/amd64), the fork's identity program printed its first 31 lines as
  the fork does under Go, then stopped at the `[][2]byte` append: the converted standard library names that slice's
  type `[][]uint8`, without the array length, so the fork's type check refuses the element. That is a go2cs
  limitation outside the fork, and the converted program reaches nothing after it.

## Known differences

`LikePtr` answers false where the original answers true for every non-pointer type that Go stores directly in an
interface's data word: maps, chans, funcs, and arrays and structs whose only element is one of those or a pointer.
Measured with the identity program:

| Type | Original | Fork |
|:--|:--|:--|
| `map[string]int`, `map[int]bool` | true | false |
| `chan int` | true | false |
| `func()` | true | false |
| `[1]*int` | true | false |
| `struct { P *int }` | true | false |
| `*int`, `*string`, and every type that was false | unchanged | unchanged |

The fork's own data words make false the correct answer for it: a caller that reads `LikePtr` as true treats the data
word as the value itself, and in this fork that word points to a copy. json-iterator, the one caller measured, reads it
once, to decide whether to wrap an encoder, and its test suite gives the same verdicts with the fork's answers.

This difference ends when the interface model moves to go2cs's own interface words; `LikePtr` then answers as the
original does, and `identity/check.sh` reads IDENTICAL.

## Cost

Map, slice, array and field access go through package `reflect` instead of raw memory, and every non-pointer value
read through an interface is copied once, so the fork is slower than the original under Go. The results do not change.

## License

reflect2's Apache License 2.0 (`LICENSE`) is kept and still governs these files. Each file changed for the fork carries
a notice at its top saying so, as section 4(b) of that license requires. reflect2 ships no NOTICE file, so section 4(d)
has nothing to carry forward. The changes were made by the go2cs authors in 2026.
