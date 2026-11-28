package main

import (
	"fmt"
	"iter"
	"time"
)

// AOT suspect case (R, 2026-11-28): range-over-func iterators (iter.Seq / iter.Seq2), which typescript-go uses over
// its tree and collections. The converted runtime runs these through its iterator machinery (coroutine-based
// where the loop body escapes); this case asks what that costs under Native AOT against the JIT.

type Node struct {
	Val  int
	Kids []*Node
}

func (n *Node) walk(yield func(*Node) bool) bool {
	if !yield(n) {
		return false
	}
	for _, k := range n.Kids {
		if !k.walk(yield) {
			return false
		}
	}
	return true
}

func (n *Node) All() iter.Seq[*Node] {
	return func(yield func(*Node) bool) { n.walk(yield) }
}

func Indexed(s []int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i, v := range s {
			if !yield(i, v) {
				return
			}
		}
	}
}

func build(depth, seed int) *Node {
	n := &Node{Val: seed % 89}
	if depth > 0 {
		for i := 0; i < 3; i++ {
			n.Kids = append(n.Kids, build(depth-1, seed*3+i+1))
		}
	}
	return n
}

func run(rounds int) int {
	root := build(7, 1)
	xs := make([]int, 1024)
	for i := range xs {
		xs[i] = i*17 + 3
	}

	total := 0
	for r := 0; r < rounds; r++ {
		for n := range root.All() {
			total += n.Val
			if n.Val == 88 && r%2 == 1 {
				break
			}
		}
		for i, v := range Indexed(xs) {
			total ^= i + v
		}
	}
	return total
}

func main() {
	start := time.Now().UnixNano()

	total := run(10000)

	elapsed := time.Now().UnixNano() - start
	fmt.Println("checksum:", total)
	fmt.Println("elapsed_ns:", elapsed)
}
