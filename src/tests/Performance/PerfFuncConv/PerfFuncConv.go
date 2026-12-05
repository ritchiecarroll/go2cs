package main

import (
	"fmt"
	"time"
)

// A func value converted to a defined func type once per tree node: the shape of a binder walking a
// syntax tree with its stored visitor (TypeScript's binder converts its bind function to ast.Visitor in
// bindEachChild, once for every node it binds). The conversion costs Go nothing; the converted C# makes
// a delegate of the defined type at every conversion, so this row prices that construction under each
// runtime. The walk itself is a few loads and an add per node.

type Node struct {
	value    int
	children []*Node
}

type Visitor func(n *Node) bool

func (n *Node) forEachChild(v Visitor) bool {
	for _, c := range n.children {
		if v(c) {
			return true
		}
	}
	return false
}

type binder struct {
	sum      int
	bindFunc func(n *Node) bool
}

func (b *binder) bind(n *Node) bool {
	b.sum += n.value
	n.forEachChild(Visitor(b.bindFunc))
	return false
}

func build(depth, fanout int, seed *uint32) *Node {
	x := *seed
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	*seed = x
	n := &Node{value: int(x % 1000)}
	if depth > 0 {
		n.children = make([]*Node, fanout)
		for i := range n.children {
			n.children[i] = build(depth-1, fanout, seed)
		}
	}
	return n
}

func main() {
	seed := uint32(2463534242)
	root := build(8, 4, &seed)

	b := &binder{}
	b.bindFunc = b.bind

	start := time.Now().UnixNano()

	for i := 0; i < 400; i++ {
		b.bind(root)
	}

	elapsed := time.Now().UnixNano() - start
	fmt.Println("checksum:", b.sum)
	fmt.Println("elapsed_ns:", elapsed)
}
