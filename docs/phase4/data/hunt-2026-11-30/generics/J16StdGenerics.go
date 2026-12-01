package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type Pair[K cmp.Ordered, V any] struct {
	K K
	V V
}

func main() {
	ps := []Pair[string, int]{{"b", 2}, {"a", 1}, {"c", 0}}
	slices.SortFunc(ps, func(x, y Pair[string, int]) int { return cmp.Compare(x.K, y.K) })
	fmt.Println(ps)
	slices.SortStableFunc(ps, func(x, y Pair[string, int]) int { return cmp.Compare(x.V, y.V) })
	fmt.Println(ps)
	i := slices.IndexFunc(ps, func(p Pair[string, int]) bool { return p.K == "a" })
	fmt.Println(i, slices.Contains([]int{1, 2}, 2), slices.Max([]float64{1, 3, 2}))
	m := map[string]int{"z": 26, "a": 1}
	ks := slices.Sorted(maps.Keys(m))
	fmt.Println(ks, len(slices.Collect(maps.Values(m))))
}
