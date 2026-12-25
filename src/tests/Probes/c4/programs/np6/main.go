package main

import "fmt"

type Node interface{ Who() string }
type W struct{ s string }

func (w W) Who() string { return "W " + w.s }

type Pos struct{ s string }

func (p Pos) Who() string { return "Pos " + p.s }

type PPos struct{ s string }

func (p *PPos) Who() string { return "PPos " + p.s }

type A[T any] struct {
	Pos
	Node Node
	v    T
}
type G[T any] struct{ v T }

func (g G[T]) Who() string { return fmt.Sprint("G embed", g.v) }

type B struct {
	G[int]
	Node Node
}

func main() {
	x := A[int]{Pos{"embed"}, W{"FIELD"}, 1}
	var n Node = x
	fmt.Println("value", n.Who())
	n = &x
	fmt.Println("pointer", n.Who())
	b := B{G[int]{3}, W{"FIELD"}}
	n = b
	fmt.Println("value", n.Who())
	n = &b
	fmt.Println("pointer", n.Who())
}
