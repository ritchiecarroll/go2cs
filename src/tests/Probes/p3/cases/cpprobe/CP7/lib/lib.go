package lib

type Node struct{ V int }

type NodePtr *Node

func Use[P ~*Node](p P) int { return (*p).V }

func Wrap[P ~*Node](q *Node) P { return P(q) }

func Back[P ~*Node](p P) *Node { return (*Node)(p) }

type Holder[P ~*Node] struct{ P P }

func (h Holder[P]) Get() int { return (*Node)(h.P).V }

func (h Holder[P]) Set(q *Node) Holder[P] {
	h.P = q
	return h
}
