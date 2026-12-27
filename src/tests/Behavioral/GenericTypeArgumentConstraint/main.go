// A generic type that a generic function instantiates at its own type parameters and gives as a type argument, where the
// constraint has methods. No conversion to the constraint is written anywhere, so the type argument itself records it.
package main

import "fmt"

type Value interface{ Len() int }

type Text struct{}

func (Text) Len() int { return 4 }

// An unnamed constraint, a named one and a generic one.

type Node[V Value] struct{ v V }

func (n Node[V]) Length() int { return n.v.Len() + 1 }

type Lengther interface{ Length() int }

func unnamed[V interface{ Length() int }]() int {
	var v V
	return v.Length()
}

func named[V Lengther](v V) int { return v.Length() }

func one[V Value]() (int, int) { return unnamed[Node[V]](), named(Node[V]{}) }

// A generic constraint with a type term, met at the type's second parameter.

type list[E any] interface {
	~[]E
	Equal(x, y E) bool
}

type sets[E comparable, T []E] []T

func (sets[E, T]) Equal(a, b T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func common[E any, L list[E]](x, y L) L {
	var z L
	for _, a := range x {
		for _, b := range y {
			if x.Equal(a, b) {
				z = append(z, a)
			}
		}
	}
	return z
}

func commonSets[E comparable](x, y [][]E) [][]E {
	return common[[]E, sets[E, []E]](sets[E, []E](x), sets[E, []E](y))
}

// A generic constraint over something made of the parameter.

type source[T any] interface{ Next() T }

type pages[T any] struct{ size int }

func (p pages[T]) Next() []T { return make([]T, p.size) }

func pull[T any, S source[T]](s S) T { return s.Next() }

func page[T any](n int) []T { return pull[[]T](pages[T]{n}) }

// A type argument of a generic type, and an argument that is composed itself.

type holder[T any, S source[T]] struct{ s S }

func (h holder[T, S]) take() T { return h.s.Next() }

func held[T any](n int) []T { return holder[[]T, pages[T]]{pages[T]{n}}.take() }

func deep[T any](n int) [][]T { return pull[[][]T](pages[[]T]{n}) }

func main() {
	fmt.Println(one[Text]())
	fmt.Println(commonSets([][]int{{1}, {2, 3}}, [][]int{{2, 3}, {4}}), commonSets([][]string{{"a"}}, nil))
	fmt.Println(page[int](2), page[string](1), held[bool](3), deep[int](2))
}
