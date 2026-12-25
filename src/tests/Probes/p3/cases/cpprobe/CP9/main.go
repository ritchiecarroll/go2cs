package main

import "fmt"

type node struct{ v int }

type outer struct{ in node }

type NodePtr *node
type OuterPtr *outer
type ArrPtr *[3]int
type SlicePtr *[]int

func fieldAddr[P ~*node](p P) *int { return &(*p).v }

func whole[P ~*node](p P) *node { return &*p }

func elemAddr[P ~*[3]int](p P) *int { return &(*p)[1] }

func sliceElem[P ~*[]int](p P) *int { return &(*p)[0] }

func nested[P ~*outer](p P) *int { return &(*p).in.v }

// controls: an erased parameter, and a conversion first
func exactField[P *node](p P) *int { return &(*p).v }

func viaLocal[P ~*node](p P) *int {
	q := (*node)(p)
	return &q.v
}

func incr(x *int) { *x++ }

func passAddr[P ~*node](p P) { incr(&(*p).v) }

func main() {
	n := &node{v: 1}
	*fieldAddr(NodePtr(n)) = 10
	fmt.Println(n.v)
	*fieldAddr(n) = 20
	fmt.Println(n.v)
	whole(NodePtr(n)).v = 30
	fmt.Println(n.v, whole(n) == n)
	a := [3]int{1, 2, 3}
	*elemAddr(ArrPtr(&a)) = 40
	fmt.Println(a)
	*elemAddr(&a) = 41
	fmt.Println(a)
	s := []int{1, 2}
	*sliceElem(SlicePtr(&s)) = 50
	fmt.Println(s)
	o := &outer{}
	*nested(OuterPtr(o)) = 60
	fmt.Println(o.in.v)
	*exactField(n) = 70
	fmt.Println(n.v)
	*viaLocal(NodePtr(n)) = 80
	fmt.Println(n.v)
	passAddr(NodePtr(n))
	passAddr(n)
	fmt.Println(n.v)
}
