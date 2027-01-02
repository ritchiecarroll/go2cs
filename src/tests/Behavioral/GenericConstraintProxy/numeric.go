// A pointer to a generic type under an interface whose own type parameters have constraints that not every type meets.
package main

import (
	"fmt"

	"GenericConstraintProxy/lib"
)

type sum[T lib.Number] struct{ total T }

func (r *sum[T]) Add(v T) lib.Acc[T]           { r.total += v; return r }
func (r *sum[T]) Sum() T                       { return r.total }
func (r *sum[T]) Put(v T) T                    { r.total += v; return r.total }
func (r *sum[T]) Take(n lib.Num[T]) lib.Num[T] { r.total += n.V; return lib.Num[T]{V: r.total} }

type label string

func (l label) String() string { return "label " + string(l) }

type adder[T lib.Number] interface{ Put(T) T }

func twice[T lib.Number, A adder[T]](a A, v T) (A, T) { a.Put(v); return a, a.Put(v) }

type taker[T lib.Number] interface{ Take(lib.Num[T]) lib.Num[T] }

func take[T lib.Number, A taker[T]](a A, n lib.Num[T]) string { a.Take(n); return a.Take(n).String() }

// tagged settles one parameter of Keyed with a generic type of its own parameter.
type tagged[T lib.Number] struct{ last lib.Num[T] }

func (t *tagged[T]) Put(k lib.Num[T], v T) int { k.V += v; t.last = k; return 1 }
func (t *tagged[T]) Key() lib.Num[T]           { return t.last }

// stocker has one parameter with a constraint and one without, so lib.Table and tagged meet it in their proxies. lib.Fill's Keyed has a
// constraint with a method, and a witness of each calls its methods.
type stocker[K any, V lib.Number] interface {
	Put(K, V) int
	Key() K
}

func stock[K any, V lib.Number, M stocker[K, V]](m M, k K, v V) (int, K) {
	m.Put(k, v)
	return m.Put(k, v), m.Key()
}

func inside[T lib.Number](v T) T {
	a, t := twice(&sum[T]{}, v)
	return a.total + t + lib.Fold(&lib.Running[T]{}, v, v) + lib.Fold(&sum[T]{}, v)
}

func numeric() {
	fmt.Println(lib.Fold(&lib.Running[int]{}, 1, 1, 1), lib.Fold(&lib.Running[float64]{}, 1.5, 1))
	fmt.Println(lib.Fold(&sum[int]{}, 1, 1, 1), lib.Fold(&sum[float64]{}, 1.5, 1))
	t := &lib.Table[int, label]{}
	fmt.Println(lib.Fill(t, "a", 4))
	fmt.Println(t.Total())
	fmt.Println(lib.Fill(&lib.Table[float64, lib.Num[int]]{}, lib.Num[int]{V: 3}, 4))
	fmt.Println(lib.Fill(&tagged[int]{}, lib.Num[int]{V: 3}, 4))
	u := &lib.Table[float64, label]{}
	fmt.Println(stock(u, "b", 2))
	fmt.Println(u.Total())
	fmt.Println(stock(&tagged[float64]{}, lib.Num[float64]{V: 3}, .5))
	w := &lib.Walker[float64]{}
	fmt.Println(lib.Total(w, 1.5, 2), w.N)
	o := &sum[int]{}
	p, n := twice(o, 5)
	fmt.Println(p == o, n, o.total)
	fmt.Println(take(o, lib.Num[int]{V: 2}), take(&sum[float64]{}, lib.Num[float64]{V: .5}))
	fmt.Println(inside(3), inside(.5))
}
