package main

import "fmt"

type Opt[T any] struct{ v T }

func (o Opt[T]) T() T { return o.v }

type Entry[Key comparable, Value any] struct {
	k Key
	v Value
}

func (e Entry[Key, Value]) Key() Key     { return e.k }
func (e Entry[Key, Value]) Value() Value { return e.v }

func mk[K comparable, V any](k K, v V) any {
	s := struct {
		K K
		V V
	}{k, v}
	return s
}

func pairs[K comparable, V any](m map[K]V) int {
	ps := make([]struct {
		K K
		V V
	}, 0, len(m))
	for k, v := range m {
		ps = append(ps, struct {
			K K
			V V
		}{k, v})
	}
	return len(ps)
}

func main() {
	type L[T any] struct{ v T }
	l := L[int]{v: 4}
	fmt.Println(l.v, Opt[int]{3}.T(), mk("k", 1), pairs(map[string]int{"a": 1}))
	e := Entry[string, int]{"a", 1}
	fmt.Println(e.Key(), e.Value())
}
