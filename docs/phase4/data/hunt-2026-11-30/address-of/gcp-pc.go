package main

import "fmt"

type node struct {
	v    int
	next *node
}

func advance(pp **node) { *pp = (*pp).next }

var kept **node

func keep(pp **node) { kept = pp }

func (n *node) hop() int {
	advance(&n)
	return n.v
}

func (n *node) pure(v int) int {
	q := &n
	*q = &node{v: v}
	n.v++
	return n.v
}

func (n *node) stash() {
	keep(&n)
	n.v += 100
}

func (n *node) both(o *node) int {
	a, b := &n, &o
	*a, *b = *b, *a
	n.v += 10
	return o.v
}

type hopper interface{ hop() int }

type wrap struct{ node }

type pwrap struct{ *node }

func result() (p *node) {
	p = &node{v: 1, next: &node{v: 2}}
	advance(&p)
	return
}

func main() {
	c := &node{v: 3}
	b := &node{v: 2, next: c}
	a := &node{v: 1, next: b}
	x := node{v: 5, next: a}

	fmt.Println("hop", a.hop(), x.hop(), x.v)
	fmt.Println("pure", x.pure(7), a.pure(8), x.v, a.v)
	h := x.hop
	e := (*node).hop
	var i hopper = &x
	fmt.Println("forms", h(), e(&x), i.hop())
	w := wrap{node{v: 6, next: c}}
	pw := pwrap{a}
	fmt.Println("embeds", w.hop(), pw.hop(), w.v)
	x.stash()
	(*kept).v++
	*kept = c
	fmt.Println("stash", x.v, (*kept).v)
	fmt.Println("both", a.both(b), a.v, b.v)
	fmt.Println("result", result().v)
}
