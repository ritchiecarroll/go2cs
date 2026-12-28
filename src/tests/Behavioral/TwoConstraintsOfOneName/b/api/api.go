package api

type Object interface{ Nameb() string }
type ListFunc[T Object] func() []T
type Node struct{ N int }

func (n *Node) Nameb() string { return "node b" }

type Val struct{ N int }

func (v Val) Nameb() string { return "val b" }

func (n *Node) Namea() string { return "node ba" }
func (v Val) Namea() string   { return "val ba" }
