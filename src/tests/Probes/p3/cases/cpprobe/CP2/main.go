package main

import "fmt"

type node struct {
	v    int
	next *node
}

type NodePtr *node

func (n node) Val() int { return n.v }

func (n *node) Inc() { n.v++ }

func zero[P ~*node]() P {
	var p P
	return p
}

func nilRet[P ~*node]() P { return nil }

func field[P ~*node](p P) *int { return &(*p).v }

func chain[P ~*node](p P) int { return (*p).next.v }

func setNext[P ~*node](p P, q *node) { (*p).next = q }

func meth[P ~*node](p P) int {
	(*node)(p).Inc()
	return (*p).Val()
}

func methAddr[P ~*node](p P) { (*p).Inc() }

func dd[P ~*node](q *node) P {
	var r P = (*P(q)).next
	return r
}

func conv2[P ~*node](qs []*node) P { return P(qs[0]) }

func conv3[P ~*node](ps []P) *node { return (*node)(ps[0]) }

func clo[P ~*node](p P) func() int { return func() int { return (*p).v } }

func dfr[P ~*node](p P) (r int) {
	defer func() { r = (*p).v }()
	return 0
}

func asAny[P ~*node](p P) any { return p }

func copyOut[P ~*node](p P) node {
	c := *p
	c.v += 100
	return c
}

func swap[P ~*node](p, q P) { *p, *q = *q, *p }

func derefNil[P ~*node](p P) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	return fmt.Sprint((*p).v)
}

func main() {
	n := &node{v: 7, next: &node{v: 9}}
	np := NodePtr(n)
	fmt.Println((*node)(zero[NodePtr]()) == nil, zero[*node]() == nil, (*node)(nilRet[NodePtr]()) == nil, nilRet[*node]() == nil)
	*field(np) = 8
	fmt.Println(n.v, chain(np), chain(n))
	setNext(np, &node{v: 11})
	fmt.Println(n.next.v, meth(np), meth(n))
	methAddr(np)
	fmt.Println(n.v)
	fmt.Println((*node)(dd[NodePtr](n)).v, dd[*node](n).v)
	fmt.Println((*node)(conv2[NodePtr]([]*node{n})) == n, conv3([]NodePtr{np}) == n)
	fmt.Println(clo(np)(), dfr(np), dfr(n))
	fmt.Printf("%T %T\n", asAny(np), asAny(n))
	fmt.Println(copyOut(np).v, n.v)
	m := &node{v: 1}
	swap(np, NodePtr(m))
	fmt.Println(n.v, m.v)
	var nilp NodePtr
	fmt.Println(derefNil(nilp))
	fmt.Println(derefNil[*node](nil))
}
