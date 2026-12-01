package main

import "fmt"

type Grid[T any] struct {
	cells [3]T
}

func (g *Grid[T]) Set(i int, v T) { g.cells[i] = v }
func (g Grid[T]) Snapshot() [3]T  { return g.cells }

func Fill[T any](v T) [4]T {
	var a [4]T
	for i := range a {
		a[i] = v
	}
	return a
}

func Rev[T any](a [3]T) [3]T {
	a[0], a[2] = a[2], a[0]
	return a
}

func main() {
	var g Grid[string]
	g.Set(0, "a")
	g.Set(2, "c")
	s := g.Snapshot()
	s[1] = "b"
	fmt.Println(g.cells, s)
	f := Fill(7)
	f[0] = 1
	fmt.Println(f)
	orig := [3]int{1, 2, 3}
	r := Rev(orig)
	fmt.Println(orig, r)
	h := g
	h.Set(1, "z")
	fmt.Println(g.cells, h.cells)
}
