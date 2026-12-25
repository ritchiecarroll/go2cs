package main

import "fmt"

type node struct {
	v    int
	next *node
}

func plain(p, q *int) int {
	p, ok := q, true
	_ = ok
	return *p
}

func walk(n *node) (sum int) {
	n, extra := n.next, 5
	return n.v + extra
}

func captured(p, q *int) func() int {
	f := func() int { return *p }
	p, ok := q, true
	_ = ok
	return f
}

func main() {
	a, b := 1, 2
	fmt.Println(plain(&a, &b), walk(&node{1, &node{2, nil}}), captured(&a, &b)())
}
