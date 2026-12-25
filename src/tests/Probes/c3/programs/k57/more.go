package main

import "fmt"

type Num interface{ ~int | ~float64 }

func tree[K Num, V any](ks []K, vs []V) (out []V) {
	type leaf struct{ v V }
	type node struct {
		k           K
		val         *leaf
		left, right *node
	}
	var root *node
	for i, k := range ks {
		at := &root
		for *at != nil {
			if k < (*at).k {
				at = &(*at).left
			} else {
				at = &(*at).right
			}
		}
		*at = &node{k: k, val: &leaf{vs[i]}}
	}
	var walk func(n *node)
	walk = func(n *node) {
		if n == nil {
			return
		}
		walk(n.left)
		out = append(out, n.val.v)
		walk(n.right)
	}
	walk(root)
	p := &root.k
	*p += 1
	fmt.Println(root.k, ks[0])
	return out
}

func (s stack[T]) rev() []T {
	type cell struct {
		v    T
		n    int
		prev *cell
	}
	var top *cell
	for i, x := range s {
		top = &cell{x, i, top}
		top.n++
	}
	var r []T
	for c := top; c != nil; c = c.prev {
		r = append(r, c.v)
	}
	return r
}

type stack[T comparable] []T

func init() {
	fmt.Println(tree([]int{3, 1, 2}, []string{"c", "a", "b"}), stack[string]{"x", "y"}.rev())
	fmt.Println(tree([]float64{3, 1, 2}, []any{"c", 1, nil}))
}
