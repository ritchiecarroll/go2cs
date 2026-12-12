package main

import "fmt"

// A for-init clause that declares two variables, one a copy of a pointer parameter the body reads through
// (ugorji/go/codec's rget: `for k, p := len(si.parents)-1, path; k >= 0; k--`). The copy is the POINTER.
type node struct {
	parent *node
	v      int
}

func (n *node) depth() (d int) {
	for ; n != nil; n = n.parent {
		d++
	}
	return
}

func walk(path *node) []int {
	var out []int
	if path != nil {
		out = make([]int, path.depth())
		for k, p := len(out)-1, path; k >= 0; k-- {
			out[k] = p.v
			p = p.parent
		}
	}
	return out
}

// Writing through the copy writes the caller's nodes.
func bump(path *node) int {
	for k, p := 1, path; p != nil; k, p = k+1, p.parent {
		p.v += k * 10
	}
	return path.v
}

// The same copy when the parameter's type is a type parameter whose core type is the pointer.
func bumpGen[P interface{ *node }](path P) int {
	for k, p := 1, path; p != nil; k, p = k+1, (*node)(p).parent {
		(*node)(p).v += k * 100
	}
	return (*path).v
}

func main() {
	leaf := &node{&node{&node{nil, 1}, 2}, 3}
	fmt.Println("walk:", walk(leaf), walk(nil))
	fmt.Println("bump:", bump(leaf), leaf.v, leaf.parent.v, leaf.parent.parent.v)
	fmt.Println("bumpGen:", bumpGen(leaf), leaf.v, leaf.parent.v, leaf.parent.parent.v)
}
