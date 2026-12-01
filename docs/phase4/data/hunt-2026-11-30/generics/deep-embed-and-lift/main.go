package main

import (
	"fmt"
	"sort"
)

// P6 C1: a generic embedded two levels down.
type Box[T any] struct{ Val T }

type Pair[K comparable, V any] struct {
	Box[V]
	Key K
}

type Named struct{ Pair[string, []int] }

type Mid[E any] struct{ Box[E] }

type Outer[E any] struct{ Mid[E] }

// P3 SF2: a method named like its receiver's type parameter.
type Entry[Key comparable, Value any] struct {
	k Key
	v Value
}

func (e Entry[Key, Value]) Key() Key     { return e.k }
func (e Entry[Key, Value]) Value() Value { return e.v }

// P3 SF1: an anonymous struct over a generic function's type parameters, fields named like them.
func entries[K comparable, V any](m map[K]V, less func(a, b K) bool) []struct {
	K K
	V V
} {
	out := make([]struct {
		K K
		V V
	}, 0, len(m))
	for k, v := range m {
		out = append(out, struct {
			K K
			V V
		}{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i].K, out[j].K) })
	return out
}

func main() {
	n := Named{Pair[string, []int]{Box[[]int]{[]int{1, 2}}, "k"}}
	n.Val = append(n.Val, 3)
	fmt.Println(n.Key, n.Val, n.Pair.Box.Val)

	o := Outer[float64]{Mid[float64]{Box[float64]{1.5}}}
	o.Val *= 2
	fmt.Println(o.Val)

	e := Entry[string, int]{"a", 1}
	fmt.Println(e.Key(), e.Value())

	for _, kv := range entries(map[string]int{"b": 2, "a": 1}, func(a, b string) bool { return a < b }) {
		fmt.Println(kv.K, kv.V)
	}
}
