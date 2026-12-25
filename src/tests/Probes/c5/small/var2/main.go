package main

import "fmt"

func decl(vals ...int) {
	see := func() int { return vals[0] }
	vals, q := []int{5}, see()
	fmt.Println("decl", vals, q, see())
}

func declAddr(vals ...int) {
	p := &vals
	*p = append(*p, 9)
	fmt.Println("declAddr", vals)
}

func main() {
	decl(1, 2)
	declAddr(4)
	a := func(vals ...int) {
		see := func() int { return vals[0] }
		vals, q := []int{5}, see()
		fmt.Println("lit", vals, q, see())
	}
	a(1, 2)
	func(vals ...int) {
		see := func() int { return vals[0] }
		vals, q := []int{5}, see()
		fmt.Println("iife", vals, q, see())
	}(1, 2)
	b := func(vals ...int) {
		p := &vals
		*p = append(*p, 9)
		fmt.Println("litAddr", vals)
	}
	b(3)
	c := func(n int, vals ...string) {
		add := func() { vals = append(vals, "x") }
		add()
		vals, m := vals[1:], len(vals)
		add()
		fmt.Println("write", n, vals, m)
	}
	c(1, "p", "q")
	d := func(xs []int) {
		see := func() int { return xs[0] }
		xs, q := []int{5}, see()
		fmt.Println("plain", xs, q, see())
	}
	d([]int{8})
}
