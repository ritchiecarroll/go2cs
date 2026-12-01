package main

import "fmt"

type Box[T any] struct {
	Val T
	n   int
}

func (b *Box[T]) Set(v T) { b.Val = v; b.n++ }
func (b Box[T]) Get() T   { return b.Val }
func (b Box[T]) Count() int { return b.n }

type Pair[K comparable, V any] struct {
	Box[V]
	Key K
}

type Named struct {
	Pair[string, []int]
	Label string
}

func main() {
	var p Pair[int, string]
	p.Set("a")
	p.Set("b")
	fmt.Println(p.Key, p.Get(), p.Count(), p.Val)
	n := Named{Label: "x"}
	n.Key = "k"
	n.Set([]int{1, 2})
	q := n
	q.Val[0] = 99
	q.Set([]int{7})
	fmt.Println(n.Key, n.Val, n.Count(), q.Val, q.Count(), n.Label)
}
