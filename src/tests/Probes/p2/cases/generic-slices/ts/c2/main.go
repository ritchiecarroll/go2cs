package main

import "fmt"

type impl[V any] interface{ value() V }
type sampled[E any] struct{ slice []E }

func (g *sampled[E]) value() E { return g.slice[1] }

func from[S ~[]E, E any](slice S) impl[E]   { return &sampled[E]{slice: slice} }
func pos[S ~[]E, E any](slice S) sampled[E] { return sampled[E]{slice} }

type my []int

func main() {
	fmt.Println(from([]int{1, 2}).value(), from(my{3, 4}).value(), pos(my{5, 6}).slice)
}
