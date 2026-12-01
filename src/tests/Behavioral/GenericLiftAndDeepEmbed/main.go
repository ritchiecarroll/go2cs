// GenericLiftAndDeepEmbed guards three generic shapes that did not build:
//
//   - a generic struct embedded TWO levels down (`Named{ Pair[string, []int] }` with `Pair[K, V]{ Box[V] }`): the
//     promoted members of Box were written over Box's own `T`, out of scope in Named (CS0246);
//   - an anonymous struct over a generic function's type parameters whose fields are named like them
//     (`struct{ K K; V V }`): the lifted `entries_R0<K, V>` declared `K` twice (CS0102), and the field kept its
//     Go name where it was read through an instantiated copy of the struct;
//   - the same anonymous struct written at a second site in the function (`make`, the composite literal): the
//     reused lift lost its type arguments (`new slice<entries_R0>`, CS0305).
//
// A method named like its receiver's type parameter (`func (e Entry[Key, Value]) Key() Key`) builds today and is
// the near miss, with a one-level embed and a generic outer type.
package main

import (
	"fmt"
	"sort"
)

type Box[T any] struct{ Val T }

type Pair[K comparable, V any] struct {
	Box[V]
	Key K
}

// Named promotes Box's Val through Pair, two levels down.
type Named struct{ Pair[string, []int] }

type Mid[E any] struct{ Box[E] }

// Outer is generic and promotes Val through Mid.
type Outer[E any] struct{ Mid[E] }

// Near miss: one level down.
type Single struct{ Box[float64] }

type Entry[Key comparable, Value any] struct {
	k Key
	v Value
}

func (e Entry[Key, Value]) Key() Key     { return e.k }
func (e Entry[Key, Value]) Value() Value { return e.v }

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
	fmt.Println(o.Val, o.Mid.Val)

	s := Single{Box[float64]{0.25}}
	fmt.Println(s.Val)

	e := Entry[string, int]{"a", 1}
	fmt.Println(e.Key(), e.Value())

	for _, kv := range entries(map[string]int{"b": 2, "a": 1, "c": 3}, func(a, b string) bool { return a < b }) {
		fmt.Println(kv.K, kv.V)
	}

}
