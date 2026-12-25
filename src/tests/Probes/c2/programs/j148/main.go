package main

import "fmt"

type node struct{ n int }

func f(p *node) { p.n++ }

func g(p *int) { *p += 10 }

func h(p **node) { (*p).n += 100 }

func param(p *node, q *int) {
	f(&*p)
	g(&*q)
	h(&p)
	x := &*p
	x.n++
	var y *node = &(*p)
	f(y)
}

func (p *node) self() *node { return &*p }

func main() {
	v, i := node{}, 1
	p, q := &v, &i
	f(&*p)
	g(&*q)
	param(p, q)
	f(p.self())
	fmt.Println(v.n, i, &*p == p)
}
