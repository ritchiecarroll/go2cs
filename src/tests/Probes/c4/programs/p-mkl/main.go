package main

import "fmt"

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

type key struct{ v any }

func main() {
	n := -1
	big := int64(1) << 62
	x := []int{1, 2, 3}
	try("make len", func() { _ = make([]int, n) })
	try("make cap", func() { _ = make([]int, 0, n) })
	try("make big", func() { _ = make([]int, big) })
	try("make chan", func() { _ = make(chan int, n) })
	try("slice3", func() { _ = x[0:1:n] })
	try("map key", func() { m := map[any]int{}; m[[]int{1}] = 1 })
	try("map key struct", func() { m := map[any]int{}; m[key{[]int{1}}] = 1 })
	try("compare", func() { var a, b any = []int{1}, []int{1}; fmt.Println(a == b) })
	try("compare struct", func() { var a, b any = key{[]int{1}}, key{[]int{1}}; fmt.Println(a == b) })
	try("to array", func() { _ = [4]int(x) })
}
