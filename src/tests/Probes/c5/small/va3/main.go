package main

import "fmt"

var kept *[]int

func keep(p *[]int) { kept = p }

func main() {
	f := func(n ...int) func() []int {
		read := func() []int { return n }
		keep(&n)
		return read
	}
	r := f(1)
	*kept = append(*kept, 2)
	fmt.Println(r())
	g := func(n ...int) (*[]int, func() []int) { return &n, func() []int { return n } }
	p, q := g(1)
	*p = append(*p, 3)
	fmt.Println(q())
	h := func(n ...int) (*[]int, func() func() []int) {
		return &n, func() func() []int { return func() []int { return n } }
	}
	p, z := h(1)
	*p = append(*p, 4)
	fmt.Println(z()())
}
