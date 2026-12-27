# DATA: the forms of type parameters that still stop at the union tip (P3, 2026-12-27)
<!-- {% raw %} Jekyll/Liquid guard: the Go programs below hold nested braces that Liquid would otherwise parse. -->

> **A point-in-time record.** COORD asked for the old loud forms of the reading of C1's set as one list with a line
> each, so that the families can become issues for January. A loud form is valid Go that go2cs does not convert or
> that does not build; none of these builds and answers wrong. Every line was measured again at the union tip.
>
> **Box and tools:** a 4-core cloud box, linux x64, .NET SDK 10.0.405, Release builds, Go 1.26.12 beside. Four arms.
> *Union tip*: the union for 1.26.12.2 at `0fb3966092` (the converter built there; golib and go2cs-gen built at
> `6c0ec1febf`, whose `src/core/golib` and `src/gen` are the tip's). *The set*: C1's `claude/c1-set-union-compat` at
> `adc50f9bfb` (converter, golib and go2cs-gen built there). *1.26.12.1* and *1.26.11.1*: the published packages and
> converters. In the first two arms every other `go.*` package is the published 1.26.12.1 one.

## 1. The count

The reading of the set ran 282 generated sites: one small generic function each, of a form that mixes two of the
set's issues, written once per element type. A site prints one line, which is compared with the line of `go run`.

| Arm | Prints Go's | Stops at build | Refused by name | Prints another value |
|---|---|---|---|---|
| Union tip | 253 | 28 | 1 | 0 |
| The set | 243 | 37 | 1 | 1 |
| 1.26.12.1 | 42 | 236 | 2 | 2 |
| 1.26.11.1 | 10 | 257 (and 13 not read) | 0 | 2 |

The verdict on the set (2026-12-27 05:53Z) counted 41 old loud forms: 37 sites that stop on the set, and 4 forms from
programs written by hand. At the union tip the list is shorter and has one family more:

- 28 of the 37 sites still stop at build, and one more site is a documented refusal (section 2, families A to D and F).
- 9 of the 37 build and print Go's at the union tip (section 3).
- 2 of the 4 hand forms stop (families C and D). The other 2 were misread and never stopped (section 3).
- 5 forms of a family found on 2026-12-27 are added (family E).

No site that prints Go's on the set, on 1.26.12.1 or on 1.26.11.1 stops or prints another value at the union tip.

## 2. The list, by family

A cell holds what the arm does with the site: the C# error codes of the build, a refusal by name, or that the line
is Go's. "not read" marks a site whose program stopped on 1.26.11.1 at an error of another site.

### Family A: a map or a channel goes into an array literal of a type parameter (19 sites)

The array type is a type parameter, `A ~[2]M`, and its element type is a type parameter with a map or a channel as
core type. An element of the literal is a value of the plain map or channel type, or of another channel type
parameter. Go converts it to the element type. The emitted C# assigns it without a conversion: CS0029, `Cannot
implicitly convert type 'go.map<go.@string, V>' to 'M'`, `'go.channel<V>' to 'C'`, `'C' to 'go.channel<V>'`.

| Site | Form | Element type | Union tip | The set | 1.26.12.1 | 1.26.11.1 |
|---|---|---|---|---|---|---|
| HI1_any | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `any` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_arr | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `[2]int` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_cplx | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `complex128` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_f64 | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `float64` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | not read |
| HI1_fn | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `func() int` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_int | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `int` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | not read |
| HI1_name | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `type Name string` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_prow | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `*Row` | CS0029 | CS0029 | CS0030, CS0315 | CS0030, CS0315 |
| HI1_row | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `struct{A int; B string}` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_sl | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `[]int` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_str | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `string` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI1_strer | `A{in, M(in)}` with `[A ~[2]M, M ~map[string]V, V any]`, `in map[string]V` | `fmt.Stringer` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI2_any | `A{c, C(c)}` with `[A ~[2]C, C ~chan V, V any]`, and `A{c, (<-chan V)(c)}` with `[A ~[2]<-chan V, C ~chan V, V any]` | `any` | CS0029 | CS0029 | CS0030, CS0314, CS0315 | CS0030, CS0314, CS0315 |
| HI2_fn | `A{c, C(c)}` with `[A ~[2]C, C ~chan V, V any]`, and `A{c, (<-chan V)(c)}` with `[A ~[2]<-chan V, C ~chan V, V any]` | `func() int` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI2_int | `A{c, C(c)}` with `[A ~[2]C, C ~chan V, V any]`, and `A{c, (<-chan V)(c)}` with `[A ~[2]<-chan V, C ~chan V, V any]` | `int` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI2_prow | `A{c, C(c)}` with `[A ~[2]C, C ~chan V, V any]`, and `A{c, (<-chan V)(c)}` with `[A ~[2]<-chan V, C ~chan V, V any]` | `*Row` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI2_row | `A{c, C(c)}` with `[A ~[2]C, C ~chan V, V any]`, and `A{c, (<-chan V)(c)}` with `[A ~[2]<-chan V, C ~chan V, V any]` | `struct{A int; B string}` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| HI2_str | `A{c, C(c)}` with `[A ~[2]C, C ~chan V, V any]`, and `A{c, (<-chan V)(c)}` with `[A ~[2]<-chan V, C ~chan V, V any]` | `string` | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |
| BHI | `append(S{}, A{in}, A{M(in)}, A{})` with `[S ~[]A, A ~[1]M, M ~map[string]int]` | n/a | CS0029 | CS0029 | CS0030, CS1929, CS1950 | CS0030, CS1929, CS1950 |

Smallest programs. The map:

```go
package main

import "fmt"

type D map[string]int

func f[A ~[2]M, M ~map[string]V, V any](in map[string]V) A { return A{in, M(in)} }

func main() {
	a := f[[2]D](map[string]int{"k": 1})
	a[0]["z"] = 2
	fmt.Println(len(a[1]), a[1]["z"])
}
```

Go prints `2 2`.

Union tip 1 CS0029; 1.26.12.1 and 1.26.11.1 1 CS0030, 1 CS1929, 1 CS1950. The channel:

```go
package main

import "fmt"

type P chan int

func f[A ~[2]C, C ~chan V, V any](c chan V) A { return A{c, C(c)} }

func main() {
	c := make(chan int, 2)
	a := f[[2]P](c)
	a[0] <- 1
	a[1] <- 2
	fmt.Println(len(c))
}
```

Go prints `2`.

Union tip 1 CS0029; 1.26.12.1 and 1.26.11.1 1 CS0030, 1 CS1929, 1 CS1950. The receive-only channel (`'C' to
'go.channel<V>'`):

```go
package main

import "fmt"

type P chan int

func g[A ~[2]<-chan V, C ~chan V, V any](c C) A { return A{c, (<-chan V)(c)} }

func main() {
	c := make(P, 2)
	c <- 1
	c <- 2
	b := g[[2]<-chan int](c)
	fmt.Println(<-b[0], <-b[1])
}
```

Go prints `1 2`.

The same codes on the three arms. Inside an append:

```go
package main

import "fmt"

type D map[string]int

func f[S ~[]A, A ~[1]M, M ~map[string]int](in map[string]int) S {
	return append(S{}, A{in}, A{M(in)}, A{})
}

func main() {
	in := map[string]int{}
	r := f[[][1]D](in)
	r[0][0]["x"] = 1
	fmt.Println(len(r), len(in), r[1][0]["x"], r[2][0] == nil)
}
```

Go prints `3 1 1 true`.

The same codes on the three arms.

### Family B: a deferred call of `(*o).M(...)` in a method of a generic struct (7 sites)

`M` has a pointer receiver and is promoted from an embedded struct; the receiver of the deferred call is written
`(*o)`. The site has four such uses (two defers, a call in a goroutine, a method value); the smallest program shows
that one defer is enough. CS1503 (`cannot convert from 'method group' to 'System.Action'`), CS1620 and CS1615.
The form is the same on all four arms, so it is older than 1.26.11.1.

| Site | Form | Element type | Union tip | The set | 1.26.12.1 | 1.26.11.1 |
|---|---|---|---|---|---|---|
| GD2_any | `defer (*o).Note("deferred")` in `func (o *out[T]) run(v T)`, `out[T]` embeds `in`, `func (i *in) Note(s string)` | `any` | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 |
| GD2_fn | `defer (*o).Note("deferred")` in `func (o *out[T]) run(v T)`, `out[T]` embeds `in`, `func (i *in) Note(s string)` | `func() int` | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 |
| GD2_int | `defer (*o).Note("deferred")` in `func (o *out[T]) run(v T)`, `out[T]` embeds `in`, `func (i *in) Note(s string)` | `int` | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 |
| GD2_prow | `defer (*o).Note("deferred")` in `func (o *out[T]) run(v T)`, `out[T]` embeds `in`, `func (i *in) Note(s string)` | `*Row` | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 |
| GD2_row | `defer (*o).Note("deferred")` in `func (o *out[T]) run(v T)`, `out[T]` embeds `in`, `func (i *in) Note(s string)` | `struct{A int; B string}` | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 |
| GD2_sl | `defer (*o).Note("deferred")` in `func (o *out[T]) run(v T)`, `out[T]` embeds `in`, `func (i *in) Note(s string)` | `[]int` | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 |
| GD2_str | `defer (*o).Note("deferred")` in `func (o *out[T]) run(v T)`, `out[T]` embeds `in`, `func (i *in) Note(s string)` | `string` | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 | CS1503, CS1615, CS1620 |

```go
package main

import "fmt"

type in struct{ log []string }

func (i *in) Note(s string) { i.log = append(i.log, s) }

type out[T any] struct {
	in
	v T
}

func (o *out[T]) run(v T) {
	defer (*o).Note("deferred")
	o.v = v
}

func main() {
	o := &out[int]{}
	o.run(1)
	fmt.Println(o.log, o.v)
}
```

Go prints `[deferred] 1`.

1 CS1503, 1 CS1615 and 1 CS1620 at the union tip, on 1.26.12.1 and on 1.26.11.1.

### Family C: append on a slice type parameter (1 site and 1 hand form)

| Site | Form | Element type | Union tip | The set | 1.26.12.1 | 1.26.11.1 |
|---|---|---|---|---|---|---|
| BX1_sl | `append(s[:1], s[1:]...)` with `[S ~[][]int]` | `[]int` | CS1503 | CS1503 | CS1503 | CS1503 |
| by hand | `append(s)` with no values, `[S ~[]E, E any]` | n/a | CS1503 | CS1503 | CS1503 | CS1503 |

The site stops for the element type `[]int` alone; the same form with the 13 other element types prints Go's at
the union tip. CS1503, `cannot convert from 'S' to 'nint[]?'`.

```go
package main

import "fmt"

func f[S ~[][]int](s S) S { return append(s[:1], s[1:]...) }

func main() { fmt.Println(f([][]int{{1}, {2}, nil})) }
```

Go prints `[[1] [2] []]`.

1 CS1503 on the three arms. The hand form (`go vet` warns of an append with no values; the program is valid):

```go
package main

import "fmt"

func f[S ~[]E, E any](s S) S { return append(s) }

func main() { fmt.Println(f([]int{1, 2})) }
```

Go prints `[1 2]`.

1 CS1503 on the three arms, `cannot convert from 'S' to 'go.slice<byte>'`. On the set it is one of the errors of
a larger program.

### Family D: an untyped nil argument beside a type parameter (1 site and 1 hand form)

| Site | Form | Element type | Union tip | The set | 1.26.12.1 | 1.26.11.1 |
|---|---|---|---|---|---|---|
| AD2 | `defer note(h, 1<<40, nil)` and `go sig(h, 3000000000, nil, done)` for `note[T any](h *H, v T, p *T)` | n/a | CS0411 | CS0411 | CS0246, CS0411 | CS0246, CS0411 |
| by hand | `from(Path{"a"}, nil)` for `from[S ~[]E, E any](dst S, s []E)` | n/a | CS0411 | CS0411 | CS0411 | CS0411 |

In the site the nil stands for a `*T` whose `T` comes from an untyped constant, in a deferred call or a goroutine
(the plain call builds): CS0411, `The type arguments for method 'PointerExtensions.DerefOrNull<T>(ж<T>?)' cannot
be inferred`. In the hand form the nil stands for a `[]E` whose `E` comes from the other argument: CS0411 on the
function itself.

```go
package main

import "fmt"

type H struct{ out []string }

func note[T any](h *H, v T, p *T) { h.out = append(h.out, fmt.Sprintf("%T:%v", v, v)) }

func main() {
	h := &H{}
	func() {
		defer note(h, 1<<40, nil)
		note(h, "s", nil)
	}()
	fmt.Println(h.out)
}
```

Go prints `[string:s int:1099511627776]`.

Union tip 1 CS0411; 1.26.12.1 and 1.26.11.1 1 CS0246 and 1 CS0411.

```go
package main

import "fmt"

type Path []string

func from[S ~[]E, E any](dst S, s []E) S { return append(dst, s...) }

func main() { fmt.Println(from(Path{"a"}, nil), len(from(Path(nil), nil))) }
```

Go prints `[a] 0`.

2 CS0411 on the three arms; on the set the same two in a larger program.

### Family E: an exported generic function whose constraint names an unexported type (5 forms)

Found on 2026-12-27 while reading the cures of the set; it is in no site. The function is exported and its
constraint holds a type of the package that is not. C# refuses the public method: CS0703, `Inconsistent
accessibility: constraint type 'ISlice<main_package.pair<T>>' is less accessible than 'main_package.Pairs<S, T>(T)'`.
Measured in package main; a library was not measured. With the struct exported the function builds (measured for
`Pair[T]` in a larger program).

| Form (`pair[T]` and `item` are unexported structs) | Union tip | The set | 1.26.12.1 |
|---|---|---|---|
| `func Pairs[S ~[]pair[T], T any](x T) S` | CS0703 (2) | CS0703 (2) | CS0703 (2) |
| `func Items[S ~[]item](n int) S` | CS0703 (2) | CS0703 (2) | CS0703 (2) |
| `func Keyed[M ~map[string]item](n int) M` | CS0703 | CS0703 | CS0703 |
| `func Arr[A ~[2]item](n int) A` | CS0703 | CS0703 | CS0703 |
| `func ArrP[A ~[2]pair[T], T any](x T) A` | CS0703 | CS0703 | CS0703 |

One program holds the five; 7 CS0703 on the three arms. 1.26.11.1 stops the program earlier, at 2 CS1003 in the
literals, so the family is not read there.

```go
package main

import "fmt"

type pair[T any] struct {
	v T
	n int
}

type item struct{ n int }

func Pairs[S ~[]pair[T], T any](x T) S  { return S{{v: x}} }
func Items[S ~[]item](n int) S          { return S{{n}} }
func Keyed[M ~map[string]item](n int) M { return M{"k": {n}} }
func Arr[A ~[2]item](n int) A           { return A{{n}} }
func ArrP[A ~[2]pair[T], T any](x T) A  { return A{{v: x}} }

func main() {
	fmt.Println(Pairs[[]pair[int]](1), Items[[]item](2), Keyed[map[string]item](3), Arr[[2]item](4), ArrP[[2]pair[string]]("s"))
}
```

Go prints `[{1 0}] [{2}] map[k:{3}] [{4} {0}] [{s 0} { 0}]`.

### Family F: a documented refusal (1 site)

| Site | Form | Element type | Union tip | The set | 1.26.12.1 | 1.26.11.1 |
|---|---|---|---|---|---|---|
| EN1 | `p == nil` and `case nil:` on a value of a type parameter whose constraint is a union of a pointer, a slice, a map, a channel and a func type | n/a | refused, GO2CS2025 | refused, GO2CS2025 | refused, GO2CS2025 | CS0246, CS8761 |

`GO2CS2025` is on the Known issues page. It is in the list because the site stops; it needs no issue of its own.

## 3. No longer in the list

Nine sites of the 37 build and print Go's at the union tip. The set wrote the store into the map as a store
through a reference (CS0206, `A non ref-returning property or indexer may not be used as an out or ref value`);
the union tip writes `m["k"u8] = a.ΔCopy();`.

| Site | Form | Element type | Union tip | The set | 1.26.12.1 | 1.26.11.1 |
|---|---|---|---|---|---|---|
| HI3_any | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `any` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |
| HI3_cplx | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `complex128` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |
| HI3_f64 | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `float64` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |
| HI3_int | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `int` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |
| HI3_name | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `type Name string` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |
| HI3_prow | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `*Row` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |
| HI3_row | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `struct{A int; B string}` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |
| HI3_sl | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `[]int` | prints Go's | CS0206 | CS1003, CS1525 | CS1525 |
| HI3_str | `m["k"] = a` with `[A ~[2]E, M ~map[string]A, C ~chan A]` (`E` the element type), then a send and a struct that holds `a` | `string` | prints Go's | CS0206 | CS0206, CS1929, CS1950 | CS1525 |

One site printed another value on the set and prints Go's at the union tip (C1's cure `0da4470a89`):

| Site | Form | Element type | Union tip | The set | 1.26.12.1 | 1.26.11.1 |
|---|---|---|---|---|---|---|
| BH1_arr | `append(s, A{x, y}, A{}, A{1: y})` with `[S ~[]A, A ~[2]T, T any]` | `[2]int` | prints Go's | prints another value | CS1003 | CS1003 |

Two of the four hand forms of the verdict do not exist. `append(s, str...)` and `append(s, "lit"...)` with
`[S ~[]byte]` build and print Go's on the union tip, on 1.26.12.1 and on 1.26.11.1, each as a program of its own.
The CS1503 that the verdict gave them, `cannot convert from 'S' to 'go.slice<byte>'`, is the error of `append(s)`
with no values (family C), which stood in the same program.

## 4. What this record does not hold

- Forms that no site and no hand program had. The sites cover the issues of C1's set (114 to 127, 171, 172, J390 and
  `complex128(v)`), two at a time.
- Refusals and build errors that are on the Known issues page already, but for family F.
- The arms other than 1.26.11.1 use the published 1.26.12.1 packages for everything but the converter, golib and
  go2cs-gen, so a change of the union under `src/core` outside golib is not in these builds.
<!-- {% endraw %} -->
