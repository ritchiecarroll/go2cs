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

type A[T any] struct {
	Pos
	Node Node
	v    T
}

func main() {
	x := A[int]{Pos{"embed"}, W{"FIELD"}, 1}
	var n Node = x
	fmt.Println("value", n.Who())
	n = &x
	fmt.Println("pointer", n.Who())
}
