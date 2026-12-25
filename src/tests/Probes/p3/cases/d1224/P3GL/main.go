package main

import (
	"fmt"

	"P3GL/lib"
)

func third[T any](v T, mutate func(*T)) (T, T) {
	p := lib.Id(&struct{ V T }{v})
	d := lib.Id(*p)
	mutate(&d.V)
	return p.V, d.V
}

func held[T any](v T, mutate func(*T)) (T, T) {
	p := lib.Hold(v)
	d := *p
	mutate(&d.V)
	return p.V, d.V
}

func mine[K comparable, V any](k K, v V) string {
	var s struct {
		A K
		B V
	} = lib.Pair(k, v)
	p := lib.Id(&s)
	return fmt.Sprint(p.A, p.B, s.A, s.B)
}

func set(x *[2]int) { x[0] = 9 }

func main() {
	fmt.Println(lib.First(1))
	fmt.Println(third([2]int{1, 2}, set))
	fmt.Println(held([2]int{1, 2}, set))
	fmt.Println(mine("k", 1.5), mine(2, "v"))
}
