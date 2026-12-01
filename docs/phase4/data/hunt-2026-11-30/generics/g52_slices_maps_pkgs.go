package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sort"
)

type person struct {
	name string
	age  int
}

func main() {
	xs := []int{5, 2, 8, 1}
	slices.Sort(xs)
	i, found := slices.BinarySearch(xs, 5)
	fmt.Println(xs, i, found, slices.Index(xs, 8), slices.Contains(xs, 3), slices.Max(xs))
	people := []person{{"bo", 30}, {"al", 25}, {"cy", 30}}
	slices.SortStableFunc(people, func(a, b person) int { return cmp.Compare(b.age, a.age) })
	fmt.Println(people)
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	keys := slices.Collect(maps.Keys(m))
	sort.Strings(keys)
	fmt.Println(keys, slices.Sorted(maps.Values(m)))
	ys := slices.Clone(xs)
	ys[0] = 99
	fmt.Println(xs[0], ys[0], slices.Equal(xs, ys))
}
