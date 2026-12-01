package main

import (
	"fmt"
	"runtime"
)

type Node struct{ name string }

type NodePtr = *Node
type AttrNode = Node

type List[T any] struct{ v T }

func (p NodePtr) Namer() func() string  { return func() string { return here() } }
func (n *AttrNode) Attr() func() string { return func() string { return here() } }
func (n AttrNode) Val() func() string   { return func() string { return here() } }

func here() string {
	pc, _, _, _ := runtime.Caller(1)
	return runtime.FuncForPC(pc).Name()
}

func main() {
	n := &Node{}
	fmt.Println(n.Namer()())
	fmt.Println(n.Attr()())
	fmt.Println(n.Val()())
}
