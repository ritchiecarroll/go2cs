package main

import (
	"cmp"
	"fmt"
)

type Node[T any] struct {
	Val  T
	Next *Node[T]
}

func (n *Node[T]) Push(v T) *Node[T] { return &Node[T]{v, n} }
func (n *Node[T]) All() []T {
	var r []T
	for p := n; p != nil; p = p.Next {
		r = append(r, p.Val)
	}
	return r
}

type Tree[K cmp.Ordered, V any] struct {
	Key         K
	Val         V
	Left, Right *Tree[K, V]
}

func (t *Tree[K, V]) Insert(k K, v V) *Tree[K, V] {
	if t == nil {
		return &Tree[K, V]{Key: k, Val: v}
	}
	switch {
	case k < t.Key:
		t.Left = t.Left.Insert(k, v)
	case k > t.Key:
		t.Right = t.Right.Insert(k, v)
	default:
		t.Val = v
	}
	return t
}

func (t *Tree[K, V]) Walk(f func(K, V)) {
	if t == nil {
		return
	}
	t.Left.Walk(f)
	f(t.Key, t.Val)
	t.Right.Walk(f)
}

func main() {
	var l *Node[string]
	l = l.Push("a").Push("b").Push("c")
	fmt.Println(l.All())
	var t *Tree[int, string]
	for i, s := range []string{"five", "two", "eight", "one"} {
		t = t.Insert([]int{5, 2, 8, 1}[i], s)
	}
	t = t.Insert(2, "TWO")
	t.Walk(func(k int, v string) { fmt.Print(k, "=", v, " ") })
	fmt.Println()
}
