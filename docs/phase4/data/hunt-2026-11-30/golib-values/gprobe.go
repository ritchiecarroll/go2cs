package main

import (
	"fmt"
	"math"
)

type K struct {
	a any
	n int
}

type F float64
type S struct{ f float64 }

func try(name string, f func() bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("types differ later", func() bool {
		a := [2]any{[]int{}, 1}
		b := [2]any{[]int{}, "x"}
		return a == b
	})
	try("data differ earlier", func() bool {
		a := [2]any{1, []int{}}
		b := [2]any{2, []int{}}
		return a == b
	})
	try("uncomparable first", func() bool {
		a := [2]any{[]int{}, 1}
		b := [2]any{[]int{}, 2}
		return a == b
	})
	try("three, types differ last", func() bool {
		a := [3]any{1, []int{}, 1}
		b := [3]any{1, []int{}, "x"}
		return a == b
	})
	try("struct fields", func() bool {
		a := struct{ x, y any }{[]int{}, 1}
		b := struct{ x, y any }{[]int{}, "x"}
		return a == b
	})
	nan := math.NaN()
	try("named float", func() bool { a := [1]F{F(nan)}; return a == a })
	try("struct float", func() bool { a := [1]S{{nan}}; return a == a })
	try("iface nan", func() bool { a := [1]any{nan}; return a == a })
	try("nested", func() bool { a := [1][1]float64{{nan}}; return a == a })
	m := map[[1]float64]int{}
	m[[1]float64{nan}] = 1
	m[[1]float64{nan}] = 2
	m[[1]float64{0}] = 3
	m[[1]float64{math.Copysign(0, -1)}] = 4
	fmt.Println(len(m), m[[1]float64{0}])
	mk := map[K]int{}
	try("map store", func() bool { mk[K{[]int{1}, 1}] = 1; return true })
	try("map empty lookup", func() bool { _, ok := mk[K{[]int{1}, 1}]; return ok })
	mk[K{1, 1}] = 1
	try("map lookup", func() bool { _, ok := mk[K{[]int{1}, 1}]; return ok })
	try("map delete", func() bool { delete(mk, K{func() {}, 1}); return true })
}
