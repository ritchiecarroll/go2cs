package lib

import "fmt"

// Lesser is a self-referring constraint.
type Lesser[T any] interface{ Less(T) bool }

// Num adds and has a zero.
type Num[T any] interface {
	Add(T) T
	Zero() T
	fmt.Stringer
}

// Sorter names T in its methods alone.
type Sorter[T Lesser[T]] struct{ Desc bool }

func (s Sorter[T]) Sort(xs []T) []T {
	out := append([]T(nil), xs...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Less(out[j-1]) != s.Desc; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func (s *Sorter[T]) Max(a, b T) T {
	s.Desc = !s.Desc
	if a.Less(b) {
		return b
	}
	return a
}

// Sum has no field at all.
type Sum[T Num[T]] struct{}

func (Sum[T]) All(xs ...T) T {
	var t T
	t = t.Zero()
	for _, x := range xs {
		t = t.Add(x)
	}
	return t
}

func (Sum[T]) Text(x T) string { return "<" + x.String() + ">" }

func NewSorter[T Lesser[T]](desc bool) *Sorter[T] { return &Sorter[T]{Desc: desc} }

func SortWith[T Lesser[T]](s Sorter[T], xs ...T) []T { return s.Sort(xs) }

// Sorting is an interface over T that the sorter meets.
type Sorting[T any] interface{ Sort([]T) []T }

func Use[T any](s Sorting[T], xs []T) T { return s.Sort(xs)[0] }

type Named[T Lesser[T]] struct {
	Sorter[T]
	Name string
}
