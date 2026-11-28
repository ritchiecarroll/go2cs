package main

import (
	"fmt"
	"time"
)

// AOT suspect case (R, 2026-11-28): interfaces with TYPE PARAMETERS, implemented by plain and by generic types and
// called from a generic function, instantiated over a pointer type and over int. In C# these are generic interfaces
// over a reference type argument, so the call sites dispatch through generic interface instantiations from
// shared canonical code: the shape Native AOT resolves at run time.

type Node struct {
	Kind int
	Pos  int
}

type Visitor[T any] interface {
	Visit(v T) int
}

type Source[T any] interface {
	Next() (T, bool)
	Reset()
}

type kindCounter struct{ seen int }

func (k *kindCounter) Visit(n *Node) int { k.seen++; return n.Kind }

type posSum struct{ sum int }

func (p *posSum) Visit(n *Node) int { p.sum += n.Pos; return p.sum & 0xff }

type maskOf[T ~int] struct{ mask T }

func (f maskOf[T]) Visit(v T) int { return int(v & f.mask) }

type shiftOf[T ~int] struct{ by int }

func (f shiftOf[T]) Visit(v T) int { return int(v) >> f.by }

// The source has VALUE receivers and keeps its position behind a pointer. A generic type with POINTER receivers
// implementing Source at a pointer type argument (Source[*Node]) does not build today: go2cs-gen emits its adapter
// open in the struct but closed in the interface (CS0029; CS0102 when two instantiations meet). That generator
// defect is reported separately; value receivers give the same generic-interface dispatch.
type cursor struct{ i int }

type sliceSource[T any] struct {
	s []T
	c *cursor
}

func (s sliceSource[T]) Next() (T, bool) {
	var zero T
	if s.c.i >= len(s.s) {
		return zero, false
	}
	v := s.s[s.c.i]
	s.c.i++
	return v, true
}

func (s sliceSource[T]) Reset() { s.c.i = 0 }

func drive[T any](src Source[T], vs []Visitor[T]) int {
	total := 0
	src.Reset()
	for {
		v, ok := src.Next()
		if !ok {
			break
		}
		for _, vis := range vs {
			total += vis.Visit(v)
		}
	}
	return total
}

func run(rounds int) int {
	nodes := make([]*Node, 512)
	for i := range nodes {
		nodes[i] = &Node{Kind: i % 23, Pos: i * 5}
	}
	ints := make([]int, 512)
	for i := range ints {
		ints[i] = i*13 + 7
	}

	nodeSrc := sliceSource[*Node]{s: nodes, c: &cursor{}}
	intSrc := sliceSource[int]{s: ints, c: &cursor{}}
	nodeVisitors := []Visitor[*Node]{&kindCounter{}, &posSum{}}
	intVisitors := []Visitor[int]{maskOf[int]{mask: 0x3f}, shiftOf[int]{by: 2}}

	total := 0
	for r := 0; r < rounds; r++ {
		total += drive[*Node](nodeSrc, nodeVisitors)
		total += drive[int](intSrc, intVisitors)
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
