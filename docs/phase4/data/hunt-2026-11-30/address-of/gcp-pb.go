package main

import "fmt"

type node struct {
	v    int
	next *node
}

func advance(pp **node) { *pp = (*pp).next }

func bump(p *int) { *p += 10 }

func setv(p *node, v int) { p.v = v }

func local(a, c *node) (int, int) {
	p := a
	q := &p
	f := &p.v
	*q = c
	*f = 50
	return p.v, a.v
}

func genLocal[T any](a, c *T) T {
	p := a
	q := &p
	*q = c
	return *p
}

func main() {
	c := &node{v: 3}
	b := &node{v: 2, next: c}
	a := &node{v: 1, next: b}

	ptrLit := func(p *node, other *node) int {
		q := &p
		*q = other
		return p.v
	}
	fmt.Println("literal pointer", ptrLit(a, c), a.v)

	walk := func(n *node) int {
		s := 0
		for n != nil {
			s += n.v
			advance(&n)
		}
		return s
	}
	fmt.Println("literal walk", walk(a))

	intLit := func(x int) int {
		bump(&x)
		q := &x
		*q += 1
		return x
	}
	fmt.Println("literal int", intLit(5))

	structLit := func(n node) int {
		setv(&n, 9)
		return n.v
	}
	fmt.Println("literal struct", structLit(*a), a.v)

	inner := func(p *node) func() int {
		return func() int {
			advance(&p)
			return p.v
		}
	}
	next := inner(a)
	fmt.Println("literal captured", next(), next(), a.v)

	func(p *node) {
		defer func() { fmt.Println("literal deferred", p.v) }()
		advance(&p)
	}(a)

	x, y := local(a, c)
	fmt.Println("local", x, y)
	a.v = 1
	i, j := 4, 5
	fmt.Println("generic local", genLocal(&i, &j), genLocal(a, c).v)
}
