package main

import "fmt"

type node struct {
	v    int
	next *node
}

func main() {
	x := []int{1, 2, 3}
	g := func() int { return x[0] }
	x[0], x[g()] = 2, 50
	fmt.Println(x)

	n := &node{v: 1}
	func() {
		defer func() { recover() }()
		n.v, n.next.next.v = 8, 9
	}()
	fmt.Println(n.v)

	kept := 1
	func() {
		defer func() { recover() }()
		none := []int{}
		kept, late := 2, none[len(none)]
		_, _ = kept, late
	}()
	func() {
		k := 1
		defer func() { recover(); fmt.Println(k) }()
		none := []int{}
		k, late := 2, none[len(none)]
		_ = late
	}()
	fmt.Println(kept)
}
