// A pointer to an unnamed struct over a type parameter: made, asserted, passed on, compared and printed across
// generic functions, methods and files of one program that has no array among its type arguments.
package main

import (
	"fmt"

	"P45C/lib"
)

type name string

type pt struct{ x, y int }

type base struct{ id int }

type holder[T any] struct{ P *struct{ X T } }

func mk[T any](v T) any          { return &struct{ X T }{v} }
func mkTyped[E any](v E) *struct{ X E } { return &struct{ X E }{v} }
func ask[T any](a any) bool      { _, ok := a.(*struct{ X T }); return ok }
func get[U any](a any) *struct{ X U } {
	p, _ := a.(*struct{ X U })
	return p
}
func read[T any](p *struct{ X T }) T { return p.X }
func set[T any](a any, v T) bool {
	p, ok := a.(*struct{ X T })
	if ok {
		*p = struct{ X T }{v}
	}
	return ok
}
func same[T comparable](a any, v T) bool {
	p, ok := a.(*struct{ X T })
	return ok && *p == struct{ X T }{v}
}

// shapes with a tag, an embedded type, a nested struct, a func, a map, a channel, two parameters used twice
func mkTag[T any](v T) any  { return &struct{ X T `k:"v"` }{v} }
func askTag[T any](a any) bool { _, ok := a.(*struct{ X T `k:"v"` }); return ok }
func mkEmb[T any](v T) any  { return &struct { base; X T }{base{1}, v} }
func askEmb[T any](a any) int {
	if p, ok := a.(*struct { base; X T }); ok {
		return p.id
	}
	return -1
}
func mkIn[T any](v T) any {
	p := &struct{ In struct{ Y T } }{}
	p.In.Y = v
	return p
}
func askIn[E any](a any) (E, bool) {
	p, ok := a.(*struct{ In struct{ Y E } })
	if !ok {
		var z E
		return z, false
	}
	return p.In.Y, true
}
func mkFn[A, B any](f func(A) B, m map[string]A) any {
	return &struct { F func(A) B; M map[string]A; C chan B }{f, m, nil}
}
func askFn[P, Q any](a any, k string) (Q, bool) {
	p, ok := a.(*struct { F func(P) Q; M map[string]P; C chan Q })
	if !ok {
		var z Q
		return z, false
	}
	return p.F(p.M[k]), true
}
func mkTwice[T any](a, b T) any { return &struct{ A, B T; L []T }{a, b, []T{a, b}} }
func askTwice[T any](x any) int {
	switch p := x.(type) {
	case *struct{ A, B T; L []T }:
		return len(p.L)
	case *struct{ X T }:
		return 10
	case nil:
		return -2
	}
	return -1
}

type bag[T any] struct{ items []any }

func (b *bag[T]) put(v T)  { b.items = append(b.items, &struct{ X T }{v}) }
func (b bag[T]) count() (n int) {
	for _, it := range b.items {
		if _, ok := it.(*struct{ X T }); ok {
			n++
		}
	}
	return
}

func all[T any](as []any) (out []T) {
	for _, a := range as {
		func() {
			if p, ok := a.(*struct{ X T }); ok {
				out = append(out, p.X)
			}
		}()
	}
	return
}

// grow asserts at T, and makes and asserts at []T through the other functions.
func grow[T any](a any) string {
	_, ok := a.(*struct{ X T })
	return fmt.Sprint(ok, ask[[]T](mk([]T{})), ask[T](mk([]T{})), get[[]T](mk([]T{})) != nil)
}

func main() {
	// 1: the type arguments
	var nilAny any
	var typedNil *struct{ X int }
	fmt.Println(1, ask[int](mk(1)), ask[name](mk(name("n"))), ask[string](mk(name("n"))), ask[pt](mk(pt{1, 2})), ask[*pt](mk(&pt{})), ask[struct{ Y int }](mk(struct{ Y int }{1})),
		ask[error](mk[error](nil)), ask[any](mk[error](nil)), ask[func()](mk(func() {})), ask[int](nilAny), ask[int](typedNil), get[int](typedNil) == nil, ask[int](mkTyped(2)), ask[int8](mkTyped(2)))

	// 2: the value passes on
	a := mk(7)
	p := get[int](a)
	p.X++
	q := mkTyped("s")
	h := holder[int]{p}
	var viaHolder any = h.P
	fmt.Println(2, read(p), read(get[int](a)), read(q), read(get[string](q)), set(a, 20), set(a, "no"), p.X, same(a, 20), same(a, 21), same[string](a, ""), get[int](a) == p, ask[int](viaHolder), h.P.X, ask[int](holder[int]{}.P))

	// 3: the shapes
	f, okF := askFn[int, string](mkFn(func(i int) string { return fmt.Sprint("f", i) }, map[string]int{"k": 4}), "k")
	_, okF2 := askFn[string, int](mkFn(func(i int) string { return "" }, map[string]int{}), "k")
	n, okN := askIn[int](mkIn(3))
	_, okN2 := askIn[int](mkIn("3"))
	fmt.Println(7, n, okN, okN2)
	fmt.Println(3, askTag[int](mkTag(1)), ask[int](mkTag(1)), askTag[int](mk(1)), askEmb[int](mkEmb(1)), askEmb[string](mkEmb(1)), f, okF, okF2,
		askTwice[int](mkTwice(1, 2)), askTwice[int](mk(1)), askTwice[int](mk("s")), askTwice[int](nil), askTwice[string](mkTwice(1, 2)))

	// 4: methods, a closure, a slice of values, the recursion
	var b bag[int]
	b.put(1)
	b.put(2)
	b.items = append(b.items, mk("s"), mk(3), mkTyped(4), 5)
	fmt.Println(4, b.count(), bag[string]{b.items}.count(), all[int](b.items), all[string](b.items), grow[int](mk(1)), grow[string](mk(1)))

	// 5: printing, equality, map keys
	m := map[any]string{a: "a", q: "q"}
	fmt.Println(5, fmt.Sprintf("%T %T %v %+v", a, q, *p, *q), m[p], m[get[string](q)], m[mk(7)], a == any(p), any(q) == mk("s"), *q == *mkTyped("s"))

	// 6: another package: an unconstrained pair, a pair under basic types, one function that does both
	v, okB := lib.AskB[int](lib.MakeB(6))
	_, okB2 := lib.AskB[string](lib.MakeB(6))
	fmt.Println(6, lib.Ask[int](lib.Make(1)), lib.Ask[string](lib.Make(1)), v, okB, okB2, lib.Both(1), lib.Both("s"), lib.Ask[int](mk(1)))
}
