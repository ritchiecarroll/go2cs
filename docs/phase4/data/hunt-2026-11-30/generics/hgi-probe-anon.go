package main

import (
	"fmt"
	"sort"
)

func sortedKeys[K ~string, V any](m map[K]V) []K {
	type entry struct {
		key K
		val V
	}
	es := make([]entry, 0, len(m))
	for k, v := range m {
		es = append(es, entry{k, v})
	}
	sort.Slice(es, func(i, j int) bool { return es[i].key < es[j].key })
	out := make([]K, 0, len(es))
	for _, e := range es {
		out = append(out, e.key)
	}
	return out
}

func pairs[K comparable, V any](m map[K]V) int {
	ps := make([]struct {
		key K
		val V
	}, 0, len(m))
	for k, v := range m {
		ps = append(ps, struct {
			key K
			val V
		}{k, v})
	}
	var one struct {
		key K
		val V
	}
	one.key = ps[0].key
	ps[0] = struct {
		key K
		val V
	}{key: one.key}
	return len(ps)
}

func first[T any](xs []T) T {
	r := []struct{ v T }{{xs[0]}}
	return r[0].v
}

func main() {
	fmt.Println(sortedKeys(map[string]int{"b": 1, "a": 2}), pairs(map[string]int{"a": 1}), first([]int{7}))
}
