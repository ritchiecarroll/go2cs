package main

import "fmt"

type impl[V any] interface{ value() V }
type sampled[E any] struct{ slice []E }

func (g *sampled[E]) value() E { return g.slice[1] }

func from[S ~[]E, E any](slice S) impl[E]   { return &sampled[E]{slice: []E(slice)} }
func pos[S ~[]E, E any](slice S) sampled[E] { return sampled[E]{[]E(slice)} }

type my []int

func main() {
	m := my{3, 4}
	f := from(m)
	fmt.Println(from([]int{1, 2}).value(), f.value(), pos(my{5, 6}).slice)
	m[1] = 8
	fmt.Println(f.value(), from[my](nil) != nil, pos[my](nil).slice == nil)
}
