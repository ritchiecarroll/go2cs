// Package mid sits between lib and main: it wraps, embeds and re-exports lib's generics.
package mid

import (
	"cmp"
	"fmt"

	"genx/lib"
)

type Rec struct {
	lib.Base
	Code int
}

type Level int

func (l Level) String() string { return fmt.Sprintf("level%d", int(l)) }

type IntBox = lib.Box[int]

type StrPair = lib.Pair[string, string]

type Keyed interface {
	comparable
	String() string
}

type Registry[T any] struct {
	lib.Box[T]
	Names []string
}

func NewRegistry[T any](v T, names ...string) *Registry[T] {
	return &Registry[T]{Box: *lib.NewBox(v), Names: names}
}

func (r *Registry[T]) Describe() string {
	return fmt.Sprint(r.Names, "=", r.Get(), " after ", len(r.History()))
}

type Queue[T any] struct {
	in, out lib.Stack[T]
}

func (q *Queue[T]) Push(v T) { q.in.Push(v) }
func (q *Queue[T]) Len() int { return q.in.Len() + q.out.Len() }
func (q *Queue[T]) Pop() (T, bool) {
	if q.out.Len() == 0 {
		for q.in.Len() > 0 {
			v, _ := q.in.Pop()
			q.out.Push(v)
		}
	}
	return q.out.Pop()
}

func Largest[T cmp.Ordered](first T, rest ...T) T { return lib.Max(first, rest...) }

func Strings[T lib.Stringer](xs ...T) []string {
	return lib.Map(xs, func(v T) string { return v.String() })
}

func Lift[T, U any](f func(T) U) func(lib.Opt[T]) lib.Opt[U] {
	return func(o lib.Opt[T]) lib.Opt[U] {
		v, err := o.Unwrap()
		if err != nil {
			return lib.None[U]()
		}
		return lib.Some(f(v))
	}
}

func PairUp[T any](xs ...T) []lib.Pair[T, T] {
	var out []lib.Pair[T, T]
	for i := 0; i+1 < len(xs); i += 2 {
		out = append(out, lib.PairOf(xs[i], xs[i+1]))
	}
	return out
}

func Drain[T any](src lib.Source[T]) (out []T) {
	for {
		v, ok := src.Next()
		if !ok {
			return
		}
		out = append(out, v)
	}
}

func Count[K Keyed](xs ...K) (string, int) {
	m := map[K]int{}
	order := ""
	for _, x := range xs {
		if m[x] == 0 {
			order += x.String() + ";"
		}
		m[x]++
	}
	return order, len(m)
}

func Both[T lib.Stringer, U lib.Labeled](t T, u U) string { return t.String() + "&" + u.Label() }

func Boxed[T any](v T, fs ...func(T) T) *lib.Box[T] {
	b := lib.NewBox(v)
	b.Update(fs...)
	return b
}

func NewQueue[T any](vs ...T) lib.Container[T] {
	q := &Queue[T]{}
	for _, v := range vs {
		q.Push(v)
	}
	return q
}

func Wrap[T any](v T) lib.Opt[lib.Pair[T, *lib.Box[T]]] {
	return lib.Some(lib.PairOf(v, lib.NewBox(v)))
}
