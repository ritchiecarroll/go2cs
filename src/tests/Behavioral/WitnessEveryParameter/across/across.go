// Package across: the same in another package, with a generic, an embedding and a nil pointer.
package across

import (
	"fmt"

	"WitnessEveryParameter/across/lib"
	"WitnessEveryParameter/across/low"
)

type node struct {
	v    int
	next *node
}

func (n *node) Next() *node        { return n.next }
func (n *node) Link(m *node) *node { n.next = m; return n }

type gen[K any] struct {
	k    K
	next *gen[K]
}

func (n *gen[K]) Next() *gen[K]          { return n.next }
func (n *gen[K]) Link(m *gen[K]) *gen[K] { n.next = m; return n }

type base struct{ next *outer }
type outer struct {
	base
	s string
}

func (b *base) Next() *outer          { return b.next }
func (o *outer) Link(m *outer) *outer { o.next = m; return o }

func reverse[T any, PT low.Linked[T, PT]](p PT) (out PT) {
	for p != nil {
		next := p.Next()
		p.Link(out)
		out, p = p, next
	}
	return
}

// Run runs it.
func Run() {
	l := &node{1, &node{2, &node{3, nil}}}
	fmt.Println(lib.Count(l), lib.Last(l).v)
	r := reverse(l)
	fmt.Println(r.v, r.next.v, lib.Count(r))
	c := lib.Chain[node](4)
	fmt.Println(lib.Count(c))
	var s lib.Stack[node, *node]
	s.Push(&node{v: 5})
	s.Push(&node{v: 6})
	fmt.Println(s.Len(), s.Pop().v, s.Len())
	s.Walk(func(n *node) { fmt.Println("walk", n.v) })
	g := lib.Chain[gen[string]](2)
	g.k = "k"
	fmt.Println(lib.Count(g), g.k, lib.Last(g) == g.next)
	o := lib.Chain[outer](3)
	o.s = "o"
	fmt.Println(lib.Count(o), reverse(o) != o, lib.Count(o))
	func() {
		defer func() { fmt.Println(recover() != nil) }()
		lib.Last[node](nil)
	}()
}
