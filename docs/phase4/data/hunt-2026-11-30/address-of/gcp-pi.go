package main

import "fmt"

type node struct {
	v    int
	next *node
}

func advance(pp **node) { *pp = (*pp).next }

func (n *node) touch() {
	q := &n
	_ = q
	n.v++
}

func (n *node) hop() int {
	advance(&n)
	return n.v
}

func (n *node) same() bool {
	q := &n
	return *q == n
}

func main() {
	a := &node{v: 1, next: &node{v: 5}}
	a.touch()
	fmt.Println(a.v)
	var b node
	b.touch()
	fmt.Println(b.v)
	fmt.Println(a.hop(), a.v)
	fmt.Println(a.same())
}
