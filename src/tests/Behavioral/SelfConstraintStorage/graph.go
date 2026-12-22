package main

import "fmt"

// NodeC and EdgeC are the pair of constraints that name each other.
type NodeC[Edge any] interface{ Edges() []Edge }
type EdgeC[Node any] interface{ Nodes() (from, to Node) }

type Graph[Node NodeC[Edge], Edge EdgeC[Node]] struct{ nodes []Node }

func New[Node NodeC[Edge], Edge EdgeC[Node]](nodes []Node) *Graph[Node, Edge] {
	return &Graph[Node, Edge]{nodes: nodes}
}

func (g *Graph[Node, Edge]) Reach(from Node) (out []Node) {
	for _, e := range from.Edges() {
		_, to := e.Nodes()
		out = append(out, to)
	}
	return out
}

type Vertex struct {
	name string
	out  []*FromTo
}

func (v *Vertex) Edges() []*FromTo { return v.out }

type FromTo struct{ a, b *Vertex }

func (ft *FromTo) Nodes() (from, to *Vertex) { return ft.a, ft.b }

func graph() {
	x, y := &Vertex{name: "x"}, &Vertex{name: "y"}
	x.out = []*FromTo{{x, y}, {x, x}}
	g := New[*Vertex, *FromTo]([]*Vertex{x, y})
	for _, v := range g.Reach(x) {
		fmt.Print(v.name, " ")
	}
	fmt.Println(len(g.nodes))
}
