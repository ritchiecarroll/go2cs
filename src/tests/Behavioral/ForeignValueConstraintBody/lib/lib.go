// Package lib has generics whose bodies name their type parameter: in a func literal, a map key and an empty slice.
package lib

import "strings"

type Stringer interface{ String() string }

// Keyed also asks for ==.
type Keyed interface {
	comparable
	String() string
}

func Map[A, B any](xs []A, f func(A) B) []B {
	out := make([]B, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func index[E comparable](xs []E, v E) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return -1
}

func Strings[T Stringer](xs ...T) []string {
	return Map(xs, func(v T) string { return v.String() })
}

func Longest[T Stringer](xs []T) string {
	longer := func(a, b T) T {
		if len(a.String()) >= len(b.String()) {
			return a
		}
		return b
	}
	best := xs[0]
	for _, x := range xs[1:] {
		best = longer(best, x)
	}
	return best.String()
}

func Count[K Keyed](xs ...K) int {
	seen := map[K]bool{}
	n := 0
	for _, x := range xs {
		if !seen[x] && x.String() != "" {
			n++
		}
		seen[x] = true
	}
	return n
}

func Most[K Keyed](xs []K) (string, int) {
	counts := make(map[K]int)
	var best K2
	for _, x := range xs {
		counts[x]++
		if counts[x] > best.n {
			best = K2{x.String(), counts[x]}
		}
	}
	return best.name, best.n
}

type K2 struct {
	name string
	n    int
}

func Distinct[K Keyed](xs []K) string {
	out := make([]K, 0, len(xs))
	for _, x := range xs {
		if index(out, x) < 0 {
			out = append(out, x)
		}
	}
	var names []string
	for _, x := range out {
		names = append(names, x.String())
	}
	return strings.Join(names, ",")
}

func Last[K Keyed](xs ...K) K {
	var kept []K
	for _, x := range xs {
		if x.String() != "" {
			kept = append(kept, x)
		}
	}
	return kept[len(kept)-1]
}

// Spelled writes the type argument of the functions it hands T to.
func Spelled[T Stringer](xs []T) string {
	return Longest[T](xs) + strings.Join(Strings[T](xs[0]), ",")
}

// Equaler names the type parameter it constrains.
type Equaler[T any] interface{ Equal(T) bool }

func IndexEqual[T Equaler[T]](xs []T, v T) int {
	for i := range xs {
		if xs[i].Equal(v) {
			return i
		}
	}
	return -1
}

type ID int

func (i ID) Equal(o ID) bool { return i%10 == o%10 }

func (i ID) String() string { return "id" + strings.Repeat("+", int(i)) }

type Reading float64

func (r Reading) String() string { return "reading" }

type Point struct{ X, Y int }

func (p Point) String() string { return strings.Repeat("x", p.X) + strings.Repeat("y", p.Y) }

type Namer func() string

func (n Namer) String() string { return n() }

type Marks []int

func (m Marks) String() string { return strings.Repeat("m", len(m)) }

type Pipe[T any] func(T) T

func (p Pipe[T]) String() string {
	var zero T
	_ = p(zero)
	return "pipe"
}
