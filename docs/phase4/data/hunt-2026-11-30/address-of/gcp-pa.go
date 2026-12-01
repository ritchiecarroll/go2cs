package main

import "fmt"

type node struct {
	v    int
	next *node
	arr  [2]int
}

func (n *node) inc()    { n.v++ }
func (n node) get() int { return n.v }
func (n *node) skip() int {
	advance(&n)
	if n == nil {
		return -1
	}
	return n.v
}

type skipper interface{ skip() int }

type NP *node

type AP = *node

func advance(pp **node) { *pp = (*pp).next }

func fields(p *node, other *node) (int, int) {
	q := &p
	f := &p.v
	*q = other
	*f = 100
	p.v++
	g := &p.v
	*g += 10
	p.arr[1] = 7
	p.inc()
	return p.get(), (*q).v
}

func named(p NP, other *node) int {
	q := &p
	*q = other
	return p.v
}

func alias(p AP, other *node) int {
	q := &p
	*q = other
	return p.v
}

func gen[T any](p *T, other *T) T {
	q := &p
	*q = other
	return *p
}

func swap(a, b *node) (int, int) {
	pa, pb := &a, &b
	*pa, *pb = *pb, *pa
	return a.v, b.v
}

func deferred(p *node) (r int) {
	defer func() { r = p.v }()
	advance(&p)
	return 0
}

func triple(pp **node, other *node) int {
	q := &pp
	**q = other
	return (*pp).v
}

func arrp(p *[2]int, o *[2]int) int {
	q := &p
	*q = o
	p[0]++
	return p[0] + len(p)
}

func intp(p *int, o *int) int {
	q := &p
	*q = o
	*p += 1
	return *p
}

func whole(p *node, o *node) int {
	q := &p
	*p = node{v: 60}
	*q = o
	*p = node{v: 61}
	return p.v
}

func same(p *node, o *node) (bool, bool) {
	q := &p
	before := p == o
	*q = o
	return before, p == o
}

func main() {
	c := &node{v: 3}
	b := &node{v: 2, next: c}
	a := &node{v: 1, next: b}

	x, y := fields(a, b)
	fmt.Println("fields", x, y, a.v, b.v, b.arr[1], a.arr[1])
	b.v, a.v = 2, 1
	fmt.Println("named", named(a, c), a.v)
	fmt.Println("alias", alias(a, c), a.v)
	i, j := 4, 5
	fmt.Println("gen", gen(&i, &j), gen(a, c).v)
	fmt.Println(swap(a, b))
	fmt.Println("deferred", deferred(a), a.v)
	pa := a
	fmt.Println("triple", triple(&pa, c), pa.v, a.v)
	a1, a2 := [2]int{1, 2}, [2]int{3, 4}
	fmt.Println("arrp", arrp(&a1, &a2), a1, a2)
	fmt.Println("intp", intp(&i, &j), i, j)
	w1, w2 := &node{v: 6}, &node{v: 7}
	fmt.Println("whole", whole(w1, w2), w1.v, w2.v)
	fmt.Println(same(a, b))
	lit := func(p *node, other *node) int {
		q := &p
		*q = other
		return p.v
	}
	fmt.Println("literal", lit(a, c), a.v)
	fmt.Println("method", a.skip(), b.skip(), c.skip())
	f := a.skip
	g := (*node).skip
	var s skipper = b
	fmt.Println("method forms", f(), g(a), s.skip(), a.v)
}
