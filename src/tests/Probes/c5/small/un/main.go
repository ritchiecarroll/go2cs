package main

import "fmt"

func redefined(vals ...int) {
	add := func(n int) int { p := &vals; *p = append(*p, n); return len(*p) }
	add(7)
	vals, size := vals[1:], add(8)
	add(9)
	fmt.Println("redefined", vals, size)
}

func main() {
	redefined(1, 2)
	func(vals ...string) {
		add := func(s string) int { p := &vals; *p = append(*p, s); return len(*p) }
		vals, a, b := vals[:1], add("b"), add("c")
		fmt.Println(vals, a, b, add("d"), vals)
	}("a")
}
