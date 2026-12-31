package api

type Object interface{ Namea() string }
type ListFunc[T Object] func() []T
type Node struct{ N int }

func (n *Node) Namea() string { return "node a" }
func (n *Node) Nameb() string { return "node ab" }

type Val struct{ N int }

func (v Val) Namea() string { return "val a" }
func (v Val) Nameb() string { return "val ab" }
