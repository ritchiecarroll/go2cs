package main

import "fmt"

type Node interface{ Pos() int }

type Command interface {
	Node
	commandNode()
}

type Call struct{ at int }

func (c *Call) Pos() int     { return c.at }
func (c *Call) commandNode() {}

type nilableNode interface {
	Node
	comparable
}

func walkNilable[N nilableNode](node N, f func(Node)) {
	var zero N
	if node != zero {
		f(node)
	}
}

func main() {
	show := func(n Node) { fmt.Println("node at", n.Pos()) }
	var c Command
	walkNilable(c, show)
	c = &Call{7}
	walkNilable(c, show)
	walkNilable(&Call{8}, show)
}
