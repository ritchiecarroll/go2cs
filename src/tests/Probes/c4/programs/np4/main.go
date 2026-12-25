package main

import "fmt"

type Node interface{ Who() string }
type W struct{ s string }

func (w W) Who() string { return "W " + w.s }

type Pos struct{ s string }

func (p Pos) Who() string { return "Pos " + p.s }

type PPos struct{ s string }

func (p *PPos) Who() string { return "PPos " + p.s }

type A struct {
	Pos
	Node Node
}
type L struct {
	A
	z int
}

func main() {
	x := L{A: A{Pos{"embed"}, W{"FIELD"}}}
	var n Node = x
	fmt.Println("value", n.Who())
	n = &x
	fmt.Println("pointer", n.Who())
}
