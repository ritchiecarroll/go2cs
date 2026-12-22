// Generic types and aliasing functions over a method constraint, instantiated with a pointer: the constraint is written in
// place (here and in another package), generic over the element, or another package's.
package main

import (
	"fmt"

	"WitnessConstraintForms/lib"
)

type sized struct{ n int }

func (s *sized) Len() int { return s.n }

type word string

func (w word) Len() int { return len(w) }

type row[T interface{ Len() int }] struct{ items []T }

func (r *row[T]) total() (n int) {
	for _, item := range r.items {
		n += item.Len()
	}
	return n
}

type again[T interface{ Len() int }] struct{ one T }

func (a again[T]) Len() int { return a.one.Len() }

type steps[T any, M interface{ Move(T) T }] struct {
	m M
	v T
}

func (s *steps[T, M]) step() T {
	s.v = s.m.Move(s.v)
	return s.v
}

type up struct{ by int }

func (u *up) Move(n int) int { u.by++; return n + u.by }

func grow[T interface{ Len() int }](xs []T, x T) []T {
	xs[0] = x
	return append(xs, x)
}

func main() {
	fmt.Println((&row[*sized]{[]*sized{{1}, {2}}}).total(), (&row[word]{[]word{"a", "bcd"}}).total())
	fmt.Println(again[*sized]{&sized{7}}.Len(), again[word]{"xy"}.Len())
	fmt.Println((&lib.Row[*sized]{Items: []*sized{{1}, {2}}}).Total(), (&lib.Row[word]{Items: []word{"a", "bcd"}}).Total())
	fmt.Println(lib.Again[*sized]{One: &sized{7}}.Len(), lib.Again[word]{One: "xy"}.Len())
	s := &steps[int, *up]{&up{1}, 10}
	fmt.Println(s.step(), s.step(), s.m.by)
	xs := []*sized{{1}, {2}}
	ys := grow(xs, &sized{5})
	fmt.Println(xs[0].n, len(ys))
	ys = lib.Grow(xs, &sized{6})
	fmt.Println(xs[0].n, len(ys))
	genericElements()
	foreignConstraint()
}
