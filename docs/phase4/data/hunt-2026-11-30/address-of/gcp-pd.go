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

func (n *node) check() bool {
	q := &n
	n.v++
	return q != nil
}

func (n *node) shown() {
	fmt.Println("shown", &n != nil)
	n.v++
}

func (n *node) hop() int {
	advance(&n)
	return n.v
}

func (n *node) sameAfter(o *node) bool {
	q := &n
	n.v += 10
	return *q == o
}

func main() {
	b := &node{v: 2}
	a := &node{v: 1, next: b}
	x := node{v: 5, next: a}
	a.touch()
	x.touch()
	fmt.Println("touch", a.v, x.v)
	fmt.Println("check", a.check(), x.check(), a.v, x.v)
	a.shown()
	x.shown()
	fmt.Println("after shown", a.v, x.v)
	fmt.Println("hop", a.hop(), x.hop(), a.v, x.v)
	fmt.Println("same", a.sameAfter(a), x.sameAfter(a), a.v, x.v)
}
