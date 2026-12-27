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
