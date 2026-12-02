package main

import "fmt"

// Go hashes a map key's dynamic value all the way down: a key that is unhashable only through a nested part (an
// array of interface values holding a func, a struct in an interface whose interface field holds a slice) panics
// with "hash of unhashable type", as a bare slice key does. Comparing two arrays of interface values that hold an
// uncomparable value panics with "comparing uncomparable type", a runtime error that recover catches. Hashable
// nested parts and comparable elements are the near misses.

type holder struct{ E any }

type pair struct {
	N int
	H holder
}

// Nine compared fields: a key past the eight one typed hash call takes.
type wide struct {
	A, B, C, D, E, F, G, H int
	X                      any
}

func try(what string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			_, isRuntime := r.(interface{ RuntimeError() })
			fmt.Printf("%s: panic %v (runtime error: %v)\n", what, r, isRuntime)
		}
	}()

	f()
	fmt.Printf("%s: no panic\n", what)
}

func main() {
	try("map[[1]any] key holding a func", func() {
		m := map[[1]any]int{}
		m[[1]any{func() {}}] = 1
	})
	try("map[[1]any] key holding a slice", func() {
		m := map[[2]any]int{}
		m[[2]any{1, []int{1}}] = 1
	})
	try("map[any] key: struct whose interface field holds a slice", func() {
		m := map[any]int{}
		m[holder{[]int{}}] = 1
	})
	try("map[any] key: nested struct, then a map", func() {
		m := map[any]int{}
		m[pair{1, holder{map[int]int{}}}] = 1
	})
	try("map[any] key: [1]any holding a slice", func() {
		m := map[any]int{}
		m[[1]any{[]int{}}] = 1
	})
	try("map[holder] key: its interface field holds a slice", func() {
		m := map[holder]int{}
		m[holder{[]int{}}] = 1
	})
	try("map[wide] key: its interface field holds a slice", func() {
		m := map[wide]int{{A: 1}: 1}
		m[wide{X: []int{1}}] = 2
	})
	try("lookup: map[[1]any] with an entry, key holding a func", func() {
		m := map[[1]any]int{{1}: 1}
		_ = m[[1]any{func() {}}]
	})
	try("compare [1]any holding slices", func() {
		a, b := [1]any{[]int{1}}, [1]any{[]int{1}}
		fmt.Println(a == b)
	})
	try("compare [2]any, second element a map", func() {
		a, b := [2]any{1, map[int]int{}}, [2]any{1, map[int]int{}}
		fmt.Println(a == b)
	})

	// Near misses.
	try("map[[2]any] hashable parts", func() {
		m := map[[2]any]int{}
		m[[2]any{1, "x"}] = 1
		m[[2]any{1, "x"}] = 2
		fmt.Println(len(m), m[[2]any{1, "x"}])
	})
	try("map[any] struct with a hashable interface field", func() {
		m := map[any]int{}
		m[holder{42}] = 1
		m[pair{1, holder{"x"}}] = 2
		fmt.Println(len(m), m[holder{42}])
	})
	try("compare [2]any comparable", func() {
		fmt.Println([2]any{1, "x"} == [2]any{1, "x"}, [1]any{[]int(nil)} == [1]any{1})
	})
}
