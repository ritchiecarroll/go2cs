package main

import "fmt"

type node struct{ v int }

type NodePtr *node

type holder[P ~*node] struct {
	p  P
	ps []P
}

func (h holder[P]) read() int { return (*h.p).v }

func (h holder[P]) copyOut() node { return *h.p }

func (h holder[P]) write(n node) { *h.p = n }

func (h holder[P]) first() int { return (*h.ps[0]).v }

func (h holder[P]) inc() { (*h.p).v++ }

func elem[P ~*node](ps []P) int { return (*ps[0]).v }

func viaCall[P ~*node](f func() P) int { return (*f()).v }

func main() {
	n := &node{v: 7}
	h := holder[NodePtr]{p: NodePtr(n), ps: []NodePtr{NodePtr(n)}}
	fmt.Println(h.read(), h.copyOut().v, h.first())
	h.write(node{v: 9})
	h.inc()
	fmt.Println(n.v)
	g := holder[*node]{p: n, ps: []*node{n}}
	g.inc()
	fmt.Println(g.read(), g.first(), elem([]NodePtr{NodePtr(n)}), viaCall(func() NodePtr { return NodePtr(n) }), viaCall(func() *node { return n }))
}
