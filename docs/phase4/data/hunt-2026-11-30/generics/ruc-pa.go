package main

import "fmt"

type Flag bool

func And[T ~bool](a, b T) T { return a && b }

func Or[T ~bool](a, b T) T { return a || b }

func If[T ~bool](a T) string {
	if a {
		return "yes"
	}
	return "no"
}

func Yes[T ~bool]() T { return true }

func Plain[T ~bool](a T) bool { return bool(a) }

func From[T ~bool](b bool) T { return T(b) }

func IsTrue[T ~bool](a T) bool { return a == true }

func Zero[T ~bool]() T {
	var z T
	return z
}

func Sw[T ~bool](a T) string {
	switch a {
	case true:
		return "t"
	}
	return "f"
}

func Count[T ~bool](xs []T) int {
	n := 0
	for _, x := range xs {
		if x {
			n++
		}
	}
	return n
}

// a mixed set: the only shared operations are == and !=, and use as a map key
func Key[T bool | int64 | string](m map[T]int, k T) int { return m[k] }

func Dedup[T bool | int64](xs []T) []T {
	seen := map[T]bool{}
	var out []T
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

type Set[T bool | string] struct{ m map[T]struct{} }

func (s *Set[T]) Add(x T) {
	if s.m == nil {
		s.m = map[T]struct{}{}
	}
	s.m[x] = struct{}{}
}

func (s *Set[T]) Has(x T) bool { _, ok := s.m[x]; return ok }

type Pair[T bool | int64] struct{ a, b T }

func (p Pair[T]) Same() bool { return p.a == p.b }

func PairEq[T bool | int64](p, q Pair[T]) bool { return p == q }

func main() {
	fmt.Println(And(true, false), Or(Flag(false), Flag(true)), If(Flag(true)), If(false))
	fmt.Println(Yes[bool](), Yes[Flag](), Plain(Flag(true)), From[Flag](true), IsTrue(Flag(true)), Zero[Flag]())
	fmt.Println(Sw(true), Sw(Flag(false)), Count([]Flag{true, false, true}))
	fmt.Println(Key(map[bool]int{true: 4}, true), Key(map[string]int{"a": 2}, "a"), Dedup([]bool{true, true, false}), Dedup([]int64{3, 3}))
	var s Set[bool]
	s.Add(true)
	fmt.Println(s.Has(true), s.Has(false))
	fmt.Println(Pair[bool]{true, true}.Same(), PairEq(Pair[int64]{1, 2}, Pair[int64]{1, 2}), PairEq(Pair[bool]{true, false}, Pair[bool]{true, true}))
}
