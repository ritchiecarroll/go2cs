package main

import "fmt"

func Scale[S ~[]E, E ~int | ~float64](s S, c E) S {
	r := make(S, len(s))
	for i, v := range s {
		r[i] = v * c
	}
	return r
}

func Keys[M ~map[K]V, K comparable, V any](m M) int { return len(m) }

func Send[C ~chan E, E any](c C, v E) { c <- v }

type Points []float64
type Index map[string]int
type Pipe chan int

func (p Points) Sum() (t float64) {
	for _, v := range p {
		t += v
	}
	return
}

func main() {
	p := Scale(Points{1, 2}, 2)
	fmt.Printf("%v %T %v\n", p, p, p.Sum())
	fmt.Println(Keys(Index{"a": 1, "b": 2}))
	c := make(Pipe, 1)
	Send(c, 7)
	fmt.Println(<-c)
	fmt.Println(Scale([]int{1, 2, 3}, -1))
}
