package lib

import "fmt"

// Number is a constraint with terms, which a C# type parameter states as constraints of its own.
type Number interface{ ~int | ~float64 }

// Acc has the constraint on its own type parameter.
type Acc[T Number] interface {
	Add(T) Acc[T]
	Sum() T
}

type Running[T Number] struct{ total T }

func (r *Running[T]) Add(v T) Acc[T] { r.total += v; return r }
func (r *Running[T]) Sum() T         { return r.total }

func Fold[T Number, A Acc[T]](a A, vs ...T) T {
	var acc Acc[T] = a
	for _, v := range vs {
		acc = acc.Add(v)
	}
	return acc.Sum()
}

// Num is generic under the constraint too, and stands in another interface's argument.
type Num[T Number] struct{ V T }

func (n Num[T]) String() string { return fmt.Sprint("num ", n.V) }

// Keyed has a constraint with a method and one with terms, and Table has them the other way round.
type Keyed[K fmt.Stringer, V Number] interface {
	Put(K, V) int
	Key() K
}

type Table[V Number, K fmt.Stringer] struct {
	keys []K
	sum  V
}

func (t *Table[V, K]) Put(k K, v V) int { t.keys = append(t.keys, k); t.sum += v; return len(t.keys) }
func (t *Table[V, K]) Key() K           { return t.keys[len(t.keys)-1] }
func (t *Table[V, K]) Total() V         { return t.sum }

func Fill[K fmt.Stringer, V Number, M Keyed[K, V]](m M, k K, v V) (int, K) {
	m.Put(k, v)
	return m.Put(k, v), m.Key()
}

type Each[E Number] interface{ Each([]E, func(E)) }

type Walker[E Number] struct{ N int }

func (w *Walker[E]) Each(es []E, f func(E)) {
	for _, e := range es {
		w.N++
		f(e)
	}
}

func Total[E Number, W Each[E]](w W, es ...E) (sum E) {
	w.Each(es, func(e E) { sum += e })
	return
}
