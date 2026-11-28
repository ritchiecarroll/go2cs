package main

import (
	"fmt"
	"time"
)

// AOT suspect case (R, 2026-11-28): visitor callbacks in typescript-go's ForEachChild shape. A recursive walk passes
// a METHOD VALUE (w.visit, a fresh func value at each evaluation) and a closure capturing locals, each called once
// per child. In C# these are delegates created and invoked on every node.

type Node struct {
	Kind int
	Val  int
	Kids []*Node
}

func (n *Node) ForEachChild(f func(*Node) bool) bool {
	for _, k := range n.Kids {
		if f(k) {
			return true
		}
	}
	return false
}

type walker struct {
	count int
	sum   int
}

func (w *walker) visit(n *Node) bool {
	w.count++
	w.sum += n.Val ^ n.Kind
	return n.ForEachChild(w.visit)
}

func build(depth, seed int) *Node {
	n := &Node{Kind: seed % 13, Val: seed % 101}
	if depth > 0 {
		for i := 0; i < 3; i++ {
			n.Kids = append(n.Kids, build(depth-1, seed*3+i+1))
		}
	}
	return n
}

func run(rounds int) int {
	root := build(8, 1)
	total := 0
	for r := 0; r < rounds; r++ {
		w := &walker{}
		w.visit(root)
		total += w.count + w.sum

		depthSum := 0
		var visit func(*Node) bool
		visit = func(n *Node) bool {
			depthSum += n.Kind + r&1
			return n.ForEachChild(visit)
		}
		visit(root)
		total ^= depthSum
	}
	return total
}

func main() {
	start := time.Now().UnixNano()

	total := run(1200)

	elapsed := time.Now().UnixNano() - start
	fmt.Println("checksum:", total)
	fmt.Println("elapsed_ns:", elapsed)
}
