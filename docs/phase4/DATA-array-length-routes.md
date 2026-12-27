# DATA: where the length of an unnamed array type is held, and which routes lose it (2026-12-27)

> - **Status:** a measurement record. No code and no choice: the design that follows it is COORD's to rule.
> - **Why:** the seat for the generic `TypeFor` (`claude/p5-jan-generic-typefor`, on hold) cured some routes and made
>   others wrong, since one side of a comparison learned the length and the other did not. This page is the
>   acceptance test of the design that replaces it.
> - **Read:** 2026-12-27, by P5, linux/amd64, 4 cores, go1.26.12, Release under the JIT.
> - **Data:** [`data/array-length-routes/`](data/array-length-routes/): `gen.py` writes the probe, `grid.py` makes the
>   table and the grids, `grids.txt` has every mark of every version.

## 1. The cause

C# has one type `array<E>` for every Go `[N]E`, and one `channel<E>` for all three directions. So `[][3]int` and
`[][4]int` are one C# type, and the length must come from somewhere else each time `reflect` describes a type. A
**defined** type has no such problem: its length is in its own declaration, and it is right on every route here. The
problem is only the unnamed array, alone or inside a pointer, slice, map, channel, func or type argument.

`reflect` keeps one descriptor for each pair of C# type and length record. Two routes to one Go type give equal
`reflect.Type` values only if both know the length, or if neither does. A route that learns the length alone therefore
turns a true comparison into a false one.

## 2. What each version answers

40 types by 63 routes. For each mark the probe asks a route for its type, prints the name, and compares it with
`reflect.TypeFor[T]()`, by `==` and as a map key. In Go all are equal. A cell reads: marks that are equal as in Go /
marks that are equal and also have Go's name. The probe has 2,503 marks; the 2,400 below are those that 1.26.11.1 can
build. The held seat is `9aeaf3ee74`.

| route | marks | 1.26.11.1 | 1.26.12.1 | held seat |
|:--|--:|--:|--:|--:|
| `TypeFor[T]()` written out | 39 | 39 / 7 | 39 / 30 | 39 / 32 |
| `TypeOf` of a value, a zero value, `&v`, `(*T)(nil)` | 156 | 110 / 27 | 140 / 115 | 150 / 125 |
| `Elem`, `Key` of a slice, array or map type | 235 | 201 / 43 | 206 / 162 | 200 / 166 |
| `Elem` of a channel type | 78 | 60 / 14 | 38 / 30 | 78 / 64 |
| `Field(0).Type` of a struct, `Value.Field` | 195 | 105 / 35 | 179 / 144 | 190 / 155 |
| `In`, `Out` of a func or a method | 156 | 125 / 28 | 68 / 64 | 68 / 64 |
| `Value.Elem`, `Index`, `MapIndex` | 117 | 107 / 21 | 106 / 83 | 108 / 87 |
| `Value.Call` | 78 | 68 / 14 | 33 / 25 | 36 / 28 |
| `New`, `Zero`, `SliceOf`, `PointerTo` | 234 | 195 / 38 | 218 / 170 | 222 / 180 |
| a type of `T` inside `f[T]`, beside the caller's | 429 | 377 / 76 | 172 / 130 | 325 / 260 |
| a type of `T` inside a method of `box[T]`, beside the caller's | 234 | 186 / 41 | 119 / 96 | 129 / 102 |
| a type of `T` inside `f[T]`, beside `TypeFor[T]()` there | 449 | 383 / 80 | 361 / 81 | 320 / 247 |
| **all** | **2,400** | **1,956 / 424** | **1,679 / 1,130** | **1,865 / 1,510** |

- **1.26.11.1** is equal more often because both sides know nothing. That equality is not worth keeping: with the
  length unknown on both sides, `[3]int` also equals `[4]int`.
- **From 1.26.11.1 to 1.26.12.1** 588 marks lost their equality and 311 gained it. Of the lost ones, 339 compare a
  type made inside a generic function or method with one made outside it: since 1.26.12.1 the outside knows the
  length. Most of the others are a func's parameters and results (112 with `Value.Call`), a channel's element (36),
  the element of an array (18), and two sides that are both inside one generic function (33).
- **From 1.26.12.1 to the held seat** 132 lost it and 318 gained it. The cured ones are a channel's element and the
  generic function beside its caller. The 132 lost ones: 112 where a struct, a func or another generic type is made of
  `T` inside a generic function whose `TypeFor[T]()` now knows the length, and 20 at an element or key: 16 where that
  is a directed channel of arrays, 4 where a map in the generic function holds it.
- Five of the types also need a channel's **direction** below another type (`[]chan<- [3]string`). The direction is
  lost by the same mechanism, and those marks can only be right when both are carried.

## 3. Which carrier holds the length today

| where the length is | what holds it | what it does not reach |
|:--|:--|:--|
| an array value | the value: its own `Length`, and its first element for an inner one | an empty array, a nil pointer or nil slice as its element |
| a slice or map value | a weak table keyed by the backing store, written where the converter sees the static type (`WithElemDims`, `WithMapElemDims`) | a store made in generic code or by a library, or replaced by `append` |
| a nil slice or map in an interface | one shared box for each type and length (`OrTypedNil(3L)`) | a nil that enters the interface where the static type is `T` |
| a pointer | a weak table keyed by the pointer's box; for a nil pointer, a box of its own (`NilBoxOfDims`) | a pointer made in a library |
| a channel | the channel value itself (`ChanCargo`: direction and element lengths) | a channel made in generic code |
| a struct's field | the zero instance of the struct, or an attribute on the field (`GoArrayDims`, `GoMapKeyDims`) | the field of a struct that holds a `T` |
| a func's parameters and results | attributes on the C# method (`GoArrayDims`, `GoParamDims`, `GoParamSigDims`, `GoSigDims`) | a nil func, a func type with no func behind it; `In` and `Out` answer an array or a pointer to one, not a slice, map or channel of arrays |
| `reflect.TypeFor[T]()` written out | the nil pointer's box again: it is written as `TypeOf((*T)(nil)).Elem()` | `TypeFor[T]()` where `T` is a type parameter |
| a type argument of a generic **function** | one more C# type parameter that carries the lengths (`Tᴀ`, given as `ᴀ16`) | in 1.26.12.1 only an unexported function that makes a zero value of `T` or asserts to it has one; the held seat gives it to a function that asks `reflect` about `T`; an exported function's callers are in other assemblies, which must then be built again |
| a type argument of a generic **type** | nothing | every method of `box[T]` that describes `T` |
| the descriptor | one list of lengths for the element and one for a map's key, both without the kinds between them | a type with more positions: a func, or a map with an array key as another map's value |

So there are eight places for one fact, each with a writer of its own, and the converter must write the right one at
each site. The empty places of the grids are the sites where none was written, or where the reader of one carrier does
not ask the next.

## 4. What a design has to answer

1. **Generic code.** 1,112 of the 2,400 marks have a type parameter on one side, and 460 of the 721 unequal marks of
   1.26.12.1 are there. A function can have a carrier; a generic type has none.
2. **Two positions.** The descriptor's one list cannot say `map[string]map[[2]int][3]int` (read in the code, not in
   the probe) or a slice of `func([3]int) [2]int`. The grids show the second as the columns `fnin`, `fnout` and
   `fnptr`.
3. **All routes of one comparison at once.** A version that carries a length on more routes but not on all makes some
   true comparisons false. The table's first number of each cell must never go down for any row.
4. **The test.** All marks equal and named as in Go, by this probe, on the JIT and under Native AOT, and in addition
   that two types that differ only in a length are unequal on each route, which this probe does not ask.

## 5. What was tried in place of the design, and refused

On 2026-12-27 the question was whether a small change could bring back the 588 marks that 1.26.12.1 lost, without making
`[3]int` equal to `[4]int` where both lengths are known. The answer is no: only the design does it. Measured on master
`41428c7ddc` with this probe.

**No route can be cured alone.** All routes meet in one key, the C# type with its lengths. A route that gains a length becomes
equal to the types outside and unequal to every route that still has none.

- **`T` inside a generic function**, 339 of the 588. Twelve routes there (`TypeFor[T]()`, `[]T`, a map, a channel, a struct
  field, a func's parameter and result, `box[T]` and the others) equal each other today in 361 of 449 marks, because none of them
  knows the length. The held seat gave it to `TypeFor[T]()` and to the containers, and lost 112 of those marks. Either all twelve
  get the length, or none.
- **`In`, `Out` and `Call`**, 112. `reflect.TypeOf(f) == reflect.TypeFor[func([][3]int)]()` is true today, and so it is for a
  nil func, a struct field, a func literal, a method value and `reflect.FuncOf`. A length on `In` and `Out` belongs in the key of
  the func's own type, so every one of those routes has to state it at the same time.
- **`Elem` of an array**, 18. The only source at run time is the first element. A `[2][][3]int` whose first slice is nil would
  then differ from one whose first slice is not, a new silent fault.
- **`Elem` of a channel**, 36. A channel that generic code makes has no length to state, so it would become unequal to one made
  outside.

**Four rules for the whole group.**

1. *An unknown length equals any length.* This is not transitive, and a `reflect.Type` is a map key: `[3]int` and `[4]int` would
   both find the entry of the unknown one. Refused.
2. *An unknown length takes the first length seen for that C# type.* Built as one function in `internal/abi`. The types whose only
   cargo is a length came out right. But a generic function called with `[3]int` and then with `[4]int` would answer `[3]int` for
   both, which turns a wrong `false` into a wrong `true`. The trial also stopped with a panic in one of the defined types, and
   the types that hold a directed channel came out worse. Refused.
3. *No length on `TypeFor` either, as in 1.26.11.1.* That makes `[3]int` equal to `[4]int` again. Refused.
4. *A list of the program's instantiations with an unnamed array*, written by the converter, from which a type parameter takes its
   length where the C# type has only one length in the whole program. It never states a wrong length and changes no signature. But
   it stays unknown where two lengths exist, and an import that adds a second length changes the answer of code that did not
   change. Not built, refused.

**How many programs meet it.** The type checker's record of generic instantiations was read for 75 of the 100 modules of the
module tests, with every package that they import, the standard library included: 70,282 instantiations. 19 have an unnamed array in
a type argument, at five places: `sync.OnceValues[map[string][2]rune]` in the library's `html` (read again in 15 modules), two calls
of `slices.Contains` in quic-go and two of `slices.Grow` in `filippo.io/edwards25519`. None of them reaches `reflect` in the generic
code. So the fault is silent and real, and rare in published modules. Code that is not published was not read.

**The ruling** (COORD, 2026-12-27): the entry in [Known issues](../KnownIssues.md) stays, and the design comes first in the next
big release, in two steps, each for all its routes at once: the lengths of type arguments, and then func signatures and channels.
Its test also asks that two types that differ only in a length are unequal on every route, and find two entries in a map. The held
seat, `9aeaf3ee74`, is closed; its row and this probe stay for the design.
