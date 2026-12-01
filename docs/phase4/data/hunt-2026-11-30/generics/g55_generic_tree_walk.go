package main

import (
	"cmp"
	"fmt"
)

type Tree[T cmp.Ordered] struct {
	root *node[T]
	n    int
}

type node[T cmp.Ordered] struct {
	v           T
	left, right *node[T]
}

func (t *Tree[T]) Insert(v T) bool {
	p := &t.root
	for *p != nil {
		switch c := cmp.Compare(v, (*p).v); {
		case c < 0:
			p = &(*p).left
		case c > 0:
			p = &(*p).right
		default:
			return false
		}
	}
	*p = &node[T]{v: v}
	t.n++
	return true
}

func (t *Tree[T]) Walk(f func(T) bool) {
	var walk func(n *node[T]) bool
	walk = func(n *node[T]) bool {
		if n == nil {
			return true
		}
		return walk(n.left) && f(n.v) && walk(n.right)
	}
	walk(t.root)
}

func (t *Tree[T]) All() func(yield func(T) bool) {
	return func(yield func(T) bool) { t.Walk(yield) }
}

func main() {
	var t Tree[string]
	for _, s := range []string{"m", "c", "x", "a", "c"} {
		t.Insert(s)
	}
	for v := range t.All() {
		fmt.Print(v, " ")
	}
	fmt.Println(t.n)
	var ti Tree[float64]
	ti.Insert(2.5)
	ti.Insert(-1)
	n := 0
	ti.Walk(func(f float64) bool { n++; fmt.Print(f, " "); return false })
	fmt.Println(n)
}
