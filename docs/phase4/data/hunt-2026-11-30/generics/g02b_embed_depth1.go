package main

import "fmt"

type Box[T any] struct {
	Val T
	n   int
}

func (b *Box[T]) Set(v T) { b.Val = v; b.n++ }
func (b Box[T]) Get() T   { return b.Val }

type Named struct {
	Box[[]int]
	Label string
}

func main() {
	n := Named{Label: "x"}
	n.Set([]int{1, 2})
	q := n
	q.Val[0] = 99
	q.Set([]int{7})
	fmt.Println(n.Val, n.n, q.Val, q.n, n.Get(), n.Label)
}
