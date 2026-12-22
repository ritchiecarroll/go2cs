package main

import (
	"fmt"

	"ExplicitConstraintInstantiation/lib"
)

type steps struct{ by int }

func (s *steps) Move(i item) item { i.s += fmt.Sprint(s.by); return i }
func (s *steps) Len() int         { return s.by }

type mover[T any] interface{ Move(T) T }

// walkAll reaches M only inside []M, and M's constraint names the other type parameter.
func walkAll[T any, M mover[T]](ms []M, v T) T {
	for _, m := range ms {
		v = m.Move(v)
	}
	return v
}

// count reaches T only inside []T, under a constraint written in place.
func count[T interface{ Len() int }](xs []T) (n int) {
	for _, x := range xs {
		n += x.Len()
	}
	return
}

// widened passes a slice of pointers where only the slice names the constrained type parameter: here and in
// another package, inferred and written, and as nil.
func widened() {
	ms := []*steps{{1}, {2}}
	fmt.Println(walkAll(ms, item{"a"}), lib.WalkAll(ms, item{"b"}), count(ms), lib.Count(ms))
	fmt.Println(walkAll[item, *steps](ms, item{"c"}), lib.WalkAll[item, *steps](ms, item{"d"}), count[*steps](ms), lib.Count[*steps](ms))
	fmt.Println(walkAll[item, *steps](nil, item{"e"}), lib.WalkAll[item, *steps](nil, item{"f"}), count[*steps](nil), lib.Count[*steps](nil))
}
