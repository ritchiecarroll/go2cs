package main

import "fmt"

func id[T any](v T) T { return v }

type num interface{ ~int | ~string }
type structPtr[T any] interface{ *T }
type pair struct {
	A [2]int
	N int
}
type hasArr interface{ pair | int }

// the wide function first, the narrow one second
func third[T any](v T, mutate func(*T)) (T, T) {
	p := id(&struct{ V T }{v})
	d := id(*p)
	mutate(&d.V)
	return p.V, d.V
}
func thirdv[T any](v T, mutate func(*T)) (T, T) {
	p := id(struct{ U T }{v})
	d := id(p)
	mutate(&d.U)
	return p.U, d.U
}
func first[T ~int](v T) T  { p := id(&struct{ V T }{v}); return p.V }
func firstv[T ~int](v T) T { p := id(struct{ U T }{v}); q := p; q.U++; return p.U + q.U }
func main() {
	m := func(x *[2]int) { x[0] = 9 }
	fmt.Println(first(1), firstv(2))
	fmt.Println(third([2]int{1, 2}, m))
	fmt.Println(thirdv([2]int{1, 2}, m))
}
