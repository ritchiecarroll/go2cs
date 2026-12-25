package main

import "fmt"

type Node interface{ Who() string }
type W struct{ s string }

func (w W) Who() string { return "W " + w.s }

type G[T any] struct{ v T }

func (g G[T]) Who() string { return fmt.Sprint("G embed", g.v) }

type PG[T any] struct{ v T }

func (g *PG[T]) Who() string { return fmt.Sprint("PG embed", g.v) }

type Pos struct{ s string }

func (p Pos) Who() string { return "Pos " + p.s }

type B struct {
	*G[int]
	Node Node
}

func main() {
	b := B{&G[int]{3}, W{"FIELD"}}
	var n Node = b
	fmt.Println("value", n.Who())
	n = &b
	fmt.Println("pointer", n.Who())
}
