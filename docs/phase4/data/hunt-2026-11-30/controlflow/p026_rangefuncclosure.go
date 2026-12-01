package main

import (
	"fmt"
	"maps"
	"slices"
)

func seq(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	var fs []func() int
	for v := range seq(3) {
		fs = append(fs, func() int { return v * 10 })
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	var ps []*int
	for i := range 3 {
		ps = append(ps, &i)
	}
	for _, p := range ps {
		fmt.Print(*p, " ")
	}
	fmt.Println()
	m := map[string]int{"x": 1, "y": 2, "z": 3}
	keys := slices.Sorted(maps.Keys(m))
	fmt.Println(keys)
	for i, v := range slices.Backward([]string{"a", "b", "c"}) {
		fmt.Print(i, v, " ")
	}
	fmt.Println()
	total := 0
	for v := range seq(100) {
		if v%2 == 1 {
			continue
		}
		if v > 10 {
			break
		}
		defer func() { total += v }()
	}
	fmt.Println("total before return", total)
	// nested range-func with labels
	count := 0
L:
	for a := range seq(4) {
		for b := range seq(4) {
			if b > a {
				continue L
			}
			if a == 3 {
				break L
			}
			count++
		}
	}
	fmt.Println("count", count)
}
