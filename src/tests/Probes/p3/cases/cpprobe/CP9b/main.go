package main

import "fmt"

type node struct{ v int }

type outer struct{ in node }

func exactField[P *node](p P) *int { return &(*p).v }

func plainField(p *node) *int { return &(*p).v }

func plainNested(p *outer) *int { return &(*p).in.v }

func plainWhole(p *node) *node { return &*p }

func plainElem(p *[3]int) *int { return &(*p)[1] }

func localField() int {
	n := &node{v: 1}
	x := &(*n).v
	*x = 5
	return n.v
}

func main() {
	n := &node{v: 1}
	*exactField(n) = 70
	fmt.Println(n.v)
	*plainField(n) = 71
	fmt.Println(n.v)
	o := &outer{}
	*plainNested(o) = 72
	fmt.Println(o.in.v)
	plainWhole(n).v = 73
	fmt.Println(n.v, plainWhole(n) == n)
	a := [3]int{1, 2, 3}
	*plainElem(&a) = 74
	fmt.Println(a, localField())
}
