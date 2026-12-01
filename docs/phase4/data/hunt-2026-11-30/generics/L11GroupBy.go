package main

import (
	"fmt"
	"sort"
)

func Group[K comparable, V any](xs []V, key func(V) K) map[K][]V {
	m := make(map[K][]V)
	for _, x := range xs {
		k := key(x)
		m[k] = append(m[k], x)
	}
	return m
}

func main() {
	g := Group([]string{"ant", "bee", "ape", "cat", "bat"}, func(s string) byte { return s[0] })
	var ks []int
	for k := range g {
		ks = append(ks, int(k))
	}
	sort.Ints(ks)
	for _, k := range ks {
		fmt.Print(string(rune(k)), g[byte(k)], " ")
	}
	fmt.Println()
	h := Group([]int{1, 2, 3, 4, 5}, func(i int) bool { return i%2 == 0 })
	fmt.Println(h[true], h[false], len(h))
}
