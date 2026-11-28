package main

import (
	"fmt"
	"time"
)

// AOT suspect case (R, 2026-11-28): Go generic functions and generic types instantiated over POINTER type
// arguments, the shape typescript-go's core helpers (Map, Filter, Reduce, an ordered map, a stack) take over
// *ast.Node. A pointer type argument converts to a reference type in C#, so Native AOT shares one canonical body
// across them and reaches its type arguments through a runtime generic dictionary, where the JIT specializes.
// The int instantiations run in the same loop as the value-type contrast.

type Node struct {
	Kind  int
	Pos   int
	Flags int
}

func Map[T, U any](s []T, f func(T) U) []U {
	r := make([]U, 0, len(s))
	for _, v := range s {
		r = append(r, f(v))
	}
	return r
}

func Filter[T any](s []T, keep func(T) bool) []T {
	var r []T
	for _, v := range s {
		if keep(v) {
			r = append(r, v)
		}
	}
	return r
}

func Reduce[T, A any](s []T, acc A, f func(A, T) A) A {
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

type OrderedMap[K comparable, V any] struct {
	keys []K
	m    map[K]V
}

func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{m: make(map[K]V)}
}

func (o *OrderedMap[K, V]) Set(k K, v V) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
}

func (o *OrderedMap[K, V]) Each(f func(K, V)) {
	for _, k := range o.keys {
		f(k, o.m[k])
	}
}

func run(rounds int) int {
	nodes := make([]*Node, 256)
	for i := range nodes {
		nodes[i] = &Node{Kind: i % 17, Pos: i * 3, Flags: i % 5}
	}
	ints := make([]int, 256)
	for i := range ints {
		ints[i] = i * 7 % 101
	}

	total := 0
	for r := 0; r < rounds; r++ {
		kinds := Map(nodes, func(n *Node) int { return n.Kind + r&3 })
		kept := Filter(nodes, func(n *Node) bool { return n.Flags != r%5 })
		total += Reduce(kept, 0, func(a int, n *Node) int { return a + n.Pos })
		total += Reduce(kinds, 0, func(a, k int) int { return a ^ k })

		var sn Stack[*Node]
		for _, n := range kept[:32] {
			sn.Push(n)
		}
		for sn.Len() > 0 {
			n, _ := sn.Pop()
			total += n.Kind
		}

		var si Stack[int]
		for _, v := range ints[:32] {
			si.Push(v)
		}
		for si.Len() > 0 {
			v, _ := si.Pop()
			total += v
		}

		if r%64 == 0 {
			om := NewOrderedMap[*Node, int]()
			for _, n := range nodes[:64] {
				om.Set(n, n.Pos)
			}
			om.Each(func(n *Node, v int) { total += v - n.Kind })
		}
	}
	return total
}

func main() {
	start := time.Now().UnixNano()

	total := run(20000)

	elapsed := time.Now().UnixNano() - start
	fmt.Println("checksum:", total)
	fmt.Println("elapsed_ns:", elapsed)
}
